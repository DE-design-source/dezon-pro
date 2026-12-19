package access

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0094): cột access_roles.company_types (text[]) ghi / đọc qua tầng dữ liệu,
// mặc định rỗng khi không gửi; lọc GET /access/staff-roles và CheckRoleCompany theo companies.company_type.
// Dữ liệu thử tiền tố ZZ_ / zz_, dọn bằng t.Cleanup.
func TestRoleCompanyTypes_DB(t *testing.T) {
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
	if err := pool.QueryRow(bg, `select exists (select 1 from information_schema.columns where table_schema = 'public'
		and table_name = 'access_roles' and column_name = 'company_types')`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0094_access_role_company_types (TEST_DATABASE_URL)")
	}

	clean := func() {
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_rct\_%'`)
		_, _ = pool.Exec(bg, `delete from access_roles where name like 'ZZ\_RCT%'`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_RCT%'`)
	}
	clean()
	t.Cleanup(clean)

	var ctNcc, ctFree, adID string
	if err := pool.QueryRow(bg, `insert into companies (name, company_type) values ('ZZ_RCT ncc', 'ncc') returning id::text`).
		Scan(&ctNcc); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_RCT chưa phân loại') returning id::text`).Scan(&ctFree); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into users (username, password_hash, role, company_id) values ('zz_rct_ad', 'x', 'admin', $1)
		returning id::text`, ctNcc).Scan(&adID); err != nil {
		t.Fatal(err)
	}

	s := New(Deps{DB: db})
	out, err := s.CreateRole(bg, superA, omap.Of("name", "ZZ_RCT Kho", "baseRole", "staff", "companyTypes", []any{"ncc", "kts", "ncc"}))
	if err != nil {
		t.Fatal(err)
	}
	ridNcc := jsval.Str(out.Val("role").(*omap.Map).Val("id"))
	if got := js(t, out.Val("role").(*omap.Map).Val("companyTypes")); got != `["ncc","kts"]` {
		t.Errorf("tạo: companyTypes = %s", got)
	}
	out, err = s.CreateRole(bg, superA, omap.Of("name", "ZZ_RCT Chung", "baseRole", "staff"))
	if err != nil {
		t.Fatal(err)
	}
	ridAll := jsval.Str(out.Val("role").(*omap.Map).Val("id"))
	var raw string
	if err := pool.QueryRow(bg, `select company_types::text from access_roles where id = $1`, ridAll).Scan(&raw); err != nil || raw != "{}" {
		t.Errorf("không gửi loại: cột = %q (%v)", raw, err)
	}
	out, err = s.CreateRole(bg, superA, omap.Of("name", "ZZ_RCT KTS", "baseRole", "staff", "companyTypes", []any{"kts"}))
	if err != nil {
		t.Fatal(err)
	}
	ridKts := jsval.Str(out.Val("role").(*omap.Map).Val("id"))

	// PATCH đọc lại từ database
	out, err = s.UpdateRole(bg, superA, ridNcc, omap.Of("companyTypes", []any{"ncc"}))
	if err != nil || js(t, out.Val("role").(*omap.Map).Val("companyTypes")) != `["ncc"]` {
		t.Fatalf("sửa loại = %v %v", out, err)
	}
	if err := pool.QueryRow(bg, `select company_types::text from access_roles where id = $1`, ridNcc).Scan(&raw); err != nil || raw != "{ncc}" {
		t.Errorf("sửa loại: cột = %q (%v)", raw, err)
	}
	all, err := s.Roles(bg, superA)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range all.Val("roles").([]any) {
		r := x.(*omap.Map)
		if jsval.Str(r.Val("id")) == ridKts && js(t, r.Val("companyTypes")) != `["kts"]` {
			t.Errorf("GET roles: %s", js(t, r))
		}
	}

	// quản trị công ty loại ncc: thấy vai trò mọi loại + ncc, không thấy kts
	ad := &actor.Actor{UID: adID, U: "zz_rct_ad", R: "admin", CT: ctNcc}
	list, err := s.StaffRoles(bg, ad)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, x := range list.Val("roles").([]any) {
		seen[jsval.Str(x.(*omap.Map).Val("id"))] = true
	}
	if !seen[ridNcc] || !seen[ridAll] || seen[ridKts] {
		t.Errorf("staff-roles công ty ncc = %v", seen)
	}
	if err := s.CheckStaffRole(bg, ad, ridKts); status(err) != 400 {
		t.Errorf("xếp vai trò kts ở công ty ncc = %v", err)
	}

	for _, c := range []struct {
		rid, ct string
		ok      bool
	}{{ridNcc, ctNcc, true}, {ridAll, ctFree, true}, {ridNcc, ctFree, false}, {ridKts, ctNcc, false}} {
		err := s.CheckRoleCompany(bg, c.rid, c.ct)
		if c.ok != (err == nil) || (!c.ok && !strings.HasSuffix(err.Error(), "không dùng cho loại công ty này")) {
			t.Errorf("CheckRoleCompany(%s, %s) = %v", c.rid, c.ct, err)
		}
	}
	if err := s.CheckRoleCompany(bg, ridKts, "khong-phai-uuid"); err != nil {
		t.Errorf("công ty không có = %v", err)
	}

	// PATCH không gửi companyTypes giữ danh sách; gửi [] = về mọi loại ({} trong database)
	if _, err := s.UpdateRole(bg, superA, ridKts, omap.Of("sortOrder", 7)); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `select company_types::text from access_roles where id = $1`, ridKts).Scan(&raw); err != nil || raw != "{kts}" {
		t.Errorf("PATCH không gửi loại: cột = %q (%v)", raw, err)
	}
	out, err = s.UpdateRole(bg, superA, ridKts, omap.Of("companyTypes", []any{}))
	if err != nil || js(t, out.Val("role").(*omap.Map).Val("companyTypes")) != `[]` {
		t.Fatalf("PATCH loại rỗng = %v %v", out, err)
	}
	if err := pool.QueryRow(bg, `select company_types::text from access_roles where id = $1`, ridKts).Scan(&raw); err != nil || raw != "{}" {
		t.Errorf("PATCH loại rỗng: cột = %q (%v)", raw, err)
	}
	if err := s.CheckRoleCompany(bg, ridKts, ctFree); err != nil {
		t.Errorf("vai trò về mọi loại, công ty chưa phân loại = %v", err)
	}
}
