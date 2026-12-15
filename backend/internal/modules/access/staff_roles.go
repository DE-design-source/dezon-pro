package access

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhóm quyền phòng ban = vai trò tự tạo cấp Nhân viên: Dezon Pro (super) đặt một lần, dùng chung mọi công ty. Quản trị công ty chỉ đọc
// danh sách tên (GET /access/staff-roles) và xếp nhân viên của mình vào (users.SetDepartmentRole), không thấy / không sửa được bộ quyền.

const msgStaffRoleExceed = "Nhóm quyền này có quyền vượt quá quyền của bạn: "

// staffRoleWithin: quyền của vai trò r trong trần công ty ct không vượt quyền have của người xếp.
func staffRoleWithin(r *omap.Map, ceil, have Set) error {
	return exceed(msgStaffRoleExceed, intersect(ceil, expand(r.Val("quyen"))), have)
}

// staffRoleScope: trần công ty + quyền thực của quản trị công ty a; super -> all = true (không kiểm).
func (s *Service) staffRoleScope(ctx context.Context, a *actor.Actor) (ceil, have Set, all bool, err error) {
	if a == nil {
		return nil, nil, false, apperr.E(401, msgNoAuth, "NOAUTH")
	}
	if !a.IsAdmin() {
		return nil, nil, false, apperr.Forbidden(msgOnlyAdmins)
	}
	if s.roles == nil {
		return nil, nil, false, apperr.E(503, msgRoleNoRepo)
	}
	if a.IsSuper() {
		return nil, nil, true, nil
	}
	if ceil, _, err = s.companyCeiling(ctx, jsval.Str(a.CT)); err != nil {
		return nil, nil, false, err
	}
	have, err = s.actorEffective(ctx, a)
	return ceil, have, false, err
}

// StaffRoles (GET /access/staff-roles): {roles: [{id, name, allowed}]}; allowed = false khi nhóm quyền vượt quyền của người xem.
func (s *Service) StaffRoles(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	ceil, have, all, err := s.staffRoleScope(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.roles.Roles(ctx)
	if err != nil {
		return nil, roleMigErr(err)
	}
	list := []any{}
	for _, r := range rows {
		if jsval.Str(r.Val("cap")) != "staff" {
			continue
		}
		list = append(list, omap.Of("id", jsval.Str(r.Val("id")), "name", jsval.Str(r.Val("ten")),
			"allowed", all || staffRoleWithin(r, ceil, have) == nil))
	}
	return omap.Of("roles", list), nil
}

// CheckStaffRole (contracts.StaffRoleChecker).
func (s *Service) CheckStaffRole(ctx context.Context, a *actor.Actor, roleID string) error {
	ceil, have, all, err := s.staffRoleScope(ctx, a)
	if err != nil {
		return err
	}
	r, err := s.roles.RoleByID(ctx, roleID)
	if err != nil {
		return roleMigErr(err)
	}
	if r == nil || jsval.Str(r.Val("cap")) != "staff" {
		return apperr.NotFound(msgRoleNotFound)
	}
	if all {
		return nil
	}
	return staffRoleWithin(r, ceil, have)
}
