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
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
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

func TestBuildReport(t *testing.T) {
	fc := &contentFakeContent{n: 2}
	s := &Service{repo: &contentFakeRepo{names: map[string]string{"c1": "Công ty 1"}}, content: fc}
	from, to := contentT("2026-11-29T02:00:00Z"), contentT("2026-11-30T02:00:00Z")
	ch := &Channel{CompanyID: "c1", Name: "Kênh", Contents: []string{KeyBaoGiaTuan, KeySpMoi, "la", KeyDuAnMoi}}
	rep, err := s.buildReport(context.Background(), ch, from, to)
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
	if _, err := s.buildReport(context.Background(), &Channel{CompanyID: "x", Contents: []string{KeySpMoi}}, from, to); err == nil {
		t.Error("công ty không đọc được phải báo lỗi")
	}
}

func TestBuildReportCapsItems(t *testing.T) {
	fc := &contentFakeContent{n: maxItemsSection + 4}
	s := &Service{repo: &contentFakeRepo{names: map[string]string{"c1": "A"}}, content: fc}
	rep, err := s.buildReport(context.Background(), &Channel{CompanyID: "c1", Contents: []string{KeySpCapNhat}}, time.Now().Add(-time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sections) != 1 || len(rep.Sections[0].Items) != maxItemsSection || rep.Sections[0].Count != maxItemsSection+7 {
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
	proj(other, "x", "Nhà Công Ty Khác", in1, in1)
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-olddata", "khoa", "phanTho", "gia_tri", []any{}, "cap_nhat", in1, "nguoi_sua", "zz_lc_"+tag))
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-oldsua", "khoa", "bgHist", "cap_nhat", in2, "nguoi_sua", "zz_lc_"+tag, "gia_tri", []any{
		omap.Of("ver", 1.0, "ma", "BG-OLD", "at", before, "by", "A"),
		omap.Of("ver", 2.0, "ma", "BG-OLD", "at", in1, "by", "B"),
		omap.Of("ver", 3.0, "ma", "BG-OLD", "at", in2, "by", "C"),
	}))
	ins("du_an_data", omap.Of("ma_da", "ZZLC-"+tag+"-new", "khoa", "bgHist", "cap_nhat", in1, "gia_tri", []any{
		omap.Of("ver", 1.0, "ma", "BG-NEW", "at", in1, "by", "D"),
	}))

	sp := func(c, ma, ten, hieu, tao, sua string) {
		ins("db_san_pham", omap.Of("ma_sp", "ZZLC-"+tag+"-"+ma, "ten_sp", ten, "thuong_hieu", hieu, "ngay_tao", tao, "ngay_cap_nhat", sua,
			"nguoi_tao", "zz_lc_"+tag, "nguoi_sua", "zz_lc_"+tag, "cong_ty_id", c))
	}
	sp(co, "1", "Đèn cũ", "Philips", before, before)
	sp(co, "2", "Đèn cũ sửa", "Philips", before, in2)
	sp(co, "3", "Đèn mới", " PHILIPS ", in1, in1)
	sp(co, "4", "Đèn hãng mới", "Hãng  Mới", in1, in1)
	sp(co, "5", "Đèn hãng mới 2", "hãng mới", in2, in2)
	sp(co, "6", "Đèn sau", "Hãng Sau", after, after)
	sp(other, "7", "Đèn công ty khác", "Khác", in1, in1)

	r := NewContentRepo(db)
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
	items, n, err = r.UpdatedProjects(bg, co, from, to)
	check("UpdatedProjects", items, n, err, 3, "Nhà Cũ | KH draft", "Nhà Sửa | Sửa bởi Người Thử", "Nhà Dữ Liệu | Sửa bởi Người Thử")
	items, n, err = r.NewProducts(bg, co, from, to)
	check("NewProducts", items, n, err, 3, "Đèn hãng mới 2 | hãng mới · Tạo bởi Người Thử", "Đèn mới", "Đèn hãng mới |")
	items, n, err = r.UpdatedProducts(bg, co, from, to)
	check("UpdatedProducts", items, n, err, 1, "Đèn cũ sửa | Philips · Sửa bởi Người Thử")
	items, n, err = r.NewSuppliers(bg, co, from, to)
	check("NewSuppliers", items, n, err, 1, "Hãng Mới | 2 sản phẩm · Thêm bởi Người Thử")
	items, n, err = r.WeekQuotations(bg, co, from, to)
	check("WeekQuotations", items, n, err, 2, "BG-OLD | Nhà Sửa · Tạo bởi C · v2-v3", "BG-NEW | Nhà Mới · Tạo bởi D · v1 (mới)")
	if items[0].At.UTC().Format(time.RFC3339) != in2 {
		t.Errorf("thời điểm báo giá: %v", items[0].At)
	}
	// công ty khác chỉ thấy dữ liệu của mình
	items, n, err = r.NewProducts(bg, other, from, to)
	check("NewProducts khác", items, n, err, 1, "Đèn công ty khác")
}
