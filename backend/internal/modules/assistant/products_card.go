package assistant

// Thẻ sản phẩm có cấu trúc gửi kèm JSON phản hồi /assistant/qs/chat cho giao diện (khoá "products", đặt trước "proposals").
// CHỈ trả về cho trình duyệt của người hỏi, KHÔNG gửi sang Gemini (giữ nguyên TestToolsNoLeakAlways).
// Mọi trường đều cắt theo quyền: spDeny, pdPrices, mục nhỏ sanpham/{thumb,thongSo,combo,variants} và khoá "_an" theo người tạo;
// giá bị ẩn / chưa nhập thì bỏ khoá, tuyệt đối không gửi số 0 hay chuỗi thay thế.

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	maxProdCards = 12
	maxCardSpecs = 4
	maxCardImg   = 300
	maxCardDesc  = 300
)

// spCard: dựng 1 thẻ sản phẩm từ bản ghi danh mục p đã qua spRows (GetProductsFor).
// Trả nil nếu p không có khoá ghi (spKeyOf).
func spCard(ctx context.Context, t *turn, p *omap.Map, dn spDeny, pp pdPrice, detail bool, comboN, bienTheN int) *omap.Map {
	if p == nil {
		return nil
	}
	key := spKeyOf(p)
	if key == "" {
		return nil
	}
	an := anSet(p)
	o := omap.Of("key", key)
	if id := p.Val("recordId"); jsval.Truthy(id) {
		o.Set("recordId", jsval.ToString(id))
	}
	ten, ma := spLabel(p, dn)
	if ma != "" {
		o.Set("ma", clean(ma, maxStr))
	}
	o.Set("ten", clean(ten, maxStr))
	if !itemOff(ctx, t, "sanpham", "thumb") && !an["hinhAnh"] {
		if img := strings.TrimSpace(jsval.S(p.Val("hinhAnh"))); img != "" {
			o.Set("hinhAnh", clip(img, maxCardImg))
		}
	}
	for _, k := range []string{"thuongHieu", "ncc", "hangMuc", "dvt"} {
		if dn[k] || an[k] {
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
	if !dn["daDuyet"] && !an["daDuyet"] {
		o.Set("daDuyet", p.Val("daDuyet") == true)
	}
	if p.Val("spChung") == true {
		o.Set("spChung", true)
	}
	if !itemOff(ctx, t, "sanpham", "thongSo") {
		specs := make([]any, 0, maxCardSpecs)
		for _, k := range []string{"congSuat", "nhietDo", "gocChieu", "kichThuocVS", "mauSac", "baoHanh"} {
			if len(specs) >= maxCardSpecs {
				break
			}
			src := k
			if src == "kichThuocVS" && strings.TrimSpace(jsval.S(p.Val(src))) == "" {
				src = "size"
			}
			if an[src] || (src == "kichThuocVS" && an["size"]) {
				continue
			}
			v := strings.Join(strings.Fields(jsval.S(p.Val(src))), " ")
			if v != "" {
				specs = append(specs, clip(v, maxAttr))
			}
		}
		if len(specs) > 0 {
			o.Set("thongSo", specs)
		}
	}
	if pp.banLe && !an["giaBanLe"] {
		putNonZero(o, "giaBanLe", p.Val("giaBanLe"))
	}
	if pp.ck && !an["ckDaiLy"] && !an["giaBanLe"] {
		putNonZero(o, "ckDaiLy", p.Val("ckDaiLy"))
	}
	if pp.daiLy && !an["donGiaVon"] {
		putNonZero(o, "giaDaiLy", p.Val("donGiaVon"))
	}
	if detail {
		o.Set("detail", true)
		if !dn["moTa"] && !an["moTa"] {
			if mt := redactFree(clean(jsval.S(p.Val("moTa")), maxCardDesc)); mt != "" {
				o.Set("moTa", mt)
			}
		}
		if comboN > 0 && !itemOff(ctx, t, "sanpham", "combo") {
			o.Set("comboN", float64(comboN))
		}
		if bienTheN > 0 && !itemOff(ctx, t, "sanpham", "variants") {
			o.Set("bienTheN", float64(bienTheN))
		}
	}
	return o
}

func appendUniqueCard(dst []*omap.Map, c *omap.Map) []*omap.Map {
	if c == nil || len(dst) >= maxProdCards {
		return dst
	}
	k := jsval.S(c.Val("key"))
	if k == "" {
		return dst
	}
	for _, x := range dst {
		if jsval.S(x.Val("key")) == k {
			return dst
		}
	}
	return append(dst, c)
}

func (t *turn) addSearchCard(c *omap.Map) { t.searchCards = appendUniqueCard(t.searchCards, c) }
func (t *turn) addDetailCard(c *omap.Map) { t.detailCards = appendUniqueCard(t.detailCards, c) }

// setCompareCards: lưu bộ thẻ so sánh sản phẩm bị thay thế / thay thế đề xuất (giới hạn maxProdCards, chống trùng key).
func (t *turn) setCompareCards(cards []*omap.Map) {
	out := make([]*omap.Map, 0, len(cards))
	for _, c := range cards {
		out = appendUniqueCard(out, c)
	}
	if len(out) > 0 {
		t.compareCards = out
	}
}

// prodCards: danh sách thẻ trả giao diện (ưu tiên compareCards > detailCards > searchCards).
func (t *turn) prodCards() []any {
	src := t.compareCards
	if len(src) == 0 {
		src = t.detailCards
	}
	if len(src) == 0 {
		src = t.searchCards
	}
	if len(src) == 0 {
		return nil
	}
	out := make([]any, len(src))
	for i, c := range src {
		out[i] = c
	}
	return out
}
