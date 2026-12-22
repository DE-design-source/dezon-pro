package assistant

// Công cụ costSummary (tab Chi phí) và dashKpi (tab Bảng điều khiển): tổng bán / vốn / lợi nhuận / biên tính ĐÚNG công thức của
// giao diện: lib/calc.js (ttVon_, ttBan_), lib/totals.js (cpTong_, cpGroupsOf_, cpWarn_, dashTotals_), lib/phantho.js
// (ptComputeAll), lib/quote.js (bgTong_ phần chiết khấu tổng, lineVatOwn_), components/OverviewTab.jsx (cộng nhiều dự án).
// Quyền: vốn bị ẩn (nhóm von, mục nhỏ kpiVon, giá nhà thầu pt bị ẩn mà phạm vi có dòng công tác / Phần thô) thì vốn, lợi nhuận,
// biên đều là hidden() (không trả cặp bán + lãi để suy ngược vốn). Dòng bị ẩn giá theo người tạo ("_an") không cộng vào tổng,
// đếm ở dongAnGia.

import (
	"context"
	"math"
	"sort"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// costMaxDash: số dự án tối đa dashKpi cộng trong 1 lần hỏi (mỗi dự án đọc dòng bóc tách + dữ liệu phụ).
const costMaxDash = 60

func init() {
	register(toolSpec{Name: "costSummary", Tabs: []string{"chiphi"}, Show: []string{"chiphi", "boc"},
		NoTab: "Bạn không có quyền xem tab Chi phí",
		Desc: "Tổng chi phí 1 dự án đúng số tab Chi phí: giá bán, chiết khấu báo giá, giá vốn, lợi nhuận, biên %, VAT, tổng thanh toán " +
			"(gồm Phần thô khi xem tất cả hoặc hạng mục 3.1), kèm tổng theo hạng mục và số dòng cảnh báo (lỗ, biên thấp, chưa có giá).",
		Params: obj(nil, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"hangMuc":     str("Mã hạng mục (vd 3.2.6, gồm hạng mục con) hoặc tên hạng mục; trống = tất cả"),
			"limit":       integer("Số hạng mục tối đa trong theoHangMuc, 1-40, mặc định 20")}),
		Run: costSummaryRun})
	register(toolSpec{Name: "dashKpi", Tabs: []string{"dash"}, Show: []string{"dash", "dsduan"},
		NoTab: "Bạn không có quyền xem tab Bảng điều khiển",
		Desc: "Số tổng toàn công ty đúng thẻ Biên lợi nhuận / Giá trị theo nhóm của Bảng điều khiển: cộng mọi dự án (mỗi dự án lấy " +
			"bản nháp đang mở hoặc bản nháp mới nhất): giá bán chưa VAT, giá vốn, lợi nhuận, biên %, tổng thanh toán, số dòng, giá trị theo nhóm hạng mục. " +
			"Lọc được theo trạng thái dự án / từ khoá.",
		Params: obj(nil, map[string]*gemini.Schema{
			"trangThai": {Type: gemini.TypeString, Description: "Trạng thái dự án; trống = tất cả", Format: "enum",
				Enum: []string{"Đang báo giá", "Đang thực hiện", "Đã thực hiện"}},
			"q":     str("Từ khoá trong tên dự án / tên khách"),
			"limit": integer("Số nhóm tối đa trong theoNhom, 1-40, mặc định 15")}),
		Run: dashKpiRun})
}

// ───────────── công thức dòng / Phần thô (mirror giao diện) ─────────────

// costNum = Number(v)||0 của JS.
func costNum(v any) float64 {
	f := jsval.ToNumber(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

// costTtBan = ttBan_: SL x round(giá bán x (1 - CK khách)).
func costTtBan(l *omap.Map) float64 {
	dg := jsval.Round(costNum(l.Val("donGiaBan")) * (1 - costNum(l.Val("ckKhach"))/100))
	return jsval.Round(costNum(l.Val("soLuong")) * dg)
}

// costTtVon = ttVon_: SL x giá đại lý. Giá bán lẻ (donGiaVon, nhóm giaNCC) bị ẩn = 0 nên dùng thành tiền vốn máy chủ đã tính
// (cùng công thức calc của takeoff) khi người hỏi chỉ bị ẩn giaNCC.
func costTtVon(t *turn, l *omap.Map) float64 {
	if t.hid.gia {
		return jsval.Round(costNum(l.Val("thanhTienVon")))
	}
	gdl := jsval.Round(costNum(l.Val("donGiaVon")) * (1 - costNum(l.Val("chietKhau"))/100))
	return jsval.Round(costNum(l.Val("soLuong")) * gdl)
}

// costLineVat = lineVatOwn_: VAT riêng của dòng (extra.vatPct); ok = false khi theo VAT dự án.
func costLineVat(l *omap.Map) (float64, bool) {
	x := jsval.GetPath(l, "extra", "vatPct")
	if jsval.IsNullish(x) || x == "" {
		return 0, false
	}
	f := jsval.ToNumber(x)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// costPtN = ptN: số giữ nguyên, chữ đọc kiểu VN (tkNum_).
func costPtN(v any) float64 {
	var f float64
	if jsval.IsNumber(v) {
		f = jsval.ToNumber(v)
	} else {
		f = qscore.ToNumber(v)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

func costPtDims(it *omap.Map) []float64 {
	var d []float64
	for _, f := range []string{"cd", "cr", "cc"} {
		if n := costPtN(it.Val(f)); n > 0 {
			d = append(d, n)
		}
	}
	return d
}

// costPtKl = ptKlTu_: (L x B x H hoặc diện tích) x hệ số (trống = 1), làm tròn 2 số lẻ.
func costPtKl(it *omap.Map) float64 {
	base := costPtN(it.Val("dt"))
	if d := costPtDims(it); len(d) > 0 {
		base = 1
		for _, x := range d {
			base *= x
		}
	}
	hs := 1.0
	if h := it.Val("hs"); !jsval.IsNullish(h) && h != "" {
		hs = costPtN(h)
	}
	return jsval.RoundTo(base*hs, 2)
}

// costPT = ptComputeAll: grand (thành tiền bán), contractor (thành tiền nhà thầu). Dòng / hạng mục diện tích bị ẩn giá theo người
// tạo ("_an", máy chủ đã đặt 0) không cộng (như dòng bóc tách "_an"), đếm ở an.
func costPT(arr []any) (grand, contractor float64, an int) {
	for _, x := range arr {
		sec := jsval.AsMap(x)
		if sec == nil {
			continue
		}
		mode := jsval.S(sec.Val("mode"))
		var sum, tt, ttnt float64
		for _, y := range jsval.AsArray(sec.Val("items")) {
			it := jsval.AsMap(y)
			if it == nil {
				continue
			}
			var kl float64
			if mode == "area" || mode == "area0" || len(costPtDims(it)) > 0 || costPtN(it.Val("dt")) > 0 {
				kl = costPtKl(it)
			} else {
				kl = costPtN(it.Val("kl"))
			}
			sum += kl
			if mode == "item" {
				if anSet(it) != nil {
					an++
					continue
				}
				dg := jsval.Round(costPtN(it.Val("dg")) * (1 - costPtN(it.Val("ckKH"))/100))
				tt += jsval.Round(kl * dg)
				ttnt += jsval.Round(kl * costPtN(it.Val("dgnt")))
			}
		}
		switch mode {
		case "area":
			tt, ttnt = jsval.Round(sum*costPtN(sec.Val("up"))), 0
			if anSet(sec) != nil {
				tt = 0
				an++
			}
		case "area0", "none":
			tt, ttnt = 0, 0
		}
		grand += tt
		contractor += ttnt
	}
	return grand, contractor, an
}

// ───────────── cpTong_ ─────────────

// costCtx = ctx của cpTong_ (projCtx_): VAT dự án, Phần thô, chiết khấu tổng báo giá.
type costCtx struct {
	vat     float64
	phanTho []any
	ck      float64
	ckVnd   bool
}

// costCtxOf: ctx của dự án p từ dữ liệu phụ pd. Kiểu chiết khấu chưa đặt ở bản nháp thì theo mặc định công ty (tuyGop_).
func costCtxOf(ctx context.Context, t *turn, p, pd *omap.Map) costCtx {
	c := costCtx{vat: costNum(p.Val("vat")), phanTho: jsval.AsArray(pd.Val("phanTho"))}
	bg := jsval.AsMap(pd.Val("bgCfg"))
	if bg == nil {
		return c
	}
	c.ck = math.Max(0, costNum(bg.Val("ck")))
	kieu := bg.Val("ckKieu")
	if jsval.IsNullish(kieu) && c.ck > 0 {
		if cty, err := projDataOf(ctx, t, "__cty"); err == nil {
			kieu = jsval.GetPath(cty, "bgTuy", "macDinh", "ckKieu")
		}
	}
	c.ckVnd = jsval.S(kieu) == "vnd"
	return c
}

// costTot: kết quả cpTong_ (+ đếm dòng bị ẩn giá, cờ vốn không đủ).
type costTot struct {
	n, anN                int
	von, ban, ck, net, ln float64
	bien, vat, total      float64
	ptBan, ptVon          float64
	hasPT, vonThieu       bool
}

// costTong = cpTong_(scope, hm, ctx): dòng + Phần thô (hm "" hoặc "3.1") - chiết khấu tổng (hm "") -> VAT -> tổng.
// Dòng "_an" không cộng. vonThieu: giá nhà thầu (pt) bị ẩn mà phạm vi có dòng công tác / Phần thô.
func costTong(t *turn, scope []*omap.Map, hm string, c costCtx) costTot {
	r := costTot{n: len(scope)}
	own := false
	for _, l := range scope {
		if _, ok := costLineVat(l); ok {
			own = true
		}
		if anSet(l) != nil {
			r.anN++
			continue
		}
		r.ban += costTtBan(l)
		r.von += costTtVon(t, l)
		if t.hid.pt && fromCt(l) {
			r.vonThieu = true
		}
	}
	if (hm == "" || hm == "3.1") && len(c.phanTho) > 0 {
		r.hasPT = true
		var an int
		r.ptBan, r.ptVon, an = costPT(c.phanTho)
		r.anN += an
		if t.hid.pt {
			r.vonThieu = true
		}
	}
	r.ban += r.ptBan
	if hm == "" {
		if c.ckVnd {
			r.ck = math.Min(r.ban, c.ck)
		} else {
			r.ck = jsval.Round(r.ban * math.Min(100, c.ck) / 100)
		}
	}
	r.net = r.ban - r.ck
	r.von += r.ptVon
	r.ln = r.net - r.von
	r.vat = jsval.Round(r.net * c.vat / 100)
	if r.ban > 0 && own {
		vd := r.ptBan * c.vat / 100
		for _, l := range scope {
			if anSet(l) != nil {
				continue
			}
			p, ok := costLineVat(l)
			if !ok {
				p = c.vat
			}
			vd += costTtBan(l) * p / 100
		}
		r.vat = jsval.Round(vd * r.net / r.ban)
	}
	if r.net > 0 {
		r.bien = r.ln / r.net * 100
	}
	r.total = r.net + r.vat
	return r
}

// ───────────── tiện ích chung ─────────────

// costMoney: đặt số tiền đã làm tròn hoặc hidden().
func costMoney(o *omap.Map, k string, ok bool, v float64) {
	if ok {
		o.Set(k, jsval.Round(v))
	} else {
		o.Set(k, hidden())
	}
}

// costPct: % một số lẻ hoặc hidden().
func costPct(o *omap.Map, k string, ok bool, v float64) {
	if ok {
		o.Set(k, jsval.RoundTo(v, 1))
	} else {
		o.Set(k, hidden())
	}
}

// costNodeName = nodeName: tên hạng mục theo cây (mã tờ bìa = mã TREE), không có thì chính mã.
func costNodeName(code string) string {
	if n := coverName[code]; n != "" {
		return n
	}
	if n := treeName(code); n != "" {
		return n
	}
	return code
}

// costInNode = inNode_: dòng thuộc hạng mục code (gồm hạng mục con).
func costInNode(l *omap.Map, code string) bool {
	c := jsval.S(l.Val("nhom"))
	return code == "" || c == code || strings.HasPrefix(c, code+".")
}

// costHmCode: tham số hạng mục -> mã cây. Mã (số và dấu chấm) giữ nguyên; tên thì tìm trùng rồi chứa (bỏ dấu). "" = không thấy.
func costHmCode(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.Trim(s, "0123456789.") == "" {
		return strings.Trim(s, ".")
	}
	n := qscore.Normalize(s)
	codes := make([]string, 0, len(coverName))
	for c := range coverName {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		if qscore.Normalize(coverName[c]) == n {
			return c
		}
	}
	for _, c := range codes {
		if strings.Contains(qscore.Normalize(coverName[c]), n) {
			return c
		}
	}
	return ""
}

func costLines(rows []any) []*omap.Map {
	out := make([]*omap.Map, 0, len(rows))
	for _, r := range rows {
		if l := jsval.AsMap(r); l != nil {
			out = append(out, l)
		}
	}
	return out
}

// costCat: luật hạng mục QS của người hỏi (nil = không giới hạn hạng mục nào), đọc 1 lần mỗi câu hỏi. Lỗi đọc quyền -> trả lỗi.
func costCat(ctx context.Context, t *turn) (contracts.CatRules, error) {
	return memo(t, "cost|cat", func() (contracts.CatRules, error) { return contracts.CatRulesOf(t.s.access, ctx, t.a, "qs") })
}

// costAnTheoQuyen: nhóm số bị ẩn của người hỏi (để model nói rõ).
func costAnTheoQuyen(t *turn) []any {
	out := []any{}
	if t.hid.von {
		out = append(out, "von")
	}
	if t.hid.gia {
		out = append(out, "giaNCC")
	}
	if t.hid.pt {
		out = append(out, "pt")
	}
	return out
}

// ───────────── costSummary ─────────────

func costSummaryRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code := projectArg(t, args)
	p, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	hm := ""
	if raw := argStr(args, "hangMuc"); raw != "" {
		if hm = costHmCode(raw); hm == "" {
			return errRes("Không có hạng mục " + raw), nil
		}
	}
	rows, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	pd, err := projDataOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	// quyền theo hạng mục của tab Chi phí (cpLines = visibleLines('chiphi'), Phần thô 3.1 bị ẩn thì không cộng)
	cr, err := costCat(ctx, t)
	if err != nil {
		return nil, err
	}
	var scope []*omap.Map
	for _, l := range costLines(rows) {
		if costInNode(l, hm) && (cr == nil || !cr.Hidden("chiphi", jsval.S(l.Val("nhom")))) {
			scope = append(scope, l)
		}
	}
	cc := costCtxOf(ctx, t, p, pd)
	if cr != nil && cr.Hidden("chiphi", "3.1") {
		cc.phanTho = nil
	}
	T := costTong(t, scope, hm, cc)

	off := func(k string) bool { return itemOff(ctx, t, "chiphi", k) }
	banOK, ckOK := !off("kpiBan"), !off("kpiCk")
	vonOK := !t.hid.von && !T.vonThieu && !off("kpiVon")
	lnOK, bienOK := vonOK && !off("kpiLoiNhuan"), vonOK && !off("kpiBien")
	ovOK := vonOK && !off("overview")

	out := omap.Of("maDA", code, "tenDA", txt(p.Val("ten")))
	if hm == "" {
		out.Set("phamVi", "Tất cả hạng mục")
	} else {
		out.Set("phamVi", hm+" "+costNodeName(hm))
	}
	out.Set("soDong", float64(T.n))
	costMoney(out, "giaBan", banOK, T.ban)
	if hm == "" {
		costMoney(out, "ckBaoGia", ckOK, T.ck)
		costMoney(out, "giaBanSauCK", banOK && ckOK, T.net)
	}
	costMoney(out, "von", vonOK, T.von)
	costMoney(out, "loiNhuan", lnOK, T.ln)
	costPct(out, "bienPct", bienOK, T.bien)
	out.Set("vatPct", costNum(p.Val("vat")))
	costMoney(out, "vat", !off("kpiVat"), T.vat)
	costMoney(out, "tongThanhToan", !off("kpiTong"), T.total)
	if T.hasPT {
		pt := omap.New()
		costMoney(pt, "giaBan", banOK, T.ptBan)
		costMoney(pt, "von", vonOK, T.ptVon)
		out.Set("phanTho", pt)
	}

	// theo hạng mục (cpGroupsOf_ 'hm' + cpOvCharts_): giữ thứ tự xuất hiện rồi xếp giảm theo giá bán
	type grp struct {
		k        string
		n        int
		ban, von float64
		an       bool
	}
	gm, ord := map[string]*grp{}, []string{}
	for _, l := range scope {
		k := strings.TrimSpace(jsval.S(l.Val("nhom")))
		if k == "" {
			k = "__k"
		}
		g := gm[k]
		if g == nil {
			g = &grp{k: k}
			gm[k] = g
			ord = append(ord, k)
		}
		g.n++
		if anSet(l) != nil {
			g.an = true
			continue
		}
		g.ban += costTtBan(l)
		g.von += costTtVon(t, l)
	}
	sort.SliceStable(ord, func(i, j int) bool { return gm[ord[i]].ban > gm[ord[j]].ban })
	list := []any{}
	for _, k := range ord {
		g := gm[k]
		o := omap.Of("nhom", k, "hangMuc", costNodeName(k))
		if k == "__k" {
			o.Set("nhom", "").Set("hangMuc", "Chưa xếp hạng mục")
		}
		o.Set("soDong", float64(g.n))
		costMoney(o, "giaBan", banOK, g.ban)
		if ovOK {
			costMoney(o, "von", true, g.von)
			b := 0.0
			if g.ban > 0 {
				b = (g.ban - g.von) / g.ban * 100
			}
			costPct(o, "bienPct", !off("kpiBien"), b)
		}
		if g.an {
			o.Set("coDongAnGia", true)
		}
		list = append(list, o)
	}
	res := fitRows("theoHangMuc", list, argInt(args, "limit", 20, 1, maxRows))
	out.Set("soHangMuc", res.Val("total")).Set("theoHangMuc", res.Val("theoHangMuc"))
	if v := res.Val("conLai"); v != nil {
		out.Set("conLai", v)
	}

	// cảnh báo dòng (cpWarnCount_): cần thấy giá bán lẻ (giaNCC) và vốn
	if vonOK && !t.hid.gia && T.anN == 0 {
		minBien := 15.0
		if v := jsval.GetPath(pd, "cpCfg", "minBien"); !jsval.IsNullish(v) {
			if f := jsval.ToNumber(v); !math.IsNaN(f) && !math.IsInf(f, 0) {
				minBien = f
			}
		}
		w := map[string]int{}
		for _, l := range scope {
			if k := costWarn(l, minBien); k != "" {
				w[k]++
			}
		}
		out.Set("canhBao", omap.Of("lo", float64(w["lo"]), "bienThap", float64(w["thap"]), "chuaGiaBan", float64(w["chuaGia"]),
			"chuaGiaVon", float64(w["chuaVon"]), "bienToiThieuPct", minBien))
		if bmt := jsval.GetPath(pd, "cpCfg", "bienMT"); jsval.IsNumber(bmt) && !off("bienMucTieu") {
			out.Set("bienMucTieuPct", jsval.ToNumber(bmt))
		}
	}
	if T.anN > 0 {
		out.Set("dongAnGia", float64(T.anN))
		out.Set("ghiChu", "Tổng chưa gồm các dòng bị ẩn giá theo quyền (dongAnGia)")
	}
	if T.vonThieu && !t.hid.von {
		out.Set("ghiChuVon", "Giá nhà thầu (Phần thô / công tác) bị ẩn theo quyền nên không tính được vốn, lợi nhuận, biên")
	}
	out.Set("anTheoQuyen", costAnTheoQuyen(t))
	return out, nil
}

// costWarn = cpWarn_: "chuaGia" | "chuaVon" | "lo" | "thap" | "".
func costWarn(l *omap.Map, minBien float64) string {
	if !(costNum(l.Val("donGiaBan")) > 0) {
		return "chuaGia"
	}
	if !(costNum(l.Val("donGiaVon")) > 0) {
		return "chuaVon"
	}
	sl := costNum(l.Val("soLuong"))
	d := jsval.Round(costNum(l.Val("donGiaBan")) * (1 - costNum(l.Val("ckKhach"))/100))
	g := jsval.Round(costNum(l.Val("donGiaVon")) * (1 - costNum(l.Val("chietKhau"))/100))
	if jsval.Round((d-g)*sl) < 0 {
		return "lo"
	}
	b := 0.0
	if d > 0 {
		b = (d - g) / d * 100
	}
	if b < minBien {
		return "thap"
	}
	return ""
}

// ───────────── dashKpi ─────────────

var costTT = []string{"Đang báo giá", "Đang thực hiện", "Đã thực hiện"}

// costTTChuan = ttChuan_: "Hoàn thành" = Đã thực hiện, lạ = Đang báo giá.
func costTTChuan(v any) int {
	s := strings.TrimSpace(jsval.S(v))
	if s == "Hoàn thành" {
		s = "Đã thực hiện"
	}
	for i, x := range costTT {
		if x == s {
			return i
		}
	}
	return 0
}

type costGroup struct {
	name, kh string
	drafts   []*omap.Map
}

// projGroupKey: tách riêng dự án của công ty và dự án Dezon chia sẻ dù trùng tên.
func projGroupKey(p *omap.Map) string {
	ten := strings.TrimSpace(jsval.S(p.Val("ten")))
	if ten == "" {
		ten = "(Chưa đặt tên)"
	}
	k := strings.ToLower(ten)
	if p.Val("dungChung") == true {
		return "shared|" + k
	}
	return "own|" + k
}

// costGroups = projectGroups: gom bản nháp cùng tên dự án (tách riêng nguồn công ty / chia sẻ), bản nháp xếp theo ngày tạo.
func costGroups(rows []any) []*costGroup {
	m, out := map[string]*costGroup{}, []*costGroup{}
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		ten := jsval.S(p.Val("ten"))
		if ten == "" {
			ten = "(Chưa đặt tên)"
		}
		k := projGroupKey(p)
		g := m[k]
		if g == nil {
			g = &costGroup{name: ten}
			m[k] = g
			out = append(out, g)
		}
		g.drafts = append(g.drafts, p)
		if kh := jsval.S(p.Val("khachHang")); kh != "" {
			g.kh = kh
		}
	}
	for _, g := range out {
		sort.SliceStable(g.drafts, func(i, j int) bool {
			return jsval.S(g.drafts[i].Val("ngayTao")) < jsval.S(g.drafts[j].Val("ngayTao"))
		})
	}
	return out
}

func dashKpiRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.s.projList == nil {
		return errRes("Chưa có dữ liệu dự án"), nil
	}
	rows, err := t.s.projList.GetProjectsFor(ctx, t.a)
	if err != nil {
		return nil, err
	}
	tt, q := argStr(args, "trangThai"), words(argStr(args, "q"))
	ttIdx := -1
	if tt != "" {
		ttIdx = costTTChuan(tt)
	}
	var gs []*costGroup
	for _, g := range costGroups(rows) {
		if ttIdx >= 0 {
			st := 0
			for _, d := range g.drafts {
				st = max(st, costTTChuan(d.Val("trangThai")))
			}
			if st != ttIdx {
				continue
			}
		}
		if !matchAll(q, qscore.Normalize(g.name+" "+g.kh)) {
			continue
		}
		gs = append(gs, g)
	}

	var (
		n, anN, done, fail  int
		von, ban, ln, total float64
		vonThieu            bool
		vats                = map[float64]bool{}
		gm                  = map[string]float64{}
		gord                []string
	)
	addG := func(k string, v float64) {
		if _, ok := gm[k]; !ok {
			gord = append(gord, k)
		}
		gm[k] += v
	}
	use := gs
	if len(use) > costMaxDash {
		use = use[:costMaxDash]
	}
	for _, g := range use {
		d := g.drafts[len(g.drafts)-1]
		for _, x := range g.drafts {
			if t.maDA != "" && jsval.S(x.Val("maDA")) == t.maDA {
				d = x
			}
		}
		code := jsval.S(d.Val("maDA"))
		ls, err := linesOf(ctx, t, code)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			fail++
			continue
		}
		pd, err := projDataOf(ctx, t, code)
		if err != nil { // như giao diện (getProjData lỗi = {}): cộng phần dòng
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			pd = omap.New()
		}
		lines := costLines(ls)
		T := costTong(t, lines, "", costCtxOf(ctx, t, d, pd))
		done++
		n += len(ls)
		anN += T.anN
		von += T.von
		ban += T.net
		ln += T.ln
		total += T.total
		vonThieu = vonThieu || T.vonThieu
		vats[costNum(d.Val("vat"))] = true
		pg, pord := map[string]float64{}, []string{}
		for _, l := range lines {
			if anSet(l) != nil {
				continue
			}
			parts := strings.Split(jsval.S(l.Val("nhom")), ".")
			k := strings.Join(parts[:min(3, len(parts))], ".")
			if k == "" {
				k = "Khác"
			}
			if _, ok := pg[k]; !ok {
				pord = append(pord, k)
			}
			pg[k] += costTtBan(l)
		}
		if T.ptBan != 0 {
			if _, ok := pg["3.1"]; !ok {
				pord = append(pord, "3.1")
			}
			pg["3.1"] = T.ptBan
		}
		for _, k := range pord {
			addG(k, pg[k])
		}
	}

	off := func(k string) bool { return itemOff(ctx, t, "dash", k) }
	vonOK := !t.hid.von && !vonThieu && !off("kpiVon")
	out := omap.Of("soDuAn", float64(len(gs)), "daCong", float64(done))
	if fail > 0 {
		out.Set("chuaTaiDuoc", float64(fail))
	}
	if len(gs) > len(use) {
		out.Set("chuaCong", float64(len(gs)-len(use)))
		out.Set("ghiChuGioiHan", "Chỉ cộng "+jsval.ToString(float64(costMaxDash))+" dự án đầu danh sách; lọc theo trạng thái / từ khoá để thu hẹp")
	}
	if tt != "" || len(q) > 0 {
		out.Set("boLoc", omap.Of("trangThai", tt, "q", argStr(args, "q")))
	}
	bien := 0.0
	if ban > 0 {
		bien = ln / ban * 100
	}
	if !off("kpiN") {
		out.Set("soDong", float64(n))
	}
	costMoney(out, "giaBan", !off("kpiBan"), ban)
	costMoney(out, "von", vonOK, von)
	costMoney(out, "loiNhuan", vonOK && !off("kpiLn"), ln)
	costPct(out, "bienPct", vonOK && !off("kpiBien"), bien)
	costMoney(out, "tongThanhToan", !off("kpiTotal"), total)
	if len(vats) == 1 {
		for v := range vats {
			out.Set("vatPct", v)
		}
	} else if len(vats) > 1 {
		out.Set("vatPct", "theo từng dự án")
	}
	if !off("groups") {
		sort.SliceStable(gord, func(i, j int) bool { return gm[gord[i]] > gm[gord[j]] })
		sum := 0.0
		for _, k := range gord {
			sum += gm[k]
		}
		list := []any{}
		for _, k := range gord {
			o := omap.Of("nhom", k, "ten", costNodeName(k), "giaTri", jsval.Round(gm[k]))
			if sum > 0 {
				o.Set("tyLePct", jsval.RoundTo(gm[k]/sum*100, 1))
			}
			list = append(list, o)
		}
		res := fitRows("theoNhom", list, argInt(args, "limit", 15, 1, maxRows))
		out.Set("soNhom", res.Val("total")).Set("theoNhom", res.Val("theoNhom"))
		if v := res.Val("conLai"); v != nil {
			out.Set("conLai", v)
		}
	}
	if anN > 0 {
		out.Set("dongAnGia", float64(anN))
		out.Set("ghiChu", "Tổng chưa gồm các dòng bị ẩn giá theo quyền (dongAnGia)")
	}
	out.Set("anTheoQuyen", costAnTheoQuyen(t))
	return out, nil
}
