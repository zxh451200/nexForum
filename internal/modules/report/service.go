package report

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Service 是 Report 的业务层：只经 gorm 参数化查询，租户隔离由 TenantModel 自动追加。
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

func toView(m *Report) View {
	return View{
		ID:          m.ID,
		TargetType:  m.TargetType,
		TargetID:    m.TargetID,
		ReasonCode:  m.ReasonCode,
		ReasonText:  m.ReasonText,
		Status:      m.Status,
		ReporterID:  m.ReporterID,
		ResolvedBy:  m.ResolvedBy,
		Resolution:  m.Resolution,
		ActionTaken: m.ActionTaken,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// apply 把请求体写到模型上。
func (f Form) apply(m *Report) error {
	m.TargetType = strings.TrimSpace(f.TargetType)
	m.TargetID = f.TargetID
	m.ReasonCode = strings.TrimSpace(f.ReasonCode)
	m.ReasonText = f.ReasonText
	m.Status = strings.TrimSpace(f.Status)
	m.ReporterID = f.ReporterID
	m.ResolvedBy = f.ResolvedBy
	m.Resolution = f.Resolution
	return nil
}

func (s *Service) get(ctx context.Context, id idgen.ID) (*Report, error) {
	var m Report
	err := s.db.WithContext(ctx).First(&m, "id = ?", int64(id)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	return &m, err
}

// List 分页列表，支持关键字与筛选；按 id 倒序（新的在前）。
func (s *Service) List(ctx context.Context, q ListQuery) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Report{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(target_type LIKE ? OR reason_code LIKE ? OR status LIKE ?)", like, like, like)
	}
	for col, v := range q.Filters {
		base = base.Where(col+" = ?", v)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Report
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
	var m Report
	if id != 0 {
		cur, err := s.get(ctx, id)
		if err != nil {
			return nil, err
		}
		m = *cur
	}
	if err := f.apply(&m); err != nil {
		return nil, err
	}
	db := s.db.WithContext(ctx)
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
	raw := ids64(ids)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM biz_report_appeal WHERE report_id IN ?", raw).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", raw).Delete(&Report{}).Error
	})
}
