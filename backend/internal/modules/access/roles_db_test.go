package access

import (
	"context"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0088): vai trò tự tạo qua Postgres - tạo / trùng tên không phân biệt hoa thường
// (chỉ mục uq_access_roles_lower_name) / sửa / jsonb đọc ra đúng dạng; tài khoản gắn vai trò có quyền = trần ∩ vai trò; xoá khi còn
// tài khoản -> 409 (khoá ngoại RESTRICT); DropUserAccess chỉ xoá dòng của (công ty, tài khoản); users.company_id cho phép rỗng.
// Dữ liệu thử tiền tố zz_ / ZZ_, dọn bằng t.Cleanup.
func TestRoles_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var has bool
	if err := pool.QueryRow(bg, `select to_regclass('public.access_roles') is not null`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0088_access_roles (TEST_DATABASE_URL)")
	}
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Order: "id.asc", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	c1, c2 := jsval.Str(cts[0].Val("id")), jsval.Str(cts[1].Val("id"))

	clean := func() {
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_role\_%'`)
		_, _ = pool.Exec(bg, `delete from access_roles where name ilike 'zz\_%'`)
	}
	clean()
	t.Cleanup(clean)

	var uid, uid2, uidFree string
	if err := pool.QueryRow(bg, `insert into users (username, password_hash, role, company_id) values ('zz_role_a', 'x', 'staff', $1)
		returning id::text`, c1).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into users (username, password_hash, role, company_id) values ('zz_role_b', 'x', 'staff', $1)
		returning id::text`, c2).Scan(&uid2); err != nil {
		t.Fatal(err)
	}
	// tài khoản "Chưa thuộc công ty" (0088 bỏ NOT NULL)
	if err := pool.QueryRow(bg, `insert into users (username, password_hash, role, company_id) values ('zz_role_free', 'x', 'staff', null)
		returning id::text`).Scan(&uidFree); err != nil {
		t.Fatalf("users.company_id phải cho phép rỗng: %v", err)
	}

	s := New(Deps{DB: db})
	out, err := s.CreateRole(bg, superA, omap.Of("name", "ZZ_Kỹ sư", "baseRole", "staff", "grants", g("qs.boc:view,edit;qs.sanpham:view")))
	if err != nil {
		t.Fatal(err)
	}
	role := out.Val("role").(*omap.Map)
	rid := jsval.Str(role.Val("id"))
	if got := js(t, role.Val("grants")); got != `{"qs":{"boc":["view","edit"],"sanpham":["view"]}}` {
		t.Errorf("grants lưu = %s", got)
	}
	if _, err := s.CreateRole(bg, superA, omap.Of("name", "zz_KỸ SƯ", "baseRole", "admin")); status(err) != 409 {
		t.Errorf("trùng tên khác hoa thường = %v", err)
	}
	// chỉ mục chặn trùng khi bỏ qua bước kiểm của service
	if _, err := s.roles.InsertRole(bg, omap.Of("ten", "zz_kỹ sư", "cap", "staff", "quyen", omap.New())); database.CodeOf(err) != "23505" {
		t.Errorf("chỉ mục tên duy nhất = %v", err)
	}
	if base, ok, err := s.CustomRoleBase(bg, rid); base != "staff" || !ok || err != nil {
		t.Errorf("CustomRoleBase = %q %v %v", base, ok, err)
	}
	if _, ok, err := s.CustomRoleBase(bg, "khong-phai-uuid"); ok || err != nil {
		t.Errorf("CustomRoleBase id lạ = %v %v", ok, err)
	}
	// id không phải uuid (Postgres báo 22P02) = không có: kho trả nil / false, route PATCH / DELETE 404 (không 500)
	if r, err := s.roles.RoleByID(bg, "khong-phai-uuid"); r != nil || err != nil {
		t.Errorf("RoleByID id lạ = %v %v", r, err)
	}
	if r, err := s.roles.UpdateRole(bg, "khong-phai-uuid", omap.Of("ten", "ZZ_x")); r != nil || err != nil {
		t.Errorf("kho UpdateRole id lạ = %v %v", r, err)
	}
	if ok, err := s.roles.DeleteRole(bg, "khong-phai-uuid"); ok || err != nil {
		t.Errorf("kho DeleteRole id lạ = %v %v", ok, err)
	}
	if rows, err := s.roles.RoleUsers(bg, "khong-phai-uuid"); len(rows) != 0 || err != nil {
		t.Errorf("RoleUsers id lạ = %v %v", rows, err)
	}
	gin.SetMode(gin.TestMode)
	for _, r := range [][3]string{{"PATCH", "khong-phai-uuid", `{"name":"ZZ_x"}`}, {"DELETE", "khong-phai-uuid", ""},
		{"PATCH", "00000000-0000-0000-0000-000000000000", `{"name":"ZZ_x"}`}, {"DELETE", "00000000-0000-0000-0000-000000000000", ""}} {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, superA) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(r[0], "/api/v1/access/roles/"+r[1], strings.NewReader(r[2]))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		if w.Code != 404 || w.Body.String() != `{"error":"Không tìm thấy vai trò"}` {
			t.Errorf("%s %s = %d %s", r[0], r[1], w.Code, w.Body.String())
		}
	}

	// gắn vai trò: quyền thực = trần công ty ∩ vai trò (trần c1 đặt tạm, trả lại như cũ)
	var oldCeil []byte
	_ = pool.QueryRow(bg, `select grants::text from access_grants where company_id = $1 and user_id is null`, c1).Scan(&oldCeil)
	t.Cleanup(func() {
		if oldCeil == nil {
			_, _ = pool.Exec(bg, `delete from access_grants where company_id = $1 and user_id is null`, c1)
		} else {
			_, _ = pool.Exec(bg, `update access_grants set grants = $2::jsonb where company_id = $1 and user_id is null`, c1, string(oldCeil))
		}
	})
	if err := s.repo.SaveGrant(bg, c1, "", omap.Of("quyen", g("qs.boc:view;qs.sanpham:view,edit"), "cap_nhat", "2026-12-14T00:00:00Z")); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bg, `update users set custom_role_id = $2 where id = $1`, uid, rid); err != nil {
		t.Fatal(err)
	}
	if got := eff(t, s, uid); got != `{"qs":{"boc":["view"],"sanpham":["view"]}}` {
		t.Errorf("theo vai trò = %s", got)
	}
	if _, err := s.SetUserAccess(bg, superA, uid, g("qs.boc:view")); status(err) != 409 {
		t.Errorf("PUT quyền tài khoản theo vai trò = %v", err)
	}
	out, err = s.UpdateRole(bg, superA, rid, omap.Of("grants", g("qs.sanpham:view,edit")))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out.Val("role").(*omap.Map).Val("userIds")); got != `["`+uid+`"]` {
		t.Errorf("userIds = %s", got)
	}
	if got := eff(t, s, uid); got != `{"qs":{"sanpham":["view","edit"]}}` {
		t.Errorf("sau khi sửa vai trò = %s", got)
	}
	list, err := s.Roles(bg, superA)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range list.Val("roles").([]any) {
		if r := x.(*omap.Map); r.Val("id") == rid {
			found = js(t, r.Val("userIds")) == `["`+uid+`"]`
		}
	}
	if !found {
		t.Errorf("danh sách = %s", js(t, list))
	}
	if _, err := s.DeleteRole(bg, superA, rid); status(err) != 409 {
		t.Errorf("xoá vai trò còn tài khoản = %v", err)
	}
	if _, err := s.roles.DeleteRole(bg, rid); database.CodeOf(err) != "23503" {
		t.Errorf("khoá ngoại RESTRICT = %v", err)
	}

	// DropUserAccess: xoá dòng của (c1, uid) ở 3 bảng; dòng của uid2 (c2) giữ nguyên
	for _, x := range []struct{ ct, u string }{{c1, uid}, {c2, uid2}} {
		if err := s.repo.SaveGrant(bg, x.ct, x.u, omap.Of("quyen", g("qs.boc:view"), "cap_nhat", "2026-12-14T00:00:00Z")); err != nil {
			t.Fatal(err)
		}
		if err := s.ncc.SaveSupplierScope(bg, x.ct, x.u, true, false, nil, "zz", "2026-12-14T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DropUserAccess(bg, c1, uid); err != nil {
		t.Fatal(err)
	}
	count := func(q string, args ...any) int {
		var n int
		if err := pool.QueryRow(bg, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`select count(*) from access_grants where user_id = $1`, uid) +
		count(`select count(*) from access_supplier_scopes where user_id = $1`, uid); n != 0 {
		t.Errorf("còn %d dòng của tài khoản đã rời công ty", n)
	}
	if n := count(`select count(*) from access_grants where user_id = $1`, uid2) +
		count(`select count(*) from access_supplier_scopes where user_id = $1`, uid2); n != 2 {
		t.Errorf("dòng của công ty khác bị đụng: %d", n)
	}
	if n := count(`select count(*) from access_grants where company_id = $1 and user_id is null`, c1); n != 1 {
		t.Errorf("trần công ty bị xoá: %d", n)
	}

	// gỡ vai trò rồi xoá được
	if _, err := pool.Exec(bg, `update users set custom_role_id = null where id = $1`, uid); err != nil {
		t.Fatal(err)
	}
	if out, err := s.DeleteRole(bg, superA, rid); err != nil || jsval.Str(out.Val("id")) != rid {
		t.Errorf("xoá = %v %v", out, err)
	}
	if r, err := s.roles.RoleByID(bg, rid); r != nil || err != nil {
		t.Errorf("vẫn còn vai trò: %v %v", r, err)
	}
	_ = uidFree
}
