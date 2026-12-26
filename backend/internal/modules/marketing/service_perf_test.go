package marketing

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func at(t *testing.T, vnTime string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02 15:04", vnTime, vn)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// perfEnv: service với đồng hồ chỉnh tay, chưa có việc nào.
type perfEnv struct {
	*testing.T
	s    *Service
	repo *fakeRepo
	now  time.Time
}

func newPerfEnv(t *testing.T) *perfEnv {
	s, repo := newSvc()
	e := &perfEnv{T: t, s: s, repo: repo, now: at(t, "2026-12-20 08:00")}
	s.now = func() time.Time { return e.now }
	return e
}

func (e *perfEnv) ok(err error) {
	e.Helper()
	if err != nil {
		e.Fatal(err)
	}
}

// task: Head giao việc -> mã.
func (e *perfEnv) task(kv ...any) string {
	e.Helper()
	head, ctx := as(uidHead, "head", "staff", "c1")
	r, err := e.s.CreateTask(ctx, head, body(kv...))
	e.ok(err)
	return jsval.Str(r.Val("id"))
}

func (e *perfEnv) submit(when, id string, last float64, uid string) {
	e.Helper()
	e.now = at(e.T, when)
	a, ctx := as(uid, "x", "staff", "c1")
	_, err := e.s.SubmitTask(ctx, a, id, sub(last))
	e.ok(err)
}

func (e *perfEnv) approve(when, id string, last, stars float64) {
	e.Helper()
	e.now = at(e.T, when)
	head, ctx := as(uidHead, "head", "staff", "c1")
	_, err := e.s.ApproveTask(ctx, head, id, omap.Of("lastVersion", last, "stars", stars))
	e.ok(err)
}

func (e *perfEnv) giveBack(when, id string, last float64) {
	e.Helper()
	e.now = at(e.T, when)
	head, ctx := as(uidHead, "head", "staff", "c1")
	_, err := e.s.ReturnTask(ctx, head, id, giveBack(last, "sửa màu"))
	e.ok(err)
}

func (e *perfEnv) drag(when, id, status string, kv ...any) {
	e.Helper()
	e.now = at(e.T, when)
	head, ctx := as(uidHead, "head", "staff", "c1")
	d, err := e.s.GetTask(ctx, head, id)
	e.ok(err)
	b := omap.Of("status", status, "updatedAt", d.Val("updatedAt"))
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	_, err = e.s.SetTaskStatus(ctx, head, id, b)
	e.ok(err)
}

func (e *perfEnv) perf(from, to string) *omap.Map {
	e.Helper()
	head, ctx := as(uidHead, "head", "staff", "c1")
	r, err := e.s.Performance(ctx, head, from, to)
	e.ok(err)
	return r
}

func rowOf(r *omap.Map, name string) *omap.Map {
	for _, x := range r.Val("staff").([]any) {
		if m := jsval.AsMap(x); m.Val("name") == name {
			return m
		}
	}
	return nil
}

// want: các khoá của m đúng giá trị; số so tới 1e-9.
func want(t *testing.T, what string, m *omap.Map, kv ...any) {
	t.Helper()
	if m == nil {
		t.Errorf("%s: không có", what)
		return
	}
	for i := 0; i+1 < len(kv); i += 2 {
		got := m.Val(kv[i].(string))
		w, isNum := kv[i+1].(float64)
		g, gotNum := got.(float64)
		if isNum && gotNum && math.Abs(g-w) < 1e-9 {
			continue
		}
		if got != kv[i+1] {
			t.Errorf("%s: %s = %v, muốn %v", what, kv[i], got, kv[i+1])
		}
	}
}

func overviewOf(r *omap.Map) *omap.Map { return jsval.AsMap(r.Val("overview")) }
func pageKind(r *omap.Map, i int, kind string) *omap.Map {
	return jsval.AsMap(jsval.AsMap(r.Val("pages").([]any)[i]).Val(kind))
}

// Nộp cuối tháng, duyệt đầu tháng sau: tính vào ngày nộp.
func TestHieuSuatNgayNop(t *testing.T) {
	e := newPerfEnv(t)
	id := e.task()
	e.submit("2026-12-31 23:30", id, 0, uidMy) // 16:30 UTC
	want(t, "chưa duyệt", rowOf(e.perf("2026-12-01", "2026-12-31"), "Trần My"), "post", 0.0, "points", 0.0, "firstPass", nil, "stars", nil, "onTime", nil)
	e.approve("2027-01-02 09:00", id, 1, 5)
	r := e.perf("2026-12-01", "2026-12-31")
	want(t, "tháng 12", rowOf(r, "Trần My"), "post", 1.0, "points", 1.0, "stars", 5.0, "firstPass", 1.0, "onTime", 0.0, "pointsPerDay", 1.0/27)
	want(t, "tổng", overviewOf(r), "done", 1.0, "points", 1.0, "firstPass", 1.0, "postsWaiting", 1.0, "posts", 0.0)
	want(t, "page", pageKind(r, 0, "post"), "done", 1.0, "kpi", 15.0, "target", 15.0)
	r = e.perf("2027-01-01", "2027-01-31")
	want(t, "tháng 1", rowOf(r, "Trần My"), "post", 0.0, "points", 0.0)
	want(t, "tổng tháng 1", overviewOf(r), "done", 0.0, "firstPass", nil, "onSchedule", nil)
	// đánh dấu đã đăng: ngày hoàn thành không đổi, bài đăng tính vào ngày đăng
	e.drag("2027-01-03 09:00", id, "posted", "url", "https://x.vn/1")
	want(t, "tháng 12 sau khi đăng", rowOf(e.perf("2026-12-01", "2026-12-31"), "Trần My"), "post", 1.0)
	want(t, "đăng tháng 1", overviewOf(e.perf("2027-01-01", "2027-01-31")), "posts", 1.0, "postsWaiting", 0.0, "done", 0.0)
}

// Bị trả lại: tính ngày nộp lại, trễ hạn, không phải duyệt lần đầu. Dời hạn thì tính theo hạn mới. Trả nhầm rồi duyệt đúng bản đó thì không tính là bị trả.
func TestHieuSuatTraLaiVaDoiHan(t *testing.T) {
	e := newPerfEnv(t)
	id := e.task("deadline", "2026-12-28")
	e.submit("2026-12-27 10:00", id, 0, uidMy)
	e.giveBack("2026-12-27 15:00", id, 1)
	e.submit("2026-12-29 10:00", id, 1, uidMy)
	e.approve("2026-12-30 10:00", id, 2, 4)
	my := func(from, to string) *omap.Map { return rowOf(e.perf(from, to), "Trần My") }
	want(t, "ngày 27", my("2026-12-27", "2026-12-28"), "post", 0.0)
	want(t, "ngày 29", my("2026-12-29", "2026-12-29"), "post", 1.0, "onTime", 0.0, "firstPass", 0.0, "stars", 4.0)
	head, ctx := as(uidHead, "head", "staff", "c1")
	d, err := e.s.GetTask(ctx, head, id)
	e.ok(err)
	_, err = e.s.EditTask(ctx, head, id, omap.Of("updatedAt", d.Val("updatedAt"), "deadline", "2026-12-31"))
	e.ok(err)
	want(t, "dời hạn", my("2026-12-29", "2026-12-29"), "onTime", 1.0, "firstPass", 0.0)

	two := e.task()
	e.submit("2027-01-05 10:00", two, 0, uidMy)
	e.giveBack("2027-01-05 11:00", two, 1)
	e.drag("2027-01-05 12:00", two, "approved", "stars", 5.0)
	want(t, "trả nhầm", my("2027-01-05", "2027-01-05"), "post", 1.0, "firstPass", 1.0, "stars", 5.0)
}

// Hai người làm: mỗi người đủ điểm, cả phòng và page 1 việc. Vừa làm vừa viết: 1 lần. Loại tự thêm: có điểm, không có cột.
func TestHieuSuatNhieuNguoiVaLoai(t *testing.T) {
	e := newPerfEnv(t)
	e.repo.types = []*omap.Map{omap.Of("khoa", "t1", "ten", "Banner", "diem", 3.0)}
	id := e.task("type", "video", "assignees", []any{uidMy, uidVu})
	both := e.task("type", "long", "contentBy", uidMy)
	own := e.task("type", "t1")
	for _, x := range []string{id, both, own} {
		e.submit("2026-12-21 10:00", x, 0, uidMy)
		e.approve("2026-12-21 11:00", x, 1, 5)
	}
	r := e.perf("2026-12-21", "2026-12-21")
	want(t, "My", rowOf(r, "Trần My"), "video", 1.0, "long", 1.0, "points", 21.0, "firstPass", 1.0)
	want(t, "Vũ", rowOf(r, "vu"), "video", 1.0, "long", 0.0, "points", 2.0)
	want(t, "tổng", overviewOf(r), "done", 3.0, "points", 21.0)
	want(t, "page", pageKind(r, 0, "video"), "done", 1.0, "target", 1.0)
	want(t, "page không KPI", pageKind(r, 0, "long"), "done", 1.0, "kpi", 0.0, "target", 0.0)
}

// Việc chưa có bản nộp: ngày hoàn thành là lúc Head chuyển trạng thái; kéo về thì hết tính; đăng sau đó không đổi ngày.
func TestHieuSuatKeoTrangThai(t *testing.T) {
	e := newPerfEnv(t)
	id := e.task()
	day := func(d string) *omap.Map { return rowOf(e.perf(d, d), "Trần My") }
	e.drag("2026-12-21 10:00", id, "approved")
	want(t, "duyệt", day("2026-12-21"), "post", 1.0, "stars", nil, "firstPass", 1.0)
	e.drag("2026-12-23 10:00", id, "posted", "url", "https://x.vn/1")
	want(t, "đăng", day("2026-12-21"), "post", 1.0)
	want(t, "ngày đăng", day("2026-12-23"), "post", 0.0)
	e.drag("2026-12-24 10:00", id, "approved")
	want(t, "về Đã duyệt", day("2026-12-21"), "post", 1.0)
	for _, st := range []string{"todo", "doing", "review", "fix"} {
		e.drag("2026-12-25 10:00", id, st, "reason", "sửa")
		if v := e.repo.tasks[0].Val("hoan_thanh_luc"); v != nil {
			t.Errorf("%s còn ngày hoàn thành %v", st, v)
		}
	}
	want(t, "kéo về", day("2026-12-21"), "post", 0.0)
	e.drag("2026-12-26 10:00", id, "posted", "url", "https://x.vn/2")
	want(t, "đăng thẳng", day("2026-12-26"), "post", 1.0)
}

// Giờ làm: lượt đã dừng bắt đầu trong kỳ, kể cả việc chưa duyệt; bỏ lượt đang chạy và việc đã xoá.
func TestHieuSuatGioLam(t *testing.T) {
	e := newPerfEnv(t)
	id, gone := e.task(), e.task()
	add := func(task float64, from, to string) {
		row := omap.Of("cong_viec_id", task, "tai_khoan_id", uidMy, "ten", "Trần My", "bat_dau", jsval.ToISOString(at(t, from)), "ket_thuc", nil)
		if to != "" {
			row.Set("ket_thuc", jsval.ToISOString(at(t, to)))
		}
		e.repo.sessions = append(e.repo.sessions, row)
	}
	add(1, "2026-12-21 23:00", "2026-12-22 01:30")
	add(1, "2026-12-20 23:59", "2026-12-21 01:00")
	add(1, "2026-12-21 09:00", "")
	add(2, "2026-12-21 09:00", "2026-12-21 10:00")
	e.repo.tasks[1].Set("xoa_luc", "2026-12-21T00:00:00.000Z")
	_, _ = id, gone
	want(t, "giờ", rowOf(e.perf("2026-12-21", "2026-12-21"), "Trần My"), "hours", 2.5, "hoursPerPoint", nil, "points", 0.0)
}

// Đăng đúng lịch: bài không có lịch thì không xét; bài tới lịch chưa đăng chỉ tính tới hôm nay.
func TestHieuSuatLichDang(t *testing.T) {
	e := newPerfEnv(t)
	plan := func(day string) string { return e.task("publishDate", day) }
	a, b, c := plan("2026-12-22"), plan("2026-12-21"), e.task()
	plan("2026-12-24")
	plan("2026-12-26")
	for _, id := range []string{a, b, c} {
		e.drag("2026-12-22 23:00", id, "posted", "url", "https://x.vn/1")
	}
	e.now = at(t, "2026-12-25 00:30") // 24/12 theo UTC
	want(t, "lịch", overviewOf(e.perf("2026-12-01", "2026-12-31")), "posts", 3.0, "onSchedule", 0.5, "overdue", 1.0)
	e.now = at(t, "2026-12-26 00:30")
	want(t, "hôm sau", overviewOf(e.perf("2026-12-01", "2026-12-31")), "overdue", 2.0)
}

// Ai có dòng: Content, Media, chưa xếp; không có Head, Ads, CTV, người nghỉ từ ngày đầu kỳ, tài khoản khoá không có việc.
func TestHieuSuatAiCoDong(t *testing.T) {
	e := newPerfEnv(t)
	staff := func(uid any, name, pos, st string, left any) {
		e.repo.staff = append(e.repo.staff, omap.Of("id", float64(len(e.repo.staff)+1), "tai_khoan_id", uid, "ten", name, "vi_tri", pos, "trang_thai", st, "ngay_nghi", left))
	}
	staff(uidHead, "Lê Head", "head", "work", nil)
	staff(uidMy, "Trần My", "media", "left", "2026-12-21")
	staff(nil, "Hoàng", "intern_media", "trial", nil)
	staff(nil, "Đại", "ctv", "work", nil)
	names := func(r *omap.Map) string {
		out := []string{}
		for _, x := range r.Val("staff").([]any) {
			out = append(out, jsval.Str(jsval.AsMap(x).Val("name"))+"/"+jsval.Str(jsval.AsMap(x).Val("status")))
		}
		return strings.Join(out, " ")
	}
	if got := names(e.perf("2026-12-20", "2026-12-31")); got != "Trần My/left vu/work Hoàng/trial" {
		t.Errorf("giữa kỳ: %s", got)
	}
	if got := names(e.perf("2026-12-21", "2026-12-31")); got != "vu/work Hoàng/trial" {
		t.Errorf("nghỉ đúng ngày đầu kỳ: %s", got)
	}
	// việc của Head, CTV, người không tài khoản, tài khoản đã khoá, tài khoản đã xoá
	id := e.task()
	e.repo.people = nil
	for _, p := range [][2]any{{uidHead, "Lê Head"}, {nil, "Đại"}, {nil, "Hoàng"}, {uidKhoa, "Đã Khoá"}, {nil, "Người Cũ"}} {
		e.repo.people = append(e.repo.people, omap.Of("id", 1.0, "cong_viec_id", 1.0, "tai_khoan_id", p[0], "ten", p[1], "vai_tro", roleDoer))
	}
	e.drag("2026-12-22 10:00", id, "approved")
	r := e.perf("2026-12-21", "2026-12-31")
	if got := names(r); got != "vu/work Hoàng/trial Người Cũ/work Đã Khoá/work" {
		t.Errorf("có việc: %s", got)
	}
	want(t, "Hoàng", rowOf(r, "Hoàng"), "post", 1.0, "position", "Intern Media")
	want(t, "tổng", overviewOf(r), "done", 1.0, "points", 1.0)
}

// Trùng tên giữa người không có tài khoản: không ai mất dòng, việc không tính hai lần.
func TestHieuSuatTrungTen(t *testing.T) {
	e := newPerfEnv(t)
	for i, x := range [][3]any{{"media", "left", "2026-01-01"}, {"media", "work", nil}, {"content", "trial", nil}, {"ctv", "work", nil}} {
		e.repo.staff = append(e.repo.staff, omap.Of("id", float64(i+1), "tai_khoan_id", nil, "ten", "Minh", "vi_tri", x[0], "trang_thai", x[1], "ngay_nghi", x[2]))
	}
	id := e.task()
	e.repo.people = []*omap.Map{omap.Of("id", 1.0, "cong_viec_id", 1.0, "tai_khoan_id", nil, "ten", "Minh", "vai_tro", roleDoer)}
	e.drag("2026-12-22 10:00", id, "approved")
	got := []string{}
	for _, x := range e.perf("2026-12-01", "2026-12-31").Val("staff").([]any) {
		if m := jsval.AsMap(x); m.Val("name") == "Minh" {
			got = append(got, jsval.Str(m.Val("position"))+" "+jsval.Str(m.Val("points")))
		}
	}
	if s := strings.Join(got, ", "); s != "Media 1, Content Creator 0" {
		t.Errorf("trùng tên: %s", s)
	}
}

// Cắt theo người gọi ở máy chủ; nhân viên không nhận tên người khác.
func TestHieuSuatQuyen(t *testing.T) {
	e := newPerfEnv(t)
	id := e.task("assignees", []any{uidMy, uidVu})
	e.drag("2026-12-22 10:00", id, "approved")
	e.s.access = fakeAccess{uidHead: {"view", "create"}, uidMy: {"view"}, uidVu: {"view"}, uidQS: {"view"}, uidKhoa: {"create"}}
	e.repo.staff = []*omap.Map{omap.Of("id", 1.0, "tai_khoan_id", uidVu, "ten", "Vũ", "vi_tri", "ads", "trang_thai", "work")}
	get := func(uid, role, ct string) (*omap.Map, error) {
		a, ctx := as(uid, "x", role, ct)
		return e.s.Performance(ctx, a, "2026-12-01", "2026-12-31")
	}
	r, err := get(uidMy, "staff", "c1")
	e.ok(err)
	want(t, "My", r, "scope", "own", "canEdit", false)
	if s := str(t, r); len(r.Val("staff").([]any)) != 1 || strings.Contains(s, "Head") || strings.Contains(s, uidVu) || strings.Contains(s, `"vu"`) {
		t.Errorf("My thấy: %s", s)
	}
	for uid, scope := range map[string]string{uidVu: "none", uidQS: "own"} { // ads; người phòng khác không có dòng của mình
		r, err = get(uid, "staff", "c1")
		e.ok(err)
		want(t, scope, r, "scope", scope)
		if len(r.Val("staff").([]any)) != 0 || overviewOf(r).Val("done") != 1.0 {
			t.Errorf("%s: %s", scope, str(t, r))
		}
	}
	r, err = get(uidSup, "super", "c1")
	e.ok(err)
	want(t, "super", r, "scope", "all", "canEdit", true)
	for _, c := range []struct {
		uid, role, ct string
		code          int
	}{{uidKhoa, "staff", "c1", 403}, {uidSup, "super", "", 400}, {uidHead, "staff", "", 403}} {
		if _, err := get(c.uid, c.role, c.ct); status(err) != c.code {
			t.Errorf("%v: %v", c, err)
		}
	}
	if _, err := e.s.Performance(context.Background(), nil, "2026-12-01", "2026-12-31"); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	head, ctx := as(uidHead, "head", "staff", "c1")
	for _, p := range [][2]string{{"", ""}, {"2026-12-01", ""}, {"2026-02-30", "2026-03-01"}, {"2026-12-02", "2026-12-01"}, {"2026-01-01", "2027-01-02"}, {"x", "2026-12-01"}} {
		if _, err := e.s.Performance(ctx, head, p[0], p[1]); status(err) != 400 {
			t.Errorf("kỳ %v: %v", p, err)
		}
	}
	if _, err := e.s.Performance(ctx, head, "2026-01-01", "2027-01-01"); err != nil {
		t.Errorf("366 ngày: %v", err)
	}
}

func TestKPITheoKy(t *testing.T) {
	for _, c := range []struct {
		from, to           string
		kpi, target, wdays float64
	}{
		{"2026-12-01", "2026-12-31", 15, 15, 27}, {"2026-12-01", "2026-12-16", 15, 8, 14}, {"2026-12-20", "2026-12-20", 15, 1, 0},
		{"2026-11-16", "2026-12-31", 26, 39, 40}, // nửa tháng 11 + cả tháng 12
		{"2026-01-01", "2026-12-31", 8, 96, 313}, {"2026-12-01", "2026-12-31", 0, 0, 27},
	} {
		p, err := parsePeriod(c.from, c.to)
		if err != nil {
			t.Fatal(err)
		}
		if got := (targets{cell{kindPage, "x", "post"}: {{"2025-01", c.kpi}}}).target(cell{kindPage, "x", "post"}, p.shares()); got != c.target || p.workdays() != c.wdays {
			t.Errorf("%+v: %v, %v ngày", c, got, p.workdays())
		}
	}
}
