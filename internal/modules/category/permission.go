package category

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

// permissionAction 是分类权限矩阵里的四个动作，与四个 flag 列一一对应。
type permissionAction uint8

const (
	actionRead permissionAction = iota
	actionPost
	actionReply
	actionModerate
)

// permissionRow 是 biz_category_permission 的查询投影。
type permissionRow struct {
	RoleID      idgen.ID `gorm:"column:role_id"`
	CanRead     bool     `gorm:"column:can_read"`
	CanPost     bool     `gorm:"column:can_post"`
	CanReply    bool     `gorm:"column:can_reply"`
	CanModerate bool     `gorm:"column:can_moderate"`
}

func (p permissionRow) allows(action permissionAction) bool {
	switch action {
	case actionPost:
		return p.CanPost
	case actionReply:
		return p.CanReply
	case actionModerate:
		return p.CanModerate
	default:
		return p.CanRead
	}
}

// decide 是权限判定的纯函数：没有任何权限行时默认放行（兼容旧数据）；
// 有行时，actor 的任一角色命中该动作的 flag=true 即放行，否则拒绝。
func decide(rows []permissionRow, roleIDs []int64, action permissionAction) bool {
	if len(rows) == 0 {
		return true
	}
	if len(roleIDs) == 0 {
		return false
	}
	owned := make(map[int64]struct{}, len(roleIDs))
	for _, id := range roleIDs {
		owned[id] = struct{}{}
	}
	for _, row := range rows {
		if _, ok := owned[int64(row.RoleID)]; !ok {
			continue
		}
		if row.allows(action) {
			return true
		}
	}
	return false
}

// CanPost 判断 actor 是否可以在该分类发布主题；超管直接放行。
func CanPost(ctx context.Context, db *gorm.DB, actorID, categoryID idgen.ID, super bool) (bool, error) {
	return can(ctx, db, actorID, categoryID, super, actionPost)
}

// CanReply 判断 actor 是否可以在该分类回复主题；超管直接放行。
func CanReply(ctx context.Context, db *gorm.DB, actorID, categoryID idgen.ID, super bool) (bool, error) {
	return can(ctx, db, actorID, categoryID, super, actionReply)
}

// can 是 CanPost / CanReply 的公共实现。
// 查询统一走 Table(...) + 显式 tenant_id 条件：租户插件只对带 schema 的 Model 生效，
// 不能依赖它给 Table 查询补 tenant 条件。context 里没有租户时（后台任务），
// 用分类自身的 tenant_id 作为显式条件。
func can(ctx context.Context, db *gorm.DB, actorID, categoryID idgen.ID, super bool, action permissionAction) (bool, error) {
	if super {
		return true, nil
	}
	if categoryID == 0 { // 没有分类约束（旧调用方）按默认放行处理
		return true, nil
	}
	tid, err := categoryTenant(ctx, db, categoryID)
	if err != nil {
		return false, err
	}
	var rows []permissionRow
	err = db.WithContext(ctx).Table("biz_category_permission").
		Select("role_id, can_read, can_post, can_reply, can_moderate").
		Where("tenant_id = ? AND category_id = ?", int64(tid), int64(categoryID)).
		Find(&rows).Error
	if err != nil {
		return false, err
	}
	if len(rows) == 0 {
		return true, nil
	}
	var roleIDs []int64
	if err := db.WithContext(ctx).Table("sys_user_role").
		Where("user_id = ?", int64(actorID)).Pluck("role_id", &roleIDs).Error; err != nil {
		return false, err
	}
	return decide(rows, roleIDs, action), nil
}

// categoryTenant 优先使用 context 里的租户；没有时按分类 ID 读取其 tenant_id。
// 分类 ID 是雪花 ID，全局唯一，因此这条查询不需要（也无法）再套租户条件。
// 这里用 Row().Scan 而不是带 tenant_id 字段的结构体 Find：后者会让租户插件
// 在 context 无租户时直接报 ErrNoTenant，破坏后台任务场景。
func categoryTenant(ctx context.Context, db *gorm.DB, categoryID idgen.ID) (idgen.ID, error) {
	if tid, ok := tenant.From(ctx); ok && tid != 0 {
		return tid, nil
	}
	row := db.WithContext(ctx).Table("category").Select("tenant_id").
		Where("id = ?", int64(categoryID)).Row()
	var tid idgen.ID
	if err := row.Scan(&tid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, response.NotFound("error.not_found")
		}
		return 0, err
	}
	return tid, nil
}
