package settings

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

func ncRow(v any) *omap.Map {
	return omap.Of("khoa", secNewCompany, "gia_tri", v, "cap_nhat", "2026-12-16T00:00:00+00:00", "nguoi_sua", "sa")
}

func TestNewCompanyPkgUnset(t *testing.T) {
	ctx := context.Background()
	for name, f := range map[string]*fakeRepo{
		"không có dòng": {rows: []*omap.Map{omap.Of("khoa", "general", "gia_tri", omap.Of("lang", "vi"))}},
		"giá trị null":  {rows: []*omap.Map{ncRow(nil)}},
		"thiếu bảng":    {err: errors.New(`relation "system_settings" does not exist`)},
	} {
		pkg, err := newSvc(f).NewCompanyPkg(ctx, "ncc")
		if err != nil || !reflect.DeepEqual(pkg, contracts.NewCompanyPkg{}) {
			t.Errorf("%s: gặp %+v %v, cần gói rỗng", name, pkg, err)
		}
	}
	if _, err := newSvc(&fakeRepo{err: errors.New("mất kết nối")}).NewCompanyPkg(ctx, "ncc"); err == nil {
		t.Error("lỗi khác phải trả lên")
	}
}

func TestNewCompanyPkgChung(t *testing.T) {
	quyen := omap.Of("qs", omap.Of("view", true))
	f := &fakeRepo{rows: []*omap.Map{ncRow(omap.Of(
		"tinhNang", []any{"qs", "", 3.0, "chat", nil},
		"gioiHanUser", 7.6,
		"quyen", quyen,
	))}}
	pkg, err := newSvc(f).NewCompanyPkg(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	// trần quyền chung (khoá quyen ở gốc) đã bỏ: không còn áp cho công ty mới
	if !reflect.DeepEqual(pkg.TinhNang, []string{"qs", "chat"}) || pkg.GioiHanUser != 8 || pkg.Quyen != nil {
		t.Errorf("gói chung sai: %+v", pkg)
	}
}

func TestNewCompanyPkgTheoLoai(t *testing.T) {
	quyenChung := omap.Of("qs", omap.Of("view", true))
	quyenNcc := omap.Of("muahang", omap.Of("view", true))
	f := &fakeRepo{rows: []*omap.Map{ncRow(omap.Of(
		"tinhNang", []any{"qs", "chat"},
		"gioiHanUser", 10.0,
		"quyen", quyenChung,
		"theoLoai", omap.Of(
			"ncc", omap.Of("tinhNang", []any{"muahang"}, "gioiHanUser", 3.0, "quyen", quyenNcc),
			"kts", omap.Of("tinhNang", []any{"qs"}, "gioiHanUser", -2.0),
			"ntk", omap.Of("quyen", quyenNcc),
			"qs", "không phải object",
		),
	))}}
	s := newSvc(f)
	ctx := context.Background()

	pkg, err := s.NewCompanyPkg(ctx, "ncc")
	if err != nil || !reflect.DeepEqual(pkg.TinhNang, []string{"muahang"}) || pkg.GioiHanUser != 3 || pkg.Quyen != quyenNcc {
		t.Errorf("ncc: quyền theo loại phải ưu tiên, gặp %+v %v", pkg, err)
	}
	pkg, err = s.NewCompanyPkg(ctx, "kts")
	if err != nil || !reflect.DeepEqual(pkg.TinhNang, []string{"qs"}) || pkg.GioiHanUser != 0 || pkg.Quyen != nil {
		t.Errorf("kts: gói theo loại, không có trần riêng -> không đặt trần, gặp %+v %v", pkg, err)
	}
	pkg, err = s.NewCompanyPkg(ctx, "ntk")
	if err != nil || !reflect.DeepEqual(pkg.TinhNang, []string{"qs", "chat"}) || pkg.GioiHanUser != 10 || pkg.Quyen != quyenNcc {
		t.Errorf("ntk: chỉ có trần quyền riêng -> gói chung + quyền riêng, gặp %+v %v", pkg, err)
	}
	for _, loai := range []string{"qs", "la-lung", ""} {
		pkg, err = s.NewCompanyPkg(ctx, loai)
		if err != nil || !reflect.DeepEqual(pkg.TinhNang, []string{"qs", "chat"}) || pkg.GioiHanUser != 10 || pkg.Quyen != nil {
			t.Errorf("%q: phải về gói chung, không đặt trần, gặp %+v %v", loai, pkg, err)
		}
	}
}

func TestNewCompanyPkgKhongQuyen(t *testing.T) {
	f := &fakeRepo{rows: []*omap.Map{ncRow(omap.Of("tinhNang", "qs", "gioiHanUser", "abc", "quyen", []any{"x"}))}}
	pkg, err := newSvc(f).NewCompanyPkg(context.Background(), "ncc")
	if err != nil || pkg.TinhNang != nil || pkg.GioiHanUser != 0 || pkg.Quyen != nil {
		t.Errorf("giá trị sai kiểu phải bỏ qua, gặp %+v %v", pkg, err)
	}
}
