package sales

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// scopedRepo: kho giả + bảng phạm vi khách (N25) theo tài khoản; phương thức ở đây che bản của *fakeRepo (nếu có).
type scopedRepo struct {
	*fakeRepo
	scopes map[string]*omap.Map
}

func (r *scopedRepo) GetLeadScope(ctx context.Context, uid string) (*omap.Map, error) {
	return r.scopes[uid], nil
}
func (r *scopedRepo) SaveLeadScope(ctx context.Context, uid string, row *omap.Map) (*omap.Map, error) {
	out := row.Clone().Set("tai_khoan_id", uid)
	r.scopes[uid] = out
	return out, nil
}
func (r *scopedRepo) DeleteLeadScope(ctx context.Context, uid string) error {
	delete(r.scopes, uid)
	return nil
}
func (r *scopedRepo) AppendLeadScope(ctx context.Context, uid string, leadID int64, by, at string) error {
	if row := r.scopes[uid]; row != nil {
		ids, _ := row.Val("khach_hang_ids").([]any)
		row.Set("khach_hang_ids", append(append([]any{}, ids...), float64(leadID)))
	}
	return nil
}

// Phạm vi khách (N25): nhân viên chỉ thấy khách 1 -> điểm, lịch hẹn, task, hội thoại, phân tích AI, hỏi AI, gợi ý Live của
// khách 2 (đọc theo mã khách hoặc theo mã bản ghi con) đều 404 như khách không có; khách 1 vẫn dùng bình thường; admin thấy cả 2.
func TestChildFilterLeadScope(t *testing.T) {
	f := newFake()
	s, _ := recSvc(f, nil)
	s.access = legacyAccess{perms: "kinhdoanh"}
	repo := &scopedRepo{fakeRepo: f, scopes: map[string]*omap.Map{}}
	s.repo = repo
	ctx, admin := ctxAs("admin", "ct-1")
	_, staff := ctxAs("user", "ct-1")
	staff.UID = "u-staff"

	in := newLead(t, s, ctx, omap.Of("name", "Anh Ninh"))
	out := newLead(t, s, ctx, omap.Of("name", "Chị Hà"))
	child := func(lead float64) (appt, task, rec float64) {
		ap, err := s.AddAppointment(ctx, admin, lead, omap.Of("date", "2026-11-24", "title", "Gặp khách"))
		if err != nil {
			t.Fatal(err)
		}
		tk, err := s.AddTask(ctx, admin, lead, omap.Of("title", "Gửi báo giá"))
		if err != nil {
			t.Fatal(err)
		}
		rc, err := s.CreateRecording(ctx, admin, lead, RecordingUpload{Meta: withNext(omap.Of("kind", "call", "liveLines", liveOf("nv", "chào anh")))})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.GenerateInsights(ctx, admin, lead, omap.New()); err != nil {
			t.Fatal(err)
		}
		id := func(v any) float64 { return jsval.ToNumber(v.(*omap.Map).Val("id")) }
		return id(ap), id(tk), id(rc)
	}
	inAppt, inTask, inRec := child(in)
	outAppt, outTask, outRec := child(out)
	repo.scopes["u-staff"] = omap.Of("tai_khoan_id", "u-staff", "khach_hang_ids", []any{in})

	type call struct {
		name string
		fn   func(lead, appt, task, rec float64) error
	}
	e := func(_ any, err error) error { return err }
	cases := []call{
		{"GetScore", func(l, _, _, _ float64) error { return e(s.GetScore(ctx, staff, l)) }},
		{"SaveScore", func(l, _, _, _ float64) error { return e(s.SaveScore(ctx, staff, l, omap.Of("checks", omap.New()))) }},
		{"ListAppointments", func(l, _, _, _ float64) error { return e(s.ListAppointments(ctx, staff, l)) }},
		{"AddAppointment", func(l, _, _, _ float64) error {
			return e(s.AddAppointment(ctx, staff, l, omap.Of("date", "2026-11-25", "title", "Gặp lại")))
		}},
		{"UpdateAppointment", func(_, ap, _, _ float64) error {
			return e(s.UpdateAppointment(ctx, staff, ap, omap.Of("status", "done")))
		}},
		{"ListTasks", func(l, _, _, _ float64) error { return e(s.ListTasks(ctx, staff, l)) }},
		{"AddTask", func(l, _, _, _ float64) error { return e(s.AddTask(ctx, staff, l, omap.Of("title", "Gọi lại"))) }},
		{"UpdateTask", func(_, _, tk, _ float64) error { return e(s.UpdateTask(ctx, staff, tk, omap.Of("done", true))) }},
		{"ListRecordings", func(l, _, _, _ float64) error { return e(s.ListRecordings(ctx, staff, l)) }},
		{"CreateRecording", func(l, _, _, _ float64) error {
			return e(s.CreateRecording(ctx, staff, l, RecordingUpload{Meta: withNext(omap.Of("kind", "call", "liveLines", liveOf("nv", "alo")))}))
		}},
		{"UpdateRecording", func(_, _, _, rc float64) error {
			return e(s.UpdateRecording(ctx, staff, rc, omap.Of("lines", liveOf("nv", "chào chị"))))
		}},
		{"GetInsights", func(l, _, _, _ float64) error { return e(s.GetInsights(ctx, staff, l)) }},
		{"UpdateInsight", func(l, _, _, _ float64) error {
			return e(s.UpdateInsight(ctx, staff, l, omap.Of("content", omap.New())))
		}},
		{"GenerateInsights", func(l, _, _, _ float64) error { return e(s.GenerateInsights(ctx, staff, l, omap.New())) }},
		{"ChatInsight", func(l, _, _, _ float64) error { return e(s.ChatInsight(ctx, staff, l, chatBody("khách sao rồi?"))) }},
		{"LiveSuggest", func(l, _, _, _ float64) error {
			return e(s.LiveSuggest(ctx, staff, l, omap.Of("lines", []any{omap.Of("who", "kh", "t", "bao nhiêu tiền", "at", 3.0)})))
		}},
		{"ReprocessRecording", func(_, _, _, rc float64) error { return e(s.ReprocessRecording(ctx, staff, rc)) }},
		{"DeleteAppointment", func(_, ap, _, _ float64) error { return e(s.DeleteAppointment(ctx, staff, ap)) }},
		{"DeleteTask", func(_, _, tk, _ float64) error { return e(s.DeleteTask(ctx, staff, tk)) }},
		{"DeleteRecording", func(_, _, _, rc float64) error { return e(s.DeleteRecording(ctx, staff, rc)) }},
	}
	// đọc theo mã bản ghi con: báo như bản ghi con không có (không lộ là khách bị ẩn); theo mã khách: như khách không có
	childMsg := map[string]string{
		"UpdateAppointment": "Không tìm thấy lịch hẹn", "DeleteAppointment": "Không tìm thấy lịch hẹn",
		"UpdateTask": "Không tìm thấy task", "DeleteTask": "Không tìm thấy task",
		"UpdateRecording": "Không tìm thấy hội thoại", "ReprocessRecording": "Không tìm thấy hội thoại", "DeleteRecording": "Không tìm thấy hội thoại",
	}
	for _, c := range cases {
		err := c.fn(out, outAppt, outTask, outRec)
		want := "Không tìm thấy khách hàng"
		if m, ok := childMsg[c.name]; ok {
			want = m
			// cùng lỗi với mã bản ghi con không tồn tại
			if miss := c.fn(out, 9999, 9999, 9999); status(miss) != 404 || miss.Error() != want {
				t.Errorf("%s mã không tồn tại: %v, mong 404 %q", c.name, miss, want)
			}
		}
		if status(err) != 404 || err.Error() != want {
			t.Errorf("%s khách ngoài phạm vi: %v, mong 404 %q", c.name, err, want)
		}
	}
	// khách trong phạm vi: không bị chặn vì phạm vi (lỗi khác 404 như thiếu AI / dữ liệu sai vẫn có thể có)
	for _, c := range cases {
		if err := c.fn(in, inAppt, inTask, inRec); status(err) == 404 {
			t.Errorf("%s khách trong phạm vi bị 404: %v", c.name, err)
		}
	}
	// bản ghi con của khách ngoài phạm vi vẫn còn (không bị xoá), admin vẫn thấy
	if g, err := s.ListAppointments(ctx, admin, out); err != nil || len(g.(*omap.Map).Val("appointments").([]any)) != 1 {
		t.Errorf("admin xem lịch hẹn khách 2: %v %v", js(g), err)
	}
	if g, err := s.ListTasks(ctx, admin, out); err != nil || len(g.(*omap.Map).Val("tasks").([]any)) != 1 {
		t.Errorf("admin xem task khách 2: %v %v", js(g), err)
	}
	if g, err := s.ListRecordings(ctx, admin, out); err != nil || len(g.(*omap.Map).Val("recordings").([]any)) != 1 {
		t.Errorf("admin xem hội thoại khách 2: %v %v", js(g), err)
	}
	if g, err := s.GetInsights(ctx, admin, out); err != nil || g.(*omap.Map).Val("insight") == nil {
		t.Errorf("admin xem phân tích khách 2: %v %v", js(g), err)
	}

	// bỏ giới hạn -> thấy lại khách 2
	delete(repo.scopes, "u-staff")
	if _, err := s.ListTasks(ctx, staff, out); err != nil {
		t.Errorf("bỏ giới hạn vẫn bị chặn: %v", err)
	}
	// phạm vi rỗng -> không thấy khách nào
	repo.scopes["u-staff"] = omap.Of("tai_khoan_id", "u-staff", "khach_hang_ids", []any{})
	if _, err := s.GetScore(ctx, staff, in); status(err) != 404 {
		t.Errorf("phạm vi rỗng phải 404: %v", err)
	}
}
