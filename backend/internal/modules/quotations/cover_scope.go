package quotations

// Quyền theo hạng mục (mã cây TREE = stt của tờ bìa; module access, cats.go) trên tờ bìa, chỉ bản Go:
//   - đọc: mục có stt bị ẩn ở tab Xuất báo giá không trả ra; tờ bìa dựng từ mẫu chỉ cộng dòng của hạng mục được xem;
//   - ghi: mục bị ẩn giữ theo bản đang lưu (chưa lưu thì theo mẫu), mục bị ẩn client gửi lên bị bỏ.
// Quyền theo người tạo (owner_scope.go, owner_pt.go): mục lá lấy tổng dòng / Phần thô thấy được hiện tại, mục sửa tay vướng phần
// bị ẩn để 0 (ownerCoverRows); ghi giữ chi phí đang lưu của mục đó.
// Không giới hạn theo hạng mục và không có luật theo người tạo: gọi thẳng hàm lõi, y như cũ.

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

// coverRules: luật tờ bìa của a: cr = quyền hạng mục, ow = có luật theo người tạo (owner_scope.go). Lỗi đọc quyền trả nguyên.
func (s *Service) coverRules(ctx context.Context, a *actor.Actor) (cr contracts.CatRules, ow bool, err error) {
	if cr, err = s.catRules(ctx, a); err != nil {
		return nil, false, err
	}
	o, err := s.ownerRules(ctx, a)
	if err != nil {
		return nil, false, err
	}
	return cr, o != nil, nil
}

// coverLines: dòng bóc tách của dự án cho tờ bìa; có luật theo người tạo (ow) thì dòng bị ẩn giá mang "_an" (ownerLines).
func (s *Service) coverLines(ctx context.Context, a *actor.Actor, maDA any, ow bool) ([]any, error) {
	lines, err := s.lines.GetLines(ctx, maDA)
	if err != nil || !ow {
		return lines, err
	}
	return s.ownerLines(ctx, a, lines)
}

// catHiddenOf: hạng mục bị ẩn ở tab Xuất báo giá theo cr; cr nil = không ẩn gì.
func catHiddenOf(cr contracts.CatRules) func(string) bool {
	if cr == nil {
		return func(string) bool { return false }
	}
	return exportHidden(cr)
}

// ownerHiddenCost: tổng thành tiền bán của dòng thuộc mục stt bị ẩn giá theo người tạo (dongAn) mà hạng mục không bị ẩn theo catHid
// (phần đó catCoverCost đã trừ); has = có dòng như vậy.
func ownerHiddenCost(lines []any, stt string, catHid func(string) bool) (sum float64, has bool) {
	for _, l := range lines {
		nh := jsval.Get(l, "nhom")
		if qscore.InCode(nh, stt) && dongAn(l, "thanhTienBan") && !catHid(jsval.S(nh)) {
			sum += qscore.N(jsval.Get(l, "thanhTienBan"))
			has = true
		}
	}
	return sum, has
}

// ownerCoverRows: tờ bìa cho người có luật theo người tạo (lines đã qua ownerLines: số thật, dòng bị ẩn giá có "_an"). Không trừ
// từ số đang lưu: số đó có thể gồm dòng bị ẩn mà người xem đã dời hoặc xoá khỏi mục. Mục LÁ không bị ẩn theo hạng mục:
//   - không sửa tay (bgCfg.tay): tổng thành tiền bán của các dòng thấy được hiện tại trong mục (3.1 / 3 cộng tổng Phần thô thấy được);
//   - sửa tay: mục đang có dòng / Phần thô bị ẩn, hoặc số đang lưu lệch tổng các dòng hiện tại (bản đủ) -> 0 kèm "_an":["chiPhi"];
//     không thì số đang lưu (lúc đó bằng tổng thấy được).
//
// Mục cha: tổng chi phí các mục lá con không bị ẩn theo hạng mục.
func ownerCoverRows(rows, lines []any, catHid func(string) bool, oc ownerCov) []any {
	out := make([]any, len(rows))
	la := map[string]float64{}
	for i, r := range rows {
		out[i] = r
		st := coverStt(r)
		m := jsval.AsMap(r)
		if m == nil || catHid(st) || !coverLeaf(rows, st) {
			continue
		}
		du, thay, an := 0.0, 0.0, false
		for _, l := range lines {
			nh := jsval.Get(l, "nhom")
			if !qscore.InCode(nh, st) {
				continue
			}
			v := qscore.N(jsval.Get(l, "thanhTienBan"))
			du += v
			if catHid(jsval.S(nh)) || dongAn(l, "thanhTienBan") {
				an = true
			} else {
				thay += v
			}
		}
		if ptCoverLeaf(rows, st, catHid) {
			du += oc.ptFull
			thay += oc.ptVis
			an = an || oc.ptFull != oc.ptVis
		}
		luu := qscore.N(m.Val("chiPhi"))
		switch {
		case !oc.tay(st):
			la[st] = jsval.Round(thay)
			out[i] = m.Clone().Set("chiPhi", la[st])
		case an || math.Abs(luu-du) > 1: // lệch quá phần làm tròn: số sửa tay có thể gồm dòng bị ẩn đã dời / xoá
			la[st] = 0
			out[i] = m.Clone().Set("chiPhi", 0.0).Set("_an", []any{"chiPhi"})
		default:
			la[st] = luu
		}
	}
	for i, r := range rows {
		st := coverStt(r)
		m := jsval.AsMap(r)
		if m == nil || catHid(st) || coverLeaf(rows, st) {
			continue
		}
		sum := 0.0
		for k, v := range la {
			if strings.HasPrefix(k, st+".") {
				sum += v
			}
		}
		out[i] = m.Clone().Set("chiPhi", jsval.Round(sum))
	}
	return out
}

// coverCost: chi phí mục lá thấy được với a: có luật theo người tạo (ow) thì ownerCoverRows (gồm cả hạng mục bị ẩn theo cr),
// không thì trừ dòng của hạng mục bị ẩn (cr).
func coverCost(rows, lines []any, cr contracts.CatRules, ow bool, oc ownerCov) []any {
	if ow {
		return ownerCoverRows(rows, lines, catHiddenOf(cr), oc)
	}
	if cr != nil {
		return catCoverCost(rows, lines, exportHidden(cr))
	}
	return rows
}

// coverOwnerCov: mục sửa tay + tổng Phần thô cho tờ bìa đã lưu khi có luật theo người tạo (ow); không có luật = rỗng.
func (s *Service) coverOwnerCov(ctx context.Context, a *actor.Actor, maDA any, ow bool) (ownerCov, error) {
	if !ow {
		return ownerCov{}, nil
	}
	return s.ownerCovOf(ctx, a, maDA, true)
}

// BuildCoverFromTemplateFor: BuildCoverFromTemplate cho người xem a (dòng của hạng mục bị ẩn và dòng bị ẩn giá theo người tạo không cộng).
func (s *Service) BuildCoverFromTemplateFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if ctx2, sh, ok, err := s.openShared(ctx, a, maDA); err != nil {
		return nil, err
	} else if ok { // dự án Dezon được chia sẻ (shared.go)
		return s.sharedCover(ctx, ctx2, a, sh, maDA, true)
	}
	cr, ow, err := s.coverRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr == nil && !ow {
		return s.BuildCoverFromTemplate(ctx, maDA)
	}
	var lines []any
	if jsval.Truthy(maDA) {
		if lines, err = s.coverLines(ctx, a, maDA, ow); err != nil {
			return nil, err
		}
	}
	catHid := catHiddenOf(cr)
	seen := []any{}
	for _, l := range lines {
		if !catHid(jsval.S(jsval.Get(l, "nhom"))) && !dongAn(l, "thanhTienBan") {
			seen = append(seen, l)
		}
	}
	return catCoverRows(coverFromTemplate(seen), cr), nil
}

// GetCoverOrInitFor: GetCoverOrInit cho người xem a.
func (s *Service) GetCoverOrInitFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if ctx2, sh, ok, err := s.openShared(ctx, a, maDA); err != nil {
		return nil, err
	} else if ok { // dự án Dezon được chia sẻ (shared.go)
		return s.sharedCover(ctx, ctx2, a, sh, maDA, false)
	}
	cr, ow, err := s.coverRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr == nil && !ow {
		return s.GetCoverOrInit(ctx, maDA)
	}
	cur, err := s.GetCover(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if len(cur) > 0 {
		lines, err := s.coverLines(ctx, a, maDA, ow)
		if err != nil {
			return nil, err
		}
		oc, err := s.coverOwnerCov(ctx, a, maDA, ow)
		if err != nil {
			return nil, err
		}
		return catCoverRows(coverCost(cur, lines, cr, ow, oc), cr), nil
	}
	return s.BuildCoverFromTemplateFor(ctx, a, maDA)
}

// SaveCoverFor: SaveCover cho người gọi a - mục bị ẩn giữ theo bản đang lưu, xếp xen theo thứ tự cây; mục LÁ có dòng của hạng mục
// bị ẩn hoặc dòng bị ẩn giá theo người tạo giữ chi phí đang lưu; kết quả bỏ mục bị ẩn, chi phí đã trừ như GetCoverOrInitFor.
// rows sai kiểu / có phần tử null: để hàm lõi báo đúng lỗi cũ.
func (s *Service) SaveCoverFor(ctx context.Context, a *actor.Actor, maDA, rows any) ([]any, error) {
	if err := s.shareRO(ctx, a, maDA); err != nil { // dự án Dezon được chia sẻ: chỉ xem
		return nil, err
	}
	cr, ow, err := s.coverRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr == nil && !ow {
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
	lines, err := s.coverLines(ctx, a, maDA, ow)
	if err != nil {
		return nil, err
	}
	oc, err := s.coverOwnerCov(ctx, a, maDA, ow)
	if err != nil {
		return nil, err
	}
	hidden := catHiddenOf(cr)
	var shown []any // mục người này thấy (ownerCoverRows): mục bị để 0 kèm "_an" cũng giữ số đang lưu
	if ow {
		shown = ownerCoverRows(full, lines, hidden, oc)
	}
	var keep []any
	stored := map[string]any{} // mục LÁ có dòng bị ẩn (hạng mục / người tạo): chi phí giữ theo bản đang lưu (người này chỉ thấy số đã trừ)
	for i, r := range full {
		st := coverStt(r)
		if hidden(st) {
			keep = append(keep, r)
			continue
		}
		if !coverLeaf(full, st) {
			continue
		}
		_, has := catHiddenCost(lines, st, hidden)
		if !has && ow {
			_, has = ownerHiddenCost(lines, st, hidden)
		}
		if !has && ow { // mục nhận tổng Phần thô có phần bị ẩn, hoặc mục sửa tay bị để 0: người này không thấy số đang lưu
			has = (oc.ptFull != oc.ptVis && ptCoverLeaf(full, st, hidden)) || dongAn(shown[i], "chiPhi")
		}
		if has {
			stored[st] = prop(r, "chiPhi")
		}
	}
	sent := append([]any{}, catCoverRows(list, cr)...) // không sửa mảng client gửi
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
	return catCoverRows(coverCost(res, lines, cr, ow, oc), cr), nil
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
