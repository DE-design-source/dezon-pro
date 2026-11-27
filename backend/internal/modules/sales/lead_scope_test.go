package sales

import (
	"context"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// ---- kd_pham_vi_khach trên kho giả: lưu ngoài struct fakeRepo (khai ở service_test.go) theo con trỏ kho ----

var (
	fakeScopeMu sync.Mutex
	fakeScopes  = map[*fakeRepo]map[string]*omap.Map{}
)

func (f *fakeRepo) scopes() map[string]*omap.Map {
	if fakeScopes[f] == nil {
		fakeScopes[f] = map[string]*omap.Map{}
	}
	return fakeScopes[f]
}

// setScope: giới hạn tài khoản uid chỉ thấy các khách ids (dùng trong test của service khác).
func (f *fakeRepo) setScope(uid string, ids ...float64) {
	fakeScopeMu.Lock()
	defer fakeScopeMu.Unlock()
	xs := make([]any, len(ids))
	for i, id := range ids {
		xs[i] = id
	}
	f.scopes()[uid] = omap.Of("tai_khoan_id", uid, "khach_hang_ids", xs, "nguoi_sua", "admin", "cap_nhat", "2026-11-27T00:00:00Z")
}

func (f *fakeRepo) GetLeadScope(ctx context.Context, uid string) (*omap.Map, error) {
	fakeScopeMu.Lock()
	defer fakeScopeMu.Unlock()
	if r := f.scopes()[uid]; r != nil {
		return r.Clone(), nil
	}
	return nil, nil
}
func (f *fakeRepo) SaveLeadScope(ctx context.Context, uid string, row *omap.Map) (*omap.Map, error) {
	fakeScopeMu.Lock()
	defer fakeScopeMu.Unlock()
	r := f.scopes()[uid]
	if r == nil {
		r = omap.Of("tai_khoan_id", uid)
		f.scopes()[uid] = r
	}
	row.Each(func(k string, v any) { r.Set(k, v) })
	return r.Clone(), nil
}
func (f *fakeRepo) DeleteLeadScope(ctx context.Context, uid string) error {
	fakeScopeMu.Lock()
	defer fakeScopeMu.Unlock()
	delete(f.scopes(), uid)
	return nil
}
func (f *fakeRepo) AppendLeadScope(ctx context.Context, uid string, leadID int64, by, at string) error {
	fakeScopeMu.Lock()
	defer fakeScopeMu.Unlock()
	r := f.scopes()[uid]
	if r == nil {
		return nil
	}
	ids, _ := r.Val("khach_hang_ids").([]any)
	r.Set("khach_hang_ids", append(append([]any{}, ids...), float64(leadID))).Set("nguoi_sua", by).Set("cap_nhat", at)
	return nil
}

// scopeUsers: users giả theo id -> {role, cong_ty_id}
type scopeUsers map[string][2]string

func (u scopeUsers) GetByID(ctx context.Context, id any) (*omap.Map, error) {
	x, ok := u[jsval.Str(id)]
	if !ok {
		return nil, nil
	}
	return omap.Of("id", id, "role", x[0], "cong_ty_id", x[1]), nil
}

const (
	uStaff  = "11111111-1111-4111-8111-111111111111"
	uStaff2 = "22222222-2222-4222-8222-222222222222"
	uSub    = "33333333-3333-4333-8333-333333333333"
	uAdmin  = "44444444-4444-4444-8444-444444444444"
	uOther  = "55555555-5555-4555-8555-555555555555" // công ty khác
)

func scopeSvc(t *testing.T) (*Service, *fakeRepo) {
	f := newFake()
	t.Cleanup(func() {
		fakeScopeMu.Lock()
		delete(fakeScopes, f)
		fakeScopeMu.Unlock()
	})
	for i := 0; i < 5; i++ {
		_, _ = f.InsertLead(context.Background(), omap.Of("ten_khach", "K"))
	}
	users := scopeUsers{uStaff: {"staff", "ct1"}, uStaff2: {"staff", "ct1"}, uSub: {"subadmin", "ct1"}, uAdmin: {"admin", "ct1"}, uOther: {"staff", "ct2"}}
	s := New(Deps{Repo: f, Users: users, UserFmt: fakeUsers{}, Access: legacyAccess{perms: "kinhdoanh"}})
	s.now = func() time.Time { return time.Date(2026, 11, 27, 8, 0, 0, 0, time.UTC) }
	return s, f
}

func scopeCtx() context.Context {
	return reqcache.With(tenant.With(context.Background(), tenant.Ctx{Role: "staff", CongTyID: "ct1"}))
}

func act(uid, role string) *actor.Actor {
	return &actor.Actor{UID: uid, U: role + "-user", R: role, CT: "ct1"}
}

// httpStatus: mã HTTP của lỗi service (lỗi thường -> 500, nil -> 0); dùng chung với lead_filter_test.go.
func httpStatus(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}

func TestLeadScopeHelpers(t *testing.T) {
	s, f := scopeSvc(t)
	staff := act(uStaff, "staff")

	// chưa có dòng: không giới hạn
	if m, err := s.leadScope(scopeCtx(), staff); err != nil || m != nil {
		t.Fatalf("không có dòng: %v %v", m, err)
	}
	if err := s.leadVisible(scopeCtx(), staff, 3); err != nil {
		t.Fatalf("không có dòng phải thấy hết: %v", err)
	}

	f.setScope(uStaff, 2, 4)
	ctx := scopeCtx()
	m, err := s.leadScope(ctx, staff)
	if err != nil || len(m) != 2 || !m[2] || !m[4] {
		t.Fatalf("phạm vi = %v %v", m, err)
	}
	if err := s.leadVisible(ctx, staff, float64(2)); err != nil {
		t.Errorf("khách 2 phải thấy: %v", err)
	}
	if err := s.leadVisible(ctx, staff, "4"); err != nil {
		t.Errorf("khách \"4\" phải thấy: %v", err)
	}
	for _, id := range []any{3, "x", nil, 2.5} {
		err := s.leadVisible(ctx, staff, id)
		if status(err) != 404 || err.Error() != "Không tìm thấy khách hàng" {
			t.Errorf("khách %v: %v", id, err)
		}
	}
	// admin, super, khoá chỉ đọc không bao giờ bị giới hạn (kể cả có dòng)
	f.setScope(uAdmin)
	for _, a := range []*actor.Actor{act(uAdmin, "admin"), {UID: uAdmin, R: "super"}, {U: readKeyUser + "vt", R: "admin", CT: "ct1"}} {
		if m, _ := s.leadScope(scopeCtx(), a); m != nil {
			t.Errorf("%s bị giới hạn: %v", a.R, m)
		}
	}
	// phạm vi rỗng: không thấy khách nào
	f.setScope(uStaff2)
	if m, _ := s.leadScope(scopeCtx(), act(uStaff2, "staff")); m == nil || len(m) != 0 {
		t.Errorf("phạm vi rỗng = %v", m)
	}
	// addLeadToScope: nối id, bỏ bộ đệm request
	if err := s.addLeadToScope(ctx, staff, float64(5)); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.leadScope(ctx, staff); !m[5] || len(m) != 3 {
		t.Errorf("sau khi thêm khách 5: %v", m)
	}
	if r, _ := f.GetLeadScope(ctx, uStaff); jsval.Str(r.Val("nguoi_sua")) != "staff-user" {
		t.Errorf("nguoi_sua = %v", r.Val("nguoi_sua"))
	}
	// không giới hạn -> không tạo dòng
	if err := s.addLeadToScope(scopeCtx(), act(uSub, "subadmin"), 1); err != nil {
		t.Fatal(err)
	}
	if r, _ := f.GetLeadScope(ctx, uSub); r != nil {
		t.Errorf("tài khoản không giới hạn có dòng: %v", r)
	}
}

func TestCreateLeadAddsToScope(t *testing.T) {
	s, f := scopeSvc(t)
	f.setScope(uStaff, 1)
	staff := act(uStaff, "staff")
	if _, err := s.CreateLead(scopeCtx(), staff, omap.Of("name", "Khách mới")); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.leadScope(scopeCtx(), staff); !m[1] || !m[6] || len(m) != 2 {
		t.Errorf("phạm vi sau khi tạo khách 6: %v", m)
	}
}

func TestLeadScopeEndpoints(t *testing.T) {
	s, f := scopeSvc(t)
	admin, sub, staff := act(uAdmin, "admin"), act(uSub, "subadmin"), act(uStaff, "staff")
	put := func(a *actor.Actor, uid string, b *omap.Map) (string, error) {
		r, err := s.SaveUserLeadScope(scopeCtx(), a, uid, b)
		if err != nil {
			return "", err
		}
		return js(r), nil
	}
	get := func(a *actor.Actor, uid string) (string, error) {
		r, err := s.GetUserLeadScope(scopeCtx(), a, uid)
		if err != nil {
			return "", err
		}
		return js(r), nil
	}

	if got, err := get(admin, uStaff); err != nil || got != `{"userId":"`+uStaff+`","restricted":false,"leadIds":[],"updatedAt":null,"updatedBy":""}` {
		t.Fatalf("GET chưa giới hạn: %s %v", got, err)
	}
	// id lặp / không có / sai dạng bị bỏ, sắp tăng dần
	got, err := put(admin, uStaff, omap.Of("restricted", true, "leadIds", []any{float64(3), "1", float64(3), float64(99), "x", float64(-1)}))
	want := `{"userId":"` + uStaff + `","restricted":true,"leadIds":[1,3],"updatedAt":"2026-11-27T08:00:00Z","updatedBy":"admin-user"}`
	if err != nil || got != want {
		t.Fatalf("PUT admin:\n %s %v\n cần %s", got, err, want)
	}
	if got, _ := get(admin, uStaff); got != want {
		t.Errorf("GET sau PUT: %s", got)
	}
	// super đã chọn công ty: như admin
	if _, err := get(&actor.Actor{UID: "s", U: "root", R: "super"}, uStaff); err != nil {
		t.Errorf("super: %v", err)
	}
	// super chưa chọn công ty -> 400
	if _, err := s.GetUserLeadScope(reqcache.With(context.Background()), &actor.Actor{UID: "s", R: "super"}, uStaff); status(err) != 400 {
		t.Errorf("super không có công ty: %v", err)
	}

	// quyền: nhân viên 403; subadmin với admin / subadmin 403; tài khoản công ty khác / không có / không phải uuid 404
	cases := []struct {
		a    *actor.Actor
		uid  string
		code int
	}{
		{staff, uStaff2, 403}, {staff, uStaff, 403}, {sub, uAdmin, 403}, {sub, uSub, 403},
		{admin, uOther, 404}, {admin, "66666666-6666-4666-8666-666666666666", 404}, {admin, "abc", 404},
	}
	for _, c := range cases {
		if _, err := get(c.a, c.uid); status(err) != c.code {
			t.Errorf("GET %s -> %s: %v, cần %d", c.a.R, c.uid, err, c.code)
		}
		if _, err := put(c.a, c.uid, omap.Of("restricted", false)); status(err) != c.code {
			t.Errorf("PUT %s -> %s: %v, cần %d", c.a.R, c.uid, err, c.code)
		}
	}
	// thân sai
	if _, err := put(admin, uStaff, omap.Of("leadIds", []any{})); status(err) != 400 {
		t.Errorf("thiếu restricted: %v", err)
	}
	if _, err := put(admin, uStaff, omap.Of("restricted", true, "leadIds", "1,2")); status(err) != 400 {
		t.Errorf("leadIds không phải mảng: %v", err)
	}
	// quản trị công ty không giới hạn được; GET luôn restricted false
	if _, err := put(admin, uAdmin, omap.Of("restricted", true, "leadIds", []any{})); status(err) != 400 || err.Error() != msgScopeAdminOnly {
		t.Errorf("giới hạn admin: %v", err)
	}
	if got, _ := get(admin, uAdmin); !strings.Contains(got, `"restricted":false`) {
		t.Errorf("GET admin: %s", got)
	}

	// subadmin bị giới hạn {1,2,5}: chỉ thấy / đặt được khách mình thấy, khách mình không thấy (3) giữ nguyên
	f.setScope(uSub, 1, 2, 5)
	if got, _ := get(sub, uStaff); !strings.Contains(got, `"leadIds":[1]`) {
		t.Errorf("subadmin GET: %s", got)
	}
	// nhân viên thấy khách 3 (ngoài phạm vi subadmin) = rộng hơn subadmin -> không sửa được
	if _, err := put(sub, uStaff, omap.Of("restricted", true, "leadIds", []any{float64(2), float64(4)})); status(err) != 403 || err.Error() != msgScopeTargetWider {
		t.Errorf("subadmin sửa tài khoản rộng hơn: %v", err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); js(r.Val("khach_hang_ids")) != `[1,3]` {
		t.Errorf("dòng sau PUT bị từ chối: %s", js(r.Val("khach_hang_ids")))
	}
	// phạm vi nhân viên nằm trong phạm vi subadmin -> sửa được, chỉ trong khách subadmin thấy
	f.setScope(uStaff, 1)
	got, err = put(sub, uStaff, omap.Of("restricted", true, "leadIds", []any{float64(2), float64(4)}))
	if err != nil || !strings.Contains(got, `"leadIds":[2]`) {
		t.Errorf("subadmin PUT: %s %v", got, err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); js(r.Val("khach_hang_ids")) != `[2]` {
		t.Errorf("dòng sau PUT subadmin: %s", js(r.Val("khach_hang_ids")))
	}

	// restricted=false: xoá dòng
	if got, err := put(admin, uStaff, omap.Of("restricted", false, "leadIds", []any{float64(1)})); err != nil || !strings.Contains(got, `"restricted":false`) {
		t.Errorf("bỏ giới hạn: %s %v", got, err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); r != nil {
		t.Errorf("còn dòng sau khi bỏ giới hạn: %v", r)
	}
}

// TestLeadScopeDB: bảng thật (migration 0058) - mảng bigint[] ghi / đọc, lọc theo công ty, nối id trong Tx.
func TestLeadScopeDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("cần TEST_DATABASE_URL")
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
	ct, ct2 := cts[0].Val("id"), cts[1].Val("id")
	uid := "a0000000-0000-4000-8000-0000000058e6"
	cleanup := func() { _, _ = db.Remove(bg, "users", database.Eq("id", uid), database.Opt{NoScope: true}) }
	cleanup()
	t.Cleanup(cleanup)
	if _, err := db.InsertOne(bg, "users", omap.Of("id", uid, "username", "zz-kd-scope-test", "password_hash", "x", "role", "staff", "cong_ty_id", ct), database.Opt{NoScope: true}); err != nil {
		t.Fatal(err)
	}
	ctx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct})
	r := newPgRepo(db)
	if row, err := r.GetLeadScope(ctx, uid); err != nil || row != nil {
		t.Fatalf("chưa có dòng: %v %v", row, err)
	}
	if row, err := r.GetLeadScope(ctx, "khong-phai-uuid"); err != nil || row != nil {
		t.Fatalf("uid sai dạng: %v %v", row, err)
	}
	if err := r.AppendLeadScope(ctx, uid, 7, "a", "2026-11-27T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if row, _ := r.GetLeadScope(ctx, uid); row != nil {
		t.Fatal("AppendLeadScope không được tạo dòng")
	}
	row, err := r.SaveLeadScope(ctx, uid, omap.Of("khach_hang_ids", []any{float64(3), float64(1)}, "nguoi_sua", "adm", "cap_nhat", "2026-11-27T01:00:00Z"))
	if err != nil || row == nil || js(row.Val("khach_hang_ids")) != `[3,1]` || jsval.Str(row.Val("tai_khoan_id")) != uid {
		t.Fatalf("thêm: %v %v", row, err)
	}
	if row, err = r.SaveLeadScope(ctx, uid, omap.Of("khach_hang_ids", []any{}, "nguoi_sua", "adm")); err != nil || row == nil || js(row.Val("khach_hang_ids")) != `[]` {
		t.Fatalf("sửa thành rỗng: %v %v", row, err)
	}
	// nối trong transaction ngoài (như CreateLead) + đọc trong transaction (savepoint)
	err = db.Tx(ctx, func(ctx context.Context) error {
		if _, err := r.GetLeadScope(ctx, uid); err != nil {
			return err
		}
		return r.AppendLeadScope(ctx, uid, 9, "nv", "2026-11-27T02:00:00Z")
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = r.AppendLeadScope(ctx, uid, 9, "nv", "2026-11-27T02:00:00Z") // lặp: không thêm
	if row, _ = r.GetLeadScope(ctx, uid); row == nil || js(row.Val("khach_hang_ids")) != `[9]` || jsval.Str(row.Val("nguoi_sua")) != "nv" {
		t.Fatalf("sau khi nối: %v", row)
	}
	// công ty khác không thấy / không sửa / không xoá được dòng
	ctx2 := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct2})
	if row, _ := r.GetLeadScope(ctx2, uid); row != nil {
		t.Errorf("công ty khác đọc được: %v", row)
	}
	if err := r.DeleteLeadScope(ctx2, uid); err != nil {
		t.Fatal(err)
	}
	if row, _ := r.GetLeadScope(ctx, uid); row == nil {
		t.Fatal("công ty khác xoá được dòng")
	}
	if err := r.DeleteLeadScope(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if row, _ := r.GetLeadScope(ctx, uid); row != nil {
		t.Errorf("còn dòng sau khi xoá: %v", row)
	}
}
