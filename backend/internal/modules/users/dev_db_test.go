package users

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"qspro-backend/internal/modules/users/userstest"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestDevDB: Dev của Dezon Pro trên database thật (migration 0096) - tạo Dev, hiện trong danh sách cấp hệ thống với dev true, Dev tạo Dev
// được nhưng không tạo / sửa / khoá / xoá / đặt mật khẩu được Super Admin, Super Admin đổi Dev thành Super Admin, ràng buộc chặn cờ Dev
// trên tài khoản không phải super kể cả khi ghi thẳng.
func TestDevDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var ready bool
	if err := pool.QueryRow(ctx, `select exists (select 1 from information_schema.columns
		where table_schema = 'public' and table_name = 'users' and column_name = 'is_dev')`).Scan(&ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Skip("database thử ở TEST_DATABASE_URL chưa migrate 0096_users_is_dev")
	}
	tag := fmt.Sprintf("zz_dev_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		for _, q := range []string{
			"delete from audit_logs where username like $1 || '%' or detail like '%' || $1 || '%'",
			"delete from users where username like $1 || '%'",
			"delete from companies where code like $1 || '%'",
		} {
			if _, err := pool.Exec(ctx, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	})
	one := func(q string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	ct := one("insert into companies(name, code) values ($1, $2) returning id::text", "ZZ_DEV", tag+"a")
	s := New(Deps{DB: db})
	s.SetCompanyReader(userstest.Companies{DB: db})
	sctx := tenant.With(ctx, tenant.Ctx{Role: "super"})
	sup := &actor.Actor{U: tag + "_super", R: "super"}
	create := func(a *actor.Actor, name string, kv ...any) (string, error) {
		t.Helper()
		data := omap.Of("username", tag+name, "password", "matkhau", "role", "super", "congTyId", ct)
		for i := 0; i < len(kv); i += 2 {
			data.Set(kv[i].(string), kv[i+1])
		}
		out, err := s.AdminCreateUserGated(sctx, a, data)
		if err != nil {
			return "", err
		}
		return jsval.ToString(out.Val("id")), nil
	}
	devID, err := create(sup, "dev", "dev", true)
	if err != nil {
		t.Fatal(err)
	}
	saID, err := create(sup, "sa")
	if err != nil {
		t.Fatal(err)
	}
	pf, err := s.Platform(sctx, sup)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]any{}
	for _, x := range pf.Val("admins").([]any) {
		u := jsval.AsMap(x)
		seen[jsval.ToString(u.Val("id"))] = u.Val("dev")
	}
	if seen[devID] != true || seen[saID] != jsval.Undefined {
		t.Errorf("danh sách cấp hệ thống: Dev %v, Super Admin %v", seen[devID], seen[saID])
	}

	dev := &actor.Actor{UID: devID, U: tag + "dev", R: "super", Dev: true}
	dev2, err := create(dev, "dev2", "dev", true)
	if err != nil {
		t.Fatalf("Dev tạo Dev: %v", err)
	}
	if one("select is_dev::text from users where id = $1::uuid", dev2) != "true" {
		t.Error("Dev tạo ra tài khoản không phải Dev")
	}
	if _, err := create(dev, "sa2"); statusOf(err) != 403 {
		t.Errorf("Dev tạo Super Admin: lỗi %v, muốn 403", err)
	}
	if one("select count(*)::text from users where username = $1", tag+"sa2") != "0" {
		t.Error("Dev tạo được Super Admin")
	}
	before := one("select concat_ws('|', full_name, is_active, password_hash, role, is_dev) from users where id = $1::uuid", saID)
	errs := map[string]error{}
	_, errs["sửa"] = s.AdminUpdateUserGated(sctx, dev, saID, omap.Of("hoTen", "Bị sửa", "role", "super"))
	_, errs["bật Dev"] = s.AdminUpdateUserGated(sctx, dev, saID, omap.Of("dev", true))
	_, errs["khoá"] = s.AdminSetActiveGated(sctx, dev, saID, false)
	_, errs["đặt mật khẩu"] = s.AdminSetPasswordGated(sctx, dev, saID, "12345")
	_, errs["xoá"] = s.AdminDeleteUserGated(sctx, dev, saID)
	for k, err := range errs {
		if statusOf(err) != 403 {
			t.Errorf("Dev %s Super Admin: lỗi %v, muốn 403", k, err)
		}
	}
	if after := one("select concat_ws('|', full_name, is_active, password_hash, role, is_dev) from users where id = $1::uuid", saID); after != before {
		t.Error("Super Admin bị Dev đổi dữ liệu")
	}
	if _, err := s.AdminUpdateUserGated(sctx, dev, dev2, omap.Of("role", "super", "dev", false)); statusOf(err) != 403 {
		t.Errorf("Dev gỡ cờ Dev: lỗi %v, muốn 403", err)
	}
	if _, err := s.AdminSetActiveGated(sctx, dev, dev2, false); err != nil {
		t.Errorf("Dev khoá Dev: %v", err)
	}

	// Super Admin đổi Dev thành Super Admin
	out, err := s.AdminUpdateUserGated(sctx, sup, devID, omap.Of("role", "super", "dev", false))
	if err != nil {
		t.Fatal(err)
	}
	if out.Has("dev") || one("select is_dev::text from users where id = $1::uuid", devID) != "false" {
		t.Error("Super Admin không đổi được Dev thành Super Admin")
	}

	// ràng buộc: cờ Dev chỉ đi với role super, kể cả khi ghi thẳng
	staff := one("insert into users(username, password_hash, role, company_id) values ($1, 'x', 'staff', $2::uuid) returning id::text", tag+"nv", ct)
	if _, err := pool.Exec(ctx, "update users set is_dev = true where id = $1::uuid", staff); err == nil {
		t.Error("ràng buộc ck_users_is_dev không chặn cờ Dev trên nhân viên")
	}
	if _, err := pool.Exec(ctx, "update users set role = 'admin' where id = $1::uuid", dev2); err == nil {
		t.Error("ràng buộc ck_users_is_dev không chặn hạ vai trò Dev")
	}
}
