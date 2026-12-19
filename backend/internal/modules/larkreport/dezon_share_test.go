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

	// Mức theo nơi (BrandNoi, migration 0099): theo mức cao hơn giữa sanpham và boc; nơi ncc không ảnh hưởng.
	runNoi := func(sp, boc, ncc string) (*omap.Map, error) {
		s := chgSvc(f, acc)
		s.share = chgShare{&contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandNoi: map[string]contracts.PlaceLevels{
			"sanpham": {Default: "price", Levels: map[string]string{"UTEN": sp}}, "boc": {Default: boc}, "ncc": {Default: ncc}}}}
		return s.Changes(ctx, a, "", "5", "", "")
	}
	if _, err := runNoi("hidden", "hidden", "price"); err == nil || func() int { c, _ := apperr.Status(err); return c }() != 404 {
		t.Fatalf("Ẩn cả hai nơi: lỗi = %v", err)
	}
	if r, err := runNoi("hidden", "price", "hidden"); err != nil || hidden(r)[0] || hidden(r)[1] {
		t.Fatalf("sanpham Ẩn + boc Có giá: %v %v", r, err)
	}
	if r, err := runNoi("view", "hidden", "price"); err != nil || hidden(r)[0] != true || hidden(r)[1] {
		t.Fatalf("sanpham Không giá + boc Ẩn: %v %v", r, err)
	}
}
