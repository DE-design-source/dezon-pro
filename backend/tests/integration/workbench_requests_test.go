package integration

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
)

func rqTestDB(t *testing.T) (*server.Server, string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	return server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: t.TempDir(), VendorDir: t.TempDir(), AppVer: "wb-rq"}}), url
}

func rqDoH(t *testing.T, srv *server.Server, method, path, tok, body string, headers map[string]string) (int, map[string]any, string) {
	t.Helper()
	var rdr *strings.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	} else {
		rdr = strings.NewReader("")
	}
	r := httptest.NewRequest(method, path, rdr)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	srv.Engine().ServeHTTP(w, r)
	raw := w.Body.String()
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out, raw
}

func rqDo(srv *server.Server, method, path, tok, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	srv.Engine().ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func rqResult(t *testing.T, out map[string]any, raw string) map[string]any {
	t.Helper()
	m, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("thiếu result: %s", raw)
	}
	return m
}

func rqCode(out map[string]any) string {
	c, _ := out["code"].(string)
	return c
}

func rqBody(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func rqPolicyBody(enabled bool, version int, steps ...map[string]any) string {
	if steps == nil {
		steps = []map[string]any{}
	}
	return rqBody(map[string]any{"enabled": enabled, "version": version, "steps": steps})
}

func rqStep(label string, ids ...string) map[string]any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return map[string]any{"label": label, "approverIds": out}
}

func rqFindType(t *testing.T, res map[string]any, typ string) map[string]any {
	t.Helper()
	arr, _ := res["types"].([]any)
	for _, x := range arr {
		m, _ := x.(map[string]any)
		if m != nil && m["type"] == typ {
			return m
		}
	}
	t.Fatalf("catalog thiếu type %s: %v", typ, res)
	return nil
}

func TestWorkbenchRequestsCenterEndToEnd(t *testing.T) {
	srv, _ := rqTestDB(t)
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
	if err := pool.QueryRow(ctx, `select exists(select 1 from schema_migrations where version='0130')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("schema_migrations thiếu 0130: %v", err)
	}

	tag := strings.ToLower(wbUUID(t)[:8])
	ctA, ctB, ctC := rqCompany(t, pool, "a", tag), rqCompany(t, pool, "b", tag), rqCompany(t, pool, "c", tag)
	uStaffA := rqUser(t, pool, ctA, "staffa", "staff", "banlamviec", "Nhân viên A", true)
	uStaff2A := rqUser(t, pool, ctA, "staff2a", "staff", "banlamviec", "Nhân viên A2", true)
	uAppr1A := rqUser(t, pool, ctA, "appr1a", "staff", "banlamviec", "Duyệt 1 A", true)
	uAppr2A := rqUser(t, pool, ctA, "appr2a", "staff", "banlamviec", "Duyệt 2 A", true)
	uAdminA := rqUser(t, pool, ctA, "admina", "admin", "", "Quản trị A", true)
	uNoPermA := rqUser(t, pool, ctA, "noperm", "staff", "", "Không quyền", true)
	uInactiveA := rqUser(t, pool, ctA, "inactivea", "staff", "banlamviec", "Người nghỉ", false)
	uStaffB := rqUser(t, pool, ctB, "staffb", "staff", "banlamviec", "Nhân viên B", true)
	uApprB := rqUser(t, pool, ctB, "apprb", "staff", "banlamviec", "Duyệt B", true)
	uAdminB := rqUser(t, pool, ctB, "adminb", "admin", "", "Quản trị B", true)
	uSuper := rqUser(t, pool, ctA, "superr", "super", "", "Super", true)
	allUsers := []string{uStaffA, uStaff2A, uAppr1A, uAppr2A, uAdminA, uNoPermA, uInactiveA, uStaffB, uApprB, uAdminB, uSuper}
	allCos := []string{ctA, ctB, ctC}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id = any($1::uuid[]) or username like $2`, allCos, "zz_rq_%"+tag+"%")
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id = any($1::uuid[])`, allUsers)
		_, _ = pool.Exec(ctx, `delete from notifications where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from users where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from companies where id = any($1::uuid[])`, allCos)
	})
	d.Sessions.Set(wbSessions{
		"staffA":  {UID: uStaffA, U: "zz_rq_staffa_" + tag, R: "staff", CT: ctA},
		"staff2A": {UID: uStaff2A, U: "zz_rq_staff2a_" + tag, R: "staff", CT: ctA},
		"appr1A":  {UID: uAppr1A, U: "zz_rq_appr1a_" + tag, R: "staff", CT: ctA},
		"appr2A":  {UID: uAppr2A, U: "zz_rq_appr2a_" + tag, R: "staff", CT: ctA},
		"adminA":  {UID: uAdminA, U: "zz_rq_admina_" + tag, R: "admin", CT: ctA},
		"noperm":  {UID: uNoPermA, U: "zz_rq_noperm_" + tag, R: "staff", CT: ctA},
		"staffB":  {UID: uStaffB, U: "zz_rq_staffb_" + tag, R: "staff", CT: ctB},
		"apprB":   {UID: uApprB, U: "zz_rq_apprb_" + tag, R: "staff", CT: ctB},
		"adminB":  {UID: uAdminB, U: "zz_rq_adminb_" + tag, R: "admin", CT: ctB},
		"superA":  {UID: uSuper, U: "zz_rq_superr_" + tag, R: "super", CT: ctA},
		"superNo": {UID: uSuper, U: "zz_rq_superr_" + tag, R: "super", CT: nil},
	})

	// 1. Mặc định tắt: catalog đủ 8 loại, chưa gửi được.
	st, out, raw := rqDoH(t, srv, "GET", "/api/v1/workbench/requests/catalog", "", "", nil)
	if st != 401 || rqCode(out) != "NOAUTH" {
		t.Fatalf("catalog thiếu phiên: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/catalog", "noperm", "", nil)
	if st != 403 {
		t.Fatalf("catalog thiếu N21: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/catalog", "staffA", "", nil)
	if st != 200 {
		t.Fatalf("catalog staff: %d %s", st, raw)
	}
	cat := rqResult(t, out, raw)
	types, _ := cat["types"].([]any)
	if len(types) != 8 {
		t.Fatalf("catalog phải đủ 8 loại: %d", len(types))
	}
	for _, x := range types {
		m := x.(map[string]any)
		if m["configured"] != false || m["canSubmit"] != false || m["reasonCode"] != "POLICY_NOT_CONFIGURED" {
			t.Fatalf("catalog mặc định sai: %v", m)
		}
	}
	if strings.Contains(raw, "Duyệt 1 A") || strings.Contains(raw, uAppr1A) || strings.Contains(raw, "password") {
		t.Fatalf("catalog lộ dữ liệu người duyệt/PII: %s", raw)
	}
	st, _, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "staffA", "", nil)
	if st != 403 {
		t.Fatalf("staff đọc policies phải 403: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "adminA", "", nil)
	if st != 200 {
		t.Fatalf("admin đọc policies: %d %s", st, raw)
	}
	pol := rqResult(t, out, raw)
	if len(pol["types"].([]any)) != 8 {
		t.Fatalf("policies phải trả 8 loại: %s", raw)
	}
	accts := pol["accounts"].([]any)
	if len(accts) < 4 {
		t.Fatalf("policies thiếu danh bạ active: %s", raw)
	}
	for _, a := range accts {
		am := a.(map[string]any)
		if am["id"] == uInactiveA || am["id"] == uStaffB {
			t.Fatalf("accounts lẫn tài khoản inactive/khác công ty: %v", am)
		}
		if am["email"] != nil || am["password_hash"] != nil {
			t.Fatalf("accounts lộ PII: %v", am)
		}
	}
	advKey0 := wbUUID(t)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "5000000"}, "reason": "Chưa cấu hình", "idempotencyKey": advKey0}), nil)
	if st != 409 || rqCode(out) != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("gửi khi chưa cấu hình phải 409 POLICY_NOT_CONFIGURED: %d %s", st, raw)
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("chưa cấu hình vẫn ghi đơn: %d", got)
	}

	// 2. Cấu hình policy: validate cross-tenant/inactive, version CAS; admin B riêng.
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA", rqPolicyBody(true, 0, rqStep("Bước 1", uApprB)), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("approver khác công ty phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA", rqPolicyBody(true, 0, rqStep("Bước 1", uInactiveA)), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("approver inactive phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA", rqPolicyBody(true, 0), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("bật nhưng không có bước phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA", rqPolicyBody(true, 1, rqStep("Bước 1", uAppr1A)), nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("version khi chưa có row phải 409: %d %s", st, raw)
	}
	advPolicyBody := rqPolicyBody(true, 0, rqStep("Quản lý trực tiếp", uAppr1A), rqStep("Kế toán", uAppr2A), rqStep("Giám đốc", uAdminA))
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA", advPolicyBody, nil)
	if st != 200 {
		t.Fatalf("tạo policy advance: %d %s", st, raw)
	}
	pOut := rqResult(t, out, raw)
	if pOut["version"] != float64(1) || len(pOut["steps"].([]any)) != 3 {
		t.Fatalf("policy advance trả sai: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminB", rqPolicyBody(true, 0, rqStep("Duyệt B", uApprB)), nil)
	if st != 200 {
		t.Fatalf("tạo policy B: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA", rqPolicyBody(true, 0, rqStep("Cũ", uAppr1A)), nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("version cũ phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/not_a_type", "adminA", rqPolicyBody(true, 0, rqStep("A", uAppr1A)), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("type lạ phải 400: %d %s", st, raw)
	}

	// 3. Policy chỉ có người gửi: configured=true nhưng canSubmit=false, POST bị chặn.
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/resignation", "adminA", rqPolicyBody(true, 0, rqStep("Tự duyệt", uStaffA)), nil)
	if st != 200 {
		t.Fatalf("tạo policy resignation self: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/catalog", "staffA", "", nil)
	if st != 200 {
		t.Fatalf("catalog self policy: %d %s", st, raw)
	}
	resCat := rqFindType(t, rqResult(t, out, raw), "resignation")
	if resCat["configured"] != true || resCat["canSubmit"] != false || resCat["reasonCode"] != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("self policy catalog sai: %v", resCat)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "resignation", "fields": map[string]any{"leaveDate": "2027-01-31"}, "idempotencyKey": wbUUID(t)}), nil)
	if st != 409 || rqCode(out) != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("tự gửi policy chỉ người gửi phải 409: %d %s", st, raw)
	}

	// 4. Cấu hình đủ 7 loại còn lại; business_trip có staffA trong bước 1 để kiểm snapshot loại người gửi.
	policySteps := map[string][]map[string]any{
		"attendance_explain": {rqStep("Quản lý", uAppr1A), rqStep("Nhân sự", uAppr2A)},
		"business_trip":      {rqStep("Quản lý", uStaffA, uAppr1A), rqStep("Kế toán", uAppr2A)},
		"reimbursement":      {rqStep("Quản lý", uAppr1A), rqStep("Kế toán", uAppr2A)},
		"payment_request":    {rqStep("Quản lý", uAppr1A), rqStep("Kế toán", uAppr2A)},
		"purchase_request":   {rqStep("Quản lý", uAppr1A), rqStep("Kế toán", uAppr2A)},
		"equipment_request":  {rqStep("Quản lý", uAppr1A), rqStep("IT", uAppr2A)},
	}
	for typ, steps := range policySteps {
		st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/"+typ, "adminA", rqPolicyBody(true, 0, steps...), nil)
		if st != 200 {
			t.Fatalf("tạo policy %s: %d %s", typ, st, raw)
		}
	}
	// resignation đã v1 self-only -> cập nhật v2 hợp lệ.
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/resignation", "adminA", rqPolicyBody(true, 1, rqStep("Quản lý", uAppr1A), rqStep("Nhân sự", uAppr2A)), nil)
	if st != 200 {
		t.Fatalf("cập nhật policy resignation: %d %s", st, raw)
	}

	// 5. Tạo đủ 8 loại bằng staffA.
	advKey := wbUUID(t)
	advBody := rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "5000000"}, "reason": "Tạm ứng công tác", "idempotencyKey": advKey})
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", advBody, nil)
	if st != 200 {
		t.Fatalf("tạo advance: %d %s", st, raw)
	}
	adv := rqResult(t, out, raw)
	advID := adv["id"].(string)
	if adv["status"] != "pending" || adv["version"] != float64(1) || adv["requesterName"] != "Nhân viên A" || adv["type"] != "advance" ||
		adv["policyVersion"] != float64(1) || adv["title"] != "Tạm ứng — 5.000.000 đ" || adv["canDecide"] != false {
		t.Fatalf("advance trả sai: %s", raw)
	}
	if len(adv["steps"].([]any)) != 3 || len(adv["timeline"].([]any)) != 1 {
		t.Fatalf("advance steps/timeline sai: %s", raw)
	}
	firstStep := adv["steps"].([]any)[0].(map[string]any)
	if firstStep["state"] != "active" || firstStep["approvers"].([]any)[0].(map[string]any)["id"] != uAppr1A {
		t.Fatalf("step1 sai: %s", raw)
	}
	advanceFields := adv["fields"].(map[string]any)
	if advanceFields["amount"] != "5000000" || advanceFields["from"] != "2026-12-31" {
		t.Fatalf("fields advance sai: %v", advanceFields)
	}

	// Các loại còn lại, kèm tham chiếu tạm ứng hợp lệ.
	type tc struct {
		typ, key string
		fields   map[string]any
		reason   *string
	}
	reason := "Lý do thử"
	validCases := []tc{
		{"attendance_explain", wbUUID(t), map[string]any{"from": "2026-12-30", "start": "08:05", "end": "17:30"}, &reason},
		{"business_trip", wbUUID(t), map[string]any{"place": "Công trường Lô B12", "from": "2026-12-31", "to": "2027-01-02", "amount": "3000000"}, &reason},
		{"reimbursement", wbUUID(t), map[string]any{"from": "2026-12-31", "amount": "1200000", "advanceRefId": advID}, &reason},
		{"payment_request", wbUUID(t), map[string]any{"payee": "Công ty Thép Hòa Phát", "amount": "2500000", "from": "2027-01-05"}, &reason},
		{"purchase_request", wbUUID(t), map[string]any{"item": "Máy đo khoảng cách laser", "qty": "2 cái", "from": "2027-01-10"}, &reason},
		{"equipment_request", wbUUID(t), map[string]any{"kind": "Laptop", "item": "Laptop Revit RAM 32GB", "from": "2027-01-15"}, &reason},
		{"resignation", wbUUID(t), map[string]any{"leaveDate": "2027-01-31", "handoverNote": "Bàn giao hồ sơ dự án A"}, nil},
	}
	idsByType := map[string]string{"advance": advID}
	for _, c := range validCases {
		body := map[string]any{"type": c.typ, "fields": c.fields, "idempotencyKey": c.key}
		if c.reason != nil {
			body["reason"] = *c.reason
		}
		st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", rqBody(body), nil)
		if st != 200 {
			t.Fatalf("tạo %s: %d %s", c.typ, st, raw)
		}
		v := rqResult(t, out, raw)
		idsByType[c.typ] = v["id"].(string)
		if v["type"] != c.typ || v["status"] != "pending" || v["version"] != float64(1) || v["canDecide"] != false {
			t.Fatalf("%s trả sai: %s", c.typ, raw)
		}
		if c.typ == "business_trip" {
			st0 := v["steps"].([]any)[0].(map[string]any)
			apps := st0["approvers"].([]any)
			if len(apps) != 1 || apps[0].(map[string]any)["id"] != uAppr1A {
				t.Fatalf("business_trip phải loại staffA khỏi snapshot approvers: %s", raw)
			}
		}
		if c.typ == "reimbursement" && v["fields"].(map[string]any)["advanceRefId"] != advID {
			t.Fatalf("reimbursement advanceRefId sai: %s", raw)
		}
		if c.typ == "purchase_request" && v["fields"].(map[string]any)["amount"] != nil {
			t.Fatalf("purchase_request amount optional phải null: %s", raw)
		}
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA); got != 8 {
		t.Fatalf("phải có 8 phiếu A, được %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from request_advances where request_id=$1::bigint", advID); got != 1 {
		t.Fatalf("thiếu detail advance: %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from request_events where request_id=$1::bigint", advID); got != 1 {
		t.Fatalf("thiếu event created: %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from notifications where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("không được tạo thông báo giả: %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from purchase_orders where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("không được tạo đơn mua: %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from it_assets where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("không được tạo tài sản: %d", got)
	}

	// Tham chiếu tạm ứng của người khác / sai loại / cross tenant bị từ chối.
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staff2A",
		rqBody(map[string]any{"type": "reimbursement", "fields": map[string]any{"from": "2026-12-31", "amount": "1", "advanceRefId": advID}, "reason": "x", "idempotencyKey": wbUUID(t)}), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("advanceRefId người khác phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "reimbursement", "fields": map[string]any{"from": "2026-12-31", "amount": "1", "advanceRefId": idsByType["payment_request"]}, "reason": "x", "idempotencyKey": wbUUID(t)}), nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("advanceRefId sai loại phải 400: %d %s", st, raw)
	}

	// Strict payload HTTP.
	badBodies := []string{
		`{"type":"advance","fields":{"from":"2026-12-31","amount":1000},"reason":"x","idempotencyKey":"` + wbUUID(t) + `"}`,
		`{"type":"advance","fields":{"from":"2026-12-31","amount":"1000"},"reason":"x","idempotencyKey":"` + wbUUID(t) + `","companyId":"x"}`,
		`{"type":"advance","fields":{"from":"2026-12-31","amount":"1000","status":"approved"},"reason":"x","idempotencyKey":"` + wbUUID(t) + `"}`,
		`{"type":"advance","fields":{"from":"2026-12-31","amount":"1000"},"reason":"x"}`,
		`{"type":"advance","fields":{"from":"2026-12-31","amount":"1000"},"idempotencyKey":"` + wbUUID(t) + `"}`,
	}
	for _, b := range badBodies {
		st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", b, nil)
		want := "INVALID_INPUT"
		if strings.Contains(b, `"amount":"1000"}`) && !strings.Contains(b, `"idempotencyKey"`) {
			want = "IDEMPOTENCY_KEY_REQUIRED"
		}
		if st != 400 || rqCode(out) != want {
			t.Fatalf("bad body %s: %d %s", b, st, raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "noperm",
		rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "1000"}, "reason": "x", "idempotencyKey": wbUUID(t)}), nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("noperm tạo phải 403: %d %s", st, raw)
	}

	// 6. Idempotency: replay cùng key+payload; khác payload conflict; không thêm audit/dòng.
	beforeAudit := rqCount(t, pool, "select count(*) from audit_logs where company_id=$1::uuid", ctA)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", advBody, nil)
	if st != 200 || rqResult(t, out, raw)["id"] != advID {
		t.Fatalf("replay advance: %d %s", st, raw)
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA); got != 8 {
		t.Fatalf("replay tạo thêm phiếu: %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from audit_logs where company_id=$1::uuid", ctA); got != beforeAudit {
		t.Fatalf("replay ghi audit thêm: %d -> %d", beforeAudit, got)
	}
	diffKeyBody := rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "6000000"}, "reason": "Tạm ứng công tác", "idempotencyKey": advKey})
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", diffKeyBody, nil)
	if st != 409 || rqCode(out) != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("cùng key khác payload phải 409: %d %s", st, raw)
	}

	// Concurrent same key+payload: chỉ một phiếu, mọi request 200 cùng id.
	concKey := wbUUID(t)
	concBody := rqBody(map[string]any{"type": "purchase_request", "fields": map[string]any{"item": "Concurrent", "qty": "1", "from": "2027-01-10"}, "reason": "Đồng thời", "idempotencyKey": concKey})
	beforeSub := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA)
	const workers = 8
	var wg sync.WaitGroup
	statuses := make([]int, workers)
	raws := make([]string, workers)
	ids := make([]string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			st, raw := rqDo(srv, "POST", "/api/v1/workbench/requests", "staffA", concBody)
			statuses[i], raws[i] = st, raw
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
	wantConcID := ""
	for i := 0; i < workers; i++ {
		if statuses[i] != 200 || ids[i] == "" {
			t.Fatalf("concurrent %d: %d %s", i, statuses[i], raws[i])
		}
		if wantConcID == "" {
			wantConcID = ids[i]
		}
		if ids[i] != wantConcID {
			t.Fatalf("concurrent trả id khác: %v", ids)
		}
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ctA); got != beforeSub+1 {
		t.Fatalf("concurrent tạo %d phiếu, muốn 1", got-beforeSub)
	}
	if got := rqCount(t, pool, "select count(*) from request_idempotency where company_id=$1::uuid and idempotency_key=$2::uuid", ctA, concKey); got != 1 {
		t.Fatalf("concurrent idempotency rows = %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from request_events where request_id=$1::bigint", wantConcID); got != 1 {
		t.Fatalf("concurrent events = %d, muốn 1", got)
	}

	// 7. Mine/inbox/detail/IDOR.
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?limit=100", "staffA", "", nil)
	if st != 200 {
		t.Fatalf("mine staffA: %d %s", st, raw)
	}
	mine := rqResult(t, out, raw)
	items := mine["items"].([]any)
	if len(items) != 9 {
		t.Fatalf("mine staffA phải 9 phiếu (8+concurrent), được %d: %s", len(items), raw)
	}
	for _, x := range items {
		if x.(map[string]any)["requesterId"] != uStaffA {
			t.Fatalf("mine lẫn người khác: %v", x)
		}
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?status=pending&limit=100", "staffA", "", nil)
	if st != 200 || len(rqResult(t, out, raw)["items"].([]any)) != 9 {
		t.Fatalf("mine pending phải 9: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?status=approved", "staffA", "", nil)
	if st != 200 || len(rqResult(t, out, raw)["items"].([]any)) != 0 {
		t.Fatalf("mine approved ban đầu phải rỗng: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine", "staff2A", "", nil)
	if st != 200 || len(rqResult(t, out, raw)["items"].([]any)) != 0 {
		t.Fatalf("mine staff2A phải rỗng: %d %s", st, raw)
	}
	// Phân trang cursor limit=2.
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?limit=2", "staffA", "", nil)
	if st != 200 {
		t.Fatalf("mine limit 2: %d %s", st, raw)
	}
	page1 := rqResult(t, out, raw)
	if len(page1["items"].([]any)) != 2 || page1["nextCursor"] == nil {
		t.Fatalf("page1 sai: %s", raw)
	}
	cur := page1["nextCursor"].(string)
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?limit=2&cursor="+cur, "staffA", "", nil)
	if st != 200 || len(rqResult(t, out, raw)["items"].([]any)) != 2 {
		t.Fatalf("page2 sai: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?limit=2&cursor="+cur, "staff2A", "", nil)
	if st != 400 || rqCode(out) != "INVALID_CURSOR" {
		t.Fatalf("cursor khác user phải INVALID_CURSOR: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?limit=2&status=approved&cursor="+cur, "staffA", "", nil)
	if st != 400 || rqCode(out) != "INVALID_CURSOR" {
		t.Fatalf("cursor khác filter phải INVALID_CURSOR: %d %s", st, raw)
	}

	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+advID, "staffA", "", nil)
	if st != 200 || rqResult(t, out, raw)["id"] != advID {
		t.Fatalf("owner detail advance: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+advID, "appr1A", "", nil)
	if st != 200 || rqResult(t, out, raw)["canDecide"] != true {
		t.Fatalf("appr1 detail advance: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+advID, "appr2A", "", nil)
	if st != 200 || rqResult(t, out, raw)["canDecide"] != false {
		t.Fatalf("appr2 detail advance phải xem được snapshot nhưng canDecide=false: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+advID, "adminA", "", nil)
	if st != 200 {
		t.Fatalf("admin detail: %d %s", st, raw)
	}
	for _, tok := range []string{"staff2A", "staffB"} {
		st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+advID, tok, "", nil)
		if st != 404 || rqCode(out) != "NOT_FOUND" {
			t.Fatalf("IDOR %s phải 404: %d %s", tok, st, raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/999999999999", "staffA", "", nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("id không tồn tại phải 404: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/abc", "staffA", "", nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("id sai phải 400: %d %s", st, raw)
	}

	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/inbox", "appr1A", "", nil)
	if st != 200 {
		t.Fatalf("inbox appr1: %d %s", st, raw)
	}
	inbox := rqResult(t, out, raw)["items"].([]any)
	foundAdv := false
	for _, x := range inbox {
		m := x.(map[string]any)
		if m["id"] == advID {
			foundAdv = true
			if m["canDecide"] != true || m["requesterId"] != uStaffA {
				t.Fatalf("inbox adv sai: %v", m)
			}
		}
	}
	if !foundAdv {
		t.Fatalf("inbox appr1 thiếu advance: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/inbox", "appr2A", "", nil)
	if st != 200 || strings.Contains(raw, `"id":"`+advID+`"`) {
		t.Fatalf("inbox appr2 không được có adv step1: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/inbox", "staffA", "", nil)
	if st != 200 || len(rqResult(t, out, raw)["items"].([]any)) != 0 {
		t.Fatalf("inbox staffA không được có phiếu mình: %d %s", st, raw)
	}

	// 8. Quyết định: từ chối self/không phải người giao, stale, thiếu note; duyệt bước 1; từ chối bước 2.
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", "staffA", `{"version":1,"decision":"approve"}`, nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("tự duyệt phải 403: %d %s", st, raw)
	}
	for _, tok := range []string{"staff2A", "appr2A", "staffB"} {
		st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", tok, `{"version":1,"decision":"approve"}`, nil)
		if st != 404 || rqCode(out) != "NOT_FOUND" {
			t.Fatalf("người không được giao %s phải 404: %d %s", tok, st, raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", "appr1A", `{"version":9,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("version cũ phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", "appr1A", `{"version":1,"decision":"reject"}`, nil)
	if st != 400 || rqCode(out) != "INVALID_INPUT" {
		t.Fatalf("reject thiếu note phải 400: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", "appr1A", `{"version":1,"decision":"approve","note":"  Đồng ý  "}`, nil)
	if st != 200 {
		t.Fatalf("appr1 duyệt: %d %s", st, raw)
	}
	dec1 := rqResult(t, out, raw)
	if dec1["status"] != "pending" || dec1["version"] != float64(2) {
		t.Fatalf("sau bước 1 sai: %s", raw)
	}
	steps := dec1["steps"].([]any)
	if steps[0].(map[string]any)["state"] != "done" || steps[0].(map[string]any)["decidedBy"].(map[string]any)["id"] != uAppr1A ||
		steps[0].(map[string]any)["note"] != "Đồng ý" || steps[1].(map[string]any)["state"] != "active" {
		t.Fatalf("step sau duyệt 1 sai: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/inbox", "appr1A", "", nil)
	if st != 200 || strings.Contains(raw, `"id":"`+advID+`"`) {
		t.Fatalf("appr1 inbox phải hết adv: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/inbox", "appr2A", "", nil)
	if st != 200 || !strings.Contains(raw, `"id":"`+advID+`"`) {
		t.Fatalf("appr2 inbox phải có adv: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", "appr2A", `{"version":2,"decision":"reject","note":"Thiếu chứng từ"}`, nil)
	if st != 200 {
		t.Fatalf("appr2 từ chối: %d %s", st, raw)
	}
	dec2 := rqResult(t, out, raw)
	if dec2["status"] != "rejected" || dec2["version"] != float64(3) || dec2["resolvedAt"] == nil {
		t.Fatalf("sau reject sai: %s", raw)
	}
	steps = dec2["steps"].([]any)
	if steps[1].(map[string]any)["state"] != "rejected" || steps[2].(map[string]any)["state"] != "skipped" {
		t.Fatalf("reject phải skipped bước sau: %s", raw)
	}
	if len(dec2["timeline"].([]any)) != 3 {
		t.Fatalf("timeline reject phải 3: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+advID+"/decision", "appr2A", `{"version":3,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("phiếu kết thúc phải 409: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?status=rejected&limit=100", "staffA", "", nil)
	if st != 200 || !strings.Contains(raw, `"id":"`+advID+`"`) {
		t.Fatalf("mine rejected thiếu adv: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/mine?status=pending&limit=100", "staffA", "", nil)
	if st != 200 || strings.Contains(raw, `"id":"`+advID+`"`) {
		t.Fatalf("mine pending còn adv rejected: %d %s", st, raw)
	}

	// 9. Duyệt đủ 3 bước -> approved.
	adv2Key := wbUUID(t)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2027-01-05", "amount": "2000000"}, "reason": "Duyệt đủ", "idempotencyKey": adv2Key}), nil)
	if st != 200 {
		t.Fatalf("tạo advance2: %d %s", st, raw)
	}
	adv2ID := rqResult(t, out, raw)["id"].(string)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+adv2ID+"/decision", "appr1A", `{"version":1,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("duyệt bước 1 advance2: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+adv2ID+"/decision", "appr2A", `{"version":2,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("duyệt bước 2 advance2: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/inbox", "adminA", "", nil)
	if st != 200 || !strings.Contains(raw, `"id":"`+adv2ID+`"`) {
		t.Fatalf("adminA inbox phải có advance2 step3: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+adv2ID+"/decision", "adminA", `{"version":3,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("duyệt bước 3 advance2: %d %s", st, raw)
	}
	app2 := rqResult(t, out, raw)
	if app2["status"] != "approved" || app2["version"] != float64(4) || app2["resolvedAt"] == nil || app2["canDecide"] != false {
		t.Fatalf("advance2 approved sai: %s", raw)
	}
	if ad := app2["steps"].([]any)[2].(map[string]any); ad["state"] != "done" || ad["decidedBy"].(map[string]any)["id"] != uAdminA {
		t.Fatalf("step3 approved sai: %s", raw)
	}

	// 10. Snapshot config: đổi equipment_request sau khi gửi, phiếu cũ giữ người cũ; phiếu mới dùng policy mới.
	eqOldID := idsByType["equipment_request"]
	st, out, raw = rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/equipment_request", "adminA", rqPolicyBody(true, 1, rqStep("Mới", uAppr2A)), nil)
	if st != 200 {
		t.Fatalf("đổi policy equipment: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+eqOldID, "staffA", "", nil)
	if st != 200 || rqResult(t, out, raw)["policyVersion"] != float64(1) ||
		rqResult(t, out, raw)["steps"].([]any)[0].(map[string]any)["approvers"].([]any)[0].(map[string]any)["id"] != uAppr1A {
		t.Fatalf("snapshot policy cũ bị đổi: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+eqOldID+"/decision", "appr2A", `{"version":1,"decision":"approve"}`, nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("approver policy mới không được duyệt phiếu cũ: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+eqOldID+"/decision", "appr1A", `{"version":1,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("approver snapshot cũ phải duyệt được: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "equipment_request", "fields": map[string]any{"kind": "Màn hình", "item": "Màn hình 27 inch", "from": "2027-01-20"}, "reason": "Mới", "idempotencyKey": wbUUID(t)}), nil)
	if st != 200 {
		t.Fatalf("tạo equipment mới: %d %s", st, raw)
	}
	eqNew := rqResult(t, out, raw)
	if eqNew["policyVersion"] != float64(2) || eqNew["steps"].([]any)[0].(map[string]any)["approvers"].([]any)[0].(map[string]any)["id"] != uAppr2A {
		t.Fatalf("policy mới chưa áp dụng: %s", raw)
	}

	// 11. Approver inactive: phiếu cũ giữ pending, không tự chuyển; người inactive bị 403; policy hết người khả dụng -> 409.
	payID := idsByType["payment_request"]
	if _, err := pool.Exec(ctx, `update users set is_active=false where id=$1::uuid`, uAppr1A); err != nil {
		t.Fatal(err)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+payID+"/decision", "appr1A", `{"version":1,"decision":"approve"}`, nil)
	if st != 403 || rqCode(out) != "FORBIDDEN" {
		t.Fatalf("approver inactive phải 403: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+payID, "staffA", "", nil)
	if st != 200 || rqResult(t, out, raw)["status"] != "pending" {
		t.Fatalf("phiếu phải giữ pending: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/catalog", "staffA", "", nil)
	attCat := rqFindType(t, rqResult(t, out, raw), "attendance_explain")
	if attCat["canSubmit"] != false || attCat["reasonCode"] != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("catalog khi thiếu người khả dụng sai: %v", attCat)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "attendance_explain", "fields": map[string]any{"from": "2026-12-30", "start": "08:00"}, "reason": "Mới", "idempotencyKey": wbUUID(t)}), nil)
	if st != 409 || rqCode(out) != "POLICY_NOT_CONFIGURED" {
		t.Fatalf("gửi khi thiếu người khả dụng phải 409: %d %s", st, raw)
	}
	if _, err := pool.Exec(ctx, `update users set is_active=true where id=$1::uuid`, uAppr1A); err != nil {
		t.Fatal(err)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+payID+"/decision", "appr1A", `{"version":1,"decision":"approve"}`, nil)
	if st != 200 {
		t.Fatalf("approver active lại duyệt được: %d %s", st, raw)
	}

	// 12. Concurrent CAS: 2 worker cùng version chỉ 1 thắng.
	concDecKey := wbUUID(t)
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA",
		rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2027-02-01", "amount": "1000000"}, "reason": "CAS", "idempotencyKey": concDecKey}), nil)
	if st != 200 {
		t.Fatalf("tạo advance CAS: %d %s", st, raw)
	}
	casID := rqResult(t, out, raw)["id"].(string)
	var cwg sync.WaitGroup
	cstatus := []int{}
	craw := []string{}
	var mu sync.Mutex
	for i := 0; i < 2; i++ {
		cwg.Add(1)
		go func() {
			defer cwg.Done()
			st, raw := rqDo(srv, "POST", "/api/v1/workbench/requests/"+casID+"/decision", "appr1A", `{"version":1,"decision":"approve"}`)
			mu.Lock()
			cstatus = append(cstatus, st)
			craw = append(craw, raw)
			mu.Unlock()
		}()
	}
	cwg.Wait()
	okN, conflictN := 0, 0
	for i, st := range cstatus {
		if st == 200 {
			okN++
		} else if st == 409 && strings.Contains(craw[i], `"VERSION_CONFLICT"`) {
			conflictN++
		} else {
			t.Fatalf("CAS kết quả lạ: %d %s", st, craw[i])
		}
	}
	if okN != 1 || conflictN != 1 {
		t.Fatalf("CAS muốn 1 thắng 1 conflict: %v", cstatus)
	}
	if got := rqCount(t, pool, "select count(*) from request_events where request_id=$1::bigint", casID); got != 2 {
		t.Fatalf("CAS event phải 2 (created+approved), được %d", got)
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where id=$1::bigint and version=2 and status='pending'", casID); got != 1 {
		t.Fatalf("CAS submission phải version 2 pending")
	}

	// 13. Cross-tenant + super view-company.
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffB",
		rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "7000000"}, "reason": "B", "idempotencyKey": wbUUID(t)}), nil)
	if st != 200 {
		t.Fatalf("tạo advance B: %d %s", st, raw)
	}
	advBID := rqResult(t, out, raw)["id"].(string)
	for _, c := range []struct{ tok, id string }{{"staffA", advBID}, {"appr1A", advBID}, {"adminA", advBID}, {"staffB", advID}, {"apprB", advID}, {"adminB", advID}} {
		st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+c.id, c.tok, "", nil)
		if st != 404 || rqCode(out) != "NOT_FOUND" {
			t.Fatalf("cross-tenant GET %s %s phải 404: %d %s", c.tok, c.id, st, raw)
		}
		st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+c.id+"/decision", c.tok, `{"version":1,"decision":"approve"}`, nil)
		if st != 404 || rqCode(out) != "NOT_FOUND" {
			t.Fatalf("cross-tenant decision %s %s phải 404: %d %s", c.tok, c.id, st, raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/catalog", "staffB", "", nil)
	if st != 200 {
		t.Fatalf("catalog B: %d %s", st, raw)
	}
	attB := rqFindType(t, rqResult(t, out, raw), "attendance_explain")
	if attB["configured"] != false || attB["canSubmit"] != false {
		t.Fatalf("policy A phải không lộ sang B: %v", attB)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "superA", "", map[string]string{"X-View-Company": ctB})
	if st != 200 {
		t.Fatalf("super view B policies: %d %s", st, raw)
	}
	if !strings.Contains(raw, `"apprB"`) && !strings.Contains(raw, uApprB) {
		// accounts only has id/name/username; kiểm policy advance của B có approver B
		polAdv := rqFindType(t, rqResult(t, out, raw), "advance")
		steps := polAdv["steps"].([]any)
		if len(steps) != 1 || steps[0].(map[string]any)["approverIds"].([]any)[0] != uApprB {
			t.Fatalf("super view B policy sai: %s", raw)
		}
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "superNo", "", nil)
	if st != 403 || rqCode(out) != "TENANT_REQUIRED" {
		t.Fatalf("super thiếu công ty phải TENANT_REQUIRED: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "adminB", "", nil)
	if st != 200 {
		t.Fatalf("admin B policies: %d %s", st, raw)
	}
	polBAdv := rqFindType(t, rqResult(t, out, raw), "advance")
	if len(polBAdv["steps"].([]any)) != 1 || polBAdv["steps"].([]any)[0].(map[string]any)["approverIds"].([]any)[0] != uApprB {
		t.Fatalf("policy B sai: %s", raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", "adminA", "", nil)
	polAAdv := rqFindType(t, rqResult(t, out, raw), "advance")
	if len(polAAdv["steps"].([]any)) != 3 || polAAdv["steps"].([]any)[0].(map[string]any)["approverIds"].([]any)[0] != uAppr1A {
		t.Fatalf("policy A bị lẫn B: %s", raw)
	}

	// 15. Không có thông báo giả sau toàn bộ luồng A.
	if got := rqCount(t, pool, "select count(*) from notifications where company_id=$1::uuid", ctA); got != 0 {
		t.Fatalf("phát sinh thông báo giả: %d", got)
	}
}

func rqCompany(t *testing.T, pool *pgxpool.Pool, s, tag string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `insert into companies(name, code) values ($1,$2) returning id::text`,
		"ZZ RQ "+s+" "+tag, "zz-rq-"+s+"-"+tag).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func rqCount(t *testing.T, pool *pgxpool.Pool, q string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", q, err)
	}
	return n
}

func rqUser(t *testing.T, pool *pgxpool.Pool, ct, suffix, role, perms, name string, active bool) string {
	t.Helper()
	tag := strings.ToLower(wbUUID(t)[:8])
	var id string
	if err := pool.QueryRow(context.Background(), `insert into users(username, password_hash, role, company_id, permissions, full_name, is_active)
		values ($1,'x',$2,$3::uuid,$4,$5,$6) returning id::text`,
		"zz_rq_"+suffix+"_"+tag, role, ct, perms, name, active).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
