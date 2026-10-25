package wiki

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Service 是 Wiki 的业务层：只经 gorm 参数化查询，租户隔离由 TenantModel 自动追加。
type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func ids64(ids []idgen.ID) []int64 {
	out := make([]int64, len(ids))
	for i, v := range ids {
		out[i] = int64(v)
	}
	return out
}

func toView(m *Wiki) View {
	return View{
		ID:         m.ID,
		Title:      m.Title,
		Slug:       m.Slug,
		CategoryID: m.CategoryID,
		Content:    m.Content,
		Status:     m.Status,
		Version:    m.Version,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

// apply 把请求体写到模型上。
func (f Form) apply(m *Wiki) error {
	m.Title = strings.TrimSpace(f.Title)
	m.Slug = strings.TrimSpace(f.Slug)
	m.CategoryID = f.CategoryID
	m.Content = f.Content
	m.Status = strings.TrimSpace(f.Status)
	m.Version = f.Version
	return nil
}

func (s *Service) get(ctx context.Context, id idgen.ID) (*Wiki, error) {
	var m Wiki
	err := s.db.WithContext(ctx).First(&m, "id = ?", int64(id)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	return &m, err
}

// List 分页列表，支持关键字与筛选；按 id 倒序（新的在前）。
func (s *Service) List(ctx context.Context, q ListQuery) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Wiki{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(title LIKE ? OR slug LIKE ? OR status LIKE ?)", like, like, like)
	}
	for col, v := range q.Filters {
		base = base.Where(col+" = ?", v)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Wiki
	err := base.Order("id DESC").
		Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]View, len(rows))
	for i := range rows {
		out[i] = toView(&rows[i])
	}
	return out, total, nil
}

// Get 返回详情。
func (s *Service) Get(ctx context.Context, id idgen.ID) (*View, error) {
	m, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	v := toView(m)
	return &v, nil
}

// Save 新增（id 为 0）或修改。
func (s *Service) Save(ctx context.Context, id idgen.ID, f Form) (*View, error) {
	var m Wiki
	prevVersion := 0
	if id != 0 {
		cur, err := s.get(ctx, id)
		if err != nil {
			return nil, err
		}
		m = *cur
		prevVersion = m.Version
	}
	if err := f.apply(&m); err != nil {
		return nil, err
	}

	slug := normalizeSlug(f.Slug)
	if slug == "" {
		slug = normalizeSlug(f.Title)
	}
	if slug == "" {
		slug = fallbackSlug(f.Title)
	}
	if err := validateSlug(slug); err != nil {
		return nil, err
	}
	m.Slug = slug

	status := strings.TrimSpace(f.Status)
	if status == "" {
		status = "draft"
	}
	if !validStatus(status) {
		return nil, badReq("状态必须是 draft、published 或 hidden")
	}
	m.Status = status

	if id != 0 {
		m.Version = prevVersion + 1 // 版本由服务端递增，忽略客户端传入值
	} else {
		m.Version = 1
	}

	db := s.db.WithContext(ctx)
	var dup int64
	if err := db.Model(&Wiki{}).Where("slug = ? AND id <> ?", slug, int64(id)).Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, response.Conflict("error.conflict").WithMsg("slug 已被占用")
	}
	if id == 0 {
		if err := db.Create(&m).Error; err != nil {
			return nil, err
		}
	} else if err := db.Save(&m).Error; err != nil {
		return nil, err
	}
	v := toView(&m)
	return &v, nil
}

// Delete 删除（不存在的 ID 忽略）。
func (s *Service) Delete(ctx context.Context, ids []idgen.ID) error {
	return s.db.WithContext(ctx).Where("id IN ?", ids64(ids)).Delete(&Wiki{}).Error
}
