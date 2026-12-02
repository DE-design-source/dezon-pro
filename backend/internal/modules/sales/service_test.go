package sales

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	apperr "qspro-backend/internal/shared/errors"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// ---- đồ giả ----

type fakeRepo struct {
	tinhNang string
	leads    map[float64]*omap.Map
	acts     []*omap.Map
	staff    []*omap.Map
	nextID   float64
	// bảng con của migration 0053 (service_dashboard_test.go)
	scores   map[float64]*omap.Map
	appts    map[float64]*omap.Map
	tasks    map[float64]*omap.Map
	insights []*omap.Map
	childID  float64
	settings map[string]*omap.Map  // cai_dat_cong_ty (service_aiconfig_test.go)
	recs     map[float64]*omap.Map // kd_ghi_am (recording_test.go)
	recID    float64
	actID    float64
	liveSug  []*omap.Map // kd_goi_y_live (live_coach_test.go)
	liveErr  error
}

func newFake() *fakeRepo { return &fakeRepo{leads: map[float64]*omap.Map{}, nextID: 1} }

func (f *fakeRepo) ListLeads(ctx context.Context) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for i := float64(1); i < f.nextID; i++ {
		if r, ok := f.leads[i]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeRepo) GetLead(ctx context.Context, id float64) (*omap.Map, error) {
	return f.leads[id], nil
}
func (f *fakeRepo) InsertLead(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	r := row.Clone().Set("id", f.nextID)
	f.leads[f.nextID] = r
	f.nextID++
	return r, nil
}
func (f *fakeRepo) UpdateLead(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	r := f.leads[id]
	if r == nil {
		return nil, nil
	}
	patch.Each(func(k string, v any) { r.Set(k, v) })
	return r, nil
}
func (f *fakeRepo) DeleteLead(ctx context.Context, id float64) (int, error) {
	if f.leads[id] == nil {
		return 0, nil
	}
	delete(f.leads, id)
	return 1, nil
}
func (f *fakeRepo) ListActivities(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	return f.acts, nil
}
func (f *fakeRepo) InsertActivity(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	if !row.Has("id") {
		f.actID++
		row.Set("id", f.actID)
	}
	f.acts = append(f.acts, row)
	return row, nil
}
func (f *fakeRepo) ListStaff(ctx context.Context) ([]*omap.Map, error) { return f.staff, nil }

type fakeUsers struct{ perms string }

func (u fakeUsers) GetByID(ctx context.Context, id any) (*omap.Map, error) {
	return omap.Of("perms", u.perms), nil
}
func (u fakeUsers) UserOut(row *omap.Map) *omap.Map { return row }
func (u fakeUsers) PermsArr(v any) []any {
	out := []any{}
	for _, x := range regexp.MustCompile(`\s*,\s*`).Split(jsval.Str(v), -1) {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

type fakeLines map[string][]any

func (l fakeLines) GetLines(ctx context.Context, ma any) ([]any, error) { return l[jsval.Str(ma)], nil }

type fakeProjects map[string]bool

func (p fakeProjects) GetProject(ctx context.Context, ma any) (*omap.Map, error) {
	if p[jsval.Str(ma)] {
		return omap.Of("maDA", ma), nil
	}
	return nil, nil
}

// fakeDelivery: ghi lại lời gọi sang module delivery ("ensure:<kind>:<giá trị>" / "rename:<tên cũ>><tên mới>" /
// "detach:<kind>:<id>" / "delete:<kind>:<id>")
type fakeDelivery struct{ calls []string }

func (d *fakeDelivery) EnsureFromLead(ctx context.Context, a *actor.Actor, lead *omap.Map, v float64, kind string) (bool, error) {
	d.calls = append(d.calls, "ensure:"+kind+":"+jsval.Str(v))
	return true, nil
}
func (d *fakeDelivery) RenameFromLead(ctx context.Context, old, lead *omap.Map) error {
	d.calls = append(d.calls, "rename:"+jsval.Str(old.Val("ten_khach"))+">"+jsval.Str(lead.Val("ten_khach")))
	return nil
}
func (d *fakeDelivery) DetachFromLead(ctx context.Context, leadID any, kind string, deleted bool) error {
	if deleted {
		d.calls = append(d.calls, "delete:"+kind+":"+jsval.Str(leadID))
	} else {
		d.calls = append(d.calls, "detach:"+kind+":"+jsval.Str(leadID))
	}
	return nil
}

func newSvc(f *fakeRepo, perms string) *Service {
	s := New(Deps{Repo: f, Users: fakeUsers{perms}, UserFmt: fakeUsers{perms}, Access: legacyAccess{perms: perms, tinhNang: f.tinhNang},
		Lines:    fakeLines{"DA-1": {omap.Of("thanhTienBan", 1000.0, "thanhTienVon", 600.0), omap.Of("thanhTienBan", 500.0, "thanhTienVon", 300.0)}},
		Projects: fakeProjects{"DA-1": true}})
	s.now = func() time.Time { return time.Date(2026, 10, 28, 20, 0, 0, 0, time.UTC) } // 29/10 giờ VN
	return s
}

func ctxAs(role string, ct any) (context.Context, *actor.Actor) {
	return tenant.With(context.Background(), tenant.Ctx{UID: "u-1", Role: role, CongTyID: ct}),
		&actor.Actor{UID: "u-1", U: "an", R: role, CT: ct}
}

func status(err error) int {
	var e *apperr.AppError
	if errors.As(err, &e) {
		st, _ := apperr.Status(err)
		return st
	}
	return 0
}

// ---- test ----

func TestQuyen(t *testing.T) {
	cases := []struct {
		name, role, perms, tinhNang string
		ct                          any
		want                        int // 0 = được
	}{
		{"nhân viên chưa cấp tab", "user", "boc,duan", "", "ct-1", 403},
		{"nhân viên được cấp tab", "user", "boc, kinhdoanh", "", "ct-1", 0},
		{"admin", "admin", "", "", "ct-1", 0},
		{"công ty thiếu tính năng", "admin", "", "boc,duan", "ct-1", 403},
		{"công ty có tính năng", "user", "kinhdoanh", "boc,kinhdoanh", "ct-1", 0},
		{"super chưa xem như công ty", "super", "", "", nil, 400},
		{"nhân viên không có công ty", "user", "kinhdoanh", "", nil, 403},
	}
	for _, c := range cases {
		f := newFake()
		f.tinhNang = c.tinhNang
		ctx, a := ctxAs(c.role, c.ct)
		_, err := newSvc(f, c.perms).ListLeads(ctx, a)
		if got := status(err); got != c.want {
			t.Errorf("%s: status %d (%v), mong %d", c.name, got, err, c.want)
		}
	}
}

// Phân quyền 3 cấp (N21): nhân viên có dòng phân quyền riêng chỉ cho xem Kinh doanh -> đọc được, tạo / sửa / xoá bị chặn;
// chưa nối Access -> chỉ super vào được.
func TestQuyenTheoThaoTac(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	s.access = legacyAccess{perms: "kinhdoanh", grant: omap.Of("kinhdoanh", omap.Of("pipeline", []any{"view"}))}
	ctx, a := ctxAs("user", "ct-1")
	if _, err := s.ListLeads(ctx, a); err != nil {
		t.Errorf("xem: %v", err)
	}
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "A")); status(err) != 403 || err.Error() != "Tài khoản không có quyền thêm khách hàng ở Kinh doanh" {
		t.Errorf("tạo khi chỉ có quyền xem phải 403: %v", err)
	}
	// ghi khách hàng theo tab: Pipeline hoặc bảng con Dự án (thêm thẻ / chuyển cột); xoá chỉ ở Pipeline; tab khác không tính
	for _, c := range []struct {
		tab               string
		acts              []any
		create, edit, del bool
	}{
		{"pipeline", []any{"view", "create", "edit", "delete"}, true, true, true},
		{"design-board", []any{"view", "create", "edit", "delete"}, true, true, false},
		{"construction-board", []any{"view", "edit"}, false, true, false},
		{"tasks", []any{"view", "create", "edit", "delete"}, false, false, false},
	} {
		s.access = legacyAccess{grant: omap.Of("kinhdoanh", omap.Of(c.tab, c.acts))}
		if err := s.allow(ctx, a, "create", tabsLeadWrite...); (err == nil) != c.create {
			t.Errorf("%s: tạo %v", c.tab, err)
		}
		if err := s.allow(ctx, a, "edit", tabsLeadWrite...); (err == nil) != c.edit {
			t.Errorf("%s: sửa %v", c.tab, err)
		}
		if err := s.allow(ctx, a, "delete", tabsLeadDelete...); (err == nil) != c.del {
			t.Errorf("%s: xoá %v", c.tab, err)
		}
		if err := s.allow(ctx, a, "view"); err != nil {
			t.Errorf("%s: xem %v", c.tab, err)
		}
	}
	s.access = nil
	if _, err := s.ListLeads(ctx, a); status(err) != 403 {
		t.Errorf("thiếu Access phải 403: %v", err)
	}
	sctx, sa := ctxAs("super", "ct-1")
	if _, err := s.ListLeads(sctx, sa); err != nil {
		t.Errorf("super: %v", err)
	}
}

func TestTaoSuaKhachHang(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")

	if _, err := s.CreateLead(ctx, a, omap.Of("name", "  ")); status(err) != 400 {
		t.Errorf("tên rỗng phải 400: %v", err)
	}
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "A", "stage", "xx")); status(err) != 400 {
		t.Errorf("giai đoạn lạ phải 400: %v", err)
	}
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", "DA-cong-ty-khac")); status(err) != 400 {
		t.Errorf("dự án QS không thuộc công ty phải 400: %v", err)
	}
	l, err := s.CreateLead(ctx, a, omap.Of("name", " Anh Minh ", "valueVnd", 1.5e9, "assignees", []any{omap.Of("name", "Lan", "role", "TK"), omap.Of("name", "")},
		"categories", []any{"Thiết kế nội thất", " "}))
	if err != nil {
		t.Fatal(err)
	}
	m := l.(*omap.Map)
	if m.Val("name") != "Anh Minh" || m.Val("stage") != "tiep-can" || m.Val("creator") != "an" || m.Val("valueVnd") != 1.5e9 {
		t.Errorf("tạo: %s", mustJSON(t, m))
	}
	if len(m.Val("assignees").([]any)) != 1 || len(m.Val("categories").([]any)) != 1 || m.Val("wonAt") != nil || m.Val("quote") != nil {
		t.Errorf("tạo: lọc người phụ trách / hạng mục rỗng sai: %s", mustJSON(t, m))
	}
	id := m.Val("id").(float64)

	// ngày tạo / ngày chốt cho trước (nạp dữ liệu mẫu)
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "B", "createdAt", "27/09/2026")); status(err) != 400 {
		t.Errorf("createdAt sai định dạng phải 400: %v", err)
	}
	l2, err := s.CreateLead(ctx, a, omap.Of("name", "B", "stage", "thi-cong", "createdAt", "2026-09-27", "wonAt", "2026-10-15"))
	if m2 := l2.(*omap.Map); err != nil || m2.Val("createdAt") != "2026-09-27" || m2.Val("wonAt") != "2026-10-15" {
		t.Errorf("ngày cho trước: %v %s", err, mustJSON(t, m2))
	}

	// kéo sang chốt hợp đồng -> có ngày chốt (giờ VN); sang bảng thiết kế vẫn giữ ngày chốt; trượt thầu -> xoá
	l, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "chot-hd"))
	if l.(*omap.Map).Val("wonAt") != "2026-10-29" {
		t.Errorf("chốt: wonAt = %v", l.(*omap.Map).Val("wonAt"))
	}
	s.now = func() time.Time { return time.Date(2026, 11, 5, 1, 0, 0, 0, time.UTC) }
	l, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "thiet-ke", "sub", "concept"))
	if m := l.(*omap.Map); m.Val("wonAt") != "2026-10-29" || m.Val("sub") != "concept" || m.Val("name") != "Anh Minh" {
		t.Errorf("sang thiết kế: %s", mustJSON(t, m))
	}
	l, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "truot-thau"))
	if l.(*omap.Map).Val("wonAt") != nil {
		t.Errorf("trượt thầu phải xoá wonAt: %v", l.(*omap.Map).Val("wonAt"))
	}

	// gắn dự án QS -> quote = tổng dòng bóc tách
	l, err = s.UpdateLead(ctx, a, id, omap.Of("maDA", "DA-1"))
	if err != nil {
		t.Fatal(err)
	}
	if q := l.(*omap.Map).Val("quote").(*omap.Map); q.Val("ban") != 1500.0 || q.Val("von") != 900.0 {
		t.Errorf("quote: %s", mustJSON(t, q))
	}
	// sửa ngày tạo: yyyy-mm-dd; sai định dạng -> 400; chuỗi rỗng -> giữ nguyên
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("createdAt", "14/11/2026")); status(err) != 400 {
		t.Errorf("sửa createdAt sai định dạng phải 400: %v", err)
	}
	l, err = s.UpdateLead(ctx, a, id, omap.Of("createdAt", "2026-11-10"))
	if err != nil || l.(*omap.Map).Val("createdAt") != "2026-11-10" {
		t.Errorf("sửa ngày tạo: %v %v", err, l)
	}
	l, _ = s.UpdateLead(ctx, a, id, omap.Of("createdAt", "", "note", "x"))
	if l.(*omap.Map).Val("createdAt") != "2026-11-10" {
		t.Errorf("createdAt rỗng phải giữ nguyên: %v", l.(*omap.Map).Val("createdAt"))
	}
	if _, err := s.UpdateLead(ctx, a, 99, omap.Of("stage", "tu-van")); status(err) != 404 {
		t.Errorf("sửa khách không có phải 404: %v", err)
	}
	if r, err := s.DeleteLead(ctx, a, id); err != nil || r.(*omap.Map).Val("ok") != true {
		t.Errorf("xoá: %v %v", r, err)
	}
	if _, err := s.DeleteLead(ctx, a, id); status(err) != 404 {
		t.Errorf("xoá lần 2 phải 404: %v", err)
	}
}

// Bàn giao: gửi tới phòng nào thì chỉ có dự án ở trang phòng đó - phiếu gửi từ đúng giai đoạn đang đứng tới Thiết kế -> design,
// Thi công -> construction; không có phiếu đó (hoặc gửi QS): cột thiet-ke -> design, thi-cong -> construction, tu-van / dam-phan
// -> không trang nào. Giá trị = giá trị ước tính. Chỉ gọi delivery khi giai đoạn / phiếu đổi (đồng bộ lại cả 2 trang theo dòng vừa
// ghi) hoặc tên / loại công trình đổi - sửa thứ khác không đụng dự án (không ghi đè giá trị HĐ, không tạo lại dự án đã xoá).
// Trang không cần -> detach (ẩn), cần -> ensure (tạo / hiện lại), xoá khách -> delete.
func TestBanGiaoDuAn(t *testing.T) {
	f, d := newFake(), &fakeDelivery{}
	s := newSvc(f, "")
	s.delivery = d
	ctx, a := ctxAs("admin", "ct-1")
	want := func(step string, calls ...string) {
		t.Helper()
		if strings.Join(d.calls, " ") != strings.Join(calls, " ") {
			t.Errorf("%s: %v, mong %v", step, d.calls, calls)
		}
		d.calls = nil
	}
	phieu := func(dept, stage string) *omap.Map {
		return omap.Of("status", "pending-handoff", "dept", dept, "stage", stage)
	}
	const (
		dsD, dsC   = "detach:design:1", "detach:construction:1"
		en2D       = "ensure:design:2000000000"
		en3D, en3C = "ensure:design:3000000000", "ensure:construction:3000000000"
	)
	l, err := s.CreateLead(ctx, a, omap.Of("name", "Chị Hoa", "stage", "tu-van", "valueVnd", 2e9, "maDA", "DA-1"))
	if err != nil {
		t.Fatal(err)
	}
	id := l.(*omap.Map).Val("id").(float64)
	want("tạo ở tu-van, chưa gửi phiếu")
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", phieu("Thiết kế", "tu-van")))
	want("gửi phiếu tu-van tới Phòng Thiết kế", en2D, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("note", "gọi lại", "phone", "0909", "assignees", []any{omap.Of("name", "Lan")}))
	want("sửa thứ khác")
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("name", "Chị Hoa Lê"))
	want("đổi tên", "rename:Chị Hoa>Chị Hoa Lê")
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", phieu("Thi công", "tu-van")))
	want("gửi lại phiếu tới Phòng Thi công", dsD, "ensure:construction:2000000000")
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "dam-phan", "valueVnd", 3e9))
	want("sang dam-phan, chưa gửi phiếu mới (phiếu tu-van không còn tính)", dsD, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", phieu("QS", "dam-phan")))
	want("phiếu dam-phan gửi QS", dsD, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", phieu("Thiết kế", "dam-phan")))
	want("phiếu dam-phan gửi Phòng Thiết kế", en3D, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "thiet-ke"))
	want("sang cột Dự án (Thiết kế), chưa gửi phiếu cột", en3D, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", phieu("Thi công", "thiet-ke")))
	want("phiếu cột Thiết kế gửi Phòng Thi công", dsD, en3C)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", phieu("QS", "thiet-ke")))
	want("phiếu cột Thiết kế gửi QS -> trang của cột", en3D, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "thi-cong"))
	want("sang cột Dự án (Thi công)", dsD, en3C)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "bao-gia"))
	want("sang bao-gia (ra ngoài)", dsD, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("name", "Chị Hoa L."))
	want("đổi tên khi ở ngoài (dự án đang ẩn đổi theo)", "rename:Chị Hoa Lê>Chị Hoa L.")
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("stage", "tu-van"))
	want("quay lại tu-van (phiếu gần nhất của thiet-ke)", dsD, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", omap.Of("status", "pending-handoff", "dept", "Thiết kế")))
	want("phiếu cũ không ghi giai đoạn vẫn tính ở tu-van", en3D, dsC)
	_, _ = s.UpdateLead(ctx, a, id, omap.Of("handoff", nil))
	want("bỏ phiếu", dsD, dsC)
	if _, err := s.DeleteLead(ctx, a, id); err != nil {
		t.Fatal(err)
	}
	want("xoá", "delete::1")

	// tạo thẳng ở cột Dự án (Thi công) -> chỉ Quản lý dự án
	_, _ = s.CreateLead(ctx, a, omap.Of("name", "Anh Bình", "stage", "thi-cong", "valueVnd", 1e9))
	want("tạo ở thi-cong", "ensure:construction:1000000000")
	// phiếu cũ không ghi giai đoạn không đổi trang của cột
	_, _ = s.CreateLead(ctx, a, omap.Of("name", "Cô Lan", "stage", "thiet-ke", "valueVnd", 1e9, "handoff", omap.Of("dept", "Thi công")))
	want("cột thiet-ke + phiếu cũ Thi công", "ensure:design:1000000000")

	// bao-gia-thi-cong không còn tính là đã chốt
	l, _ = s.CreateLead(ctx, a, omap.Of("name", "B", "stage", "bao-gia-thi-cong"))
	if l.(*omap.Map).Val("wonAt") != nil {
		t.Errorf("bao-gia-thi-cong không phải đã chốt: %v", l.(*omap.Map).Val("wonAt"))
	}
}

func TestChamSoc(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")
	l, _ := s.CreateLead(ctx, a, omap.Of("name", "A"))
	id := l.(*omap.Map).Val("id").(float64)
	if _, err := s.AddActivity(ctx, a, id, omap.Of("type", "fax", "title", "x")); status(err) != 400 {
		t.Errorf("loại lạ phải 400: %v", err)
	}
	if _, err := s.AddActivity(ctx, a, id, omap.Of("type", "call", "title", "")); status(err) != 400 {
		t.Errorf("thiếu tiêu đề phải 400: %v", err)
	}
	if _, err := s.AddActivity(ctx, a, 99, omap.Of("type", "call", "title", "x")); status(err) != 404 {
		t.Errorf("khách không có phải 404: %v", err)
	}
	r, err := s.AddActivity(ctx, a, id, omap.Of("type", "call", "title", "Gọi", "outcome", "good", "next", "2026-11-02"))
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(*omap.Map); m.Val("date") != "2026-10-29" || m.Val("by") != "an" || m.Val("next") != "2026-11-02" {
		t.Errorf("chăm sóc: %s", mustJSON(t, m))
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Rule 28 (database-rules.md): công ty A không đọc / sửa / xoá được khách hàng của B, không ghi chăm sóc vào khách của B.
// Chạy trên qspro_gotest (TEST_DATABASE_URL), cần 2 công ty có sẵn.
func TestCachLyCongTyDB(t *testing.T) {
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
	t.Cleanup(func() {
		if pool, err := db.Pool(); err == nil {
			_, _ = pool.Exec(bg, `delete from sales_leads where customer_name like 'ZZ\_kd\_%'`)
		}
	})
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	svcOf := func(ct any) (*Service, context.Context, *actor.Actor) {
		ctx, a := ctxAs("admin", ct)
		a.UID, ctx = nil, tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ct})
		return New(Deps{DB: db, Users: fakeUsers{}, UserFmt: fakeUsers{}, Lines: fakeLines{}, Projects: fakeProjects{}, Access: legacyAccess{}}), ctx, a
	}
	sa, ctxA, aA := svcOf(cts[0].Val("id"))
	sb, ctxB, aB := svcOf(cts[1].Val("id"))

	lb, err := sb.CreateLead(ctxB, aB, omap.Of("name", "ZZ_kd_B", "stage", "bao-gia", "assignees", []any{omap.Of("name", "Lan", "role", "TK")}))
	if err != nil {
		t.Fatal(err)
	}
	idB := lb.(*omap.Map).Val("id").(float64)
	if _, err := sb.AddActivity(ctxB, aB, idB, omap.Of("type", "call", "title", "ZZ gọi")); err != nil {
		t.Fatal(err)
	}

	list, err := sa.ListLeads(ctxA, aA)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range list.(*omap.Map).Val("leads").([]any) {
		if x.(*omap.Map).Val("id") == idB {
			t.Error("A thấy khách hàng của B")
		}
	}
	if _, err := sa.UpdateLead(ctxA, aA, idB, omap.Of("name", "ZZ_kd_hack")); status(err) != 404 {
		t.Errorf("A sửa khách của B phải 404: %v", err)
	}
	if _, err := sa.DeleteLead(ctxA, aA, idB); status(err) != 404 {
		t.Errorf("A xoá khách của B phải 404: %v", err)
	}
	if _, err := sa.ListActivities(ctxA, aA, idB); status(err) != 404 {
		t.Errorf("A đọc chăm sóc của B phải 404: %v", err)
	}
	if _, err := sa.AddActivity(ctxA, aA, idB, omap.Of("type", "call", "title", "x")); status(err) != 404 {
		t.Errorf("A ghi chăm sóc vào khách của B phải 404: %v", err)
	}
	// lớp dữ liệu cũng chặn khi gọi thẳng (bỏ qua bước kiểm của service)
	if _, err := db.InsertOne(ctxA, "kd_cham_soc", omap.Of("khach_hang_id", idB, "ngay", "2026-10-28", "loai", "call", "tieu_de", "x")); err == nil {
		t.Error("lớp dữ liệu cho A chèn chăm sóc vào khách của B")
	}
	// B vẫn còn nguyên, jsonb / mảng đọc lại đúng
	got, err := sb.ListActivities(ctxB, aB, idB)
	if err != nil || len(got.([]any)) != 1 {
		t.Errorf("B đọc chăm sóc: %v %v", got, err)
	}
	lb2, _ := sb.repo.GetLead(ctxB, idB)
	if lb2 == nil || jsval.Str(lb2.Val("ten_khach")) != "ZZ_kd_B" || len(lb2.Val("phu_trach").([]any)) != 1 {
		t.Errorf("khách của B bị đổi: %v", lb2)
	}
}

// Danh sách tài khoản để giao phụ trách: người vào được Kinh doanh (admin / được cấp tab) xếp trước, rồi theo tên;
// thiếu họ tên thì dùng tên đăng nhập; không trả perms; nhân viên chưa cấp tab thì không đọc được.
func TestListStaff(t *testing.T) {
	f := newFake()
	f.staff = []*omap.Map{
		omap.Of("username", "tuannguyen", "ho_ten", "Tuấn Nguyễn", "phong_ban", "Kinh doanh", "role", "staff", "perms", "boc,kinhdoanh"),
		omap.Of("username", "mai", "ho_ten", "sao mai", "phong_ban", "", "role", "staff", "perms", "boc"),
		omap.Of("username", "lien", "ho_ten", "", "phong_ban", "Dự toán", "role", "admin", "perms", ""),
		omap.Of("username", "", "ho_ten", "rỗng", "role", "staff"),
	}
	ctx, a := ctxAs("user", "ct-1")
	r, err := newSvc(f, "kinhdoanh").ListStaff(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, x := range r.(*omap.Map).Val("staff").([]any) {
		m := x.(*omap.Map)
		if m.Has("perms") {
			t.Errorf("không được trả perms: %v", m)
		}
		got = append(got, jsval.Str(m.Val("username"))+"|"+jsval.Str(m.Val("name"))+"|"+jsval.Str(m.Val("sales")))
	}
	want := []string{"lien|lien|true", "tuannguyen|Tuấn Nguyễn|true", "mai|sao mai|false"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("staff = %v, mong %v", got, want)
	}
	if _, err := newSvc(f, "boc").ListStaff(ctx, a); status(err) != 403 {
		t.Errorf("nhân viên chưa cấp tab: %v, mong 403", err)
	}
}

// Người phụ trách giữ tên đăng nhập khi chọn từ danh sách tài khoản; gõ tay (không có username) thì chỉ có tên.
func TestAssigneeUsername(t *testing.T) {
	f := newFake()
	ctx, a := ctxAs("admin", "ct-1")
	s := newSvc(f, "")
	body := omap.Of("name", "Khách A", "assignees", []any{
		omap.Of("name", "Tuấn Nguyễn", "role", "PM-KD", "username", "tuannguyen", "x", "bỏ"),
		omap.Of("name", "Người ngoài", "role", ""),
	})
	if _, err := s.CreateLead(ctx, a, body); err != nil {
		t.Fatal(err)
	}
	pt := f.leads[1].Val("phu_trach").([]any)
	if u := pt[0].(*omap.Map); jsval.Str(u.Val("username")) != "tuannguyen" || u.Has("x") {
		t.Errorf("assignee 0 = %v", u)
	}
	if u := pt[1].(*omap.Map); u.Has("username") {
		t.Errorf("assignee 1 không được có username: %v", u)
	}
}

// Truy vấn của GET /sales/staff trên Postgres thật: mỗi công ty chỉ thấy tài khoản đang hoạt động của chính mình (users thuộc TenantTables).
func TestListStaffDB(t *testing.T) {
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
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	for _, c := range cts {
		ct := c.Val("id")
		ctx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct})
		rows, err := newPgRepo(db).ListStaff(ctx) // gọi thẳng repo: công ty thử có thể chưa bật tính năng Kinh doanh
		if err != nil {
			t.Fatal(err)
		}
		want, err := db.Select(bg, "users", database.SelectOpt{Select: "username", Filter: database.Eq("cong_ty_id", ct) + "&" + database.Eq("active", true), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != len(want) {
			t.Errorf("công ty %v: %d tài khoản, mong %d", ct, len(rows), len(want))
		}
		for _, r := range rows {
			if r.Has("cong_ty_id") || !r.Has("ho_ten") || !r.Has("perms") {
				t.Errorf("cột trả về sai: %v", r)
			}
		}
	}
}

type fakeNotifier struct{ got []string }

func (n *fakeNotifier) Notify(ctx context.Context, userID any, kind, title, body string, refID any) {
	n.got = append(n.got, jsval.Str(userID)+"|"+kind+"|"+body+"|"+jsval.Str(refID))
}

// Giao người phụ trách: chỉ người VỪA được thêm (có username, tài khoản thuộc công ty) nhận thông báo; không báo người giao,
// không báo lại người đã có, người gõ tay (không username) và tài khoản không có trong công ty thì bỏ qua.
func TestNotifyAssigned(t *testing.T) {
	f := newFake()
	f.staff = []*omap.Map{
		omap.Of("id", 7.0, "username", "tuannguyen", "ho_ten", "Tuấn Nguyễn", "role", "staff", "perms", "kinhdoanh"),
		omap.Of("id", 8.0, "username", "mai", "ho_ten", "sao mai", "role", "staff", "perms", ""),
		omap.Of("id", 1.0, "username", "an", "ho_ten", "An", "role", "admin", "perms", ""),
	}
	n := &fakeNotifier{}
	s := newSvc(f, "")
	s.notifier = n
	ctx, a := ctxAs("admin", "ct-1")
	as := func(xs ...*omap.Map) []any {
		out := []any{}
		for _, x := range xs {
			out = append(out, x)
		}
		return out
	}
	tuan := omap.Of("name", "Tuấn Nguyễn", "role", "PM-KD", "username", "tuannguyen")
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "Khách A", "assignees", as(tuan,
		omap.Of("name", "An", "username", "an"), omap.Of("name", "Gõ tay"), omap.Of("name", "Người lạ", "username", "nguoila")))); err != nil {
		t.Fatal(err)
	}
	if want := []string{`7|kd_assign|an giao bạn phụ trách khách hàng "Khách A"|1`}; strings.Join(n.got, ",") != strings.Join(want, ",") {
		t.Errorf("tạo: %v, mong %v", n.got, want)
	}
	n.got = nil
	if _, err := s.UpdateLead(ctx, a, 1, omap.Of("assignees", as(tuan, omap.Of("name", "sao mai", "username", "mai")))); err != nil {
		t.Fatal(err)
	}
	if want := []string{`8|kd_assign|an giao bạn phụ trách khách hàng "Khách A"|1`}; strings.Join(n.got, ",") != strings.Join(want, ",") {
		t.Errorf("sửa: %v, mong %v", n.got, want)
	}
	n.got = nil
	if _, err := s.UpdateLead(ctx, a, 1, omap.Of("stage", "tu-van")); err != nil {
		t.Fatal(err)
	}
	if len(n.got) != 0 {
		t.Errorf("không đổi người phụ trách mà vẫn báo: %v", n.got)
	}
}

// PublicBids giả: Postgres lọc công ty Dezon + đang đăng (postgres.go); bản giả trả mọi khách để thử lớp lọc lại của service.
func (f *fakeRepo) PublicBids(ctx context.Context) ([]*omap.Map, error) { return f.ListLeads(ctx) }

// Đăng mời thầu (Vua Thầu): bật đăng thiếu trường bắt buộc -> 400; API công khai chỉ trả khách đang đăng, đúng khoá của hợp đồng
// API, không lộ SĐT / email / địa chỉ / ghi chú / người phụ trách.
func TestDangMoiThau(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")
	l, err := s.CreateLead(ctx, a, omap.Of("name", "Mr. Đồng Văn Ngọc", "phone", "0912345678", "email", "ngoc@example.com",
		"address", "Số 12 ngõ 34 Phạm Văn Đồng", "notes", "Ghi chú nội bộ XYZ", "concept", "Concept bí mật", "manager", "Quản Lý A",
		"creator", "Người Tạo B", "boqFile", "boq-bi-mat.xlsx", "assignees", []any{omap.Of("name", "Sale C", "username", "salec")},
		"projectType", "Trường học", "scale", "5 tầng, 3.200 m²", "valueVnd", 2.6e9, "categories", []any{"Thiết kế"}, "stage", "tu-van"))
	if err != nil {
		t.Fatal(err)
	}
	id := jsval.ToNumber(l.(*omap.Map).Val("id"))
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "Khách chưa đăng", "phone", "0987000111", "bidTitle", "Dự án ẩn", "bidProvince", "Huế")); err != nil {
		t.Fatal(err)
	}
	bad := []struct {
		name string
		do   func() error
		msg  string
	}{
		{"bật đăng thiếu tỉnh, hạn", func() error {
			_, err := s.UpdateLead(ctx, a, id, omap.Of("bidPublished", true, "bidTitle", "X"))
			return err
		}, "Đăng mời thầu cần nhập: Tỉnh / Thành phố, Hạn đóng thầu"},
		{"tạo mới bật đăng thiếu cả 3", func() error {
			_, err := s.CreateLead(ctx, a, omap.Of("name", "B", "bidPublished", true))
			return err
		}, "Đăng mời thầu cần nhập: Tiêu đề dự án, Tỉnh / Thành phố, Hạn đóng thầu"},
		{"ngày không có thật", func() error {
			_, err := s.UpdateLead(ctx, a, id, omap.Of("bidDeadline", "2027-02-30"))
			return err
		}, "Ngày không hợp lệ: bidDeadline"},
	}
	for _, c := range bad {
		if err := c.do(); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%s: %v, mong 400 %q", c.name, err, c.msg)
		}
	}
	if r, err := s.PublicBids(context.Background()); err != nil || len(r.([]any)) != 0 {
		t.Fatalf("chưa bật đăng mà API trả %v %v", r, err)
	}

	s.now = func() time.Time { return time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC) } // 9:00 giờ VN
	out, err := s.UpdateLead(ctx, a, id, omap.Of("bidPublished", true, "bidTitle", " Thiết kế Trường Cao đẳng Cơ Điện Hà Nội ",
		"bidProvince", "Hà Nội", "bidWard", "Phường Bắc Từ Liêm", "bidOpenDate", "2026-12-01", "bidDeadline", "2027-03-22",
		"bidStartDate", "2027-05-01", "bidFinishDate", "", "bidDescription", "1. Hiện trạng\n- Đất trống", "bidResult", ""))
	if err != nil {
		t.Fatal(err)
	}
	if m := out.(*omap.Map); m.Val("bidPublished") != true || m.Val("bidDeadline") != "2027-03-22" || m.Val("bidFinishDate") != "" ||
		m.Val("bidPublishedAt") != "2026-12-01T02:00:00Z" {
		t.Errorf("leadOut: %v", m)
	}
	// đang đăng: xoá trường bắt buộc -> 400; sửa trường khác không đổi thời điểm đăng
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("bidDeadline", "")); status(err) != 400 {
		t.Errorf("bỏ hạn khi đang đăng: %v", err)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC) }
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("bidResult", "Đã chọn nhà thầu", "stage", "tu-van")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("bidResult", "")); err != nil {
		t.Fatal(err)
	}

	r, err := s.PublicBids(context.Background()) // không đăng nhập, không công ty
	if err != nil {
		t.Fatal(err)
	}
	b, err := omap.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"id":1,"code":"VT-000001","slug":"thiet-ke-truong-cao-dang-co-dien-ha-noi","title":"Thiết kế Trường Cao đẳng Cơ Điện Hà Nội",` +
		`"customer":"Mr. Đồng Văn Ngọc","province":"Hà Nội","ward":"Phường Bắc Từ Liêm","projectType":"Trường học","stage":"Tư vấn (Concept)",` +
		`"categories":["Thiết kế"],"scale":"5 tầng, 3.200 m²","valueVnd":2600000000,"publishedAt":"2026-12-01T09:00:00+07:00",` +
		`"openDate":"2026-12-01","deadline":"2027-03-22","startDate":"2027-05-01","finishDate":"","description":"1. Hiện trạng\n- Đất trống",` +
		`"result":"","photos":[],"files":[]}]`
	if string(b) != want {
		t.Errorf("API công khai:\n%s\nmong\n%s", b, want)
	}
	for _, x := range []string{"0912345678", "ngoc@example.com", "Phạm Văn Đồng", "Ghi chú nội bộ", "Concept bí mật", "Quản Lý A", "Người Tạo B",
		"boq-bi-mat", "Sale C", "salec", "Khách chưa đăng", "0987000111", "Dự án ẩn", "phone", "email", "address", "note", "assignees",
		"manager", "creator", "handoff", "boq", "company", "ct-1"} {
		if strings.Contains(string(b), x) {
			t.Errorf("API công khai lộ %q", x)
		}
	}

	// tắt đăng -> biến mất; bật lại -> thời điểm đăng mới
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("bidPublished", false)); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.PublicBids(context.Background()); len(r.([]any)) != 0 {
		t.Errorf("tắt đăng vẫn còn: %v", r)
	}
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("bidPublished", true)); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.PublicBids(context.Background()); len(r.([]any)) != 1 || r.([]any)[0].(*omap.Map).Val("publishedAt") != "2026-12-05T09:00:00+07:00" {
		t.Errorf("bật lại: %v", r)
	}
}

func TestBidSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Thiết kế Trường Cao đẳng Cơ Điện Hà Nội": "thiet-ke-truong-cao-dang-co-dien-ha-noi",
		"  ĐƯỜNG 2/9 -- Khu Ứng Hòa, Ơ Ư!! ":      "duong-2-9-khu-ung-hoa-o-u",
		"":                         "",
		strings.Repeat("Nhà ", 30): strings.TrimRight(strings.Repeat("nha-", 20), "-"),
	} {
		if got := bidSlug(in); got != want {
			t.Errorf("bidSlug(%q) = %q, mong %q", in, got, want)
		}
	}
}
