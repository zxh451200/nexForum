package digest

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core"
	"nexforum--git/core/response"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "digest" }

func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	svc := NewService(d.DB, d.Log)
	h := &Handler{svc: svc}
	d.Admin.POST("/digest/run", h.Run)

	if !enabled() || d.DB == nil {
		return
	}
	stop := make(chan struct{})
	var once sync.Once
	go loop(svc, d.Log, stop)
	if d.OnClose != nil {
		d.OnClose(func() { once.Do(func() { close(stop) }) })
	}
}

type Handler struct{ svc *Service }

func (h *Handler) Run(c *gin.Context) {
	n, err := h.svc.RunOnce(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"sent": n})
}

func enabled() bool {
	v := os.Getenv("NEXFORUM_DIGEST_ENABLED")
	return v == "" || (v != "0" && v != "false" && v != "off")
}

func targetHour() int {
	n, err := strconv.Atoi(os.Getenv("NEXFORUM_DIGEST_HOUR"))
	if err != nil || n < 0 || n > 23 {
		return 9
	}
	return n
}

func loop(svc *Service, log *zap.Logger, stop <-chan struct{}) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	last := ""
	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			day := now.Format("2006-01-02")
			if now.Hour() != targetHour() || last == day {
				continue
			}
			// 允许立即重复运行；同一天由 biz_digest_log 唯一索引兜底。
			last = day
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			n, err := svc.RunOnce(ctx)
			cancel()
			if err != nil {
				if log != nil {
					log.Warn("digest: scheduled run failed", zap.Error(err))
				}
			} else if log != nil {
				log.Info("digest: scheduled run done", zap.Int("sent", n))
			}
		}
	}
}
