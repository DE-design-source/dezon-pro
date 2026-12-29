package assistant

// Bộ công cụ của Dezbot (đọc + đề xuất ghi, proposal.go) dạng danh bạ: mỗi file tools_*.go khai công cụ của mình trong init() bằng register(toolSpec{...}).
// Cổng chung (runTool) làm cho MỌI công cụ: tên lạ -> {"error"}; kiểm quyền xem tab (Tabs) TRƯỚC khi đọc dữ liệu; lỗi nghiệp vụ
// 400 / 403 / 404 của module chủ -> {"error"} cho model tự nói ra (lỗi khác: request lỗi); kết quả đi qua scrub (bỏ khoá liên hệ /
// bí mật, chép sâu nên không sửa dữ liệu của module chủ). Bộ chọn (toolsFor): chỉ gửi công cụ người hỏi có quyền tab, gồm công cụ
// chung (Show rỗng) + công cụ của tab đang mở; chưa biết tab thì gửi mọi công cụ được phép.
// Helper dùng chung: argStr / argInt (tools.go), canTab / canAny / itemOff, memo, whitelist, fitRows / fit, hidden(), softErr.

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// toolSpec: 1 công cụ cho model.
type toolSpec struct {
	Name   string         // tên model gọi (camelCase, duy nhất trong danh bạ)
	Desc   string         // mô tả cho model (tiếng Việt, nói rõ khi nào dùng)
	Params *gemini.Schema // tham số (gemini.TypeObject, dùng obj(...)); nil = không tham số
	Tabs   []string       // tab QS (khoá catalog.json) cần quyền xem, đủ 1 tab là được; rỗng = cổng chung không kiểm tab
	Show   []string       // tab đang mở thì gửi công cụ; rỗng = công cụ chung, luôn gửi (khi có quyền Tabs)
	NoTab  string         // câu báo khi không có quyền tab; "" = "Bạn không có quyền xem tab <tên tab đầu của Tabs>"
	// Công cụ ĐỀ XUẤT ghi (proposal.go): Act = thao tác quyền cần (create | edit | delete | approve) ở ít nhất 1 tab của ActTabs
	// (nil = Tabs); LineTabAct = chỉ kiểm theo đúng lineTab(t, Act) giống lúc chạy và qsGuard. Thiếu quyền thì không gửi công cụ
	// và runTool trả {"error"}. Run dựng thẻ bằng newProposal + t.offer, không ghi.
	Act        string
	ActTabs    []string
	LineTabAct bool
	// Allow: quyền riêng ngoài ma trận tab (vd quyền sửa / duyệt sản phẩm của tài khoản); "" = được, khác "" = câu báo. Thiếu
	// quyền thì như Act: không gửi công cụ, runTool trả {"error"}. nil = không kiểm thêm.
	Allow func(ctx context.Context, t *turn) (string, error)
	Run   func(ctx context.Context, t *turn, args map[string]any) (any, error)
}

// gate: quyền thao tác của công cụ đề xuất (Act ở ActTabs, rồi Allow); "" = được.
func (sp *toolSpec) gate(ctx context.Context, t *turn) (string, error) {
	if sp.Act != "" {
		tabs := sp.actTabs()
		if sp.LineTabAct {
			tabs = []string{lineTab(t, sp.Act)}
		}
		if msg, err := needAct(ctx, t, sp.Act, tabs...); err != nil || msg != "" {
			return msg, err
		}
	}
	if sp.Allow != nil {
		return sp.Allow(ctx, t)
	}
	return "", nil
}

func (sp *toolSpec) actTabs() []string {
	if sp.ActTabs != nil {
		return sp.ActTabs
	}
	return sp.Tabs
}

func (sp *toolSpec) noTabMsg() string {
	if sp.NoTab != "" {
		return sp.NoTab
	}
	return "Bạn không có quyền xem tab " + tabLabels[sp.Tabs[0]]
}

// registry: tên -> công cụ (chỉ ghi trong init(), sau đó chỉ đọc).
var registry = map[string]*toolSpec{}

// register: khai 1 công cụ (gọi trong init()). Trùng tên / thiếu tên / thiếu Run / tab lạ -> panic lúc khởi động.
func register(sp toolSpec) {
	if sp.Name == "" || sp.Run == nil {
		panic("assistant: công cụ thiếu Name hoặc Run")
	}
	if registry[sp.Name] != nil {
		panic("assistant: trùng tên công cụ " + sp.Name)
	}
	if sp.Act != "" && (actVN[sp.Act] == "" || sp.Act == "view" || len(sp.actTabs()) == 0) {
		panic("assistant: công cụ đề xuất " + sp.Name + " thiếu Act / ActTabs hợp lệ")
	}
	for _, tab := range append(append(append([]string{}, sp.Tabs...), sp.Show...), sp.ActTabs...) {
		if tabLabels[tab] == "" {
			panic(fmt.Sprintf("assistant: công cụ %s có tab lạ %q", sp.Name, tab))
		}
	}
	registry[sp.Name] = &sp
}

// specs: mọi công cụ, xếp theo tên (thứ tự gửi Gemini ổn định).
func specs() []*toolSpec {
	out := make([]*toolSpec, 0, len(registry))
	for _, sp := range registry {
		out = append(out, sp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// toolsFor: công cụ gửi Gemini cho người hỏi ở tab đang mở (tab "" = chưa biết: mọi công cụ được phép).
func (s *Service) toolsFor(ctx context.Context, t *turn, tab string) ([]gemini.Tool, error) {
	t.init(s)
	var out []gemini.Tool
	for _, sp := range specs() {
		if tab != "" && len(sp.Show) > 0 && !contains(sp.Show, tab) {
			continue
		}
		if len(sp.Tabs) > 0 {
			ok, err := canAny(ctx, t, sp.Tabs...)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		msg, err := sp.gate(ctx, t)
		if err != nil {
			return nil, err
		}
		if msg != "" {
			continue
		}
		out = append(out, gemini.Tool{Name: sp.Name, Description: sp.Desc, Parameters: sp.Params})
	}
	return out, nil
}

// runTool: chạy 1 lệnh của model. Kết quả {"error"} là lỗi để model đọc; error trả về là lỗi hệ thống (request lỗi).
func (s *Service) runTool(ctx context.Context, t *turn, c gemini.FunctionCall) (any, error) {
	t.init(s)
	sp := registry[c.Name]
	if sp == nil {
		return errRes("Không có công cụ " + clean(c.Name, 64)), nil
	}
	if len(sp.Tabs) > 0 {
		ok, err := canAny(ctx, t, sp.Tabs...)
		if err != nil {
			return nil, err
		}
		if !ok {
			return errRes(sp.noTabMsg()), nil
		}
	}
	if msg, err := sp.gate(ctx, t); err != nil || msg != "" {
		if err != nil {
			return nil, err
		}
		return errRes(msg), nil
	}
	args := c.Args
	if args == nil {
		args = map[string]any{}
	}
	res, err := sp.Run(ctx, t, args)
	if err != nil {
		return softErr(err)
	}
	return scrub(res), nil
}

// ───────────── trạng thái theo lượt ─────────────

// init: gắn Service và bộ nhớ đệm cho turn (turn dựng tay trong test chỉ có a).
func (t *turn) init(s *Service) {
	if t.s == nil {
		t.s = s
	}
	if t.can == nil {
		t.can = map[string]bool{}
	}
	if t.memo == nil {
		t.memo = map[string]any{}
	}
}

// memo: kết quả đọc theo khoá, chỉ đọc 1 lần mỗi câu hỏi (vd "lines|DA-1"). Lỗi không lưu.
func memo[T any](t *turn, key string, read func() (T, error)) (T, error) {
	if v, ok := t.memo[key]; ok {
		r, _ := v.(T) // giá trị đã lưu có thể là interface nil (vd CatRules nil = không giới hạn): ép kiểu thẳng sẽ panic
		return r, nil
	}
	v, err := read()
	if err != nil {
		return v, err
	}
	t.memo[key] = v
	return v, nil
}

// tabAlias: Danh sách dự án / Đơn vị thiết kế dùng quyền tab Dự án, Nhà cung cấp dùng quyền Danh sách sản phẩm với tài khoản
// chưa phân quyền N21, Gửi yêu cầu báo giá dùng quyền Bóc tách (như canTab của pages/QS/state/store.js).
var tabAlias = map[string]string{"dsduan": "duan", "dsntk": "duan", "dsncc": "sanpham", "guibaogia": "boc"}

// canTab: người hỏi xem được tab QS không (đọc 1 lần mỗi câu hỏi). "congty" (Cài đặt > Công ty) chỉ super, như giao diện.
// Lỗi đọc quyền -> trả lỗi (request lỗi), không coi là được.
func canTab(ctx context.Context, t *turn, tab string) (bool, error) {
	if v, ok := t.can[tab]; ok {
		return v, nil
	}
	ok, err := canTabRaw(ctx, t, tab)
	if err != nil {
		return false, err
	}
	t.can[tab] = ok
	return ok, nil
}

func canTabRaw(ctx context.Context, t *turn, tab string) (bool, error) {
	if tab == "congty" {
		return t.a != nil && t.a.IsSuper(), nil
	}
	acc := t.s.access
	if acc == nil {
		return false, nil
	}
	ok, err := acc.Can(ctx, t.a, "qs", tab, "view")
	if err != nil || ok {
		return ok, err
	}
	al := tabAlias[tab]
	if al == "" {
		return false, nil
	}
	if ok, err = acc.LegacyAny(ctx, t.a, "qs"); err != nil || !ok {
		return false, err
	}
	return acc.Can(ctx, t.a, "qs", al, "view")
}

// canAny: xem được ít nhất 1 tab trong tabs.
func canAny(ctx context.Context, t *turn, tabs ...string) (bool, error) {
	for _, tab := range tabs {
		ok, err := canTab(ctx, t, tab)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// itemOff: mục nhỏ item của tab QS bị bỏ xem với người hỏi (contracts.ItemDenied; lỗi đọc quyền = bị bỏ).
func itemOff(ctx context.Context, t *turn, tab, item string) bool {
	k := "item|" + tab + "/" + item
	if v, ok := t.memo[k]; ok {
		return v.(bool)
	}
	d := contracts.ItemDenied(t.s.access, ctx, t.a, "qs", tab, item, "view")
	t.memo[k] = d
	return d
}

// ───────────── đưa dữ liệu cho model ─────────────

// anQuyen: giá trị thay cho số / trường bị ẩn theo quyền (không gửi 0, không gửi số thật).
const anQuyen = "bị ẩn theo quyền"

// hidden: giá trị đặt vào khoá bị ẩn theo quyền.
func hidden() string { return anQuyen }

// maxRows: số dòng tối đa mỗi danh sách trong 1 kết quả công cụ.
const maxRows = 40

// whitelist: object mới chỉ gồm các khoá keys có trong src (theo thứ tự keys). Chữ: cắt maxStr ký tự, bỏ <<< >>>; số / bool giữ
// nguyên; null / object / mảng bỏ qua (danh sách con tự chép bằng whitelist riêng).
func whitelist(src *omap.Map, keys ...string) *omap.Map {
	o := omap.New()
	if src == nil {
		return o
	}
	for _, k := range keys {
		v, ok := src.Get(k)
		if !ok {
			continue
		}
		switch x := v.(type) {
		case string:
			o.Set(k, clean(x, maxStr))
		case float64, bool:
			o.Set(k, x)
		case int:
			o.Set(k, float64(x))
		case int64:
			o.Set(k, float64(x))
		}
	}
	return o
}

// fitRows: {"total": n, key: tối đa limit dòng (limit <= 0 hoặc > maxRows = maxRows), "conLai": số dòng bị cắt (chỉ khi > 0)},
// rồi cắt thêm theo maxResult byte (fit). Tổng / số liệu khác tự đặt thêm vào object trả về.
func fitRows(key string, rows []any, limit int) *omap.Map {
	if limit <= 0 || limit > maxRows {
		limit = maxRows
	}
	if rows == nil {
		rows = []any{}
	}
	n := len(rows)
	shown := rows
	if n > limit {
		shown = rows[:limit]
	}
	o := omap.Of("total", float64(n), key, shown)
	if n > len(shown) {
		o.Set("conLai", float64(n-len(shown)))
	}
	fit(o, key)
	if arr := jsval.AsArray(o.Val(key)); len(arr) < n {
		o.Set("conLai", float64(n-len(arr)))
	}
	return o
}

// softErr: lỗi nghiệp vụ 400 / 403 / 404 của module chủ -> {"error": câu lỗi} cho model; lỗi khác trả lên (request lỗi).
func softErr(err error) (any, error) {
	switch st, _ := apperr.Status(err); st {
	case 400, 403, 404:
		return errRes(clip(err.Error(), maxStr)), nil
	}
	return nil, err
}

// scrubKeys: khoá (chữ thường, bỏ "_" "-") không bao giờ gửi Gemini dù công cụ lỡ chép: liên hệ, định danh, bí mật.
var scrubKeys = map[string]bool{
	"sdt": true, "dienthoai": true, "sodienthoai": true, "phone": true, "tel": true, "email": true, "mail": true, "zalo": true,
	"diachi": true, "address": true, "mst": true, "masothue": true, "taxcode": true, "stk": true, "sotaikhoan": true,
	"taikhoannganhang": true, "nganhang": true, "bank": true, "lienhe": true, "contact": true, "contacts": true, "cccd": true,
	"cmnd": true, "password": true, "matkhau": true, "pass": true, "pw": true, "khachsdt": true, "daidien": true,
	"nguoidaidien": true, "hotline": true, "fax": true, "mobile": true, "didong": true, "chutk": true,
}

// scrubPart: khoá chứa các chuỗi này cũng bị bỏ.
var scrubPart = []string{"token", "webhook", "secret", "apikey", "password", "matkhau", "sdt", "email", "diachi", "lienhe", "dienthoai",
	"phone", "taikhoan", "nganhang", "bank", "prompt", "accesskey", "privatekey", "vapid"}

// freeKeys: khoá chữ tự do (ghi chú, mô tả, lý do...) người dùng có thể gõ kèm SĐT / email / số tài khoản: che trước khi gửi.
var freeKeys = map[string]bool{"ghichu": true, "gc": true, "note": true, "notes": true, "mota": true, "lydo": true, "noidung": true,
	"ykien": true, "phanhoi": true, "binhluan": true, "nhanxet": true}

var (
	reEmail   = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	reLongNum = regexp.MustCompile(`(^|[^\d.,])\d{9,}`)                    // số tài khoản / MST / SĐT viết liền
	rePhone   = regexp.MustCompile(`(^|[^\d.,])(\+84|0)([ .\-]?\d){8,11}`) // SĐT có dấu cách / chấm (số tiền không bắt đầu bằng 0)
)

// redactFree: che email, SĐT, dãy số dài trong chữ tự do; số tiền "12.000.000" giữ nguyên.
func redactFree(s string) string {
	s = reEmail.ReplaceAllString(s, "(đã ẩn email)")
	s = reLongNum.ReplaceAllString(s, "${1}(đã ẩn số)")
	return rePhone.ReplaceAllString(s, "${1}(đã ẩn số)")
}

func scrubKey(k string) bool {
	n := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k))
	if scrubKeys[n] {
		return true
	}
	for _, p := range scrubPart {
		if strings.Contains(n, p) {
			return true
		}
	}
	return false
}

// scrub: bản chép sâu của v không còn khoá scrubKey (object lồng nhau, mảng); chữ ở khoá freeKeys qua redactFree.
func scrub(v any) any {
	switch x := v.(type) {
	case *omap.Map:
		if x == nil {
			return x
		}
		o := omap.New()
		x.Each(func(k string, val any) {
			if !scrubKey(k) {
				o.Set(k, scrubVal(k, val))
			}
		})
		return o
	case map[string]any:
		o := omap.New()
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !scrubKey(k) {
				o.Set(k, scrubVal(k, x[k]))
			}
		}
		return o
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = scrub(e)
		}
		return out
	case []*omap.Map:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = scrub(e)
		}
		return out
	}
	return v
}

func scrubVal(k string, v any) any {
	if s, ok := v.(string); ok && freeKeys[strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k))] {
		return redactFree(s)
	}
	return scrub(v)
}

// obj: schema tham số dạng object (req = khoá bắt buộc).
func obj(req []string, props map[string]*gemini.Schema) *gemini.Schema {
	return &gemini.Schema{Type: gemini.TypeObject, Properties: props, Required: req}
}

// projectArg: mã dự án của lệnh (khoá "projectCode"); trống -> dự án đang mở trên giao diện (t.maDA).
func projectArg(t *turn, args map[string]any) string {
	if c := argStr(args, "projectCode"); c != "" {
		return c
	}
	return t.maDA
}

// projectOf: dự án code của công ty đang làm việc (ProjectReader lọc công ty; đọc 1 lần mỗi câu hỏi). Công cụ theo dự án PHẢI gọi
// trước khi đọc dữ liệu con (đơn hàng, tờ bìa, dữ liệu phụ...). msg != "": trả errRes(msg) cho model (thiếu mã / không thấy, kể
// cả dự án công ty khác).
func projectOf(ctx context.Context, t *turn, code string) (p *omap.Map, msg string, err error) {
	if code == "" {
		return nil, "Thiếu mã dự án", nil
	}
	if t.s.projects == nil {
		return nil, "Không tìm thấy dự án " + code, nil
	}
	p, err = memo(t, "project|"+code, func() (*omap.Map, error) { return t.s.projects.GetProjectFor(ctx, t.a, code) })
	if err != nil {
		return nil, "", err
	}
	if p == nil {
		return nil, "Không tìm thấy dự án " + code, nil
	}
	return p, "", nil
}

// projectWritable: dự án chia sẻ Dezon (dungChung: true) chỉ xem -> câu báo 403.
func projectWritable(p *omap.Map) string {
	if p != nil && p.Val("dungChung") == true {
		return contracts.MsgDezonShareRO
	}
	return ""
}

// linesOf: dòng bóc tách của dự án code đã cắt theo quyền (LineViewer.GetLinesFor), đọc 1 lần mỗi câu hỏi; chưa nối -> rỗng.
// Gọi sau projectOf. Dòng có "_an" = bị ẩn giá theo người tạo; số nhạy cảm bị ẩn là 0 (vẫn còn khoá): xem t.hid / itemOff.
func linesOf(ctx context.Context, t *turn, code string) ([]any, error) {
	if t.s.lines == nil {
		return []any{}, nil
	}
	return memo(t, "lines|"+code, func() ([]any, error) { return t.s.lines.GetLinesFor(ctx, t.a, code) })
}

// projDataOf: dữ liệu phụ của dự án code ("__cty" = cài đặt công ty) đã cắt theo quyền (ProjectDataViewer.GetProjDataFor), đọc
// 1 lần mỗi câu hỏi; chưa nối -> rỗng. Chỉ chép khoá cần dùng (whitelist): túi này còn cài đặt công ty, kdOptions...
func projDataOf(ctx context.Context, t *turn, code string) (*omap.Map, error) {
	if t.s.projData == nil {
		return omap.New(), nil
	}
	return memo(t, "projData|"+code, func() (*omap.Map, error) {
		m, err := t.s.projData.GetProjDataFor(ctx, t.a, code)
		if m == nil && err == nil {
			m = omap.New()
		}
		return m, err
	})
}
