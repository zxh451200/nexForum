package authguard

import (
	"html"
	"net/http"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func claims(c *gin.Context) (*auth.Claims, bool) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return nil, false
	}
	return cl, true
}

func (h *Handler) Status(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	v, err := h.svc.Status(c.Request.Context(), cl.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, v)
}

func (h *Handler) Setup(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	var body struct {
		Password string `json:"password" binding:"required,max=128"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	v, err := h.svc.Setup(c.Request.Context(), cl.UserID, cl.Username, body.Password)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, v)
}

func (h *Handler) Enable(c *gin.Context) {
	h.codeAction(c, func(id idgen.ID, code string) error {
		return h.svc.Enable(c.Request.Context(), id, code)
	})
}

func (h *Handler) Disable(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	var body struct {
		Code     string `json:"code" binding:"required"`
		Password string `json:"password" binding:"required,max=128"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	if err := h.svc.Disable(c.Request.Context(), cl.UserID, body.Code, body.Password); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) codeAction(c *gin.Context, fn func(idgen.ID, string) error) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	var body struct {
		Code string `json:"code" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	if err := fn(cl.UserID, body.Code); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// RecoveryStatus 返回剩余未使用的恢复码数量。
func (h *Handler) RecoveryStatus(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	n, err := h.svc.RecoveryRemaining(c.Request.Context(), cl.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"remaining": n})
}

// GenerateRecovery 校验当前动态验证码后整组替换恢复码，明文只返回这一次。
func (h *Handler) GenerateRecovery(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	var body struct {
		Code string `json:"code" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	codes, err := h.svc.GenerateRecoveryCodes(c.Request.Context(), cl.UserID, body.Code)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"codes": codes, "remaining": len(codes)})
}

func (h *Handler) Resend(c *gin.Context) {
	cl, ok := claims(c)
	if !ok {
		return
	}
	if err := h.svc.SendVerification(c.Request.Context(), cl.UserID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"sent": true})
}

// VerifyEmail 是邮件里的公开链接（GET /public/email/verify?token=）。
func (h *Handler) VerifyEmail(c *gin.Context) {
	ok, err := h.svc.VerifyEmail(c.Request.Context(), c.Query("token"))
	_ = err
	msg := "邮箱验证失败或链接已过期"
	if ok {
		msg = "邮箱验证成功，可以返回论坛继续使用"
	}
	htmlBody := `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>邮箱验证</title>
<style>body{font-family:system-ui,sans-serif;display:grid;place-items:center;min-height:100vh;margin:0;background:#0b0f19;color:#e5e7eb}main{max-width:32rem;padding:2rem;border:1px solid #334155;border-radius:12px}</style>
</head><body><main><h1>` + html.EscapeString(msg) + `</h1></main></body></html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlBody))
}
