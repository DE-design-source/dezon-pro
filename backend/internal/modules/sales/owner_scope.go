package sales

// Quyền theo người tạo (module access, bảng access_owner_grants) trên giá trị dự án của khách hàng, chỉ bản Go: dự án có dòng bóc
// tách lấy từ sản phẩm mà người xem bị bỏ xem giá (Giá bán lẻ, %Chiết khấu, Giá đại lý của người tạo sản phẩm) thì tổng vốn
// và tổng bán không gửi (von / soLuong suy ra được giá đại lý, ban / soLuong ra đơn giá bán). Chủ của dòng do takeoff tìm (VisibleLines: dòng bị ẩn có khoá "_an").

import (
	"context"
	"math"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// visLiner (takeoff, phần tuỳ chọn của contracts.LineReader): dòng theo mọi quyền của a; dòng bị ẩn giá theo người tạo có "_an".
type visLiner interface {
	VisibleLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error)
}

// chuAn: có dòng của raw bị ẩn giá theo người tạo với a. thieu: dòng không còn trong kết quả của VisibleLines (bỏ theo hạng mục)
// vẫn được cộng vào tổng -> coi như bị ẩn. Không có luật -> false, không đọc thêm; bộ đọc dòng không cắt được -> true (đóng).
func (s *Service) chuAn(ctx context.Context, a *actor.Actor, raw []any, thieu bool) (bool, error) {
	an, err := s.chuAnNhieu(ctx, a, [][]any{raw}, thieu)
	if err != nil {
		return false, err
	}
	return an[0], nil
}

// chuAnNhieu: chuAn cho nhiều dự án (raws[i] = dòng của dự án i) bằng 1 lần VisibleLines trên mọi dòng ghép lại - VisibleLines
// xét từng dòng độc lập, lineId là id dòng trong database (không trùng giữa các dự án) - để takeoff dựng chỉ mục danh mục / thư
// viện công tác 1 lần thay vì mỗi dự án.
func (s *Service) chuAnNhieu(ctx context.Context, a *actor.Actor, raws [][]any, thieu bool) ([]bool, error) {
	out := make([]bool, len(raws))
	if len(raws) == 0 {
		return out, nil
	}
	ow, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil || ow == nil {
		return out, err
	}
	vl, ok := s.lines.(visLiner)
	if !ok {
		for i := range out {
			out[i] = true
		}
		return out, nil
	}
	var all []any
	for _, r := range raws {
		all = append(all, r...)
	}
	vis, err := vl.VisibleLines(ctx, a, all)
	if err != nil {
		return nil, err
	}
	an, k := dongAnChu(all, vis, thieu), 0
	for i, r := range raws {
		for range r {
			out[i] = out[i] || an[k]
			k++
		}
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

// insightGiaTri: khoá trong noi_dung của bản phân tích (kd_goi_y) ghi tổng bán dự án QS đã đưa vào prompt (0 = không đưa); insightOut /
// insightContent không trả ra.
const insightGiaTri = "giaTriQS"

// giaTriQS: tổng bán dự án mà prompt ghi vào "Giá trị dự kiến" (như prompt: chỉ khi > 0), 0 = không đưa.
func (in *insightIn) giaTriQS() float64 {
	if q, ok := in.quote.(*omap.Map); ok {
		if b := jsval.ToNumber(q.Val("ban")); b > 0 {
			return b
		}
	}
	return 0
}

// insightAn: bản phân tích r của khách lead do NGƯỜI KHÁC lập có thể chứa tổng bán dự án (prompt theo quyền người lập) mà người
// xem a không được thấy -> không trả / không đưa vào hội thoại cho a. Người xem không có luật theo người tạo / hạng mục: thấy.
// Bản ghi tổng đã đưa (insightGiaTri): ẩn khi tổng của a khác tổng đó (dòng bị ẩn, bị bỏ theo hạng mục) hoặc khách không còn gắn
// dự án; bản cũ không ghi: ẩn khi tổng của a đang bị ẩn theo người tạo. q: tổng theo quyền của a (getQuoteFor) nếu đã có, coQ =
// false thì tự đọc. Lỗi đọc quyền -> lỗi.
func (s *Service) insightAn(ctx context.Context, a *actor.Actor, lead, r *omap.Map, q any, coQ bool) (bool, error) {
	if r == nil || a == nil {
		return false, nil
	}
	if u := jsval.Str(a.UID); u != "" && jsval.Str(r.Val("nguoi_tao")) == u {
		return false, nil
	}
	nd := jsval.AsMap(r.Val("noi_dung"))
	coGT := nd != nil && nd.Has(insightGiaTri)
	gt := 0.0
	if coGT {
		if gt = jsval.ToNumber(nd.Val(insightGiaTri)); gt <= 0 {
			return false, nil
		}
	}
	ow, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil {
		return false, err
	}
	cr, err := contracts.CatRulesOf(s.access, ctx, a, "qs")
	if err != nil {
		return false, err
	}
	if ow == nil && cr == nil {
		return false, nil
	}
	if jsval.Str(lead.Val("ma_da")) == "" {
		return coGT, nil
	}
	if !coQ {
		if q, err = s.getQuoteFor(ctx, a, lead); err != nil {
			return false, err
		}
	}
	qm := jsval.AsMap(q)
	if qm == nil {
		return true, nil
	}
	if jsval.Truthy(qm.Val("an")) {
		return true, nil
	}
	return coGT && math.Round(jsval.ToNumber(qm.Val("ban"))) != math.Round(gt), nil
}
