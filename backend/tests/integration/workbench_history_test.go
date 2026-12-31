package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
)

func wbHistItems(t *testing.T, res map[string]any, raw string) []map[string]any {
	t.Helper()
	arr, ok := res["items"].([]any)
	if !ok {
		t.Fatalf("items không phải mảng: %s", raw)
	}
	out := make([]map[string]any, len(arr))
	for i, x := range arr {
		m, ok := x.(map[string]any)
		if !ok {
			t.Fatalf("item %d sai: %v", i, x)
		}
		out[i] = m
	}
	return out
}

func wbHistPage(t *testing.T, srv *server.Server, tok, query string, want int) ([]map[string]any, string, string) {
	t.Helper()
	st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests"+query, tok, "")
	if st != want {
		t.Fatalf("GET %s: %d (muốn %d) %s", query, st, want, raw)
	}
	if want != 200 {
		return nil, "", raw
	}
	res := hrTestResult(t, out, raw)
	next, _ := res["nextCursor"].(string)
	return wbHistItems(t, res, raw), next, raw
}

func TestWorkbenchHRDetailApprovalFieldsHTTP(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(dbURL) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: dbURL, StaticDir: dir, VendorDir: dir, AppVer: "wb-detail"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := strings.ToLower(wbUUID(t)[:8])
	var ct, uOwner, uOther, empID string
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
		"ZZ WB DETAIL HTTP "+tag, "zz-wbdhttp-"+tag).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,'zz','ZZ','dept')`, ct); err != nil {
		t.Fatal(err)
	}
	mkUser := func(key string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
			values ($1,'x','staff',$2::uuid,'banlamviec,hr',$1) returning id::text`, "zz_wbdhttp_"+tag+"_"+key, ct).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	uOwner, uOther = mkUser("owner"), mkUser("other")
	if err := pool.QueryRow(ctx, `insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role)
		values ($1::uuid,$2,'Nguyễn Văn Chủ Đơn','zz','2026-01-01',$3::uuid,'employee') returning id::text`,
		ct, "ZZ_WBDH_OWN_"+tag, uOwner).Scan(&empID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role)
		values ($1::uuid,$2,'Người Khác','zz','2026-01-01',$3::uuid,'employee')`, ct, "ZZ_WBDH_OTH_"+tag, uOther); err != nil {
		t.Fatal(err)
	}
	steps := `[
		{"name":"Trần Văn Dự Kiến","role":"Quản lý trực tiếp","empId":987654,"state":"done","by":"nguoiduyet_that","time":"29/12/2026 · 08:00","note":"Đồng ý <script>alert(1)</script>","secret":"hidden"},
		{"name":"Phòng Nhân sự","role":"Nhân sự (HR)","state":"active","by":"zz_wait","time":"30/12/2026 · 09:00","note":"Không lộ bước chờ"},
		{"name":"Trưởng phòng A","role":"Quản lý","state":"rejected","by":"truongphong","time":"31/02/2026 · 10:00","note":{"bad":"object"}}
	]`
	var reqID string
	if err := pool.QueryRow(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		values ($1::bigint,'late',$2,'2026-12-29'::date,'2026-12-29'::date,'',$3::jsonb,$4::uuid,now()) returning id::text`,
		empID, "Đơn chi tiết HTTP "+tag, steps, uOwner).Scan(&reqID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct)
		_, _ = pool.Exec(context.Background(), `delete from hr_employees where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from hr_org_units where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from users where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(context.Background(), `delete from companies where id=$1::uuid`, ct)
	})
	d.Sessions.Set(wbSessions{
		"owner": {UID: uOwner, U: "zz_wbdhttp_" + tag + "_owner", R: "staff", CT: ct},
		"other": {UID: uOther, U: "zz_wbdhttp_" + tag + "_other", R: "staff", CT: ct},
	})

	st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+reqID, "owner", "")
	if st != 200 {
		t.Fatalf("detail HTTP: %d %s", st, raw)
	}
	detail := hrTestResult(t, out, raw)
	if detail["requesterName"] != "Nguyễn Văn Chủ Đơn" || detail["status"] != "rejected" || detail["progressState"] != "available" {
		t.Fatalf("detail HTTP sai: %s", raw)
	}
	dSteps := detail["steps"].([]any)
	if len(dSteps) != 3 {
		t.Fatalf("detail steps=%d: %s", len(dSteps), raw)
	}
	s0 := dSteps[0].(map[string]any)
	if s0["assigneeName"] != "Trần Văn Dự Kiến" || s0["assigneeRole"] != "Quản lý trực tiếp" ||
		s0["handledBy"] != "nguoiduyet_that" || s0["handledAt"] != "29/12/2026 · 08:00" ||
		s0["note"] != "Đồng ý <script>alert(1)</script>" {
		t.Fatalf("step done HTTP sai: %v", s0)
	}
	s1 := dSteps[1].(map[string]any)
	if s1["assigneeName"] != "Phòng Nhân sự" || s1["assigneeRole"] != "Nhân sự (HR)" {
		t.Fatalf("step active thiếu người dự kiến: %v", s1)
	}
	for _, k := range []string{"handledBy", "handledAt", "note"} {
		if _, ok := s1[k]; ok {
			t.Fatalf("step active lộ %s: %v", k, s1)
		}
	}
	s2 := dSteps[2].(map[string]any)
	if s2["handledBy"] != "truongphong" {
		t.Fatalf("step rejected thiếu handledBy: %v", s2)
	}
	if _, ok := s2["handledAt"]; ok {
		t.Fatalf("time sai phải ẩn: %v", s2)
	}
	if _, ok := s2["note"]; ok {
		t.Fatalf("note object phải ẩn: %v", s2)
	}
	for _, forbidden := range []string{"987654", "hidden", `"empId"`, `"secret"`, `"name"`, `"role"`, `"by"`, `"time"`, "Không lộ bước chờ", "zz_wait"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("detail HTTP lộ %q: %s", forbidden, raw)
		}
	}
	// List/overview không được lộ trường chi tiết.
	for _, path := range []string{"/api/v1/workbench/hr/requests?limit=10", "/api/v1/workbench/overview"} {
		st, out, raw = hrTestDo(t, srv, "GET", path, "owner", "")
		if st != 200 {
			t.Fatalf("%s: %d %s", path, st, raw)
		}
		for _, forbidden := range []string{
			"requesterName", "Nguyễn Văn Chủ Đơn", "assigneeName", "assigneeRole", "handledBy", "handledAt",
			"Trần Văn Dự Kiến", "nguoiduyet_that", "29/12/2026", "Đồng ý", "Phòng Nhân sự", "Không lộ bước chờ",
			"<script>", `"note"`, `"name"`, `"role"`, `"by"`, `"time"`,
		} {
			if strings.Contains(raw, forbidden) {
				t.Fatalf("%s lộ %q: %s", path, forbidden, raw)
			}
		}
	}
	// Cross-user vẫn 404, không tiết lộ chi tiết.
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+reqID, "other", "")
	if st != 404 || hrTestErrCode(out) != "NOT_FOUND" || strings.Contains(raw, "Nguyễn Văn Chủ Đơn") || strings.Contains(raw, "nguoiduyet_that") {
		t.Fatalf("cross-user detail phải 404 kín: %d %s", st, raw)
	}
}

func TestWorkbenchHRHistoryFilterDetailSecurity(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(dbURL) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	cfg := &config.Config{DatabaseURL: dbURL, StaticDir: dir, VendorDir: dir, AppVer: "wb-hist"}
	srv := server.New(&server.Deps{Cfg: cfg})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := strings.ToLower(wbUUID(t)[:8])
	mkCompany := func(s string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
			"ZZ WB HIST "+s+" "+tag, "zz-wbhist-"+s+"-"+tag).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctA, ctB := mkCompany("a"), mkCompany("b")
	if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind)
		values ($1::uuid,'zz','ZZ','dept'),($2::uuid,'zz','ZZ','dept')`, ctA, ctB); err != nil {
		t.Fatal(err)
	}
	mkUser := func(ct, key, role, perms string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
			values ($1,'x',$2,$3::uuid,$4,$1) returning id::text`, "zz_wbhist_"+tag+"_"+key, role, ct, perms).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	mkProfile := func(ct, key, uid string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role)
			values ($1::uuid,$2,$3,'zz','2026-01-01',$4::uuid,'employee') returning id::text`,
			ct, "ZZ_WBHF_"+strings.ToUpper(key)+"_"+tag, "Emp "+key, uid).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	uEmp := mkUser(ctA, "emp", "staff", "banlamviec,hr")
	uOther := mkUser(ctA, "other", "staff", "banlamviec,hr")
	uNoHR := mkUser(ctA, "nohr", "staff", "banlamviec")
	uNoWb := mkUser(ctA, "nowb", "staff", "hr")
	uNoProf := mkUser(ctA, "noprof", "admin", "banlamviec,hr")
	uB := mkUser(ctB, "b", "staff", "banlamviec,hr")
	empID := mkProfile(ctA, "emp", uEmp)
	empOther := mkProfile(ctA, "other", uOther)
	_ = mkProfile(ctA, "nohr", uNoHR)
	_ = mkProfile(ctA, "nowb", uNoWb)
	empB := mkProfile(ctB, "b", uB)

	t.Cleanup(func() {
		for _, ct := range []string{ctA, ctB} {
			_, _ = pool.Exec(context.Background(), `delete from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct)
			_, _ = pool.Exec(context.Background(), `delete from hr_employees where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from hr_org_units where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from audit_logs where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from users where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from companies where id=$1::uuid`, ct)
		}
	})

	inBase := int64(9007199254745000) + (int64(len(tag)+3) * 104729)
	nextID := inBase
	mkReq := func(emp, title, steps, createdAt string, explicitID *int64) (string, string) {
		t.Helper()
		var id, when string
		var err error
		if explicitID != nil {
			err = pool.QueryRow(ctx, `insert into hr_requests(id,employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
				values ($1::bigint,$2::bigint,'late',$3,'2026-12-29'::date,'2026-12-29'::date,'',$4::jsonb,null,$5::timestamptz) returning id::text, to_char(created_at at time zone 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
				*explicitID, emp, title, steps, createdAt).Scan(&id, &when)
		} else {
			err = pool.QueryRow(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
				values ($1::bigint,'late',$2,'2026-12-29'::date,'2026-12-29'::date,'',$3::jsonb,null,$4::timestamptz) returning id::text, to_char(created_at at time zone 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
				emp, title, steps, createdAt).Scan(&id, &when)
		}
		if err != nil {
			t.Fatal(err)
		}
		return id, when
	}

	type rec struct {
		id, status, when string
	}
	var pending, approved, rejected, unknown, all []rec
	for i := 0; i < 30; i++ {
		var exp *int64
		if i < 5 {
			v := nextID
			nextID++
			exp = &v
		}
		id, when := mkReq(empID, fmt.Sprintf("Pending %02d", i), `[{"state":"active","name":"Người bí mật","note":"Ghi chú nội bộ","by":"zz_secret"}]`, "2026-12-20T01:00:00Z", exp)
		r := rec{id, "pending", when}
		pending, all = append(pending, r), append(all, r)
	}
	for i := 0; i < 5; i++ {
		id, when := mkReq(empID, fmt.Sprintf("Approved %02d", i), `[{"state":"done","name":"Kín"}]`, "2026-12-21T01:00:00Z", nil)
		r := rec{id, "approved", when}
		approved, all = append(approved, r), append(all, r)
	}
	for i := 0; i < 4; i++ {
		id, when := mkReq(empID, fmt.Sprintf("Rejected %02d", i), `[{"state":"active"},{"state":"rejected","note":"Kín"}]`, "2026-12-22T01:00:00Z", nil)
		r := rec{id, "rejected", when}
		rejected, all = append(rejected, r), append(all, r)
	}
	badSteps := []string{
		`[{"state":"bogus","name":"Người bí mật"}]`,
		`["x"]`,
		`[{"state":"active","name":"Người bí mật"},{"state":"bogus","note":"Ghi chú nội bộ"}]`,
		`[{"name":"chỉ tên","note":"Ghi chú nội bộ","by":"zz_secret"}]`,
	}
	for i, steps := range badSteps {
		id, when := mkReq(empID, fmt.Sprintf("Unknown %02d", i), steps, "2026-12-23T01:00:00Z", nil)
		r := rec{id, "unknown", when}
		unknown, all = append(unknown, r), append(all, r)
	}
	otherID, _ := mkReq(empOther, "Other owner", `[{"state":"active"}]`, "2026-12-24T01:00:00Z", nil)
	_, _ = mkReq(empB, "Other tenant", `[{"state":"active"}]`, "2026-12-24T02:00:00Z", nil)
	bigID := pending[0].id
	unknownID := unknown[0].id
	sortRecs := func(xs []rec) {
		// Ties created_at same; IDs desc. Parse int64 safely.
		for i := 0; i < len(xs); i++ {
			for j := i + 1; j < len(xs); j++ {
				ii, _ := strconv.ParseInt(xs[i].id, 10, 64)
				jj, _ := strconv.ParseInt(xs[j].id, 10, 64)
				if xs[j].when > xs[i].when || (xs[j].when == xs[i].when && jj > ii) {
					xs[i], xs[j] = xs[j], xs[i]
				}
			}
		}
	}
	sortRecs(pending)
	sortRecs(approved)
	sortRecs(rejected)
	sortRecs(unknown)
	sortRecs(all)
	idsOf := func(xs []rec) []string {
		out := make([]string, len(xs))
		for i, r := range xs {
			out[i] = r.id
		}
		return out
	}

	sessions := wbSessions{
		"emp":    {UID: uEmp, U: "zz_wbhist_" + tag + "_emp", R: "staff", CT: ctA},
		"other":  {UID: uOther, U: "zz_wbhist_" + tag + "_other", R: "staff", CT: ctA},
		"nohr":   {UID: uNoHR, U: "zz_wbhist_" + tag + "_nohr", R: "staff", CT: ctA},
		"nowb":   {UID: uNoWb, U: "zz_wbhist_" + tag + "_nowb", R: "staff", CT: ctA},
		"noprof": {UID: uNoProf, U: "zz_wbhist_" + tag + "_noprof", R: "admin", CT: ctA},
		"b":      {UID: uB, U: "zz_wbhist_" + tag + "_b", R: "staff", CT: ctB},
	}
	d.Sessions.Set(sessions)

	// 401/403/409 guards on both routes.
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests", "", ""); st != 401 || !strings.Contains(raw, `"code":"NOAUTH"`) {
		t.Fatalf("list thiếu phiên: %d %s", st, raw)
	}
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+bigID, "", ""); st != 401 || !strings.Contains(raw, `"code":"NOAUTH"`) {
		t.Fatalf("detail thiếu phiên: %d %s", st, raw)
	}
	for _, tok := range []string{"nohr", "nowb"} {
		for _, path := range []string{"/api/v1/workbench/hr/requests", "/api/v1/workbench/hr/requests/" + bigID} {
			st, _, raw := hrTestDo(t, srv, "GET", path, tok, "")
			if st != 403 || !strings.Contains(raw, `"code":"FORBIDDEN"`) {
				t.Fatalf("%s %s phải 403: %d %s", tok, path, st, raw)
			}
		}
	}
	for _, path := range []string{"/api/v1/workbench/hr/requests", "/api/v1/workbench/hr/requests/" + bigID} {
		st, _, raw := hrTestDo(t, srv, "GET", path, "noprof", "")
		if st != 409 || !strings.Contains(raw, `"code":"HR_PROFILE_REQUIRED"`) {
			t.Fatalf("noprof %s phải 409 HR_PROFILE_REQUIRED: %d %s", path, st, raw)
		}
	}

	// Filter + cursor >25: pending 30 => page 25 + page 5, chỉ đơn pending của mình.
	p1, curPending, raw := wbHistPage(t, srv, "emp", "?status=pending&limit=25", 200)
	if len(p1) != 25 || curPending == "" {
		t.Fatalf("pending page1: len=%d cur=%q raw=%s", len(p1), curPending, raw)
	}
	p2, curEnd, _ := wbHistPage(t, srv, "emp", "?status=pending&limit=25&cursor="+url.QueryEscape(curPending), 200)
	if len(p2) != 5 || curEnd != "" {
		t.Fatalf("pending page2: len=%d cur=%q", len(p2), curEnd)
	}
	allPending := append(p1, p2...)
	gotPending := make([]string, 0, len(allPending))
	for _, it := range allPending {
		if it["status"] != "pending" || it["progressState"] != "available" {
			t.Fatalf("pending item sai status/progress: %v", it)
		}
		gotPending = append(gotPending, it["id"].(string))
	}
	if strings.Join(gotPending, ",") != strings.Join(idsOf(pending), ",") {
		t.Fatalf("pending ids/order sai: got %v want %v", gotPending, idsOf(pending))
	}

	for status, expected := range map[string][]rec{
		"approved": approved, "rejected": rejected, "unknown": unknown,
	} {
		items, next, _ := wbHistPage(t, srv, "emp", "?status="+status+"&limit=100", 200)
		if next != "" || len(items) != len(expected) {
			t.Fatalf("%s: len=%d next=%q want=%d", status, len(items), next, len(expected))
		}
		gotIDs := make([]string, len(items))
		for i, it := range items {
			gotIDs[i] = it["id"].(string)
			if it["status"] != status {
				t.Fatalf("%s item status=%v", status, it["status"])
			}
			if status == "unknown" {
				if it["progressState"] != "unavailable" {
					t.Fatalf("unknown progress=%v", it["progressState"])
				}
				if arr, ok := it["steps"].([]any); !ok || len(arr) != 0 {
					t.Fatalf("unknown steps=%#v", it["steps"])
				}
			} else if it["progressState"] != "available" {
				t.Fatalf("%s progress=%v", status, it["progressState"])
			}
		}
		if strings.Join(gotIDs, ",") != strings.Join(idsOf(expected), ",") {
			t.Fatalf("%s ids/order sai: got %v want %v", status, gotIDs, idsOf(expected))
		}
	}

	// all (mặc định và tường minh) >25: 25 + 18, ties ID lớn; cursor dùng lại cho cả hai.
	defaultP1, curAll, raw := wbHistPage(t, srv, "emp", "?limit=25", 200)
	if len(defaultP1) != 25 || curAll == "" {
		t.Fatalf("all default page1: len=%d cur=%q raw=%s", len(defaultP1), curAll, raw)
	}
	allP1, curAllExplicit, _ := wbHistPage(t, srv, "emp", "?status=all&limit=25", 200)
	if len(allP1) != 25 || curAllExplicit == "" || allP1[0]["id"] != defaultP1[0]["id"] {
		t.Fatalf("status=all khác mặc định: len=%d cur=%q", len(allP1), curAllExplicit)
	}
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?limit=25&cursor="+url.QueryEscape(curAll), "emp", ""); st != 200 {
		t.Fatalf("cursor all mặc định dùng lại status=all: %d %s", st, raw)
	}
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?status=pending&limit=25&cursor="+url.QueryEscape(curAll), "emp", ""); st != 400 || !strings.Contains(raw, `"code":"INVALID_CURSOR"`) {
		t.Fatalf("cursor all dùng cho pending phải 400 INVALID_CURSOR: %d %s", st, raw)
	}
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?status=approved&limit=25&cursor="+url.QueryEscape(curPending), "emp", ""); st != 400 || !strings.Contains(raw, `"code":"INVALID_CURSOR"`) {
		t.Fatalf("cursor pending dùng cho approved phải 400 INVALID_CURSOR: %d %s", st, raw)
	}
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?limit=25&cursor="+url.QueryEscape(curPending), "emp", ""); st != 400 || !strings.Contains(raw, `"code":"INVALID_CURSOR"`) {
		t.Fatalf("cursor pending dùng cho all phải 400 INVALID_CURSOR: %d %s", st, raw)
	}
	// Cursor gắn actor và tenant.
	for _, tok := range []string{"other", "b"} {
		if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?status=pending&limit=25&cursor="+url.QueryEscape(curPending), tok, ""); st != 400 || !strings.Contains(raw, `"code":"INVALID_CURSOR"`) {
			t.Fatalf("cursor emp dùng cho %s phải 400 INVALID_CURSOR: %d %s", tok, st, raw)
		}
	}
	// Tamper cursor.
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?limit=25&cursor="+url.QueryEscape(curAll+"x"), "emp", ""); st != 400 || !strings.Contains(raw, `"code":"INVALID_CURSOR"`) {
		t.Fatalf("cursor sửa phải 400 INVALID_CURSOR: %d %s", st, raw)
	}
	// Đi hết all, đúng 43 đơn của emp, không lẫn owner khác/tenant khác và không lộ secret.
	var allItems []map[string]any
	cur := ""
	for pageNo := 0; pageNo < 20; pageNo++ {
		q := "?limit=10"
		if cur != "" {
			q += "&cursor=" + url.QueryEscape(cur)
		}
		items, next, raw := wbHistPage(t, srv, "emp", q, 200)
		for _, secret := range []string{
			"Người bí mật", "Ghi chú nội bộ", "zz_secret", `"name"`, `"role"`, `"by"`, `"note"`, `"time"`,
			"requesterName", "assigneeName", "assigneeRole", "handledBy", "handledAt",
		} {
			if strings.Contains(raw, secret) {
				t.Fatalf("response lộ dữ liệu list: %s", raw)
			}
		}
		allItems = append(allItems, items...)
		if next == "" {
			break
		}
		cur = next
	}
	gotAll := make([]string, len(allItems))
	for i, it := range allItems {
		gotAll[i] = it["id"].(string)
	}
	if strings.Join(gotAll, ",") != strings.Join(idsOf(all), ",") {
		t.Fatalf("all ids/order sai: got %v want %v", gotAll, idsOf(all))
	}

	// Status/query validation.
	for _, bad := range []string{"?status=", "?status=bogus", "?status=PENDING", "?status=pending&status=approved", "?x=1"} {
		st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests"+bad, "emp", "")
		if st != 400 || !strings.Contains(raw, `"code":"INVALID_INPUT"`) {
			t.Errorf("list %s phải 400 INVALID_INPUT: %d %s", bad, st, raw)
		}
	}

	// Detail: cùng DTO list; ID lớn giữ nguyên chuỗi; unknown không lỗi; chéo 404 không lộ.
	st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+bigID, "emp", "")
	if st != 200 {
		t.Fatalf("detail big: %d %s", st, raw)
	}
	detailBig := hrTestResult(t, out, raw)
	if detailBig["id"] != bigID || detailBig["status"] != "pending" || detailBig["progressState"] != "available" ||
		detailBig["requesterName"] != "Emp emp" {
		t.Fatalf("detail big sai: %s", raw)
	}
	var listBig map[string]any
	for _, it := range allItems {
		if it["id"] == bigID {
			listBig = it
		}
	}
	if listBig == nil {
		t.Fatalf("thiếu item list cho bigID")
	}
	if _, has := listBig["requesterName"]; has {
		t.Fatalf("list không được có requesterName: %v", listBig)
	}
	for _, k := range []string{"id", "type", "title", "from", "to", "leaveKind", "days", "hours", "reason", "status", "createdAt", "destination", "progressState"} {
		if !reflect.DeepEqual(detailBig[k], listBig[k]) {
			t.Fatalf("detail khác list ở %s: detail=%v list=%v", k, detailBig[k], listBig[k])
		}
	}
	dSteps := detailBig["steps"].([]any)
	dStep0 := dSteps[0].(map[string]any)
	if dStep0["assigneeName"] != "Người bí mật" {
		t.Fatalf("detail phải có người dự kiến: %v", dStep0)
	}
	for _, k := range []string{"handledBy", "handledAt", "note"} {
		if _, ok := dStep0[k]; ok {
			t.Fatalf("bước active không được có %s: %v", k, dStep0)
		}
	}
	for _, forbidden := range []string{"Ghi chú nội bộ", "zz_secret", `"empId"`, `"name"`, `"role"`, `"by"`, `"note"`, `"time"`, "handledBy", "handledAt"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("detail lộ dữ liệu %q: %s", forbidden, raw)
		}
	}
	listBigRaw, _ := json.Marshal(listBig)
	for _, forbidden := range []string{"Người bí mật", "Ghi chú nội bộ", "zz_secret", "requesterName", "assigneeName", "assigneeRole", "handledBy", "handledAt", "note"} {
		if strings.Contains(string(listBigRaw), forbidden) {
			t.Fatalf("list lộ dữ liệu %q: %s", forbidden, listBigRaw)
		}
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+unknownID, "emp", "")
	if st != 200 {
		t.Fatalf("detail unknown: %d %s", st, raw)
	}
	detailUnknown := hrTestResult(t, out, raw)
	if detailUnknown["requesterName"] != "Emp emp" || detailUnknown["status"] != "unknown" ||
		detailUnknown["progressState"] != "unavailable" || len(detailUnknown["steps"].([]any)) != 0 {
		t.Fatalf("detail unknown sai: %s", raw)
	}
	for _, secret := range []string{"Người bí mật", "Ghi chú nội bộ", "zz_secret", "chỉ tên"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("detail unknown lộ dữ liệu: %s", raw)
		}
	}
	// 404 chéo chủ/tenant/không tồn tại, cùng thông điệp không phân biệt.
	var notFoundBodies []string
	for _, tc := range []struct{ tok, id string }{
		{"other", bigID}, {"b", bigID}, {"emp", "999999999999999999"}, {"other", unknownID},
	} {
		st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+tc.id, tc.tok, "")
		if st != 404 || hrTestErrCode(out) != "NOT_FOUND" {
			t.Fatalf("detail %s/%s phải 404 NOT_FOUND: %d %s", tc.tok, tc.id, st, raw)
		}
		notFoundBodies = append(notFoundBodies, raw)
	}
	for _, b := range notFoundBodies[1:] {
		if b != notFoundBodies[0] {
			t.Fatalf("404 khác thông điệp lộ tồn tại: %q vs %q", b, notFoundBodies[0])
		}
	}
	// emp2/other thấy đúng đơn của mình (1 đơn), tenant B thấy đúng đơn B (1 đơn).
	if items, _, _ := wbHistPage(t, srv, "other", "?limit=100", 200); len(items) != 1 || items[0]["id"] != otherID {
		t.Fatalf("other list sai: %v", items)
	}
	if items, _, _ := wbHistPage(t, srv, "b", "?status=pending&limit=100", 200); len(items) != 1 {
		t.Fatalf("tenant B pending sai: %v", items)
	}
	for _, bad := range []string{"0", "01", "-1", "1.0", "9223372036854775808", "abc"} {
		st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+bad, "emp", "")
		if st != 400 || hrTestErrCode(out) != "INVALID_INPUT" {
			t.Errorf("detail id %q phải 400 INVALID_INPUT: %d %s", bad, st, raw)
		}
	}

	// Mất quyền HR: list/detail của other bị 403 sau khi thu hồi.
	if st, _, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests/"+otherID, "other", ""); st != 200 {
		t.Fatalf("other detail trước khi thu quyền: %d %s", st, raw)
	}
	if _, err := pool.Exec(ctx, `update users set permissions='banlamviec' where id=$1::uuid`, uOther); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/workbench/hr/requests", "/api/v1/workbench/hr/requests/" + otherID} {
		st, _, raw := hrTestDo(t, srv, "GET", path, "other", "")
		if st != 403 || !strings.Contains(raw, `"code":"FORBIDDEN"`) {
			t.Fatalf("other mất quyền HR %s phải 403: %d %s", path, st, raw)
		}
	}

	// Overview không mất nguồn hrRequests khi có record unknown; không rò secret.
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/overview", "emp", "")
	if st != 200 || !strings.Contains(raw, `"hrRequests":{"state":"ok"`) {
		t.Fatalf("overview với record unknown: %d %s", st, raw)
	}
	for _, secret := range []string{
		"Người bí mật", "Ghi chú nội bộ", "zz_secret", `"name"`, `"role"`, `"by"`, `"note"`, `"time"`,
		"requesterName", "assigneeName", "assigneeRole", "handledBy", "handledAt",
	} {
		if strings.Contains(raw, secret) {
			t.Fatalf("overview lộ dữ liệu: %s", raw)
		}
	}
	// Source disabled/global disabled: detail bị chặn trước id/query.
	mkServer := func(disabled bool, sources []string) *server.Server {
		s := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: dbURL, StaticDir: dir, VendorDir: dir,
			AppVer: "wb-hist-off", WorkbenchDisabled: disabled, WorkbenchDisabledSources: sources}})
		t.Cleanup(s.Deps().DB.Close)
		s.Deps().Sessions.Set(sessions)
		return s
	}
	for name, s := range map[string]*server.Server{
		"source disabled": mkServer(false, []string{"hrRequests"}),
		"global disabled": mkServer(true, nil),
	} {
		wantMsg := "Đơn HR đang tạm tắt tại Bàn làm việc"
		if name == "global disabled" {
			wantMsg = "Bàn làm việc đang tạm tắt"
		}
		for _, path := range []string{"/api/v1/workbench/hr/requests", "/api/v1/workbench/hr/requests/" + bigID, "/api/v1/workbench/hr/requests/1?x=1"} {
			st, out, raw := hrTestDo(t, s, "GET", path, "emp", "")
			if st != 403 || hrTestErrCode(out) != "FORBIDDEN" || !strings.Contains(raw, wantMsg) {
				t.Fatalf("%s %s: %d %s", name, path, st, raw)
			}
		}
	}
}
