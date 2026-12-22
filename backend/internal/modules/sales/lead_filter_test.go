package sales

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Phạm vi khách hàng (N25) áp lên các đường của chính khách hàng: danh sách, sửa, xoá, lịch sử chăm sóc.
func TestLeadFilter(t *testing.T) {
	s, f := scopeSvc(t) // 5 khách, id 1..5
	f.setScope(uStaff, 2, 4)
	f.setScope(uStaff2)
	staff := act(uStaff, "staff")

	ids := func(r any) []float64 {
		out := []float64{}
		for _, l := range r.(*omap.Map).Val("leads").([]any) {
			out = append(out, jsval.ToNumber(l.(*omap.Map).Val("id")))
		}
		return out
	}
	for _, c := range []struct {
		name string
		uid  string
		role string
		want int
	}{
		{"nhân viên bị giới hạn", uStaff, "staff", 2},
		{"phạm vi rỗng", uStaff2, "staff", 0},
		{"subadmin chưa giới hạn", uSub, "subadmin", 5},
		{"admin", uAdmin, "admin", 5},
	} {
		r, err := s.ListLeads(scopeCtx(), act(c.uid, c.role))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := ids(r); len(got) != c.want {
			t.Errorf("%s: %v, mong %d khách", c.name, got, c.want)
		}
	}
	if r, _ := s.ListLeads(scopeCtx(), staff); mustJSON(t, ids(r)) != `[2,4]` {
		t.Errorf("nhân viên thấy %v", ids(r))
	}

	// khách ngoài phạm vi: như không có (404), không ghi gì
	notFound := func(name string, err error) {
		t.Helper()
		if status(err) != 404 || err.Error() != "Không tìm thấy khách hàng" {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := s.UpdateLead(scopeCtx(), staff, 3, omap.Of("name", "Đổi"))
	notFound("sửa", err)
	if jsval.Str(f.leads[3].Val("ten_khach")) != "K" {
		t.Errorf("khách 3 bị sửa: %v", f.leads[3].Val("ten_khach"))
	}
	_, err = s.DeleteLead(scopeCtx(), staff, 3)
	notFound("xoá", err)
	if f.leads[3] == nil {
		t.Error("khách 3 bị xoá")
	}
	_, err = s.ListActivities(scopeCtx(), staff, 3)
	notFound("xem chăm sóc", err)
	_, err = s.AddActivity(scopeCtx(), staff, 3, omap.Of("type", "call", "title", "x"))
	notFound("ghi chăm sóc", err)
	if len(f.acts) != 0 {
		t.Errorf("ghi chăm sóc cho khách ngoài phạm vi: %d", len(f.acts))
	}

	// khách trong phạm vi: làm được như thường
	if _, err := s.UpdateLead(scopeCtx(), staff, 2, omap.Of("name", "Đổi")); err != nil {
		t.Errorf("sửa khách 2: %v", err)
	}
	if _, err := s.AddActivity(scopeCtx(), staff, 2, withNext(omap.Of("type", "call", "title", "x"))); err != nil {
		t.Errorf("ghi chăm sóc khách 2: %v", err)
	}
	if _, err := s.ListActivities(scopeCtx(), staff, 2); err != nil {
		t.Errorf("xem chăm sóc khách 2: %v", err)
	}
	if _, err := s.DeleteLead(scopeCtx(), staff, 4); err != nil || f.leads[4] != nil {
		t.Errorf("xoá khách 4: %v", err)
	}
	// admin không bị giới hạn
	if _, err := s.UpdateLead(scopeCtx(), act(uAdmin, "admin"), 3, omap.Of("name", "Admin sửa")); err != nil {
		t.Errorf("admin sửa khách 3: %v", err)
	}

	// tạo khách: vào phạm vi của người tạo, thấy ngay trong danh sách
	l, err := s.CreateLead(scopeCtx(), staff, omap.Of("name", "Mới"))
	if err != nil {
		t.Fatal(err)
	}
	id := jsval.ToNumber(l.(*omap.Map).Val("id"))
	if r, _ := s.ListLeads(scopeCtx(), staff); mustJSON(t, ids(r)) != mustJSON(t, []float64{2, id}) {
		t.Errorf("sau khi tạo khách %v: %v", id, ids(r))
	}
	if r, _ := s.ListLeads(scopeCtx(), act(uStaff2, "staff")); len(ids(r)) != 0 {
		t.Errorf("nhân viên khác thấy khách mới: %v", ids(r))
	}
}
