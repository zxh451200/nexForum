package notification

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
)

// Stream GET /notification/stream：SSE 推送当前用户未读数（每 5 秒），供前端 fetch 流读取。
func (h *Handler) Stream(c *gin.Context) {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		response.Fail(c, response.Internal())
		return
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	tick := 0
	send := func() bool {
		n, err := h.svc.Unread(c.Request.Context(), cl.UserID)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(c.Writer, "event: unread\ndata: {\"count\":%d}\n\n", n); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	if !send() {
		return
	}
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-ticker.C:
			tick++
			if tick%3 == 0 {
				if _, err := fmt.Fprint(c.Writer, ": ping\n\n"); err != nil {
					return
				}
				flusher.Flush()
			}
			if !send() {
				return
			}
		}
	}
}
