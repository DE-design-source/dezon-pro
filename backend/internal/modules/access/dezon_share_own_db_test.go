package access

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0104): lưu / đọc user_dezon_suppliers trong transaction (huỷ thì không còn gì), hai tài
// khoản cùng công ty và hai công ty A / B không lẫn, chuyển công ty, xoá tài khoản thì xoá theo. Dữ liệu tiền tố ZZ_, dọn bằng t.Cleanup.
func TestOwnSuppliers_DB(t *testing.T) {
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
	if err := pool.QueryRow(bg, `select to_regclass('public.user_dezon_suppliers') is not null`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0104_user_dezon_suppliers (TEST_DATABASE_URL)")
	}
	s := New(Deps{DB: db})
	main, err := s.shares.MainCompanyID(bg)
	if err != nil {
		t.Fatal(err)
	}
	if main == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	clean := func() {
		_, _ = pool.Exec(bg, `delete from products where product_code like 'ZZ\_OWN%'`)
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_own%'`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_OWN%'`)
	}
	clean()
	t.Cleanup(clean)
	var ctA, ctB, a1, a2, b1 string
	for _, x := range []struct {
		ten string
		id  *string
	}{{"ZZ_OWN A", &ctA}, {"ZZ_OWN B", &ctB}} {
		if err := pool.QueryRow(bg, `insert into companies (name, company_type) values ($1, 'ncc') returning id::text`, x.ten).Scan(x.id); err != nil {
			t.Fatal(err)
		}
	}
	for _, x := range []struct {
		u, role, ct string
		id          *string
	}{{"zz_own_a1", "admin", ctA, &a1}, {"zz_own_a2", "staff", ctA, &a2}, {"zz_own_b1", "staff", ctB, &b1}} {
		if err := pool.QueryRow(bg, `insert into users (username, password_hash, role, company_id) values ($1, 'x', $2, $3) returning id::text`,
			x.u, x.role, x.ct).Scan(x.id); err != nil {
			t.Fatal(err)
		}
	}
	for i, x := range [][3]string{{main, "ZZ_Lyk", "ZZ_NCC"}, {main, "ZZ_Mân", "ZZ_NCC"}, {main, "ZZ_Lyk", "zz_ncc "}, {main, "ZZ_Lyk", "ZZ_NCC 2"},
		{ctA, "ZZ_Riêng", "ZZ_NCC A"}} {
		if _, err := pool.Exec(bg, `insert into products (product_code, product_name, brand, supplier_name, company_id) values ($1, 'ZZ thử', $2, $3, $4)`,
			fmt.Sprintf("ZZ_OWN%d", i), x[1], x[2], x[0]); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.MainSuppliers(bg)
	if err != nil {
		t.Fatal(err)
	}
	var zz []contracts.MainSupplier
	for _, m := range all {
		if m.Ten == "" || strings.HasPrefix(nccNorm(m.Ten), "zz_") {
			zz = append(zz, m)
		}
	}
	if !reflect.DeepEqual(zz, []contracts.MainSupplier{{Ten: "ZZ_NCC", SoSp: 3, ThuongHieu: []string{"ZZ_Lyk", "ZZ_Mân"},
		SoSpHieu: map[string]int{"ZZ_Lyk": 2, "ZZ_Mân": 1}}, {Ten: "ZZ_NCC 2", SoSp: 1, ThuongHieu: []string{"ZZ_Lyk"}, SoSpHieu: map[string]int{"ZZ_Lyk": 1}}}) {
		t.Fatalf("MainSuppliers (không tính tên trống / kho công ty khác): %+v", zz)
	}
	s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": omap.Of("projects", "all", "brandDefault", "view")}})
	want := func(buoc string, m map[string]map[string][]string) {
		t.Helper()
		if got, err := s.OwnSuppliers(bg, []string{ctA, ctB}); err != nil || !reflect.DeepEqual(got, m) {
			t.Fatalf("%s: OwnSuppliers = %v %v, muốn %v", buoc, got, err, m)
		}
	}

	huy := errors.New("huỷ")
	if err := db.Tx(bg, func(ctx context.Context) error {
		if _, err := s.SetOwnSuppliers(ctx, superA, ctA, a1, []string{"zz_ncc"}, true); err != nil {
			return err
		}
		return huy
	}); err != huy {
		t.Fatal(err)
	}
	want("transaction huỷ", map[string]map[string][]string{})
	if row, err := s.shares.ShareRow(bg, ctA); err != nil || row != nil {
		t.Fatalf("transaction huỷ mà còn dòng chia sẻ: %v %v", row, err)
	}
	if _, err := s.SetOwnSuppliers(bg, superA, ctA, a1, []string{"ZZ_NCC A"}, true); status(err) != 400 || err.Error() != msgOwnUnknown+"ZZ_NCC A" {
		t.Fatalf("nhà cung cấp của kho khác: %v", err)
	}
	for _, uid := range []string{b1, "khong-phai-uuid", ctA} {
		if _, err := s.SetOwnSuppliers(bg, superA, ctA, uid, []string{"zz_ncc"}, true); status(err) != 404 {
			t.Fatalf("tài khoản %s không thuộc công ty A: %v", uid, err)
		}
	}
	if err := db.Tx(bg, func(ctx context.Context) error {
		_, err := s.SetOwnSuppliers(ctx, superA, ctA, a1, []string{"zz_ncc"}, true)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	// a1 chỉ thấy hàng của mình (cùng thương hiệu của nhà cung cấp khác vẫn ẩn), a2 không thấy gì, B vẫn đúng trần
	a, err := s.ShareOf(ownCtx(ctA, a1, "admin"))
	if err != nil || a.Projects != "none" {
		t.Fatalf("a1: %+v %v", a, err)
	}
	wantSp(t, a, [][4]string{{"ncc", "ZZ_Lyk", "ZZ_NCC", "price"}, {"sanpham", "ZZ_Mân", "ZZ_NCC", "price"}, {"boc", "ZZ_Lyk", "ZZ_NCC 2", "hidden"},
		{"sanpham", "", "", "hidden"}})
	if !reflect.DeepEqual(a.OwnBrands, []string{"ZZ_Lyk", "ZZ_Mân"}) {
		t.Fatalf("OwnBrands của a1: %v", a.OwnBrands)
	}
	if a, err = s.ShareOf(nvCtx(ctA, a2)); err != nil || a.OwnNcc != nil || a.ProductLevelOf("ZZ_Lyk", "ZZ_NCC") != "hidden" {
		t.Fatalf("a2: %+v %v", a, err)
	}
	b, err := s.ShareOf(nvCtx(ctB, b1))
	if err != nil || b.Projects != "all" || b.ProductLevelOf("ZZ_Lyk", "ZZ_NCC") != "view" || b.OwnNcc != nil {
		t.Fatalf("B: %+v %v", b, err)
	}
	// ghi đè dòng đang có; B không onlyOwn: không tạo dòng chia sẻ, hàng khác và dự án vẫn đúng trần
	for _, x := range []struct{ ct, uid, ncc string }{{ctA, a2, "ZZ_NCC"}, {ctA, a2, "ZZ_NCC 2"}, {ctB, b1, "ZZ_NCC 2"}} {
		if _, err := s.SetOwnSuppliers(bg, superA, x.ct, x.uid, []string{x.ncc}, false); err != nil {
			t.Fatal(err)
		}
	}
	want("ba tài khoản", map[string]map[string][]string{ctA: {a1: {"ZZ_NCC"}, a2: {"ZZ_NCC 2"}}, ctB: {b1: {"ZZ_NCC 2"}}})
	b, err = s.ShareOf(nvCtx(ctB, b1))
	if err != nil || b.Projects != "all" || b.ProductLevelOf("ZZ_Lyk", "ZZ_NCC 2") != "price" || b.ProductLevelOf("ZZ_Lyk", "ZZ_NCC") != "view" {
		t.Fatalf("B sau chỉ định: %+v %v", b, err)
	}
	if row, err := s.shares.ShareRow(bg, ctB); err != nil || row != nil {
		t.Fatalf("B có dòng chia sẻ: %v %v", row, err)
	}
	if got := ownNcc(t, s, tenant.With(bg, tenant.Ctx{CongTyID: ctA})); got != "ZZ_NCC,ZZ_NCC 2" {
		t.Fatalf("hợp của A: %q", got)
	}
	if g, err := s.DezonShare(bg, ctA); err != nil || js(t, g.Val("ownSuppliers")) != `["ZZ_NCC","ZZ_NCC 2"]` {
		t.Fatalf("GET A: %v %v", g, err)
	}
	// a2 chuyển sang B: dòng cũ không tính ở đâu; lưu lại thì dòng theo công ty mới
	if _, err := pool.Exec(bg, `update users set company_id = $1 where id = $2`, ctB, a2); err != nil {
		t.Fatal(err)
	}
	want("a2 chuyển công ty", map[string]map[string][]string{ctA: {a1: {"ZZ_NCC"}}, ctB: {b1: {"ZZ_NCC 2"}}})
	if got := ownNcc(t, s, nvCtx(ctB, a2)); got != "" {
		t.Fatalf("a2 ở công ty mới: %q", got)
	}
	if _, err := s.SetOwnSuppliers(bg, superA, ctB, a2, []string{"ZZ_NCC"}, false); err != nil {
		t.Fatal(err)
	}
	// xoá chỉ định của a1, xoá tài khoản b1 (CASCADE)
	if _, err := s.SetOwnSuppliers(bg, superA, ctA, a1, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bg, `delete from users where id = $1`, b1); err != nil {
		t.Fatal(err)
	}
	want("sau khi xoá", map[string]map[string][]string{ctB: {a2: {"ZZ_NCC"}}})
}
