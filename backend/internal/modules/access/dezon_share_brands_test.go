package access

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// N65: tài khoản có giới hạn thương hiệu chỉ có giá ở sản phẩm của nhà cung cấp mang thương hiệu trong danh sách; khoá đọc từ cột
// thuong_hieu_ncc được viết lại theo tên nhà cung cấp, khoá lạ / danh sách rỗng bị bỏ. OwnBrands chỉ gồm thương hiệu được chỉ định.
func TestShareOfGioiHanThuongHieu(t *testing.T) {
	f, s := ownSvc(omap.Of("brandDefault", "hidden"))
	f.chiDinhHieu("c1", "nv1", omap.Of("đại lý  a", []any{"jotun"}, "Đại lý C", []any{"Dulux"}, "Đại lý B", []any{}), "Đại lý A", "Đại lý B")
	sh, err := s.ShareOf(nvCtx("c1", "nv1"))
	if err != nil || !reflect.DeepEqual(sh.OwnNcc, []string{"Đại lý A", "Đại lý B"}) ||
		!reflect.DeepEqual(sh.OwnNccBrands, map[string][]string{"Đại lý A": {"jotun"}}) {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if !reflect.DeepEqual(sh.OwnBrands, []string{"Dulux", "Jotun", "Toto"}) { // Dulux của Đại lý B (không giới hạn)
		t.Errorf("OwnBrands: %v", sh.OwnBrands)
	}
	wantSp(t, sh, [][4]string{
		{"sanpham", "Jotun", "Đại lý A", "price"}, {"boc", " JOTUN", "đại lý a", "price"}, {"ncc", "Dulux", "Đại lý A", "hidden"},
		{"sanpham", "", "Đại lý A", "hidden"}, {"sanpham", "Dulux", "Đại lý B", "price"}, {"boc", "", "Đại lý B", "price"},
	})
	if !sh.OwnProduct("Đại lý A") || !sh.OwnBrand("Jotun") {
		t.Error("nhà cung cấp có giới hạn vẫn thuộc phần chỉ định")
	}
	// tên nhà cung cấp có giới hạn không mở thương hiệu trùng tên nằm ngoài giới hạn; không giới hạn thì vẫn mở như trước
	if sh.OwnBrand("Đại lý A") || !sh.OwnBrand("Đại lý B") {
		t.Error("OwnBrand theo tên nhà cung cấp phải theo giới hạn thương hiệu")
	}
	mine, err := s.MyDezonShare(nvCtx("c1", "nv1"))
	if ks := mine.Keys(); err != nil || ks[len(ks)-1] != "ownNccBrands" || js(t, mine.Val("ownNccBrands")) != `{"Đại lý A":["jotun"]}` {
		t.Fatalf("dezon-share/mine: %s %v", js(t, mine), err)
	}
	f.chiDinhHieu("c1", "nv2", omap.Of("Đại lý A", []any{"Jotun"}, "Đại lý B", []any{"Toto"}), "Đại lý A", "Đại lý B")
	if sh, _ := s.ShareOf(nvCtx("c1", "nv2")); !reflect.DeepEqual(sh.OwnBrands, []string{"Jotun", "Toto"}) {
		t.Errorf("OwnBrands của nv2 (cả hai có giới hạn): %v", sh.OwnBrands)
	}
}

// Hợp của công ty (super xem như, Mod, job): nhà cung cấp có ở một tài khoản không giới hạn = không giới hạn; còn lại hợp các thương hiệu.
func TestShareOfGioiHanThuongHieuHop(t *testing.T) {
	f, s := ownSvc(omap.Of("brandDefault", "hidden"))
	f.chiDinhHieu("c1", "nv1", omap.Of("Đại lý A", []any{"Jotun"}, "Đại lý B", []any{"Toto"}), "Đại lý A", "Đại lý B")
	f.chiDinhHieu("c1", "ad1", omap.Of("Đại lý A", []any{"Dulux"}), "Đại lý A")
	f.chiDinhHieu("c2", "nvb", omap.Of("Đại lý B", []any{"Dulux"}), "Đại lý B")
	hop := func() map[string][]string {
		t.Helper()
		sh, err := s.ShareOf(reqcache.With(tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})))
		if err != nil {
			t.Fatal(err)
		}
		return sh.OwnNccBrands
	}
	if got := hop(); !reflect.DeepEqual(got, map[string][]string{"Đại lý A": {"Dulux", "Jotun"}, "Đại lý B": {"Toto"}}) {
		t.Errorf("hợp hai giới hạn: %v", got)
	}
	f.chiDinh("c1", "nv2", "Đại lý A")
	if got := hop(); !reflect.DeepEqual(got, map[string][]string{"Đại lý B": {"Toto"}}) {
		t.Errorf("nv2 không giới hạn Đại lý A: %v", got)
	}
	f.chiDinh("c1", "nv2", "Đại lý A", "Đại lý B")
	if got := hop(); got != nil {
		t.Errorf("không còn giới hạn: %v", got)
	}
	m, err := s.OwnSupplierBrands(context.Background(), []string{"c1", "c2"})
	want := map[string]map[string]map[string][]string{"c1": {"nv1": {"Đại lý A": {"Jotun"}, "Đại lý B": {"Toto"}}, "ad1": {"Đại lý A": {"Dulux"}}},
		"c2": {"nvb": {"Đại lý B": {"Dulux"}}}}
	if err != nil || !reflect.DeepEqual(m, want) {
		t.Errorf("OwnSupplierBrands: %v %v", m, err)
	}
}

// Lưu giới hạn: viết như trong kho, bỏ lặp, xếp; chọn đủ mọi thương hiệu = bỏ khoá; SetOwnSuppliers xoá giới hạn đang lưu.
func TestSetOwnSupplierBrands(t *testing.T) {
	bg := context.Background()
	f, s := ownSvc(omap.Of("brandDefault", "hidden"))
	own, lim, err := s.SetOwnSupplierBrands(bg, superA, "c1", "nv1", []string{"Đại lý B", "đại lý a"},
		map[string][]string{" ĐẠI LÝ A": {"JOTUN", " jotun "}, "Đại lý B": {"toto", "DULUX"}}, false)
	if err != nil || !reflect.DeepEqual(own, []string{"Đại lý A", "Đại lý B"}) || !reflect.DeepEqual(lim, map[string][]string{"Đại lý A": {"Jotun"}}) {
		t.Fatalf("SetOwnSupplierBrands: %v %v %v", own, lim, err)
	}
	if got := js(t, f.assign["nv1"].Val("thuong_hieu_ncc")); got != `{"Đại lý A":["Jotun"]}` {
		t.Fatalf("cột lưu: %s", got)
	}
	sh, _ := s.ShareOf(nvCtx("c1", "nv1"))
	wantSp(t, sh, [][4]string{{"sanpham", "Jotun", "Đại lý A", "price"}, {"sanpham", "Dulux", "Đại lý A", "hidden"}, {"boc", "Toto", "Đại lý B", "price"}})
	if m, err := s.OwnSupplierBrands(bg, []string{"c1"}); err != nil || !reflect.DeepEqual(m, map[string]map[string]map[string][]string{"c1": {"nv1": {"Đại lý A": {"Jotun"}}}}) {
		t.Fatalf("OwnSupplierBrands: %v %v", m, err)
	}
	own, lim, err = s.SetOwnSupplierBrands(bg, superA, "c1", "nv1", []string{"Đại lý A"}, map[string][]string{"Đại lý A": {"dulux", "Jotun"}}, false)
	if err != nil || len(own) != 1 || lim == nil || len(lim) != 0 || js(t, f.assign["nv1"].Val("thuong_hieu_ncc")) != `{}` {
		t.Fatalf("đủ mọi thương hiệu: %v %v %v %s", own, lim, err, js(t, f.assign["nv1"]))
	}
	if _, _, err = s.SetOwnSupplierBrands(bg, superA, "c1", "nv1", []string{"Đại lý A"}, map[string][]string{"Đại lý A": {"Jotun"}}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetOwnSuppliers(bg, superA, "c1", "nv1", []string{"Đại lý A"}, false); err != nil ||
		js(t, f.assign["nv1"].Val("thuong_hieu_ncc")) != `{}` {
		t.Fatalf("SetOwnSuppliers phải xoá giới hạn: %v %s", err, js(t, f.assign["nv1"]))
	}
	if sh, _ := s.ShareOf(nvCtx("c1", "nv1")); sh.OwnNccBrands != nil || sh.ProductLevelOf("Dulux", "Đại lý A") != "price" {
		t.Fatalf("sau khi xoá giới hạn: %+v", sh)
	}
}

// Mod của Dezon Pro được giao công ty nhà cung cấp: chỉ định được như super (nút Chỉ định ở trang Nhà cung cấp).
func TestSetOwnSupplierBrandsMod(t *testing.T) {
	f, s := ownSvc(nil)
	mod := &actor.Actor{UID: "m1", U: "mod.dz", R: "staff", Mod: true, Cts: []string{"c2", "c1"}}
	if own, _, err := s.SetOwnSupplierBrands(context.Background(), mod, "c1", "nv1", []string{"Đại lý A"}, nil, false); err != nil || len(own) != 1 || f.assign["nv1"] == nil {
		t.Fatalf("Mod được giao c1: %v %v", own, err)
	}
}

func TestSetOwnSupplierBrandsKiem(t *testing.T) {
	bg := context.Background()
	f, s := ownSvc(nil)
	ab := []string{"Đại lý A", "Đại lý B"}
	for _, c := range []struct {
		names  []string
		brands map[string][]string
		msg    string
	}{
		{ab, map[string][]string{"Đại lý A": {}}, msgBrandEmpty + "Đại lý A"},
		{ab, map[string][]string{"đại lý a": nil}, msgBrandEmpty + "Đại lý A"},
		{ab, map[string][]string{"Đại lý A": {"Jotun", "Toto", "Lạ"}}, msgBrandUnknown + "Đại lý A" + msgBrandUnknown2 + "Toto, Lạ"},
		{ab, map[string][]string{"Đại lý A": {"Jotun", " "}}, msgBrandBlank + "Đại lý A)"},
		{ab, map[string][]string{"Đại lý C": {"Dulux"}}, msgBrandNotOwn + "Đại lý C"},
		{[]string{"Đại lý C"}, map[string][]string{"Đại lý C": {"Dulux"}}, msgBrandUnknown + "Đại lý C" + msgBrandUnknown2 + "Dulux"},
		{nil, map[string][]string{"Đại lý A": {"Jotun"}}, msgBrandNotOwn + "Đại lý A"},
	} {
		if _, _, err := s.SetOwnSupplierBrands(bg, superA, "c1", "nv1", c.names, c.brands, true); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%v %v: %v, muốn 400 %s", c.names, c.brands, err, c.msg)
		}
	}
	modKhac := &actor.Actor{UID: "m1", U: "mod.dz", R: "staff", Mod: true, Cts: []string{"c2"}} // Mod không được giao c1
	for _, x := range []*actor.Actor{nil, staffA, adminA, modKhac} {
		if _, _, err := s.SetOwnSupplierBrands(bg, x, "c1", "nv1", ab, nil, true); status(err) != 403 {
			t.Errorf("không phải super / Mod của c1: %v", err)
		}
	}
	if len(f.rows)+len(f.assign) != 0 {
		t.Errorf("lỗi mà vẫn lưu: %v %v", f.rows, f.assign)
	}
}

// Database chưa migrate 0105: nhận ra lỗi thiếu cột supplier_brands / thuong_hieu_ncc, lỗi khác thì không.
func TestThieuCotThuongHieuNcc(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{&database.Error{Code: "42703", Msg: "column chi_dinh_ncc.thuong_hieu_ncc does not exist"}, true},
		{&database.Error{Code: "PGRST204", Msg: "Could not find the 'thuong_hieu_ncc' column of 'chi_dinh_ncc' in the schema cache"}, true},
		{errors.New(`column "supplier_brands" of relation "user_dezon_suppliers" does not exist`), true},
		{&database.Error{Code: "42703", Msg: "column chi_dinh_ncc.khac does not exist"}, false},
		{errors.New("db hỏng"), false},
		{nil, false},
	} {
		if got := thieuCotThuongHieuNcc(c.err); got != c.want {
			t.Errorf("%v: %v, muốn %v", c.err, got, c.want)
		}
	}
}
