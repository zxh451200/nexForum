package topic

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/revision"
	"nexforum--git/pkg/idgen"
)

// snapshotUpdate 在主题更新前保存上一版本；字段无变化时不记录。
// 快照写入失败只记日志，不阻断（也不回滚）主题更新。
func (s *Service) snapshotUpdate(ctx context.Context, cur, next *Topic, actor idgen.ID) {
	if !revision.Changed(cur.Title, next.Title, cur.Content, next.Content, cur.Status, next.Status) {
		return
	}
	err := revision.Record(ctx, s.db, revision.TargetTopic, cur.ID, actor, cur.Title, cur.Content, cur.Status)
	if err != nil {
		s.log.Warn("topic: revision snapshot failed",
			zap.String("topicId", cur.ID.String()),
			zap.String("editorId", actor.String()),
			zap.Error(err))
	}
}

// Revisions 返回主题的编辑历史（最新在前，最多 100 条）；仅作者本人或超管可读。
func (s *Service) Revisions(ctx context.Context, id, actor idgen.ID, super bool) ([]revision.Item, error) {
	m, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !super && m.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能查看自己主题的编辑历史")
	}
	return revision.List(ctx, s.db, revision.TargetTopic, id)
}

// Revisions GET /topics/:id/revisions
func (h *Handler) Revisions(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	items, err := h.svc.Revisions(c.Request.Context(), id, cl.UserID, cl.Super)
	respond(c, items, err)
}
