package attachment

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/core/storage"
	"nexforum--git/pkg/idgen"
)

type handler struct {
	svc *service
	log *zap.Logger
}

func newHandler(db *gorm.DB, blobs storage.Storage, log *zap.Logger) *handler {
	if log == nil {
		log = zap.NewNop()
	}
	return &handler{svc: newService(db, blobs), log: log}
}

// Upload POST /attachments —— multipart：file + topicId 或 replyId（二选一）。
func (h *handler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, int64(maxUploadBytes)+(1<<20))
	fh, err := c.FormFile("file")
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			response.Fail(c, tooLarge())
			return
		}
		response.Fail(c, badRequest("请使用 multipart/form-data 上传 file 字段"))
		return
	}
	topicID, replyID, err := targetFromForm(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	f, err := fh.Open()
	if err != nil {
		h.log.Error("attachment: open multipart file failed", zap.Error(err))
		response.Fail(c, response.Internal())
		return
	}
	defer f.Close() //nolint:errcheck

	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	res, err := h.svc.Upload(c.Request.Context(), cl.UserID, cl.Super, UploadInput{
		FileName: fh.Filename,
		Size:     fh.Size,
		Body:     f,
		TopicID:  topicID,
		ReplyID:  replyID,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, res)
}

// Download GET /public/attachments/:id —— 匿名可用；带 Bearer 时由全局 ParseToken 解析出 claims。
func (h *handler) Download(c *gin.Context) {
	id, err := pathID(c.Param("id"))
	if err != nil {
		response.Fail(c, notFound())
		return
	}
	var viewer idgen.ID
	super := false
	if cl := auth.ClaimsFrom(c); cl != nil {
		viewer = cl.UserID
		super = cl.Super
	}
	a, err := h.svc.ForDownload(c.Request.Context(), id, viewer, super)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.serve(c, a)
}

// ListTopic GET /topics/:id/attachments —— 登录后查看主题（含回复）附件。
func (h *handler) ListTopic(c *gin.Context) {
	id, err := pathID(c.Param("id"))
	if err != nil {
		response.Fail(c, notFound())
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	list, err := h.svc.ListForTopic(c.Request.Context(), id, cl.UserID, cl.Super, false)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, list)
}

// PublicList GET /public/topics/:id/attachments —— 仅公开主题，否则 404。
func (h *handler) PublicList(c *gin.Context) {
	id, err := pathID(c.Param("id"))
	if err != nil {
		response.Fail(c, notFound())
		return
	}
	list, err := h.svc.ListForTopic(c.Request.Context(), id, 0, false, true)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, list)
}

// Delete DELETE /attachments/:id —— 上传者或超管。
func (h *handler) Delete(c *gin.Context) {
	id, err := pathID(c.Param("id"))
	if err != nil {
		response.Fail(c, notFound())
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id, cl.UserID, cl.Super); err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, nil)
}

// serve 以流式输出附件。本地存储用 http.ServeContent（自带 Range / If-Modified-Since），
// S3 等其他驱动把单段 Range 透传给存储并代理字节流，不暴露 bucket 地址。
func (h *handler) serve(c *gin.Context, a *Attachment) {
	ctx := c.Request.Context()
	hd := c.Writer.Header()
	mimeType := safeMime(a.Mime)
	hd.Set("Content-Type", mimeType)
	hd.Set("X-Content-Type-Options", "nosniff")
	// 同域下提供用户上传的内容：即使浏览器忽略下载头，也不让脚本执行。
	hd.Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:")
	hd.Set("Content-Disposition", contentDisposition(a.FileName))
	hd.Set("Cache-Control", "private, max-age=300")

	if op, ok := h.svc.blobs.(storage.Opener); ok {
		f, info, err := op.Open(ctx, a.StorageKey)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				response.Fail(c, notFound())
				return
			}
			h.log.Error("attachment: open object failed", zap.Error(err))
			response.Fail(c, response.Internal())
			return
		}
		defer f.Close() //nolint:errcheck
		http.ServeContent(c.Writer, c.Request, a.FileName, info.LastModified, f)
		return
	}

	var rng *storage.Range
	if raw := c.GetHeader("Range"); raw != "" {
		rng = parseRangeHeader(raw)
	}
	obj, err := h.svc.blobs.Get(ctx, a.StorageKey, rng)
	switch {
	case errors.Is(err, storage.ErrNotFound):
		response.Fail(c, notFound())
		return
	case errors.Is(err, storage.ErrRangeNotSatisfiable):
		hd.Set("Content-Range", "bytes */"+strconv.FormatInt(a.Size, 10))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		c.Writer.WriteHeaderNow()
		return
	case err != nil:
		h.log.Error("attachment: read object failed", zap.Error(err))
		response.Fail(c, response.Internal())
		return
	}
	defer obj.Body.Close() //nolint:errcheck

	hd.Set("Accept-Ranges", "bytes")
	if obj.Info.ETag != "" {
		hd.Set("ETag", `"`+obj.Info.ETag+`"`)
	}
	if !obj.Info.LastModified.IsZero() {
		hd.Set("Last-Modified", obj.Info.LastModified.UTC().Format(http.TimeFormat))
	}
	hd.Set("Content-Length", strconv.FormatInt(obj.Length, 10))
	status := http.StatusOK
	if obj.Partial {
		status = http.StatusPartialContent
		hd.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", obj.Start, obj.End, obj.Info.Size))
	}
	c.Status(status)
	if _, err := io.Copy(c.Writer, obj.Body); err != nil {
		h.log.Warn("attachment: stream object interrupted", zap.Error(err))
	}
}

// fail 统一处理业务错误；非 response.Error 只记录日志，对外只暴露 500。
func (h *handler) fail(c *gin.Context, err error) {
	var re *response.Error
	if !errors.As(err, &re) {
		h.log.Error("attachment: request failed", zap.Error(err))
	}
	response.Fail(c, err)
}

func targetFromForm(c *gin.Context) (idgen.ID, idgen.ID, error) {
	read := func(field string) (idgen.ID, error) {
		raw := strings.TrimSpace(c.PostForm(field))
		if raw == "" {
			return 0, nil
		}
		id, err := idgen.Parse(raw)
		if err != nil || id <= 0 {
			return 0, badRequest(field + " 不正确")
		}
		return id, nil
	}
	topicID, err := read("topicId")
	if err != nil {
		return 0, 0, err
	}
	replyID, err := read("replyId")
	if err != nil {
		return 0, 0, err
	}
	if (topicID == 0) == (replyID == 0) {
		return 0, 0, badRequest("请提供 topicId 或 replyId（二选一）")
	}
	return topicID, replyID, nil
}

func pathID(raw string) (idgen.ID, error) {
	id, err := idgen.Parse(strings.TrimSpace(raw))
	if err != nil || id <= 0 {
		return 0, notFound()
	}
	return id, nil
}
