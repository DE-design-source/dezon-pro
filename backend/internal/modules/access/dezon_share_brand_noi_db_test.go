package access

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0099): muc_noi lưu / đọc đúng dạng jsonb, dòng mới mặc định {}, CHECK
// ck_dezon_shares_place_brand_levels chặn giá trị không phải object; repo nhớ "chưa có cột" thì lưu không kèm muc_noi khi rỗng,
// còn có cấu hình theo nơi thì báo lỗi migration. Dữ liệu thử tiền tố ZZ_, dọn bằng t.Cleanup.
func TestDezonShareBrandNoi_DB(t *testing.T) {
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
		and table_name = 'dezon_shares' and column_name = 'place_brand_levels')`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0099_dezon_share_brand_places (TEST_DATABASE_URL)")
	}
	s := New(Deps{DB: db})
	main, err := s.shares.MainCompanyID(bg)
	if err != nil {
		t.Fatal(err)
	}
	if main == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_DSBN%'`) }
	clean()
	t.Cleanup(clean)
	var ct string
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DSBN nhận') returning id::text`).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	// dòng thêm không kèm muc_noi (như server cũ): mặc định của cột
	if _, err := pool.Exec(bg, `insert into dezon_shares (company_id) values ($1)`, ct); err != nil {
		t.Fatal(err)
	}
	g, err := s.DezonShare(bg, ct)
	if err != nil || js(t, g.Val("share").(*omap.Map).Val("brandNoi")) != `{}` {
		t.Fatalf("mặc định cột: %v %v", g, err)
	}
	out, err := s.SetDezonShare(bg, superA, ct, omap.Of("brandNoi", omap.Of("ncc", omap.Of("default", "hidden",
		"levels", omap.Of("Toto", "price")), "boc", omap.Of("default", "view"))))
	want := `{"ncc":{"default":"hidden","levels":{"Toto":"price"}},"boc":{"default":"view","levels":{}}}`
	if err != nil || js(t, out.Val("brandNoi")) != want {
		t.Fatalf("PUT: %v %v", out, err)
	}
	var raw string
	if err := pool.QueryRow(bg, `select place_brand_levels::text from dezon_shares where company_id = $1`, ct).Scan(&raw); err != nil ||
		raw != `{"boc": {"levels": {}, "default": "view"}, "ncc": {"levels": {"Toto": "price"}, "default": "hidden"}}` {
		t.Fatalf("cột place_brand_levels = %q %v", raw, err)
	}
	g, err = s.DezonShare(bg, ct)
	if err != nil || js(t, g.Val("share").(*omap.Map).Val("brandNoi")) != want {
		t.Fatalf("GET đọc lại: %v %v", g, err)
	}
	sh, err := s.ShareOf(reqcache.With(tenant.With(bg, tenant.Ctx{UID: "x", Role: "admin", CongTyID: ct})))
	if err != nil || sh.LevelAt("ncc", "toto") != "price" || sh.LevelAt("ncc", "Inax") != "hidden" || sh.LevelAt("boc", "Inax") != "view" {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if _, err := pool.Exec(bg, `update dezon_shares set place_brand_levels = '[]'::jsonb where company_id = $1`, ct); err == nil {
		t.Fatal("CHECK ck_dezon_shares_place_brand_levels phải chặn mảng")
	}
	// database chưa có cột (giả bằng cờ của repo): đọc không kèm muc_noi; lưu có cấu hình theo nơi -> lỗi migration, rỗng -> lưu được
	r := s.shares.(*pgRepo)
	r.noShareMucNoi.Store(true)
	row, err := r.ShareRow(bg, ct)
	if err != nil || row == nil || row.Has("muc_noi") || !row.Has("noi_sp") {
		t.Fatalf("ShareRow không cột: %v %v", row, err)
	}
	if _, err := s.SetDezonShare(bg, superA, ct, omap.Of("brandNoi", omap.Of("sanpham", omap.Of("default", "hidden")))); err == nil ||
		!strings.HasPrefix(err.Error(), msgShareMucNoiMig) {
		t.Fatalf("lưu mức theo nơi khi thiếu cột phải lỗi migration: %v", err)
	}
	if _, err := s.SetDezonShare(bg, superA, ct, omap.Of("brandDefault", "view")); err != nil {
		t.Fatalf("lưu không có mức theo nơi khi thiếu cột: %v", err)
	}
	var def string
	if err := pool.QueryRow(bg, `select default_brand_level from dezon_shares where company_id = $1`, ct).Scan(&def); err != nil || def != "view" {
		t.Fatalf("default_brand_level = %q %v", def, err)
	}
}
