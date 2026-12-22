package projects

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// coRepo: kho giả theo công ty của ctx (tenant.TenantID): dự án / dữ liệu rời của từng công ty; lệnh khác về fakeRepo chung.
type coRepo struct {
	*fakeRepo
	projs map[string][]*omap.Map // công ty -> dòng du_an
	data  map[string][]*omap.Map // công ty -> dòng {ma_da, khoa, gia_tri}
}

func (r coRepo) co(ctx context.Context) string { return jsval.Str(tenant.TenantID(ctx)) }

func (r coRepo) ListProjects(ctx context.Context) ([]*omap.Map, error) {
	return r.projs[r.co(ctx)], nil
}

func (r coRepo) FindProject(ctx context.Context, maDA any) ([]*omap.Map, error) {
	for _, p := range r.projs[r.co(ctx)] {
		if jsval.S(p.Val("ma_da")) == jsval.S(maDA) {
			return []*omap.Map{p}, nil
		}
	}
	return nil, nil
}

func (r coRepo) ListProjDataKV(ctx context.Context, maDA string) ([]*omap.Map, error) {
	var out []*omap.Map
	for _, d := range r.data[r.co(ctx)] {
		if jsval.S(d.Val("ma_da")) == maDA {
			out = append(out, d)
		}
	}
	return out, nil
}

type fakeShareReader struct{ sh *contracts.DezonShare }

func (f fakeShareReader) ShareOf(context.Context) (*contracts.DezonShare, error) { return f.sh, nil }

func zzShare(mode string, codes ...string) *contracts.DezonShare {
	return &contracts.DezonShare{MainID: "A", Projects: mode, ProjectCodes: codes, BrandDefault: "price",
		Parts: map[string]bool{"gia": true, "von": false, "khach": false, "boc": true, "anh": true, "taiLieu": true}}
}

func zzProj(ma, ten string) *omap.Map {
	return omap.Of("ma_da", ma, "ten_du_an", ten, "khach_hang", "Ông Khách", "sdt", "0909", "dia_chi", "Hà Nội", "trang_thai", "Đang làm")
}

func zzShareSvc(sh *contracts.DezonShare) (*Service, context.Context, *actor.Actor) {
	r := coRepo{fakeRepo: &fakeRepo{},
		projs: map[string][]*omap.Map{
			"A": {zzProj("DZ1", "ZZ Dezon 1"), zzProj("DZ2", "ZZ Dezon 2"), zzProj("BB1", "ZZ Dezon trùng mã")},
			"B": {zzProj("BB1", "ZZ của B")},
			"C": {zzProj("CC1", "ZZ của C")},
		},
		data: map[string][]*omap.Map{"A": {
			omap.Of("ma_da", "DZ1", "khoa", "anhDuAn", "gia_tri", []any{"https://x/1.jpg"}),
			omap.Of("ma_da", "DZ1", "khoa", "boqFiles", "gia_tri", []any{omap.Of("url", "https://x/boq.xlsx")}),
			omap.Of("ma_da", "DZ1", "khoa", "phanTho", "gia_tri", []any{omap.Of("mode", "item", "items",
				[]any{omap.Of("ten", "Xây", "kl", 2.0, "dg", 100.0, "dgnt", 70.0, "giaNCC", 60.0)})}),
			omap.Of("ma_da", "DZ1", "khoa", "cpCfg", "gia_tri", omap.Of("minBien", 10.0, "khac", 1.0)),
			omap.Of("ma_da", "DZ1", "khoa", "bgHist", "gia_tri", []any{omap.Of("at", "x")}),
			omap.Of("ma_da", "DZ1", "khoa", "mhPay", "gia_tri", omap.Of("NCC", 1.0)),
		}},
	}
	s := New(Deps{Repo: r, Lines: &stubLines{lines: []any{}}, Catalog: &stubCatalog{}, Share: fakeShareReader{sh: sh}})
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "admin", CongTyID: "B"})
	return s, ctx, &actor.Actor{U: "zz_b", R: "admin", CT: "B"}
}

func codesOf(list []any) []string {
	var out []string
	for _, p := range list {
		out = append(out, jsval.S(jsval.Get(p, "maDA")))
	}
	return out
}

func TestShareNoneOnlyOwn(t *testing.T) {
	s, ctx, a := zzShareSvc(zzShare("none"))
	list, err := s.GetProjectsFor(ctx, a)
	if err != nil || strings.Join(codesOf(list), ",") != "BB1" {
		t.Fatalf("không chia sẻ: chỉ dự án của mình, có %v %v", codesOf(list), err)
	}
	if _, _, ok, _ := s.SharedProject(ctx, a, "DZ1"); ok {
		t.Fatal("không chia sẻ mà mở được dự án Dezon")
	}
	d, _ := s.GetProjDataFor(ctx, a, "DZ1")
	if d.Has("anhDuAn") || d.Has("phanTho") {
		t.Fatalf("không chia sẻ mà đọc được dữ liệu Dezon: %v", d)
	}
}

// hienBangDK: theo ProjectDash của chia sẻ, mặc định false (dự án Dezon chỉ ở Danh sách dự án); dự án của mình không có khoá này.
func TestShareHienBangDK(t *testing.T) {
	for _, bat := range []bool{false, true} {
		cfg := zzShare("selected", "DZ1")
		cfg.ProjectDash = bat
		s, ctx, a := zzShareSvc(cfg)
		list, err := s.GetProjectsFor(ctx, a)
		if err != nil || len(list) != 2 {
			t.Fatalf("danh sách: %v %v", codesOf(list), err)
		}
		if own := jsval.AsMap(list[0]); own.Has("hienBangDK") {
			t.Fatalf("dự án của mình có hienBangDK: %v", own.Keys())
		}
		if got := jsval.AsMap(list[1]).Val("hienBangDK"); got != bat {
			t.Fatalf("ProjectDash %v: hienBangDK = %v", bat, got)
		}
	}
}

func TestShareSelectedList(t *testing.T) {
	s, ctx, a := zzShareSvc(zzShare("selected", "DZ1", "BB1", "CC1"))
	list, err := s.GetProjectsFor(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	// BB1: dự án của B thắng (không lặp); CC1: dự án của công ty khác công ty chính -> không có; DZ2 không được chọn
	if got := strings.Join(codesOf(list), ","); got != "BB1,DZ1" {
		t.Fatalf("danh sách = %s", got)
	}
	own, sh := jsval.AsMap(list[0]), jsval.AsMap(list[1])
	if own.Has("dungChung") || jsval.S(own.Val("khachHang")) != "Ông Khách" {
		t.Fatalf("dự án của mình bị đổi: %v", own)
	}
	keys := sh.Keys()
	if strings.Join(keys[len(keys)-3:], ",") != "dungChung,phanChiaSe,hienBangDK" || sh.Val("dungChung") != true {
		t.Fatalf("khoá cuối của dự án chia sẻ: %v", keys)
	}
	for _, k := range shareKhach {
		if sh.Val(k) != "" {
			t.Fatalf("không chia sẻ khách mà còn %s = %v", k, sh.Val(k))
		}
	}
	if pc := jsval.AsMap(sh.Val("phanChiaSe")); strings.Join(pc.Keys(), ",") != "gia,von,khach,boc,anh,taiLieu" || pc.Val("von") != false ||
		pc.Val("gia") != true {
		t.Fatalf("phanChiaSe = %v", pc)
	}
	for ma, want := range map[string]bool{"DZ1": true, "DZ2": false, "BB1": false, "CC1": false} {
		if _, _, ok, err := s.SharedProject(ctx, a, ma); err != nil || ok != want {
			t.Fatalf("SharedProject(%s) = %v %v", ma, ok, err)
		}
	}
	ctx2, _, _, _ := s.SharedProject(ctx, a, "DZ1")
	if c := tenant.From(ctx2); c.CongTyID != "A" || c.ViewAs != "A" || c.Role == "super" {
		t.Fatalf("ngữ cảnh đọc: %+v", c)
	}
	out, err := s.BootstrapFor(ctx, a, "")
	if err != nil || strings.Join(codesOf(jsval.AsArray(out.Val("projects"))), ",") != "BB1,DZ1" {
		t.Fatalf("bootstrap: %v %v", out, err)
	}
}

func TestShareSuperViewAsNotSuper(t *testing.T) {
	s, _, a := zzShareSvc(zzShare("all"))
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "s1", Role: "super", CongTyID: "Z", ViewAs: "B"})
	ctx2, _, ok, err := s.SharedProject(ctx, a, "DZ2")
	if err != nil || !ok || tenant.IsSuper(ctx2) || tenant.TenantID(ctx2) != "A" {
		t.Fatalf("super xem như B: %v %v %+v", ok, err, tenant.From(ctx2))
	}
}

func TestShareWritesForbidden(t *testing.T) {
	s, ctx, a := zzShareSvc(zzShare("all"))
	check := func(name string, err error) {
		t.Helper()
		if err == nil || err.Error() != contracts.MsgDezonShareRO {
			t.Fatalf("%s: lỗi = %v", name, err)
		}
	}
	_, err := s.UpdateProjectFor(ctx, a, "DZ1", omap.Of("ten", "x"))
	check("sửa", err)
	_, err = s.DeleteProjectFor(ctx, a, "DZ1")
	check("xoá", err)
	_, err = s.DuplicateProjectFor(ctx, a, "DZ1", nil)
	check("nhân bản", err)
	_, err = s.SetProjDataFor(ctx, a, "DZ1", "anhDuAn", []any{})
	check("ghi dữ liệu", err)
	_, err = s.RequestProjectEdit(ctx, a, "DZ1", omap.Of("ten", "x"), "")
	check("yêu cầu sửa", err)
	if _, err := s.SetProjDataFor(ctx, a, "__cty", "bgTuy", omap.New()); err != nil {
		t.Fatalf("cài đặt công ty vẫn ghi được: %v", err)
	}
}

func TestShareProjDataParts(t *testing.T) {
	sh := zzShare("selected", "DZ1")
	s, ctx, a := zzShareSvc(sh)
	d, err := s.GetProjDataFor(ctx, a, "DZ1")
	if err != nil {
		t.Fatal(err)
	}
	if d.Has("mhPay") || !d.Has("anhDuAn") || !d.Has("boqFiles") || !d.Has("bgHist") {
		t.Fatalf("khoá theo phần: %v", d.Keys())
	}
	it := jsval.AsMap(jsval.AsArray(jsval.Get(jsval.AsArray(d.Val("phanTho"))[0], "items"))[0])
	if it.Val("dgnt") != 0.0 || it.Val("giaNCC") != 0.0 || it.Val("dg") != 100.0 {
		t.Fatalf("không chia sẻ giá vốn: %v", it)
	}
	if jsval.AsMap(d.Val("cpCfg")).Has("minBien") {
		t.Fatal("cpCfg còn biên")
	}
	an := jsval.AsArray(d.Val(anKey))
	for _, g := range []string{"von", "giaNCC", "pt"} {
		if !claimedGroup(an, g) {
			t.Fatalf("_an thiếu %s: %v", g, an)
		}
	}
	// không chia sẻ giá bán, ảnh, bảng bóc tách
	sh.Parts = map[string]bool{"gia": false, "von": true, "boc": true, "anh": false, "taiLieu": true}
	d, _ = s.GetProjDataFor(ctx, a, "DZ1")
	it = jsval.AsMap(jsval.AsArray(jsval.Get(jsval.AsArray(d.Val("phanTho"))[0], "items"))[0])
	if d.Has("bgHist") || d.Has("anhDuAn") || it.Val("dg") != 0.0 || it.Val("dgnt") != 70.0 || !claimedGroup(d.Val(anKey), "ban") {
		t.Fatalf("không chia sẻ giá bán / ảnh: %v %v", d, it)
	}
	sh.Parts = map[string]bool{"gia": true, "von": true, "boc": false, "anh": true, "taiLieu": false}
	d, _ = s.GetProjDataFor(ctx, a, "DZ1")
	if d.Has("phanTho") || d.Has("cpCfg") || d.Has("bgHist") || d.Has("boqFiles") || !d.Has("anhDuAn") {
		t.Fatalf("không chia sẻ bóc tách / tài liệu: %v", d.Keys())
	}
}

// Người xem không thấy dự án được chia sẻ trong danh sách (mức mặc định "Ẩn" theo thương hiệu, hoặc không có quyền xem tab Dự án /
// Danh sách dự án) cũng không mở được dự án đó khi gõ thẳng mã: SharedProject = không chia sẻ, dữ liệu rời không có khoá Dezon.
func TestShareOpenNeedsListAccess(t *testing.T) {
	for _, c := range []struct {
		ten string
		acc contracts.AccessChecker
		see bool
	}{
		{"đủ quyền", itemAccess{tabs: "*"}, true},
		{"chỉ tab Bóc tách", itemAccess{tabs: "boc"}, false},
		{"mặc định Ẩn theo thương hiệu", statAccess{itemAccess: itemAccess{tabs: "*"}, rules: coCo{statHider{fakeNcc{viewer: "zz_b"}}, true}}, false},
	} {
		s, ctx, a := zzShareSvc(zzShare("all"))
		s.access = c.acc
		list, err := s.GetProjectsFor(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		inList := strings.Contains(","+strings.Join(codesOf(list), ",")+",", ",DZ1,")
		_, _, ok, err := s.SharedProject(ctx, a, "DZ1")
		if err != nil || ok != c.see || inList != c.see {
			t.Fatalf("%s: mở = %v, trong danh sách = %v, %v", c.ten, ok, inList, err)
		}
		d, err := s.GetProjDataFor(ctx, a, "DZ1")
		if err != nil {
			t.Fatal(err)
		}
		if d.Has("anhDuAn") != c.see {
			t.Fatalf("%s: dữ liệu rời Dezon = %v", c.ten, d.Keys())
		}
	}
}

// Không chia sẻ giá bán: Phần thô đặt 0 và ghi khoá bị ẩn vào "_an" để giao diện để trống (không hiện 0 giả).
func TestStripPTBanDanhDauAn(t *testing.T) {
	it := omap.Of("n", "Xây tường", "dg", 100.0, "ckKH", 5.0, "mkPct", 10.0, "lnPct", 3.0, "_an", []any{"dg"})
	sec := omap.Of("mode", "area", "up", 50.0, "items", []any{it})
	out := jsval.AsArray(stripPTBan([]any{sec}))
	s := out[0].(*omap.Map)
	if jsval.ToNumber(s.Val("up")) != 0 || len(jsval.AsArray(s.Val("_an"))) != 1 {
		t.Fatalf("hạng mục: %v", s)
	}
	o := jsval.AsArray(s.Val("items"))[0].(*omap.Map)
	got, _ := omap.MarshalString(o.Val("_an"))
	if got != `["dg","ckKH","mkPct","lnPct"]` || jsval.ToNumber(o.Val("dg")) != 0 {
		t.Fatalf("dòng: _an=%s dg=%v", got, o.Val("dg"))
	}
	if jsval.ToNumber(it.Val("dg")) != 100 { // không sửa bản gốc
		t.Fatalf("sửa bản gốc: %v", it)
	}
}
