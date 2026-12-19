package access

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0095): lưu / đọc / ghi đè cấu hình chia sẻ, text[] / jsonb đọc ra đúng dạng,
// cách ly công ty B / C (ShareOf của C không thấy dòng của B; bộ lọc TenantTables), CHECK của bảng.
// Dữ liệu thử tiền tố ZZ_, dọn bằng t.Cleanup (xoá công ty thử, dòng chia sẻ xoá theo ON DELETE CASCADE).
func TestDezonShare_DB(t *testing.T) {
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
	var code string // 1 dự án của công ty chính ("" = không có, thử bằng chế độ all)
	_ = pool.QueryRow(bg, `select project_code from projects where company_id = $1 order by project_code limit 1`, main).Scan(&code)

	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_DS%'`) }
	clean()
	t.Cleanup(clean)
	var ctB, ctC string
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DS nhận B') returning id::text`).Scan(&ctB); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DS nhận C') returning id::text`).Scan(&ctC); err != nil {
		t.Fatal(err)
	}

	body := omap.Of("projects", "all", "parts", omap.Of("von", true, "anh", false), "brandDefault", "view",
		"brandLevels", omap.Of("ZZ_Hãng A", "hidden", "ZZ_Hãng B", "view"))
	if code != "" {
		body.Set("projects", "selected").Set("projectCodes", []any{code})
	}
	out, err := s.SetDezonShare(bg, superA, ctB, body)
	if err != nil {
		t.Fatal(err)
	}
	if lv := js(t, out.Val("brandLevels")); lv != `{"ZZ_Hãng A":"hidden"}` {
		t.Fatalf("brandLevels lưu: %s", lv)
	}
	// ghi đè (không thêm dòng thứ 2)
	if _, err := s.SetDezonShare(bg, superA, ctB, omap.Of("parts", omap.Of("khach", true))); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(bg, `select count(*) from dezon_shares where company_id = $1`, ctB).Scan(&n); err != nil || n != 1 {
		t.Fatalf("số dòng của B = %d %v", n, err)
	}
	g, err := s.DezonShare(bg, ctB)
	if err != nil {
		t.Fatal(err)
	}
	sh := g.Val("share").(*omap.Map)
	if js(t, sh.Val("parts")) != `{"gia":true,"von":true,"khach":true,"boc":true,"anh":false,"taiLieu":true}` || sh.Val("brandDefault") != "view" {
		t.Fatalf("GET B: %s", js(t, sh))
	}
	if code != "" && js(t, sh.Val("projectCodes")) != `["`+code+`"]` {
		t.Fatalf("projectCodes B: %s", js(t, sh))
	}
	if g, err := s.DezonShare(bg, main); err != nil || g.Val("isMain") != true || g.Val("share") != nil {
		t.Fatalf("GET công ty chính: %v %v", g, err)
	}
	if _, err := s.SetDezonShare(bg, superA, main, omap.Of("projects", "all")); status(err) != 400 {
		t.Fatalf("PUT công ty chính: %v", err)
	}
	if _, err := s.SetDezonShare(bg, superA, ctB, omap.Of("projects", "selected", "projectCodes", []any{"ZZ_KHONG_CO"})); status(err) != 400 {
		t.Fatalf("PUT mã lạ: %v", err)
	}

	ctxOf := func(ct string) context.Context {
		return reqcache.With(tenant.With(bg, tenant.Ctx{UID: "x", Role: "admin", CongTyID: ct}))
	}
	shB, err := s.ShareOf(ctxOf(ctB))
	if err != nil || shB == nil {
		t.Fatalf("ShareOf B: %v %v", shB, err)
	}
	if jsval.Str(shB.MainID) != main || !shB.Part("von") || shB.Part("anh") || shB.BrandLevel("zz_hãng a") != "hidden" ||
		shB.BrandLevel("ZZ_Hãng B") != "view" {
		t.Fatalf("ShareOf B sai: %+v", shB)
	}
	if code != "" && (!shB.ProjectShared(code) || shB.Projects != "selected") {
		t.Fatalf("ShareOf B dự án: %+v", shB)
	}
	// cách ly: C không có dòng -> mặc định, không thấy gì của B
	shC, err := s.ShareOf(ctxOf(ctC))
	if err != nil || shC == nil || shC.Projects != "none" || shC.Part("von") || shC.BrandLevel("ZZ_Hãng A") != "price" {
		t.Fatalf("ShareOf C thấy dòng của B: %+v %v", shC, err)
	}
	if code != "" && shC.ProjectShared(code) {
		t.Fatal("C thấy dự án chia sẻ cho B")
	}
	// TenantTables: đang đăng nhập công ty C đọc bảng không có NoScope thì không ra dòng của B
	rows, err := db.Select(ctxOf(ctC), tblShare, database.SelectOpt{Select: "id,cong_ty_id"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if jsval.Str(r.Val("cong_ty_id")) != ctC {
			t.Fatalf("công ty C đọc được dòng của công ty khác: %v", r)
		}
	}
	// công ty chính đọc ShareOf -> nil
	if sh, err := s.ShareOf(ctxOf(main)); sh != nil || err != nil {
		t.Fatalf("ShareOf công ty chính: %+v %v", sh, err)
	}
	// CHECK của 0095
	if _, err := pool.Exec(bg, `update dezon_shares set projects_mode = 'x' where company_id = $1`, ctB); err == nil {
		t.Fatal("CHECK projects_mode không chặn")
	}
	if _, err := pool.Exec(bg, `update dezon_shares set brand_levels = '{"a":"x"}' where company_id = $1`, ctB); err == nil {
		t.Fatal("CHECK brand_levels không chặn")
	}
}
