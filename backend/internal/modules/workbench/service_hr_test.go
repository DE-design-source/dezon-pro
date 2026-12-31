package workbench

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func wbHRRequestRow(id, title, createdAt string) *omap.Map {
	return omap.Of("id", id, "type", "late", "title", title, "from", "2026-12-29", "to", "2026-12-29",
		"leaveKind", nil, "days", nil, "hours", nil, "reason", "", "status", "pending", "createdAt", createdAt, "destination", nil)
}

func TestListHRRequestsPaginationCursorAndErrors(t *testing.T) {
	ctx1, a1 := testCtx("ct-1", "u-1")
	ctx2, a2 := testCtx("ct-1", "u-2")
	providers := map[string]contracts.WorkbenchReadFunc{
		"hrRequests": func(_ context.Context, _ *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			if q.AfterCreatedAt != "" || q.AfterID != "" {
				return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("9", "Cũ", "2026-12-28T01:00:00Z")}, Coverage: "complete"}, nil
			}
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbHRRequestRow("10", "Mới", "2026-12-29T01:00:00Z")}, Coverage: "truncated"}, nil
		},
	}
	s := newSourcesService(providers)
	p1, err := s.ListHRRequests(ctx1, a1, "1", "")
	if err != nil {
		t.Fatal(err)
	}
	items := jsval.AsArray(p1.Val("items"))
	if len(items) != 1 || jsval.AsMap(items[0]).Val("id") != "10" || p1.Val("nextCursor") == nil {
		t.Fatalf("trang 1: %v", p1)
	}
	cur := jsval.AsString(p1.Val("nextCursor"))
	p2, err := s.ListHRRequests(ctx1, a1, "5", cur)
	if err != nil {
		t.Fatal(err)
	}
	items = jsval.AsArray(p2.Val("items"))
	if len(items) != 1 || jsval.AsMap(items[0]).Val("id") != "9" || p2.Val("nextCursor") != nil {
		t.Fatalf("trang 2: %v", p2)
	}
	// Cursor gắn actor + tenant + loại danh sách.
	if _, err := s.ListHRRequests(ctx2, a2, "1", cur); err == nil {
		t.Fatal("cursor người khác phải lỗi")
	} else {
		wantErr(t, err, 400, "INVALID_CURSOR")
	}
	if _, err := s.ListHRRequests(ctx1, a1, "0", ""); err == nil {
		t.Fatal("limit 0 phải lỗi")
	} else {
		wantErr(t, err, 400, "INVALID_INPUT")
	}
	if _, err := s.ListHRRequests(ctx1, a1, "1", "rac"); err == nil {
		t.Fatal("cursor rác phải lỗi")
	} else {
		wantErr(t, err, 400, "INVALID_CURSOR")
	}

	// Chưa nối provider -> forbidden.
	none := newSourcesService(nil)
	if _, err := none.ListHRRequests(ctx1, a1, "", ""); err == nil {
		t.Fatal("chưa nối provider phải lỗi")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	// Lỗi nguồn 403 -> FORBIDDEN; thiếu hồ sơ 409 -> giữ mã; lỗi thường -> 500 INTERNAL_ERROR.
	cases := []struct {
		providerErr error
		status      int
		code        string
	}{
		{apperr.E(403, "bị cấm", "X"), 403, "FORBIDDEN"},
		{apperr.E(409, "thiếu hồ sơ", "HR_PROFILE_REQUIRED"), 409, "HR_PROFILE_REQUIRED"},
		{context.DeadlineExceeded, 500, "INTERNAL_ERROR"},
	}
	for _, c := range cases {
		s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
			"hrRequests": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
				return contracts.WorkbenchReadResult{}, c.providerErr
			},
		})
		if _, err := s.ListHRRequests(ctx1, a1, "", ""); err == nil {
			t.Errorf("lỗi %v phải trả lỗi", c.providerErr)
		} else {
			wantErr(t, err, c.status, c.code)
		}
	}
}
