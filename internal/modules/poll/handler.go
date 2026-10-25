package poll

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func claims(c *gin.Context) (*auth.Claims, bool) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return nil, false
	}
	return cl, true
}

func paramID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// Create POST /topics/:id/poll
func (h *Handler) Create(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	topicID, ok := paramID(c)
	if !ok {
		return
	}
	var f CreateForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), cl.UserID, topicID, f, cl.Super)
	respond(c, v, err)
}

// Get GET /topics/:id/poll
func (h *Handler) Get(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	topicID, ok := paramID(c)
	if !ok {
		return
	}
	v, err := h.svc.GetByTopic(c.Request.Context(), topicID, cl.UserID)
	respond(c, v, err)
}

// PublicGet GET /public/topics/:id/poll
func (h *Handler) PublicGet(c *gin.Context) {
	topicID, ok := paramID(c)
	if !ok {
		return
	}
	if !h.svc.TopicPublic(c.Request.Context(), topicID) {
		response.Fail(c, response.NotFound("error.not_found"))
		return
	}
	v, err := h.svc.GetByTopic(c.Request.Context(), topicID, 0)
	respond(c, v, err)
}

// Vote POST /polls/:id/vote
func (h *Handler) Vote(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	pollID, ok := paramID(c)
	if !ok {
		return
	}
	var f VoteForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Vote(c.Request.Context(), cl.UserID, pollID, f)
	respond(c, v, err)
}

// Unvote DELETE /polls/:id/vote
func (h *Handler) Unvote(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	pollID, ok := paramID(c)
	if !ok {
		return
	}
	v, err := h.svc.Unvote(c.Request.Context(), cl.UserID, pollID)
	respond(c, v, err)
}
