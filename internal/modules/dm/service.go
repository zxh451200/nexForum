package dm

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	tn "nexforum--git/core/tenant"
	"nexforum--git/internal/modules/block"
	"nexforum--git/internal/modules/notification"
	"nexforum--git/pkg/idgen"
)

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) member(ctx context.Context, convID, uid idgen.ID) (*Member, error) {
	var m Member
	err := s.db.WithContext(ctx).
		Where("conversation_id = ? AND user_id = ?", int64(convID), int64(uid)).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Service) validUsers(ctx context.Context, ids []int64) (map[int64]bool, error) {
	out := map[int64]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	tid, _ := tn.From(ctx)
	var found []int64
	err := s.db.WithContext(ctx).Table("sys_user").
		Where("tenant_id = ? AND deleted_at IS NULL", int64(tid)).
		Where("id IN ?", ids).Pluck("id", &found).Error
	if err != nil {
		return nil, err
	}
	for _, id := range found {
		out[id] = true
	}
	return out, nil
}

func (s *Service) findDirect(ctx context.Context, me, other idgen.ID) (*Conversation, error) {
	var conv Conversation
	sub := func(uid idgen.ID) *gorm.DB {
		return s.db.Table("dm_member").Select("conversation_id").Where("user_id = ?", int64(uid))
	}
	err := s.db.WithContext(ctx).Model(&Conversation{}).
		Where("kind = ?", directKind).
		Where("id IN (?)", sub(me)).
		Where("id IN (?)", sub(other)).
		Take(&conv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &conv, err
}

// Create 新建会话；direct 时若已存在同一对用户则直接返回旧会话。
func (s *Service) Create(ctx context.Context, me idgen.ID, f CreateForm) (*ConversationView, error) {
	raw := make([]int64, 0, len(f.UserIDs))
	for _, s := range f.UserIDs {
		id, err := idgen.Parse(strings.TrimSpace(s))
		if err != nil || id == 0 {
			return nil, badRequest("用户 ID 不正确")
		}
		if id != me {
			raw = append(raw, int64(id))
		}
	}
	others := dedupeIDs(raw)
	if len(others) == 0 {
		return nil, badRequest("请选择至少一位会话成员")
	}
	if len(others) > maxGroupSize {
		return nil, badRequest("群组人数超过上限")
	}
	valid, err := s.validUsers(ctx, others)
	if err != nil {
		return nil, err
	}
	for _, id := range others {
		if !valid[id] {
			return nil, badRequest("包含不存在的用户")
		}
	}
	kind := directKind
	if len(others) > 1 {
		kind = groupKind
	}
	title := strings.TrimSpace(f.Title)
	if kind == groupKind && title == "" {
		return nil, badRequest("群组需要标题")
	}
	if kind == directKind {
		blocked, err := block.BlockedIDs(ctx, s.db, me)
		if err != nil {
			return nil, err
		}
		if blocked[idgen.ID(others[0])] {
			return nil, badRequest("已屏蔽该用户，无法发起私聊")
		}
		if existing, err := s.findDirect(ctx, me, idgen.ID(others[0])); err != nil {
			return nil, err
		} else if existing != nil {
			return s.view(ctx, existing, me)
		}
	}

	conv := &Conversation{Kind: kind, Title: title, CreatedBy: me}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(conv).Error; err != nil {
			return err
		}
		members := append([]int64{int64(me)}, others...)
		for _, uid := range dedupeIDs(members) {
			m := &Member{ConversationID: conv.ID, UserID: idgen.ID(uid)}
			if err := tx.Create(m).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.view(ctx, conv, me)
}

func (s *Service) memberIDs(ctx context.Context, convID idgen.ID) ([]string, error) {
	var ids []int64
	if err := s.db.WithContext(ctx).Model(&Member{}).
		Where("conversation_id = ?", int64(convID)).Pluck("user_id", &ids).Error; err != nil {
		return nil, err
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = idgen.ID(id).String()
	}
	return out, nil
}

func (s *Service) lastMessage(ctx context.Context, convID idgen.ID) (*Message, error) {
	var m Message
	err := s.db.WithContext(ctx).Where("conversation_id = ?", int64(convID)).
		Order("id DESC").Limit(1).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func toMessageView(m *Message) *MessageView {
	if m == nil {
		return nil
	}
	return &MessageView{
		ID: m.ID.String(), ConversationID: m.ConversationID.String(),
		SenderID: m.SenderID.String(), Content: m.Content, CreatedAt: m.CreatedAt,
	}
}

func (s *Service) unread(ctx context.Context, convID, me idgen.ID, lastRead *time.Time) (int64, error) {
	q := s.db.WithContext(ctx).Model(&Message{}).
		Where("conversation_id = ? AND sender_id <> ?", int64(convID), int64(me))
	if lastRead != nil {
		q = q.Where("created_at > ?", *lastRead)
	}
	var n int64
	err := q.Count(&n).Error
	return n, err
}

func (s *Service) view(ctx context.Context, conv *Conversation, me idgen.ID) (*ConversationView, error) {
	mem, err := s.member(ctx, conv.ID, me)
	if err != nil {
		return nil, err
	}
	members, err := s.memberIDs(ctx, conv.ID)
	if err != nil {
		return nil, err
	}
	last, err := s.lastMessage(ctx, conv.ID)
	if err != nil {
		return nil, err
	}
	unread, err := s.unread(ctx, conv.ID, me, mem.LastReadAt)
	if err != nil {
		return nil, err
	}
	return &ConversationView{
		ID: conv.ID.String(), Kind: conv.Kind, Title: conv.Title,
		MemberIDs: members, Unread: unread, LastMessage: toMessageView(last),
		UpdatedAt: conv.UpdatedAt,
	}, nil
}

// List 返回我的会话（按最后消息时间倒序，最多 50）。
func (s *Service) List(ctx context.Context, me idgen.ID) ([]ConversationView, error) {
	var convIDs []int64
	if err := s.db.WithContext(ctx).Model(&Member{}).
		Where("user_id = ?", int64(me)).Pluck("conversation_id", &convIDs).Error; err != nil {
		return nil, err
	}
	if len(convIDs) == 0 {
		return []ConversationView{}, nil
	}
	var convs []Conversation
	if err := s.db.WithContext(ctx).Where("id IN ?", convIDs).
		Order("COALESCE(last_message_at, updated_at) DESC").Limit(50).Find(&convs).Error; err != nil {
		return nil, err
	}
	out := make([]ConversationView, 0, len(convs))
	for i := range convs {
		v, err := s.view(ctx, &convs[i], me)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, nil
}

// Messages 返回会话消息（按 id 倒序，beforeID 用于向上翻页）。
func (s *Service) Messages(ctx context.Context, me, convID, beforeID idgen.ID, limit int) ([]MessageView, error) {
	if _, err := s.member(ctx, convID, me); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	q := s.db.WithContext(ctx).Where("conversation_id = ?", int64(convID))
	if beforeID != 0 {
		q = q.Where("id < ?", int64(beforeID))
	}
	var rows []Message
	if err := q.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]MessageView, len(rows))
	for i := range rows {
		out[i] = *toMessageView(&rows[i])
	}
	return out, nil
}

// Send 发送消息：写消息 + 更新会话时间 + 给其他成员写站内通知（同事务）。
func (s *Service) Send(ctx context.Context, me, convID idgen.ID, content string) (*MessageView, error) {
	if _, err := s.member(ctx, convID, me); err != nil {
		return nil, err
	}
	body, err := validateContent(content)
	if err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg(err.Error())
	}
	var members []int64
	if err := s.db.WithContext(ctx).Model(&Member{}).
		Where("conversation_id = ?", int64(convID)).Pluck("user_id", &members).Error; err != nil {
		return nil, err
	}
	blocked, err := block.BlockedIDs(ctx, s.db, me)
	if err != nil {
		return nil, err
	}
	for _, uid := range members {
		if idgen.ID(uid) != me && blocked[idgen.ID(uid)] {
			return nil, response.Forbidden("error.forbidden").WithMsg("会话中包含已屏蔽用户，无法发送")
		}
	}
	var msg Message
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		msg = Message{ConversationID: convID, SenderID: me, Content: body}
		if err := tx.Create(&msg).Error; err != nil {
			return err
		}
		if err := tx.Model(&Conversation{}).Where("id = ?", int64(convID)).
			Update("last_message_at", time.Now().UTC()).Error; err != nil {
			return err
		}
		for _, uid := range members {
			if idgen.ID(uid) == me {
				continue
			}
			if err := notification.Notify(ctx, tx, idgen.ID(uid), me,
				notification.TypeDM, "新私信", trimSummary(body),
				notification.SubjectConversation, convID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return toMessageView(&msg), nil
}

// MarkRead 更新我的已读时间。
func (s *Service) MarkRead(ctx context.Context, me, convID idgen.ID) error {
	if _, err := s.member(ctx, convID, me); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&Member{}).
		Where("conversation_id = ? AND user_id = ?", int64(convID), int64(me)).
		Update("last_read_at", time.Now().UTC()).Error
}

func trimSummary(s string) string {
	rs := []rune(s)
	if len(rs) > 120 {
		return string(rs[:120]) + "…"
	}
	return s
}
