package projects

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// fakeOwner: luật theo chủ giả: deny[chủ] = các mục (tab sanpham) bị bỏ xem. owner là khoá chủ (username hoặc
// contracts.OwnerKey của sản phẩm): luật theo người tạo chỉ xét phần username.
type fakeOwner struct{ deny map[string]string }

func (f fakeOwner) Denied(tab, owner, item, _ string) bool {
	return tab == "sanpham" && inList(f.deny[strings.ToLower(contracts.OwnerUser(owner))], item)
}
func (f fakeOwner) Has(owner string) bool {
	return f.deny[strings.ToLower(contracts.OwnerUser(owner))] != ""
}

// ownAccess: itemAccess + contracts.OwnerChecker giả.
type ownAccess struct {
	itemAccess
	rules contracts.OwnerRules
	err   error
}

func (o ownAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return o.rules, o.err
}

type owWorks struct{ list []any }

func (w owWorks) CtList(context.Context) ([]any, error) { return w.list, nil }

// owCatalog: VisibleProductsErr giả: sản phẩm do b tạo bị ẩn nhóm + giá.
type owCatalog struct {
	stubCatalog
	err error
}

func (c *owCatalog) VisibleProductsErr(_ context.Context, _ *actor.Actor, list []*omap.Map) ([]*omap.Map, error) {
	if c.err != nil {
		return nil, c.err
	}
	out := make([]*omap.Map, len(list))
	for i, p := range list {
		out[i] = p
		if p.Val("nguoiTao") == "b" {
			out[i] = p.Clone().Set("nhom", "").Set("giaBanLe", 0.0).Set("_an", []any{"nhom", "giaBanLe"})
		}
	}
	return out, nil
}

// b: bỏ xem Giá bán lẻ (sản phẩm) + Đơn giá nhà thầu (công tác); d: bỏ xem Đơn giá (công tác); c: không có luật.
var owRules = fakeOwner{deny: map[string]string{"b": "gia_ban_le ptDgnt", "d": "ptDg"}}

func owAcc() ownAccess { return ownAccess{itemAccess: itemAccess{tabs: "*"}, rules: owRules} }

func owProducts(t *testing.T) []any {
	return jsval.AsArray(mustDecode(t, `[{"recordId":"p1","ma":"M1","ten":"Đèn","nhom":"A","giaBanLe":2000,"nguoiTao":"b"},`+
		`{"recordId":"p2","ma":"M2","ten":"Quạt","nhom":"B","giaBanLe":900,"nguoiTao":"c"},`+
		`{"recordId":"p3","ma":"MX","ten":"X1","nhom":"B","nguoiTao":"b"},{"recordId":"p4","ma":"MX","ten":"X2","nhom":"B","nguoiTao":"c"}]`))
}

func owWorkItems(t *testing.T) owWorks {
	return owWorks{jsval.AsArray(mustDecode(t, `[{"ten":"Xây","dvt":"m2","nguoiTao":"b","dg":100,"dgnt":60,"giaNCC":70,"ckNT":10},`+
		`{"ten":"Trát","dvt":"m2","nguoiTao":"c","dg":50,"dgnt":30},`+
		`{"maSP":"CT9","ten":"Ốp lát","dvt":"m2","nguoiTao":"d","dg":90,"dgnt":45,"ckKH":3},`+
		`{"ten":"Đổ bê tông","dvt":"m3","nguoiTao":"b","dg":900,"dgnt":700,"giaNCC":800,"ckNT":12.5}]`))}
}

const (
	// L1: sản phẩm b (theo spId); L2: c; L3: mã MX của cả b và c, không trùng hẳn sản phẩm nào (mơ hồ -> đóng); L4: không rõ nguồn
	owLines = `[{"lineId":"1","nhom":"3.2","maSP":"M1","ten":"Đèn","soLuong":2,"donGiaVon":1000,"chietKhau":30,"lnPct":10,"donGiaBan":1500,` +
		`"extra":{"spId":"p1","dxGiam":4}},{"lineId":"2","nhom":"3.2","maSP":"M2","ten":"Quạt","soLuong":1,"donGiaVon":500,"donGiaBan":800},` +
		`{"lineId":"3","nhom":"3.3","maSP":"MX","ten":"Khác","soLuong":1,"donGiaVon":300,"donGiaBan":400},` +
		`{"lineId":"4","nhom":"3.3","maSP":"ZZ","soLuong":1,"donGiaBan":99}]`
	owCover = `[{"stt":"3","hangMuc":"Hoàn thiện","chiPhi":0},{"stt":"3.2","chiPhi":3800},{"stt":"3.3","chiPhi":499}]`
	// Xây: công tác b (ẩn giá nhà thầu); Trát: c; Ốp: công tác d theo maSP (ẩn đơn giá)
	owPT = `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","kl":2,"dg":100,"dgnt":60,"lnPct":40,"giaNCC":70,"ckNT":10,"mkPct":66.67,` +
		`"ckKH":5},{"n":"Trát","dvt":"m2","kl":1,"dg":50,"dgnt":30},{"n":"Ốp","dvt":"m2","maSP":"CT9","kl":1,"dg":90,"dgnt":45}]}]`
)

// owSnap: bản chụp đầy đủ (Phần thô có số tự tính như ptSecTotals).
func owSnap(t *testing.T) *omap.Map {
	pt := mustDecode(t, owPT)
	for _, r := range ptRows(jsval.AsArray(pt)) {
		r.it.Set("_kl", r.it.Val("kl"))
		ptTotals(r.it)
	}
	return omap.Of("lines", mustDecode(t, owLines), "cover", mustDecode(t, owCover), "opt", omap.New(), "nodes", []any{}, "pt", pt,
		"proj", omap.Of("vat", 8.0), "gd", nil)
}

func owEntry(t *testing.T, ver float64, sn *omap.Map) *omap.Map {
	key, err := snapKey(sn)
	if err != nil {
		t.Fatal(err)
	}
	return omap.Of("ver", ver, "at", "t"+jsval.NumberToString(ver), "key", key, "snap", sn)
}

func owSvc(t *testing.T, acc contracts.AccessChecker) (*Service, *fakeRepo) {
	t.Helper()
	kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{kv("bgHist", []any{owEntry(t, 1, owSnap(t))}), kv("phanTho", mustDecode(t, owPT))},
		"FindProjData", []any{omap.Of("ma_da", "DA")})}
	return New(Deps{Repo: f, Lines: &stubLines{lines: jsval.AsArray(mustDecode(t, owLines))}, Catalog: &stubCatalog{products: owProducts(t)},
		WorkItems: owWorkItems(t), Access: acc}), f
}

func TestOwnerBootstrap(t *testing.T) {
	lines := []any{omap.Of("lineId", "1", "donGiaVon", 7.0)}
	run := func(acc ownAccess, cat *owCatalog) (*omap.Map, error) {
		cat.products = owProducts(t)
		s := New(Deps{Repo: &fakeRepo{}, Catalog: cat, Lines: &viewLines{stubLines{lines: lines}}, Access: acc})
		return s.BootstrapFor(context.Background(), kdStaff(), "DA")
	}
	// chỉ có luật theo người tạo: danh mục + dòng vẫn qua phần lọc, nhóm dựng lại từ danh mục đã cắt
	r, err := run(owAcc(), &owCatalog{})
	if err != nil {
		t.Fatal(err)
	}
	j := mustJSON(t, r)
	for _, want := range []string{`{"recordId":"p1","ma":"M1","ten":"Đèn","nhom":"","giaBanLe":0,"nguoiTao":"b","_an":["nhom","giaBanLe"]}`,
		`"giaBanLe":900`, `"lines":[{"lineId":"1","donGiaVon":0}]`, `"catSheets":["B"]`} {
		if !strings.Contains(j, want) {
			t.Errorf("thiếu %s\n%s", want, j)
		}
	}
	// không có luật nào: y như cũ
	if r, err := run(ownAccess{itemAccess: itemAccess{tabs: "*"}}, &owCatalog{}); err != nil ||
		!strings.Contains(mustJSON(t, r), `"giaBanLe":2000`) || !strings.Contains(mustJSON(t, r), `"donGiaVon":7`) {
		t.Errorf("không có luật phải giữ nguyên: %v", err)
	}
	// lỗi đọc luật / lỗi lọc danh mục: báo lỗi, không trả số
	if _, err := run(ownAccess{itemAccess: itemAccess{tabs: "*"}, err: errors.New("hỏng")}, &owCatalog{}); err == nil {
		t.Error("lỗi đọc luật phải báo lỗi")
	}
	if _, err := run(owAcc(), &owCatalog{err: errors.New("hỏng")}); err == nil {
		t.Error("lỗi lọc danh mục phải báo lỗi")
	}
}

func owPTItem(t *testing.T, v any, n string) *omap.Map {
	t.Helper()
	for _, r := range ptRows(jsval.AsArray(v)) {
		if r.n == n {
			return r.it
		}
	}
	t.Fatalf("không thấy dòng %s", n)
	return nil
}

func TestOwnerBlobRead(t *testing.T) {
	s, _ := owSvc(t, owAcc())
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, r.Val(anKey)); got != `["chu"]` {
		t.Errorf("_an = %s", got)
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	sn := jsval.AsMap(e.Val("snap"))
	ls := jsval.AsArray(sn.Val("lines"))
	for i, want := range []string{
		`{"lineId":"1","nhom":"3.2","maSP":"M1","ten":"Đèn","soLuong":2,"donGiaVon":0,"chietKhau":0,"lnPct":0,"donGiaBan":0,"extra":{"spId":"p1"}}`,
		`{"lineId":"2","nhom":"3.2","maSP":"M2","ten":"Quạt","soLuong":1,"donGiaVon":500,"donGiaBan":800}`,
		`{"lineId":"3","nhom":"3.3","maSP":"MX","ten":"Khác","soLuong":1,"donGiaVon":0,"donGiaBan":0}`,
		`{"lineId":"4","nhom":"3.3","maSP":"ZZ","soLuong":1,"donGiaBan":99}`,
	} {
		if got := mustJSON(t, ls[i]); got != want {
			t.Errorf("dòng %d: %s", i+1, got)
		}
	}
	if got := mustJSON(t, sn.Val("cover")); got != `[{"stt":"3","hangMuc":"Hoàn thiện","chiPhi":0},{"stt":"3.2","chiPhi":800},{"stt":"3.3","chiPhi":99}]` {
		t.Errorf("tờ bìa: %s", got)
	}
	if k, _ := snapKey(sn); k != e.Val("key") {
		t.Errorf("key lệch bản chụp:\n%s\n%s", k, e.Val("key"))
	}
	for _, pt := range []any{r.Val("phanTho"), sn.Val("pt")} {
		xay, trat, op := owPTItem(t, pt, "Xây"), owPTItem(t, pt, "Trát"), owPTItem(t, pt, "Ốp")
		for k, want := range map[string]any{"dgnt": 0.0, "giaNCC": 0.0, "ckNT": 0.0, "mkPct": 0.0, "lnPct": 0.0, "dg": 100.0, "ckKH": 5.0} {
			if got := xay.Val(k); got != want {
				t.Errorf("Xây %s = %v", k, got)
			}
		}
		if got := mustJSON(t, xay.Val("_an")); got != `["dgnt","giaNCC","ckNT","mkPct","lnPct"]` || xay.Keys()[len(xay.Keys())-1] != "_an" {
			t.Errorf("Xây _an = %s", got)
		}
		if xay.Has("_ttCost") || (xay.Has("_ttnt") && xay.Val("_ttnt") != 0.0) {
			t.Errorf("Xây lộ thành tiền nhà thầu: %s", mustJSON(t, xay))
		}
		if trat.Has("_an") || trat.Val("dgnt") != 30.0 {
			t.Errorf("Trát không bị ẩn: %s", mustJSON(t, trat))
		}
		if op.Val("dg") != 0.0 || op.Val("dgnt") != 45.0 || mustJSON(t, op.Val("_an")) != `["dg","mkPct","ckKH","lnPct"]` {
			t.Errorf("Ốp: %s", mustJSON(t, op))
		}
	}
	// lỗi đọc luật: báo lỗi
	s, _ = owSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}, err: errors.New("hỏng")})
	if _, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err == nil {
		t.Error("lỗi đọc luật phải báo lỗi")
	}
	// không có luật: không thêm _an, không đọc danh mục
	s, _ = owSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}})
	if r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err != nil || r.Has(anKey) || s.catalog.(*stubCatalog).calls.Load() != 0 {
		t.Errorf("không có luật phải giữ nguyên: %v", err)
	}
}

func TestOwnerWriteHist(t *testing.T) {
	// bản chụp mới chụp từ giao diện người bị ẩn (= bản cắt) -> lưu bản đầy đủ, key = key của bản đầy đủ
	full := owEntry(t, 2, owSnap(t))
	s, f := owSvc(t, owAcc())
	ow, err := s.chuOf(kdCtx(), kdStaff(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := ow.load(kdCtx(), s, true, true); err != nil {
		t.Fatal(err)
	}
	cut := jsval.AsArray(ow.hist([]any{full}))
	if jsval.AsMap(cut[0]).Val("key") == full.Val("key") {
		t.Fatal("bản cắt phải khác bản đầy đủ")
	}
	got, err := isSet(t, s, f, "bgHist", []any{owEntry(t, 1, owSnap(t)), cut[0]}, []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	saved := jsval.AsMap(jsval.AsArray(mustDecode(t, got))[1])
	if saved.Val("key") != full.Val("key") {
		t.Errorf("bản lưu phải đủ giá:\n%s\n%s", saved.Val("key"), full.Val("key"))
	}
	if strings.Contains(got, `"_an"`) {
		t.Errorf("không lưu _an: %s", got)
	}
	// lỗi đọc luật: từ chối, không ghi
	s, f = owSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}, err: errors.New("hỏng")})
	if got, err := isSet(t, s, f, "bgHist", []any{cut[0]}); err == nil || got != "" {
		t.Errorf("lỗi đọc luật phải từ chối: %s %v", got, err)
	}
}

func TestOwnerWritePT(t *testing.T) {
	cutPT := func(t *testing.T, s *Service) []any {
		ow, err := s.chuOf(kdCtx(), kdStaff(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := ow.load(kdCtx(), s, false, true); err != nil {
			t.Fatal(err)
		}
		return jsval.AsArray(ow.pt(mustDecode(t, owPT)))
	}
	s, f := owSvc(t, owAcc())
	in := cutPT(t, s)
	owPTItem(t, in, "Xây").Set("kl", 3.0).Set("dg", 120.0)
	// dòng mới: giá bị ẩn được giao diện bỏ (ptMakeItem_), máy chủ điền theo công tác nguồn
	in = append(in, omap.Of("t", "B", "mode", "item", "items", []any{
		omap.Of("n", "Đổ bê tông", "dvt", "m3", "kl", 2.0, "dg", 900.0),
		omap.Of("n", "Ốp lát", "dvt", "m2", "maSP", "CT9", "kl", 1.0, "dgnt", 45.0),
	}), omap.Of("t", "C", "mode", "area", "items", []any{omap.Of("n", "Đổ bê tông", "dvt", "m3", "dt", 1.0)}))
	got, err := isSet(t, s, f, "phanTho", in, []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	v := mustDecode(t, got)
	if strings.Contains(got, `"_an"`) {
		t.Errorf("không lưu _an: %s", got)
	}
	for _, c := range []struct{ n, want string }{
		{"Xây", `{"n":"Xây","dvt":"m2","kl":3,"dg":120,"dgnt":60,"lnPct":50,"giaNCC":70,"ckNT":10,"mkPct":100,"ckKH":5}`},
		{"Trát", `{"n":"Trát","dvt":"m2","kl":1,"dg":50,"dgnt":30}`},
		{"Ốp", `{"n":"Ốp","dvt":"m2","maSP":"CT9","kl":1,"dg":90,"dgnt":45}`},
		{"Đổ bê tông", `{"n":"Đổ bê tông","dvt":"m3","kl":2,"dg":900,"dgnt":700,"giaNCC":800,"ckNT":12.5}`},
		{"Ốp lát", `{"n":"Ốp lát","dvt":"m2","maSP":"CT9","kl":1,"dgnt":45,"dg":90,"ckKH":3}`},
	} {
		if g := mustJSON(t, owPTItem(t, v, c.n)); g != c.want {
			t.Errorf("%s: %s\nmuốn %s", c.n, g, c.want)
		}
	}
	if g := mustJSON(t, jsval.AsMap(jsval.AsArray(v)[2]).Val("items")); g != `[{"n":"Đổ bê tông","dvt":"m3","dt":1}]` {
		t.Errorf("dòng không phải item không điền giá: %s", g)
	}
	// luật đã gỡ giữa chừng (client khai chuAnG): dòng mang _an vẫn giữ số đang lưu
	s, f = owSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}})
	in = cutPT(t, func() *Service { s2, _ := owSvc(t, owAcc()); return s2 }())
	got, err = isSet(t, s, f, "phanTho", in, []any{chuAnG})
	if err != nil || mustJSON(t, mustDecode(t, got)) != mustJSON(t, mustDecode(t, owPT)) {
		t.Errorf("luật đã gỡ: %s %v", got, err)
	}
	// không luật, không khai: ghi nguyên văn
	s, f = owSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}})
	if got, err := isSet(t, s, f, "phanTho", mustDecode(t, `[1]`)); err != nil || got != `[1]` {
		t.Errorf("không luật: %s %v", got, err)
	}
	// lỗi đọc luật: từ chối
	s, f = owSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}, err: errors.New("hỏng")})
	if got, err := isSet(t, s, f, "phanTho", mustDecode(t, owPT)); err == nil || got != "" {
		t.Errorf("lỗi đọc luật phải từ chối: %s %v", got, err)
	}
}

// Hạng mục diện tích (up lấy từ công tác của nhóm), dòng có ctId, tờ bìa mục 3.1 của bản chụp.
const (
	owAreaWorks = `[{"id":"w8","loai":"kt_sobo","hangMuc":"MEP","mode":"area","ten":"Khí","dvt":"m2","nguoiTao":"d","dg":999,"thuTu":3},` +
		`{"id":"w6","loai":"kt_sobo","hangMuc":"MEP","mode":"area","ten":"Điện","dvt":"m2","nguoiTao":"d","dg":0,"thuTu":1},` +
		`{"id":"w7","loai":"kt_sobo","hangMuc":"MEP","mode":"area","ten":"Nước","dvt":"m2","nguoiTao":"d","dg":750,"thuTu":2},` +
		`{"id":"w5","loai":"kt_sobo","hangMuc":"Xây thô","mode":"area","ten":"Tầng 1","dvt":"m2","nguoiTao":"d","dg":4200},` +
		`{"id":"w9","ten":"Trát lót","dvt":"m2","nguoiTao":"d","dg":50,"dgnt":30},` +
		`{"id":"w10","ten":"Trát","dvt":"m2","nguoiTao":"c","dg":50,"dgnt":30}]`
	// Xây thô: công tác d (ẩn up); Mẫu: không có công tác nguồn; dòng 1 theo ctId = công tác d, dòng 2 theo tên = công tác c
	owAreaPT = `[{"t":"Xây thô","loai":"kt_sobo","mode":"area","up":4200,"items":[{"n":"Tầng 1","dvt":"m2","dt":100,"hs":1}]},` +
		`{"t":"Mẫu","mode":"area","up":3000,"items":[{"n":"Sân","dvt":"m2","dt":10}]},` +
		`{"t":"A","mode":"item","items":[{"n":"Trát","dvt":"m2","ctId":"w9","kl":1,"dg":50,"dgnt":30},` +
		`{"n":"Trát","dvt":"m2","kl":2,"dg":50,"dgnt":30}]}]`
	owAreaFull = 450150.0 // 100 x 4200 + 10 x 3000 + 1 x 50 + 2 x 50
	owAreaCut  = 30100.0  // up Xây thô + đơn giá dòng ctId bị ẩn
)

func owAreaSnap(t *testing.T) *omap.Map {
	return omap.Of("lines", []any{}, "cover", mustDecode(t, `[{"stt":"3","hangMuc":"Phần thô","chiPhi":0},{"stt":"3.1","chiPhi":450150}]`),
		"opt", omap.New(), "nodes", []any{}, "pt", mustDecode(t, owAreaPT), "proj", omap.Of("vat", 8.0), "gd", nil)
}

func owAreaSvc(t *testing.T, acc contracts.AccessChecker, works contracts.WorkItemLister, cat contracts.CatalogReader) (*Service, *fakeRepo) {
	t.Helper()
	kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{kv("bgHist", []any{owEntry(t, 1, owAreaSnap(t))}),
		kv("phanTho", mustDecode(t, owAreaPT))}, "FindProjData", []any{omap.Of("ma_da", "DA")})}
	return New(Deps{Repo: f, Lines: &stubLines{}, Catalog: cat, WorkItems: works, Access: acc}), f
}

func TestOwnerPtGrand(t *testing.T) {
	if g := ptGrand(mustDecode(t, owAreaPT)); g != owAreaFull {
		t.Errorf("ptGrand = %v", g)
	}
	// kích thước L x B (hệ số trống = 1), CK khách, hạng mục chưa bao gồm
	pt := `[{"mode":"item","items":[{"cd":2,"cr":3,"hs":"","dg":"1.000","ckKH":10},{"kl":"2,5","dg":100}]},{"mode":"area0","up":9,"items":[{"dt":5}]}]`
	if g := ptGrand(mustDecode(t, pt)); g != 6*900+250 {
		t.Errorf("ptGrand kích thước = %v", g)
	}
	// mục 3 có con không đổi; không âm (mục sửa tay: TestOwnerHistCoverTay)
	cv := mustDecode(t, `[{"stt":"3","chiPhi":5},{"stt":"3.1","chiPhi":100}]`)
	full, cut := mustDecode(t, `[{"mode":"item","items":[{"kl":1,"dg":80}]}]`), mustDecode(t, `[{"mode":"item","items":[{"kl":1,"dg":0}]}]`)
	if g := mustJSON(t, ptCoverShift(cv, full, cut)); g != `[{"stt":"3","chiPhi":5},{"stt":"3.1","chiPhi":20}]` {
		t.Errorf("trừ 3.1: %s", g)
	}
	if g := mustJSON(t, ptCoverShift(mustDecode(t, `[{"stt":"3","chiPhi":30}]`), full, cut)); g != `[{"stt":"3","chiPhi":0}]` {
		t.Errorf("mục 3 lá, không âm: %s", g)
	}
}

func TestOwnerPTAreaRead(t *testing.T) {
	works := owWorks{jsval.AsArray(mustDecode(t, owAreaWorks))}
	s, _ := owAreaSvc(t, owAcc(), works, &stubCatalog{})
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	sn := jsval.AsMap(e.Val("snap"))
	for _, pt := range []any{r.Val("phanTho"), sn.Val("pt")} {
		secs := jsval.AsArray(pt)
		if g := mustJSON(t, secs[0]); g != `{"t":"Xây thô","loai":"kt_sobo","mode":"area","up":0,"items":[{"n":"Tầng 1","dvt":"m2","dt":100,"hs":1,"_an":["dg","mkPct","ckKH","lnPct"]}],"_an":["up"]}` {
			t.Errorf("hạng mục diện tích bị ẩn: %s", g)
		}
		if g := jsval.AsMap(secs[1]); g.Val("up") != 3000.0 || g.Has("_an") {
			t.Errorf("hạng mục không có nguồn không ẩn: %s", mustJSON(t, g))
		}
		items := jsval.AsArray(jsval.AsMap(secs[2]).Val("items"))
		if g := mustJSON(t, items[0]); g != `{"n":"Trát","dvt":"m2","ctId":"w9","kl":1,"dg":0,"dgnt":30,"_an":["dg","mkPct","ckKH","lnPct"]}` {
			t.Errorf("dòng theo ctId: %s", g)
		}
		if jsval.AsMap(items[1]).Has("_an") {
			t.Errorf("dòng theo tên (công tác c) không ẩn: %s", mustJSON(t, items[1]))
		}
	}
	if g := mustJSON(t, sn.Val("cover")); g != `[{"stt":"3","hangMuc":"Phần thô","chiPhi":0},{"stt":"3.1","chiPhi":30100}]` {
		t.Errorf("tờ bìa 3.1 = ptComputeAll bảng đã cắt: %s", g)
	}
	if ptGrand(sn.Val("pt")) != owAreaCut {
		t.Errorf("tổng bảng đã cắt = %v", ptGrand(sn.Val("pt")))
	}
	if k, _ := snapKey(sn); k != e.Val("key") {
		t.Errorf("key lệch bản chụp:\n%s\n%s", k, e.Val("key"))
	}
}

func TestOwnerPTAreaWrite(t *testing.T) {
	works := owWorks{jsval.AsArray(mustDecode(t, owAreaWorks))}
	s, f := owAreaSvc(t, owAcc(), works, &stubCatalog{})
	ow, err := s.chuOf(kdCtx(), kdStaff(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := ow.load(kdCtx(), s, true, true); err != nil {
		t.Fatal(err)
	}
	in := jsval.AsArray(ow.pt(mustDecode(t, owAreaPT)))
	jsval.AsMap(in[0]).Set("up", 1.0) // gửi số đoán: giữ số đang lưu
	// hạng mục mới: up điền theo công tác nguồn (dg khác 0 đầu tiên theo thứ tự thuTu)
	in = append(in, omap.Of("t", "MEP", "loai", "kt_sobo", "mode", "area", "up", 0.0,
		"items", []any{omap.Of("n", "Điện", "dvt", "m2", "dt", 5.0, "ctId", "w6")}))
	got, err := isSet(t, s, f, "phanTho", in, []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `"_an"`) {
		t.Errorf("không lưu _an: %s", got)
	}
	v := jsval.AsArray(mustDecode(t, got))
	for i, want := range []float64{4200, 3000, 0, 750} {
		if g := qscore.N(jsval.AsMap(v[i]).Val("up")); g != want {
			t.Errorf("hạng mục %d up = %v, muốn %v", i, g, want)
		}
	}
	if g := mustJSON(t, jsval.AsArray(jsval.AsMap(v[2]).Val("items"))[0]); g != `{"n":"Trát","dvt":"m2","ctId":"w9","kl":1,"dg":50,"dgnt":30}` {
		t.Errorf("dòng ctId giữ đơn giá đang lưu: %s", g)
	}

	// bản chụp mới chụp từ bảng đã cắt (tờ bìa 3.1 = tổng đã cắt) -> lưu bản đầy đủ, key = key bản đầy đủ
	s, f = owAreaSvc(t, owAcc(), works, &stubCatalog{})
	full := owEntry(t, 2, owAreaSnap(t))
	cut := jsval.AsArray(ow.hist([]any{full}))
	if g := mustJSON(t, jsval.AsMap(jsval.AsMap(cut[0]).Val("snap")).Val("cover")); !strings.Contains(g, `"chiPhi":30100`) {
		t.Fatalf("bản cắt: %s", g)
	}
	got, err = isSet(t, s, f, "bgHist", []any{owEntry(t, 1, owAreaSnap(t)), cut[0]}, []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	saved := jsval.AsMap(jsval.AsArray(mustDecode(t, got))[1])
	if saved.Val("key") != full.Val("key") {
		t.Errorf("bản lưu phải đủ giá:\n%s\n%s", saved.Val("key"), full.Val("key"))
	}
}

// Thiếu bộ đọc (danh mục / thư viện công tác) mà có luật: đóng - mọi giá coi như bị ẩn; ghi giữ số đang lưu.
func TestOwnerNoReaders(t *testing.T) {
	s, f := owAreaSvc(t, owAcc(), nil, nil)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range jsval.AsArray(r.Val("phanTho")) {
		sec := jsval.AsMap(x)
		if areaSec(sec) && (mustJSON(t, sec.Val("_an")) != `["up"]` || sec.Val("up") != 0.0) {
			t.Errorf("hạng mục diện tích phải ẩn: %s", mustJSON(t, sec))
		}
		if sec.Val("mode") == "item" {
			for _, y := range jsval.AsArray(sec.Val("items")) {
				if it := jsval.AsMap(y); it.Val("dg") != 0.0 || it.Val("dgnt") != 0.0 {
					t.Errorf("dòng phải ẩn: %s", mustJSON(t, it))
				}
			}
		}
	}
	// dòng bản chụp: không tìm được chủ vẫn ẩn
	s2, _ := owSvc(t, owAcc())
	s2.catalog = nil
	r, err = s2.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range jsval.AsArray(jsval.AsMap(jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0]).Val("snap")).Val("lines")) {
		if jsval.AsMap(l).Val("donGiaBan") != 0.0 {
			t.Errorf("dòng bản chụp phải ẩn: %s", mustJSON(t, l))
		}
	}
	// ghi: số gửi lên ở ô bị ẩn không đè số đang lưu
	in := jsval.AsArray(mustDecode(t, owAreaPT))
	jsval.AsMap(jsval.AsArray(jsval.AsMap(in[2]).Val("items"))[1]).Set("dg", 77.0)
	got, err := isSet(t, s, f, "phanTho", in, []any{chuAnG})
	if err != nil || got != mustJSON(t, mustDecode(t, owAreaPT)) {
		t.Errorf("ghi phải giữ số đang lưu: %s %v", got, err)
	}
	// không có luật: thiếu bộ đọc không đổi gì
	s, _ = owAreaSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}}, nil, nil)
	if r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err != nil || r.Has(anKey) {
		t.Errorf("không có luật phải giữ nguyên: %v", err)
	}
}

// ownerUsers: phần username của các khoá chủ (lineOwners trả contracts.OwnerKey của sản phẩm).
func ownerUsers(keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = contracts.OwnerUser(k)
	}
	return out
}
