package workbench

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type fakeRepo struct {
	mu       sync.Mutex
	rows     []*omap.Map
	nextID   int64
	calls    []string
	lastList struct {
		status string
		limit  int
		after  *cursorPos
	}
	listErr error
}

func newFakeRepo() *fakeRepo { return &fakeRepo{nextID: 1} }

func (f *fakeRepo) Tx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func (f *fakeRepo) ListTodos(_ context.Context, companyID, userID any, status string, limit int, after *cursorPos) ([]*omap.Map, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "list:"+status)
	f.lastList.status = status
	f.lastList.limit = limit
	f.lastList.after = after
	if f.listErr != nil {
		return nil, f.listErr
	}
	ct, uid := jsval.Str(companyID), jsval.Str(userID)
	out := []*omap.Map{}
	for _, r := range f.rows {
		if jsval.Str(r.Val("cong_ty_id")) != ct || jsval.Str(r.Val("tai_khoan_id")) != uid {
			continue
		}
		done := boolVal(r.Val("da_xong"))
		if status == "open" && done || status == "done" && !done {
			continue
		}
		if after != nil {
			cur := formatTSFromRow(r.Val("ngay_tao"))
			cmp := strings.Compare(after.CreatedAt, cur)
			if cmp < 0 || (cmp == 0 && cmpID(after.ID, idString(r.Val("id"))) <= 0) {
				continue
			}
		}
		out = append(out, r.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		ti := formatTSFromRow(out[i].Val("ngay_tao"))
		tj := formatTSFromRow(out[j].Val("ngay_tao"))
		if ti != tj {
			return ti > tj
		}
		return cmpID(idString(out[i].Val("id")), idString(out[j].Val("id"))) > 0
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func cmpID(a, b string) int {
	ai, _ := strconv.ParseInt(a, 10, 64)
	bi, _ := strconv.ParseInt(b, 10, 64)
	switch {
	case ai < bi:
		return -1
	case ai > bi:
		return 1
	}
	return 0
}

func (f *fakeRepo) FindTodo(_ context.Context, companyID, userID any, id string, lock bool) (*omap.Map, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "find:"+id)
	for _, r := range f.rows {
		if idString(r.Val("id")) == id && jsval.Str(r.Val("cong_ty_id")) == jsval.Str(companyID) &&
			jsval.Str(r.Val("tai_khoan_id")) == jsval.Str(userID) {
			return r.Clone(), nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) InsertTodo(_ context.Context, companyID, userID any, row *omap.Map) (*omap.Map, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "insert")
	r := row.Clone()
	if len(r.Keys()) > 0 {
		r.Set("id", strconv.FormatInt(f.nextID, 10))
		f.nextID++
	}
	if jsval.Str(r.Val("cong_ty_id")) != jsval.Str(companyID) || jsval.Str(r.Val("tai_khoan_id")) != jsval.Str(userID) {
		return nil, errors.New("scope mismatch")
	}
	f.rows = append(f.rows, r)
	return r.Clone(), nil
}

func (f *fakeRepo) UpdateTodo(_ context.Context, companyID, userID any, id string, version int64, patch *omap.Map) (*omap.Map, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "update:"+id)
	for i, r := range f.rows {
		if idString(r.Val("id")) == id && jsval.Str(r.Val("cong_ty_id")) == jsval.Str(companyID) &&
			jsval.Str(r.Val("tai_khoan_id")) == jsval.Str(userID) && intVal(r.Val("phien_ban")) == version {
			next := r.Clone()
			patch.Each(func(k string, v any) { next.Set(k, v) })
			f.rows[i] = next
			return next.Clone(), nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) DeleteTodo(_ context.Context, companyID, userID any, id string, version int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "delete:"+id)
	for i, r := range f.rows {
		if idString(r.Val("id")) == id && jsval.Str(r.Val("cong_ty_id")) == jsval.Str(companyID) &&
			jsval.Str(r.Val("tai_khoan_id")) == jsval.Str(userID) && intVal(r.Val("phien_ban")) == version {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

type fakeAccess struct {
	mu    sync.Mutex
	allow map[string]bool
	deny  map[string]bool
	err   error
	calls []string
}

func newFakeAccess() *fakeAccess {
	return &fakeAccess{allow: map[string]bool{}, deny: map[string]bool{}}
}

func (f *fakeAccess) Can(_ context.Context, _ *actor.Actor, module, tab, action string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if action == "" {
		action = "view"
	}
	f.calls = append(f.calls, module+"/"+tab+"/"+action)
	if f.err != nil {
		return false, f.err
	}
	if f.deny[action] {
		return false, nil
	}
	if len(f.allow) == 0 {
		return true, nil
	}
	return f.allow[action], nil
}

func (f *fakeAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) {
	return true, nil
}

type fakeCompany struct {
	row     *omap.Map
	missing bool
	expired bool
	err     error
	calls   int
}

func (f *fakeCompany) GetCongTy(_ context.Context, id any) (*omap.Map, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if f.missing {
		return nil, nil
	}
	if f.row == nil {
		return omap.Of("id", id, "active", true), nil
	}
	return f.row, nil
}

func (f *fakeCompany) HetHan(*omap.Map) bool { return f.expired }

var testNow = time.Date(2026, 12, 29, 2, 0, 0, 0, time.UTC)

func testCtx(company, user string) (context.Context, *actor.Actor) {
	a := &actor.Actor{UID: user, U: "u_" + user, R: "staff", CT: company}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: user, Role: "staff", CongTyID: company})
	ctx = actor.With(ctx, a)
	return ctx, a
}

func newTestService(repo Repository, acc *fakeAccess, comp *fakeCompany) *Service {
	if acc == nil {
		acc = newFakeAccess()
	}
	s := New(Deps{Repo: repo, Access: acc, Companies: comp, Cfg: &config.Config{AuthSecret: "zz-wb-test"},
		Now: func() time.Time { return testNow }})
	return s
}

func codeOf(t *testing.T, err error) (int, string) {
	t.Helper()
	if err == nil {
		t.Fatal("muốn lỗi, được nil")
	}
	return apperr.Status(err)
}

func wantErr(t *testing.T, err error, status int, code string) {
	t.Helper()
	st, c := codeOf(t, err)
	if st != status || c != code {
		t.Fatalf("lỗi = %d/%q (%v), muốn %d/%q", st, c, err, status, code)
	}
}

func TestOverviewDefaultsAndShape(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	ctx, a := testCtx("ct-1", "u-1")
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := omap.MarshalString(out)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"today":"2026-12-29","range":{"from":"2026-12-29","to":"2027-01-05"},"sources":{` +
		`"sales":{"state":"forbidden"},"delivery":{"state":"forbidden"},"marketing":{"state":"forbidden"},"it":{"state":"forbidden"},` +
		`"todos":{"state":"ok","coverage":"complete"},"calendar":{"state":"forbidden"},"salesAppointments":{"state":"forbidden"},` +
		`"hrRequests":{"state":"forbidden"},"hrAttendance":{"state":"forbidden"},"hrApprovals":{"state":"forbidden"},` +
		`"marketingReview":{"state":"forbidden"},"purchasing":{"state":"forbidden"},"qs":{"state":"forbidden"},` +
		`"notifications":{"state":"forbidden"}},` +
		`"capabilities":{"todoCreate":true,"todoEdit":true,"todoDelete":true,"hrRequestCreate":false,"workbenchPrefs":false},` +
		`"tasks":[],"todos":[],"agenda":[],"approvals":[],"hrRequests":[],"attendance":null,"notifications":[],` +
		`"sourceDestinations":{},"summary":{"assignedShown":null,"overdueShown":null,"invitationsShown":null,"approvalsShown":null}}`
	if got != want {
		t.Fatalf("overview:\n got %s\nwant %s", got, want)
	}
	if len(repo.calls) != 1 || repo.lastList.limit != 11 || repo.lastList.status != "open" {
		t.Fatalf("phải đọc tối đa 11 việc mở: calls=%v last=%+v", repo.calls, repo.lastList)
	}
}

func TestOverviewRangeValidation(t *testing.T) {
	s := newTestService(newFakeRepo(), nil, &fakeCompany{})
	ctx, a := testCtx("ct-1", "u-1")
	cases := []struct{ from, to string }{
		{"2026-12-01", ""}, {"", "2026-12-02"}, {"2026-02-30", "2026-03-01"},
		{"2026-12-02", "2026-12-01"}, {"2026-01-01", "2026-03-04"},
	}
	for _, c := range cases {
		_, err := s.Overview(ctx, a, c.from, c.to)
		wantErr(t, err, 400, "INVALID_INPUT")
	}
	for _, c := range [][2]string{{"2026-01-01", "2026-03-03"}, {"2024-02-29", "2024-03-01"}, {"2026-12-29", "2026-12-29"}} {
		out, err := s.Overview(ctx, a, c[0], c[1])
		if err != nil {
			t.Fatalf("%s..%s: %v", c[0], c[1], err)
		}
		r := jsval.AsMap(out.Val("range"))
		if r.Val("from") != c[0] || r.Val("to") != c[1] {
			t.Errorf("range = %v", out.Val("range"))
		}
	}
}

func createTodo(t *testing.T, s *Service, ctx context.Context, a *actor.Actor, body *omap.Map) *omap.Map {
	t.Helper()
	out, err := s.CreateTodo(ctx, a, body)
	if err != nil {
		t.Fatalf("tạo việc: %v", err)
	}
	return out
}

func countCalls(repo *fakeRepo, prefix string) int {
	n := 0
	for _, c := range repo.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func TestOverviewTodosCapErrorAndCapabilities(t *testing.T) {
	ctx, a := testCtx("ct-1", "u-1")
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	for i := 0; i < 11; i++ {
		createTodo(t, s, ctx, a, omap.Of("title", "Việc "+strconv.Itoa(i)))
	}
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if rows := jsval.AsArray(out.Val("todos")); len(rows) != 10 {
		t.Fatalf("todos = %d, muốn 10", len(rows))
	}
	src := jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("todos"))
	if src.Val("state") != "ok" || src.Val("coverage") != "truncated" {
		t.Errorf("sources.todos = %v", src)
	}

	repo2 := newFakeRepo()
	s2 := newTestService(repo2, nil, &fakeCompany{})
	for i := 0; i < 10; i++ {
		createTodo(t, s2, ctx, a, omap.Of("title", "Việc "+strconv.Itoa(i)))
	}
	out2, _ := s2.Overview(ctx, a, "", "")
	src2 := jsval.AsMap(jsval.AsMap(out2.Val("sources")).Val("todos"))
	if src2.Val("coverage") != "complete" {
		t.Errorf("10 việc phải complete: %v", src2)
	}

	repo3 := newFakeRepo()
	repo3.listErr = errors.New("mất kết nối")
	s3 := newTestService(repo3, nil, &fakeCompany{})
	out3, err := s3.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatalf("lỗi nguồn không được làm lỗi cả overview: %v", err)
	}
	src3 := jsval.AsMap(jsval.AsMap(out3.Val("sources")).Val("todos"))
	if src3.Val("state") != "error" || src3.Val("code") != "PROVIDER_UNAVAILABLE" || src3.Val("retryable") != true {
		t.Errorf("sources.todos lỗi = %v", src3)
	}
	if len(jsval.AsArray(out3.Val("todos"))) != 0 {
		t.Error("nguồn lỗi không được trả dòng")
	}

	acc := newFakeAccess()
	acc.allow = map[string]bool{"view": true}
	s4 := newTestService(newFakeRepo(), acc, &fakeCompany{})
	out4, err := s4.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	caps := jsval.AsMap(out4.Val("capabilities"))
	if caps.Val("todoCreate") != false || caps.Val("todoEdit") != false || caps.Val("todoDelete") != false || caps.Val("hrRequestCreate") != false || caps.Val("workbenchPrefs") != false {
		t.Errorf("capabilities = %v", caps)
	}
}

func TestGuardPermissionsAndTenant(t *testing.T) {
	repo := newFakeRepo()
	comp := &fakeCompany{}
	acc := newFakeAccess()
	s := newTestService(repo, acc, comp)
	ctx, a := testCtx("ct-1", "u-1")
	body := omap.Of("title", "Việc")

	if _, err := s.CreateTodo(context.Background(), nil, body); err == nil {
		t.Fatal("thiếu actor phải lỗi")
	} else {
		wantErr(t, err, 401, "NOAUTH")
	}
	aNoUID := &actor.Actor{R: "staff", CT: "ct-1"}
	if _, err := s.ListTodos(ctx, aNoUID, "", "", ""); err == nil {
		t.Fatal("thiếu UID phải lỗi")
	} else {
		wantErr(t, err, 401, "NOAUTH")
	}

	// Thiếu tenant: từ chối trước mọi truy vấn công ty / quyền / nghiệp vụ.
	ctxNoTenant := tenant.With(context.Background(), tenant.Ctx{UID: "u-1", Role: "staff"})
	ctxNoTenant = actor.With(ctxNoTenant, a)
	comp.calls = 0
	lenRepo := len(repo.calls)
	if _, err := s.Overview(ctxNoTenant, a, "", ""); err == nil {
		t.Fatal("thiếu tenant phải lỗi")
	} else {
		wantErr(t, err, 403, "TENANT_REQUIRED")
	}
	if comp.calls != 0 || len(repo.calls) != lenRepo || len(acc.calls) != 0 {
		t.Fatalf("thiếu tenant mà vẫn truy vấn: comp=%d calls=%v acc=%v", comp.calls, repo.calls, acc.calls)
	}

	// Công ty không tồn tại / không hiệu lực / lỗi đọc.
	for _, c := range []struct {
		name string
		comp *fakeCompany
		st   int
		code string
	}{
		{"không có công ty", &fakeCompany{missing: true}, 403, "TENANT_REQUIRED"},
		{"công ty khoá", &fakeCompany{row: omap.Of("id", "ct-1", "active", false)}, 403, "FORBIDDEN"},
		{"công ty hết hạn", &fakeCompany{row: omap.Of("id", "ct-1", "active", true), expired: true}, 403, "FORBIDDEN"},
		{"lỗi đọc công ty", &fakeCompany{err: errors.New("db")}, 500, "INTERNAL_ERROR"},
	} {
		acc := newFakeAccess()
		repo := newFakeRepo()
		svc := newTestService(repo, acc, c.comp)
		_, err := svc.ListTodos(ctx, a, "", "", "")
		wantErr(t, err, c.st, c.code)
		if len(repo.calls) != 0 || len(acc.calls) != 0 {
			t.Errorf("%s: không được truy vấn nghiệp vụ/quyền: %v %v", c.name, repo.calls, acc.calls)
		}
	}

	// Thiếu quyền xem.
	acc = newFakeAccess()
	acc.deny["view"] = true
	repo = newFakeRepo()
	s = newTestService(repo, acc, &fakeCompany{})
	out, err := s.Overview(ctx, a, "", "")
	if err == nil || out != nil {
		t.Fatal("thiếu quyền xem phải bị chặn")
	}
	wantErr(t, err, 403, "FORBIDDEN")
	if len(repo.calls) != 0 {
		t.Errorf("thiếu quyền xem mà vẫn đọc repo: %v", repo.calls)
	}

	// Thu hồi quyền giữa phiên: request sau kiểm lại và bị chặn.
	acc = newFakeAccess()
	repo = newFakeRepo()
	s = newTestService(repo, acc, &fakeCompany{})
	if _, err := s.ListTodos(ctx, a, "", "", ""); err != nil {
		t.Fatalf("trước thu hồi: %v", err)
	}
	acc.deny["view"] = true
	if _, err := s.ListTodos(ctx, a, "", "", ""); err == nil {
		t.Fatal("sau thu hồi quyền vẫn đọc được")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}

	// Có xem nhưng thiếu các thao tác ghi.
	acc = newFakeAccess()
	acc.allow = map[string]bool{"view": true}
	repo = newFakeRepo()
	s = newTestService(repo, acc, &fakeCompany{})
	if _, err := s.CreateTodo(ctx, a, body); err == nil {
		t.Fatal("thiếu create phải bị chặn")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if _, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 1.0, "title", "X")); err == nil {
		t.Fatal("thiếu edit phải bị chặn")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if _, err := s.DeleteTodo(ctx, a, "1", "1"); err == nil {
		t.Fatal("thiếu delete phải bị chặn")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if len(repo.calls) != 0 {
		t.Errorf("thiếu quyền ghi mà vẫn chạm repo: %v", repo.calls)
	}
}

func TestCreateTodoValidationAndDefaults(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	ctx, a := testCtx("ct-1", "u-1")
	out := createTodo(t, s, ctx, a, omap.Of("title", "  Việc A  ", "note", " giữ nguyên ", "dueDate", nil))
	want := map[string]any{
		"id": "1", "title": "Việc A", "note": " giữ nguyên ", "dueDate": nil, "priority": "med",
		"done": false, "doneAt": nil, "version": int64(1),
		"createdAt": "2026-12-29T02:00:00Z", "updatedAt": "2026-12-29T02:00:00Z",
	}
	for k, v := range want {
		if out.Val(k) != v {
			t.Errorf("%s = %#v, muốn %#v", k, out.Val(k), v)
		}
	}
	row := repo.rows[0]
	if row.Val("cong_ty_id") != "ct-1" || row.Val("tai_khoan_id") != "u-1" {
		t.Errorf("scope hàng mới = %v/%v", row.Val("cong_ty_id"), row.Val("tai_khoan_id"))
	}

	base := func(extra ...any) *omap.Map {
		kv := append([]any{"title", "Việc"}, extra...)
		return omap.Of(kv...)
	}
	for _, k := range []string{"companyId", "userId", "ownerId", "id", "version", "done", "congTyId", "taiKhoanId"} {
		if _, err := s.CreateTodo(ctx, a, base(k, "x")); err == nil {
			t.Errorf("phải từ chối khoá lạ %s", k)
		} else {
			wantErr(t, err, 400, "INVALID_INPUT")
		}
	}
	countBefore := len(repo.rows)
	cases := []*omap.Map{
		omap.Of("note", "x"),
		omap.Of("title", ""),
		omap.Of("title", "   \t\n"),
		omap.Of("title", 123.0),
		omap.Of("title", strings.Repeat("a", 301)),
		omap.Of("title", "x", "note", nil),
		omap.Of("title", "x", "note", 1.0),
		omap.Of("title", "x", "note", strings.Repeat("a", 2001)),
		omap.Of("title", "x", "dueDate", "2026-02-30"),
		omap.Of("title", "x", "dueDate", "0000-01-01"),
		omap.Of("title", "x", "dueDate", "2026-2-3"),
		omap.Of("title", "x", "dueDate", 20261229.0),
		omap.Of("title", "x", "priority", "urgent"),
		omap.Of("title", "x", "priority", 1.0),
	}
	for i, body := range cases {
		if _, err := s.CreateTodo(ctx, a, body); err == nil {
			t.Errorf("ca %d phải lỗi: %v", i, body)
		} else {
			wantErr(t, err, 400, "INVALID_INPUT")
		}
	}
	if len(repo.rows) != countBefore {
		t.Errorf("ca lỗi vẫn ghi dữ liệu: %d -> %d", countBefore, len(repo.rows))
	}
	createTodo(t, s, ctx, a, omap.Of("title", strings.Repeat("ế", 300), "note", strings.Repeat("a", 2000),
		"dueDate", "2024-02-29", "priority", "high"))
	if len(repo.rows) != countBefore+1 {
		t.Error("300 ký tự Unicode + note 2000 + ngày nhuận phải hợp lệ")
	}
}

func TestTodoListCursor(t *testing.T) {
	repo := newFakeRepo()
	acc := newFakeAccess()
	s := newTestService(repo, acc, &fakeCompany{})
	ctx, a := testCtx("ct-1", "u-1")
	for _, title := range []string{"Một", "Hai", "Ba"} {
		createTodo(t, s, ctx, a, omap.Of("title", title))
	}
	page1, err := s.ListTodos(ctx, a, "", "1", "")
	if err != nil {
		t.Fatal(err)
	}
	items1 := jsval.AsArray(page1.Val("items"))
	if len(items1) != 1 || jsval.AsMap(items1[0]).Val("id") != "3" {
		t.Fatalf("trang 1 = %v", page1)
	}
	cur := jsval.Str(page1.Val("nextCursor"))
	if cur == "" {
		t.Fatal("thiếu nextCursor")
	}
	if repo.lastList.limit != 2 {
		t.Errorf("limit repo = %d, muốn limit+1 = 2", repo.lastList.limit)
	}
	page2, err := s.ListTodos(ctx, a, "open", "1", cur)
	if err != nil {
		t.Fatal(err)
	}
	items2 := jsval.AsArray(page2.Val("items"))
	if len(items2) != 1 || jsval.AsMap(items2[0]).Val("id") != "2" {
		t.Fatalf("trang 2 = %v", page2)
	}
	cur2 := jsval.Str(page2.Val("nextCursor"))
	page3, err := s.ListTodos(ctx, a, "open", "1", cur2)
	if err != nil {
		t.Fatal(err)
	}
	items3 := jsval.AsArray(page3.Val("items"))
	if len(items3) != 1 || jsval.AsMap(items3[0]).Val("id") != "1" || page3.Val("nextCursor") != nil {
		t.Fatalf("trang 3 = %v", page3)
	}

	// Cursor gắn công ty, chủ, bộ lọc, loại danh sách và chữ ký.
	flip := "A"
	if strings.HasSuffix(cur, "A") {
		flip = "B"
	}
	bads := []struct {
		ctx  context.Context
		user *actor.Actor
		cur  string
		st   string
	}{
		{ctx, a, cur[:len(cur)-1] + flip, "open"},
		{ctx, a, cur, "all"},
		{ctx, a, cur, "done"},
	}
	ctxOther, aOther := testCtx("ct-1", "u-2")
	bads = append(bads, struct {
		ctx  context.Context
		user *actor.Actor
		cur  string
		st   string
	}{ctxOther, aOther, cur, "open"})
	ctxOtherCt, aOtherCt := testCtx("ct-2", "u-1")
	bads = append(bads, struct {
		ctx  context.Context
		user *actor.Actor
		cur  string
		st   string
	}{ctxOtherCt, aOtherCt, cur, "open"})
	for i, b := range bads {
		if _, err := s.ListTodos(b.ctx, b.user, b.st, "1", b.cur); err == nil {
			t.Errorf("cursor xấu %d phải lỗi", i)
		} else {
			wantErr(t, err, 400, "INVALID_CURSOR")
		}
	}
	// Đổi khoá bí mật -> chữ ký không hợp lệ.
	other := New(Deps{Repo: repo, Access: acc, Companies: &fakeCompany{}, Cfg: &config.Config{AuthSecret: "secret-khac"},
		Now: func() time.Time { return testNow }})
	if _, err := other.ListTodos(ctx, a, "open", "1", cur); err == nil {
		t.Error("cursor của khoá khác phải lỗi")
	} else {
		wantErr(t, err, 400, "INVALID_CURSOR")
	}

	for _, st := range []string{"bad", "OPEN"} {
		_, err := s.ListTodos(ctx, a, st, "", "")
		wantErr(t, err, 400, "INVALID_INPUT")
	}
	for _, lim := range []string{"0", "101", "-1", "abc", "1.5"} {
		_, err := s.ListTodos(ctx, a, "", lim, "")
		wantErr(t, err, 400, "INVALID_INPUT")
	}
	if _, err := s.ListTodos(ctx, a, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if repo.lastList.limit != 26 {
		t.Errorf("mặc định limit repo = %d, muốn 26", repo.lastList.limit)
	}
}

func TestUpdateTodoCASNoOp(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	ctx, a := testCtx("ct-1", "u-1")
	created := createTodo(t, s, ctx, a, omap.Of("title", "Việc A", "dueDate", "2026-12-30"))

	// Sai chủ / sai công ty: 404, không lộ version.
	ctx2, a2 := testCtx("ct-1", "u-2")
	if _, err := s.UpdateTodo(ctx2, a2, "1", omap.Of("version", 1.0, "title", "X")); err == nil {
		t.Fatal("sai chủ phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	if _, err := s.UpdateTodo(ctx2, a2, "1", omap.Of("version", 99.0, "title", "X")); err == nil {
		t.Fatal("sai chủ phải 404 kể cả version sai")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	ctxB, aB := testCtx("ct-2", "u-1")
	if _, err := s.UpdateTodo(ctxB, aB, "1", omap.Of("version", 1.0, "title", "X")); err == nil {
		t.Fatal("sai công ty phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}

	// Version cũ kể cả payload no-op -> 409.
	if _, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 2.0, "title", "Việc A")); err == nil {
		t.Fatal("version cũ phải 409")
	} else {
		wantErr(t, err, 409, "VERSION_CONFLICT")
	}

	// No-op đúng version: giữ nguyên version, updatedAt, doneAt, không gọi update.
	updBefore := countCalls(repo, "update:")
	noop, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 1.0, "title", "Việc A", "note", "", "dueDate", "2026-12-30",
		"priority", "med", "done", false))
	if err != nil {
		t.Fatal(err)
	}
	if noop.Val("version") != int64(1) || noop.Val("updatedAt") != created.Val("updatedAt") || noop.Val("doneAt") != nil {
		t.Errorf("no-op đổi bản ghi: %v", noop)
	}
	if countCalls(repo, "update:") != updBefore {
		t.Error("no-op không được ghi database")
	}

	// Done true: version +1, doneAt = giờ server.
	done, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 1.0, "done", true))
	if err != nil {
		t.Fatal(err)
	}
	if done.Val("done") != true || done.Val("version") != int64(2) || done.Val("doneAt") != "2026-12-29T02:00:00Z" ||
		done.Val("updatedAt") != "2026-12-29T02:00:00Z" || done.Val("title") != "Việc A" {
		t.Errorf("done = %v", done)
	}
	// Same state đúng version -> no-op giữ doneAt.
	done2, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 2.0, "done", true))
	if err != nil {
		t.Fatal(err)
	}
	if done2.Val("version") != int64(2) || done2.Val("doneAt") != "2026-12-29T02:00:00Z" {
		t.Errorf("same state = %v", done2)
	}
	// Mở lại + đổi nội dung: một lần tăng version, doneAt null.
	reopen, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 2.0, "done", false, "title", "  Việc B  ", "dueDate", nil))
	if err != nil {
		t.Fatal(err)
	}
	if reopen.Val("done") != false || reopen.Val("doneAt") != nil || reopen.Val("version") != int64(3) ||
		reopen.Val("title") != "Việc B" || reopen.Val("dueDate") != nil {
		t.Errorf("reopen = %v", reopen)
	}

	// Validation.
	badIDs := []string{"0", "-1", "abc", "1.5"}
	for _, id := range badIDs {
		_, err := s.UpdateTodo(ctx, a, id, omap.Of("version", 3.0, "title", "X"))
		wantErr(t, err, 400, "INVALID_INPUT")
	}
	for _, body := range []*omap.Map{
		omap.Of("title", "X"),
		omap.Of("version", 3.0),
		omap.Of("version", 0.0, "title", "X"),
		omap.Of("version", "3", "title", "X"),
		omap.Of("version", 3.0, "title", "X", "extra", true),
		omap.Of("version", 3.0, "title", ""),
		omap.Of("version", 3.0, "dueDate", "2026-13-01"),
		omap.Of("version", 3.0, "priority", "urgent"),
		omap.Of("version", 3.0, "done", "true"),
	} {
		_, err := s.UpdateTodo(ctx, a, "1", body)
		wantErr(t, err, 400, "INVALID_INPUT")
	}
	if _, err := s.UpdateTodo(ctx, a, "99", omap.Of("version", 1.0, "title", "X")); err == nil {
		t.Fatal("id không tồn tại phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
}

func TestDeleteTodoCAS(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	ctx, a := testCtx("ct-1", "u-1")
	createTodo(t, s, ctx, a, omap.Of("title", "Việc A"))

	ctx2, a2 := testCtx("ct-1", "u-2")
	if _, err := s.DeleteTodo(ctx2, a2, "1", "1"); err == nil {
		t.Fatal("sai chủ phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	if _, err := s.DeleteTodo(ctx, a, "1", "2"); err == nil {
		t.Fatal("sai version phải 409")
	} else {
		wantErr(t, err, 409, "VERSION_CONFLICT")
	}
	out, err := s.DeleteTodo(ctx, a, "1", "1")
	if err != nil {
		t.Fatal(err)
	}
	if out.Val("deleted") != true {
		t.Errorf("delete = %v", out)
	}
	if _, err := s.DeleteTodo(ctx, a, "1", "1"); err == nil {
		t.Fatal("xoá lần 2 phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	for _, ver := range []string{"", "0", "abc", "1.5"} {
		_, err := s.DeleteTodo(ctx, a, "1", ver)
		wantErr(t, err, 400, "INVALID_INPUT")
	}
}
