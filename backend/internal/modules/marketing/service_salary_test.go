package marketing

import (
	"context"
	"strconv"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func staffID(x *omap.Map) string { return strconv.Itoa(int(jsval.ToNumber(x.Val("id")))) }

func setPay(t *testing.T, s *Service, ctx context.Context, a *actor.Actor, id, month string, amount float64) error {
	t.Helper()
	cur, err := s.Salaries(ctx, a, month)
	if err != nil {
		return err
	}
	n := jsval.ToNumber(id)
	var was any
	kind := payMonth
	if x := payItem(cur, n); x != nil {
		was, kind = x.Val("amount"), jsval.Str(x.Val("kind"))
	}
	_, err = s.SetSalary(ctx, a, omap.Of("staffId", n, "month", month, "amount", amount, "kind", kind, "was", was))
	return err
}

func payItem(out *omap.Map, id float64) *omap.Map {
	for _, x := range out.Val("items").([]any) {
		if m := x.(*omap.Map); jsval.ToNumber(m.Val("staffId")) == id {
			return m
		}
	}
	return nil
}

// payOf: "loại số" của người có dòng id ở tháng month, vd "month 9000000", "job <nil>".
func payOf(t *testing.T, s *Service, ctx context.Context, a *actor.Actor, id, month string) string {
	t.Helper()
	out, err := s.Salaries(ctx, a, month)
	if err != nil {
		t.Fatal(err)
	}
	x := payItem(out, jsval.ToNumber(id))
	if x == nil {
		return ""
	}
	amount := "-"
	if x.Val("amount") != nil {
		amount = strconv.Itoa(int(jsval.ToNumber(x.Val("amount"))))
	}
	return jsval.Str(x.Val("kind")) + " " + amount
}

// place: đổi vị trí người có dòng id, như tab gửi.
func place(t *testing.T, s *Service, r *fakeRepo, ctx context.Context, a *actor.Actor, id, position string) {
	t.Helper()
	x, _ := r.LockStaff(ctx, jsval.ToNumber(id))
	if _, err := s.EditStaff(ctx, a, id, omap.Of("updatedAt", x.Val("cap_nhat"), "position", position)); err != nil {
		t.Fatal(err)
	}
}

// Ví dụ trong spec: tăng lương áp dụng từ tháng sửa, sửa tháng cũ không đổi tháng đã sửa sau; nghỉ thì không còn trong tổng; CTV không
// vào tổng.
func TestLuongTheoThang(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	my, err := s.SetAccountStaff(ctx, head, uidMy, omap.Of("position", "media", "team", "BRANDS"))
	if err != nil {
		t.Fatal(err)
	}
	ctv, err := s.AddStaff(ctx, head, omap.Of("name", "Hoàng", "position", "ctv", "team", "THAU"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id, month string
		amount    float64
	}{{staffID(my), "2026-12", 9e6}, {staffID(my), "2027-02", 10e6}, {staffID(my), "2027-01", 9.5e6}, {staffID(ctv), "2026-12", 300000}} {
		if err := setPay(t, s, ctx, head, c.id, c.month, c.amount); err != nil {
			t.Fatalf("%v: %v", c, err)
		}
	}
	total := func(month string) any {
		t.Helper()
		x, err := s.Salaries(ctx, head, month)
		if err != nil {
			t.Fatal(err)
		}
		return x.Val("total")
	}
	for month, want := range map[string]float64{"2026-11": 0, "2026-12": 9e6, "2027-01": 9.5e6, "2027-02": 10e6, "2027-03": 10e6} {
		if got := total(month); got != want {
			t.Errorf("tháng %s: %v, muốn %v", month, got, want)
		}
	}
	x, _ := s.Salaries(ctx, head, "2026-12")
	if got := str(t, x.Val("items").([]any)[1]); got != `{"staffId":2,"kind":"job","amount":300000,"left":false}` {
		t.Errorf("CTV: %s", got)
	}
	n := len(r.salaries)
	if err := setPay(t, s, ctx, head, staffID(my), "2026-12", 9e6); err != nil || len(r.salaries) != n {
		t.Errorf("nhập lại số cũ không được thêm dòng: %v %d", err, len(r.salaries)-n)
	}
	// nghỉ từ 01/02: tháng 1 còn, tháng 2 không
	cur, _ := s.ListStaff(ctx, head)
	for _, p := range cur.Val("staff").([]any) {
		if m := p.(*omap.Map); m.Val("userId") == uidMy {
			my = m
		}
	}
	if _, err := s.EditStaff(ctx, head, staffID(my), omap.Of("updatedAt", my.Val("updatedAt"), "status", "left", "leftDate", "2027-02-01")); err != nil {
		t.Fatal(err)
	}
	if total("2027-01") != 9.5e6 || total("2027-02") != 0.0 {
		t.Errorf("đã nghỉ: %v %v", total("2027-01"), total("2027-02"))
	}
}

// Chỉ Head (quản trị) thấy lương: nhân viên dù được tick ô Tạo hay ô của tab, quản trị không được tick đều bị từ chối, dữ liệu không đổi.
func TestLuongPhanQuyen(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	my, err := s.SetAccountStaff(ctx, head, uidMy, omap.Of("position", "media", "team", "BRANDS"))
	if err != nil {
		t.Fatal(err)
	}
	if err := setPay(t, s, ctx, head, staffID(my), "2026-12", 9e6); err != nil {
		t.Fatal(err)
	}
	body := omap.Of("staffId", jsval.ToNumber(staffID(my)), "month", "2026-12", "amount", 1.0, "kind", payMonth, "was", 9e6)
	admin := "12121212-1212-1212-1212-121212121212"                      // quản trị bị giới hạn: không được tick Marketing
	for _, uid := range []string{uidHead, uidQS, uidXem, uidMy, admin} { // uidHead ở vai nhân viên: có ô Tạo
		role := "staff"
		if uid == admin {
			role = "admin"
		}
		a, c := as(uid, "x", role, "c1")
		if _, err := s.Salaries(c, a, "2026-12"); status(err) != 403 {
			t.Errorf("%s xem: %v", uid, err)
		}
		if _, err := s.SetSalary(c, a, body); status(err) != 403 {
			t.Errorf("%s sửa: %v", uid, err)
		}
	}
	qs, qctx := as(uidQS, "qs", "staff", "c1")
	maker, mctx := as(uidHead, "maker", "staff", "c1")
	for _, c := range []struct {
		a    *actor.Actor
		ctx  context.Context
		want bool
	}{{qs, qctx, false}, {maker, mctx, false}, {head, ctx, true}} {
		if l, err := s.ListStaff(c.ctx, c.a); err != nil || l.Val("canMoney") != c.want {
			t.Errorf("canMoney %s: %v %v", c.a.U, l.Val("canMoney"), err)
		}
	}
	if len(r.salaries) != 1 {
		t.Errorf("dữ liệu đổi: %d dòng", len(r.salaries))
	}
	sup, sctx := as(uidSup, "sup", "super", "")
	if _, err := s.Salaries(sctx, sup, "2026-12"); status(err) != 400 {
		t.Errorf("super chưa chọn công ty: %v", err)
	}
}

// Đầu vào sai, số đang thấy đã cũ, loại đã đổi.
func TestLuongTuChoi(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	my, _ := s.SetAccountStaff(ctx, head, uidMy, omap.Of("position", "media", "team", "BRANDS"))
	id := jsval.ToNumber(staffID(my))
	ok := func(kv ...any) *omap.Map {
		b := omap.Of("staffId", id, "month", "2026-12", "amount", 5e6, "kind", payMonth, "was", nil)
		for i := 0; i+1 < len(kv); i += 2 {
			b.Set(kv[i].(string), kv[i+1])
		}
		return b
	}
	for name, c := range map[string]struct {
		body *omap.Map
		code int
	}{
		"số âm":          {ok("amount", -1.0), 400},
		"chữ":            {ok("amount", "9tr"), 400},
		"số lẻ":          {ok("amount", 1.5), 400},
		"quá lớn":        {ok("amount", 2e10), 400},
		"tháng sai":      {ok("month", "2026-13"), 400},
		"was là chữ":     {ok("was", "x"), 400},
		"was cũ":         {ok("was", 4e6), 409},
		"loại đã đổi":    {ok("kind", payJob), 409},
		"không có người": {ok("staffId", 99.0), 404},
		"ngoài phòng":    {ok("staffId", nil, "userId", uidQS), 404},
		"đã có dòng":     {ok("staffId", nil, "userId", uidMy), 409},
	} {
		if _, err := s.SetSalary(ctx, head, c.body); status(err) != c.code {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(r.salaries) != 0 {
		t.Errorf("đã ghi %d dòng", len(r.salaries))
	}
}

// Đổi qua lại CTV và vị trí khác: từ tháng này theo loại mới, trống tới khi nhập; tháng trước giữ nguyên, kể cả số đã nhập trước cho
// tháng sau. Đổi nhầm rồi đổi lại thì số cũ trở lại.
func TestLuongDoiViTri(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	my, _ := s.SetAccountStaff(ctx, head, uidMy, omap.Of("position", "media", "team", "BRANDS"))
	id := staffID(my)
	check := func(step string, want map[string]string) {
		t.Helper()
		for month, w := range want {
			if got := payOf(t, s, ctx, head, id, month); got != w {
				t.Errorf("%s, tháng %s: %q, muốn %q", step, month, got, w)
			}
		}
	}
	for month, amount := range map[string]float64{"2026-11": 9e6} {
		if err := setPay(t, s, ctx, head, id, month, amount); err != nil {
			t.Fatal(err)
		}
	}
	place(t, s, r, ctx, head, id, "ctv")
	check("sang CTV", map[string]string{"2026-10": "month -", "2026-11": "month 9000000", "2026-12": "job -", "2027-03": "job -"})
	place(t, s, r, ctx, head, id, "media")
	check("đổi lại trong tháng", map[string]string{"2026-11": "month 9000000", "2026-12": "month 9000000"})
	if err := setPay(t, s, ctx, head, id, "2027-02", 10e6); err != nil {
		t.Fatal(err)
	}
	place(t, s, r, ctx, head, id, "ctv")
	check("có số tháng sau", map[string]string{"2026-11": "month 9000000", "2026-12": "job -", "2027-02": "job -", "2027-05": "job -"})
	if err := setPay(t, s, ctx, head, id, "2026-11", 8e6); err != nil {
		t.Fatal(err)
	}
	check("sửa tháng cũ sau khi đổi", map[string]string{"2026-11": "month 8000000", "2026-12": "job -"})
}

// Tài khoản chưa xếp: lần nhập lương đầu tạo dòng nhân sự vị trí trống; nhật ký chung không có số tiền.
func TestLuongTaiKhoanChuaXep(t *testing.T) {
	s, r := staffSvc()
	audit := &fakeAudit{}
	s.audit = audit
	head, ctx := as(uidHead, "head", "admin", "c1")
	out, err := s.SetSalary(ctx, head, omap.Of("userId", uidVu, "month", "2026-12", "amount", 7e6, "kind", payMonth, "was", nil))
	if err != nil || out.Val("total") != 7e6 || len(r.staff) != 1 || r.staff[0].Val("vi_tri") != nil {
		t.Fatalf("nhập cho tài khoản chưa xếp: %v %v", out, err)
	}
	if len(audit.lines) != 1 || audit.lines[0] != "Đổi lương nhân sự Marketing|vu: lương tháng 12/2026" {
		t.Errorf("nhật ký: %q", audit.lines)
	}
}

type fakeAudit struct{ lines []string }

func (f *fakeAudit) Audit(_ context.Context, _ *actor.Actor, action, detail string, _ any) {
	f.lines = append(f.lines, action+"|"+detail)
}

// Tài khoản rời phòng: vẫn tính tới khi quản trị đặt ngày nghỉ; Head không đặt được, người khác ngoài ngày nghỉ không đổi được gì.
func TestLuongTaiKhoanRoiPhong(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	my, _ := s.SetAccountStaff(ctx, head, uidMy, omap.Of("position", "media", "team", "BRANDS"))
	if err := setPay(t, s, ctx, head, staffID(my), "2026-11", 9e6); err != nil {
		t.Fatal(err)
	}
	r.users = pick(r.users, func(u *omap.Map) bool { return u.Val("id") != uidMy })
	former := func(month string) []any {
		t.Helper()
		x, err := s.Salaries(ctx, head, month)
		if err != nil {
			t.Fatal(err)
		}
		return x.Val("former").([]any)
	}
	if len(former("2026-10")) != 0 || len(former("2027-03")) != 1 {
		t.Fatalf("chưa đặt ngày nghỉ: %v %v", former("2026-10"), former("2027-03"))
	}
	seen := former("2027-01")[0].(*omap.Map).Val("updatedAt")
	leave := omap.Of("updatedAt", seen, "status", "left", "leftDate", "2027-01-01")
	maker, mctx := as(uidHead, "maker", "staff", "c1") // nhân viên có ô Tạo
	if _, err := s.EditStaff(mctx, maker, staffID(my), leave); status(err) != 404 {
		t.Errorf("người không phải Head đặt ngày nghỉ: %v", err)
	}
	if _, err := s.EditStaff(ctx, head, staffID(my), omap.Of("updatedAt", seen, "team", "THAU")); status(err) != 404 {
		t.Errorf("đổi team người đã rời phòng: %v", err)
	}
	if _, err := s.EditStaff(ctx, head, staffID(my), leave); err != nil {
		t.Fatal(err)
	}
	if len(former("2026-12")) != 1 || len(former("2027-01")) != 0 {
		t.Errorf("sau khi đặt ngày nghỉ: %v %v", former("2026-12"), former("2027-01"))
	}
}

// Nối người thêm tay đã có lương: vào tài khoản đã có lương thì chỉ lấy các tháng trước lần nhập đầu của tài khoản.
func TestLuongTheoKhiNoi(t *testing.T) {
	s, r := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	acc, _ := s.SetAccountStaff(ctx, head, uidMy, omap.Of("position", "media", "team", "BRANDS"))
	hand, _ := s.AddStaff(ctx, head, omap.Of("name", "My tay", "position", "media", "team", "BRANDS"))
	for _, c := range []struct {
		id, month string
		amount    float64
	}{{staffID(acc), "2026-11", 9e6}, {staffID(hand), "2026-10", 6e6}, {staffID(hand), "2026-12", 7e6}} {
		if err := setPay(t, s, ctx, head, c.id, c.month, c.amount); err != nil {
			t.Fatal(err)
		}
	}
	body := omap.Of("userId", uidMy, "updatedAt", hand.Val("updatedAt"))
	maker, mctx := as(uidHead, "maker", "staff", "c1")
	if _, err := s.LinkStaff(mctx, maker, staffID(hand), body); status(err) != 403 || len(r.staff) != 2 {
		t.Fatalf("nhân viên nối người đã có lương: %v, còn %d dòng", err, len(r.staff))
	}
	if _, err := s.LinkStaff(ctx, head, staffID(hand), body); err != nil {
		t.Fatal(err)
	}
	for month, want := range map[string]string{"2026-10": "month 6000000", "2026-11": "month 9000000", "2026-12": "month 9000000"} {
		if got := payOf(t, s, ctx, head, staffID(acc), month); got != want {
			t.Errorf("tháng %s: %q, muốn %q", month, got, want)
		}
	}
	if len(r.staff) != 1 {
		t.Errorf("còn %d dòng nhân sự", len(r.staff))
	}
}
