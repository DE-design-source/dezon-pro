package workbench

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type fakeHRRequestReader struct {
	row    *omap.Map
	err    error
	calls  int
	lastID string
}

func (f *fakeHRRequestReader) WorkbenchRequestDetail(_ context.Context, _ *actor.Actor, id string) (*omap.Map, error) {
	f.calls++
	f.lastID = id
	return f.row, f.err
}

func wbHRItemRow() *omap.Map {
	return omap.Of(
		"id", "9007199254740993", "type", "late", "title", "Đơn", "from", "2026-12-29", "to", "2026-12-29",
		"leaveKind", nil, "days", nil, "hours", nil, "reason", "", "status", "pending",
		"createdAt", "2026-12-29T01:00:00Z", "destination", nil,
		"steps", []any{omap.Of("order", 1, "state", "active")}, "progressState", "available",
	)
}

func TestListHRRequestsFilteredCursorBindingAndStatus(t *testing.T) {
	ctx1, a1 := testCtx("ct-1", "u-1")
	var got []contracts.WorkbenchQuery
	providers := map[string]contracts.WorkbenchReadFunc{
		"hrRequests": func(_ context.Context, _ *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			got = append(got, q)
			if q.AfterCreatedAt != "" || q.AfterID != "" {
				return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("9", "Cũ", "2026-12-28T01:00:00Z")}, Coverage: "complete"}, nil
			}
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("10", "Mới", "2026-12-29T01:00:00Z")}, Coverage: "truncated"}, nil
		},
	}
	s := newSourcesService(providers)

	for _, status := range []string{"all", "pending", "approved", "rejected", "unknown"} {
		got = nil
		p1, err := s.ListHRRequestsFiltered(ctx1, a1, status, "1", "")
		if err != nil {
			t.Fatalf("%s page1: %v", status, err)
		}
		if status == "all" {
			if got[0].Status != "all" {
				t.Errorf("all q.Status=%q", got[0].Status)
			}
		} else if got[0].Status != status {
			t.Errorf("%s q.Status=%q", status, got[0].Status)
		}
		cur := jsval.AsString(p1.Val("nextCursor"))
		if cur == "" {
			t.Fatalf("%s thiếu nextCursor", status)
		}
		got = nil
		if _, err := s.ListHRRequestsFiltered(ctx1, a1, status, "1", cur); err != nil {
			t.Fatalf("%s page2: %v", status, err)
		}
		if len(got) != 1 || got[0].Status != status || got[0].AfterCreatedAt != "2026-12-29T01:00:00Z" || got[0].AfterID != "10" {
			t.Errorf("%s page2 q=%+v", status, got)
		}
		// Cursor gắn filter: đổi filter phải 400 INVALID_CURSOR, không gọi provider.
		for _, other := range []string{"all", "pending", "approved", "rejected", "unknown"} {
			if other == status {
				continue
			}
			before := len(got)
			if _, err := s.ListHRRequestsFiltered(ctx1, a1, other, "1", cur); err == nil {
				t.Errorf("cursor %s dùng cho %s phải lỗi", status, other)
			} else {
				wantErr(t, err, 400, "INVALID_CURSOR")
			}
			if len(got) != before {
				t.Errorf("cursor filter sai vẫn gọi provider (%s -> %s)", status, other)
			}
		}
	}

	// status vắng/empty qua API được handler chuẩn hóa; service từ chối chuỗi rỗng/lạ.
	for _, raw := range []string{"", "bogus", "PENDING", "pending,approved"} {
		before := len(got)
		if _, err := s.ListHRRequestsFiltered(ctx1, a1, raw, "", ""); err == nil {
			t.Errorf("status %q phải lỗi", raw)
		} else {
			wantErr(t, err, 400, "INVALID_INPUT")
		}
		if len(got) != before {
			t.Errorf("status %q lỗi vẫn gọi provider", raw)
		}
	}

	// Chữ ký cũ: ListHRRequests tương đương all, cursor cũ (Filter "") vẫn dùng được.
	got = nil
	old1, err := s.ListHRRequests(ctx1, a1, "1", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != "all" {
		t.Fatalf("old list q=%+v", got)
	}
	oldCur := jsval.AsString(old1.Val("nextCursor"))
	if _, err := s.decodeCursor(oldCur, hrCursorKind, "ct-1", "u-1", ""); err != nil {
		t.Fatalf("cursor cũ không giải mã được với filter rỗng: %v", err)
	}
	if _, err := s.ListHRRequestsFiltered(ctx1, a1, "all", "1", oldCur); err != nil {
		t.Fatalf("cursor cũ phải dùng được cho status=all: %v", err)
	}
	if _, err := s.ListHRRequestsFiltered(ctx1, a1, "pending", "1", oldCur); err == nil {
		t.Fatal("cursor cũ filter rỗng không được dùng cho pending")
	} else {
		wantErr(t, err, 400, "INVALID_CURSOR")
	}
}

func TestGetHRRequestServiceGuardsAndErrors(t *testing.T) {
	ctx, a := testCtx("ct-1", "u-1")
	fr := &fakeHRRequestReader{row: wbHRItemRow()}
	svc := newTestService(newFakeRepo(), newFakeAccess(), &fakeCompany{})
	svc.hrRequests = fr

	out, err := svc.GetHRRequest(ctx, a, "9007199254740993")
	if err != nil {
		t.Fatal(err)
	}
	if out != fr.row || fr.calls != 1 || fr.lastID != "9007199254740993" {
		t.Fatalf("detail passthrough: out=%v calls=%d id=%q", out, fr.calls, fr.lastID)
	}

	for _, bad := range []string{"", "0", "00", "01", "-1", "+1", "1.0", "1e3", " 1", "1 ", "abc", "9223372036854775808"} {
		fr.calls = 0
		if _, err := svc.GetHRRequest(ctx, a, bad); err == nil {
			t.Errorf("id %q phải lỗi", bad)
		} else {
			wantErr(t, err, 400, "INVALID_INPUT")
		}
		if fr.calls != 0 {
			t.Errorf("id %q lỗi vẫn gọi reader", bad)
		}
	}

	// Thiếu tenant / thiếu quyền Workbench / tắt nguồn / tắt Workbench / chưa nối reader.
	if _, err := svc.GetHRRequest(context.Background(), a, "1"); err == nil {
		t.Fatal("thiếu tenant phải lỗi")
	} else {
		wantErr(t, err, 403, "TENANT_REQUIRED")
	}
	deny := newFakeAccess()
	deny.allow = map[string]bool{"view": false}
	svcDeny := newTestService(newFakeRepo(), deny, &fakeCompany{})
	svcDeny.hrRequests = fr
	fr.calls = 0
	if _, err := svcDeny.GetHRRequest(ctx, a, "1"); err == nil {
		t.Fatal("thiếu quyền Workbench phải lỗi")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if fr.calls != 0 {
		t.Fatal("thiếu quyền vẫn gọi reader")
	}
	for name, tc := range map[string]struct {
		cfg  *config.Config
		read *fakeHRRequestReader
		msg  string
	}{
		"source disabled": {&config.Config{AuthSecret: "x", WorkbenchDisabledSources: []string{"hrRequests"}}, fr, "Đơn HR đang tạm tắt"},
		"global disabled": {&config.Config{AuthSecret: "x", WorkbenchDisabled: true}, fr, "Bàn làm việc đang tạm tắt"},
		"no reader":       {&config.Config{AuthSecret: "x"}, nil, "Chưa thể đọc đơn HR"},
	} {
		var reader contracts.WorkbenchHRRequestReader
		if tc.read != nil {
			reader = tc.read
		}
		off := New(Deps{Repo: newFakeRepo(), Access: newFakeAccess(), Companies: &fakeCompany{}, Cfg: tc.cfg,
			HRRequests: reader, Now: func() time.Time { return testNow }})
		fr.calls = 0
		if _, err := off.GetHRRequest(ctx, a, "1"); err == nil {
			t.Errorf("%s phải lỗi", name)
		} else {
			wantErr(t, err, 403, "FORBIDDEN")
			if !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("%s thông điệp=%q thiếu %q", name, err.Error(), tc.msg)
			}
		}
		if fr.calls != 0 {
			t.Errorf("%s vẫn gọi reader", name)
		}
	}

	// Lỗi reader: 404 không lộ thông điệp nguồn; 403/409 giữ mã; lỗi thường 500.
	readerCases := []struct {
		err    error
		status int
		code   string
		msg    string
	}{
		{apperr.E(404, "chi tiết chéo chủ bí mật", "NOT_FOUND"), 404, "NOT_FOUND", "Không tìm thấy đơn HR"},
		{apperr.E(403, "không có quyền HR", "X"), 403, "FORBIDDEN", "không có quyền HR"},
		{apperr.E(409, "thiếu hồ sơ", "HR_PROFILE_REQUIRED"), 409, "HR_PROFILE_REQUIRED", "thiếu hồ sơ"},
		{errors.New("db down"), 500, "INTERNAL_ERROR", "Lỗi máy chủ"},
	}
	for _, c := range readerCases {
		fr := &fakeHRRequestReader{err: c.err}
		svc := newTestService(newFakeRepo(), newFakeAccess(), &fakeCompany{})
		svc.hrRequests = fr
		if _, err := svc.GetHRRequest(ctx, a, "1"); err == nil {
			t.Errorf("reader err %v phải lỗi", c.err)
		} else {
			wantErr(t, err, c.status, c.code)
			if !strings.Contains(err.Error(), c.msg) {
				t.Errorf("reader err %v: message=%q thiếu %q", c.err, err.Error(), c.msg)
			}
		}
	}
}

func TestWorkbenchHTTPHRDetailAndListStatus(t *testing.T) {
	fr := &fakeHRRequestReader{row: wbHRItemRow()}
	svc := newTestService(newFakeRepo(), newFakeAccess(), &fakeCompany{})
	svc.hrRequests = fr
	svc.providers = map[string]contracts.WorkbenchReadFunc{
		"hrRequests": func(_ context.Context, _ *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			if q.Status != "pending" {
				t.Errorf("q.Status=%q muốn pending", q.Status)
			}
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("10", "Mới", "2026-12-29T01:00:00Z")}, Coverage: "complete"}, nil
		},
	}
	users := mapResolver{
		"staff": {UID: "u-1", U: "nhanvien", R: "staff", CT: "ct-1"},
		"noct":  {UID: "u-1", U: "nhanvien", R: "staff"},
	}
	e := newTestRouter(svc, users)
	if w := call(e, "GET", "/api/v1/workbench/hr/requests/9007199254740993", "", ""); w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Fatalf("detail thiếu phiên: %d %s", w.Code, w.Body.String())
	}
	if w := call(e, "GET", "/api/v1/workbench/hr/requests/9007199254740993", "noct", ""); w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"TENANT_REQUIRED"`) {
		t.Fatalf("detail thiếu tenant: %d %s", w.Code, w.Body.String())
	}
	if w := call(e, "GET", "/api/v1/workbench/hr/requests/9007199254740993", "staff", ""); w.Code != 200 ||
		!strings.Contains(w.Body.String(), `"id":"9007199254740993"`) || !strings.Contains(w.Body.String(), `"progressState":"available"`) {
		t.Fatalf("detail: %d %s", w.Code, w.Body.String())
	}
	if fr.lastID != "9007199254740993" {
		t.Fatalf("id bị mất chính xác: %q", fr.lastID)
	}
	for _, bad := range []string{"/api/v1/workbench/hr/requests/0", "/api/v1/workbench/hr/requests/01", "/api/v1/workbench/hr/requests/1.0",
		"/api/v1/workbench/hr/requests/9223372036854775808", "/api/v1/workbench/hr/requests/1?x=1"} {
		if w := call(e, "GET", bad, "staff", ""); w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
			t.Errorf("%s: %d %s", bad, w.Code, w.Body.String())
		}
	}
	// Query status: vắng = all; status rỗng/lạ = 400; status hợp lệ truyền provider.
	if w := call(e, "GET", "/api/v1/workbench/hr/requests?status=pending", "staff", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"id":"10"`) {
		t.Fatalf("list status pending: %d %s", w.Code, w.Body.String())
	}
	for _, bad := range []string{"?status=", "?status=bogus", "?status=PENDING", "?status=pending&status=approved", "?x=1"} {
		if w := call(e, "GET", "/api/v1/workbench/hr/requests"+bad, "staff", ""); w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
			t.Errorf("list %s: %d %s", bad, w.Code, w.Body.String())
		}
	}
	// Tắt theo nguồn: detail 403 trước query/id; không gọi reader.
	off := New(Deps{Repo: newFakeRepo(), Access: newFakeAccess(), Companies: &fakeCompany{},
		Cfg: &config.Config{AuthSecret: "x", WorkbenchDisabledSources: []string{"hrRequests"}}, HRRequests: fr,
		Now: func() time.Time { return testNow }})
	oe := newTestRouter(off, users)
	fr.calls = 0
	w := call(oe, "GET", "/api/v1/workbench/hr/requests/1?x=1", "staff", "")
	if w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) || !strings.Contains(w.Body.String(), "Đơn HR đang tạm tắt") {
		t.Fatalf("detail nguồn tắt: %d %s", w.Code, w.Body.String())
	}
	if fr.calls != 0 {
		t.Fatal("detail nguồn tắt vẫn gọi reader")
	}
}
