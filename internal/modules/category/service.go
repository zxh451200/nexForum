package category

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// Service 是 Category 的业务层：只经 gorm 参数化查询，租户隔离由 TenantModel 自动追加。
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

func toView(m *Category) View {
	return View{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Sort:        m.Sort,
		ParentID:    m.ParentID,
		Icon:        m.Icon,
		Color:       m.Color,
		IsPublic:    m.IsPublic,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// apply 把请求体写到模型上。
func (f Form) apply(m *Category) error {
	m.Name = strings.TrimSpace(f.Name)
	m.Description = f.Description
	m.ParentID = f.ParentID
	m.Icon = strings.TrimSpace(f.Icon)
	m.Color = strings.TrimSpace(f.Color)
	m.IsPublic = f.IsPublic
	return nil
}

func (s *Service) get(ctx context.Context, id idgen.ID) (*Category, error) {
	var m Category
	err := s.db.WithContext(ctx).First(&m, "id = ?", int64(id)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	return &m, err
}

// List 分页列表，支持关键字与筛选；按 sort、id 升序。
func (s *Service) List(ctx context.Context, q ListQuery) ([]View, int64, error) {
	base := s.db.WithContext(ctx).Model(&Category{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := likeArg(kw)
		base = base.Where("(name LIKE ? OR icon LIKE ? OR color LIKE ?)", like, like, like)
	}
	for col, v := range q.Filters {
		base = base.Where(col+" = ?", v)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Category
	err := base.Order("sort ASC, id ASC").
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
	var m Category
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
	if err := s.validateParent(ctx, id, m.ParentID); err != nil {
		return nil, err
	}
	db := s.db.WithContext(ctx)
	if id == 0 {
		var max int
		if err := db.Model(&Category{}).Select("COALESCE(MAX(sort), 0)").Scan(&max).Error; err != nil {
			return nil, err
		}
		m.Sort = max + 10
		if err := db.Create(&m).Error; err != nil {
			return nil, err
		}
	} else if err := db.Save(&m).Error; err != nil {
		return nil, err
	}
	v := toView(&m)
	return &v, nil
}

// Delete 删除（不存在的 ID 忽略）；有子分类时拒绝，避免出现悬空子树。
func (s *Service) Delete(ctx context.Context, ids []idgen.ID) error {
	var children int64
	if err := s.db.WithContext(ctx).Model(&Category{}).
		Where("parent_id IN ?", ids64(ids)).Count(&children).Error; err != nil {
		return err
	}
	if children > 0 {
		return response.Conflict("error.conflict").WithMsg("请先删除子分类")
	}
	raw := ids64(ids)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM biz_subscription WHERE target_type = ? AND target_id IN ?", "category", raw).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM biz_follow WHERE target_type = ? AND target_id IN ?", "category", raw).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", raw).Delete(&Category{}).Error
	})
}

// parentOf 返回分类的父 ID（0 表示根）。
func (s *Service) parentOf(ctx context.Context, id idgen.ID) (idgen.ID, error) {
	var p idgen.ID
	err := s.db.WithContext(ctx).Model(&Category{}).
		Select("parent_id").Where("id = ?", int64(id)).Scan(&p).Error
	return p, err
}

// wouldCycle 判断把 self 挂到 parent 下是否形成环；parentOf 用于向上回溯。
func wouldCycle(self, parent idgen.ID, parentOf func(idgen.ID) (idgen.ID, error)) (bool, error) {
	seen := map[idgen.ID]bool{}
	for cur := parent; cur != 0; {
		if cur == self {
			return true, nil
		}
		if seen[cur] {
			return false, nil
		}
		seen[cur] = true
		next, err := parentOf(cur)
		if err != nil {
			return false, err
		}
		cur = next
	}
	return false, nil
}

// validateParent 校验父分类：不能是自己、必须存在、不能形成环。
func (s *Service) validateParent(ctx context.Context, self, parent idgen.ID) error {
	if parent == 0 {
		return nil
	}
	if parent == self {
		return badReq("上级分类不能是自己")
	}
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&Category{}).
		Where("id = ?", int64(parent)).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt == 0 {
		return badReq("上级分类不存在")
	}
	cyclic, err := wouldCycle(self, parent, func(id idgen.ID) (idgen.ID, error) {
		return s.parentOf(ctx, id)
	})
	if err != nil {
		return err
	}
	if cyclic {
		return badReq("上级分类不能是自己的下级")
	}
	return nil
}

// Tree 返回当前租户的完整分类树。
func (s *Service) Tree(ctx context.Context) ([]Node, error) {
	var rows []Category
	if err := s.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return buildTree(rows), nil
}

// Sort 按提交的完整 id 顺序整组重排（sort = 序号 × 10），一个事务；
// 提交的 id 集合必须与库里完全一致，否则 409，避免两人同时拖动互相覆盖。
func (s *Service) Sort(ctx context.Context, ids []idgen.ID) error {
	changed := response.Conflict("error.conflict").WithMsg("列表已变化，请刷新")
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur []int64
		if err := tx.Model(&Category{}).Order("sort, id").Pluck("id", &cur).Error; err != nil {
			return err
		}
		want := make(map[int64]bool, len(ids))
		for _, id := range ids {
			want[int64(id)] = true
		}
		if len(cur) != len(ids) || len(want) != len(ids) {
			return changed
		}
		for _, c := range cur {
			if !want[c] {
				return changed
			}
		}
		for i, id := range ids {
			if err := tx.Model(&Category{}).Where("id = ?", int64(id)).Update("sort", (i+1)*10).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ensureCategory 校验分类存在且属于给定租户。权限矩阵查询统一显式带 tenant_id，
// 不依赖 GORM 租户插件对 Table 查询补条件。
func (s *Service) ensureCategory(ctx context.Context, tid, id idgen.ID) error {
	var ids []int64
	if err := s.db.WithContext(ctx).Table("category").
		Where("id = ? AND tenant_id = ?", int64(id), int64(tid)).
		Limit(1).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return response.NotFound("error.not_found")
	}
	return nil
}

// Permissions 返回分类的角色权限矩阵；没有配置时返回空数组（语义为默认全开）。
func (s *Service) Permissions(ctx context.Context, id idgen.ID) ([]PermissionItem, error) {
	tid, err := categoryTenant(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCategory(ctx, tid, id); err != nil {
		return nil, err
	}
	// 查询投影不带 tenant_id 字段，避免租户插件在 context 无租户时介入；
	// 租户条件由 SQL 显式给出。
	var rows []permissionRow
	if err := s.db.WithContext(ctx).Table("biz_category_permission").
		Select("role_id, can_read, can_post, can_reply, can_moderate").
		Where("tenant_id = ? AND category_id = ?", int64(tid), int64(id)).
		Order("role_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]PermissionItem, len(rows))
	for i, r := range rows {
		out[i] = PermissionItem{
			RoleID: r.RoleID, CanRead: r.CanRead, CanPost: r.CanPost,
			CanReply: r.CanReply, CanModerate: r.CanModerate,
		}
	}
	return out, nil
}

// SavePermissions 在一个事务内整组替换分类的角色权限矩阵：
// 角色必须存在且属于同一租户，分类必须存在；空 items 等价于清空矩阵（默认全开）。
func (s *Service) SavePermissions(ctx context.Context, id idgen.ID, f PermissionForm) ([]PermissionItem, error) {
	tid, err := categoryTenant(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCategory(ctx, tid, id); err != nil {
		return nil, err
	}
	seen := make(map[idgen.ID]bool, len(f.Items))
	items := make([]PermissionItem, 0, len(f.Items))
	roleIDs := make([]int64, 0, len(f.Items))
	for _, it := range f.Items {
		if it.RoleID == 0 {
			return nil, badReq("角色不能为空")
		}
		if seen[it.RoleID] {
			return nil, badReq("角色重复")
		}
		seen[it.RoleID] = true
		items = append(items, it)
		roleIDs = append(roleIDs, int64(it.RoleID))
	}
	if len(roleIDs) > 0 {
		var found []int64
		if err := s.db.WithContext(ctx).Table("sys_role").
			Where("tenant_id = ? AND id IN ?", int64(tid), roleIDs).Pluck("id", &found).Error; err != nil {
			return nil, err
		}
		if len(found) != len(roleIDs) {
			return nil, badReq("角色不存在")
		}
	}
	rows := make([]Permission, len(items))
	for i, it := range items {
		rows[i] = Permission{
			CategoryID: id, RoleID: it.RoleID, CanRead: it.CanRead,
			CanPost: it.CanPost, CanReply: it.CanReply, CanModerate: it.CanModerate,
		}
		rows[i].TenantID = tid
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM biz_category_permission WHERE tenant_id = ? AND category_id = ?",
			int64(tid), int64(id)).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(&rows).Error
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}
