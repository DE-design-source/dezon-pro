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
		many = append(many, Item{Title: "SP " + strconv.Itoa(i), Sub: "Hãng", Extra: "Hãng", Who: "Người Tạo", At: contentT("2026-11-30T02:00:00Z"),
			Link: contentLink("sp", "SP"+strconv.Itoa(i))})
	}
	return &Report{
		CompanyName: "Công ty A", ChannelName: "",
		From: contentT("2026-11-27T01:00:00Z"), To: contentT("2026-11-30T02:00:00Z"),
		Sections: []Section{
			{Key: KeyDuAnMoi, Label: ContentLabel[KeyDuAnMoi], Count: 1,
				Items: []Item{{Title: "Nhà *phố* <at id=all></at>", Sub: "Khách [x](http://a) _b_\nxuống", Extra: "Khách [x](http://a) _b_\nxuống",
					At: contentT("2026-11-29T10:05:00Z")}}},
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
		`"content":"**Dự án mới**\nSố lượng: **1**"`,
		// bảng: 4 cột theo mục (ô kiểu text: Lark hiện nguyên chữ, không hiểu markdown / @) + cột Link (lark_md)
		`"display_name":"Link","data_type":"lark_md"`,
		`"display_name":"Dự án"`, `"display_name":"Khách hàng"`, `"display_name":"Người tạo"`, `"display_name":"Ngày tạo"`,
		`{"ten":"Nhà *phố* <at id=all></at>","phu":"Khách [x](http://a) _b_ xuống","nguoi":"—","ngay":"29/11/2026 17:05","link":"—"}`,
		`"content":"**Sản phẩm mới**\nSố lượng: **25**"`, `"display_name":"Nhà cung ứng"`,
		`{"ten":"SP 0","phu":"Hãng","nguoi":"Người Tạo","ngay":"30/11/2026 09:00","link":"[Mở](https://pro.dezon.vn/qs?sp=SP0)"}`,
		`…và 15 mục khác`, `"content":"**Nhà cung ứng mới**\nSố lượng: **0**"`, `Không có`,
		`"tag":"table"`, `"tag":"hr"`, `"url":"https://pro.dezon.vn/qs"`, `"content":"Gửi tự động từ Dezon Pro"`,
	} {
		if !strings.Contains(b, want) {
			t.Errorf("thẻ thiếu %q\n%s", want, b)
		}
	}
	// chỉ ô bảng (text) được giữ nguyên ký tự; phần lark_md không được có dữ liệu người dùng chưa thoát
	if strings.Contains(b, `"lark_md","content":"<at`) || strings.Count(b, "<at id=all>") != 1 {
		t.Errorf("dữ liệu người dùng lọt vào markdown: %s", b)
	}
	if n := strings.Count(b, `{"ten":"SP `); n != maxItemsSection {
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

// > 5 bảng (7 mục có dữ liệu): tách 2 thẻ (Lark giới hạn số bảng / thẻ): 4 bảng dự án + 3 bảng sản phẩm, tiêu đề (1/2) (2/2).
func TestCardsSplitTables(t *testing.T) {
	r := &Report{CompanyName: "Dezon", ChannelName: "demo", From: contentT("2026-11-29T00:00:00Z"), To: contentT("2026-11-30T00:00:00Z")}
	for _, k := range ContentKeys {
		r.Sections = append(r.Sections, Section{Key: k, Label: ContentLabel[k], Count: 1, Items: []Item{{Title: "x " + k}}})
	}
	cs := r.Cards()
	if len(cs) != 2 {
		t.Fatalf("số thẻ = %d, muốn 2", len(cs))
	}
	for i, c := range cs {
		b, _ := omap.MarshalString(c)
		if n := strings.Count(b, `"tag":"table"`); n > maxTablesCard || n != 4-i {
			t.Errorf("thẻ %d có %d bảng", i+1, n)
		}
		if !strings.Contains(b, "Báo cáo demo - Dezon ("+strconv.Itoa(i+1)+"/2)") {
			t.Errorf("tiêu đề thẻ %d: %s", i+1, b)
		}
	}
	b1, _ := omap.MarshalString(cs[0])
	if !strings.Contains(b1, "x bao_gia_tuan") || !strings.Contains(b1, "x sp_ghi_danh") || strings.Contains(b1, "x sp_moi") {
		t.Errorf("thẻ 1 phải là dự án + báo giá + sản phẩm ghi danh: %s", b1)
	}
	r.Sections = r.Sections[:5]
	if n := len(r.Cards()); n != 1 {
		t.Errorf("5 bảng phải 1 thẻ, có %d", n)
	}
}

// Bảng chứa tới maxRowsSection dòng, page_size maxItemsSection (Lark tự hiện nút chuyển trang); Text() vẫn 10 dòng.
func TestCardTablePaging(t *testing.T) {
	items := []Item{}
	for i := 0; i < 23; i++ {
		items = append(items, Item{Title: "DA " + strconv.Itoa(i)})
	}
	r := &Report{CompanyName: "Dezon", Sections: []Section{{Key: KeyDuAnMoi, Label: ContentLabel[KeyDuAnMoi], Count: 23, Items: items}}}
	b, _ := omap.MarshalString(r.Card())
	if n := strings.Count(b, `{"ten":"DA `); n != 23 || !strings.Contains(b, `"page_size":10`) || strings.Contains(b, "mục khác") {
		t.Errorf("bảng phân trang: %d dòng\n%s", n, b)
	}
	if txt := r.Text(); strings.Count(txt, "• DA ") != maxItemsSection || !strings.Contains(txt, "…và 13 mục khác") {
		t.Errorf("xem trước:\n%s", txt)
	}
}

func TestContentLink(t *testing.T) {
	for _, c := range [][2]string{
		{contentLink("da", "DA-1", "tab", "boc"), "da=DA-1&tab=boc"},
		{contentLink("sp", " SP (A)&B "), "sp=SP+%28A%29%26B"},
		{contentLink("ncc", "Hãng Mới"), "ncc=H%C3%A3ng+M%E1%BB%9Bi"},
		{contentLink("da", " ", "tab", "boc"), ""},
		{contentLink("sp", "RS86", "spid", "1411"), "sp=RS86&spid=1411"},
		{contentLink("sp", " ", "spid", "1411"), "spid=1411"}, // mã trống: vẫn mở được theo id
		{contentProdLink(omap.Of("id", 5290.0, "ma_sp", "RS86")), "sp=RS86&spid=5290"},
		{contentLinkDrop("sp=RS86&spid=1411", "sp"), "spid=1411"},
		{contentLinkDrop("sp=RS86", "sp"), ""},
		{contentLinkDrop("da=A&tab=boc", "sp"), "da=A&tab=boc"},
	} {
		if c[0] != c[1] {
			t.Errorf("contentLink = %q, muốn %q", c[0], c[1])
		}
	}
	if got := cardLink("https://pro.dezon.vn/qs", "sp=RS86&spid=1411"); got != "[Mở](https://pro.dezon.vn/qs?sp=RS86&spid=1411)" {
		t.Errorf("cardLink sản phẩm: %q", got)
	}
	if cardLink("q", "") != "—" || cardLink("https://pro.dezon.vn/qs", "da=X&tab=duan") != "[Mở](https://pro.dezon.vn/qs?da=X&tab=duan)" {
		t.Errorf("cardLink: %q", cardLink("https://pro.dezon.vn/qs", "da=X&tab=duan"))
	}
	// APP_URL (vd chạy local) -> link và nút "Mở Dezon Pro" trỏ về đó
	r := contentSampleReport()
	r.appURL = "http://localhost:5173"
	b, _ := omap.MarshalString(r.Card())
	if !strings.Contains(b, `[Mở](http://localhost:5173/qs?sp=SP0)`) || !strings.Contains(b, `"url":"http://localhost:5173/qs"`) ||
		strings.Contains(b, "pro.dezon.vn") {
		t.Errorf("thẻ theo APP_URL: %s", b)
	}
}

// Thẻ quá cỡ (7 mục x 50 dòng, tên dài, có link): Cards() bớt dòng / bảng cho mỗi thẻ <= cardMaxBytes, Count giữ nguyên,
// phần còn lại hiện nút "Xem tất cả" (mục có khoảng) hoặc "…và N mục khác".
func TestCardsFitBudget(t *testing.T) {
	r := &Report{CompanyName: "Dezon", ChannelName: "demo", From: contentT("2026-11-29T00:00:00Z"), To: contentT("2026-11-30T00:00:00Z")}
	long := strings.Repeat("Tên rất dài có dấu tiếng Việt ", 6)
	for i, k := range ContentKeys {
		items := []Item{}
		for j := 0; j < maxRowsSection; j++ {
			code := k + "-" + strconv.Itoa(j)
			items = append(items, Item{Title: long + code, Extra: long, Who: "Nguyễn Văn Người Tạo", At: contentT("2026-11-29T10:00:00Z"),
				Link: contentLink("da", "DA-"+code+"-"+strings.Repeat("x", 40), "tab", "boc")})
		}
		sec := Section{Key: k, Label: ContentLabel[k], Count: 120, Items: items}
		if i%2 == 0 {
			sec.From, sec.To = r.From, r.To
		}
		r.Sections = append(r.Sections, sec)
	}
	if b, _ := omap.MarshalString(r.Card()); len(b) <= cardMaxBytes {
		t.Fatalf("dữ liệu thử phải vượt cỡ: %d", len(b))
	}
	cs := r.Cards()
	if len(cs) != 2 {
		t.Fatalf("số thẻ = %d, muốn 2", len(cs))
	}
	for i, c := range cs {
		b, err := omap.MarshalString(c)
		if err != nil {
			t.Fatal(err)
		}
		if len(b) > cardMaxBytes {
			t.Errorf("thẻ %d: %d byte > %d", i+1, len(b), cardMaxBytes)
		}
		tables, rows := strings.Count(b, `"tag":"table"`), strings.Count(b, `{"ten":`)
		if tables == 0 || rows%tables != 0 || rows/tables >= maxRowsSection || rows/tables < 5 {
			t.Errorf("thẻ %d: %d dòng / %d bảng", i+1, rows, tables)
		}
		if strings.Count(b, "Số lượng: **120**") != tables {
			t.Errorf("thẻ %d: Count phải giữ 120", i+1)
		}
		if !strings.Contains(b, `"content":"Xem tất cả 120 mục"`) || !strings.Contains(b, "…và "+strconv.Itoa(120-rows/tables)+" mục khác") {
			t.Errorf("thẻ %d thiếu nút xem tất cả / dòng còn lại: %s", i+1, b)
		}
	}
}

// Thẻ nhỏ: Cards() giữ nguyên như Card().
func TestCardsSmallUnchanged(t *testing.T) {
	r := contentSampleReport()
	cs := r.Cards()
	a, _ := omap.MarshalString(cs[0])
	b, _ := omap.MarshalString(r.Card())
	if len(cs) != 1 || a != b {
		t.Errorf("thẻ nhỏ bị đổi:\n%s\n%s", a, b)
	}
}

// Mục cập nhật (dự án, sản phẩm): thêm cột "Nội dung cập nhật" trước cột Link (nhãn nối ", "); mục khác giữ 5 cột.
func TestCardChangesColumn(t *testing.T) {
	r := &Report{From: contentT("2026-11-27T01:00:00Z"), To: contentT("2026-11-30T02:00:00Z"), Sections: []Section{
		{Key: KeyDuAnCapNhat, Label: ContentLabel[KeyDuAnCapNhat], Count: 2, Items: []Item{
			{Title: "Nhà A", Changes: []string{"Thông tin dự án", "Phần thô"}, Link: "cf=1&ct=2&da=DA-1&tab=duan"},
			{Title: "Nhà B"},
		}},
		{Key: KeySpCapNhat, Label: ContentLabel[KeySpCapNhat], Count: 1, Items: []Item{{Title: "Đèn", Changes: []string{"Giá bán lẻ"}}}},
		{Key: KeySpMoi, Label: ContentLabel[KeySpMoi], Count: 1, Items: []Item{{Title: "Đèn mới", Changes: []string{"lạ"}}}},
	}}
	b, _ := omap.MarshalString(r.Card())
	for _, want := range []string{
		`{"name":"noidung","display_name":"Nội dung cập nhật","data_type":"text","width":"auto"},{"name":"link"`,
		`"ngay":"—","noidung":"Thông tin dự án, Phần thô","link":"[Mở](https://pro.dezon.vn/qs?cf=1&ct=2&da=DA-1&tab=duan)"}`,
		`{"ten":"Nhà B","phu":"—","nguoi":"—","ngay":"—","noidung":"—","link":"—"}`,
		`"noidung":"Giá bán lẻ"`, `{"ten":"Đèn mới","phu":"—","nguoi":"—","ngay":"—","link":"—"}`,
	} {
		if !strings.Contains(b, want) {
			t.Errorf("thẻ thiếu %q\n%s", want, b)
		}
	}
	if n := strings.Count(b, `"display_name":"Nội dung cập nhật"`); n != 2 {
		t.Errorf("số cột nội dung = %d, muốn 2", n)
	}
	if got := r.Text(); !strings.Contains(got, "• Nhà A · Thông tin dự án, Phần thô\n") {
		t.Errorf("xem trước thiếu nội dung cập nhật:\n%s", got)
	}
}

// Mục ghi danh: cột Dự án là lark_md, có ProjLink thì là link [tên](APP_URL/qs?da=..&tab=duan) (tên đã thoát markdown).
func TestCardProjectLink(t *testing.T) {
	r := &Report{From: contentT("2026-11-27T01:00:00Z"), To: contentT("2026-11-30T02:00:00Z"), appURL: "http://localhost:5173", Sections: []Section{
		{Key: KeySpGhiDanh, Label: ContentLabel[KeySpGhiDanh], Count: 2, Items: []Item{
			{Title: "Đèn", Extra: "Nhà [A]", ProjLink: "da=DA-1&tab=duan", Link: "sp=X&spid=1"},
			{Title: "Đèn 2"},
		}},
		{Key: KeySpMoi, Label: ContentLabel[KeySpMoi], Count: 1, Items: []Item{{Title: "Đèn mới", Extra: "Hãng", ProjLink: "da=x"}}},
	}}
	b, _ := omap.MarshalString(r.Card())
	for _, want := range []string{
		`{"name":"phu","display_name":"Dự án","data_type":"lark_md","width":"auto"}`,
		`"phu":"[Nhà &#91;A&#93;](http://localhost:5173/qs?da=DA-1&tab=duan)"`,
		`{"ten":"Đèn 2","phu":"—","nguoi":"—","ngay":"—","link":"—"}`,
		`{"name":"phu","display_name":"Nhà cung ứng","data_type":"text","width":"auto"}`,
		`{"ten":"Đèn mới","phu":"Hãng"`,
	} {
		if !strings.Contains(b, want) {
			t.Errorf("thẻ thiếu %q\n%s", want, b)
		}
	}
}
