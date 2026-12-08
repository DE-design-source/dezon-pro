package assistant

// Công cụ tab Xuất báo giá (CHỈ ĐỌC): listQuotes (mã báo giá + các phiên bản đã chốt trong projData.bgHist) và getQuote (tờ bìa
// đang soạn hoặc 1 phiên bản đã chốt: hạng mục, chi phí bán, chiết khấu tổng cho khách, VAT, tổng). Không gửi dòng / bản chụp
// dòng (giá vốn, chiết khấu NCC, giá đại lý), không gửi thông tin liên hệ khách. Chi phí / tổng là giá BÁN; bị bỏ xem cột
// Thành tiền hoặc bị ẩn theo người tạo ("_an") thì đặt hidden(), không trả 0.

import (
	"context"
	"fmt"
	"math"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

func init() {
	register(toolSpec{Name: "listQuotes", Tabs: []string{"export"}, Show: []string{"export"},
		Desc: "Báo giá của 1 dự án: mã báo giá và các phiên bản đã chốt (số phiên bản, ngày chốt, người chốt, lý do, tạm tính chưa VAT, tổng sau VAT), mới nhất trước.",
		Params: obj(nil, map[string]*gemini.Schema{"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"limit": integer("Số phiên bản tối đa, 1-40, mặc định 20")}),
		Run: qtList})
	register(toolSpec{Name: "getQuote", Tabs: []string{"export"}, Show: []string{"export"},
		Desc: "Chi tiết báo giá của 1 dự án: ver trống = bản đang soạn (tờ bìa theo hạng mục, chi phí bán, chiết khấu tổng cho khách, VAT, tổng, ngày, hiệu lực, phiên bản chốt gần nhất); ver = số phiên bản đã chốt (xem listQuotes).",
		Params: obj(nil, map[string]*gemini.Schema{"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"ver": integer("Số phiên bản đã chốt cần xem; trống = bản đang soạn")}),
		Run: qtGet})
}

// qtLyDo: lý do chốt phiên bản (BG_LYDO của lib/quote.js).
var qtLyDo = map[string]string{"chot": "Chốt tay", "pdf": "Xuất PDF / In", "excel": "Xuất Excel"}

// qtSeen: phần của tab Xuất báo giá người hỏi được xem (mục nhỏ catalog.json).
type qtSeen struct{ tien, ver, bia, tk bool }

func qtSeenOf(ctx context.Context, t *turn) qtSeen {
	return qtSeen{tien: !itemOff(ctx, t, "export", "thanhTien"), ver: !itemOff(ctx, t, "export", "ver"),
		bia: !itemOff(ctx, t, "export", "bia"), tk: !itemOff(ctx, t, "export", "tk")}
}

const qtNoVer = "Bạn không có quyền xem Phiên bản và lịch sử báo giá"

// qtMa: mã báo giá (bgMa_): maBaoGia của dự án, trống thì "BG-" + mã dự án bỏ tiền tố "DA-".
func qtMa(p *omap.Map) string {
	if m := strings.TrimSpace(jsval.S(p.Val("maBaoGia"))); m != "" {
		return clean(m, maxStr)
	}
	return clean("BG-"+strings.TrimPrefix(jsval.S(p.Val("maDA")), "DA-"), maxStr)
}

// qtHead: phần đầu kết quả (dự án, mã báo giá; không có khách hàng liên hệ).
func qtHead(code string, p *omap.Map) *omap.Map {
	return omap.Of("projectCode", clean(code, maxStr), "maBaoGia", qtMa(p), "tenDuAn", txt(p.Val("ten")), "khachHang", txt(p.Val("khachHang")))
}

// qtMoney: đặt số tiền k (hoặc hidden() khi không được xem / bị ẩn).
func qtMoney(o *omap.Map, k string, v any, show bool) {
	if !show {
		o.Set(k, hidden())
		return
	}
	putNum(o, k, v)
}

// qtVer: tóm tắt 1 phiên bản đã chốt (không gửi bản chụp, khoá so sánh). Tổng có "_an" (ẩn theo người tạo) -> hidden().
func qtVer(e *omap.Map, sn qtSeen) *omap.Map {
	o := omap.New()
	putNum(o, "ver", e.Val("ver"))
	o.Set("maBaoGia", txt(e.Val("ma")))
	o.Set("ngayChot", txt(e.Val("at")))
	o.Set("nguoiChot", txt(e.Val("by")))
	ly := jsval.S(e.Val("lyDo"))
	if l := qtLyDo[ly]; l != "" {
		ly = l
	}
	o.Set("lyDo", clean(ly, maxStr))
	an := anSet(e)
	qtMoney(o, "tamTinh", e.Val("sub"), sn.tien && !an["sub"])
	qtMoney(o, "tongCong", e.Val("tong"), sn.tien && !an["tong"])
	putNum(o, "soDong", e.Val("n"))
	return o
}

// qtProj: dự án + dữ liệu phụ (đã cắt theo quyền). res != nil: trả res cho model.
func qtProj(ctx context.Context, t *turn, args map[string]any) (code string, p, pd *omap.Map, res any, err error) {
	code = projectArg(t, args)
	p, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return code, nil, nil, errRes(msg), err
	}
	pd, err = projDataOf(ctx, t, code)
	if err != nil {
		return code, nil, nil, nil, err
	}
	return code, p, pd, nil, nil
}

func qtList(ctx context.Context, t *turn, args map[string]any) (any, error) {
	sn := qtSeenOf(ctx, t)
	if !sn.ver {
		return errRes(qtNoVer), nil
	}
	code, p, pd, res, err := qtProj(ctx, t, args)
	if res != nil || err != nil {
		return res, err
	}
	hist := jsval.AsArray(pd.Val("bgHist"))
	rows := []any{}
	for i := len(hist) - 1; i >= 0; i-- {
		if e := jsval.AsMap(hist[i]); e != nil {
			rows = append(rows, qtVer(e, sn))
		}
	}
	out := fitRows("phienBan", rows, argInt(args, "limit", 20, 1, maxRows))
	qtHead(code, p).Each(func(k string, v any) { out.Set(k, v) })
	if len(rows) == 0 {
		out.Set("ghiChu", "Chưa chốt phiên bản báo giá nào (chốt tay, xuất PDF hoặc Excel sẽ tạo phiên bản)")
	}
	return out, nil
}

func qtGet(ctx context.Context, t *turn, args map[string]any) (any, error) {
	sn := qtSeenOf(ctx, t)
	ver := argInt(args, "ver", 0, 0, math.MaxInt32)
	if ver > 0 && !sn.ver {
		return errRes(qtNoVer), nil
	}
	code, p, pd, res, err := qtProj(ctx, t, args)
	if res != nil || err != nil {
		return res, err
	}
	hist := jsval.AsArray(pd.Val("bgHist"))
	if ver > 0 {
		return qtGetVer(code, p, hist, ver, sn), nil
	}
	o := qtHead(code, p)
	o.Set("trangThaiDuAn", txt(p.Val("trangThai")))
	cfg := qtCfgOf(ctx, t, pd)
	var cover []any
	if t.s.cover != nil {
		if cover, err = t.s.cover.GetCoverOrInitFor(ctx, t.a, code); err != nil {
			return nil, err
		}
	}
	lines, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	// quyền theo hạng mục của tab Xuất báo giá (ctxXem_ của quoteModel.js): bỏ dòng, mục tờ bìa của hạng mục bị ẩn, Phần thô khi 3.1 bị ẩn
	cr, err := costCat(ctx, t)
	if err != nil {
		return nil, err
	}
	pt := jsval.AsArray(pd.Val("phanTho"))
	if cr != nil {
		lines, cover = qtCatKeep(lines, cr, "nhom"), qtCatKeep(cover, cr, "stt")
		if cr.Hidden("export", "3.1") {
			pt = nil
		}
	}
	c := qtCalc(cover, lines, cfg, pt, t.hid.pt)
	if sn.bia {
		rows := []any{}
		for _, r := range cover {
			m := jsval.AsMap(r)
			st := qtStt(m)
			if m == nil || st == "" || qtOffQuote(st, cfg) {
				continue
			}
			row := omap.Of("stt", st, "hangMuc", txt(m.Val("hangMuc")), "moTa", txt(m.Val("moTa")))
			v := c.cost[st]
			qtMoney(row, "chiPhi", v.tien, sn.tien && !v.an)
			if sn.tien && !v.an && v.thieu {
				row.Set("ghiChu", "chưa gồm phần bị ẩn theo quyền")
			}
			rows = append(rows, row)
		}
		fitRows("toBia", rows, maxRows).Each(func(k string, v any) {
			if k == "total" {
				k = "soMuc"
			}
			o.Set(k, v)
		})
	}
	if sn.tk {
		qtTotals(o, c, qtVatParts(cover, lines, cfg, p, pd, c), cfg, p, sn)
	}
	if sn.ver {
		o.Set("soPhienBanDaChot", float64(len(hist)))
		if len(hist) > 0 {
			if e := jsval.AsMap(hist[len(hist)-1]); e != nil {
				o.Set("banChotGanNhat", qtVer(e, sn))
			}
		}
	}
	return o, nil
}

// qtGetVer: 1 phiên bản đã chốt + tờ bìa của bản chụp (chỉ stt / hạng mục / mô tả / chi phí; không gửi dòng của bản chụp).
func qtGetVer(code string, p *omap.Map, hist []any, ver int, sn qtSeen) any {
	for _, h := range hist {
		e := jsval.AsMap(h)
		if v, ok := num(e.Val("ver")); !ok || int(v) != ver {
			continue
		}
		o := qtHead(code, p)
		o.Set("phienBan", qtVer(e, sn))
		snap := jsval.AsMap(e.Val("snap"))
		if snap == nil {
			o.Set("ghiChu", "Phiên bản này không còn bản chụp chi tiết (chỉ 10 phiên bản mới nhất còn)")
			return o
		}
		opt := jsval.AsMap(snap.Val("opt"))
		if opt == nil {
			opt = omap.New()
		}
		if sn.bia {
			cover := jsval.AsArray(snap.Val("cover"))
			rows := []any{}
			for _, r := range cover {
				m := jsval.AsMap(r)
				st := qtStt(m)
				if m == nil || st == "" || qtOffQuote(st, opt) {
					continue
				}
				row := omap.Of("stt", st, "hangMuc", txt(m.Val("hangMuc")), "moTa", txt(m.Val("moTa")))
				if !qtHasChild(cover, st) {
					qtMoney(row, "chiPhi", m.Val("chiPhi"), sn.tien && !anSet(m)["chiPhi"])
				}
				rows = append(rows, row)
			}
			fitRows("toBia", rows, maxRows).Each(func(k string, v any) {
				if k == "total" {
					k = "soMuc"
				}
				o.Set(k, v)
			})
		}
		if sn.tk {
			qtCkOut(o, opt, sn)
			if pr := jsval.AsMap(snap.Val("proj")); pr != nil {
				putNum(o, "vatPct", pr.Val("vat"))
			}
		}
		return o
	}
	return errRes(fmt.Sprintf("Không có phiên bản v%d trong báo giá dự án %s", ver, clean(code, 64)))
}

// ───────────── tính tờ bìa như coverCosts (lib/quote.js) ─────────────

type qtCost struct {
	tien  float64
	an    bool // chi phí bị ẩn theo người tạo ("_an" chiPhi)
	thieu bool // có dòng / mục con / dòng Phần thô bị ẩn nên không cộng
}

type qtCalcRes struct {
	cost  map[string]qtCost
	total qtCost
}

func qtStt(m *omap.Map) string {
	if m == nil {
		return ""
	}
	return strings.TrimSpace(jsval.S(m.Val("stt")))
}

func qtUnder(c, stt string) bool { return c == stt || strings.HasPrefix(c, stt+".") }

func qtHasChild(cover []any, stt string) bool {
	for _, r := range cover {
		if c := qtStt(jsval.AsMap(r)); c != stt && strings.HasPrefix(c, stt+".") {
			return true
		}
	}
	return false
}

// qtOffQuote: mục đã tắt khỏi tờ bìa (bgCfg.an, tắt mục cha là tắt cả mục con) - bgHidden.
func qtOffQuote(stt string, cfg *omap.Map) bool {
	an := jsval.AsMap(cfg.Val("an"))
	if an == nil {
		return false
	}
	p := strings.Split(stt, ".")
	for i := 1; i <= len(p); i++ {
		if jsval.Truthy(an.Val(strings.Join(p[:i], "."))) {
			return true
		}
	}
	return false
}

// qtCfgOf: bgCfg của dự án gộp mặc định công ty như tuyGop_ (components/quote/tuyMau.js): khoá chưa đặt lấy từ
// projData('__cty').bgTuy.macDinh, trừ khoá riêng của bản nháp (MD_RIENG: an, ck, ngay, tay, ttThem, biaMau). Chỉ gộp khoá công cụ dùng.
func qtCfgOf(ctx context.Context, t *turn, pd *omap.Map) *omap.Map {
	cfg := omap.New()
	if m := jsval.AsMap(pd.Val("bgCfg")); m != nil {
		cfg = m.Clone()
	}
	var md *omap.Map
	for _, k := range []string{"ckKieu", "hieuLuc"} {
		if !jsval.IsNullish(cfg.Val(k)) {
			continue
		}
		if md == nil {
			cty, err := projDataOf(ctx, t, "__cty")
			if err != nil {
				return cfg // như giao diện: chưa tải được mặc định thì dùng bgCfg của bản nháp
			}
			if md = jsval.AsMap(jsval.GetPath(cty, "bgTuy", "macDinh")); md == nil {
				return cfg
			}
		}
		if v := md.Val(k); !jsval.IsNullish(v) {
			cfg.Set(k, v)
		}
	}
	return cfg
}

// qtCatKeep: phần tử (dòng: khoá nhom, mục tờ bìa: khoá stt) mà hạng mục không bị ẩn ở tab Xuất báo giá.
func qtCatKeep(rows []any, cr contracts.CatRules, key string) []any {
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		if m := jsval.AsMap(r); m == nil || !cr.Hidden("export", strings.TrimSpace(jsval.S(m.Val(key)))) {
			out = append(out, r)
		}
	}
	return out
}

// qtCalc: chi phí từng mục và tổng tạm tính (coverCosts / coverLeafVal_ / coverAutoOf_). Mục lá có dòng bóc tách (hoặc Phần thô
// với mục 3.1 / 3), không sửa tay = cộng thành tiền bán của dòng (+ thành tiền bán Phần thô); dòng bị ẩn giá (người tạo, dòng công tác
// khi ẩn pt) và dòng Phần thô "_an" không cộng, đánh dấu thieu. Mục cha = cộng mục lá con chưa tắt; tổng = mục cấp 1 chưa tắt.
func qtCalc(cover, lines []any, cfg *omap.Map, pt []any, hidPT bool) qtCalcRes {
	tay := jsval.AsMap(cfg.Val("tay"))
	ptBan, _, ptAn := costPT(pt)
	leaf := func(m *omap.Map, st string) qtCost {
		if anSet(m)["chiPhi"] {
			return qtCost{an: true}
		}
		var r qtCost
		n := 0
		for _, x := range lines {
			l := jsval.AsMap(x)
			if l == nil || !qtUnder(strings.TrimSpace(jsval.S(l.Val("nhom"))), st) {
				continue
			}
			n++
			v, ok := num(l.Val("thanhTienBan"))
			if !ok || anSet(l) != nil || (hidPT && fromCt(l)) {
				r.thieu = true
				continue
			}
			r.tien += v
		}
		if (st == "3.1" || st == "3") && (ptBan != 0 || ptAn > 0) {
			n++
			r.tien += ptBan
			r.thieu = r.thieu || ptAn > 0
		}
		if n == 0 || (tay != nil && jsval.Truthy(tay.Val(st))) {
			v, _ := num(m.Val("chiPhi"))
			return qtCost{tien: v}
		}
		r.tien = qscore.Round0(r.tien)
		return r
	}
	out := qtCalcRes{cost: map[string]qtCost{}}
	for _, r := range cover {
		m := jsval.AsMap(r)
		if st := qtStt(m); st != "" && !qtHasChild(cover, st) {
			out.cost[st] = leaf(m, st)
		}
	}
	add := func(dst *qtCost, v qtCost) {
		dst.tien += v.tien
		dst.thieu = dst.thieu || v.thieu || v.an
	}
	for _, r := range cover {
		st := qtStt(jsval.AsMap(r))
		if st == "" || !qtHasChild(cover, st) {
			continue
		}
		var s qtCost
		for c, v := range out.cost {
			if c != st && strings.HasPrefix(c, st+".") && !qtOffQuote(c, cfg) {
				add(&s, v)
			}
		}
		out.cost[st] = s
	}
	for _, r := range cover {
		st := qtStt(jsval.AsMap(r))
		if st != "" && !strings.Contains(st, ".") && !qtOffQuote(st, cfg) {
			add(&out.total, out.cost[st])
		}
	}
	return out
}

// qtVatOf = vatOf_: % VAT theo hạng mục (projData.vatHm, xét mã cha), Phần thô (3.1) theo VAT Phần thô, còn lại VAT dự án.
func qtVatOf(code string, vatHm *omap.Map, ptVat, vat float64) float64 {
	p := strings.Split(code, ".")
	for i := len(p); i > 0; i-- {
		v := vatHm.Val(strings.Join(p[:i], "."))
		if jsval.IsNullish(v) || v == "" {
			continue
		}
		if f := jsval.ToNumber(v); !math.IsNaN(f) && !math.IsInf(f, 0) {
			return f
		}
	}
	if code == "3.1" {
		return ptVat
	}
	return vat
}

// qtPart: 1 phần tiền chưa VAT của tờ bìa (mục lá đang hiện) kèm % VAT (vatPctHm_).
type qtPart struct{ tt, vp float64 }

// qtVatParts: phần của khối tổng tờ bìa (bgCoverParts_ của docModel.js): mỗi mục lá chưa tắt, % = vatPctHm_ (không dòng nào đặt VAT
// riêng thì vatOf_, có thì % bình quân theo tiền của vatCuaDong_).
func qtVatParts(cover, lines []any, cfg, p, pd *omap.Map, c qtCalcRes) []qtPart {
	vat := costNum(p.Val("vat"))
	ptVat := vat // projCtx_ / ptEnsureVals_: VAT Phần thô chưa đặt = VAT dự án
	if v := pd.Val("ptVat"); !jsval.IsNullish(v) && v != "" {
		if f := jsval.ToNumber(v); !math.IsNaN(f) && !math.IsInf(f, 0) {
			ptVat = f
		}
	}
	vatHm := jsval.AsMap(pd.Val("vatHm"))
	if vatHm == nil {
		vatHm = omap.New()
	}
	var parts []qtPart
	for _, r := range cover {
		st := qtStt(jsval.AsMap(r))
		if st == "" || qtHasChild(cover, st) || qtOffQuote(st, cfg) {
			continue
		}
		vp, own := qtVatOf(st, vatHm, ptVat, vat), false
		var sub, v float64
		ds := map[float64]bool{}
		for _, x := range lines {
			l := jsval.AsMap(x)
			if l == nil {
				continue
			}
			n := strings.TrimSpace(jsval.S(l.Val("nhom")))
			if !qtUnder(n, st) {
				continue
			}
			lp, ok := costLineVat(l)
			own = own || ok
			if !ok {
				lp = qtVatOf(n, vatHm, ptVat, vat)
			}
			tb := costTtBan(l)
			sub += tb
			v += tb * lp / 100
			ds[lp] = true
		}
		if own {
			if len(ds) == 1 {
				for k := range ds {
					vp = k
				}
			} else if sub != 0 {
				vp = jsval.Round(v) / sub * 100
			}
		}
		parts = append(parts, qtPart{tt: c.cost[st].tien, vp: vp})
	}
	return parts
}

// qtCkOut: chiết khấu tổng cho khách + ngày, hiệu lực của báo giá (bgOpt_).
func qtCkOut(o, cfg *omap.Map, sn qtSeen) (ck float64, vnd bool) {
	ck, _ = num(cfg.Val("ck"))
	ck = math.Max(0, ck)
	vnd = jsval.S(cfg.Val("ckKieu")) == "vnd"
	if vnd {
		qtMoney(o, "chietKhauKhachVnd", ck, sn.tien)
	} else {
		o.Set("chietKhauKhachPct", ck)
	}
	if d := txt(cfg.Val("ngay")); d != "" {
		o.Set("ngayBaoGia", d)
	}
	hl := 30.0
	if v, ok := num(cfg.Val("hieuLuc")); ok {
		hl = math.Max(0, v)
	}
	o.Set("hieuLucNgay", hl)
	return ck, vnd
}

// qtTotals: tạm tính -> chiết khấu tổng -> VAT -> tổng (bgTong_ với parts của khối tổng tờ bìa): VAT = Σ phần x (sau CK / Σ phần)
// x % của phần; không có phần nào khác 0 thì VAT dự án trên số sau chiết khấu.
func qtTotals(o *omap.Map, c qtCalcRes, parts []qtPart, cfg, p *omap.Map, sn qtSeen) {
	ck, vnd := qtCkOut(o, cfg, sn)
	sub := c.total.tien
	ckAmt := qscore.Round0(sub * math.Min(100, ck) / 100)
	if vnd {
		ckAmt = math.Min(sub, ck)
	}
	sau := sub - ckAmt
	vat := costNum(p.Val("vat"))
	vatAmt := qscore.Round0(sau * vat / 100)
	var tong float64
	ds := map[float64]bool{}
	for _, x := range parts {
		if x.tt != 0 {
			tong += x.tt
			ds[x.vp] = true
		}
	}
	if tong != 0 {
		hs, s := sau/tong, 0.0
		for _, x := range parts {
			if x.tt != 0 {
				s += x.tt * hs * x.vp / 100
			}
		}
		vatAmt = qscore.Round0(s)
		if len(ds) == 1 {
			for k := range ds {
				vat = k
			}
		}
	}
	if len(ds) > 1 {
		o.Set("vatPct", "theo VAT từng hạng mục / dòng")
	} else {
		o.Set("vatPct", vat)
	}
	qtMoney(o, "tamTinh", sub, sn.tien)
	qtMoney(o, "chietKhauTong", ckAmt, sn.tien)
	qtMoney(o, "sauChietKhau", sau, sn.tien)
	qtMoney(o, "tienVat", vatAmt, sn.tien)
	qtMoney(o, "tongCong", sau+vatAmt, sn.tien)
	if sn.tien && c.total.thieu {
		o.Set("ghiChuTong", "chưa gồm phần bị ẩn theo quyền")
	}
}
