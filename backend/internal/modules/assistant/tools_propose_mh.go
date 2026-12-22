package assistant

// Công cụ ĐỀ XUẤT ghi của tab Mua hàng (proposal.go: chỉ dựng thẻ, KHÔNG ghi; giao diện ghi khi người dùng bấm Xác nhận,
// components/dezbot/exec_mh.js):
//   - proposePurchaseProposal: chuẩn bị phiếu đề xuất mua trên dòng bóc tách như các ô của tab Mua hàng: % đề xuất giảm (extra.dxGiam),
//     % giảm giá NCC (giamGiaNcc), ngày cần đặt / tiến độ hàng (extra.ngayCanDat / extra.tienDo). Giao diện ghi qua qsGuard.updateLine.
//     KHÔNG gửi phiếu / đơn cho nhà cung cấp (gửi = thẻ Lark ra ngoài): người dùng tự bấm Gửi ở tab Mua hàng.
//   - proposeOrderStatus: chuyển bước đơn đã gửi đúng luồng nút của giao diện (Đã duyệt -> Đã đặt hàng -> Đã nhận hàng, 1 bước);
//     giao diện ghi qua qsApi.setPurchaseStatus (máy chủ kiểm lại trạng thái trước, quyền Sửa Mua hàng, audit).
// Quyền: Sửa ở QS > Mua hàng (cổng chung needAct); cột bị bỏ xem / bỏ sửa hoặc % thuộc nhóm "von" đang bị ẩn -> errRes, không đề xuất;
// dòng bị ẩn giá theo người tạo ("_an") không đề xuất sửa %. Duyệt / từ chối đơn, phiếu (Admin) không có ở đây.

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// muaTienDo: Tiến độ hàng hợp lệ (MH_TIEN_DO của PurchaseTab.jsx; "Chưa đặt" = ô trống).
var muaTienDo = []string{"Chưa đặt", "Đã đặt", "Đang sản xuất", "Đang giao", "Đã nhận đủ", "Giao thiếu"}

// muaBuoc: trạng thái đích -> trạng thái đơn phải đang có (nút chuyển bước ở khối Đơn đã gửi, poBuoc của purchasing).
var muaBuoc = map[string]string{"Đã đặt hàng": "Đã duyệt", "Đã nhận hàng": "Đã đặt hàng"}

// muaXoaNgay: ngayCanDat "xoa" / "xoá" (đã chuẩn hoá) = bỏ ngày cần đặt.
const muaXoaNgay = "XOA"

func init() {
	register(toolSpec{Name: "proposePurchaseProposal", Tabs: []string{muaTab}, Show: []string{muaTab}, Act: "edit",
		Desc: "ĐỀ XUẤT (chưa ghi) chuẩn bị đề xuất mua trên tối đa 20 dòng bóc tách ở tab Mua hàng: % đề xuất giảm (dùng cho phiếu đề xuất " +
			"chiết khấu), % giảm giá NCC, ngày cần đặt, tiến độ hàng. Chọn dòng theo lineIds (lấy từ lineSummary) hoặc theo nhà cung cấp. " +
			"Chỉ dùng khi người dùng yêu cầu rõ; người dùng phải bấm Xác nhận. KHÔNG gửi phiếu / đơn cho nhà cung cấp: muốn gửi thì người " +
			"dùng tự bấm Gửi đề xuất / Gửi yêu cầu ở tab Mua hàng.",
		Params: obj(nil, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"lineIds":     {Type: gemini.TypeArray, Items: str("lineId lấy từ lineSummary"), Description: "Các dòng cần sửa (tuỳ chọn)"},
			"stt":         {Type: gemini.TypeArray, Items: &gemini.Schema{Type: gemini.TypeNumber}, Description: "STT các dòng (lấy từ lineSummary, tuỳ chọn)"},
			"q":           str("Lọc theo từ khoá trong tên / mã SP / thương hiệu / phòng / NCC (tuỳ chọn)"),
			"ncc":         str("Tên nhà cung cấp: mọi dòng của nhà cung cấp này (tuỳ chọn)"),
			"dxGiam":      {Type: gemini.TypeNumber, Description: "% đề xuất giảm với nhà cung cấp, 0 đến 100 (0 = bỏ đề xuất)"},
			"giamGiaNcc":  {Type: gemini.TypeNumber, Description: "% giảm giá nhà cung cấp đã chốt, 0 đến 100"},
			"ngayCanDat":  str("Ngày cần đặt hàng dạng YYYY-MM-DD; \"xoa\" = bỏ ngày"),
			"tienDo":      {Type: gemini.TypeString, Description: "Tiến độ hàng", Format: "enum", Enum: muaTienDo}}),
		Run: toolProposePurchaseProposal})
	register(toolSpec{Name: "proposeOrderStatus", Tabs: []string{muaTab}, Show: []string{muaTab}, Act: "edit",
		Desc: "ĐỀ XUẤT (chưa ghi) chuyển bước tối đa 20 đơn mua hàng đã gửi: Đã duyệt -> Đã đặt hàng, hoặc Đã đặt hàng -> Đã nhận hàng " +
			"(mỗi lần 1 bước, không chuyển ngược, không duyệt / từ chối đơn). Chỉ dùng khi người dùng yêu cầu rõ; người dùng phải bấm Xác nhận.",
		Params: obj([]string{"codes", "trangThai"}, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"codes":       {Type: gemini.TypeArray, Items: str("Mã đơn (maDon) lấy từ purchaseOrders"), Description: "Các đơn cần chuyển"},
			"trangThai":   {Type: gemini.TypeString, Description: "Trạng thái mới", Format: "enum", Enum: []string{"Đã đặt hàng", "Đã nhận hàng"}}}),
		Run: toolProposeOrderStatus})
}

// muaOpenOnly: thẻ chỉ ghi được cho dự án đang mở (giao diện chặn thucThi.maDA khác dự án đang mở): dự án khác -> câu báo.
func muaOpenOnly(t *turn, code string) string {
	if t.maDA == "" {
		return "Chưa mở dự án nào: hãy mở dự án trên giao diện rồi hỏi lại"
	}
	if code != t.maDA {
		return "Chỉ đề xuất sửa được dự án đang mở (" + clean(t.maDA, 64) + "): hãy mở dự án " + clean(code, 64) + " rồi hỏi lại"
	}
	return ""
}

// muaExtraVal: giá trị khoá k trong extra của dòng (nil khi không có).
func muaExtraVal(l *omap.Map, k string) any {
	switch x := l.Val("extra").(type) {
	case *omap.Map:
		return x.Val(k)
	case map[string]any:
		return x[k]
	}
	return nil
}

// muaPct: % trong args[k] (có = true khi người dùng gửi khoá này); ngoài 0..100 -> msg.
func muaPct(args map[string]any, k, nhan string) (v float64, co bool, msg string) {
	x, ok := args[k]
	if !ok || x == nil {
		return 0, false, ""
	}
	f, ok := x.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 100 {
		return 0, false, nhan + " phải là số từ 0 đến 100"
	}
	return f, true, ""
}

// muaField: 1 trường đề xuất sửa trên dòng.
type muaField struct {
	key, nhan string
	sau       any
	extra     bool // nằm trong extra của dòng
	pct       bool // số % thuộc nhóm von (dòng "_an" không sửa)
}

func toolProposePurchaseProposal(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.tab != "" && t.tab != muaTab {
		return errRes("Mở tab Mua hàng để đề xuất sửa dòng mua hàng"), nil
	}
	code := projectArg(t, args)
	if msg := muaOpenOnly(t, code); msg != "" {
		return errRes(msg), nil
	}
	proj, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	if m := projectWritable(proj); m != "" {
		return errRes(m), nil
	}
	var fs []muaField
	for _, c := range []struct{ k, nhan string }{{"dxGiam", "Đề xuất giảm (%)"}, {"giamGiaNcc", "Giảm giá NCC (%)"}} {
		v, co, msg := muaPct(args, c.k, c.nhan)
		if msg != "" {
			return errRes(msg), nil
		}
		if !co {
			continue
		}
		if fieldLocked(ctx, t, muaTab, c.k, "von") {
			return errRes("Bạn không được sửa cột " + c.nhan + " ở tab Mua hàng"), nil
		}
		fs = append(fs, muaField{key: c.k, nhan: c.nhan, sau: v, extra: c.k == "dxGiam", pct: true})
	}
	if ngay := argStr(args, "ngayCanDat"); ngay != "" {
		if fieldLocked(ctx, t, muaTab, "ngayCanDat", "") {
			return errRes("Bạn không được sửa cột Ngày cần đặt ở tab Mua hàng"), nil
		}
		if qscore.Normalize(ngay) == muaXoaNgay {
			ngay = ""
		} else if _, e := time.Parse(muaNgay, ngay); e != nil {
			return errRes("Ngày cần đặt phải có dạng YYYY-MM-DD"), nil
		}
		fs = append(fs, muaField{key: "ngayCanDat", nhan: "Ngày cần đặt", sau: ngay, extra: true})
	}
	if td := argStr(args, "tienDo"); td != "" {
		if fieldLocked(ctx, t, muaTab, "tienDo", "") {
			return errRes("Bạn không được sửa cột Tiến độ hàng ở tab Mua hàng"), nil
		}
		if !contains(muaTienDo, td) {
			return errRes("Tiến độ hàng không hợp lệ"), nil
		}
		if td == muaTienDo[0] {
			td = ""
		}
		fs = append(fs, muaField{key: "tienDo", nhan: "Tiến độ hàng", sau: td, extra: true})
	}
	if len(fs) == 0 {
		return errRes("Chưa nói cần sửa gì (đề xuất giảm, giảm giá NCC, ngày cần đặt hoặc tiến độ hàng)"), nil
	}
	want := map[string]bool{}
	for _, x := range jsval.AsArray(args["lineIds"]) {
		if id := jsval.Trim(jsval.ToString(x)); id != "" {
			want[id] = true
		}
	}
	stts := map[string]bool{}
	for _, x := range jsval.AsArray(args["stt"]) {
		if f, ok := num(x); ok {
			stts[jsval.ToString(f)] = true
		}
	}
	ncc := argStr(args, "ncc")
	ws := words(argStr(args, "q"))
	if len(want) == 0 && len(stts) == 0 && ncc == "" && len(ws) == 0 {
		return errRes("Cần lineIds, stt, từ khoá hoặc tên nhà cung cấp để chọn dòng"), nil
	}
	ls, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	p := newProposal("mh", "sua", "")
	var edits []any
	same := 0
	for _, x := range ls {
		l := jsval.AsMap(x)
		if l == nil {
			continue
		}
		id := jsval.ToString(l.Val("lineId"))
		stt := jsval.ToString(l.Val("stt"))
		if id == "" || strings.HasPrefix(id, "tmp_") {
			continue
		}
		if (len(want) > 0 || len(stts) > 0) && !want[id] && !stts[stt] {
			continue
		}
		if ncc != "" && !muaHas(muaNcc(l), ncc) {
			continue
		}
		if len(ws) > 0 && !matchAll(ws, hayOf(l, "ten", "maSP", "thuongHieu", "khuVuc", "ncc", "ghiChu")) {
			continue
		}
		ma := "Dòng " + stt
		truoc, set := omap.New(), omap.New()
		var changed []muaField
		bo := false
		for _, f := range fs {
			if f.pct && muaAn(l) {
				bo = true
				break
			}
			var cu any
			if f.extra {
				cu = muaExtraVal(l, f.key)
			} else {
				cu = l.Val(f.key)
			}
			if f.pct {
				n, _ := num(cu)
				cu = n
			} else {
				cu = jsval.Trim(jsval.S(cu))
			}
			if jsval.StrictEquals(cu, f.sau) {
				continue
			}
			truoc.Set(f.key, cu)
			set.Set(f.key, f.sau)
			changed = append(changed, f)
		}
		if bo {
			p.warn(ma + " bị ẩn giá theo người tạo nên bỏ qua")
			continue
		}
		if len(changed) == 0 {
			same++
			continue
		}
		p.target(jsval.S(l.Val("ten")), ma, bocAttrs(ctx, t, muaTab, l)...)
		for _, f := range changed {
			p.change(ma, f.key, f.nhan, truoc.Val(f.key), f.sau)
		}
		edits = append(edits, p.item(omap.Of("lineId", id, "truoc", truoc, "set", set)))
	}
	if same > 0 {
		p.warn(jsval.ToString(float64(same)) + " dòng đã đúng giá trị này nên bỏ qua")
	}
	if len(edits) == 0 {
		if len(p.canhBao) > 0 {
			return errRes("Không có dòng nào cần sửa: " + strings.Join(p.canhBao, "; ")), nil
		}
		return errRes("Không tìm thấy dòng nào trong dự án " + code + " theo điều kiện đã cho"), nil
	}
	p.tieuDe = "Sửa thông tin mua hàng " + jsval.ToString(float64(len(edits))) + " dòng"
	if ncc != "" {
		p.tieuDe += " (" + ncc + ")"
	}
	p.warn("Chỉ sửa dòng, chưa gửi phiếu cho nhà cung cấp: muốn gửi thì bấm Gửi ở tab Mua hàng")
	return t.offer(p.exec(omap.Of("maDA", code, "edits", edits)))
}

func toolProposeOrderStatus(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if itemOff(ctx, t, muaTab, "orders") {
		return errRes(muaNoOrders), nil
	}
	sau := argStr(args, "trangThai")
	truocCan, ok := muaBuoc[sau]
	if !ok {
		return errRes("Chỉ chuyển được sang Đã đặt hàng hoặc Đã nhận hàng"), nil
	}
	want := map[string]bool{}
	for _, x := range jsval.AsArray(args["codes"]) {
		if c := strings.ToUpper(jsval.Trim(jsval.ToString(x))); c != "" {
			want[c] = true
		}
	}
	if len(want) == 0 {
		return errRes("Thiếu mã đơn mua hàng"), nil
	}
	if msg := muaOpenOnly(t, projectArg(t, args)); msg != "" {
		return errRes(msg), nil
	}
	code, msg, err := muaProject(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	if proj, _, perr := projectOf(ctx, t, code); perr == nil {
		if m := projectWritable(proj); m != "" {
			return errRes(m), nil
		}
	}
	rows, err := muaOrders(ctx, t, code)
	if err != nil {
		return nil, err
	}
	p := newProposal("mh", "doiTrangThai", "").danger()
	var orders []any
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m == nil {
			continue
		}
		ma := jsval.Trim(jsval.S(m.Val("maDon")))
		if !want[strings.ToUpper(ma)] {
			continue
		}
		delete(want, strings.ToUpper(ma))
		tt := jsval.Trim(jsval.S(m.Val("trangThai")))
		if tt != truocCan {
			p.warn("Đơn " + ma + " đang " + tt + ", phải ở " + truocCan + " mới chuyển sang " + sau + " nên bỏ qua")
			continue
		}
		p.target(txt(m.Val("ncc")), ma, muaOrderAttrs(m)...).change(ma, "trangThai", "Trạng thái", tt, sau)
		orders = append(orders, p.item(omap.Of("maDon", ma, "truoc", tt, "sau", sau)))
	}
	thieu := make([]string, 0, len(want))
	for c := range want {
		thieu = append(thieu, c)
	}
	sort.Strings(thieu)
	for _, c := range thieu {
		p.warn("Không tìm thấy đơn " + c + " trong dự án " + code)
	}
	if len(orders) == 0 {
		if len(p.canhBao) > 0 {
			return errRes(strings.Join(p.canhBao, "; ")), nil
		}
		return errRes("Không có đơn nào chuyển được"), nil
	}
	p.tieuDe = "Chuyển " + jsval.ToString(float64(len(orders))) + " đơn sang " + sau
	p.warn("Không chuyển ngược lại được sau khi ghi")
	return t.offer(p.exec(omap.Of("maDA", code, "orders", orders)))
}

// muaOrderAttrs: thuộc tính phân biệt đơn trên thẻ (proposal.target -> chiTiet): hạng mục, ngày gửi, số sản phẩm (không có giá).
func muaOrderAttrs(m *omap.Map) []string {
	var out []string
	for _, c := range [][2]string{{"Hạng mục", "hangMuc"}, {"Ngày gửi", "ngayGui"}, {"Số SP", "soSP"}} {
		if v := attrStr(m.Val(c[1])); v != "" {
			out = append(out, c[0], v)
		}
	}
	return out
}
