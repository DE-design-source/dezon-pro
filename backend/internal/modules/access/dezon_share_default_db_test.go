package access

import (
	"context"
	"errors"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL): hệ thống đặt chia sẻ cho công ty B trong transaction với ngữ cảnh công ty B (như đăng ký
// tự phục vụ) -> chỉ B có dòng, C vẫn mặc định; mã dự án lạ bị bỏ; transaction huỷ thì không còn dòng. Dữ liệu tiền tố ZZ_, dọn bằng t.Cleanup.
func TestSetCompanyDezonShare_DB(t *testing.T) {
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
	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_DSM%'`) }
	clean()
	t.Cleanup(clean)
	var ctB, ctC string
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DSM nhận B') returning id::text`).Scan(&ctB); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DSM nhận C') returning id::text`).Scan(&ctC); err != nil {
		t.Fatal(err)
	}
	ctxOf := func(ct string) context.Context {
		return reqcache.With(tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct}))
	}
	body := omap.Of("projects", "selected", "projectCodes", []any{"ZZ_KHONG_CO"}, "parts", omap.Of("von", true), "brandDefault", "view")
	// transaction huỷ: không còn dòng
	errRollback := errors.New("huỷ")
	_ = db.Tx(ctxOf(ctB), func(ctx context.Context) error {
		if err := s.SetCompanyDezonShare(ctx, ctB, body); err != nil {
			t.Fatal(err)
		}
		return errRollback
	})
	var n int
	if err := pool.QueryRow(bg, `select count(*) from dezon_shares where company_id = $1`, ctB).Scan(&n); err != nil || n != 0 {
		t.Fatalf("huỷ transaction mà còn %d dòng %v", n, err)
	}
	if err := db.Tx(ctxOf(ctB), func(ctx context.Context) error { return s.SetCompanyDezonShare(ctx, ctB, body) }); err != nil {
		t.Fatal(err)
	}
	var mode, by string
	var codes []string
	if err := pool.QueryRow(bg, `select projects_mode, project_codes, updated_by from dezon_shares where company_id = $1`, ctB).
		Scan(&mode, &codes, &by); err != nil {
		t.Fatal(err)
	}
	if mode != "selected" || len(codes) != 0 || by != "he-thong" {
		t.Fatalf("dòng B: %s %v %s", mode, codes, by)
	}
	shB, err := s.ShareOf(ctxOf(ctB))
	if err != nil || shB == nil || !shB.Part("von") || shB.BrandLevel("ZZ_Hãng") != "view" {
		t.Fatalf("ShareOf B: %+v %v", shB, err)
	}
	shC, err := s.ShareOf(ctxOf(ctC))
	if err != nil || shC == nil || shC.Projects != "none" || shC.Part("von") || shC.BrandLevel("ZZ_Hãng") != "price" {
		t.Fatalf("C thấy cấu hình của B: %+v %v", shC, err)
	}
	// công ty chính: bỏ qua, không ghi
	if err := s.SetCompanyDezonShare(ctxOf(main), main, body); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `select count(*) from dezon_shares where company_id = $1`, main).Scan(&n); err != nil || n != 0 {
		t.Fatalf("công ty chính có %d dòng %v", n, err)
	}
}
