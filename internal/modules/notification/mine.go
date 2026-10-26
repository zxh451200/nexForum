package notification

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Mine 返回当前用户自己的通知（超管也走这里，避免误读他人通知）。
func (s *Service) Mine(ctx context.Context, uid idgen.ID, page, size int, unreadOnly bool) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Notification{}).Where("recipient_id = ?", int64(uid))
	if unreadOnly {
		base = base.Where("is_read = ?", false)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Notification
	if err := base.Order("id DESC").
		Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]View, len(rows))
	for i := range rows {
		out[i] = toView(&rows[i])
	}
	return out, total, nil
}

// MarkRead 只允许标记自己的通知；非本人按“不存在”处理，避免泄露存在性。
func (s *Service) MarkRead(ctx context.Context, uid, id idgen.ID) error {
	res := s.db.WithContext(ctx).Model(&Notification{}).
		Where("id = ? AND recipient_id = ?", int64(id), int64(uid)).
		Update("is_read", true)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return response.NotFound("error.not_found")
	}
	return nil
}

// ReadAll 把当前用户全部未读通知标记为已读。
func (s *Service) ReadAll(ctx context.Context, uid idgen.ID) (int64, error) {
	res := s.db.WithContext(ctx).Model(&Notification{}).
		Where("recipient_id = ? AND is_read = ?", int64(uid), false).
		Update("is_read", true)
	return res.RowsAffected, res.Error
}

// Unread 返回未读数量。
func (s *Service) Unread(ctx context.Context, uid idgen.ID) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&Notification{}).
		Where("recipient_id = ? AND is_read = ?", int64(uid), false).
		Count(&n).Error
	return n, err
}

// Mine GET /notification/mine?page=&pageSize=&unread=1
func (h *Handler) Mine(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	page, size := response.ParsePage(c)
	list, total, err := h.svc.Mine(c.Request.Context(), cl.UserID, page, size, c.Query("unread") == "1")
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// Read POST /notification/:id/read
func (h *Handler) Read(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	respond(c, nil, h.svc.MarkRead(c.Request.Context(), cl.UserID, id))
}

// ReadAllHandler POST /notification/read-all
func (h *Handler) ReadAllHandler(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	n, err := h.svc.ReadAll(c.Request.Context(), cl.UserID)
	respond(c, gin.H{"updated": n}, err)
}

// UnreadCount GET /notification/unread-count
func (h *Handler) UnreadCount(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	n, err := h.svc.Unread(c.Request.Context(), cl.UserID)
	respond(c, gin.H{"count": n}, err)
}
