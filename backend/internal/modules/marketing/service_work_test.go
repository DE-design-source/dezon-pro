package marketing

import (
	"context"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// workSvc: service có đồng hồ giả (tua bằng con trỏ trả về) và 2 việc: 1 = My + Vũ làm, 2 = My viết content, Vũ làm.
func workSvc(t *testing.T) (*Service, *fakeRepo, *time.Time) {
	t.Helper()
	s, repo := newSvc()
	now := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	head, ctx := as(uidHead, "head", "staff", "c1")
	for _, b := range []*omap.Map{body("assignees", []any{uidMy, uidVu}), body("assignees", []any{uidVu}, "contentBy", uidMy)} {
		if _, err := s.CreateTask(ctx, head, b); err != nil {
			t.Fatal(err)
		}
	}
	return s, repo, &now
}

func sub(last float64, kv ...any) *omap.Map {
	b := omap.Of("lastVersion", last, "caption", "Bài đăng")
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

// Danh sách kèm giờ làm: giờ của mọi người, của riêng người xem, lượt đang chạy; việc chưa ai bấm giờ thì 0.
func TestGioLamTrongDanhSach(t *testing.T) {
	s, _, now := workSvc(t)
	my, ctx := as(uidMy, "my", "staff", "c1")
	vu, ctxVu := as(uidVu, "vu", "subadmin", "c1")
	step := func(_ *omap.Map, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	work := func(c context.Context, a *actor.Actor) []string {
		t.Helper()
		l, err := s.ListTasks(c, a)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, x := range jsval.AsArray(l.Val("tasks")) {
			out = append(out, str(t, jsval.AsMap(x).Val("work")))
		}
		return out
	}
	step(s.StartTask(ctx, my, "1"))
	step(s.StartTask(ctxVu, vu, "1"))
	*now = now.Add(10 * time.Minute)
	step(s.PauseTask(ctx, my, "1"))
	const none = `{"doneMs":0,"openAt":[],"myMs":0,"myLastAt":null}`
	if got := work(ctx, my); got[0] != `{"doneMs":600000,"openAt":["2026-12-25T08:00:00.000Z"],"myMs":600000,"myLastAt":"2026-12-25T08:10:00.000Z"}` || got[1] != none {
		t.Errorf("My xem: %v", got)
	}
	if got := work(ctxVu, vu); got[0] != `{"doneMs":600000,"openAt":["2026-12-25T08:00:00.000Z"],"myMs":0,"myLastAt":null}` {
		t.Errorf("Vũ xem: %v", got)
	}
}

// Bắt đầu -> Đang làm, có giờ; bấm lặp không thêm lượt; tạm dừng rồi tiếp tục thành 2 lượt đúng giờ.
func TestBamGio(t *testing.T) {
	s, repo, now := workSvc(t)
	my, ctx := as(uidMy, "my", "staff", "c1")
	step := func(fn func(context.Context) (*omap.Map, error)) *omap.Map {
		t.Helper()
		r, err := fn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	start := func(c context.Context) (*omap.Map, error) { return s.StartTask(c, my, "1") }
	pause := func(c context.Context) (*omap.Map, error) { return s.PauseTask(c, my, "1") }

	step(pause) // chưa chạy: không đổi gì
	if len(repo.sessions) != 0 || repo.tasks[0].Val("trang_thai") != "todo" {
		t.Fatal("tạm dừng khi chưa chạy đã ghi")
	}
	r := step(start)
	if r.Val("status") != "doing" || r.Val("canWork") != true {
		t.Errorf("sau Bắt đầu: %s", str(t, r))
	}
	*now = now.Add(10 * time.Minute)
	step(start)
	l, err := s.ListTasks(ctx, my)
	if err != nil || str(t, l.Val("running")) != `{"taskId":1,"startedAt":"2026-12-25T08:00:00.000Z"}` {
		t.Errorf("running: %s %v", str(t, l.Val("running")), err)
	}
	if r = step(pause); r.Val("status") != "doing" {
		t.Error("tạm dừng không được đổi trạng thái")
	}
	*now = now.Add(5 * time.Minute)
	step(pause)
	r = step(start)
	who := `{"user":{"id":"` + uidMy + `","username":"my","name":"Trần My"},`
	want := `[` + who + `"startedAt":"2026-12-25T08:00:00.000Z","endedAt":"2026-12-25T08:10:00.000Z"},` +
		who + `"startedAt":"2026-12-25T08:15:00.000Z","endedAt":null}]`
	if got := str(t, r.Val("sessions")); got != want {
		t.Errorf("lượt giờ:\n%s\nmuốn:\n%s", got, want)
	}
}

// Bắt đầu việc khác: việc trước tự tạm dừng, vẫn Đang làm; đồng hồ của người khác không đổi.
func TestMoiNguoiMotDongHo(t *testing.T) {
	s, repo, now := workSvc(t)
	my, ctxM := as(uidMy, "my", "staff", "c1")
	vu, ctxV := as(uidVu, "vu", "subadmin", "c1")
	if _, err := s.StartTask(ctxM, my, "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartTask(ctxV, vu, "1"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(time.Hour)
	if _, err := s.StartTask(ctxM, my, "2"); err != nil { // My là người viết content của việc 2
		t.Fatal(err)
	}
	if o := repo.open(0, uidMy); len(o) != 1 || o[0].Val("cong_viec_id") != 2.0 {
		t.Errorf("My đang chạy: %v", o)
	}
	if o := repo.open(1, uidVu); len(o) != 1 {
		t.Error("đồng hồ của Vũ bị dừng theo")
	}
	if repo.tasks[0].Val("trang_thai") != "doing" || repo.sessions[0].Val("ket_thuc") != "2026-12-25T09:00:00.000Z" {
		t.Errorf("việc 1: %s, %s", str(t, repo.tasks[0]), str(t, repo.sessions[0]))
	}
	if _, err := s.PauseTask(ctxM, my, "1"); err != nil || len(repo.open(2, uidMy)) != 1 {
		t.Errorf("tạm dừng việc 1 làm dừng việc 2: %v", err)
	}
}

// Nộp: Chờ duyệt, đóng đồng hồ của mọi người trong việc, đủ nội dung; sau đó không bấm giờ / nộp tiếp được; trả lại thì nộp bản v2.
func TestNopDuyet(t *testing.T) {
	s, repo, _ := workSvc(t)
	my, ctxM := as(uidMy, "my", "staff", "c1")
	vu, ctxV := as(uidVu, "vu", "subadmin", "c1")
	if _, err := s.StartTask(ctxM, my, "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartTask(ctxV, vu, "1"); err != nil {
		t.Fatal(err)
	}
	r, err := s.SubmitTask(ctxM, my, "1", sub(0, "caption", " Bài Tết ", "note", "xem giúp", "items", []any{
		omap.Of("kind", "file", "name", "a.png", "url", "/files/docs/1-a.png", "size", 1200.0),
		omap.Of("kind", "link", "name", "", "url", "https://www.canva.com/design/x?y=1", "size", 5.0, "thua", "x"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"version":1,"caption":"Bài Tết","note":"xem giúp","items":[{"kind":"file","name":"a.png","url":"/files/docs/1-a.png","size":1200},` +
		`{"kind":"link","name":"www.canva.com","url":"https://www.canva.com/design/x?y=1","size":null}],` +
		`"by":{"id":"` + uidMy + `","username":"my","name":"Trần My"},"at":"2026-12-25T08:00:00.000Z","review":null}]`
	if got := str(t, r.Val("submissions")); got != want {
		t.Errorf("bản nộp:\n%s\nmuốn:\n%s", got, want)
	}
	if r.Val("status") != "review" || r.Val("canWork") != false || len(repo.open(1, "")) != 0 {
		t.Errorf("sau nộp: %s, còn %d đồng hồ", str(t, r), len(repo.open(1, "")))
	}
	head, ctxL := as(uidHead, "head", "staff", "c1")
	if l, err := s.GetTask(ctxL, head, "1"); err != nil || str(t, l.Val("submissions")) != want || l.Val("canWork") != false {
		t.Errorf("Head xem: %v %v", l, err)
	}
	for _, st := range []string{"review", "approved", "posted"} {
		repo.tasks[0].Set("trang_thai", st)
		if _, err := s.StartTask(ctxV, vu, "1"); status(err) != 409 {
			t.Errorf("%s bắt đầu: %v", st, err)
		}
		if _, err := s.SubmitTask(ctxV, vu, "1", sub(1)); status(err) != 409 {
			t.Errorf("%s nộp: %v", st, err)
		}
	}
	repo.tasks[0].Set("trang_thai", "fix")
	for _, last := range []float64{0, 2} {
		if _, err := s.SubmitTask(ctxV, vu, "1", sub(last)); status(err) != 409 {
			t.Errorf("nộp khi thấy %v bản: %v", last, err)
		}
	}
	if len(repo.submissions) != 1 || len(repo.sessions) != 2 || repo.tasks[0].Val("trang_thai") != "fix" {
		t.Fatal("bị từ chối mà vẫn ghi")
	}
	if r, err = s.SubmitTask(ctxV, vu, "1", sub(1)); err != nil || len(r.Val("submissions").([]any)) != 2 || r.Val("status") != "review" {
		t.Errorf("bản v2: %v %v", r, err)
	}
	// chưa bấm giờ vẫn nộp được
	if _, err := s.SubmitTask(ctxV, vu, "2", sub(0)); err != nil {
		t.Errorf("nộp khi chưa bấm giờ: %v", err)
	}
}

// Việc sang Chờ duyệt mà chưa có bản nộp (kéo thẻ, nhập từ Lark): người của việc vẫn nộp được bản đầu, việc ở Chờ duyệt; có bản rồi thì thôi.
func TestNopKhiChoDuyetChuaCoBan(t *testing.T) {
	s, repo, _ := workSvc(t)
	vu, ctx := as(uidVu, "vu", "subadmin", "c1")
	repo.tasks[1].Set("trang_thai", "review")
	if d, err := s.GetTask(ctx, vu, "2"); err != nil || d.Val("canSubmit") != true {
		t.Fatalf("chưa có bản: canSubmit %v %v", d, err)
	}
	r, err := s.SubmitTask(ctx, vu, "2", sub(0))
	if err != nil || r.Val("status") != "review" || len(r.Val("submissions").([]any)) != 1 || r.Val("canSubmit") != false {
		t.Fatalf("nộp bản đầu: %v %v", r, err)
	}
	if _, err := s.SubmitTask(ctx, vu, "2", sub(1)); status(err) != 409 || len(repo.submissions) != 1 {
		t.Errorf("đã có bản vẫn nộp: %v", err)
	}
}

// Người ngoài việc (kể cả Head, super), không có quyền xem, chưa đăng nhập, mã việc lạ: từ chối, kho không đổi.
func TestThaoTacBiTuChoi(t *testing.T) {
	s, repo, _ := workSvc(t)
	acts := map[string]func(uid, u, role, ct, id string) error{
		"bắt đầu": func(uid, u, role, ct, id string) error {
			a, c := as(uid, u, role, ct)
			_, e := s.StartTask(c, a, id)
			return e
		},
		"tạm dừng": func(uid, u, role, ct, id string) error {
			a, c := as(uid, u, role, ct)
			_, e := s.PauseTask(c, a, id)
			return e
		},
		"nộp": func(uid, u, role, ct, id string) error {
			a, c := as(uid, u, role, ct)
			_, e := s.SubmitTask(c, a, id, sub(0))
			return e
		},
	}
	for name, do := range acts {
		for _, c := range []struct {
			uid, u, role, ct, id string
			want                 int
		}{
			{uidHead, "head", "staff", "c1", "1", 403}, {uidSup, "sup", "super", "c1", "1", 403}, {uidQS, "qs", "staff", "c1", "1", 403},
			{uidMy, "my", "staff", "c1", "99", 404}, {uidMy, "my", "staff", "c1", "abc", 404}, {uidMy, "my", "staff", "c1", "1.5", 404},
			{uidSup, "sup", "super", "", "1", 404},
		} {
			if c.role == "super" && c.ct != "" && name == "nộp" { // quản trị nộp được mọi việc của công ty: TestGiaoViecCtv
				continue
			}
			if err := do(c.uid, c.u, c.role, c.ct, c.id); status(err) != c.want {
				t.Errorf("%s %s việc %s: %v, muốn %d", c.u, name, c.id, err, c.want)
			}
		}
	}
	for _, e := range []error{
		func() error { _, e := s.GetTask(context.Background(), nil, "1"); return e }(),
		func() error { _, e := s.StartTask(context.Background(), nil, "1"); return e }(),
		func() error { _, e := s.SubmitTask(context.Background(), nil, "1", sub(0)); return e }(),
	} {
		if status(e) != 401 {
			t.Errorf("chưa đăng nhập: %v", e)
		}
	}
	qs, ctx := as(uidQS, "qs", "staff", "c1")
	if _, err := s.GetTask(ctx, qs, "1"); status(err) != 403 {
		t.Errorf("không có quyền xem: %v", err)
	}
	// được giao nhưng bị bỏ quyền xem tab
	s.access = fakeAccess{}
	for name, do := range acts {
		if err := do(uidMy, "my", "staff", "c1", "1"); status(err) != 403 {
			t.Errorf("người của việc không xem được tab, %s: %v", name, err)
		}
	}
	if len(repo.sessions)+len(repo.submissions) != 0 || repo.tasks[0].Val("trang_thai") != "todo" {
		t.Error("bị từ chối mà vẫn ghi")
	}
}

func TestKiemDuLieuNop(t *testing.T) {
	file := func(kv ...any) []any {
		m := omap.Of("kind", "file", "name", "a.png", "url", "/files/docs/a.png")
		for i := 0; i+1 < len(kv); i += 2 {
			m.Set(kv[i].(string), kv[i+1])
		}
		return []any{m}
	}
	link := func(u string) []any { return []any{omap.Of("kind", "link", "name", "x", "url", u)} }
	many := []any{}
	for i := 0; i < 21; i++ {
		many = append(many, file()[0])
	}
	const empty, noLast = "Cần ít nhất 1 file, link hoặc caption", "Thiếu số bản đã nộp (lastVersion)"
	for _, c := range []struct {
		name string
		b    *omap.Map
		msg  string
	}{
		{"không có thân", nil, noLast},
		{"lastVersion chữ", sub(0, "lastVersion", "0"), noLast},
		{"lastVersion âm", sub(-1), noLast},
		{"lastVersion lẻ", sub(0.5), noLast},
		{"trống", sub(0, "caption", "  "), empty},
		{"chỉ có ghi chú", sub(0, "caption", "", "note", "xem giúp"), empty},
		{"quá 20 mục", sub(0, "items", many), "Mỗi bản tối đa 20 file, link"},
		{"items không phải mảng", sub(0, "items", "x"), msgBadFile},
		{"mục không phải object", sub(0, "items", []any{"x"}), msgBadFile},
		{"loại lạ", sub(0, "items", file("kind", "img")), msgBadFile},
		{"file ngoài kho", sub(0, "items", file("url", "https://abc.vn/a.png")), msgBadFile},
		{"file leo thư mục", sub(0, "items", file("url", "/files/../.env")), msgBadFile},
		{"file không tên", sub(0, "items", file("name", " ")), msgBadFile},
		{"file tên dài", sub(0, "items", file("name", strings.Repeat("a", 201))), msgBadFile},
		{"file cỡ âm", sub(0, "items", file("size", -1.0)), msgBadFile},
		{"link javascript", sub(0, "items", link("javascript:alert(1)")), msgBadLink},
		{"link thiếu http", sub(0, "items", link("drive.google.com/x")), msgBadLink},
		{"link trống", sub(0, "items", link("")), msgBadLink},
		{"link dài", sub(0, "items", link("https://a.vn/"+strings.Repeat("a", 2000))), msgBadLink},
		{"caption dài", sub(0, "caption", strings.Repeat("ế", 10001)), "Caption tối đa 10000 ký tự"},
		{"ghi chú dài", sub(0, "note", strings.Repeat("ế", 1001)), "Ghi chú tối đa 1000 ký tự"},
	} {
		s, repo, _ := workSvc(t)
		a, ctx := as(uidMy, "my", "staff", "c1")
		_, err := s.SubmitTask(ctx, a, "1", c.b)
		if status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%s: %v, muốn %q", c.name, err, c.msg)
		}
		if len(repo.submissions) != 0 || repo.tasks[0].Val("trang_thai") != "todo" {
			t.Errorf("%s: đã ghi", c.name)
		}
	}
	for name, b := range map[string]*omap.Map{
		"đúng giới hạn": sub(0, "caption", strings.Repeat("ế", 10000), "note", strings.Repeat("ế", 1000), "items", many[:20]),
		"chỉ file":      sub(0, "caption", "", "items", file()),
		"chỉ link":      sub(0, "caption", nil, "items", link("HTTPS://drive.google.com/x")),
	} {
		s, _, _ := workSvc(t)
		a, ctx := as(uidMy, "my", "staff", "c1")
		if _, err := s.SubmitTask(ctx, a, "1", b); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
