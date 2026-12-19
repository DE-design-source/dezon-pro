package materials

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeShare: bộ đọc chia sẻ Dezon giả.
type fakeShare struct {
	sh  *contracts.DezonShare
	err error
	n   int
}

func (f *fakeShare) ShareOf(context.Context) (*contracts.DezonShare, error) {
	f.n++
	return f.sh, f.err
}

// shTH: TH X ẩn, TH Y thấy không giá, còn lại có giá.
var shTH = &contracts.DezonShare{MainID: "dz", Projects: "none", BrandDefault: "price",
	BrandLevels: map[string]string{"TH X": "hidden", " th  y ": "view"}}

func spDz(id float64, ma, th, ct string) *omap.Map {
	return omap.Of("id", id, "ma_sp", ma, "ten_sp", "SP "+ma, "cong_ty_id", ct, "nganh", "den", "thuong_hieu", th,
		"gia_ban_le", 100000.0, "ck_dai_ly_pct", 10.0, "gia_dai_ly", 90000.0, "gia_ban_bo_nguon", 5000.0, "nguoi_tao", "dzb")
}

// shareRepo: công ty c1 dùng kho chung của dz; own = sản phẩm của c1, dz = kho chung.
func shareRepo(own, dz []*omap.Map, dung bool) *pcRepo {
	return &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
		switch {
		case table == "cong_ty" && filter == "id=eq.c1":
			return []*omap.Map{omap.Of("id", "c1", "dung_sp_dezon", dung)}
		case table == "cong_ty" && filter == "la_cong_ty_chinh=is.true":
			return []*omap.Map{omap.Of("id", "dz")}
		case table == "db_san_pham" && noScope && filter == "cong_ty_id=eq.dz":
			out := make([]*omap.Map, len(dz))
			for i, r := range dz {
				out[i] = r.Clone()
			}
			return out
		case table == "db_san_pham" && noScope && strings.HasPrefix(filter, "id=eq."):
			for _, r := range dz {
				if strings.Contains(filter, "id=eq."+jsval.ToString(r.Val("id"))) {
					return []*omap.Map{r.Clone()}
				}
			}
		case table == "db_san_pham" && !noScope:
			out := make([]*omap.Map, len(own))
			for i, r := range own {
				out[i] = r.Clone()
			}
			return out
		}
		return nil
	}}
}

func shareCtx() context.Context {
	return tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
}

func spTheoMa(list []any) map[string]*omap.Map {
	out := map[string]*omap.Map{}
	for _, p := range list {
		m := jsval.AsMap(p)
		k := jsval.S(m.Val("ma"))
		if m.Val("spChung") == true {
			k += "#dz"
		}
		out[k] = m
	}
	return out
}

// Mức thương hiệu Dezon của công ty: hidden bỏ dòng kho chung, view ẩn mọi giá (số -> 0, "_an"), price giữ nguyên; sản phẩm của
// chính công ty cùng thương hiệu không đổi; cache giữ bản đủ giá.
func TestShareBrandLevels(t *testing.T) {
	own := []*omap.Map{spDz(1, "OWN-X", "TH X", "c1")}
	dz := []*omap.Map{spDz(11, "DZ-X", "TH X", "dz"), spDz(12, "DZ-Y", "TH Y", "dz"), spDz(13, "DZ-Z", "TH Z", "dz")}
	s, _ := newSvc(shareRepo(own, dz, true), nil)
	fs := &fakeShare{sh: shTH}
	s.share = fs
	ctx := shareCtx()
	list, err := s.GetProducts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	by := spTheoMa(list)
	if len(list) != 3 || by["DZ-X#dz"] != nil || by["OWN-X"] == nil || by["DZ-Z#dz"] == nil || by["DZ-Y#dz"] == nil {
		t.Fatalf("danh mục sau mức thương hiệu: %s", js(list))
	}
	if o := by["OWN-X"]; o.Val("giaBanLe") != 100000.0 || o.Has("_an") {
		t.Errorf("sản phẩm của công ty bị đổi: %s", js(o))
	}
	if z := by["DZ-Z#dz"]; z.Val("giaBanLe") != 100000.0 || z.Val("donGiaVon") != 90000.0 || z.Has("_an") {
		t.Errorf("mức price bị đổi: %s", js(z))
	}
	y := by["DZ-Y#dz"]
	for _, k := range []string{"giaBanLe", "ckDaiLy", "donGiaVon", "donGiaBan"} {
		if y.Val(k) != 0.0 {
			t.Errorf("mức view còn %s: %s", k, js(y))
		}
	}
	if an := js(y.Val("_an")); !strings.Contains(an, "giaBanLe") || !strings.Contains(an, "donGiaVon") {
		t.Errorf("mức view thiếu _an: %s", an)
	}
	raw := jsval.AsMap(y.Val("raw"))
	for _, c := range []string{"gia_ban_le", "ck_dai_ly_pct", "gia_ban_bo_nguon"} {
		if raw.Has(c) && raw.Val(c) != "" {
			t.Errorf("raw mức view còn %s: %s", c, js(raw))
		}
	}
	if y.Val("ten") != "SP DZ-Y" || y.Val("thuongHieu") != "TH Y" {
		t.Errorf("mức view mất thông tin không phải giá: %s", js(y))
	}
	// cache: bản đủ giá, đủ dòng
	s.mu.Lock()
	c := s.cache[ckey(ctx)]
	s.mu.Unlock()
	if cb := spTheoMa(c); len(c) != 4 || cb["DZ-Y#dz"].Val("giaBanLe") != 100000.0 || cb["DZ-X#dz"] == nil {
		t.Errorf("cache bị ẩn giá / bỏ dòng: %s", js(c))
	}
	// bản cache: cùng kết quả, bản ẩn giá nhớ lại (cùng con trỏ)
	l2, err := s.GetProductsCached(ctx)
	if err != nil || len(l2) != 3 {
		t.Fatalf("%v %s", err, js(l2))
	}
	l3, _ := s.GetProductsCached(ctx)
	if spTheoMa(l2)["DZ-Y#dz"] != spTheoMa(l3)["DZ-Y#dz"] || spTheoMa(l2)["DZ-Y#dz"].Val("giaBanLe") != 0.0 {
		t.Error("bản ẩn giá không được nhớ")
	}
	// đường xuất / tab Danh sách sản phẩm (GetProductsFor) cũng theo mức
	if l, err := s.GetProductsFor(ctx, itemActor); err != nil || len(l) != 3 || spTheoMa(l)["DZ-Y#dz"].Val("giaBanLe") != 0.0 {
		t.Errorf("GetProductsFor: %v %s", err, js(l))
	}
}

// Không có chia sẻ / mọi thương hiệu price: trả CHÍNH slice của cache; bộ đọc lỗi -> báo lỗi, không hiện danh mục.
func TestShareBrandNilVaLoi(t *testing.T) {
	dz := []*omap.Map{spDz(12, "DZ-Y", "TH Y", "dz")}
	for _, sh := range []*contracts.DezonShare{nil, {MainID: "dz", BrandDefault: "price", BrandLevels: map[string]string{"TH Y": "price"}}} {
		s, _ := newSvc(shareRepo(nil, dz, true), nil)
		s.share = &fakeShare{sh: sh}
		ctx := shareCtx()
		l, err := s.GetProductsCached(ctx)
		s.mu.Lock()
		c := s.cache[ckey(ctx)]
		s.mu.Unlock()
		if err != nil || len(l) != 1 || len(c) != 1 || &l[0] != &c[0] {
			t.Errorf("không giới hạn phải trả chính cache: %v %s", err, js(l))
		}
	}
	loi := errors.New("đọc chia sẻ lỗi")
	s, _ := newSvc(shareRepo(nil, dz, true), nil)
	s.share = &fakeShare{err: loi}
	ctx := shareCtx()
	if _, err := s.GetProducts(ctx); !errors.Is(err, loi) {
		t.Errorf("GetProducts: %v", err)
	}
	if _, err := s.GetProductsCached(ctx); !errors.Is(err, loi) {
		t.Errorf("GetProductsCached: %v", err)
	}
	if _, err := s.GetCombo(ctx, "1"); !errors.Is(err, loi) {
		t.Errorf("GetCombo: %v", err)
	}
	if _, err := s.CopySharedProduct(ctx, itemActor, "12"); !errors.Is(err, loi) {
		t.Errorf("CopySharedProduct: %v", err)
	}
}

// Mức mặc định hidden: mọi thương hiệu kho chung không ghi riêng đều bị bỏ; công ty không dùng kho chung không có dòng kho chung.
func TestShareBrandMacDinh(t *testing.T) {
	dz := []*omap.Map{spDz(12, "DZ-Y", "TH Y", "dz"), spDz(13, "DZ-Z", "TH Z", "dz")}
	s, _ := newSvc(shareRepo([]*omap.Map{spDz(1, "OWN", "TH Z", "c1")}, dz, true), nil)
	s.share = &fakeShare{sh: &contracts.DezonShare{MainID: "dz", BrandDefault: "hidden", BrandLevels: map[string]string{"th y": "price"}}}
	l, err := s.GetProducts(shareCtx())
	by := spTheoMa(l)
	if err != nil || len(l) != 2 || by["DZ-Y#dz"] == nil || by["OWN"] == nil {
		t.Errorf("%v %s", err, js(l))
	}
	s, _ = newSvc(shareRepo(nil, dz, false), nil)
	s.share = &fakeShare{sh: shTH}
	if l, err := s.GetProducts(shareCtx()); err != nil || len(l) != 0 {
		t.Errorf("không dùng kho chung: %v %s", err, js(l))
	}
}

// Combo: sản phẩm đi kèm thuộc kho chung theo mức (hidden bỏ, view ẩn giá); sản phẩm của công ty không đổi.
func TestShareBrandCombo(t *testing.T) {
	cur := spDz(1, "OWN", "TH X", "c1")
	kem := []*omap.Map{spDz(11, "DZ-X", "TH X", "dz"), spDz(12, "DZ-Y", "TH Y", "dz"), spDz(2, "OWN-2", "TH X", "c1")}
	r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
		switch {
		case table == "db_san_pham" && !noScope:
			return []*omap.Map{cur.Clone()}
		case table == "sp_combo" && strings.HasPrefix(filter, "sp_id=eq."):
			return []*omap.Map{omap.Of("id", 1.0, "sp_id", 1.0, "sp_kem_id", 11.0, "so_luong", 1.0),
				omap.Of("id", 2.0, "sp_id", 1.0, "sp_kem_id", 12.0, "so_luong", 2.0), omap.Of("id", 3.0, "sp_id", 1.0, "sp_kem_id", 2.0, "so_luong", 1.0)}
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
	s.share = &fakeShare{sh: shTH}
	l, err := s.GetCombo(shareCtx(), "1")
	by := spTheoMa(l)
	if err != nil || len(l) != 2 || by["DZ-X"] != nil || by["DZ-Y"].Val("giaBanLe") != 0.0 || by["OWN-2"].Val("giaBanLe") != 100000.0 ||
		by["DZ-Y"].Val("comboSL") != 2.0 {
		t.Errorf("%v %s", err, js(l))
	}
}

// Sao chép sản phẩm kho chung: hidden -> như không có trong kho, không ghi; view -> bản sao không mang giá; price -> đủ giá.
func TestShareBrandSaoChep(t *testing.T) {
	dz := []*omap.Map{spDz(11, "DZ-X", "TH X", "dz"), spDz(12, "DZ-Y", "TH Y", "dz"), spDz(13, "DZ-Z", "TH Z", "dz")}
	chay := func(key string) (string, error) {
		r := shareRepo(nil, dz, true) // công ty chưa có sản phẩm nào: không trùng
		s, _ := newSvc(r, nil)
		s.share = &fakeShare{sh: shTH}
		_, err := s.CopySharedProduct(shareCtx(), itemActor, key)
		return strings.Join(r.ghi(), "\n"), err
	}
	if ghi, err := chay("11"); err == nil || err.Error() != loiKhongCoTrongKho || ghi != "" {
		t.Errorf("hidden: %v %s", err, ghi)
	}
	ghi, err := chay("12")
	if err != nil || strings.Contains(ghi, "gia_ban_le") || strings.Contains(ghi, "ck_dai_ly_pct") || strings.Contains(ghi, "gia_ban_bo_nguon") ||
		!strings.Contains(ghi, `"ma_sp":"DZ-Y"`) {
		t.Errorf("view: %v %s", err, ghi)
	}
	if ghi, err := chay("13"); err != nil || !strings.Contains(ghi, `"gia_ban_le":100000`) {
		t.Errorf("price: %v %s", err, ghi)
	}
}

// Cắt thêm theo người tạo trên dòng đã ẩn giá theo mức Dezon: giữ khoá "_an" đã có, không lặp.
func TestShareAnCuGop(t *testing.T) {
	p := prodToObj(spDz(12, "DZ-Y", "TH Y", "dz"))
	y := catSP(p, giaChiaSe)
	z := catSP(y, map[string]bool{"ma_sp": true, "gia_ban_le": true})
	an := js(z.Val("_an"))
	if !strings.Contains(an, "donGiaVon") || !strings.Contains(an, `"ma"`) || strings.Count(an, "giaBanLe") != 1 {
		t.Errorf("_an sau khi cắt hai lần: %s", an)
	}
	if rawAn := js(jsval.AsMap(z.Val("raw")).Val("_an")); !strings.Contains(rawAn, "ck_dai_ly_pct") || !strings.Contains(rawAn, "ma_sp") {
		t.Errorf("raw._an: %s", rawAn)
	}
	if p.Has("_an") || jsval.AsMap(p.Val("raw")).Has("_an") {
		t.Error("catSP sửa bản gốc")
	}
}
