package org

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
	tn "nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// RoleOf 返回用户在该组织的角色；非成员返回空串（供其它模块做可见性校验）。
func RoleOf(ctx context.Context, db *gorm.DB, orgID, userID idgen.ID) (string, error) {
	var role string
	err := db.WithContext(ctx).Model(&Member{}).
		Where("organization_id = ? AND user_id = ?", int64(orgID), int64(userID)).
		Pluck("role", &role).Error
	if err != nil {
		return "", err
	}
	return role, nil
}

// IsMember 判断是否为组织成员。
func IsMember(ctx context.Context, db *gorm.DB, orgID, userID idgen.ID) (bool, error) {
	role, err := RoleOf(ctx, db, orgID, userID)
	return role != "", err
}

func (s *Service) get(ctx context.Context, id idgen.ID) (*Organization, error) {
	var o Organization
	err := s.db.WithContext(ctx).Where("id = ?", int64(id)).Take(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *Service) memberCount(ctx context.Context, orgID idgen.ID) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&Member{}).
		Where("organization_id = ?", int64(orgID)).Count(&n).Error
	return n, err
}

func (s *Service) view(ctx context.Context, o *Organization, myRole string) (*OrgView, error) {
	n, err := s.memberCount(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	return &OrgView{
		ID: o.ID.String(), Name: o.Name, Slug: o.Slug, Description: o.Description,
		OwnerID: o.OwnerID.String(), MyRole: myRole, MemberCount: n, CreatedAt: o.CreatedAt,
	}, nil
}

// Create 创建组织：创建者成为 owner（同事务）。
func (s *Service) Create(ctx context.Context, me idgen.ID, f CreateForm) (*OrgView, error) {
	name := strings.TrimSpace(f.Name)
	if name == "" {
		return nil, badReq("组织名称不能为空")
	}
	slug := normalizeSlug(f.Slug)
	if slug == "" {
		slug = normalizeSlug(name)
	}
	if slug == "" {
		return nil, badReq("请提供合法的 slug（小写字母、数字、连字符）")
	}
	if err := validateSlug(slug); err != nil {
		return nil, err
	}
	var dup int64
	if err := s.db.WithContext(ctx).Model(&Organization{}).Where("slug = ?", slug).Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, response.Conflict("error.conflict").WithMsg("slug 已被占用")
	}
	o := &Organization{Name: name, Slug: slug, Description: strings.TrimSpace(f.Description), OwnerID: me}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(o).Error; err != nil {
			return err
		}
		return tx.Create(&Member{OrganizationID: o.ID, UserID: me, Role: RoleOwner}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.view(ctx, o, RoleOwner)
}

// ListMine 返回我加入的组织。
func (s *Service) ListMine(ctx context.Context, me idgen.ID) ([]OrgView, error) {
	var members []Member
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(me)).Find(&members).Error; err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return []OrgView{}, nil
	}
	roleByOrg := make(map[int64]string, len(members))
	ids := make([]int64, 0, len(members))
	for _, m := range members {
		roleByOrg[int64(m.OrganizationID)] = m.Role
		ids = append(ids, int64(m.OrganizationID))
	}
	var orgs []Organization
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Order("id DESC").Find(&orgs).Error; err != nil {
		return nil, err
	}
	out := make([]OrgView, 0, len(orgs))
	for i := range orgs {
		v, err := s.view(ctx, &orgs[i], roleByOrg[int64(orgs[i].ID)])
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, nil
}

// Get 成员或超管可查看。
func (s *Service) Get(ctx context.Context, me idgen.ID, id idgen.ID, super bool) (*OrgView, error) {
	o, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	role, err := RoleOf(ctx, s.db, id, me)
	if err != nil {
		return nil, err
	}
	if !super && role == "" {
		return nil, response.Forbidden("error.forbidden").WithMsg("不是组织成员")
	}
	return s.view(ctx, o, role)
}

// Update owner/admin（超管可）可改；slug 唯一。
func (s *Service) Update(ctx context.Context, me idgen.ID, id idgen.ID, f UpdateForm, super bool) (*OrgView, error) {
	o, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	role, err := RoleOf(ctx, s.db, id, me)
	if err != nil {
		return nil, err
	}
	if !canManage(role, super) {
		return nil, response.Forbidden("error.forbidden").WithMsg("需要组织管理员权限")
	}
	if f.Slug != nil {
		slug := normalizeSlug(*f.Slug)
		if err := validateSlug(slug); err != nil {
			return nil, err
		}
		var dup int64
		if err := s.db.WithContext(ctx).Model(&Organization{}).
			Where("slug = ? AND id <> ?", slug, int64(id)).Count(&dup).Error; err != nil {
			return nil, err
		}
		if dup > 0 {
			return nil, response.Conflict("error.conflict").WithMsg("slug 已被占用")
		}
		o.Slug = slug
	}
	if f.Name != nil {
		if strings.TrimSpace(*f.Name) == "" {
			return nil, badReq("组织名称不能为空")
		}
		o.Name = strings.TrimSpace(*f.Name)
	}
	if f.Description != nil {
		o.Description = strings.TrimSpace(*f.Description)
	}
	if err := s.db.WithContext(ctx).Save(o).Error; err != nil {
		return nil, err
	}
	return s.view(ctx, o, role)
}

// Delete owner 或超管；级联删除成员关系。
func (s *Service) Delete(ctx context.Context, me idgen.ID, id idgen.ID, super bool) error {
	o, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	role, err := RoleOf(ctx, s.db, id, me)
	if err != nil {
		return err
	}
	if !super && role != RoleOwner {
		return response.Forbidden("error.forbidden").WithMsg("只有所有者或超管可以删除组织")
	}
	_ = o
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("organization_id = ?", int64(id)).Delete(&Member{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", int64(id)).Delete(&Organization{}).Error
	})
}

// Members 成员或超管可查看。
func (s *Service) Members(ctx context.Context, me idgen.ID, id idgen.ID, super bool) ([]MemberView, error) {
	role, err := RoleOf(ctx, s.db, id, me)
	if err != nil {
		return nil, err
	}
	if !super && role == "" {
		return nil, response.Forbidden("error.forbidden").WithMsg("不是组织成员")
	}
	var rows []Member
	if err := s.db.WithContext(ctx).Where("organization_id = ?", int64(id)).
		Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]MemberView, len(rows))
	for i := range rows {
		out[i] = MemberView{UserID: rows[i].UserID.String(), Role: rows[i].Role, JoinedAt: rows[i].CreatedAt}
	}
	return out, nil
}

// AddMember owner/admin（超管可）添加成员；owner 角色仅 owner/超管可授予。
func (s *Service) AddMember(ctx context.Context, me idgen.ID, id idgen.ID, f MemberForm, super bool) error {
	uid, err := idgen.Parse(strings.TrimSpace(f.UserID))
	if err != nil || uid == 0 {
		return badReq("用户 ID 不正确")
	}
	role := strings.TrimSpace(f.Role)
	if role == "" {
		role = RoleMember
	}
	if !validRole(role) {
		return badReq("角色必须是 owner/admin/member")
	}
	actorRole, err := RoleOf(ctx, s.db, id, me)
	if err != nil {
		return err
	}
	if !canAssign(actorRole, super, role) {
		return response.Forbidden("error.forbidden").WithMsg("无权分配该角色")
	}
	tid, _ := tn.From(ctx)
	var n int64
	if err := s.db.WithContext(ctx).Table("sys_user").
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", int64(uid), int64(tid)).
		Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return badReq("用户不存在")
	}
	var exist Member
	err = s.db.WithContext(ctx).Where("organization_id = ? AND user_id = ?", int64(id), int64(uid)).Take(&exist).Error
	if err == nil {
		// 已存在：更新角色（同样受 canAssign 约束）
		return s.db.WithContext(ctx).Model(&Member{}).Where("id = ?", int64(exist.ID)).
			Update("role", role).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.db.WithContext(ctx).Create(&Member{OrganizationID: id, UserID: uid, Role: role}).Error
}

// RemoveMember owner/admin 可移除成员；不能移除 owner；非 owner 可自行退出。
func (s *Service) RemoveMember(ctx context.Context, me idgen.ID, id idgen.ID, target idgen.ID, super bool) error {
	actorRole, err := RoleOf(ctx, s.db, id, me)
	if err != nil {
		return err
	}
	var targetMember Member
	err = s.db.WithContext(ctx).Where("organization_id = ? AND user_id = ?", int64(id), int64(target)).
		Take(&targetMember).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.NotFound("error.not_found")
	}
	if err != nil {
		return err
	}
	self := me == target
	if targetMember.Role == RoleOwner {
		return response.Forbidden("error.forbidden").WithMsg("不能移除组织所有者")
	}
	if !super {
		if self {
			// 自行退出：允许（非 owner）
		} else if !canAssign(actorRole, false, targetMember.Role) {
			return response.Forbidden("error.forbidden").WithMsg("无权移除该成员")
		}
	}
	return s.db.WithContext(ctx).Where("id = ?", int64(targetMember.ID)).Delete(&Member{}).Error
}
