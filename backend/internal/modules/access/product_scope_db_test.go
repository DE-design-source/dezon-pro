package access

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0097): lưu / đọc / ghi đè / xoá phạm vi sản phẩm, cách ly công ty A / B
// (admin công ty A không đọc / ghi được tài khoản công ty B; bảng trong TenantTables), dòng có sẵn trả lại như cũ.
func TestProductScopeRepo_DB(t *testing.T) {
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
	us, err := db.Select(bg, "users", database.SelectOpt{Select: "id,username,role,cong_ty_id",
		Filter: "cong_ty_id=not.is.null&role=not.in.(super,admin)", Order: "cong_ty_id.asc,id.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	var ua, ub *omap.Map // 2 nhân viên ở 2 công ty khác nhau
	for i := 1; i < len(us) && ub == nil; i++ {
		if jsval.Str(us[i].Val("cong_ty_id")) != jsval.Str(us[0].Val("cong_ty_id")) {
			ua, ub = us[0], us[i]
		}
	}
	if ub == nil {
		t.Fatal("database thử cần nhân viên ở 2 công ty")
	}
	cta, ida := jsval.Str(ua.Val("cong_ty_id")), jsval.Str(ua.Val("id"))
	ctb, idb := jsval.Str(ub.Val("cong_ty_id")), jsval.Str(ub.Val("id"))
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	// chụp dòng có sẵn của 2 tài khoản, cuối test trả lại như cũ
	const cols = `company_id, mode, show_dezon, updated_by, updated_at`
	saved := map[string][]any{}
	for _, id := range []string{ida, idb} {
		rows, err := pool.Query(bg, `select `+cols+` from user_product_scopes where user_id = $1`, id)
		if err != nil {
			t.Fatal(err)
		}
		if rows.Next() {
			if saved[id], err = rows.Values(); err != nil {
				t.Fatal(err)
			}
		}
		rows.Close()
	}
	t.Cleanup(func() {
		for _, id := range []string{ida, idb} {
			_, _ = pool.Exec(bg, `delete from user_product_scopes where user_id = $1`, id)
			if v, ok := saved[id]; ok {
				_, _ = pool.Exec(bg, `insert into user_product_scopes (user_id, `+cols+`) values ($1, $2, $3, $4, $5, $6)`,
					append([]any{id}, v...)...)
			}
		}
	})
	_, _ = pool.Exec(bg, `delete from user_product_scopes where user_id = any($1)`, []string{ida, idb})

	s := New(Deps{DB: db})
	s.now = func() string { return "2026-12-17T00:00:00.000Z" }
	admA := &actor.Actor{UID: "zz-admin", U: "ZZ_admin_a", R: "admin", CT: cta}
	ctx := func() context.Context { return reqcache.With(bg) }

	if got, err := s.SetProductScope(ctx(), admA, ida, "own", false); err != nil || js(t, got) != `{"mode":"own","dezon":false}` {
		t.Fatalf("đặt own = %v %v", got, err)
	}
	staffA := &actor.Actor{UID: ida, R: jsval.Str(ua.Val("role")), CT: cta}
	if p, err := s.ProductScopeOf(ctx(), staffA); err != nil || p != (contracts.ProductScope{Mode: "own"}) {
		t.Errorf("đọc lại = %+v %v", p, err)
	}
	// ghi đè
	if _, err := s.SetProductScope(ctx(), admA, ida, "none", true); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.ProductScopeOf(ctx(), staffA); p != (contracts.ProductScope{Mode: "none", Dezon: true}) {
		t.Errorf("ghi đè = %+v", p)
	}
	// cách ly A / B: admin công ty A với tài khoản công ty B -> 404, không ghi gì
	if _, err := s.SetProductScope(ctx(), admA, idb, "own", true); status(err) != 404 {
		t.Errorf("ghi tài khoản công ty khác = %v", err)
	}
	if _, err := s.ProductScope(ctx(), admA, idb); status(err) != 404 {
		t.Errorf("đọc tài khoản công ty khác = %v", err)
	}
	// TenantTables: ngữ cảnh công ty B không thấy dòng của công ty A
	ctxB := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ctb})
	rows, err := db.Select(ctxB, tblPScope, database.SelectOpt{Select: "nguoi_dung_id", Filter: database.Eq("nguoi_dung_id", ida)})
	if err != nil || len(rows) != 0 {
		t.Errorf("công ty B thấy dòng của A: %v %v", rows, err)
	}
	ctxA := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: cta})
	if rows, err := db.Select(ctxA, tblPScope, database.SelectOpt{Select: "nguoi_dung_id", Filter: database.Eq("nguoi_dung_id", ida)}); err != nil || len(rows) != 1 {
		t.Errorf("công ty A không thấy dòng của mình: %v %v", rows, err)
	}
	// về mặc định = xoá dòng
	if _, err := s.SetProductScope(ctx(), admA, ida, "all", true); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(bg, `select count(*) from user_product_scopes where user_id = $1`, ida).Scan(&n); err != nil || n != 0 {
		t.Errorf("all + dezon true còn %d dòng (%v)", n, err)
	}
	// CHECK mode
	if _, err := pool.Exec(bg, `insert into user_product_scopes (company_id, user_id, mode) values ($1, $2, 'x')`, cta, ida); err == nil {
		t.Error("CHECK mode phải chặn giá trị lạ")
	}
}
