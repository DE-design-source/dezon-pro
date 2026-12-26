package marketing

import (
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const uidXem = "77777777-7777-7777-7777-777777777777" // chỉ có ô Xem của tab Nhân sự & thiết lập

// staffSvc: như newSvc, đồng hồ mỗi lần đọc nhích 1 giây, uidQS có ô Xem + Sửa, uidXem chỉ có ô Xem.
func staffSvc() (*Service, *fakeRepo) {
	s, r := newSvc()
	at := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)
	s.now = func() time.Time { at = at.Add(time.Second); return at }
	acc := s.access.(fakeAccess)
	acc[uidQS] = []string{"staff:view", "staff:edit"}
	acc[uidXem] = []string{"staff:view"}
	return s, r
}

func names(m *omap.Map) string {
	var out []string
	for _, x := range m.Val("staff").([]any) {
		out = append(out, jsval.Str(x.(*omap.Map).Val("name")))
	}
	return strings.Join(out, ",")
}

// Tài khoản phòng Marketing đang hoạt động tự có; super, phòng khác, tài khoản khoá không có; người thêm tay đứng sau.
func TestNhanSuTuCoVaThemTay(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "staff", "c1")
	l, err := s.ListStaff(ctx, head)
	if err != nil || names(l) != "Lê Head,Trần My,vu" || l.Val("canEdit") != true || len(r.staff) != 0 {
		t.Fatalf("danh sách đầu: %s %v", str(t, l), err)
	}
	if got := str(t, l.Val("staff").([]any)[1]); got != `{"id":null,"userId":"`+uidMy+`","username":"my","name":"Trần My","position":"","team":"","status":"work","trialEnd":"","leftDate":"","updatedAt":""}` {
		t.Errorf("tài khoản chưa xếp: %s", got)
	}
	x, err := s.AddStaff(ctx, head, omap.Of("name", "  Lê   Hoàng ", "position", "ctv", "team", "THAU"))
	if err != nil || x.Val("name") != "Lê Hoàng" || x.Val("status") != "work" || x.Val("userId") != nil {
		t.Fatalf("thêm CTV: %s %v", str(t, x), err)
	}
	if _, err := s.AddStaff(ctx, head, omap.Of("name", "Lê Hoàng", "position", "ads")); err != nil {
		t.Errorf("trùng tên phải thêm được: %v", err)
	}
	if l, _ = s.ListStaff(ctx, head); names(l) != "Lê Head,Trần My,vu,Lê Hoàng,Lê Hoàng" {
		t.Errorf("sau khi thêm: %s", names(l))
	}
	if jsval.Str(r.staff[1].Val("nhom")) != "ADS" {
		t.Errorf("Chạy ads phải ở team ADS: %s", str(t, r.staff[1]))
	}
}

// Xếp tài khoản, đổi từng phần: khoá không gửi giữ nguyên, đổi trạng thái bỏ ngày cũ, rời Chạy ads về Cả 2 team, bản cũ bị 409.
func TestXepVaDoiNhanSu(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "staff", "c1")
	x, err := s.SetAccountStaff(ctx, head, strings.ToUpper(uidMy), omap.Of("team", "THAU"))
	if err != nil || x.Val("team") != "THAU" || x.Val("position") != "" || x.Val("name") != "Trần My" {
		t.Fatalf("xếp lần đầu: %s %v", str(t, x), err)
	}
	if _, err := s.SetAccountStaff(ctx, head, uidMy, omap.Of("team", "BRANDS")); status(err) != 409 {
		t.Errorf("xếp lần đầu lần hai: %v", err)
	}
	old := x.Val("updatedAt")
	for _, c := range []struct {
		patch *omap.Map
		want  string // position/team/status/trialEnd/leftDate
	}{
		{omap.Of("status", "trial", "trialEnd", "2027-02-01"), "/THAU/trial/2027-02-01/"},
		{omap.Of("position", "ads"), "ads/ADS/trial/2027-02-01/"},
		{omap.Of("position", "media"), "media/ALL/trial/2027-02-01/"},
		{omap.Of("trialEnd", ""), "media/ALL/trial//"},
		{omap.Of("status", "left", "leftDate", "2026-12-01"), "media/ALL/left//2026-12-01"},
		{omap.Of("team", "BRANDS"), "media/BRANDS/left//2026-12-01"},
		{omap.Of("status", "work"), "media/BRANDS/work//"},
	} {
		if x, err = s.EditStaff(ctx, head, "1", c.patch.Set("updatedAt", x.Val("updatedAt"))); err != nil {
			t.Fatalf("%s: %v", str(t, c.patch), err)
		}
		var got []string
		for _, k := range []string{"position", "team", "status", "trialEnd", "leftDate"} {
			got = append(got, jsval.Str(x.Val(k)))
		}
		if g := strings.Join(got, "/"); g != c.want {
			t.Errorf("%s: %s, muốn %s", str(t, c.patch), g, c.want)
		}
	}
	before := str(t, r.staff[0])
	if _, err := s.EditStaff(ctx, head, "1", omap.Of("team", "ALL", "updatedAt", old)); status(err) != 409 {
		t.Errorf("sửa trên bản cũ: %v", err)
	}
	if str(t, r.staff[0]) != before {
		t.Error("bị 409 mà dữ liệu đổi")
	}
	// tài khoản bị khoá: ẩn, không sửa được, dòng vẫn còn; mở lại thì như cũ
	r.users[1].Set("active", false)
	if l, _ := s.ListStaff(ctx, head); strings.Contains(names(l), "My") {
		t.Error("tài khoản khoá còn trong danh sách")
	}
	if _, err := s.EditStaff(ctx, head, "1", omap.Of("team", "ALL", "updatedAt", x.Val("updatedAt"))); status(err) != 404 {
		t.Errorf("sửa tài khoản khoá: %v", err)
	}
	r.users[1].Set("active", true)
	if l, _ := s.ListStaff(ctx, head); l.Val("staff").([]any)[1].(*omap.Map).Val("team") != "BRANDS" {
		t.Error("mở lại tài khoản mất dữ liệu đã xếp")
	}
}

// Đúng bảng Quyền: người không có quyền bị 403 và kho không đổi.
func TestQuyenNhanSu(t *testing.T) {
	s, r := staffSvc()
	head, ctxL := as(uidHead, "head", "staff", "c1")
	x, err := s.AddStaff(ctxL, head, omap.Of("name", "Hoàng", "position", "ctv", "team", "ALL"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		uid, role, ct string
		view, edit    int
	}{
		{uidHead, "staff", "c1", 0, 0}, {uidQS, "staff", "c1", 0, 0}, {uidSup, "super", "c1", 0, 0},
		{uidXem, "staff", "c1", 0, 403},
		{uidMy, "staff", "c1", 403, 403},    // chỉ xem Nhiệm vụ
		{uidVu, "subadmin", "c1", 403, 403}, // quản trị phụ chưa được cấp
		{uidKhoa, "staff", "c1", 403, 403},  // có Tạo mà không xem được Nhiệm vụ
		{uidLa, "admin", "c1", 403, 403},    // quản trị bị giới hạn, không được tick Marketing
		{uidSup, "super", "", 0, 400},
	} {
		a, ctx := as(c.uid, "u", c.role, c.ct)
		l, err := s.ListStaff(ctx, a)
		if status(err) != c.view {
			t.Errorf("%s %s xem: %v", c.role, c.uid, err)
		}
		if err == nil && l.Val("canEdit") != (c.edit == 0) {
			t.Errorf("%s %s canEdit = %v", c.role, c.uid, l.Val("canEdit"))
		}
		if c.edit == 0 {
			continue
		}
		before := str(t, omap.Of("v", len(r.staff), "x", r.staff[0]))
		_, e1 := s.AddStaff(ctx, a, omap.Of("name", "X", "position", "ctv", "team", "ALL"))
		_, e2 := s.EditStaff(ctx, a, "1", omap.Of("team", "THAU", "updatedAt", x.Val("updatedAt")))
		_, e3 := s.SetAccountStaff(ctx, a, uidMy, omap.Of("team", "THAU"))
		for _, e := range []error{e1, e2, e3} {
			if status(e) != c.edit {
				t.Errorf("%s %s sửa: %v, muốn %d", c.role, c.uid, e, c.edit)
			}
		}
		if after := str(t, omap.Of("v", len(r.staff), "x", r.staff[0])); after != before {
			t.Errorf("%s %s bị từ chối mà dữ liệu đổi", c.role, c.uid)
		}
	}
	if _, err := s.ListStaff(ctxL, nil); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
}

func TestNhanSuDuLieuSai(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "staff", "c1")
	for _, c := range []struct {
		msg string
		kv  []any
	}{
		{"Chưa nhập họ tên", []any{"name", "  "}}, {"Chưa nhập họ tên", []any{"name", 5.0}},
		{"Họ tên tối đa 100 ký tự", []any{"name", strings.Repeat("ă", 101)}},
		{"Vị trí không hợp lệ", []any{"position", "sep"}}, {"Vị trí không hợp lệ", []any{"position", ""}},
		{"Team không hợp lệ", []any{"team", "ADS"}}, {"Team không hợp lệ", []any{"team", ""}},
		{"Trạng thái không hợp lệ", []any{"status", "x"}}, {"Trạng thái không hợp lệ", []any{"status", nil}},
		{"Chưa chọn ngày nghỉ", []any{"status", "left"}}, {"Ngày không hợp lệ", []any{"status", "left", "leftDate", "2026-02-30"}},
		{"Ngày không hợp lệ", []any{"status", "trial", "trialEnd", "mai"}},
	} {
		b := omap.Of("name", "Hoàng", "position", "ctv", "team", "ALL")
		for i := 0; i < len(c.kv); i += 2 {
			b.Set(c.kv[i].(string), c.kv[i+1])
		}
		if _, err := s.AddStaff(ctx, head, b); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%s: %v, muốn %s", str(t, b), err, c.msg)
		}
	}
	for _, b := range []*omap.Map{omap.Of("name", "H", "team", "ALL"), omap.Of("name", "H", "position", "ctv"), nil} {
		if _, err := s.AddStaff(ctx, head, b); status(err) != 400 {
			t.Errorf("thiếu khoá: %v", err)
		}
	}
	for _, id := range []string{uidQS, uidKhoa, uidSup, uidLa, "abc"} {
		if _, err := s.SetAccountStaff(ctx, head, id, omap.Of("team", "ALL")); status(err) != 404 {
			t.Errorf("xếp %s: %v", id, err)
		}
	}
	if _, err := s.EditStaff(ctx, head, "1", omap.Of("team", "ALL")); status(err) != 400 {
		t.Errorf("thiếu updatedAt: %v", err)
	}
	for _, id := range []string{"9", "0", "x"} {
		if _, err := s.EditStaff(ctx, head, id, omap.Of("updatedAt", "x")); status(err) != 404 {
			t.Errorf("sửa mã %s: %v", id, err)
		}
	}
	if len(r.staff) != 0 {
		t.Errorf("dữ liệu sai mà vẫn lưu: %d dòng", len(r.staff))
	}
}
