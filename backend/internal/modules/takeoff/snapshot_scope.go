package takeoff

// Luật xem của Bóc tách áp trên BẢN CHỤP dòng (contracts.SnapshotViewer): module khác giữ bản sao dòng đã gửi đi (quoterequests) hỏi ở
// đây để không trả cho người xem hạng mục / giá mà bảng Bóc tách đang ẩn với họ. Dòng, dự án gốc có thể đã xoá hoặc đã đổi.

import (
	"context"
	"slices"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var _ contracts.SnapshotViewer = (*Service)(nil)

const (
	snapCols = "id,ma_sp,ten_sp,dvt,extra" // cột hideOf cần để tìm nguồn giá của dòng
	snapPage = 500                         // số id mỗi lần đọc
)

// SnapshotRules (contracts.SnapshotViewer): nil = a không bị giới hạn theo hạng mục, thương hiệu hay người tạo.
func (s *Service) SnapshotRules(ctx context.Context, a *actor.Actor, lines []*omap.Map) ([]contracts.SnapshotRule, error) {
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.ownerOf(ctx, a)
	if err != nil || (cr == nil && ow == nil) {
		return nil, err
	}
	cv, out := newCatView(cr, lineTabs), make([]contracts.SnapshotRule, len(lines))
	ask := []string{} // dòng gốc phải đọc: bản chụp thiếu ctId, spId nên có thể chưa biết hết nguồn giá
	for i, l := range lines {
		if cv != nil {
			code := jsval.S(l.Val("nhom"))
			out[i] = cv.snapshot(code)
		}
		if ow == nil {
			continue
		}
		h, id := ow.hideOf(l), jsval.S(l.Val("lineId"))
		if id == "" && !ow.sourced(l) { // không có dòng gốc (nhà cung cấp thêm): không thấy nguồn theo mã thì theo thương hiệu ghi trên dòng
			h = h.or(ow.prodHide(prodKey(l)))
		}
		if hidePrices(&out[i], h); id != "" && !(out[i].NoCost && out[i].NoSale) {
			ask = append(ask, id)
		}
	}
	if len(ask) == 0 {
		return out, nil
	}
	cur, err := s.linesByID(ctx, ask)
	if err != nil {
		return nil, err
	}
	for i, l := range lines {
		if id := jsval.S(l.Val("lineId")); id != "" && !(out[i].NoCost && out[i].NoSale) {
			hidePrices(&out[i], ow.originHide(l, cur[id]))
		}
	}
	return out, nil
}

// hidePrices: thêm các nhóm giá bị ẩn theo chủ (h) vào luật r.
func hidePrices(r *contracts.SnapshotRule, h lineHide) {
	r.NoCost, r.NoSale = r.NoCost || h.von || h.gia, r.NoSale || h.ban
}

// snapshot: luật hạng mục cho bản chụp ở hạng mục code. Người xem không có tab nào có bảng dòng (chỉ có Gửi yêu cầu báo giá): of() coi
// mọi dòng là ẩn, nên chỉ xét hạng mục bị bỏ đích danh.
func (v *catView) snapshot(code string) contracts.SnapshotRule {
	if x, ok := v.r.(contracts.CatExplicit); ok && !slices.ContainsFunc(v.tabs, func(t string) bool { return v.r.Can(t, "view") }) {
		denied := func(item string) bool {
			return slices.ContainsFunc(v.tabs, func(t string) bool { return x.CatDenied(t, code, item) })
		}
		return contracts.SnapshotRule{Hidden: denied("*"), NoCost: denied("giaNCC"), Blank: blankKeys(func(i int) bool {
			return !slices.ContainsFunc(catFields[i].cols, func(col string) bool { return !denied(col) })
		})}
	}
	c := v.of(code)
	return contracts.SnapshotRule{Hidden: !c.seen, NoCost: v.noCost(code), Blank: blankKeys(func(i int) bool { return c.blank[i] })}
}

// blankKeys: khoá của các trường (vị trí trong catFields) bị đặt rỗng.
func blankKeys(blank func(i int) bool) []string {
	var out []string
	for i, fd := range catFields {
		if blank(i) {
			out = append(out, fd.key)
		}
	}
	return out
}

// noCost: giá NCC bị bỏ xem ở hạng mục code. Bóc tách thấy dòng thì theo cột Giá NCC của Bóc tách (như denyCarry của access); không thì
// như dòng bóc tách: bị bỏ ở mọi tab còn thấy dòng.
func (v *catView) noCost(code string) bool {
	if !v.r.Hidden("boc", code) {
		return v.r.Denied("boc", code, "giaNCC", "view")
	}
	return v.of(code).blank[catIdx["donGiaVon"]]
}

// sourced: tìm được nguồn giá của bản chụp theo mã sản phẩm / công tác nên hideOf đã trả lời đủ.
func (v *ownerView) sourced(l *omap.Map) bool {
	_, found := v.creators(l)
	return found || len(v.ctCands(l)) > 0
}

// originHide: nhóm giá bị ẩn khi bản chụp chưa cho thấy phải ẩn đủ: hỏi thêm dòng gốc cur (biết công tác / sản phẩm nguồn qua ctId, spId, kể cả đã xoá).
// Dòng gốc đã xoá hoặc đã đổi sang mã khác: chỉ còn bản chụp, không tìm được nguồn theo mã thì đóng (như spLost, ctLost).
func (v *ownerView) originHide(l, cur *omap.Map) lineHide {
	if cur != nil && normCode(l.Val("maSP")) == normCode(cur.Val("maSP")) {
		return v.hideOf(cur)
	}
	if v.sourced(l) {
		return lineHide{}
	}
	return ownerAll
}

// linesByID: dòng đang lưu (lineToObj) theo id.
func (s *Service) linesByID(ctx context.Context, ids []string) (map[string]*omap.Map, error) {
	seen, list := map[string]bool{"": true}, []string{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			list = append(list, id)
		}
	}
	out := map[string]*omap.Map{}
	for len(list) > 0 {
		n := min(snapPage, len(list))
		rows, err := s.repo.FindLines(ctx, list[:n])
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			l := lineToObj(r)
			out[jsval.S(l.Val("lineId"))] = l
		}
		list = list[n:]
	}
	return out, nil
}
