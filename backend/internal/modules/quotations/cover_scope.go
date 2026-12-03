package quotations

// Quyền theo hạng mục (mã cây TREE = stt của tờ bìa; module access, cats.go) trên tờ bìa, chỉ bản Go:
//   - đọc: mục có stt bị ẩn ở tab Xuất báo giá không trả ra; tờ bìa dựng từ mẫu chỉ cộng dòng của hạng mục được xem;
//   - ghi: mục bị ẩn giữ theo bản đang lưu (chưa lưu thì theo mẫu), mục bị ẩn client gửi lên bị bỏ.
// Không giới hạn theo hạng mục (contracts.CatRulesOf = nil): gọi thẳng hàm lõi, y như cũ.

import (
	"context"
	"math"
	"strconv"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/qscore"
)

// coverStt: stt của 1 mục tờ bìa (object client gửi hoặc dòng đọc ra).
func coverStt(r any) string { return jsval.S(prop(r, "stt")) }

// catCoverRows: bỏ mục có stt bị ẩn ở tab Xuất báo giá.
func catCoverRows(rows []any, cr contracts.CatRules) []any {
	if cr == nil {
		return rows
	}
	out := []any{}
	for _, r := range rows {
		if !cr.Hidden("export", coverStt(r)) {
			out = append(out, r)
		}
	}
	return out
}

// coverLeaf: mục stt không có mục con trong rows (coverHasChild của giao diện).
func coverLeaf(rows []any, stt string) bool {
	for _, r := range rows {
		if s := coverStt(r); s != stt && strings.HasPrefix(s, stt+".") {
			return false
		}
	}
	return true
}

// catHiddenCost: tổng thành tiền bán của dòng thuộc mục stt mà hạng mục bị ẩn (hidden); has = có dòng như vậy.
func catHiddenCost(lines []any, stt string, hidden func(code string) bool) (sum float64, has bool) {
	for _, l := range lines {
		nh := jsval.Get(l, "nhom")
		if qscore.InCode(nh, stt) && hidden(jsval.S(nh)) {
			sum += qscore.N(jsval.Get(l, "thanhTienBan"))
			has = true
		}
	}
	return sum, has
}

// catCoverCost: bản sao rows với chi phí của mục LÁ có dòng thuộc hạng mục bị ẩn trừ phần thành tiền của các dòng đó (không âm),
// để tờ bìa / file không lộ tổng của hạng mục bị ẩn. Mục không vướng giữ nguyên (kể cả số sửa tay).
func catCoverCost(rows, lines []any, hidden func(code string) bool) []any {
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = r
		st := coverStt(r)
		m := jsval.AsMap(r)
		if m == nil || hidden(st) || !coverLeaf(rows, st) {
			continue
		}
		if sum, has := catHiddenCost(lines, st, hidden); has {
			out[i] = m.Clone().Set("chiPhi", jsval.Round(math.Max(0, qscore.N(m.Val("chiPhi"))-sum)))
		}
	}
	return out
}

// exportHidden: hạng mục bị ẩn ở tab Xuất báo giá theo luật cr.
func exportHidden(cr contracts.CatRules) func(string) bool {
	return func(code string) bool { return cr.Hidden("export", code) }
}

// BuildCoverFromTemplateFor: BuildCoverFromTemplate cho người xem a.
func (s *Service) BuildCoverFromTemplateFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr == nil {
		return s.BuildCoverFromTemplate(ctx, maDA)
	}
	var lines []any
	if jsval.Truthy(maDA) {
		if lines, err = s.lines.GetLines(ctx, maDA); err != nil {
			return nil, err
		}
	}
	seen := []any{}
	for _, l := range lines {
		if !cr.Hidden("export", jsval.S(jsval.Get(l, "nhom"))) {
			seen = append(seen, l)
		}
	}
	return catCoverRows(coverFromTemplate(seen), cr), nil
}

// GetCoverOrInitFor: GetCoverOrInit cho người xem a.
func (s *Service) GetCoverOrInitFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr == nil {
		return s.GetCoverOrInit(ctx, maDA)
	}
	cur, err := s.GetCover(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if len(cur) > 0 {
		lines, err := s.lines.GetLines(ctx, maDA)
		if err != nil {
			return nil, err
		}
		return catCoverRows(catCoverCost(cur, lines, exportHidden(cr)), cr), nil
	}
	return s.BuildCoverFromTemplateFor(ctx, a, maDA)
}

// SaveCoverFor: SaveCover cho người gọi a - mục bị ẩn giữ theo bản đang lưu, xếp xen theo thứ tự cây; kết quả bỏ mục bị ẩn.
// rows sai kiểu / có phần tử null: để hàm lõi báo đúng lỗi cũ.
func (s *Service) SaveCoverFor(ctx context.Context, a *actor.Actor, maDA, rows any) ([]any, error) {
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr == nil {
		return s.SaveCover(ctx, maDA, rows)
	}
	var list []any
	if jsval.Truthy(rows) {
		var ok bool
		if list, ok = rows.([]any); !ok {
			return s.SaveCover(ctx, maDA, rows)
		}
	}
	for _, r := range list {
		if jsval.IsNullish(r) {
			return s.SaveCover(ctx, maDA, rows)
		}
	}
	full, err := s.GetCoverOrInit(ctx, maDA)
	if err != nil {
		return nil, err
	}
	lines, err := s.lines.GetLines(ctx, maDA)
	if err != nil {
		return nil, err
	}
	hidden := exportHidden(cr)
	var keep []any
	stored := map[string]any{} // mục LÁ có dòng của hạng mục bị ẩn: chi phí giữ theo bản đang lưu (người này chỉ thấy số đã trừ)
	for _, r := range full {
		st := coverStt(r)
		if hidden(st) {
			keep = append(keep, r)
			continue
		}
		if _, has := catHiddenCost(lines, st, hidden); has && coverLeaf(full, st) {
			stored[st] = prop(r, "chiPhi")
		}
	}
	sent := catCoverRows(list, cr)
	for i, r := range sent {
		if v, ok := stored[coverStt(r)]; ok {
			if m := jsval.AsMap(r); m != nil {
				sent[i] = m.Clone().Set("chiPhi", v)
			}
		}
	}
	res, err := s.SaveCover(ctx, maDA, mergeCover(sent, keep))
	if err != nil {
		return nil, err
	}
	return catCoverRows(catCoverCost(res, lines, hidden), cr), nil
}

// mergeCover: ghép mục gửi lên (sent) với mục bị ẩn đang lưu (keep), giữ thứ tự trong từng nhóm, mục ẩn chen theo thứ tự cây.
func mergeCover(sent, keep []any) []any {
	out := make([]any, 0, len(sent)+len(keep))
	i, j := 0, 0
	for i < len(sent) || j < len(keep) {
		if j < len(keep) && (i >= len(sent) || sttLess(coverStt(keep[j]), coverStt(sent[i]))) {
			out = append(out, keep[j])
			j++
		} else {
			out = append(out, sent[i])
			i++
		}
	}
	return out
}

// sttLess: thứ tự cây (3.2.10 sau 3.2.9).
func sttLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x < y
		}
	}
	return len(pa) < len(pb)
}
