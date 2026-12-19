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

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0093): lưu / đọc / ghi đè mức xem theo thương hiệu, jsonb đọc ra đúng dạng,
// ràng buộc mức hợp lệ, cách ly công ty A / B (bộ lọc ghi rõ + TenantTables), OwnerRules qua Postgres.
func TestBrandRepo_DB(t *testing.T) {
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
	us, err := db.Select(bg, "users", database.SelectOpt{Select: "id,username,role,cong_ty_id", Filter: "cong_ty_id=not.is.null&role=neq.super",
		Order: "cong_ty_id.asc,id.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	var ua, ub *omap.Map // 2 tài khoản ở 2 công ty khác nhau
	for i := 1; i < len(us) && ub == nil; i++ {
		if jsval.Str(us[i].Val("cong_ty_id")) != jsval.Str(us[0].Val("cong_ty_id")) {
			ua, ub = us[0], us[i]
		}
	}
	if ub == nil {
		t.Fatal("database thử cần tài khoản ở 2 công ty")
	}
	cta, ida := jsval.Str(ua.Val("cong_ty_id")), jsval.Str(ua.Val("id"))
	ctb, idb := jsval.Str(ub.Val("cong_ty_id")), jsval.Str(ub.Val("id"))
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	// chỉ đụng dòng của 2 tài khoản dùng trong test: chụp dòng có sẵn, xoá để thử, cuối test trả lại như cũ
	type snap struct {
		has      bool
		ct, user string
		row      []any
	}
	const cols = `all_suppliers, suppliers, is_supplier_account, default_brand_level, brand_levels, updated_by, updated_at`
	snaps := []*snap{{ct: cta, user: ida}, {ct: ctb, user: idb}}
	for _, x := range snaps {
		rows, err := pool.Query(bg, `select `+cols+` from access_supplier_scopes where company_id = $1 and user_id = $2`, x.ct, x.user)
		if err != nil {
			t.Fatal(err)
		}
		if rows.Next() {
			x.has = true
			if x.row, err = rows.Values(); err != nil {
				t.Fatal(err)
			}
		}
		rows.Close()
	}
	zzSP := func() {
		_, _ = pool.Exec(bg, `delete from products where product_code like 'ZZ\_THT\_%'`)
	}
	restore := func() {
		zzSP()
		for _, x := range snaps {
			_, _ = pool.Exec(bg, `delete from access_supplier_scopes where company_id = $1 and user_id = $2`, x.ct, x.user)
			if x.has {
				_, _ = pool.Exec(bg, `insert into access_supplier_scopes (company_id, user_id, `+cols+`)
					values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, append([]any{x.ct, x.user}, x.row...)...)
			}
		}
	}
	t.Cleanup(restore)
	zzSP()
	for _, x := range snaps {
		if _, err := pool.Exec(bg, `delete from access_supplier_scopes where company_id = $1 and user_id = $2`, x.ct, x.user); err != nil {
			t.Fatal(err)
		}
	}

	r := NewRepository(db).(*pgRepo)
	if row, err := r.BrandScope(bg, cta, ida); err != nil || row != nil {
		t.Fatalf("chưa có dòng: %v %v", row, err)
	}
	if row, err := r.BrandScope(bg, cta, "khong-phai-uuid"); err != nil || row != nil {
		t.Errorf("id sai dạng = không có: %v %v", row, err)
	}
	lv := omap.Of("", "price", "ZZ_TH Uten", "hidden")
	for i := 0; i < 2; i++ { // lưu 2 lần: ghi đè, không nhân dòng
		if err := r.SaveBrandScope(bg, cta, ida, "view", lv, "zz_test", jsval.NowISO()); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := pool.QueryRow(bg, `select count(*) from access_supplier_scopes where user_id = $1`, ida).Scan(&n); err != nil || n != 1 {
		t.Errorf("số dòng = %d %v", n, err)
	}
	row, err := r.BrandScope(bg, cta, ida)
	if err != nil || row == nil {
		t.Fatalf("đọc: %v %v", row, err)
	}
	if got, _ := omap.MarshalString(row.Val("muc_mac_dinh")); got != `"view"` {
		t.Errorf("muc_mac_dinh = %s", got)
	}
	if m, ok := row.Val("muc_thuong_hieu").(*omap.Map); !ok || m.Len() != 2 || m.Val("") != "price" || m.Val("ZZ_TH Uten") != "hidden" {
		t.Errorf("muc_thuong_hieu = %v", row.Val("muc_thuong_hieu"))
	}
	// cột cũ (deprecated 0093) giữ mặc định khi thêm dòng mới
	var all, seller bool
	if err := pool.QueryRow(bg, `select all_suppliers, is_supplier_account from access_supplier_scopes where user_id = $1`, ida).Scan(&all, &seller); err != nil || all || seller {
		t.Errorf("cột cũ = %v %v %v", all, seller, err)
	}
	// cách ly: đúng tài khoản nhưng sai công ty / công ty B không thấy dòng của A
	if row, err := r.BrandScope(bg, ctb, ida); err != nil || row != nil {
		t.Errorf("sai công ty: %v %v", row, err)
	}
	if err := r.SaveBrandScope(bg, ctb, idb, "price", nil, "zz_test", jsval.NowISO()); err != nil {
		t.Fatal(err)
	}
	if row, _ := r.BrandScope(bg, cta, idb); row != nil {
		t.Error("dòng của công ty B đọc được dưới công ty A")
	}
	if row, _ := r.BrandScope(bg, cta, ida); row == nil || row.Val("muc_mac_dinh") != "view" {
		t.Error("lưu cho công ty B làm đổi dòng của A")
	}
	// TenantTables: đọc không NoScope trong ngữ cảnh công ty A chỉ thấy dòng của A
	ctxA := tenant.With(bg, tenant.Ctx{UID: ida, Role: "user", CongTyID: cta})
	rows, err := db.Select(ctxA, tblNcc, database.SelectOpt{Select: "tai_khoan_id"})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range rows {
		if jsval.Str(x.Val("tai_khoan_id")) == idb {
			t.Error("ngữ cảnh công ty A thấy dòng của công ty B")
		}
	}
	if len(rows) == 0 {
		t.Error("ngữ cảnh công ty A phải thấy dòng của A")
	}
	// ràng buộc: mức lạ, mức riêng không phải chuỗi, không phải object -> bị chặn
	for _, q := range []string{
		`update access_supplier_scopes set default_brand_level = 'all' where user_id = $1`,
		`update access_supplier_scopes set brand_levels = '{"a": "all"}' where user_id = $1`,
		`update access_supplier_scopes set brand_levels = '{"a": 1}' where user_id = $1`,
		`update access_supplier_scopes set brand_levels = '["price"]' where user_id = $1`,
	} {
		if _, err := pool.Exec(bg, q, ida); err == nil {
			t.Errorf("phải bị chặn: %s", q)
		}
	}
	// tên thương hiệu của sản phẩm: đúng số sản phẩm của công ty A
	names, err := r.BrandNames(bg, cta)
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `select count(*) from products where company_id = $1`, cta).Scan(&n); err != nil || n != len(names) {
		t.Errorf("BrandNames = %d tên, sản phẩm = %d (%v)", len(names), n, err)
	}

	// sản phẩm theo người tạo: so không phân biệt hoa thường, "_" trong username không phải ký tự đại diện, chỉ trong công ty đã cho
	if _, err := pool.Exec(bg, `insert into products (product_name, product_code, brand, supplier_name, company_id, created_by) values
		('ZZ thử TH', 'ZZ_THT_1', 'ZZ_TH Một', 'NCC X', $1, 'ZZ_T1'), ('ZZ thử TH', 'ZZ_THT_2', 'ZZ_TH Hai', 'NCC X', $1, 'zzxt1'),
		('ZZ thử TH', 'ZZ_THT_3', 'ZZ_TH Ba', 'NCC X', $2, 'zz_t1')`, cta, ctb); err != nil {
		t.Fatal(err)
	}
	if got, err := r.CreatorBrands(bg, []string{cta}, "zz_t1"); err != nil || len(got) != 1 || got[0] != "ZZ_TH Một" {
		t.Errorf("CreatorBrands công ty A = %v %v", got, err)
	}
	if got, err := r.CreatorBrands(bg, []string{cta, ctb}, "zz_t1"); err != nil || len(got) != 2 {
		t.Errorf("CreatorBrands A + B = %v %v", got, err)
	}
	if got, err := r.CreatorBrands(bg, []string{cta}, ""); err != nil || len(got) != 0 {
		t.Errorf("username rỗng = %v %v", got, err)
	}
	if used, err := r.CreatorNameInUse(bg, "ZZ_t1"); !used || err != nil {
		t.Errorf("CreatorNameInUse zz_t1 = %v %v", used, err)
	}
	if used, err := r.CreatorNameInUse(bg, "zz_x1"); used || err != nil { // không khớp 'zzxt1' qua ký tự đại diện
		t.Errorf("CreatorNameInUse zz_x1 = %v %v", used, err)
	}
	if used, err := r.CreatorNameInUse(bg, "zz_t"); used || err != nil {
		t.Errorf("CreatorNameInUse khớp một phần = %v %v", used, err)
	}
	// kho chung: khớp cách materials.spChungID đọc
	var want string
	if err := pool.QueryRow(bg, `select coalesce((select d.id::text from companies c, companies d where c.id = $1
		and c.has_dezon_catalog_access is true and d.is_main is true and d.id <> c.id limit 1), '')`, cta).Scan(&want); err != nil {
		t.Fatal(err)
	}
	if got, err := r.SharedCatalogCompany(bg, cta); err != nil || got != want {
		t.Errorf("SharedCatalogCompany = %q %v, muốn %q", got, err, want)
	}
	zzSP()

	// OwnerRules qua Postgres: mặc định view, "Chưa ghi thương hiệu" có giá, "ZZ_TH Uten" Ẩn; sản phẩm của chính mình thấy giá
	s := New(Deps{DB: db})
	ctx := reqcache.With(bg)
	a := &actor.Actor{UID: ida, U: jsval.Str(ua.Val("username")), R: "staff", CT: cta}
	ru, err := s.OwnerRules(ctx, a, "qs")
	if err != nil || ru == nil {
		t.Fatalf("OwnerRules: %v %v", ru, err)
	}
	h, _ := ru.(rowHiderT)
	if ru.Denied("sanpham", contracts.OwnerKey("zz_khac", ""), "giaDaiLy", "view") ||
		!ru.Denied("sanpham", contracts.OwnerKey("zz_khac", "ZZ_TH Khác"), "gia_ban_le", "view") ||
		ru.Denied("sanpham", contracts.OwnerKey(a.U, "ZZ_TH Khác"), "gia_ban_le", "view") ||
		h == nil || !h.HidesRow(contracts.OwnerKey("zz_khac", "zz_th uten")) || h.HidesRow(contracts.OwnerKey("zz_khac", "ZZ_TH Khác")) {
		t.Error("Denied / HidesRow sai")
	}
	// API lưu / đọc qua service: super lưu cho tài khoản công ty B (không phải admin)
	if jsval.Str(ub.Val("role")) != "admin" {
		out, err := s.SetBrandAccess(bg, &actor.Actor{UID: "zz", U: "zz_super", R: "super"}, idb, "hidden",
			[]any{omap.Of("name", " ZZ_TH B ", "level", "price"), omap.Of("name", "ZZ_TH C", "level", "hidden")})
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := omap.MarshalString(out.Val("brands")); got != `[{"name":"ZZ_TH B","level":"price"}]` || out.Val("defaultLevel") != "hidden" {
			t.Errorf("brands = %s", got)
		}
		if row, _ := r.BrandScope(bg, cta, ida); row == nil || row.Val("muc_mac_dinh") != "view" {
			t.Error("lưu qua service cho B làm đổi dòng của A")
		}
	}
}
