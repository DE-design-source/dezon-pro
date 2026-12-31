package access

// Vai trò tự tạo (migration 0088, bảng phan_quyen_vai_tro): toàn hệ thống, chỉ quản trị hệ thống (super) tạo / sửa / xoá.
// Mỗi vai trò có tên (duy nhất, không phân biệt hoa thường), cấp gốc cố định sau khi tạo (admin | subadmin | staff) và bộ quyền
// cùng dạng phan_quyen.quyen. Tài khoản gắn vai trò (users.vai_tro_id; users.role luôn bằng cấp gốc, module users giữ):
// quyền thực = trần công ty ∩ quyền vai trò, bỏ qua dòng phan_quyen riêng và chuỗi người cấp; sửa quyền vai trò có hiệu lực ngay
// (chỉ bộ đệm theo request). PUT /users/:id/access cho tài khoản gắn vai trò -> 409 (sửa ở vai trò).
// Loại công ty (migration 0094, cột loai_cong_ty): vai trò chỉ gắn được cho tài khoản ở công ty có cong_ty.phan_loai thuộc danh sách
// (rỗng = mọi loại, kể cả công ty chưa phân loại); đổi danh sách / đổi loại công ty sau đó không gỡ tài khoản đang theo vai trò.
// Chỉ bản Go: REST /api/v1/access/roles (không có hàm /api/:fn).

import (
	"context"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// Thông báo lỗi của vai trò tự tạo.
const (
	msgRoleSuper      = "Chỉ quản trị hệ thống mới quản lý được vai trò"
	msgRoleNotFound   = "Không tìm thấy vai trò"
	msgRoleNoName     = "Thiếu tên vai trò"
	msgRoleNameLong   = "Tên vai trò tối đa 80 ký tự"
	msgRoleBase       = "Cấp gốc của vai trò phải là admin, subadmin hoặc staff"
	msgRoleBaseFixed  = "Không đổi được cấp gốc của vai trò sau khi tạo"
	msgRoleSort       = "Thứ tự vai trò phải là số"
	msgRoleMig        = "Chưa có bảng vai trò (migration 0088_access_roles). "
	msgRoleNoRepo     = "Chưa cấu hình kho vai trò"
	fmtRoleDup        = `Vai trò "%s" đã có.`
	fmtRoleInUse      = "Vai trò còn %d tài khoản - chuyển các tài khoản này sang vai trò khác rồi xoá lại."
	fmtRoleLinkedUser = `Tài khoản đang theo vai trò "%s" - sửa quyền ở vai trò trong tab Công ty.`
	msgRoleTypesShape = "Loại công ty của vai trò phải là danh sách khoá loại"
	msgRoleTypesMany  = "Vai trò áp cho tối đa 50 loại công ty"
	msgRoleTypeBad    = "Loại công ty không hợp lệ: "
	fmtRoleTypeDenied = `Vai trò "%s" không dùng cho loại công ty này`
	msgRoleTypesMig   = "Chưa có cột loại công ty của vai trò (migration 0094_access_role_company_types). "
)

// roleTypesMax: số loại công ty tối đa của 1 vai trò (khớp ck_access_roles_company_types).
const roleTypesMax = 50

// roleNameMax: độ dài tối đa của tên vai trò (ký tự).
const roleNameMax = 80

// baseRoles: cấp gốc hợp lệ của vai trò.
var baseRoles = map[string]bool{"admin": true, actor.RoleSubAdmin: true, "staff": true}

// ---------- tính quyền thực ----------

// roleState: quyền thực của tài khoản gắn vai trò rid trong công ty có trần ceil. Không có kho / vai trò đã mất -> rỗng (đóng).
func (s *Service) roleState(ctx context.Context, ceil Set, rid string) (state, error) {
	if s.roles == nil {
		return state{eff: Set{}, roleID: rid}, nil
	}
	r, err := s.roles.RoleByID(ctx, rid)
	if err != nil {
		return state{}, roleMigErr(err)
	}
	if r == nil {
		return state{eff: Set{}, roleID: rid}, nil
	}
	g := expand(r.Val("quyen"))
	return state{eff: intersect(ceil, g), row: omap.Of("quyen", r.Val("quyen")), own: g.onlyDenies(), roleID: rid,
		roleName: jsval.Str(r.Val("ten"))}, nil
}

// granterRow: dòng quyền giới hạn nhân viên do admin công ty g cấp - quyền vai trò khi g gắn vai trò tự tạo, không thì dòng riêng
// của g; nil = không giới hạn thêm (admin chưa có dòng riêng).
func (s *Service) granterRow(ctx context.Context, ctID string, g *omap.Map) (*omap.Map, error) {
	if rid := jsval.Str(g.Val("vai_tro_id")); rid != "" {
		st, err := s.roleState(ctx, Set{}, rid)
		if err != nil {
			return nil, err
		}
		if st.row == nil {
			return omap.Of("quyen", omap.New()), nil // vai trò đã mất: người cấp không còn quyền gì
		}
		return st.row, nil
	}
	return s.repo.GrantRow(ctx, ctID, jsval.Str(g.Val("id")))
}

// refuseRoleLinked: tài khoản u đang gắn vai trò tự tạo -> 409 (quyền sửa ở vai trò); không gắn -> nil.
func (s *Service) refuseRoleLinked(ctx context.Context, u *omap.Map) error {
	rid := jsval.Str(u.Val("vai_tro_id"))
	if rid == "" {
		return nil
	}
	name := rid
	if s.roles != nil {
		r, err := s.roles.RoleByID(ctx, rid)
		if err != nil {
			return roleMigErr(err)
		}
		if r != nil {
			name = jsval.Str(r.Val("ten"))
		}
	}
	return apperr.E(409, strings.Replace(fmtRoleLinkedUser, "%s", name, 1))
}

// keepStored: grants đã kiểm g (parseGrants của sent) giữ mục bị bỏ ("!") / quyền hạng mục ("^") đang lưu (stored) ở module
// client không gửi khoá đó; có gửi (kể cả {}) -> thay.
func keepStored(g *omap.Map, sent, stored any) *omap.Map {
	raw, _ := sent.(*omap.Map)
	keep := expand(stored).onlyDenies()
	for _, m := range cat.Modules {
		mo, ok := raw.Val(m.Key).(*omap.Map)
		if ok && mo.Has(DenyKey) {
			delete(keep, DenyKey+m.Key)
		}
		if ok && mo.Has(CatKey) {
			delete(keep, CatKey+m.Key)
		}
	}
	return withDenies(g, keep)
}

// ---------- contracts ----------

// CustomRoleBase (contracts.CustomRoleReader): cấp gốc của vai trò roleID; ok=false khi không có vai trò đó.
func (s *Service) CustomRoleBase(ctx context.Context, roleID string) (string, bool, error) {
	if roleID == "" {
		return "", false, nil
	}
	if s.roles == nil {
		return "", false, apperr.E(503, msgRoleNoRepo)
	}
	r, err := s.roles.RoleByID(ctx, roleID)
	if err != nil {
		return "", false, roleMigErr(err)
	}
	if r == nil {
		return "", false, nil
	}
	return jsval.Str(r.Val("cap")), true, nil
}

// DropUserAccess (contracts.UserAccessDropper): xoá phân quyền riêng của tài khoản userID ở công ty companyID (phan_quyen,
// phan_quyen_chu theo người xem, quyen_ncc). Luật theo người tạo có CHỦ là tài khoản này giữ nguyên: dữ liệu nó đã tạo vẫn ở
// công ty cũ. companyID / userID rỗng -> nil.
func (s *Service) DropUserAccess(ctx context.Context, companyID, userID any) error {
	ctID, uid := jsval.Str(companyID), jsval.Str(userID)
	if ctID == "" || uid == "" {
		return nil
	}
	reqcache.Forget(ctx, cacheKey)
	if s.roles == nil {
		return migErr(s.repo.DeleteGrant(ctx, ctID, uid))
	}
	return s.roles.DropUserAccess(ctx, ctID, uid)
}

// CheckRoleCompany (contracts.RoleCompanyChecker): vai trò roleID dùng được ở công ty companyID (loại công ty của công ty thuộc
// loai_cong_ty của vai trò; rỗng = mọi loại), không thì 400. roleID / companyID rỗng, công ty không có -> nil (người gọi tự kiểm);
// vai trò không có -> 404.
func (s *Service) CheckRoleCompany(ctx context.Context, roleID, companyID string) error {
	if roleID == "" || companyID == "" {
		return nil
	}
	if s.roles == nil {
		return apperr.E(503, msgRoleNoRepo)
	}
	r, err := s.roles.RoleByID(ctx, roleID)
	if err != nil {
		return roleMigErr(err)
	}
	if r == nil {
		return apperr.NotFound(msgRoleNotFound)
	}
	if len(roleTypes(r.Val("loai_cong_ty"))) == 0 {
		return nil
	}
	loai, ok, err := s.roles.CompanyType(ctx, companyID)
	if err != nil || !ok {
		return err
	}
	return roleFitsErr(r, loai)
}

// ---------- loại công ty ----------

// roleTypes: cột loai_cong_ty đọc từ database / kho giả -> []any chuỗi (không bao giờ nil).
func roleTypes(v any) []any {
	out := []any{}
	switch x := v.(type) {
	case []any:
		for _, it := range x {
			if k := jsval.Str(it); k != "" {
				out = append(out, k)
			}
		}
	case []string:
		for _, k := range x {
			if k != "" {
				out = append(out, k)
			}
		}
	}
	return out
}

// roleFits: vai trò r dùng được cho công ty loại loai (danh sách rỗng = mọi loại).
func roleFits(r *omap.Map, loai string) bool {
	ts := roleTypes(r.Val("loai_cong_ty"))
	if len(ts) == 0 {
		return true
	}
	for _, t := range ts {
		if t == loai {
			return true
		}
	}
	return false
}

// roleFitsErr: roleFits sai -> 400 nêu tên vai trò.
func roleFitsErr(r *omap.Map, loai string) error {
	if roleFits(r, loai) {
		return nil
	}
	return apperr.BadRequest(strings.Replace(fmtRoleTypeDenied, "%s", jsval.Str(r.Val("ten")), 1))
}

var _ contracts.CompanyTyper = (*Service)(nil)

// CompanyType (contracts.CompanyTyper): loại công ty của congTyID theo kho vai trò; chưa có kho -> không có công ty.
func (s *Service) CompanyType(ctx context.Context, congTyID any) (string, bool, error) {
	if s.roles == nil {
		return "", false, nil
	}
	return s.roles.CompanyType(ctx, jsval.Str(congTyID))
}

// SetCompanyTypeChecker: access <- settings (loại công ty do quản trị hệ thống tự thêm); nối trong MODULE WIRING vì settings dựng sau.
func (s *Service) SetCompanyTypeChecker(c contracts.CompanyTypeChecker) { s.ctypes = c }

// roleCompanyTypes: companyTypes gửi lên -> danh sách khoá đã cắt khoảng trắng, bỏ trùng (null / thiếu = rỗng = mọi loại).
// Mỗi khoá phải là loại có sẵn (contracts.IsBuiltinCompanyType) hoặc loại tự thêm (CompanyTypeChecker), không thì 400.
func (s *Service) roleCompanyTypes(ctx context.Context, v any) ([]any, error) {
	out := []any{}
	if jsval.IsNullish(v) {
		return out, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest(msgRoleTypesShape)
	}
	seen := map[string]bool{}
	for _, x := range arr {
		k, ok := x.(string)
		if !ok {
			return nil, apperr.BadRequest(msgRoleTypeBad + jsval.ToString(x))
		}
		k = jsval.Trim(k)
		if seen[k] {
			continue
		}
		valid := k != "" && contracts.IsBuiltinCompanyType(k)
		if !valid && k != "" && s.ctypes != nil {
			c, err := s.ctypes.CustomCompanyType(ctx, k)
			if err != nil {
				return nil, err
			}
			valid = c
		}
		if !valid {
			return nil, apperr.BadRequest(msgRoleTypeBad + k)
		}
		seen[k] = true
		out = append(out, k)
	}
	if len(out) > roleTypesMax {
		return nil, apperr.BadRequest(msgRoleTypesMany)
	}
	return out, nil
}

// roleWriteErr: lỗi ghi vai trò; database chưa migrate 0094 (thiếu cột company_types) -> báo đúng nguyên nhân.
func roleWriteErr(err error) error {
	if thieuCotLoaiCongTy(err) {
		return apperr.New(msgRoleTypesMig + apperr.HDMig)
	}
	return roleMigErr(err)
}

// ---------- route ----------

// roleOut: vai trò -> {id, name, baseRole, grants, sortOrder, userIds, companyTypes}.
func roleOut(r *omap.Map, userIDs []any) *omap.Map {
	g, ok := r.Val("quyen").(*omap.Map)
	if !ok {
		g = omap.New()
	}
	if userIDs == nil {
		userIDs = []any{}
	}
	return omap.Of("id", jsval.Str(r.Val("id")), "name", jsval.Str(r.Val("ten")), "baseRole", jsval.Str(r.Val("cap")), "grants", g,
		"sortOrder", jsval.Num0(r.Val("thu_tu")), "userIds", userIDs, "companyTypes", roleTypes(r.Val("loai_cong_ty")))
}

// roleGate: chỉ super; có kho vai trò.
func (s *Service) roleGate(a *actor.Actor) error {
	if a == nil {
		return apperr.E(401, msgNoAuth, "NOAUTH")
	}
	if !a.IsSuper() {
		return apperr.Forbidden(msgRoleSuper)
	}
	if s.roles == nil {
		return apperr.E(503, msgRoleNoRepo)
	}
	return nil
}

// roleMigErr: chưa chạy migration 0088 -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func roleMigErr(err error) error {
	if thieuBangVaiTro(err) {
		return apperr.New(msgRoleMig + apperr.HDMig)
	}
	return err
}

// roleUsers: id tài khoản theo vai trò (roleID "" = mọi vai trò).
func (s *Service) roleUsers(ctx context.Context, roleID string) (map[string][]any, error) {
	rows, err := s.roles.RoleUsers(ctx, roleID)
	if err != nil {
		return nil, roleMigErr(err)
	}
	out := map[string][]any{}
	for _, u := range rows {
		rid := jsval.Str(u.Val("vai_tro_id"))
		out[rid] = append(out[rid], jsval.Str(u.Val("id")))
	}
	return out, nil
}

// Roles: GET /access/roles -> {roles: [{id, name, baseRole, grants, sortOrder, userIds, companyTypes}]}. Chỉ super.
func (s *Service) Roles(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.roleGate(a); err != nil {
		return nil, err
	}
	rows, err := s.roles.Roles(ctx)
	if err != nil {
		return nil, roleMigErr(err)
	}
	users, err := s.roleUsers(ctx, "")
	if err != nil {
		return nil, err
	}
	list := make([]any, 0, len(rows))
	for _, r := range rows {
		list = append(list, roleOut(r, users[jsval.Str(r.Val("id"))]))
	}
	return omap.Of("roles", list), nil
}

// roleName: tên vai trò gửi lên (đã cắt khoảng trắng) hoặc lỗi 400.
func roleName(v any) (string, error) {
	name := jsval.Trim(jsval.Str(v))
	if name == "" {
		return "", apperr.BadRequest(msgRoleNoName)
	}
	if utf8.RuneCountInString(name) > roleNameMax {
		return "", apperr.BadRequest(msgRoleNameLong)
	}
	return name, nil
}

// roleGrants: grants gửi lên -> bản chuẩn hoá (null / thiếu = không quyền nào).
func roleGrants(v any) (*omap.Map, error) {
	if jsval.IsNullish(v) {
		return omap.New(), nil
	}
	return parseGrants(v)
}

// roleSort: thứ tự gửi lên (số nguyên) hoặc lỗi 400.
func roleSort(v any) (float64, error) {
	if !jsval.IsNumber(v) {
		return 0, apperr.BadRequest(msgRoleSort)
	}
	return float64(int64(jsval.ToNumber(v))), nil
}

// nameTaken: đã có vai trò khác (id khác except) cùng tên, không phân biệt hoa thường -> 409.
func nameTaken(rows []*omap.Map, name, except string) error {
	low := strings.ToLower(name)
	for _, r := range rows {
		if jsval.Str(r.Val("id")) != except && strings.ToLower(jsval.Str(r.Val("ten"))) == low {
			return roleDup(name)
		}
	}
	return nil
}

func roleDup(name string) error { return apperr.E(409, strings.Replace(fmtRoleDup, "%s", name, 1)) }

// CreateRole: POST /access/roles {name, baseRole, grants, sortOrder?, companyTypes?} -> {role}. Chỉ super. Thiếu sortOrder = xếp cuối;
// thiếu companyTypes = mọi loại công ty.
func (s *Service) CreateRole(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.roleGate(a); err != nil {
		return nil, err
	}
	name, err := roleName(body.Val("name"))
	if err != nil {
		return nil, err
	}
	base := jsval.Str(body.Val("baseRole"))
	if !baseRoles[base] {
		return nil, apperr.BadRequest(msgRoleBase)
	}
	g, err := roleGrants(body.Val("grants"))
	if err != nil {
		return nil, err
	}
	types, err := s.roleCompanyTypes(ctx, body.Val("companyTypes"))
	if err != nil {
		return nil, err
	}
	rows, err := s.roles.Roles(ctx)
	if err != nil {
		return nil, roleMigErr(err)
	}
	if err := nameTaken(rows, name, ""); err != nil {
		return nil, err
	}
	var sort float64
	if v := body.Val("sortOrder"); !jsval.IsNullish(v) {
		if sort, err = roleSort(v); err != nil {
			return nil, err
		}
	} else {
		for _, r := range rows {
			if n := jsval.Num0(r.Val("thu_tu")) + 1; n > sort {
				sort = n
			}
		}
	}
	now := s.now()
	row := omap.Of("ten", name, "cap", base, "quyen", g, "thu_tu", sort, "nguoi_tao", a.U, "ngay_tao", now, "cap_nhat", now)
	if len(types) > 0 { // rỗng = mặc định của cột: database chưa migrate 0094 vẫn tạo được vai trò dùng cho mọi loại
		row.Set("loai_cong_ty", types)
	}
	r, err := s.roles.InsertRole(ctx, row)
	if database.CodeOf(err) == "23505" { // 2 lần tạo cùng tên cùng lúc
		return nil, roleDup(name)
	}
	if err != nil {
		return nil, roleWriteErr(err)
	}
	if r == nil {
		return nil, apperr.New("Không tạo được vai trò")
	}
	return omap.Of("role", roleOut(r, nil)), nil
}

// UpdateRole: PATCH /access/roles/:id {name?, grants?, sortOrder?, companyTypes?} -> {role}. Chỉ super. baseRole khác cấp đang lưu -> 400
// (cấp gốc cố định). Quyền mới có hiệu lực ngay với mọi tài khoản gắn vai trò; module không gửi "!" / "^" giữ danh sách đang lưu.
func (s *Service) UpdateRole(ctx context.Context, a *actor.Actor, id string, body *omap.Map) (*omap.Map, error) {
	if err := s.roleGate(a); err != nil {
		return nil, err
	}
	cur, err := s.roles.RoleByID(ctx, id)
	if err != nil {
		return nil, roleMigErr(err)
	}
	if cur == nil {
		return nil, apperr.NotFound(msgRoleNotFound)
	}
	if v := body.Val("baseRole"); !jsval.IsNullish(v) && jsval.Str(v) != jsval.Str(cur.Val("cap")) {
		return nil, apperr.BadRequest(msgRoleBaseFixed)
	}
	patch := omap.New()
	if body.Has("name") {
		name, err := roleName(body.Val("name"))
		if err != nil {
			return nil, err
		}
		rows, err := s.roles.Roles(ctx)
		if err != nil {
			return nil, roleMigErr(err)
		}
		if err := nameTaken(rows, name, jsval.Str(cur.Val("id"))); err != nil {
			return nil, err
		}
		patch.Set("ten", name)
	}
	if body.Has("grants") {
		g, err := roleGrants(body.Val("grants"))
		if err != nil {
			return nil, err
		}
		if !jsval.IsNullish(body.Val("grants")) {
			g = keepStored(g, body.Val("grants"), cur.Val("quyen"))
		}
		patch.Set("quyen", g)
	}
	if v := body.Val("sortOrder"); !jsval.IsNullish(v) {
		n, err := roleSort(v)
		if err != nil {
			return nil, err
		}
		patch.Set("thu_tu", n)
	}
	if body.Has("companyTypes") { // đổi danh sách không gỡ tài khoản đang theo vai trò (chỉ chặn khi gắn mới)
		types, err := s.roleCompanyTypes(ctx, body.Val("companyTypes"))
		if err != nil {
			return nil, err
		}
		patch.Set("loai_cong_ty", types)
	}
	patch.Set("cap_nhat", s.now())
	r, err := s.roles.UpdateRole(ctx, jsval.Str(cur.Val("id")), patch)
	if database.CodeOf(err) == "23505" {
		return nil, roleDup(jsval.Str(patch.Val("ten")))
	}
	if err != nil {
		return nil, roleWriteErr(err)
	}
	if r == nil {
		return nil, apperr.NotFound(msgRoleNotFound)
	}
	reqcache.Forget(ctx, cacheKey)
	users, err := s.roleUsers(ctx, jsval.Str(r.Val("id")))
	if err != nil {
		return nil, err
	}
	return omap.Of("role", roleOut(r, users[jsval.Str(r.Val("id"))])), nil
}

// DeleteRole: DELETE /access/roles/:id -> {id}. Chỉ super. Còn tài khoản gắn vai trò -> 409.
func (s *Service) DeleteRole(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	if err := s.roleGate(a); err != nil {
		return nil, err
	}
	cur, err := s.roles.RoleByID(ctx, id)
	if err != nil {
		return nil, roleMigErr(err)
	}
	if cur == nil {
		return nil, apperr.NotFound(msgRoleNotFound)
	}
	rid := jsval.Str(cur.Val("id"))
	inUse := func() error {
		users, err := s.roleUsers(ctx, rid)
		if err != nil {
			return err
		}
		if n := len(users[rid]); n > 0 {
			return apperr.E(409, strings.Replace(fmtRoleInUse, "%d", jsval.NumberToString(float64(n)), 1))
		}
		return nil
	}
	if err := inUse(); err != nil {
		return nil, err
	}
	ok, err := s.roles.DeleteRole(ctx, rid)
	if database.CodeOf(err) == "23503" { // vừa có tài khoản được gắn vai trò (khoá ngoại ON DELETE RESTRICT)
		if err := inUse(); err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, roleMigErr(err)
	}
	if !ok {
		return nil, apperr.NotFound(msgRoleNotFound)
	}
	reqcache.Forget(ctx, cacheKey)
	return omap.Of("id", rid), nil
}
