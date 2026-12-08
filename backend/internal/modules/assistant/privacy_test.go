package assistant

// Kiểm chung cho MỌI công cụ trong danh bạ (công cụ mới tự được kiểm): không có quyền tab thì không đọc gì; dự án không thấy
// (công ty khác / mã lạ) thì không đọc dữ liệu con; chữ tự do không mang SĐT / email / số tài khoản sang Gemini.

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// pvArgs: đủ mọi tham số các công cụ dùng (công cụ bỏ qua khoá lạ).
func pvArgs(code string) map[string]any {
	return map[string]any{"projectCode": code, "code": "DH-1", "ma": "DEN-01", "id": "7", "q": "a", "ver": 1.0, "tab": "boc",
		"hangMuc": "3.2", "nhom": "3.2", "lichSu": 5.0}
}

// pvRec: ghi mã dự án mà các nguồn đọc dữ liệu con của dự án nhận được.
type pvRec struct {
	*fakeView
	d    *fakeData
	seen []string
}

func (r *pvRec) note(name string, maDA any) { r.seen = append(r.seen, name+"="+keyOf(maDA)) }

func (r *pvRec) GetLinesFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	r.note("GetLinesFor", maDA)
	return r.d.GetLinesFor(ctx, a, maDA)
}
func (r *pvRec) GetProjDataFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	r.note("GetProjDataFor", maDA)
	return r.fakeView.GetProjDataFor(ctx, a, maDA)
}
func (r *pvRec) ListProjectEditRequests(ctx context.Context, a *actor.Actor, maDA any, status any) (*omap.Map, error) {
	r.note("ListProjectEditRequests", maDA)
	return r.fakeView.ListProjectEditRequests(ctx, a, maDA, status)
}
func (r *pvRec) GetCoverOrInitFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	r.note("GetCoverOrInitFor", maDA)
	return r.fakeView.GetCoverOrInitFor(ctx, a, maDA)
}
func (r *pvRec) PurchaseOrdersFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	r.note("PurchaseOrdersFor", maDA)
	return r.fakeView.PurchaseOrdersFor(ctx, a, maDA)
}
func (r *pvRec) ProposalsFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	r.note("ProposalsFor", maDA)
	return r.fakeView.ProposalsFor(ctx, a, maDA)
}

// Danh bạ: mọi công cụ đọc dữ liệu phải khai Tabs (cổng chung kiểm quyền tab trước khi chạy); qsHelp chỉ là chữ cố định.
func TestPrivacyEveryToolHasTabs(t *testing.T) {
	for _, sp := range specs() {
		if len(sp.Tabs) == 0 && sp.Name != "qsHelp" {
			t.Errorf("công cụ %s không khai Tabs: cổng chung không kiểm quyền tab", sp.Name)
		}
	}
}

// Không có quyền QS (mọi tab): mọi công cụ trả {"error"} và không gọi nguồn đọc nào.
func TestPrivacyNoTabNoRead(t *testing.T) {
	for _, sp := range specs() {
		d := newData()
		v := &fakeView{}
		s := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"": true}}, d, v)
		got := runView(s, nil, "", "DA-1", sp.Name, pvArgs("DA-1"))
		if !strings.HasPrefix(got, `{"error":`) {
			t.Errorf("%s: không có quyền mà vẫn có kết quả: %s", sp.Name, got)
		}
		if d.reads != 0 || len(v.calls) != 0 {
			t.Errorf("%s: không có quyền mà vẫn đọc (%d lần, %v)", sp.Name, d.reads, v.calls)
		}
	}
}

// Dự án không thấy (công ty khác / mã lạ; ProjectReader lọc công ty): không công cụ nào đọc dòng / dữ liệu phụ / tờ bìa / đơn
// mua hàng / phiếu yêu cầu của mã đó, kể cả khi mã là dự án đang mở.
func TestPrivacyUnknownProjectNoChildRead(t *testing.T) {
	for _, sp := range specs() {
		d := newData()
		r := &pvRec{fakeView: &fakeView{}, d: d}
		s := newSvcView(nil, &fakeAccess{}, d, r.fakeView)
		s.lines, s.projData, s.editReqs, s.cover, s.purchases = r, r, r, r, r
		for _, maDA := range []string{"DA-ZZ", ""} {
			got := runView(s, nil, "", maDA, sp.Name, pvArgs("DA-ZZ"))
			if strings.HasPrefix(got, "ERR:") {
				t.Errorf("%s: %s", sp.Name, got)
			}
		}
		for _, x := range r.seen {
			if strings.HasSuffix(x, "=DA-ZZ") {
				t.Errorf("%s: đọc dữ liệu con của dự án không thấy: %s", sp.Name, x)
			}
		}
	}
	// đối chứng: dự án có thật thì bộ ghi nhận được lệnh đọc
	d := newData()
	r := &pvRec{fakeView: &fakeView{}, d: d}
	s := newSvcView(nil, &fakeAccess{}, d, r.fakeView)
	s.lines, s.projData, s.editReqs, s.cover, s.purchases = r, r, r, r, r
	for _, name := range []string{"lineSummary", "purchaseOrders", "getQuote"} {
		runView(s, nil, "", "DA-1", name, map[string]any{"projectCode": "DA-1"})
	}
	if g := strings.Join(r.seen, ","); !strings.Contains(g, "GetLinesFor=DA-1") || !strings.Contains(g, "PurchaseOrdersFor=DA-1") ||
		!strings.Contains(g, "GetCoverOrInitFor=DA-1") {
		t.Errorf("đối chứng không ghi nhận lệnh đọc: %s", g)
	}
}

// Chữ tự do (ghi chú dự án / dòng / công tác) không mang SĐT, email, số tài khoản, MST sang Gemini; số tiền giữ nguyên.
// Khoá liên hệ / bí mật lồng sâu (kể cả map thường, []*omap.Map) bị bỏ.
func TestPrivacyFreeTextToGemini(t *testing.T) {
	d := newData()
	p := d.projects[0].(*omap.Map)
	p.Set("ghiChu", "Gọi anh Bình 0909 123 456 hoặc +84 912.345.678, mail binh.nguyen@cong-ty.vn; STK 19035678901234; giá 12.000.000 đ")
	d.lines["DA-1"][0].(*omap.Map).Set("ghiChu", "SĐT:0912345678 MST 0312345678-001")
	d.works[0].(*omap.Map).Set("gc", "liên hệ 028.3812.3456")
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("getProject", map[string]any{"projectCode": "DA-1"}), call("lineSummary", map[string]any{"projectCode": "DA-1"}),
			call("searchWorkItems", map[string]any{"q": "tường"})),
		say("xong"),
	}}
	s := newSvcView(ai, &fakeAccess{}, d, nil)
	if _, err := s.Chat(ctxCo(), staff, omap.Of("projectCode", "DA-1", "messages", []any{omap.Of("role", "user", "text", "hỏi")})); err != nil {
		t.Fatal(err)
	}
	h := ai.allHist() + strings.Join(ai.system, "\n")
	for _, bad := range []string{"0909 123 456", "912.345.678", "binh.nguyen@cong-ty.vn", "19035678901234", "0912345678", "0312345678",
		"3812.3456", "0909000111", "12 Lê Lợi", "http://bi-mat"} {
		if strings.Contains(h, bad) {
			t.Errorf("lộ %q:\n%s", bad, h)
		}
	}
	for _, want := range []string{"Gọi anh Bình (đã ẩn số) hoặc (đã ẩn số), mail (đã ẩn email); STK (đã ẩn số); giá 12.000.000 đ",
		"SĐT:(đã ẩn số) MST (đã ẩn số)-001", "liên hệ (đã ẩn số)"} {
		if !strings.Contains(h, want) {
			t.Errorf("thiếu %q:\n%s", want, h)
		}
	}

	in := omap.Of("a", map[string]any{"sdtKhach": "1", "soTaiKhoan": "2", "tenNganHang": "3", "nguoiDaiDien": "4", "aiPrompt": "5",
		"ok": "6"}, "b", []*omap.Map{omap.Of("hotline", "7", "phoneNumber", "8", "ghiChu", "x@y.vn", "ten", "9")})
	if g, _ := omap.MarshalString(scrub(in)); g != `{"a":{"ok":"6"},"b":[{"ghiChu":"(đã ẩn email)","ten":"9"}]}` {
		t.Errorf("scrub: %s", g)
	}
}

// Ẩn nhóm von: không công cụ chung nào trả cặp giá bán + lãi (suy ra vốn); số bị ẩn là chuỗi "bị ẩn theo quyền".
func TestPrivacyLineSummaryHiddenTotals(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{hidden: map[string]bool{"von": true}}, newData(), nil)
	got := runView(s, nil, "boc", "DA-1", "lineSummary", map[string]any{"projectCode": "DA-1"})
	if !strings.Contains(got, `"tongTienBan":6000000,"tongVon":"bị ẩn theo quyền","loiNhuan":"bị ẩn theo quyền"`) {
		t.Errorf("tổng khi ẩn von: %s", got)
	}
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"boc/thanhTien": true}}, newData(), nil)
	got = runView(s, nil, "boc", "DA-1", "lineSummary", map[string]any{"projectCode": "DA-1"})
	if !strings.Contains(got, `"tongTienBan":"bị ẩn theo quyền","tongVon":2333331,"loiNhuan":"bị ẩn theo quyền"`) {
		t.Errorf("tổng khi bỏ thanhTien: %s", got)
	}
}
