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

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0095 + 0098): CompanyByID đọc phan_loai thật, trần theo loại áp cho công ty đang có
// (chưa có dòng = trần, có dòng = cắt), công ty khác loại không bị ảnh hưởng. Dữ liệu thử tiền tố ZZ_, dọn bằng t.Cleanup.
func TestDezonShareCeiling_DB(t *testing.T) {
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
	if err := pool.QueryRow(bg, `select to_regclass('public.dezon_shares') is not null`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0095_dezon_shares (TEST_DATABASE_URL)")
	}
	s := New(Deps{DB: db})
	main, err := s.shares.MainCompanyID(bg)
	if err != nil {
		t.Fatal(err)
	}
	if main == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_DSC%'`) }
	clean()
	t.Cleanup(clean)
	var ctB, ctC string
	if err := pool.QueryRow(bg, `insert into companies (name, company_type) values ('ZZ_DSC nhận B', 'ncc') returning id::text`).Scan(&ctB); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DSC nhận C') returning id::text`).Scan(&ctC); err != nil {
		t.Fatal(err)
	}
	if co, err := s.repo.CompanyByID(bg, ctB); err != nil || companyTypeOf(co) != "ncc" {
		t.Fatalf("CompanyByID phan_loai: %v %v", co, err)
	}
	nc := &ncFake{chiaSe: map[string]any{"ncc": omap.Of("projects", "none", "brandDefault", "view", "spNoi", omap.Of("boc", false))}}
	s.SetNewCompanyDefaulter(nc)
	ctxOf := func(ct string) context.Context {
		return reqcache.With(tenant.With(bg, tenant.Ctx{UID: "u", Role: "admin", CongTyID: ct}))
	}

	// B chưa có dòng: hiệu lực = trần
	sh, err := s.ShareOf(ctxOf(ctB))
	if err != nil || sh == nil || sh.Projects != "none" || sh.BrandDefault != "view" || sh.SpAt("boc") || !sh.SpAt("sanpham") {
		t.Fatalf("B chưa có dòng: %+v %v", sh, err)
	}
	// B có dòng rộng hơn trần: lưu y nguyên, hiệu lực bị cắt
	if _, err := s.SetDezonShare(bg, superA, ctB, omap.Of("projects", "all", "brandDefault", "price",
		"spNoi", omap.Of("sanpham", true, "boc", true))); err != nil {
		t.Fatal(err)
	}
	sh, err = s.ShareOf(ctxOf(ctB))
	if err != nil || sh == nil || sh.Projects != "none" || sh.BrandDefault != "view" || sh.SpAt("boc") {
		t.Fatalf("B có dòng: %+v %v", sh, err)
	}
	g, err := s.DezonShare(bg, ctB)
	if err != nil || g.Val("typeKey") != "ncc" || g.Val("ceiling") == nil || g.Val("share").(*omap.Map).Val("projects") != "all" {
		t.Fatalf("GET B: %v %v", g, err)
	}
	// C chưa phân loại, loại "" chưa đặt: như cũ
	if _, err := s.SetDezonShare(bg, superA, ctC, omap.Of("projects", "all")); err != nil {
		t.Fatal(err)
	}
	sh, err = s.ShareOf(ctxOf(ctC))
	if err != nil || sh == nil || sh.Projects != "all" || sh.BrandDefault != "price" {
		t.Fatalf("C không trần: %+v %v", sh, err)
	}
}
