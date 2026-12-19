package access

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0098): noi_sp lưu / đọc đúng dạng jsonb, dòng mới mặc định cả hai nơi true,
// CHECK ck_dezon_shares_catalog_places chặn giá trị không phải object. Dữ liệu thử tiền tố ZZ_, dọn bằng t.Cleanup.
func TestDezonShareSpNoi_DB(t *testing.T) {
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
		and table_name = 'dezon_shares' and column_name = 'catalog_places')`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0098_dezon_share_places (TEST_DATABASE_URL)")
	}
	s := New(Deps{DB: db})
	main, err := s.shares.MainCompanyID(bg)
	if err != nil {
		t.Fatal(err)
	}
	if main == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_DSN%'`) }
	clean()
	t.Cleanup(clean)
	var ct string
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DSN nhận') returning id::text`).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	// dòng thêm không kèm noi_sp (như server cũ): mặc định của cột
	if _, err := pool.Exec(bg, `insert into dezon_shares (company_id) values ($1)`, ct); err != nil {
		t.Fatal(err)
	}
	g, err := s.DezonShare(bg, ct)
	if err != nil || js(t, g.Val("share").(*omap.Map).Val("spNoi")) != `{"sanpham":true,"boc":true}` {
		t.Fatalf("mặc định cột: %v %v", g, err)
	}
	out, err := s.SetDezonShare(bg, superA, ct, omap.Of("spNoi", omap.Of("sanpham", false)))
	if err != nil || js(t, out.Val("spNoi")) != `{"sanpham":false,"boc":true}` {
		t.Fatalf("PUT: %v %v", out, err)
	}
	var raw string
	if err := pool.QueryRow(bg, `select catalog_places::text from dezon_shares where company_id = $1`, ct).Scan(&raw); err != nil ||
		raw != `{"boc": true, "sanpham": false}` {
		t.Fatalf("cột catalog_places = %q %v", raw, err)
	}
	sh, err := s.ShareOf(reqcache.With(tenant.With(bg, tenant.Ctx{UID: "x", Role: "admin", CongTyID: ct})))
	if err != nil || sh.SpAt("sanpham") || !sh.SpAt("boc") || sh.SpOff() {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if _, err := pool.Exec(bg, `update dezon_shares set catalog_places = '[]'::jsonb where company_id = $1`, ct); err == nil {
		t.Fatal("CHECK ck_dezon_shares_catalog_places phải chặn mảng")
	}
}
