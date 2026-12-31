package access

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// ownSvc: kho chính có nhà cung cấp Đại lý A (3 SP, 2 cách viết: Dulux, Jotun), Đại lý B (2 SP: Dulux, Toto), Đại lý C (1 SP chưa ghi
// thương hiệu) và 2 SP chưa ghi nhà cung cấp; c1, c2 loại "ncc" có trần chiaSe (nil = không trần). Dulux: 2 nhà cung cấp cùng bán.
// Tài khoản: ad1 (admin), nv1, nv2 (nhân viên), sp1 (super) thuộc c1; nvb thuộc c2; mod không thuộc công ty nào.
func ownSvc(chiaSe any) (*shareFake, *Service) {
	f := newShareFake()
	f.companies["c1"].Set("phan_loai", "ncc")
	f.companies["c2"].Set("phan_loai", "ncc")
	f.user("ad1", "admin", "", "c1").user("nv1", "staff", "", "c1").user("nv2", "staff", "", "c1").user("sp1", "super", "", "c1").
		user("nvb", "staff", "", "c2").user("mod", "staff", "", "")
	f.names["dz"] = []string{"Dulux", "dulux", "Jotun", "Toto", "Inax", ""}
	f.sp = map[string][][2]string{"dz": {{"Đại lý A", "Dulux"}, {"đại lý  a", "Jotun"}, {" Đại lý A ", "dulux"}, {"Đại lý B", "Dulux"},
		{"Đại lý B", "Toto"}, {"Đại lý C", " "}, {"", "Inax"}, {"  ", "Dulux"}}, "c2": {{"NCC của c2", "Riêng"}}}
	s := shareSvc(f)
	s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": chiaSe}})
	return f, s
}

// ownCtx: phiên của tài khoản uid (vai trò role) ở công ty ct, có bộ đệm request.
func ownCtx(ct, uid, role string) context.Context {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: role, CongTyID: ct})
	return reqcache.With(actor.With(ctx, &actor.Actor{UID: uid, U: "u_" + uid, R: role, CT: ct}))
}

func nvCtx(ct, uid string) context.Context { return ownCtx(ct, uid, "staff") }

// ownNcc: ShareOf(ctx).OwnNcc nối bằng ",".
func ownNcc(t *testing.T, s *Service, ctx context.Context) string {
	t.Helper()
	sh, err := s.ShareOf(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(sh.OwnNcc, ",")
}

// wantSp: mức của sản phẩm {nơi, thương hiệu, nhà cung cấp} -> mức.
func wantSp(t *testing.T, sh *contracts.DezonShare, want [][4]string) {
	t.Helper()
	for _, c := range want {
		if got := sh.LevelAtOf(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("LevelAtOf(%s, %q, %q) = %s, muốn %s", c[0], c[1], c[2], got, c[3])
		}
	}
}

// Mỗi tài khoản chỉ có chỉ định của chính mình (kể cả admin công ty); chưa chỉ định = không có gì. Super xem như công ty, Mod, ctx không
// có người = hợp mọi tài khoản đang thuộc công ty. Công ty khác không bị ảnh hưởng.
func TestShareOfTheoTaiKhoan(t *testing.T) {
	f, s := ownSvc(omap.Of("brandDefault", "hidden"))
	f.chiDinh("c1", "ad1", "Đại lý C")
	f.chiDinh("c1", "nv1", "Đại lý A", "Đại lý B")
	f.chiDinh("c2", "nvb", "Đại lý B")
	mod := &actor.Actor{UID: "mod", U: "u_mod", R: "staff", CT: "c1", Mod: true, Cts: []string{"c1"}}
	tn := func(c tenant.Ctx) context.Context { return reqcache.With(tenant.With(context.Background(), c)) }
	const hop = "Đại lý A,Đại lý B,Đại lý C"
	for _, c := range []struct {
		name string
		ctx  context.Context
		want string
	}{
		{"nhân viên 1", nvCtx("c1", "nv1"), "Đại lý A,Đại lý B"},
		{"nhân viên 2 chưa chỉ định", nvCtx("c1", "nv2"), ""},
		{"admin công ty", ownCtx("c1", "ad1", "admin"), "Đại lý C"},
		{"công ty B", nvCtx("c2", "nvb"), "Đại lý B"},
		{"super xem như c1", tn(tenant.Ctx{UID: "s1", Role: "super", CongTyID: "dz", ViewAs: "c1"}), hop},
		{"super xem như c2", tn(tenant.Ctx{UID: "s1", Role: "super", CongTyID: "dz", ViewAs: "c2"}), "Đại lý B"},
		{"Mod", actor.With(tn(tenant.Ctx{UID: "mod", Role: "staff", CongTyID: "c1"}), mod), hop},
		{"không có người", tn(tenant.Ctx{CongTyID: "c1"}), hop},
		{"việc theo công ty chạy trong phiên của nv2", tenant.With(nvCtx("c1", "nv2"), tenant.Ctx{CongTyID: "c1"}), hop},
	} {
		if got := ownNcc(t, s, c.ctx); got != c.want {
			t.Errorf("%s: OwnNcc = %q, muốn %q", c.name, got, c.want)
		}
	}
	sh, _ := s.ShareOf(nvCtx("c1", "nv1"))
	if !reflect.DeepEqual(sh.OwnBrands, []string{"Dulux", "Jotun", "Toto"}) {
		t.Errorf("OwnBrands của nv1: %v", sh.OwnBrands)
	}
	if sh, _ = s.ShareOf(nvCtx("c1", "nv2")); sh.ProductLevelOf("Dulux", "Đại lý A") != "hidden" || sh.OwnBrands != nil || !sh.Ncc {
		t.Errorf("nv2 thấy theo nv1: %+v", sh)
	}
	mine, err := s.MyDezonShare(ownCtx("c1", "ad1", "admin"))
	if err != nil || js(t, mine.Val("ownNcc")) != `["Đại lý C"]` {
		t.Errorf("dezon-share/mine của admin: %s %v", js(t, mine), err)
	}
	if g, err := s.DezonShare(context.Background(), "c1"); err != nil || js(t, g.Val("ownSuppliers")) != `["Đại lý A","Đại lý B","Đại lý C"]` {
		t.Errorf("GET dezon-share: %v %v", g, err)
	}
}

// Cùng một bộ đệm request: hai người của một công ty và hợp của công ty không lẫn nhau; đọc lại không gọi kho.
func TestShareOfBoDemTheoNguoi(t *testing.T) {
	f, s := ownSvc(nil)
	f.chiDinh("c1", "nv1", "Đại lý A")
	f.chiDinh("c1", "nv2", "Đại lý B")
	req := reqcache.With(context.Background())
	as := func(uid, role string) context.Context {
		return tenant.With(req, tenant.Ctx{UID: uid, Role: role, CongTyID: "c1"})
	}
	for i := 0; i < 2; i++ {
		for _, c := range [][3]string{{"nv1", "staff", "Đại lý A"}, {"nv2", "staff", "Đại lý B"}, {"ad1", "admin", ""}, {"s1", "super", "Đại lý A,Đại lý B"}} {
			if got := ownNcc(t, s, as(c[0], c[1])); got != c[2] {
				t.Errorf("lượt %d, %s: %q, muốn %q", i, c[0], got, c[2])
			}
		}
	}
	if f.nAssign != 4 {
		t.Errorf("đọc chỉ định %d lần, muốn 4", f.nAssign)
	}
	if _, err := s.SetOwnSuppliers(req, superA, "c1", "nv1", nil, false); err != nil {
		t.Fatal(err)
	}
	if a, h := ownNcc(t, s, as("nv1", "staff")), ownNcc(t, s, as("s1", "super")); a != "" || h != "Đại lý B" {
		t.Errorf("sau khi lưu trong cùng request: %q %q", a, h)
	}
}

// Tài khoản đã chuyển công ty: dòng ghi ở công ty cũ không tính cho ai, kể cả hợp; tài khoản thành super / đã xoá cũng vậy. Lưu lại ở công
// ty mới thì thay dòng cũ.
func TestChiDinhDaChuyenCongTy(t *testing.T) {
	bg := context.Background()
	f, s := ownSvc(nil)
	f.chiDinh("c1", "nv1", "Đại lý A")
	f.chiDinh("c1", "sp1", "Đại lý B")
	f.chiDinh("c1", "da-xoa", "Đại lý C")
	f.users["nv1"].Set("cong_ty_id", "c2")
	for _, ctx := range []context.Context{nvCtx("c2", "nv1"), tenant.With(bg, tenant.Ctx{CongTyID: "c1"}), tenant.With(bg, tenant.Ctx{CongTyID: "c2"})} {
		if got := ownNcc(t, s, ctx); got != "" {
			t.Errorf("%+v: %q, muốn rỗng", tenant.From(ctx), got)
		}
	}
	if m, err := s.OwnSuppliers(bg, []string{"c1", "c2"}); err != nil || len(m) != 0 {
		t.Errorf("OwnSuppliers: %v %v", m, err)
	}
	if _, err := s.SetOwnSuppliers(bg, superA, "c2", "nv1", []string{"Đại lý B"}, false); err != nil {
		t.Fatal(err)
	}
	if m, err := s.OwnSuppliers(bg, []string{"c1", "c2"}); err != nil || !reflect.DeepEqual(m, map[string]map[string][]string{"c2": {"nv1": {"Đại lý B"}}}) {
		t.Errorf("OwnSuppliers sau khi lưu lại: %v %v", m, err)
	}
}

// Không chỉ định (kể cả danh sách rỗng / tên trống): ShareOf như chưa có dòng, không đọc kho công ty chính; cột own_suppliers cũ
// (nha_cung_cap_rieng) không còn được đọc.
func TestShareOfKhongChiDinh(t *testing.T) {
	f, s := ownSvc(omap.Of("brandDefault", "view", "brandLevels", omap.Of("Toto", "hidden"), "spNoi", omap.Of("boc", false)))
	if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("projects", "all")); err != nil {
		t.Fatal(err)
	}
	want, err := s.ShareOf(nvCtx("c1", "nv1"))
	if err != nil || want.OwnNcc != nil || want.OwnBrands != nil {
		t.Fatalf("ShareOf: %+v %v", want, err)
	}
	mine, _ := s.MyDezonShare(nvCtx("c1", "nv1"))
	if ks := mine.Keys(); ks[len(ks)-1] != "ownNccBrands" || js(t, mine.Val("ownNcc")) != "[]" || js(t, mine.Val("ownNccBrands")) != "{}" {
		t.Fatalf("MyDezonShare: %s", js(t, mine))
	}
	f.rows["c1"].Set("nha_cung_cap_rieng", []any{"Đại lý A"})
	for _, names := range [][]string{nil, {" "}} {
		f.chiDinh("c1", "nv1", names...)
		for _, ctx := range []context.Context{nvCtx("c1", "nv1"), tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})} {
			if got, err := s.ShareOf(ctx); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("%q: %+v %v\nmuốn %+v", names, got, err, want)
			}
		}
	}
	if f.nSp != 0 {
		t.Errorf("đọc kho công ty chính %d lần", f.nSp)
	}
}

// Trần ẩn / tắt nơi: sản phẩm của nhà cung cấp được chỉ định có giá ở mọi nơi; cùng thương hiệu của nhà cung cấp khác vẫn theo trần,
// mức thương hiệu không đổi so với lúc chưa chỉ định. Dòng chia_se_dezon có phan_du_an {} (bản server 0102 tạo) = chưa có dòng.
func TestShareOfQuaTran(t *testing.T) {
	f, s := ownSvc(omap.Of("projects", "all", "brandDefault", "hidden", "brandLevels", omap.Of("Toto", "view"),
		"spNoi", omap.Of("sanpham", false, "boc", false)))
	truoc, err := s.ShareOf(nvCtx("c1", "nv1"))
	if err != nil {
		t.Fatal(err)
	}
	f.rows["c1"] = omap.Of("che_do_du_an", "none", "phan_du_an", omap.New(), "muc_mac_dinh", "price")
	f.chiDinh("c1", "nv1", "Đại lý A")
	sh, err := s.ShareOf(nvCtx("c1", "nv1"))
	if err != nil || !sh.SpOff() || !reflect.DeepEqual(sh.OwnNcc, []string{"Đại lý A"}) || !reflect.DeepEqual(sh.OwnBrands, []string{"Dulux", "Jotun"}) {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	wantSp(t, sh, [][4]string{
		{"ncc", "Dulux", "ĐẠI LÝ a", "price"}, {"sanpham", "Jotun", "Đại lý A", "price"}, {"boc", "", " đại lý  a ", "price"},
		{"ncc", "Dulux", "Đại lý B", "hidden"}, {"sanpham", "Dulux", "Đại lý B", "hidden"}, {"boc", "Dulux", "", "hidden"}, {"ncc", "Toto", "Đại lý B", "view"},
	})
	if sh.ProductLevelOf("Dulux", "Đại lý A") != "price" || sh.ProductLevelOf("Dulux", "Đại lý B") != "hidden" {
		t.Error("ProductLevelOf sai")
	}
	bo := *sh
	bo.OwnNcc, bo.OwnBrands = nil, nil
	if !reflect.DeepEqual(&bo, truoc) {
		t.Errorf("mức thương hiệu bị đổi: %+v\nmuốn %+v", &bo, truoc)
	}
}

// OwnBrands: mỗi request không đọc lại kho chính (bộ đệm ownTTL), hết hạn / đổi chỉ định thì đọc lại; nhà cung cấp đã hết sản phẩm -> rỗng.
func TestOwnBrandsBoDem(t *testing.T) {
	f, s := ownSvc(nil)
	f.chiDinh("c1", "nv1", "Đại lý A")
	for i := 0; i < 3; i++ {
		if sh, err := s.ShareOf(nvCtx("c1", "nv1")); err != nil || !sh.OwnBrand("jotun") || !sh.OwnBrand("đại lý a") || sh.OwnBrand("Toto") {
			t.Fatalf("ShareOf: %+v %v", sh, err)
		}
	}
	if f.nSp != 1 {
		t.Fatalf("đọc kho %d lần, muốn 1", f.nSp)
	}
	f.sp["dz"] = f.sp["dz"][3:]
	if _, err := s.SetOwnSuppliers(context.Background(), superA, "c1", "nv1", []string{"Đại lý B"}, false); err != nil {
		t.Fatal(err)
	}
	if sh, _ := s.ShareOf(nvCtx("c1", "nv1")); !reflect.DeepEqual(sh.OwnBrands, []string{"Dulux", "Toto"}) {
		t.Fatalf("sau đổi chỉ định: %+v", sh)
	}
	c := *s.mainNcc.Load()
	c.at = c.at.Add(-ownTTL)
	s.mainNcc.Store(&c)
	f.sp["dz"] = nil
	if sh, err := s.ShareOf(nvCtx("c1", "nv1")); err != nil || len(sh.OwnBrands) != 0 || !sh.OwnProduct("Đại lý B") {
		t.Fatalf("hết hạn: %+v %v", sh, err)
	}
}

// Chỉ định chỉ có hiệu lực khi công ty còn là loại "ncc": đổi loại thì theo đúng trần của loại mới (kể cả chưa nối settings), đổi lại thì
// dùng được ngay; danh sách đã lưu không mất. Đúng cho cả tài khoản lẫn hợp.
func TestShareOfChiDinhTheoLoai(t *testing.T) {
	f, s := ownSvc(nil)
	s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": nil, "xay-dung": omap.Of("brandDefault", "hidden")}})
	f.chiDinh("c1", "nv1", "Đại lý A")
	khongNoi := shareSvc(f)
	for _, c := range []struct {
		loai any
		co   bool
	}{{"ncc", true}, {"xay-dung", false}, {nil, false}, {"ncc", true}} {
		f.companies["c1"].Set("phan_loai", c.loai)
		for i, sv := range []*Service{s, khongNoi} {
			for _, role := range []string{"staff", "super"} {
				sh, err := sv.ShareOf(ownCtx("c1", "nv1", role))
				if err != nil {
					t.Fatal(err)
				}
				if sh.OwnProduct("Đại lý A") != c.co || sh.OwnBrand("Jotun") != c.co || (len(sh.OwnBrands) > 0) != c.co {
					t.Errorf("loại %v, bản %d, %s: %+v", c.loai, i, role, sh)
				}
			}
			mine, err := sv.MyDezonShare(nvCtx("c1", "nv1"))
			if want := map[bool]string{true: `["Đại lý A"]`, false: "[]"}[c.co]; err != nil || js(t, mine.Val("ownNcc")) != want {
				t.Errorf("loại %v, bản %d: ownNcc %s %v", c.loai, i, js(t, mine), err)
			}
		}
		if c.loai == "xay-dung" {
			if sh, _ := s.ShareOf(nvCtx("c1", "nv1")); sh.ProductLevelOf("Dulux", "Đại lý A") != "hidden" || sh.Ncc {
				t.Errorf("vượt trần của loại mới: %+v", sh)
			}
		}
	}
}

func TestMainSuppliers(t *testing.T) {
	f, s := ownSvc(nil)
	got, err := s.MainSuppliers(context.Background())
	want := []contracts.MainSupplier{{Ten: "Đại lý A", SoSp: 3, ThuongHieu: []string{"Dulux", "Jotun"}, SoSpHieu: map[string]int{"Dulux": 2, "Jotun": 1}},
		{Ten: "Đại lý B", SoSp: 2, ThuongHieu: []string{"Dulux", "Toto"}, SoSpHieu: map[string]int{"Dulux": 1, "Toto": 1}},
		{Ten: "Đại lý C", SoSp: 1, ThuongHieu: []string{}, SoSpHieu: map[string]int{}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("MainSuppliers: %+v %v", got, err)
	}
	f.main = ""
	if got, err := s.MainSuppliers(context.Background()); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("chưa có công ty chính: %v %v", got, err)
	}
}

// onlyOwn: chỉ thấy hàng của nhà cung cấp được chỉ định, kể cả khi trần mở; MyDezonShare không kể tên thương hiệu đang ẩn; tài khoản khác,
// công ty khác không thấy theo; xoá chỉ định = xoá dòng, không thấy gì.
func TestSetOwnSuppliersOnlyOwn(t *testing.T) {
	bg := context.Background()
	f, s := ownSvc(omap.Of("projects", "all", "brandDefault", "price", "brandLevels", omap.Of("Toto", "view"),
		"brandNoi", omap.Of("boc", omap.Of("default", "view", "levels", omap.Of("Inax", "price")))))
	if _, err := s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "all")); err != nil {
		t.Fatal(err)
	}
	own, err := s.SetOwnSuppliers(bg, superA, "c1", "nv1", []string{"đại lý c", " ĐẠI LÝ A", "Đại lý a "}, true)
	if err != nil || !reflect.DeepEqual(own, []string{"Đại lý A", "Đại lý C"}) {
		t.Fatalf("SetOwnSuppliers: %v %v", own, err)
	}
	if r, c := f.assign["nv1"], f.rows["c1"]; r.Val("cong_ty_id") != "c1" || r.Val("cap_nhat_boi") != "sa" || c.Val("nguoi_sua") != "sa" ||
		c.Has("nha_cung_cap_rieng") {
		t.Fatalf("dòng lưu: %s, %s", js(t, r), js(t, c))
	}
	sh, err := s.ShareOf(nvCtx("c1", "nv1"))
	if err != nil || sh.Projects != "none" || sh.ProjectDash {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	wantSp(t, sh, [][4]string{{"ncc", "Dulux", "Đại lý A", "price"}, {"sanpham", "Jotun", "Đại lý A", "price"}, {"boc", "", "Đại lý C", "price"},
		{"ncc", "Dulux", "Đại lý B", "hidden"}, {"sanpham", "Toto", "Đại lý B", "hidden"}, {"boc", "Inax", "", "hidden"}})
	mine, err := s.MyDezonShare(nvCtx("c1", "nv1"))
	lv := `{"default":"hidden","levels":{}}`
	if got := js(t, mine); err != nil || got != `{"spNoi":{"sanpham":true,"boc":true},"brandNoi":{"sanpham":`+lv+`,"boc":`+lv+`,"ncc":`+lv+`},"ownNcc":["Đại lý A","Đại lý C"],"ownNccBrands":{}}` {
		t.Fatalf("MyDezonShare: %s %v", got, err)
	}
	if sh, _ := s.ShareOf(nvCtx("c1", "nv2")); sh.ProductLevelOf("Dulux", "Đại lý A") != "hidden" {
		t.Fatalf("tài khoản khác thấy theo: %+v", sh)
	}
	if sh, _ := s.ShareOf(nvCtx("c2", "nvb")); sh.ProductLevelOf("Dulux", "Đại lý B") != "price" || sh.OwnNcc != nil || f.rows["c2"] != nil {
		t.Fatalf("công ty khác bị đổi: %+v", sh)
	}
	if m, err := s.OwnSuppliers(bg, []string{"c1", "c2", ""}); err != nil ||
		!reflect.DeepEqual(m, map[string]map[string][]string{"c1": {"nv1": {"Đại lý A", "Đại lý C"}}}) {
		t.Fatalf("OwnSuppliers: %v %v", m, err)
	}
	if own, err = s.SetOwnSuppliers(bg, superA, "c1", "nv1", nil, false); err != nil || own == nil || len(own) != 0 || len(f.assign) != 0 {
		t.Fatalf("xoá chỉ định: %v %v %v", own, err, f.assign)
	}
	sh, _ = s.ShareOf(nvCtx("c1", "nv1"))
	if sh.ProductLevelOf("Dulux", "Đại lý A") != "hidden" || sh.LevelAtOf("ncc", "Dulux", "Đại lý A") != "hidden" || sh.OwnBrand("Dulux") {
		t.Fatalf("sau khi xoá: %+v", sh)
	}
}

// Không onlyOwn, hoặc onlyOwn mà danh sách rỗng: không tạo, không đổi dòng chia_se_dezon; phần còn lại vẫn đúng trần. PUT dezon-share không
// nhận ownSuppliers và không đụng chỉ định; GET có khoá cuối ownSuppliers.
func TestSetOwnSuppliersKhongDungChiaSe(t *testing.T) {
	bg := context.Background()
	f, s := ownSvc(omap.Of("projects", "all", "brandDefault", "view"))
	truoc, _ := s.ShareOf(nvCtx("c1", "nv1"))
	for _, c := range []struct {
		names []string
		only  bool
	}{{nil, true}, {[]string{"Đại lý A"}, false}} {
		if _, err := s.SetOwnSuppliers(bg, superA, "c1", "nv1", c.names, c.only); err != nil || f.rows["c1"] != nil {
			t.Fatalf("%v: %v, dòng %v", c, err, f.rows["c1"])
		}
	}
	sh, err := s.ShareOf(nvCtx("c1", "nv1"))
	if err != nil || !sh.OwnProduct("Đại lý A") {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	bo := *sh
	bo.OwnNcc, bo.OwnBrands = nil, nil
	if !reflect.DeepEqual(&bo, truoc) {
		t.Errorf("phần còn lại bị đổi: %+v\nmuốn %+v", &bo, truoc)
	}
	out, err := s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "none", "ownSuppliers", []any{"Đại lý B"}))
	if err != nil || out.Has("ownSuppliers") {
		t.Fatalf("PUT: %v %v", out, err)
	}
	dong := js(t, f.rows["c1"])
	if _, err := s.SetOwnSuppliers(bg, superA, "c1", "nv2", []string{"Đại lý B"}, false); err != nil || js(t, f.rows["c1"]) != dong {
		t.Fatalf("dòng chia sẻ bị đổi: %v %s", err, js(t, f.rows["c1"]))
	}
	g, err := s.DezonShare(bg, "c1")
	if err != nil || g.Keys()[len(g.Keys())-1] != "ownSuppliers" || js(t, g.Val("ownSuppliers")) != `["Đại lý A","Đại lý B"]` ||
		js(t, g.Val("share")) != js(t, out) {
		t.Fatalf("GET: %s %v", js(t, g), err)
	}
}

// Danh sách chọn của GET / PUT /users/:id/brand-access: thương hiệu của kho Dezon chỉ gồm tên tài khoản đó được thấy (ở nơi nào đó) hoặc
// của nhà cung cấp được chỉ định cho chính tài khoản; theo TÀI KHOẢN đích, không theo phiên.
func TestBrandOptionsAnTheoChiaSe(t *testing.T) {
	f, s := ownSvc(omap.Of("brandDefault", "hidden", "brandLevels", omap.Of("Toto", "view")))
	f.companies["c2"].Set("phan_loai", nil)
	b := newBrandFake(f.fakeRepo)
	b.names = map[string][]string{"dz": f.names["dz"], "c1": {"Riêng C1", "Inax riêng"}, "c2": {"Riêng C2"}}
	b.shared = map[string]string{"c1": "dz", "c2": "dz"}
	s.brands = b
	opts := func(uid string) string {
		t.Helper()
		// phiên của super đang xem công ty khác
		o, err := s.brandOut(ownCtx("dz", "s1", "super"), f.users[uid])
		if err != nil {
			t.Fatal(err)
		}
		return js(t, o.Val("options"))
	}
	if got := opts("nv1"); got != `["","Inax riêng","Riêng C1","Toto"]` {
		t.Errorf("nv1: %s", got)
	}
	if got := opts("nvb"); got != `["","Dulux","Inax","Jotun","Riêng C2","Toto"]` {
		t.Errorf("nvb (không trần): %s", got)
	}
	if _, err := s.SetOwnSuppliers(context.Background(), superA, "c1", "nv1", []string{"Đại lý A"}, true); err != nil {
		t.Fatal(err)
	}
	for uid, want := range map[string]string{"nv1": `["","Dulux","Inax riêng","Jotun","Riêng C1"]`, "nv2": `["","Inax riêng","Riêng C1"]`,
		"sp1": `["","Dulux","Inax riêng","Jotun","Riêng C1"]`} {
		if got := opts(uid); got != want {
			t.Errorf("%s sau chỉ định: %s, muốn %s", uid, got, want)
		}
	}
}

func TestSetOwnSuppliersKiem(t *testing.T) {
	bg := context.Background()
	f, s := ownSvc(nil)
	many := make([]string, ownMax+1)
	for i := range many {
		many[i] = fmt.Sprintf("NCC %d", i)
	}
	a := []string{"Đại lý A"}
	for _, c := range []struct {
		ct, uid string
		names   []string
		st      int
		msg     string
	}{
		{"c1", "nv1", []string{"Đại lý A", " "}, 400, msgOwnBlank},
		{"c1", "nv1", []string{"Đại lý A", "Dulux"}, 400, msgOwnUnknown + "Dulux"},
		{"c1", "nv1", many, 400, msgOwnTooMany},
		{"dz", "nv1", a, 400, msgShareMain},
		{"khong-co", "nv1", a, 404, msgNoCompany},
		{"c1", "nvb", a, 404, msgNoUser}, // tài khoản công ty khác
		{"c1", "nvb", nil, 404, msgNoUser},
		{"c1", "khong-co", a, 404, msgNoUser},
		{"c1", "", a, 404, msgNoUser},
		{"c1", "sp1", a, 404, msgNoUser},
		{"c1", "mod", a, 404, msgNoUser},
	} {
		if _, err := s.SetOwnSuppliers(bg, superA, c.ct, c.uid, c.names, true); status(err) != c.st || err.Error() != c.msg {
			t.Errorf("%s/%s %d tên: %v, muốn %d %s", c.ct, c.uid, len(c.names), err, c.st, c.msg)
		}
	}
	for _, x := range []*actor.Actor{nil, staffA, adminA} {
		if _, err := s.SetOwnSuppliers(bg, x, "c1", "nv1", a, true); status(err) != 403 {
			t.Errorf("không phải super: %v", err)
		}
	}
	if len(f.rows)+len(f.assign) != 0 {
		t.Errorf("lỗi mà vẫn lưu: %v %v", f.rows, f.assign)
	}
	f.main = ""
	if _, err := s.SetOwnSuppliers(bg, superA, "c1", "nv1", a, true); status(err) != 400 || err.Error() != msgShareNoMain {
		t.Errorf("chưa có công ty chính: %v", err)
	}
}

// Database chưa migrate 0104: đọc = chưa chỉ định ai; lưu / xoá báo đúng migration, không ghi cấu hình chia sẻ. Lỗi khác thì trả lên.
func TestChiDinhChuaMigrate(t *testing.T) {
	bg := context.Background()
	for _, code := range []string{"PGRST205", "42P01"} {
		f, s := ownSvc(nil)
		f.chiDinh("c1", "nv1", "Đại lý A")
		f.assignErr = &database.Error{Msg: "thiếu bảng", Code: code, Status: 404}
		if a, h := ownNcc(t, s, nvCtx("c1", "nv1")), ownNcc(t, s, ownCtx("c1", "s1", "super")); a+h != "" {
			t.Errorf("%s: đọc = %q %q", code, a, h)
		}
		if m, err := s.OwnSuppliers(bg, []string{"c1"}); err != nil || m == nil || len(m) != 0 {
			t.Errorf("%s: OwnSuppliers = %v %v", code, m, err)
		}
		if g, err := s.DezonShare(bg, "c1"); err != nil || js(t, g.Val("ownSuppliers")) != "[]" {
			t.Errorf("%s: GET = %v %v", code, g, err)
		}
		for _, names := range [][]string{{"Đại lý A"}, nil} {
			if _, err := s.SetOwnSuppliers(bg, superA, "c1", "nv1", names, true); err == nil || !strings.HasPrefix(err.Error(), msgAssignMig) {
				t.Errorf("%s: lưu %v = %v", code, names, err)
			}
		}
		if len(f.rows) != 0 {
			t.Errorf("%s: vẫn ghi cấu hình chia sẻ: %v", code, f.rows)
		}
	}
	f, s := ownSvc(nil)
	f.assignErr = errors.New("db hỏng")
	if _, err := s.ShareOf(nvCtx("c1", "nv1")); err == nil {
		t.Error("lỗi database khi đọc phải trả lên")
	}
	if _, err := s.SetOwnSuppliers(bg, superA, "c1", "nv1", []string{"Đại lý A"}, false); err == nil || strings.HasPrefix(err.Error(), msgAssignMig) {
		t.Errorf("lỗi database khi lưu: %v", err)
	}
}
