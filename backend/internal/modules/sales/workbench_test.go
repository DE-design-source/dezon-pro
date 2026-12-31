package sales

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchTasksRelationAndCoverage(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, _ := ctxAs("admin", "ct-1")
	lead := newLead(t, s, ctx, omap.Of("name", "Khách"))
	calTask(t, f, lead, "2026-12-10", false, "u-staff", []any{omap.Of("username", "binh", "name", "Bình")})
	calTask(t, f, lead, "2026-12-11", false, "u-staff", []any{})
	calTask(t, f, lead, nil, false, "u-staff", []any{})
	a := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	sc := tenant.With(context.Background(), tenant.Ctx{UID: "u-staff", Role: "user", CongTyID: "ct-1"})
	q := contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 1}
	res, err := s.WorkbenchTasks(sc, a, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || res.Coverage != "truncated" || res.Rows[0].Val("relation") != "assigned" || res.Rows[0].Val("canComplete") != false {
		t.Fatalf("kết quả sai: %+v", res)
	}
}

func TestWorkbenchTasksDestinationsAndSourcePage(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	adminCtx, _ := ctxAs("admin", "ct-1")
	lead := newLead(t, s, adminCtx, omap.Of("name", "Khách A"))

	both := calTask(t, f, lead, "2026-12-10", false, "u-1", []any{omap.Of("username", "an", "name", "An")})
	assigned := calTask(t, f, lead, "2026-12-11", false, "u-other", []any{omap.Of("username", "an")})
	created := calTask(t, f, lead, "2026-12-12", false, "u-1", []any{})
	_ = calTask(t, f, lead, "2026-12-13", false, "u-other", []any{omap.Of("username", "khac")})

	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u-1", Role: "user", CongTyID: "ct-1"})
	a := &actor.Actor{UID: "u-1", U: "an", R: "user", CT: "ct-1"}
	q := contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 50}
	res, err := s.WorkbenchTasks(ctx, a, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 3 || res.Coverage != "unknown" {
		t.Fatalf("tasks = %d coverage %q", len(res.Rows), res.Coverage)
	}
	byID := map[string]*omap.Map{}
	for _, r := range res.Rows {
		byID[r.Val("sourceId").(string)] = r
	}
	if byID[both].Val("relation") != "assigned" || byID[assigned].Val("relation") != "assigned" || byID[created].Val("relation") != "created" {
		t.Fatalf("relation sai: %v %v %v", byID[both].Val("relation"), byID[assigned].Val("relation"), byID[created].Val("relation"))
	}
	if byID[both].Val("canComplete") != false || byID[both].Val("destination") == nil {
		t.Fatalf("dòng sai: %v", byID[both])
	}
	dest := byID[both].Val("destination").(*omap.Map)
	if dest.Val("kind") != "record" || dest.Val("path") != "/kinh-doanh?lead=1" || dest.Val("label") != "Mở khách hàng" {
		t.Fatalf("đích record: %v", dest)
	}
	if res.Destination == nil || res.Destination.Val("kind") != "page" || res.Destination.Val("path") != "/kinh-doanh" || res.Destination.Val("label") != "Mở Kinh doanh" {
		t.Fatalf("đích page: %v", res.Destination)
	}

	// Thiếu quyền Pipeline: vẫn có trang Kinh doanh nhưng không mở hồ sơ khách.
	s.access = legacyAccess{grant: omap.Of("kinhdoanh", omap.Of("design-board", []any{"view"}))}
	res, err = s.WorkbenchTasks(ctx, a, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 3 || res.Destination == nil || res.Destination.Val("path") != "/kinh-doanh" {
		t.Fatalf("thiếu Pipeline: %+v", res)
	}
	for _, r := range res.Rows {
		if r.Val("destination") != nil {
			t.Errorf("thiếu Pipeline không được có đích record: %v", r.Val("destination"))
		}
	}

	// Không có quyền Kinh doanh -> 403 (nguồn forbidden), không lộ dữ liệu.
	s.access = legacyAccess{perms: "boc"}
	if _, err := s.WorkbenchTasks(ctx, a, q); status(err) != 403 {
		t.Fatalf("thiếu quyền Kinh doanh: %v", err)
	}
}

func TestWorkbenchAppointmentsUTCAllDayAndDestination(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	adminCtx, _ := ctxAs("admin", "ct-1")
	lead := newLead(t, s, adminCtx, omap.Of("name", "Khách A"))
	timed := calAppt(t, f, lead, "2026-12-10", "09:00", "u-1", []any{}, "planned")
	f.appts[timed].Set("gio_ket_thuc", "10:00")
	allDay := calAppt(t, f, lead, "2026-12-11", "", "u-1", []any{}, "done")
	_ = calAppt(t, f, lead, "2026-12-12", "09:00", "u-1", []any{}, "cancelled")

	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u-1", Role: "user", CongTyID: "ct-1"})
	a := &actor.Actor{UID: "u-1", U: "an", R: "user", CT: "ct-1"}
	res, err := s.WorkbenchAppointments(ctx, a, contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 || res.Coverage != "unknown" || res.Destination == nil || res.Destination.Val("path") != "/kinh-doanh" {
		t.Fatalf("appointments: %+v", res)
	}
	first, second := res.Rows[0], res.Rows[1]
	if jsval.Str(first.Val("sourceId")) != jsval.Str(timed) || first.Val("allDay") != false ||
		first.Val("startsAt") != "2026-12-10T02:00:00Z" || first.Val("endsAt") != "2026-12-10T03:00:00Z" ||
		first.Val("occurrence") != "2026-12-10T02:00:00Z" || first.Val("status") != "planned" || first.Val("statusLabel") != "Đã lên lịch" ||
		first.Val("canRespond") != false || first.Val("response") != nil {
		t.Errorf("lịch có giờ: %v", first)
	}
	if first.Val("destination") == nil || jsval.Str(first.Val("destination").(*omap.Map).Val("path")) != "/kinh-doanh?lead=1" {
		t.Errorf("đích lịch hẹn: %v", first.Val("destination"))
	}
	if jsval.Str(second.Val("sourceId")) != jsval.Str(allDay) || second.Val("allDay") != true ||
		second.Val("startsAt") != "2026-12-11" || second.Val("endsAt") != "2026-12-12" ||
		second.Val("status") != "done" || second.Val("statusLabel") != "Đã hoàn thành" {
		t.Errorf("lịch cả ngày: %v", second)
	}

	// Thiếu Pipeline -> không có đích record; vẫn còn đích page.
	s.access = legacyAccess{grant: omap.Of("kinhdoanh", omap.Of("design-board", []any{"view"}))}
	res, err = s.WorkbenchAppointments(ctx, a, contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || res.Coverage != "truncated" || res.Rows[0].Val("destination") != nil ||
		res.Destination == nil || res.Destination.Val("path") != "/kinh-doanh" {
		t.Fatalf("thiếu Pipeline/giới hạn: %+v", res)
	}
}
