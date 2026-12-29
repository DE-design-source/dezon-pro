package marketing

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ctvSvc: hai cộng tác viên cùng tên Hoàng (11, 12), Đại đã nghỉ (13), Lan thêm tay nhưng không phải CTV (14), Vũ là CTV có tài khoản.
func ctvSvc() (*Service, *fakeRepo) {
	s, r := staffSvc()
	row := func(id float64, uid any, name, pos, st string, leave any) *omap.Map {
		return omap.Of("id", id, "tai_khoan_id", uid, "ten", name, "vi_tri", pos, "nhom", "ALL", "trang_thai", st, "ngay_nghi", leave, "cap_nhat", "t")
	}
	r.staff = []*omap.Map{row(11, nil, "Hoàng", "ctv", stWork, nil), row(12, nil, "Hoàng", "ctv", stWork, nil),
		row(13, nil, "Đại", "ctv", stLeft, "2026-12-01"), row(14, nil, "Lan", "media", stWork, nil), row(15, uidVu, "vu", "ctv", stWork, nil)}
	return s, r
}

// Head giao việc cho CTV không có tài khoản, nộp thay rồi duyệt: việc ghi tên CTV, không có giờ làm; người khác không nộp thay được.
func TestGiaoViecCtv(t *testing.T) {
	s, r := ctvSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	my, mctx := as(uidMy, "my", "staff", "c1")

	m, err := s.Members(ctx, head)
	if got := str(t, m.Val("ctvs")); err != nil || got != `[{"id":"s:11","name":"Hoàng","team":"ALL"},{"id":"s:12","name":"Hoàng","team":"ALL"}]` {
		t.Fatalf("ctvs: %s %v", got, err)
	}
	for _, id := range []string{"s:13", "s:14", "s:99", "s:0", "s:x"} { // đã nghỉ, không phải CTV, không có trong công ty
		if _, err := s.CreateTask(ctx, head, body("assignees", []any{id})); status(err) != 400 || len(r.tasks) != 0 {
			t.Errorf("%s: %v", id, err)
		}
	}
	if _, err := s.CreateTask(ctx, head, body("contentBy", "s:11")); status(err) != 400 {
		t.Errorf("CTV viết content: %v", err)
	}
	x, err := s.CreateTask(ctx, head, body("assignees", []any{"s:12"}, "contentBy", nil, "type", "video"))
	if err != nil {
		t.Fatal(err)
	}
	if got := str(t, x.Val("assignees")); got != `[{"id":"s:12","username":"","name":"Hoàng"}]` {
		t.Errorf("người làm: %s", got)
	}
	flags := func(name string, d *omap.Map, work, submit bool) {
		t.Helper()
		if d.Val("canWork") != work || d.Val("canSubmit") != submit {
			t.Errorf("%s: canWork %v, canSubmit %v", name, d.Val("canWork"), d.Val("canSubmit"))
		}
	}
	d, _ := s.GetTask(ctx, head, "1")
	flags("Head", d, false, true)
	d, _ = s.GetTask(mctx, my, "1")
	flags("My", d, false, false)

	send := omap.Of("lastVersion", 0.0, "items", []any{omap.Of("kind", "link", "url", "https://drive.google.com/x")})
	if _, err := s.SubmitTask(mctx, my, "1", send); status(err) != 403 || len(r.submissions) != 0 || r.tasks[0].Val("trang_thai") != "todo" {
		t.Errorf("nhân viên nộp thay: %v", err)
	}
	if _, err := s.StartTask(ctx, head, "1"); status(err) != 403 || len(r.sessions) != 0 {
		t.Errorf("Head bấm giờ thay: %v", err)
	}
	if d, err = s.SubmitTask(ctx, head, "1", send); err != nil {
		t.Fatal(err)
	}
	flags("đang chờ duyệt", d, false, false)
	if by := jsval.AsMap(jsval.AsMap(d.Val("submissions").([]any)[0]).Val("by")); by.Val("id") != uidHead {
		t.Errorf("bản nộp phải ghi người nộp thật: %s", str(t, by))
	}
	if _, err := s.SubmitTask(ctx, head, "1", send); status(err) != 409 {
		t.Errorf("nộp lại bản cũ: %v", err)
	}
	if _, err := s.ApproveTask(ctx, head, "1", omap.Of("lastVersion", 1.0, "stars", 5.0)); err != nil {
		t.Fatal(err)
	}
	if len(r.sessions) != 0 || r.people[0].Val("nhan_su_id") != 12.0 || r.people[0].Val("tai_khoan_id") != nil {
		t.Errorf("việc phải gắn đúng người, không có giờ làm: %s", str(t, r.people))
	}

	// việc chỉ có người có tài khoản: Head nộp được, nhân viên ngoài việc có ô Tạo thì không
	if _, err := s.CreateTask(ctx, head, body("contentBy", nil)); err != nil {
		t.Fatal(err)
	}
	d, _ = s.GetTask(ctx, head, "2")
	flags("Head, việc của người có tài khoản", d, false, true)
	sup, sctx := as(uidSup, "sup", "super", "c1")
	d, _ = s.GetTask(sctx, sup, "2")
	flags("super", d, false, true)
	giver, gctx := as(uidHead, "head", "staff", "c1") // có ô Tạo nhưng không phải tài khoản quản trị
	d, _ = s.GetTask(gctx, giver, "2")
	flags("nhân viên có ô Tạo", d, false, false)
	if _, err := s.SubmitTask(gctx, giver, "2", send); status(err) != 403 {
		t.Errorf("nhân viên có ô Tạo nộp thay người có tài khoản: %v", err)
	}
	who := r.people[len(r.people)-1].Val("tai_khoan_id")
	r.people[len(r.people)-1].Set("tai_khoan_id", nil) // tài khoản bị xoá, việc chỉ còn tên
	d, _ = s.GetTask(gctx, giver, "2")
	flags("nhân viên có ô Tạo, việc chỉ còn tên", d, false, true)
	r.people[len(r.people)-1].Set("tai_khoan_id", who)
	if d, err = s.SubmitTask(ctx, head, "2", send); err != nil || d.Val("status") != "review" {
		t.Errorf("Head nộp việc của người có tài khoản: %v", err)
	}
}

// Sửa người làm: thêm, bớt CTV; CTV đã nghỉ giữ được trong việc cũ nhưng không thêm mới được, kể cả khi có tài khoản.
func TestSuaNguoiLamCtv(t *testing.T) {
	s, r := ctvSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	if _, err := s.CreateTask(ctx, head, body("assignees", []any{"s:11"}, "contentBy", nil)); err != nil {
		t.Fatal(err)
	}
	edit := func(ids ...any) (*omap.Map, error) {
		return s.EditTask(ctx, head, "1", omap.Of("updatedAt", r.tasks[0].Val("cap_nhat"), "assignees", ids))
	}
	d, err := edit("s:11", "s:12", uidMy)
	if err != nil || len(d.Val("assignees").([]any)) != 3 {
		t.Fatalf("thêm: %v", err)
	}
	if h := str(t, d.Val("history")); !containsAll(h, "thêm người làm: Hoàng, Trần My") {
		t.Errorf("lịch sử: %s", h)
	}
	r.staff[0].Set("trang_thai", stLeft).Set("ngay_nghi", "2026-12-26") // Hoàng (11) nghỉ từ hôm nay
	r.staff[4].Set("trang_thai", stLeft).Set("ngay_nghi", "2026-12-01") // Vũ, CTV có tài khoản
	if d, err = edit("s:11", uidMy); err != nil || len(d.Val("assignees").([]any)) != 2 {
		t.Errorf("giữ người đã nghỉ, bỏ s:12: %v", err)
	}
	if _, err = edit(uidMy); err != nil {
		t.Errorf("bỏ người đã nghỉ: %v", err)
	}
	n := len(r.people)
	for _, id := range []any{"s:11", uidVu} {
		if _, err := edit(uidMy, id); status(err) != 400 || len(r.people) != n {
			t.Errorf("thêm lại người đã nghỉ %v: %v", id, err)
		}
	}
	m, _ := s.Members(ctx, head)
	if got := str(t, m); containsAll(got, "s:11") || containsAll(got, uidVu) {
		t.Errorf("người đã nghỉ còn trong ô chọn: %s", got)
	}
}

// Hai người thêm tay cùng tên: việc của ai người nấy ở Hiệu suất và khi nối tài khoản; việc cũ chỉ có tên thì không đoán.
func TestCtvTrungTen(t *testing.T) {
	s, r := ctvSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	for _, x := range r.staff[:2] {
		x.Set("vi_tri", "media") // nhóm có trong bảng Theo nhân sự
	}
	task := func(id float64, staff any) {
		r.tasks = append(r.tasks, omap.Of("id", id, "trang", "decox", "loai", "video", "han", "2026-12-20", "trang_thai", "approved", "hoan_thanh_luc", "2026-12-10T03:00:00.000Z"))
		r.people = append(r.people, omap.Of("id", id, "cong_viec_id", id, "tai_khoan_id", nil, "nhan_su_id", staff, "ten", "Hoàng", "vai_tro", roleDoer))
	}
	task(1, 12.0)
	task(2, 12.0)
	task(3, 11.0)
	points := func() (out []any) {
		t.Helper()
		p, err := s.Performance(ctx, head, "2026-12-01", "2026-12-31")
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range p.Val("staff").([]any) {
			if m := x.(*omap.Map); m.Val("name") == "Hoàng" {
				out = append(out, m.Val("points"))
			}
		}
		return out
	}
	if got := points(); len(got) != 2 || got[0] != 2.0 || got[1] != 4.0 {
		t.Errorf("điểm từng người: %v", got)
	}
	link := func() (*omap.Map, error) {
		return s.LinkStaff(ctx, head, "12", omap.Of("userId", uidMy, "updatedAt", "t"))
	}
	task(4, nil) // việc cũ chỉ có tên
	if _, err := link(); status(err) != 409 {
		t.Errorf("việc chỉ có tên, hai người cùng tên: %v", err)
	}
	r.tasks, r.people = r.tasks[:3], r.people[:3]
	out, err := link()
	if err != nil || jsval.ToNumber(out.Val("tasks")) != 2 {
		t.Fatalf("nối: %v %v", out, err)
	}
	for i, want := range []any{uidMy, uidMy, nil} {
		p := r.people[i]
		if p.Val("tai_khoan_id") != want || (want != nil) != (p.Val("nhan_su_id") == nil) {
			t.Errorf("việc %d sau khi nối: %s", i+1, str(t, p))
		}
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
