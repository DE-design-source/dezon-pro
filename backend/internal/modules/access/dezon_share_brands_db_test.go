package access

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0105): giới hạn thương hiệu lưu vào cột jsonb supplier_brands và đọc lại qua pgRepo
// (OwnSupplierBrands, ShareOf), transaction huỷ thì không còn, SetOwnSuppliers ghi {}; ràng buộc chỉ nhận object. Dữ liệu tiền tố ZZ_,
// dọn bằng t.Cleanup.
func TestOwnSupplierBrands_DB(t *testing.T) {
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
		and table_name = 'user_dezon_suppliers' and column_name = 'supplier_brands')`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0105_user_dezon_supplier_brands (TEST_DATABASE_URL)")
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
		_, _ = pool.Exec(bg, `delete from products where product_code like 'ZZ\_HIEU%'`)
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_hieu%'`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_HIEU%'`)
	}
	clean()
	t.Cleanup(clean)
	var ct, uid string
	if err := pool.QueryRow(bg, `insert into companies (name, company_type) values ('ZZ_HIEU A', 'ncc') returning id::text`).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into users (username, password_hash, role, company_id) values ('zz_hieu_a1', 'x', 'staff', $1)
		returning id::text`, ct).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	for i, x := range [][2]string{{"ZZ_Lyk", "ZZ_HIEU NCC"}, {"ZZ_Laman", "ZZ_HIEU NCC"}, {"", "ZZ_HIEU NCC"}, {"ZZ_Lyk", "ZZ_HIEU NCC 2"}} {
		if _, err := pool.Exec(bg, `insert into products (product_code, product_name, brand, supplier_name, company_id) values ($1, 'ZZ thử', $2, $3, $4)`,
			fmt.Sprintf("ZZ_HIEU%d", i), x[0], x[1], main); err != nil {
			t.Fatal(err)
		}
	}
	s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": omap.Of("brandDefault", "hidden")}})
	luu := func() string {
		t.Helper()
		var v string
		if err := pool.QueryRow(bg, `select supplier_brands::text from user_dezon_suppliers where user_id = $1`, uid).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	names := []string{"zz_hieu ncc", "ZZ_HIEU NCC 2"}
	huy := errors.New("huỷ")
	if err := db.Tx(bg, func(ctx context.Context) error {
		if _, _, err := s.SetOwnSupplierBrands(ctx, superA, ct, uid, names, map[string][]string{"ZZ_HIEU NCC": {"zz_lyk"}}, false); err != nil {
			return err
		}
		return huy
	}); err != huy {
		t.Fatal(err)
	}
	if m, err := s.OwnSupplierBrands(bg, []string{ct}); err != nil || len(m) != 0 {
		t.Fatalf("transaction huỷ: %v %v", m, err)
	}
	own, lim, err := s.SetOwnSupplierBrands(bg, superA, ct, uid, names, map[string][]string{"zz_hieu ncc": {"zz_lyk", "ZZ_LYK"}}, false)
	if err != nil || !reflect.DeepEqual(own, []string{"ZZ_HIEU NCC", "ZZ_HIEU NCC 2"}) || !reflect.DeepEqual(lim, map[string][]string{"ZZ_HIEU NCC": {"ZZ_Lyk"}}) {
		t.Fatalf("SetOwnSupplierBrands: %v %v %v", own, lim, err)
	}
	if got := luu(); got != `{"ZZ_HIEU NCC": ["ZZ_Lyk"]}` {
		t.Fatalf("supplier_brands: %s", got)
	}
	if m, err := s.OwnSupplierBrands(bg, []string{ct}); err != nil ||
		!reflect.DeepEqual(m, map[string]map[string]map[string][]string{ct: {uid: {"ZZ_HIEU NCC": {"ZZ_Lyk"}}}}) {
		t.Fatalf("OwnSupplierBrands: %v %v", m, err)
	}
	sh, err := s.ShareOf(nvCtx(ct, uid))
	if err != nil || !reflect.DeepEqual(sh.OwnNccBrands, map[string][]string{"ZZ_HIEU NCC": {"ZZ_Lyk"}}) {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	wantSp(t, sh, [][4]string{{"sanpham", "ZZ_Lyk", "ZZ_HIEU NCC", "price"}, {"sanpham", "ZZ_Laman", "ZZ_HIEU NCC", "hidden"},
		{"boc", "", "ZZ_HIEU NCC", "hidden"}, {"ncc", "", "ZZ_HIEU NCC 2", "price"}})
	if _, err := s.SetOwnSuppliers(bg, superA, ct, uid, names, false); err != nil || luu() != `{}` {
		t.Fatalf("SetOwnSuppliers phải ghi {}: %v %s", err, luu())
	}
	if _, err := pool.Exec(bg, `update user_dezon_suppliers set supplier_brands = '[]'::jsonb where user_id = $1`, uid); err == nil {
		t.Fatal("ck_user_dezon_suppliers_supplier_brands phải chặn mảng")
	}
}
