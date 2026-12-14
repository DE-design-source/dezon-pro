package users

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Xếp tài khoản vào công ty / vai trò (2026-12-14).

type plRepo struct {
	Repository
	users   map[string]*omap.Map
	codes   map[string]bool // mã công ty đang có
	counts  map[string]int  // số tài khoản (không phải super) của công ty
	admins  int             // số admin đang hoạt động ActiveAdmins trả về
	readErr error           // lỗi đọc database (UsersByUsername / ActiveAdmins / UserByEmailInCompanyExcept)
	errOn   string          // tên hàm trả readErr
	inserts []*omap.Map
	patches []*omap.Map
	audits  []*omap.Map
}

func newPlRepo() *plRepo {
	return &plRepo{
		users: map[string]*omap.Map{
			"n1": omap.Of("id", "n1", "username", "dung.decox", "role", "staff", "cong_ty_id", "c1", "email", "dung@x.vn", "active", true),
			"a1": omap.Of("id", "a1", "username", "ad.decox", "role", "admin", "cong_ty_id", "c1", "active", true),
			"m1": omap.Of("id", "m1", "username", "mai.decox", "role", "subadmin", "cong_ty_id", "c1", "active", true, "vai_tro_id", "r2"),
			"u0": omap.Of("id", "u0", "username", "lan.decox2", "role", "staff", "cong_ty_id", nil, "active", true),
			"u1": omap.Of("id", "u1", "username", "le.xyz", "role", "staff", "cong_ty_id", nil, "active", true),
			"s1": omap.Of("id", "s1", "username", "sa", "role", "super", "cong_ty_id", "c1", "active", true),
			"s2": omap.Of("id", "s2", "username", "sb", "role", "super", "cong_ty_id", nil, "active", true),
		},
		codes:  map[string]bool{"decox": true, "decox2": true},
		counts: map[string]int{},
		admins: 2,
	}
}

func (r *plRepo) UserByID(_ context.Context, id any) (*omap.Map, error) {
	return r.users[jsval.ToString(id)], nil
}

func (r *plRepo) UsersByUsername(_ context.Context, name string) ([]*omap.Map, error) {
	if r.errOn == "UsersByUsername" {
		return nil, r.readErr
	}
	for _, u := range r.users {
		if u.Val("username") == name {
			return []*omap.Map{u}, nil
		}
	}
	return nil, nil
}

func (r *plRepo) UnassignedUsers(context.Context) ([]*omap.Map, error) {
	var out []*omap.Map
	for _, id := range []string{"u0", "u1", "s2", "n1"} { // n1, s2 để kiểm lọc ở service
		out = append(out, r.users[id])
	}
	return out, nil
}

func (r *plRepo) CompanyCodeExists(_ context.Context, code string) (bool, error) {
	return r.codes[code], nil
}

func (r *plRepo) CompanyUserIDs(_ context.Context, ct any) ([]*omap.Map, error) {
	var out []*omap.Map
	for i := 0; i < r.counts[jsval.ToString(ct)]; i++ {
		out = append(out, omap.Of("id", fmt.Sprint(i), "role", "staff"))
	}
	return append(out, omap.Of("id", "s", "role", "super")), nil
}

func (r *plRepo) ActiveAdmins(context.Context, any) ([]*omap.Map, error) {
	if r.errOn == "ActiveAdmins" {
		return nil, r.readErr
	}
	out := []*omap.Map{}
	for i := 0; i < r.admins; i++ {
		out = append(out, omap.Of("id", fmt.Sprint(i)))
	}
	return out, nil
}

func (r *plRepo) UserByEmailInCompanyExcept(_ context.Context, email string, ct, except any) (*omap.Map, error) {
	if r.errOn == "UserByEmailInCompanyExcept" {
		return nil, r.readErr
	}
	for _, u := range r.users {
		if u.Val("email") == email && jsval.StrOr(u.Val("cong_ty_id"), "") == jsval.StrOr(ct, "") && jsval.ToString(u.Val("id")) != jsval.ToString(except) {
			return u, nil
		}
	}
	return nil, nil
}

func (r *plRepo) InsertUser(_ context.Context, row *omap.Map) ([]*omap.Map, error) {
	r.inserts = append(r.inserts, row)
	out := row.Clone()
	out.Set("id", "new")
	return []*omap.Map{out}, nil
}

func (r *plRepo) UpdateUser(_ context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	r.patches = append(r.patches, patch.Clone())
	u := r.users[jsval.ToString(id)]
	if u == nil {
		return nil, nil
	}
	u = u.Clone()
	for _, k := range patch.Keys() {
		u.Set(k, patch.Val(k))
	}
	r.users[jsval.ToString(id)] = u
	return []*omap.Map{u}, nil
}

func (r *plRepo) InsertAudit(_ context.Context, row *omap.Map) error {
	r.audits = append(r.audits, row)
	return nil
}

// plCompanies: id -> {ma, gioiHanUser}.
type plCompanies map[string]*omap.Map

func (m plCompanies) GetCongTy(_ context.Context, id any) (*omap.Map, error) {
	return m[jsval.ToString(id)], nil
}
func (plCompanies) HetHan(*omap.Map) bool { return false }

// plRoles: vai trò tự tạo id -> cấp gốc.
type plRoles map[string]string

func (m plRoles) CustomRoleBase(_ context.Context, id string) (string, bool, error) {
	b, ok := m[id]
	return b, ok, nil
}

type plDropper struct{ calls []string }

func (d *plDropper) DropUserAccess(_ context.Context, ct, uid any) error {
	d.calls = append(d.calls, jsval.ToString(ct)+"|"+jsval.ToString(uid))
	return nil
}

// plAccess: AccessGranter ghi lời gọi FreezeGrantsBy / ReleaseGrantsBy.
type plAccess struct{ frozen, released []string }

func (*plAccess) CheckLegacyPerms(context.Context, *actor.Actor, any, any) error { return nil }
func (g *plAccess) FreezeGrantsBy(_ context.Context, id any) error {
	g.frozen = append(g.frozen, jsval.ToString(id))
	return nil
}
func (*plAccess) CheckUserWithin(context.Context, *actor.Actor, any) error { return nil }
func (*plAccess) PinGrantedBy(context.Context, *actor.Actor, any) error    { return nil }
func (g *plAccess) ReleaseGrantsBy(_ context.Context, _ *actor.Actor, id any) error {
	g.released = append(g.released, jsval.ToString(id))
	return nil
}

type plSessions struct{ forgot []string }

func (p *plSessions) ForgetSession(uid any) { p.forgot = append(p.forgot, jsval.ToString(uid)) }
func (*plSessions) RevokeUserSessions(context.Context, any, string) error {
	return nil
}

type plFix struct {
	s    *Service
	r    *plRepo
	drop *plDropper
	acc  *plAccess
	sess *plSessions
}

func newPl() plFix {
	f := plFix{r: newPlRepo(), drop: &plDropper{}, acc: &plAccess{}, sess: &plSessions{}}
	f.s = &Service{repo: f.r, access: f.acc, sessions: f.sess, companies: plCompanies{
		"c1": omap.Of("id", "c1", "ma", "decox"),
		"c2": omap.Of("id", "c2", "ma", "decox2", "gioiHanUser", 3.0),
	}}
	f.s.SetCustomRoleReader(plRoles{"r1": "staff", "r2": "subadmin", "r3": "admin"})
	f.s.SetUserAccessDropper(f.drop)
	return f
}

func plSuper() (context.Context, *actor.Actor) {
	return tenant.With(context.Background(), tenant.Ctx{UID: "s1", Role: "super"}), &actor.Actor{UID: "s1", U: "sa", R: "super"}
}

func statusOf(err error) int { st, _ := apperr.Status(err); return st }

func TestUnassignedUsers(t *testing.T) {
	f := newPl()
	ctx, sup := plSuper()
	out, err := f.s.UnassignedUsers(ctx, sup)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, u := range out.Val("users").([]any) {
		ids = append(ids, jsval.ToString(jsval.AsMap(u).Val("id")))
	}
	if strings.Join(ids, ",") != "u0,u1" {
		t.Errorf("chưa thuộc công ty = %v, muốn u0,u1 (không gồm super, không gồm tài khoản có công ty)", ids)
	}
	for _, a := range []*actor.Actor{{UID: "a1", R: "admin", CT: "c1"}, {UID: "m1", R: "subadmin", CT: "c1"}, nil} {
		if _, err := f.s.UnassignedUsers(ctx, a); statusOf(err) != 403 {
			t.Errorf("%v: lỗi %v, muốn 403", a, err)
		}
	}
}

func TestCreatePlaced(t *testing.T) {
	ctx, sup := plSuper()
	base := func(kv ...any) *omap.Map {
		m := omap.Of("username", "Hoa", "password", "1234", "hoTen", "Hoa", "role", "staff", "congTyId", "c1")
		for i := 0; i+1 < len(kv); i += 2 {
			m.Set(kv[i].(string), kv[i+1])
		}
		return m
	}
	ok := []struct {
		n                  string
		data               *omap.Map
		name, role, ct, rl any
	}{
		{"có công ty: nối đuôi", base(), "hoa.decox", "staff", "c1", nil},
		{"chưa thuộc công ty: tên trần", base("congTyId", nil), "hoa", "staff", nil, nil},
		{"congTyId rỗng = chưa thuộc", base("congTyId", " "), "hoa", "staff", nil, nil},
		{"vai trò tự tạo: cấp gốc", base("roleId", "r2"), "hoa.decox", "subadmin", "c1", "r2"},
		{"admin", base("role", "admin", "congTyId", "c2"), "hoa.decox2", "admin", "c2", nil},
	}
	for _, c := range ok {
		f := newPl()
		out, err := f.s.CreatePlaced(ctx, sup, c.data)
		if err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		row := f.r.inserts[0]
		var rl any
		if row.Has("vai_tro_id") {
			rl = row.Val("vai_tro_id")
		}
		if row.Val("username") != c.name || row.Val("role") != c.role || row.Val("cong_ty_id") != c.ct || rl != c.rl {
			t.Errorf("%s: ghi %s", c.n, plJSON(row))
		}
		if u := jsval.AsMap(out.Val("user")); u == nil || u.Val("username") != c.name {
			t.Errorf("%s: trả %v", c.n, out)
		}
	}
	bad := []struct {
		n    string
		data *omap.Map
		st   int
		msg  string
	}{
		{"tên ngắn", base("username", "ab"), 400, msgUsername},
		{"mật khẩu ngắn", base("password", "12"), 400, msgPwMin},
		{"vai trò lạ", base("role", "super"), 400, msgPlaceRole},
		{"thiếu vai trò", base("role", nil), 400, msgPlaceRole},
		{"vai trò tự tạo không có", base("roleId", "rx"), 400, msgPlaceRoleID},
		{"công ty không có", base("congTyId", "cx"), 400, msgPlaceCt},
		{"trùng tên", base("username", "dung"), 409, msgUsernameDup("dung.decox")},
		{"trùng tên khi chưa thuộc công ty", base("username", "lan.decox2", "congTyId", nil), 409, msgUsernameDup("lan.decox2")},
		{"trùng email trong công ty", base("email", "DUNG@x.vn"), 409, msgEmailDup},
		{"email sai", base("email", "abc"), 400, msgEmailBad},
	}
	for _, c := range bad {
		f := newPl()
		_, err := f.s.CreatePlaced(ctx, sup, c.data)
		if statusOf(err) != c.st || errStr(err) != c.msg || len(f.r.inserts) != 0 {
			t.Errorf("%s: %d %v, muốn %d %q; đã ghi %d", c.n, statusOf(err), err, c.st, c.msg, len(f.r.inserts))
		}
	}
	// gói c2 có 3 suất: đã 3 nhân viên -> 409
	f := newPl()
	f.r.counts["c2"] = 3
	if _, err := f.s.CreatePlaced(ctx, sup, base("congTyId", "c2")); statusOf(err) != 409 || len(f.r.inserts) != 0 {
		t.Errorf("đủ suất: %v", err)
	}
	f = newPl()
	if _, err := f.s.CreatePlaced(ctx, &actor.Actor{UID: "a1", R: "admin", CT: "c1"}, base()); statusOf(err) != 403 {
		t.Errorf("admin công ty: %v, muốn 403", err)
	}
	// chưa nối vai trò tự tạo
	f = newPl()
	f.s.roles = nil
	if _, err := f.s.CreatePlaced(ctx, sup, base("roleId", "r1")); statusOf(err) != 503 {
		t.Errorf("chưa nối vai trò: %v, muốn 503", err)
	}
}

func TestPlacement(t *testing.T) {
	ctx, sup := plSuper()
	cases := []struct {
		n     string
		id    string
		data  *omap.Map
		patch string // patch ghi (JSON); "" = không ghi
		drop  string
	}{
		// đổi công ty: quyền riêng (perms) và cờ duyệt sản phẩm không theo sang
		{"sang công ty khác: đổi đuôi", "n1", omap.Of("congTyId", "c2", "role", "staff"),
			`{"cong_ty_id":"c2","username":"dung.decox2","perms":"","duoc_duyet_sp":false}`, "c1|n1"},
		{"sang chưa thuộc công ty: bỏ đuôi", "n1", omap.Of("congTyId", nil, "role", "staff"),
			`{"cong_ty_id":null,"username":"dung","perms":"","duoc_duyet_sp":false}`, "c1|n1"},
		{"từ chưa thuộc công ty, đuôi là mã công ty: thay đuôi", "u0", omap.Of("congTyId", "c1", "role", "staff"),
			`{"cong_ty_id":"c1","username":"lan.decox","perms":"","duoc_duyet_sp":false}`, ""},
		{"từ chưa thuộc công ty, đuôi không phải mã: giữ rồi nối", "u1", omap.Of("congTyId", "c1", "role", "subadmin"),
			`{"role":"subadmin","cong_ty_id":"c1","username":"le.xyz.decox","perms":"","duoc_duyet_sp":false}`, ""},
		{"admin sang công ty khác", "a1", omap.Of("congTyId", "c2", "role", "admin"),
			`{"cong_ty_id":"c2","username":"ad.decox2","perms":"","duoc_duyet_sp":false}`, "c1|a1"},
		{"sang công ty khác theo vai trò tự tạo: xoá quyền 1 lần ở công ty cũ", "n1", omap.Of("congTyId", "c2", "roleId", "r2"),
			`{"role":"subadmin","cong_ty_id":"c2","username":"dung.decox2","perms":"","duoc_duyet_sp":false,"vai_tro_id":"r2"}`, "c1|n1"},
		{"đổi vai trò trong công ty", "n1", omap.Of("congTyId", "c1", "role", "admin"), `{"role":"admin","perms":""}`, ""},
		// gắn vai trò tự tạo trong cùng công ty: bỏ perms + xoá quyền riêng ở công ty hiện tại, giữ duoc_duyet_sp
		{"vai trò tự tạo: cấp gốc + liên kết", "n1", omap.Of("congTyId", "c1", "role", "admin", "roleId", "r2"),
			`{"role":"subadmin","vai_tro_id":"r2","perms":""}`, "c1|n1"},
		{"đổi sang vai trò tự tạo khác", "m1", omap.Of("congTyId", "c1", "roleId", "r1"),
			`{"role":"staff","vai_tro_id":"r1","perms":""}`, "c1|m1"},
		{"chưa thuộc công ty gắn vai trò tự tạo: không có công ty để xoá quyền", "u0", omap.Of("congTyId", nil, "roleId", "r1"),
			`{"vai_tro_id":"r1","perms":""}`, ""},
		{"bỏ vai trò tự tạo, giữ cấp", "m1", omap.Of("congTyId", "c1", "role", "subadmin", "roleId", nil), `{"vai_tro_id":null}`, ""},
		{"không đổi gì", "n1", omap.Of("congTyId", "c1", "role", "staff"), "", ""},
		{"đã theo đúng vai trò", "m1", omap.Of("congTyId", "c1", "roleId", "r2"), "", ""},
	}
	for _, c := range cases {
		f := newPl()
		out, err := f.s.Placement(ctx, sup, c.id, c.data)
		if err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		got := ""
		if len(f.r.patches) > 0 {
			got = plJSON(f.r.patches[0])
		}
		if got != c.patch || len(f.r.patches) > 1 {
			t.Errorf("%s: ghi %s (%d lần), muốn %s", c.n, got, len(f.r.patches), c.patch)
		}
		if d := strings.Join(f.drop.calls, ","); d != c.drop {
			t.Errorf("%s: xoá quyền %q, muốn %q", c.n, d, c.drop)
		}
		u := jsval.AsMap(out.Val("user"))
		if u == nil || u.Val("id") != c.id {
			t.Errorf("%s: trả %v", c.n, out)
		}
		if c.patch != "" && (len(f.sess.forgot) == 0 || len(f.r.audits) == 0) {
			t.Errorf("%s: phải quên phiên + ghi nhật ký", c.n)
		}
	}

	bad := []struct {
		n     string
		id    string
		data  *omap.Map
		st    int
		msg   string
		setup func(f plFix)
	}{
		{"tài khoản super", "s1", omap.Of("congTyId", "c2", "role", "staff"), 400, msgPlaceSuper, nil},
		{"super chưa thuộc công ty", "s2", omap.Of("congTyId", "c2", "role", "staff"), 400, msgPlaceSuper, nil},
		{"không có tài khoản", "zz", omap.Of("congTyId", "c2", "role", "staff"), 404, msgNotFound, nil},
		{"vai trò lạ", "n1", omap.Of("congTyId", "c2", "role", "super"), 400, msgPlaceRole, nil},
		{"vai trò tự tạo không có", "n1", omap.Of("congTyId", "c2", "roleId", "rx"), 400, msgPlaceRoleID, nil},
		{"trùng tên ở công ty mới", "n1", omap.Of("congTyId", "c2", "role", "staff"), 409, msgUsernameDup("dung.decox2"), func(f plFix) {
			f.r.users["n9"] = omap.Of("id", "n9", "username", "dung.decox2", "role", "staff", "cong_ty_id", "c2")
		}},
		{"công ty mới đủ suất", "n1", omap.Of("congTyId", "c2", "role", "staff"), 409, "", func(f plFix) { f.r.counts["c2"] = 3 }},
		{"admin cuối rời công ty", "a1", omap.Of("congTyId", "c2", "role", "admin"), 409, msgLastAdmin, func(f plFix) { f.r.admins = 1 }},
		{"admin cuối bị hạ", "a1", omap.Of("congTyId", "c1", "role", "staff"), 409, msgLastAdmin, func(f plFix) { f.r.admins = 1 }},
		{"admin cuối sang chưa thuộc công ty", "a1", omap.Of("congTyId", nil, "role", "admin"), 409, msgLastAdmin, func(f plFix) { f.r.admins = 1 }},
		{"trùng email ở công ty mới", "n1", omap.Of("congTyId", "c2", "role", "staff"), 409, msgEmailDup, func(f plFix) {
			f.r.users["n9"] = omap.Of("id", "n9", "username", "x.decox2", "role", "staff", "cong_ty_id", "c2", "email", "dung@x.vn")
		}},
	}
	for _, c := range bad {
		f := newPl()
		if c.setup != nil {
			c.setup(f)
		}
		_, err := f.s.Placement(ctx, sup, c.id, c.data)
		if statusOf(err) != c.st || (c.msg != "" && errStr(err) != c.msg) || len(f.r.patches) != 0 || len(f.drop.calls) != 0 {
			t.Errorf("%s: %d %v, muốn %d %q; đã ghi %d, xoá quyền %v", c.n, statusOf(err), err, c.st, c.msg, len(f.r.patches), f.drop.calls)
		}
	}

	// admin được giao duyệt sản phẩm gắn vai trò tự tạo cấp admin trong cùng công ty: giữ cờ duyệt
	f := newPl()
	f.r.users["a1"].Set("duoc_duyet_sp", true).Set("perms", "x")
	if _, err := f.s.Placement(ctx, sup, "a1", omap.Of("congTyId", "c1", "roleId", "r3")); err != nil || len(f.r.patches) != 1 ||
		f.r.patches[0].Has("duoc_duyet_sp") || f.r.users["a1"].Val("duoc_duyet_sp") != true || f.r.users["a1"].Val("perms") != "" {
		t.Errorf("gắn vai trò cùng công ty: %v %v", err, f.r.patches)
	}

	// phần trước đuôi quá ngắn: sang chưa thuộc công ty thì giữ nguyên tên
	f = newPl()
	if _, err := f.s.Placement(ctx, sup, "a1", omap.Of("congTyId", nil, "role", "admin")); err != nil || len(f.r.patches) != 1 ||
		f.r.patches[0].Has("username") {
		t.Errorf("tên ngắn sang chưa thuộc công ty: %v %v", err, f.r.patches)
	}

	// admin chưa thuộc công ty: không vướng "admin cuối" (không có công ty cũ)
	f = newPl()
	f.r.admins = 1
	f.r.users["u2"] = omap.Of("id", "u2", "username", "boss", "role", "admin", "cong_ty_id", nil, "active", true)
	if _, err := f.s.Placement(ctx, sup, "u2", omap.Of("congTyId", "c1", "role", "admin")); err != nil {
		t.Errorf("admin chưa thuộc công ty vào công ty: %v", err)
	}

	// admin rời công ty / bị hạ subadmin: cắt sẵn quyền nhân viên do nó cấp; hạ subadmin thì chuyển người cấp
	f = newPl()
	if _, err := f.s.Placement(ctx, sup, "a1", omap.Of("congTyId", "c2", "role", "admin")); err != nil || strings.Join(f.acc.frozen, ",") != "a1" {
		t.Errorf("admin chuyển công ty: %v, cắt quyền %v", err, f.acc.frozen)
	}
	f = newPl()
	if _, err := f.s.Placement(ctx, sup, "a1", omap.Of("congTyId", "c1", "role", "subadmin")); err != nil ||
		strings.Join(f.acc.frozen, ",") != "a1" || strings.Join(f.acc.released, ",") != "a1" {
		t.Errorf("admin hạ subadmin: %v, cắt %v, chuyển người cấp %v", err, f.acc.frozen, f.acc.released)
	}
	f = newPl()
	if _, err := f.s.Placement(ctx, sup, "n1", omap.Of("congTyId", "c2", "role", "staff")); err != nil || len(f.acc.frozen) != 0 {
		t.Errorf("nhân viên chuyển công ty: không cắt quyền ai, đã cắt %v", f.acc.frozen)
	}
	// không phải super
	f = newPl()
	if _, err := f.s.Placement(ctx, &actor.Actor{UID: "a1", R: "admin", CT: "c1"}, "n1", omap.Of("congTyId", "c2", "role", "staff")); statusOf(err) != 403 {
		t.Errorf("admin công ty: %v, muốn 403", err)
	}
}

// PATCH /users/:id đổi vai trò khác cấp gốc của vai trò tự tạo đang theo -> bỏ liên kết; giữ cấp -> giữ.
func TestUpdateGatedUnlinksRole(t *testing.T) {
	ctx, sup := plSuper()
	f := newPl()
	if _, err := f.s.AdminUpdateUserGated(ctx, sup, "m1", omap.Of("role", "staff")); err != nil {
		t.Fatal(err)
	}
	if f.r.users["m1"].Val("vai_tro_id") != nil {
		t.Errorf("đổi cấp: vẫn theo vai trò %v", f.r.users["m1"].Val("vai_tro_id"))
	}
	f = newPl()
	if _, err := f.s.AdminUpdateUserGated(ctx, sup, "m1", omap.Of("role", "subadmin", "hoTen", "Mai")); err != nil {
		t.Fatal(err)
	}
	if f.r.users["m1"].Val("vai_tro_id") != "r2" {
		t.Errorf("giữ cấp: mất liên kết vai trò")
	}
	// chưa nối CustomRoleReader: so với vai trò trước khi sửa
	f = newPl()
	f.s.roles = nil
	if _, err := f.s.AdminUpdateUserGated(ctx, sup, "m1", omap.Of("role", "admin")); err != nil {
		t.Fatal(err)
	}
	if f.r.users["m1"].Val("vai_tro_id") != nil {
		t.Errorf("không có reader, đổi cấp: vẫn theo vai trò")
	}
}

// HTTP: 3 route chỉ super (admin / subadmin / nhân viên nhận 403 "Chỉ quản trị hệ thống"); super nhận {"ok":true,"result":...}.
func TestPlacementHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newPl()
	call := func(a *actor.Actor, method, path, body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		f.s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	reqs := []struct{ m, p, b string }{
		{"GET", "/api/v1/users/unassigned", ""},
		{"POST", "/api/v1/users/placed", `{"username":"hoa","password":"1234","role":"staff","congTyId":null}`},
		{"PUT", "/api/v1/users/n1/placement", `{"congTyId":"c2","role":"staff"}`},
	}
	for _, a := range []*actor.Actor{{UID: "a1", R: "admin", CT: "c1"}, {UID: "m1", R: "subadmin", CT: "c1"}, {UID: "n1", R: "staff", CT: "c1"}} {
		for _, r := range reqs {
			if code, out := call(a, r.m, r.p, r.b); code != 403 || out != `{"error":"Chỉ quản trị hệ thống"}` {
				t.Errorf("%s %s %s: %d %s", a.R, r.m, r.p, code, out)
			}
		}
	}
	if len(f.r.inserts)+len(f.r.patches) != 0 {
		t.Fatal("bị chặn mà vẫn ghi")
	}
	sup := &actor.Actor{UID: "s1", U: "sa", R: "super"}
	if code, out := call(sup, reqs[0].m, reqs[0].p, ""); code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"users":[{"id":"u0",`) {
		t.Errorf("super GET: %d %s", code, out)
	}
	if code, out := call(sup, reqs[1].m, reqs[1].p, reqs[1].b); code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"user":{"id":"new","username":"hoa",`) {
		t.Errorf("super POST: %d %s", code, out)
	}
	if code, out := call(sup, reqs[2].m, reqs[2].p, reqs[2].b); code != 200 || !strings.Contains(out, `"username":"dung.decox2"`) {
		t.Errorf("super PUT: %d %s", code, out)
	}
	if code, out := call(sup, "PUT", "/api/v1/users/s1/placement", `{"congTyId":"c2","role":"staff"}`); code != 400 || out != `{"error":"`+msgPlaceSuper+`"}` {
		t.Errorf("super kéo super: %d %s", code, out)
	}
}

func plJSON(m *omap.Map) string {
	s, _ := omap.MarshalString(m)
	return s
}

// Lỗi đọc database khi kiểm trùng tên / email / admin cuối: trả nguyên lỗi (500), không đổi thành 409; không ghi gì.
func TestPlacementReadErrNot409(t *testing.T) {
	ctx, sup := plSuper()
	boom := errors.New("lỗi đọc database")
	cases := []struct {
		n, on string
		run   func(f plFix) error
	}{
		{"tạo: trùng email", "UserByEmailInCompanyExcept", func(f plFix) error {
			_, err := f.s.CreatePlaced(ctx, sup, omap.Of("username", "hoa", "password", "1234", "role", "staff", "congTyId", "c1", "email", "hoa@x.vn"))
			return err
		}},
		{"tạo: trùng tên", "UsersByUsername", func(f plFix) error {
			_, err := f.s.CreatePlaced(ctx, sup, omap.Of("username", "hoa", "password", "1234", "role", "staff", "congTyId", "c1"))
			return err
		}},
		{"xếp: trùng email ở công ty mới", "UserByEmailInCompanyExcept", func(f plFix) error {
			_, err := f.s.Placement(ctx, sup, "n1", omap.Of("congTyId", "c2", "role", "staff"))
			return err
		}},
		{"xếp: admin cuối", "ActiveAdmins", func(f plFix) error {
			_, err := f.s.Placement(ctx, sup, "a1", omap.Of("congTyId", "c1", "role", "staff"))
			return err
		}},
		{"xếp: trùng tên ở công ty mới", "UsersByUsername", func(f plFix) error {
			_, err := f.s.Placement(ctx, sup, "n1", omap.Of("congTyId", "c2", "role", "staff"))
			return err
		}},
	}
	for _, c := range cases {
		f := newPl()
		f.r.readErr, f.r.errOn = boom, c.on
		err := c.run(f)
		if !errors.Is(err, boom) || statusOf(err) != 500 || len(f.r.inserts)+len(f.r.patches) != 0 || len(f.drop.calls) != 0 {
			t.Errorf("%s: %d %v, muốn 500 nguyên lỗi đọc; đã ghi %d", c.n, statusOf(err), err, len(f.r.inserts)+len(f.r.patches))
		}
	}
	// lỗi nghiệp vụ vẫn 409
	if err := conflict(errors.New(msgLastAdmin), msgLastAdmin); statusOf(err) != 409 || errStr(err) != msgLastAdmin {
		t.Errorf("admin cuối: %v", err)
	}
	if err := conflict(boom, msgEmailDup); err != boom {
		t.Errorf("lỗi khác: %v", err)
	}
}
