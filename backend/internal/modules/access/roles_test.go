package access

import (
	"context"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ---------- kho giả có vai trò ----------

type roleFake struct {
	*fakeRepo
	roles   map[string]*omap.Map
	seq     int
	dropped []string
}

func newRoleFake() *roleFake {
	return &roleFake{fakeRepo: newFake(), roles: map[string]*omap.Map{}}
}

// role: thêm vai trò id với cấp gốc base và quyền g.
func (f *roleFake) role(id, name, base string, g *omap.Map) *roleFake {
	f.roles[id] = omap.Of("id", id, "ten", name, "cap", base, "quyen", g, "thu_tu", float64(len(f.roles)))
	return f
}

// link: gắn tài khoản uid vào vai trò rid ("" = gỡ).
func (f *roleFake) link(uid, rid string) *roleFake {
	var v any
	if rid != "" {
		v = rid
	}
	f.users[uid] = f.users[uid].Clone().Set("vai_tro_id", v)
	return f
}

func (f *roleFake) Roles(context.Context) ([]*omap.Map, error) {
	out := make([]*omap.Map, 0, len(f.roles))
	for _, r := range f.roles {
		out = append(out, r.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return jsval.Num0(out[i].Val("thu_tu")) < jsval.Num0(out[j].Val("thu_tu")) })
	return out, nil
}
func (f *roleFake) RoleByID(_ context.Context, id string) (*omap.Map, error) {
	if r := f.roles[id]; r != nil {
		return r.Clone(), nil
	}
	return nil, nil
}
func (f *roleFake) CompanyType(_ context.Context, id string) (string, bool, error) {
	c := f.companies[id]
	if c == nil {
		return "", false, nil
	}
	return jsval.Str(c.Val("phan_loai")), true, nil
}
func (f *roleFake) InsertRole(_ context.Context, row *omap.Map) (*omap.Map, error) {
	f.seq++
	id := "r" + jsval.NumberToString(float64(100+f.seq))
	r := row.Clone().Set("id", id)
	f.roles[id] = r
	return r.Clone(), nil
}
func (f *roleFake) UpdateRole(_ context.Context, id string, patch *omap.Map) (*omap.Map, error) {
	r := f.roles[id]
	if r == nil {
		return nil, nil
	}
	for _, k := range patch.Keys() {
		r.Set(k, patch.Val(k))
	}
	return r.Clone(), nil
}
func (f *roleFake) DeleteRole(_ context.Context, id string) (bool, error) {
	_, ok := f.roles[id]
	delete(f.roles, id)
	return ok, nil
}
func (f *roleFake) RoleUsers(_ context.Context, roleID string) ([]*omap.Map, error) {
	ids := make([]string, 0, len(f.users))
	for id := range f.users {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := []*omap.Map{}
	for _, id := range ids {
		rid := jsval.Str(f.users[id].Val("vai_tro_id"))
		if rid != "" && (roleID == "" || rid == roleID) {
			out = append(out, omap.Of("id", id, "vai_tro_id", rid))
		}
	}
	return out, nil
}
func (f *roleFake) DropUserAccess(_ context.Context, ct, uid string) error {
	f.dropped = append(f.dropped, ct+"|"+uid)
	delete(f.grants, ct+"|"+uid)
	return nil
}

func roleSvc(f *roleFake) *Service {
	s := New(Deps{Repo: f})
	s.now = func() string { return "2026-12-14T00:00:00.000Z" }
	return s
}

// roleWorld: công ty c1 (trần: QS bóc tách xem + sửa, sản phẩm xem + sửa), admin a1, nhân viên u1 (có dòng riêng rộng), super s1;
// vai trò r1 "Kỹ sư QS" cấp staff, r2 "Quản lý" cấp admin.
func roleWorld() *roleFake {
	f := newRoleFake()
	f.company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "boc", "c1").user("u2", "staff", "", "c1").
		user("s1", "super", "", "")
	f.grant("c1", "", g("qs.boc:view,edit;qs.sanpham:view,edit"), "s1")
	f.grant("c1", "u1", g("qs.boc:view,edit;qs.sanpham:view,edit"), "a1")
	f.role("r1", "Kỹ sư QS", "staff", g("qs.boc:view,edit,delete;qs.sanpham:view;hr.*:view"))
	f.role("r2", "Quản lý", "admin", g("qs.boc:view"))
	return f
}

// Tài khoản gắn vai trò: quyền thực = trần công ty ∩ quyền vai trò, bỏ qua dòng riêng; sửa vai trò có hiệu lực ngay; gỡ vai trò
// thì về dòng riêng như cũ.
func TestRoleEffective(t *testing.T) {
	f := roleWorld()
	s := roleSvc(f)
	ctx := context.Background()
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","edit"],"sanpham":["view","edit"]}}` {
		t.Fatalf("chưa gắn vai trò = %s", got)
	}
	f.link("u1", "r1")
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","edit"],"sanpham":["view"]}}` {
		t.Errorf("theo vai trò = trần ∩ vai trò: %s", got)
	}
	u1 := &actor.Actor{UID: "u1", U: "nv", R: "staff", CT: "c1"}
	if ok, _ := s.Can(ctx, u1, "qs", "sanpham", "edit"); ok {
		t.Error("vai trò không cấp sửa sản phẩm mà Can = true")
	}
	if ok, _ := s.LegacyAny(ctx, u1, "qs"); ok {
		t.Error("tài khoản theo vai trò không phải tài khoản cách cũ")
	}
	// sửa quyền vai trò: có hiệu lực ngay
	if _, err := s.UpdateRole(ctx, superA, "r1", omap.Of("grants", g("qs.sanpham:view,edit"))); err != nil {
		t.Fatal(err)
	}
	if got := eff(t, s, "u1"); got != `{"qs":{"sanpham":["view","edit"]}}` {
		t.Errorf("sau khi sửa vai trò = %s", got)
	}
	// admin theo vai trò cấp admin: dòng riêng bị bỏ qua
	f.grant("c1", "a1", g("qs.boc:view,edit"), "s1")
	f.link("a1", "r2")
	if got := eff(t, s, "a1"); got != `{"qs":{"boc":["view"]}}` {
		t.Errorf("admin theo vai trò = %s", got)
	}
	// nhân viên do admin theo vai trò cấp: giới hạn theo quyền vai trò của admin
	f.grant("c1", "u2", g("qs.boc:view,edit"), "a1")
	if got := eff(t, s, "u2"); got != `{"qs":{"boc":["view"]}}` {
		t.Errorf("nhân viên do admin theo vai trò cấp = %s", got)
	}
	// vai trò mất (dữ liệu hỏng): đóng
	delete(f.roles, "r2")
	if got := eff(t, s, "a1"); got != `{}` {
		t.Errorf("vai trò mất = %s", got)
	}
	// người cấp a1 gắn vai trò đã mất: nhân viên do a1 cấp cũng không còn quyền
	f.link("u1", "")
	if got := eff(t, s, "u1"); got != `{}` {
		t.Errorf("người cấp theo vai trò đã mất = %s", got)
	}
	// gỡ vai trò (a1 về dòng riêng qs.boc xem + sửa): u1 về dòng riêng, cắt theo a1
	f.link("a1", "")
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","edit"]}}` {
		t.Errorf("gỡ vai trò = %s", got)
	}
	// không có kho vai trò: tài khoản gắn vai trò không có quyền gì
	f.link("u1", "r1")
	s2 := New(Deps{Repo: f.fakeRepo})
	if got := eff(t, s2, "u1"); got != `{}` {
		t.Errorf("không có kho vai trò = %s", got)
	}
}

// GET /users/:id/access của tài khoản theo vai trò: grants = quyền vai trò, thêm roleId, roleName ở cuối; PUT -> 409 (kể cả super).
func TestRoleUserAccess(t *testing.T) {
	f := roleWorld().link("u1", "r1")
	s := roleSvc(f)
	ctx := context.Background()
	out, err := s.UserAccess(ctx, superA, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(out.Keys(), ","); got != "grants,effective,roleId,roleName" {
		t.Errorf("khoá = %s", got)
	}
	if out.Val("roleId") != "r1" || out.Val("roleName") != "Kỹ sư QS" {
		t.Errorf("vai trò = %v %v", out.Val("roleId"), out.Val("roleName"))
	}
	if got := js(t, out.Val("grants")); got != js(t, f.roles["r1"].Val("quyen")) {
		t.Errorf("grants = %s", got)
	}
	for _, a := range []*actor.Actor{superA, adminA} {
		_, err := s.SetUserAccess(ctx, a, "u1", g("qs.boc:view"))
		if status(err) != 409 || err.Error() != `Tài khoản đang theo vai trò "Kỹ sư QS" - sửa quyền ở vai trò trong tab Công ty.` {
			t.Errorf("%s PUT = %v", a.R, err)
		}
	}
	if len(f.calls) != 0 {
		t.Errorf("không được ghi: %v", f.calls)
	}
	// nhân viên không gắn vai trò: như cũ, không có roleId
	out, err = s.UserAccess(ctx, superA, "u2")
	if err != nil || out.Has("roleId") {
		t.Errorf("u2 = %v %v", out, err)
	}
	// PinGrantedBy bỏ qua tài khoản theo vai trò
	if err := s.PinGrantedBy(ctx, subA, "u1"); err != nil || len(f.calls) != 0 {
		t.Errorf("pin = %v %v", err, f.calls)
	}
}

// CRUD vai trò: kiểm đầu vào, trùng tên không phân biệt hoa thường, cấp gốc cố định, xoá khi còn tài khoản, chỉ super.
func TestRoleCRUD(t *testing.T) {
	f := roleWorld().link("u1", "r1").link("u2", "r1")
	s := roleSvc(f)
	ctx := context.Background()

	out, err := s.Roles(ctx, superA)
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); got != `{"roles":[{"id":"r1","name":"Kỹ sư QS","baseRole":"staff","grants":`+js(t, f.roles["r1"].Val("quyen"))+
		`,"sortOrder":0,"userIds":["u1","u2"],"companyTypes":[]},{"id":"r2","name":"Quản lý","baseRole":"admin","grants":{"qs":{"boc":["view"]}},`+
		`"sortOrder":1,"userIds":[],"companyTypes":[]}]}` {
		t.Errorf("danh sách = %s", got)
	}
	for _, a := range []*actor.Actor{adminA, staffA, subA} {
		if _, err := s.Roles(ctx, a); status(err) != 403 {
			t.Errorf("%s xem vai trò = %v", a.R, err)
		}
		if _, err := s.CreateRole(ctx, a, omap.Of("name", "X", "baseRole", "staff")); status(err) != 403 {
			t.Errorf("%s tạo vai trò = %v", a.R, err)
		}
	}

	bad := []struct {
		name string
		body *omap.Map
		code int
		msg  string
	}{
		{"thiếu tên", omap.Of("name", "  ", "baseRole", "staff"), 400, msgRoleNoName},
		{"tên dài", omap.Of("name", strings.Repeat("a", 81), "baseRole", "staff"), 400, msgRoleNameLong},
		{"cấp sai", omap.Of("name", "Mới", "baseRole", "super"), 400, msgRoleBase},
		{"thiếu cấp", omap.Of("name", "Mới"), 400, msgRoleBase},
		{"quyền lạ", omap.Of("name", "Mới", "baseRole", "staff", "grants", omap.Of("khongco", omap.New())), 400, "Phân hệ không có trong danh mục quyền: khongco"},
		{"trùng tên", omap.Of("name", " kỹ SƯ qs ", "baseRole", "staff"), 409, `Vai trò "kỹ SƯ qs" đã có.`},
		{"thứ tự sai", omap.Of("name", "Mới", "baseRole", "staff", "sortOrder", "x"), 400, msgRoleSort},
	}
	for _, c := range bad {
		if _, err := s.CreateRole(ctx, superA, c.body); status(err) != c.code || err.Error() != c.msg {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if len(f.roles) != 2 {
		t.Fatalf("tạo lỗi mà vẫn ghi: %d", len(f.roles))
	}

	out, err = s.CreateRole(ctx, superA, omap.Of("name", " Kế toán ", "baseRole", "subadmin", "grants", g("qs.boc:view")))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); got != `{"role":{"id":"r101","name":"Kế toán","baseRole":"subadmin","grants":{"qs":{"boc":["view"]}},"sortOrder":2,"userIds":[],"companyTypes":[]}}` {
		t.Errorf("tạo = %s", got)
	}
	if r := f.roles["r101"]; r.Val("nguoi_tao") != "sa" || r.Val("ngay_tao") != "2026-12-14T00:00:00.000Z" {
		t.Errorf("dòng lưu = %s", js(t, r))
	}
	out, err = s.CreateRole(ctx, superA, omap.Of("name", "Không quyền", "baseRole", "staff", "grants", nil))
	if err != nil || js(t, out.Val("role").(*omap.Map).Val("grants")) != `{}` {
		t.Errorf("grants null = %v %v", out, err)
	}

	// PATCH
	if _, err := s.UpdateRole(ctx, superA, "khong-co", omap.Of("name", "X")); status(err) != 404 {
		t.Errorf("sửa vai trò không có = %v", err)
	}
	if _, err := s.UpdateRole(ctx, superA, "r1", omap.Of("baseRole", "admin")); status(err) != 400 || err.Error() != msgRoleBaseFixed {
		t.Errorf("đổi cấp gốc = %v", err)
	}
	if _, err := s.UpdateRole(ctx, superA, "r1", omap.Of("name", "QUẢN LÝ")); status(err) != 409 {
		t.Errorf("đổi sang tên trùng = %v", err)
	}
	if _, err := s.UpdateRole(ctx, adminA, "r1", omap.Of("name", "Y")); status(err) != 403 {
		t.Errorf("admin sửa vai trò = %v", err)
	}
	out, err = s.UpdateRole(ctx, superA, "r1", omap.Of("name", "kỹ sư qs", "baseRole", "staff", "sortOrder", float64(5)))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); !strings.HasPrefix(got, `{"role":{"id":"r1","name":"kỹ sư qs","baseRole":"staff","grants":`) ||
		!strings.HasSuffix(got, `"sortOrder":5,"userIds":["u1","u2"],"companyTypes":[]}}`) {
		t.Errorf("sửa = %s", got)
	}

	// DELETE
	if _, err := s.DeleteRole(ctx, superA, "r1"); status(err) != 409 ||
		err.Error() != "Vai trò còn 2 tài khoản - chuyển các tài khoản này sang vai trò khác rồi xoá lại." {
		t.Errorf("xoá vai trò còn dùng = %v", err)
	}
	if _, err := s.DeleteRole(ctx, adminA, "r2"); status(err) != 403 {
		t.Errorf("admin xoá = %v", err)
	}
	if _, err := s.DeleteRole(ctx, superA, "khong-co"); status(err) != 404 {
		t.Errorf("xoá vai trò không có = %v", err)
	}
	out, err = s.DeleteRole(ctx, superA, "r2")
	if err != nil || js(t, out) != `{"id":"r2"}` || f.roles["r2"] != nil {
		t.Errorf("xoá = %v %v", out, err)
	}
}

// Sửa quyền vai trò: module không gửi "!" giữ danh sách mục bị bỏ đang lưu; gửi "!" thì thay.
func TestRoleUpdateKeepsDenies(t *testing.T) {
	f := roleWorld()
	f.roles["r2"].Set("quyen", omap.Of("qs", omap.Of("boc", []any{"view"}, DenyKey, omap.Of("boc", omap.Of("chietKhau", []any{"view"})))))
	s := roleSvc(f)
	ctx := context.Background()
	if _, err := s.UpdateRole(ctx, superA, "r2", omap.Of("grants", g("qs.boc:view,edit"))); err != nil {
		t.Fatal(err)
	}
	if got := js(t, f.roles["r2"].Val("quyen")); !strings.Contains(got, `"chietKhau"`) {
		t.Errorf("mất mục bị bỏ = %s", got)
	}
	if _, err := s.UpdateRole(ctx, superA, "r2", omap.Of("grants", omap.Of("qs", omap.Of("boc", []any{"view"}, DenyKey, omap.New())))); err != nil {
		t.Fatal(err)
	}
	if got := js(t, f.roles["r2"].Val("quyen")); got != `{"qs":{"boc":["view"]}}` {
		t.Errorf("gửi \"!\" rỗng = %s", got)
	}
}

// contracts: CustomRoleBase, DropUserAccess.
func TestRoleContracts(t *testing.T) {
	f := roleWorld()
	s := roleSvc(f)
	ctx := context.Background()
	if base, ok, err := s.CustomRoleBase(ctx, "r2"); base != "admin" || !ok || err != nil {
		t.Errorf("r2 = %q %v %v", base, ok, err)
	}
	if _, ok, err := s.CustomRoleBase(ctx, "khong-co"); ok || err != nil {
		t.Errorf("không có = %v %v", ok, err)
	}
	if _, ok, err := s.CustomRoleBase(ctx, ""); ok || err != nil {
		t.Errorf("rỗng = %v %v", ok, err)
	}
	if err := s.DropUserAccess(ctx, nil, "u1"); err != nil || len(f.dropped) != 0 {
		t.Errorf("công ty rỗng = %v %v", err, f.dropped)
	}
	if err := s.DropUserAccess(ctx, "c1", ""); err != nil || len(f.dropped) != 0 {
		t.Errorf("tài khoản rỗng = %v %v", err, f.dropped)
	}
	if err := s.DropUserAccess(ctx, "c1", "u1"); err != nil || strings.Join(f.dropped, ",") != "c1|u1" || f.grants["c1|u1"] != nil {
		t.Errorf("xoá = %v %v", err, f.dropped)
	}
	if f.grants["c1|"] == nil {
		t.Error("không được xoá trần công ty")
	}
	// không có kho vai trò: chỉ xoá dòng phan_quyen
	f2 := roleWorld()
	s2 := New(Deps{Repo: f2.fakeRepo})
	if err := s2.DropUserAccess(ctx, "c1", "u1"); err != nil || strings.Join(f2.calls, ",") != "delete:c1|u1" {
		t.Errorf("không có kho = %v %v", err, f2.calls)
	}
	if _, _, err := s2.CustomRoleBase(ctx, "r1"); status(err) != 503 {
		t.Errorf("không có kho vai trò = %v", err)
	}
	if _, err := s2.Roles(ctx, superA); status(err) != 503 {
		t.Errorf("không có kho vai trò = %v", err)
	}
}

// HTTP: route vai trò chỉ super (admin / nhân viên 403 "Chỉ quản trị hệ thống"), trả {"ok":true,"result":...}.
func TestRolesHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := roleWorld()
	s := roleSvc(f)
	call := func(a *actor.Actor, method, path, body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	for _, a := range []*actor.Actor{adminA, subA, staffA} {
		for _, r := range [][3]string{{"GET", "/api/v1/access/roles", ""}, {"POST", "/api/v1/access/roles", `{"name":"X","baseRole":"staff"}`},
			{"PATCH", "/api/v1/access/roles/r1", `{"name":"X"}`}, {"DELETE", "/api/v1/access/roles/r1", ""}} {
			if code, out := call(a, r[0], r[1], r[2]); code != 403 || out != `{"error":"Chỉ quản trị hệ thống"}` {
				t.Errorf("%s %s %s = %d %s", a.R, r[0], r[1], code, out)
			}
		}
	}
	if len(f.roles) != 2 || f.roles["r1"].Val("ten") != "Kỹ sư QS" {
		t.Fatal("bị chặn mà vẫn ghi")
	}
	if code, out := call(superA, "GET", "/api/v1/access/roles", ""); code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"roles":[{"id":"r1",`) {
		t.Errorf("GET = %d %s", code, out)
	}
	if code, out := call(superA, "POST", "/api/v1/access/roles", `{"name":"Quản lý","baseRole":"staff"}`); code != 409 ||
		out != `{"error":"Vai trò \"Quản lý\" đã có."}` {
		t.Errorf("POST trùng = %d %s", code, out)
	}
	if code, out := call(superA, "PATCH", "/api/v1/access/roles/r2", `{"name":"Trưởng nhóm"}`); code != 200 ||
		!strings.HasPrefix(out, `{"ok":true,"result":{"role":{"id":"r2","name":"Trưởng nhóm","baseRole":"admin",`) {
		t.Errorf("PATCH = %d %s", code, out)
	}
	if code, out := call(superA, "DELETE", "/api/v1/access/roles/r2", ""); code != 200 || out != `{"ok":true,"result":{"id":"r2"}}` {
		t.Errorf("DELETE = %d %s", code, out)
	}
	// vai trò không có (kể cả id không phải uuid) -> 404, không 500
	for _, r := range [][3]string{{"PATCH", "/api/v1/access/roles/khong-phai-uuid", `{"name":"X"}`},
		{"DELETE", "/api/v1/access/roles/khong-phai-uuid", ""}} {
		if code, out := call(superA, r[0], r[1], r[2]); code != 404 || out != `{"error":"Không tìm thấy vai trò"}` {
			t.Errorf("%s %s = %d %s", r[0], r[1], code, out)
		}
	}
}

// Kho Postgres: lỗi 22P02 (id không phải uuid) khi đọc / sửa vai trò theo id = không có (nil, nil), lỗi khác trả nguyên.
func TestRoleFirstBadUUID(t *testing.T) {
	bad := &database.Error{Msg: "invalid input syntax for type uuid", Code: "22P02", Status: 400}
	if r, err := first(nil, bad); r != nil || err != nil {
		t.Errorf("22P02 = %v %v", r, err)
	}
	other := &database.Error{Msg: "x", Code: "42P01", Status: 500}
	if _, err := first(nil, other); err != other {
		t.Errorf("lỗi khác = %v", err)
	}
}

// GET /users/:id/access do admin cùng công ty đọc tài khoản theo vai trò: vẫn có roleId, roleName ở cuối.
func TestRoleUserAccessAdmin(t *testing.T) {
	f := roleWorld().link("u1", "r1")
	s := roleSvc(f)
	out, err := s.UserAccess(context.Background(), adminA, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(out.Keys(), ","); got != "grants,effective,roleId,roleName" {
		t.Errorf("khoá = %s", got)
	}
	if out.Val("roleId") != "r1" || out.Val("roleName") != "Kỹ sư QS" {
		t.Errorf("vai trò = %v %v", out.Val("roleId"), out.Val("roleName"))
	}
}
