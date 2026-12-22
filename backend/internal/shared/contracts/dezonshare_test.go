package contracts

import "testing"

func TestDezonShareProjectShared(t *testing.T) {
	var nilShare *DezonShare
	if nilShare.ProjectShared("DA1") {
		t.Fatal("nil -> false")
	}
	cases := []struct {
		s    DezonShare
		code string
		want bool
	}{
		{DezonShare{Projects: "none", ProjectCodes: []string{"DA1"}}, "DA1", false},
		{DezonShare{Projects: ""}, "DA1", false},
		{DezonShare{Projects: "all"}, "DA9", true},
		{DezonShare{Projects: "selected", ProjectCodes: []string{"DA1", "DA2"}}, "DA2", true},
		{DezonShare{Projects: "selected", ProjectCodes: []string{"DA1", "DA2"}}, " DA1 ", true},
		{DezonShare{Projects: "selected", ProjectCodes: []string{"DA1"}}, "DA3", false},
		{DezonShare{Projects: "selected", ProjectCodes: []string{""}}, "", false},
	}
	for i, c := range cases {
		if got := c.s.ProjectShared(c.code); got != c.want {
			t.Errorf("#%d %q: %v, muốn %v", i, c.code, got, c.want)
		}
	}
}

func TestDezonSharePart(t *testing.T) {
	var nilShare *DezonShare
	if nilShare.Part("gia") {
		t.Fatal("nil -> false")
	}
	s := &DezonShare{Parts: map[string]bool{"gia": true, "von": false}}
	if !s.Part("gia") || s.Part("von") || s.Part("khach") {
		t.Fatalf("Part sai: %+v", s.Parts)
	}
	if (&DezonShare{}).Part("gia") {
		t.Fatal("Parts nil -> false")
	}
}

func TestDezonShareBrandLevel(t *testing.T) {
	var nilShare *DezonShare
	if got := nilShare.BrandLevel("Toto"); got != "price" {
		t.Fatalf("nil -> price, có %q", got)
	}
	if got := (&DezonShare{}).BrandLevel("Toto"); got != "price" {
		t.Fatalf("không mặc định -> price, có %q", got)
	}
	s := &DezonShare{BrandDefault: "view", BrandLevels: map[string]string{" TOTO ": "hidden", "Inax  Việt": "price", "": "hidden"}}
	for brand, want := range map[string]string{
		"toto":      "hidden",
		"  Toto":    "hidden",
		"inax việt": "price",
		"INAX VIỆT": "price",
		"Caesar":    "view",
		"":          "hidden",
		"   ":       "hidden",
	} {
		if got := s.BrandLevel(brand); got != want {
			t.Errorf("%q: %q, muốn %q", brand, got, want)
		}
	}
}

func TestDezonShareSpAt(t *testing.T) {
	var nilShare *DezonShare
	if !nilShare.SpAt("sanpham") || !nilShare.SpAt("boc") || nilShare.SpOff() {
		t.Fatal("nil -> hiện ở mọi nơi")
	}
	cases := []struct {
		noi          map[string]bool
		sanpham, boc bool
		off          bool
	}{
		{nil, true, true, false},
		{map[string]bool{}, true, true, false},
		{map[string]bool{"sanpham": false}, false, true, false},
		{map[string]bool{"boc": false, "sanpham": true}, true, false, false},
		{map[string]bool{"sanpham": false, "boc": false}, false, false, true},
	}
	for _, c := range cases {
		s := &DezonShare{SpNoi: c.noi}
		if s.SpAt("sanpham") != c.sanpham || s.SpAt("boc") != c.boc || s.SpOff() != c.off {
			t.Errorf("%v: sanpham %v boc %v off %v", c.noi, s.SpAt("sanpham"), s.SpAt("boc"), s.SpOff())
		}
	}
}

func TestDezonShareLevelAt(t *testing.T) {
	var nilShare *DezonShare
	if nilShare.LevelAt("ncc", "Toto") != "price" || nilShare.ProductLevel("Toto") != "price" {
		t.Fatal("nil -> price")
	}
	s := &DezonShare{BrandDefault: "view", BrandLevels: map[string]string{"Toto": "hidden"},
		BrandNoi: map[string]PlaceLevels{
			"ncc":     {Default: "hidden", Levels: map[string]string{" INAX ": "price"}},
			"sanpham": {Default: "price", Levels: map[string]string{"toto": "view"}},
			"boc":     {Levels: map[string]string{"Caesar": "hidden"}},
		}}
	cases := []struct{ place, brand, want string }{
		{"ncc", "inax", "price"},
		{"ncc", "Toto", "hidden"}, // nơi có cấu hình: không lấy mức chung của Toto
		{"ncc", "Caesar", "hidden"},
		{"sanpham", "TOTO", "view"},
		{"sanpham", "Inax", "price"},
		{"boc", "caesar", "hidden"},
		{"boc", "Inax", "price"}, // Default rỗng -> price
		{"khac", "Toto", "hidden"},
		{"khac", "Inax", "view"}, // nơi chưa đặt -> BrandLevel
	}
	for _, c := range cases {
		if got := s.LevelAt(c.place, c.brand); got != c.want {
			t.Errorf("LevelAt(%s, %q) = %q, muốn %q", c.place, c.brand, got, c.want)
		}
	}
	for brand, want := range map[string]string{"Toto": "price", "Caesar": "price", "Inax": "price"} {
		if got := s.ProductLevel(brand); got != want {
			t.Errorf("ProductLevel(%q) = %q, muốn %q", brand, got, want)
		}
	}
	// spNoi tắt một nơi -> hidden ở nơi đó; ncc không bị spNoi ảnh hưởng
	s.SpNoi = map[string]bool{"sanpham": false}
	if s.LevelAt("sanpham", "Inax") != "hidden" || s.LevelAt("ncc", "Inax") != "price" || s.ProductLevel("Caesar") != "hidden" {
		t.Errorf("spNoi sanpham false: %q %q %q", s.LevelAt("sanpham", "Inax"), s.LevelAt("ncc", "Inax"), s.ProductLevel("Caesar"))
	}
	// ncc có cấu hình riêng: tính vào mức máy chủ gửi, kể cả khi hai nơi kia Ẩn; chưa đặt riêng thì không tính
	for _, lv := range []string{"hidden", "view", "price"} {
		x := &DezonShare{BrandDefault: "price", SpNoi: map[string]bool{"sanpham": false, "boc": false},
			BrandNoi: map[string]PlaceLevels{"ncc": {Default: lv}}}
		if got := x.ProductLevel("Toto"); got != lv {
			t.Errorf("chỉ ncc = %s: ProductLevel = %q", lv, got)
		}
	}
	if x := (&DezonShare{BrandDefault: "price", SpNoi: map[string]bool{"sanpham": false, "boc": false}}); x.ProductLevel("Toto") != "hidden" {
		t.Errorf("tắt cả hai nơi, ncc chưa đặt riêng: %q", x.ProductLevel("Toto"))
	}
	// không có BrandNoi: mọi nơi theo BrandLevel
	old := &DezonShare{BrandDefault: "view", BrandLevels: map[string]string{"Toto": "hidden"}}
	for _, p := range DezonPlaces {
		if old.LevelAt(p, "toto") != "hidden" || old.LevelAt(p, "Inax") != "view" {
			t.Errorf("%s không có BrandNoi: %q %q", p, old.LevelAt(p, "toto"), old.LevelAt(p, "Inax"))
		}
	}
	if old.ProductLevel("Inax") != "view" {
		t.Errorf("ProductLevel không có BrandNoi: %q", old.ProductLevel("Inax"))
	}
}
