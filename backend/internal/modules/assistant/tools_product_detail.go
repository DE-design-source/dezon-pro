package assistant

// Công cụ CHỈ ĐỌC của tab Danh sách sản phẩm: productDetail (chi tiết 1 sản phẩm + combo + biến thể + lịch sử sửa) và
// workItemHistory (lịch sử sửa 1 công tác Phần thô). Sản phẩm tìm trong đúng danh mục người hỏi xem được (spRows = GetProductsFor);
// combo / biến thể / lịch sử đọc qua ProductDetailViewer (materials đã cắt theo quyền). Giá bị ẩn (nhóm von / giaNCC, mục nhỏ,
// "_an" theo người tạo) -> "bị ẩn theo quyền", không gửi 0. Lịch sử bỏ dòng đổi giá mà người hỏi không được xem.

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

func init() {
	register(toolSpec{Name: "productDetail", Tabs: []string{"sanpham"},
		Desc: "Chi tiết 1 sản phẩm trong danh mục (thông tin, giá theo quyền, combo đi kèm, biến thể, lịch sử sửa). " +
			"Nhận mã sản phẩm hoặc tên; nhiều sản phẩm khớp thì trả danh sách để hỏi lại.",
		Params: obj([]string{"ma"}, map[string]*gemini.Schema{
			"ma":     str("Mã sản phẩm hoặc từ khoá tên"),
			"lichSu": integer("Số dòng lịch sử sửa muốn xem (0 = không xem, mặc định 10)"),
		}),
		Run: pdRun})
	register(toolSpec{Name: "workItemHistory", Tabs: []string{"sanpham"}, Show: []string{"sanpham"},
		Desc:   "Lịch sử sửa 1 công tác Phần thô (id lấy từ searchWorkItems): trường, giá trị cũ / mới, người sửa, thời điểm.",
		Params: obj([]string{"id"}, map[string]*gemini.Schema{"id": str("id công tác"), "limit": integer("Số dòng, mặc định 20")}),
		Run:    pdWorkHist})
}

// pdPrice: cách hiện 3 giá của sản phẩm với người hỏi (false = bị ẩn theo quyền).
type pdPrice struct{ banLe, ck, daiLy bool }

func pdPrices(ctx context.Context, t *turn) pdPrice {
	banLe := !t.hid.gia && !itemOff(ctx, t, "sanpham", "gia_ban_le")
	return pdPrice{
		banLe: banLe,
		// giá đại lý + % CK suy ra giá bán lẻ: giá bán lẻ bị ẩn thì không gửi % CK
		ck:    banLe && !t.hid.von && !itemOff(ctx, t, "sanpham", "ck_dai_ly_pct"),
		daiLy: !t.hid.von && !itemOff(ctx, t, "sanpham", "giaDaiLy"),
	}
}

// pdPut: số giá k (khoá nguồn src) của p: bị ẩn -> hidden(); số > 0 -> số; còn lại (chưa nhập) bỏ khoá.
func pdPut(o, p *omap.Map, k, src string, show bool, an map[string]bool) {
	if !show || an[src] {
		o.Set(k, hidden())
		return
	}
	putNonZero(o, k, p.Val(src))
}

func (pp pdPrice) put(o, p *omap.Map) {
	an := anSet(p)
	pdPut(o, p, "giaBanLe", "giaBanLe", pp.banLe, an)
	pdPut(o, p, "ckDaiLy", "ckDaiLy", pp.ck, an)
	pdPut(o, p, "giaDaiLy", "donGiaVon", pp.daiLy, an)
}

// spRefPre: tiền tố khoá riêng của 1 sản phẩm (spRef) gửi cho model, để chọn đúng 1 sản phẩm khi nhiều sản phẩm trùng mã (biến thể).
const spRefPre = "sp:"

// spRef: khoá riêng của sản phẩm = "sp:" + khoá ghi (recordId, không có thì mã).
func spRef(p *omap.Map) string {
	if k := spKeyOf(p); k != "" {
		return spRefPre + k
	}
	return ""
}

// deMucOf: đề mục trên cây của sản phẩm (ngành), dạng "3.2.2 Sơn nước"; khác hangMuc (loại sản phẩm, vd "Bả matit").
// Ngành son và son2 cùng đề mục 3.2.2. Không có đề mục -> "".
func deMucOf(p *omap.Map) string {
	muc := strings.TrimSpace(jsval.S(p.Val("muc")))
	if c := nodeOfMuc(muc); c != "" {
		return c + " " + muc
	}
	return muc
}

// spPickInfo: 1 dòng mô tả ứng viên khi nhiều sản phẩm khớp (khoá, tên, kích thước, hạng mục, trạng thái duyệt; bỏ trường bị ẩn).
func spPickInfo(p *omap.Map, dn spDeny) string {
	an := anSet(p)
	ten, ma := spLabel(p, dn)
	s := spRef(p) + " = " + ten
	if ma != "" && ma != ten {
		s += " [" + ma + "]"
	}
	var ex []string
	if d := deMucOf(p); d != "" {
		ex = append(ex, "đề mục "+d)
	}
	for _, k := range []string{"kichThuoc", "hangMuc", "thuongHieu"} {
		if v := jsval.S(p.Val(k)); v != "" && !dn[k] && !an[k] {
			ex = append(ex, v)
		}
	}
	if !dn["daDuyet"] {
		if p.Val("daDuyet") == true {
			ex = append(ex, "đã duyệt")
		} else {
			ex = append(ex, "chưa duyệt")
		}
	}
	if len(ex) > 0 {
		s += " (" + strings.Join(ex, ", ") + ")"
	}
	return s
}

// pdFind: sản phẩm khớp q: khoá riêng "sp:..." (spRef) chọn đúng 1 sản phẩm; trùng mã (bỏ dấu, không phân biệt hoa thường) thắng;
// không có thì mọi từ có trong mã / tên.
func pdFind(rows []any, q string, dn spDeny) []*omap.Map {
	if k := strings.TrimSpace(q); strings.HasPrefix(strings.ToLower(k), spRefPre) {
		want := strings.TrimSpace(k[len(spRefPre):])
		for _, r := range rows {
			if p := jsval.AsMap(r); p != nil && want != "" && spKeyOf(p) == want {
				return []*omap.Map{p}
			}
		}
		return nil
	}
	nq := qscore.Normalize(strings.TrimSpace(q))
	var exact, like []*omap.Map
	ws := words(q)
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		an := anSet(p)
		if !dn["ma"] && !an["ma"] && nq != "" && qscore.Normalize(jsval.S(p.Val("ma"))) == nq {
			exact = append(exact, p)
			continue
		}
		keys := []string{"ten"}
		if !dn["ma"] && !an["ma"] {
			keys = append(keys, "ma")
		}
		if len(ws) > 0 && matchAll(ws, hayOf(p, keys...)) {
			like = append(like, p)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return like
}

func pdRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	q := argStr(args, "ma")
	if q == "" {
		return errRes("Thiếu mã hoặc tên sản phẩm"), nil
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	dn := t.s.spDenied(ctx, t)
	pp := pdPrices(ctx, t)
	found := pdFind(rows, q, dn)
	if len(found) > 0 {
		if found = slices.DeleteFunc(found, func(p *omap.Map) bool { return !t.timDuoc(p) }); len(found) == 0 {
			return errRes("Sản phẩm " + clean(q, 64) + " chưa được duyệt. " + ghiChuDuyet), nil
		}
	}
	switch {
	case len(found) == 0:
		return errRes("Không tìm thấy sản phẩm " + clean(q, 64)), nil
	case len(found) > 1:
		list := []any{}
		for i, p := range found {
			o := omap.New()
			for _, k := range []string{"ma", "ten", "thuongHieu", "kichThuoc"} {
				if !dn[k] && !anSet(p)[k] {
					o.Set(k, txt(p.Val(k)))
				}
			}
			if !dn["daDuyet"] {
				o.Set("daDuyet", p.Val("daDuyet") == true)
			}
			o.Set("khoa", spRef(p))
			list = append(list, o)
			if i < 10 {
				t.addSearchCard(spCard(ctx, t, p, dn, pp, false, 0, 0))
			}
		}
		r := fitRows("ketQua", list, 10)
		r.Set("ghiChu", "Có nhiều sản phẩm khớp (có thể là các biến thể trùng mã): chọn theo tên / kích thước / trạng thái người dùng nêu "+
			"rồi gọi lại với khoá (khoa, dạng sp:...); không chắc thì hỏi người dùng chọn sản phẩm nào")
		return r, nil
	}
	p := found[0]
	an := anSet(p)
	o := omap.New()
	for _, k := range []string{"ma", "ten", "hangMuc", "nhom", "thuongHieu", "ncc", "dvt", "moTa", "kichThuoc", "tinhNang", "baoHanh"} {
		if dn[k] || an[k] {
			if p.Has(k) {
				o.Set(k, hidden())
			}
			continue
		}
		if v := txt(p.Val(k)); v != "" {
			o.Set(k, v)
		}
	}
	if c := nodeOfMuc(jsval.S(p.Val("muc"))); c != "" {
		o.Set("maHangMuc", c)
	}
	if d := deMucOf(p); d != "" {
		o.Set("deMuc", d)
	}
	if !dn["daDuyet"] {
		o.Set("daDuyet", p.Val("daDuyet") == true)
	}
	pp.put(o, p)
	if t.s.productInfo == nil {
		t.addDetailCard(spCard(ctx, t, p, dn, pp, true, 0, 0))
		return o, nil
	}
	key := jsval.S(p.Val("ma"))
	if id := p.Val("recordId"); jsval.Truthy(id) {
		key = jsval.ToString(id) // id toàn chữ số: GetDbProduct tìm theo id, không thì theo mã
	}
	comboN, bienTheN := 0, 0
	if !itemOff(ctx, t, "sanpham", "combo") {
		cb, err := t.s.productInfo.GetComboFor(ctx, t.a, key)
		if err != nil {
			return nil, err
		}
		comboN = len(cb)
		o.Set("combo", pdList(cb, pp, dn, "comboSL"))
	}
	if !itemOff(ctx, t, "sanpham", "variants") {
		bt, err := t.s.productInfo.GetBienTheFor(ctx, t.a, key)
		if err != nil {
			return nil, err
		}
		bienTheN = len(bt)
		o.Set("bienThe", pdList(bt, pp, dn, ""))
	}
	if n := argInt(args, "lichSu", 10, 0, maxRows); n > 0 && !itemOff(ctx, t, "sanpham", "history") && !dn["ma"] && !an["ma"] {
		hs, err := t.s.productInfo.GetProductHistoryFor(ctx, t.a, jsval.S(p.Val("ma")))
		if err != nil {
			return nil, err
		}
		o.Set("lichSu", pdHist(hs, n, func(f string) bool { return pdPriceField(f, pp) }))
	}
	t.addDetailCard(spCard(ctx, t, p, dn, pp, true, comboN, bienTheN))
	return o, nil
}

// pdList: combo / biến thể: mã, tên, thương hiệu, ĐVT (+ số lượng trong bộ), giá theo quyền; tối đa 20 dòng.
func pdList(rows []any, pp pdPrice, dn spDeny, slKey string) *omap.Map {
	list := []any{}
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		an := anSet(p)
		o := omap.New()
		for _, k := range []string{"ma", "ten", "thuongHieu", "dvt"} {
			if !dn[k] && !an[k] {
				o.Set(k, txt(p.Val(k)))
			}
		}
		if slKey != "" {
			putNum(o, "soLuong", p.Val(slKey))
		}
		pp.put(o, p)
		list = append(list, o)
	}
	return fitRows("dong", list, 20)
}

// pdPriceField: dòng lịch sử sản phẩm đổi giá mà người hỏi không được xem (nhãn hoặc tên cột).
func pdPriceField(f string, pp pdPrice) bool {
	n := qscore.Normalize(f)
	switch {
	case strings.Contains(n, "GIA BAN LE") || strings.Contains(n, "GIA_BAN_LE") || strings.Contains(n, "BO NGUON") || strings.Contains(n, "BO_NGUON"):
		return !pp.banLe
	case strings.Contains(n, "CHIET KHAU") || strings.Contains(n, "CK_DAI_LY"):
		return !pp.ck
	case strings.Contains(n, "DAI LY") || strings.Contains(n, "DAI_LY"):
		return !pp.daiLy
	}
	return false
}

// pdHist: lịch sử {truong, cu, moi, nguoiSua, luc}, bỏ dòng skip(field), tối đa n dòng.
func pdHist(rows []any, n int, skip func(string) bool) *omap.Map {
	list := []any{}
	for _, r := range rows {
		h := jsval.AsMap(r)
		if h == nil {
			continue
		}
		f := jsval.S(h.Val("field"))
		if skip(f) {
			continue
		}
		list = append(list, omap.Of("truong", clean(f, 80), "cu", txt(h.Val("old")), "moi", txt(h.Val("new")),
			"nguoiSua", txt(h.Val("by")), "luc", txt(h.Val("at"))))
	}
	return fitRows("dong", list, n)
}

// pdPtFields: nhãn lịch sử công tác thuộc giá nhà thầu (nhóm pt, như ptAnCot của estimates).
var pdPtFields = map[string]bool{"ĐƠN GIÁ NHÀ THẦU": true, "GIÁ COST NHÀ THẦU": true, "CK NHÀ THẦU (%)": true, "LN / GIÁ VỐN MỤC TIÊU (%)": true,
	"don_gia_nha_thau": true, "gia_cost": true, "ck_nha_thau_pct": true, "ln_muc_tieu_pct": true}

func pdWorkHist(ctx context.Context, t *turn, args map[string]any) (any, error) {
	id := argStr(args, "id")
	if id == "" {
		return errRes("Thiếu id công tác"), nil
	}
	if t.s.workHistory == nil || t.s.workItems == nil {
		return errRes("Chưa có dữ liệu công tác"), nil
	}
	// chỉ công tác có trong thư viện người hỏi xem được (lọc công ty)
	ws, err := memo(t, "pd|ct", func() ([]any, error) { return t.s.workItems.CtListFor(ctx, t.a) })
	if err != nil {
		return nil, err
	}
	var ct *omap.Map
	for _, r := range ws {
		if c := jsval.AsMap(r); c != nil && jsval.ToString(c.Val("id")) == id {
			ct = c
			break
		}
	}
	if ct == nil {
		return errRes("Không tìm thấy công tác " + clean(id, 32)), nil
	}
	if itemOff(ctx, t, "sanpham", "history") {
		return errRes("Bạn không có quyền xem lịch sử sửa"), nil
	}
	hs, err := t.s.workHistory.CtGetHistoryFor(ctx, t.a, ct.Val("id"))
	if err != nil {
		return nil, err
	}
	ptOff := t.hid.pt || itemOff(ctx, t, "sanpham", "ptDgnt")
	dgOff := itemOff(ctx, t, "sanpham", "ptDg")
	r := pdHist(hs, argInt(args, "limit", 20, 1, maxRows), func(f string) bool {
		return (ptOff && pdPtFields[f]) || (dgOff && (f == "ĐƠN GIÁ" || f == "don_gia"))
	})
	r.Set("congTac", txt(ct.Val("ten")))
	return r, nil
}
