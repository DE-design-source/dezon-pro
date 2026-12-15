package auth

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
)

// TestModCompanyIDsDB: Mod chỉ đọc được công ty được giao cho CHÍNH MÌNH; mod_tat_ca_ct thì mọi công ty.
func TestModCompanyIDsDB(t *testing.T) {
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
		t.Skip("database thử ở TEST_DATABASE_URL chưa migrate 0089_platform_mods")
	}
	tag := fmt.Sprintf("zz-mc-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		for _, q := range []string{"delete from users where username like $1 || '%'", "delete from access_roles where name like $1 || '%'",
			"delete from companies where code like $1 || '%'"} {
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
	role := one("insert into access_roles(name, base_role) values ($1, 'staff') returning id::text", tag)
	ct, md := map[string]string{}, map[string]string{}
	for _, k := range []string{"a", "b"} {
		ct[k] = one("insert into companies(name, code) values ($1, $2) returning id::text", "ZZ_MC", tag+k)
		md[k] = one(`insert into users(username, password_hash, role, is_active, custom_role_id, is_platform_mod)
			values ($1, 'x', 'staff', true, $2::uuid, true) returning id::text`, tag+k, role)
		if _, err := pool.Exec(ctx, "insert into platform_mod_companies(user_id, company_id) values ($1::uuid, $2::uuid)", md[k], ct[k]); err != nil {
			t.Fatal(err)
		}
	}
	repo := NewRepository(db)
	for _, k := range []string{"a", "b"} {
		ids, err := repo.ModCompanyIDs(ctx, md[k], false)
		if err != nil || len(ids) != 1 || jsval.ToString(ids[0]) != ct[k] {
			t.Errorf("Mod %s: %v, %v", k, ids, err)
		}
	}
	if ids, err := repo.ModCompanyIDs(ctx, md["a"], true); err != nil || len(ids) < 2 {
		t.Errorf("mọi công ty: %v, %v", ids, err)
	}
	rows, err := repo.SessionUser(ctx, md["a"])
	if err != nil || len(rows) != 1 || !isMod(rows[0]) {
		t.Errorf("SessionUser: %v, %v", rows, err)
	}
}
