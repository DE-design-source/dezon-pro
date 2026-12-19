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
// ở Bóc tách (N29); mục du_an_cap_nhat không đếm dòng bóc tách thuộc hạng mục bị ẩn; mã SP / thương hiệu bị bỏ Xem (mục nhỏ
// của tab, quyền theo người tạo) -> rỗng. -> {key, label, from, to, cols, count, items: [{title, extra, who, at, link[, changes]
// [, projectLink]}]}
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
	if key == KeySpGhiDanh || key == KeyDuAnCapNhat {
		rules, err := contracts.CatRulesOf(s.access, ctx, a, "qs")
		if err != nil {
			return nil, err
		}
		if rules != nil {
			hidden := func(cat string) bool { return rules.Hidden("boc", cat) }
			kept := items[:0:0]
			for _, it := range items {
				if key == KeySpGhiDanh && it.cat != "" && hidden(it.cat) {
					n--
					continue
				}
				// dự án cập nhật: nhãn "Bóc tách: thêm N dòng" không đếm dòng thuộc hạng mục bị ẩn; chỉ còn dòng đó -> bỏ dự án
				if key == KeyDuAnCapNhat && it.upd != nil && !it.upd.apply(&it, hidden) {
					n--
					continue
				}
				kept = append(kept, it)
			}
			items = kept
		}
	}
	items = itemCutItems(ctx, s.access, a, key, items)
	truoc := len(items)
	if items, err = ownerCutItems(ctx, s.access, a, key, items); err != nil {
		return nil, err
	}
	n -= truoc - len(items) // dòng của thương hiệu mức "Ẩn" bị bỏ hẳn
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
		row := omap.Of("title", it.Title, "extra", it.Extra, "who", it.Who, "at", at, "link", it.Link)
		if len(it.Changes) > 0 { // nội dung cập nhật (du_an_cap_nhat, sp_cap_nhat): khoá cuối, chỉ khi có
			ch := make([]any, len(it.Changes))
			for i, c := range it.Changes {
				ch[i] = c
			}
			row.Set("changes", ch)
		}
		if it.ProjLink != "" { // sp_ghi_danh: mở dự án (bản nháp có dòng) ở tab Dự án; khoá cuối, chỉ khi có
			row.Set("projectLink", it.ProjLink)
		}
		rows = append(rows, row)
	}
	return omap.Of("key", key, "label", ContentLabel[key], "from", omap.ISOTime(from), "to", omap.ISOTime(to),
		"cols", []any{h[0], h[1], h[2], h[3]}, "count", n, "items", rows), nil
}

// itemCutItems (quyền mục nhỏ của tab): mã SP / thương hiệu bị bỏ Xem ở tab Danh sách sản phẩm (mục ma_sp, thuong_hieu);
// mục sp_ghi_danh xét thêm mục maSP / thuongHieu của tab Bóc tách. Cắt như ownerCutItems (itemHideMa, itemHideBrand) cho mọi
// dòng của mục. Access không cài ItemChecker -> giữ nguyên.
func itemCutItems(ctx context.Context, acc contracts.AccessChecker, a *actor.Actor, key string, items []Item) []Item {
	if acc == nil || len(items) == 0 {
		return items
	}
	switch key {
	case KeySpMoi, KeySpCapNhat, KeyNccMoi, KeySpGhiDanh:
	default:
		return items
	}
	denied := func(spItem, bocItem string) bool {
		if contracts.ItemDenied(acc, ctx, a, "qs", "sanpham", spItem, "view") {
			return true
		}
		return key == KeySpGhiDanh && contracts.ItemDenied(acc, ctx, a, "qs", "boc", bocItem, "view")
	}
	hideMa := key != KeyNccMoi && denied("ma_sp", "maSP")
	hideBrand := denied("thuong_hieu", "thuongHieu")
	for i := range items {
		if hideMa {
			itemHideMa(&items[i])
		}
		if hideBrand {
			itemHideBrand(key, &items[i])
		}
	}
	return items
}

// itemHideMa: mã SP bị ẩn - tên đang là mã (sản phẩm không tên) -> rỗng; link bỏ tham số mã sp, giữ spid (vẫn mở được đúng
// sản phẩm, mã ẩn ở hộp chi tiết).
func itemHideMa(it *Item) {
	if it.ma != "" && it.Title == it.ma {
		it.Title = ""
	}
	it.Link = contentLinkDrop(it.Link, "sp")
}

// itemHideBrand: thương hiệu bị ẩn - sản phẩm mới / cập nhật: cột Nhà cung ứng rỗng; ghi danh: thông tin phụ (có thương hiệu)
// rỗng; nhà cung ứng mới: tên (= thương hiệu) và link rỗng, giữ dòng.
func itemHideBrand(key string, it *Item) {
	switch key {
	case KeySpMoi, KeySpCapNhat:
		it.Extra, it.Sub = "", ""
	case KeySpGhiDanh:
		it.Sub = ""
	case KeyNccMoi:
		it.Title, it.Link, it.Sub = "", "", ""
	}
}

// ownerCutItems (quyền theo người tạo, tab qs/sanpham): sản phẩm thuộc thương hiệu mức "Ẩn" -> bỏ cả dòng (ownerRowHidden);
// mã SP / thương hiệu của sản phẩm do chủ bị bỏ Xem -> chuỗi rỗng, giữ dòng (link bỏ tham số mã sp, giữ spid; link nhà cung
// ứng mang thương hiệu thì bỏ hẳn). Người xem không có luật -> giữ nguyên. Lỗi đọc luật -> trả lỗi.
func ownerCutItems(ctx context.Context, acc contracts.AccessChecker, a *actor.Actor, key string, items []Item) ([]Item, error) {
	if acc == nil {
		return items, nil
	}
	rules, err := contracts.OwnerRulesOf(acc, ctx, a, "qs")
	if err != nil || rules == nil {
		return items, err
	}
	if h, ok := rules.(rowHider); ok {
		kept := items[:0:0]
		for _, it := range items {
			if !ownerRowHidden(h, key, it.owners) {
				kept = append(kept, it)
			}
		}
		items = kept
	}
	for i := range items {
		it := &items[i]
		if ownerHid(rules, key, it.owners, "ma_sp") {
			itemHideMa(it)
		}
		if ownerHid(rules, key, it.owners, "thuong_hieu") {
			itemHideBrand(key, it)
		}
	}
	return items, nil
}

// rowHider: tuỳ chọn của contracts.OwnerRules (access): thương hiệu mức "Ẩn" -> người xem không thấy cả dòng sản phẩm không do
// mình tạo (như materials.anDong).
type rowHider interface{ HidesRow(owner string) bool }

// ownerRowHidden: bỏ cả dòng của mục sản phẩm khi sản phẩm nguồn thuộc thương hiệu bị Ẩn. Nhà cung ứng mới: bỏ khi MỌI sản phẩm
// đều bị Ẩn (như ownerHid); mục sản phẩm khác: 1 nguồn bị Ẩn là bỏ. Mục không có nguồn sản phẩm (dự án...) -> giữ.
func ownerRowHidden(h rowHider, key string, owners []string) bool {
	switch key {
	case KeySpMoi, KeySpCapNhat, KeySpGhiDanh, KeyNccMoi:
	default:
		return false
	}
	if len(owners) == 0 {
		return false
	}
	all := key == KeyNccMoi
	for _, o := range owners {
		if d := h.HidesRow(o); d != all {
			return d
		}
	}
	return all
}

// ownerHid: mục item của sản phẩm nguồn bị bỏ Xem. Nhà cung ứng mới (gộp nhiều sản phẩm cùng thương hiệu): ẩn khi MỌI sản phẩm
// đều do chủ bị bỏ (1 sản phẩm thấy được là thấy thương hiệu); mục khác: 1 nguồn bị bỏ là ẩn. Không rõ chủ -> không ẩn.
func ownerHid(rules contracts.OwnerRules, key string, owners []string, item string) bool {
	if len(owners) == 0 {
		return false
	}
	all := key == KeyNccMoi
	for _, o := range owners {
		if d := rules.Denied("sanpham", o, item, "view"); d != all {
			return d
		}
	}
	return all
}
