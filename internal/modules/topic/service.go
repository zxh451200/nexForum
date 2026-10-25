package topic

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/internal/langtag"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/internal/modules/org"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/semantic"
	"nexforum--git/internal/modules/subscription"
	"nexforum--git/internal/platform/search"
	"nexforum--git/internal/platform/spam"
	"nexforum--git/pkg/idgen"
)

// Service 是 Topic 的业务层：只经 gorm 参数化查询，租户隔离由 TenantModel 自动追加。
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

func toView(m *Topic) View {
	return View{
		ID:              m.ID,
		Title:           m.Title,
		CategoryID:      m.CategoryID,
		AuthorID:        m.AuthorID,
		OrganizationID:  m.OrganizationID,
		Content:         m.Content,
		ContentLang:     m.ContentLang,
		Status:          m.Status,
		IsPinned:        m.IsPinned,
		IsLocked:        m.IsLocked,
		Slug:            m.Slug,
		AcceptedReplyID: m.AcceptedReplyID,
		ReplyCount:      m.ReplyCount,
		LastReplyAt:     m.LastReplyAt,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// apply 把请求体写到模型上。
func (f Form) apply(m *Topic) error {
	m.Title = strings.TrimSpace(f.Title)
	m.CategoryID = f.CategoryID
	m.AuthorID = f.AuthorID
	m.OrganizationID = f.OrganizationID
	m.Content = f.Content
	lang, err := langtag.Normalize(f.ContentLang)
	if err != nil {
		return badReq("内容语言必须使用 BCP 47 格式（如 zh-Hans）")
	}
	m.ContentLang = lang
	m.Status = strings.TrimSpace(f.Status)
	m.IsPinned = f.IsPinned
	m.IsLocked = f.IsLocked
	return nil
}

func (s *Service) get(ctx context.Context, id idgen.ID) (*Topic, error) {
	var m Topic
	err := s.db.WithContext(ctx).First(&m, "id = ?", int64(id)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	return &m, err
}

// List 分页列表，支持关键字与筛选；按 id 倒序（新的在前）。
func (s *Service) List(ctx context.Context, q ListQuery) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Topic{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(title LIKE ? OR status LIKE ?)", like, like)
	}
	for col, v := range q.Filters {
		base = base.Where(col+" = ?", v)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Topic
	err := base.Order(orderClause(q.Order)).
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
	var m Topic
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
		if err := s.prepareCreate(ctx, db, &m); err != nil {
			return nil, err
		}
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
	raw := ids64(ids)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var replyIDs []int64
		if err := tx.Table("reply").Where("topic_id IN ?", raw).Pluck("id", &replyIDs).Error; err != nil {
			return err
		}
		type stmt struct {
			sql  string
			args []any
		}
		stmts := []stmt{
			{"DELETE FROM biz_revision WHERE target_type = ? AND target_id IN ?", []any{"topic", raw}},
			{"DELETE FROM biz_reaction WHERE target_type = ? AND target_id IN ?", []any{"topic", raw}},
			{"DELETE FROM biz_bookmark WHERE target_type = ? AND target_id IN ?", []any{"topic", raw}},
			{"DELETE FROM biz_follow WHERE target_type = ? AND target_id IN ?", []any{"topic", raw}},
			{"DELETE FROM biz_poll_vote WHERE poll_id IN (SELECT id FROM biz_poll WHERE topic_id IN ?)", []any{raw}},
			{"DELETE FROM biz_poll_option WHERE poll_id IN (SELECT id FROM biz_poll WHERE topic_id IN ?)", []any{raw}},
			{"DELETE FROM biz_poll WHERE topic_id IN ?", []any{raw}},
			{"DELETE FROM biz_attachment WHERE topic_id IN ?", []any{raw}},
			{"DELETE FROM biz_subscription WHERE target_type = ? AND target_id IN ?", []any{"topic", raw}},
			{"DELETE FROM biz_embedding WHERE target_type = ? AND target_id IN ?", []any{"topic", raw}},
			{"DELETE FROM notification WHERE subject_type = ? AND subject_id IN ?", []any{"topic", raw}},
			{"DELETE FROM reply WHERE topic_id IN ?", []any{raw}},
		}
		if len(replyIDs) > 0 {
			stmts = append(stmts,
				stmt{sql: "DELETE FROM biz_revision WHERE target_type = ? AND target_id IN ?", args: []any{"reply", replyIDs}},
				stmt{sql: "DELETE FROM biz_reaction WHERE target_type = ? AND target_id IN ?", args: []any{"reply", replyIDs}},
				stmt{sql: "DELETE FROM biz_bookmark WHERE target_type = ? AND target_id IN ?", args: []any{"reply", replyIDs}},
				stmt{sql: "DELETE FROM biz_attachment WHERE reply_id IN ?", args: []any{replyIDs}},
				stmt{sql: "DELETE FROM notification WHERE subject_type = ? AND subject_id IN ?", args: []any{"reply", replyIDs}},
			)
		}
		for _, st := range stmts {
			if err := tx.Exec(st.sql, st.args...).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("topic_id IN ?", raw).Delete(&Translation{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", raw).Delete(&Topic{}).Error
	})
}

// SaveActor 强制作者归属：新建时作者 = 当前用户；修改时仅作者本人或超管，
// 且普通用户不能改动置顶 / 锁定。
func (s *Service) SaveActor(ctx context.Context, id idgen.ID, f Form, actor idgen.ID, super bool) (*View, error) {
	if id == 0 {
		if f.CategoryID == 0 {
			return nil, badReq("请选择分类")
		}
		if f.OrganizationID != 0 && !super {
			ok, err := org.IsMember(ctx, s.db, f.OrganizationID, actor)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, response.Forbidden("error.forbidden").WithMsg("不是该组织成员，无法发布组织主题")
			}
		}
		if !super {
			ok, err := category.CanPost(ctx, s.db, actor, f.CategoryID, false)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, response.Forbidden("error.forbidden").WithMsg("没有该分类的发帖权限")
			}
		}
		// 基础反垃圾：仅拦截新建，不追溯已有内容；关闭开关或查询失败时自动放行。
		if err := spam.CheckText(f.Title, f.Content); err != nil {
			return nil, err
		}
		if err := spam.CheckDuplicateTopic(ctx, s.db, actor, f.Title, f.Content); err != nil {
			return nil, err
		}
		f.AuthorID = actor
		summary := excerpt(f.Title+"："+strings.TrimSpace(f.Content), 120)
		var out *View
		var subscriptionRecipients []idgen.ID
		// 主题创建与分类订阅通知同事务写入；提交后再入邮件队列，避免回滚后发信。
		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			m := Topic{}
			if err := f.apply(&m); err != nil {
				return err
			}
			if err := s.prepareCreate(ctx, tx, &m); err != nil {
				return err
			}
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
			v := toView(&m)
			out = &v
			// 草稿 / 隐藏主题不对外可见，不向分类订阅者广播。
			if m.Status == "published" {
				ids, err := subscription.NotifyCategoryTopic(ctx, tx, m.CategoryID, m.Title, m.ID, m.AuthorID, summary)
				if err != nil {
					return err
				}
				subscriptionRecipients = ids
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		for _, uid := range subscriptionRecipients {
			notification.EnqueueMail(ctx, notification.TypeSubscriptionTopic, "订阅的分类有新主题", summary, uid)
		}
		// 全文检索向量更新（提交后异步）
		if out != nil {
			go func() {
				_ = search.UpdateTopicVector(context.Background(), s.db, out.ID)
			}()
			semantic.EnqueueTopic(ctx, s.db, out.ID)
		}
		return out, nil
	}
	cur, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !super && cur.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能编辑自己的主题")
	}
	f.AuthorID = cur.AuthorID
	if !super {
		f.IsPinned, f.IsLocked = cur.IsPinned, cur.IsLocked
		if (f.OrganizationID != cur.OrganizationID || cur.OrganizationID != 0) && f.OrganizationID != 0 {
			ok, err := org.IsMember(ctx, s.db, f.OrganizationID, actor)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, response.Forbidden("error.forbidden").WithMsg("不是该组织成员")
			}
		}
	}
	// 更新前保存旧版本快照；快照失败只记录日志，不影响主题更新本身。
	next := *cur
	if err := f.apply(&next); err != nil {
		return nil, err
	}
	s.snapshotUpdate(ctx, cur, &next, actor)
	v, err := s.Save(ctx, id, f)
	if err != nil {
		return nil, err
	}
	go func() {
		_ = search.UpdateTopicVector(context.Background(), s.db, id)
	}()
	// 原文变更后，既有译文标记为过期（读取时还会按时间兜底判断）。
	if err := s.db.WithContext(ctx).Model(&Translation{}).
		Where("topic_id = ?", int64(id)).Update("status", translationOutdated).Error; err != nil {
		return nil, err
	}
	return v, nil
}

// AcceptAnswer 设置主题的最佳答案：仅主题作者或超管可操作，
// 且回复必须属于该主题并处于 published 状态。
func (s *Service) AcceptAnswer(ctx context.Context, topicID, replyID, actor idgen.ID, super bool) (*View, error) {
	m, err := s.get(ctx, topicID)
	if err != nil {
		return nil, err
	}
	if !super && m.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能采纳自己主题的回复")
	}
	if replyID == 0 {
		return nil, badReq("replyId 不能为空")
	}
	var r reply.Reply
	err = s.db.WithContext(ctx).Select("id, topic_id, status").
		Where("id = ?", int64(replyID)).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found").WithMsg("回复不存在或已删除")
	}
	if err != nil {
		return nil, err
	}
	if r.TopicID != topicID || r.Status != "published" {
		return nil, badReq("只能采纳该主题下已发布的回复")
	}
	// UpdateColumn 不刷新 updated_at：采纳答案不改变主题正文的更新时间。
	if err := s.db.WithContext(ctx).Model(&Topic{}).
		Where("id = ?", int64(topicID)).
		UpdateColumn("accepted_reply_id", int64(replyID)).Error; err != nil {
		return nil, err
	}
	return s.Get(ctx, topicID)
}

// ClearAcceptedAnswer 取消最佳答案：权限与 AcceptAnswer 一致。
func (s *Service) ClearAcceptedAnswer(ctx context.Context, topicID, actor idgen.ID, super bool) (*View, error) {
	m, err := s.get(ctx, topicID)
	if err != nil {
		return nil, err
	}
	if !super && m.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能取消自己主题的最佳答案")
	}
	if err := s.db.WithContext(ctx).Model(&Topic{}).
		Where("id = ?", int64(topicID)).
		UpdateColumn("accepted_reply_id", 0).Error; err != nil {
		return nil, err
	}
	return s.Get(ctx, topicID)
}

// DeleteActor 仅允许作者本人或超管删除；批量删除时任一不属己则整体拒绝。
func (s *Service) DeleteActor(ctx context.Context, ids []idgen.ID, actor idgen.ID, super bool) error {
	if !super {
		var owned int64
		if err := s.db.WithContext(ctx).Model(&Topic{}).
			Where("id IN ? AND author_id = ?", ids64(ids), int64(actor)).Count(&owned).Error; err != nil {
			return err
		}
		if int(owned) != len(ids) {
			return response.Forbidden("error.forbidden").WithMsg("只能删除自己的主题")
		}
	}
	return s.Delete(ctx, ids)
}

// excerpt 压缩空白并按 rune 截断，用于通知与邮件摘要。
func excerpt(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if max <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	return string(rs[:max]) + "…"
}
