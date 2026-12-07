package sales

import (
	"context"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// demVisLines: visLines đếm số lần gọi VisibleLines.
type demVisLines struct {
	visLines
	n *int
}

func (d demVisLines) VisibleLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error) {
	*d.n++
	return d.visLines.VisibleLines(ctx, a, lines)
}

// Danh sách khách: quyền theo người tạo / nhà cung cấp xét bằng 1 lần VisibleLines cho mọi dự án (không N lần dựng chỉ mục danh mục
// + thư viện công tác); kết quả từng khách giữ đúng như xét riêng.
func TestListLeadsVisibleLinesMotLan(t *testing.T) {
	ctx, a := ctxAs("user", "ct-1")
	lines := fakeLines{
		"DA-1": {omap.Of("lineId", "1", "maSP", "B-1", "thanhTienBan", 1000.0, "thanhTienVon", 600.0),
			omap.Of("lineId", "2", "maSP", "A-1", "thanhTienBan", 500.0, "thanhTienVon", 300.0)},
		"DA-2": {omap.Of("lineId", "3", "maSP", "A-1", "thanhTienBan", 500.0, "thanhTienVon", 300.0)},
		"DA-3": {omap.Of("lineId", "4", "maSP", "A-1", "thanhTienBan", 700.0, "thanhTienVon", 100.0),
			omap.Of("lineId", "5", "maSP", "B-1", "thanhTienBan", 10.0, "thanhTienVon", 1.0)},
	}
	n := 0
	s := newSvc(newFake(), "")
	s.lines, s.access, s.projects = demVisLines{visLines{lines}, &n}, ownerAccess{}, fakeProjects{"DA-1": true, "DA-2": true, "DA-3": true, "DA-4": true}
	_, adm := ctxAs("admin", "ct-1")
	for _, da := range []string{"DA-1", "DA-2", "DA-3", "DA-4", "DA-2"} {
		if _, err := s.CreateLead(ctx, adm, omap.Of("name", "K "+da, "maDA", da)); err != nil {
			t.Fatal(err)
		}
	}
	n = 0
	r, err := s.ListLeads(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("VisibleLines gọi %d lần, muốn 1", n)
	}
	want := map[string]string{
		"DA-1": `{"ban":0,"von":0,"soDong":2,"an":true}`,
		"DA-2": `{"ban":500,"von":300,"soDong":1}`,
		"DA-3": `{"ban":0,"von":0,"soDong":2,"an":true}`,
		"DA-4": `{"ban":0,"von":0,"soDong":0}`,
	}
	for _, x := range r.(*omap.Map).Val("leads").([]any) {
		l := x.(*omap.Map)
		da := strings.TrimPrefix(l.Val("name").(string), "K ")
		if got := mustJSON(t, l.Val("quote")); got != want[da] {
			t.Errorf("%s: %s, muốn %s", da, got, want[da])
		}
	}
}

// Phân tích AI do người khác lập (prompt có tổng bán theo quyền người lập) không trả cho người xem không thấy tổng đó: GET trả
// null, thời gian chờ không trả lại bản đó, sửa -> 404. Dự án không có dòng bị ẩn (tổng như nhau) thì vẫn thấy.
func TestInsightNguoiKhacLapTheoChu(t *testing.T) {
	ctx, adm := ctxAs("admin", "ct-1")
	nv := &actor.Actor{UID: "u-2", U: "nv", R: "admin", CT: "ct-1"}
	lines := fakeLines{
		"DA-1": {omap.Of("lineId", "1", "maSP", "B-1", "thanhTienBan", 1234567.0, "thanhTienVon", 600.0)},
		"DA-2": {omap.Of("lineId", "2", "maSP", "A-1", "thanhTienBan", 7654321.0, "thanhTienVon", 300.0)},
	}
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	s.lines, s.access, s.projects = visLines{lines}, ownerAccess{none: true}, fakeProjects{"DA-1": true, "DA-2": true}
	cur := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return cur }
	id1 := newLead(t, s, ctx, omap.Of("name", "K1", "maDA", "DA-1"))
	id2 := newLead(t, s, ctx, omap.Of("name", "K2", "maDA", "DA-2"))
	for _, id := range []float64{id1, id2} {
		if _, err := s.GenerateInsights(ctx, adm, id, omap.New()); err != nil {
			t.Fatal(err)
		}
	}
	if gt := f.insights[0].Val("noi_dung").(*omap.Map).Val(insightGiaTri); gt != 1234567.0 {
		t.Fatalf("phải ghi tổng bán đã đưa vào prompt: %v", gt)
	}
	get := func(a *actor.Actor, id float64) any {
		t.Helper()
		r, err := s.GetInsights(ctx, a, id)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map).Val("insight")
	}
	s.access = ownerAccess{} // nhân viên: dòng B-1 bị ẩn theo người tạo
	if get(nv, id1) != nil {
		t.Error("bản của admin có tổng bán dự án bị ẩn: không được trả cho nhân viên")
	}
	if get(nv, id2) == nil {
		t.Error("dự án không có dòng bị ẩn: nhân viên vẫn thấy bản phân tích")
	}
	if _, err := s.UpdateInsight(ctx, nv, id1, omap.Of("content", omap.Of("actions", omap.Of("main", omap.Of("title", "x"))))); status(err) != 404 {
		t.Errorf("sửa bản không được thấy: muốn 404, được %v", err)
	}
	// thời gian chờ: không trả lại bản của admin, lập bản mới theo quyền nhân viên (không có tổng bán)
	cur = cur.Add(10 * time.Second)
	r, err := s.GenerateInsights(ctx, nv, id1, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.insights) != 3 || r.(*omap.Map).Val("insight") == nil {
		t.Fatalf("phải lập bản mới: %d dòng", len(f.insights))
	}
	if gt := f.insights[2].Val("noi_dung").(*omap.Map).Val(insightGiaTri); gt != 0.0 {
		t.Errorf("bản của nhân viên không có tổng bán: %v", gt)
	}
	if get(nv, id1) == nil {
		t.Error("bản do chính nhân viên lập phải thấy")
	}
	// admin (không luật) thấy mọi bản
	s.access = ownerAccess{none: true}
	if get(adm, id1) == nil {
		t.Error("admin phải thấy")
	}
	// bản cũ chưa ghi tổng (trước bản sửa) của người khác, tổng của người xem đang bị ẩn: không trả
	s.access = ownerAccess{}
	f.insights = append(f.insights, omap.Of("id", 99.0, "khach_hang_id", id1, "noi_dung", omap.Of("actions", omap.Of("main", omap.Of("title", "cũ"))),
		"nguoi_tao", "u-1", "ngay_tao", cur.Add(time.Hour).Format(time.RFC3339Nano)))
	if get(nv, id1) != nil {
		t.Error("bản cũ không ghi tổng, tổng của người xem bị ẩn: không được trả")
	}
}
