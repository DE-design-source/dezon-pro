package access

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhóm quyền phòng ban = vai trò tự tạo cấp Nhân viên: Dezon Pro (super) đặt một lần, áp cho các loại công ty đã chọn (rỗng = mọi công ty).
// Quản trị công ty chỉ đọc danh sách tên vai trò dùng được cho loại công ty mình (GET /access/staff-roles) và xếp nhân viên của mình
// vào (users.SetDepartmentRole), không thấy / không sửa được bộ quyền.

const msgStaffRoleExceed = "Nhóm quyền này có quyền vượt quá quyền của bạn: "

// staffRoleWithin: quyền của vai trò r trong trần công ty ct không vượt quyền have của người xếp.
func staffRoleWithin(r *omap.Map, ceil, have Set) error {
	return exceed(msgStaffRoleExceed, intersect(ceil, expand(r.Val("quyen"))), have)
}

// staffScope: phạm vi xếp nhóm quyền của quản trị công ty: trần công ty, quyền thực, loại công ty (cong_ty.phan_loai, "" = chưa phân loại).
type staffScope struct {
	ceil, have Set
	loai       string
}

// staffRoleScope: phạm vi của quản trị công ty (hoặc Mod ở công ty được giao) a; super -> all = true (không kiểm).
func (s *Service) staffRoleScope(ctx context.Context, a *actor.Actor) (sc staffScope, all bool, err error) {
	if a == nil {
		return sc, false, apperr.E(401, msgNoAuth, "NOAUTH")
	}
	if !a.IsAdmin() && !a.ModInCompany() { // Mod ở công ty được giao xếp nhóm quyền như quản trị công ty đó
		return sc, false, apperr.Forbidden(msgOnlyAdmins)
	}
	if s.roles == nil {
		return sc, false, apperr.E(503, msgRoleNoRepo)
	}
	if a.IsSuper() {
		return sc, true, nil
	}
	ctID := jsval.Str(a.CT)
	if sc.ceil, _, err = s.companyCeiling(ctx, ctID); err != nil {
		return sc, false, err
	}
	if sc.have, err = s.actorEffective(ctx, a); err != nil {
		return sc, false, err
	}
	sc.loai, _, err = s.roles.CompanyType(ctx, ctID)
	return sc, false, err
}

// StaffRoles (GET /access/staff-roles): {roles: [{id, name, allowed, companyTypes}]}; allowed = false khi nhóm quyền vượt quyền của
// người xem. Chỉ vai trò dùng được cho loại công ty của người xem (super thấy hết).
func (s *Service) StaffRoles(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	sc, all, err := s.staffRoleScope(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.roles.Roles(ctx)
	if err != nil {
		return nil, roleMigErr(err)
	}
	list := []any{}
	for _, r := range rows {
		if jsval.Str(r.Val("cap")) != "staff" || (!all && !roleFits(r, sc.loai)) {
			continue
		}
		list = append(list, omap.Of("id", jsval.Str(r.Val("id")), "name", jsval.Str(r.Val("ten")),
			"allowed", all || staffRoleWithin(r, sc.ceil, sc.have) == nil, "companyTypes", roleTypes(r.Val("loai_cong_ty"))))
	}
	return omap.Of("roles", list), nil
}

// CheckStaffRole (contracts.StaffRoleChecker).
func (s *Service) CheckStaffRole(ctx context.Context, a *actor.Actor, roleID string) error {
	sc, all, err := s.staffRoleScope(ctx, a)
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
	if err := roleFitsErr(r, sc.loai); err != nil {
		return err
	}
	return staffRoleWithin(r, sc.ceil, sc.have)
}
