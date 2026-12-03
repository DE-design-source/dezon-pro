package projects

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo hạng mục: bootstrap lọc dòng qua VisibleLines, lịch sử báo giá (bgHist) bỏ dòng / mục tờ bìa bị ẩn ở Xuất báo giá.

// catRulesFake: hạng mục hide (mặc định 3.2) và con bị ẩn ở mọi tab; cột giaNCC, ghiChu bị bỏ xem ở mọi hạng mục.
type catRulesFake struct{ hide string }

func (catRulesFake) Can(string, string) bool { return true }
func (r catRulesFake) Hidden(_, code string) bool {
	h := r.hide
	if h == "" {
		h = "3.2"
	}
	return code == h || strings.HasPrefix(code, h+".")
}
func (r catRulesFake) Denied(tab, code, item, _ string) bool {
	return r.Hidden(tab, code) || item == "giaNCC" || item == "ghiChu"
}

// catAccess: itemAccess + quyền hạng mục.
type catAccess struct {
	itemAccess
	hide string
}

func (c catAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	return catRulesFake{hide: c.hide}, nil
}

// catLines: bộ đọc dòng có CatLines như takeoff (bỏ dòng ẩn, giaNCC -> donGiaVon = 0, ghiChu -> "").
type catLines struct{ viewLines }

func (*catLines) CatLines(r contracts.CatRules, tabs []string, lines []any) []any {
	out := []any{}
	for _, x := range lines {
		l := jsval.AsMap(x)
		code := jsval.S(l.Val("nhom"))
		if r.Hidden(tabs[0], code) {
			continue
		}
		if r.Denied(tabs[0], code, "giaNCC", "view") && l.Has("donGiaVon") {
			l = l.Clone().Set("donGiaVon", 0.0)
		}
		if r.Denied(tabs[0], code, "ghiChu", "view") && l.Has("ghiChu") {
			l = l.Clone().Set("ghiChu", "")
		}
		out = append(out, l)
	}
	return out
}

const (
	catL7 = `{"lineId":"7","nhom":"3.2","ten":"Đèn","soLuong":2,"donGiaVon":1000,"donGiaBan":1100}`
	catL8 = `{"lineId":"8","nhom":"3.1.1","ten":"Gạch","soLuong":3,"donGiaVon":500,"donGiaBan":600}`
)

func catHistEntry(t *testing.T) *omap.Map {
	t.Helper()
	sn := jsval.AsMap(mustDecode(t, `{"lines":[`+catL7+`,`+catL8+`],"cover":[{"stt":"3.1","hangMuc":"A","chiPhi":1800},`+
		`{"stt":"3.2","hangMuc":"B","chiPhi":2200}],"opt":{},"nodes":[],"pt":[],"proj":{"vat":8},"gd":null}`))
	key, err := snapKey(sn)
	if err != nil {
		t.Fatal(err)
	}
	return omap.Of("ver", 1.0, "at", "t1", "key", key, "snap", sn)
}

func catSvc(t *testing.T) (*Service, *fakeRepo) {
	t.Helper()
	return catSvcWith(t, catAccess{itemAccess: itemAccess{tabs: "*"}}, catHistEntry(t), catL7, catL8)
}

// catSvcWith: dịch vụ với bgHist = [entry] và dòng đang lưu lines.
func catSvcWith(t *testing.T, acc contracts.AccessChecker, entry *omap.Map, lines ...string) (*Service, *fakeRepo) {
	t.Helper()
	kv := omap.Of("khoa", "bgHist", "gia_tri", []any{entry})
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{kv}, "FindProjData", []any{omap.Of("ma_da", "DA")})}
	ls := []any{}
	for _, l := range lines {
		ls = append(ls, mustDecode(t, l))
	}
	ln := &catLines{viewLines{stubLines{lines: ls}}}
	return New(Deps{Repo: f, Lines: ln, Catalog: &stubCatalog{products: []any{omap.Of("ma", "M", "giaBanLe", 9.0)}},
		Access: acc}), f
}

func TestCatBootstrap(t *testing.T) {
	s, _ := catSvc(t)
	r, err := s.BootstrapFor(context.Background(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	// dòng đi qua VisibleLines (viewLines đặt donGiaVon = 0), danh mục sản phẩm không đổi
	got := mustJSON(t, r)
	if !strings.Contains(got, `"giaBanLe":9`) || strings.Contains(got, `"donGiaVon":1000`) {
		t.Errorf("bootstrap: %s", got)
	}
}

func TestCatHistRead(t *testing.T) {
	s, _ := catSvc(t)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, r.Val(anKey)); got != `["cat"]` {
		t.Errorf("chỉ quyền hạng mục: %s = %s, muốn [\"cat\"]", anKey, got)
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	sn := jsval.AsMap(e.Val("snap"))
	if got := mustJSON(t, sn.Val("lines")); got != `[{"lineId":"8","nhom":"3.1.1","ten":"Gạch","soLuong":3,"donGiaVon":0,"donGiaBan":600}]` {
		t.Errorf("dòng bản chụp: %s", got)
	}
	if got := mustJSON(t, sn.Val("cover")); got != `[{"stt":"3.1","hangMuc":"A","chiPhi":1800}]` {
		t.Errorf("tờ bìa bản chụp: %s", got)
	}
	if k, _ := snapKey(sn); e.Val("key") != k {
		t.Errorf("key không khớp phần đã lọc: %v", e.Val("key"))
	}
}

func TestCatHistWrite(t *testing.T) {
	s, _ := catSvc(t)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	old := jsval.AsArray(r.Val("bgHist"))
	sn := jsval.AsMap(omap.DeepClone(jsval.AsMap(old[0]).Val("snap")))
	in := append(append([]any(nil), old...), omap.Of("ver", 2.0, "at", "t2", "key", "client", "snap", sn))
	s, f := catSvc(t)
	got, err := isSet(t, s, f, "bgHist", in)
	if err != nil {
		t.Fatal(err)
	}
	arr := jsval.AsArray(mustDecode(t, got))
	if len(arr) != 2 || mustJSON(t, arr[0]) != mustJSON(t, catHistEntry(t)) {
		t.Fatalf("bản đã lưu bị đổi: %s", got)
	}
	// bản mới: dòng thấy được lấy lại giá đang lưu; dòng bị ẩn không có trong bản chụp của người ghi
	nl := jsval.AsArray(jsval.AsMap(jsval.AsMap(arr[1]).Val("snap")).Val("lines"))
	if len(nl) != 1 || jsval.AsMap(nl[0]).Val("donGiaVon") != 500.0 {
		t.Errorf("bản mới: %s", mustJSON(t, arr[1]))
	}
}

// Tờ bìa của bản chụp: mục lá có dòng của hạng mục con bị ẩn trừ phần thành tiền đó; chữ bị bỏ xem bỏ hẳn khoá; key khớp.
func TestCatHistCover(t *testing.T) {
	const (
		l9  = `{"lineId":"9","nhom":"3.1.2","ten":"Sơn","soLuong":1,"donGiaBan":400}`
		l10 = `{"lineId":"10","nhom":"3.1.1","ten":"Keo","soLuong":1,"donGiaBan":100,"ghiChu":"y"}`
	)
	sn := jsval.AsMap(mustDecode(t, `{"lines":[`+catL8+`,`+l9+`,`+l10+`],"cover":[{"stt":"3","hangMuc":"P","chiPhi":0},`+
		`{"stt":"3.1","hangMuc":"A","chiPhi":2300}],"opt":{},"nodes":[],"pt":[],"proj":{"vat":8},"gd":null}`))
	key, err := snapKey(sn)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := catSvcWith(t, catAccess{itemAccess: itemAccess{tabs: "*"}, hide: "3.1.2"}, omap.Of("ver", 1.0, "at", "t1", "key", key, "snap", sn),
		catL8, l9, l10)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	got := jsval.AsMap(e.Val("snap"))
	if c := mustJSON(t, got.Val("cover")); c != `[{"stt":"3","hangMuc":"P","chiPhi":0},{"stt":"3.1","hangMuc":"A","chiPhi":1900}]` {
		t.Errorf("tờ bìa bản chụp: %s", c)
	}
	if l := mustJSON(t, got.Val("lines")); strings.Contains(l, `"lineId":"9"`) || strings.Contains(l, "ghiChu") {
		t.Errorf("dòng bản chụp: %s", l)
	}
	if k, _ := snapKey(got); e.Val("key") != k {
		t.Errorf("key không khớp phần đã lọc: %v", e.Val("key"))
	}
}

// Client khai đã nhận bản theo quyền hạng mục (_an có "cat") mà luật đã bị gỡ: vẫn ghép, bản đã lưu không mất.
func TestCatHistClaimed(t *testing.T) {
	stored := catHistEntry(t)
	nw := omap.Of("ver", 2.0, "at", "t2", "key", "k2", "snap", nil)
	s, f := catSvcWith(t, itemAccess{tabs: "*"}, stored, catL7, catL8)
	got, err := isSet(t, s, f, "bgHist", []any{nw}, []any{"cat"})
	if err != nil {
		t.Fatal(err)
	}
	if arr := jsval.AsArray(mustDecode(t, got)); len(arr) != 2 || mustJSON(t, arr[0]) != mustJSON(t, stored) {
		t.Errorf("có cat: %s", got)
	}
	s, f = catSvcWith(t, itemAccess{tabs: "*"}, stored, catL7, catL8)
	if got, err = isSet(t, s, f, "bgHist", []any{nw}); err != nil || len(jsval.AsArray(mustDecode(t, got))) != 1 {
		t.Errorf("không khai: ghi nguyên như cũ: %s %v", got, err)
	}
}

// Hạng mục Phần thô (3.1) bị ẩn ở mọi tab có dòng: đọc không có bảng phanTho (bản chụp lịch sử pt = []), ghi giữ bảng đang lưu.
func TestCatPhanTho(t *testing.T) {
	hist := func() *omap.Map {
		sn := jsval.AsMap(mustDecode(t, `{"lines":[`+catL7+`],"cover":[],"opt":{},"nodes":[],"pt":`+isPTSnap+`,"proj":{"vat":8},"gd":null}`))
		key, err := snapKey(sn)
		if err != nil {
			t.Fatal(err)
		}
		return omap.Of("ver", 1.0, "at", "t1", "key", key, "snap", sn)
	}
	svc := func(acc contracts.AccessChecker) (*Service, *fakeRepo) {
		kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
		f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{kv("bgHist", []any{hist()}), kv("phanTho", mustDecode(t, isPT))},
			"FindProjData", []any{omap.Of("ma_da", "DA")})}
		ln := &catLines{viewLines{stubLines{lines: []any{mustDecode(t, catL7)}}}}
		return New(Deps{Repo: f, Lines: ln, Access: acc}), f
	}
	hid := catAccess{itemAccess: itemAccess{tabs: "*"}, hide: "3.1"}
	s, _ := svc(hid)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if r.Has("phanTho") || mustJSON(t, r.Val(anKey)) != `["cat","catPt"]` {
		t.Errorf("đọc: %s", mustJSON(t, r))
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	sn := jsval.AsMap(e.Val("snap"))
	if mustJSON(t, sn.Val("pt")) != `[]` {
		t.Errorf("bản chụp Phần thô: %s", mustJSON(t, sn.Val("pt")))
	}
	if k, _ := snapKey(sn); e.Val("key") != k {
		t.Errorf("key không khớp phần đã lọc: %v", e.Val("key"))
	}
	// kèm nhóm pt bị che: kết quả như trên
	s, _ = svc(catAccess{itemAccess: itemAccess{tabs: "*", hide: "pt"}, hide: "3.1"})
	if r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err != nil || r.Has("phanTho") || mustJSON(t, r.Val(anKey)) != `["pt","cat","catPt"]` {
		t.Errorf("đọc kèm pt: %s %v", mustJSON(t, r), err)
	}

	// ghi: bỏ qua bản gửi lên (bị ẩn bây giờ, hoặc client khai catPt dù luật đã gỡ)
	s, f := svc(hid)
	if got, err := isSet(t, s, f, "phanTho", []any{}); err != nil || got != "" {
		t.Errorf("ghi khi bị ẩn: %q %v", got, err)
	}
	s, f = svc(itemAccess{tabs: "*"})
	if got, err := isSet(t, s, f, "phanTho", []any{}, []any{"cat", "catPt"}); err != nil || got != "" {
		t.Errorf("ghi khi khai catPt: %q %v", got, err)
	}

	// hạng mục khác bị ẩn (3.2): Phần thô như cũ
	s, f = svc(catAccess{itemAccess: itemAccess{tabs: "*"}})
	if r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err != nil || mustJSON(t, r.Val("phanTho")) != mustJSON(t, mustDecode(t, isPT)) ||
		mustJSON(t, r.Val(anKey)) != `["cat"]` {
		t.Errorf("3.2 bị ẩn: %s %v", mustJSON(t, r), err)
	}
	if got, err := isSet(t, s, f, "phanTho", []any{}); err != nil || got != `[]` {
		t.Errorf("ghi khi 3.1 thấy được: %q %v", got, err)
	}
}

// 3.1 chỉ ẩn ở Bóc tách / Chi phí / Xuất báo giá nhưng xem được Dự án: Dự án vẫn thấy dòng 3.1 nên giữ bảng Phần thô.
func TestCatPhanThoDuAn(t *testing.T) {
	r := catTabRules{hide: "3.1", noView: map[string]bool{"muahang": true}}
	if ptCatHidden(r) {
		t.Error("còn Dự án thấy dòng: không ẩn Phần thô")
	}
	r.noView["duan"] = true
	if !ptCatHidden(r) {
		t.Error("không tab nào thấy 3.1: ẩn Phần thô")
	}
	if ptCatHidden(nil) {
		t.Error("không có luật: không ẩn")
	}
}

// catTabRules: như takeoff: tab không xem được = ẩn mọi hạng mục; duan / muahang không đặt theo hạng mục.
type catTabRules struct {
	hide   string
	noView map[string]bool
}

func (r catTabRules) Can(tab, _ string) bool { return !r.noView[tab] }
func (r catTabRules) Hidden(tab, code string) bool {
	if r.noView[tab] {
		return true
	}
	if tab == "duan" || tab == "muahang" {
		return false
	}
	return code == r.hide || strings.HasPrefix(code, r.hide+".")
}
func (r catTabRules) Denied(tab, code, _, _ string) bool { return r.Hidden(tab, code) }
