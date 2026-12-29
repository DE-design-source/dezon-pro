package assistant

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// withSpec: thêm tạm 1 công cụ vào danh bạ trong 1 test.
func withSpec(t *testing.T, sp toolSpec) {
	t.Helper()
	register(sp)
	t.Cleanup(func() { delete(registry, sp.Name) })
}

func toolNamesOf(ts []gemini.Tool) string {
	var b []string
	for _, x := range ts {
		b = append(b, x.Name)
	}
	return strings.Join(b, ",")
}

// Bộ chọn: công cụ chung luôn gửi; công cụ theo tab chỉ gửi khi đúng tab (tab "" = gửi hết); không có quyền tab thì không gửi.
func TestToolsForSelector(t *testing.T) {
	ran := 0
	run := func(ctx context.Context, t *turn, args map[string]any) (any, error) {
		ran++
		return omap.Of("ok", true), nil
	}
	withSpec(t, toolSpec{Name: "zzMuaHang", Desc: "x", Tabs: []string{"muahang"}, Show: []string{"muahang"}, Run: run})
	withSpec(t, toolSpec{Name: "zzChiPhi", Desc: "x", Tabs: []string{"chiphi"}, Show: []string{"chiphi", "boc"}, Run: run})
	s := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"chiphi": true}}, newData(), nil)
	got := func(tab string) string {
		ts, err := s.toolsFor(ctxCo(), &turn{a: staff}, tab)
		if err != nil {
			t.Fatal(err)
		}
		return toolNamesOf(ts)
	}
	// so theo danh bạ thật: công cụ chung (Show rỗng) luôn có; công cụ theo tab chỉ ở tab của nó; zz* là công cụ thử
	has := func(list, name string) bool { return contains(strings.Split(list, ","), name) }
	for _, tab := range []string{"muahang", "boc", ""} {
		g := got(tab)
		for _, sp := range specs() {
			if strings.HasPrefix(sp.Name, "zz") || contains(sp.Tabs, "chiphi") || contains(sp.Tabs, "congty") {
				continue
			}
			// công cụ có Allow (quyền riêng của tài khoản, vd sửa / duyệt sản phẩm): nguồn giả không cấp quyền nên không gửi
			want := sp.Allow == nil && (len(sp.Show) == 0 || tab == "" || contains(sp.Show, tab))
			if has(g, sp.Name) != want {
				t.Errorf("tab %q: công cụ %s có = %v, muốn %v (%s)", tab, sp.Name, !want, want, g)
			}
		}
		if has(g, "zzMuaHang") != (tab != "boc") {
			t.Errorf("tab %q: zzMuaHang sai (%s)", tab, g)
		}
		if has(g, "zzChiPhi") || has(g, "costSummary") || has(g, "companyInfo") {
			t.Errorf("tab %q: lọt công cụ không có quyền (%s)", tab, g)
		}
	}
	// không quyền tab: không gửi, và gọi thẳng cũng bị chặn trước khi chạy
	if g := runView(s, nil, "", "", "zzChiPhi", nil); g != `{"error":"Bạn không có quyền xem tab Chi phí"}` {
		t.Errorf("gọi công cụ không có quyền: %s", g)
	}
	if ran != 0 {
		t.Errorf("không có quyền mà vẫn chạy %d lần", ran)
	}
	// lỗi đọc quyền: lỗi hệ thống, không coi là được
	s.access = &fakeAccess{canErr: errors.New("mất kết nối")}
	if _, err := s.toolsFor(ctxCo(), &turn{a: staff}, "muahang"); err == nil {
		t.Error("lỗi đọc quyền phải trả lỗi")
	}
}

// Chat gửi Gemini đúng bộ công cụ theo tab đang mở và nhận dự án đang mở từ context.projectCode.
func TestChatToolsByTabAndContext(t *testing.T) {
	withSpec(t, toolSpec{Name: "zzMuaHang", Desc: "x", Tabs: []string{"muahang"}, Show: []string{"muahang"},
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return omap.Of("maDA", projectArg(t, args), "tab", t.tab), nil
		}})
	var sent [][]gemini.Tool
	ai := &toolsAI{fakeAI: fakeAI{script: []*gemini.Reply{calls(call("zzMuaHang", nil)), say("ok")}}, sent: &sent}
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	s.ai = ai
	b := omap.Of("tab", "muahang", "context", omap.Of("projectCode", "DA-1"), "messages", []any{omap.Of("role", "user", "text", "đơn?")})
	r, err := s.Chat(ctxCo(), staff, b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("projectCode") != "DA-1" {
		t.Errorf("projectCode: %v", r.Val("projectCode"))
	}
	if len(sent) == 0 || !strings.Contains(toolNamesOf(sent[0]), "zzMuaHang") {
		t.Errorf("thiếu công cụ của tab đang mở: %v", sent)
	}
	if !strings.Contains(ai.allHist(), `[zzMuaHang] {"maDA":"DA-1","tab":"muahang"}`) {
		t.Errorf("công cụ không nhận dự án / tab đang mở: %s", ai.allHist())
	}
	if !strings.Contains(ai.system[0], "Tab đang mở: Mua hàng") {
		t.Errorf("prompt thiếu tab: %s", ai.system[0])
	}
	// projectCode ở gốc body thắng context; context sai kiểu -> 400
	if p, err := readProjectCode(omap.Of("projectCode", "A", "context", omap.Of("projectCode", "B"))); p != "A" || err != nil {
		t.Errorf("gốc body: %q %v", p, err)
	}
	if _, err := readProjectCode(omap.Of("context", "x")); code(err) != 400 {
		t.Errorf("context sai kiểu: %v", err)
	}
	if _, err := readProjectCode(omap.Of("context", omap.Of("projectCode", 5.0))); code(err) != 400 {
		t.Errorf("mã dự án sai kiểu: %v", err)
	}
}

// toolsAI: fakeAI ghi lại bộ công cụ mỗi lần gọi.
type toolsAI struct {
	fakeAI
	sent *[][]gemini.Tool
}

func (f *toolsAI) Chat(ctx context.Context, model, system string, history []gemini.Message, tools []gemini.Tool, opt gemini.ChatOptions) (*gemini.Reply, error) {
	*f.sent = append(*f.sent, tools)
	return f.fakeAI.Chat(ctx, model, system, history, tools, opt)
}

// Cổng chung: lỗi 400 / 403 / 404 của module chủ -> {"error"}; lỗi khác -> lỗi hệ thống; kết quả bị scrub (chép sâu).
func TestRunToolSoftErrAndScrub(t *testing.T) {
	var fail error
	src := omap.Of("ten", "A", "sdt", "0909", "nested", []any{omap.Of("email", "x@y", "soDienThoai", "1", "ok", 1.0)},
		"larkWebhook", "http://hook", "dia_chi", "HN", "lienHe", omap.Of("ten", "B"))
	withSpec(t, toolSpec{Name: "zzSoft", Desc: "x", Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
		if fail != nil {
			return nil, fail
		}
		return src, nil
	}})
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	if g := runView(s, nil, "", "", "zzSoft", nil); g != `{"ten":"A","nested":[{"ok":1}]}` {
		t.Errorf("scrub: %s", g)
	}
	if !src.Has("sdt") || !jsMapHas(src.Val("nested"), "email") {
		t.Error("scrub sửa dữ liệu gốc")
	}
	for st, want := range map[int]string{403: `{"error":"cấm"}`, 404: `{"error":"cấm"}`, 400: `{"error":"cấm"}`} {
		fail = apperr.E(st, "cấm")
		if g := runView(s, nil, "", "", "zzSoft", nil); g != want {
			t.Errorf("%d: %s", st, g)
		}
	}
	fail = errors.New("database hỏng")
	if g := runView(s, nil, "", "", "zzSoft", nil); g != "ERR:database hỏng" {
		t.Errorf("lỗi hệ thống: %s", g)
	}
}

func jsMapHas(v any, k string) bool {
	arr, _ := v.([]any)
	return len(arr) > 0 && arr[0].(*omap.Map).Has(k)
}

// legacyFake: tài khoản chưa phân quyền N21, chỉ có quyền tab cho trước.
type legacyFake struct {
	fakeAccess
	tabs map[string]bool
}

func (f *legacyFake) Can(ctx context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	return module == "qs" && f.tabs[tab], nil
}
func (f *legacyFake) LegacyAny(ctx context.Context, a *actor.Actor, module string) (bool, error) {
	return true, nil
}

// canTab: tab dsduan / dsntk theo tab Dự án, dsncc theo Danh sách sản phẩm, guibaogia theo Bóc tách với tài khoản cũ; congty chỉ super; đọc quyền 1 lần.
func TestCanTabAliasAndCache(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	s.access = &legacyFake{tabs: map[string]bool{"duan": true}}
	tt := &turn{a: staff}
	tt.init(s)
	for tab, want := range map[string]bool{"dsduan": true, "dsntk": true, "dsncc": false, "duan": true, "boc": false, "guibaogia": false, "congty": false} {
		if ok, err := canTab(ctxCo(), tt, tab); ok != want || err != nil {
			t.Errorf("%s: %v %v", tab, ok, err)
		}
	}
	s.access = &legacyFake{tabs: map[string]bool{"boc": true}}
	tb := &turn{a: staff}
	tb.init(s)
	if ok, err := canTab(ctxCo(), tb, "guibaogia"); !ok || err != nil {
		t.Errorf("guibaogia theo boc: %v %v", ok, err)
	}
	sup := &turn{a: &actor.Actor{UID: 1.0, U: "root", R: "super"}}
	sup.init(s)
	if ok, _ := canTab(ctxCo(), sup, "congty"); !ok {
		t.Error("super phải xem được congty")
	}
	n := 0
	v, err := memo(tt, "k", func() (int, error) { n++; return 7, nil })
	v2, _ := memo(tt, "k", func() (int, error) { n++; return 8, nil })
	if v != 7 || v2 != 7 || n != 1 || err != nil {
		t.Errorf("memo: %d %d %d", v, v2, n)
	}
}

// Helper đưa dữ liệu: whitelist chỉ chép khoá cho phép (chữ đã làm sạch), fitRows cắt dòng + "conLai", hidden() là chuỗi cố định.
func TestWhitelistFitRowsHidden(t *testing.T) {
	src := omap.Of("ten", "<<<A>>>", "sl", 2.0, "ok", true, "sdt", "1", "con", omap.Of("x", 1.0), "n", 3)
	if g, _ := omap.MarshalString(whitelist(src, "n", "ten", "sl", "ok", "con", "thieu")); g != `{"n":3,"ten":"A","sl":2,"ok":true}` {
		t.Errorf("whitelist: %s", g)
	}
	rows := make([]any, 45)
	for i := range rows {
		rows[i] = omap.Of("i", float64(i))
	}
	o := fitRows("dong", rows, 0)
	if o.Val("total") != 45.0 || o.Val("conLai") != 5.0 || len(o.Val("dong").([]any)) != 40 {
		t.Errorf("fitRows: %v %v", o.Val("total"), o.Val("conLai"))
	}
	if o := fitRows("dong", rows[:3], 10); o.Has("conLai") || o.Val("total") != 3.0 {
		t.Errorf("fitRows ít dòng: %v", o.Keys())
	}
	big := make([]any, 40)
	for i := range big {
		big[i] = omap.Of("t", strings.Repeat("x", 600))
	}
	if o := fitRows("dong", big, 40); o.Val("conLai") == nil || len(o.Val("dong").([]any))+int(o.Val("conLai").(float64)) != 40 {
		t.Errorf("fitRows theo byte: %v", o.Val("conLai"))
	}
	if hidden() != "bị ẩn theo quyền" {
		t.Error(hidden())
	}
}

// Danh bạ: mọi công cụ có mô tả, schema object (hoặc nil), tab hợp lệ; tên trùng / tab lạ -> panic.
func TestRegistrySane(t *testing.T) {
	for _, sp := range specs() {
		if sp.Desc == "" || (sp.Params != nil && sp.Params.Type != gemini.TypeObject) {
			t.Errorf("công cụ %s thiếu mô tả / schema sai", sp.Name)
		}
		if len(sp.Tabs) == 0 && sp.NoTab != "" {
			t.Errorf("công cụ %s có NoTab mà không có Tabs", sp.Name)
		}
	}
	mustPanic := func(name string, sp toolSpec) {
		defer func() {
			if recover() == nil {
				t.Errorf("%s: phải panic", name)
			}
		}()
		register(sp)
	}
	run := func(ctx context.Context, t *turn, args map[string]any) (any, error) { return nil, nil }
	mustPanic("trùng tên", toolSpec{Name: "listProjects", Run: run})
	mustPanic("tab lạ", toolSpec{Name: "zzLa", Tabs: []string{"khong-co"}, Run: run})
	mustPanic("thiếu Run", toolSpec{Name: "zzRun"})
	delete(registry, "zzLa")
}

// projectOf / linesOf / projDataOf: kiểm dự án của công ty, đọc 1 lần mỗi câu hỏi.
func TestProjectHelpers(t *testing.T) {
	d := newData()
	v := &fakeView{projData: map[string]*omap.Map{"DA-1": omap.Of("cpCfg", omap.New())}}
	s := newSvcView(nil, &fakeAccess{}, d, v)
	tt := &turn{a: staff}
	tt.init(s)
	ctx := ctxCo()
	if _, msg, err := projectOf(ctx, tt, ""); msg != "Thiếu mã dự án" || err != nil {
		t.Errorf("thiếu mã: %q %v", msg, err)
	}
	if _, msg, _ := projectOf(ctx, tt, "DA-9"); msg != "Không tìm thấy dự án DA-9" {
		t.Errorf("không thấy: %q", msg)
	}
	for i := 0; i < 2; i++ {
		if p, msg, err := projectOf(ctx, tt, "DA-1"); p == nil || msg != "" || err != nil {
			t.Fatalf("DA-1: %v %q %v", p, msg, err)
		}
		if ls, err := linesOf(ctx, tt, "DA-1"); len(ls) != 3 || err != nil {
			t.Fatalf("lines: %d %v", len(ls), err)
		}
		if pd, err := projDataOf(ctx, tt, "DA-1"); !pd.Has("cpCfg") || err != nil {
			t.Fatalf("projData: %v", err)
		}
	}
	if d.reads != 3 || len(v.calls) != 1 {
		t.Errorf("phải đọc 1 lần mỗi nguồn: data %d, view %v", d.reads, v.calls)
	}
	if pd, _ := projDataOf(ctx, tt, "__cty"); pd == nil || pd.Len() != 0 {
		t.Error("không có dữ liệu phải ra object rỗng")
	}
}

// memo đọc lần 2 khoá đã lưu giá trị interface nil (vd CatRules nil = không giới hạn hạng mục) không được panic.
func TestMemoNilInterface(t *testing.T) {
	tr := &turn{}
	tr.init(&Service{})
	reads := 0
	read := func() (error, error) { reads++; return nil, nil }
	for i := 0; i < 2; i++ {
		v, err := memo(tr, "nil", read)
		if v != nil || err != nil {
			t.Fatalf("lần %d: %v %v", i, v, err)
		}
	}
	if reads != 1 {
		t.Fatalf("đọc %d lần, muốn 1", reads)
	}
}
