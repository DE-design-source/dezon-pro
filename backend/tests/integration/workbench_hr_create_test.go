package integration

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/companies"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/tenant"
)

func hrTestDo(t *testing.T, srv *server.Server, method, path, tok, body string) (int, map[string]any, string) {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, path, rdr)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	srv.Engine().ServeHTTP(w, r)
	raw := w.Body.String()
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out, raw
}

func hrTestResult(t *testing.T, out map[string]any, raw string) map[string]any {
	t.Helper()
	m, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("thiếu result: %s", raw)
	}
	return m
}

func hrTestErrCode(out map[string]any) string {
	c, _ := out["code"].(string)
	return c
}

func TestWorkbenchHRRequestIdempotencyMigration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-mig"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var ok bool
	if err := pool.QueryRow(ctx, `select to_regclass('public.hr_request_idempotency') is not null`).Scan(&ok); err != nil || !ok {
		t.Fatalf("thiếu bảng hr_request_idempotency: %v", err)
	}
	if err := pool.QueryRow(ctx, `select exists(select 1 from schema_migrations where version='0127')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("schema_migrations thiếu 0127: %v", err)
	}
	if err := pool.QueryRow(ctx, `select exists(select 1 from pg_constraint where conrelid='public.hr_request_idempotency'::regclass and conname='uq_hr_request_idempotency_company_actor_key')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("thiếu unique company+actor+key: %v", err)
	}
	if err := pool.QueryRow(ctx, `select to_regclass('public.idx_hr_request_idempotency_company_actor_key') is not null`).Scan(&ok); err != nil || !ok {
		t.Fatalf("thiếu index idempotency: %v", err)
	}
}

func TestWorkbenchHRCreatePermissionsTenantConcurrencyAndReplay(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	cfg := &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-hr-create"}
	srv := server.New(&server.Deps{Cfg: cfg})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var tableOK bool
	if err := pool.QueryRow(ctx, `select to_regclass('public.hr_request_idempotency') is not null`).Scan(&tableOK); err != nil || !tableOK {
		t.Fatalf("database thử chưa migrate 0127_hr_request_idempotency: %v", err)
	}

	tag := strings.ToLower(wbUUID(t)[:8])
	mkCompany := func(s string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
			"ZZ WB HR "+s+" "+tag, "zz-wbhr-"+s+"-"+tag).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctA, ctB := mkCompany("a"), mkCompany("b")
	mkUnit := func(ct string) {
		if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,'zz_wbhr','ZZ WBHR','dept')`, ct); err != nil {
			t.Fatal(err)
		}
	}
	mkUnit(ctA)
	mkUnit(ctB)
	mkUser := func(ct, name, role, perms string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
			values ($1,'x',$2,$3::uuid,$4,$1) returning id::text`, name, role, ct, perms).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	mkEmp := func(ct, code, name, uid, hrRole string, managerID any) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role,manager_id)
			values ($1::uuid,$2,$3,'zz_wbhr','2026-01-01',nullif($4,'')::uuid,$5,$6) returning id::text`,
			ct, code, name, uid, hrRole, managerID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	uEmp := mkUser(ctA, "zz_wbhr_emp_"+tag, "staff", "banlamviec,hr")
	uNoHR := mkUser(ctA, "zz_wbhr_nohr_"+tag, "staff", "banlamviec")
	uAdmin := mkUser(ctA, "zz_wbhr_admin_"+tag, "admin", "")
	uB := mkUser(ctB, "zz_wbhr_b_"+tag, "staff", "banlamviec,hr")
	var uEmpB string
	var mgrID string
	mgrID = mkEmp(ctA, "ZZ_WBHR_MGR_"+tag, "Quản lý A", "", "employee", nil)
	empID := mkEmp(ctA, "ZZ_WBHR_EMP_"+tag, "Nhân viên A", uEmp, "employee", mgrID)
	empBID := mkEmp(ctB, "ZZ_WBHR_EMP_"+tag, "Nhân viên B", uB, "employee", nil)
	_ = empBID
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from hr_request_idempotency where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_payroll_runs where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_requests where employee_id in (select id from hr_employees where company_id in ($1::uuid,$2::uuid))`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_employees where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_org_units where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id in ($1::uuid,$2::uuid,$3::uuid,$4::uuid)`, uEmp, uNoHR, uAdmin, uB)
		_, _ = pool.Exec(ctx, `delete from users where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from companies where id in ($1::uuid,$2::uuid)`, ctA, ctB)
	})
	_ = empID
	_ = uEmpB
	d.Sessions.Set(wbSessions{
		"emp":   {UID: uEmp, U: "zz_wbhr_emp_" + tag, R: "staff", CT: ctA},
		"nohr":  {UID: uNoHR, U: "zz_wbhr_nohr_" + tag, R: "staff", CT: ctA},
		"admin": {UID: uAdmin, U: "zz_wbhr_admin_" + tag, R: "admin", CT: ctA},
		"b":     {UID: uB, U: "zz_wbhr_b_" + tag, R: "staff", CT: ctB},
	})

	// Capability phản ánh quyền HR + hồ sơ thực, không cấp ngầm.
	st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/overview", "emp", "")
	if st != 200 || !strings.Contains(raw, `"hrRequestCreate":true`) {
		t.Fatalf("emp overview capability: %d %s", st, raw)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/overview", "nohr", "")
	if st != 200 || !strings.Contains(raw, `"hrRequestCreate":false`) {
		t.Fatalf("nohr overview capability: %d %s", st, raw)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/overview", "admin", "")
	if st != 200 || !strings.Contains(raw, `"hrRequestCreate":false`) {
		t.Fatalf("admin thiếu hồ sơ capability: %d %s", st, raw)
	}
	_ = out

	// Thiếu permission/không có hồ sơ bị chặn trước khi ghi; không nhận empId/người duyệt/title/createdAt.
	beforeCount := func(ct string) int {
		var n int
		if err := pool.QueryRow(ctx, `select count(*) from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	baseA := beforeCount(ctA)
	keyA := wbUUID(t)
	badBodies := []string{
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-12-30","leaveKind":"annual","days":2,"empId":1}`,
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-12-30","leaveKind":"annual","days":2,"title":"Tự đặt"}`,
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-12-30","leaveKind":"annual","days":2,"approvers":[]}`,
		`{"type":"late","idempotencyKey":"` + keyA + `","from":"2026-12-30","hours":2}`,
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-02-30","leaveKind":"annual","days":2}`,
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-12-30","leaveKind":"annual","days":2.25}`,
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-12-30","leaveKind":"annual","days":2,"to":"2026-12-29"}`,
		`{"type":"ot","idempotencyKey":"` + keyA + `","from":"2026-12-30","hours":25}`,
		`{"type":"leave","idempotencyKey":"` + keyA + `","from":"2026-12-30","leaveKind":"annual","days":2,"reason":"` + strings.Repeat("a", 2001) + `"}`,
		`{"type":"leave","from":"2026-12-30","leaveKind":"annual","days":2}`,
	}
	for _, body := range badBodies {
		st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", body)
		wantCode := "INVALID_INPUT"
		if strings.Contains(body, `"type":"leave","from"`) {
			wantCode = "IDEMPOTENCY_KEY_REQUIRED"
		}
		if st != 400 || hrTestErrCode(out) != wantCode {
			t.Fatalf("body xấu %s: %d %s", body, st, raw)
		}
	}
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "nohr", `{"type":"late","idempotencyKey":"`+wbUUID(t)+`","from":"2026-12-30"}`)
	if st != 403 || hrTestErrCode(out) != "FORBIDDEN" {
		t.Fatalf("nohr tạo phải 403: %d %s", st, raw)
	}
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "admin", `{"type":"late","idempotencyKey":"`+wbUUID(t)+`","from":"2026-12-30"}`)
	if st != 409 || hrTestErrCode(out) != "HR_PROFILE_REQUIRED" {
		t.Fatalf("admin thiếu hồ sơ phải 409 HR_PROFILE_REQUIRED: %d %s", st, raw)
	}
	if got := beforeCount(ctA); got != baseA {
		t.Fatalf("ca bị chặn vẫn ghi đơn: %d -> %d", baseA, got)
	}

	// Tạo leave thật: hồ sơ lấy từ UID/company, reason trim, bước duyệt theo chính sách HR.
	leaveKey := wbUUID(t)
	leaveBody := `{"type":"leave","idempotencyKey":"` + leaveKey + `","from":"2026-12-30","to":"2026-12-31","leaveKind":"annual","days":2,"reason":"  Việc nhà  "}`
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", leaveBody)
	if st != 200 {
		t.Fatalf("tạo leave: %d %s", st, raw)
	}
	created := hrTestResult(t, out, raw)
	leaveID, _ := created["id"].(string)
	if leaveID == "" || created["type"] != "leave" || created["leaveKind"] != "annual" || created["days"] != float64(2) ||
		created["reason"] != "Việc nhà" || created["status"] != "pending" || created["from"] != "2026-12-30" || created["to"] != "2026-12-31" {
		t.Fatalf("leave result sai: %s", raw)
	}
	dst, _ := created["destination"].(map[string]any)
	if dst == nil || dst["path"] != "/cham-cong?request="+leaveID+"#attendance" {
		t.Fatalf("leave destination sai: %s", raw)
	}
	var rowEmp, rowCreator, steps string
	if err := pool.QueryRow(ctx, `select employee_id::text, created_by::text, approval_steps::text from hr_requests where id=$1::bigint`, leaveID).Scan(&rowEmp, &rowCreator, &steps); err != nil {
		t.Fatal(err)
	}
	if rowEmp != empID || rowCreator != uEmp || !strings.Contains(steps, "Quản lý A") || !strings.Contains(steps, "Nhân sự (HR)") {
		t.Fatalf("row policy/identity sai: emp=%s creator=%s steps=%s", rowEmp, rowCreator, steps)
	}
	var idemCount int
	if err := pool.QueryRow(ctx, `select count(*) from hr_request_idempotency where company_id=$1::uuid and actor_id=$2::uuid and idempotency_key=$3::uuid`, ctA, uEmp, leaveKey).Scan(&idemCount); err != nil || idemCount != 1 {
		t.Fatalf("idempotency row = %d (%v)", idemCount, err)
	}

	// Replay cùng key+payload sau mất phản hồi: cùng id, không tạo thêm dòng/audit; khác payload -> conflict.
	auditBefore := 0
	_ = pool.QueryRow(ctx, `select count(*) from audit_logs where company_id=$1::uuid`, ctA).Scan(&auditBefore)
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp",
		`{"type":"leave","idempotencyKey":"`+leaveKey+`","from":"2026-12-30","to":"2026-12-31","leaveKind":"annual","days":2,"reason":"Việc nhà"}`)
	if st != 200 || hrTestResult(t, out, raw)["id"] != leaveID {
		t.Fatalf("replay leave: %d %s", st, raw)
	}
	if got := beforeCount(ctA); got != baseA+1 {
		t.Fatalf("replay tạo thêm đơn: %d -> %d", baseA, got)
	}
	auditAfter := 0
	_ = pool.QueryRow(ctx, `select count(*) from audit_logs where company_id=$1::uuid`, ctA).Scan(&auditAfter)
	if auditAfter != auditBefore {
		t.Fatalf("replay ghi audit thêm: %d -> %d", auditBefore, auditAfter)
	}
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp",
		`{"type":"leave","idempotencyKey":"`+leaveKey+`","from":"2026-12-30","to":"2026-12-31","leaveKind":"annual","days":3,"reason":"Việc nhà"}`)
	if st != 409 || hrTestErrCode(out) != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("cùng key khác payload phải conflict: %d %s", st, raw)
	}

	// Đường HR cũ POST /hr/requests vẫn hoạt động sau khi tách helper dùng chung.
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/hr/requests", "emp",
		`{"empId":`+empID+`,"type":"late","from":"2026-12-30","reason":"Đường cũ"}`)
	if st != 200 || !strings.Contains(raw, `"ok":true`) {
		t.Fatalf("POST /hr/requests cũ: %d %s", st, raw)
	}

	// Tạo late/ot đúng loại, không truyền empId.
	for _, c := range []struct{ body, typ string }{
		{`{"type":"late","idempotencyKey":"` + wbUUID(t) + `","from":"2026-12-30","reason":"Ốm"}`, "late"},
		{`{"type":"ot","idempotencyKey":"` + wbUUID(t) + `","from":"2026-12-30","hours":2.5,"reason":"Sàn"}`, "ot"},
	} {
		st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", c.body)
		if st != 200 || hrTestResult(t, out, raw)["type"] != c.typ {
			t.Fatalf("tạo %s: %d %s", c.typ, st, raw)
		}
	}

	// Cùng key ở tenant B tạo riêng; tenant A không đọc được đơn B qua list.
	bKey := wbUUID(t)
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "b",
		`{"type":"late","idempotencyKey":"`+bKey+`","from":"2026-12-30"}`)
	if st != 200 || hrTestResult(t, out, raw)["type"] != "late" {
		t.Fatalf("tenant B tạo: %d %s", st, raw)
	}
	// Tenant B có thể dùng cùng UUID key như A mà vẫn tạo đơn riêng (unique theo company+actor).
	sameKeyB := wbUUID(t)
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "b",
		`{"type":"ot","idempotencyKey":"`+sameKeyB+`","from":"2026-12-30","hours":1}`)
	if st != 200 {
		t.Fatalf("tenant B key riêng: %d %s", st, raw)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?limit=100", "b", "")
	if st != 200 || strings.Contains(raw, `"id":"`+leaveID+`"`) || !strings.Contains(raw, `"type":"late"`) {
		t.Fatalf("tenant B list lẫn dữ liệu/cursor: %d %s", st, raw)
	}

	// Concurrent retry cùng key+payload: chỉ một đơn, mọi request thành công trả cùng id.
	concKey := wbUUID(t)
	concBody := `{"type":"late","idempotencyKey":"` + concKey + `","from":"2026-12-30","reason":"Concurrent"}`
	beforeConc := beforeCount(ctA)
	const workers = 8
	var wg sync.WaitGroup
	ids := make([]string, workers)
	statuses := make([]int, workers)
	raws := make([]string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			st, out, raw := hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", concBody)
			statuses[i], raws[i] = st, raw
			if st == 200 {
				if m, ok := out["result"].(map[string]any); ok {
					ids[i], _ = m["id"].(string)
				}
			}
		}(i)
	}
	wg.Wait()
	wantID := ""
	for i := 0; i < workers; i++ {
		if statuses[i] != 200 || ids[i] == "" {
			t.Fatalf("concurrent worker %d: %d %s", i, statuses[i], raws[i])
		}
		if wantID == "" {
			wantID = ids[i]
		}
		if ids[i] != wantID {
			t.Fatalf("concurrent trả id khác: %v %v", ids, raws)
		}
	}
	if got := beforeCount(ctA); got != beforeConc+1 {
		t.Fatalf("concurrent tạo %d đơn, muốn 1", got-beforeConc)
	}
	if err := pool.QueryRow(ctx, `select count(*) from hr_request_idempotency where company_id=$1::uuid and actor_id=$2::uuid and idempotency_key=$3::uuid`, ctA, uEmp, concKey).Scan(&idemCount); err != nil || idemCount != 1 {
		t.Fatalf("concurrent idempotency rows=%d (%v)", idemCount, err)
	}

	// Khóa hết hạn (tombstone) -> IDEMPOTENCY_EXPIRED; đơn không bị xóa.
	if _, err := pool.Exec(ctx, `update hr_request_idempotency set created_at=now() - interval '10 days', expires_at=now() - interval '3 days' where company_id=$1::uuid and actor_id=$2::uuid and idempotency_key=$3::uuid`, ctA, uEmp, leaveKey); err != nil {
		t.Fatal(err)
	}
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", leaveBody)
	if st != 409 || hrTestErrCode(out) != "IDEMPOTENCY_EXPIRED" {
		t.Fatalf("key hết hạn phải IDEMPOTENCY_EXPIRED: %d %s", st, raw)
	}

	// Đơn bị xóa nhưng tombstone còn -> từ chối dùng lại key, không tạo đơn mới.
	delKey := wbUUID(t)
	delBody := `{"type":"late","idempotencyKey":"` + delKey + `","from":"2026-12-30","reason":"Sẽ xóa"}`
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", delBody)
	if st != 200 {
		t.Fatalf("tạo trước xóa: %d %s", st, raw)
	}
	delID := hrTestResult(t, out, raw)["id"]
	if _, err := pool.Exec(ctx, `delete from hr_requests where id=$1::bigint`, delID); err != nil {
		t.Fatal(err)
	}
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp", delBody)
	if st != 409 || hrTestErrCode(out) != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("đơn xóa phải từ chối key cũ: %d %s", st, raw)
	}

	// Feature switch: source hrRequests tắt -> capability false + POST 403 trước body.
	off := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-hr-off", WorkbenchDisabledSources: []string{"hrRequests"}}})
	doff := off.Deps()
	t.Cleanup(doff.DB.Close)
	doff.Sessions.Set(wbSessions{"emp": {UID: uEmp, U: "zz_wbhr_emp_" + tag, R: "staff", CT: ctA}})
	st, out, raw = hrTestDo(t, off, "GET", "/api/v1/workbench/overview", "emp", "")
	if st != 200 || !strings.Contains(raw, `"hrRequestCreate":false`) || !strings.Contains(raw, `"hrRequests":{"state":"forbidden"}`) {
		t.Fatalf("overview nguồn tắt: %d %s", st, raw)
	}
	st, out, raw = hrTestDo(t, off, "POST", "/api/v1/workbench/hr/requests", "emp", `{"x":1}`)
	if st != 403 || hrTestErrCode(out) != "FORBIDDEN" || !strings.Contains(raw, "Đơn HR đang tạm tắt tại Bàn làm việc") {
		t.Fatalf("POST nguồn tắt phải 403 trước body: %d %s", st, raw)
	}

	// Kỳ công đã chốt: Workbench trả 409 HR_PERIOD_CLOSED, không ghi đơn/idempotency.
	if _, err := pool.Exec(ctx, `insert into hr_payroll_runs(company_id,pay_month,run_status,is_attendance_closed) values ($1::uuid,'2026-12-01','draft',true)`, ctA); err != nil {
		t.Fatal(err)
	}
	beforeClosed := beforeCount(ctA)
	closedKey := wbUUID(t)
	st, out, raw = hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", "emp",
		`{"type":"late","idempotencyKey":"`+closedKey+`","from":"2026-12-30"}`)
	if st != 409 || hrTestErrCode(out) != "HR_PERIOD_CLOSED" {
		t.Fatalf("kỳ công chốt phải 409 HR_PERIOD_CLOSED: %d %s", st, raw)
	}
	if got := beforeCount(ctA); got != beforeClosed {
		t.Fatalf("kỳ công chốt vẫn ghi đơn: %d -> %d", beforeClosed, got)
	}
	var closedIdem int
	if err := pool.QueryRow(ctx, `select count(*) from hr_request_idempotency where company_id=$1::uuid and actor_id=$2::uuid and idempotency_key=$3::uuid`, ctA, uEmp, closedKey).Scan(&closedIdem); err != nil || closedIdem != 0 {
		t.Fatalf("kỳ công chốt vẫn ghi idempotency: %d (%v)", closedIdem, err)
	}
}

// Xoá công ty qua service thật phải dọn hr_request_idempotency (tombstone HR) theo tenantTablesOrder,
// không đụng dữ liệu công ty khác.
func TestWorkbenchHRIdempotencyCompanyDeleteCleanup(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-hr-del"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var tableOK bool
	if err := pool.QueryRow(ctx, `select to_regclass('public.hr_request_idempotency') is not null`).Scan(&tableOK); err != nil || !tableOK {
		t.Fatalf("database thử chưa migrate 0127_hr_request_idempotency: %v", err)
	}

	tag := strings.ToLower(wbUUID(t)[:8])
	mkCompany := func(s string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
			"ZZ WB HR DEL "+s+" "+tag, "zz-wbhrdel-"+s+"-"+tag).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctDel, ctKeep := mkCompany("del"), mkCompany("keep")
	mkUnit := func(ct string) {
		if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,'zz_wbcd','ZZ WBCD','dept')`, ct); err != nil {
			t.Fatal(err)
		}
	}
	mkUnit(ctDel)
	mkUnit(ctKeep)
	mkUser := func(ct, name string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
			values ($1,'x','staff',$2::uuid,'banlamviec,hr',$1) returning id::text`, name, ct).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	uDel := mkUser(ctDel, "zz_wbhrdel_u_"+tag)
	uKeep := mkUser(ctKeep, "zz_wbhrkeep_u_"+tag)
	mkEmp := func(ct, code, name, uid string) {
		if _, err := pool.Exec(ctx, `insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role)
			values ($1::uuid,$2,$3,'zz_wbcd','2026-01-01',$4::uuid,'employee')`, ct, code, name, uid); err != nil {
			t.Fatal(err)
		}
	}
	mkEmp(ctDel, "ZZ_WBCDEL_"+tag, "Nhân viên xoá", uDel)
	mkEmp(ctKeep, "ZZ_WBCKEEP_"+tag, "Nhân viên giữ", uKeep)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from hr_request_idempotency where company_id in ($1::uuid,$2::uuid)`, ctDel, ctKeep)
		_, _ = pool.Exec(ctx, `delete from hr_requests where employee_id in (select id from hr_employees where company_id in ($1::uuid,$2::uuid))`, ctDel, ctKeep)
		_, _ = pool.Exec(ctx, `delete from hr_employees where company_id in ($1::uuid,$2::uuid)`, ctDel, ctKeep)
		_, _ = pool.Exec(ctx, `delete from hr_org_units where company_id in ($1::uuid,$2::uuid)`, ctDel, ctKeep)
		_, _ = pool.Exec(ctx, `delete from audit_logs where username=$1 or company_id in ($2::uuid,$3::uuid)`, "zz_wbhrdel_super_"+tag, ctDel, ctKeep)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id in ($1::uuid,$2::uuid)`, uDel, uKeep)
		_, _ = pool.Exec(ctx, `delete from users where company_id in ($1::uuid,$2::uuid)`, ctDel, ctKeep)
		_, _ = pool.Exec(ctx, `delete from companies where id in ($1::uuid,$2::uuid)`, ctDel, ctKeep)
	})
	d.Sessions.Set(wbSessions{
		"del":  {UID: uDel, U: "zz_wbhrdel_u_" + tag, R: "staff", CT: ctDel},
		"keep": {UID: uKeep, U: "zz_wbhrkeep_u_" + tag, R: "staff", CT: ctKeep},
	})
	for _, tok := range []string{"del", "keep"} {
		body := `{"type":"late","idempotencyKey":"` + wbUUID(t) + `","from":"2026-12-30","reason":"Xoá công ty"}`
		st, _, raw := hrTestDo(t, srv, "POST", "/api/v1/workbench/hr/requests", tok, body)
		if st != 200 {
			t.Fatalf("tạo đơn %s: %d %s", tok, st, raw)
		}
	}

	companiesSvc := companies.New(companies.Deps{DB: d.DB})
	super := &actor.Actor{U: "zz_wbhrdel_super_" + tag, R: "super", CT: ctKeep}
	supCtx := tenant.With(ctx, tenant.Ctx{Role: "super", CongTyID: ctKeep})
	if _, err := companiesSvc.DeleteCongTy(supCtx, super, ctDel); err != nil {
		t.Fatalf("xoá công ty: %v", err)
	}

	counts := func(ct string) (idem, reqs, emps, users, cts int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `select
			(select count(*)::int from hr_request_idempotency where company_id=$1::uuid),
			(select count(*)::int from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)),
			(select count(*)::int from hr_employees where company_id=$1::uuid),
			(select count(*)::int from users where company_id=$1::uuid),
			(select count(*)::int from companies where id=$1::uuid)`, ct).Scan(&idem, &reqs, &emps, &users, &cts); err != nil {
			t.Fatal(err)
		}
		return
	}
	if idem, reqs, emps, users, cts := counts(ctDel); idem != 0 || reqs != 0 || emps != 0 || users != 0 || cts != 0 {
		t.Fatalf("sau xoá công ty còn idem=%d reqs=%d emps=%d users=%d companies=%d", idem, reqs, emps, users, cts)
	}
	if idem, reqs, emps, users, cts := counts(ctKeep); idem != 1 || reqs != 1 || emps != 1 || users != 1 || cts != 1 {
		t.Fatalf("công ty khác bị ảnh hưởng: idem=%d reqs=%d emps=%d users=%d companies=%d", idem, reqs, emps, users, cts)
	}
}
