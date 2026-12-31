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
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type fakeHRWriter struct {
	calls     int
	last      contracts.WorkbenchHRRequestInput
	out       *omap.Map
	createErr error
	can       bool
	canErr    error
}

func (f *fakeHRWriter) WorkbenchCanCreateRequest(context.Context, *actor.Actor) (bool, error) {
	return f.can, f.canErr
}

func (f *fakeHRWriter) WorkbenchCreateRequest(_ context.Context, _ *actor.Actor, in contracts.WorkbenchHRRequestInput) (*omap.Map, error) {
	f.calls++
	f.last = in
	if f.createErr != nil {
		return nil, f.createErr
	}
	if f.out != nil {
		return f.out, nil
	}
	return omap.Of("id", "1", "type", in.Type), nil
}

func TestCreateHRRequestValidationAndNormalization(t *testing.T) {
	fw := &fakeHRWriter{can: true, out: omap.Of("id", "7", "type", "leave", "status", "pending")}
	svc := newTestService(newFakeRepo(), newFakeAccess(), &fakeCompany{})
	svc.hrWriter = fw
	ctx, a := testCtx("ct-1", "u-1")
	key := "AAAAAAAA-BBBB-4CCC-8DDD-EEEEEEEEEEEE"

	bad := []struct {
		name string
		body *omap.Map
		code string
	}{
		{"thiếu key", omap.Of("type", "late", "from", "2026-12-30"), "IDEMPOTENCY_KEY_REQUIRED"},
		{"key rỗng", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", "  "), "IDEMPOTENCY_KEY_REQUIRED"},
		{"key sai", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", "not-uuid"), "INVALID_INPUT"},
		{"type sai", omap.Of("type", "other", "from", "2026-12-30", "idempotencyKey", key), "INVALID_INPUT"},
		{"thiếu from", omap.Of("type", "late", "idempotencyKey", key), "INVALID_INPUT"},
		{"from sai ngày", omap.Of("type", "late", "from", "2026-02-30", "idempotencyKey", key), "INVALID_INPUT"},
		{"empId", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", key, "empId", 1.0), "INVALID_INPUT"},
		{"title", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", key, "title", "x"), "INVALID_INPUT"},
		{"createdAt", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", key, "createdAt", "2026-12-29T00:00:00Z"), "INVALID_INPUT"},
		{"late hours", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", key, "hours", 1.0), "INVALID_INPUT"},
		{"leave thiếu kind", omap.Of("type", "leave", "from", "2026-12-30", "idempotencyKey", key, "days", 1.0), "INVALID_INPUT"},
		{"leave days bước sai", omap.Of("type", "leave", "from", "2026-12-30", "idempotencyKey", key, "leaveKind", "annual", "days", 1.25), "INVALID_INPUT"},
		{"leave days 0", omap.Of("type", "leave", "from", "2026-12-30", "idempotencyKey", key, "leaveKind", "annual", "days", 0.0), "INVALID_INPUT"},
		{"leave to trước from", omap.Of("type", "leave", "from", "2026-12-30", "to", "2026-12-29", "idempotencyKey", key, "leaveKind", "annual", "days", 1.0), "INVALID_INPUT"},
		{"ot thiếu hours", omap.Of("type", "ot", "from", "2026-12-30", "idempotencyKey", key), "INVALID_INPUT"},
		{"ot quá 24", omap.Of("type", "ot", "from", "2026-12-30", "idempotencyKey", key, "hours", 24.5), "INVALID_INPUT"},
		{"reason quá dài", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", key, "reason", strings.Repeat("a", 2001)), "INVALID_INPUT"},
		{"reason số", omap.Of("type", "late", "from", "2026-12-30", "idempotencyKey", key, "reason", 1.0), "INVALID_INPUT"},
	}
	for _, c := range bad {
		_, err := svc.CreateHRRequest(ctx, a, c.body)
		if err == nil {
			t.Fatalf("%s: phải lỗi", c.name)
		}
		wantErr(t, err, 400, c.code)
	}
	if fw.calls != 0 {
		t.Fatalf("body lỗi gọi writer %d lần", fw.calls)
	}

	// Hợp lệ: key hạ chữ thường, to mặc định from, reason trim theo HR, giao writer đúng.
	out, err := svc.CreateHRRequest(ctx, a, omap.Of("type", "leave", "idempotencyKey", key, "from", "2026-12-30",
		"leaveKind", "annual", "days", 1.5, "reason", "  ốm  "))
	if err != nil || out.Val("id") != "7" {
		t.Fatalf("leave hợp lệ: %v %v", out, err)
	}
	wantKey := strings.ToLower(key)
	if fw.calls != 1 || fw.last.Type != "leave" || fw.last.From != "2026-12-30" || fw.last.To != "2026-12-30" ||
		fw.last.LeaveKind != "annual" || fw.last.Days == nil || *fw.last.Days != 1.5 || fw.last.Reason != "ốm" || fw.last.IdempotencyKey != wantKey {
		t.Fatalf("input writer = %+v", fw.last)
	}
	if _, err := svc.CreateHRRequest(ctx, a, omap.Of("type", "ot", "idempotencyKey", key, "from", "2026-12-30", "hours", 2.0)); err != nil {
		t.Fatal(err)
	}
	if fw.last.To != "2026-12-30" || fw.last.Hours == nil || *fw.last.Hours != 2.0 || fw.last.Days != nil {
		t.Fatalf("ot input writer = %+v", fw.last)
	}
}

func TestCreateHRRequestCapabilityAndFeatureSwitch(t *testing.T) {
	fw := &fakeHRWriter{can: true}
	svc := newTestService(newFakeRepo(), newFakeAccess(), &fakeCompany{})
	svc.hrWriter = fw
	ctx, a := testCtx("ct-1", "u-1")
	if !svc.hrRequestCreateAllowed(ctx, a) {
		t.Fatal("writer can=true phải capability true")
	}
	fw.can = false
	if svc.hrRequestCreateAllowed(ctx, a) {
		t.Fatal("writer can=false phải capability false")
	}
	fw.can = true
	fw.canErr = errors.New("db lỗi")
	if svc.hrRequestCreateAllowed(ctx, a) {
		t.Fatal("writer lỗi phải capability false")
	}
	fw.canErr = nil
	svc.offSources = map[string]bool{"hrRequests": true}
	if svc.hrRequestCreateAllowed(ctx, a) {
		t.Fatal("nguồn hrRequests tắt phải capability false")
	}
	_, err := svc.CreateHRRequest(ctx, a, omap.Of("type", "late", "idempotencyKey", "11111111-1111-4111-8111-111111111111", "from", "2026-12-30"))
	wantErr(t, err, 403, "FORBIDDEN")
	if !strings.Contains(err.Error(), "Đơn HR đang tạm tắt") {
		t.Fatalf("lỗi nguồn tắt = %v", err)
	}

	// Overview dùng đúng capability; tắt nguồn trả false.
	svc.offSources = nil
	fw.can = true
	out, err := svc.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := jsval.AsMap(jsval.AsMap(out.Val("capabilities"))); got.Val("hrRequestCreate") != true {
		t.Fatalf("overview capability = %v", got)
	}
	svc.hrWriter = nil
	out, err = svc.Overview(ctx, a, "", "")
	if err != nil || jsval.AsMap(jsval.AsMap(out.Val("capabilities"))).Val("hrRequestCreate") != false {
		t.Fatalf("overview không writer = %v %v", out, err)
	}

	// HTTP: thiếu phiên 401; nguồn tắt chặn trước body; global disabled vẫn 403 trước body.
	fw2 := &fakeHRWriter{can: true}
	off := New(Deps{Repo: newFakeRepo(), Access: newFakeAccess(), Companies: &fakeCompany{},
		Cfg: &config.Config{WorkbenchDisabledSources: []string{"hrRequests"}}, HRRequestWriter: fw2, Now: func() time.Time { return testNow }})
	e := newTestRouter(off, mapResolver{"staff": {UID: "u-1", U: "u", R: "staff", CT: "ct-1"}})
	if w := call(e, "POST", "/api/v1/workbench/hr/requests", "", `{}`); w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Fatalf("thiếu phiên: %d %s", w.Code, w.Body.String())
	}
	if w := call(e, "POST", "/api/v1/workbench/hr/requests", "staff", `{"x":1}`); w.Code != 403 || !strings.Contains(w.Body.String(), "Đơn HR đang tạm tắt tại Bàn làm việc") {
		t.Fatalf("nguồn tắt POST: %d %s", w.Code, w.Body.String())
	}
	if fw2.calls != 0 {
		t.Fatal("nguồn tắt vẫn gọi writer")
	}
	global := New(Deps{Repo: newFakeRepo(), Access: newFakeAccess(), Companies: &fakeCompany{},
		Cfg: &config.Config{WorkbenchDisabled: true}, HRRequestWriter: fw2, Now: func() time.Time { return testNow }})
	eg := newTestRouter(global, mapResolver{"staff": {UID: "u-1", U: "u", R: "staff", CT: "ct-1"}})
	if w := call(eg, "POST", "/api/v1/workbench/hr/requests", "staff", `{"x":1}`); w.Code != 403 || !strings.Contains(w.Body.String(), "Bàn làm việc đang tạm tắt") {
		t.Fatalf("global disabled POST: %d %s", w.Code, w.Body.String())
	}
}
