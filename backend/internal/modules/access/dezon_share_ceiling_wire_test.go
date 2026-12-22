package access

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// ncFake: contracts.NewCompanyDefaulter giả: chia sẻ mặc định theo loại công ty; err != nil -> mọi lần đọc lỗi.
type ncFake struct {
	chiaSe map[string]any
	err    error
	loais  []string
}

func (n *ncFake) NewCompanyPkg(_ context.Context, loai string) (contracts.NewCompanyPkg, error) {
	n.loais = append(n.loais, loai)
	if n.err != nil {
		return contracts.NewCompanyPkg{}, n.err
	}
	return contracts.NewCompanyPkg{ChiaSe: n.chiaSe[loai]}, nil
}

// ceilSvc: kho chia sẻ giả, c1 loại "ncc", c2 chưa phân loại; trần của "ncc": dự án chọn DA1 (+ mã lạ ZZ bị bỏ), tắt khách,
// thương hiệu mặc định view, Toto hidden, tắt nơi Bóc tách.
func ceilSvc(t *testing.T) (*shareFake, *ncFake, *Service) {
	t.Helper()
	f := newShareFake()
	f.companies["c1"].Set("phan_loai", "ncc")
	nc := &ncFake{chiaSe: map[string]any{"ncc": omap.Of("projects", "selected", "projectCodes", []any{"DA1", "ZZ"},
		"parts", omap.Of("khach", false, "von", true), "brandDefault", "view", "brandLevels", omap.Of("Toto", "hidden"),
		"spNoi", omap.Of("boc", false))}}
	s := shareSvc(f)
	s.SetNewCompanyDefaulter(nc)
	return f, nc, s
}

// lvOf: mức của thương hiệu name trong BrandLevels (tên so không phân biệt hoa thường).
func lvOf(levels map[string]string, name string) string {
	for k, v := range levels {
		if strings.EqualFold(strings.TrimSpace(k), name) {
			return v
		}
	}
	return ""
}

func ceilCtx(ct string) context.Context {
	return reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "admin", CongTyID: ct}))
}

func TestShareCeilingWireNoCeiling(t *testing.T) {
	// chưa nối settings: như cũ (không đọc loại công ty)
	f := newShareFake()
	f.rows["c1"] = shareFromRow(nil).row().Set("che_do_du_an", "all")
	s := shareSvc(f)
	sh, err := s.ShareOf(ceilCtx("c1"))
	if err != nil || sh == nil || sh.Projects != "all" || sh.BrandDefault != "price" {
		t.Fatalf("không nối settings: %+v %v", sh, err)
	}
	// nối settings nhưng loại chưa đặt chia sẻ: như cũ
	nc := &ncFake{chiaSe: map[string]any{}}
	s = shareSvc(f)
	s.SetNewCompanyDefaulter(nc)
	sh, err = s.ShareOf(ceilCtx("c1"))
	if err != nil || sh == nil || sh.Projects != "all" || sh.BrandDefault != "price" || !sh.SpAt("boc") {
		t.Fatalf("loại chưa đặt: %+v %v", sh, err)
	}
	if len(nc.loais) != 1 || nc.loais[0] != "" {
		t.Fatalf("đọc loại: %v", nc.loais)
	}
	sh, err = s.ShareOf(ceilCtx("c2"))
	if err != nil || sh == nil || sh.Projects != "none" || sh.BrandDefault != "price" {
		t.Fatalf("chưa có dòng, không trần: %+v %v", sh, err)
	}
}

func TestShareCeilingWireNoRowIsCeiling(t *testing.T) {
	_, nc, s := ceilSvc(t)
	sh, err := s.ShareOf(ceilCtx("c1"))
	if err != nil || sh == nil {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if sh.Projects != "selected" || js(t, sh.ProjectCodes) != `["DA1"]` || sh.Parts["khach"] || !sh.Parts["von"] ||
		sh.BrandDefault != "view" || lvOf(sh.BrandLevels, "toto") != "hidden" || sh.SpAt("boc") || !sh.SpAt("sanpham") {
		t.Fatalf("chưa có dòng phải = trần: %+v", sh)
	}
	if len(nc.loais) != 1 || nc.loais[0] != "ncc" {
		t.Fatalf("đọc loại: %v", nc.loais)
	}
	// bộ đệm theo request: lần 2 không đọc lại settings
	ctx := ceilCtx("c1")
	_, _ = s.ShareOf(ctx)
	_, _ = s.ShareOf(ctx)
	if len(nc.loais) != 2 {
		t.Fatalf("bộ đệm: %v", nc.loais)
	}
}

func TestShareCeilingWireRowIsCapped(t *testing.T) {
	f, _, s := ceilSvc(t)
	bg := context.Background()
	// super lưu rộng hơn trần: lưu y nguyên, hiệu lực bị cắt
	body := omap.Of("projects", "all", "parts", omap.Of("khach", true, "von", false), "brandDefault", "price",
		"brandLevels", omap.Of("Inax", "hidden"), "spNoi", omap.Of("sanpham", true, "boc", true))
	out, err := s.SetDezonShare(bg, superA, "c1", body)
	if err != nil {
		t.Fatal(err)
	}
	if out.Val("projects") != "all" || out.Val("brandDefault") != "price" {
		t.Fatalf("PUT phải trả giá trị lưu: %s", js(t, out))
	}
	if f.rows["c1"].Val("che_do_du_an") != "all" {
		t.Fatalf("dòng lưu: %v", f.rows["c1"])
	}
	sh, err := s.ShareOf(ceilCtx("c1"))
	if err != nil || sh == nil {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if sh.Projects != "selected" || js(t, sh.ProjectCodes) != `["DA1"]` {
		t.Fatalf("dự án: %s %v", sh.Projects, sh.ProjectCodes)
	}
	if sh.Parts["khach"] || sh.Parts["von"] || !sh.Parts["gia"] {
		t.Fatalf("phần (AND): %v", sh.Parts)
	}
	if sh.BrandDefault != "view" || lvOf(sh.BrandLevels, "toto") != "hidden" || lvOf(sh.BrandLevels, "inax") != "hidden" {
		t.Fatalf("thương hiệu: %s %v", sh.BrandDefault, sh.BrandLevels)
	}
	if sh.SpAt("boc") || !sh.SpAt("sanpham") {
		t.Fatalf("nơi: %v", sh.SpNoi)
	}
	// trần đổi: công ty đang có theo ngay
	s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": omap.Of("projects", "none", "spNoi", omap.Of("sanpham", false, "boc", false))}})
	if sh, err = s.ShareOf(ceilCtx("c1")); err != nil || sh.Projects != "none" || sh.SpAt("sanpham") || sh.SpAt("boc") {
		t.Fatalf("trần đổi: %+v %v", sh, err)
	}
}

func TestShareCeilingWireMainAndError(t *testing.T) {
	f, nc, s := ceilSvc(t)
	f.companies["dz"].Set("phan_loai", "ncc")
	if sh, err := s.ShareOf(ceilCtx("dz")); sh != nil || err != nil {
		t.Fatalf("công ty chính: %+v %v", sh, err)
	}
	if sh, err := s.ShareOf(reqcache.With(context.Background())); sh != nil || err != nil {
		t.Fatalf("không công ty: %+v %v", sh, err)
	}
	if len(nc.loais) != 0 {
		t.Fatalf("công ty chính không đọc trần: %v", nc.loais)
	}
	boom := errors.New("settings hỏng")
	nc.err = boom
	if _, err := s.ShareOf(ceilCtx("c1")); !errors.Is(err, boom) {
		t.Fatalf("lỗi settings phải trả lỗi: %v", err)
	}
	if _, err := s.DezonShare(context.Background(), "c1"); !errors.Is(err, boom) {
		t.Fatalf("GET lỗi settings: %v", err)
	}
	// trần sai dạng (settings đã kiểm khi lưu, phòng dữ liệu cũ): báo lỗi, không bỏ trần
	nc.err = nil
	nc.chiaSe["ncc"] = omap.Of("projects", "abc")
	if _, err := s.ShareOf(ceilCtx("c1")); status(err) != 400 {
		t.Fatalf("trần sai dạng: %v", err)
	}
}

func TestShareCeilingWireGet(t *testing.T) {
	f, _, s := ceilSvc(t)
	bg := context.Background()
	wantCeil := `{"projects":"selected","projectCodes":["DA1"],"parts":{"gia":true,"von":true,"khach":false,"boc":true,"anh":true,"taiLieu":true},` +
		`"brandDefault":"view","brandLevels":{"Toto":"hidden"},"spNoi":{"sanpham":true,"boc":false},"brandNoi":{},"projectDash":false}`
	g, err := s.DezonShare(bg, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, g.Val("ceiling")); got != wantCeil {
		t.Fatalf("ceiling:\n%s\nmuốn\n%s", got, wantCeil)
	}
	if got := js(t, g.Val("share")); got != wantCeil {
		t.Fatalf("chưa có dòng: share phải = trần: %s", got)
	}
	if g.Val("typeKey") != "ncc" {
		t.Fatalf("typeKey: %v", g.Val("typeKey"))
	}
	if keys := g.Keys(); len(keys) != 6 || keys[3] != "ceiling" || keys[4] != "typeKey" || keys[5] != "ownSuppliers" {
		t.Fatalf("thứ tự khoá: %v", keys)
	}
	// có dòng: share = giá trị lưu (chưa cắt)
	if _, err := s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "all", "brandDefault", "price")); err != nil {
		t.Fatal(err)
	}
	g, _ = s.DezonShare(bg, "c1")
	sh := g.Val("share").(*omap.Map)
	if sh.Val("projects") != "all" || sh.Val("brandDefault") != "price" || js(t, g.Val("ceiling")) != wantCeil {
		t.Fatalf("có dòng: %s", js(t, g))
	}
	// công ty chưa phân loại, loại "" chưa đặt: ceiling null, typeKey ""
	g, _ = s.DezonShare(bg, "c2")
	if g.Val("ceiling") != nil || g.Val("typeKey") != "" {
		t.Fatalf("c2: %s", js(t, g))
	}
	// công ty chính: ceiling null, typeKey theo loại
	f.companies["dz"].Set("phan_loai", "ncc")
	g, _ = s.DezonShare(bg, "dz")
	if js(t, g) != `{"share":null,"options":{"projects":[],"brands":[]},"isMain":true,"ceiling":null,"typeKey":"ncc","ownSuppliers":[]}` {
		t.Fatalf("công ty chính: %s", js(t, g))
	}
}
