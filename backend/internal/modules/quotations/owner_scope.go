package quotations

// Quyền theo người tạo (module access, bảng access_owner_grants) trên file báo giá, chỉ bản Go: người xem bị bỏ xem Giá bán lẻ,
// %Chiết khấu hoặc Giá đại lý (tab sanpham) trên sản phẩm của một người tạo thì dòng bóc tách lấy từ sản phẩm đó để trống mọi ô giá
// (giá vốn, giá đại lý, đơn giá bán, thành tiền và các số tính ra từ chúng), dòng cộng của hạng mục không cộng thành tiền của dòng
// này. Chủ của dòng do takeoff tìm (VisibleLines: dòng bị ẩn có khoá "_an"). Không có luật nào: y như cũ, không đọc thêm gì.

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// visLiner (takeoff, phần tuỳ chọn của contracts.LineReader): dòng theo mọi quyền của a; dòng bị ẩn giá theo người tạo có "_an".
type visLiner interface {
	VisibleLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error)
}

// ownerExportKeys: khoá cột (kể cả khoá thô của dòng) để trống trên dòng bị ẩn giá theo người tạo.
var ownerExportKeys = []any{"giaNCC", "donGiaVon", "chietKhau", "giaDaiLy", "lnPct", "donGia", "donGiaBan", "donGiaCK", "markup",
	"margin", "lnVnd", "thanhTien", "thanhTienBan", "thanhTienVon", "giamGiaNcc", "extra"}

// ownerRules: luật theo người tạo của a ở QS; nil = không giới hạn. Lỗi đọc quyền trả nguyên (không xuất).
func (s *Service) ownerRules(ctx context.Context, a *actor.Actor) (contracts.OwnerRules, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	return contracts.OwnerRulesOf(s.access, ctx, a, "qs")
}

// ownerLines: bản sao dòng bị ẩn giá theo người tạo có "_an" = ownerExportKeys; dòng khác giữ nguyên. Bộ đọc dòng không cắt được
// theo người tạo -> mọi dòng bị ẩn (đóng).
func (s *Service) ownerLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error) {
	var vis []any
	if vl, ok := s.lines.(visLiner); ok {
		var err error
		if vis, err = vl.VisibleLines(ctx, a, lines); err != nil {
			return nil, err
		}
	}
	an := dongAnChu(lines, vis, true)
	out := make([]any, len(lines))
	for i, l := range lines {
		m, ok := l.(*omap.Map)
		if !an[i] || !ok {
			out[i] = l
			continue
		}
		out[i] = m.Clone().Set("_an", ownerExportKeys)
	}
	return out, nil
}

// dongAnChu: dòng nào của raw bị ẩn giá theo người tạo, với vis = VisibleLines(raw). VisibleLines chỉ bỏ dòng, không đổi thứ tự:
// cùng độ dài thì khớp theo vị trí, không thì theo lineId; dòng không còn trong vis (hoặc không có lineId) lấy giá trị thieu.
func dongAnChu(raw, vis []any, thieu bool) []bool {
	out := make([]bool, len(raw))
	if len(vis) == len(raw) {
		for i := range raw {
			out[i] = len(jsval.AsArray(jsval.Get(vis[i], "_an"))) > 0
		}
		return out
	}
	an := map[string]bool{}
	for _, v := range vis {
		if id := jsval.S(jsval.Get(v, "lineId")); id != "" {
			an[id] = len(jsval.AsArray(jsval.Get(v, "_an"))) > 0
		}
	}
	for i, l := range raw {
		h, ok := an[jsval.S(jsval.Get(l, "lineId"))]
		out[i] = h || (!ok && thieu)
	}
	return out
}

// dongAn: ô k của dòng l bị ẩn theo người tạo (ownerLines).
func dongAn(l any, k string) bool {
	for _, x := range jsval.AsArray(jsval.Get(l, "_an")) {
		if jsval.S(x) == k {
			return true
		}
	}
	return false
}
