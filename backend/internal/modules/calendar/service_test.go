package calendar

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var fixedNow = time.Date(2026, 9, 21, 3, 0, 0, 0, time.UTC)

func newSvc(repo *fakeRepo, acc fakeAccess, sales *fakeSales) *Service {
	d := Deps{Repo: repo, Access: acc, Now: func() time.Time { return fixedNow }}
	if sales != nil {
		d.Sales = sales
	}
	return New(d)
}

func evBody(kv ...any) *omap.Map {
	b := omap.Of("title", "Họp tuần", "date", "2026-09-22", "start", "09:00", "end", "10:30")
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

func eventsOf(t *testing.T, s *Service, ctx context.Context, a *actor.Actor, from, to string) []*omap.Map {
	t.Helper()
	r, err := s.ListEvents(ctx, a, from, to)
	if err != nil {
		t.Fatal(err)
	}
	out := []*omap.Map{}
	for _, x := range r.Val("events").([]any) {
		out = append(out, x.(*omap.Map))
	}
	return out
}

func TestQuyen(t *testing.T) {
	repo := newFake()
	an, ctx := who(uidAn, "an")
	cases := []struct {
		action string
		call   func(s *Service) error
	}{
		{"view", func(s *Service) error { _, err := s.ListEvents(ctx, an, "2026-09-20", "2026-09-26"); return err }},
		{"view", func(s *Service) error { _, err := s.People(ctx, an); return err }},
		{"view", func(s *Service) error {
			_, err := s.Busy(ctx, an, "2026-09-20", "2026-09-26", []string{uidBinh})
			return err
		}},
		{"view", func(s *Service) error { _, err := s.Respond(ctx, an, 1, "yes"); return err }},
		{"create", func(s *Service) error { _, err := s.CreateEvent(ctx, an, evBody()); return err }},
		{"edit", func(s *Service) error { _, err := s.UpdateEvent(ctx, an, 1, omap.Of("title", "x")); return err }},
		{"delete", func(s *Service) error { _, err := s.DeleteEvent(ctx, an, 1); return err }},
	}
	for _, c := range cases {
		s := newSvc(repo, fakeAccess{deny: map[string]bool{c.action: true}}, nil)
		if err := c.call(s); status(err) != 403 || !strings.Contains(err.Error(), "không có quyền") {
			t.Errorf("%s bị từ chối: %v", c.action, err)
		}
	}
	if _, err := newSvc(repo, fakeAccess{}, nil).ListEvents(ctx, nil, "2026-09-20", "2026-09-26"); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	// Access nil: chỉ super
	s := New(Deps{Repo: repo})
	if _, err := s.ListEvents(ctx, an, "2026-09-20", "2026-09-26"); status(err) != 403 {
		t.Errorf("Access nil, nhân viên: %v", err)
	}
	sup := &actor.Actor{UID: "s", U: "root", R: "super"}
	r, err := s.ListEvents(tenant.With(context.Background(), tenant.Ctx{Role: "super"}), sup, "2026-09-20", "2026-09-26")
	if err != nil || len(r.Val("events").([]any)) != 0 {
		t.Errorf("super chưa chọn công ty phải rỗng: %v %v", r, err)
	}
	if _, err := s.CreateEvent(tenant.With(context.Background(), tenant.Ctx{Role: "super"}), sup, evBody()); status(err) != 400 {
		t.Errorf("super chưa chọn công ty tạo sự kiện: %v", err)
	}
}

func TestTaoSuaXoa(t *testing.T) {
	repo := newFake()
	s := newSvc(repo, fakeAccess{}, nil)
	an, ctxAn := who(uidAn, "an")
	binh, ctxBinh := who(uidBinh, "binh")

	ev, err := s.CreateEvent(ctxAn, an, evBody("meet", "google", "meetUrl", "https://meet.google.com/abc-defg-hij", "room", "Phòng 1", "calendar", "qs", "guests", []any{
		omap.Of("userId", uidBinh), omap.Of("userId", uidBinh), omap.Of("userId", uidAn),
		omap.Of("name", "Khách Lan", "email", "lan@ngoai.vn"), omap.Of("name", "", "email", "LAN@ngoai.vn"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(ev.Keys(), ","); got != "id,source,occurrence,date,title,description,start,end,allDay,color,calendar,recur,meet,meetUrl,"+
		"room,guestPerm,guests,createdBy,createdByName,mine,canEdit,myResponse,updatedAt,leadId,leadName,place,status,attachments" {
		t.Errorf("thứ tự khoá: %s", got)
	}
	if ev.Val("meetUrl") != "https://meet.google.com/abc-defg-hij" {
		t.Errorf("meetUrl = %v", ev.Val("meetUrl"))
	}
	if ev.Val("source") != "calendar" || ev.Val("occurrence") != "2026-09-22" || ev.Val("createdBy") != uidAn ||
		ev.Val("createdByName") != "Nguyễn An" || ev.Val("mine") != true || ev.Val("canEdit") != true || ev.Val("calendar") != "qs" {
		t.Errorf("sự kiện: %v", ev)
	}
	gs := ev.Val("guests").([]any)
	if len(gs) != 2 {
		t.Fatalf("khách (bỏ người tạo, bỏ trùng): %v", gs)
	}
	if g := gs[0].(*omap.Map); g.Val("userId") != uidBinh || g.Val("name") != "Trần Bình" || g.Val("external") != false || g.Val("response") != "pending" {
		t.Errorf("khách 1: %v", g)
	}
	if g := gs[1].(*omap.Map); g.Val("userId") != nil || g.Val("external") != true || g.Val("email") != "lan@ngoai.vn" {
		t.Errorf("khách 2: %v", g)
	}
	id := ev.Val("id").(float64)

	// khách thấy sự kiện, không sửa được
	list := eventsOf(t, s, ctxBinh, binh, "2026-09-20", "2026-09-26")
	if len(list) != 1 || list[0].Val("mine") != false || list[0].Val("canEdit") != false || list[0].Val("myResponse") != "pending" {
		t.Fatalf("khách xem: %v", list)
	}
	if _, err := s.UpdateEvent(ctxBinh, binh, id, omap.Of("title", "Đổi")); status(err) != 403 || err.Error() != "Chỉ người tạo được sửa sự kiện" {
		t.Errorf("khách sửa: %v", err)
	}
	if _, err := s.DeleteEvent(ctxBinh, binh, id); status(err) != 403 {
		t.Errorf("khách xoá: %v", err)
	}
	// Bình trả lời -> sửa danh sách khách vẫn giữ trả lời của Bình
	if r, err := s.Respond(ctxBinh, binh, id, "yes"); err != nil || r.Val("myResponse") != "yes" {
		t.Fatalf("trả lời: %v %v", r, err)
	}
	// version lệch -> 409
	if _, err := s.UpdateEvent(ctxAn, an, id, omap.Of("title", "Đổi", "version", "2026-01-01T00:00:00.000Z")); status(err) != 409 ||
		err.Error() != "Sự kiện vừa được người khác sửa, tải lại rồi thử lại" {
		t.Errorf("409: %v", err)
	}
	fixedNow = fixedNow.Add(time.Minute)
	up, err := s.UpdateEvent(ctxAn, an, id, omap.Of("start", "14:00", "end", "15:00", "version", ev.Val("updatedAt"),
		"guests", []any{omap.Of("userId", uidBinh), omap.Of("userId", uidCuc)}, "meet", "none"))
	if err != nil {
		t.Fatal(err)
	}
	if up.Val("title") != "Họp tuần" || up.Val("start") != "14:00" || up.Val("room") != "Phòng 1" || up.Val("meetUrl") != "" || up.Val("updatedAt") == ev.Val("updatedAt") {
		t.Errorf("PATCH chỉ đụng khoá gửi lên: %v", up)
	}
	gs = up.Val("guests").([]any)
	if len(gs) != 2 || gs[0].(*omap.Map).Val("response") != "yes" || gs[1].(*omap.Map).Val("name") != "cuc" || gs[1].(*omap.Map).Val("response") != "pending" {
		t.Errorf("thay khách, giữ trả lời: %v", gs)
	}
	// bản cũ (version của lần đọc trước) -> 409
	if _, err := s.UpdateEvent(ctxAn, an, id, omap.Of("title", "Lần 2", "version", ev.Val("updatedAt"))); status(err) != 409 {
		t.Errorf("version cũ: %v", err)
	}
	if _, err := s.UpdateEvent(ctxAn, an, 999, omap.Of("title", "x")); status(err) != 404 || err.Error() != "Không tìm thấy sự kiện" {
		t.Errorf("không thấy: %v", err)
	}
	if r, err := s.DeleteEvent(ctxAn, an, id); err != nil || r.Val("ok") != true {
		t.Fatalf("xoá: %v %v", r, err)
	}
	if len(repo.guests) != 0 {
		t.Errorf("xoá sự kiện phải xoá khách: %v", repo.guests)
	}
	if _, err := s.DeleteEvent(ctxAn, an, id); status(err) != 404 {
		t.Errorf("xoá lần 2: %v", err)
	}
}

func TestKiemDuLieu(t *testing.T) {
	s := newSvc(newFake(), fakeAccess{}, nil)
	an, ctx := who(uidAn, "an")
	for _, c := range []struct {
		body *omap.Map
		msg  string
	}{
		{evBody("title", "  "), "Thiếu tiêu đề sự kiện"},
		{evBody("date", "2026-02-30"), "Ngày sự kiện không hợp lệ"},
		{evBody("end", "09:00"), "Giờ kết thúc phải sau giờ bắt đầu"},
		{evBody("start", ""), "Thiếu giờ bắt đầu hoặc giờ kết thúc"},
		{evBody("start", "9h"), "Giờ không hợp lệ (HH:MM)"},
		{evBody("calendar", "khac"), "Lịch không hợp lệ"},
		{evBody("recur", "yearly"), "Kiểu lặp lại không hợp lệ"},
		{evBody("meet", "zoom"), "Kiểu họp video không hợp lệ"},
		{evBody("guestPerm", "all"), "Quyền của khách mời không hợp lệ"},
		{evBody("color", "red"), "Màu sự kiện không hợp lệ (#RRGGBB)"},
		{evBody("allDay", "true"), "Giá trị allDay chỉ nhận true / false"},
		{evBody("guests", []any{omap.Of("userId", uidLa)}), "Khách mời không thuộc công ty"},
		{evBody("guests", []any{omap.Of("userId", "abc")}), "Khách mời không thuộc công ty"},
		{evBody("guests", []any{omap.Of("name", "", "email", "")}), "Khách mời bên ngoài phải có tên hoặc email"},
		{evBody("guests", []any{omap.Of("email", "khong-hop-le")}), "Email khách mời không hợp lệ: khong-hop-le"},
	} {
		if _, err := s.CreateEvent(ctx, an, c.body); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%v: %v, mong %q", c.body, err, c.msg)
		}
	}
	// cả ngày: bỏ giờ; 24:00 hợp lệ
	ev, err := s.CreateEvent(ctx, an, evBody("allDay", true))
	if err != nil || ev.Val("start") != "" || ev.Val("end") != "" || ev.Val("allDay") != true {
		t.Errorf("cả ngày: %v %v", ev, err)
	}
	if _, err := s.CreateEvent(ctx, an, evBody("start", "23:00", "end", "24:00")); err != nil {
		t.Errorf("24:00: %v", err)
	}
	// link họp do người dùng nhập: giữ nguyên (cắt khoảng trắng); không họp video thì bỏ; không tự sinh; link không phải http(s) -> 400
	ev, err = s.CreateEvent(ctx, an, evBody("meet", "google", "meetUrl", "  https://meet.google.com/xyz  "))
	if err != nil || ev.Val("meetUrl") != "https://meet.google.com/xyz" {
		t.Errorf("link họp: %v %v", ev, err)
	}
	ev, err = s.CreateEvent(ctx, an, evBody("meet", "none", "meetUrl", "https://x.vn"))
	if err != nil || ev.Val("meetUrl") != "" {
		t.Errorf("không họp video thì bỏ link: %v %v", ev, err)
	}
	ev, err = s.CreateEvent(ctx, an, evBody("meet", "google"))
	if err != nil || ev.Val("meetUrl") != "" {
		t.Errorf("không nhập link thì không tự sinh: %v %v", ev, err)
	}
	for _, bad := range []string{"javascript:alert(1)", "meet.google.com/abc", "https://a b.vn", "ftp://x.vn", "https://"} {
		if _, err := s.CreateEvent(ctx, an, evBody("meet", "google", "meetUrl", bad)); status(err) != 400 {
			t.Errorf("link %q phải bị 400: %v", bad, err)
		}
	}
}

func TestTepDinhKem(t *testing.T) {
	s := newSvc(newFake(), fakeAccess{}, nil)
	an, ctx := who(uidAn, "an")
	f := func(name, url string, size any) *omap.Map { return omap.Of("name", name, "url", url, "size", size) }
	ev, err := s.CreateEvent(ctx, an, evBody("attachments", []any{
		f(" Bản vẽ.pdf ", "/files/docs/1-ban-ve.pdf", 2048.0), omap.Of("name", "Ảnh", "url", "/files/sp/%E1%BA%A3nh.png"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	js, _ := omap.MarshalString(omap.Of("a", ev.Val("attachments")))
	if want := `{"a":[{"name":"Bản vẽ.pdf","url":"/files/docs/1-ban-ve.pdf","size":2048},` +
		`{"name":"Ảnh","url":"/files/sp/%E1%BA%A3nh.png","size":null}]}`; js != want {
		t.Errorf("tạo có tệp: %s", js)
	}
	id := ev.Val("id").(float64)
	// PATCH không có attachments: giữ nguyên
	up, err := s.UpdateEvent(ctx, an, id, omap.Of("title", "Đổi tên"))
	if err != nil || len(up.Val("attachments").([]any)) != 2 {
		t.Fatalf("giữ tệp: %v %v", up, err)
	}
	// thay toàn bộ danh sách
	up, err = s.UpdateEvent(ctx, an, id, omap.Of("attachments", []any{f("Dự toán.xlsx", "/files/docs/2-du-toan.xlsx", 0.0)}))
	if err != nil {
		t.Fatal(err)
	}
	if fs := up.Val("attachments").([]any); len(fs) != 1 || fs[0].(*omap.Map).Val("name") != "Dự toán.xlsx" || fs[0].(*omap.Map).Val("size") != 0.0 {
		t.Errorf("thay danh sách: %v", fs)
	}
	if up, err = s.UpdateEvent(ctx, an, id, omap.Of("attachments", nil)); err != nil || len(up.Val("attachments").([]any)) != 0 {
		t.Errorf("xoá hết tệp: %v %v", up, err)
	}
	// không gửi attachments khi tạo -> mảng rỗng
	if ev, err := s.CreateEvent(ctx, an, evBody()); err != nil || len(ev.Val("attachments").([]any)) != 0 {
		t.Errorf("mặc định: %v %v", ev, err)
	}
	many := []any{}
	for i := 0; i < 21; i++ {
		many = append(many, f("a.pdf", "/files/docs/a.pdf", nil))
	}
	for _, c := range []struct {
		v   any
		msg string
	}{
		{many, "Tối đa 20 tệp đính kèm"},
		{"x", "Tệp đính kèm không hợp lệ"},
		{[]any{"x"}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "https://x.vn/files/docs/a.pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "//x.vn/a.pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "/files/../bi-mat.pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "/files/docs/..%2F..%2Fbi-mat.pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "/files/docs/a..pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "/media?token=x", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f(" ", "/files/docs/a.pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f(strings.Repeat("a", 201), "/files/docs/a.pdf", nil)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "/files/docs/a.pdf", -1.0)}, "Tệp đính kèm không hợp lệ"},
		{[]any{f("a", "/files/docs/a.pdf", "10")}, "Tệp đính kèm không hợp lệ"},
	} {
		if _, err := s.CreateEvent(ctx, an, evBody("attachments", c.v)); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("tạo %v: %v, mong %q", c.v, err, c.msg)
		}
		if _, err := s.UpdateEvent(ctx, an, id, omap.Of("attachments", c.v)); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("sửa %v: %v, mong %q", c.v, err, c.msg)
		}
	}
}

func TestKhoangNgay(t *testing.T) {
	s := newSvc(newFake(), fakeAccess{}, nil)
	an, ctx := who(uidAn, "an")
	for _, r := range [][2]string{{"2026-09-26", "2026-09-20"}, {"2026-09-01", "2026-11-02"}, {"", "2026-09-20"}, {"20/09/2026", "2026-09-26"}} {
		if _, err := s.ListEvents(ctx, an, r[0], r[1]); status(err) != 400 || err.Error() != "Khoảng ngày không hợp lệ" {
			t.Errorf("%v: %v", r, err)
		}
		if _, err := s.Busy(ctx, an, r[0], r[1], nil); status(err) != 400 {
			t.Errorf("busy %v: %v", r, err)
		}
	}
	if _, err := s.ListEvents(ctx, an, "2026-09-01", "2026-11-01"); err != nil {
		t.Errorf("62 ngày: %v", err)
	}
}

func TestOccurrences(t *testing.T) {
	d := func(s string) time.Time { x, _ := parseDay(s); return x }
	for _, c := range []struct {
		d0, recur, from, to, want string
	}{
		{"2026-09-22", "none", "2026-09-20", "2026-09-26", "2026-09-22"},
		{"2026-09-19", "none", "2026-09-20", "2026-09-26", ""},
		{"2026-09-18", "daily", "2026-09-20", "2026-09-22", "2026-09-20,2026-09-21,2026-09-22"},
		{"2026-09-24", "daily", "2026-09-20", "2026-09-26", "2026-09-24,2026-09-25,2026-09-26"},
		{"2026-09-01", "weekly", "2026-09-20", "2026-10-05", "2026-09-22,2026-09-29"},
		{"2026-09-22", "weekly", "2026-09-22", "2026-09-29", "2026-09-22,2026-09-29"},
		{"2026-01-31", "monthly", "2026-02-01", "2026-03-31", "2026-03-31"},
		{"2026-01-31", "monthly", "2026-01-01", "2026-01-30", ""},
		{"2026-10-05", "monthly", "2026-09-01", "2026-10-31", "2026-10-05"},
		{"2026-12-27", "weekly", "2026-09-01", "2026-10-01", ""},
	} {
		if got := strings.Join(occurrences(d(c.d0), c.recur, d(c.from), d(c.to)), ","); got != c.want {
			t.Errorf("%v: %s", c, got)
		}
	}
}

func TestLapLaiVaSapXep(t *testing.T) {
	s := newSvc(newFake(), fakeAccess{}, &fakeSales{items: []*omap.Map{
		omap.Of("id", 5.0, "leadId", 7.0, "leadName", "Nhà anh Tâm", "date", "2026-09-21", "start", "08:00", "end", "", "title", "Khảo sát",
			"mode", "site", "place", "Quận 7", "goal", "Đo đạc", "members", []any{"Nguyễn An"}, "status", "planned", "by", "Kinh doanh 1"),
	}})
	an, ctx := who(uidAn, "an")
	ev, err := s.CreateEvent(ctx, an, evBody("date", "2026-09-15", "recur", "weekly", "start", "07:00", "end", "07:30"))
	if err != nil {
		t.Fatal(err)
	}
	list := eventsOf(t, s, ctx, an, "2026-09-20", "2026-10-03")
	got := []string{}
	for _, e := range list {
		got = append(got, jsval.Str(e.Val("id"))+"@"+jsval.Str(e.Val("occurrence")))
	}
	if strings.Join(got, ",") != "sales-5@2026-09-21,1@2026-09-22,1@2026-09-29" {
		t.Fatalf("trải lặp lại + sắp xếp: %v", got)
	}
	if list[1].Val("date") != "2026-09-15" || list[1].Val("id") != ev.Val("id") {
		t.Errorf("lần lặp giữ id + ngày gốc: %v", list[1])
	}
	sa := list[0]
	if sa.Val("source") != "sales" || sa.Val("calendar") != "sales" || sa.Val("canEdit") != false || sa.Val("leadId") != 7.0 ||
		sa.Val("leadName") != "Nhà anh Tâm" || sa.Val("description") != "Đo đạc" || sa.Val("createdByName") != "Kinh doanh 1" ||
		sa.Val("end") != "09:00" || sa.Val("place") != "Quận 7" || sa.Val("status") != "planned" || len(sa.Val("guests").([]any)) != 0 ||
		len(sa.Val("attachments").([]any)) != 0 {
		t.Errorf("lịch hẹn Kinh doanh: %v", sa)
	}
	// nguồn Kinh doanh lỗi quyền -> bỏ qua
	s.sales = fakeSales{err: apperr.Forbidden("Tài khoản không có quyền vào Kinh doanh")}
	if list := eventsOf(t, s, ctx, an, "2026-09-20", "2026-10-03"); len(list) != 2 {
		t.Errorf("lỗi quyền Kinh doanh phải bỏ qua: %v", list)
	}
}

func TestKhachTraLoiVaQuyenKhach(t *testing.T) {
	s := newSvc(newFake(), fakeAccess{}, nil)
	an, ctxAn := who(uidAn, "an")
	binh, ctxBinh := who(uidBinh, "binh")
	cuc, ctxCuc := who(uidCuc, "cuc")
	ev, err := s.CreateEvent(ctxAn, an, evBody("guestPerm", "view_only", "guests", []any{omap.Of("userId", uidBinh), omap.Of("userId", uidCuc)}))
	if err != nil {
		t.Fatal(err)
	}
	id := ev.Val("id").(float64)
	if _, err := s.Respond(ctxBinh, binh, id, "sure"); status(err) != 400 {
		t.Errorf("trả lời sai: %v", err)
	}
	if _, err := s.Respond(ctxAn, an, id, "yes"); status(err) != 404 {
		t.Errorf("người tạo không phải khách: %v", err)
	}
	r, err := s.Respond(ctxCuc, cuc, id, "maybe")
	if err != nil || r.Val("myResponse") != "maybe" {
		t.Fatalf("%v %v", r, err)
	}
	// view_only: khách chỉ thấy dòng của mình; người tạo thấy đủ
	if gs := r.Val("guests").([]any); len(gs) != 1 || gs[0].(*omap.Map).Val("userId") != uidCuc {
		t.Errorf("view_only: %v", gs)
	}
	if gs := eventsOf(t, s, ctxAn, an, "2026-09-20", "2026-09-26")[0].Val("guests").([]any); len(gs) != 2 {
		t.Errorf("người tạo thấy đủ khách: %v", gs)
	}
	// Busy: không có tiêu đề; Bình từ chối -> không bận
	if _, err := s.Respond(ctxBinh, binh, id, "no"); err != nil {
		t.Fatal(err)
	}
	b, err := s.Busy(ctxAn, an, "2026-09-20", "2026-09-26", []string{uidBinh, uidCuc, uidCuc, uidLa})
	if err != nil {
		t.Fatal(err)
	}
	js, _ := omap.MarshalString(b)
	if js != `{"busy":[{"userId":"`+uidCuc+`","date":"2026-09-22","start":"09:00","end":"10:30","allDay":false}]}` {
		t.Errorf("busy: %s", js)
	}
	// Trùng mã không tính vào giới hạn 20 người
	dup := make([]string, 25)
	for i := range dup {
		dup[i] = uidCuc
	}
	dup[24] = uidBinh
	if r, err := s.Busy(ctxAn, an, "2026-09-20", "2026-09-26", dup); err != nil || len(r.Val("busy").([]any)) != 1 {
		t.Errorf("25 mã trùng (2 người) phải xem được: %v %v", r, err)
	}
	many := make([]string, 21)
	for i := range many {
		many[i] = fmt.Sprintf("00000000-0000-4000-8000-%012d", i)
	}
	if _, err := s.Busy(ctxAn, an, "2026-09-20", "2026-09-26", many); status(err) != 400 {
		t.Errorf("quá 20 người: %v", err)
	}
	if _, err := s.Busy(ctxAn, an, "2026-09-20", "2026-09-26", many[:20]); err != nil {
		t.Errorf("đúng 20 người phải xem được: %v", err)
	}
	p, err := s.People(ctxAn, an)
	if err != nil {
		t.Fatal(err)
	}
	if js, _ := omap.MarshalString(p); !strings.Contains(js, `{"id":"`+uidCuc+`","name":"cuc","email":""}`) || strings.Count(js, `"id"`) != 3 {
		t.Errorf("people: %s", js)
	}
}
