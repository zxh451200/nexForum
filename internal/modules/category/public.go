package category

import (
	"context"

	"github.com/gin-gonic/gin"
)

// PublicTree 只返回公开分类组成的树（游客可用）。
func (s *Service) PublicTree(ctx context.Context) ([]Node, error) {
	var rows []Category
	if err := s.db.WithContext(ctx).
		Where("is_public = ?", true).
		Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return buildTree(rows), nil
}

// PublicTree GET /public/category/tree
func (h *Handler) PublicTree(c *gin.Context) {
	nodes, err := h.svc.PublicTree(c.Request.Context())
	respond(c, nodes, err)
}
