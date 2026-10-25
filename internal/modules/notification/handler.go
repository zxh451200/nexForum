package notification

import (
	"html"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Handler 是 HTTP 层，只做参数解析和响应。
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func paramID(c *gin.Context) (idgen.ID, bool) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return 0, false
	}
	return id, true
}

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// List GET /notifications
func (h *Handler) List(c *gin.Context) {
	page, size := response.ParsePage(c)
	filters := map[string]any{}
	switch c.Query("isRead") {
	case "1", "true":
		filters["is_read"] = true
	case "0", "false":
		filters["is_read"] = false
	}
	if v := c.Query("recipientId"); v != "" {
		id, err := idgen.Parse(v)
		if err != nil {
			response.Fail(c, response.BadRequest("error.bad_request"))
			return
		}
		filters["recipient_id"] = int64(id)
	}
	q := ListQuery{Keyword: strings.TrimSpace(c.Query("keyword")), Filters: filters, Page: page, PageSize: size}
	list, total, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Page(c, list, total, page, size)
}

// Get GET /notifications/:id
func (h *Handler) Get(c *gin.Context) {
	if id, ok := paramID(c); ok {
		v, err := h.svc.Get(c.Request.Context(), id)
		respond(c, v, err)
	}
}

func (h *Handler) save(c *gin.Context, id idgen.ID) {
	var f Form
	if !response.BindJSON(c, &f) {
		return
	}
	v, err := h.svc.Save(c.Request.Context(), id, f)
	respond(c, v, err)
}

// Create POST /notifications
func (h *Handler) Create(c *gin.Context) { h.save(c, 0) }

// Update PUT /notifications/:id
func (h *Handler) Update(c *gin.Context) {
	if id, ok := paramID(c); ok {
		h.save(c, id)
	}
}

// Delete DELETE /notifications/:id
func (h *Handler) Delete(c *gin.Context) {
	if id, ok := paramID(c); ok {
		respond(c, nil, h.svc.Delete(c.Request.Context(), []idgen.ID{id}))
	}
}

func parseIDs(list []string) ([]idgen.ID, bool) {
	var ids []idgen.ID
	for _, s := range list {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		id, err := idgen.Parse(s)
		if err != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// DeleteBatch DELETE /notifications?ids=1,2,3
func (h *Handler) DeleteBatch(c *gin.Context) {
	ids, ok := parseIDs(strings.Split(c.Query("ids"), ","))
	if !ok || len(ids) == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	respond(c, nil, h.svc.Delete(c.Request.Context(), ids))
}

// Unsubscribe 是邮件里的一键退订链接（GET /public/email/unsubscribe?token=）。
func (h *Handler) Unsubscribe(c *gin.Context) {
	ok, locale, err := h.svc.Unsubscribe(c.Request.Context(), c.Query("token"))
	if err != nil && !ok {
		h.unsubscribePage(c, localeOr(locale), false)
		return
	}
	h.unsubscribePage(c, locale, true)
}

func localeOr(locale string) string { return locale }

func (h *Handler) unsubscribePage(c *gin.Context, locale string, ok bool) {
	lang, dir := "en", "ltr"
	switch {
	case strings.HasPrefix(locale, "zh"):
		lang = "zh-CN"
	case strings.HasPrefix(locale, "ja"):
		lang = "ja"
	case strings.HasPrefix(locale, "ar"):
		lang, dir = "ar", "rtl"
	}
	var msg string
	if ok {
		switch lang {
		case "zh-CN":
			msg = "已退订该类邮件，你可以随时在「偏好设置」里重新开启。"
		case "ja":
			msg = "この種のメールの配信を停止しました。設定からいつでも再開できます。"
		case "ar":
			msg = "تم إلغاء الاشتراك في هذه الرسائل. يمكنك إعادة التفعيل من الإعدادات في أي وقت."
		default:
			msg = "You have unsubscribed from these emails. You can re-enable them in preferences at any time."
		}
	} else {
		switch lang {
		case "zh-CN":
			msg = "退订链接无效或已过期。"
		case "ja":
			msg = "配信停止リンクが無効か期限切れです。"
		case "ar":
			msg = "رابط إلغاء الاشتراك غير صالح أو منتهي الصلاحية."
		default:
			msg = "This unsubscribe link is invalid or expired."
		}
	}
	body := `<!doctype html><html lang="` + lang + `" dir="` + dir + `"><head><meta charset="utf-8"><title>` +
		html.EscapeString(msg) + `</title><style>body{font-family:system-ui,sans-serif;display:grid;place-items:center;min-height:100vh;margin:0;background:#0b0f19;color:#e5e7eb}main{max-width:34rem;padding:2rem;border:1px solid #334155;border-radius:12px}</style></head><body><main><h1>` +
		html.EscapeString(msg) + `</h1></main></body></html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(body))
}
