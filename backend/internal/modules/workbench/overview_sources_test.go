package workbench

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func newSourcesService(providers map[string]contracts.WorkbenchReadFunc) *Service {
	s := newTestService(newFakeRepo(), newFakeAccess(), &fakeCompany{})
	s.providers = providers
	s.prefsReady = true
	return s
}

func okProvider(coverage string, dest *omap.Map, rows ...*omap.Map) contracts.WorkbenchReadFunc {
	return func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
		return contracts.WorkbenchReadResult{Rows: rows, Coverage: coverage, Destination: dest}, nil
	}
}

func wbTask(source, id, relation, due string, done any) *omap.Map {
	return omap.Of("source", source, "sourceId", id, "title", "Task "+source+" "+id, "status", "todo", "statusLabel", "Cần làm",
		"destination", nil, "relation", relation, "dueDate", due, "done", done, "canComplete", false)
}

func wbAgenda(source, id, occ, startsAt string, resp any, canRespond bool) *omap.Map {
	return omap.Of("source", source, "sourceId", id, "title", "Lịch "+id, "status", "scheduled", "statusLabel", "Đã lên lịch",
		"destination", nil, "occurrence", occ, "allDay", false, "startsAt", startsAt, "endsAt", nil, "response", resp, "canRespond", canRespond)
}

func wbApproval(source, kind, id string) *omap.Map {
	return omap.Of("source", source, "sourceId", id, "kind", kind, "title", "Chờ "+id, "status", "pending",
		"statusLabel", "Chờ xử lý", "destination", nil)
}

func TestOverviewPartialCoverageSummaryDestinationsAndCollections(t *testing.T) {
	salesDest := omap.Of("kind", "page", "path", "/kinh-doanh", "label", "Mở Kinh doanh")
	notifDest := omap.Of("kind", "page", "path", "/ban-lam-viec?tab=overview", "label", "Mở Bàn làm việc")
	hrDest := omap.Of("kind", "page", "path", "/cham-cong#attendance", "label", "Mở HR")
	badDest := omap.Of("kind", "page", "path", "//evil.test/x", "label", "Xấu")

	hrRows := []*omap.Map{
		omap.Of("id", "5", "type", "late", "title", "Đơn 5", "from", "2026-12-29", "to", "2026-12-29", "leaveKind", nil,
			"days", nil, "hours", nil, "reason", "", "status", "pending", "createdAt", "2026-12-29T01:00:00Z", "destination", nil),
		omap.Of("id", "5", "type", "late", "title", "Đơn 5 trùng", "from", "2026-12-29", "to", "2026-12-29", "leaveKind", nil,
			"days", nil, "hours", nil, "reason", "", "status", "pending", "createdAt", "2026-12-29T01:00:00Z", "destination", nil),
		omap.Of("id", "4", "type", "late", "title", "Đơn 4", "from", "2026-12-28", "to", "2026-12-28", "leaveKind", nil,
			"days", nil, "hours", nil, "reason", "", "status", "approved", "createdAt", "2026-12-28T01:00:00Z", "destination", nil),
	}
	s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
		"sales": okProvider("complete", salesDest, wbTask("sales", "2", "created", "2026-12-30", false), wbTask("sales", "1", "assigned", "2026-12-28", false)),
		"delivery": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbTask("delivery", "9", "assigned", "2026-12-29", false)},
				Coverage: "complete", Destination: badDest}, errors.New("mất kết nối")
		},
		"hrRequests": okProvider("complete", hrDest, hrRows...),
		"hrApprovals": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			return contracts.WorkbenchReadResult{Destination: badDest}, apperr.E(403, "cấm", "FORBIDDEN")
		},
		"notifications": okProvider("complete", notifDest, omap.Of("id", "1", "title", "Thông báo", "createdAt", "2026-12-29T02:00:00Z", "isRead", false, "destination", nil)),
	})
	ctx, a := testCtx("ct-1", "u-1")
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sources := jsval.AsMap(out.Val("sources"))
	if jsval.AsMap(sources.Val("sales")).Val("coverage") != "complete" || jsval.AsMap(sources.Val("calendar")).Val("state") != "forbidden" ||
		jsval.AsMap(sources.Val("salesAppointments")).Val("state") != "forbidden" {
		t.Errorf("coverage nguồn ok / lịch forbidden: %v", sources)
	}
	del := jsval.AsMap(sources.Val("delivery"))
	if del.Val("state") != "error" || del.Val("code") != "PROVIDER_UNAVAILABLE" || del.Val("retryable") != true {
		t.Errorf("nguồn lỗi: %v", del)
	}
	if jsval.AsMap(sources.Val("hrApprovals")).Val("state") != "forbidden" || jsval.AsMap(sources.Val("marketing")).Val("state") != "forbidden" {
		t.Errorf("nguồn cấm/chưa nối: %v", sources)
	}
	caps := jsval.AsMap(out.Val("capabilities"))
	if caps.Val("workbenchPrefs") != true || caps.Val("hrRequestCreate") != false {
		t.Errorf("capabilities: %v", caps)
	}
	tasks := jsval.AsArray(out.Val("tasks"))
	if len(tasks) != 2 || jsval.AsMap(tasks[0]).Val("sourceId") != "1" || jsval.AsMap(tasks[1]).Val("sourceId") != "2" {
		t.Fatalf("tasks phải chỉ gồm sales ok và sắp theo hạn: %v", tasks)
	}
	agenda := jsval.AsArray(out.Val("agenda"))
	if len(agenda) != 0 {
		t.Fatalf("agenda phải rỗng khi bỏ lịch: %d", len(agenda))
	}
	hrReq := jsval.AsArray(out.Val("hrRequests"))
	if len(hrReq) != 2 || jsval.AsMap(hrReq[0]).Val("id") != "5" || jsval.AsMap(hrReq[1]).Val("id") != "4" {
		t.Fatalf("hrRequests phải khử trùng id: %v", hrReq)
	}
	if out.Val("attendance") != nil {
		t.Errorf("attendance phải null khi nguồn forbidden: %v", out.Val("attendance"))
	}
	dests := jsval.AsMap(out.Val("sourceDestinations"))
	for _, key := range []string{"sales", "notifications", "hrRequests"} {
		if !dests.Has(key) {
			t.Errorf("thiếu sourceDestinations của nguồn ok: %v", dests)
		}
	}
	for _, key := range []string{"calendar", "salesAppointments", "delivery", "hrApprovals", "marketing"} {
		if dests.Has(key) {
			t.Errorf("nguồn lỗi/cấm/bỏ lịch không được có đích page: %v", dests)
		}
	}
	sm := jsval.AsMap(out.Val("summary"))
	if sm.Val("assignedShown") != 1 || sm.Val("overdueShown") != 1 || sm.Val("invitationsShown") != nil || sm.Val("approvalsShown") != nil {
		t.Errorf("summary: %v", sm)
	}
}

func TestOverviewSummaryZeroOnlyWhenCoverageComplete(t *testing.T) {
	page := omap.Of("kind", "page", "path", "/x", "label", "Mở")
	ctx, a := testCtx("ct-1", "u-1")

	s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
		"sales":       okProvider("complete", page),
		"marketing":   okProvider("complete", page),
		"hrApprovals": okProvider("complete", page),
	})
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sm := jsval.AsMap(out.Val("summary"))
	if sm.Val("assignedShown") != 0 || sm.Val("overdueShown") != 0 || sm.Val("invitationsShown") != nil || sm.Val("approvalsShown") != 0 {
		t.Fatalf("đủ coverage phải trả 0 (lịch bỏ khỏi WB): %v", sm)
	}

	s.providers = map[string]contracts.WorkbenchReadFunc{
		"sales":       okProvider("unknown", page),
		"delivery":    okProvider("complete", page),
		"calendar":    okProvider("truncated", page),
		"hrApprovals": okProvider("unknown", page),
	}
	out, err = s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sm = jsval.AsMap(out.Val("summary"))
	if sm.Val("assignedShown") != nil || sm.Val("overdueShown") != nil || sm.Val("invitationsShown") != nil || sm.Val("approvalsShown") != nil {
		t.Fatalf("coverage chưa đủ phải null thay vì 0: %v", sm)
	}

	// Số dương đã tải vẫn hiển thị khi nguồn khác lỗi/chưa đủ; dữ liệu hỏng không được cộng.
	s.providers = map[string]contracts.WorkbenchReadFunc{
		"sales": okProvider("unknown", page,
			wbTask("sales", "1", "assigned", "2026-12-28", false),
			wbTask("sales", "2", "assigned", "không-phải-ngày", false),
			wbTask("sales", "3", "assigned", "2026-12-27", nil)),
		"delivery": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			return contracts.WorkbenchReadResult{}, errors.New("lỗi")
		},
	}
	out, err = s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sm = jsval.AsMap(out.Val("summary"))
	if sm.Val("assignedShown") != 3 || sm.Val("overdueShown") != 1 || sm.Val("invitationsShown") != nil {
		t.Fatalf("summary một phần: %v", sm)
	}

	// Nguồn complete nhưng dueDate hỏng / done null: không đếm quá hạn.
	s.providers = map[string]contracts.WorkbenchReadFunc{
		"sales": okProvider("complete", page,
			wbTask("sales", "1", "assigned", "bad-date", false),
			wbTask("sales", "2", "assigned", "2026-12-27", nil)),
	}
	out, err = s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sm = jsval.AsMap(out.Val("summary"))
	if sm.Val("overdueShown") != 0 || sm.Val("assignedShown") != 2 {
		t.Fatalf("dữ liệu hỏng không được đếm quá hạn: %v", sm)
	}
	// Dòng thiếu định danh bị loại và hạ coverage khỏi complete để không hiển thị 0 giả.
	s.providers = map[string]contracts.WorkbenchReadFunc{
		"sales": okProvider("complete", page,
			wbTask("sales", "", "assigned", "2026-12-27", false)),
	}
	out, err = s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sm = jsval.AsMap(out.Val("summary"))
	if len(jsval.AsArray(out.Val("tasks"))) != 0 || sm.Val("assignedShown") != nil ||
		jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("sales")).Val("coverage") != "unknown" {
		t.Fatalf("dòng thiếu định danh: tasks=%v summary=%v src=%v", out.Val("tasks"), sm, jsval.AsMap(out.Val("sources")).Val("sales"))
	}
}

func TestOverviewCollectionOrderingDedupAndCap(t *testing.T) {
	page := omap.Of("kind", "page", "path", "/x", "label", "Mở")
	ctx, a := testCtx("ct-1", "u-1")
	s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
		"sales": okProvider("complete", page,
			wbTask("sales", "10", "assigned", "2027-01-02", false),
			wbTask("sales", "2", "assigned", "2026-12-30", false),
			wbTask("sales", "2", "assigned", "2026-12-30", false)),
		"delivery":  okProvider("complete", page, wbTask("delivery", "1", "assigned", "2026-12-31", false)),
		"marketing": okProvider("complete", page, wbTask("marketing", "5", "assigned", "", nil)),
		"hrApprovals": okProvider("complete", page,
			wbApproval("hrApprovals", "hrRequest", "1"),
			wbApproval("hrApprovals", "hrRequest", "1")),
	})
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	tasks := jsval.AsArray(out.Val("tasks"))
	if len(tasks) != 4 {
		t.Fatalf("tasks = %d: %v", len(tasks), tasks)
	}
	var gotTasks []string
	for _, x := range tasks {
		r := jsval.AsMap(x)
		gotTasks = append(gotTasks, jsval.AsString(r.Val("source"))+":"+jsval.AsString(r.Val("sourceId")))
	}
	wantTasks := []string{"sales:2", "delivery:1", "sales:10", "marketing:5"}
	for i := range wantTasks {
		if gotTasks[i] != wantTasks[i] {
			t.Fatalf("thứ tự tasks = %v, muốn %v", gotTasks, wantTasks)
		}
	}
	if agenda := jsval.AsArray(out.Val("agenda")); len(agenda) != 0 {
		t.Fatalf("agenda phải rỗng khi bỏ lịch: %v", agenda)
	}
	if len(jsval.AsArray(out.Val("approvals"))) != 1 {
		t.Fatalf("approvals phải khử trùng: %v", out.Val("approvals"))
	}

	// Quá trần: cắt sau khi lọc, báo truncated; dòng nil không chiếm suất nhưng làm coverage không còn complete.
	var many []*omap.Map
	for i := 1; i <= 60; i++ {
		many = append(many, wbTask("sales", strconv.Itoa(i), "assigned", "2026-12-30", false))
	}
	s.providers = map[string]contracts.WorkbenchReadFunc{"sales": okProvider("complete", page, many...)}
	out, err = s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(jsval.AsArray(out.Val("tasks"))) != 50 {
		t.Fatalf("phải cắt còn 50: %d", len(jsval.AsArray(out.Val("tasks"))))
	}
	if jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("sales")).Val("coverage") != "truncated" {
		t.Errorf("coverage khi cắt: %v", jsval.AsMap(out.Val("sources")).Val("sales"))
	}

	withNil := append([]*omap.Map{nil}, many[:50]...)
	s.providers = map[string]contracts.WorkbenchReadFunc{"sales": okProvider("complete", page, withNil...)}
	out, err = s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(jsval.AsArray(out.Val("tasks"))) != 50 {
		t.Fatalf("dòng nil không chiếm suất: %d", len(jsval.AsArray(out.Val("tasks"))))
	}
	if jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("sales")).Val("coverage") != "unknown" {
		t.Errorf("dòng nil phải hạ coverage khỏi complete: %v", jsval.AsMap(jsval.AsMap(out.Val("sources")).Val("sales")))
	}
}

func TestOverviewProviderErrorPanicForbiddenTimeoutAndDestinationAllowlist(t *testing.T) {
	page := omap.Of("kind", "page", "path", "/ok", "label", "Mở")
	ctx, a := testCtx("ct-1", "u-1")
	s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
		"sales": okProvider("complete", page, wbTask("sales", "1", "assigned", "2026-12-30", false)),
		"delivery": func(ctx context.Context, _ *actor.Actor, _ contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			<-ctx.Done()
			return contracts.WorkbenchReadResult{}, ctx.Err()
		},
		"calendar": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			panic("provider hỏng")
		},
		"hrApprovals": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			return contracts.WorkbenchReadResult{}, apperr.E(403, "cấm", "FORBIDDEN")
		},
		"notifications": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			return contracts.WorkbenchReadResult{}, errors.New("db lỗi")
		},
		"marketing":  okProvider("complete", omap.Of("kind", "page", "path", "https://evil.test", "label", "Xấu")),
		"hrRequests": okProvider("complete", omap.Of("kind", "record", "path", "/x", "label", "Record"), omap.Of("id", "1")),
	})
	start := time.Now()
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > overviewBudget+2*time.Second {
		t.Errorf("overview vượt ngân sách: %v", d)
	}
	sources := jsval.AsMap(out.Val("sources"))
	for _, key := range []string{"delivery", "notifications"} {
		st := jsval.AsMap(sources.Val(key))
		if st.Val("state") != "error" || st.Val("code") != "PROVIDER_UNAVAILABLE" || st.Val("retryable") != true {
			t.Errorf("nguồn %s phải lỗi độc lập: %v", key, st)
		}
	}
	if st := jsval.AsMap(sources.Val("calendar")); st.Val("state") != "forbidden" {
		t.Errorf("nguồn calendar đã bỏ phải forbidden, không gọi provider: %v", st)
	}
	if jsval.AsMap(sources.Val("sales")).Val("state") != "ok" || jsval.AsMap(sources.Val("hrApprovals")).Val("state") != "forbidden" {
		t.Errorf("nguồn khác phải giữ nguyên: %v", sources)
	}
	if len(jsval.AsArray(out.Val("tasks"))) != 1 || len(jsval.AsArray(out.Val("approvals"))) != 0 {
		t.Errorf("chỉ dữ liệu nguồn ok được trả: tasks=%v approvals=%v", out.Val("tasks"), out.Val("approvals"))
	}
	dests := jsval.AsMap(out.Val("sourceDestinations"))
	if len(dests.Keys()) != 1 || dests.Val("sales") == nil {
		t.Errorf("chỉ đích page hợp lệ của nguồn ok: %v", dests)
	}
}

func TestOverviewLat3SourcesITPurchasingQS(t *testing.T) {
	ctx, a := testCtx("ct-1", "u-1")
	itPage := omap.Of("kind", "page", "path", "/it", "label", "Mở IT")
	purchPage := omap.Of("kind", "page", "path", "/mua-hang", "label", "Mở Mua hàng")
	qsPage := omap.Of("kind", "page", "path", "/qs", "label", "Mở QS")
	s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
		"it": okProvider("complete", itPage,
			omap.Of("source", "it", "sourceId", "1", "title", "Ticket tự gửi", "status", "moi", "statusLabel", "Mới",
				"destination", nil, "relation", "created", "dueDate", nil, "done", false, "canComplete", false),
			omap.Of("source", "it", "sourceId", "2", "title", "Ticket quá hạn", "status", "dangxuly", "statusLabel", "Đang xử lý",
				"destination", omap.Of("kind", "record", "path", "/it?ticket=2&from=workbench", "label", "Mở ticket"),
				"relation", "assigned", "dueDate", "2026-12-28", "done", false, "canComplete", false)),
		"purchasing": okProvider("truncated", purchPage,
			omap.Of("source", "purchasing", "sourceId", "MH-1", "kind", "purchaseOrder", "title", "Đơn mua hàng MH-1",
				"status", "Chờ duyệt", "statusLabel", "Chờ duyệt", "destination", omap.Of("kind", "record", "path", "/cai-dat?tab=qs-yeucau&po=MH-1", "label", "Mở đơn mua hàng")),
			omap.Of("source", "purchasing", "sourceId", "MH-1", "kind", "purchaseProposal", "title", "Đề xuất MH-1",
				"status", "Chờ duyệt", "statusLabel", "Chờ duyệt", "destination", nil)),
		"qs": okProvider("complete", qsPage,
			omap.Of("source", "qs", "sourceId", "5", "kind", "projectEdit", "title", "Yêu cầu sửa thông tin dự án DA-1",
				"status", "pending", "statusLabel", "Chờ duyệt", "destination", omap.Of("kind", "record", "path", "/qs?da=DA-1&tab=dsduan&yc=5", "label", "Mở yêu cầu sửa dự án")),
			omap.Of("source", "qs", "sourceId", "5", "kind", "projectEdit", "title", "trùng",
				"status", "pending", "statusLabel", "Chờ duyệt", "destination", nil)),
	})
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sources := jsval.AsMap(out.Val("sources"))
	if jsval.AsMap(sources.Val("it")).Val("state") != "ok" || jsval.AsMap(sources.Val("purchasing")).Val("state") != "ok" ||
		jsval.AsMap(sources.Val("qs")).Val("state") != "ok" {
		t.Fatalf("nguồn lát 3: %v", sources)
	}
	tasks := jsval.AsArray(out.Val("tasks"))
	if len(tasks) != 2 || jsval.AsMap(tasks[0]).Val("source") != "it" || jsval.AsMap(tasks[0]).Val("sourceId") != "2" ||
		jsval.AsMap(tasks[1]).Val("sourceId") != "1" {
		t.Fatalf("tasks it phải ưu tiên hạn sớm, không hạn cuối: %v", tasks)
	}
	approvals := jsval.AsArray(out.Val("approvals"))
	if len(approvals) != 3 {
		t.Fatalf("approvals phải khử trùng theo source+kind+id: %v", approvals)
	}
	dests := jsval.AsMap(out.Val("sourceDestinations"))
	if !dests.Has("it") || !dests.Has("purchasing") || !dests.Has("qs") {
		t.Errorf("thiếu đích page nguồn ok: %v", dests)
	}
	sm := jsval.AsMap(out.Val("summary"))
	if sm.Val("assignedShown") != 1 || sm.Val("overdueShown") != 1 || sm.Val("approvalsShown") != 3 {
		t.Errorf("summary: %v", sm)
	}
}
