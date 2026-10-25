package reply

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/revision"
	"nexforum--git/pkg/idgen"
)

// snapshotUpdate 在回复更新前保存上一版本；回复没有标题，标题按空串比较与记录。
// 快照写入失败只记日志，不阻断（也不回滚）回复更新。
func (s *Service) snapshotUpdate(ctx context.Context, cur, next *Reply, actor idgen.ID) {
	if !revision.Changed("", "", cur.Content, next.Content, cur.Status, next.Status) {
		return
	}
	err := revision.Record(ctx, s.db, revision.TargetReply, cur.ID, actor, "", cur.Content, cur.Status)
	if err != nil {
		s.log.Warn("reply: revision snapshot failed",
			zap.String("replyId", cur.ID.String()),
			zap.String("editorId", actor.String()),
			zap.Error(err))
	}
}

// Revisions 返回回复的编辑历史（最新在前，最多 100 条）；仅作者本人或超管可读。
func (s *Service) Revisions(ctx context.Context, id, actor idgen.ID, super bool) ([]revision.Item, error) {
	m, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !super && m.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能查看自己回复的编辑历史")
	}
	return revision.List(ctx, s.db, revision.TargetReply, id)
}

// Revisions GET /replies/:id/revisions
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
