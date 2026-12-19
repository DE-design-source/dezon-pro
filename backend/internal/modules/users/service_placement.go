package users

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Xếp tài khoản vào công ty / vai trò (chỉ bản Go, 2026-12-14; tab Công ty của quản trị hệ thống): tài khoản có thể "Chưa
// thuộc công ty" (cong_ty_id null), kéo thả trong ma trận đổi cả công ty lẫn vai trò (cấp admin / subadmin / staff hoặc vai trò
// tự tạo của module access, users.vai_tro_id). Tài khoản theo vai trò tự tạo luôn có users.role = cấp gốc của vai trò.
// Chỉ super; lệnh lõi Admin* (golden) không đổi.

// Thông báo lỗi của đường xếp tài khoản.
const (
	msgPlaceSuper    = "Không chuyển tài khoản quản trị hệ thống bằng cách kéo thả."
	msgPlaceRole     = "Vai trò không hợp lệ - chọn Quản trị công ty, Admin hoặc Nhân viên."
	msgPlaceRoleID   = "Không tìm thấy vai trò đã chọn - tải lại trang rồi thử lại."
	msgPlaceRolesOff = "Máy chủ chưa bật vai trò tự tạo."
	msgPlaceCt       = "Không tìm thấy công ty đã chọn - tải lại trang rồi thử lại."
)

// noID: uuid không thuộc tài khoản nào (kiểm trùng email khi tạo mới: chưa có id để loại trừ).
const noID = "00000000-0000-0000-0000-000000000000"

// SetCustomRoleReader: users <- access (cấp gốc của vai trò tự tạo khi xếp / tạo tài khoản theo vai trò).
func (s *Service) SetCustomRoleReader(r contracts.CustomRoleReader) { s.roles = r }

// SetUserAccessDropper: users <- access (tài khoản rời công ty: xoá quyền riêng ở công ty cũ).
func (s *Service) SetUserAccessDropper(d contracts.UserAccessDropper) { s.dropper = d }

// SetStaffRoleChecker: users <- access (quản trị công ty xếp nhân viên vào nhóm quyền phòng ban).
func (s *Service) SetStaffRoleChecker(c contracts.StaffRoleChecker) { s.staffRoles = c }

// SetRoleCompanyChecker: users <- access (vai trò tự tạo chỉ gắn được ở công ty có loại thuộc loại công ty của vai trò).
func (s *Service) SetRoleCompanyChecker(c contracts.RoleCompanyChecker) { s.roleCompany = c }

// roleCompanyOK: vai trò roleID gắn được ở công ty ctID (theo loại công ty); roleID / ctID rỗng (tài khoản chưa thuộc công ty) hoặc
// chưa nối access -> nil.
func (s *Service) roleCompanyOK(ctx context.Context, roleID, ctID any) error {
	rid, cid := jsval.StrOr(roleID, ""), jsval.StrOr(ctID, "")
	if s.roleCompany == nil || rid == "" || cid == "" {
		return nil
	}
	return s.roleCompany.CheckRoleCompany(ctx, rid, cid)
}

func superOnly(a *actor.Actor) error {
	if !a.IsSuper() {
		return apperr.Forbidden(msgSuperOnly)
	}
	return nil
}

// optID: id gửi lên (congTyId / roleId) - rỗng -> nil; không phải chuỗi / số -> lỗi msg.
func optID(v any, msg string) (any, error) {
	if ctEmpty(v) {
		return nil, nil
	}
	switch v.(type) {
	case string, float64:
		return strings.TrimSpace(jsval.ToString(v)), nil
	}
	return nil, apperr.BadRequest(msg)
}

// placeRole: vai trò cuối + id vai trò tự tạo (nil = không theo vai trò nào). roleId có -> role = cấp gốc của vai trò.
func (s *Service) placeRole(ctx context.Context, data *omap.Map) (role string, roleID any, err error) {
	if roleID, err = optID(data.Val("roleId"), msgPlaceRoleID); err != nil {
		return "", nil, err
	}
	if roleID != nil {
		if s.roles == nil {
			return "", nil, apperr.E(503, msgPlaceRolesOff)
		}
		base, ok, err := s.roles.CustomRoleBase(ctx, jsval.ToString(roleID))
		if err != nil {
			return "", nil, err
		}
		if !ok {
			return "", nil, apperr.BadRequest(msgPlaceRoleID)
		}
		role = base
	} else {
		role = jsval.StrOr(data.Val("role"), "")
	}
	switch role {
	case "admin", actor.RoleSubAdmin, "staff":
		return role, roleID, nil
	}
	return "", nil, apperr.BadRequest(msgPlaceRole)
}

// placeCompany: công ty đích (nil = chưa thuộc công ty) + dòng công ty (ctOut_; nil khi chưa nối CompanyReader).
func (s *Service) placeCompany(ctx context.Context, data *omap.Map) (any, *omap.Map, error) {
	ctID, err := optID(data.Val("congTyId"), msgPlaceCt)
	if err != nil || ctID == nil || s.companies == nil {
		return ctID, nil, err
	}
	ct, err := s.companies.GetCongTy(ctx, ctID)
	if err != nil {
		return nil, nil, err
	}
	if ct == nil {
		return nil, nil, apperr.BadRequest(msgPlaceCt)
	}
	return ctID, ct, nil
}

// planFull: công ty ct (id ctID) đã đủ số tài khoản của gói (super không tính) -> 409.
func (s *Service) planFull(ctx context.Context, ctID any, ct *omap.Map) error {
	if ct == nil || jsval.ToNumber(ct.Val("gioiHanUser")) <= 0 {
		return nil
	}
	cur, err := s.repo.CompanyUserIDs(ctx, ctID)
	if err != nil {
		return err
	}
	n := 0
	for _, r := range cur {
		if !jsval.StrictEquals(r.Val("role"), "super") {
			n++
		}
	}
	if float64(n) >= jsval.ToNumber(ct.Val("gioiHanUser")) {
		return apperr.E(409, "Đã đạt giới hạn "+jsval.ToString(ct.Val("gioiHanUser"))+" tài khoản của gói. Liên hệ để nâng gói.")
	}
	return nil
}

// nameFree: tên đăng nhập chưa thuộc tài khoản khác exceptID (409) và không phải người tạo sản phẩm của tài khoản đã xoá.
func (s *Service) nameFree(ctx context.Context, name string, exceptID any) error {
	dup, err := s.repo.UsersByUsername(ctx, name)
	if err != nil {
		return err
	}
	for _, d := range dup {
		if jsval.ToString(d.Val("id")) != jsval.ToString(exceptID) {
			return apperr.E(409, msgUsernameDup(name))
		}
	}
	return s.creatorNameFree(ctx, name)
}

// conflict: lỗi nghiệp vụ msg (emailDup, keepLastAdmin trả lỗi thường) -> 409; lỗi khác (đọc database...) trả nguyên (500).
func conflict(err error, msg string) error {
	var ae *apperr.AppError
	if err != nil && !apperr.As(err, &ae) && err.Error() == msg {
		return apperr.E(409, msg)
	}
	return err
}

// UnassignedUsers (GET /users/unassigned): tài khoản chưa thuộc công ty nào (không gồm super) -> {users: [UserOut]}.
func (s *Service) UnassignedUsers(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := superOnly(a); err != nil {
		return nil, err
	}
	rows, err := s.repo.UnassignedUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		if jsval.StrictEquals(r.Val("role"), "super") || jsval.Truthy(r.Val("cong_ty_id")) || isMod(r) {
			continue
		}
		out = append(out, s.UserOut(r))
	}
	return omap.Of("users", out), nil
}

// CreatePlaced (POST /users/placed): super tạo tài khoản ở công ty congTyId (null = chưa thuộc công ty) với vai trò role hoặc
// vai trò tự tạo roleId. Kiểm như AdminCreateUser (tên, mật khẩu, trùng tên, người tạo sản phẩm, gói) + email trùng trong công ty.
func (s *Service) CreatePlaced(ctx context.Context, a *actor.Actor, data *omap.Map) (*omap.Map, error) {
	if err := superOnly(a); err != nil {
		return nil, err
	}
	username := toLowerCase(jsval.Trim(jsval.StrOr(data.Val("username"), "")))
	if !reUsername.MatchString(username) {
		return nil, apperr.BadRequest(msgUsername)
	}
	if jsval.Len16(jsval.StrOr(data.Val("password"), "")) < 4 {
		return nil, apperr.BadRequest(msgPwMin)
	}
	role, roleID, err := s.placeRole(ctx, data)
	if err != nil {
		return nil, err
	}
	ctID, ct, err := s.placeCompany(ctx, data)
	if err != nil {
		return nil, err
	}
	if err := s.roleCompanyOK(ctx, roleID, ctID); err != nil {
		return nil, err
	}
	if ctID != nil {
		if username, err = ctUsername(username, maOf(ct)); err != nil {
			return nil, apperr.BadRequest(msgUsername)
		}
	}
	if err := s.nameFree(ctx, username, nil); err != nil {
		return nil, err
	}
	if err := s.planFull(ctx, ctID, ct); err != nil {
		return nil, err
	}
	email := toLowerCase(jsval.Trim(jsval.StrOr(data.Val("email"), "")))
	if email != "" {
		if !reEmail.MatchString(email) {
			return nil, apperr.BadRequest(msgEmailBad)
		}
		if err := s.emailDup(ctx, email, ctID, noID); err != nil {
			return nil, conflict(err, msgEmailDup)
		}
	}
	ten := jsval.Trim(jsval.StrOr(data.Val("hoTen"), ""))
	if jsval.Len16(ten) > 100 {
		return nil, apperr.BadRequest("Họ tên tối đa 100 ký tự")
	}
	hash, err := hashSync(jsval.ToString(data.Val("password")))
	if err != nil {
		return nil, err
	}
	row := omap.Of("username", username, "ho_ten", ten, "email", email, "password_hash", hash, "role", role,
		"perms", "", "active", true, "cong_ty_id", ctID)
	if roleID != nil {
		row.Set("vai_tro_id", roleID)
	}
	res, err := s.repo.InsertUser(ctx, row)
	if err != nil {
		return nil, permsColErr(err)
	}
	if len(res) == 0 {
		return nil, apperr.New(msgNotFound)
	}
	s.Audit(ctx, a, "create_user", "Tạo tài khoản "+username+" ("+role+")", ctID)
	return omap.Of("user", s.UserOut(res[0])), nil
}

// stripCtSuffix: bỏ đuôi ".<mã>" của công ty cũ; tài khoản chưa thuộc công ty (oldCt nil) thì bỏ đuôi ".<x>" khi x là mã một
// công ty đang có. Phần đầu rỗng -> giữ nguyên.
func (s *Service) stripCtSuffix(ctx context.Context, name string, oldCt any) (string, error) {
	if oldCt != nil {
		ma, err := s.companyMa(ctx, oldCt)
		if err != nil {
			return "", err
		}
		if suf := ctSuffix(ma); suf != "" && len(name) > len(suf) && strings.HasSuffix(name, suf) {
			return strings.TrimSuffix(name, suf), nil
		}
		return name, nil
	}
	i := strings.LastIndex(name, ".")
	if i <= 0 || i == len(name)-1 {
		return name, nil
	}
	ok, err := s.repo.CompanyCodeExists(ctx, name[i+1:])
	if err != nil || !ok {
		return name, err
	}
	return name[:i], nil
}

// Placement (PUT /users/:id/placement): super kéo tài khoản sang công ty congTyId (null = chưa thuộc công ty) và vai trò role
// hoặc vai trò tự tạo roleId. Đổi đuôi tên đăng nhập theo mã công ty (kéo theo dữ liệu mang tên cũ), kiểm gói của công ty
// mới, giữ admin cuối của công ty cũ, cắt sẵn quyền nhân viên do admin / subadmin này cấp, xoá quyền riêng ở công ty cũ.
// Quyền riêng và cờ duyệt sản phẩm gắn với công ty: đổi công ty (kể cả sang chưa thuộc công ty) thì bỏ perms + duoc_duyet_sp
// (quyết định sản phẩm: quyền riêng ở công ty cũ không theo sang). Gắn vai trò tự tạo trong cùng công ty thì bỏ perms và xoá
// quyền riêng ở công ty hiện tại (cùng transaction) để bỏ liên kết sau này không hiện lại quyền cũ; giữ duoc_duyet_sp.
// Không đổi gì -> trả tài khoản hiện tại.
func (s *Service) Placement(ctx context.Context, a *actor.Actor, id any, data *omap.Map) (*omap.Map, error) {
	if err := superOnly(a); err != nil {
		return nil, err
	}
	u, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, apperr.NotFound(msgNotFound)
	}
	if jsval.StrictEquals(u.Val("role"), "super") {
		return nil, apperr.BadRequest(msgPlaceSuper)
	}
	if isMod(u) {
		return nil, apperr.BadRequest(msgModFixed)
	}
	role, roleID, err := s.placeRole(ctx, data)
	if err != nil {
		return nil, err
	}
	newCt, ct, err := s.placeCompany(ctx, data)
	if err != nil {
		return nil, err
	}
	var oldCt any
	if jsval.Truthy(u.Val("cong_ty_id")) {
		oldCt = u.Val("cong_ty_id")
	}
	curRole := jsval.StrOr(u.Val("role"), "staff")
	move := jsval.StrOr(oldCt, "") != jsval.StrOr(newCt, "")
	roleChange := curRole != role
	roleIDChange := jsval.StrOr(u.Val("vai_tro_id"), "") != jsval.StrOr(roleID, "")
	link := roleIDChange && roleID != nil && !move
	if !move && !roleChange && !roleIDChange {
		return omap.Of("user", s.UserOut(u)), nil
	}
	// gắn vai trò mới, hoặc kéo sang công ty khác mà vẫn giữ vai trò: công ty đích phải đúng loại của vai trò
	if move || roleIDChange {
		if err := s.roleCompanyOK(ctx, roleID, newCt); err != nil {
			return nil, err
		}
	}
	patch := omap.New()
	if roleChange {
		patch.Set("role", role)
		if role == "admin" {
			patch.Set("perms", "")
		}
	}
	if move {
		patch.Set("cong_ty_id", newCt)
		cur := jsval.StrOr(u.Val("username"), "")
		name, err := s.stripCtSuffix(ctx, cur, oldCt)
		if err != nil {
			return nil, err
		}
		if newCt != nil {
			name = withCtSuffix(name, maOf(ct))
		} else if !reUsername.MatchString(name) {
			name = cur // phần trước đuôi quá ngắn (tài khoản cũ gõ đủ đuôi): giữ nguyên tên
		}
		if name != cur {
			if !reUsername.MatchString(name) {
				return nil, apperr.BadRequest(msgUsername)
			}
			if err := s.nameFree(ctx, name, u.Val("id")); err != nil {
				return nil, err
			}
			patch.Set("username", name)
		}
		if err := s.planFull(ctx, newCt, ct); err != nil {
			return nil, err
		}
		if email := toLowerCase(jsval.Trim(jsval.StrOr(u.Val("email"), ""))); email != "" && newCt != nil {
			if err := s.emailDup(ctx, email, newCt, u.Val("id")); err != nil {
				return nil, conflict(err, msgEmailDup)
			}
		}
		patch.Set("perms", "")
		patch.Set("duoc_duyet_sp", false)
	}
	if roleIDChange {
		patch.Set("vai_tro_id", roleID)
		if link {
			patch.Set("perms", "")
		}
	}
	// admin đang hoạt động cuối cùng của công ty cũ rời công ty / bị hạ vai trò
	if oldCt != nil && (move || role != "admin") {
		if err := s.keepLastAdmin(ctx, u); err != nil {
			return nil, conflict(err, msgLastAdmin)
		}
	}
	// admin công ty bị hạ xuống subadmin: nhân viên do nó cấp thôi bị giới hạn theo quyền subadmin (như AdminUpdateUserGated)
	release := s.access != nil && curRole == "admin" && role == actor.RoleSubAdmin
	var res []*omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		if err := s.freezeGrants(ctx, u.Val("id"), omap.Of("role", role, "congTyId", newCt)); err != nil {
			return err
		}
		r, err := s.saveUser(ctx, u, u.Val("id"), patch)
		if err != nil {
			return err
		}
		if len(r) == 0 {
			return apperr.NotFound(msgNotFound)
		}
		// rời công ty cũ / gắn vai trò tự tạo trong công ty: xoá quyền riêng ở công ty cũ (= hiện tại khi gắn vai trò)
		if (move || link) && oldCt != nil && s.dropper != nil {
			if err := s.dropper.DropUserAccess(ctx, oldCt, u.Val("id")); err != nil {
				return err
			}
		}
		if release {
			if err := s.access.ReleaseGrantsBy(ctx, a, u.Val("id")); err != nil {
				return err
			}
		}
		res = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.forgetSession(u.Val("id"))
	js, _ := omap.MarshalString(patch)
	auditCt := newCt
	if auditCt == nil {
		auditCt = oldCt
	}
	s.Audit(ctx, a, "place_user", "Xếp tài khoản "+jsval.StrOr(res[0].Val("username"), "")+" "+js, auditCt)
	return omap.Of("user", s.UserOut(res[0])), nil
}

// roleLinkBefore (AdminUpdateUserGated): fields đổi vai trò và tài khoản đang theo vai trò tự tạo -> dòng trước khi sửa; còn lại nil.
func (s *Service) roleLinkBefore(ctx context.Context, id any, fields *omap.Map) (*omap.Map, error) {
	if fields == nil || !fields.Has("role") {
		return nil, nil
	}
	u, err := s.GetByID(ctx, id)
	if err != nil || u == nil || !jsval.Truthy(u.Val("vai_tro_id")) {
		return nil, err
	}
	return u, nil
}

// unlinkRole (AdminUpdateUserGated): sau khi lưu, vai trò mới khác cấp gốc của vai trò tự tạo đang theo -> bỏ vai_tro_id
// (users.role luôn bằng cấp gốc khi còn theo vai trò). before = roleLinkBefore; res = kết quả lệnh lõi (UserOut).
func (s *Service) unlinkRole(ctx context.Context, before, res *omap.Map) error {
	if before == nil || res == nil || !res.Has("role") {
		return nil
	}
	newRole := jsval.StrOr(res.Val("role"), "")
	need := newRole != jsval.StrOr(before.Val("role"), "")
	if s.roles != nil {
		base, ok, err := s.roles.CustomRoleBase(ctx, jsval.ToString(before.Val("vai_tro_id")))
		if err != nil {
			return err
		}
		need = !ok || base != newRole
	}
	if !need {
		return nil
	}
	if _, err := s.repo.UpdateUser(ctx, before.Val("id"), omap.Of("vai_tro_id", nil)); err != nil {
		return err
	}
	s.forgetSession(before.Val("id"))
	return nil
}
