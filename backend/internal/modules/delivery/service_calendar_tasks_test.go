package delivery

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// calRepo: kho giả cho tab Nhiệm vụ của Lịch - CalendarTasks trả mọi việc của các dự án được hỏi (lọc ngày làm ở service).
type calRepo struct {
	Repository
	projects, tasks []*omap.Map
	patched         *omap.Map
}

func (r *calRepo) ListProjects(ctx context.Context, kind string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, p := range r.projects {
		if p.Val("loai") == kind {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *calRepo) GetProject(ctx context.Context, id float64) (*omap.Map, error) {
	for _, p := range r.projects {
		if jsval.ToNumber(p.Val("id")) == id {
			return p, nil
		}
	}
	return nil, nil
}

func (r *calRepo) CalendarTasks(ctx context.Context, ids []any, from, to string) ([]*omap.Map, error) {
	in := map[string]bool{}
	for _, id := range ids {
		in[jsval.Str(id)] = true
	}
	out := []*omap.Map{}
	for _, t := range r.tasks {
		if in[jsval.Str(t.Val("du_an_id"))] {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *calRepo) TaskByID(ctx context.Context, id float64) (*omap.Map, error) {
	for _, t := range r.tasks {
		if jsval.ToNumber(t.Val("id")) == id {
			return t, nil
		}
	}
	return nil, nil
}

func (r *calRepo) UserNames(ctx context.Context, uid any) (*omap.Map, error) {
	return omap.Of("ho_ten", "Nguyễn Văn An", "username", "an"), nil
}

func (r *calRepo) Update(ctx context.Context, table string, project, item float64, patch *omap.Map) (*omap.Map, error) {
	t, _ := r.TaskByID(ctx, item)
	if table != "tk_cong_viec" || t == nil || jsval.ToNumber(t.Val("du_an_id")) != project {
		return nil, nil
	}
	r.patched = patch
	return t, nil
}

func calTask(id, project float64, name, end string, prog float64, owners ...any) *omap.Map {
	return omap.Of("id", id, "du_an_id", project, "ten", name, "ket_thuc", end, "tien_do", prog, "phu_trach", owners, "mo_ta", "ghi chú "+name)
}

func newCalRepo() *calRepo {
	return &calRepo{
		projects: []*omap.Map{
			omap.Of("id", 1.0, "loai", "design", "ten", "Villa Thảo Điền", "trang_thai", "thiet-ke"),
			omap.Of("id", 2.0, "loai", "construction", "ten", "Nhà phố Q7", "trang_thai", "dang-lam"),
			omap.Of("id", 3.0, "loai", "design", "ten", "Căn hộ đã xong", "trang_thai", "hoan-tat"),
		},
		tasks: []*omap.Map{
			calTask(10, 1, "Quá hạn chưa xong", "2026-11-20", 40, "NGUYỄN VĂN AN"),
			calTask(11, 1, "Quá hạn đã xong", "2026-11-21", 100, "an"),
			calTask(12, 1, "Trong tuần", "2026-12-08", 0, "Đội A", " an "),
			calTask(13, 1, "Trong tuần đã xong", "2026-12-09", 100, "Nguyễn Văn An"),
			calTask(14, 1, "Người khác", "2026-12-09", 0, "Bình"),
			calTask(15, 1, "Sau khoảng", "2026-12-20", 0, "an"),
			calTask(16, 2, "Thi công", "2026-12-08", 0, "an"),
			calTask(17, 3, "Dự án hoàn tất quá hạn", "2026-11-01", 50, "an"),
			calTask(18, 3, "Dự án hoàn tất trong tuần", "2026-12-10", 50, "an"),
		},
	}
}

func calIDs(rows []*omap.Map) []string {
	out := []string{}
	for _, r := range rows {
		out = append(out, jsval.Str(r.Val("id")))
	}
	return out
}

func TestLichNhiemVuDelivery(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "user", CongTyID: "ct"})
	a := &actor.Actor{UID: "u", U: "an.nv", R: "user", CT: "ct"}
	if k := (&Service{}).TaskSourceKey(); k != "delivery" {
		t.Fatalf("TaskSourceKey = %q", k)
	}

	// chỉ có quyền trang thiết kế: việc của dự án thi công không hiện
	r := newCalRepo()
	s := New(Deps{Repo: r, Access: legacyAccess{perms: "thietke"}})
	got, err := s.MyTasks(ctx, a, "2026-12-07", "2026-12-13")
	if err != nil {
		t.Fatal(err)
	}
	if ids := strings.Join(calIDs(got), ","); ids != "10,12,13,18" {
		t.Fatalf("việc = %s, muốn 10,12,13,18", ids)
	}
	first := got[0]
	if first.Keys()[0] != "id" || first.Val("title") != "Quá hạn chưa xong" || first.Val("due") != "2026-11-20" || first.Val("done") != false ||
		first.Val("context") != "Villa Thảo Điền" || first.Val("contextId") != "1" || first.Val("note") != "ghi chú Quá hạn chưa xong" {
		t.Errorf("dòng đầu: %v", first)
	}
	if got[2].Val("done") != true {
		t.Errorf("tiến độ 100%% phải là xong: %v", got[2])
	}

	// có cả hai trang
	s = New(Deps{Repo: newCalRepo(), Access: legacyAccess{perms: "thietke,thicong"}})
	got, _ = s.MyTasks(ctx, a, "2026-12-07", "2026-12-13")
	if ids := strings.Join(calIDs(got), ","); ids != "10,12,16,13,18" || got[2].Val("context") != "Nhà phố Q7" {
		t.Errorf("hai trang: %v", calIDs(got))
	}

	// không có quyền trang nào -> nil, nil
	s = New(Deps{Repo: newCalRepo(), Access: legacyAccess{perms: "boc"}})
	if got, err := s.MyTasks(ctx, a, "2026-12-07", "2026-12-13"); got != nil || err != nil {
		t.Errorf("không quyền: %v %v", got, err)
	}
	// super chưa xem như công ty -> nil, nil
	sup := &actor.Actor{UID: "s", U: "root", R: "super"}
	if got, err := s.MyTasks(tenant.With(context.Background(), tenant.Ctx{Role: "super"}), sup, "2026-12-07", "2026-12-13"); got != nil || err != nil {
		t.Errorf("super không công ty: %v %v", got, err)
	}
	// ngày sai -> 400; chưa đăng nhập -> 401
	for _, ft := range [][2]string{{"2026-12-7", "2026-12-13"}, {"2026-12-13", "2026-12-07"}, {"", ""}} {
		if _, err := s.MyTasks(ctx, a, ft[0], ft[1]); status(err) != 400 {
			t.Errorf("ngày %v phải 400: %v", ft, err)
		}
	}
	if _, err := s.MyTasks(ctx, nil, "2026-12-07", "2026-12-13"); status(err) != 401 {
		t.Errorf("chưa đăng nhập phải 401: %v", err)
	}

	// tối đa 200 việc
	big := newCalRepo()
	big.tasks = nil
	for i := 0; i < 250; i++ {
		big.tasks = append(big.tasks, calTask(float64(100+i), 1, "Việc "+strconv.Itoa(i), "2026-12-08", 0, "an"))
	}
	got, _ = New(Deps{Repo: big, Access: legacyAccess{perms: "thietke"}}).MyTasks(ctx, a, "2026-12-07", "2026-12-13")
	if len(got) != calendarTaskMax {
		t.Errorf("tối đa %d việc, được %d", calendarTaskMax, len(got))
	}
}

func TestLichDanhDauXongDelivery(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "user", CongTyID: "ct"})
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	r := newCalRepo()
	s := New(Deps{Repo: r, Access: legacyAccess{perms: "thietke"}})
	if err := s.SetTaskDone(ctx, a, "12", true); err != nil || r.patched == nil || r.patched.Val("tien_do") != 100.0 {
		t.Fatalf("đánh dấu xong: %v %v", err, r.patched)
	}
	if err := s.SetTaskDone(ctx, a, "13", false); err != nil || r.patched.Val("tien_do") != 0.0 {
		t.Fatalf("bỏ xong: %v %v", err, r.patched)
	}
	// bỏ xong việc đang dở 40%: không ghi, giữ tiến độ
	r.patched = nil
	if err := s.SetTaskDone(ctx, a, "10", false); err != nil || r.patched != nil {
		t.Fatalf("bỏ xong việc dở không được ghi đè tiến độ: %v %v", err, r.patched)
	}
	for _, id := range []string{"", "abc", "1.5", "-3", "999"} {
		if err := s.SetTaskDone(ctx, a, id, true); status(err) != 404 {
			t.Errorf("id %q phải 404: %v", id, err)
		}
	}
	// việc của dự án thi công khi chỉ có quyền thiết kế -> 403
	if err := s.SetTaskDone(ctx, a, "16", true); status(err) != 403 {
		t.Errorf("trang không có quyền phải 403: %v", err)
	}
	// chỉ được xem Tiến độ (phân quyền 3 cấp) -> 403 như sửa công việc
	r2 := newCalRepo()
	view := New(Deps{Repo: r2, Access: legacyAccess{perms: "thietke", grant: omap.Of("thietke", omap.Of("tiendo", []any{"view"}))}})
	if err := view.SetTaskDone(ctx, a, "12", true); status(err) != 403 || r2.patched != nil {
		t.Errorf("chỉ xem phải 403, không ghi: %v %v", err, r2.patched)
	}
	if err := s.SetTaskDone(ctx, nil, "12", true); status(err) != 401 {
		t.Errorf("chưa đăng nhập phải 401: %v", err)
	}
}

// Trên qspro_gotest: lọc theo ngày + người phụ trách bằng SQL thật, đánh dấu xong, cách ly công ty A / B.
func TestLichNhiemVuDeliveryDB(t *testing.T) {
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
			_, _ = pool.Exec(bg, `delete from delivery_projects where name like 'ZZ\_caltk%'`)
			_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_caltk%'`)
		}
	}
	clean()
	t.Cleanup(clean)
	ct := func(name string) any {
		rows, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", name))
		if err != nil {
			t.Fatal(err)
		}
		return rows[0].Val("id")
	}
	ctA, ctB := ct("ZZ_caltk A"), ct("ZZ_caltk B")
	as := func(c any) (*Service, context.Context, *actor.Actor) {
		return New(Deps{DB: db, Projects: noProjects{}, Access: legacyAccess{}}),
			tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: c}), &actor.Actor{U: "zz_caltk_an", R: "admin", CT: c}
	}
	sa, ctxA, aA := as(ctA)
	sb, ctxB, aB := as(ctB)

	p, err := sa.CreateProject(ctxA, aA, omap.Of("kind", "construction", "name", "ZZ_caltk Nhà phố"))
	if err != nil {
		t.Fatal(err)
	}
	pid := p.(*omap.Map).Val("id").(float64)
	det, err := sa.GetProject(ctxA, aA, pid)
	if err != nil {
		t.Fatal(err)
	}
	phase := det.(*omap.Map).Val("phases").([]any)[0].(*omap.Map).Val("id")
	add := func(name, end string, prog float64, owners ...any) string {
		out, err := sa.AddTask(ctxA, aA, pid, omap.Of("name", name, "phaseId", phase, "start", "2026-11-01", "end", end, "progress", prog, "owners", owners))
		if err != nil {
			t.Fatal(err)
		}
		return jsval.Str(out.(*omap.Map).Val("id"))
	}
	over := add("ZZ quá hạn", "2026-11-20", 30, "ZZ_CALTK_AN")
	add("ZZ quá hạn xong", "2026-11-21", 100, "zz_caltk_an")
	week := add("ZZ trong tuần", "2026-12-09", 0, "Đội A", "zz_caltk_an")
	add("ZZ sau", "2026-12-20", 0, "zz_caltk_an")
	add("ZZ người khác", "2026-12-09", 0, "Bình")

	got, err := sa.MyTasks(ctxA, aA, "2026-12-07", "2026-12-13")
	if err != nil {
		t.Fatal(err)
	}
	if ids := calIDs(got); len(ids) != 2 || ids[0] != over || ids[1] != week {
		t.Fatalf("việc = %v, muốn [%s %s]", ids, over, week)
	}
	if got[1].Val("due") != "2026-12-09" || got[1].Val("context") != "ZZ_caltk Nhà phố" || got[1].Val("contextId") != jsval.Str(pid) {
		t.Errorf("dòng: %v", got[1])
	}

	if err := sa.SetTaskDone(ctxA, aA, week, true); err != nil {
		t.Fatal(err)
	}
	got, _ = sa.MyTasks(ctxA, aA, "2026-12-07", "2026-12-13")
	if len(got) != 2 || got[1].Val("done") != true {
		t.Errorf("sau khi xong: %v", got)
	}

	// công ty B không thấy, không sửa được việc của A
	if got, err := sb.MyTasks(ctxB, aB, "2026-12-07", "2026-12-13"); err != nil || len(got) != 0 {
		t.Errorf("công ty B thấy việc của A: %v %v", got, err)
	}
	if err := sb.SetTaskDone(ctxB, aB, over, true); status(err) != 404 {
		t.Errorf("công ty B sửa việc của A phải 404: %v", err)
	}
	got, _ = sa.MyTasks(ctxA, aA, "2026-12-07", "2026-12-13")
	if len(got) != 2 || got[0].Val("done") != false {
		t.Errorf("việc của A bị đổi: %v", got)
	}
}
