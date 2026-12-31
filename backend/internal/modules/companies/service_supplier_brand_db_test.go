package companies

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestSupplierAssignBrandDB (N65): chỉ định nhà cung cấp + thương hiệu qua access thật: tài khoản chỉ thấy thương hiệu được chọn (sản phẩm
// không ghi thương hiệu cũng ẩn), soChiDinh đếm theo thương hiệu, chọn đủ mọi thương hiệu = không giới hạn, danh sách rỗng / thương hiệu lạ -> 400.
func TestSupplierAssignBrandDB(t *testing.T) {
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
	bg := context.Background()
	accessSvc := access.New(access.Deps{DB: db})
	main, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(main) == 0 {
		t.Fatalf("database thử chưa có công ty chính: %v", err)
	}
	mainID := main[0].Val("id")
	tag := fmt.Sprintf("zz-tb-%d", time.Now().UnixNano()%1e9)
	t.Cleanup(func() {
		const cts = "(select id from companies where code like $1 || '%')"
		for _, q := range []string{
			"delete from audit_logs where company_id in " + cts, "delete from access_grants where company_id in " + cts,
			"delete from user_dezon_suppliers where company_id in " + cts, "delete from dezon_shares where company_id in " + cts,
			"delete from products where supplier_name like $1 || '%'",
			"delete from users where company_id in " + cts, "delete from companies where code like $1 || '%'",
		} {
			if _, err := pool.Exec(bg, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	})
	// một nhà cung cấp, hai thương hiệu (2 + 1 sản phẩm) và một sản phẩm không ghi thương hiệu
	ncc, h1, h2 := tag+" Lyk", tag+" Lyk", tag+" Laman"
	for i, h := range []string{h1, h1, h2, ""} {
		if _, err := db.InsertOne(bg, "db_san_pham", omap.Of("ma_sp", fmt.Sprintf("ZZ-%s-%d", tag, i), "ten_sp", "ZZ_SP", "nganh", "TB Vệ sinh",
			"thuong_hieu", h, "nha_cung_cap", ncc, "cong_ty_id", mainID), database.Opt{NoScope: true}); err != nil {
			t.Fatal(err)
		}
	}

	usersSvc := users.New(users.Deps{DB: db})
	s := New(Deps{DB: db, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc, SupplierAssigner: accessSvc})
	usersSvc.SetCompanyReader(s)
	ctx := tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: mainID})
	sa := &actor.Actor{U: "zz_ncc_super", R: "super", CT: mainID}

	out, err := s.CreateSupplierAccount(ctx, sa, omap.Of("ten", "ZZ_NCC "+tag, "ma", tag+"-a", "username", "chu", "password", "matkhau1",
		"nhaCungCap", []any{ncc}, "thuongHieuNcc", omap.Of(ncc, []any{h1})))
	if err != nil {
		t.Fatal(err)
	}
	if out.Val("soChiDinh") != 2.0 || js(t, out.Val("thuongHieuNcc")) != js(t, omap.Of(ncc, []any{h1})) {
		t.Errorf("tạo: %s", js(t, out))
	}
	ct, uid := jsval.ToString(jsval.AsMap(out.Val("company")).Val("id")), jsval.ToString(jsval.AsMap(out.Val("user")).Val("id"))
	muc := func(brand string) string {
		t.Helper()
		sh, err := accessSvc.ShareOf(tenant.With(bg, tenant.Ctx{UID: uid, Role: "admin", CongTyID: ct}))
		if err != nil {
			t.Fatal(err)
		}
		return sh.ProductLevelOf(brand, ncc)
	}
	if muc(h1) != "price" || muc(h2) == "price" || muc("") == "price" {
		t.Errorf("giới hạn %s: %s / %s / không thương hiệu %s", h1, muc(h1), muc(h2), muc(""))
	}

	put := func(hieu any) (*omap.Map, error) {
		return s.SetSupplierAssign(ctx, sa, ct, uid, omap.Of("nhaCungCap", []any{ncc}, "thuongHieuNcc", hieu))
	}
	if out, err := put(omap.Of(ncc, []any{h2})); err != nil || out.Val("soChiDinh") != 1.0 ||
		js(t, out.Val("thuongHieuNcc")) != js(t, omap.Of(ncc, []any{h2})) || muc(h2) != "price" || muc(h1) == "price" {
		t.Errorf("đổi thương hiệu: %v %v", out, err)
	}
	for _, h := range []any{omap.Of(ncc, []any{}), omap.Of(ncc, []any{tag + " la"}), omap.Of(ncc, "x")} {
		if _, err := put(h); statusOf(err) != 400 {
			t.Errorf("%s: %v", js(t, h), err)
		}
	}
	var giu bool
	if err := pool.QueryRow(bg, "select supplier_brands = $2::jsonb from user_dezon_suppliers where user_id::text = $1", uid,
		js(t, omap.Of(ncc, []any{h2}))).Scan(&giu); err != nil || !giu {
		t.Errorf("bị từ chối mà đổi dữ liệu: %v %v", giu, err)
	}
	lst, err := s.ListSupplierAccounts(ctx, sa)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range jsval.AsArray(lst.Val("suppliers")) {
		if m := jsval.AsMap(x); m.Val("id") == ct && (m.Val("soChiDinh") != 1.0 || js(t, m.Val("thuongHieuNcc")) != js(t, omap.Of(ncc, []any{h2}))) {
			t.Errorf("danh sách: %s", js(t, m))
		}
	}
	// chọn đủ mọi thương hiệu = không giới hạn: thấy cả sản phẩm không ghi thương hiệu
	if out, err := put(omap.Of(ncc, []any{h1, h2})); err != nil || out.Val("soChiDinh") != 4.0 || js(t, out.Val("thuongHieuNcc")) != "{}" ||
		muc("") != "price" {
		t.Errorf("đủ thương hiệu: %v %v", out, err)
	}
}
