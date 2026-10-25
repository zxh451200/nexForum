// Package attachment 提供主题/回复附件：上传（登录 + 限流）、公开下载、主题附件列表与删除。
// 文件存到 core/storage（本地目录或 S3 兼容存储），数据库只存元数据。
package attachment

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core"
	"nexforum--git/core/middleware"
	"nexforum--git/core/storage"
)

func init() { core.RegisterBuiltin(module{}) }

type module struct{}

func (module) Name() string { return "attachment" }

// Register 注册附件路由。POST /attachments 要求登录并按用户限流 30 次/分钟；
// 下载与公开列表挂在 d.Public（匿名可访问，是否放行由业务层按主题可见性判断）。
func (module) Register(r *gin.RouterGroup, d *core.Deps) {
	blobs, fellBack, err := newBlobStore(d.Config.Storage, d.Config.DataDir)
	if err != nil {
		d.Log.Error("attachment module disabled: storage init failed", zap.Error(err))
		return
	}
	if fellBack {
		d.Log.Warn("attachment: configured storage driver unusable, falling back to local directory",
			zap.String("driver", d.Config.Storage.Driver))
	}
	h := newHandler(d.DB, blobs, d.Log)

	// 孤儿附件清理：周期由环境变量控制，停止函数随服务关闭执行。
	stopCleaner := StartCleaner(d.DB, blobs, d.Log, resolveCleanInterval(os.Getenv(cleanIntervalEnv), d.Log))
	if d.OnClose != nil {
		d.OnClose(stopCleaner)
	}

	upload := middleware.RateLimit(d.Cache, d.Log, "attachment-upload", middleware.ByUser(), 30, time.Minute)
	r.POST("/attachments", upload, h.Upload)
	r.GET("/topics/:id/attachments", h.ListTopic)
	r.DELETE("/attachments/:id", h.Delete)

	d.Public.GET("/public/attachments/:id", h.Download)
	d.Public.GET("/public/topics/:id/attachments", h.PublicList)
}

// newBlobStore 优先使用 config.storage 的驱动；驱动不可用（未支持/配置缺失）时回退到
// <dataDir>/uploads/attachments 的本地目录，保证论坛在存储未配置好时仍能上传附件。
func newBlobStore(cfg storage.Config, dataDir string) (storage.Storage, bool, error) {
	root := filepath.Join(dataDir, "uploads", "attachments")
	st, err := storage.New(cfg, root)
	if err == nil {
		return st, false, nil
	}
	local, lerr := storage.NewLocal(root)
	if lerr != nil {
		return nil, false, fmt.Errorf("attachment: storage %q unavailable (%v), local fallback failed: %w", cfg.Driver, err, lerr)
	}
	return local, true, nil
}
