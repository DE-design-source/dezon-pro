package integration

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Trần chia sẻ Dezon theo loại công ty (Quản trị Dezon Pro, newCompany.theoLoai[loai].chiaSe): áp NGAY cho công ty đang có dòng
// dezon_shares, từng công ty chỉ hẹp hơn. Kho giả + NewCompanyDefaulter giả, đọc qua contracts.DezonShareReader như module khác.

const ceilMain = "c-main"

type ceilRepo struct {
	companies map[string]*omap.Map // id -> {id, tinh_nang, phan_loai}
	rows      map[string]*omap.Map // id công ty nhận -> dòng dezon_shares
}

func (r *ceilRepo) UserByID(context.Context, string) (*omap.Map, error) { return nil, nil }
func (r *ceilRepo) CompanyByID(_ context.Context, id string) (*omap.Map, error) {
	return r.companies[id], nil
}
func (r *ceilRepo) GrantRow(context.Context, string, string) (*omap.Map, error)   { return nil, nil }
func (r *ceilRepo) SaveGrant(context.Context, string, string, *omap.Map) error    { return nil }
func (r *ceilRepo) GrantsBy(context.Context, string, string) ([]*omap.Map, error) { return nil, nil }
func (r *ceilRepo) DeleteGrant(context.Context, string, string) error             { return nil }
func (r *ceilRepo) MainCompanyID(context.Context) (string, error)                 { return ceilMain, nil }
func (r *ceilRepo) ShareRow(_ context.Context, id string) (*omap.Map, error)      { return r.rows[id], nil }
func (r *ceilRepo) BrandNames(context.Context, string) ([]string, error)          { return nil, nil }
func (r *ceilRepo) SaveShare(_ context.Context, id string, row *omap.Map) error {
	r.rows[id] = row
	return nil
}
func (r *ceilRepo) CompanyProjects(_ context.Context, id string) ([]*omap.Map, error) {
	if id != ceilMain {
		return nil, nil
	}
	return []*omap.Map{omap.Of("ma_da", "P1", "ten_du_an", "Dự án 1"), omap.Of("ma_da", "P2", "ten_du_an", "Dự án 2"),
		omap.Of("ma_da", "P3", "ten_du_an", "Dự án 3")}, nil
}

func (r *ceilRepo) OwnSupplierRows(context.Context, []string) ([]*omap.Map, error) { return nil, nil }
func (r *ceilRepo) SaveOwnSuppliers(context.Context, string, *omap.Map, *omap.Map) error {
	return nil
}
func (r *ceilRepo) ProductSuppliers(context.Context, string) ([]*omap.Map, error) { return nil, nil }

type ceilDefaulter struct {
	byType map[string]any // loai -> chiaSe (thân như PUT dezon-share); thiếu = chưa đặt
	err    error
}

func (d *ceilDefaulter) NewCompanyPkg(_ context.Context, loai string) (contracts.NewCompanyPkg, error) {
	if d.err != nil {
		return contracts.NewCompanyPkg{}, d.err
	}
	return contracts.NewCompanyPkg{ChiaSe: d.byType[loai]}, nil
}

// wideRow: dòng chia sẻ rộng nhất (mọi dự án, mọi phần, thương hiệu price, sản phẩm Dezon hiện mọi nơi).
func wideRow(levels *omap.Map) *omap.Map {
	if levels == nil {
		levels = omap.New()
	}
	return omap.Of("che_do_du_an", "all", "ma_du_an", []any{},
		"phan_du_an", omap.Of("gia", true, "von", true, "khach", true, "boc", true, "anh", true, "taiLieu", true),
		"muc_mac_dinh", "price", "muc_thuong_hieu", levels, "noi_sp", omap.Of("sanpham", true, "boc", true))
}

func TestDezonShareCeilingByType(t *testing.T) {
	repo := &ceilRepo{
		companies: map[string]*omap.Map{
			ceilMain: omap.Of("id", ceilMain, "tinh_nang", nil, "phan_loai", ""),
			"c-kts":  omap.Of("id", "c-kts", "tinh_nang", nil, "phan_loai", "kts"),
			"c-kts2": omap.Of("id", "c-kts2", "tinh_nang", nil, "phan_loai", "kts"),
			"c-free": omap.Of("id", "c-free", "tinh_nang", nil, "phan_loai", "khac"),
			"c-none": omap.Of("id", "c-none", "tinh_nang", nil, "phan_loai", ""),
			"c-sel":  omap.Of("id", "c-sel", "tinh_nang", nil, "phan_loai", "ncc"),
			"c-sel2": omap.Of("id", "c-sel2", "tinh_nang", nil, "phan_loai", "ncc"),
		},
		rows: map[string]*omap.Map{
			"c-kts":  wideRow(omap.Of("Panasonic", "price")),
			"c-free": wideRow(omap.Of("Panasonic", "view")),
			"c-none": wideRow(nil),
			"c-sel":  wideRow(omap.Of("Toto", "price", "Inax", "hidden")),
			"c-sel2": func() *omap.Map {
				r := wideRow(nil)
				r.Set("che_do_du_an", "selected")
				r.Set("ma_du_an", []any{"P3", "P2"})
				return r
			}(),
		},
	}
	nc := &ceilDefaulter{byType: map[string]any{
		// loại kts: tắt dự án, giấu mọi thương hiệu, không hiện sản phẩm Dezon ở Danh sách sản phẩm
		"kts": omap.Of("projects", "none", "brandDefault", "hidden", "spNoi", omap.Of("sanpham", false, "boc", true)),
		// loại ncc: chỉ P1, P2 (P9 không thuộc công ty chính: bỏ), không xem giá bán; Toto chỉ xem, mặc định price
		"ncc": omap.Of("projects", "selected", "projectCodes", []any{"P1", "P2", "P9"}, "parts", omap.Of("gia", false),
			"brandDefault", "price", "brandLevels", omap.Of("Toto", "view")),
	}}
	svc := access.New(access.Deps{Repo: repo})
	svc.SetNewCompanyDefaulter(nc)
	var rd contracts.DezonShareReader = svc
	shareOf := func(ct string) *contracts.DezonShare {
		t.Helper()
		sh, err := rd.ShareOf(reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "admin", CongTyID: ct})))
		if err != nil {
			t.Fatalf("%s: %v", ct, err)
		}
		return sh
	}

	// 1. dòng rộng, loại kts có trần: bị cắt về trần
	sh := shareOf("c-kts")
	if sh == nil || sh.Projects != "none" || sh.ProjectShared("P1") {
		t.Fatalf("kts dự án phải none: %+v", sh)
	}
	if sh.BrandDefault != "hidden" || sh.BrandLevel("Panasonic") != "hidden" || sh.BrandLevel("Hãng lạ") != "hidden" {
		t.Fatalf("kts thương hiệu phải hidden: %+v", sh)
	}
	if sh.SpAt("sanpham") || !sh.SpAt("boc") {
		t.Fatalf("kts spNoi phải sanpham=false boc=true: %+v", sh.SpNoi)
	}
	if sh.Part("von") || sh.Part("khach") || !sh.Part("gia") || !sh.Part("boc") {
		t.Fatalf("kts phần = AND với trần (trần dùng phần mặc định): %+v", sh.Parts)
	}

	// 2. loại kts, chưa có dòng: hiệu lực = trần
	sh = shareOf("c-kts2")
	if sh == nil || sh.Projects != "none" || sh.BrandDefault != "hidden" || sh.SpAt("sanpham") {
		t.Fatalf("kts chưa có dòng phải = trần: %+v", sh)
	}

	// 3. loại không có trần (chưa đặt / chưa phân loại): giữ nguyên dòng của công ty
	for _, ct := range []string{"c-free", "c-none"} {
		sh = shareOf(ct)
		if sh == nil || sh.Projects != "all" || !sh.ProjectShared("P3") || sh.BrandDefault != "price" || !sh.SpAt("sanpham") ||
			!sh.SpAt("boc") || !sh.Part("von") || !sh.Part("khach") {
			t.Fatalf("%s không có trần phải giữ nguyên: %+v", ct, sh)
		}
	}
	if lv := shareOf("c-free").BrandLevel("Panasonic"); lv != "view" {
		t.Fatalf("c-free Panasonic giữ view, có %q", lv)
	}

	// 4. trần selected: công ty all -> mã của trần (bỏ mã không thuộc công ty chính); thương hiệu lấy mức thấp hơn từng tên
	sh = shareOf("c-sel")
	if sh == nil || sh.Projects != "selected" || !reflect.DeepEqual(sh.ProjectCodes, []string{"P1", "P2"}) {
		t.Fatalf("ncc all phải thành selected [P1 P2]: %+v", sh)
	}
	if sh.Part("gia") || sh.Part("von") || !sh.Part("boc") {
		t.Fatalf("ncc phần = AND với trần (gia tắt, von theo mặc định tắt): %+v", sh.Parts)
	}
	if sh.BrandLevel("Toto") != "view" || sh.BrandLevel("Inax") != "hidden" || sh.BrandLevel("Hãng lạ") != "price" {
		t.Fatalf("ncc thương hiệu: Toto %q Inax %q lạ %q", sh.BrandLevel("Toto"), sh.BrandLevel("Inax"), sh.BrandLevel("Hãng lạ"))
	}

	// 5. trần selected + công ty selected: giao, thứ tự theo công ty
	sh = shareOf("c-sel2")
	if sh == nil || sh.Projects != "selected" || !reflect.DeepEqual(sh.ProjectCodes, []string{"P2"}) {
		t.Fatalf("ncc selected giao phải [P2]: %+v", sh)
	}

	// 6. công ty chính: không có chia sẻ như cũ
	if sh := shareOf(ceilMain); sh != nil {
		t.Fatalf("công ty chính phải nil: %+v", sh)
	}

	// 7. super lưu dòng rộng cho công ty kts: lưu như cũ, đọc hiệu lực vẫn bị cắt; GET trả thêm ceiling, typeKey cuối
	super := &actor.Actor{UID: "zz-super", U: "zz_super", R: "super"}
	if _, err := svc.SetDezonShare(context.Background(), super, "c-kts2", omap.Of("projects", "all", "brandDefault", "price",
		"spNoi", omap.Of("sanpham", true, "boc", true))); err != nil {
		t.Fatal(err)
	}
	if sh := shareOf("c-kts2"); sh.Projects != "none" || sh.BrandDefault != "hidden" || sh.SpAt("sanpham") {
		t.Fatalf("kts2 sau khi lưu rộng vẫn phải bị cắt: %+v", sh)
	}
	got, err := svc.DezonShare(context.Background(), "c-kts2")
	if err != nil {
		t.Fatal(err)
	}
	keys := got.Keys()
	if len(keys) < 3 || keys[len(keys)-3] != "ceiling" || keys[len(keys)-2] != "typeKey" || keys[len(keys)-1] != "ownSuppliers" || got.Val("typeKey") != "kts" {
		t.Fatalf("GET dezon-share phải có ceiling, typeKey, ownSuppliers cuối: %v", got)
	}
	if s, ok := got.Val("share").(*omap.Map); !ok || s.Val("projects") != "all" {
		t.Fatalf("GET share phải là giá trị lưu của công ty (chưa cắt): %v", got.Val("share"))
	}
	if c, ok := got.Val("ceiling").(*omap.Map); !ok || c.Val("projects") != "none" || c.Val("brandDefault") != "hidden" {
		t.Fatalf("GET ceiling: %v", got.Val("ceiling"))
	}
	free, err := svc.DezonShare(context.Background(), "c-free")
	if err != nil {
		t.Fatal(err)
	}
	if free.Val("ceiling") != nil || free.Val("typeKey") != "khac" {
		t.Fatalf("loại không có trần: ceiling phải null: %v", free)
	}

	// 8. lỗi đọc mặc định hệ thống: trả lỗi, không âm thầm bỏ trần
	nc.err = errors.New("hỏng settings")
	if _, err := rd.ShareOf(reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "admin", CongTyID: "c-kts"}))); err == nil {
		t.Fatal("lỗi đọc trần phải trả lỗi")
	}
}
