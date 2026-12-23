package access

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0052): đọc lô công ty + dòng trần công ty (dòng của tài khoản không tính),
// GET company-modules theo trần riêng / theo tính năng công ty.
func TestCompanyModules_DB(t *testing.T) {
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
	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_CMOD%'`) }
	clean()
	t.Cleanup(clean)
	ins := func(name, features string) string {
		var id string
		if err := pool.QueryRow(bg, `insert into companies (name, features) values ($1, $2) returning id::text`, name, features).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	cA, cB, cC := ins("ZZ_CMOD A", ""), ins("ZZ_CMOD B", "boc,muahang"), ins("ZZ_CMOD C", "")
	s := New(Deps{DB: db})
	sa := &actor.Actor{UID: nil, U: "zz_super", R: "super"} // không có id (người cấp null): superA.UID không phải uuid
	if _, err := s.SetCompanyAccess(bg, sa, cC, g("qs.boc:view;chat.main:view;kinhdoanh.pipeline:edit")); err != nil {
		t.Fatal(err)
	}
	// dòng của 1 tài khoản ở công ty A (không phải trần) không được tính là trần riêng của A
	var uid string
	_ = pool.QueryRow(bg, `select id::text from users limit 1`).Scan(&uid)
	if uid != "" {
		if _, err := pool.Exec(bg, `insert into access_grants (company_id, user_id, grants) values ($1, $2, '{}'::jsonb)`, cA, uid); err != nil {
			t.Fatal(err)
		}
	}

	r := &pgRepo{db: db}
	rows, err := r.CompanyCeilingRows(bg)
	if err != nil {
		t.Fatal(err)
	}
	ceil := map[string]int{}
	for _, row := range rows {
		ceil[row.Val("cong_ty_id").(string)]++
	}
	if ceil[cA] != 0 || ceil[cB] != 0 || ceil[cC] != 1 {
		t.Fatalf("dòng trần: A %d B %d C %d", ceil[cA], ceil[cB], ceil[cC])
	}

	out, err := s.CompanyModules(bg, superA)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range out.Val("companies").([]any) {
		co := c.(*omap.Map)
		got[co.Val("id").(string)] = js(t, co.Val("modules")) + " " + js(t, co.Val("custom"))
	}
	want := map[string]string{
		cA: allModKeys() + " false",
		cB: allModKeys("kinhdoanh", "thietke", "thicong", "hr") + " false",
		cC: `["chat","qs"] true`,
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %s, muốn %s", id, got[id], w)
		}
	}
	if n := len(out.Val("modules").([]any)); n != len(cat.Modules) || !strings.Contains(js(t, out.Val("modules")), `"key":"qs","label":"QS"`) {
		t.Errorf("modules = %d", n)
	}
}
