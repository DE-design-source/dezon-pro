package sales

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// H1/N62: bước tiếp theo + hạn chót; mốc giờ của newSvc = 2026-10-28 20:00 UTC (03:00 ngày 29/10 giờ VN).
const (
	testNextDue = "2026-12-10T09:00:00+07:00"
	testNextAt  = "2026-12-10T02:00:00Z"
)

func withNext(m *omap.Map) *omap.Map {
	return m.Set("nextStep", "Gọi lại").Set("nextDueAt", testNextDue)
}

func errCode(err error) string {
	_, c := apperr.Status(err)
	return c
}

func TestAddActivityNextStepRules(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	id := newLead(t, s, ctx, omap.Of("name", "Anh Ninh", "stage", "tu-van"))
	bad := []struct {
		name string
		body *omap.Map
		msg  string
	}{
		{"thiếu bước", omap.Of("type", "call", "title", "Gọi"), "Vui lòng chọn hoặc nhập bước tiếp theo"},
		{"chỉ có bước", omap.Of("type", "call", "title", "Gọi", "nextStep", "Gọi lại"), "Hạn chót bước tiếp theo không hợp lệ"},
		{"hạn sai định dạng", omap.Of("type", "call", "title", "Gọi", "nextStep", "Gọi lại", "nextDueAt", "22/11/2026 09:00"), "Hạn chót bước tiếp theo không hợp lệ"},
		{"hạn quá khứ", omap.Of("type", "call", "title", "Gọi", "nextStep", "Gọi lại", "nextDueAt", "2026-10-28T19:00:00Z"), "Hạn chót phải sau thời điểm hiện tại"},
		{"hạn bằng hiện tại", omap.Of("type", "call", "title", "Gọi", "nextStep", "Gọi lại", "nextDueAt", "2026-10-29T03:00:00+07:00"), "Hạn chót phải sau thời điểm hiện tại"},
		{"quá 200 ký tự", omap.Of("type", "call", "title", "Gọi", "nextStep", strings.Repeat("a", 201), "nextDueAt", testNextDue), "Bước tiếp theo tối đa 200 ký tự"},
		{"client cũ thiếu việc", omap.Of("type", "call", "title", "Gọi", "next", "2026-10-30"), "Vui lòng chọn hoặc nhập bước tiếp theo"},
	}
	for _, c := range bad {
		if _, err := s.AddActivity(ctx, a, id, c.body); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%s: %v (mong 400 %q)", c.name, err, c.msg)
		}
	}
	if len(f.acts) != 0 {
		t.Fatalf("dữ liệu sai vẫn ghi %d dòng", len(f.acts))
	}

	// Giờ VN không kèm múi giờ -> hiểu là +07:00; lưu + trả UTC + giữ 2 cột cũ.
	r, err := s.AddActivity(ctx, a, id, omap.Of("type", "call", "title", "Gọi lại khách", "content", "Trao đổi phương án",
		"nextStep", "Gửi phương án 3D", "nextDueAt", "2026-10-30T09:00"))
	if err != nil {
		t.Fatal(err)
	}
	m := r.(*omap.Map)
	if m.Val("nextStep") != "Gửi phương án 3D" || m.Val("nextDueAt") != "2026-10-30T02:00:00Z" ||
		m.Val("next") != "2026-10-30" || m.Val("nextNote") != "Gửi phương án 3D" {
		t.Errorf("kết quả: %s", mustJSON(t, m))
	}
	row := f.acts[0]
	if row.Val("buoc_tiep") != "Gửi phương án 3D" || row.Val("hen_tiep") != "2026-10-30" || row.Val("ghi_chu_hen") != "Gửi phương án 3D" {
		t.Errorf("dòng lưu: %s", mustJSON(t, row))
	}
	if due, ok := activityDueAt(row); !ok || due.UTC().Format("2006-01-02T15:04:05Z") != "2026-10-30T02:00:00Z" {
		t.Errorf("hạn lưu: %v %v", due, ok)
	}
	// RFC3339 kèm múi giờ
	r, err = s.AddActivity(ctx, a, id, omap.Of("type", "call", "title", "Gọi", "nextStep", "  Gửi báo giá  ", "nextDueAt", "2026-10-31T14:30:00+07:00"))
	if err != nil {
		t.Fatal(err)
	}
	if m = r.(*omap.Map); m.Val("nextStep") != "Gửi báo giá" || m.Val("nextDueAt") != "2026-10-31T07:30:00Z" || m.Val("next") != "2026-10-31" {
		t.Errorf("RFC3339: %s", mustJSON(t, m))
	}
	// Client cũ gửi next + nextNote -> map nextDueAt = 09:00 VN ngày đó
	r, err = s.AddActivity(ctx, a, id, omap.Of("type", "call", "title", "Gọi cũ", "next", "2026-10-30", "nextNote", "Rà soát lại"))
	if err != nil {
		t.Fatal(err)
	}
	if m = r.(*omap.Map); m.Val("nextStep") != "Rà soát lại" || m.Val("nextDueAt") != "2026-10-30T02:00:00Z" ||
		m.Val("next") != "2026-10-30" || m.Val("nextNote") != "Rà soát lại" {
		t.Errorf("client cũ: %s", mustJSON(t, m))
	}

	// Giai đoạn kết thúc: miễn bắt buộc, không có thì để rỗng.
	for _, st := range []string{"khong-tham-gia", "truot-thau", "spam"} {
		lid := newLead(t, s, ctx, omap.Of("name", "Kết thúc "+st, "stage", st))
		r, err := s.AddActivity(ctx, a, lid, omap.Of("type", "call", "title", "Gọi"))
		if err != nil {
			t.Errorf("%s miễn bắt buộc: %v", st, err)
			continue
		}
		if m = r.(*omap.Map); m.Val("nextStep") != "" || m.Val("nextDueAt") != nil {
			t.Errorf("%s phải rỗng bước tiếp theo: %s", st, mustJSON(t, m))
		}
		// Có gửi thì vẫn kiểm định dạng / lưu bình thường
		if _, err := s.AddActivity(ctx, a, lid, omap.Of("type", "call", "title", "Gọi", "nextStep", "Chăm sóc sau", "nextDueAt", testNextDue)); err != nil {
			t.Errorf("%s có bước tiếp theo: %v", st, err)
		}
	}

	// Log / ghi chú hệ thống tự sinh: miễn trên khách đang hoạt động.
	for _, body := range []*omap.Map{
		omap.Of("type", "call", "title", "Tự động", "by", "Hệ thống"),
		omap.Of("type", "note", "title", "Chuyển giai đoạn: Tư vấn"),
		omap.Of("type", "note", "title", "Phân công nhân sự KD"),
		omap.Of("type", "note", "title", "Yêu cầu nhân sự KD phụ trách", "by", "an"),
		omap.Of("type", "note", "title", "Khách liên hệ lại - nguồn Facebook", "by", "an"),
	} {
		if _, err := s.AddActivity(ctx, a, id, body); err != nil {
			t.Errorf("log tự sinh %q phải được lưu: %v", jsval.Str(body.Val("title")), err)
		}
	}

	// Quyền: thiếu quyền Thêm -> 403 trước khi kiểm dữ liệu; khách ngoài phạm vi N25 -> 404.
	noPerm := newSvc(f, "boc")
	uctx, ua := ctxAs("user", "ct-1")
	if _, err := noPerm.AddActivity(uctx, ua, id, omap.Of("type", "call", "title", "x")); status(err) != 403 {
		t.Errorf("thiếu quyền phải 403: %v", err)
	}
	other := newLead(t, s, ctx, omap.Of("name", "Ngoài phạm vi", "stage", "tu-van"))
	f.setScope("u-staff", id)
	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	if _, err := s.AddActivity(scopeCtx(), staff, other, withNext(omap.Of("type", "call", "title", "x"))); status(err) != 404 {
		t.Errorf("khách ngoài phạm vi phải 404: %v", err)
	}
	if _, err := s.AddActivity(scopeCtx(), staff, id, withNext(omap.Of("type", "call", "title", "x"))); err != nil {
		t.Errorf("khách trong phạm vi: %v", err)
	}
}

func TestLegacyActivityFallback(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")
	id := newLead(t, s, ctx, omap.Of("name", "Cũ"))
	f.acts = append(f.acts,
		omap.Of("id", 91.0, "khach_hang_id", id, "ngay", "2026-10-20", "loai", "call", "tieu_de", "Gọi cũ", "noi_dung", "", "ket_qua", "",
			"hen_tiep", "2026-10-27", "ghi_chu_hen", "Gửi báo giá", "nguoi_viet", "an", "ngay_tao", "2026-10-20T01:00:00Z"),
		omap.Of("id", 92.0, "khach_hang_id", id, "ngay", "2026-10-21", "loai", "note", "tieu_de", "Ghi chú", "noi_dung", "", "ket_qua", "",
			"hen_tiep", nil, "ghi_chu_hen", "", "nguoi_viet", "an", "ngay_tao", "2026-10-21T01:00:00Z"),
	)
	r, err := s.ListActivities(ctx, a, id)
	if err != nil {
		t.Fatal(err)
	}
	list := r.([]any)
	if len(list) != 2 {
		t.Fatalf("danh sách: %v", r)
	}
	m := list[0].(*omap.Map)
	if m.Val("nextStep") != "Gửi báo giá" || m.Val("nextDueAt") != "2026-10-27T02:00:00Z" ||
		m.Val("next") != "2026-10-27" || m.Val("nextNote") != "Gửi báo giá" {
		t.Errorf("dòng cũ: %s", mustJSON(t, m))
	}
	if m = list[1].(*omap.Map); m.Val("nextStep") != "" || m.Val("nextDueAt") != nil || m.Val("next") != "" {
		t.Errorf("dòng cũ không hẹn: %s", mustJSON(t, m))
	}
}

func TestNextStepSummaryAndBoard(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, admin := ctxAs("admin", "ct-1")
	mkLead := func(name, stage string) float64 {
		return newLead(t, s, ctx, omap.Of("name", name, "stage", stage))
	}
	// Quá hạn 2 ngày (due 27/10 09:00 VN, hiện tại 29/10 03:00 VN) - ghi thẳng dữ liệu cũ đã lưu từ trước
	overdue := mkLead("Anh Quá Hạn", "tu-van")
	if _, err := f.InsertActivity(ctx, omap.Of("khach_hang_id", overdue, "ngay", "2026-10-25", "loai", "call", "tieu_de", "Gọi", "noi_dung", "",
		"ket_qua", "", "hen_tiep", "2026-10-27", "ghi_chu_hen", "Gửi phương án 3D", "buoc_tiep", "Gửi phương án 3D",
		"han_buoc_tiep", "2026-10-27T02:00:00Z", "nguoi_viet", "an", "nguoi_tao", "u-1")); err != nil {
		t.Fatal(err)
	}
	missing := mkLead("Chị Chờ", "bao-gia")
	appt := mkLead("Anh Hẹn", "tu-van")
	if _, err := s.AddAppointment(ctx, admin, appt, omap.Of("date", "2026-10-30", "start", "09:00", "title", "Gặp khách")); err != nil {
		t.Fatal(err)
	}
	terminal := mkLead("Anh Spam", "spam")
	noDueTask := mkLead("Chị Task Không Hạn", "tu-van")
	if _, err := s.AddTask(ctx, admin, noDueTask, omap.Of("title", "Chuẩn bị hồ sơ")); err != nil {
		t.Fatal(err)
	}
	overdueTask := mkLead("Anh Task Trễ", "tu-van")
	if _, err := s.AddTask(ctx, admin, overdueTask, omap.Of("title", "Gửi khái toán", "dueDate", "2026-10-25")); err != nil {
		t.Fatal(err)
	}
	fiveStar := mkLead("Chị 5 Sao", "tiep-can")
	futureAct := mkLead("Anh Bước Tới", "tu-van")
	if _, err := s.AddActivity(ctx, admin, futureAct, omap.Of("type", "call", "title", "Gọi", "nextStep", "Gọi lại", "nextDueAt", "2026-10-30T08:00:00+07:00")); err != nil {
		t.Fatal(err)
	}
	// kdOptions: tên dự án + số sao (ưu tiên khách 5 sao ở nhóm chưa có việc tiếp theo)
	f.settings = map[string]*omap.Map{"kdOptions": omap.Of("khoa", "kdOptions", "gia_tri", omap.Of(
		"projName", omap.Of(jsval.Str(missing), "Nhà phố Biên Hòa", jsval.Str(overdueTask), "Dự án Q"),
		"rating", omap.Of(jsval.Str(fiveStar), 5.0, jsval.Str(missing), 2.0, jsval.Str(overdueTask), 4.0),
	))}

	sum := func(id float64) *omap.Map {
		t.Helper()
		r, err := s.NextStepSummary(ctx, admin, id)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map)
	}
	if m := sum(overdue); m.Val("required") != true || m.Val("status") != "overdue" || m.Val("nextStep") != "Gửi phương án 3D" ||
		m.Val("nextDueAt") != "2026-10-27T02:00:00Z" || m.Val("overdueDays") != 2 || m.Val("source") != "activity" {
		t.Errorf("quá hạn: %s", mustJSON(t, m))
	}
	if m := sum(missing); m.Val("required") != true || m.Val("status") != "missing" || m.Val("nextStep") != "" || m.Val("nextDueAt") != nil || m.Val("overdueDays") != 0 {
		t.Errorf("chưa có việc: %s", mustJSON(t, m))
	}
	if m := sum(appt); m.Val("status") != "ok" || m.Val("nextStep") != "Gặp khách" || m.Val("nextDueAt") != "2026-10-30T02:00:00Z" || m.Val("source") != "appointment" {
		t.Errorf("lịch hẹn: %s", mustJSON(t, m))
	}
	if m := sum(terminal); m.Val("required") != false || m.Val("status") != "missing" {
		t.Errorf("giai đoạn kết thúc: %s", mustJSON(t, m))
	}
	if m := sum(noDueTask); m.Val("status") != "ok" || m.Val("source") != "task" || m.Val("nextStep") != "Chuẩn bị hồ sơ" || m.Val("nextDueAt") != nil {
		t.Errorf("task không hạn: %s", mustJSON(t, m))
	}
	if m := sum(overdueTask); m.Val("status") != "overdue" || m.Val("source") != "task" || m.Val("overdueDays") != 4 || m.Val("nextDueAt") != "2026-10-25T02:00:00Z" {
		t.Errorf("task quá hạn: %s", mustJSON(t, m))
	}
	if m := sum(futureAct); m.Val("status") != "ok" || m.Val("source") != "activity" || m.Val("nextStep") != "Gọi lại" || m.Val("nextDueAt") != "2026-10-30T01:00:00Z" {
		t.Errorf("bước tiếp theo tương lai: %s", mustJSON(t, m))
	}

	board := func(filter string, limit, offset int) *omap.Map {
		t.Helper()
		r, err := s.ListNextStepBoard(ctx, admin, filter, limit, offset)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map)
	}
	b := board("waiting", 20, 0)
	if sm := b.Val("summary").(*omap.Map); sm.Val("overdue") != 2 || sm.Val("missing") != 2 {
		t.Errorf("summary: %s", mustJSON(t, b))
	}
	items := b.Val("items").([]any)
	if len(items) != 4 {
		t.Fatalf("items: %s", mustJSON(t, b))
	}
	ids := func(xs []any) []float64 {
		out := []float64{}
		for _, x := range xs {
			out = append(out, jsval.ToNumber(x.(*omap.Map).Val("leadId")))
		}
		return out
	}
	want := []float64{overdueTask, overdue, fiveStar, missing} // quá hạn lâu nhất trước; 5 sao trước ở nhóm chưa có việc
	got := ids(items)
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("thứ tự: %v, mong %v", got, want)
	}
	first := items[0].(*omap.Map)
	if strings.Join(first.Keys(), ",") != "leadId,name,projectName,stage,stageLabel,nextStep,nextDueAt,overdueDays,status" {
		t.Errorf("khoá item: %v", first.Keys())
	}
	if first.Val("status") != "overdue" || first.Val("nextStep") != "Gửi khái toán" || first.Val("projectName") != "Dự án Q" ||
		first.Val("stageLabel") != "Tư vấn (Concept)" || first.Val("overdueDays") != 4 {
		t.Errorf("item quá hạn: %s", mustJSON(t, first))
	}
	if it := items[2].(*omap.Map); it.Val("leadId") != fiveStar || it.Val("status") != "missing" || it.Val("nextStep") != "" || it.Val("nextDueAt") != nil || it.Val("overdueDays") != 0 {
		t.Errorf("item 5 sao: %s", mustJSON(t, it))
	}
	if it := items[3].(*omap.Map); it.Val("leadId") != missing || it.Val("projectName") != "Nhà phố Biên Hòa" || it.Val("stageLabel") != "Báo giá TK" {
		t.Errorf("item missing: %s", mustJSON(t, it))
	}
	if got := ids(board("overdue", 20, 0).Val("items").([]any)); len(got) != 2 || got[0] != overdueTask || got[1] != overdue {
		t.Errorf("lọc overdue: %v", got)
	}
	if got := ids(board("missing", 20, 0).Val("items").([]any)); len(got) != 2 || got[0] != fiveStar || got[1] != missing {
		t.Errorf("lọc missing: %v", got)
	}
	if got := ids(board("waiting", 1, 1).Val("items").([]any)); len(got) != 1 || got[0] != overdue {
		t.Errorf("phân trang: %v", got)
	}
	if _, err := s.ListNextStepBoard(ctx, admin, "khac", 20, 0); status(err) != 400 {
		t.Errorf("bộ lọc sai phải 400: %v", err)
	}

	// Quyền xem + phạm vi N25
	uctx, ua := ctxAs("user", "ct-1")
	noView := newSvc(f, "boc")
	if _, err := noView.ListNextStepBoard(uctx, ua, "", 20, 0); status(err) != 403 {
		t.Errorf("thiếu quyền xem phải 403: %v", err)
	}
	f.setScope("u-staff", missing)
	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	r, err := s.ListNextStepBoard(scopeCtx(), staff, "waiting", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	bm := r.(*omap.Map)
	if sm := bm.Val("summary").(*omap.Map); sm.Val("overdue") != 0 || sm.Val("missing") != 1 ||
		len(bm.Val("items").([]any)) != 1 || bm.Val("items").([]any)[0].(*omap.Map).Val("leadId") != missing {
		t.Errorf("phạm vi board: %s", mustJSON(t, bm))
	}
	if _, err := s.NextStepSummary(scopeCtx(), staff, overdue); status(err) != 404 {
		t.Errorf("summary ngoài phạm vi phải 404: %v", err)
	}
	if _, err := noView.NextStepSummary(uctx, ua, overdue); status(err) != 403 {
		t.Errorf("summary thiếu quyền phải 403: %v", err)
	}
	if _, err := s.NextStepSummary(ctx, admin, 999); status(err) != 404 {
		t.Errorf("summary khách không có phải 404: %v", err)
	}
}

func TestTaskDoneRequiresNextStep(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, admin := ctxAs("admin", "ct-1")
	addTask := func(lead float64, title, due string) float64 {
		t.Helper()
		body := omap.Of("title", title)
		if due != "" {
			body.Set("dueDate", due)
		}
		r, err := s.AddTask(ctx, admin, lead, body)
		if err != nil {
			t.Fatal(err)
		}
		return jsval.ToNumber(r.(*omap.Map).Val("id"))
	}
	tick := func(task float64, extra ...any) (any, error) {
		body := omap.Of("done", true)
		for i := 0; i+1 < len(extra); i += 2 {
			body.Set(extra[i].(string), extra[i+1])
		}
		return s.UpdateTask(ctx, admin, task, body)
	}

	// Không còn việc tiếp theo -> 409 NEXT_STEP_REQUIRED, task giữ nguyên chưa xong.
	lead := newLead(t, s, ctx, omap.Of("name", "Anh Ninh", "stage", "tu-van"))
	t1 := addTask(lead, "Việc cuối", "2026-11-01")
	if _, err := tick(t1); status(err) != 409 || err.Error() != "Cần tạo việc tiếp theo trước khi hoàn thành task" || errCode(err) != "NEXT_STEP_REQUIRED" {
		t.Errorf("tick thiếu việc tiếp theo: %v", err)
	}
	if jsval.Truthy(f.tasks[t1].Val("xong")) {
		t.Error("task bị đánh dấu xong dù 409")
	}

	// Còn task mở có hạn tương lai -> cho tick (không cần tạo thêm).
	t2 := addTask(lead, "Việc sau", "2026-11-05")
	if _, err := tick(t1); err != nil {
		t.Errorf("còn task tương lai phải tick được: %v", err)
	}
	if !jsval.Truthy(f.tasks[t1].Val("xong")) {
		t.Error("task chưa được đánh dấu xong")
	}

	// Task mở chỉ có hạn quá khứ -> không tính là việc tiếp theo tương lai.
	lead2 := newLead(t, s, ctx, omap.Of("name", "Anh Hai", "stage", "tu-van"))
	ta := addTask(lead2, "Việc A", "2026-11-02")
	addTask(lead2, "Việc trễ", "2026-10-25")
	if _, err := tick(ta); status(err) != 409 {
		t.Errorf("chỉ còn task quá hạn phải 409: %v", err)
	}

	// Task mở không có hạn -> tính đang mở (Q-H1-5).
	lead3 := newLead(t, s, ctx, omap.Of("name", "Anh Ba", "stage", "tu-van"))
	tb := addTask(lead3, "Việc B", "2026-11-02")
	addTask(lead3, "Việc chưa hạn", "")
	if _, err := tick(tb); err != nil {
		t.Errorf("còn task không hạn phải tick được: %v", err)
	}

	// Có lịch hẹn planned tương lai -> cho tick.
	lead4 := newLead(t, s, ctx, omap.Of("name", "Anh Bốn", "stage", "tu-van"))
	tc := addTask(lead4, "Việc C", "2026-11-02")
	if _, err := s.AddAppointment(ctx, admin, lead4, omap.Of("date", "2026-11-05", "start", "09:00", "title", "Gặp lại")); err != nil {
		t.Fatal(err)
	}
	if _, err := tick(tc); err != nil {
		t.Errorf("còn lịch hẹn tương lai phải tick được: %v", err)
	}

	// Có bước tiếp theo tương lai trên lần chăm sóc -> cho tick.
	lead5 := newLead(t, s, ctx, omap.Of("name", "Anh Năm", "stage", "tu-van"))
	td := addTask(lead5, "Việc D", "2026-11-02")
	if _, err := s.AddActivity(ctx, admin, lead5, omap.Of("type", "call", "title", "Gọi", "nextStep", "Gọi lại", "nextDueAt", "2026-11-05T09:00:00+07:00")); err != nil {
		t.Fatal(err)
	}
	if _, err := tick(td); err != nil {
		t.Errorf("còn bước tiếp theo phải tick được: %v", err)
	}

	// Gửi kèm nextStep + nextDueAt khi done=true -> tạo activity bước tiếp theo rồi hoàn thành task.
	lead6 := newLead(t, s, ctx, omap.Of("name", "Anh Sáu", "stage", "tu-van"))
	te := addTask(lead6, "Việc E", "2026-11-02")
	baseAct := len(f.acts)
	u, err := tick(te, "nextStep", "Gửi báo giá", "nextDueAt", "2026-11-06T09:00:00+07:00")
	if err != nil || !jsval.Truthy(u.(*omap.Map).Val("done")) || !jsval.Truthy(f.tasks[te].Val("xong")) {
		t.Fatalf("tick kèm bước tiếp theo: %v %v", js(u), err)
	}
	if len(f.acts) != baseAct+1 {
		t.Fatalf("không tạo activity bước tiếp theo: %d", len(f.acts)-baseAct)
	}
	last := f.acts[len(f.acts)-1]
	if last.Val("loai") != "note" || last.Val("tieu_de") != "Bước tiếp theo: Gửi báo giá" || last.Val("buoc_tiep") != "Gửi báo giá" ||
		jsval.ToNumber(last.Val("khach_hang_id")) != lead6 || !strings.Contains(jsval.Str(last.Val("noi_dung")), "Việc E") {
		t.Errorf("activity bước tiếp theo: %s", mustJSON(t, last))
	}
	if due, ok := activityDueAt(last); !ok || due.UTC().Format("2006-01-02T15:04:05Z") != "2026-11-06T02:00:00Z" {
		t.Errorf("hạn activity: %v %v", due, ok)
	}
	// Hoàn thành lại task đã xong không kiểm tra lại
	if _, err := tick(te); err != nil {
		t.Errorf("tick lại task đã xong: %v", err)
	}
	// Gửi kèm thiếu hạn / hạn quá khứ -> 400, task không đổi
	lead7 := newLead(t, s, ctx, omap.Of("name", "Anh Bảy", "stage", "tu-van"))
	tf := addTask(lead7, "Việc F", "2026-11-02")
	if _, err := tick(tf, "nextStep", "Gửi báo giá"); status(err) != 400 || err.Error() != "Hạn chót bước tiếp theo không hợp lệ" {
		t.Errorf("thiếu hạn: %v", err)
	}
	if _, err := tick(tf, "nextStep", "Gửi báo giá", "nextDueAt", "2026-10-28T19:00:00Z"); status(err) != 400 || err.Error() != "Hạn chót phải sau thời điểm hiện tại" {
		t.Errorf("hạn quá khứ: %v", err)
	}
	if jsval.Truthy(f.tasks[tf].Val("xong")) {
		t.Error("task bị xong khi body sai")
	}
	// Bỏ tick không kiểm tra bước tiếp theo
	if _, err := s.UpdateTask(ctx, admin, t2, omap.Of("done", false)); err != nil {
		t.Errorf("bỏ tick: %v", err)
	}

	// Giai đoạn kết thúc: miễn kiểm tra.
	leadT := newLead(t, s, ctx, omap.Of("name", "Anh Kết", "stage", "spam"))
	tg := addTask(leadT, "Việc spam", "2026-11-02")
	if _, err := tick(tg); err != nil {
		t.Errorf("khách kết thúc phải tick được: %v", err)
	}

	// Quyền Sửa + phạm vi N25
	noEdit := newSvc(f, "boc")
	uctx, ua := ctxAs("user", "ct-1")
	if _, err := noEdit.UpdateTask(uctx, ua, tg, omap.Of("done", false)); status(err) != 403 {
		t.Errorf("thiếu quyền sửa phải 403: %v", err)
	}
	f.setScope("u-staff", lead)
	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	if _, err := s.UpdateTask(scopeCtx(), staff, tg, omap.Of("done", false)); status(err) != 404 {
		t.Errorf("task khách ngoài phạm vi phải 404: %v", err)
	}
}

func TestCreateRecordingNextStepRequired(t *testing.T) {
	f := newFake()
	s, _ := recSvc(f, nil)
	ctx, a := ctxAs("admin", "ct-1")
	id := newLead(t, s, ctx, omap.Of("name", "Anh Ninh", "stage", "tu-van"))
	live := liveOf("nv", "Chào anh", "kh", "Chào em")
	if _, err := s.CreateRecording(ctx, a, id, RecordingUpload{Meta: omap.Of("kind", "call", "liveLines", live)}); status(err) != 400 || err.Error() != "Vui lòng chọn hoặc nhập bước tiếp theo" {
		t.Errorf("Live thiếu bước tiếp theo: %v", err)
	}
	if len(f.acts) != 0 || len(f.recs) != 0 {
		t.Fatal("dữ liệu sai vẫn ghi")
	}
	if _, err := s.CreateRecording(ctx, a, id, RecordingUpload{Meta: omap.Of("kind", "call", "liveLines", live,
		"nextStep", "Gửi phương án 3D", "nextDueAt", "2026-11-05T09:00:00+07:00")}); err != nil {
		t.Fatalf("Live có bước tiếp theo: %v", err)
	}
	if len(f.acts) != 1 || f.acts[0].Val("buoc_tiep") != "Gửi phương án 3D" || f.acts[0].Val("ghi_chu_hen") != "Gửi phương án 3D" {
		t.Errorf("activity Live: %s", mustJSON(t, f.acts[0]))
	}
	r, err := s.ListActivities(ctx, a, id)
	if err != nil {
		t.Fatal(err)
	}
	m := r.([]any)[0].(*omap.Map)
	if m.Val("nextStep") != "Gửi phương án 3D" || m.Val("nextDueAt") != "2026-11-05T02:00:00Z" {
		t.Errorf("activityOut Live: %s", mustJSON(t, m))
	}
	// giai đoạn kết thúc: không cần bước tiếp theo
	term := newLead(t, s, ctx, omap.Of("name", "Anh Kết", "stage", "truot-thau"))
	if _, err := s.CreateRecording(ctx, a, term, RecordingUpload{Meta: omap.Of("liveLines", live)}); err != nil {
		t.Errorf("Live giai đoạn kết thúc: %v", err)
	}
}
