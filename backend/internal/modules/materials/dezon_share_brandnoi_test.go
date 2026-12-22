package materials

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// Mức thương hiệu theo nơi (BrandNoi, migration 0099): máy chủ áp mức cao nhất của Danh sách sản phẩm, Bóc tách, Nhà cung cấp
// (ProductLevel); một nơi Ẩn, nơi kia Có giá -> vẫn gửi đủ giá (giao diện cắt theo nơi); mọi nơi Ẩn -> bỏ dòng; riêng nơi "ncc"
// Ẩn không bớt dòng của danh mục.
func TestShareBrandNoi(t *testing.T) {
	own := []*omap.Map{spDz(1, "OWN-X", "TH X", "c1")}
	dz := []*omap.Map{spDz(11, "DZ-X", "TH X", "dz"), spDz(12, "DZ-Y", "TH Y", "dz"), spDz(13, "DZ-Z", "TH Z", "dz")}
	sh := &contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandNoi: map[string]contracts.PlaceLevels{
		"sanpham": {Default: "hidden"},
		"boc":     {Default: "price", Levels: map[string]string{"th x": "hidden", " TH  Y ": "view"}},
		"ncc":     {Default: "hidden"},
	}}
	s, _ := newSvc(shareRepo(own, dz, true), nil)
	s.share = &fakeShare{sh: sh}
	l, err := s.GetProducts(shareCtx())
	by := spTheoMa(l)
	if err != nil || len(l) != 3 || by["DZ-X#dz"] != nil || by["OWN-X"] == nil || by["DZ-Y#dz"] == nil || by["DZ-Z#dz"] == nil {
		t.Fatalf("danh mục: %v %s", err, js(l))
	}
	if z := by["DZ-Z#dz"]; z.Val("giaBanLe") != 100000.0 || z.Val("donGiaVon") != 90000.0 || z.Has("_an") {
		t.Errorf("sanpham Ẩn + boc Có giá phải gửi đủ giá: %s", js(z))
	}
	if y := by["DZ-Y#dz"]; y.Val("giaBanLe") != 0.0 || !y.Has("_an") {
		t.Errorf("sanpham Ẩn + boc Không giá phải ẩn giá: %s", js(y))
	}
	if o := by["OWN-X"]; o.Val("giaBanLe") != 100000.0 || o.Has("_an") {
		t.Errorf("sản phẩm của công ty bị đổi: %s", js(o))
	}

	// cả hai nơi Ẩn: sao chép riêng như không có trong kho
	r := shareRepo(nil, dz, true)
	s, _ = newSvc(r, nil)
	s.share = &fakeShare{sh: sh}
	if _, err := s.CopySharedProduct(shareCtx(), itemActor, "11"); err == nil || err.Error() != loiKhongCoTrongKho || len(r.ghi()) != 0 {
		t.Errorf("sao chép thương hiệu Ẩn cả hai nơi: %v %s", err, strings.Join(r.ghi(), "\n"))
	}

	// mức chung Ẩn nhưng nơi boc đặt Có giá: theo nơi
	sh2 := &contracts.DezonShare{MainID: "dz", BrandDefault: "hidden", SpNoi: map[string]bool{"sanpham": false, "boc": true},
		BrandNoi: map[string]contracts.PlaceLevels{"boc": {Default: "price"}}}
	s, _ = newSvc(shareRepo(own, dz, true), nil)
	s.share = &fakeShare{sh: sh2}
	if l, err := s.GetProducts(shareCtx()); err != nil || len(l) != 4 || spTheoMa(l)["DZ-X#dz"].Val("giaBanLe") != 100000.0 {
		t.Errorf("boc Có giá thắng mức chung: %v %s", err, js(l))
	}

	// chỉ nơi ncc Ẩn: danh mục không đổi, trả chính list
	sh3 := &contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandNoi: map[string]contracts.PlaceLevels{"ncc": {Default: "hidden"}}}
	if coGioiHanTH(sh3) {
		t.Errorf("chỉ ncc Ẩn không được coi là giới hạn danh mục")
	}
	s, _ = newSvc(shareRepo(own, dz, true), nil)
	s.share = &fakeShare{sh: sh3}
	if l, err := s.GetProducts(shareCtx()); err != nil || len(l) != 4 || spTheoMa(l)["DZ-X#dz"].Val("giaBanLe") != 100000.0 {
		t.Errorf("chỉ ncc Ẩn: %v %s", err, js(l))
	}
}

// coGioiHanTH tính cả mức theo nơi sanpham / boc.
func TestShareCoGioiHanBrandNoi(t *testing.T) {
	cases := []struct {
		noi  map[string]contracts.PlaceLevels
		want bool
	}{
		{nil, false},
		{map[string]contracts.PlaceLevels{"boc": {Default: "view"}}, true},
		{map[string]contracts.PlaceLevels{"sanpham": {Default: "price", Levels: map[string]string{"a": "hidden"}}}, true},
		{map[string]contracts.PlaceLevels{"sanpham": {Default: "price"}, "boc": {Levels: map[string]string{"a": "price"}}}, false},
		{map[string]contracts.PlaceLevels{"ncc": {Default: "hidden", Levels: map[string]string{"a": "hidden"}}}, false},
	}
	for i, c := range cases {
		if got := coGioiHanTH(&contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandNoi: c.noi}); got != c.want {
			t.Errorf("ca %d: %v, cần %v", i, got, c.want)
		}
	}
}
