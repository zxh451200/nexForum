package reply

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/internal/langtag"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/internal/modules/subscription"
	"nexforum--git/internal/modules/webhook"
	"nexforum--git/internal/platform/spam"
	"nexforum--git/pkg/idgen"
)

// Service 是 Reply 的业务层：只经 gorm 参数化查询，租户隔离由 TenantModel 自动追加。
type Service struct {
	db  *gorm.DB
	log *zap.Logger
}

// NewService 创建服务；log 可选，未传时使用空 logger。
func NewService(db *gorm.DB, log ...*zap.Logger) *Service {
	l := zap.NewNop()
	if len(log) > 0 && log[0] != nil {
		l = log[0]
	}
	return &Service{db: db, log: l}
}

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func ids64(ids []idgen.ID) []int64 {
	out := make([]int64, len(ids))
	for i, v := range ids {
		out[i] = int64(v)
	}
	return out
}

func toView(m *Reply) View {
	return View{
		ID:          m.ID,
		TopicID:     m.TopicID,
		AuthorID:    m.AuthorID,
		Content:     m.Content,
		ContentLang: m.ContentLang,
		ParentID:    m.ParentID,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// apply 把请求体写到模型上。
func (f Form) apply(m *Reply) error {
	m.TopicID = f.TopicID
	m.AuthorID = f.AuthorID
	m.Content = f.Content
	lang, err := langtag.Normalize(f.ContentLang)
	if err != nil {
		return badReq("内容语言必须使用 BCP 47 格式（如 zh-Hans）")
	}
	m.ContentLang = lang
	m.ParentID = f.ParentID
	m.Status = strings.TrimSpace(f.Status)
	return nil
}

func (s *Service) get(ctx context.Context, id idgen.ID) (*Reply, error) {
	var m Reply
	err := s.db.WithContext(ctx).First(&m, "id = ?", int64(id)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	return &m, err
}

// List 分页列表，支持关键字与筛选；按 id 倒序（新的在前）。
func (s *Service) List(ctx context.Context, q ListQuery) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Reply{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(status LIKE ?)", like)
	}
	for col, v := range q.Filters {
		base = base.Where(col+" = ?", v)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Reply
	err := base.Order("id DESC").
		Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]View, len(rows))
	for i := range rows {
		out[i] = toView(&rows[i])
	}
	return out, total, nil
}

// Get 返回详情。
func (s *Service) Get(ctx context.Context, id idgen.ID) (*View, error) {
	m, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	v := toView(m)
	return &v, nil
}

// Save 新增（id 为 0）或修改。
func (s *Service) Save(ctx context.Context, id idgen.ID, f Form) (*View, error) {
	var m Reply
	if id != 0 {
		cur, err := s.get(ctx, id)
		if err != nil {
			return nil, err
		}
		m = *cur
	}
	if err := f.apply(&m); err != nil {
		return nil, err
	}
	db := s.db.WithContext(ctx)
	if id == 0 {
		if err := db.Create(&m).Error; err != nil {
			return nil, err
		}
	} else if err := db.Save(&m).Error; err != nil {
		return nil, err
	}
	v := toView(&m)
	return &v, nil
}

// Delete 删除（不存在的 ID 忽略）。
func (s *Service) Delete(ctx context.Context, ids []idgen.ID) error {
	return s.db.WithContext(ctx).Where("id IN ?", ids64(ids)).Delete(&Reply{}).Error
}

// topicMeta 读取主题的作者、标题、锁定状态与分类（用于回复校验与通知）。
func (s *Service) topicMeta(ctx context.Context, topicID idgen.ID) (author idgen.ID, title string, locked bool, categoryID idgen.ID, err error) {
	var row struct {
		AuthorID   idgen.ID `gorm:"column:author_id"`
		Title      string   `gorm:"column:title"`
		IsLocked   bool     `gorm:"column:is_locked"`
		CategoryID idgen.ID `gorm:"column:category_id"`
	}
	err = s.db.WithContext(ctx).Table("topic").
		Select("author_id, title, is_locked, category_id").
		Where("id = ?", int64(topicID)).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, "", false, 0, badReq("主题不存在")
	}
	return row.AuthorID, row.Title, row.IsLocked, row.CategoryID, err
}

// SyncTopicStats 以 reply 表为准重算主题的回复数与最后回复时间（幂等，可自愈）。
// 导出给其他模块（如举报处置改变回复状态后）复用。
func SyncTopicStats(ctx context.Context, db *gorm.DB, topicID idgen.ID) error {
	if topicID == 0 {
		return nil
	}
	tid, _ := tenant.From(ctx)
	return db.Exec(`UPDATE topic SET
		reply_count = (SELECT COUNT(*) FROM reply WHERE topic_id = ? AND status = 'published'),
		last_reply_at = (SELECT MAX(created_at) FROM reply WHERE topic_id = ? AND status = 'published'),
		updated_at = ?
		WHERE id = ? AND tenant_id = ?`,
		int64(topicID), int64(topicID), time.Now().UTC(), int64(topicID), int64(tid)).Error
}

// SaveActor 强制作者归属：新建时作者 = 当前用户且必须指定未锁定的主题；修改仅作者本人或超管。
func (s *Service) SaveActor(ctx context.Context, id idgen.ID, f Form, actor idgen.ID, super bool) (*View, error) {
	if id == 0 {
		if f.TopicID == 0 {
			return nil, badReq("请选择主题")
		}
		topicAuthor, topicTitle, locked, categoryID, err := s.topicMeta(ctx, f.TopicID)
		if err != nil {
			return nil, err
		}
		if locked {
			return nil, response.Forbidden("error.forbidden").WithMsg("主题已锁定，禁止回复")
		}
		allowed, err := category.CanReply(ctx, s.db, actor, categoryID, super)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, response.Forbidden("error.forbidden").WithMsg("没有该分类的回复权限")
		}
		// 基础反垃圾：仅拦截新建，不追溯已有内容；关闭开关或查询失败时自动放行。
		if err := spam.CheckText("", f.Content); err != nil {
			return nil, err
		}
		if err := spam.CheckDuplicateReply(ctx, s.db, actor, f.TopicID, f.Content); err != nil {
			return nil, err
		}
		f.AuthorID = actor
		summary := excerpt(topicTitle+"："+strings.TrimSpace(f.Content), 120)
		var out *View
		var mentionIDs []idgen.ID
		var subscriptionRecipients []idgen.ID
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			m := Reply{}
			if err := f.apply(&m); err != nil {
				return err
			}
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
			v := toView(&m)
			out = &v
			if err := notification.Notify(ctx, tx, topicAuthor, m.AuthorID,
				notification.TypeReplyCreated, "收到新回复", summary,
				notification.SubjectReply, m.ID); err != nil {
				return err
			}
			if m.Status == "published" {
				ids, err := s.notifyMentions(ctx, tx, m.AuthorID, topicTitle, m.Content, m.ID)
				if err != nil {
					return err
				}
				mentionIDs = ids
				// 主题订阅者通知与回复同事务写入，返回收件人供提交后发邮件。
				ids, err = subscription.NotifyTopicReply(ctx, tx, m.TopicID, topicTitle, m.AuthorID, m.ID, summary)
				if err != nil {
					return err
				}
				subscriptionRecipients = ids
			}
			return SyncTopicStats(ctx, tx, m.TopicID)
		})
		// 事务提交后再入邮件队列，避免回滚事务发信；队列满/未配置 SMTP 时自动降级。
		if err == nil {
			if topicAuthor != actor {
				notification.EnqueueMail(ctx, notification.TypeReplyCreated, "收到新回复", summary, topicAuthor)
			}
			for _, uid := range mentionIDs {
				notification.EnqueueMail(ctx, notification.TypeMention, "有人提到了你", summary, uid)
			}
			for _, uid := range subscriptionRecipients {
				notification.EnqueueMail(ctx, notification.TypeSubscriptionReply, "订阅的主题有新回复", summary, uid)
			}
			if out != nil {
				webhook.Enqueue(ctx, "reply.created", map[string]any{
					"topicId": out.TopicID, "replyId": out.ID,
					"authorId": out.AuthorID, "excerpt": summary,
				})
			}
		}
		return out, err
	}
	cur, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !super && cur.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能编辑自己的回复")
	}
	f.AuthorID = cur.AuthorID
	f.TopicID = cur.TopicID
	f.ParentID = cur.ParentID
	// 更新前保存旧版本快照；快照失败只记录日志，不影响回复更新本身。
	next := *cur
	if err := f.apply(&next); err != nil {
		return nil, err
	}
	s.snapshotUpdate(ctx, cur, &next, actor)
	v, err := s.Save(ctx, id, f)
	if err != nil {
		return nil, err
	}
	if err := SyncTopicStats(ctx, s.db.WithContext(ctx), cur.TopicID); err != nil {
		return nil, err
	}
	return v, nil
}

// DeleteActor 仅允许作者本人或超管删除，并在同一事务内重算受影响主题的统计。
func (s *Service) DeleteActor(ctx context.Context, ids []idgen.ID, actor idgen.ID, super bool) error {
	if !super {
		var owned int64
		if err := s.db.WithContext(ctx).Model(&Reply{}).
			Where("id IN ? AND author_id = ?", ids64(ids), int64(actor)).Count(&owned).Error; err != nil {
			return err
		}
		if int(owned) != len(ids) {
			return response.Forbidden("error.forbidden").WithMsg("只能删除自己的回复")
		}
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var topicIDs []int64
		if err := tx.Model(&Reply{}).Where("id IN ?", ids64(ids)).Pluck("topic_id", &topicIDs).Error; err != nil {
			return err
		}
		raw := ids64(ids)
		if err := tx.Exec("DELETE FROM biz_revision WHERE target_type = ? AND target_id IN ?", "reply", raw).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM biz_reaction WHERE target_type = ? AND target_id IN ?", "reply", raw).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM biz_bookmark WHERE target_type = ? AND target_id IN ?", "reply", raw).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM biz_attachment WHERE reply_id IN ?", raw).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", raw).Delete(&Reply{}).Error; err != nil {
			return err
		}
		if err := notification.RemoveBySubject(ctx, tx, notification.SubjectReply, ids64(ids)); err != nil {
			return err
		}
		seen := map[int64]bool{}
		for _, tid := range topicIDs {
			if tid == 0 || seen[tid] {
				continue
			}
			seen[tid] = true
			if err := SyncTopicStats(ctx, tx, idgen.ID(tid)); err != nil {
				return err
			}
		}
		return nil
	})
}
