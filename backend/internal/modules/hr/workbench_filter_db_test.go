package hr

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type wbTestReq struct {
	id     string
	status string
	at     string
	steps  string
}

func wbTestSortRequests(list []wbTestReq) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].at != list[j].at {
			return list[i].at > list[j].at
		}
		ii, _ := strconv.ParseInt(list[i].id, 10, 64)
		jj, _ := strconv.ParseInt(list[j].id, 10, 64)
		return ii > jj
	})
}

func wbTestIDsFromItems(items []*omap.Map) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = jsval.AsString(it.Val("id"))
	}
	return out
}

func wbTestExpectedIDs(list []wbTestReq) []string {
	out := make([]string, len(list))
	for i, r := range list {
		out[i] = r.id
	}
	return out
}

func TestWorkbenchHRFilterPaginationTiesUnknownAndDetail(t *testing.T) {
	db, pool := wbHRPool(t)
	ctx := context.Background()
	tag := strings.ReplaceAll(wbHRNewUUID(t), "-", "")[:10]
	mkCompany := func(s string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
			"ZZ WB FILTER "+s+" "+tag, "zz-wbfilter-"+s+"-"+tag).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctA, ctB := mkCompany("a"), mkCompany("b")
	if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind)
		values ($1::uuid,'zz','ZZ','dept'),($2::uuid,'zz','ZZ','dept')`, ctA, ctB); err != nil {
		t.Fatal(err)
	}
	uname := func(s string) string { return "zz_wbfilter_" + tag + "_" + s }
	uEmp := wbHRCreateUser(t, pool, ctA, uname("emp"), "staff", "banlamviec,hr")
	uOther := wbHRCreateUser(t, pool, ctA, uname("other"), "staff", "banlamviec,hr")
	uNoHR := wbHRCreateUser(t, pool, ctA, uname("nohr"), "staff", "banlamviec")
	uNoProfile := wbHRCreateUser(t, pool, ctA, uname("noprof"), "admin", "banlamviec,hr")
	uB := wbHRCreateUser(t, pool, ctB, uname("b"), "staff", "banlamviec,hr")
	empID := wbHRCreateProfile(t, pool, ctA, "ZZ_WBF_EMP_"+tag, "Emp", "zz", uEmp, "employee")
	empOtherID := wbHRCreateProfile(t, pool, ctA, "ZZ_WBF_OTH_"+tag, "Other", "zz", uOther, "employee")
	_ = wbHRCreateProfile(t, pool, ctA, "ZZ_WBF_NOHR_"+tag, "NoHR", "zz", uNoHR, "employee")
	empBID := wbHRCreateProfile(t, pool, ctB, "ZZ_WBF_B_"+tag, "EmpB", "zz", uB, "employee")

	inBase := int64(9007199254741000) + (int64(len(tag)+7) * 7919)
	nextID := inBase
	mkReq := func(emp, title, steps, at string, explicitID *int64) wbTestReq {
		t.Helper()
		var id string
		var err error
		if explicitID != nil {
			err = pool.QueryRow(ctx, `insert into hr_requests(id,employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
				values ($1::bigint,$2::bigint,'late',$3,'2026-12-29'::date,'2026-12-29'::date,'',$4::jsonb,null,$5::timestamptz) returning id::text`,
				*explicitID, emp, title, steps, at).Scan(&id)
		} else {
			err = pool.QueryRow(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
				values ($1::bigint,'late',$2,'2026-12-29'::date,'2026-12-29'::date,'',$3::jsonb,null,$4::timestamptz) returning id::text`,
				emp, title, steps, at).Scan(&id)
		}
		if err != nil {
			t.Fatal(err)
		}
		return wbTestReq{id: id, status: "", at: at, steps: steps}
	}
	t.Cleanup(func() {
		for _, ct := range []string{ctA, ctB} {
			_, _ = pool.Exec(context.Background(), `delete from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct)
			_, _ = pool.Exec(context.Background(), `delete from hr_employees where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from hr_org_units where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from users where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from companies where id=$1::uuid`, ct)
		}
	})

	var pending, approved, rejected, unknown, all []wbTestReq
	const pendingAt = "2026-12-20T01:00:00Z"
	for i := 0; i < 31; i++ {
		var idp *int64
		steps := `[{"state":"active","name":"Bí mật","note":"Ghi chú nội bộ"}]`
		if i%3 == 0 {
			v := nextID
			nextID++
			idp = &v
			steps = `[{"state":"waiting","by":"zz_secret"}]`
		}
		r := mkReq(empID, fmt.Sprintf("Pending %02d", i), steps, pendingAt, idp)
		r.status = "pending"
		pending = append(pending, r)
		all = append(all, r)
	}
	for i := 0; i < 8; i++ {
		at := "2026-12-21T01:00:00Z"
		if i%2 == 1 {
			at = "2026-12-21T02:00:00Z"
		}
		r := mkReq(empID, fmt.Sprintf("Approved %02d", i), `[{"state":"done","name":"Kín"}]`, at, nil)
		r.status = "approved"
		approved = append(approved, r)
		all = append(all, r)
	}
	for i := 0; i < 7; i++ {
		r := mkReq(empID, fmt.Sprintf("Rejected %02d", i), `[{"state":"active"},{"state":"rejected","note":"Kín"}]`, "2026-12-22T02:00:00Z", nil)
		r.status = "rejected"
		rejected = append(rejected, r)
		all = append(all, r)
	}
	badSteps := []string{
		`[{"state":"bogus","name":"Bí mật"}]`,
		`["x"]`,
		`[{"name":"chỉ tên","note":"Ghi chú nội bộ"}]`,
		`[{"state":"active"},{"state":"bogus"}]`,
		`[{"state":"rejected"},{"state":"bogus"}]`,
		`[{"state":1}]`,
	}
	for i, steps := range badSteps {
		r := mkReq(empID, fmt.Sprintf("Unknown %02d", i), steps, "2026-12-23T03:00:00Z", nil)
		r.status = "unknown"
		unknown = append(unknown, r)
		all = append(all, r)
	}
	// Other owner and tenant records must never leak into these lists.
	_ = mkReq(empOtherID, "Other owner", `[{"state":"active"}]`, "2026-12-24T01:00:00Z", nil)
	_ = mkReq(empBID, "Other tenant", `[{"state":"active"}]`, "2026-12-24T01:00:00Z", nil)
	wbTestSortRequests(pending)
	wbTestSortRequests(approved)
	wbTestSortRequests(rejected)
	wbTestSortRequests(unknown)
	wbTestSortRequests(all)

	svc := New(Deps{DB: db, Access: legacyAccess{perms: "hr"}})
	ctxEmp, aEmp := wbHRCtx(uEmp, uname("emp"), ctA)
	fetchAll := func(status string, limit int) []*omap.Map {
		t.Helper()
		var out []*omap.Map
		afterAt, afterID := "", ""
		for pageNo := 0; pageNo < 100; pageNo++ {
			page, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{
				Limit: limit, Status: status, AfterCreatedAt: afterAt, AfterID: afterID,
			})
			if err != nil {
				t.Fatalf("fetch %s page %d: %v", status, pageNo, err)
			}
			out = append(out, page.Rows...)
			if page.Coverage != "truncated" {
				return out
			}
			if len(page.Rows) != limit {
				t.Fatalf("fetch %s: truncated nhưng %d dòng (limit %d)", status, len(page.Rows), limit)
			}
			last := page.Rows[len(page.Rows)-1]
			afterAt, afterID = jsval.AsString(last.Val("createdAt")), jsval.AsString(last.Val("id"))
		}
		t.Fatalf("fetch %s quá nhiều trang", status)
		return nil
	}

	// Filter phải áp trước limit: pending có 31 dòng, page 25 + page 6.
	p1, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 25, Status: "pending"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p1.Rows) != 25 || p1.Coverage != "truncated" {
		t.Fatalf("pending page1: len=%d coverage=%s", len(p1.Rows), p1.Coverage)
	}
	last := p1.Rows[len(p1.Rows)-1]
	p2, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{
		Limit: 25, Status: "pending", AfterCreatedAt: jsval.AsString(last.Val("createdAt")), AfterID: jsval.AsString(last.Val("id")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(p2.Rows) != 6 || p2.Coverage != "complete" {
		t.Fatalf("pending page2: len=%d coverage=%s", len(p2.Rows), p2.Coverage)
	}

	for _, tc := range []struct {
		status   string
		expected []wbTestReq
	}{
		{"pending", pending},
		{"approved", approved},
		{"rejected", rejected},
		{"unknown", unknown},
		{"all", all},
		{"", all},
	} {
		got := fetchAll(tc.status, 5)
		wantIDs := wbTestExpectedIDs(tc.expected)
		gotIDs := wbTestIDsFromItems(got)
		if strings.Join(gotIDs, ",") != strings.Join(wantIDs, ",") {
			t.Fatalf("filter %q ids sai:\n got %v\nwant %v", tc.status, gotIDs, wantIDs)
		}
		for _, item := range got {
			if tc.status != "all" && tc.status != "" && jsval.AsString(item.Val("status")) != tc.status {
				t.Fatalf("filter %q trả item status=%v id=%v", tc.status, item.Val("status"), item.Val("id"))
			}
			if tc.status == "unknown" {
				if item.Val("progressState") != "unavailable" || len(jsval.AsArray(item.Val("steps"))) != 0 {
					t.Fatalf("unknown item sai: %v", item)
				}
				raw, _ := omap.MarshalString(item)
				if strings.Contains(raw, "Bí mật") || strings.Contains(raw, "Ghi chú nội bộ") || strings.Contains(raw, "chỉ tên") {
					t.Fatalf("unknown lộ nội dung bước: %s", raw)
				}
			} else if tc.status != "all" && tc.status != "" {
				if item.Val("progressState") != "available" {
					t.Fatalf("%s item progress=%v", tc.status, item.Val("progressState"))
				}
			}
		}
	}
	// All >25: 25 + 25 + 2, có bản ghi steps lỗi trong all nhưng không làm mất list.
	allPages := fetchAll("all", 25)
	if len(allPages) != len(all) {
		t.Fatalf("all có %d, muốn %d", len(allPages), len(all))
	}
	if strings.Join(wbTestIDsFromItems(allPages), ",") != strings.Join(wbTestExpectedIDs(all), ",") {
		t.Fatalf("all order sai")
	}
	// Filter unknown không trộn pending/approved/rejected, unknown list vẫn có mặt cả 6 bản ghi.
	if unknownItems := fetchAll("unknown", 100); len(unknownItems) != len(badSteps) {
		t.Fatalf("unknown count=%d, muốn %d", len(unknownItems), len(badSteps))
	}

	// Detail: cùng DTO list; ID lớn dạng chuỗi; step lỗi trả unknown; chéo chủ/tenant 404.
	bigID := pending[0].id
	listAll := fetchAll("all", 100)
	var listBig, listUnknown *omap.Map
	for _, item := range listAll {
		if jsval.AsString(item.Val("id")) == bigID {
			listBig = item
		}
		if jsval.AsString(item.Val("id")) == unknown[0].id {
			listUnknown = item
		}
	}
	if listBig == nil || listUnknown == nil {
		t.Fatal("thiếu item all để so detail")
	}
	detailBig, err := svc.WorkbenchRequestDetail(ctxEmp, aEmp, bigID)
	if err != nil {
		t.Fatal(err)
	}
	if detailBig.Val("id") != bigID || detailBig.Val("status") != "pending" || detailBig.Val("progressState") != "available" ||
		detailBig.Val("requesterName") != "Emp" {
		t.Fatalf("detail big sai: %v", detailBig)
	}
	if listBig.Has("requesterName") {
		t.Fatalf("list không được có requesterName: %v", listBig)
	}
	detailBase := detailBig.Clone()
	detailBase.Delete("requesterName")
	detailBase.Delete("steps")
	listBase := listBig.Clone()
	listBase.Delete("steps")
	detailBaseRaw, _ := omap.MarshalString(detailBase)
	listBaseRaw, _ := omap.MarshalString(listBase)
	if detailBaseRaw != listBaseRaw {
		t.Fatalf("detail khác DTO list ngoài phần additive:\n detail=%s\n list=%s", detailBaseRaw, listBaseRaw)
	}
	for _, st := range jsval.AsArray(listBig.Val("steps")) {
		if strings.Join(jsval.AsMap(st).Keys(), ",") != "order,state" {
			t.Fatalf("list lộ field bước: %v", st)
		}
	}
	for _, secret := range []string{"Bí mật", "Ghi chú nội bộ", "zz_secret", "assigneeName", "assigneeRole", "handledBy", "handledAt", "requesterName", "note"} {
		listRaw, _ := omap.MarshalString(listBig)
		if strings.Contains(listRaw, secret) {
			t.Fatalf("list lộ %q: %s", secret, listRaw)
		}
	}
	detailUnknown, err := svc.WorkbenchRequestDetail(ctxEmp, aEmp, unknown[0].id)
	if err != nil {
		t.Fatal(err)
	}
	unknownRaw, _ := omap.MarshalString(detailUnknown)
	if detailUnknown.Val("requesterName") != "Emp" || detailUnknown.Val("status") != "unknown" ||
		detailUnknown.Val("progressState") != "unavailable" || len(jsval.AsArray(detailUnknown.Val("steps"))) != 0 {
		t.Fatalf("detail unknown sai: %s", unknownRaw)
	}
	if listUnknown.Has("requesterName") {
		t.Fatalf("list unknown không được có requesterName: %v", listUnknown)
	}
	if strings.Contains(unknownRaw, "Bí mật") || strings.Contains(unknownRaw, "Ghi chú nội bộ") {
		t.Fatalf("detail unknown lộ nội dung: %s", unknownRaw)
	}

	ctxOther, aOther := wbHRCtx(uOther, uname("other"), ctA)
	ctxB, aB := wbHRCtx(uB, uname("b"), ctB)
	for name, fn := range map[string]func() (*omap.Map, error){
		"other owner":  func() (*omap.Map, error) { return svc.WorkbenchRequestDetail(ctxOther, aOther, bigID) },
		"other tenant": func() (*omap.Map, error) { return svc.WorkbenchRequestDetail(ctxB, aB, bigID) },
	} {
		if _, err := fn(); wbHRStatus(err) != 404 || wbHRCodeOf(err) != "NOT_FOUND" {
			t.Fatalf("detail %s phải 404 NOT_FOUND: %v (%d/%s)", name, err, wbHRStatus(err), wbHRCodeOf(err))
		}
	}
	if _, err := svc.WorkbenchRequestDetail(ctxEmp, aEmp, "999999999999999999"); wbHRStatus(err) != 404 || wbHRCodeOf(err) != "NOT_FOUND" {
		t.Fatalf("detail không tồn tại phải 404: %v", err)
	}
	for _, bad := range []string{"0", "01", "-1", "1.0", "9223372036854775808", "abc"} {
		if _, err := svc.WorkbenchRequestDetail(ctxEmp, aEmp, bad); wbHRStatus(err) != 400 {
			t.Errorf("detail id %q phải 400: %v", bad, err)
		}
	}
	// Thiếu quyền HR và thiếu hồ sơ.
	svcNoHR := New(Deps{DB: db, Access: legacyAccess{perms: ""}})
	ctxNoHR, aNoHR := wbHRCtx(uNoHR, uname("nohr"), ctA)
	if _, err := svcNoHR.WorkbenchRequests(ctxNoHR, aNoHR, contracts.WorkbenchQuery{Limit: 5}); wbHRStatus(err) != 403 {
		t.Fatalf("noHR list phải 403: %v", err)
	}
	if _, err := svcNoHR.WorkbenchRequestDetail(ctxNoHR, aNoHR, bigID); wbHRStatus(err) != 403 {
		t.Fatalf("noHR detail phải 403: %v", err)
	}
	ctxNoProf, aNoProf := wbHRCtx(uNoProfile, uname("noprof"), ctA)
	aNoProf.R = "admin"
	if _, err := svc.WorkbenchRequests(ctxNoProf, aNoProf, contracts.WorkbenchQuery{Limit: 5}); wbHRStatus(err) != 409 || wbHRCodeOf(err) != "HR_PROFILE_REQUIRED" {
		t.Fatalf("no profile list phải 409 HR_PROFILE_REQUIRED: %v", err)
	}
	if _, err := svc.WorkbenchRequestDetail(ctxNoProf, aNoProf, bigID); wbHRStatus(err) != 409 || wbHRCodeOf(err) != "HR_PROFILE_REQUIRED" {
		t.Fatalf("no profile detail phải 409 HR_PROFILE_REQUIRED: %v", err)
	}
	if _, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 5, Status: "bogus"}); wbHRStatus(err) != 400 {
		t.Fatalf("status lạ phải 400: %v", err)
	}
}

func TestWorkbenchHRRequestDetailApprovalFieldsAndRequester(t *testing.T) {
	db, pool := wbHRPool(t)
	ctx := context.Background()
	tag := strings.ReplaceAll(wbHRNewUUID(t), "-", "")[:10]
	var ct, uid string
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
		"ZZ WB DETAIL "+tag, "zz-wbdetail-"+tag).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,'zz','ZZ','dept')`, ct); err != nil {
		t.Fatal(err)
	}
	uname := "zz_wbdetail_" + tag
	if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
		values ($1,'x','staff',$2::uuid,'banlamviec,hr',$1) returning id::text`, uname, ct).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	empID := wbHRCreateProfile(t, pool, ct, "ZZ_WBD_"+tag, "Nguyễn Văn Chủ Đơn", "zz", uid, "employee")
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct)
		_, _ = pool.Exec(context.Background(), `delete from hr_employees where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from hr_org_units where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from users where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from companies where id=$1::uuid`, ct)
	})
	steps := `[
		{"name":"Trần Văn Dự Kiến","role":"Quản lý trực tiếp","empId":987654,"state":"done","by":"nguoiduyet_that","time":"29/12/2026 · 08:00","note":"Đồng ý <script>alert(1)</script>","secret":"hidden"},
		{"name":"Phòng Nhân sự","role":"Nhân sự (HR)","state":"active","by":"zz_wait","time":"30/12/2026 · 09:00","note":"Không lộ bước chờ"},
		{"name":"Trưởng phòng A","role":"Quản lý","empId":111,"state":"rejected","by":"truongphong","time":"31/02/2026 · 10:00","note":{"bad":"object"}}
	]`
	reqID := wbHRCreateRequest(t, pool, empID, "Đơn chi tiết", steps, "2026-12-29T03:00:00Z")

	svc := New(Deps{DB: db, Access: legacyAccess{perms: "hr"}})
	ctxEmp, aEmp := wbHRCtx(uid, uname, ct)
	detail, err := svc.WorkbenchRequestDetail(ctxEmp, aEmp, reqID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Val("requesterName") != "Nguyễn Văn Chủ Đơn" || detail.Val("status") != "rejected" ||
		detail.Val("progressState") != "available" {
		t.Fatalf("detail nền sai: %v", detail)
	}
	dsteps := jsval.AsArray(detail.Val("steps"))
	if len(dsteps) != 3 {
		t.Fatalf("detail steps=%d", len(dsteps))
	}
	wantKeys := []string{
		"order,state,assigneeName,assigneeRole,handledBy,handledAt,note",
		"order,state,assigneeName,assigneeRole",
		"order,state,assigneeName,assigneeRole,handledBy",
	}
	for i, want := range wantKeys {
		if got := strings.Join(jsval.AsMap(dsteps[i]).Keys(), ","); got != want {
			t.Errorf("detail step %d keys=%q muốn %q", i, got, want)
		}
	}
	s0 := jsval.AsMap(dsteps[0])
	if s0.Val("assigneeName") != "Trần Văn Dự Kiến" || s0.Val("assigneeRole") != "Quản lý trực tiếp" ||
		s0.Val("handledBy") != "nguoiduyet_that" || s0.Val("handledAt") != "29/12/2026 · 08:00" ||
		s0.Val("note") != "Đồng ý <script>alert(1)</script>" {
		t.Errorf("step done sai: %v", s0)
	}
	s1 := jsval.AsMap(dsteps[1])
	if s1.Val("state") != "active" || s1.Val("assigneeName") != "Phòng Nhân sự" || s1.Val("assigneeRole") != "Nhân sự (HR)" ||
		s1.Has("handledBy") || s1.Has("handledAt") || s1.Has("note") {
		t.Errorf("step active lộ xử lý/ghi chú: %v", s1)
	}
	s2 := jsval.AsMap(dsteps[2])
	if s2.Val("state") != "rejected" || s2.Val("handledBy") != "truongphong" || s2.Has("handledAt") || s2.Has("note") {
		t.Errorf("step rejected time sai/note object phải ẩn: %v", s2)
	}
	detailRaw, _ := omap.MarshalString(detail)
	for _, forbidden := range []string{"987654", "hidden", `"empId"`, `"secret"`, `"name"`, `"role"`, `"by"`, `"time"`, "Không lộ bước chờ", "zz_wait"} {
		if strings.Contains(detailRaw, forbidden) {
			t.Errorf("detail lộ/giữ dữ liệu cấm %q: %s", forbidden, detailRaw)
		}
	}
	if strings.Contains(detailRaw, `"note":""`) || strings.Contains(detailRaw, "object") {
		t.Errorf("detail có note giả/object: %s", detailRaw)
	}

	// List cùng nguồn chỉ có order/state, không requesterName/tên/vai trò/người xử lý/ghi chú.
	list, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Rows) != 1 || list.Rows[0].Val("status") != "rejected" {
		t.Fatalf("list sai: %+v", list.Rows)
	}
	listRaw, _ := omap.MarshalString(list.Rows[0])
	for _, forbidden := range []string{
		"requesterName", "Nguyễn Văn Chủ Đơn", "assigneeName", "assigneeRole", "handledBy", "handledAt",
		"Trần Văn Dự Kiến", "Quản lý trực tiếp", "nguoiduyet_that", "29/12/2026", "Đồng ý", "Phòng Nhân sự",
		"Nhân sự (HR)", "Không lộ bước chờ", "zz_wait", "Trưởng phòng A", "truongphong", "<script>", "note",
	} {
		if strings.Contains(listRaw, forbidden) {
			t.Errorf("list lộ %q: %s", forbidden, listRaw)
		}
	}
	for _, st := range jsval.AsArray(list.Rows[0].Val("steps")) {
		if got := strings.Join(jsval.AsMap(st).Keys(), ","); got != "order,state" {
			t.Errorf("list step keys=%q muốn order,state", got)
		}
	}

	// Không xác định được requesterName (rỗng/khoảng trắng) thì bỏ khoá, không bịa tên.
	if _, err := pool.Exec(ctx, `update hr_employees set full_name='   ' where id=$1::bigint`, empID); err != nil {
		t.Fatal(err)
	}
	noName, err := svc.WorkbenchRequestDetail(ctxEmp, aEmp, reqID)
	if err != nil {
		t.Fatal(err)
	}
	if noName.Has("requesterName") {
		t.Fatalf("requesterName rỗng phải bỏ khoá: %v", noName)
	}
}

func TestWorkbenchHRFilterLargeMalformedAndContinuation(t *testing.T) {
	db, pool := wbHRPool(t)
	ctx := context.Background()
	tag := strings.ReplaceAll(wbHRNewUUID(t), "-", "")[:10]
	var ct, uid string
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
		"ZZ WB LARGE "+tag, "zz-wblarge-"+tag).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,'zz','ZZ','dept')`, ct); err != nil {
		t.Fatal(err)
	}
	uname := "zz_wblarge_" + tag
	if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
		values ($1,'x','staff',$2::uuid,'banlamviec,hr',$1) returning id::text`, uname, ct).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	empID := wbHRCreateProfile(t, pool, ct, "ZZ_WBL_"+tag, "Emp large", "zz", uid, "employee")
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct)
		_, _ = pool.Exec(context.Background(), `delete from hr_employees where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from hr_org_units where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from users where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from companies where id=$1::uuid`, ct)
	})

	// 600 bản ghi malformed mới hơn nằm trước dữ liệu hợp lệ: filter pending không được quét/cắt sai.
	if _, err := pool.Exec(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		select $1::bigint,'late','Malformed '||g,'2026-12-29'::date,'2026-12-29'::date,'',
		       '[{"state":"bogus","name":"Bí mật","note":"Ghi chú nội bộ"}]'::jsonb,null,
		       timestamptz '2026-12-25 00:00:00+00' + (g || ' seconds')::interval
		from generate_series(1, 600) g`, empID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		select $1::bigint,'late','Pending '||g,'2026-12-29'::date,'2026-12-29'::date,'',
		       '[{"state":"active","name":"Bí mật"}]'::jsonb,null,
		       timestamptz '2026-12-20 00:00:00+00' + (g || ' seconds')::interval
		from generate_series(1, 35) g`, empID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		select $1::bigint,'late','Approved '||g,'2026-12-29'::date,'2026-12-29'::date,'',
		       '[{"state":"done"}]'::jsonb,null,
		       timestamptz '2026-12-21 00:00:00+00' + (g || ' seconds')::interval
		from generate_series(1, 10) g`, empID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		select $1::bigint,'late','Rejected '||g,'2026-12-29'::date,'2026-12-29'::date,'',
		       '[{"state":"rejected"}]'::jsonb,null,
		       timestamptz '2026-12-22 00:00:00+00' + (g || ' seconds')::interval
		from generate_series(1, 5) g`, empID); err != nil {
		t.Fatal(err)
	}
	var statusCounts []struct {
		status string
		n      int
	}
	rows, err := pool.Query(ctx, `select workbench_status, count(*) from hr_requests where employee_id=$1::bigint group by 1 order by 1`, empID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			t.Fatal(err)
		}
		statusCounts = append(statusCounts, struct {
			status string
			n      int
		}{s, n})
	}
	rows.Close()
	wantCounts := map[string]int{"approved": 10, "pending": 35, "rejected": 5, "unknown": 600}
	if len(statusCounts) != len(wantCounts) {
		t.Fatalf("status counts DB=%v", statusCounts)
	}
	for _, sc := range statusCounts {
		if wantCounts[sc.status] != sc.n {
			t.Fatalf("DB status %s=%d muốn %d (%v)", sc.status, sc.n, wantCounts[sc.status], statusCounts)
		}
	}

	svc := New(Deps{DB: db, Access: legacyAccess{perms: "hr"}})
	ctxEmp, aEmp := wbHRCtx(uid, uname, ct)
	// pending limit 25: 25 dòng hợp lệ dù 600 malformed mới hơn đứng trước; trang 2 còn 10.
	p1, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 25, Status: "pending"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p1.Rows) != 25 || p1.Coverage != "truncated" {
		t.Fatalf("pending page1: len=%d coverage=%s", len(p1.Rows), p1.Coverage)
	}
	for _, it := range p1.Rows {
		if it.Val("status") != "pending" || it.Val("progressState") != "available" {
			t.Fatalf("pending item sai: %v", it)
		}
	}
	last := p1.Rows[len(p1.Rows)-1]
	p2, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 25, Status: "pending",
		AfterCreatedAt: jsval.AsString(last.Val("createdAt")), AfterID: jsval.AsString(last.Val("id"))})
	if err != nil {
		t.Fatal(err)
	}
	if len(p2.Rows) != 10 || p2.Coverage != "complete" {
		t.Fatalf("pending page2: len=%d coverage=%s", len(p2.Rows), p2.Coverage)
	}
	seen := map[string]bool{}
	for _, list := range [][]*omap.Map{p1.Rows, p2.Rows} {
		for _, it := range list {
			id := jsval.AsString(it.Val("id"))
			if seen[id] {
				t.Fatalf("pending trùng id %s", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != 35 {
		t.Fatalf("pending tổng=%d muốn 35", len(seen))
	}

	// unknown: 600 dòng, page limit 100 qua 6 trang, không mất/nhân bản, không lộ nội dung.
	seen = map[string]bool{}
	afterAt, afterID := "", ""
	pages := 0
	for {
		page, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 100, Status: "unknown", AfterCreatedAt: afterAt, AfterID: afterID})
		if err != nil {
			t.Fatal(err)
		}
		pages++
		for _, it := range page.Rows {
			id := jsval.AsString(it.Val("id"))
			if seen[id] {
				t.Fatalf("unknown trùng id %s", id)
			}
			seen[id] = true
			if it.Val("status") != "unknown" || it.Val("progressState") != "unavailable" || len(jsval.AsArray(it.Val("steps"))) != 0 {
				t.Fatalf("unknown item sai: %v", it)
			}
			raw, _ := omap.MarshalString(it)
			if strings.Contains(raw, "Bí mật") || strings.Contains(raw, "Ghi chú nội bộ") {
				t.Fatalf("unknown lộ nội dung: %s", raw)
			}
		}
		if page.Coverage != "truncated" {
			break
		}
		if len(page.Rows) != 100 {
			t.Fatalf("truncated nhưng %d dòng", len(page.Rows))
		}
		last := page.Rows[len(page.Rows)-1]
		afterAt, afterID = jsval.AsString(last.Val("createdAt")), jsval.AsString(last.Val("id"))
		if pages > 10 {
			t.Fatal("unknown quá nhiều trang")
		}
	}
	if pages != 6 || len(seen) != 600 {
		t.Fatalf("unknown pages=%d total=%d muốn 6/600", pages, len(seen))
	}
	for status, want := range map[string]int{"approved": 10, "rejected": 5} {
		page, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 100, Status: status})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Rows) != want || page.Coverage != "complete" {
			t.Fatalf("%s len=%d coverage=%s muốn %d/complete", status, len(page.Rows), page.Coverage, want)
		}
		for _, it := range page.Rows {
			if it.Val("status") != status {
				t.Fatalf("%s item status=%v", status, it.Val("status"))
			}
		}
	}
}
