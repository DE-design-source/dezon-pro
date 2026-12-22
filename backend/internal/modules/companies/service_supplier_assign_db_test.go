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

// TestSupplierAssignDB: chỉ định nhà cung cấp trong kho Dezon cùng transaction với tạo tài khoản (tên lạ thì không còn dòng nào); từng tài
// khoản chỉ thấy đúng sản phẩm ghi tên được chỉ định cho mình, hàng cùng thương hiệu của nhà cung cấp khác vẫn ẩn, không dòng sản phẩm nào bị sao chép.
func TestSupplierAssignDB(t *testing.T) {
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
	tag := fmt.Sprintf("zz-th-%d", time.Now().UnixNano()%1e9)
	t.Cleanup(func() {
		const cts = "(select id from companies where code like $1 || '%')"
		for _, q := range []string{
			"delete from audit_logs where company_id in " + cts, "delete from access_grants where company_id in " + cts,
			"delete from user_dezon_suppliers where company_id in " + cts, "delete from dezon_shares where company_id in " + cts, "delete from dezon_reviews where company_id in " + cts, "delete from products where brand like $1 || '%'",
			"delete from users where company_id in " + cts, "delete from companies where code like $1 || '%'",
		} {
			if _, err := pool.Exec(bg, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	})
	dem := func(q string) (n int) {
		t.Helper()
		if err := pool.QueryRow(bg, q, tag).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// một thương hiệu, ba nhà cung cấp
	hieu, ncc1, ncc2, ncc3 := tag+" Dulux", tag+" Lyk", tag+" Laman", tag+" khac"
	for i, n := range []string{ncc1, ncc1, ncc2, ncc3} {
		if _, err := db.InsertOne(bg, "db_san_pham", omap.Of("ma_sp", fmt.Sprintf("ZZ-%s-%d", tag, i), "ten_sp", "ZZ_SP", "nganh", "TB Vệ sinh",
			"thuong_hieu", hieu, "nha_cung_cap", n, "cong_ty_id", mainID), database.Opt{NoScope: true}); err != nil {
			t.Fatal(err)
		}
	}

	usersSvc := users.New(users.Deps{DB: db})
	s := New(Deps{DB: db, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc, SupplierAssigner: accessSvc})
	usersSvc.SetCompanyReader(s)
	ctx := tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: mainID})
	sa := &actor.Actor{U: "zz_ncc_super", R: "super", CT: mainID}
	body := func(ma string, ten ...any) *omap.Map {
		return omap.Of("ten", "ZZ_NCC "+ma, "ma", ma, "username", "chu", "password", "matkhau1", "nhaCungCap", ten)
	}

	if _, err := s.CreateSupplierAccount(ctx, sa, body(tag+"-a", ncc1, tag+" la")); statusOf(err) != 400 {
		t.Fatalf("tên lạ: %v", err)
	}
	if n := dem("select (select count(*) from companies where code like $1 || '%')::int + (select count(*) from users where username like 'chu.' || $1 || '%')::int"); n != 0 {
		t.Fatalf("tên lạ mà còn %d dòng", n)
	}

	tao := func(ma string, ten ...any) (ct, uid string) {
		t.Helper()
		out, err := s.CreateSupplierAccount(ctx, sa, body(ma, ten...))
		if err != nil {
			t.Fatal(err)
		}
		if want := map[int]float64{0: 0, 2: 3}[len(ten)]; out.Val("soChiDinh") != want {
			t.Errorf("%s: soChiDinh %v", ma, out.Val("soChiDinh"))
		}
		return jsval.ToString(jsval.AsMap(out.Val("company")).Val("id")), jsval.ToString(jsval.AsMap(out.Val("user")).Val("id"))
	}
	a, ua := tao(tag+"-a", ncc1, ncc2)
	b, ub := tao(tag + "-b")
	nv, err := s.CreateCongTyUser(ctx, sa, a, omap.Of("username", "nv."+tag+"-a", "password", "matkhau1", "role", "staff", "hoTen", "ZZ_NV"))
	if err != nil {
		t.Fatal(err)
	}
	ua2 := jsval.ToString(jsval.Get(nv, "id"))
	muc := func(ct, uid, ncc string) string {
		t.Helper()
		sh, err := accessSvc.ShareOf(tenant.With(bg, tenant.Ctx{UID: uid, Role: "staff", CongTyID: ct}))
		if err != nil {
			t.Fatal(err)
		}
		return sh.LevelAtOf("ncc", hieu, ncc) + "/" + sh.LevelAtOf("sanpham", hieu, ncc) + "/" + sh.LevelAtOf("boc", hieu, ncc) + "/" + sh.ProductLevelOf(hieu, ncc)
	}
	co := func(ct string) (v bool) {
		t.Helper()
		if err := pool.QueryRow(bg, "select has_dezon_catalog_access from companies where id::text = $1", ct).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	const het, an = "price/price/price/price", "hidden/hidden/hidden/hidden"
	if !co(a) || co(b) || muc(a, ua, ncc1) != het || muc(a, ua, ncc2) != het || muc(a, ua, ncc3) != an || muc(a, ua2, ncc1) != an {
		t.Errorf("sau khi tạo: cờ %v %v, mức %s %s %s, tài khoản kia %s", co(a), co(b), muc(a, ua, ncc1), muc(a, ua, ncc2), muc(a, ua, ncc3), muc(a, ua2, ncc1))
	}

	put := func(ct any, uid string, ten ...any) (*omap.Map, error) {
		return s.SetSupplierAssign(ctx, sa, ct, uid, omap.Of("nhaCungCap", append([]any{}, ten...)))
	}
	hop := func(out *omap.Map) any { return jsval.AsMap(out.Val("congTy")).Val("soChiDinh") }
	if out, err := put(b, ub, ncc2); err != nil || out.Val("soChiDinh") != 1.0 || !co(b) || muc(b, ub, ncc2) != het || muc(b, ub, ncc1) != an {
		t.Errorf("chỉ định sau: %v %v, cờ %v", out, err, co(b))
	}
	// tài khoản thứ hai của a: danh sách riêng, tên trùng chỉ đếm một lần ở hợp
	if out, err := put(a, ua2, ncc2, ncc3); err != nil || out.Val("soChiDinh") != 2.0 || hop(out) != 4.0 || muc(a, ua2, ncc3) != het ||
		muc(a, ua2, ncc1) != an || muc(a, ua, ncc3) != an || muc(a, "", ncc1) != het || muc(a, "", ncc3) != het {
		t.Errorf("tài khoản thứ hai: %v %v", out, err)
	}
	if out, err := put(a, ua); err != nil || out.Val("soChiDinh") != 0.0 || hop(out) != 2.0 || !co(a) || muc(a, ua, ncc1) != an ||
		muc(a, ua2, ncc2) != het || muc(b, ub, ncc2) != het {
		t.Errorf("bỏ chỉ định: %v %v, cờ %v, mức %s", out, err, co(a), muc(a, ua, ncc1))
	}
	if out, err := put(a, ua2); err != nil || hop(out) != 0.0 || !co(a) || muc(a, "", ncc2) != an {
		t.Errorf("bỏ hết: %v %v, cờ %v", out, err, co(a))
	}
	for _, uid := range []string{ub, "khong-phai-uuid", "00000000-0000-0000-0000-000000000000"} {
		if _, err := put(a, uid, ncc1); statusOf(err) != 404 {
			t.Errorf("tài khoản %s: %v", uid, err)
		}
	}
	if _, err := put(a, ua, tag+" la"); statusOf(err) != 400 {
		t.Errorf("tên lạ: %v", err)
	}
	for _, id := range []any{"khong-phai-uuid", "00000000-0000-0000-0000-000000000000", mainID} {
		if _, err := put(id, ua, ncc1); statusOf(err) != 404 {
			t.Errorf("%v: %v", id, err)
		}
	}

	out, err := s.ListSupplierAccounts(ctx, sa)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range jsval.AsArray(out.Val("suppliers")) {
		if m := jsval.AsMap(x); m.Val("id") == b && (js(t, m.Val("nhaCungCap")) != js(t, []any{ncc2}) || m.Val("soChiDinh") != 1.0 || m.Val("soSp") != 0.0) {
			t.Errorf("danh sách: %s", js(t, m))
		}
	}
	// bản chép ở kho Dezon của sản phẩm do chính b đưa lên (duyệt N61): b không thấy nên không đếm; a vẫn đếm; lặp / mã lạ không trừ thêm
	chep, err := db.Select(bg, "db_san_pham", database.SelectOpt{Select: "id", Filter: database.Eq("cong_ty_id", mainID) + "&" +
		database.Eq("ma_sp", "ZZ-"+tag+"-2"), NoScope: true})
	if err != nil || len(chep) != 1 {
		t.Fatalf("sản phẩm bản chép: %v %v", chep, err)
	}
	for i, ref := range []any{jsval.ToString(chep[0].Val("id")), jsval.ToString(chep[0].Val("id")), "khong-phai-so", nil} {
		if _, err := db.InsertOne(bg, "duyet_dezon", omap.Of("cong_ty_id", b, "loai", "sp", "khoa", fmt.Sprintf("%s-%d", tag, i), "trang_thai", "approved",
			"ma_dezon", ref), database.Opt{NoScope: true}); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := put(b, ub, ncc1, ncc2); err != nil || out.Val("soChiDinh") != 2.0 {
		t.Errorf("PUT có bản chép của chính mình: %v %v", out, err)
	}
	if out, err := put(a, ua, ncc1, ncc2); err != nil || out.Val("soChiDinh") != 3.0 {
		t.Errorf("PUT, bản chép của công ty khác: %v %v", out, err)
	}
	if out, err = s.ListSupplierAccounts(ctx, sa); err != nil {
		t.Fatal(err)
	}
	for _, x := range jsval.AsArray(out.Val("suppliers")) {
		m := jsval.AsMap(x)
		if want, ok := map[any]float64{a: 3, b: 2}[m.Val("id")]; ok && m.Val("soChiDinh") != want {
			t.Errorf("danh sách có bản chép: %s, muốn %v", js(t, m), want)
		}
	}
	if n := dem("select count(*)::int from products where brand like $1 || '%'"); n != 4 {
		t.Errorf("không được sao chép sản phẩm: %d dòng", n)
	}
}
