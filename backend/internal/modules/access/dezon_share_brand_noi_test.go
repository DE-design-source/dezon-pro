package access

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// brandNoi: khoá áp chót của share (trước projectDash); mỗi nơi {default, levels}: levels bỏ lặp theo nccNorm (giữ sau cùng), bỏ mục bằng default của nơi,
// default thiếu = mức chung; dòng lưu có muc_noi (trước người sửa), đọc lại ra đúng như PUT trả.
func TestDezonShareBrandNoi(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	bg := context.Background()
	out, err := s.SetDezonShare(bg, superA, "c1", omap.Of("brandDefault", "price", "brandNoi", omap.Of(
		"sanpham", omap.Of("levels", omap.Of("Inax", "view")),
		"ncc", omap.Of("default", "hidden", "levels", omap.Of("Toto", "price", "toto ", "view", "Inax", "hidden")))))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"ncc":{"default":"hidden","levels":{"toto":"view"}},"sanpham":{"default":"price","levels":{"Inax":"view"}}}`
	if got := js(t, out.Val("brandNoi")); got != want || out.Keys()[len(out.Keys())-2] != "brandNoi" {
		t.Fatalf("PUT brandNoi:\n%s\nmuốn\n%s", js(t, out), want)
	}
	row := f.rows["c1"]
	if keys := strings.Join(row.Keys(), ","); keys != "che_do_du_an,ma_du_an,phan_du_an,muc_mac_dinh,muc_thuong_hieu,noi_sp,muc_noi,hien_bang_dk,nguoi_sua,cap_nhat" {
		t.Fatalf("dòng lưu: %s", keys)
	}
	if got := js(t, row.Val("muc_noi")); got != want {
		t.Fatalf("muc_noi lưu: %s", got)
	}
	if got := js(t, shareFromRow(row).out()); got != js(t, out) {
		t.Fatalf("đọc lại:\n%s\nmuốn\n%s", got, js(t, out))
	}
	// nơi không gửi = giữ; thứ tự ra theo ncc, sanpham, boc
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("brandNoi", omap.Of("boc", omap.Of("default", "view")))); js(t, out.Val("brandNoi")) !=
		`{"ncc":{"default":"hidden","levels":{"toto":"view"}},"sanpham":{"default":"price","levels":{"Inax":"view"}},"boc":{"default":"view","levels":{}}}` {
		t.Fatalf("thêm boc: %s", js(t, out.Val("brandNoi")))
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "all")); !strings.Contains(js(t, out.Val("brandNoi")), `"ncc"`) {
		t.Fatalf("khoá không gửi phải giữ: %s", js(t, out))
	}
	sh, err := s.ShareOf(reqcache.With(tenant.With(bg, tenant.Ctx{UID: "x", Role: "admin", CongTyID: "c1"})))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{{"ncc", "TOTO", "view"}, {"ncc", "Inax", "hidden"}, {"sanpham", "inax", "view"}, {"sanpham", "Toto", "price"},
		{"boc", "Caesar", "view"}} {
		if got := sh.LevelAt(c[0], c[1]); got != c[2] {
			t.Errorf("LevelAt(%s, %s) = %s, muốn %s", c[0], c[1], got, c[2])
		}
	}
	if got := sh.ProductLevel("Inax"); got != "view" {
		t.Errorf("ProductLevel(Inax) = %s", got)
	}
	// nơi null = bỏ nơi đó; brandNoi null = bỏ hết
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("brandNoi", omap.Of("ncc", nil))); js(t, out.Val("brandNoi")) !=
		`{"sanpham":{"default":"price","levels":{"Inax":"view"}},"boc":{"default":"view","levels":{}}}` {
		t.Fatalf("ncc null: %s", js(t, out.Val("brandNoi")))
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("brandNoi", nil)); js(t, out.Val("brandNoi")) != `{}` {
		t.Fatalf("null = bỏ hết: %s", js(t, out.Val("brandNoi")))
	}
	if js(t, f.rows["c1"].Val("muc_noi")) != `{}` {
		t.Fatalf("muc_noi sau null: %s", js(t, f.rows["c1"].Val("muc_noi")))
	}
}

func TestDezonShareBrandNoiSaiDang(t *testing.T) {
	s := shareSvc(newShareFake())
	bg := context.Background()
	for _, bad := range []any{"x", true, []any{}, omap.Of("la", omap.New()), omap.Of("ncc", "hidden"), omap.Of("ncc", omap.Of("default", "all")),
		omap.Of("ncc", omap.Of("default", nil)), omap.Of("sanpham", omap.Of("levels", []any{})),
		omap.Of("boc", omap.Of("levels", omap.Of("Toto", "x"))), omap.Of("ncc", omap.Of("khac", 1))} {
		if _, err := s.SetDezonShare(bg, superA, "c1", omap.Of("brandNoi", bad)); status(err) != 400 || err.Error() != msgShareBrandNoi {
			t.Errorf("%v phải 400 msgShareBrandNoi: %v", js(t, bad), err)
		}
		if err := s.CheckDezonShare(omap.Of("brandNoi", bad)); status(err) != 400 || err.Error() != msgShareBrandNoi {
			t.Errorf("Check %v phải 400 msgShareBrandNoi: %v", js(t, bad), err)
		}
	}
	many := omap.New()
	for i := 0; i <= shareMax; i++ {
		many.Set(fmt.Sprintf("NCC %d", i), "view")
	}
	if _, err := s.SetDezonShare(bg, superA, "c1", omap.Of("brandNoi", omap.Of("ncc", omap.Of("levels", many)))); status(err) != 400 ||
		err.Error() != msgShareTooMany {
		t.Errorf("quá shareMax: %v", err)
	}
	if err := s.CheckDezonShare(omap.Of("brandNoi", omap.Of("ncc", omap.Of("default", "hidden", "levels", nil), "boc", nil))); err != nil {
		t.Errorf("Check hợp lệ: %v", err)
	}
	if msgShareBrandNoi != `Mức nhà cung cấp theo nơi phải có dạng {"brandNoi": {"ncc" | "sanpham" | "boc": {"default": "hidden" | "view" | "price", "levels": {"tên thương hiệu": "hidden" | "view" | "price"}}}}` {
		t.Error("câu lỗi brandNoi bị đổi")
	}
	if msgShareShape != `Chia sẻ dữ liệu Dezon phải có dạng {"projects": "none" | "all" | "selected", "projectCodes": ["mã dự án"], "parts": {"gia" | "von" | "khach" | "boc" | "anh" | "taiLieu": true | false}, "brandDefault": "hidden" | "view" | "price", "brandLevels": {"tên thương hiệu": "hidden" | "view" | "price"}}` {
		t.Error("câu lỗi cũ msgShareShape bị đổi")
	}
}

// Dòng cũ không có muc_noi (database chưa migrate 0099) hoặc muc_noi có nơi lạ / mức sai: nơi đó coi như chưa đặt (mức chung).
func TestDezonShareBrandNoiRowCu(t *testing.T) {
	c := shareFromRow(omap.Of("muc_mac_dinh", "view"))
	if js(t, c.byNoiOut()) != `{}` || c.contract("dz").BrandNoi != nil || c.contract("dz").LevelAt("ncc", "Toto") != "view" {
		t.Fatalf("dòng không có muc_noi: %s", js(t, c.byNoiOut()))
	}
	c = shareFromRow(omap.Of("muc_mac_dinh", "view", "muc_noi", omap.Of("la", omap.Of("default", "hidden"), "boc", "x",
		"ncc", omap.Of("default", "sai", "levels", omap.Of("Toto", "hidden", "Inax", "sai")))))
	if got := js(t, c.byNoiOut()); got != `{"ncc":{"default":"view","levels":{"Toto":"hidden"}}}` {
		t.Fatalf("muc_noi lạ: %s", got)
	}
}

// capShare theo nơi: mỗi nơi lấy thấp hơn giữa mức hiệu lực của trần và của công ty (nơi chưa đặt = mức chung của bên đó).
func TestCapShareBrandNoi(t *testing.T) {
	tc, err := parseShare(defaultShare(), omap.Of("brandDefault", "view", "brandLevels", omap.Of("Toto", "hidden"),
		"brandNoi", omap.Of("sanpham", omap.Of("default", "price", "levels", omap.Of("Inax", "hidden")))))
	if err != nil {
		t.Fatal(err)
	}
	cc, err := parseShare(defaultShare(), omap.Of("brandDefault", "price", "brandLevels", omap.Of("Toto", "price", "Caesar", "view"),
		"brandNoi", omap.Of("boc", omap.Of("default", "hidden", "levels", omap.Of("Toto", "price")))))
	if err != nil {
		t.Fatal(err)
	}
	out := capShare(tc, cc).out()
	if got := js(t, out.Val("brandLevels")); got != `{"Toto":"hidden"}` || out.Val("brandDefault") != "view" {
		t.Fatalf("mức chung: %s %v", got, out.Val("brandDefault"))
	}
	want := `{"ncc":{"default":"view","levels":{"Toto":"hidden"}},"sanpham":{"default":"price","levels":{"Caesar":"view","Inax":"hidden"}},` +
		`"boc":{"default":"hidden","levels":{}}}`
	if got := js(t, out.Val("brandNoi")); got != want {
		t.Fatalf("brandNoi:\n%s\nmuốn\n%s", got, want)
	}
	// không bên nào có brandNoi: giữ như cũ (không đặt nơi nào)
	if got := js(t, capShare(defaultShare(), defaultShare()).out().Val("brandNoi")); got != `{}` {
		t.Fatalf("không có brandNoi: %s", got)
	}
	// không sửa t, c
	if js(t, tc.byNoiOut()) != `{"sanpham":{"default":"price","levels":{"Inax":"hidden"}}}` {
		t.Fatalf("t bị sửa: %s", js(t, tc.byNoiOut()))
	}
}

// Trần theo loại có brandNoi: công ty chưa có dòng = đúng trần; có dòng thì chỉ hẹp hơn.
func TestShareCeilingBrandNoi(t *testing.T) {
	f := newShareFake()
	f.companies["c1"].Set("phan_loai", "ncc")
	s := shareSvc(f)
	s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": omap.Of("brandNoi", omap.Of("ncc", omap.Of("default", "hidden",
		"levels", omap.Of("Toto", "price"))))}})
	sh, err := s.ShareOf(ceilCtx("c1"))
	if err != nil || sh.LevelAt("ncc", "Inax") != "hidden" || sh.LevelAt("ncc", "toto") != "price" || sh.LevelAt("sanpham", "Inax") != "price" {
		t.Fatalf("chưa có dòng = trần: %+v %v", sh, err)
	}
	if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("brandNoi", omap.Of("ncc", omap.Of("default", "price",
		"levels", omap.Of("Toto", "hidden"))), "brandDefault", "view")); err != nil {
		t.Fatal(err)
	}
	sh, err = s.ShareOf(ceilCtx("c1"))
	if err != nil || sh.LevelAt("ncc", "Inax") != "hidden" || sh.LevelAt("ncc", "Toto") != "hidden" || sh.LevelAt("boc", "Inax") != "view" {
		t.Fatalf("dòng riêng hẹp hơn trần: %+v %v", sh, err)
	}
}

// GET /dezon-share/mine: brandNoi đủ sanpham / boc ở dạng hiệu lực (spNoi tắt = hidden, nơi chưa đặt = mức chung).
func TestMyDezonShareBrandNoi(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("brandDefault", "view", "brandLevels", omap.Of("Toto", "price"),
		"spNoi", omap.Of("boc", false), "brandNoi", omap.Of("sanpham", omap.Of("default", "hidden", "levels", omap.Of("Inax", "price")),
			"ncc", omap.Of("default", "price")))); err != nil {
		t.Fatal(err)
	}
	out, err := s.MyDezonShare(ceilCtx("c1"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"spNoi":{"sanpham":true,"boc":false},"brandNoi":{"sanpham":{"default":"hidden","levels":{"Inax":"price","Toto":"hidden"}},` +
		`"boc":{"default":"hidden","levels":{"Toto":"hidden"}},"ncc":{"default":"price","levels":{"Toto":"price"}}},"ownNcc":[],"ownNccBrands":{}}`
	if got := js(t, out); got != want {
		t.Fatalf("mine:\n%s\nmuốn\n%s", got, want)
	}
	// không có brandNoi: theo mức chung
	if _, err := s.SetDezonShare(context.Background(), superA, "c2", omap.Of("brandDefault", "view", "brandLevels", omap.Of("Toto", "hidden"))); err != nil {
		t.Fatal(err)
	}
	out, err = s.MyDezonShare(ceilCtx("c2"))
	want = `{"spNoi":{"sanpham":true,"boc":true},"brandNoi":{"sanpham":{"default":"view","levels":{"Toto":"hidden"}},` +
		`"boc":{"default":"view","levels":{"Toto":"hidden"}},"ncc":{"default":"view","levels":{"Toto":"hidden"}}},"ownNcc":[],"ownNccBrands":{}}`
	if err != nil || js(t, out) != want {
		t.Fatalf("c2: %s %v", js(t, out), err)
	}
}

func TestThieuCotMucNoi(t *testing.T) {
	for _, c := range []struct {
		msg  string
		want bool
	}{
		{"column chia_se_dezon.muc_noi does not exist", true},
		{`column "place_brand_levels" does not exist`, true},
		{"column chia_se_dezon.noi_sp does not exist", false},
		{"mất kết nối", false},
	} {
		if got := thieuCotMucNoi(errors.New(c.msg)); got != c.want {
			t.Errorf("%q = %v", c.msg, got)
		}
	}
	if thieuCotMucNoi(nil) {
		t.Error("nil")
	}
}
