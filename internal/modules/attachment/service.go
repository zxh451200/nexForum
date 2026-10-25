package attachment

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/core/storage"
	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/org"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

func badRequest(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound() error { return response.NotFound("error.not_found") }

func forbidden(msg string) error { return response.Forbidden("error.forbidden").WithMsg(msg) }

func tooLarge() error {
	return response.New(413, "error.too_large").WithMsg("附件不能超过 10MB")
}

// view 是上传接口的返回结构（字段名与前端约定一致）。
type view struct {
	ID       idgen.ID `json:"id"`
	FileName string   `json:"fileName"`
	Mime     string   `json:"mime"`
	Size     int64    `json:"size"`
	URL      string   `json:"url"`
}

// meta 是附件列表的元数据。
type meta struct {
	ID         idgen.ID  `json:"id"`
	TopicID    idgen.ID  `json:"topicId"`
	ReplyID    idgen.ID  `json:"replyId"`
	UploaderID idgen.ID  `json:"uploaderId"`
	FileName   string    `json:"fileName"`
	Mime       string    `json:"mime"`
	Size       int64     `json:"size"`
	CreatedAt  time.Time `json:"createdAt"`
	URL        string    `json:"url"`
}

func toView(a *Attachment) *view {
	return &view{
		ID:       a.ID,
		FileName: a.FileName,
		Mime:     a.Mime,
		Size:     a.Size,
		URL:      publicDownloadURL(a.ID),
	}
}

func toMeta(a *Attachment) meta {
	return meta{
		ID:         a.ID,
		TopicID:    a.TopicID,
		ReplyID:    a.ReplyID,
		UploaderID: a.UploaderID,
		FileName:   a.FileName,
		Mime:       a.Mime,
		Size:       a.Size,
		CreatedAt:  a.CreatedAt,
		URL:        publicDownloadURL(a.ID),
	}
}

type service struct {
	db    *gorm.DB
	blobs storage.Storage
	now   func() time.Time
}

func newService(db *gorm.DB, blobs storage.Storage) *service {
	return &service{db: db, blobs: blobs, now: time.Now}
}

// UploadInput 是经过 HTTP 层解析后的上传请求。Body 需要可 Seek，
// 服务层先读 512 字节做内容嗅探，再回到起点写入存储。
type UploadInput struct {
	FileName string
	Size     int64
	Body     io.ReadSeeker
	TopicID  idgen.ID
	ReplyID  idgen.ID
}

func uploaderAllowed(topicID, replyID, topicAuthor, replyAuthor, me idgen.ID, super bool) error {
	switch {
	case topicID != 0 && replyID == 0:
		if !super && me != topicAuthor {
			return forbidden("只有主题作者或超级管理员可以上传附件")
		}
		return nil
	case replyID != 0 && topicID == 0:
		if !super && me != replyAuthor {
			return forbidden("只有回复作者或超级管理员可以上传附件")
		}
		return nil
	}
	return badRequest("请提供 topicId 或 replyId（二选一）")
}

// Upload 校验目标、权限、大小与真实类型，写入对象存储后落库。
// 存储键只含租户、日期、雪花 ID 与白名单扩展名，客户端文件名只作为 file_name 展示。
func (s *service) Upload(ctx context.Context, me idgen.ID, super bool, in UploadInput) (*view, error) {
	if (in.TopicID == 0) == (in.ReplyID == 0) {
		return nil, badRequest("请提供 topicId 或 replyId（二选一）")
	}
	if in.Size <= 0 {
		return nil, badRequest("不能上传空文件")
	}
	if in.Size > maxUploadBytes {
		return nil, tooLarge()
	}
	if in.Body == nil {
		return nil, badRequest("缺少上传文件")
	}

	name := sanitizeFileName(in.FileName)
	topicID := in.TopicID
	var replyAuthor idgen.ID
	if in.ReplyID != 0 {
		var r reply.Reply
		err := s.db.WithContext(ctx).
			Select("id", "topic_id", "author_id", "status").
			Where("id = ?", int64(in.ReplyID)).Take(&r).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, notFound()
		}
		if err != nil {
			return nil, err
		}
		if deletedStatus(r.Status) {
			return nil, notFound()
		}
		topicID = r.TopicID
		replyAuthor = r.AuthorID
	}
	t, err := s.loadTopic(ctx, topicID)
	if err != nil {
		return nil, err
	}
	if err := uploaderAllowed(in.TopicID, in.ReplyID, t.AuthorID, replyAuthor, me, super); err != nil {
		return nil, err
	}

	head := make([]byte, sniffLen)
	n, err := io.ReadFull(in.Body, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	mimeType, ext, err := validateUpload(name, head[:n])
	if err != nil {
		return nil, badRequest(err.Error())
	}
	if _, err := in.Body.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("attachment: rewind upload: %w", err)
	}

	tid, ok := tenant.From(ctx)
	if !ok || tid <= 0 {
		return nil, errors.New("attachment: tenant missing from context")
	}
	id, err := idgen.Next()
	if err != nil {
		return nil, err
	}
	key, err := buildStorageKey(tid, id, ext, s.now())
	if err != nil {
		return nil, err
	}
	if s.blobs == nil {
		return nil, errors.New("attachment: storage is not configured")
	}
	opt := storage.PutOptions{
		ContentType:        mimeType,
		ContentDisposition: contentDisposition(name),
	}
	if err := s.blobs.Put(ctx, key, in.Body, in.Size, opt); err != nil {
		return nil, fmt.Errorf("attachment: put object: %w", err)
	}

	a := &Attachment{
		TopicID:    topicID,
		ReplyID:    in.ReplyID,
		UploaderID: me,
		FileName:   name,
		Mime:       mimeType,
		Size:       in.Size,
		StorageKey: key,
	}
	a.ID = id
	a.TenantID = tid
	if err := s.db.WithContext(ctx).Create(a).Error; err != nil {
		// 落库失败就清掉刚写入的对象，避免孤儿文件；清理失败只记录在调用方日志里。
		_ = s.blobs.Delete(context.WithoutCancel(ctx), key)
		return nil, err
	}
	return toView(a), nil
}

// ForDownload 返回可下载的附件；不存在、主题不可见、分类不可见统一返回 404，
// 不向匿名/越权访问者泄露私有资源是否存在。
func (s *service) ForDownload(ctx context.Context, id, viewer idgen.ID, super bool) (*Attachment, error) {
	var a Attachment
	err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Take(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound()
	}
	if err != nil {
		return nil, err
	}
	t, err := s.loadTopic(ctx, a.TopicID)
	if err != nil {
		return nil, err
	}
	ok, err := s.canView(ctx, t, viewer, super)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, notFound()
	}
	return &a, nil
}

// ListForTopic 返回主题（含回复）的附件元数据。publicOnly 为 true 时只允许公开主题。
func (s *service) ListForTopic(ctx context.Context, topicID, viewer idgen.ID, super, publicOnly bool) ([]meta, error) {
	t, err := s.loadTopic(ctx, topicID)
	if err != nil {
		return nil, err
	}
	if publicOnly {
		pub, err := s.categoryPublic(ctx, t.CategoryID)
		if err != nil {
			return nil, err
		}
		v := topicVisibility{Status: t.Status, OrganizationID: t.OrganizationID, CategoryPublic: pub}
		if !v.public() {
			return nil, notFound()
		}
	} else {
		ok, err := s.canView(ctx, t, viewer, super)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, notFound()
		}
	}
	rows, err := ListByTopic(ctx, s.db, topicID)
	if err != nil {
		return nil, err
	}
	out := make([]meta, 0, len(rows))
	for i := range rows {
		out = append(out, toMeta(&rows[i]))
	}
	return out, nil
}

// Delete 删除存储对象与数据库行；仅上传者或超管可删。
func (s *service) Delete(ctx context.Context, id, me idgen.ID, super bool) error {
	var a Attachment
	err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Take(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return notFound()
	}
	if err != nil {
		return err
	}
	if !super && a.UploaderID != me {
		return forbidden("只有上传者或超级管理员可以删除附件")
	}
	if err := validateStorageKey(a.StorageKey); err != nil {
		return fmt.Errorf("attachment: invalid storage key: %w", err)
	}
	if s.blobs == nil {
		return errors.New("attachment: storage is not configured")
	}
	if err := s.blobs.Delete(ctx, a.StorageKey); err != nil {
		return fmt.Errorf("attachment: delete object: %w", err)
	}
	if err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Delete(&Attachment{}).Error; err != nil {
		return err
	}
	return nil
}

// ListByTopic 读取某主题的全部附件（含回复附件），按 id 升序；租户范围由模型自动追加。
// 供 publicportal 的服务端 HTML 直接复用。
func ListByTopic(ctx context.Context, db *gorm.DB, topicID idgen.ID) ([]Attachment, error) {
	if db == nil || topicID <= 0 {
		return nil, nil
	}
	var rows []Attachment
	err := db.WithContext(ctx).Where("topic_id = ?", int64(topicID)).Order("id ASC").Find(&rows).Error
	return rows, err
}

func (s *service) loadTopic(ctx context.Context, id idgen.ID) (*topic.Topic, error) {
	if id <= 0 {
		return nil, notFound()
	}
	var t topic.Topic
	err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound()
	}
	if err != nil {
		return nil, err
	}
	if deletedStatus(t.Status) {
		return nil, notFound()
	}
	return &t, nil
}

func (s *service) categoryPublic(ctx context.Context, categoryID idgen.ID) (bool, error) {
	if categoryID <= 0 {
		return false, nil
	}
	var n int64
	err := s.db.WithContext(ctx).Model(&category.Category{}).
		Where("id = ? AND is_public = ?", int64(categoryID), true).
		Count(&n).Error
	return n > 0, err
}

// canView 先算主题可见性；只有非公开主题才查组织角色，避免多余查询。
func (s *service) canView(ctx context.Context, t *topic.Topic, viewer idgen.ID, super bool) (bool, error) {
	pub, err := s.categoryPublic(ctx, t.CategoryID)
	if err != nil {
		return false, err
	}
	v := topicVisibility{Status: t.Status, OrganizationID: t.OrganizationID, CategoryPublic: pub}
	if v.public() {
		return true, nil
	}
	role := ""
	if viewer != 0 && !super && viewer != t.AuthorID && t.OrganizationID != 0 {
		role, err = org.RoleOf(ctx, s.db, t.OrganizationID, viewer)
		if err != nil {
			return false, err
		}
	}
	return canViewTopic(v, t.AuthorID, viewer, super, role), nil
}
