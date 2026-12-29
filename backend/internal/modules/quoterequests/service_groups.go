package quoterequests

import (
	"fmt"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// sendGroup: các dòng bóc tách gửi cho 1 nhà cung cấp. message = lời nhắn riêng, nil = dùng lời nhắn chung.
type sendGroup struct {
	supplierID string
	lineIDs    []string
	message    *string
}

// groupsIn: ai nhận dòng nào trong một lần gửi, và hợp các mã dòng. Hai dạng: groups [{supplierId, lineIds, message}] = mỗi nhà cung cấp một danh sách;
// lineIds + supplierIds = mọi nhà cung cấp chung danh sách.
func groupsIn(body *omap.Map) ([]sendGroup, []string, error) {
	raw := body.Val("groups")
	if jsval.IsNullish(raw) {
		lineIDs, err := listIn(body, "lineIds", "Chọn ít nhất 1 dòng để gửi báo giá", maxLines)
		if err != nil {
			return nil, nil, err
		}
		supIDs, err := listIn(body, "supplierIds", "Chọn ít nhất 1 nhà cung cấp", maxSuppliers)
		if err != nil {
			return nil, nil, err
		}
		out := make([]sendGroup, len(supIDs))
		for i, id := range supIDs {
			out[i] = sendGroup{supplierID: id, lineIDs: lineIDs}
		}
		return out, lineIDs, nil
	}
	if !jsval.IsNullish(body.Val("lineIds")) || !jsval.IsNullish(body.Val("supplierIds")) {
		return nil, nil, apperr.BadRequest("Chỉ gửi groups, hoặc lineIds cùng supplierIds, không gửi cả hai")
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, nil, apperr.BadRequest("Danh sách groups không hợp lệ")
	}
	if len(list) == 0 {
		return nil, nil, apperr.BadRequest("Chọn dòng cho ít nhất 1 nhà cung cấp")
	}
	if len(list) > maxSuppliers {
		return nil, nil, apperr.BadRequest(fmt.Sprintf("Mỗi lần gửi tối đa %d nhà cung cấp", maxSuppliers))
	}
	out, all := make([]sendGroup, len(list)), []string{}
	seenSup, seenLine := map[string]bool{}, map[string]bool{}
	for i, x := range list {
		g := jsval.AsMap(x)
		if g == nil {
			return nil, nil, apperr.BadRequest("Danh sách groups không hợp lệ")
		}
		sup := g.Val("supplierId")
		if !jsval.IsNullish(sup) && !jsval.IsString(sup) && !jsval.IsNumber(sup) {
			return nil, nil, apperr.BadRequest(fmt.Sprintf("Mã nhà cung cấp ở phần thứ %d không hợp lệ", i+1))
		}
		id := jsval.Trim(jsval.Str(sup))
		if id == "" {
			return nil, nil, apperr.BadRequest(fmt.Sprintf("Phần thứ %d chưa chọn nhà cung cấp", i+1))
		}
		if seenSup[id] {
			return nil, nil, apperr.BadRequest("Một nhà cung cấp bị lặp trong lần gửi, gộp các dòng của họ lại rồi gửi")
		}
		seenSup[id] = true
		if v := g.Val("lineIds"); !jsval.IsNullish(v) {
			if _, ok := v.([]any); !ok {
				return nil, nil, apperr.BadRequest("Danh sách lineIds không hợp lệ")
			}
		}
		ids, err := listIn(g, "lineIds", fmt.Sprintf("Nhà cung cấp thứ %d chưa có dòng nào để gửi báo giá", i+1), maxLines)
		if err != nil {
			return nil, nil, err
		}
		out[i] = sendGroup{supplierID: id, lineIDs: ids}
		if !jsval.IsNullish(g.Val("message")) { // "" cũng là lời riêng: không nhắn gì cho nhà cung cấp này
			msg, err := textIn(g, "message", fmt.Sprintf("Lời nhắn cho nhà cung cấp thứ %d", i+1), maxMessage)
			if err != nil {
				return nil, nil, err
			}
			out[i].message = &msg
		}
		for _, l := range ids {
			if !seenLine[l] {
				seenLine[l] = true
				all = append(all, l)
			}
		}
	}
	if len(all) > maxLines {
		return nil, nil, apperr.BadRequest(fmt.Sprintf("Mỗi lần gửi tối đa %d dòng khác nhau", maxLines))
	}
	return out, all, nil
}

// itemsOf: bản sao các dòng của ids trong bản chụp items, giữ thứ tự trong dự án, thu_tu đánh lại từ 1.
func itemsOf(items []*omap.Map, ids []string) []*omap.Map {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := []*omap.Map{}
	for _, it := range items {
		if want[jsval.Str(it.Val("dong_id"))] {
			out = append(out, it.Clone().Set("thu_tu", float64(len(out)+1)))
		}
	}
	return out
}
