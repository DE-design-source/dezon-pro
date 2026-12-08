package calendar

import (
	"context"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeTasks: nguồn việc giả; done ghi lại lần SetTaskDone gần nhất.
type fakeTasks struct {
	key   string
	items []*omap.Map
	err   error
	set   []string
	setFn func(id string) error
}

func (f *fakeTasks) TaskSourceKey() string { return f.key }
func (f *fakeTasks) MyTasks(context.Context, *actor.Actor, string, string) ([]*omap.Map, error) {
	return f.items, f.err
}
func (f *fakeTasks) SetTaskDone(_ context.Context, _ *actor.Actor, id string, done bool) error {
	if f.setFn != nil {
		if err := f.setFn(id); err != nil {
			return err
		}
	}
	f.set = append(f.set, id+"="+jsval.Str(done))
	return nil
}

func task(id, title, due string, done bool) *omap.Map {
	return omap.Of("id", id, "title", title, "due", due, "done", done, "context", "Khách "+id, "contextId", "c"+id, "note", "")
}

func tasksOf(t *testing.T, s *Service, ctx context.Context, a *actor.Actor) []*omap.Map {
	t.Helper()
	r, err := s.ListTasks(ctx, a, "2026-09-21", "2026-09-27")
	if err != nil {
		t.Fatal(err)
	}
	out := []*omap.Map{}
	for _, x := range r.Val("tasks").([]any) {
		out = append(out, x.(*omap.Map))
	}
	return out
}

func TestViecGopVaSap(t *testing.T) {
	sales := &fakeTasks{key: "sales", items: []*omap.Map{
		task("1", "Gọi lại", "2026-09-23", false),
		task("2", "Gửi báo giá", "", false),
		task("3", "Đã xong", "2026-09-19", true),
		nil,
	}}
	deliv := &fakeTasks{key: "delivery", items: []*omap.Map{
		task("5", "Nghiệm thu", "2026-09-18", false),
		task("6", "Bàn giao", "2026-09-21", false),
	}}
	broken := &fakeTasks{key: "x", err: apperr.Forbidden("Không có quyền")}
	s := New(Deps{Repo: newFake(), Access: fakeAccess{}, Now: func() time.Time { return fixedNow },
		Tasks: []contracts.CalendarTaskSource{sales, broken, deliv, nil}})
	an, ctx := who(uidAn, "an")
	got := tasksOf(t, s, ctx, an)
	ids := []string{}
	for _, x := range got {
		ids = append(ids, jsval.Str(x.Val("id")))
	}
	if strings.Join(ids, ",") != "delivery-5,delivery-6,sales-1,sales-2,sales-3" {
		t.Fatalf("thứ tự: %v", ids)
	}
	first := got[0]
	if first.Val("source") != "delivery" || first.Val("overdue") != true || first.Val("context") != "Khách 5" || first.Val("contextId") != "c5" {
		t.Errorf("việc quá hạn: %v", first)
	}
	if got[1].Val("overdue") != false || got[3].Val("overdue") != false || got[4].Val("overdue") != false {
		t.Errorf("hôm nay / không hạn / đã xong không quá hạn: %v %v %v", got[1], got[3], got[4])
	}
	keys := strings.Join(first.Keys(), ",")
	if keys != "id,source,title,due,done,context,contextId,note,overdue" {
		t.Errorf("khoá: %s", keys)
	}

	// Nguồn lỗi khác 403 cũng bị bỏ qua, các nguồn còn lại vẫn trả.
	broken.err = context.DeadlineExceeded
	if n := len(tasksOf(t, s, ctx, an)); n != 5 {
		t.Errorf("nguồn lỗi: %d việc", n)
	}
}

func TestViecKhoangNgayVaQuyen(t *testing.T) {
	s := New(Deps{Repo: newFake(), Access: fakeAccess{}, Tasks: []contracts.CalendarTaskSource{&fakeTasks{key: "sales"}}})
	an, ctx := who(uidAn, "an")
	for _, r := range [][2]string{{"2026-09-26", "2026-09-20"}, {"2026-09-01", "2026-11-02"}, {"", ""}} {
		if _, err := s.ListTasks(ctx, an, r[0], r[1]); status(err) != 400 || err.Error() != "Khoảng ngày không hợp lệ" {
			t.Errorf("%v: %v", r, err)
		}
	}
	if got := tasksOf(t, s, ctx, an); len(got) != 0 {
		t.Errorf("rỗng: %v", got)
	}
	deny := New(Deps{Repo: newFake(), Access: fakeAccess{deny: map[string]bool{"view": true}}})
	if _, err := deny.ListTasks(ctx, an, "2026-09-21", "2026-09-27"); status(err) != 403 {
		t.Errorf("không quyền xem: %v", err)
	}
	if _, err := deny.SetTaskDone(ctx, an, "sales-1", true); status(err) != 403 {
		t.Errorf("không quyền xem (đánh dấu): %v", err)
	}
}

func TestDanhDauViec(t *testing.T) {
	sales := &fakeTasks{key: "sales"}
	deliv := &fakeTasks{key: "delivery", setFn: func(id string) error {
		if id == "9" {
			return apperr.Forbidden("Tài khoản không có quyền sửa việc")
		}
		return nil
	}}
	s := New(Deps{Repo: newFake(), Access: fakeAccess{}, Tasks: []contracts.CalendarTaskSource{sales, deliv}})
	an, ctx := who(uidAn, "an")
	r, err := s.SetTaskDone(ctx, an, "sales-12", true)
	if err != nil || r.Val("ok") != true {
		t.Fatalf("%v %v", r, err)
	}
	if _, err := s.SetTaskDone(ctx, an, "delivery-5", false); err != nil {
		t.Fatal(err)
	}
	if strings.Join(sales.set, ",") != "12=true" || strings.Join(deliv.set, ",") != "5=false" {
		t.Errorf("gọi nguồn: %v %v", sales.set, deliv.set)
	}
	if _, err := s.SetTaskDone(ctx, an, "delivery-9", true); status(err) != 403 {
		t.Errorf("nguồn từ chối: %v", err)
	}
	for _, id := range []string{"hr-1", "sales-", "sales", "", "12"} {
		if _, err := s.SetTaskDone(ctx, an, id, true); status(err) != 404 || err.Error() != "Không tìm thấy việc" {
			t.Errorf("%q: %v", id, err)
		}
	}
}

func TestDoneOf(t *testing.T) {
	if v, err := doneOf(omap.Of("done", true)); err != nil || !v {
		t.Errorf("true: %v %v", v, err)
	}
	if v, err := doneOf(omap.Of("done", false)); err != nil || v {
		t.Errorf("false: %v %v", v, err)
	}
	for _, b := range []*omap.Map{omap.Of(), omap.Of("done", nil), omap.Of("done", "true"), omap.Of("done", 1.0)} {
		if _, err := doneOf(b); status(err) != 400 {
			t.Errorf("%v: %v", b, err)
		}
	}
}
