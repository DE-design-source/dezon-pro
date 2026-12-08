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

// ---- repo giả cho trang Lịch (service_calendar.go) ----

func (f *fakeRepo) AppointmentsInRange(ctx context.Context, from, to string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, r := range f.appts {
		d := jsval.Str(r.Val("ngay"))
		if d >= from && d <= to && jsval.Str(r.Val("trang_thai")) != "cancelled" {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return jsval.ToNumber(out[i].Val("id")) > jsval.ToNumber(out[j].Val("id")) }) // thứ tự lộn: service tự sắp
	return out, nil
}

func (f *fakeRepo) LeadNames(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, id := range ids {
		if l := f.leads[id]; l != nil {
			out = append(out, omap.Of("id", id, "ten_khach", l.Val("ten_khach")))
		}
	}
	return out, nil
}

func calAppt(t *testing.T, f *fakeRepo, lead float64, date, start, by string, members []any, status string) float64 {
	t.Helper()
	r, err := f.InsertAppointment(context.Background(), omap.Of("khach_hang_id", lead, "ngay", date, "gio_bat_dau", start, "gio_ket_thuc", "",
		"tieu_de", "Hẹn "+date+" "+start, "hinh_thuc", "Gặp trực tiếp", "dia_diem", "Văn phòng", "muc_tieu", "Chốt báo giá",
		"thanh_vien", members, "chuan_bi", []any{}, "trang_thai", status, "nguoi_viet", "Quản trị", "nguoi_tao", by))
	if err != nil {
		t.Fatal(err)
	}
	return jsval.ToNumber(r.Val("id"))
}

func calIDs(xs []*omap.Map) []float64 {
	out := []float64{}
	for _, x := range xs {
		out = append(out, jsval.ToNumber(x.Val("id")))
	}
	return out
}

func sameIDs(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// MyAppointments: lịch hẹn của người tạo + của người có tên trong members (không phân biệt hoa thường), trong khoảng ngày,
// bỏ lịch đã huỷ, sắp theo ngày / giờ; phạm vi khách N25; không có quyền Kinh doanh -> rỗng, không lỗi; khoảng ngày sai -> 400.
func TestMyAppointments(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, _ := ctxAs("admin", "ct-1")
	l1 := newLead(t, s, ctx, omap.Of("name", "Anh Ninh"))
	l2 := newLead(t, s, ctx, omap.Of("name", "Chị Hà"))

	byMember := calAppt(t, f, l1, "2026-12-10", "09:00", "u-admin", []any{" BINH "}, "planned")
	byCreator := calAppt(t, f, l1, "2026-12-09", "14:00", "u-staff", []any{}, "planned")
	_ = calAppt(t, f, l1, "2026-12-11", "08:00", "u-admin", []any{"Lan"}, "planned")          // không liên quan
	_ = calAppt(t, f, l1, "2026-12-12", "08:00", "u-admin", []any{"binh"}, "cancelled")       // đã huỷ
	_ = calAppt(t, f, l1, "2027-01-20", "08:00", "u-admin", []any{"binh"}, "planned")         // ngoài khoảng
	done := calAppt(t, f, l2, "2026-12-10", "10:00", "u-admin", []any{"binh"}, "done")        // đã xong vẫn hiện
	allDay := calAppt(t, f, l2, "2026-12-10", "", "u-admin", []any{"Lan", "binh"}, "planned") // không giờ: đứng đầu ngày

	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	sctx := tenant.With(context.Background(), tenant.Ctx{UID: "u-staff", Role: "user", CongTyID: "ct-1"})
	got, err := s.MyAppointments(sctx, staff, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if want := []float64{byCreator, allDay, byMember, done}; !sameIDs(calIDs(got), want) {
		t.Fatalf("lịch hẹn %v, mong %v", calIDs(got), want)
	}
	first := got[2]
	if keys := strings.Join(first.Keys(), ","); keys != "id,leadId,leadName,date,start,end,title,mode,place,goal,members,status,by" {
		t.Errorf("thứ tự khoá: %s", keys)
	}
	if first.Val("leadId") != l1 || first.Val("leadName") != "Anh Ninh" || first.Val("date") != "2026-12-10" || first.Val("start") != "09:00" ||
		first.Val("place") != "Văn phòng" || first.Val("goal") != "Chốt báo giá" || first.Val("status") != "planned" || first.Val("by") != "Quản trị" {
		t.Errorf("lịch hẹn ra sai: %s", mustJSON(t, first))
	}
	if got[3].Val("leadName") != "Chị Hà" {
		t.Errorf("tên khách của lịch hẹn khách 2: %v", got[3].Val("leadName"))
	}

	// phạm vi khách N25: chỉ thấy khách 1
	repo := &scopedRepo{fakeRepo: f, scopes: map[string]*omap.Map{"u-staff": omap.Of("tai_khoan_id", "u-staff", "khach_hang_ids", []any{l1})}}
	s.repo = repo
	got, err = s.MyAppointments(sctx, staff, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if want := []float64{byCreator, byMember}; !sameIDs(calIDs(got), want) {
		t.Errorf("phạm vi khách: %v, mong %v", calIDs(got), want)
	}
	s.repo = f

	// khoảng ngày sai -> 400
	for _, r := range [][2]string{{"2026-12-31", "2026-12-01"}, {"2026-12-01", "x"}, {"2026-02-30", "2026-03-01"}, {"2026-01-01", "2026-03-15"}} {
		if _, err := s.MyAppointments(sctx, staff, r[0], r[1]); status(err) != 400 {
			t.Errorf("khoảng %v phải 400: %v", r, err)
		}
	}

	// không có quyền Kinh doanh / super chưa chọn công ty / tài khoản chưa gắn công ty -> rỗng, không lỗi
	noPerm := newSvc(f, "boc,duan")
	if got, err := noPerm.MyAppointments(sctx, staff, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("không quyền: %v %v", got, err)
	}
	superCtx, super := ctxAs("super", nil)
	if got, err := s.MyAppointments(superCtx, super, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("super chưa chọn công ty: %v %v", got, err)
	}
	noCtCtx, noCt := ctxAs("user", nil)
	if got, err := s.MyAppointments(noCtCtx, noCt, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("chưa gắn công ty: %v %v", got, err)
	}
	if got, err := s.MyAppointments(sctx, nil, "2026-12-01", "2026-12-31"); err != nil || got != nil {
		t.Errorf("không actor: %v %v", got, err)
	}

	// người không tạo và không có tên trong lịch hẹn nào -> mảng rỗng
	other := &actor.Actor{UID: "u-other", U: "khoa", R: "user", CT: "ct-1"}
	if got, err := s.MyAppointments(sctx, other, "2026-12-01", "2026-12-31"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("người khác: %v %v", got, err)
	}
}

// MyAppointments trên Postgres thật: lọc khoảng ngày + bỏ lịch huỷ ở database, cách ly công ty A / B (lịch hẹn của khách
// công ty B có cùng tên thành viên không lọt sang A). Dữ liệu ZZ_cal_*, tự dọn.
func TestMyAppointmentsDB(t *testing.T) {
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
			_, _ = pool.Exec(bg, `delete from companies where code like 'zz\_cal\_%'`)
		}
	}
	clean()
	t.Cleanup(clean)

	newCt := func(code string) any {
		r, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_cal_"+code, "ma", "zz_cal_"+code), database.Opt{NoScope: true})
		if err != nil || len(r) == 0 {
			t.Fatalf("tạo công ty thử: %v", err)
		}
		return r[0].Val("id")
	}
	ctA, ctB := newCt("a"), newCt("b")
	svcOf := func(ct any) (*Service, context.Context, *actor.Actor, *actor.Actor) {
		ctx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct})
		admin := &actor.Actor{U: "zz_admin", R: "admin", CT: ct}
		staff := &actor.Actor{U: "ZZ Bình", R: "user", CT: ct}
		s := New(Deps{DB: db, Users: fakeUsers{}, UserFmt: fakeUsers{}, Lines: fakeLines{}, Projects: fakeProjects{}, Access: legacyAccess{perms: "kinhdoanh"}})
		return s, ctx, admin, staff
	}
	sa, ctxA, adminA, staffA := svcOf(ctA)
	sb, ctxB, adminB, _ := svcOf(ctB)

	lead := func(s *Service, ctx context.Context, a *actor.Actor, name string) float64 {
		l, err := s.CreateLead(ctx, a, omap.Of("name", name))
		if err != nil {
			t.Fatal(err)
		}
		return l.(*omap.Map).Val("id").(float64)
	}
	appt := func(s *Service, ctx context.Context, a *actor.Actor, lead float64, date, start, st string) float64 {
		body := omap.Of("date", date, "start", start, "title", "ZZ hẹn "+date, "members", []any{"zz bình"}, "place", "Công trình")
		if st != "" {
			body.Set("status", st)
		}
		r, err := s.AddAppointment(ctx, a, lead, body)
		if err != nil {
			t.Fatal(err)
		}
		return jsval.ToNumber(r.(*omap.Map).Val("id"))
	}
	la := lead(sa, ctxA, adminA, "ZZ_cal_khach_A")
	lb := lead(sb, ctxB, adminB, "ZZ_cal_khach_B")
	inA := appt(sa, ctxA, adminA, la, "2026-12-10", "09:00", "")
	_ = appt(sa, ctxA, adminA, la, "2026-12-11", "09:00", "cancelled")
	_ = appt(sa, ctxA, adminA, la, "2026-11-30", "09:00", "")
	edge := appt(sa, ctxA, adminA, la, "2026-12-01", "", "done")
	_ = appt(sb, ctxB, adminB, lb, "2026-12-10", "09:00", "")

	got, err := sa.MyAppointments(ctxA, staffA, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if want := []float64{edge, inA}; !sameIDs(calIDs(got), want) {
		t.Fatalf("A thấy %v, mong %v: %s", calIDs(got), want, mustJSON(t, got))
	}
	if got[1].Val("leadName") != "ZZ_cal_khach_A" || got[1].Val("date") != "2026-12-10" || got[1].Val("leadId") != la {
		t.Errorf("lịch hẹn ra sai: %s", mustJSON(t, got[1]))
	}
}
