package projects

import (
	"testing"

	"qspro-backend/internal/shared/contracts"
)

// Mức thương hiệu theo nơi (BrandNoi, migration 0099): tab Nhà cung cấp theo nơi "ncc" (view và price đều là hiện), không theo
// mức chung hay nơi sanpham / boc; thiếu nơi "ncc" -> theo mức chung (như cũ, TestNccDezonGhep).
func TestNccDezonGhepTheoNoi(t *testing.T) {
	cases := []struct {
		ten        string
		sh         *contracts.DezonShare
		logo, info string
	}{
		{"ncc mặc định hiện, Caesar Ẩn; mức chung Ẩn Hid và tắt sản phẩm không ảnh hưởng",
			&contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandLevels: map[string]string{"hid": "hidden"},
				SpNoi: map[string]bool{"sanpham": false, "boc": false},
				BrandNoi: map[string]contracts.PlaceLevels{
					"ncc":     {Default: "price", Levels: map[string]string{" CAESAR ": "hidden"}},
					"sanpham": {Default: "hidden"}, "boc": {Default: "hidden"}}},
			`{"TOTO":"own.png","Inax":"inax.png","Hid":"h.png"}`,
			`{"Toto":{"gioiThieu":"của mình"},"Hid":{"taoTay":true},"Moi":{"taoTay":true,"gioiThieu":"tạo tay"}}`},
		{"ncc mặc định Ẩn, chỉ Inax hiện (mức view)",
			&contracts.DezonShare{MainID: "dz", BrandDefault: "price",
				BrandNoi: map[string]contracts.PlaceLevels{"ncc": {Default: "hidden", Levels: map[string]string{"inax": "view"}}}},
			`{"TOTO":"own.png","Inax":"inax.png"}`,
			`{"Toto":{"gioiThieu":"của mình"}}`},
		{"chỉ nơi sanpham / boc: ncc theo mức chung",
			&contracts.DezonShare{MainID: "dz", BrandDefault: "price", BrandLevels: map[string]string{"hid": "hidden"},
				BrandNoi: map[string]contracts.PlaceLevels{"sanpham": {Default: "hidden"}, "boc": {Default: "hidden"}}},
			`{"TOTO":"own.png","Inax":"inax.png","Caesar":"c.png"}`,
			`{"Toto":{"gioiThieu":"của mình"},"Moi":{"taoTay":true,"gioiThieu":"tạo tay"}}`},
	}
	for _, c := range cases {
		r := nccFixture(t, true)
		svc := New(Deps{Repo: r, Share: &nccShare{sh: c.sh}})
		out, err := svc.GetProjData(nccCtx("c1"), "__cty")
		if err != nil {
			t.Fatalf("%s: %v", c.ten, err)
		}
		if got := njs(out.Val("nccLogo")); got != c.logo {
			t.Errorf("%s: nccLogo %s", c.ten, got)
		}
		if got := njs(out.Val("nccInfo")); got != c.info {
			t.Errorf("%s: nccInfo %s", c.ten, got)
		}
	}
}
