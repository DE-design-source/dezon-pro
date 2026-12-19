package materials

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// Tắt sản phẩm Dezon ở cả hai nơi (SpOff): mọi dòng kho chung coi như hidden ở danh mục, bản cache, combo, sao chép riêng;
// sản phẩm của chính công ty giữ nguyên. Tắt một nơi: máy chủ vẫn gửi đủ (giao diện lọc).
func TestShareSpNoi(t *testing.T) {
	own := []*omap.Map{spDz(1, "OWN-Z", "TH Z", "c1")}
	dz := []*omap.Map{spDz(12, "DZ-Y", "TH Y", "dz"), spDz(13, "DZ-Z", "TH Z", "dz")}
	off := &contracts.DezonShare{MainID: "dz", BrandDefault: "price", SpNoi: map[string]bool{"sanpham": false, "boc": false}}

	s, _ := newSvc(shareRepo(own, dz, true), nil)
	s.share = &fakeShare{sh: off}
	ctx := shareCtx()
	l, err := s.GetProducts(ctx)
	if by := spTheoMa(l); err != nil || len(l) != 1 || by["OWN-Z"] == nil || by["OWN-Z"].Val("giaBanLe") != 100000.0 {
		t.Fatalf("GetProducts SpOff: %v %s", err, js(l))
	}
	if l, err := s.GetProductsCached(ctx); err != nil || len(l) != 1 {
		t.Errorf("GetProductsCached SpOff: %v %s", err, js(l))
	}
	if l, err := s.GetProductsFor(ctx, itemActor); err != nil || len(l) != 1 {
		t.Errorf("GetProductsFor SpOff: %v %s", err, js(l))
	}
	s.mu.Lock()
	c := s.cache[ckey(ctx)]
	s.mu.Unlock()
	if len(c) != 3 {
		t.Errorf("cache phải giữ đủ dòng: %s", js(c))
	}

	for _, noi := range []map[string]bool{{"sanpham": false}, {"boc": false, "sanpham": true}, nil} {
		s, _ := newSvc(shareRepo(own, dz, true), nil)
		s.share = &fakeShare{sh: &contracts.DezonShare{MainID: "dz", BrandDefault: "price", SpNoi: noi}}
		if l, err := s.GetProducts(shareCtx()); err != nil || len(l) != 3 || spTheoMa(l)["DZ-Y#dz"].Val("giaBanLe") != 100000.0 {
			t.Errorf("tắt một nơi %v: máy chủ vẫn gửi đủ: %v %s", noi, err, js(l))
		}
	}

	r := shareRepo(nil, dz, true)
	s, _ = newSvc(r, nil)
	s.share = &fakeShare{sh: off}
	if _, err := s.CopySharedProduct(shareCtx(), itemActor, "13"); err == nil || err.Error() != loiKhongCoTrongKho || len(r.ghi()) != 0 {
		t.Errorf("sao chép khi SpOff: %v %s", err, strings.Join(r.ghi(), "\n"))
	}
}

// Combo khi SpOff: sản phẩm đi kèm thuộc kho chung bị bỏ, sản phẩm của công ty giữ nguyên.
func TestShareSpNoiCombo(t *testing.T) {
	cur := spDz(1, "OWN", "TH X", "c1")
	kem := []*omap.Map{spDz(13, "DZ-Z", "TH Z", "dz"), spDz(2, "OWN-2", "TH Z", "c1")}
	r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
		switch {
		case table == "db_san_pham" && !noScope:
			return []*omap.Map{cur.Clone()}
		case table == "sp_combo" && strings.HasPrefix(filter, "sp_id=eq."):
			return []*omap.Map{omap.Of("id", 1.0, "sp_id", 1.0, "sp_kem_id", 13.0, "so_luong", 1.0),
				omap.Of("id", 2.0, "sp_id", 1.0, "sp_kem_id", 2.0, "so_luong", 1.0)}
		case table == "db_san_pham" && noScope:
			out := []*omap.Map{}
			for _, x := range kem {
				out = append(out, x.Clone())
			}
			return out
		}
		return nil
	}}
	s, _ := newSvc(r, nil)
	s.share = &fakeShare{sh: &contracts.DezonShare{MainID: "dz", SpNoi: map[string]bool{"sanpham": false, "boc": false}}}
	l, err := s.GetCombo(shareCtx(), "1")
	if by := spTheoMa(l); err != nil || len(l) != 1 || by["OWN-2"] == nil {
		t.Errorf("%v %s", err, js(l))
	}
}
