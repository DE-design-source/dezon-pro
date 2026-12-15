package users

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/modules/users/userstest"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestPlatformDB: Mod của Dezon Pro trên database thật (migration 0091) - tạo, đổi công ty giao, không hiện trong danh sách tài khoản
// của công ty nào, ràng buộc chặn Mod bị gắn công ty / nâng vai trò kể cả khi ghi thẳng.
func TestPlatformDB(t *testing.T) {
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
	if err := pool.QueryRow(ctx, `select to_regclass('public.platform_mod_companies') is not null`).Scan(&ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Skip("database thử ở TEST_DATABASE_URL chưa migrate 0091_platform_mods")
	}
	tag := fmt.Sprintf("zz-pf-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		for _, q := range []string{
			"delete from audit_logs where username = 'zz_pf_super' or detail like '%' || $1 || '%'",
			"delete from users where username like $1 || '%'",
			"delete from access_roles where name like $1 || '%'",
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
	mkCt := func(suf string) string {
		return one("insert into companies(name, code) values ($1, $2) returning id::text", "ZZ_PF "+suf, tag+suf)
	}
	cA, cB := mkCt("a"), mkCt("b")
	role := one("insert into access_roles(name, base_role) values ($1, 'staff') returning id::text", tag+"_vt")
	s := New(Deps{DB: db})
	s.SetCompanyReader(userstest.Companies{DB: db})
	s.SetCustomRoleReader(plRoles{role: "staff"})
	sup := &actor.Actor{U: "zz_pf_super", R: "super"}
	sctx := tenant.With(ctx, tenant.Ctx{Role: "super"})

	out, err := s.CreateMod(sctx, sup, omap.Of("username", tag, "password", "matkhau", "hoTen", "Nguyễn Văn A", "email", tag+"@x.vn",
		"roleId", role, "companyIds", []any{cA}))
	if err != nil {
		t.Fatal(err)
	}
	u := jsval.AsMap(out.Val("user"))
	id := jsval.ToString(u.Val("id"))
	if u.Val("username") != tag+".dezonpro" || u.Val("congTyId") != nil {
		t.Errorf("tài khoản = %v / %v", u.Val("username"), u.Val("congTyId"))
	}
	assigned := func() string {
		return one("select coalesce(string_agg(company_id::text, ',' order by id), '') from platform_mod_companies where user_id = $1::uuid", id)
	}
	if assigned() != cA {
		t.Errorf("công ty giao = %s", assigned())
	}
	// không lộ vào danh sách tài khoản của công ty được giao, cũng không phải "Chưa thuộc công ty"
	rows, err := s.repo.ListUsers(tenant.With(ctx, tenant.Ctx{Role: "admin", CongTyID: cA}), false)
	if err != nil || len(rows) != 0 {
		t.Errorf("danh sách của công ty A có %d tài khoản, lỗi %v", len(rows), err)
	}
	un, err := s.UnassignedUsers(sctx, sup)
	if err != nil {
		t.Fatal(err)
	}
	if js, _ := omap.MarshalString(un); strings.Contains(js, id) {
		t.Error("Mod nằm trong danh sách chưa thuộc công ty")
	}
	if _, err := s.UpdateMod(sctx, sup, id, omap.Of("roleId", role, "companyIds", []any{cB})); err != nil || assigned() != cB {
		t.Errorf("đổi công ty: %v, %s", err, assigned())
	}
	if _, err := s.UpdateMod(sctx, sup, id, omap.Of("roleId", role, "allCompanies", true)); err != nil || assigned() != "" {
		t.Errorf("mọi công ty: %v, %s", err, assigned())
	}
	for _, q := range []string{
		"update users set company_id = '" + cA + "' where id = $1::uuid",
		"update users set role = 'super' where id = $1::uuid",
		"update users set custom_role_id = null where id = $1::uuid",
	} {
		if _, err := pool.Exec(ctx, q, id); err == nil {
			t.Errorf("ràng buộc không chặn: %s", q)
		}
	}
}
