package larkreport

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/omap"
)

func contentT(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func contentSampleReport() *Report {
	many := []Item{}
	for i := 0; i < maxItemsSection; i++ {
		many = append(many, Item{Title: "SP " + strconv.Itoa(i), Sub: "Hãng", At: contentT("2026-11-30T02:00:00Z")})
	}
	return &Report{
		CompanyName: "Công ty A", ChannelName: "",
		From: contentT("2026-11-27T01:00:00Z"), To: contentT("2026-11-30T02:00:00Z"),
		Sections: []Section{
			{Key: KeyDuAnMoi, Label: ContentLabel[KeyDuAnMoi], Count: 1,
				Items: []Item{{Title: "Nhà *phố* <at id=all></at>", Sub: "Khách [x](http://a) _b_\nxuống", At: contentT("2026-11-29T10:05:00Z")}}},
			{Key: KeySpMoi, Label: ContentLabel[KeySpMoi], Count: 25, Items: many},
			{Key: KeyNccMoi, Label: ContentLabel[KeyNccMoi], Count: 0, Items: []Item{}},
		},
	}
}

func TestCardRender(t *testing.T) {
	c := contentSampleReport().Card()
	b, err := omap.MarshalString(c)
	if err != nil {
		t.Fatal(err)
	}
	if c.Val("msg_type") != "interactive" {
		t.Fatalf("msg_type: %v", c.Val("msg_type"))
	}
	for _, want := range []string{
		`"template":"blue"`, `"content":"Báo cáo Dezon Pro - Công ty A"`,
		`27/11 08:00 – 30/11 09:00`,
		`**Dự án mới: 1**\n• Nhà &#42;phố&#42; &lt;at id=all&gt;&lt;/at&gt; · Khách &#91;x&#93;(http://a) &#95;b&#95; xuống · 29/11 17:05`,
		`**Sản phẩm mới: 25**`, `…và 15 mục khác`, `**Nhà cung ứng mới: 0**\nKhông có`,
		`"tag":"hr"`, `"url":"https://pro.dezon.vn/qs"`, `"content":"Gửi tự động từ Dezon Pro"`,
	} {
		if !strings.Contains(b, want) {
			t.Errorf("thẻ thiếu %q\n%s", want, b)
		}
	}
	if strings.Contains(b, "<at") {
		t.Errorf("dữ liệu người dùng chưa được thoát: %s", b)
	}
	if n := strings.Count(b, "• SP "); n != maxItemsSection {
		t.Errorf("số dòng SP = %d, muốn %d", n, maxItemsSection)
	}
}

func TestCardTitleChannel(t *testing.T) {
	r := &Report{ChannelName: " Kênh QS ", CompanyName: "", From: contentT("2026-11-27T01:00:00Z"), To: contentT("2026-11-27T02:00:00Z")}
	if got := r.cardTitle(); got != "Báo cáo Kênh QS" {
		t.Errorf("tiêu đề: %q", got)
	}
	b, _ := omap.MarshalString(r.Card())
	if !strings.Contains(b, "Không có nội dung được chọn") {
		t.Errorf("thẻ không mục: %s", b)
	}
}

func TestReportText(t *testing.T) {
	got := contentSampleReport().Text()
	lines := strings.Split(got, "\n")
	if lines[0] != "Báo cáo Dezon Pro - Công ty A" || lines[1] != "27/11 08:00 – 30/11 09:00" {
		t.Fatalf("đầu văn bản:\n%s", got)
	}
	for _, want := range []string{
		"\nDự án mới: 1\n• Nhà *phố* <at id=all></at> · Khách [x](http://a) _b_ xuống · 29/11 17:05\n",
		"\nSản phẩm mới: 25\n• SP 0 · Hãng · 30/11 09:00\n", "…và 15 mục khác\n",
		"\nNhà cung ứng mới: 0\nKhông có\n", "\n\nGửi tự động từ Dezon Pro",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("văn bản thiếu %q\n%s", want, got)
		}
	}
	if strings.Contains(got, "&#") {
		t.Errorf("văn bản thường không được thoát markdown:\n%s", got)
	}
}

func TestCardItemNoTime(t *testing.T) {
	if got := cardItemLine(Item{Title: "A", Sub: "  "}, cardEsc); got != "• A" {
		t.Errorf("dòng không thời điểm: %q", got)
	}
	// Count nhỏ hơn số dòng (repo trả lệch) -> lấy số dòng
	sec := Section{Label: "X", Count: 0, Items: []Item{{Title: "A"}}}
	if cardSectionCount(sec) != 1 || strings.Join(cardSectionLines(sec, cardEsc), "|") != "• A" {
		t.Errorf("mục lệch số: %v", cardSectionLines(sec, cardEsc))
	}
}
