package org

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

func claims(c *gin.Context) (idgen.ID, bool, bool) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return 0, false, false
	}
	return cl.UserID, cl.Super, true
}

func orgID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

// Create POST /orgs
func (h *Handler) Create(c *gin.Context) {
	me, _, ok := claims(c)
	if !ok {
		return
	}
	var f CreateForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), me, f)
	respond(c, v, err)
}

// Mine GET /orgs
func (h *Handler) Mine(c *gin.Context) {
	me, _, ok := claims(c)
	if !ok {
		return
	}
	list, err := h.svc.ListMine(c.Request.Context(), me)
	respond(c, list, err)
}

// Get GET /orgs/:id
func (h *Handler) Get(c *gin.Context) {
	me, super, ok := claims(c)
	if !ok {
		return
	}
	id, ok := orgID(c)
	if !ok {
		return
	}
	v, err := h.svc.Get(c.Request.Context(), me, id, super)
	respond(c, v, err)
}

// Update PUT /orgs/:id
func (h *Handler) Update(c *gin.Context) {
	me, super, ok := claims(c)
	if !ok {
		return
	}
	id, ok := orgID(c)
	if !ok {
		return
	}
	var f UpdateForm
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Update(c.Request.Context(), me, id, f, super)
	respond(c, v, err)
}

// Delete DELETE /orgs/:id
func (h *Handler) Delete(c *gin.Context) {
	me, super, ok := claims(c)
	if !ok {
		return
	}
	id, ok := orgID(c)
	if !ok {
		return
	}
	respond(c, nil, h.svc.Delete(c.Request.Context(), me, id, super))
}

// Members GET /orgs/:id/members
func (h *Handler) Members(c *gin.Context) {
	me, super, ok := claims(c)
	if !ok {
		return
	}
	id, ok := orgID(c)
	if !ok {
		return
	}
	list, err := h.svc.Members(c.Request.Context(), me, id, super)
	respond(c, list, err)
}

// AddMember POST /orgs/:id/members
func (h *Handler) AddMember(c *gin.Context) {
	me, super, ok := claims(c)
	if !ok {
		return
	}
	id, ok := orgID(c)
	if !ok {
		return
	}
	var f MemberForm
	if !response.BindJSON(c, &f) {
		return
	}
	respond(c, nil, h.svc.AddMember(c.Request.Context(), me, id, f, super))
}

// RemoveMember DELETE /orgs/:id/members/:userId
func (h *Handler) RemoveMember(c *gin.Context) {
	me, super, ok := claims(c)
	if !ok {
		return
	}
	id, ok := orgID(c)
	if !ok {
		return
	}
	target, err := idgen.Parse(c.Param("userId"))
	if err != nil || target == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	respond(c, nil, h.svc.RemoveMember(c.Request.Context(), me, id, target, super))
}
