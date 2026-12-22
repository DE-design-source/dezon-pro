package larkreport

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type chgShare struct{ sh *contracts.DezonShare }

func (f chgShare) ShareOf(context.Context) (*contracts.DezonShare, error) { return f.sh, nil }

// Lịch sử thay đổi của sản phẩm kho chung Dezon theo mức thương hiệu Dezon của công ty đang xem: "Ẩn" -> 404 như không có sản
// phẩm; "Thấy, không giá" -> ẩn chi tiết dòng đổi giá; "Có giá" và sản phẩm của chính công ty (cùng thương hiệu) -> như cũ.
func TestChangesDezonBrandLevel(t *testing.T) {
	ch := []Change{{What: "Giá bán lẻ", Detail: "1 → 2", field: "GIÁ BÁN LẺ"}, {What: "Tên", Detail: "A → B", field: "ten_sp"}}
	f := &chgFake{prod: map[string]map[string]*ProductChanges{"c1": {
		"5": {Title: "SP Dezon", CompanyID: "dz", Brand: "Uten", Changes: ch},
		"6": {Title: "SP của tôi", CompanyID: "c1", Brand: "Uten", Changes: ch},
	}}}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "staff", CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	acc := &chgAccess{can: map[string]bool{"sanpham": true}}
	run := func(lv, id string) (*omap.Map, error) {
		s := chgSvc(f, acc)
		s.share = chgShare{&contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandLevels: map[string]string{"uten": lv}}}
		return s.Changes(ctx, a, "", id, "", "")
	}
	hidden := func(r *omap.Map) []bool {
		out := []bool{}
		for _, x := range r.Val("changes").([]any) {
			out = append(out, x.(*omap.Map).Has("hidden"))
		}
		return out
	}
	if _, err := run("hidden", "5"); err == nil || func() int { c, _ := apperr.Status(err); return c }() != 404 {
		t.Fatalf("mức Ẩn: lỗi = %v", err)
	}
	r, err := run("view", "5")
	if err != nil || hidden(r)[0] != true || hidden(r)[1] != false {
		t.Fatalf("mức không giá: %v %v", r, err)
	}
	for _, c := range [][2]string{{"price", "5"}, {"hidden", "6"}, {"view", "6"}} {
		r, err := run(c[0], c[1])
		if err != nil || hidden(r)[0] || hidden(r)[1] {
			t.Fatalf("%v: không được đổi: %v %v", c, r, err)
		}
	}

	// Mức theo nơi (BrandNoi, migration 0099): theo mức cao nhất của sanpham, boc và ncc (tab Nhà cung cấp, khi đặt riêng).
	runNoi := func(sp, boc, ncc string) (*omap.Map, error) {
		s := chgSvc(f, acc)
		s.share = chgShare{&contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandNoi: map[string]contracts.PlaceLevels{
			"sanpham": {Default: "price", Levels: map[string]string{"UTEN": sp}}, "boc": {Default: boc}, "ncc": {Default: ncc}}}}
		return s.Changes(ctx, a, "", "5", "", "")
	}
	if _, err := runNoi("hidden", "hidden", "hidden"); err == nil || func() int { c, _ := apperr.Status(err); return c }() != 404 {
		t.Fatalf("Ẩn cả ba nơi: lỗi = %v", err)
	}
	if r, err := runNoi("hidden", "hidden", "price"); err != nil || hidden(r)[0] || hidden(r)[1] {
		t.Fatalf("chỉ ncc Có giá: %v %v", r, err)
	}
	if r, err := runNoi("hidden", "hidden", "view"); err != nil || hidden(r)[0] != true || hidden(r)[1] {
		t.Fatalf("chỉ ncc Không giá: %v %v", r, err)
	}
	if r, err := runNoi("hidden", "price", "hidden"); err != nil || hidden(r)[0] || hidden(r)[1] {
		t.Fatalf("sanpham Ẩn + boc Có giá: %v %v", r, err)
	}
	if r, err := runNoi("view", "hidden", "hidden"); err != nil || hidden(r)[0] != true || hidden(r)[1] {
		t.Fatalf("sanpham Không giá + boc Ẩn: %v %v", r, err)
	}
}

// Nhà cung cấp được chỉ định (OwnNcc): xem đủ lịch sử sản phẩm của mình dù mọi thứ khác Ẩn; cùng thương hiệu của nhà cung cấp khác ->
// 404. Lịch sử ghi theo mã: có sản phẩm khác cùng mã bị Ẩn, hoặc từng có sản phẩm rời mã (CodeLeft) -> không trả dòng nào; ở mức không giá -> ẩn chi tiết giá.
func TestChangesDezonOwnNcc(t *testing.T) {
	ch := []Change{{What: "Giá bán lẻ", Detail: "1 → 2", field: "GIÁ BÁN LẺ"}, {What: "Tên", Detail: "A → B", field: "ten_sp"}}
	sp := func(ncc string, same ...ProductBrand) *ProductChanges {
		return &ProductChanges{Title: "SP", CompanyID: "dz", Brand: "Dulux", Supplier: ncc, Changes: ch, SameKey: same}
	}
	f := &chgFake{prod: map[string]map[string]*ProductChanges{"c1": {
		"1": sp("NCC A"),
		"2": sp("NCC B"),
		"3": sp("NCC A", ProductBrand{"Dulux", "ncc a"}),
		"4": sp("NCC A", ProductBrand{"Dulux", "NCC A"}, ProductBrand{"Dulux", "NCC B"}),
		"5": sp("NCC A", ProductBrand{"Lyk", "NCC C"}),
	}}}
	roi := sp("NCC A")
	roi.CodeLeft = true
	f.prod["c1"]["6"] = roi
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "staff", CongTyID: "c1"})
	own, mucTH := []string{"NCC A"}, "hidden"
	run := func(id string) (*omap.Map, error) {
		s := chgSvc(f, &chgAccess{can: map[string]bool{"sanpham": true}})
		s.share = chgShare{&contracts.DezonShare{MainID: "dz", BrandDefault: mucTH, BrandLevels: map[string]string{"lyk": "view"}, OwnNcc: own}}
		return s.Changes(ctx, &actor.Actor{U: "nv", R: "staff"}, "", id, "", "")
	}
	if _, err := run("2"); err == nil {
		t.Error("nhà cung cấp khác cùng thương hiệu phải 404")
	} else if c, _ := apperr.Status(err); c != 404 {
		t.Errorf("nhà cung cấp khác: %v", err)
	}
	for _, c := range []struct {
		id  string
		n   int
		gia bool // chi tiết giá bị ẩn
	}{{"1", 2, false}, {"3", 2, false}, {"4", 0, false}, {"5", 2, true}, {"6", 0, false}} {
		r, err := run(c.id)
		if err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
		rows := r.Val("changes").([]any)
		if len(rows) != c.n || (c.n > 0 && (rows[0].(*omap.Map).Has("hidden") != c.gia || rows[1].(*omap.Map).Has("hidden"))) {
			t.Errorf("sản phẩm %s: %v", c.id, rows)
		}
	}
	// công ty không có chỉ định: mã có dòng xoá / đổi mã vẫn như trước
	own, mucTH = nil, "price"
	if r, err := run("6"); err != nil || len(r.Val("changes").([]any)) != 2 {
		t.Errorf("không chỉ định: %v %v", r, err)
	}
}

// Chỉ mục khớp dòng bóc tách: sản phẩm kho chung mức Ẩn bị bỏ, phần được chỉ định còn; bản riêng đè bản Ẩn vẫn khớp theo id cũ.
func TestContentProdIdxDezonAn(t *testing.T) {
	sp := func(id, ma, ncc string) *omap.Map {
		return omap.Of("id", id, "ma_sp", ma, "ten_sp", "SP "+ma, "thuong_hieu", "Dulux", "nha_cung_cap", ncc)
	}
	own := []*omap.Map{sp("1", "O", "")}
	shared := []*omap.Map{sp("10", "A", "NCC A"), sp("11", "B", "NCC B"), sp("12", "O", "NCC B")}
	khop := func(sh *contracts.DezonShare) string {
		ix, out := newContentProdIdx(own, shared, sh), ""
		for _, id := range []string{"10", "11", "12"} {
			out += contentStr(ix.match(omap.Of("extra", omap.Of("spId", id))).Val("id")) + ","
		}
		return out + contentStr(ix.match(omap.Of("ma_sp", "B")).Val("id"))
	}
	for _, c := range []struct {
		sh   *contracts.DezonShare
		want string
	}{
		{nil, "10,11,1,11"},
		{&contracts.DezonShare{BrandDefault: "view"}, "10,11,1,11"},
		{&contracts.DezonShare{BrandDefault: "hidden"}, ",,1,"},
		{&contracts.DezonShare{BrandDefault: "hidden", OwnNcc: []string{"ncc a"}}, "10,,1,"},
	} {
		if got := khop(c.sh); got != c.want {
			t.Errorf("%+v: %s, muốn %s", c.sh, got, c.want)
		}
	}
}
