package integration

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

func rqsStepBody(typ, key string, steps any) string {
	m := map[string]any{"type": typ, "fields": map[string]any{"from": "2026-12-31", "amount": "5000000"}, "reason": "Tạm ứng", "idempotencyKey": key}
	if steps != nil {
		m["steps"] = steps
	}
	return rqBody(m)
}

func rqsSteps(labels ...string) []any {
	out := make([]any, len(labels))
	for i, l := range labels {
		out[i] = map[string]any{"label": l, "approverIds": []any{}}
	}
	return out
}

func TestWorkbenchRequestApproverStepsEndToEnd(t *testing.T) {
	srv, url := rqTestDB(t)
	if url == "" {
		return
	}
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var ok bool
	if err := pool.QueryRow(ctx, `select to_regclass('public.request_submissions') is not null`).Scan(&ok); err != nil || !ok {
		t.Fatalf("database thử chưa migrate 0130_requests_center: %v", err)
	}
	tag := strings.ToLower(wbUUID(t)[:8])
	ctA, ctB := rqCompany(t, pool, "sa", tag), rqCompany(t, pool, "sb", tag)
	uReq := rqUser(t, pool, ctA, "req", "staff", "banlamviec", "Người Gửi", true)
	uStaff2 := rqUser(t, pool, ctA, "staff2", "staff", "banlamviec", "Nhân Viên Hai", true)
	uAppr1 := rqUser(t, pool, ctA, "appr1", "staff", "banlamviec", "Duyệt Một", true)
	uAppr2 := rqUser(t, pool, ctA, "appr2", "staff", "banlamviec", "Duyệt Hai", true)
	uAdmin := rqUser(t, pool, ctA, "admin", "admin", "", "Quản Trị A", true)
	uNoPerm := rqUser(t, pool, ctA, "noperm", "staff", "", "Không Quyền", true)
	uViewOnly := rqUser(t, pool, ctA, "viewo", "staff", "", "Chỉ Xem", true)
	if _, err := pool.Exec(ctx, `insert into access_grants(company_id,user_id,grants,updated_by) values ($1::uuid,$2::uuid,$3::jsonb,'test')`,
		ctA, uViewOnly, `{"banlamviec":{"main":["view"]}}`); err != nil {
		t.Fatal(err)
	}
	uApproveGrant := rqUser(t, pool, ctA, "apprgrant", "staff", "", "Được Duyệt Có Quyền", true)
	if _, err := pool.Exec(ctx, `insert into access_grants(company_id,user_id,grants,updated_by) values ($1::uuid,$2::uuid,$3::jsonb,'test')`,
		ctA, uApproveGrant, `{"banlamviec":{"main":["view","create","approve"]}}`); err != nil {
		t.Fatal(err)
	}
	uNoApproveGrant := rqUser(t, pool, ctA, "apprnogrant", "staff", "", "Không Được Duyệt", true)
	if _, err := pool.Exec(ctx, `insert into access_grants(company_id,user_id,grants,updated_by) values ($1::uuid,$2::uuid,$3::jsonb,'test')`,
		ctA, uNoApproveGrant, `{"banlamviec":{"main":["view","create"]}}`); err != nil {
		t.Fatal(err)
	}
	uInactive := rqUser(t, pool, ctA, "inactive", "staff", "banlamviec", "Người Nghỉ", false)
	uB := rqUser(t, pool, ctB, "staffb", "staff", "banlamviec", "Người B", true)
	if _, err := pool.Exec(ctx, `update users set department=$2 where id=$1::uuid`, uAppr1, "Kỹ thuật"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `update users set department=$2 where id=$1::uuid`, uAppr2, "Kế toán"); err != nil {
		t.Fatal(err)
	}
	allIDs := []string{uReq, uStaff2, uAppr1, uAppr2, uAdmin, uNoPerm, uViewOnly, uApproveGrant, uNoApproveGrant, uInactive, uB}
	allCos := []string{ctA, ctB}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from access_grants where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id = any($1::uuid[])`, allIDs)
		_, _ = pool.Exec(ctx, `delete from notifications where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from users where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from companies where id = any($1::uuid[])`, allCos)
	})
	d.Sessions.Set(wbSessions{
		"rqReq":    {UID: uReq, U: "zz_rqs_req_" + tag, R: "staff", CT: ctA},
		"rqStaff2": {UID: uStaff2, U: "zz_rqs_staff2_" + tag, R: "staff", CT: ctA},
		"rqAppr1":  {UID: uAppr1, U: "zz_rqs_appr1_" + tag, R: "staff", CT: ctA},
		"rqAppr2":  {UID: uAppr2, U: "zz_rqs_appr2_" + tag, R: "staff", CT: ctA},
		"rqAdmin":  {UID: uAdmin, U: "zz_rqs_admin_" + tag, R: "admin", CT: ctA},
		"rqNoPerm": {UID: uNoPerm, U: "zz_rqs_noperm_" + tag, R: "staff", CT: ctA},
		"rqView":   {UID: uViewOnly, U: "zz_rqs_viewo_" + tag, R: "staff", CT: ctA},
		"rqGrant":  {UID: uApproveGrant, U: "zz_rqs_apprgrant_" + tag, R: "staff", CT: ctA},
		"rqB":      {UID: uB, U: "zz_rqs_b_" + tag, R: "staff", CT: ctB},
	})

	// 1. Danh bạ: quyền, tenant, active, tìm không dấu, phân trang, cursor HMAC, lỗi query.
	st, out, raw := rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts", "", "", nil)
	if st != 401 || rqCode(out) != "NOAUTH" {
		t.Fatalf("accounts thiếu phiên: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts", "rqNoPerm", "", nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("accounts thiếu quyền phải 403: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts", "rqView", "", nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("accounts view-only không có create phải 403: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?q=ky%20thuat", "rqReq", "", nil)
	if st != 200 {
		t.Fatalf("accounts search: %d %s", st, raw)
	}
	accRes := rqResult(t, out, raw)
	items := accRes["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("tìm không dấu phòng Kỹ thuật phải 1: %s", raw)
	}
	am := items[0].(map[string]any)
	if am["id"] != uAppr1 || am["department"] != "Kỹ thuật" || am["name"] != "Duyệt Một" {
		t.Fatalf("account shape sai: %v", am)
	}
	for _, k := range []string{"email", "role", "permissions", "password_hash"} {
		if _, has := am[k]; has {
			t.Fatalf("accounts lộ field %s: %v", k, am)
		}
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?limit=100", "rqReq", "", nil)
	if st != 200 {
		t.Fatalf("accounts all: %d %s", st, raw)
	}
	if strings.Contains(raw, uB) || strings.Contains(raw, uInactive) || strings.Contains(raw, "Người B") || strings.Contains(raw, "Người Nghỉ") {
		t.Fatalf("accounts lẫn người khác công ty/inactive: %s", raw)
	}
	if !strings.Contains(raw, uApproveGrant) {
		t.Fatalf("accounts thiếu người có quyền Duyệt N21: %s", raw)
	}
	if strings.Contains(raw, uNoApproveGrant) || strings.Contains(raw, uViewOnly) || strings.Contains(raw, "Không Được Duyệt") {
		t.Fatalf("accounts lộ người không có quyền Duyệt: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?limit=100", "rqAdmin", "", nil)
	if st != 200 || !strings.Contains(raw, uAppr1) {
		t.Fatalf("admin đọc accounts: %d %s", st, raw)
	}
	// Phân trang cursor limit=2.
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?limit=2", "rqReq", "", nil)
	if st != 200 {
		t.Fatalf("accounts limit2: %d %s", st, raw)
	}
	p1 := rqResult(t, out, raw)
	if len(p1["items"].([]any)) != 2 || p1["nextCursor"] == nil {
		t.Fatalf("accounts page1 sai: %s", raw)
	}
	cur := p1["nextCursor"].(string)
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?limit=2&cursor="+cur, "rqReq", "", nil)
	if st != 200 || len(rqResult(t, out, raw)["items"].([]any)) != 2 {
		t.Fatalf("accounts page2 sai: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?limit=2&cursor="+cur, "rqStaff2", "", nil)
	if st != 400 || rqCode(out) != "INVALID_CURSOR" {
		t.Fatalf("cursor khác user phải INVALID_CURSOR: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?limit=2&q=an&cursor="+cur, "rqReq", "", nil)
	if st != 400 || rqCode(out) != "INVALID_CURSOR" {
		t.Fatalf("cursor khác q phải INVALID_CURSOR: %d %s", st, raw)
	}
	for _, qs := range []string{"?foo=1", "?limit=0", "?limit=101", "?q=a&q=b", "?cursor=bad"} {
		st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts"+qs, "rqReq", "", nil)
		if st != 400 {
			t.Fatalf("accounts query xấu %s: %d %s", qs, st, raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/accounts?q="+strings.Repeat("a", 101), "rqReq", "", nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("q quá dài phải 400: %d %s", st, raw)
	}

	// 2. Template bước gợi ý.
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/templates/advance", "rqReq", "", nil)
	if st != 409 || rqCode(out) != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("template khi chưa cấu hình phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/templates/nope", "rqReq", "", nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("template loại lạ phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "rqAdmin", rqPolicyBody(true, 0, rqStep("Quản lý", uAppr1), rqStep("Kế toán", uAppr2)), nil)
	if st != 200 {
		t.Fatalf("tạo policy advance: %d %s", st, raw)
	}
	polVer := int(rqResult(t, out, raw)["version"].(float64))
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/templates/advance", "rqView", "", nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("template view-only không có create phải 403: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/templates/advance", "rqReq", "", nil)
	if st != 200 {
		t.Fatalf("template advance: %d %s", st, raw)
	}
	tpl := rqResult(t, out, raw)
	tsteps := tpl["steps"].([]any)
	if len(tsteps) != 2 || tpl["type"] != "advance" {
		t.Fatalf("template shape sai: %s", raw)
	}
	firstApp := tsteps[0].(map[string]any)["approvers"].([]any)[0].(map[string]any)
	if firstApp["id"] != uAppr1 || firstApp["name"] != "Duyệt Một" || firstApp["username"] == "" || firstApp["department"] != "Kỹ thuật" {
		t.Fatalf("template approver thiếu tên/username/phòng: %v", firstApp)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/templates/advance", "rqB", "", nil)
	if st != 409 || rqCode(out) != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("template tenant khác không được dùng policy A: %d %s", st, raw)
	}
	// Chỉ người có quyền Duyệt mới được chọn/cấu hình; admin policies accounts lọc theo quyền và template dùng được.
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/resignation", "rqAdmin",
		rqPolicyBody(true, 0, rqStep("Chưa duyệt", uNoApproveGrant)), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("policy chọn người không có quyền Duyệt phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "rqAdmin", "", nil)
	if st != 200 || !strings.Contains(raw, uApproveGrant) || strings.Contains(raw, uNoApproveGrant) || strings.Contains(raw, uViewOnly) {
		t.Fatalf("policies accounts phải lọc theo quyền Duyệt: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/resignation", "rqAdmin",
		rqPolicyBody(true, 0, rqStep("Được duyệt", uApproveGrant)), nil)
	if st != 200 {
		t.Fatalf("policy chọn người có quyền Duyệt: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/templates/resignation", "rqReq", "", nil)
	if st != 200 || !strings.Contains(raw, uApproveGrant) {
		t.Fatalf("template phải trả người có quyền Duyệt: %d %s", st, raw)
	}

	// 3. Validation steps khi gửi (mọi ca lỗi không ghi đơn).
	badStepsBodies := []string{
		rqsStepBody("advance", wbUUID(t), []any{}),
		rqsStepBody("advance", wbUUID(t), "khong-phai-mang"),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{uAppr1, uAppr1}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "", "approverIds": []any{uAppr1}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": strings.Repeat("x", 101), "approverIds": []any{uAppr1}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{"bad-uuid"}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{uB}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{uInactive}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{uNoApproveGrant}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{uReq}}}),
		rqsStepBody("advance", wbUUID(t), []any{map[string]any{"label": "A", "approverIds": []any{uAppr1}, "name": "Giả"}}),
		rqsStepBody("advance", wbUUID(t), rqsSteps(strings.Repeat("B", 11))),
		rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "5000000"}, "reason": "x", "idempotencyKey": wbUUID(t), "steps": []any{map[string]any{"label": "A", "approverIds": []any{uAppr1}}}, "approverIds": []any{uAppr1}}),
	}
	for i, b := range badStepsBodies {
		st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", b, nil)
		if st != 400 || rqCode(out) != "INVALID_INPUT" {
			t.Fatalf("bad steps #%d phải 400 INVALID_INPUT: %d %s", i, st, raw)
		}
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("validation lỗi vẫn ghi đơn: %d", got)
	}

	// 4. Policy tắt: không gửi được dù steps hợp lệ.
	goodSteps := []any{
		map[string]any{"label": "Kế toán trước", "approverIds": []any{uAppr2}},
		map[string]any{"label": "Quản lý sau", "approverIds": []any{uAppr1, uAdmin}},
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "rqAdmin", rqPolicyBody(false, polVer, rqStep("Quản lý", uAppr1), rqStep("Kế toán", uAppr2)), nil)
	if st != 200 {
		t.Fatalf("tắt policy: %d %s", st, raw)
	}
	polVer = int(rqResult(t, out, raw)["version"].(float64))
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", rqsStepBody("advance", wbUUID(t), goodSteps), nil)
	if st != 409 || rqCode(out) != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("policy tắt phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "rqAdmin", rqPolicyBody(true, polVer, rqStep("Quản lý", uAppr1), rqStep("Kế toán", uAppr2)), nil)
	if st != 200 {
		t.Fatalf("bật lại policy: %d %s", st, raw)
	}
	polVer = int(rqResult(t, out, raw)["version"].(float64))
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("policy tắt vẫn ghi đơn: %d", got)
	}

	// 5. Gửi steps tùy chỉnh: snapshot đúng thứ tự/nhãn/tên server tra; idempotency v2.
	key1 := wbUUID(t)
	body1 := rqsStepBody("advance", key1, goodSteps)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", body1, nil)
	if st != 200 {
		t.Fatalf("gửi custom steps: %d %s", st, raw)
	}
	v1 := rqResult(t, out, raw)
	id1 := v1["id"].(string)
	if v1["status"] != "pending" || v1["version"] != float64(1) || v1["policyVersion"] != float64(polVer) {
		t.Fatalf("phiếu custom sai: %s", raw)
	}
	stepsOut := v1["steps"].([]any)
	if len(stepsOut) != 2 {
		t.Fatalf("steps trả về phải 2: %s", raw)
	}
	st1 := stepsOut[0].(map[string]any)
	st2 := stepsOut[1].(map[string]any)
	if st1["label"] != "Kế toán trước" || st1["state"] != "active" || st2["label"] != "Quản lý sau" || st2["state"] != "waiting" {
		t.Fatalf("snapshot order/label/state sai: %s", raw)
	}
	if st1["approvers"].([]any)[0].(map[string]any)["id"] != uAppr2 || st1["approvers"].([]any)[0].(map[string]any)["name"] != "Duyệt Hai" {
		t.Fatalf("step1 approver sai: %s", raw)
	}
	if len(st2["approvers"].([]any)) != 2 || stepApproverID(st2, 0) != uAppr1 || stepApproverID(st2, 1) != uAdmin {
		t.Fatalf("step2 approvers sai: %s", raw)
	}
	if got := rqCount(t, pool, "select count(*) from request_approval_steps where request_id=$1::bigint", id1); got != 2 {
		t.Fatalf("DB snapshot thiếu bước: %d", got)
	}
	// Replay cùng key+nội dung; khác nội dung (kể cả bỏ steps) -> conflict.
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", body1, nil)
	if st != 200 || rqResult(t, out, raw)["id"] != id1 {
		t.Fatalf("replay custom phải trả cùng id: %d %s", st, raw)
	}
	changedSteps := []any{map[string]any{"label": "Nhãn khác", "approverIds": []any{uAppr2}}}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", rqsStepBody("advance", key1, changedSteps), nil)
	if st != 409 || rqCode(out) != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("cùng key khác steps phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", rqsStepBody("advance", key1, nil), nil)
	if st != 409 || rqCode(out) != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("cùng key bỏ steps phải 409 conflict: %d %s", st, raw)
	}
	// Concurrent cùng key+payload custom.
	concKey := wbUUID(t)
	concBody := rqsStepBody("advance", concKey, goodSteps)
	var wg sync.WaitGroup
	ids := make([]string, 6)
	stats := make([]int, 6)
	raws := make([]string, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			st, raw := rqDo(srv, "POST", "/api/v1/workbench/requests", "rqReq", concBody)
			stats[i], raws[i] = st, raw
			if st == 200 {
				var o map[string]any
				_ = json.Unmarshal([]byte(raw), &o)
				if m, ok := o["result"].(map[string]any); ok {
					ids[i], _ = m["id"].(string)
				}
			}
		}(i)
	}
	wg.Wait()
	for i := 0; i < 6; i++ {
		if stats[i] != 200 || ids[i] == "" || (i > 0 && ids[i] != ids[0]) {
			t.Fatalf("concurrent custom #%d: %d %s", i, stats[i], raws[i])
		}
	}
	if got := rqCount(t, pool, "select count(*) from request_approval_steps where request_id=$1::bigint", ids[0]); got != 2 {
		t.Fatalf("concurrent custom tạo steps lặp: %d", got)
	}
	// Legacy vắng steps vẫn lấy mẫu policy và tương thích.
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", rqsStepBody("advance", wbUUID(t), nil), nil)
	if st != 200 {
		t.Fatalf("legacy vắng steps: %d %s", st, raw)
	}
	legacy := rqResult(t, out, raw)
	if len(legacy["steps"].([]any)) != 2 || legacy["steps"].([]any)[0].(map[string]any)["label"] != "Quản lý" {
		t.Fatalf("legacy phải dùng mẫu policy: %s", raw)
	}

	// 6. Snapshot bất biến khi policy đổi.
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "rqAdmin", rqPolicyBody(true, polVer, rqStep("Người mới", uStaff2)), nil)
	if st != 200 {
		t.Fatalf("đổi policy: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+id1, "rqReq", "", nil)
	if st != 200 || rqResult(t, out, raw)["policyVersion"] != float64(polVer) {
		t.Fatalf("policyVersion snapshot bị đổi: %d %s", st, raw)
	}
	oldView := rqResult(t, out, raw)
	if oldView["steps"].([]any)[0].(map[string]any)["label"] != "Kế toán trước" ||
		oldView["steps"].([]any)[1].(map[string]any)["approvers"].([]any)[0].(map[string]any)["id"] != uAppr1 {
		t.Fatalf("snapshot cũ bị đổi theo policy mới: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+id1+"/decision", "rqStaff2", `{"version":1,"decision":"approve"}`, nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("người policy mới không được duyệt phiếu cũ: %d %s", st, raw)
	}

	// 7. Quyết định đúng người bước active, CAS, không tự duyệt.
	decPath := "/api/v1/workbench/requests/" + id1 + "/decision"
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqReq", `{"version":1,"decision":"approve"}`, nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("tự duyệt phải 403: %d %s", st, raw)
	}
	for _, tok := range []string{"rqAppr1", "rqStaff2", "rqB"} {
		st, out, raw = rqDoH(t, srv, "POST", decPath, tok, `{"version":1,"decision":"approve"}`, nil)
		if st != 404 || rqCode(out) != "NOT_FOUND" {
			t.Fatalf("người chưa tới lượt/không được giao %s phải 404: %d %s", tok, st, raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqAppr2", `{"version":9,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("version cũ phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqAppr2", `{"version":1,"decision":"reject"}`, nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("reject thiếu lý do phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqAppr2", `{"version":1,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("appr2 duyệt bước 1: %d %s", st, raw)
	}
	mid := rqResult(t, out, raw)
	if mid["status"] != "pending" || mid["version"] != float64(2) || mid["steps"].([]any)[1].(map[string]any)["state"] != "active" {
		t.Fatalf("sau bước 1 sai: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqAppr2", `{"version":2,"decision":"approve"}`, nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("người bước cũ không được duyệt bước 2: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqAppr1", `{"version":2,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("appr1 duyệt bước 2: %d %s", st, raw)
	}
	done := rqResult(t, out, raw)
	if done["status"] != "approved" || done["version"] != float64(3) || len(done["timeline"].([]any)) != 3 {
		t.Fatalf("hoàn tất sai: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", decPath, "rqAdmin", `{"version":3,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("phiếu đã xong phải 409: %d %s", st, raw)
	}

	// 8. Bước có nhiều người: người thứ hai trong bước active vẫn duyệt được.
	multiKey := wbUUID(t)
	multiSteps := []any{
		map[string]any{"label": "Bước 1", "approverIds": []any{uAppr1}},
		map[string]any{"label": "Bước 2", "approverIds": []any{uAppr2, uAdmin}},
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", rqsStepBody("advance", multiKey, multiSteps), nil)
	if st != 200 {
		t.Fatalf("gửi multi steps: %d %s", st, raw)
	}
	multiID := rqResult(t, out, raw)["id"].(string)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+multiID+"/decision", "rqAppr1", `{"version":1,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("multi bước 1: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+multiID+"/decision", "rqAdmin", `{"version":2,"decision":"approve","note":"OK"}`, nil)
	if st != 200 || rqResult(t, out, raw)["status"] != "approved" {
		t.Fatalf("multi người thứ hai duyệt bước 2: %d %s", st, raw)
	}

	// 9. Quyền Duyệt bị thu hồi sau khi giao bước: người trong bước active không duyệt được nữa (403).
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "rqAdmin",
		rqPolicyBody(true, 4, rqStep("Quản lý", uAppr1)), nil)
	if st != 200 {
		t.Fatalf("cập nhật policy advance cho ca thu quyền: %d %s", st, raw)
	}
	revokeKey := wbUUID(t)
	revokeBody := rqsStepBody("advance", revokeKey, []any{map[string]any{"label": "Có quyền", "approverIds": []any{uApproveGrant}}})
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "rqReq", revokeBody, nil)
	if st != 200 {
		t.Fatalf("tạo phiếu cho người có quyền Duyệt: %d %s", st, raw)
	}
	revokeID := rqResult(t, out, raw)["id"].(string)
	if _, err := pool.Exec(ctx, `update access_grants set grants=$2::jsonb where company_id=$1::uuid and user_id=$3::uuid`,
		ctA, `{"banlamviec":{"main":["view","create"]}}`, uApproveGrant); err != nil {
		t.Fatal(err)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+revokeID+"/decision", "rqGrant", `{"version":1,"decision":"approve"}`, nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("người bị thu quyền Duyệt phải 403 khi quyết định: %d %s", st, raw)
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where id=$1::bigint and status='pending'", revokeID); got != 1 {
		t.Fatalf("phiếu không được đổi trạng thái khi thiếu quyền Duyệt")
	}
}

func stepApproverID(step map[string]any, idx int) string {
	arr, _ := step["approvers"].([]any)
	if idx >= len(arr) {
		return ""
	}
	m, _ := arr[idx].(map[string]any)
	id, _ := m["id"].(string)
	return id
}
