package assistant

// Công cụ ĐỀ XUẤT ghi dòng bóc tách (proposal.go): proposeLineUpdate (số lượng, đơn giá bán, ghi chú, phòng, tầng),
// proposeAddProduct (thêm sản phẩm vào dự án), proposeLineDelete. Không ghi gì: chỉ kiểm quyền như giao diện (state/qsGuard.js:
// thao tác theo lineTab, cột theo mục nhỏ, hạng mục theo CatRules, dòng "_an" theo lib/lineOwner.js) rồi dựng thẻ; giao diện ghi
// khi người dùng bấm Xác nhận (components/dezbot/exec_boc.js). Chỉ dự án đang mở (thẻ của dự án khác giao diện không ghi).

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// bocTabs: tab có bảng dòng bóc tách (như LINE_TABS của qsAccess.js).
var bocTabs = []string{"boc", "chiphi", "export", "muahang", "duan"}

// bocCatTabs: tab có quyền theo hạng mục (CatRules).
var bocCatTabs = map[string]bool{"boc": true, "chiphi": true, "export": true}

// bocField: 1 trường dòng sửa được qua đề xuất. arg = tham số công cụ, field = khoá của dòng, item = mục nhỏ (cột) của tab,
// an = khoá "_an" chặn sửa trường (dòng bị ẩn giá theo người tạo).
// srv = mục nhỏ máy chủ dùng để chặn ghi trường đó (takeoff/item_scope.go lineFields): tab đang mở không có mục item (vd Mua hàng)
// thì vẫn bị chặn như lúc Xác nhận.
type bocField struct {
	arg, field, item, nhan string
	so                     bool
	an                     []string
	srv                    []bocItem
}

// bocItem: 1 mục nhỏ ở 1 tab.
type bocItem struct{ tab, item string }

func bocAt(item string, tabs ...string) []bocItem {
	out := make([]bocItem, len(tabs))
	for i, tab := range tabs {
		out[i] = bocItem{tab, item}
	}
	return out
}

var bocFields = []bocField{
	{arg: "soLuong", field: "soLuong", item: "soLuong", nhan: "Số lượng", so: true, srv: bocAt("soLuong", "boc", "chiphi", "export", "duan")},
	{arg: "donGia", field: "donGiaBan", item: "donGia", nhan: "Đơn giá bán", so: true, an: []string{"donGia", "donGiaBan"},
		srv: append(append(bocAt("donGia", "boc", "chiphi", "export", "duan"), bocAt("lnPct", "boc", "chiphi", "export", "duan")...),
			append(append(bocAt("markup", "boc", "chiphi", "export"), bocAt("margin", "boc", "chiphi", "export")...), bocAt("lnVnd", "boc", "chiphi", "export")...)...)},
	{arg: "ghiChu", field: "ghiChu", item: "ghiChu", nhan: "Ghi chú", srv: bocAt("ghiChu", "boc", "export")},
	{arg: "khuVuc", field: "khuVuc", item: "khuVuc", nhan: "Phòng", srv: bocAt("khuVuc", "boc", "export", "duan")},
	{arg: "tang", field: "tang", nhan: "Tầng"},
}

// bocBanCols: các cột cho phép sửa giá bán ở tab boc / chiphi / export (khớp qsGuard.js BAN_COLS).
var bocBanCols = []string{"donGia", "markup", "margin", "lnVnd"}

// normTang: chuẩn hoá khoảng trắng và "Chưa phân tầng" (không phân biệt hoa thường / dấu) thành "" để không tạo tầng rác.
func normTang(s string) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if qscore.Normalize(s) == "CHUA PHAN TANG" {
		return ""
	}
	return s
}

// projectFloors: danh sách tầng hiện có theo đúng thứ tự floorsList (cur.tangTuTao rồi lines[].tang, bỏ trống / khử trùng chính xác).
func projectFloors(p *omap.Map, lines []any) []string {
	var out []string
	seen := map[string]bool{}
	add := func(raw string) {
		t := normTang(raw)
		if t == "" || seen[t] {
			return
		}
		seen[t] = true
		out = append(out, t)
	}
	if p != nil {
		for _, part := range strings.Split(jsval.S(p.Val("tangTuTao")), "|") {
			add(part)
		}
	}
	for _, x := range lines {
		if l := jsval.AsMap(x); l != nil {
			add(jsval.S(l.Val("tang")))
		}
	}
	return out
}

// resolveProjectTang: ánh xạ tên tầng về đúng tầng hiện có (so khớp không phân biệt hoa/thường & dấu) để không tạo tầng trùng.
// Nếu chưa tồn tại: upperNew=true viết hoa như addFloorName (bocActions.js).
func resolveProjectTang(raw string, existing []string, upperNew bool) (string, bool) {
	t := normTang(raw)
	if t == "" {
		return "", true
	}
	for _, ex := range existing {
		if ex == t {
			return ex, true
		}
	}
	nt := qscore.Normalize(t)
	for _, ex := range existing {
		if qscore.Normalize(ex) == nt {
			return ex, true
		}
	}
	if upperNew {
		return strings.ToUpper(t), false
	}
	return t, false
}

// bocLocked: cột của trường bị bỏ sửa ở tab đang mở (như qsGuard), hoặc máy chủ sẽ chặn ghi (như takeoff itemLocked: có mục bị bỏ
// và không còn tab nào vừa sửa được vừa còn mục đó).
func bocLocked(ctx context.Context, t *turn, tab string, f bocField) bool {
	if f.field == "donGiaBan" {
		switch tab {
		case "duan":
			if fieldLocked(ctx, t, tab, "donGia", "") {
				return true
			}
		case "boc", "chiphi", "export":
			allLocked := true
			for _, c := range bocBanCols {
				if !fieldLocked(ctx, t, tab, c, "") {
					allLocked = false
					break
				}
			}
			if allLocked {
				return true
			}
		}
	} else if f.item != "" && fieldLocked(ctx, t, tab, f.item, "") {
		return true
	}
	denied := make([]bool, len(f.srv))
	n := 0
	for i, it := range f.srv {
		if fieldLocked(ctx, t, it.tab, it.item, "") {
			denied[i] = true
			n++
		}
	}
	if n == 0 {
		return false
	}
	for i, it := range f.srv {
		if denied[i] {
			continue
		}
		if ok, err := canAct(ctx, t, it.tab, "edit"); err == nil && ok {
			return false
		}
	}
	return true
}

// bocCatLocked: kiểm quyền sửa cột theo hạng mục trên đúng tập tab máy chủ dùng (takeoff/cat_scope.go catLocked).
func bocCatLocked(cr contracts.CatRules, tab, nhom string, f bocField) bool {
	if cr == nil {
		return false
	}
	if bocCatTabs[tab] {
		if f.field == "donGiaBan" {
			allDenied := true
			for _, c := range bocBanCols {
				if !cr.Denied(tab, nhom, c, "edit") {
					allDenied = false
					break
				}
			}
			if allDenied {
				return true
			}
		} else if f.item != "" && cr.Denied(tab, nhom, f.item, "edit") {
			return true
		}
	}
	has := false
	for _, it := range f.srv {
		if !cr.Can(it.tab, "edit") {
			continue
		}
		has = true
		if !cr.Denied(it.tab, nhom, it.item, "edit") {
			return false
		}
	}
	return has
}

const msgAnXoa = "bị ẩn giá theo người tạo nên không xoá được"

// bocSelParams: tham số chọn dòng dùng chung (STT / lineId / bộ lọc).
func bocSelParams(m map[string]*gemini.Schema) map[string]*gemini.Schema {
	m["projectCode"] = str("Mã dự án; trống = dự án đang mở (chỉ đề xuất được cho dự án đang mở)")
	m["stt"] = &gemini.Schema{Type: gemini.TypeArray, Items: &gemini.Schema{Type: gemini.TypeNumber}, Description: "STT các dòng (cột stt của lineSummary)"}
	m["lineIds"] = &gemini.Schema{Type: gemini.TypeArray, Items: str("lineId"), Description: "Mã dòng nếu đã biết"}
	m["nhom"] = str("Lọc theo mã hạng mục (vd 3.2.6, gồm mã con)")
	m["q"] = str("Lọc theo từ khoá trong tên / mã SP / thương hiệu / phòng / NCC / ghi chú")
	m["theoTang"] = str("Lọc theo tầng hiện tại của dòng")
	return m
}

// bocOpen: dự án của lệnh phải là dự án đang mở; msg != "" -> errRes.
func bocOpen(ctx context.Context, t *turn, args map[string]any) (string, string, error) {
	code := projectArg(t, args)
	if t.maDA == "" {
		return "", "Chưa mở dự án nào: hãy mở dự án trên giao diện rồi hỏi lại", nil
	}
	if code != t.maDA {
		return "", "Chỉ đề xuất sửa được dự án đang mở (" + t.maDA + "): hãy mở dự án " + clean(code, 64) + " rồi hỏi lại", nil
	}
	p, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return "", msg, err
	}
	if m := projectWritable(p); m != "" {
		return "", m, nil
	}
	return code, "", nil
}

// bocCats: luật hạng mục khi tab có quyền theo hạng mục (nil = không giới hạn), đọc 1 lần mỗi câu hỏi (dùng chung memo với costCat).
func bocCats(ctx context.Context, t *turn, tab string) (contracts.CatRules, error) {
	if !bocCatTabs[tab] {
		return nil, nil
	}
	return costCat(ctx, t)
}

// bocPick: dòng xem được của dự án theo stt / lineIds / bộ lọc (dòng thuộc hạng mục bị ẩn ở tab bị bỏ). msg != "" -> errRes.
func bocPick(ctx context.Context, t *turn, code, tab string, args map[string]any) ([]*omap.Map, []string, string, error) {
	ids := map[string]bool{}
	for _, x := range jsval.AsArray(args["lineIds"]) {
		if s := strings.TrimSpace(jsval.S(x)); s != "" {
			ids[s] = true
		}
	}
	stts := map[string]bool{}
	for _, x := range jsval.AsArray(args["stt"]) {
		if f, ok := num(x); ok {
			stts[jsval.ToString(f)] = true
		}
	}
	nhom, ws, theoTang := argStr(args, "nhom"), words(argStr(args, "q")), argStr(args, "theoTang")
	if len(ids) == 0 && len(stts) == 0 && nhom == "" && len(ws) == 0 && theoTang == "" {
		return nil, nil, "Hãy chỉ rõ dòng: STT, lineId hoặc bộ lọc (hạng mục / từ khoá / tầng)", nil
	}
	ls, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, nil, "", err
	}
	cr, err := bocCats(ctx, t, tab)
	if err != nil {
		return nil, nil, "", err
	}
	var out []*omap.Map
	var warn []string
	seen := map[string]int{}
	for _, x := range ls {
		l := jsval.AsMap(x)
		if l == nil {
			continue
		}
		ln := jsval.S(l.Val("nhom"))
		if cr != nil && cr.Hidden(tab, ln) {
			continue
		}
		id, stt := jsval.S(l.Val("lineId")), jsval.S(l.Val("stt"))
		if len(ids) > 0 || len(stts) > 0 {
			if !ids[id] && !stts[stt] {
				continue
			}
		}
		if nhom != "" && !qscore.InCode(ln, nhom) {
			continue
		}
		if theoTang != "" && qscore.Normalize(l.Val("tang")) != qscore.Normalize(theoTang) {
			continue
		}
		if !matchAll(ws, hayOf(l, "ten", "maSP", "thuongHieu", "khuVuc", "ncc", "ghiChu")) {
			continue
		}
		if stts[stt] && !ids[id] {
			seen[stt]++
			if seen[stt] == 2 {
				warn = append(warn, "Có nhiều dòng cùng STT "+stt+": đã gồm cả các dòng đó")
			}
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return nil, nil, "Không có dòng nào khớp trong dự án " + code, nil
	}
	if len(out) > maxPropRows {
		return nil, nil, "Có " + jsval.ToString(float64(len(out))) + " dòng khớp, mỗi đề xuất tối đa 20 dòng: hãy lọc hẹp hơn", nil
	}
	return out, warn, "", nil
}

// bocMa: nhãn dòng hiện trên thẻ ("Dòng 3").
func bocMa(l *omap.Map) string { return "Dòng " + jsval.S(l.Val("stt")) }

// bocAttrs: thuộc tính phân biệt dòng trên thẻ (proposal.target -> chiTiet): tầng, phòng, mã SP, thương hiệu, NCC, đơn vị,
// hạng mục. Cột bị bỏ xem ở tab (mục nhỏ) hoặc trường bị ẩn theo người tạo ("_an") không đưa vào.
func bocAttrs(ctx context.Context, t *turn, tab string, l *omap.Map) []string {
	an := anSet(l)
	tang := strings.TrimSpace(jsval.S(l.Val("tang")))
	if tang == "" {
		tang = "Chưa phân tầng"
	}
	out := []string{"Tầng", tang}
	for _, c := range [][3]string{{"Phòng", "khuVuc", "khuVuc"}, {"Mã SP", "maSP", "maSP"}, {"Thương hiệu", "thuongHieu", "thuongHieu"},
		{"NCC", "ncc", "ncc"}, {"Đơn vị", "dvt", "dvt"}} {
		if an[c[1]] || itemOff(ctx, t, tab, c[2]) {
			continue
		}
		if v := attrStr(l.Val(c[1])); v != "" {
			out = append(out, c[0], v)
		}
	}
	if n := jsval.S(l.Val("nhom")); n != "" {
		if tn := treeName(n); tn != "" {
			n += " " + tn
		}
		out = append(out, "Hạng mục", n)
	}
	return out
}

// bocCur: giá trị hiện tại của trường (số / chữ).
func bocCur(l *omap.Map, f bocField) any {
	if f.so {
		v, _ := num(l.Val(f.field))
		return v
	}
	return jsval.S(l.Val(f.field))
}

func init() {
	register(toolSpec{Name: "proposeLineUpdate", Tabs: bocTabs, Act: "edit", LineTabAct: true,
		Desc: "ĐỀ XUẤT (chưa ghi) sửa tối đa 20 dòng bóc tách của dự án đang mở: số lượng, đơn giá bán, ghi chú, phòng, tầng. " +
			"Chọn dòng theo stt (lấy từ lineSummary), lineIds hoặc bộ lọc. Chỉ dùng khi người dùng yêu cầu rõ; người dùng phải bấm Xác nhận mới ghi.",
		Params: obj(nil, bocSelParams(map[string]*gemini.Schema{
			"soLuong": {Type: gemini.TypeNumber, Description: "Số lượng mới"},
			"donGia":  {Type: gemini.TypeNumber, Description: "Đơn giá bán mới (VND)"},
			"ghiChu":  str("Ghi chú mới (chuỗi rỗng = xoá ghi chú)"),
			"khuVuc":  str("Phòng / vị trí mới"),
			"tang":    str("Tầng mới (chuỗi rỗng = chưa phân tầng)"),
		})),
		Run: proposeLineUpdate})
	register(toolSpec{Name: "proposeLineDelete", Tabs: bocTabs, Act: "delete", LineTabAct: true,
		Desc: "ĐỀ XUẤT (chưa xoá) xoá tối đa 20 dòng bóc tách của dự án đang mở, chọn theo stt (lấy từ lineSummary), lineIds hoặc bộ lọc. " +
			"Chỉ dùng khi người dùng yêu cầu xoá rõ ràng; người dùng phải bấm Xác nhận xoá.",
		Params: obj(nil, bocSelParams(map[string]*gemini.Schema{})),
		Run:    proposeLineDelete})
	register(toolSpec{Name: "proposeAddProduct", Tabs: bocTabs,
		Act: "create", ActTabs: []string{"boc", "export", "muahang", "duan"}, LineTabAct: true,
		Desc: "ĐỀ XUẤT (chưa ghi) thêm 1 sản phẩm đã duyệt (hoặc công tác đã duyệt từ searchWorkItems, hoặc dòng tự nhập ngoài kho khi người dùng nêu rõ tên + đơn giá trước VAT) vào dự án đang mở. " +
			"Chỉ dùng khi người dùng yêu cầu rõ; người dùng phải bấm Xác nhận mới ghi.",
		Params: obj([]string{"ma"}, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"ma":          str("Khoá sản phẩm dạng sp:... (ưu tiên khi nhiều biến thể trùng mã), mã sản phẩm hoặc tên đầy đủ / tên hạng mục tự nhập"),
			"ctId":        str("ID công tác (nếu thêm công tác từ searchWorkItems)"),
			"soLuong":     {Type: gemini.TypeNumber, Description: "Số lượng dương (> 0, hỗ trợ số thập phân, mặc định 1)"},
			"dvt":         str("Đơn vị tính khi thêm công tác / mục tự nhập (vd m2, Gói, Bộ)"),
			"donGia":      {Type: gemini.TypeNumber, Description: "Đơn giá trước VAT (VND) CHỈ khi thêm mục tự nhập ngoài kho do người dùng cung cấp"},
			"ghiChu":      str("Ghi chú ngắn cho dòng tự nhập"),
			"tang":        str("Tầng; trống hoặc \"Chưa phân tầng\" = chưa phân tầng"),
			"nhom":        str("Mã hạng mục đặt dòng (vd 3.2.8 Cửa, 3.1 Phần thô); trống = theo ngành / công tác"),
		}),
		Run: proposeAddProduct})
}

func proposeLineUpdate(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code, msg, err := bocOpen(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	tab := lineTab(t, "edit")
	if msg, err := needAct(ctx, t, "edit", tab); err != nil || msg != "" {
		return errRes(msg), err
	}
	type want struct {
		f   bocField
		val any
	}
	var ws []want
	for _, f := range bocFields {
		v, ok := args[f.arg]
		if !ok || v == nil {
			continue
		}
		if bocLocked(ctx, t, tab, f) {
			return errRes("Bạn không được sửa cột " + f.nhan + " ở QS > " + tabLabels[tab]), nil
		}
		if f.so {
			n, ok := num(v)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
				return errRes(f.nhan + " không hợp lệ"), nil
			}
			ws = append(ws, want{f, n})
			continue
		}
		s := strings.TrimSpace(jsval.ToString(v))
		if f.field == "tang" {
			s = normTang(s)
		}
		if utf8.RuneCountInString(s) > maxPropStr {
			return errRes(f.nhan + " quá dài (tối đa 500 ký tự)"), nil
		}
		ws = append(ws, want{f, s})
	}
	if len(ws) == 0 {
		return errRes("Chưa nói sửa trường nào (soLuong, donGia, ghiChu, khuVuc, tang)"), nil
	}
	rows, warn, msg, err := bocPick(ctx, t, code, tab, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	pProj, _, err := projectOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	allLines, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	existingFloors := projectFloors(pProj, allLines)
	for i := range ws {
		if ws[i].f.field == "tang" {
			ws[i].val, _ = resolveProjectTang(jsval.S(ws[i].val), existingFloors, false)
		}
	}
	cr, err := costCat(ctx, t)
	if err != nil {
		return nil, err
	}
	p := newProposal("boc", "sua", "")
	for _, w := range warn {
		p.warn(w)
	}
	edits := []any{}
	same := 0
	for _, l := range rows {
		ma, an, nhom := bocMa(l), anSet(l), jsval.S(l.Val("nhom"))
		skip := ""
		for _, w := range ws {
			for _, k := range w.f.an {
				if an[k] {
					skip = ma + " bị ẩn giá theo người tạo nên không sửa " + w.f.nhan + " được"
				}
			}
			if skip == "" && bocCatLocked(cr, tab, nhom, w.f) {
				skip = ma + ": không được sửa cột " + w.f.nhan + " ở hạng mục này"
			}
		}
		if skip != "" {
			p.warn(skip)
			continue
		}
		truoc, fields := omap.New(), omap.New()
		for _, w := range ws {
			cur := bocCur(l, w.f)
			if cur == w.val {
				continue
			}
			truoc.Set(w.f.field, cur)
			fields.Set(w.f.field, w.val)
		}
		if fields.Len() == 0 {
			same++
			continue
		}
		p.target(jsval.S(l.Val("ten")), ma, bocAttrs(ctx, t, tab, l)...)
		fields.Each(func(k string, v any) {
			for _, w := range ws {
				if w.f.field == k {
					p.change(ma, k, w.f.nhan, truoc.Val(k), v)
				}
			}
		})
		edits = append(edits, p.item(omap.Of("lineId", jsval.S(l.Val("lineId")), "truoc", truoc, "fields", fields)))
	}
	if same > 0 {
		p.warn(jsval.ToString(float64(same)) + " dòng đã đúng giá trị này nên bỏ qua")
	}
	if len(edits) == 0 {
		return errRes("Không có dòng nào cần sửa" + bocWhy(p)), nil
	}
	nhan := make([]string, 0, len(ws))
	for _, w := range ws {
		nhan = append(nhan, strings.ToLower(w.f.nhan))
	}
	p.tieuDe = "Sửa " + strings.Join(nhan, ", ") + " " + jsval.ToString(float64(len(edits))) + " dòng"
	return t.offer(p.exec(omap.Of("maDA", code, "edits", edits)))
}

// bocWhy: lý do (cảnh báo) gắn sau câu lỗi.
func bocWhy(p *proposal) string {
	if len(p.canhBao) == 0 {
		return ""
	}
	return ": " + strings.Join(p.canhBao, "; ")
}

func proposeLineDelete(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code, msg, err := bocOpen(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	tab := lineTab(t, "delete")
	if msg, err := needAct(ctx, t, "delete", tab); err != nil || msg != "" {
		return errRes(msg), err
	}
	rows, warn, msg, err := bocPick(ctx, t, code, tab, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	p := newProposal("boc", "xoa", "")
	for _, w := range warn {
		p.warn(w)
	}
	lines := []any{}
	for _, l := range rows {
		ma := bocMa(l)
		if len(anSet(l)) > 0 {
			p.warn(ma + " " + msgAnXoa)
			continue
		}
		sl, _ := num(l.Val("soLuong"))
		ten := jsval.S(l.Val("ten"))
		p.target(ten+" (SL "+jsval.ToString(sl)+")", ma, bocAttrs(ctx, t, tab, l)...)
		item := omap.Of("lineId", jsval.S(l.Val("lineId")), "ten", ten, "soLuong", sl,
			"tang", jsval.S(l.Val("tang")), "khuVuc", jsval.S(l.Val("khuVuc")))
		if !itemOff(ctx, t, tab, "donGia") {
			dg, _ := num(l.Val("donGiaBan"))
			item.Set("donGiaBan", dg)
		}
		lines = append(lines, p.item(item))
	}
	if len(lines) == 0 {
		return errRes("Không có dòng nào xoá được" + bocWhy(p)), nil
	}
	p.warn("Các dòng sẽ bị xoá khỏi bóc tách của dự án " + code + " (hoàn tác được bằng Ctrl+Z ngay sau khi xoá)")
	p.tieuDe = "Xoá " + jsval.ToString(float64(len(lines))) + " dòng bóc tách"
	return t.offer(p.exec(omap.Of("maDA", code, "lines", lines)))
}

func proposeAddProduct(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code, msg, err := bocOpen(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	tab := lineTab(t, "create")
	if msg, err := needAct(ctx, t, "create", tab); err != nil || msg != "" {
		return errRes(msg), err
	}
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	q := argStr(args, "ma")
	if q == "" {
		return errRes("Thiếu mã hoặc tên sản phẩm"), nil
	}
	sl := 1.0
	if v, ok := args["soLuong"]; ok && v != nil {
		n, ok := num(v)
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 {
			return errRes("Số lượng không hợp lệ (phải lớn hơn 0)"), nil
		}
		sl = math.Round(n*10000) / 10000
	}
	tang := normTang(argStr(args, "tang"))
	if utf8.RuneCountInString(tang) > maxStr {
		return errRes("Tên tầng quá dài"), nil
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	dn := t.s.spDenied(ctx, t)
	ctIDArg := strings.TrimSpace(argStr(args, "ctId"))
	var found []*omap.Map
	if ctIDArg == "" {
		found = pdFind(rows, q, dn)
	}
	// Nhánh 1: Công tác (ctId != "" hoặc không thấy trong kho SP) — tuyệt đối KHÔNG chép giá DB (dg/dgnt) vào thucThi
	if ctIDArg != "" || len(found) == 0 {
		if t.s.workItems != nil {
			ctRows, err := memo(t, "pd|ct", func() ([]any, error) { return t.s.workItems.CtListFor(ctx, t.a) })
			if err != nil {
				return nil, err
			}
			var ctHits []*omap.Map
			ws := words(q)
			nq := qscore.Normalize(q)
			for _, r := range ctRows {
				c := jsval.AsMap(r)
				if c == nil || c.Val("daDuyet") != true {
					continue
				}
				cid := strings.TrimSpace(jsval.ToString(c.Val("id")))
				if ctIDArg != "" {
					if cid == ctIDArg {
						ctHits = []*omap.Map{c}
						break
					}
					continue
				}
				if len(ws) > 0 && matchAll(ws, hayOf(c, "ten", "maNhom", "hangMuc", "deMuc", "ncc", "maSP", "thongSo")) {
					ctHits = append(ctHits, c)
				}
			}
			if ctIDArg == "" && len(ctHits) > 1 {
				for _, c := range ctHits {
					if qscore.Normalize(jsval.S(c.Val("ten"))) == nq {
						ctHits = []*omap.Map{c}
						break
					}
				}
			}
			if len(ctHits) > 1 {
				var amb []string
				for i, c := range ctHits {
					if i == 8 {
						amb = append(amb, "... và "+jsval.ToString(float64(len(ctHits)-8))+" công tác nữa")
						break
					}
					amb = append(amb, clean(jsval.S(c.Val("ten")), 80)+" (ctId: "+jsval.ToString(c.Val("id"))+", "+ctNodeOf(c)+")")
				}
				return spAmb(errRes("Có "+jsval.ToString(float64(len(ctHits)))+" công tác khớp: hãy truyền đúng ctId"), amb), nil
			}
			if len(ctHits) == 1 {
				c := ctHits[0]
				cid := strings.TrimSpace(jsval.ToString(c.Val("id")))
				node := argStr(args, "nhom")
				if node != "" && treeName(node) == "" {
					return errRes("Không có hạng mục " + clean(node, 32)), nil
				}
				if node == "" {
					node = ctNodeOf(c)
				}
				cr, err := bocCats(ctx, t, tab)
				if err != nil {
					return nil, err
				}
				if node != "" && cr != nil && cr.Hidden(tab, node) {
					return errRes("Bạn không có quyền ở hạng mục " + treeName(node) + " (QS > " + tabLabels[tab] + ")"), nil
				}
				isPT := isPhanThoNode(node)
				if isPT {
					if msg, err := needAct(ctx, t, "edit", tab); err != nil || msg != "" {
						return errRes(msg), err
					}
				}
				pProj, _, err := projectOf(ctx, t, code)
				if err != nil {
					return nil, err
				}
				ls, err := linesOf(ctx, t, code)
				if err != nil {
					return nil, err
				}
				tang, coTang := resolveProjectTang(tang, projectFloors(pProj, ls), false)
				ten := clean(jsval.S(c.Val("ten")), 120)
				dvt := clean(argStr(args, "dvt"), 32)
				if dvt == "" {
					dvt = clean(jsval.S(c.Val("dvt")), 32)
				}
				if dvt == "" {
					dvt = "Gói"
				}
				loai := "congTac"
				if isPT {
					loai = "phanTho"
				}
				p := newProposal("boc", "them", "Thêm công tác "+clip(ten, 80)+" vào dự án "+code)
				p.target(ten, "")
				p.change("", "soLuong", "Số lượng", nil, sl)
				p.change("", "dvt", "Đơn vị", nil, dvt)
				tangHien := tang
				if tangHien == "" {
					tangHien = "Chưa phân tầng"
				}
				p.change("", "tang", "Tầng", nil, tangHien)
				p.change("", "nhom", "Hạng mục", nil, node+" "+treeName(node))
				if !coTang {
					p.warn("Tầng " + tang + " chưa có trong dự án: sẽ tạo tầng mới")
				}
				ex := omap.Of("maDA", code, "loai", loai, "ctId", cid, "ten", ten, "dvt", dvt, "soLuong", sl, "tang", tang, "nhom", node)
				return t.offer(p.exec(ex))
			}
		}
		if ctIDArg != "" {
			return errRes("Không tìm thấy công tác đã duyệt có mã " + clean(ctIDArg, 40)), nil
		}
		// Nhánh 2: Dòng tự nhập ngoài kho khi người dùng nêu rõ đơn giá trước VAT
		if dg, ok := num(args["donGia"]); ok && dg > 0 && !math.IsNaN(dg) && !math.IsInf(dg, 0) {
			dg = jsval.Round(dg)
			node := argStr(args, "nhom")
			if node != "" && treeName(node) == "" {
				return errRes("Không có hạng mục " + clean(node, 32)), nil
			}
			if node == "" {
				node = inferExternalNode("", q)
			}
			cr, err := bocCats(ctx, t, tab)
			if err != nil {
				return nil, err
			}
			if node != "" && cr != nil && cr.Hidden(tab, node) {
				return errRes("Bạn không có quyền ở hạng mục " + treeName(node) + " (QS > " + tabLabels[tab] + ")"), nil
			}
			isPT := isPhanThoNode(node)
			if isPT {
				if msg, err := needAct(ctx, t, "edit", tab); err != nil || msg != "" {
					return errRes(msg), err
				}
			}
			pProj, _, err := projectOf(ctx, t, code)
			if err != nil {
				return nil, err
			}
			ls, err := linesOf(ctx, t, code)
			if err != nil {
				return nil, err
			}
			tang, coTang := resolveProjectTang(tang, projectFloors(pProj, ls), false)
			dvt := clean(argStr(args, "dvt"), 32)
			if dvt == "" {
				dvt = "Gói"
			}
			ghiChu := clean(argStr(args, "ghiChu"), 200)
			loai := "tuNhap"
			if isPT {
				loai = "phanTho"
			}
			p := newProposal("boc", "them", "Thêm "+clip(q, 80)+" vào dự án "+code)
			p.target(q, "")
			p.change("", "soLuong", "Số lượng", nil, sl)
			p.change("", "dvt", "Đơn vị", nil, dvt)
			p.change("", "donGia", "Đơn giá (trước VAT)", nil, dg)
			tangHien := tang
			if tangHien == "" {
				tangHien = "Chưa phân tầng"
			}
			p.change("", "tang", "Tầng", nil, tangHien)
			p.change("", "nhom", "Hạng mục", nil, node+" "+treeName(node))
			if !coTang {
				p.warn("Tầng " + tang + " chưa có trong dự án: sẽ tạo tầng mới")
			}
			ex := omap.Of("maDA", code, "loai", loai, "ten", q, "dvt", dvt, "soLuong", sl, "donGia", dg, "tang", tang, "nhom", node, "ghiChu", ghiChu)
			return t.offer(p.exec(ex))
		}
		return errRes("Không tìm thấy sản phẩm / công tác " + clean(q, 64) + " (nếu thêm dòng tự nhập ngoài kho, truyền kèm donGia trước VAT)"), nil
	}
	if len(found) > 1 {
		var amb []string
		for i, x := range found {
			if i == 8 {
				amb = append(amb, "... và "+jsval.ToString(float64(len(found)-8))+" sản phẩm nữa")
				break
			}
			amb = append(amb, spPickInfo(x, dn))
		}
		return spAmb(errRes("Có "+jsval.ToString(float64(len(found)))+" sản phẩm khớp: chọn đúng biến thể theo khoá sp:..."), amb), nil
	}
	sp := found[0]
	if sp.Val("daDuyet") != true {
		return errRes("Sản phẩm chưa được duyệt — không đưa vào bóc tách được"), nil
	}
	node := argStr(args, "nhom")
	if node != "" && treeName(node) == "" {
		return errRes("Không có hạng mục " + clean(node, 32)), nil
	}
	if node == "" {
		node = nodeOfMuc(jsval.S(sp.Val("muc")))
	}
	cr, err := bocCats(ctx, t, tab)
	if err != nil {
		return nil, err
	}
	if node != "" && cr != nil && cr.Hidden(tab, node) {
		return errRes("Bạn không có quyền ở hạng mục " + treeName(node) + " (QS > " + tabLabels[tab] + ")"), nil
	}
	pProj, _, err := projectOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	ls, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	existingFloors := projectFloors(pProj, ls)
	tang, coTang := resolveProjectTang(tang, existingFloors, false)
	an := anSet(sp)
	maSP := jsval.S(sp.Val("ma"))
	hienMa := maSP
	if dn["ma"] || an["ma"] {
		hienMa = ""
	}
	ten := jsval.S(sp.Val("ten"))
	trung := false
	for _, x := range ls {
		l := jsval.AsMap(x)
		if l == nil {
			continue
		}
		lt := normTang(jsval.S(l.Val("tang")))
		if lt == tang {
			if tang == "" {
				coTang = true
			}
			if (maSP != "" && jsval.S(l.Val("maSP")) == maSP) || jsval.S(l.Val("ten")) == ten {
				trung = true
			}
		}
	}
	p := newProposal("boc", "them", "Thêm "+clip(ten, 80)+" vào dự án "+code)
	p.target(ten, hienMa)
	p.change("", "soLuong", "Số lượng", nil, sl)
	tangHien := tang
	if tangHien == "" {
		tangHien = "Chưa phân tầng"
	}
	p.change("", "tang", "Tầng", nil, tangHien)
	hm := "Theo đề mục đang chọn ở Bóc tách"
	if node != "" {
		hm = node + " " + treeName(node)
	}
	p.change("", "nhom", "Hạng mục", nil, hm)
	if !coTang {
		p.warn("Tầng " + tang + " chưa có trong dự án: sẽ tạo tầng mới")
	}
	if trung {
		p.warn("Dự án đã có dòng cùng sản phẩm ở tầng này: nếu cùng hạng mục và chưa ghi Phòng thì sẽ cộng dồn số lượng vào dòng đó")
	}
	ex := omap.Of("maDA", code, "recordId", jsval.S(sp.Val("recordId")), "ma", maSP, "ten", ten, "soLuong", sl, "tang", tang)
	if node != "" {
		ex.Set("nhom", node)
	}
	return t.offer(p.exec(ex))
}
