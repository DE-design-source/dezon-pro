package users

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Cấp hệ thống "Quản trị Dezon Pro" (chỉ bản Go, migration 0091): super quản lý; Mod tạo / sửa được Mod khác trong phạm vi công ty
// của mình (2026-12-17, modPlatformGate). Gồm quản trị hệ thống (role super) và Mod:
// tài khoản không thuộc công ty nào, theo một vai trò tự tạo cấp Nhân viên, làm việc ở các công ty được giao (hoặc mọi công ty).
// Tên đăng nhập của Mod có đuôi ".dezonpro" (máy chủ tự nối; mã công ty "dezonpro" bị cấm nên không trùng đuôi công ty).

const (
	platformMa        = "dezonpro"
	msgModRole        = "Chọn vai trò cấp Nhân viên cho Mod"
	msgModCompanies   = "Chọn ít nhất một công ty hoặc Tất cả công ty cho Mod"
	msgModCompanyBad  = "Công ty giao cho Mod không có trong hệ thống"
	msgModNotFound    = "Không tìm thấy tài khoản Mod"
	msgModFixed       = "Tài khoản Mod của Dezon Pro: đổi vai trò và công ty ở khối Quản trị Dezon Pro (tab Công ty)"
	msgHoTenLong      = "Họ tên tối đa 100 ký tự"
	modCompaniesLimit = 500
)

// PlatformRepository: kho của tài khoản cấp hệ thống (mọi lệnh NoScope: không thuộc công ty nào, chỉ super gọi).
type PlatformRepository interface {
	// PlatformUsers: tài khoản role super + tài khoản Mod, cũ trước.
	PlatformUsers(ctx context.Context) ([]*omap.Map, error)
	// ModCompanies: dòng {tai_khoan_id, cong_ty_id} của mọi Mod.
	ModCompanies(ctx context.Context) ([]*omap.Map, error)
	// ReplaceModCompanies: thay toàn bộ công ty giao cho Mod uid (gọi trong transaction của service).
	ReplaceModCompanies(ctx context.Context, uid any, companyIDs []string, by string) error
}

// isMod: dòng users là tài khoản Mod của Dezon Pro.
func isMod(u *omap.Map) bool { return u != nil && u.Val("mod_he_thong") == true }

// modFieldsGate: form sửa tài khoản thường không đổi được vai trò / công ty / quyền riêng của Mod.
func modFieldsGate(u, fields *omap.Map) error {
	if !isMod(u) || fields == nil {
		return nil
	}
	if fields.Has("role") || fields.Has("congTyId") || fields.Has("perms") {
		return apperr.BadRequest(msgModFixed)
	}
	return nil
}

// modOut: tài khoản Mod -> UserOut + {mod, roleId, allCompanies, companyIds}.
func (s *Service) modOut(u *omap.Map, companyIDs []any) *omap.Map {
	if companyIDs == nil {
		companyIDs = []any{}
	}
	return omap.Assign(s.UserOut(u), omap.Of("mod", true, "roleId", jsval.Or(u.Val("vai_tro_id"), nil),
		"allCompanies", u.Val("mod_tat_ca_ct") == true, "companyIds", companyIDs))
}

// Platform (GET /users/platform): {admins: [UserOut], mods: [UserOut + roleId, allCompanies, companyIds]}.
func (s *Service) Platform(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := superOnly(a); err != nil {
		return nil, err
	}
	rows, err := s.platform.PlatformUsers(ctx)
	if err != nil {
		return nil, err
	}
	links, err := s.platform.ModCompanies(ctx)
	if err != nil {
		return nil, err
	}
	by := map[string][]any{}
	for _, l := range links {
		k := jsval.ToString(l.Val("tai_khoan_id"))
		by[k] = append(by[k], l.Val("cong_ty_id"))
	}
	admins, mods := []any{}, []any{}
	for _, u := range rows {
		if isMod(u) {
			mods = append(mods, s.modOut(u, by[jsval.ToString(u.Val("id"))]))
		} else {
			admins = append(admins, s.UserOut(u))
		}
	}
	return omap.Of("admins", admins, "mods", mods), nil
}

// modRole: id vai trò tự tạo gửi lên, phải có và là cấp Nhân viên.
func (s *Service) modRole(ctx context.Context, data *omap.Map) (any, error) {
	if ctEmpty(data.Val("roleId")) {
		return nil, apperr.BadRequest(msgModRole)
	}
	role, id, err := s.placeRole(ctx, data)
	if err != nil {
		return nil, err
	}
	if role != "staff" {
		return nil, apperr.BadRequest(msgModRole)
	}
	return id, nil
}

// modScope: công ty giao cho Mod - all (mọi công ty, kể cả công ty tạo sau) hoặc danh sách id có thật, bỏ lặp, ít nhất 1.
func (s *Service) modScope(ctx context.Context, data *omap.Map) (bool, []string, error) {
	if data.Val("allCompanies") == true {
		return true, nil, nil
	}
	arr, _ := data.Val("companyIds").([]any)
	if len(arr) == 0 {
		return false, nil, apperr.BadRequest(msgModCompanies)
	}
	if len(arr) > modCompaniesLimit {
		return false, nil, apperr.BadRequest(msgModCompanyBad)
	}
	have, err := s.repo.CompanyIDs(ctx)
	if err != nil {
		return false, nil, err
	}
	known := map[string]bool{}
	for _, id := range have {
		known[jsval.ToString(id)] = true
	}
	out, seen := []string{}, map[string]bool{}
	for _, v := range arr {
		id := jsval.ToString(v)
		if !known[id] {
			return false, nil, apperr.BadRequest(msgModCompanyBad)
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return false, out, nil
}

// modProfile: họ tên, email gửi lên (đã chuẩn hoá) ghi vào row; khoá không gửi thì bỏ qua. Email không trùng tài khoản chưa thuộc công ty khác.
func (s *Service) modProfile(ctx context.Context, data, row *omap.Map, exceptID any) error {
	if data.Has("hoTen") {
		ten := jsval.Trim(jsval.StrOr(data.Val("hoTen"), ""))
		if jsval.Len16(ten) > 100 {
			return apperr.BadRequest(msgHoTenLong)
		}
		row.Set("ho_ten", ten)
	}
	if !data.Has("email") {
		return nil
	}
	email := toLowerCase(jsval.Trim(jsval.StrOr(data.Val("email"), "")))
	if email != "" {
		if !reEmail.MatchString(email) {
			return apperr.BadRequest(msgEmailBad)
		}
		if err := s.emailDup(ctx, email, nil, exceptID); err != nil {
			return conflict(err, msgEmailDup)
		}
	}
	row.Set("email", email)
	return nil
}

func anyIDs(ids []string) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// scopeText: phần công ty của câu nhật ký.
func scopeText(all bool, ids []string) string {
	if all {
		return "mọi công ty"
	}
	return jsval.NumberToString(float64(len(ids))) + " công ty"
}

// CreateMod (POST /users/platform): super hoặc Mod tạo tài khoản Mod {username, password, hoTen, email, roleId, allCompanies,
// companyIds} -> {user}. Mod chỉ giao công ty trong phạm vi của mình.
func (s *Service) CreateMod(ctx context.Context, a *actor.Actor, data *omap.Map) (*omap.Map, error) {
	if err := platformActor(a); err != nil {
		return nil, err
	}
	username, err := ctUsername(toLowerCase(jsval.Trim(jsval.StrOr(data.Val("username"), ""))), platformMa)
	if err != nil {
		return nil, apperr.BadRequest(msgUsername)
	}
	if jsval.Len16(jsval.StrOr(data.Val("password"), "")) < 4 {
		return nil, apperr.BadRequest(msgPwMin)
	}
	roleID, err := s.modRole(ctx, data)
	if err != nil {
		return nil, err
	}
	all, ids, err := s.modScope(ctx, data)
	if err != nil {
		return nil, err
	}
	if err := s.modPlatformGate(ctx, a, nil, all, ids); err != nil {
		return nil, err
	}
	if err := s.nameFree(ctx, username, nil); err != nil {
		return nil, err
	}
	row := omap.Of("username", username, "ho_ten", "", "email", "", "role", "staff", "perms", "", "active", true, "cong_ty_id", nil,
		"vai_tro_id", roleID, "mod_he_thong", true, "mod_tat_ca_ct", all)
	if err := s.modProfile(ctx, data, row, noID); err != nil {
		return nil, err
	}
	hash, err := hashSync(jsval.ToString(data.Val("password")))
	if err != nil {
		return nil, err
	}
	row.Set("password_hash", hash)
	var u *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.InsertUser(ctx, row)
		if err != nil {
			return err
		}
		if len(res) == 0 {
			return apperr.New(msgNotFound)
		}
		u = res[0]
		return s.platform.ReplaceModCompanies(ctx, u.Val("id"), ids, a.U)
	})
	if err != nil {
		return nil, err
	}
	s.Audit(ctx, a, "create_user", "Tạo tài khoản Mod "+username+" ("+scopeText(all, ids)+")", nil)
	return omap.Of("user", s.modOut(u, anyIDs(ids))), nil
}

// UpdateMod (PUT /users/:id/platform): super hoặc Mod sửa Mod {hoTen, email, roleId, allCompanies, companyIds}; công ty giao luôn thay
// cả danh sách. Mod không sửa chính mình / Mod có công ty ngoài phạm vi của mình, không giao công ty ngoài phạm vi.
// Có hiệu lực ngay: bỏ bộ đệm phiên nên request sau của Mod đọc lại công ty được giao.
func (s *Service) UpdateMod(ctx context.Context, a *actor.Actor, id any, data *omap.Map) (*omap.Map, error) {
	if err := platformActor(a); err != nil {
		return nil, err
	}
	u, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !isMod(u) {
		return nil, apperr.NotFound(msgModNotFound)
	}
	roleID, err := s.modRole(ctx, data)
	if err != nil {
		return nil, err
	}
	all, ids, err := s.modScope(ctx, data)
	if err != nil {
		return nil, err
	}
	if err := s.modPlatformGate(ctx, a, u, all, ids); err != nil {
		return nil, err
	}
	patch := omap.Of("vai_tro_id", roleID, "mod_tat_ca_ct", all)
	if err := s.modProfile(ctx, data, patch, u.Val("id")); err != nil {
		return nil, err
	}
	var res []*omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		var err error
		if res, err = s.repo.UpdateUser(ctx, u.Val("id"), patch); err != nil {
			return err
		}
		if len(res) == 0 {
			return apperr.NotFound(msgModNotFound)
		}
		return s.platform.ReplaceModCompanies(ctx, u.Val("id"), ids, a.U)
	})
	if err != nil {
		return nil, err
	}
	s.forgetSession(u.Val("id"))
	s.Audit(ctx, a, "update_user", "Sửa tài khoản Mod "+jsval.StrOr(u.Val("username"), "")+" ("+scopeText(all, ids)+")", nil)
	return omap.Of("user", s.modOut(res[0], anyIDs(ids))), nil
}

// SetDepartmentRole (PUT /users/:id/department-role): quản trị công ty xếp NHÂN VIÊN của công ty mình vào một nhóm quyền phòng ban
// (vai trò tự tạo cấp Nhân viên do Dezon Pro đặt, dùng chung mọi công ty); roleId null = bỏ nhóm quyền. Super dùng Placement.
// Nhóm quyền trong phạm vi công ty không được vượt quyền của người xếp (access.CheckStaffRole).
func (s *Service) SetDepartmentRole(ctx context.Context, a *actor.Actor, id any, data *omap.Map) (*omap.Map, error) {
	if a == nil || (!a.IsAdmin() && !a.ModInCompany()) { // Mod ở công ty được giao xếp như quản trị công ty đó (2026-12-17)
		return nil, apperr.Forbidden(msgDeptAdmin)
	}
	u, err := s.targetUser(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if jsval.StrOr(u.Val("role"), "staff") != "staff" || isMod(u) || !jsval.Truthy(u.Val("cong_ty_id")) {
		return nil, apperr.BadRequest(msgDeptStaff)
	}
	roleID, err := optID(data.Val("roleId"), msgPlaceRoleID)
	if err != nil {
		return nil, err
	}
	if roleID != nil {
		base, _, err := s.placeRole(ctx, omap.Of("roleId", roleID))
		if err != nil {
			return nil, err
		}
		if base != "staff" {
			return nil, apperr.BadRequest(msgPlaceRoleID)
		}
		if s.staffRoles == nil {
			return nil, apperr.E(503, msgPlaceRolesOff)
		}
		if err := s.staffRoles.CheckStaffRole(ctx, a, jsval.ToString(roleID)); err != nil {
			return nil, err
		}
	}
	if jsval.StrOr(u.Val("vai_tro_id"), "") == jsval.StrOr(roleID, "") {
		return omap.Of("user", s.UserOut(u)), nil
	}
	// công ty của nhân viên phải đúng loại của vai trò (super xếp hộ cũng vậy)
	if err := s.roleCompanyOK(ctx, roleID, u.Val("cong_ty_id")); err != nil {
		return nil, err
	}
	// như Placement khi gắn vai trò: bỏ quyền riêng để lúc gỡ nhóm quyền không hiện lại quyền cũ
	var res []*omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		var err error
		if res, err = s.repo.UpdateUser(ctx, u.Val("id"), omap.Of("vai_tro_id", roleID, "perms", "")); err != nil {
			return err
		}
		if len(res) == 0 {
			return apperr.NotFound(msgNotFound)
		}
		if s.dropper != nil {
			return s.dropper.DropUserAccess(ctx, u.Val("cong_ty_id"), u.Val("id"))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.forgetSession(u.Val("id"))
	what := "Bỏ nhóm quyền của "
	if roleID != nil {
		what = "Xếp nhóm quyền cho "
	}
	s.Audit(ctx, a, "update_user", strings.TrimSpace(what+jsval.StrOr(u.Val("username"), "")), u.Val("cong_ty_id"))
	return omap.Of("user", s.UserOut(res[0])), nil
}

const (
	msgDeptAdmin = "Chỉ quản trị công ty xếp được nhóm quyền cho nhân viên"
	msgDeptStaff = "Chỉ xếp nhóm quyền cho tài khoản nhân viên của công ty"
)
