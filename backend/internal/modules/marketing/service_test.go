package marketing

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func str(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Head tạo việc -> người được giao đọc lại thấy đủ thông tin, trạng thái Cần làm.
func TestTaoViecRoiNguoiDuocGiaoThay(t *testing.T) {
	s, _ := newSvc()
	head, ctxL := as(uidHead, "head", "staff", "c1")
	r, err := s.CreateTask(ctxL, head, body("title", "  Bài Tết  ", "assignees", []any{uidMy, strings.ToUpper(uidVu), uidMy}, "contentBy", uidMy,
		"publishDate", "2027-01-02", "publishTime", "09:30", "description", " Brief ",
		"createdBy", uidQS, "status", "posted", "companyId", "c2"))
	if err != nil {
		t.Fatal(err)
	}
	my, ctxM := as(uidMy, "my", "staff", "c1")
	l, err := s.ListTasks(ctxM, my)
	if err != nil {
		t.Fatal(err)
	}
	got := l.Val("tasks").([]any)
	// danh sách = việc vừa tạo + giờ làm (chưa ai bấm giờ)
	r.Set("work", omap.Of("doneMs", 0, "openAt", []any{}, "myMs", 0, "myLastAt", nil))
	if len(got) != 1 || str(t, got[0]) != str(t, r) {
		t.Fatalf("đọc lại: %s", str(t, l))
	}
	r.Delete("work")
	r.Delete("createdAt")
	r.Delete("updatedAt")
	want := `{"id":1,"title":"Bài Tết","page":"decox","type":"post","status":"todo","deadline":"2026-12-30","publishDate":"2027-01-02",` +
		`"publishTime":"09:30","description":"Brief","assignees":[{"id":"` + uidMy + `","username":"my","name":"Trần My"},` +
		`{"id":"` + uidVu + `","username":"vu","name":"vu"}],"contentBy":{"id":"` + uidMy + `","username":"my","name":"Trần My"},` +
		`"createdBy":"` + uidHead + `","createdByName":"Lê Head"}`
	if s := str(t, r); s != want {
		t.Errorf("việc:\n%s\nmuốn:\n%s", s, want)
	}
	if l.Val("canCreate") != false || len(l.Val("pages").([]any)) != 2 || len(l.Val("types").([]any)) != 4 {
		t.Errorf("danh sách của thành viên: %s", str(t, l))
	}
	if l, _ = s.ListTasks(ctxL, head); l.Val("canCreate") != true {
		t.Error("Head phải có canCreate")
	}
}

// Không phải Head: không tạo được, kho không có dòng nào. Danh sách người (để sửa người làm): ai xem được tab, người khác 403.
func TestChiHeadDuocTao(t *testing.T) {
	s, repo := newSvc()
	for _, c := range []struct {
		uid, u, role string
		members      int
	}{
		{uidMy, "my", "staff", 0}, {uidVu, "vu", "subadmin", 0}, {uidQS, "qs", "staff", 403}, {uidKhoa, "tao-khong-xem", "staff", 403},
	} {
		a, ctx := as(c.uid, c.u, c.role, "c1")
		if _, err := s.CreateTask(ctx, a, body()); status(err) != 403 {
			t.Errorf("%s tạo việc: %v", c.u, err)
		}
		if _, err := s.Members(ctx, a); status(err) != c.members {
			t.Errorf("%s xem người: %v", c.u, err)
		}
	}
	if _, err := s.CreateTask(context.Background(), nil, body()); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	if _, err := s.ListTasks(context.Background(), nil); status(err) != 401 {
		t.Errorf("chưa đăng nhập xem: %v", err)
	}
	qs, ctx := as(uidQS, "qs", "staff", "c1")
	if _, err := s.ListTasks(ctx, qs); status(err) != 403 {
		t.Errorf("không có quyền xem: %v", err)
	}
	if len(repo.tasks) != 0 || len(repo.people) != 0 {
		t.Errorf("kho có %d việc, %d người", len(repo.tasks), len(repo.people))
	}
}

// Super: phải chọn công ty mới tạo được; chưa chọn thì danh sách rỗng.
func TestSuperPhaiChonCongTy(t *testing.T) {
	s, repo := newSvc()
	a, ctx := as(uidLa, "zz.super", "super", "")
	l, err := s.ListTasks(ctx, a)
	if err != nil || len(l.Val("tasks").([]any)) != 0 || l.Val("canCreate") != false {
		t.Errorf("chưa chọn công ty: %v %v", l, err)
	}
	if m, err := s.Members(ctx, a); err != nil || len(m.Val("members").([]any)) != 0 {
		t.Errorf("người khi chưa chọn công ty: %v %v", m, err)
	}
	if _, err := s.CreateTask(ctx, a, body()); status(err) != 400 || !strings.Contains(err.Error(), "Chọn công ty") {
		t.Errorf("tạo khi chưa chọn công ty: %v", err)
	}
	if len(repo.tasks) != 0 {
		t.Error("đã ghi việc")
	}
	a, ctx = as(uidLa, "zz.super", "super", "c1")
	r, err := s.CreateTask(ctx, a, body())
	if err != nil || r.Val("createdByName") != "zz.super" {
		t.Errorf("super đã chọn công ty: %v %v", r, err)
	}
}

func TestDanhSachNguoiGiaoViec(t *testing.T) {
	s, repo := newSvc()
	// team theo dòng nhân sự nối với tài khoản (mã viết hoa vẫn khớp); chưa có dòng nhân sự thì team rỗng
	repo.staff = []*omap.Map{omap.Of("id", 1.0, "tai_khoan_id", strings.ToUpper(uidMy), "ten", "Trần My", "vi_tri", "media", "nhom", "THAU",
		"trang_thai", stWork, "ngay_nghi", nil, "cap_nhat", "t"),
		omap.Of("id", 2.0, "tai_khoan_id", uidHead, "ten", "Lê Head", "vi_tri", "head", "nhom", "ALL", "trang_thai", stWork, "ngay_nghi", nil, "cap_nhat", "t")}
	a, ctx := as(uidHead, "head", "staff", "c1")
	r, err := s.Members(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"members":[{"id":"` + uidHead + `","username":"head","name":"Lê Head","team":"ALL"},{"id":"` + uidMy +
		`","username":"my","name":"Trần My","team":"THAU"},{"id":"` + uidVu + `","username":"vu","name":"vu","team":""}],"ctvs":[]}`
	if got := str(t, r); got != want {
		t.Errorf("người: %s", got)
	}
}

func TestPhongMarketing(t *testing.T) {
	for v, want := range map[string]bool{
		"Marketing": true, "phòng MARKETING": true, "MKT": true, "P.MKT - Decox": true, "Mkt2": true, "Digital Marketing": true,
		"": false, "QS": false, "Kinh doanh": false, "amkt": false, "mktg": false,
	} {
		if got := isMarketingDept(v); got != want {
			t.Errorf("%q = %v", v, got)
		}
	}
}

func TestKiemDuLieuTao(t *testing.T) {
	many := []any{}
	for i := 0; i < 21; i++ {
		many = append(many, "00000000-0000-0000-0000-0000000000"+string(rune('a'+i/16))+string("0123456789abcdef"[i%16]))
	}
	for _, c := range []struct {
		name string
		b    *omap.Map
		msg  string
	}{
		{"không có thân", nil, "Thiếu tên việc"},
		{"tên trống", body("title", "   "), "Thiếu tên việc"},
		{"tên không phải chữ", body("title", 5.0), "Thiếu tên việc"},
		{"tên dài", body("title", strings.Repeat("ế", 301)), "Tên việc tối đa 300 ký tự"},
		{"page lạ", body("page", "abc"), "Page không hợp lệ"},
		{"thiếu page", body("page", nil), "Page không hợp lệ"},
		{"loại lạ", body("type", "xyz"), "Loại việc không hợp lệ"},
		{"thiếu người", body("assignees", nil), msgNoAssignee},
		{"người rỗng", body("assignees", []any{}), msgNoAssignee},
		{"người không phải mảng", body("assignees", uidMy), msgBadAssignee},
		{"mã người sai", body("assignees", []any{"my"}), msgBadAssignee},
		{"quá 20 người", body("assignees", many), "Mỗi việc tối đa 20 người làm"},
		{"người đã khoá", body("assignees", []any{uidMy, uidKhoa}), msgBadAssignee},
		{"người phòng khác", body("assignees", []any{uidQS}), msgBadAssignee},
		{"người công ty khác", body("assignees", []any{uidLa}), msgBadAssignee},
		{"giao cho super", body("assignees", []any{uidSup}), msgBadAssignee},
		{"thiếu deadline", body("deadline", ""), "Deadline không hợp lệ"},
		{"deadline không có thật", body("deadline", "2026-02-30"), "Deadline không hợp lệ"},
		{"deadline sai dạng", body("deadline", "30/12/2026"), "Deadline không hợp lệ"},
		{"content phòng khác", body("contentBy", uidQS), msgBadContent},
		{"content sai mã", body("contentBy", "x"), msgBadContent},
		{"ngày đăng sai", body("publishDate", "2026-13-01"), "Lịch đăng không hợp lệ"},
		{"giờ đăng sai", body("publishDate", "2026-12-31", "publishTime", "24:00"), "Lịch đăng không hợp lệ"},
		{"giờ không có ngày", body("publishTime", "09:00"), "Lịch đăng không hợp lệ"},
		{"mô tả dài", body("description", strings.Repeat("a", 5001)), "Mô tả tối đa 5000 ký tự"},
	} {
		s, repo := newSvc()
		a, ctx := as(uidHead, "head", "staff", "c1")
		_, err := s.CreateTask(ctx, a, c.b)
		if status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%s: %v, muốn %q", c.name, err, c.msg)
		}
		if len(repo.tasks)+len(repo.people) != 0 {
			t.Errorf("%s: đã ghi vào kho", c.name)
		}
	}
	s, _ := newSvc()
	a, ctx := as(uidHead, "head", "staff", "c1")
	for name, b := range map[string]*omap.Map{
		"đúng giới hạn":      body("title", strings.Repeat("ế", 300), "description", strings.Repeat("ế", 5000)),
		"deadline đã qua":    body("deadline", "2020-01-01"),
		"ngày đăng chưa giờ": body("publishDate", "2026-12-31"),
	} {
		if _, err := s.CreateTask(ctx, a, b); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Người đã khoá vẫn hiện tên; tài khoản đã xoá (tai_khoan_id null) hiện theo tên lưu lúc giao.
func TestNguoiDaKhoaDaXoaVanCoTen(t *testing.T) {
	s, repo := newSvc()
	a, ctx := as(uidHead, "head", "staff", "c1")
	if _, err := s.CreateTask(ctx, a, body("assignees", []any{uidMy, uidVu})); err != nil {
		t.Fatal(err)
	}
	repo.users[1].Set("active", false)
	repo.people[1].Set("tai_khoan_id", nil).Set("ten", "Tên Cũ")
	l, err := s.ListTasks(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	got := str(t, l.Val("tasks").([]any)[0].(*omap.Map).Val("assignees"))
	if got != `[{"id":"`+uidMy+`","username":"my","name":"Trần My"},{"id":null,"username":"","name":"Tên Cũ"}]` {
		t.Errorf("người làm: %s", got)
	}
}
