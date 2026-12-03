package larkreport

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// itemsTab: tab QS phải xem được để đọc danh sách đầy đủ của 1 mục (nút "Xem tất cả" trên thẻ Lark).
var itemsTab = map[string]string{
	KeyDuAnMoi: "duan", KeyDuAnCapNhat: "duan", KeySpMoi: "sanpham", KeySpCapNhat: "sanpham", KeyNccMoi: "sanpham",
	KeyBaoGiaTuan: "export", KeySpGhiDanh: "boc",
}

var itemsTabVN = map[string]string{"duan": "Dự án", "sanpham": "Danh sách sản phẩm", "export": "Xuất báo giá", "boc": "Bóc tách"}

// itemsMaxRange: khoảng dài nhất được đọc (Gửi ngay tự chọn tối đa 31 ngày) + 1 phút bù làm tròn giây.
const itemsMaxRange = 31*24*time.Hour + time.Minute

const (
	msgItemsKey   = "Nội dung không hợp lệ"
	msgItemsRange = "Khoảng thời gian không hợp lệ"
	msgItemsCo    = "Chọn công ty để xem danh sách"
)

// itemsUnix: giây Unix dạng chữ -> thời điểm; sai -> lỗi.
func itemsUnix(s string) (time.Time, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n <= 0 {
		return time.Time{}, false
	}
	return time.Unix(n, 0).UTC(), true
}

// allURL: link nút "Xem tất cả" của 1 mục (giao diện /qs?lark=<khoá>&from=<giây>&to=<giây>); mục chưa có khoảng -> "".
func (r *Report) allURL(sec Section) string {
	if sec.From.IsZero() || sec.To.IsZero() {
		return ""
	}
	v := url.Values{}
	v.Set("lark", sec.Key)
	v.Set("from", strconv.FormatInt(sec.From.Unix(), 10))
	to := sec.To.Unix()
	if sec.To.Nanosecond() > 0 { // làm tròn lên: dòng trong phần lẻ của giây cuối vẫn có trong danh sách
		to++
	}
	v.Set("to", strconv.FormatInt(to, 10))
	return r.appQS() + "?" + v.Encode()
}

// Items: GET /lark-reports/items - toàn bộ dòng (tối đa maxRowsAll) của 1 mục thẻ Lark trong [from, to) của công ty đang xem.
// Ai đăng nhập cũng gọi được nhưng phải xem được tab QS tương ứng (itemsTab); mục sp_ghi_danh bỏ dòng thuộc hạng mục bị ẩn
// ở Bóc tách (N29). -> {key, label, from, to, cols, count, items: [{title, extra, who, at, link}]}
func (s *Service) Items(ctx context.Context, a *actor.Actor, key, fromS, toS string) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	tab, ok := itemsTab[key]
	if !ok {
		return nil, apperr.BadRequest(msgItemsKey)
	}
	from, ok1 := itemsUnix(fromS)
	to, ok2 := itemsUnix(toS)
	if !ok1 || !ok2 || !from.Before(to) || to.Sub(from) > itemsMaxRange {
		return nil, apperr.BadRequest(msgItemsRange)
	}
	co := jsval.Trim(jsval.S(tenant.TenantID(ctx)))
	if co == "" {
		return nil, apperr.BadRequest(msgItemsCo)
	}
	if s.access != nil {
		ok, err := s.access.Can(ctx, a, "qs", tab, "view")
		if err != nil {
			return nil, err
		}
		if !ok {
			if ok, err = s.access.LegacyAny(ctx, a, "qs"); err != nil {
				return nil, err
			}
		}
		if !ok {
			return nil, apperr.Forbidden("Tài khoản không có quyền xem " + itemsTabVN[tab])
		}
	}
	items, n, err := contentFetch(s.content, key)(ctx, co, from, to)
	if err != nil {
		return nil, err
	}
	if key == KeySpGhiDanh {
		rules, err := contracts.CatRulesOf(s.access, ctx, a, "qs")
		if err != nil {
			return nil, err
		}
		if rules != nil {
			kept := items[:0:0]
			for _, it := range items {
				if it.cat != "" && rules.Hidden("boc", it.cat) {
					n--
					continue
				}
				kept = append(kept, it)
			}
			items = kept
		}
	}
	if len(items) > maxRowsAll {
		items = items[:maxRowsAll]
	}
	if n < len(items) {
		n = len(items)
	}
	h := cardCols(key)
	rows := make([]any, 0, len(items))
	for _, it := range items {
		var at any
		if !it.At.IsZero() {
			at = omap.ISOTime(it.At)
		}
		rows = append(rows, omap.Of("title", it.Title, "extra", it.Extra, "who", it.Who, "at", at, "link", it.Link))
	}
	return omap.Of("key", key, "label", ContentLabel[key], "from", omap.ISOTime(from), "to", omap.ISOTime(to),
		"cols", []any{h[0], h[1], h[2], h[3]}, "count", n, "items", rows), nil
}
