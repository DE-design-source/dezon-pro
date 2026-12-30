package quoterequests

import (
	"crypto/rand"
	"fmt"
	"math"
	"slices"
	"time"
	"unicode/utf8"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	module    = "qs"
	tab       = "guibaogia"
	priceItem = "giaNcc" // mục nhỏ "Giá nhà cung cấp báo" của tab, nhóm số giaNCC
	areaVN    = "Gửi yêu cầu báo giá"

	stSent, stQuoted, stChosen, stRejected = "sent", "quoted", "chosen", "rejected"
	bySender, bySupplier                   = "sender", "supplier"

	maxLines     = 1000
	maxSuppliers = 50
	maxColumns   = 40
	maxMessage   = 2000
	maxReason    = 500
	maxDelivery  = 500
	maxNote      = 2000
	maxItemNote  = 500
	maxPrice     = 1e12
	maxSubtotal  = 1e15

	msgSenderOnly   = "Tài khoản nhà cung cấp không dùng được mục Yêu cầu báo giá, xem yêu cầu nhận được ở trang Báo giá"
	msgSupplierOnly = "Chỉ tài khoản của công ty nhà cung cấp dùng được trang Báo giá"
	msgNoCompany    = "Tài khoản chưa gắn với công ty nào"
)

var (
	errNotFound = apperr.NotFound("Không tìm thấy yêu cầu báo giá")
	errColumns  = apperr.BadRequest("Cột gửi cho nhà cung cấp không hợp lệ")
	errStale    = apperr.E(409, "Yêu cầu báo giá vừa được thay đổi, tải lại để xem bản mới")
)

// vnZone: ngày nghiệp vụ theo giờ Việt Nam.
var vnZone = time.FixedZone("ICT", 7*3600)

func vnDay(t time.Time) string { return t.In(vnZone).Format(time.DateOnly) }

// newBatchID: uuid v4 của một lần gửi.
func newBatchID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// ───────────── Đọc đầu vào ─────────────

// textIn: khoá chữ của body; không gửi / null -> "". Sai kiểu hoặc dài quá max ký tự -> 400.
func textIn(body *omap.Map, key, label string, max int) (string, error) {
	v := body.Val(key)
	if jsval.IsNullish(v) {
		return "", nil
	}
	t, ok := v.(string)
	if !ok {
		return "", apperr.BadRequest(label + " phải là chữ")
	}
	t = jsval.Trim(t)
	if utf8.RuneCountInString(t) > max {
		return "", apperr.BadRequest(fmt.Sprintf("%s tối đa %d ký tự", label, max))
	}
	return t, nil
}

// dateIn: khoá ngày YYYY-MM-DD; không gửi / null / rỗng -> nil.
func dateIn(body *omap.Map, key, label string) (any, error) {
	t, err := textIn(body, key, label, 10)
	if err != nil || t == "" {
		return nil, err
	}
	if d, err := time.Parse(time.DateOnly, t); err != nil || d.Year() < 2000 {
		return nil, apperr.BadRequest(label + " phải dạng YYYY-MM-DD")
	}
	return t, nil
}

// deadlineIn: hạn trả lời, không trước hôm nay.
func (s *Service) deadlineIn(body *omap.Map) (any, error) {
	d, err := dateIn(body, "deadline", "Hạn báo giá")
	if err == nil && d != nil && d.(string) < vnDay(s.now()) {
		return nil, apperr.BadRequest("Hạn báo giá không được trước hôm nay")
	}
	return d, err
}

// versionIn: phiên bản người dùng đang thấy, bắt buộc.
func versionIn(v any) (float64, error) {
	n, ok := v.(float64)
	if !ok || n < 1 || n != math.Trunc(n) {
		return 0, apperr.BadRequest("Thiếu phiên bản của yêu cầu báo giá (version)")
	}
	return n, nil
}

// listIn: danh sách mã (chữ hoặc số) không rỗng, bỏ trùng, giữ thứ tự.
func listIn(body *omap.Map, key, empty string, max int) ([]string, error) {
	out, seen := []string{}, map[string]bool{}
	for _, x := range jsval.AsArray(body.Val(key)) {
		if !jsval.IsString(x) && !jsval.IsNumber(x) {
			return nil, apperr.BadRequest("Danh sách " + key + " không hợp lệ")
		}
		if id := jsval.Trim(jsval.Str(x)); id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil, apperr.BadRequest(empty)
	}
	if len(out) > max {
		return nil, apperr.BadRequest(fmt.Sprintf("Mỗi lần gửi tối đa %d mục ở %s", max, key))
	}
	return out, nil
}

// ───────────── Cột gửi cho nhà cung cấp ─────────────

// sentCols: các cột của dòng bóc tách bên gửi chọn cho nhà cung cấp thấy, theo thứ tự hiện: khoá API, nhãn, cột trong bản chụp, mục nhỏ của tab
// Bóc tách (cũng là khoá của dòng; rỗng = Bóc tách không có mục cho cột này), bật sẵn. Tên sản phẩm và số lượng luôn gửi nên không có ở đây.
// Cột thông số của danh mục sản phẩm: specCols.
var sentCols = []struct {
	key, label, col, item string
	on                    bool
}{
	{"image", "Ảnh", "hinh_anh", "hinhAnh", true}, {"productCode", "Mã SP", "ma_sp", "maSP", true}, {"brand", "Thương hiệu", "thuong_hieu", "thuongHieu", true},
	{"productType", "Loại sản phẩm", "loai", "", false}, {"description", "Thông tin chính", "mo_ta", "moTa", true},
	{"dimensions", "Thông số thiết kế", "kich_thuoc", "kichThuoc", true}, {"floor", "Tầng", "tang", "", false}, {"room", "Phòng", "phong", "khuVuc", false},
	{"drawingCode", "Mã số bản vẽ", "ma_so_ban_ve", "maBanVe", false}, {"unit", "ĐVT", "dvt", "dvt", true},
}

// columnsIn: khoá columns của body -> các cột đã chọn, bỏ trùng: cột của dòng theo thứ tự sentCols, rồi cột thông số theo thứ tự gửi. Không gửi /
// null -> các cột bật sẵn; không phải mảng chữ, có khoá lạ hoặc quá maxColumns cột -> 400.
func columnsIn(body *omap.Map) ([]any, error) {
	v := body.Val("columns")
	byDefault := jsval.IsNullish(v)
	list, ok := v.([]any)
	if !ok && !byDefault {
		return nil, errColumns
	}
	out, spec, left := []any{}, []any{}, map[any]bool{}
	for _, x := range list {
		if !jsval.IsString(x) {
			return nil, errColumns
		}
		if _, ok := specByKey[x.(string)]; !ok {
			left[x] = true
		} else if !slices.Contains(spec, x) {
			spec = append(spec, x)
		}
	}
	for _, c := range sentCols {
		if left[c.key] || (byDefault && c.on) {
			out = append(out, c.key)
		}
		delete(left, c.key)
	}
	if len(left) > 0 {
		return nil, errColumns
	}
	if out = append(out, spec...); len(out) > maxColumns {
		return nil, apperr.BadRequest(fmt.Sprintf("Mỗi yêu cầu gửi tối đa %d cột", maxColumns))
	}
	return out, nil
}

// onlySent: bản sao dòng hàng cho nhà cung cấp: cột bên gửi không chọn thành chữ rỗng. Dòng họ tự thêm thì đủ nội dung.
func onlySent(it *omap.Map, columns []any) *omap.Map {
	if isAdded(it) {
		return it
	}
	out := it.Clone()
	for _, c := range sentCols {
		if !slices.Contains(columns, any(c.key)) {
			out.Set(c.col, "")
		}
	}
	return out
}

// ───────────── Số tiền ─────────────

// numOrNil: số của cột có thể trống.
func numOrNil(v any) any {
	if jsval.IsNullish(v) {
		return nil
	}
	return jsval.ToNumber(v)
}

// amountOf: thành tiền 1 dòng = round(số lượng đang dùng x đơn giá); không báo giá, chưa có giá, hoặc số lượng bị ẩn (viewItems) -> nil.
func amountOf(it *omap.Map) any {
	p := numOrNil(it.Val("don_gia"))
	qty := qtyOf(it)
	if p == nil || qty == nil || isExcluded(it) {
		return nil
	}
	return jsval.Round(jsval.Num0(qty) * p.(float64))
}

// totalOf: tổng sau VAT = round(tạm tính x (1 + VAT%)); chưa có tạm tính -> nil.
func totalOf(subtotal, vat any) any {
	if subtotal == nil {
		return nil
	}
	return jsval.Round(subtotal.(float64) * (1 + jsval.Num0(vat)/100))
}

// ───────────── Kết quả ─────────────

func strOrNil(v any) any { return jsval.Or(jsval.Str(v), nil) }

// isLate: trả lời sau hạn, hoặc quá hạn mà chưa trả lời (chỉ khi còn chờ).
func (s *Service) isLate(r *omap.Map) bool {
	han := jsval.Str(r.Val("han"))
	if han == "" {
		return false
	}
	if q := jsval.Str(r.Val("bao_gia_luc")); q != "" {
		t, err := time.Parse(time.RFC3339, q)
		return err == nil && vnDay(t) > han
	}
	return jsval.Str(r.Val("trang_thai")) == stSent && vnDay(s.now()) > han
}

// counts: số dòng cần báo giá (trừ dòng nhà cung cấp không báo giá) và số dòng đã có giá theo mã yêu cầu.
type counts struct{ items, priced float64 }

func countItems(items []*omap.Map) map[string]counts {
	out := map[string]counts{}
	for _, it := range items {
		if isExcluded(it) {
			continue
		}
		k := jsval.Str(it.Val("yeu_cau_id"))
		c := out[k]
		c.items++
		if !jsval.IsNullish(it.Val("don_gia")) {
			c.priced++
		}
		out[k] = c
	}
	return out
}

func rowIDs(rows []*omap.Map) []any {
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = r.Val("id")
	}
	return out
}

// draftHidden: nhà cung cấp chưa gửi báo giá lần nào -> giá và ghi chú đang nhập là nháp riêng của họ.
func draftHidden(r *omap.Map) bool { return jsval.Str(r.Val("bao_gia_luc")) == "" }

// cardOut: thẻ của bên gửi. noPrice = người xem không được xem giá nhà cung cấp báo, hoặc có dòng bị ẩn giá (viewItems).
func (s *Service) cardOut(r *omap.Map, c counts, noPrice bool) *omap.Map {
	var sub, vat any
	if !noPrice && !draftHidden(r) {
		sub, vat = numOrNil(r.Val("tam_tinh")), numOrNil(r.Val("vat_pct"))
	}
	return omap.Of("id", r.Val("id"), "batchId", r.Val("lo_gui"), "projectCode", jsval.Str(r.Val("ma_du_an")), "projectName", jsval.Str(r.Val("ten_du_an")),
		"supplierId", r.Val("ncc_id"), "supplierName", jsval.Str(r.Val("ten_ncc")), "message", jsval.Str(r.Val("loi_nhan")), "deadline", strOrNil(r.Val("han")),
		"status", r.Val("trang_thai"), "closedBy", strOrNil(r.Val("dong_boi")), "closeReason", jsval.Str(r.Val("ly_do")),
		"createdByName", jsval.Str(r.Val("ten_nguoi_tao")), "createdAt", r.Val("ngay_tao"), "viewedAt", strOrNil(r.Val("xem_luc")),
		"quotedAt", strOrNil(r.Val("bao_gia_luc")), "itemCount", c.items, "subtotal", sub, "vatPct", vat, "total", totalOf(sub, vat),
		"late", s.isLate(r), "version", r.Val("phien_ban"))
}

// detailOut: chi tiết của bên gửi; items đã qua hideDraft. lineId của dòng hàng là mã dòng bóc tách (null = dòng nhà cung cấp thêm), chỉ bên gửi có. noPrice = ẩn mọi giá; noTotal = chỉ ẩn tổng (có dòng bị ẩn hoặc bị ẩn giá).
// Dòng nhà cung cấp không báo giá: không trả giá họ từng nhập. sent = loại giá đã gửi kèm, nil = không gửi hoặc người xem không được xem loại giá đó.
func (s *Service) detailOut(r *omap.Map, items []*omap.Map, noPrice, noTotal bool, sent *priceKind) *omap.Map {
	draft := draftHidden(r)
	o := s.cardOut(r, countItems(items)[jsval.Str(r.Val("id"))], noPrice || noTotal)
	if draft {
		o.Set("deliveryNote", "").Set("validUntil", nil).Set("supplierNote", "").Set("quotedByName", "")
	} else {
		o.Set("deliveryNote", jsval.Str(r.Val("giao_hang"))).Set("validUntil", strOrNil(r.Val("hieu_luc"))).
			Set("supplierNote", jsval.Str(r.Val("ghi_chu_ncc"))).Set("quotedByName", jsval.Str(r.Val("ten_nguoi_bao")))
	}
	list, columns := make([]any, len(items)), jsval.AsArray(r.Val("cot_gui"))
	specs := sentSpecs(columns)
	for i, it := range items {
		var price, amount any
		note := ""
		if !draft {
			note = jsval.Str(it.Val("ghi_chu_ncc"))
			if !noPrice && !isExcluded(it) {
				price, amount = numOrNil(it.Val("don_gia")), amountOf(it)
			}
		}
		x := omap.Of("id", it.Val("id"), "categoryCode", jsval.Str(it.Val("hang_muc")))
		goodsOut(x, it, specs)
		var given any
		if sent != nil {
			given = numOrNil(it.Val("gia_gui"))
		}
		list[i] = x.Set("unitPrice", price).Set("amount", amount).Set("supplierNote", note).Set("sentPrice", given).
			Set("added", isAdded(it)).Set("excluded", isExcluded(it)).Set("sentQuantity", sentQty(it)).Set("lineId", jsval.Coalesce(it.Val("dong_id"), nil))
	}
	label := ""
	if sent != nil {
		label = sent.label
	}
	return o.Set("items", list).Set("columns", columns).Set("specColumns", specColumnsOut(specs)).Set("sentPriceLabel", label)
}

// goodsOut: phần mô tả hàng, giống nhau ở hai bên. specs = các cột thông số đã chọn.
func goodsOut(x, it *omap.Map, specs []specCol) {
	x.Set("productCode", jsval.Str(it.Val("ma_sp"))).Set("productName", jsval.Str(it.Val("ten_sp"))).Set("brand", jsval.Str(it.Val("thuong_hieu"))).
		Set("description", jsval.Str(it.Val("mo_ta"))).Set("dimensions", jsval.Str(it.Val("kich_thuoc"))).Set("image", jsval.Str(it.Val("hinh_anh"))).
		Set("unit", jsval.Str(it.Val("dvt"))).Set("quantity", jsval.Num0(qtyOf(it))).
		Set("productType", jsval.Str(it.Val("loai"))).Set("floor", jsval.Str(it.Val("tang"))).Set("room", jsval.Str(it.Val("phong"))).
		Set("drawingCode", jsval.Str(it.Val("ma_so_ban_ve"))).Set("specs", specsOut(it, specs))
}

// supplierCardOut: thẻ của bên nhận: không mã dự án, lô gửi, mã công ty hay nhà cung cấp khác.
// Chưa lưu lần nào có giá (chưa có tạm tính) thì giá đang có là giá bên gửi điền sẵn, không tính là đã báo giá.
func (s *Service) supplierCardOut(r *omap.Map, c counts, sender string) *omap.Map {
	sub, vat := numOrNil(r.Val("tam_tinh")), numOrNil(r.Val("vat_pct"))
	if sub == nil {
		c.priced = 0
	}
	return omap.Of("id", r.Val("id"), "projectName", jsval.Str(r.Val("ten_du_an")), "senderCompany", sender, "senderName", jsval.Str(r.Val("ten_nguoi_tao")),
		"message", jsval.Str(r.Val("loi_nhan")), "deadline", strOrNil(r.Val("han")), "status", r.Val("trang_thai"), "closedBy", strOrNil(r.Val("dong_boi")),
		"closeReason", jsval.Str(r.Val("ly_do")), "createdAt", r.Val("ngay_tao"), "viewedAt", strOrNil(r.Val("xem_luc")), "quotedAt", strOrNil(r.Val("bao_gia_luc")),
		"itemCount", c.items, "pricedCount", c.priced, "subtotal", sub, "vatPct", vat, "total", totalOf(sub, vat), "late", s.isLate(r), "version", r.Val("phien_ban"))
}

// supplierDetailOut: chi tiết của bên nhận; dòng của bên gửi chỉ có nội dung các cột đã chọn.
func (s *Service) supplierDetailOut(r *omap.Map, items []*omap.Map, sender string) *omap.Map {
	list, columns := make([]any, len(items)), jsval.AsArray(r.Val("cot_gui"))
	specs := sentSpecs(columns)
	for i, it := range items {
		x := omap.Of("id", it.Val("id"))
		goodsOut(x, onlySent(it, columns), specs)
		if slices.Contains(columns, any("productType")) {
			x.Set("productType", typeOrCategory(it))
		}
		list[i] = x.Set("unitPrice", numOrNil(it.Val("don_gia"))).Set("amount", amountOf(it)).Set("note", jsval.Str(it.Val("ghi_chu_ncc"))).
			Set("sentPrice", numOrNil(it.Val("gia_gui"))).Set("added", isAdded(it)).Set("excluded", isExcluded(it)).Set("sentQuantity", sentQty(it))
	}
	return s.supplierCardOut(r, countItems(items)[jsval.Str(r.Val("id"))], sender).Set("deliveryNote", jsval.Str(r.Val("giao_hang"))).
		Set("validUntil", strOrNil(r.Val("hieu_luc"))).Set("note", jsval.Str(r.Val("ghi_chu_ncc"))).Set("items", list).
		Set("columns", columns).Set("specColumns", specColumnsOut(specs))
}
