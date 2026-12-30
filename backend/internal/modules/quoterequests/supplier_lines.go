package quoterequests

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"unicode"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhà cung cấp tự bóc tách trong báo giá: thêm dòng, đổi số lượng, không báo giá một dòng. Mọi thay đổi chỉ nằm ở yeu_cau_bao_gia_dong, bên gửi
// xem sau khi báo giá được gửi (hideDraft); dòng bóc tách gốc không bị đụng.

const (
	maxAdded = 500
	maxQty   = 1e9

	msgNotInRequest = "Có dòng không thuộc yêu cầu báo giá này, tải lại rồi nhập lại"
)

// contentCols: nội dung của dòng nhà cung cấp thêm: khoá API, cột, nhãn, độ dài tối đa.
var contentCols = []struct {
	key, col, label string
	max             int
}{
	{"productCode", "ma_sp", "Mã sản phẩm", 200}, {"productName", "ten_sp", "Tên sản phẩm", 500}, {"brand", "thuong_hieu", "Thương hiệu", 200},
	{"description", "mo_ta", "Thông tin chính", 5000}, {"dimensions", "kich_thuoc", "Thông số thiết kế", 2000}, {"image", "hinh_anh", "Ảnh", 2000},
	{"unit", "dvt", "Đơn vị tính", 50}, {"productType", "loai", "Loại sản phẩm", 200}, {"floor", "tang", "Tầng", 200}, {"room", "phong", "Phòng", 200},
	{"drawingCode", "ma_so_ban_ve", "Mã số bản vẽ", 200},
}

func isAdded(it *omap.Map) bool    { return jsval.Truthy(it.Val("ncc_them")) }
func isExcluded(it *omap.Map) bool { return jsval.Truthy(it.Val("khong_bao_gia")) }

// qtyOf: số lượng đang dùng: số nhà cung cấp sửa, không có thì số của dòng; nil = bị ẩn với người xem.
func qtyOf(it *omap.Map) any {
	return numOrNil(jsval.Coalesce(it.Val("so_luong_ncc"), it.Val("so_luong")))
}

// sentQty: số lượng bên gửi yêu cầu; dòng nhà cung cấp thêm không có.
func sentQty(it *omap.Map) any {
	if isAdded(it) {
		return nil
	}
	return numOrNil(it.Val("so_luong"))
}

// hideDraft: dòng hàng bên gửi được biết: yêu cầu chưa được báo giá lần nào thì như lúc gửi đi (không dòng thêm, không số lượng sửa, không dòng bỏ).
// Mọi đường đọc của bên gửi phải qua đây trước khi đếm hay cộng. rows = các yêu cầu chứa items.
func hideDraft(rows, items []*omap.Map) []*omap.Map {
	draft := map[string]bool{}
	for _, r := range rows {
		draft[jsval.Str(r.Val("id"))] = draftHidden(r)
	}
	out := make([]*omap.Map, 0, len(items))
	for _, it := range items {
		if hide, known := draft[jsval.Str(it.Val("yeu_cau_id"))]; hide || !known {
			if isAdded(it) {
				continue
			}
			it = it.Clone().Set("so_luong_ncc", nil).Set("khong_bao_gia", false)
		}
		out = append(out, it)
	}
	return out
}

// ───────────── Đọc đầu vào ─────────────

// lineEdit: thay đổi của 1 dòng đang có. set = cột sửa được ở mọi dòng, content = nội dung (chỉ dòng nhà cung cấp thêm).
type lineEdit struct {
	set, content *omap.Map
	qty          any
	hasQty       bool
}

// lineEdits: thay đổi các dòng của một lần lưu.
type lineEdits struct {
	lines   map[string]*lineEdit
	added   []*omap.Map
	removed map[string]bool
}

// arrayIn: khoá mảng của body; không gửi / null -> rỗng.
func arrayIn(body *omap.Map, key, wrong string) ([]any, error) {
	v := body.Val(key)
	if jsval.IsNullish(v) {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest(wrong)
	}
	return list, nil
}

// priceIn: đơn giá số nguyên đồng từ 0, null = chưa có giá.
func priceIn(v any) (any, error) {
	if jsval.IsNullish(v) {
		return nil, nil
	}
	if n, ok := v.(float64); !ok || !(n >= 0 && n <= maxPrice) || n != math.Trunc(n) {
		return nil, apperr.BadRequest("Đơn giá phải là số nguyên từ 0 đến 1.000 tỷ")
	}
	return v, nil
}

func qtyIn(v any) (float64, error) {
	n, ok := v.(float64)
	if !ok || !(n > 0 && n <= maxQty) || jsval.RoundTo(n, 3) != n {
		return 0, apperr.BadRequest("Số lượng phải lớn hơn 0, tối đa 3 số lẻ và không quá 1 tỷ")
	}
	return n, nil
}

// imageOK: ảnh trong kho file của hệ thống (/files/..., /media?...) hoặc link http(s); chặn javascript:, data:, đường dẫn đi ra ngoài kho.
func imageOK(t string) bool {
	if t == "" {
		return true
	}
	if strings.ContainsFunc(t, unicode.IsControl) || strings.Contains(t, `\`) {
		return false
	}
	if strings.HasPrefix(t, "/files/") {
		return !slices.Contains(strings.Split(t, "/"), "..")
	}
	if strings.HasPrefix(t, "/media?") {
		return true
	}
	u, err := url.Parse(t)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// lineText: textIn, từ chối thêm ký tự NUL (PostgreSQL không lưu được).
func lineText(m *omap.Map, key, label string, max int) (string, error) {
	t, err := textIn(m, key, label, max)
	if err == nil && strings.ContainsRune(t, 0) {
		return "", apperr.BadRequest(label + " có ký tự không hợp lệ")
	}
	return t, err
}

// contentIn: các khoá nội dung có trong m -> cột.
func contentIn(m *omap.Map) (*omap.Map, error) {
	out := omap.New()
	for _, c := range contentCols {
		if !m.Has(c.key) {
			continue
		}
		t, err := lineText(m, c.key, c.label, c.max)
		if err != nil {
			return nil, err
		}
		if c.key == "productName" && t == "" {
			return nil, apperr.BadRequest("Nhập tên sản phẩm")
		}
		if c.key == "image" && !imageOK(t) {
			return nil, apperr.BadRequest("Ảnh phải là file trong kho của hệ thống hoặc link http, https")
		}
		out.Set(c.col, t)
	}
	return out, nil
}

// editsIn: items, addedItems, removedItems của body, đã kiểm mọi thứ không cần biết dòng đang lưu.
func editsIn(body *omap.Map) (*lineEdits, error) {
	out := &lineEdits{lines: map[string]*lineEdit{}, removed: map[string]bool{}}
	list, err := arrayIn(body, "items", "Danh sách dòng báo giá không hợp lệ")
	if err != nil {
		return nil, err
	}
	for _, x := range list {
		m := jsval.AsMap(x)
		id := ""
		if m != nil {
			id = jsval.Str(m.Val("id"))
		}
		if !reID.MatchString(id) || out.lines[id] != nil {
			return nil, apperr.BadRequest("Dòng báo giá không hợp lệ")
		}
		if out.lines[id], err = lineEditIn(m); err != nil {
			return nil, err
		}
	}
	if list, err = arrayIn(body, "removedItems", "Danh sách dòng cần xoá không hợp lệ"); err != nil {
		return nil, err
	}
	for _, x := range list {
		id := jsval.Str(x)
		if !reID.MatchString(id) || out.lines[id] != nil {
			return nil, apperr.BadRequest("Danh sách dòng cần xoá không hợp lệ")
		}
		out.removed[id] = true
	}
	if list, err = arrayIn(body, "addedItems", "Danh sách dòng thêm không hợp lệ"); err != nil {
		return nil, err
	}
	if len(list) > maxAdded {
		return nil, errTooManyAdded
	}
	for i, x := range list {
		row, err := addedIn(jsval.AsMap(x))
		if err != nil {
			return nil, apperr.BadRequest(fmt.Sprintf("Dòng thêm thứ %d: %s", i+1, err.Error()))
		}
		out.added = append(out.added, row)
	}
	return out, nil
}

var errTooManyAdded = apperr.BadRequest(fmt.Sprintf("Mỗi yêu cầu thêm tối đa %d dòng", maxAdded))

// lineEditIn: khoá không gửi = giữ nguyên.
func lineEditIn(m *omap.Map) (*lineEdit, error) {
	e := &lineEdit{set: omap.New(), qty: m.Val("quantity"), hasQty: m.Has("quantity")}
	if m.Has("unitPrice") {
		p, err := priceIn(m.Val("unitPrice"))
		if err != nil {
			return nil, err
		}
		e.set.Set("don_gia", p)
	}
	if m.Has("note") {
		n, err := lineText(m, "note", "Ghi chú dòng", maxItemNote)
		if err != nil {
			return nil, err
		}
		e.set.Set("ghi_chu_ncc", n)
	}
	if m.Has("excluded") {
		b, ok := m.Val("excluded").(bool)
		if !ok {
			return nil, apperr.BadRequest("excluded phải là true hoặc false")
		}
		e.set.Set("khong_bao_gia", b)
	}
	var err error
	e.content, err = contentIn(m)
	return e, err
}

// addedIn: 1 dòng mới -> các cột cần ghi (mọi dòng cùng bộ cột để chèn chung một lệnh).
func addedIn(m *omap.Map) (*omap.Map, error) {
	if m == nil {
		return nil, apperr.BadRequest("dữ liệu không hợp lệ")
	}
	content, err := contentIn(m)
	if err != nil {
		return nil, err
	}
	if !content.Has("ten_sp") {
		return nil, apperr.BadRequest("Nhập tên sản phẩm")
	}
	qty, err := qtyIn(m.Val("quantity"))
	if err != nil {
		return nil, err
	}
	price, err := priceIn(m.Val("unitPrice"))
	if err != nil {
		return nil, err
	}
	note, err := lineText(m, "note", "Ghi chú dòng", maxItemNote)
	if err != nil {
		return nil, err
	}
	row := omap.Of("ncc_them", true, "so_luong", qty, "don_gia", price, "ghi_chu_ncc", note)
	for _, c := range contentCols {
		row.Set(c.col, jsval.Str(content.Val(c.col)))
	}
	return row, nil
}

// ───────────── Ghi ─────────────

// changeOf: các cột của dòng it thật sự đổi theo e. Số lượng của dòng bên gửi ghi vào so_luong_ncc, số gốc giữ nguyên; null hoặc bằng số gốc = bỏ sửa.
func (e *lineEdit) changeOf(it *omap.Map) (*omap.Map, error) {
	want, added := e.set.Clone(), isAdded(it)
	if !added && len(e.content.Keys()) > 0 {
		return nil, apperr.BadRequest("Chỉ sửa được nội dung của dòng do bạn thêm, dòng bên gửi yêu cầu chỉ sửa số lượng, đơn giá và ghi chú")
	}
	for _, k := range e.content.Keys() {
		want.Set(k, e.content.Val(k))
	}
	if e.hasQty {
		if !added && (jsval.IsNullish(e.qty) || jsval.StrictEquals(e.qty, it.Val("so_luong"))) {
			want.Set("so_luong_ncc", nil)
		} else {
			q, err := qtyIn(e.qty)
			if err != nil {
				return nil, err
			}
			if added {
				want.Set("so_luong", q)
			} else {
				want.Set("so_luong_ncc", q)
			}
		}
	}
	change := omap.New()
	for _, k := range want.Keys() {
		if !jsval.StrictEquals(jsval.Coalesce(it.Val(k), nil), want.Val(k)) {
			change.Set(k, want.Val(k))
		}
	}
	return change, nil
}

// saveLines: ghi các thay đổi dòng và đặt tạm tính vào patch; kiểm hết rồi mới ghi. Mã dòng không thuộc yêu cầu, xoá dòng của bên gửi -> 400; gửi mà
// không dòng nào còn báo giá có đơn giá -> 400. Yêu cầu reqID đã được khoá.
func (s *Service) saveLines(ctx context.Context, ncc, id string, reqID any, ed *lineEdits, submit bool, patch *omap.Map) error {
	items, err := s.repo.SupplierItems(ctx, ncc, []any{reqID}, true)
	if err != nil {
		return err
	}
	type update struct {
		id     any
		change *omap.Map
	}
	updates, gone := []update{}, []any{}
	found, added, last := 0, len(ed.added), 0.0
	kept := []*omap.Map{}
	for _, it := range items {
		key := jsval.Str(it.Val("id"))
		if ed.removed[key] {
			if !isAdded(it) {
				return apperr.BadRequest("Không xoá được dòng bên gửi yêu cầu, chọn không báo giá dòng đó")
			}
			found++
			gone = append(gone, it.Val("id"))
			continue
		}
		if e := ed.lines[key]; e != nil {
			found++
			change, err := e.changeOf(it)
			if err != nil {
				return err
			}
			for _, k := range change.Keys() {
				it.Set(k, change.Val(k))
			}
			if len(change.Keys()) > 0 {
				updates = append(updates, update{it.Val("id"), change})
			}
		}
		if isAdded(it) {
			added++
		}
		last = max(last, jsval.Num0(it.Val("thu_tu")))
		kept = append(kept, it)
	}
	if found != len(ed.lines)+len(ed.removed) {
		return apperr.BadRequest(msgNotInRequest)
	}
	if added > maxAdded {
		return errTooManyAdded
	}
	for i, row := range ed.added {
		kept = append(kept, row.Set("thu_tu", last+float64(i+1)))
	}
	priced, sub := false, 0.0
	for _, it := range kept {
		if am := amountOf(it); am != nil {
			priced = true
			sub += am.(float64)
		}
	}
	if submit && !priced {
		return apperr.BadRequest("Nhập đơn giá ít nhất 1 dòng trước khi gửi báo giá")
	}
	if !(sub >= 0 && sub <= maxSubtotal) {
		return apperr.BadRequest("Tổng tiền báo giá vượt giới hạn, kiểm tra lại đơn giá")
	}
	if len(gone) > 0 {
		if err := s.repo.SupplierRemoveItems(ctx, ncc, id, gone); err != nil {
			return err
		}
	}
	for _, u := range updates {
		if err := s.repo.SupplierUpdateItem(ctx, ncc, id, u.id, u.change); err != nil {
			return err
		}
	}
	if len(ed.added) > 0 {
		if err := s.repo.SupplierInsertItems(ctx, ncc, id, ed.added); err != nil {
			return err
		}
	}
	patch.Set("tam_tinh", nil)
	if priced {
		patch.Set("tam_tinh", sub)
	}
	return nil
}
