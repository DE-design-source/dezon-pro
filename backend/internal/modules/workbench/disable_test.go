package workbench

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestWorkbenchGlobalDisableBlocksBeforeQueries(t *testing.T) {
	repo := newFakeRepo()
	acc := newFakeAccess()
	comp := &fakeCompany{}
	var providerCalls atomic.Int32
	providers := map[string]contracts.WorkbenchReadFunc{
		"sales": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			providerCalls.Add(1)
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbTask("sales", "1", "assigned", "2026-12-30", false)}, Coverage: "complete"}, nil
		},
		"hrRequests": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			providerCalls.Add(1)
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("1", "Đơn", "2026-12-29T01:00:00Z")}, Coverage: "complete"}, nil
		},
	}
	s := New(Deps{
		Repo: repo, Access: acc, Companies: comp, Providers: providers,
		Cfg: &config.Config{AuthSecret: "zz-wb-test", WorkbenchDisabled: true},
		Now: func() time.Time { return testNow },
	})
	ctx, a := testCtx("ct-1", "u-1")

	calls := []struct {
		name string
		fn   func() error
	}{
		{"overview", func() error { _, err := s.Overview(ctx, a, "", ""); return err }},
		{"list todo", func() error { _, err := s.ListTodos(ctx, a, "", "", ""); return err }},
		{"create todo", func() error { _, err := s.CreateTodo(ctx, a, omap.Of("title", "A")); return err }},
		{"update todo", func() error { _, err := s.UpdateTodo(ctx, a, "1", omap.Of("version", 1.0, "title", "B")); return err }},
		{"delete todo", func() error { _, err := s.DeleteTodo(ctx, a, "1", "1"); return err }},
		{"list hr", func() error { _, err := s.ListHRRequests(ctx, a, "", ""); return err }},
		{"detail hr", func() error { _, err := s.GetHRRequest(ctx, a, "1"); return err }},
	}
	for _, c := range calls {
		err := c.fn()
		if err == nil {
			t.Fatalf("%s: phải bị chặn", c.name)
		}
		wantErr(t, err, 403, "FORBIDDEN")
		if !strings.Contains(err.Error(), "Bàn làm việc đang tạm tắt") {
			t.Errorf("%s: thông điệp = %q", c.name, err.Error())
		}
	}
	if len(repo.calls) != 0 || comp.calls != 0 || len(acc.calls) != 0 || providerCalls.Load() != 0 {
		t.Fatalf("tắt Workbench vẫn truy vấn: repo=%v company=%d access=%v provider=%d",
			repo.calls, comp.calls, acc.calls, providerCalls.Load())
	}
}

func TestWorkbenchHTTPGlobalDisableEveryRoute(t *testing.T) {
	svc := New(Deps{
		Repo: newFakeRepo(), Access: newFakeAccess(), Companies: &fakeCompany{},
		Cfg: &config.Config{WorkbenchDisabled: true}, Now: func() time.Time { return testNow },
	})
	users := mapResolver{"staff": {UID: "u-1", U: "nhanvien", R: "staff", CT: "ct-1"}}
	e := newTestRouter(svc, users)

	if w := call(e, "GET", "/api/v1/workbench/overview", "", ""); w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Fatalf("thiếu phiên phải 401 trước khi xét tắt: %d %s", w.Code, w.Body.String())
	}
	routes := []struct{ method, path, body string }{
		{"GET", "/api/v1/workbench/overview", ""},
		{"GET", "/api/v1/workbench/overview?x=1", ""},
		{"GET", "/api/v1/workbench/todos?status=bad", ""},
		{"POST", "/api/v1/workbench/todos", `{"bad":1}`},
		{"PATCH", "/api/v1/workbench/todos/1", `{"version":1}`},
		{"DELETE", "/api/v1/workbench/todos/1", ""},
		{"GET", "/api/v1/workbench/departments", ""},
		{"GET", "/api/v1/workbench/hr/requests", ""},
		{"GET", "/api/v1/workbench/hr/requests/1", ""},
		{"POST", "/api/v1/workbench/hr/requests", `{"bad":1}`},
	}
	for _, r := range routes {
		w := call(e, r.method, r.path, "staff", r.body)
		if w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) ||
			!strings.Contains(w.Body.String(), `"error":"Bàn làm việc đang tạm tắt"`) {
			t.Errorf("%s %s: %d %s", r.method, r.path, w.Code, w.Body.String())
		}
	}
}

func TestWorkbenchSourceDisableSkipsProvider(t *testing.T) {
	var salesCalls, deliveryCalls, hrRequestsCalls, hrAttendanceCalls atomic.Int32
	providers := map[string]contracts.WorkbenchReadFunc{
		"sales": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			salesCalls.Add(1)
			return contracts.WorkbenchReadResult{
				Rows:        []*omap.Map{wbTask("sales", "1", "assigned", "2026-12-28", false)},
				Coverage:    "complete",
				Destination: omap.Of("kind", "page", "path", "/kinh-doanh", "label", "Mở Kinh doanh"),
			}, nil
		},
		"delivery": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			deliveryCalls.Add(1)
			return contracts.WorkbenchReadResult{
				Rows:        []*omap.Map{wbTask("delivery", "2", "assigned", "2026-12-28", false)},
				Coverage:    "complete",
				Destination: omap.Of("kind", "page", "path", "/du-an", "label", "Mở Dự án"),
			}, nil
		},
		"hrRequests": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			hrRequestsCalls.Add(1)
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("1", "Đơn", "2026-12-29T01:00:00Z")}, Coverage: "complete"}, nil
		},
		"hrAttendance": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			hrAttendanceCalls.Add(1)
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{omap.Of("date", "2026-12-29", "firstInAt", nil, "lastOutAt", nil)}, Coverage: "complete"}, nil
		},
	}
	mk := func(disabled []string) *Service {
		return New(Deps{
			Repo: newFakeRepo(), Access: newFakeAccess(), Companies: &fakeCompany{}, Providers: providers,
			Cfg: &config.Config{AuthSecret: "zz-wb-test", WorkbenchDisabledSources: disabled},
			Now: func() time.Time { return testNow },
		})
	}

	ctx, a := testCtx("ct-1", "u-1")
	s := mk([]string{"sales", "hrRequests", "hrAttendance"})
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sources := jsval.AsMap(out.Val("sources"))
	for _, key := range []string{"sales", "hrRequests", "hrAttendance"} {
		if got := jsval.AsMap(sources.Val(key)).Val("state"); got != "forbidden" {
			t.Errorf("nguồn tắt %s phải forbidden, được %v", key, got)
		}
	}
	if jsval.AsMap(sources.Val("delivery")).Val("state") != "ok" {
		t.Errorf("nguồn khác phải độc lập: %v", sources.Val("delivery"))
	}
	if salesCalls.Load() != 0 || hrRequestsCalls.Load() != 0 || hrAttendanceCalls.Load() != 0 || deliveryCalls.Load() != 1 {
		t.Fatalf("provider bị gọi sai: sales=%d hrReq=%d hrAtt=%d delivery=%d",
			salesCalls.Load(), hrRequestsCalls.Load(), hrAttendanceCalls.Load(), deliveryCalls.Load())
	}
	tasks := jsval.AsArray(out.Val("tasks"))
	if len(tasks) != 1 || jsval.AsMap(tasks[0]).Val("source") != "delivery" {
		t.Fatalf("chỉ dữ liệu nguồn bật: %v", tasks)
	}
	if out.Val("attendance") != nil || len(jsval.AsArray(out.Val("hrRequests"))) != 0 || len(jsval.AsArray(out.Val("notifications"))) != 0 {
		t.Errorf("nguồn tắt không được trả dữ liệu: attendance=%v hr=%v", out.Val("attendance"), out.Val("hrRequests"))
	}
	dests := jsval.AsMap(out.Val("sourceDestinations"))
	if dests.Has("sales") || !dests.Has("delivery") {
		t.Errorf("đích nguồn tắt phải bỏ, nguồn bật giữ: %v", dests)
	}
	sm := jsval.AsMap(out.Val("summary"))
	if sm.Val("assignedShown") != 1 || sm.Val("overdueShown") != 1 {
		t.Errorf("summary chỉ từ nguồn bật: %v", sm)
	}

	if _, err := s.ListHRRequests(ctx, a, "", ""); err == nil {
		t.Fatal("route đơn HR phải bị chặn khi nguồn hrRequests tắt")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if _, err := s.GetHRRequest(ctx, a, "1"); err == nil {
		t.Fatal("route chi tiết đơn HR phải bị chặn khi nguồn hrRequests tắt")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if hrRequestsCalls.Load() != 0 {
		t.Fatal("route đơn HR bị tắt vẫn gọi provider")
	}
	e := newTestRouter(s, mapResolver{"staff": {UID: "u-1", U: "nhanvien", R: "staff", CT: "ct-1"}})
	if w := call(e, "GET", "/api/v1/workbench/hr/requests?x=1", "staff", ""); w.Code != 403 ||
		!strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) ||
		!strings.Contains(w.Body.String(), `"error":"Đơn HR đang tạm tắt tại Bàn làm việc"`) {
		t.Fatalf("route HR tắt phải chặn trước kiểm query: %d %s", w.Code, w.Body.String())
	}
	if w := call(e, "GET", "/api/v1/workbench/hr/requests/1?x=1", "staff", ""); w.Code != 403 ||
		!strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) ||
		!strings.Contains(w.Body.String(), `"error":"Đơn HR đang tạm tắt tại Bàn làm việc"`) {
		t.Fatalf("route chi tiết HR tắt phải chặn trước kiểm query: %d %s", w.Code, w.Body.String())
	}

	// Bật lại: nguồn đọc fixture trở lại bình thường.
	s2 := mk(nil)
	out, err = s2.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("sales")).Val("state") != "ok" ||
		jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("hrRequests")).Val("state") != "ok" ||
		jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("hrAttendance")).Val("state") != "ok" {
		t.Fatalf("bật lại phải đọc lại nguồn: %v", out.Val("sources"))
	}
	if salesCalls.Load() != 1 || hrRequestsCalls.Load() != 1 || hrAttendanceCalls.Load() != 1 {
		t.Fatalf("bật lại provider chưa chạy: sales=%d hrReq=%d hrAtt=%d",
			salesCalls.Load(), hrRequestsCalls.Load(), hrAttendanceCalls.Load())
	}
	if len(jsval.AsArray(out.Val("tasks"))) != 2 || out.Val("attendance") == nil || len(jsval.AsArray(out.Val("hrRequests"))) != 1 {
		t.Fatalf("bật lại thiếu dữ liệu fixture: tasks=%v attendance=%v hr=%v",
			out.Val("tasks"), out.Val("attendance"), out.Val("hrRequests"))
	}
}
