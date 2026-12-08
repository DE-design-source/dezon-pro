package assistant

// Công cụ tab Mua hàng của QS (CHỈ ĐỌC): đơn mua hàng, 1 đơn, phiếu đề xuất (chiết khấu / thanh toán), hàng trễ ngày cần đặt.
// Đơn / phiếu đọc qua contracts.PurchaseViewer (purchasing đã kiểm quyền xem Mua hàng + cắt giá theo quyền); dòng hàng trễ đọc qua
// linesOf (dòng bóc tách đã cắt theo quyền). Giá mua, tổng tiền, % chiết khấu NCC: ẩn khi nhóm von hoặc giaNCC bị ẩn, cột Đơn giá /
// Thành tiền bị bỏ xem, hoặc phiếu / dòng bị ẩn theo người tạo ("an" / "_an") -> "bị ẩn theo quyền", không gửi 0. Không gửi ghi chú
// (chữ tự do, có thể chứa số điện thoại) và liên hệ nhà cung cấp.

import (
	"context"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const (
	muaTab       = "muahang"
	muaNoData    = "Chưa có dữ liệu mua hàng"
	muaNoOrders  = "Bạn không có quyền xem khối Đơn đã gửi ở tab Mua hàng"
	muaNoProps   = "Bạn không có quyền xem khối Phiếu đề xuất đã gửi ở tab Mua hàng"
	muaNoNgay    = "Bạn không có quyền xem cột Ngày cần đặt ở tab Mua hàng"
	muaChuaDat   = ""           // tiến độ hàng trống = chưa đặt (MH_TIEN_DO của PurchaseTab.jsx)
	muaGiaoThieu = "Giao thiếu" // tiến độ hàng giao thiếu
	muaSapToi    = 7            // số ngày tới hạn đặt hàng được coi là "sắp tới"
	muaNgay      = "2006-01-02" // dạng ngày cần đặt (extra.ngayCanDat, ô type=date)
)

func init() {
	pc := map[string]*gemini.Schema{"projectCode": str("Mã dự án; trống = dự án đang mở")}
	register(toolSpec{Name: "purchaseOrders", Tabs: []string{muaTab}, Show: []string{muaTab},
		Desc: "Đơn mua hàng đã gửi nhà cung cấp của 1 dự án (mã đơn, nhà cung cấp, hạng mục, trạng thái, ngày gửi, người duyệt, " +
			"tổng tiền) kèm đếm theo trạng thái. Lọc theo trạng thái (Chờ duyệt, Đã duyệt, Đã đặt hàng, Đã nhận hàng, Từ chối) hoặc nhà cung cấp.",
		Params: obj(nil, map[string]*gemini.Schema{"projectCode": pc["projectCode"], "trangThai": str("Lọc trạng thái đơn (tuỳ chọn)"),
			"ncc": str("Lọc theo tên nhà cung cấp (tuỳ chọn)"), "limit": integer("Số đơn tối đa (mặc định 20, tối đa 40)")}),
		Run: toolPurchaseOrders})
	register(toolSpec{Name: "purchaseOrder", Tabs: []string{muaTab}, Show: []string{muaTab},
		Desc:   "Chi tiết 1 đơn mua hàng theo mã đơn (đầu đơn + các dòng hàng: mã, tên, thương hiệu, khu vực, ĐVT, số lượng, đơn giá, thành tiền).",
		Params: obj([]string{"code"}, map[string]*gemini.Schema{"code": str("Mã đơn mua hàng"), "projectCode": pc["projectCode"]}),
		Run:    toolPurchaseOrder})
	register(toolSpec{Name: "proposals", Tabs: []string{muaTab}, Show: []string{muaTab},
		Desc: "Phiếu đề xuất đã gửi nhà cung cấp của 1 dự án: loai ck = đề xuất chiết khấu, tt = đề xuất thanh toán theo đợt (mã, " +
			"nhà cung cấp, trạng thái, tổng gốc / tổng đề xuất / tiền giảm / tổng cộng). Có code thì kèm các dòng của phiếu đó.",
		Params: obj(nil, map[string]*gemini.Schema{"projectCode": pc["projectCode"], "code": str("Mã phiếu để xem các dòng (tuỳ chọn)"),
			"loai": str("ck hoặc tt (tuỳ chọn)"), "trangThai": str("Lọc trạng thái (tuỳ chọn)"), "limit": integer("Số phiếu tối đa (mặc định 20, tối đa 40)")}),
		Run: toolProposals})
	register(toolSpec{Name: "purchaseLate", Tabs: []string{muaTab}, Show: []string{muaTab},
		Desc: "Hàng mua bị trễ của 1 dự án: dòng đã quá Ngày cần đặt mà Tiến độ hàng còn trống (chưa đặt), dòng Giao thiếu, và dòng " +
			"chưa đặt sẽ tới hạn trong 7 ngày. Mỗi dòng có tên, nhà cung cấp, khu vực, số lượng, ngày cần đặt, số ngày trễ.",
		Params: obj(nil, map[string]*gemini.Schema{"projectCode": pc["projectCode"], "limit": integer("Số dòng tối đa (mặc định 30, tối đa 40)")}),
		Run:    toolPurchaseLate})
}

// muaGiaOff: giá / tổng tiền mua hàng bị ẩn với người hỏi (nhóm von / giaNCC, cột Đơn giá hoặc Thành tiền bị bỏ xem).
func muaGiaOff(ctx context.Context, t *turn) bool {
	return t.hid.von || t.hid.gia || itemOff(ctx, t, muaTab, "donGia") || itemOff(ctx, t, muaTab, "thanhTien")
}

// muaAn: phiếu / dòng bị ẩn giá (module chủ gắn "an" ở đầu phiếu, "_an" ở dòng).
func muaAn(m *omap.Map) bool {
	return len(jsval.AsArray(m.Val("an"))) > 0 || len(jsval.AsArray(m.Val("_an"))) > 0
}

// muaPut: đặt các khoá số keys của src vào dst, hoặc "bị ẩn theo quyền" khi off.
func muaPut(dst, src *omap.Map, off bool, keys ...string) {
	for _, k := range keys {
		if !src.Has(k) {
			continue
		}
		if off {
			dst.Set(k, hidden())
		} else {
			putNum(dst, k, src.Val(k))
		}
	}
}

// muaHas: chữ v (đã chuẩn hoá) chứa từ khoá q (rỗng = mọi giá trị).
func muaHas(v any, q string) bool {
	return q == "" || strings.Contains(qscore.Normalize(jsval.S(v)), qscore.Normalize(q))
}

// muaProject: dự án của lệnh đã kiểm (projectOf) + nguồn đọc đã nối; msg != "" -> trả errRes(msg).
func muaProject(ctx context.Context, t *turn, args map[string]any) (string, string, error) {
	code := projectArg(t, args)
	if _, msg, err := projectOf(ctx, t, code); err != nil || msg != "" {
		return "", msg, err
	}
	if t.s.purchases == nil {
		return "", muaNoData, nil
	}
	return code, "", nil
}

func muaOrders(ctx context.Context, t *turn, code string) ([]any, error) {
	return memo(t, "muaOrders|"+code, func() ([]any, error) { return t.s.purchases.PurchaseOrdersFor(ctx, t.a, code) })
}

// muaOrderHead: đầu 1 đơn (không có ghi chú, không có dòng).
func muaOrderHead(m *omap.Map, giaOff bool) *omap.Map {
	o := whitelist(m, "maDon", "ncc", "hangMuc", "trangThai", "ngayGui", "nguoiGui", "phongBan", "nguoiDuyet", "ngayDuyet")
	putNum(o, "soSP", m.Val("soSP"))
	putNum(o, "vatPct", m.Val("vatPct"))
	muaPut(o, m, giaOff || muaAn(m), "tongTruocVat", "vat", "tongCong")
	return o
}

func toolPurchaseOrders(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if itemOff(ctx, t, muaTab, "orders") {
		return errRes(muaNoOrders), nil
	}
	code, msg, err := muaProject(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	rows, err := muaOrders(ctx, t, code)
	if err != nil {
		return nil, err
	}
	giaOff := muaGiaOff(ctx, t)
	tt, ncc := argStr(args, "trangThai"), argStr(args, "ncc")
	list, dem, thuTu := []any{}, map[string]float64{}, []string{}
	tong, anTong := 0.0, giaOff
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m == nil || !muaHas(m.Val("trangThai"), tt) || !muaHas(m.Val("ncc"), ncc) {
			continue
		}
		st := txt(m.Val("trangThai"))
		if st == "" {
			st = "Khác"
		}
		if _, ok := dem[st]; !ok {
			thuTu = append(thuTu, st)
		}
		dem[st]++
		if muaAn(m) {
			anTong = true
		} else if f, ok := num(m.Val("tongCong")); ok {
			tong += f
		}
		list = append(list, muaOrderHead(m, giaOff))
	}
	out := fitRows("orders", list, argInt(args, "limit", 20, 1, maxRows))
	out.Set("maDA", code)
	theoTT := omap.New()
	for _, st := range thuTu {
		theoTT.Set(st, dem[st])
	}
	out.Set("theoTrangThai", theoTT)
	if anTong {
		out.Set("tongCong", hidden())
	} else {
		out.Set("tongCong", qscore.Round0(tong))
	}
	return out, nil
}

func toolPurchaseOrder(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if itemOff(ctx, t, muaTab, "orders") {
		return errRes(muaNoOrders), nil
	}
	ma := argStr(args, "code")
	if ma == "" {
		return errRes("Thiếu mã đơn mua hàng"), nil
	}
	code, msg, err := muaProject(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	rows, err := muaOrders(ctx, t, code)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m == nil || !strings.EqualFold(jsval.Trim(jsval.S(m.Val("maDon"))), ma) {
			continue
		}
		giaOff := muaGiaOff(ctx, t)
		slOff, dvtOff := itemOff(ctx, t, muaTab, "sl"), itemOff(ctx, t, muaTab, "dvt")
		items := []any{}
		for _, it := range jsval.AsArray(m.Val("items")) {
			im := jsval.AsMap(it)
			if im == nil {
				continue
			}
			o := whitelist(im, "ma", "ten", "thuongHieu", "khuVuc")
			if !dvtOff {
				o.Set("dvt", txt(im.Val("dvt")))
			}
			muaPut(o, im, slOff, "sl")
			muaPut(o, im, giaOff || muaAn(im), "donGia", "thanhTien")
			items = append(items, o)
		}
		out := fitRows("items", items, argInt(args, "limit", maxRows, 1, maxRows))
		out.Set("maDA", code)
		out.Set("don", muaOrderHead(m, giaOff))
		return out, nil
	}
	return errRes("Không tìm thấy đơn mua hàng " + ma + " trong dự án " + code), nil
}

// muaPropHead: đầu 1 phiếu đề xuất (không có ghi chú).
func muaPropHead(m *omap.Map, giaOff bool) *omap.Map {
	o := whitelist(m, "ma", "loai", "hangMuc", "supplier", "status", "requester", "phongBan", "nguoiDuyet", "ngayDuyet", "at")
	putNum(o, "soDong", m.Val("soDong"))
	putNum(o, "vatPct", m.Val("vatPct"))
	muaPut(o, m, giaOff || muaAn(m), "tongGoc", "tongDeXuat", "tienGiam", "vat", "total")
	return o
}

func toolProposals(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if itemOff(ctx, t, muaTab, "proposals") {
		return errRes(muaNoProps), nil
	}
	code, msg, err := muaProject(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	rows, err := memo(t, "muaProps|"+code, func() ([]any, error) { return t.s.purchases.ProposalsFor(ctx, t.a, code) })
	if err != nil {
		return nil, err
	}
	giaOff := muaGiaOff(ctx, t)
	ma, loai, tt := argStr(args, "code"), strings.ToLower(argStr(args, "loai")), argStr(args, "trangThai")
	list := []any{}
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m == nil {
			continue
		}
		if ma != "" {
			if !strings.EqualFold(jsval.Trim(jsval.S(m.Val("ma"))), ma) {
				continue
			}
			out := fitRows("items", muaPropItems(ctx, t, m, giaOff), argInt(args, "limit", maxRows, 1, maxRows))
			out.Set("maDA", code)
			out.Set("phieu", muaPropHead(m, giaOff))
			return out, nil
		}
		if (loai != "" && jsval.S(m.Val("loai")) != loai) || !muaHas(m.Val("status"), tt) {
			continue
		}
		list = append(list, muaPropHead(m, giaOff))
	}
	if ma != "" {
		return errRes("Không tìm thấy phiếu đề xuất " + ma + " trong dự án " + code), nil
	}
	out := fitRows("proposals", list, argInt(args, "limit", 20, 1, maxRows))
	out.Set("maDA", code)
	return out, nil
}

// muaPropItems: dòng của 1 phiếu. Phiếu chiết khấu: % là chiết khấu NCC (ẩn cùng giá, hoặc khi cột Đề xuất giảm bị bỏ xem);
// phiếu thanh toán: dòng "Đợt n" với % của đợt, ngày dự kiến.
func muaPropItems(ctx context.Context, t *turn, m *omap.Map, giaOff bool) []any {
	tt := jsval.S(m.Val("loai")) == "tt"
	pctOff := giaOff || (!tt && itemOff(ctx, t, muaTab, "dxGiam"))
	headAn := muaAn(m)
	items := []any{}
	for _, it := range jsval.AsArray(m.Val("items")) {
		im := jsval.AsMap(it)
		if im == nil {
			continue
		}
		an := headAn || muaAn(im)
		o := whitelist(im, "ma", "ten", "thuongHieu", "phong", "dvt", "ngay")
		if !tt {
			putNum(o, "sl", im.Val("sl"))
			muaPut(o, im, giaOff || an, "donGiaGoc", "donGia")
		}
		muaPut(o, im, pctOff || an, "pct")
		muaPut(o, im, giaOff || an, "thanhTien")
		items = append(items, o)
	}
	return items
}

// muaExtra: khoá k trong extra của dòng bóc tách (object JSON).
func muaExtra(l *omap.Map, k string) string {
	switch x := l.Val("extra").(type) {
	case *omap.Map:
		return jsval.Trim(jsval.S(x.Val(k)))
	case map[string]any:
		return jsval.Trim(jsval.S(x[k]))
	}
	return ""
}

// muaNcc: nhà cung cấp của dòng như mhNcc_ (ncc || thương hiệu || "Khác").
func muaNcc(l *omap.Map) string {
	if s := jsval.Trim(jsval.S(jsval.Or(l.Val("ncc"), l.Val("thuongHieu")))); s != "" {
		return clean(s, maxStr)
	}
	return "Khác"
}

func toolPurchaseLate(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if itemOff(ctx, t, muaTab, "ngayCanDat") {
		return errRes(muaNoNgay), nil
	}
	code := projectArg(t, args)
	if _, msg, err := projectOf(ctx, t, code); err != nil || msg != "" {
		return errRes(msg), err
	}
	lines, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	tdOff := itemOff(ctx, t, muaTab, "tienDo")
	slOff := itemOff(ctx, t, muaTab, "sl")
	vn7 := time.FixedZone("ICT", 7*3600)
	y, mo, d := t.s.now().In(vn7).Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
	type row struct {
		ngay string
		o    *omap.Map
	}
	var rs []row
	tre, giaoThieu, sapToi := 0, 0, 0
	for _, x := range lines {
		l := jsval.AsMap(x)
		if l == nil || strings.HasPrefix(jsval.S(l.Val("lineId")), "tmp_") {
			continue
		}
		td := muaExtra(l, "tienDo")
		ngay := muaExtra(l, "ngayCanDat")
		var tinhTrang string
		var soNgay int
		if nd, e := time.Parse(muaNgay, ngay); e == nil {
			soNgay = int(today.Sub(nd).Hours() / 24)
		} else {
			ngay = ""
		}
		switch {
		case !tdOff && td == muaGiaoThieu:
			tinhTrang = "Giao thiếu"
			giaoThieu++
		case ngay == "" || (!tdOff && td != muaChuaDat):
			continue
		case soNgay > 0:
			tinhTrang = "Quá ngày cần đặt"
			tre++
		case soNgay >= -muaSapToi:
			tinhTrang = "Sắp tới ngày cần đặt"
			sapToi++
		default:
			continue
		}
		o := omap.Of("tinhTrang", tinhTrang)
		copyStr(o, l, "maSP", "ten")
		o.Set("ncc", muaNcc(l))
		copyStr(o, l, "khuVuc", "dvt")
		muaPut(o, l, slOff, "soLuong")
		if ngay != "" {
			o.Set("ngayCanDat", ngay)
			if soNgay > 0 {
				o.Set("soNgayTre", float64(soNgay))
			} else {
				o.Set("conNgay", float64(-soNgay))
			}
		}
		if tdOff {
			o.Set("tienDo", hidden())
		} else if td != "" {
			o.Set("tienDo", clean(td, maxStr))
		} else {
			o.Set("tienDo", "Chưa đặt")
		}
		rs = append(rs, row{ngay: ngay, o: o})
	}
	// trễ / giao thiếu trước, rồi theo ngày cần đặt tăng dần
	rank := map[string]int{"Quá ngày cần đặt": 0, "Giao thiếu": 1, "Sắp tới ngày cần đặt": 2}
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rank[jsval.S(rs[i].o.Val("tinhTrang"))], rank[jsval.S(rs[j].o.Val("tinhTrang"))]
		if a != b {
			return a < b
		}
		return rs[i].ngay < rs[j].ngay
	})
	list := make([]any, len(rs))
	for i, r := range rs {
		list[i] = r.o
	}
	out := fitRows("lines", list, argInt(args, "limit", 30, 1, maxRows))
	out.Set("maDA", code)
	out.Set("homNay", today.Format(muaNgay))
	out.Set("quaNgayCanDat", float64(tre))
	out.Set("giaoThieu", float64(giaoThieu))
	out.Set("sapToi7Ngay", float64(sapToi))
	if tdOff {
		out.Set("luuY", "Cột Tiến độ hàng bị ẩn theo quyền: danh sách gồm mọi dòng quá / sắp tới ngày cần đặt, không xét đã đặt hay chưa")
	}
	return out, nil
}
