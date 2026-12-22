package sales

import (
	"context"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// ---- repo giả cho tab Nhiệm vụ của trang Lịch (service_calendar_tasks.go) ----

// TasksForCalendar giả: trả mọi task, thứ tự lộn - service tự lọc khoảng ngày + tự sắp.
func (f *fakeRepo) TasksForCalendar(ctx context.Context, from, to string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, r := range f.tasks {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return jsval.ToNumber(out[i].Val("id")) > jsval.ToNumber(out[j].Val("id")) })
	return out, nil
}

func calTask(t *testing.T, f *fakeRepo, lead float64, due any, done bool, by string, people []any) string {
	t.Helper()
	r, err := f.InsertTask(context.Background(), omap.Of("khach_hang_id", lead, "tieu_de", "Việc "+jsval.Str(due), "han", due, "xong", done,
		"phu_trach", people, "ghi_chu", "Gọi lại", "nguoi_tao", by))
	if err != nil {
		t.Fatal(err)
	}
	return jsval.Str(r.Val("id"))
}

func taskIDs(xs []*omap.Map) []string {
	out := []string{}
	for _, x := range xs {
		out = append(out, jsval.Str(x.Val("id")))
	}
	return out
}

// MyTasks: task do a tạo hoặc giao cho a (username, hoặc tên khi mục không có username), hạn trong khoảng + chưa xong quá hạn /
// không hạn; sắp theo hạn (không hạn cuối); phạm vi khách N25; không quyền -> rỗng; khoảng sai -> 400; tối đa 200.
func TestMyTasks(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, _ := ctxAs("admin", "ct-1")
	l1 := newLead(t, s, ctx, omap.Of("name", "Anh Ninh"))
	l2 := newLead(t, s, ctx, omap.Of("name", "Chị Hà"))

	byUser := calTask(t, f, l1, "2026-12-10", false, "u-admin", []any{omap.Of("name", "Bình", "username", "binh")})
	byCreator := calTask(t, f, l1, "2026-12-05", false, "u-staff", []any{})
	overdue := calTask(t, f, l1, "2026-11-20", false, "u-admin", []any{" BINH "})
	_ = calTask(t, f, l1, "2026-11-20", true, "u-admin", []any{"binh"}) // quá hạn nhưng đã xong
	noDue := calTask(t, f, l1, nil, false, "u-admin", []any{omap.Of("name", "binh", "username", "")})
	_ = calTask(t, f, l1, "2026-12-10", false, "u-admin", []any{omap.Of("name", "binh", "username", "binh2")}) // trùng tên, tài khoản khác
	_ = calTask(t, f, l1, "2027-01-20", false, "u-admin", []any{"binh"})                                       // sau khoảng
	doneIn := calTask(t, f, l2, "2026-12-12", true, "u-staff", []any{})                                        // đã xong trong khoảng vẫn hiện
	_ = calTask(t, f, l2, nil, true, "u-staff", []any{})                                                       // không hạn, đã xong
	_ = calTask(t, f, l2, "2026-12-10", false, "u-admin", []any{"Lan"})                                        // không liên quan

	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	sctx := tenant.With(context.Background(), tenant.Ctx{UID: "u-staff", Role: "user", CongTyID: "ct-1"})
	got, err := s.MyTasks(sctx, staff, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{overdue, byCreator, byUser, doneIn, noDue}; strings.Join(taskIDs(got), ",") != strings.Join(want, ",") {
		t.Fatalf("việc %v, mong %v", taskIDs(got), want)
	}
	x := got[2]
	if keys := strings.Join(x.Keys(), ","); keys != "id,title,due,done,context,contextId,note" {
		t.Errorf("thứ tự khoá: %s", keys)
	}
	if x.Val("id") != byUser || x.Val("title") != "Việc 2026-12-10" || x.Val("due") != "2026-12-10" || x.Val("done") != false ||
		x.Val("context") != "Anh Ninh" || x.Val("contextId") != jsval.Str(l1) || x.Val("note") != "Gọi lại" {
		t.Errorf("việc ra sai: %s", mustJSON(t, x))
	}
	if got[3].Val("context") != "Chị Hà" || got[3].Val("done") != true || got[4].Val("due") != "" {
		t.Errorf("việc khách 2 / không hạn sai: %s", mustJSON(t, got))
	}

	// phạm vi khách N25: chỉ thấy khách 1
	s.repo = &scopedRepo{fakeRepo: f, scopes: map[string]*omap.Map{"u-staff": omap.Of("tai_khoan_id", "u-staff", "khach_hang_ids", []any{l1})}}
	got, err = s.MyTasks(sctx, staff, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{overdue, byCreator, byUser, noDue}; strings.Join(taskIDs(got), ",") != strings.Join(want, ",") {
		t.Errorf("phạm vi khách: %v, mong %v", taskIDs(got), want)
	}
	s.repo = f

	for _, r := range [][2]string{{"2026-12-31", "2026-12-01"}, {"2026-12-01", "x"}, {"2026-01-01", "2026-03-15"}} {
		if _, err := s.MyTasks(sctx, staff, r[0], r[1]); status(err) != 400 {
			t.Errorf("khoảng %v phải 400: %v", r, err)
		}
	}

	noPerm := newSvc(f, "boc,duan")
	if got, err := noPerm.MyTasks(sctx, staff, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("không quyền: %v %v", got, err)
	}
	superCtx, super := ctxAs("super", nil)
	if got, err := s.MyTasks(superCtx, super, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("super chưa chọn công ty: %v %v", got, err)
	}
	if got, err := s.MyTasks(sctx, nil, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("không actor: %v %v", got, err)
	}
	other := &actor.Actor{UID: "u-other", U: "khoa", R: "user", CT: "ct-1"}
	if got, err := s.MyTasks(sctx, other, "2026-12-01", "2026-12-31"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("người khác: %v %v", got, err)
	}

	// tối đa 200 việc, giữ việc hạn sớm nhất
	f2 := newFake()
	s2 := newSvc(f2, "kinhdoanh")
	l := newLead(t, s2, ctx, omap.Of("name", "Khách nhiều việc"))
	for i := 0; i < 205; i++ {
		_ = calTask(t, f2, l, "2026-12-10", false, "u-staff", []any{})
	}
	early := calTask(t, f2, l, "2026-12-02", false, "u-staff", []any{})
	got, err = s2.MyTasks(sctx, staff, "2026-12-01", "2026-12-31")
	if err != nil || len(got) != 200 || got[0].Val("id") != early {
		t.Errorf("giới hạn 200: %d việc, đầu %v, lỗi %v", len(got), got[0].Val("id"), err)
	}
}

// SetTaskDone: đi qua UpdateTask - tick / bỏ tick, id sai / không có -> 404, không quyền sửa -> 403, khách ngoài phạm vi -> 404.
func TestSetTaskDone(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, admin := ctxAs("admin", "ct-1")
	l1 := newLead(t, s, ctx, omap.Of("name", "Anh Ninh"))
	l2 := newLead(t, s, ctx, omap.Of("name", "Chị Hà"))
	// H1: khách đang hoạt động cần còn việc tiếp theo mới tick xong task được
	for _, lid := range []float64{l1, l2} {
		if _, err := s.AddAppointment(ctx, admin, lid, omap.Of("date", "2026-12-10", "start", "09:00", "title", "Gặp lại")); err != nil {
			t.Fatal(err)
		}
	}
	id := calTask(t, f, l1, "2026-12-10", false, "u-admin", []any{})
	id2 := calTask(t, f, l2, "2026-12-10", false, "u-admin", []any{})
	row := f.tasks[jsval.ToNumber(id)]

	if err := s.SetTaskDone(ctx, admin, id, true); err != nil {
		t.Fatal(err)
	}
	if row.Val("xong") != true || jsval.Str(row.Val("ngay_xong")) == "" {
		t.Fatalf("chưa đánh dấu xong: %s", mustJSON(t, row))
	}
	if err := s.SetTaskDone(ctx, admin, id, false); err != nil {
		t.Fatal(err)
	}
	if row.Val("xong") != false || row.Val("ngay_xong") != nil {
		t.Errorf("chưa bỏ xong: %s", mustJSON(t, row))
	}
	for _, bad := range []string{"", "abc", "1.5", "-1", "01", "999"} {
		if err := s.SetTaskDone(ctx, admin, bad, true); status(err) != 404 {
			t.Errorf("id %q phải 404: %v", bad, err)
		}
	}
	viewOnly := newSvc(f, "boc")
	if err := viewOnly.SetTaskDone(ctx, &actor.Actor{UID: "u-2", U: "khoa", R: "user", CT: "ct-1"}, id, true); status(err) != 403 {
		t.Errorf("không quyền Kinh doanh phải 403: %v", err)
	}

	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	sctx := tenant.With(context.Background(), tenant.Ctx{UID: "u-staff", Role: "user", CongTyID: "ct-1"})
	s.repo = &scopedRepo{fakeRepo: f, scopes: map[string]*omap.Map{"u-staff": omap.Of("tai_khoan_id", "u-staff", "khach_hang_ids", []any{l1})}}
	if err := s.SetTaskDone(sctx, staff, id2, true); status(err) != 404 {
		t.Errorf("khách ngoài phạm vi phải 404: %v", err)
	}
	if err := s.SetTaskDone(sctx, staff, id, true); err != nil || row.Val("xong") != true {
		t.Errorf("khách trong phạm vi: %v", err)
	}
}

// MyTasks + SetTaskDone trên Postgres thật: bộ lọc or/and của TasksForCalendar (hạn trong khoảng, chưa xong quá hạn / không hạn),
// cách ly công ty A / B. Dữ liệu ZZ_calt_*, tự dọn.
func TestMyTasksDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	clean := func() {
		if pool, err := db.Pool(); err == nil {
			_, _ = pool.Exec(bg, `delete from companies where code like 'zz\_calt\_%'`)
		}
	}
	clean()
	t.Cleanup(clean)

	newCt := func(code string) any {
		r, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_calt_"+code, "ma", "zz_calt_"+code), database.Opt{NoScope: true})
		if err != nil || len(r) == 0 {
			t.Fatalf("tạo công ty thử: %v", err)
		}
		return r[0].Val("id")
	}
	ctA, ctB := newCt("a"), newCt("b")
	svcOf := func(ct any) (*Service, context.Context, *actor.Actor, *actor.Actor) {
		ctx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct})
		admin := &actor.Actor{U: "zz_admin", R: "admin", CT: ct}
		staff := &actor.Actor{U: "zz_binh", R: "user", CT: ct}
		s := New(Deps{DB: db, Users: fakeUsers{}, UserFmt: fakeUsers{}, Lines: fakeLines{}, Projects: fakeProjects{}, Access: legacyAccess{perms: "kinhdoanh"}})
		return s, ctx, admin, staff
	}
	sa, ctxA, adminA, staffA := svcOf(ctA)
	sb, ctxB, adminB, _ := svcOf(ctB)

	lead := func(s *Service, ctx context.Context, a *actor.Actor, name string) float64 {
		l, err := s.CreateLead(ctx, a, omap.Of("name", name, "stage", "spam"))
		if err != nil {
			t.Fatal(err)
		}
		return l.(*omap.Map).Val("id").(float64)
	}
	task := func(s *Service, ctx context.Context, a *actor.Actor, lead float64, due string, done bool) string {
		r, err := s.AddTask(ctx, a, lead, omap.Of("title", "ZZ việc "+due, "dueDate", due, "assignees", []any{omap.Of("name", "ZZ Bình", "username", "zz_binh")}))
		if err != nil {
			t.Fatal(err)
		}
		id := jsval.Str(r.(*omap.Map).Val("id"))
		if done {
			if err := s.SetTaskDone(ctx, a, id, true); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	la := lead(sa, ctxA, adminA, "ZZ_calt_khach_A")
	lb := lead(sb, ctxB, adminB, "ZZ_calt_khach_B")
	inA := task(sa, ctxA, adminA, la, "2026-12-10", false)
	doneIn := task(sa, ctxA, adminA, la, "2026-12-31", true)
	overdue := task(sa, ctxA, adminA, la, "2026-11-20", false)
	_ = task(sa, ctxA, adminA, la, "2026-11-21", true)
	noDue := task(sa, ctxA, adminA, la, "", false)
	_ = task(sa, ctxA, adminA, la, "2027-01-05", false)
	_ = task(sb, ctxB, adminB, lb, "2026-12-10", false)

	got, err := sa.MyTasks(ctxA, staffA, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{overdue, inA, doneIn, noDue}; strings.Join(taskIDs(got), ",") != strings.Join(want, ",") {
		t.Fatalf("A thấy %v, mong %v: %s", taskIDs(got), want, mustJSON(t, got))
	}
	if got[1].Val("context") != "ZZ_calt_khach_A" || got[1].Val("contextId") != jsval.Str(la) || got[1].Val("due") != "2026-12-10" ||
		got[2].Val("done") != true || got[3].Val("due") != "" {
		t.Errorf("việc ra sai: %s", mustJSON(t, got))
	}
	if err := sa.SetTaskDone(ctxA, adminA, inA, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := sa.MyTasks(ctxA, staffA, "2026-12-01", "2026-12-31"); len(got) != 4 || got[1].Val("done") != true {
		t.Errorf("sau khi tick xong: %s", mustJSON(t, got))
	}
	// công ty B không sửa được việc của A
	if err := sb.SetTaskDone(ctxB, adminB, overdue, true); status(err) != 404 {
		t.Errorf("B tick việc của A phải 404: %v", err)
	}
}
