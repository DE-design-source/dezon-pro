package sales

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/config"
	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ---- Vua Thầu trên kho giả: lưu ngoài struct fakeRepo (khai ở service_test.go) theo con trỏ kho ----

type fakeBidState struct {
	dezon any         // id công ty mã 'dezon'; nil = chưa có
	regs  []*omap.Map // kd_dang_ky_thau, mới nhất trước
}

var fakeBids = map[*fakeRepo]*fakeBidState{}

func (f *fakeRepo) bid() *fakeBidState {
	if fakeBids[f] == nil {
		fakeBids[f] = &fakeBidState{}
	}
	return fakeBids[f]
}

func (f *fakeRepo) CompanyIDByCode(ctx context.Context, code string) (any, error) {
	if code != bidCompany {
		return nil, nil
	}
	return f.bid().dezon, nil
}

// PublicBidLeads giả: Postgres lọc id + công ty và chỉ đọc bidCols (postgres.go); bản giả trả MỌI khách, đủ cột (SĐT, email...)
// để thử lớp lọc lại của service và bidOut không lộ cột không công khai.
func (f *fakeRepo) PublicBidLeads(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	return f.ListLeads(ctx)
}

func (f *fakeRepo) ListBidRegistrations(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, r := range f.bid().regs {
		if jsval.ToNumber(r.Val("khach_hang_id")) == leadID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeRepo) InsertBidRegistration(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	b := f.bid()
	r := row.Clone().Set("id", float64(len(b.regs)+1)).Set("ngay_tao", "2026-12-0"+jsval.Str(len(b.regs)+1)+"T03:00:00Z")
	b.regs = append([]*omap.Map{r}, b.regs...)
	return r, nil
}

// setMoiThau: kdOptions.moiThau của công ty (cài đặt công ty, như công tắc Mời thầu của giao diện ghi).
func setMoiThau(f *fakeRepo, m *omap.Map) {
	if f.settings == nil {
		f.settings = map[string]*omap.Map{}
	}
	f.settings["kdOptions"] = omap.Of("khoa", "kdOptions", "gia_tri", omap.Of("source", []any{"Facebook"}, "moiThau", m))
}

// Khách ở tab Mời thầu (kdOptions.moiThau) của công ty Dezon hiện ở API công khai; mặc định tiêu đề / ngày mở / hạn 30 ngày;
// chọn thầu / không chọn = closed; không lộ SĐT / email / địa chỉ / ghi chú / người phụ trách. Khoá bid* đều tuỳ chọn.
func TestMoiThauCongKhai(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")
	l, err := s.CreateLead(ctx, a, omap.Of("name", "Mr. Đồng Văn Ngọc", "phone", "0912345678", "email", "ngoc@example.com",
		"address", "Số 12 ngõ 34 Phạm Văn Đồng", "notes", bidNoteMau, "concept", "Concept bí mật", "manager", "Quản Lý A",
		"creator", "Người Tạo B", "boqFile", "boq-bi-mat.xlsx", "assignees", []any{omap.Of("name", "Sale C", "username", "salec")},
		"projectType", "Trường học", "scale", "5 tầng, 3.200 m²", "valueVnd", 2.6e9, "categories", []any{"Thiết kế"}, "stage", "tu-van",
		"bidProvince", "Hà Nội")) // tạo mới chỉ có 1 khoá bid*: không bắt buộc khoá nào
	if err != nil {
		t.Fatal(err)
	}
	id := jsval.ToNumber(l.(*omap.Map).Val("id"))
	if m := l.(*omap.Map); m.Has("bidPublished") || m.Has("bidPublishedAt") || m.Val("bidProvince") != "Hà Nội" || m.Val("bidDeadline") != "" {
		t.Errorf("leadOut: %v", m)
	}
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "Khách chưa mời", "phone", "0987000111", "bidTitle", "Dự án ẩn")); err != nil {
		t.Fatal(err)
	}
	l3, err := s.CreateLead(ctx, a, omap.Of("name", "Chị Lan", "stage", "bao-gia", "valueVnd", 0))
	if err != nil {
		t.Fatal(err)
	}
	id3 := jsval.ToNumber(l3.(*omap.Map).Val("id"))
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("bidDeadline", "2027-02-30")); status(err) != 400 || err.Error() != "Ngày không hợp lệ: bidDeadline" {
		t.Errorf("ngày không có thật: %v", err)
	}
	if _, err := s.UpdateLead(ctx, a, id3, omap.Of("bidTitle", " Thiết kế Trường Cao đẳng Cơ Điện Hà Nội ", "bidWard", "Phường Bắc Từ Liêm",
		"bidOpenDate", "2026-12-02", "bidDeadline", "2027-03-22", "bidStartDate", "2027-05-01", "bidFinishDate", "",
		"bidDescription", "1. Hiện trạng\n- Đất trống", "bidResult", "Đã chọn nhà thầu")); err != nil {
		t.Fatal(err)
	}

	// chưa có công ty Dezon -> rỗng
	setMoiThau(f, omap.Of("1", omap.Of("by", "An", "at", "2026-12-01T02:00:00.000Z")))
	if r, err := s.PublicBids(context.Background()); err != nil || len(r.([]any)) != 0 {
		t.Fatalf("chưa có Dezon: %v %v", r, err)
	}
	f.bid().dezon = "ct-1"
	setMoiThau(f, omap.Of(
		"1", omap.Of("by", "An", "at", "2026-12-01T02:00:00.000Z"), // 9:00 giờ VN
		"3", omap.Of("by", "An", "at", "2026-12-05T02:00:00Z", "stage", "chon-thau", "stageBy", "An"),
		"99", omap.Of("by", "An", "at", "2026-12-06T02:00:00Z"), // khách không còn
		"abc", omap.Of("by", "An"), "01", omap.Of("by", "An")))
	// "Tỉnh thành" ở Hồ sơ khách hàng (kdOptions.geo): khách 3 chưa nhập tỉnh mời thầu -> lấy geo.tinh; map (vị trí) không bao giờ ra
	f.settings["kdOptions"].Val("gia_tri").(*omap.Map).Set("geo", omap.Of(
		"3", omap.Of("kv", "Miền Bắc", "tinh", " Thái Nguyên ", "map", "https://maps.google.com/?q=vi-tri-bi-mat"),
		"1", omap.Of("tinh", "Hải Dương")))
	// Hình / tệp ở Hồ sơ khách hàng (kdOptions.attach): img -> photos (chỉ url trong kho /files/), file -> chỉ tên, so (sổ đỏ) không bao giờ ra
	f.settings["kdOptions"].Val("gia_tri").(*omap.Map).Set("attach", omap.Of("1", omap.Of(
		"img", []any{omap.Of("url", "/files/docs/1-mat-tien.jpg", "name", "Mặt tiền.jpg"), omap.Of("url", "img_v3_ma-anh-lark", "name", "lark.png"),
			omap.Of("url", "/files/../etc/passwd", "name", "x")},
		"file", []any{omap.Of("url", "/files/docs/2-bg-gia-bi-mat.pdf", "name", "BG nhà phố.pdf")},
		"so", []any{omap.Of("url", "/files/docs/3-so-do-bi-mat.jpg", "name", "so-do-bi-mat.jpg")})))
	r, err := s.PublicBids(context.Background()) // không đăng nhập, không công ty
	if err != nil {
		t.Fatal(err)
	}
	b, err := omap.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"id":3,"code":"VT-DA-000003","slug":"thiet-ke-truong-cao-dang-co-dien-ha-noi","title":"Thiết kế Trường Cao đẳng Cơ Điện Hà Nội",` +
		`"customer":"Chị Lan","province":"Thái Nguyên","ward":"Phường Bắc Từ Liêm","projectType":"","stage":"Báo giá (Thiết kế - Khái toán)",` +
		`"bidStage":"Chọn thầu","closed":true,"categories":[],"scale":"","valueVnd":0,"publishedAt":"2026-12-05T09:00:00+07:00",` +
		`"openDate":"2026-12-02","deadline":"2027-03-22","startDate":"2027-05-01","finishDate":"","description":"1. Hiện trạng\n- Đất trống",` +
		`"result":"Đã chọn nhà thầu","photos":[],"files":[]},` +
		`{"id":1,"code":"VT-TK-000001","slug":"truong-hoc-mr-dong-van-ngoc","title":"Trường học – Mr. Đồng Văn Ngọc",` +
		`"customer":"Mr. Đồng Văn Ngọc","province":"Hà Nội","ward":"","projectType":"Trường học","stage":"Tư vấn (Concept)",` +
		`"bidStage":"Đã mời thầu","closed":false,"categories":["Thiết kế"],"scale":"5 tầng, 3.200 m²","valueVnd":2600000000,` +
		`"publishedAt":"2026-12-01T09:00:00+07:00","openDate":"2026-12-01","deadline":"2026-12-31","startDate":"","finishDate":"",` +
		`"description":"1. Hiện trạng\n- Nhà 3 tầng, ngõ 3 m\n\n2. Nhu cầu\n- Cải tạo lên 4 tầng\n- Liên hệ anh Ngọc  hoặc","result":"",` +
		`"photos":[{"url":"/files/docs/1-mat-tien.jpg","caption":"Ảnh 1"}],"files":[{"name":"Tệp 1 (PDF)"}]}]`
	if string(b) != want {
		t.Errorf("API công khai:\n%s\nmong\n%s", b, want)
	}
	for _, x := range []string{"0912345678", "0987.654.321", "ngoc@example.com", "lark", "ID-072", "Phạm Văn Đồng", "Concept bí mật",
		"so-do-bi-mat", "bg-gia-bi-mat", "ma-anh-lark", "passwd", "Mặt tiền", "BG nhà phố", "Quản Lý A", "Người Tạo B",
		"boq-bi-mat", "vi-tri-bi-mat", "maps.google", "Miền Bắc", "Sale C", "salec", "Khách chưa mời", "0987000111", "Dự án ẩn", "phone", "email", "address", "note", "assignees",
		"manager", "creator", "handoff", "boq", "company", "ct-1", `"by"`} {
		if strings.Contains(string(b), x) {
			t.Errorf("API công khai lộ %q", x)
		}
	}
	// không chọn = đóng; giai đoạn lạ = Đã mời thầu
	for st, want := range map[string]string{"khong-chon": `"bidStage":"Không chọn","closed":true`, "thuong-luong": `"bidStage":"Thương lượng","closed":false`,
		"la": `"bidStage":"Đã mời thầu","closed":false`} {
		setMoiThau(f, omap.Of("1", omap.Of("at", "2026-12-01T02:00:00Z", "stage", st)))
		r, _ := s.PublicBids(context.Background())
		if b, _ := omap.Marshal(r); !strings.Contains(string(b), want) {
			t.Errorf("stage %s: %s", st, b)
		}
	}
	// bỏ khỏi tab Mời thầu -> biến mất
	setMoiThau(f, omap.New())
	if r, _ := s.PublicBids(context.Background()); len(r.([]any)) != 0 {
		t.Errorf("rời tab Mời thầu vẫn còn: %v", r)
	}
}

// POST /public/bids/:id/registrations: thân sai -> 400, chưa đặt BID_SYNC_KEY / thiếu / sai khoá -> 403, khách không ở tab Mời thầu
// của Dezon -> 404; hợp lệ -> ghi 1 dòng, hiện ở GET /sales/leads/:id/bid-registrations (mới nhất trước).
func TestNhaThauDangKy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newFake()
	ctx, a := ctxAs("admin", "ct-1")
	for _, n := range []string{"Khách mời thầu", "Khách thường"} {
		if _, err := f.InsertLead(ctx, omap.Of("ten_khach", n)); err != nil {
			t.Fatal(err)
		}
	}
	setMoiThau(f, omap.Of("1", omap.Of("by", "An", "at", "2026-12-01T02:00:00Z"), "99", omap.Of("by", "An")))
	f.bid().dezon = "ct-1"
	mk := func(key string) (*Service, *gin.Engine) {
		s := New(Deps{Repo: f, Users: fakeUsers{}, UserFmt: fakeUsers{}, Access: legacyAccess{}, Cfg: &config.Config{BidSyncKey: key}})
		e := gin.New()
		s.RegisterRoutes(e.Group("/api/v1", middleware.JSONBody(1<<20), middleware.Auth(nil), middleware.Tenant()))
		return s, e
	}
	post := func(e *gin.Engine, id, key, body string) (int, string) {
		req := httptest.NewRequest("POST", "/api/v1/public/bids/"+id+"/registrations", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-Bid-Key", key)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	ok := `{"name":"  Công ty Xây dựng Minh Anh ","phone":"+84 912.345.678","ref":"VT-REG-7","source":"Vua Thầu"}`

	_, off := mk("")
	if st, body := post(off, "1", "", ok); st != 403 || !strings.Contains(body, "BID_SYNC_KEY") {
		t.Errorf("chưa đặt khoá: %d %s", st, body)
	}
	if st, _ := post(off, "1", "bat-ky", ok); st != 403 {
		t.Errorf("chưa đặt khoá, gửi khoá bất kỳ: %d", st)
	}
	s, e := mk("khoa-bi-mat-123")
	for _, c := range []struct {
		id, key, body string
		st            int
		msg           string
	}{
		{"1", "", ok, 403, "Sai khoá đồng bộ Vua Thầu (X-Bid-Key)"},
		{"1", "khoa-bi-mat-12", ok, 403, "Sai khoá đồng bộ Vua Thầu (X-Bid-Key)"},
		{"1", "khoa-bi-mat-123x", ok, 403, "Sai khoá đồng bộ Vua Thầu (X-Bid-Key)"},
		{"1", "khoa-bi-mat-123", `{"name":"A","phone":"0912345678"}`, 400, "Tên nhà thầu phải từ 2 đến 200 ký tự"},
		{"1", "khoa-bi-mat-123", `{"name":"` + strings.Repeat("Á", 201) + `","phone":"0912345678"}`, 400, "Tên nhà thầu phải từ 2 đến 200 ký tự"},
		{"1", "khoa-bi-mat-123", `{"name":"Anh Ba","phone":"0912-345-678"}`, 400, "Số điện thoại phải gồm 9 đến 12 chữ số"},
		{"1", "khoa-bi-mat-123", `{"name":"Anh Ba","phone":"12345678"}`, 400, "Số điện thoại phải gồm 9 đến 12 chữ số"},
		{"1", "khoa-bi-mat-123", `{"name":"Anh Ba","phone":"0912345678","ref":"` + strings.Repeat("x", 101) + `"}`, 400, "Mã tham chiếu (ref) và nguồn (source) tối đa 100 ký tự"},
		{"2", "khoa-bi-mat-123", ok, 404, "Không tìm thấy dự án mời thầu"},  // khách không ở tab Mời thầu
		{"99", "khoa-bi-mat-123", ok, 404, "Không tìm thấy dự án mời thầu"}, // có trong moiThau nhưng không còn khách
		{"1.5", "khoa-bi-mat-123", ok, 404, "Không tìm thấy dự án mời thầu"},
	} {
		if st, body := post(e, c.id, c.key, c.body); st != c.st || !strings.Contains(body, c.msg) {
			t.Errorf("%s %q %s: %d %s, mong %d %q", c.id, c.key, c.body, st, body, c.st, c.msg)
		}
	}
	if n := len(f.bid().regs); n != 0 {
		t.Fatalf("bị từ chối mà vẫn ghi %d dòng", n)
	}
	if st, body := post(e, "1", "khoa-bi-mat-123", ok); st != 200 || body != `{"ok":true,"result":{"id":1}}` {
		t.Fatalf("hợp lệ: %d %s", st, body)
	}
	if st, body := post(e, "1", "khoa-bi-mat-123", `{"name":"Anh Ba","phone":"0987 654 321"}`); st != 200 || body != `{"ok":true,"result":{"id":2}}` {
		t.Fatalf("hợp lệ lần 2: %d %s", st, body)
	}
	// chưa có công ty Dezon -> 404
	f.bid().dezon = nil
	if st, _ := post(e, "1", "khoa-bi-mat-123", ok); st != 404 {
		t.Errorf("chưa có Dezon: %d", st)
	}
	f.bid().dezon = "ct-1"

	r, err := s.ListBidRegistrations(ctx, a, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := omap.Marshal(r)
	want := `[{"id":2,"name":"Anh Ba","phone":"0987654321","ref":"","source":"","createdAt":"2026-12-02T03:00:00Z"},` +
		`{"id":1,"name":"Công ty Xây dựng Minh Anh","phone":"84912345678","ref":"VT-REG-7","source":"Vua Thầu","createdAt":"2026-12-01T03:00:00Z"}]`
	if string(b) != want {
		t.Errorf("GET bid-registrations:\n%s\nmong\n%s", b, want)
	}
	if r, err := s.ListBidRegistrations(ctx, a, 2); err != nil || len(r.([]any)) != 0 {
		t.Errorf("khách khác: %v %v", r, err)
	}
	if _, err := s.ListBidRegistrations(ctx, a, 77); status(err) != 404 {
		t.Errorf("khách không có: %v", err)
	}
	if _, err := s.ListBidRegistrations(ctx, nil, 1); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
}

func TestBidSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Thiết kế Trường Cao đẳng Cơ Điện Hà Nội": "thiet-ke-truong-cao-dang-co-dien-ha-noi",
		"  ĐƯỜNG 2/9 -- Khu Ứng Hòa, Ơ Ư!! ":      "duong-2-9-khu-ung-hoa-o-u",
		"Trường học – Mr. Đồng Văn Ngọc":          "truong-hoc-mr-dong-van-ngoc",
		"":                         "",
		strings.Repeat("Nhà ", 30): strings.TrimRight(strings.Repeat("nha-", 20), "-"),
	} {
		if got := bidSlug(in); got != want {
			t.Errorf("bidSlug(%q) = %q, mong %q", in, got, want)
		}
	}
}

func TestBidCode(t *testing.T) {
	for _, c := range []struct {
		cats any
		want string
	}{
		{[]any{"Thiết kế kiến trúc", "Thi công phần thô"}, "VT-TK-000097"},
		{[]any{"Thi công phần hoàn thiện cơ bản"}, "VT-TC-000097"},
		{[]any{"Cung cấp thiết bị vệ sinh"}, "VT-TB-000097"},
		{[]any{"Nội thất"}, "VT-DA-000097"},
		{[]any{}, "VT-DA-000097"},
		{nil, "VT-DA-000097"},
	} {
		if got := bidCode("97", c.cats); got != c.want {
			t.Errorf("bidCode(%v) = %s, mong %s", c.cats, got, c.want)
		}
	}
}

// Ghi chú mẫu: có SĐT, email, link, dòng Lark, nhãn liên hệ / địa chỉ, dấu in đậm.
const bidNoteMau = "[Từ Lark] Ngày tạo: 10/09/2026 | ID Lark: ID-072\n1. Hiện trạng\n- Nhà **3 tầng**, ngõ 3 m\nSĐT: 0912 345 678\n\n\n" +
	"2. Nhu cầu\n- Cải tạo lên 4 tầng\nĐịa chỉ: Số 12 ngõ 34 Phạm Văn Đồng\n- Liên hệ anh Ngọc 0987.654.321 hoặc ngoc@example.com\n" +
	"Xem thêm https://larksuite.com/x\nEmail: ngoc@example.com"

// Ghi chú -> mô tả công khai: giữ số liệu dự án (tiền, diện tích, ngày), bỏ SĐT / email / link / dòng nhãn liên hệ, gộp dòng trống.
func TestBidScrub(t *testing.T) {
	for in, want := range map[string]string{
		"": "",
		"Ngân sách 2 tỷ, 3.200 m², khởi công 02/12/2026": "Ngân sách 2 tỷ, 3.200 m², khởi công 02/12/2026",
		"Gọi +84 912 345 678 nhé":                        "Gọi  nhé",
		"Zalo: 0912345678\nNhà phố":                      "Nhà phố",
		"Vị trí: maps.app\n\n\nA\n\nB":                   "A\n\nB",
		"Xem www.abc.vn/x ngay\nFB: abc\nC":              "Xem  ngay\nC",
	} {
		if got := bidScrub(in); got != want {
			t.Errorf("bidScrub(%q) = %q, mong %q", in, got, want)
		}
	}
}

// Nhà thầu đăng ký -> Lark Sheet (BID_SHEET): xin token, chèn dòng 2 kế thừa định dạng dòng dưới, ghi A2:I2 có SĐT / email /
// Google map của khách (sheet nội bộ); thiếu BID_SHEET hoặc app thì không gọi Lark; Lark lỗi thì đăng ký vẫn ghi.
func TestNhaThauDangKySheet(t *testing.T) {
	var calls []string
	fail := false
	lk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization")+" "+string(b))
		if fail {
			_, _ = w.Write([]byte(`{"code":91402,"msg":"NOTEXIST"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"success","tenant_access_token":"t-zz","expire":7200}`))
	}))
	defer lk.Close()
	f := newFake()
	ctx, _ := ctxAs("admin", "ct-1")
	if _, err := f.InsertLead(ctx, omap.Of("ten_khach", "Mr. Hoàng Trường", "loai_cong_trinh", "Nhà phố", "sdt", "0912 345 678",
		"email", "kh@example.com", "hang_muc", []any{"Thiết kế nội thất"})); err != nil {
		t.Fatal(err)
	}
	setMoiThau(f, omap.Of("1", omap.Of("by", "An", "at", "2026-12-01T02:00:00Z")))
	f.settings["kdOptions"].Val("gia_tri").(*omap.Map).Set("geo", omap.Of("1", omap.Of("tinh", "Thanh Hóa", "map", " https://maps.app.goo.gl/zz ")))
	f.bid().dezon = "ct-1"
	mk := func(sheet, app string) *Service {
		s := New(Deps{Repo: f, Users: fakeUsers{}, UserFmt: fakeUsers{}, Access: legacyAccess{},
			Cfg: &config.Config{BidSyncKey: "k", BidSheet: sheet, LarkDomain: lk.URL, LarkAppID: app, LarkAppSecret: "s"}})
		s.goAI = func(fn func()) { fn() }
		s.now = func() time.Time { return time.Date(2026, 12, 4, 3, 5, 0, 0, time.UTC) }
		return s
	}
	body := omap.Of("name", "Công ty Minh Anh", "phone", "0987 654 321")
	for _, s := range []*Service{mk("", "cli_x"), mk("TOK!sh1", ""), mk("TOK", "cli_x")} {
		if _, err := s.RegisterBid(context.Background(), "k", 1, body); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) != 0 {
		t.Fatalf("chưa cấu hình đủ mà vẫn gọi Lark: %v", calls)
	}
	if _, err := mk("TOK!sh1", "cli_x").RegisterBid(context.Background(), "k", 1, body); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		`POST /open-apis/auth/v3/tenant_access_token/internal  {"app_id":"cli_x","app_secret":"s"}`,
		`POST /open-apis/sheets/v2/spreadsheets/TOK/insert_dimension_range Bearer t-zz {"dimension":{"sheetId":"sh1","majorDimension":"ROWS","startIndex":1,"endIndex":2},"inheritStyle":"AFTER"}`,
		`PUT /open-apis/sheets/v2/spreadsheets/TOK/values Bearer t-zz {"valueRange":{"range":"sh1!A2:I2","values":[[{"type":"formula","text":"=COUNTA(B:B)-ROW()+1"},` +
			`"04/12/2026 10:05","Công ty Minh Anh","0987654321",{"type":"url","text":"Nhà phố – Mr. Hoàng Trường","link":"https://bid.vuathau.com.vn/du-an/1-nha-pho-mr-hoang-truong/"},` +
			`"0912 345 678","kh@example.com","https://maps.app.goo.gl/zz","VT-TK-000001"]]}}`,
	}, "\n")
	if got := strings.Join(calls, "\n"); got != want {
		t.Errorf("gọi Lark:\n%s\nmong\n%s", got, want)
	}
	fail, calls = true, nil
	n := len(f.bid().regs)
	if _, err := mk("TOK!sh1", "cli_x").RegisterBid(context.Background(), "k", 1, body); err != nil || len(f.bid().regs) != n+1 || len(calls) != 1 {
		t.Errorf("Lark lỗi: %v, %d dòng, %d lần gọi", err, len(f.bid().regs)-n, len(calls))
	}
}
