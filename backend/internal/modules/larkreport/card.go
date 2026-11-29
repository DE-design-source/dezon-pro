package larkreport

import (
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/omap"
)

// contentVN: giờ Việt Nam (UTC+7) để hiện thời điểm trên thẻ.
var contentVN = time.FixedZone("ICT", 7*3600)

const (
	cardAppURL = "https://pro.dezon.vn/qs"
	cardFooter = "Gửi tự động từ Dezon Pro"
)

// cardMdEsc: ký tự markdown của Lark trong dữ liệu người dùng -> thực thể HTML (Lark hiện đúng ký tự, không hiểu là cú pháp).
var cardMdEsc = strings.NewReplacer(
	"&", "&amp;", "<", "&lt;", ">", "&gt;", "*", "&#42;", "_", "&#95;", "~", "&#126;", "`", "&#96;",
	"[", "&#91;", "]", "&#93;", "\\", "&#92;",
)

// cardOneLine: dữ liệu người dùng gói trên 1 dòng.
func cardOneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func cardEsc(s string) string { return cardMdEsc.Replace(cardOneLine(s)) }

func cardTime(t time.Time) string { return t.In(contentVN).Format("02/01 15:04") }

func (r *Report) cardTitle() string {
	ch := strings.TrimSpace(r.ChannelName)
	if ch == "" {
		ch = "Dezon Pro"
	}
	t := "Báo cáo " + ch
	if c := strings.TrimSpace(r.CompanyName); c != "" {
		t += " - " + c
	}
	return t + r.part
}

func (r *Report) cardWindow() string { return cardTime(r.From) + " – " + cardTime(r.To) }

// cardItemLine: "Title · Sub · dd/mm HH:MM" (bỏ phần rỗng); esc = hàm thoát ký tự cho từng phần dữ liệu.
func cardItemLine(it Item, esc func(string) string) string {
	parts := []string{}
	for _, p := range []string{it.Title, it.Sub} {
		if p = cardOneLine(p); p != "" {
			parts = append(parts, esc(p))
		}
	}
	if !it.At.IsZero() {
		parts = append(parts, cardTime(it.At))
	}
	return "• " + strings.Join(parts, " · ")
}

// cardSectionLines: các dòng của 1 mục (không kể tiêu đề).
func cardSectionLines(sec Section, esc func(string) string) []string {
	if sec.Count == 0 && len(sec.Items) == 0 {
		return []string{"Không có"}
	}
	items := sec.Items
	if len(items) > maxItemsSection {
		items = items[:maxItemsSection]
	}
	out := make([]string, 0, len(items)+1)
	for _, it := range items {
		out = append(out, cardItemLine(it, esc))
	}
	if k := sec.Count - len(items); k > 0 {
		out = append(out, "…và "+strconv.Itoa(k)+" mục khác")
	}
	return out
}

func cardSectionCount(sec Section) int {
	if sec.Count < len(sec.Items) {
		return len(sec.Items)
	}
	return sec.Count
}

// cardCols: tiêu đề 4 cột bảng của từng mục: tên | thông tin phụ (Item.Extra) | người (Item.Who) | thời điểm.
func cardCols(key string) [4]string {
	switch key {
	case KeyDuAnMoi:
		return [4]string{"Dự án", "Khách hàng", "Người tạo", "Ngày tạo"}
	case KeyDuAnCapNhat:
		return [4]string{"Dự án", "Khách hàng", "Người sửa", "Ngày sửa"}
	case KeySpMoi:
		return [4]string{"Sản phẩm", "Nhà cung ứng", "Người tạo", "Ngày tạo"}
	case KeySpCapNhat:
		return [4]string{"Sản phẩm", "Nhà cung ứng", "Người sửa", "Ngày sửa"}
	case KeyNccMoi:
		return [4]string{"Nhà cung ứng", "Số sản phẩm", "Người thêm", "Ngày thêm"}
	case KeyBaoGiaTuan:
		return [4]string{"Báo giá", "Dự án · phiên bản", "Người tạo", "Ngày tạo"}
	}
	return [4]string{"Tên", "Thông tin", "Người", "Thời điểm"}
}

// cardCell: ô bảng (chữ thường, 1 dòng); rỗng -> "—".
func cardCell(s string) string {
	if s = cardOneLine(s); s == "" {
		return "—"
	}
	return s
}

// cardTable: thành phần bảng (table) của thẻ Lark cho các dòng của 1 mục.
func cardTable(sec Section, items []Item) *omap.Map {
	h := cardCols(sec.Key)
	names := [4]string{"ten", "phu", "nguoi", "ngay"}
	cols := make([]any, 0, 4)
	for i, n := range names {
		cols = append(cols, omap.Of("name", n, "display_name", h[i], "data_type", "text", "width", "auto"))
	}
	rows := make([]any, 0, len(items))
	for _, it := range items {
		at := "—"
		if !it.At.IsZero() {
			at = it.At.In(contentVN).Format("02/01/2006 15:04")
		}
		rows = append(rows, omap.Of("ten", cardCell(it.Title), "phu", cardCell(it.Extra), "nguoi", cardCell(it.Who), "ngay", at))
	}
	return omap.Of("tag", "table", "page_size", max(1, min(len(items), maxItemsSection)), "row_height", "low",
		"header_style", omap.Of("text_align", "left", "text_size", "normal", "background_style", "grey",
			"text_color", "default", "bold", true, "lines", 1),
		"columns", cols, "rows", rows)
}

// maxTablesCard: số bảng tối đa Lark nhận trong 1 thẻ (vượt -> ErrCode 11310 "card table number over limit").
const maxTablesCard = 5

// cardGroupProject: mục thuộc thẻ "dự án" khi phải tách (còn lại thuộc thẻ "sản phẩm").
var cardGroupProject = map[string]bool{KeyDuAnMoi: true, KeyDuAnCapNhat: true, KeyBaoGiaTuan: true}

// Cards: các thẻ cần gửi. Không quá maxTablesCard bảng -> 1 thẻ; nhiều hơn -> 2 thẻ (1/2: dự án + báo giá,
// 2/2: sản phẩm + nhà cung ứng; mỗi thẻ tối đa 3 bảng), cùng khoảng thời gian.
func (r *Report) Cards() []*omap.Map {
	tables := 0
	for _, sec := range r.Sections {
		if len(sec.Items) > 0 {
			tables++
		}
	}
	if tables <= maxTablesCard {
		return []*omap.Map{r.Card()}
	}
	a, b := *r, *r
	a.Sections, b.Sections = nil, nil
	for _, sec := range r.Sections {
		if cardGroupProject[sec.Key] {
			a.Sections = append(a.Sections, sec)
		} else {
			b.Sections = append(b.Sections, sec)
		}
	}
	a.part, b.part = " (1/2)", " (2/2)"
	return []*omap.Map{a.Card(), b.Card()}
}

// Card: thẻ interactive gửi vào Webhook bot Lark ({msg_type, card}); mỗi mục = tiêu đề + số lượng + bảng 4 cột.
func (r *Report) Card() *omap.Map {
	md := func(s string) *omap.Map {
		return omap.Of("tag", "div", "text", omap.Of("tag", "lark_md", "content", s))
	}
	el := []any{md("<font color='grey'>" + r.cardWindow() + "</font>"), omap.Of("tag", "hr")}
	if len(r.Sections) == 0 {
		el = append(el, md("Không có nội dung được chọn"))
	}
	for i, sec := range r.Sections {
		if i > 0 {
			el = append(el, omap.Of("tag", "hr"))
		}
		el = append(el, md("**"+cardEsc(sec.Label)+"**\nSố lượng: **"+strconv.Itoa(cardSectionCount(sec))+"**"))
		items := sec.Items // tối đa maxRowsSection dòng, Lark hiện maxItemsSection dòng / trang kèm nút chuyển trang
		if len(items) > maxRowsSection {
			items = items[:maxRowsSection]
		}
		if len(items) == 0 {
			el = append(el, md("<font color='grey'>Không có</font>"))
			continue
		}
		el = append(el, cardTable(sec, items))
		if k := sec.Count - len(items); k > 0 {
			el = append(el, md("<font color='grey'>…và "+strconv.Itoa(k)+" mục khác</font>"))
		}
	}
	el = append(el, omap.Of("tag", "hr"),
		omap.Of("tag", "action", "actions", []any{omap.Of(
			"tag", "button", "text", omap.Of("tag", "plain_text", "content", "Mở Dezon Pro"), "type", "primary", "url", cardAppURL)}),
		omap.Of("tag", "note", "elements", []any{omap.Of("tag", "plain_text", "content", cardFooter)}),
	)
	return omap.Of(
		"msg_type", "interactive",
		"card", omap.Of(
			"config", omap.Of("wide_screen_mode", true),
			"header", omap.Of("template", "blue", "title", omap.Of("tag", "plain_text", "content", cardOneLine(r.cardTitle()))),
			"elements", el,
		),
	)
}

// Text: cùng nội dung dạng chữ thường (xem trước trên giao diện).
func (r *Report) Text() string {
	plain := func(s string) string { return s }
	lines := []string{cardOneLine(r.cardTitle()), r.cardWindow()}
	if len(r.Sections) == 0 {
		lines = append(lines, "", "Không có nội dung được chọn")
	}
	for _, sec := range r.Sections {
		lines = append(lines, "", cardOneLine(sec.Label)+": "+strconv.Itoa(cardSectionCount(sec)))
		lines = append(lines, cardSectionLines(sec, plain)...)
	}
	lines = append(lines, "", cardFooter)
	return strings.Join(lines, "\n")
}
