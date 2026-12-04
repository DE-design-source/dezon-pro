package projects

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// itemAccess: AccessChecker + ItemChecker giả: tabs = tab được sửa; hide = nhóm số bị ẩn; deny = "tab.mục" bị bỏ quyền sửa.
type itemAccess struct {
	tabs, hide, deny string
	err              error // lỗi đọc quyền của SecureHiddenErr
}

func inList(list, k string) bool { return strings.Contains(" "+list+" ", " "+k+" ") }

func (f itemAccess) Can(_ context.Context, _ *actor.Actor, _, tab, _ string) (bool, error) {
	return f.tabs == "*" || inList(f.tabs, tab), nil
}
func (f itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (f itemAccess) ItemDenied(_ context.Context, _ *actor.Actor, _, tab, item, _ string) bool {
	return (f.tabs == "*" || inList(f.tabs, tab)) && inList(f.deny, tab+"."+item)
}
func (f itemAccess) SecureHidden(_ context.Context, _ *actor.Actor, _, secure string) bool {
	return f.err != nil || inList(f.hide, secure)
}
func (f itemAccess) SecureHiddenErr(_ context.Context, _ *actor.Actor, _, secure string) (bool, error) {
	return f.err == nil && inList(f.hide, secure), f.err
}

type viewLines struct{ stubLines }

func (*viewLines) VisibleLines(_ context.Context, _ *actor.Actor, lines []any) ([]any, error) {
	out := make([]any, len(lines))
	for i, l := range lines {
		out[i] = l.(*omap.Map).Clone().Set("donGiaVon", 0.0)
	}
	return out, nil
}

type viewCatalog struct{ stubCatalog }

func (*viewCatalog) VisibleProducts(_ context.Context, _ *actor.Actor, list []*omap.Map) []*omap.Map {
	out := make([]*omap.Map, len(list))
	for i, p := range list {
		out[i] = p.Clone().Set("giaBanLe", 0.0)
	}
	return out
}

func TestItemScopeBootstrap(t *testing.T) {
	prods := []any{omap.Of("ma", "M", "nhom", "A", "giaBanLe", 9.0)}
	lines := []any{omap.Of("lineId", "1", "donGiaVon", 7.0)}
	a := kdStaff()
	run := func(acc itemAccess, cat *viewCatalog, ln *viewLines) (string, string) {
		s := New(Deps{Repo: &fakeRepo{}, Catalog: cat, Lines: ln, Access: acc})
		reg := rpc.NewRegistry()
		s.RegisterRPC(reg)
		r, err := reg.Call(context.Background(), "bootstrap", a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		gin.SetMode(gin.TestMode)
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) })
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/bootstrap?maDA=DA", nil))
		return mustJSON(t, r), w.Body.String()
	}
	mk := func() (*viewCatalog, *viewLines) {
		return &viewCatalog{stubCatalog{products: prods}}, &viewLines{stubLines{lines: lines}}
	}
	cat, ln := mk()
	full, rest := run(itemAccess{tabs: "*"}, cat, ln)
	if want := `"products":[{"ma":"M","nhom":"A","giaBanLe":9}],"lines":[{"lineId":"1","donGiaVon":7}]`; !strings.Contains(full, want) || !strings.Contains(rest, want) {
		t.Errorf("không bị ẩn: %s / %s", full, rest)
	}
	cat, ln = mk()
	hid, rest := run(itemAccess{tabs: "*", hide: "von"}, cat, ln)
	if want := `"products":[{"ma":"M","nhom":"A","giaBanLe":0}],"lines":[{"lineId":"1","donGiaVon":0}],"catSheets":["A"]`; !strings.Contains(hid, want) || !strings.Contains(rest, want) {
		t.Errorf("bị ẩn: %s / %s", hid, rest)
	}
	// bộ đọc không có phần lọc: đóng
	s := New(Deps{Repo: &fakeRepo{}, Catalog: &stubCatalog{products: prods}, Lines: &stubLines{lines: lines}, Access: itemAccess{hide: "von"}})
	if r, err := s.BootstrapFor(context.Background(), a, "DA"); err != nil || !strings.Contains(mustJSON(t, r), `"products":[],"lines":[]`) {
		t.Errorf("thiếu phần lọc phải trả rỗng: %v", err)
	}
}

const (
	isLine = `{"lineId":"7","ten":"Đèn","soLuong":2,"donGiaVon":1000,"chietKhau":30,"lnPct":10,"donGiaBan":1100,"extra":{"dxGiam":4,"nganh":"DL"}}`
	isPT   = `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","kl":2,"dg":100,"dgnt":60,"lnPct":40},{"n":"Trát","dvt":"m2","kl":1,"dg":50,"dgnt":30,"lnPct":40}]},` +
		`{"t":"B","mode":"item","items":[{"n":"Ốp","dvt":"m2","kl":1,"dg":90,"dgnt":45,"lnPct":50}]}]`
	isPTSnap = `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","kl":2,"dg":100,"dgnt":60,"lnPct":40,"_kl":2,"_tt":200,"_ttnt":120}]}]`
)

func isHist(t *testing.T) *omap.Map {
	t.Helper()
	sn := jsval.AsMap(mustDecode(t, `{"lines":[`+isLine+`],"cover":[],"opt":{"b":1,"a":2},"nodes":["3.2"],"pt":`+isPTSnap+`,"proj":{"vat":8},"gd":null}`))
	key, err := snapKey(sn)
	if err != nil {
		t.Fatal(err)
	}
	return omap.Of("ver", 1.0, "at", "t1", "tong", 2200.0, "key", key, "snap", sn)
}

// isSvc: dự án DA có đủ các khoá nhạy cảm.
func isSvc(t *testing.T, acc itemAccess) (*Service, *fakeRepo) {
	t.Helper()
	kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{
		kv("bgHist", []any{isHist(t)}), kv("phanTho", mustDecode(t, isPT)), kv("cpCfg", mustDecode(t, `{"minBien":20,"bienMT":{"pct":35},"x":1}`)),
		kv("mhExtra", mustDecode(t, `{"N1":{"rows":[{"id":"r1","ten":"a","donGia":500}],"note":"n"}}`)),
		kv("mhPay", mustDecode(t, `{"N1":[{"pct":50,"tien":900}]}`)), kv("bgCfg", mustDecode(t, `{"noiBo":1}`)),
	}, "FindProjData", []any{omap.Of("ma_da", "DA")})}
	ln := &viewLines{stubLines{lines: []any{mustDecode(t, isLine)}}}
	return New(Deps{Repo: f, Lines: ln, Access: acc}), f
}

// isSet: giá trị thật sự được ghi; "" = không ghi.
func isSet(t *testing.T, s *Service, f *fakeRepo, k string, v any, an ...any) (string, error) {
	t.Helper()
	before := mustJSON(t, v)
	_, err := s.SetProjData(kdCtx(), kdStaff(), "DA", k, v, an...)
	if mustJSON(t, v) != before {
		t.Errorf("%s: sửa giá trị gửi lên", k)
	}
	for _, e := range f.log {
		if jsval.AsMap(e).Val("m") == "UpdateProjData" {
			a := jsval.AsArray(jsval.AsMap(e).Val("a"))
			return mustJSON(t, jsval.AsMap(a[len(a)-1]).Val("gia_tri")), err
		}
	}
	return "", err
}

func TestItemScopeBlobRead(t *testing.T) {
	s, _ := isSvc(t, itemAccess{tabs: "*"})
	plain, err := s.GetProjData(kdCtx(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	full, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil || mustJSON(t, full) != mustJSON(t, plain) {
		t.Errorf("không bị ẩn phải giữ nguyên: %v", err)
	}
	for _, c := range []struct {
		hide          string
		khong, conLai []string
	}{
		{"von", []string{`chietKhau":30`, `chietKhau\":30`, `dxGiam`, `bienMT`, `minBien`, `mhPay`, `"donGia":500`},
			[]string{`"donGiaVon":1000`, `"dgnt":60`, `"donGiaBan":1100`, `"note":"n"`}},
		{"giaNCC", []string{`donGiaVon":1000`, `donGiaVon\":1000`, `"lnPct":10`, `lnPct\":10`}, []string{`"chietKhau":30`, `dxGiam`, `bienMT`, `mhPay`, `"dgnt":60`}},
		{"pt", []string{`dgnt":60`, `dgnt\":60`, `"dgnt":45`, `_ttnt":120`, `_ttnt\":120`, `lnPct":40`, `lnPct\":40`}, []string{`"chietKhau":30`, `"donGiaVon":1000`, `"dg":100`}},
	} {
		s, _ := isSvc(t, itemAccess{tabs: "*", hide: c.hide})
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		j := mustJSON(t, r)
		for _, x := range c.khong {
			if strings.Contains(j, x) {
				t.Errorf("%s: còn lọt %s\n%s", c.hide, x, j)
			}
		}
		for _, x := range append(c.conLai, `"bgCfg":{"noiBo":1}`, `"tong":2200`) {
			if !strings.Contains(j, x) {
				t.Errorf("%s: mất %s\n%s", c.hide, x, j)
			}
		}
		// key khớp với khoá giao diện tự tính từ bản chụp đã bỏ số
		e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
		if k, _ := snapKey(jsval.AsMap(e.Val("snap"))); k != e.Val("key") {
			t.Errorf("%s: key lệch bản chụp:\n%s\n%s", c.hide, k, e.Val("key"))
		}
	}
	if k := stripKey("hỏng", blobHide{von: true}); k != "" {
		t.Errorf("khoá không đọc được phải bỏ: %q", k)
	}
}

func TestItemScopeBlobUnrestrictedWrite(t *testing.T) {
	for _, k := range []string{"bgHist", "phanTho", "cpCfg", "mhExtra", "mhPay", "ptVat", "vatHm"} {
		s, f := isSvc(t, itemAccess{tabs: "*"})
		if got, err := isSet(t, s, f, k, mustDecode(t, `[1,{"a":2}]`)); err != nil || got != `[1,{"a":2}]` {
			t.Errorf("%s: %s %v", k, got, err)
		}
		for _, e := range f.log {
			if jsval.AsMap(e).Val("m") == "ListProjDataKV" {
				t.Errorf("%s: không bị ẩn không được đọc thêm", k)
			}
		}
	}
}

func TestItemScopeWriteSmall(t *testing.T) {
	von := itemAccess{tabs: "*", hide: "von"}
	for _, c := range []struct{ k, in, want, err string }{
		{"cpCfg", `{"x":2,"minBien":0}`, `{"x":2,"minBien":20,"bienMT":{"pct":35}}`, ""},
		{"mhExtra", `{"N1":{"rows":[{"id":"r1","ten":"b","donGia":0},{"id":"r2","donGia":7}],"note":"m"}}`,
			`{"N1":{"rows":[{"id":"r1","ten":"b","donGia":500},{"id":"r2","donGia":0}],"note":"m"}}`, ""},
		{"mhExtra", `null`, "", msgBlob},
		{"mhPay", `{}`, "", "Bạn chưa được cấp quyền sửa Đề xuất thanh toán ở QS"},
		{"bgCfg", `{"noiBo":0}`, `{"noiBo":0}`, ""},
	} {
		s, f := isSvc(t, von)
		got, err := isSet(t, s, f, c.k, mustDecode(t, c.in))
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if got != c.want || msg != c.err {
			t.Errorf("%s %s: %s / %s", c.k, c.in, got, msg)
		}
	}
}

func TestItemScopeWritePT(t *testing.T) {
	pt := itemAccess{tabs: "*", hide: "pt"}
	// bản người không thấy giữ: mọi dgnt / lnPct = 0
	strip := func(edit func(arr []any)) any {
		v := mustDecode(t, isPT)
		arr := stripPT(v).([]any)
		if edit != nil {
			edit(arr)
		}
		return arr
	}
	items := func(arr []any, si int) []any { return jsval.AsArray(jsval.AsMap(arr[si]).Val("items")) }
	it := func(arr []any, si, ii int) *omap.Map { return jsval.AsMap(items(arr, si)[ii]) }
	sum := func(j string) string {
		out := []string{}
		for _, r := range ptRows(jsval.AsArray(mustDecode(t, j))) {
			out = append(out, r.n+":"+jsval.S(r.it.Val("dgnt"))+":"+jsval.S(r.it.Val("lnPct")))
		}
		return strings.Join(out, " ")
	}
	for _, c := range []struct {
		name string
		edit func(arr []any)
		want string
	}{
		{"không đổi", nil, "Xây:60:40 Trát:30:40 Ốp:45:50"},
		{"sửa khối lượng", func(a []any) { it(a, 0, 0).Set("kl", 9.0) }, "Xây:60:40 Trát:30:40 Ốp:45:50"},
		{"sửa đơn giá: lợi nhuận tính lại", func(a []any) { it(a, 0, 0).Set("dg", 120.0).Set("lnPct", 100.0) }, "Xây:60:50 Trát:30:40 Ốp:45:50"},
		{"cố ghi giá nhà thầu", func(a []any) { it(a, 0, 0).Set("dgnt", 1.0) }, "Xây:60:40 Trát:30:40 Ốp:45:50"},
		{"đổi tên", func(a []any) { it(a, 0, 1).Set("n", "Trát mới") }, "Xây:60:40 Trát mới:30:40 Ốp:45:50"},
		{"đổi tên + giá cùng lúc", func(a []any) { it(a, 0, 1).Set("n", "Z").Set("dg", 60.0) }, "Xây:60:40 Z:30:50 Ốp:45:50"},
		{"xoá dòng", func(a []any) { jsval.AsMap(a[0]).Set("items", items(a, 0)[1:]) }, "Trát:30:40 Ốp:45:50"},
		{"thêm dòng mới", func(a []any) {
			jsval.AsMap(a[0]).Set("items", append(items(a, 0), omap.Of("n", "Mới", "dvt", "m", "dg", 5.0, "dgnt", 9.0, "lnPct", 100.0)))
		}, "Xây:60:40 Trát:30:40 Mới:0:0 Ốp:45:50"},
		{"nhân bản", func(a []any) {
			x := items(a, 0)
			jsval.AsMap(a[0]).Set("items", []any{x[0], x[0].(*omap.Map).Clone(), x[1]})
		}, "Xây:60:40 Xây:60:40 Trát:30:40 Ốp:45:50"},
		{"chuyển hạng mục + đổi thứ tự", func(a []any) {
			x := items(a, 0)
			jsval.AsMap(a[0]).Set("items", []any{x[1]})
			jsval.AsMap(a[1]).Set("items", append([]any{x[0]}, items(a, 1)...))
		}, "Trát:30:40 Xây:60:40 Ốp:45:50"},
		{"đổi tên hạng mục", func(a []any) { jsval.AsMap(a[0]).Set("t", "A2") }, "Xây:60:40 Trát:30:40 Ốp:45:50"},
	} {
		s, f := isSvc(t, pt)
		got, err := isSet(t, s, f, "phanTho", strip(c.edit))
		if err != nil || sum(got) != c.want {
			t.Errorf("%s: %s, muốn %s (%v)", c.name, sum(got), c.want, err)
		}
	}
	s, f := isSvc(t, pt)
	if got, err := isSet(t, s, f, "phanTho", nil); err == nil || err.Error() != msgBlob || got != "" {
		t.Errorf("ghi null phải từ chối: %s %v", got, err)
	}
	// thấy nhưng bị bỏ quyền sửa giá nhà thầu: giữ dgnt đang lưu, dòng mới lấy theo gửi lên
	s, f = isSvc(t, itemAccess{tabs: "boc", deny: "boc.ptDgnt"})
	v := mustDecode(t, isPT).([]any)
	it(v, 0, 0).Set("dgnt", 1.0)
	jsval.AsMap(v[1]).Set("items", append(items(v, 1), omap.Of("n", "Mới", "dgnt", 9.0)))
	if got, err := isSet(t, s, f, "phanTho", v); err != nil || sum(got) != "Xây:60:40 Trát:30:40 Ốp:45:50 Mới:9:" {
		t.Errorf("bỏ quyền sửa dgnt: %s %v", sum(got), err)
	}
}

// giá cost / CK nhà thầu / % LN mục tiêu (migration 0077, chép từ thư viện công tác vào dòng Phần thô) lộ giá nhà thầu: theo dgnt.
const ptCost = `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","kl":2,"dg":120000,"dgnt":100000,"giaNCC":125000,"ckNT":20,` +
	`"mkPct":20,"ckKH":5,"_kl":2,"_dgCK":114000,"_tt":228000,"_ttnt":200000,"_ttCost":250000}]}]`

func ptCostSvc(t *testing.T, acc itemAccess) (*Service, *fakeRepo) {
	t.Helper()
	sn := jsval.AsMap(mustDecode(t, `{"lines":[],"cover":[],"opt":{},"nodes":[],"pt":`+ptCost+`,"proj":{},"gd":null}`))
	key, err := snapKey(sn)
	if err != nil {
		t.Fatal(err)
	}
	kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{
		kv("bgHist", []any{omap.Of("ver", 1.0, "at", "t1", "key", key, "snap", sn)}), kv("phanTho", mustDecode(t, ptCost)),
	}, "FindProjData", []any{omap.Of("ma_da", "DA")})}
	return New(Deps{Repo: f, Lines: &viewLines{}, Access: acc}), f
}

func TestItemScopePTGiaCost(t *testing.T) {
	pt := itemAccess{tabs: "*", hide: "pt"}
	// đọc: không lọt giá cost, CK nhà thầu, % LN mục tiêu, thành tiền giá cost (bảng + bản chụp + key); CK khách, đơn giá giữ
	s, _ := ptCostSvc(t, pt)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	j := mustJSON(t, r)
	for _, x := range []string{`125000`, `250000`, `100000`, `200000`, `"ckNT":20`, `ckNT\":20`, `"mkPct":20`, `mkPct\":20`} {
		if strings.Contains(j, x) {
			t.Errorf("còn lọt %s\n%s", x, j)
		}
	}
	for _, x := range []string{`"ckKH":5`, `"dg":120000`, `"giaNCC":0`} {
		if !strings.Contains(j, x) {
			t.Errorf("mất %s\n%s", x, j)
		}
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	if k, _ := snapKey(jsval.AsMap(e.Val("snap"))); k != e.Val("key") {
		t.Errorf("key lệch bản chụp:\n%s\n%s", k, e.Val("key"))
	}

	sum := func(j string) string {
		out := []string{}
		for _, r := range ptRows(jsval.AsArray(mustDecode(t, j))) {
			g := func(k string) string { return jsval.S(r.it.Val(k)) }
			out = append(out, r.n+":"+g("giaNCC")+":"+g("ckNT")+":"+g("mkPct")+":"+g("dgnt")+":"+g("ckKH")+":"+g("_ttCost"))
		}
		return strings.Join(out, " ")
	}
	row := func(a []any) *omap.Map { return jsval.AsMap(jsval.AsArray(jsval.AsMap(a[0]).Val("items"))[0]) }
	// ghi khi bị ẩn: số bị ẩn giữ theo bản lưu, cố ghi bị bỏ qua; đổi đơn giá -> % LN mục tiêu tính lại từ giá nhà thầu thật
	for _, c := range []struct {
		name string
		edit func(a []any)
		want string
	}{
		{"không đổi", nil, "Xây:125000:20:20:100000:5:250000"},
		{"cố ghi giá cost / CK nhà thầu / % LN", func(a []any) { row(a).Set("giaNCC", 1.0).Set("ckNT", 99.0).Set("mkPct", 300.0) },
			"Xây:125000:20:20:100000:5:250000"},
		{"xoá khoá giá cost", func(a []any) { row(a).Delete("giaNCC") }, "Xây:125000:20:20:100000:5:250000"},
		{"đổi đơn giá + CK khách", func(a []any) { row(a).Set("dg", 150000.0).Set("mkPct", 0.0).Set("ckKH", 10.0) },
			"Xây:125000:20:50:100000:10:250000"},
		{"thêm dòng mới", func(a []any) {
			jsval.AsMap(a[0]).Set("items", append(jsval.AsArray(jsval.AsMap(a[0]).Val("items")),
				omap.Of("n", "Mới", "dg", 5.0, "giaNCC", 7.0, "ckNT", 3.0, "mkPct", 9.0, "ckKH", 2.0, "_ttCost", 14.0)))
		}, "Xây:125000:20:20:100000:5:250000 Mới:0:0:0::2:"},
	} {
		s, f := ptCostSvc(t, pt)
		v := stripPT(mustDecode(t, ptCost)).([]any)
		if c.edit != nil {
			c.edit(v)
		}
		got, err := isSet(t, s, f, "phanTho", v)
		if err != nil || sum(got) != c.want {
			t.Errorf("bị ẩn, %s: %s, muốn %s (%v)", c.name, sum(got), c.want, err)
		}
	}
	// thấy nhưng bị bỏ quyền sửa giá nhà thầu: giá cost / CK nhà thầu theo bản lưu, dòng mới theo gửi lên
	s, f := ptCostSvc(t, itemAccess{tabs: "boc", deny: "boc.ptDgnt"})
	v := mustDecode(t, ptCost).([]any)
	row(v).Set("giaNCC", 1.0).Set("ckNT", 50.0).Set("mkPct", 70.0)
	jsval.AsMap(v[0]).Set("items", append(jsval.AsArray(jsval.AsMap(v[0]).Val("items")), omap.Of("n", "Mới", "giaNCC", 7.0)))
	if got, err := isSet(t, s, f, "phanTho", v); err != nil || sum(got) != "Xây:125000:20:20:100000:5:250000 Mới:7:::::" {
		t.Errorf("bỏ quyền sửa dgnt: %s %v", sum(got), err)
	}
	// lịch sử báo giá: bản mới dựng từ bản đã bỏ số được điền đủ giá cost và thành tiền giá cost
	s, _ = ptCostSvc(t, pt)
	r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	old := jsval.AsArray(r.Val("bgHist"))
	sn := jsval.AsMap(omap.DeepClone(jsval.AsMap(old[0]).Val("snap")))
	s, f = ptCostSvc(t, pt)
	got, err := isSet(t, s, f, "bgHist", append(append([]any(nil), old...), omap.Of("ver", 2.0, "at", "t2", "key", "x", "snap", sn)))
	if err != nil {
		t.Fatal(err)
	}
	arr := jsval.AsArray(mustDecode(t, got))
	if len(arr) != 2 || jsval.AsMap(arr[1]).Val("key") != jsval.AsMap(arr[0]).Val("key") {
		t.Errorf("bản chụp mới phải được điền đủ số:\n%s", got)
	}
}

func TestItemScopeWriteHist(t *testing.T) {
	acc := itemAccess{tabs: "*", hide: "von giaNCC pt"}
	s, _ := isSvc(t, acc)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	// giao diện của người bị ẩn: bản cũ đã bỏ số + bản mới dựng từ dòng đã bỏ số
	old := jsval.AsArray(r.Val("bgHist"))
	h := blobHide{von: true, gia: true, pt: true}
	sn := jsval.AsMap(omap.DeepClone(jsval.AsMap(old[0]).Val("snap")))
	in := append(append([]any(nil), old...), omap.Of("ver", 2.0, "at", "t2", "key", "client", "snap", sn))
	s, f := isSvc(t, acc)
	got, err := isSet(t, s, f, "bgHist", in)
	if err != nil {
		t.Fatal(err)
	}
	want := isHist(t)
	arr := jsval.AsArray(mustDecode(t, got))
	if len(arr) != 2 || mustJSON(t, arr[0]) != mustJSON(t, want) {
		t.Fatalf("bản đã lưu bị đổi:\n%s\n%s", mustJSON(t, arr[0]), mustJSON(t, want))
	}
	n := jsval.AsMap(arr[1])
	if n.Val("key") != want.Val("key") || n.Val("ver") != 2.0 {
		t.Errorf("bản mới phải được điền đủ số:\n%s\n%s", mustJSON(t, n), want.Val("key"))
	}
	// key của bản mới sau khi đọc lại khớp khoá giao diện của người bị ẩn
	if k, _ := snapKey(sn); stripKey(jsval.AsString(n.Val("key")), h) != k {
		t.Errorf("key đọc lại lệch")
	}
	// gửi danh sách rỗng không làm mất lịch sử; null bị từ chối
	s, f = isSvc(t, acc)
	if got, err := isSet(t, s, f, "bgHist", []any{}); err != nil || got != mustJSON(t, []any{want}) {
		t.Errorf("gửi rỗng: %s %v", got, err)
	}
	s, f = isSvc(t, acc)
	if _, err := isSet(t, s, f, "bgHist", nil); err == nil || err.Error() != msgBlob {
		t.Errorf("gửi null: %v", err)
	}
	// 20 bản, 10 bản mới nhất còn bản chụp
	var many []any
	for i := 1; i <= 25; i++ {
		many = append(many, omap.Of("ver", float64(i), "at", "x", "snap", omap.Of("lines", []any{})))
	}
	v, err := s.mergeHist(kdCtx(), "DA", many[:24], many, h, h)
	if err != nil {
		t.Fatal(err)
	}
	ra := jsval.AsArray(v)
	if len(ra) != 20 || jsval.AsMap(ra[0]).Val("ver") != 6.0 || jsval.AsMap(ra[9]).Val("snap") != nil || jsval.AsMap(ra[10]).Val("snap") == nil {
		t.Errorf("cắt lịch sử sai: %s", mustJSON(t, v))
	}
}

func TestItemScopeVat(t *testing.T) {
	acc := itemAccess{tabs: "boc chiphi", deny: "boc.kpiVat chiphi.kpiVat"}
	proj := func(acc itemAccess) (*Service, *fakeRepo) {
		f := &fakeRepo{ret: omap.Of("FindProject", []any{omap.Of("ma_da", "DA", "vat_pct", 8.0)}, "FindProjData", []any{omap.Of("ma_da", "DA")},
			"ListProjDataKV", []any{omap.Of("khoa", "vatHm", "gia_tri", omap.Of("3.1", 5.0))})}
		return New(Deps{Repo: f, Access: acc}), f
	}
	const msg = "Bạn chưa được cấp quyền sửa VAT ở QS"
	for _, c := range []struct {
		acc itemAccess
		vat float64
		ok  bool
	}{{acc, 10, false}, {acc, 8, true}, {itemAccess{tabs: "boc duan", deny: "boc.kpiVat"}, 10, true}, {itemAccess{tabs: "*"}, 10, true}} {
		s, _ := proj(c.acc)
		_, err := s.UpdateProjectFor(kdCtx(), kdStaff(), "DA", omap.Of("vat", c.vat))
		if (err == nil) != c.ok || (err != nil && err.Error() != msg) {
			t.Errorf("VAT %v (%+v): %v", c.vat, c.acc, err)
		}
	}
	s, _ := proj(acc)
	if _, err := s.RequestProjectEdit(kdCtx(), kdStaff(), "DA", omap.Of("vat", 10.0), nil); err == nil || err.Error() != msg {
		t.Errorf("yêu cầu sửa VAT: %v", err)
	}
	for _, c := range []struct{ k, in, want, err string }{
		{"vatHm", `{"3.1":5}`, "", ""}, {"vatHm", `{"3.1":9}`, "", msg}, {"ptVat", `8`, "", ""},
	} {
		s, f := proj(acc)
		got, err := isSet(t, s, f, c.k, mustDecode(t, c.in))
		m := ""
		if err != nil {
			m = err.Error()
		}
		if got != c.want || m != c.err {
			t.Errorf("%s %s: %q %q", c.k, c.in, got, m)
		}
	}
}

// Lỗi đọc quyền: đọc phải hỏng (không trả số 0), ghi không chạy.
func TestItemScopeReadErr(t *testing.T) {
	acc := itemAccess{tabs: "*", err: errors.New("db hỏng")}
	s, f := isSvc(t, acc)
	if r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err == nil || err.Error() != "db hỏng" || r != nil {
		t.Errorf("GetProjDataFor: %v %v", r, err)
	}
	for _, k := range []string{"bgHist", "phanTho", "cpCfg", "mhExtra", "mhPay"} {
		if got, err := isSet(t, s, f, k, mustDecode(t, "[]")); err == nil || got != "" {
			t.Errorf("%s: %q %v", k, got, err)
		}
	}
	b := New(Deps{Repo: &fakeRepo{}, Catalog: &viewCatalog{}, Lines: &viewLines{}, Access: acc})
	if r, err := b.BootstrapFor(context.Background(), kdStaff(), "DA"); err == nil || r != nil {
		t.Errorf("BootstrapFor: %v %v", r, err)
	}
}

// "_an": chỉ có khi bị ẩn, ở cuối object, không lưu được như khoá dữ liệu.
func TestItemScopeAnKey(t *testing.T) {
	for _, c := range []struct{ hide, want string }{{"", ""}, {"von", `["von"]`}, {"pt von giaNCC", `["von","giaNCC","pt"]`}} {
		s, _ := isSvc(t, itemAccess{tabs: "*", hide: c.hide})
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		ks := r.Keys()
		if c.want == "" {
			if r.Has(anKey) {
				t.Errorf("không bị ẩn mà có %s", anKey)
			}
		} else if ks[len(ks)-1] != anKey || mustJSON(t, r.Val(anKey)) != c.want {
			t.Errorf("%s: %v %s", c.hide, ks, mustJSON(t, r.Val(anKey)))
		}
	}
	s, f := isSvc(t, itemAccess{tabs: "*"})
	if got, err := isSet(t, s, f, anKey, []any{"von"}); err == nil || got != "" {
		t.Errorf("_an không được lưu: %s %v", got, err)
	}
}

// Quyền được trả lại khi trang còn giữ bản đã bỏ số: client gửi kèm nhóm bị ẩn lúc đọc -> số đang lưu không mất.
func TestItemScopeStaleClaim(t *testing.T) {
	read := func(hide string) *omap.Map {
		s, _ := isSvc(t, itemAccess{tabs: "*", hide: hide})
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	open := itemAccess{tabs: "*"}
	r := read("von giaNCC pt")
	an := r.Val(anKey)
	for k, want := range map[string]string{
		"phanTho": mustJSON(t, mustDecode(t, isPT)), "cpCfg": `{"x":1,"minBien":20,"bienMT":{"pct":35}}`,
		"mhExtra": `{"N1":{"rows":[{"id":"r1","ten":"a","donGia":500}],"note":"n"}}`, "bgHist": mustJSON(t, []any{isHist(t)}),
	} {
		s, f := isSvc(t, open)
		if got, err := isSet(t, s, f, k, r.Val(k), an); err != nil || got != want {
			t.Errorf("%s:\n %s\n %s (%v)", k, got, want, err)
		}
		// không khai / khai sai kiểu: như cũ
		for _, bad := range []any{nil, "von", []any{"lạ", 1.0}} {
			s, f = isSvc(t, open)
			if got, err := isSet(t, s, f, k, r.Val(k), bad); err != nil || got != mustJSON(t, r.Val(k)) {
				t.Errorf("%s khai %v: %s (%v)", k, bad, got, err)
			}
		}
	}
	// số mới mà bản đang lưu chưa có: người được xem gõ thì giữ
	s, f := isSvc(t, open)
	in := `{"N1":{"rows":[{"id":"r1","donGia":0},{"id":"r2","donGia":7}]}}`
	if got, err := isSet(t, s, f, "mhExtra", mustDecode(t, in), an); err != nil || got != `{"N1":{"rows":[{"id":"r1","donGia":500},{"id":"r2","donGia":7}]}}` {
		t.Errorf("mhExtra dòng mới: %s %v", got, err)
	}
	s, f = isSvc(t, open)
	pt := append(append([]any(nil), jsval.AsArray(r.Val("phanTho"))...), mustDecode(t, `{"t":"C","items":[{"n":"Mới","dvt":"m","dg":5,"dgnt":3,"lnPct":40}]}`))
	if got, err := isSet(t, s, f, "phanTho", pt, an); err != nil || !strings.Contains(got, `"dgnt":60`) || !strings.Contains(got, `"dgnt":3,"lnPct":40`) {
		t.Errorf("phanTho dòng mới: %s %v", got, err)
	}
	// mhPay: không ghép được -> 403 khi bản đang lưu sẽ bị đổi
	for _, c := range []struct{ in, want, err string }{
		{`{"N1":[]}`, "", msgStale}, {`{"N1":[{"pct":50,"tien":900}]}`, `{"N1":[{"pct":50,"tien":900}]}`, ""},
	} {
		s, f := isSvc(t, open)
		got, err := isSet(t, s, f, "mhPay", mustDecode(t, c.in), []any{"von"})
		m := ""
		if err != nil {
			m = err.Error()
		}
		if got != c.want || m != c.err {
			t.Errorf("mhPay %s: %s %s", c.in, got, m)
		}
	}
	f = &fakeRepo{ret: omap.Of("ListProjDataKV", []any{}, "FindProjData", []any{omap.Of("ma_da", "DA")})}
	if got, err := isSet(t, New(Deps{Repo: f, Access: open}), f, "mhPay", mustDecode(t, `{"N1":[1]}`), []any{"von"}); err != nil || got != `{"N1":[1]}` {
		t.Errorf("mhPay chưa lưu: %s %v", got, err)
	}
	// khai không nới được quyền đang bị ẩn
	s, f = isSvc(t, itemAccess{tabs: "*", hide: "von"})
	if got, err := isSet(t, s, f, "cpCfg", mustDecode(t, `{"minBien":1}`), []any{}); err != nil || got != `{"minBien":20,"bienMT":{"pct":35}}` {
		t.Errorf("khai rỗng khi đang bị ẩn: %s %v", got, err)
	}
	// cổng REST (body.an) và rpc (tham số cuối) đều nhận
	a := kdStaff()
	for _, gate := range []string{"rest", "rpc"} {
		s, f := isSvc(t, open)
		if gate == "rpc" {
			reg := rpc.NewRegistry()
			s.RegisterRPC(reg)
			if _, err := reg.Call(kdCtx(), "setProjData", a, "DA", "cpCfg", omap.Of("x", 2.0), []any{"von"}); err != nil {
				t.Fatal(err)
			}
		} else {
			gin.SetMode(gin.TestMode)
			e := gin.New()
			e.Use(func(c *gin.Context) { actor.Set(c, a) })
			e.Use(middleware.JSONBody(1 << 20))
			s.RegisterRoutes(e.Group("/api/v1"))
			w := httptest.NewRecorder()
			q := httptest.NewRequest("PUT", "/api/v1/projects/DA/data/cpCfg", strings.NewReader(`{"giaTri":{"x":2},"an":["von"]}`))
			q.Header.Set("Content-Type", "application/json")
			e.ServeHTTP(w, q)
			if w.Code != 200 {
				t.Fatalf("PUT: %d %s", w.Code, w.Body.String())
			}
		}
		x := jsval.AsMap(f.log[len(f.log)-1])
		args := jsval.AsArray(x.Val("a"))
		if got := mustJSON(t, jsval.AsMap(args[len(args)-1]).Val("gia_tri")); got != `{"x":2,"minBien":20,"bienMT":{"pct":35}}` {
			t.Errorf("%s: %s", gate, got)
		}
	}
}
