package larkreport

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// contentFakeRepo: chỉ CompanyName được dùng; hàm khác của Repository gọi tới sẽ panic (interface nhúng nil).
type contentFakeRepo struct {
	Repository
	names map[string]string
}

func (f *contentFakeRepo) CompanyName(_ context.Context, id string) (string, error) {
	if n, ok := f.names[id]; ok {
		return n, nil
	}
	return "", errors.New("không có công ty")
}

type contentCall struct {
	key, company string
	from, to     time.Time
}

type contentFakeContent struct {
	calls []contentCall
	n     int // số dòng mỗi hàm trả
}

func (f *contentFakeContent) ret(key, co string, from, to time.Time) ([]Item, int, error) {
	f.calls = append(f.calls, contentCall{key, co, from, to})
	items := []Item{}
	for i := 0; i < f.n; i++ {
		items = append(items, Item{Title: key + strconv.Itoa(i)})
	}
	return items, f.n + 3, nil
}

func (f *contentFakeContent) NewProjects(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeyDuAnMoi, co, a, b)
}
func (f *contentFakeContent) UpdatedProjects(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeyDuAnCapNhat, co, a, b)
}
func (f *contentFakeContent) NewProducts(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeySpMoi, co, a, b)
}
func (f *contentFakeContent) UpdatedProducts(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeySpCapNhat, co, a, b)
}
func (f *contentFakeContent) NewSuppliers(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeyNccMoi, co, a, b)
}
func (f *contentFakeContent) WeekQuotations(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeyBaoGiaTuan, co, a, b)
}
func (f *contentFakeContent) ProjectProducts(_ context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.ret(KeySpGhiDanh, co, a, b)
}

func TestBuildReport(t *testing.T) {
	fc := &contentFakeContent{n: 2}
	s := &Service{repo: &contentFakeRepo{names: map[string]string{"c1": "Công ty 1"}}, content: fc}
	from, to := contentT("2026-11-29T02:00:00Z"), contentT("2026-11-30T02:00:00Z")
	ch := &Channel{CompanyID: "c1", Name: "Kênh", Contents: []string{KeyBaoGiaTuan, KeySpMoi, "la", KeyDuAnMoi}}
	rep, err := s.buildReport(context.Background(), ch, from, to, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.CompanyName != "Công ty 1" || rep.ChannelName != "Kênh" || !rep.From.Equal(from) || !rep.To.Equal(to) {
		t.Fatalf("report: %+v", rep)
	}
	keys := []string{}
	for _, sec := range rep.Sections {
		keys = append(keys, sec.Key)
		if sec.Label != ContentLabel[sec.Key] || sec.Count != 5 || len(sec.Items) != 2 {
			t.Errorf("mục %s: %+v", sec.Key, sec)
		}
	}
	if got := strings.Join(keys, ","); got != KeyDuAnMoi+","+KeySpMoi+","+KeyBaoGiaTuan {
		t.Errorf("thứ tự mục: %s", got)
	}
	for _, c := range fc.calls {
		wantFrom := from
		if c.key == KeyBaoGiaTuan {
			wantFrom = contentT("2026-11-23T02:00:00Z")
		}
		if c.company != "c1" || !c.from.Equal(wantFrom) || !c.to.Equal(to) {
			t.Errorf("gọi %s: %+v", c.key, c)
		}
	}
	if _, err := s.buildReport(context.Background(), &Channel{CompanyID: "x", Contents: []string{KeySpMoi}}, from, to, false); err == nil {
		t.Error("công ty không đọc được phải báo lỗi")
	}
}

func TestBuildReportCapsItems(t *testing.T) {
	fc := &contentFakeContent{n: maxRowsSection + 4}
	s := &Service{repo: &contentFakeRepo{names: map[string]string{"c1": "A"}}, content: fc}
	rep, err := s.buildReport(context.Background(), &Channel{CompanyID: "c1", Contents: []string{KeySpCapNhat}}, time.Now().Add(-time.Hour), time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sections) != 1 || len(rep.Sections[0].Items) != maxRowsSection || rep.Sections[0].Count != maxRowsSection+7 {
		t.Errorf("cắt dòng: %+v", rep.Sections)
	}
}

func TestContentHelpers(t *testing.T) {
	if contentNorm("  Philips   LIGHTING ") != "philips lighting" {
		t.Error("contentNorm")
	}
	for _, s := range []string{"2026-11-29T10:05:00.123456+07:00", "2026-11-29T03:05:00.123456+00:00", "2026-11-29T03:05:00.123Z"} {
		if got := contentTime(s); got.UTC().Format("2006-01-02T15:04") != "2026-11-29T03:05" {
			t.Errorf("contentTime(%q) = %v", s, got)
		}
	}
	if !contentTime(nil).IsZero() || !contentTime("x").IsZero() {
		t.Error("contentTime giá trị lạ phải zero")
	}
}

// Nội dung cập nhật: thứ tự cố định, không lặp, tối đa contentMaxChanges nhãn; link mục cập nhật mang khoảng cf / ct.
func TestContentChanges(t *testing.T) {
	data := map[string]bool{changeDataLabel("phanTho"): true, changeDataLabel("xyz"): true, changeDataLabel("anhDuAn"): true}
	if got := strings.Join(contentProjChanges(true, nil, data, 3, true), "|"); got !=
		"Thông tin dự án|Phần thô|Ảnh dự án|Dữ liệu khác|Bóc tách: thêm 3 dòng|Thêm bản nháp" {
		t.Errorf("nhãn dự án: %q", got)
	}
	if got := contentProjChanges(false, nil, map[string]bool{}, 0, false); got != nil {
		t.Errorf("không đổi gì: %v", got)
	}
	data[changeDataLabel("boqFiles")] = true
	if got := strings.Join(contentProjChanges(true, nil, data, 1, true), "|"); got != "Thông tin dự án|File BOQ|Phần thô|Ảnh dự án|Dữ liệu khác|+2 mục khác" {
		t.Errorf("quá %d nhãn: %q", contentMaxChanges, got)
	}
	// tên trường thông tin (lịch sử dự án) thay nhãn "Thông tin dự án"
	if got := strings.Join(contentProjChanges(true, []string{"Tên dự án", "Khách hàng"}, nil, 0, false), "|"); got != "Thông tin dự án: Tên dự án, Khách hàng" {
		t.Errorf("tên trường thông tin: %q", got)
	}
	for _, f := range []string{"TẠO SẢN PHẨM", "XOÁ SẢN PHẨM", "xoá sản phẩm", "XÓA SẢN PHẨM", " "} {
		if !contentProdSkip(f) {
			t.Errorf("contentProdSkip(%q) phải bỏ", f)
		}
	}
	if contentProdSkip("GIÁ BÁN LẺ") {
		t.Error("contentProdSkip bỏ nhầm trường sửa")
	}

	// dòng bóc tách theo hạng mục: cắt hạng mục bị ẩn; link mở bản nháp có thay đổi mới nhất; chỉ còn dòng bị ẩn -> không còn gì
	f0, t0 := contentT("2026-11-20T00:00:00Z"), contentT("2026-11-27T00:00:00Z")
	u := &contentProjUpd{data: map[string]bool{}, cats: map[string]*contentCatLines{}, base: "DA-1", from: f0, to: t0}
	u.line("A", contentT("2026-11-21T00:00:00Z"), "DA-1")
	u.line("B", contentT("2026-11-25T00:00:00Z"), "DA-2")
	u.line("B", contentT("2026-11-24T00:00:00Z"), "DA-1")
	u.line("", contentT("2026-11-22T00:00:00Z"), "DA-3")
	it := Item{}
	win := "cf=" + strconv.FormatInt(f0.Unix(), 10) + "&ct=" + strconv.FormatInt(t0.Unix(), 10)
	if !u.apply(&it, nil) || strings.Join(it.Changes, "|") != "Bóc tách: thêm 4 dòng" || it.Link != win+"&da=DA-2&tab=dsduan" ||
		!it.At.Equal(contentT("2026-11-25T00:00:00Z")) {
		t.Errorf("không ẩn: %+v", it)
	}
	if !u.apply(&it, func(c string) bool { return c == "B" }) || strings.Join(it.Changes, "|") != "Bóc tách: thêm 2 dòng" ||
		it.Link != win+"&da=DA-3&tab=dsduan" {
		t.Errorf("ẩn B: %+v", it)
	}
	u.mark(contentT("2026-11-23T00:00:00Z"), "DA-1")
	u.data[changeDataLabel("phanTho")] = true
	if !u.apply(&it, func(c string) bool { return c != "" }) || strings.Join(it.Changes, "|") != "Phần thô|Bóc tách: thêm 1 dòng" ||
		it.Link != win+"&da=DA-1&tab=dsduan" {
		t.Errorf("ẩn A, B: %+v", it)
	}
	v := &contentProjUpd{data: map[string]bool{}, cats: map[string]*contentCatLines{}, base: "DA-1", from: f0, to: t0}
	v.line("A", contentT("2026-11-21T00:00:00Z"), "DA-1")
	if v.apply(&it, func(string) bool { return true }) {
		t.Error("chỉ còn dòng thuộc hạng mục ẩn: phải không còn gì")
	}
	if got := strings.Join(contentProdChanges([]string{"GIÁ BÁN LẺ", "giá bán lẻ", " ", "MÀU SẮC"}), "|"); got != "Giá bán lẻ|Màu sắc" {
		t.Errorf("nhãn sản phẩm: %q", got)
	}
	if got := strings.Join(contentProdChanges(nil), "|"); got != "Sửa sản phẩm" {
		t.Errorf("không có lịch sử: %q", got)
	}
	many := []string{}
	for i := 0; i < 9; i++ {
		many = append(many, "F"+strconv.Itoa(i))
	}
	if got := contentProdChanges(many); len(got) != contentMaxChanges || got[contentMaxChanges-1] != "+4 mục khác" || got[0] != "F0" {
		t.Errorf("cắt nhãn sản phẩm: %v", got)
	}

	from, to := contentT("2026-11-27T01:00:00Z"), contentT("2026-11-30T02:00:00Z").Add(time.Millisecond)
	for _, c := range [][2]string{
		{contentWinLink("da=DA-1&tab=duan", from, to), "cf=1795741200&ct=1796004001&da=DA-1&tab=duan"}, // ct làm tròn lên
		{contentWinLink("sp=SP1&spid=12", from, to.Truncate(time.Second)), "cf=1795741200&ct=1796004000&sp=SP1&spid=12"},
		{contentWinLink("", from, to), ""},
		{contentLinkDrop("cf=1&ct=2&sp=SP1&spid=12", "sp"), "cf=1&ct=2&spid=12"}, // ẩn mã theo quyền: giữ khoảng
		{contentLinkDrop("cf=1&ct=2&sp=SP1", "sp"), ""},
	} {
		if c[0] != c[1] {
			t.Errorf("link = %q, muốn %q", c[0], c[1])
		}
	}
}

// ───────────── Database thử (qspro_gotest) ─────────────

func TestContentRepoDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "test") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	bg := context.Background()
	ns := database.Opt{NoScope: true}
	ins := func(tbl string, row *omap.Map) *omap.Map {
		t.Helper()
		rows, err := db.InsertOne(bg, tbl, row, ns)
		if err != nil {
			t.Fatalf("thêm %s: %v", tbl, err)
		}
		return rows[0]
	}
	mkCo := func(ten string) string {
		return jsval.S(ins("cong_ty", omap.Of("ten", ten, "ma", "ZZLC"+strconv.FormatInt(time.Now().UnixNano()%1e9, 36))).Val("id"))
	}
	co, other := mkCo("zz_larkcontent A"), mkCo("zz_larkcontent B")
	clean := func() {
		for _, id := range []string{co, other} {
			f := database.Eq("cong_ty_id", id)
			_, _ = db.Remove(bg, "du_an", f, ns) // du_an_data / db_bao_gia xoá dây chuyền
			_, _ = db.Remove(bg, "db_san_pham", f, ns)
			_, _ = db.Remove(bg, "db_san_pham_history", f, ns)
			_, _ = db.Remove(bg, "du_an_history", f, ns)
			_, _ = db.Remove(bg, "users", f, ns)
			_, _ = db.Remove(bg, "cong_ty", database.Eq("id", id), ns)
		}
	}
	defer clean()

	from, to := contentT("2026-11-20T00:00:00Z"), contentT("2026-11-27T00:00:00Z")
	before, in1, in2, after := "2026-11-10T00:00:00Z", "2026-11-21T00:00:00Z", "2026-11-25T00:00:00Z", "2026-11-28T00:00:00Z"
	tag := strconv.FormatInt(time.Now().UnixNano(), 36)
	ins("users", omap.Of("username", "zz_lc_"+tag, "ho_ten", "Người Thử", "password_hash", "x", "cong_ty_id", co))

	proj := func(c, ma, ten, tao, sua string) {
		ins("du_an", omap.Of("ma_da", "ZZLC-"+tag+"-"+ma, "ten_du_an", ten, "khach_hang", "KH "+ma, "ngay_tao", tao, "cap_nhat", sua, "cong_ty_id", c))
	}
	proj(co, "old", "Nhà Cũ", before, before)          // cũ, không đổi
	proj(co, "oldsua", "Nhà Sửa", before, in2)         // cũ, sửa trong khoảng
	proj(co, "olddata", "Nhà Dữ Liệu", before, before) // cũ, có du_an_data trong khoảng
	proj(co, "new", "Nhà Mới", in1, in1)               // mới
	proj(co, "new2", "nhà  mới", in2, in2)             // bản nháp thứ 2 của dự án mới
	proj(co, "draft", "Nhà Cũ", in2, in2)              // bản nháp mới của dự án cũ -> cập nhật
	proj(co, "late", "Nhà Sau", after, after)          // sau khoảng
	proj(co, "fmt", "Nhà Định Dạng", before, before)   // cũ, chỉ đổi cách hiện bảng (btFmt) -> không tính
	proj(co, "sau", "Nhà Sửa Sau", before, after)      // cũ, sửa thông tin trong khoảng rồi sửa tiếp sau khoảng (cap_nhat ngoài khoảng)
	proj(other, "x", "Nhà Công Ty Khác", in1, in1)
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-olddata", "khoa", "phanTho", "gia_tri", []any{}, "cap_nhat", in1, "nguoi_sua", "zz_lc_"+tag))
	// lịch sử thông tin dự án (migration 0080): tên trường thay nhãn "Thông tin dự án"
	for _, h := range [][2]string{{"Khách hàng", in1}, {"Tên dự án", in2}, {"Ghi chú", before}} {
		ins("du_an_history", omap.Of("cong_ty_id", co, "ma_da", "ZZLC-"+tag+"-oldsua", "field", h[0], "old_value", "a", "new_value", "b",
			"changed_by_name", "zz_lc_"+tag, "changed_at", h[1]))
	}
	ins("du_an_history", omap.Of("cong_ty_id", co, "ma_da", "ZZLC-"+tag+"-sau", "field", "Trạng thái", "old_value", "a", "new_value", "b",
		"changed_by_name", "zz_lc_"+tag, "changed_at", "2026-11-22T00:00:00Z"))
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-fmt", "khoa", "btFmt", "gia_tri", []any{}, "cap_nhat", in1, "nguoi_sua", "zz_lc_"+tag))
	// bản gốc của "Nhà Cũ" sửa sau bản nháp mới -> link mở bản gốc (thay đổi mới nhất), không phải bản chạm đầu tiên
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-old", "khoa", "anhDuAn", "gia_tri", []any{}, "cap_nhat", "2026-11-26T00:00:00Z"))
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-oldsua", "khoa", "bgHist", "cap_nhat", in2, "nguoi_sua", "zz_lc_"+tag, "gia_tri", []any{
		omap.Of("ver", 1.0, "ma", "BG-OLD", "at", before, "by", "A"),
		omap.Of("ver", 2.0, "ma", "BG-OLD", "at", in1, "by", "B"),
		omap.Of("ver", 3.0, "ma", "BG-OLD", "at", in2, "by", "C"),
	}))
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-new", "khoa", "bgHist", "cap_nhat", in1, "gia_tri", []any{
		omap.Of("ver", 1.0, "ma", "BG-NEW", "at", in1, "by", "D"),
	}))

	sp := func(c, ma, ten, hieu, tao, sua string) string {
		return jsval.S(ins("db_san_pham", omap.Of("ma_sp", "ZZLC-"+tag+"-"+ma, "ten_sp", ten, "thuong_hieu", hieu, "ngay_tao", tao, "ngay_cap_nhat", sua,
			"nguoi_tao", "zz_lc_"+tag, "nguoi_sua", "zz_lc_"+tag, "cong_ty_id", c)).Val("id"))
	}
	sp(co, "1", "Đèn cũ", "Philips", before, before)
	id2 := sp(co, "2", "Đèn cũ sửa", "Philips", before, in2)
	sp(co, "3", "Đèn mới", " PHILIPS ", in1, in1)
	sp(co, "4", "Đèn hãng mới", "Hãng  Mới", in1, in1)
	id5 := sp(co, "5", "Đèn hãng mới 2", "hãng mới", in2, in2)
	sp(co, "6", "Đèn sau", "Hãng Sau", after, after)
	sp(other, "7", "Đèn công ty khác", "Khác", in1, in1)
	hist := func(c, ma, field, at string) {
		ins("db_san_pham_history", omap.Of("ma_sp", "ZZLC-"+tag+"-"+ma, "field", field, "old_value", "1", "new_value", "2", "changed_at", at, "cong_ty_id", c))
	}
	hist(co, "2", "MÀU SẮC", before)   // trước khoảng
	hist(co, "2", "TẠO SẢN PHẨM", in1) // tạo: không tính
	hist(co, "2", "GIÁ BÁN LẺ", in1)
	hist(co, "2", "TÊN SẢN PHẨM", in2)
	hist(co, "2", "GIÁ BÁN LẺ", in2)     // lặp: 1 nhãn
	hist(co, "2", "XOÁ SẢN PHẨM", in2)   // xoá sản phẩm khác cùng mã: không tính
	hist(co, "2", "KÍCH THƯỚC", after)   // sau khoảng
	hist(other, "2", "THƯƠNG HIỆU", in1) // công ty khác cùng mã

	r := NewContentRepo(db, nil)
	check := func(name string, items []Item, n int, err error, wantN int, wantTitles ...string) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := []string{}
		for _, it := range items {
			got = append(got, it.Title+" | "+it.Sub)
		}
		if n != wantN || len(items) != len(wantTitles) {
			t.Fatalf("%s: n=%d items=%v", name, n, got)
		}
		for i, w := range wantTitles {
			if !strings.HasPrefix(got[i], w) {
				t.Errorf("%s[%d] = %q, muốn bắt đầu %q", name, i, got[i], w)
			}
		}
	}
	items, n, err := r.NewProjects(bg, co, from, to)
	check("NewProjects", items, n, err, 1, "Nhà Mới | KH new · 2 bản nháp")
	if items[0].Link != "da=ZZLC-"+tag+"-new&tab=dsduan" {
		t.Errorf("link dự án: %q", items[0].Link)
	}
	items, n, err = r.UpdatedProjects(bg, co, from, to)
	check("UpdatedProjects", items, n, err, 4, "Nhà Cũ | KH draft", "Nhà Sửa | Sửa bởi Người Thử", "Nhà Sửa Sau | Sửa bởi Người Thử", "Nhà Dữ Liệu | Sửa bởi Người Thử")
	win := "cf=" + strconv.FormatInt(from.Unix(), 10) + "&ct=" + strconv.FormatInt(to.Unix(), 10)
	for i, w := range []struct{ ma, ch string }{{"old", "Ảnh dự án|Thêm bản nháp"}, {"oldsua", "Thông tin dự án: Khách hàng, Tên dự án|Lịch sử báo giá"}, {"sau", "Thông tin dự án: Trạng thái"}, {"olddata", "Phần thô"}} {
		if got := strings.Join(items[i].Changes, "|"); got != w.ch {
			t.Errorf("UpdatedProjects[%d] nội dung = %q, muốn %q", i, got, w.ch)
		}
		if want := win + "&da=ZZLC-" + tag + "-" + w.ma + "&tab=dsduan"; items[i].Link != want {
			t.Errorf("UpdatedProjects[%d] link = %q, muốn %q", i, items[i].Link, want)
		}
	}
	items, n, err = r.NewProducts(bg, co, from, to)
	check("NewProducts", items, n, err, 3, "Đèn hãng mới 2 | hãng mới · Tạo bởi Người Thử", "Đèn mới", "Đèn hãng mới |")
	if items[0].Link != "sp=ZZLC-"+tag+"-5&spid="+id5 { // mã có thể trùng: link mang id để mở đúng sản phẩm
		t.Errorf("link sản phẩm: %q", items[0].Link)
	}
	items, n, err = r.UpdatedProducts(bg, co, from, to)
	check("UpdatedProducts", items, n, err, 1, "Đèn cũ sửa | Philips · Sửa bởi Người Thử")
	if items[0].Link != win+"&sp=ZZLC-"+tag+"-2&spid="+id2 {
		t.Errorf("link sản phẩm sửa: %q", items[0].Link)
	}
	if got := strings.Join(items[0].Changes, "|"); got != "Giá bán lẻ|Tên sản phẩm" {
		t.Errorf("nội dung cập nhật sản phẩm: %q", got)
	}
	items, n, err = r.NewSuppliers(bg, co, from, to)
	check("NewSuppliers", items, n, err, 1, "Hãng Mới | 2 sản phẩm · Thêm bởi Người Thử")
	items, n, err = r.WeekQuotations(bg, co, from, to)
	check("WeekQuotations", items, n, err, 2, "BG-OLD | Nhà Sửa · Tạo bởi C · v2-v3", "BG-NEW | Nhà Mới · Tạo bởi D · v1 (mới)")
	if items[0].At.UTC().Format(time.RFC3339) != in2 {
		t.Errorf("thời điểm báo giá: %v", items[0].At)
	}
	if items[0].Link != "da=ZZLC-"+tag+"-oldsua&tab=export&ver=3" || items[1].Link != "da=ZZLC-"+tag+"-new&tab=export&ver=1" {
		t.Errorf("link báo giá: %q / %q", items[0].Link, items[1].Link)
	}

	// sản phẩm ghi danh vào dự án (dòng bóc tách)
	lineN := func(da, ma, ten string, sl float64, at, nhom string) {
		ins("db_bao_gia", omap.Of("ma_du_an", "ZZLC-"+tag+"-"+da, "ma_sp", ma, "ten_sp", ten, "thuong_hieu", "Hãng", "dvt", "cái", "so_luong", sl,
			"created_at", at, "nhom", nhom))
	}
	line := func(da, ma, ten string, sl float64, at string) { lineN(da, ma, ten, sl, at, "") }
	line("olddata", "P1", "Đèn P1", 1, before) // có từ trước
	line("olddata", "P1", "Đèn P1", 4, in1)    // thêm lại sản phẩm đã có -> không tính
	line("olddata", "P2", "Đèn P2", 2, in1)
	line("olddata", "p2 ", "Đèn P2", 3, in1) // cùng mã (không phân biệt hoa thường) -> cộng số lượng
	line("new", "P3", "Đèn P3", 1, in1)
	line("new2", "P3", "Đèn P3", 1.5, in2) // bản nháp cùng tên -> cùng dự án
	line("new", "", "", 7, in1)            // dòng trống
	line("old", "P4", "Đèn P4", 1, before)
	line("draft", "P4", "Đèn P4", 1, in2) // chép sang bản nháp mới của dự án cũ -> không tính
	line("olddata", "P5", "Đèn P5", 1, after)
	ins("du_an", omap.Of("ma_da", "ZZLC-"+tag+"-xo", "ten_du_an", "Nhà Khác", "ngay_tao", before, "cong_ty_id", other))
	line("xo", "P6", "Đèn P6", 1, in1)
	lineN("olddata", "P1", "Đèn P1", 2, in1, "C")                // đã có từ trước (hạng mục khác) -> vẫn không tính
	lineN("new", "P7", "Đèn P7", 2, "2026-11-23T00:00:00Z", "A") // 1 sản phẩm ở 2 hạng mục -> 2 dòng, số lượng riêng
	lineN("new2", "P7", "Đèn P7", 3, "2026-11-26T00:00:00Z", "B")
	q := `q (a, "b") \ & x=1%+` // mã dự án có ký tự đặc biệt: bộ lọc in.(...) phải giữ nguyên
	ins("du_an", omap.Of("ma_da", "ZZLC-"+tag+"-"+q, "ten_du_an", "Nhà Ký Tự", "ngay_tao", before, "cong_ty_id", co))
	line(q, "P8", "Đèn P8", 1, before)
	line(q, "P8", "Đèn P8", 1, in1) // có từ trước -> không tính
	line(q, "P9", "Đèn P9", 4, "2026-11-24T00:00:00Z")
	// sản phẩm nguồn của các dòng trên (tạo từ trước: không đổi các mục sản phẩm / nhà cung ứng ở trên)
	src := func(c, ma, ten, hieu, ncc string) string {
		return jsval.S(ins("db_san_pham", omap.Of("ma_sp", ma, "ten_sp", ten, "thuong_hieu", hieu, "nha_cung_cap", ncc, "ngay_tao", before,
			"ngay_cap_nhat", before, "cong_ty_id", c)).Val("id"))
	}
	ids := map[string]string{}
	for _, m := range []string{"P1", "P2", "P3", "P4", "P5", "P7", "P8", "P9"} {
		ids[m] = src(co, m, "Đèn "+m, "Hãng", "")
	}
	src(other, "P6", "Đèn P6", "Hãng", "")
	// mã trùng (như RS86): 2 sản phẩm cùng mã khác hãng -> dòng khớp đúng sản phẩm theo hãng / tên, hoặc theo extra.spId
	idA, idB := src(co, "PD", "Đèn PD A", "Hãng A", "NCC A"), src(co, "PD", "Đèn PD B", "Hãng B", "NCC B")
	idN := src(co, "PN", "Đèn Tên Riêng", "Hãng", "")
	del := src(co, "PDEL", "Đèn đã xoá", "Hãng", "")
	if _, err := db.Remove(bg, "db_san_pham", database.Eq("id", del), ns); err != nil {
		t.Fatal(err)
	}
	lineX := func(da, ma, ten, hieu, at string, extra any) {
		row := omap.Of("ma_du_an", "ZZLC-"+tag+"-"+da, "ma_sp", ma, "ten_sp", ten, "thuong_hieu", hieu, "dvt", "cái", "so_luong", 1.0, "created_at", at)
		if extra != nil {
			row.Set("extra", extra)
		}
		ins("db_bao_gia", row)
	}
	lineX("olddata", "pd", "Đèn PD B", "Hãng B", "2026-11-22T01:00:00Z", nil)
	lineX("olddata", "PD", "Đèn PD", "Hãng B", "2026-11-22T02:00:00Z", omap.Of("spId", idA)) // spId thắng hãng
	lineX("olddata", "", "đèn tên  riêng", "Hãng", "2026-11-22T03:00:00Z", nil)              // không mã: khớp theo tên
	lineX("olddata", "PDEL", "Đèn đã xoá", "Hãng", "2026-11-22T05:00:00Z", nil)              // sản phẩm đã xoá -> không tính
	lineX("olddata", "PTN", "Đèn tự nhập", "Hãng", "2026-11-22T06:00:00Z", nil)              // không có sản phẩm -> không tính
	src(co, "PX", "Đèn PX", "Hãng", "")
	lineX("olddata", "PX", "Đèn PX", "Hãng", "2026-11-22T06:10:00Z", omap.Of("spId", del)) // spId đã xoá: không khớp lại theo mã
	ins("db_bao_gia", omap.Of("ma_du_an", "ZZLC-"+tag+"-olddata", "ma_sp", "PX", "ten_sp", "Đèn PX", "thuong_hieu", "Hãng", "dvt", "cái",
		"so_luong", 1.0, "tu_nhap", 1.0, "created_at", "2026-11-22T06:20:00Z")) // dòng tự nhập -> không tính
	// kho chung Dezon: công ty được dùng -> dòng trỏ sản phẩm của Dezon vẫn tính, link mở đúng sản phẩm đó
	idDZ := ""
	if dz, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true}); err == nil && len(dz) > 0 {
		idDZ = src(jsval.S(dz[0].Val("id")), "ZZLC-"+tag+"-DZ", "Đèn Dezon", "Hãng DZ", "")
		defer func() { _, _ = db.Remove(bg, "db_san_pham", database.Eq("id", idDZ), ns) }()
		if _, err := db.Update(bg, "cong_ty", database.Eq("id", co), omap.Of("dung_sp_dezon", true), ns); err != nil {
			t.Fatal(err)
		}
		lineX("olddata", "ZZLC-"+tag+"-DZ", "Đèn Dezon", "Hãng DZ", "2026-11-22T04:00:00Z", nil)
	}
	items, n, err = r.ProjectProducts(bg, co, from, to)
	// cột Dự án = bản nháp có dòng mới nhất (P3, P7 hạng mục B: bản nháp "nhà  mới")
	want := []string{"Đèn P7 | nhà  mới · Hạng mục B · Hãng · SL 3 cái", "Đèn P3 | nhà  mới · Hãng · SL 2,5 cái",
		"Đèn P9 | Nhà Ký Tự · Hãng · SL 4 cái", "Đèn P7 | Nhà Mới · Hạng mục A · Hãng · SL 2 cái"}
	if idDZ != "" {
		want = append(want, "Đèn Dezon | Nhà Dữ Liệu · Hãng DZ")
	}
	// tên dòng = tên sản phẩm khớp được (khớp hộp "Thông tin sản phẩm"), không phải tên dòng bóc tách
	want = append(want, "Đèn Tên Riêng | Nhà Dữ Liệu", "Đèn PD A | Nhà Dữ Liệu · Hãng A", "Đèn PD B | Nhà Dữ Liệu · Hãng B",
		"Đèn P2 | Nhà Dữ Liệu · Hãng · SL 5 cái")
	check("ProjectProducts", items, n, err, len(want), want...)
	if items[1].Who != "2,5 cái" || items[1].Extra != "nhà  mới" || items[1].Link != "sp=P3&spid="+ids["P3"] || items[1].cat != "" ||
		items[1].ProjLink != "da=ZZLC-"+tag+"-new2&tab=dsduan" || items[3].ProjLink != "da=ZZLC-"+tag+"-new&tab=dsduan" {
		t.Errorf("dòng sản phẩm ghi danh: %+v", items[1])
	}
	links := map[string]string{}
	for _, it := range items {
		links[it.Title] = it.Link
	}
	for title, w := range map[string]string{"Đèn PD B": "sp=PD&spid=" + idB, "Đèn PD A": "sp=PD&spid=" + idA, "Đèn Tên Riêng": "sp=PN&spid=" + idN,
		"Đèn P2": "sp=P2&spid=" + ids["P2"]} {
		if links[title] != w {
			t.Errorf("link ghi danh %q = %q, muốn %q", title, links[title], w)
		}
	}
	if idDZ != "" && links["Đèn Dezon"] != "sp=ZZLC-"+tag+"-DZ&spid="+idDZ {
		t.Errorf("link sản phẩm kho chung: %q", links["Đèn Dezon"])
	}
	if idDZ != "" { // mức Ẩn theo công ty của kênh (không theo phiên): bỏ sản phẩm Dezon, trừ nhà cung cấp được chỉ định
		if _, err := db.Update(bg, "db_san_pham", database.Eq("id", idDZ), omap.Of("nha_cung_cap", "ZZ_NCC A"), ns); err != nil {
			t.Fatal(err)
		}
		for ncc, muon := range map[string]int{"ZZ_NCC B": len(want) - 1, "zz_ncc a": len(want)} {
			rd := &shareCo{sh: &contracts.DezonShare{MainID: "dz", BrandDefault: "hidden", OwnNcc: []string{ncc}}}
			_, m, err := NewContentRepo(db, rd).ProjectProducts(tenant.With(bg, tenant.Ctx{CongTyID: other}), co, from, to)
			if err != nil || m != muon || rd.ct != co {
				t.Errorf("chỉ định %s: %d dòng, muốn %d (đọc mức của %q) %v", ncc, m, muon, rd.ct, err)
			}
		}
	}
	if items[0].cat != "B" || items[0].Who != "3 cái" || items[3].cat != "A" || items[3].Who != "2 cái" {
		t.Errorf("hạng mục dòng sản phẩm ghi danh: %+v / %+v", items[0], items[3])
	}
	items, n, err = r.ProjectProducts(bg, other, from, to)
	check("ProjectProducts khác", items, n, err, 1, "Đèn P6 | Nhà Khác")

	// dự án cập nhật: dòng bóc tách đếm theo hạng mục; "Xem tất cả" bỏ hạng mục bị ẩn (Item.upd)
	items, _, err = r.UpdatedProjects(bg, co, from, to)
	if err != nil {
		t.Fatal(err)
	}
	var dl *Item
	for i := range items {
		if items[i].Title == "Nhà Dữ Liệu" {
			dl = &items[i]
		}
	}
	nl := 11 // dòng của olddata trong khoảng (P1, P2, p2, P1 hạng mục C, 7 dòng lineX)
	if idDZ != "" {
		nl++
	}
	if dl == nil || strings.Join(dl.Changes, "|") != "Phần thô|Bóc tách: thêm "+strconv.Itoa(nl)+" dòng" || dl.upd == nil {
		t.Fatalf("Nhà Dữ Liệu sau khi thêm dòng: %+v", dl)
	}
	if !dl.upd.apply(dl, func(c string) bool { return c == "C" }) || strings.Join(dl.Changes, "|") != "Phần thô|Bóc tách: thêm "+strconv.Itoa(nl-1)+" dòng" {
		t.Errorf("ẩn hạng mục C: %v", dl.Changes)
	}

	// công ty khác chỉ thấy dữ liệu của mình
	items, n, err = r.NewProducts(bg, other, from, to)
	check("NewProducts khác", items, n, err, 1, "Đèn công ty khác")
}

// Khớp dòng bóc tách với sản phẩm: dòng tự nhập / spId đã xoá không tính, bản kho chung bị sản phẩm riêng đè thì trỏ sang
// bản riêng (luật materials.ghepKhoChung), dòng không spId khớp theo mã rồi tên.
func TestContentProdIdxMatch(t *testing.T) {
	sp := func(id, ma, ten string, kv ...any) *omap.Map {
		return omap.Of(append([]any{"id", id, "ma_sp", ma, "ten_sp", ten}, kv...)...)
	}
	own := []*omap.Map{
		sp("1", "A1", "Đèn A1 riêng", "cong_suat_w", "10W"),
		sp("2", "VS1", "Bồn cầu riêng", "nganh", "vs", "kich_thuoc", "600"),
		sp("3", "B1", "Đèn B1"),
	}
	shared := []*omap.Map{
		sp("10", "A1", "Đèn A1 chung", "cong_suat_w", "10"),                // cùng khoá biến thể (10 = 10W) -> bị đè bởi 1
		sp("11", "A1", "Đèn A1 20W", "cong_suat_w", "20"),                  // khác công suất -> giữ
		sp("12", "VS1", "Bồn cầu 600", "nganh", "vs", "kich_thuoc", "600"), // vs, cùng kích thước -> bị đè bởi 2
		sp("13", "VS1", "Bồn cầu 700", "nganh", "vs", "kich_thuoc", "700"), // khác kích thước -> giữ
		sp("14", "C1", "Đèn C1 chung"),
	}
	ix := newContentProdIdx(own, shared, nil)
	line := func(ma, ten string, kv ...any) *omap.Map {
		return omap.Of(append([]any{"ma_sp", ma, "ten_sp", ten}, kv...)...)
	}
	id := func(p *omap.Map) string {
		if p == nil {
			return "nil"
		}
		return jsval.S(p.Val("id"))
	}
	for _, c := range []struct {
		name string
		x    *omap.Map
		want string
	}{
		{"spId còn", line("B1", "x", "extra", omap.Of("spId", "3")), "3"},
		{"spId đã xoá, mã còn -> không khớp lại theo mã", line("B1", "Đèn B1", "extra", omap.Of("spId", "99")), "nil"},
		{"tự nhập", line("B1", "Đèn B1", "tu_nhap", 1.0), "nil"},
		{"tự nhập có spId", line("B1", "Đèn B1", "tu_nhap", int64(1), "extra", omap.Of("spId", "3")), "nil"},
		{"tu_nhap = 0 vẫn tính", line("B1", "Đèn B1", "tu_nhap", 0.0), "3"},
		{"spId bản chung bị đè -> bản riêng", line("A1", "x", "extra", omap.Of("spId", "10")), "1"},
		{"spId bản chung vs bị đè -> bản riêng cùng kích thước", line("VS1", "x", "extra", omap.Of("spId", "12")), "2"},
		{"spId bản chung không bị đè", line("A1", "x", "extra", omap.Of("spId", "11")), "11"},
		{"theo mã: bỏ bản chung bị đè", line("a1", "Đèn A1 chung"), "1"},
		{"theo mã: bản chung còn, khớp tên", line("A1", "Đèn A1 20W"), "11"},
		{"theo mã: vs khác kích thước", line("VS1", "Bồn cầu 700", "kich_thuoc", "700"), "13"},
		{"theo mã: chỉ có ở kho chung", line("C1", "x"), "14"},
		{"không mã: theo tên, bỏ bản bị đè", line("", "đèn a1  CHUNG"), "nil"},
		{"không mã: theo tên", line("", "đèn  b1"), "3"},
		{"không có sản phẩm", line("ZZ", "x"), "nil"},
	} {
		if g := id(ix.match(c.x)); g != c.want {
			t.Errorf("%s: match = %s, muốn %s", c.name, g, c.want)
		}
	}
	if _, ok := ix.byCode["vs1"]; !ok || len(ix.byCode["vs1"]) != 2 || len(ix.byCode["a1"]) != 2 {
		t.Errorf("byCode giữ bản bị đè: vs1=%d a1=%d", len(ix.byCode["vs1"]), len(ix.byCode["a1"]))
	}
	// không trục kích thước (đèn không ngành / không kích thước): cùng khoá là bị đè dù kích thước rỗng
	if !contentSizeAxis(sp("x", "M", "", "hang_muc", "", "kich_thuoc", "5")) || contentSizeAxis(sp("x", "M", "")) {
		t.Error("contentSizeAxis")
	}
	if contentFmtList(" 3000,4000K ,", "K") != "3000K, 4000K" || contentFmtUnit(nil, "W") != "" || contentFmtUnit("5w", "W") != "5w" {
		t.Error("contentFmtList / contentFmtUnit")
	}
	// tên dòng ghi danh = tên sản phẩm khớp được (hộp "Thông tin sản phẩm"), không phải tên gõ ở dòng bóc tách;
	// spId bản chung bị đè -> tên bản riêng; sản phẩm không tên -> mã
	for _, c := range []struct {
		x    *omap.Map
		want string
	}{
		{line("B1", "Tên gõ ở dòng"), "Đèn B1"},
		{line("A1", "x", "extra", omap.Of("spId", "10")), "Đèn A1 riêng"},
	} {
		if g := contentProdTitle(ix.match(c.x)); g != c.want {
			t.Errorf("tên dòng = %q, muốn %q", g, c.want)
		}
	}
	if g := contentProdTitle(newContentProdIdx([]*omap.Map{sp("5", "M5", "")}, nil, nil).match(line("M5", "Tên dòng"))); g != "M5" {
		t.Errorf("sản phẩm không tên: %q, muốn M5", g)
	}
}

// Bộ lọc in.(...): tầng database đổi "+" thành khoảng trắng rồi giải mã URL; giá trị đặc biệt phải về đúng dạng "..." có thoát.
func TestContentInList(t *testing.T) {
	f := contentInList("ma_du_an", []string{"A1", `q (a, "b") \ & x=1%+`})
	if strings.ContainsAny(f[len("ma_du_an=in.("):len(f)-1], `&+= "\`) {
		t.Fatalf("chưa mã hoá: %q", f)
	}
	got, err := jsval.DecodeURIComponent(strings.ReplaceAll(f, "+", " "))
	if want := `ma_du_an=in.("A1","q (a, \"b\") \\ & x=1%+")`; err != nil || got != want {
		t.Errorf("contentInList = %q (%v), muốn %q", got, err, want)
	}
}

// shareCo: bộ đọc chia sẻ Dezon giả, nhớ công ty trong ctx được hỏi.
type shareCo struct {
	sh *contracts.DezonShare
	ct string
}

func (f *shareCo) ShareOf(ctx context.Context) (*contracts.DezonShare, error) {
	f.ct = jsval.S(tenant.TenantID(ctx))
	return f.sh, nil
}
