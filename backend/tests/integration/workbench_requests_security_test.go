package integration

import (
	"context"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchRequestsDecisionAuthOrderAndTenantScope(t *testing.T) {
	srv, _ := rqTestDB(t)
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := strings.ToLower(wbUUID(t)[:8])

	ctA := rqCompany(t, pool, "secA", tag)
	ctB := rqCompany(t, pool, "secB", tag)
	uAdminA := rqUser(t, pool, ctA, "admina", "admin", "", "Quản trị A", true)
	uStaffA := rqUser(t, pool, ctA, "staffa", "staff", "banlamviec", "Nhân viên A", true)
	uAppr1A := rqUser(t, pool, ctA, "appr1a", "staff", "banlamviec", "Duyệt 1 A", true)
	uAppr2A := rqUser(t, pool, ctA, "appr2a", "staff", "banlamviec", "Duyệt 2 A", true)
	uOtherA := rqUser(t, pool, ctA, "othera", "staff", "banlamviec", "Người khác A", true)
	uInactiveA := rqUser(t, pool, ctA, "inactivea", "staff", "banlamviec", "Người nghỉ A", false)
	uSuper := rqUser(t, pool, ctA, "super", "super", "", "Super A", true)
	uSuperOff := rqUser(t, pool, ctA, "superoff", "super", "", "Super nghỉ", false)
	uAdminB := rqUser(t, pool, ctB, "adminb", "admin", "", "Quản trị B", true)
	uStaffB := rqUser(t, pool, ctB, "staffb", "staff", "banlamviec", "Nhân viên B", true)
	uApprB := rqUser(t, pool, ctB, "apprb", "staff", "banlamviec", "Duyệt B", true)

	allCos := []string{ctA, ctB}
	allUsers := []string{uAdminA, uStaffA, uAppr1A, uAppr2A, uOtherA, uInactiveA, uSuper, uSuperOff, uAdminB, uStaffB, uApprB}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id = any($1::uuid[])`, allUsers)
		_, _ = pool.Exec(ctx, `delete from notifications where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from users where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from companies where id = any($1::uuid[])`, allCos)
	})

	d.Sessions.Set(wbSessions{
		"adminA":    {UID: uAdminA, U: "zz_rq_admina_" + tag, R: "admin", CT: ctA},
		"staffA":    {UID: uStaffA, U: "zz_rq_staffa_" + tag, R: "staff", CT: ctA},
		"appr1A":    {UID: uAppr1A, U: "zz_rq_appr1a_" + tag, R: "staff", CT: ctA},
		"appr2A":    {UID: uAppr2A, U: "zz_rq_appr2a_" + tag, R: "staff", CT: ctA},
		"otherA":    {UID: uOtherA, U: "zz_rq_othera_" + tag, R: "staff", CT: ctA},
		"inactiveA": {UID: uInactiveA, U: "zz_rq_inactivea_" + tag, R: "staff", CT: ctA},
		"superA":    {UID: uSuper, U: "zz_rq_super_" + tag, R: "super", CT: ctA},
		"superOff":  {UID: uSuperOff, U: "zz_rq_superoff_" + tag, R: "super", CT: ctA},
		"adminB":    {UID: uAdminB, U: "zz_rq_adminb_" + tag, R: "admin", CT: ctB},
		"staffB":    {UID: uStaffB, U: "zz_rq_staffb_" + tag, R: "staff", CT: ctB},
		"apprB":     {UID: uApprB, U: "zz_rq_apprb_" + tag, R: "staff", CT: ctB},
	})

	putPolicy := func(tok, typ string, version int, steps ...map[string]any) {
		t.Helper()
		st, raw := rqDo(srv, "PUT", "/api/v1/workbench/requests/policies/"+typ, tok, rqPolicyBody(true, version, steps...))
		if st != 200 {
			t.Fatalf("policy %s %s: %d %s", tok, typ, st, raw)
		}
	}
	putPolicy("adminA", "advance", 0, rqStep("Bước 1", uAppr1A), rqStep("Bước 2", uAppr2A))
	putPolicy("adminA", "attendance_explain", 0, rqStep("Duyệt chung", uAppr1A, uAppr2A))
	putPolicy("adminB", "advance", 0, rqStep("Duyệt B", uApprB))

	create := func(tok string, body map[string]any) string {
		t.Helper()
		st, out, raw := rqDoH(t, srv, "POST", "/api/v1/workbench/requests", tok, rqBody(body), nil)
		if st != 200 {
			t.Fatalf("tạo %s: %d %s", tok, st, raw)
		}
		return rqResult(t, out, raw)["id"].(string)
	}
	advBody := func(key, amount string) map[string]any {
		return map[string]any{
			"type":           "advance",
			"fields":         map[string]any{"from": "2027-01-05", "amount": amount},
			"reason":         "Kiểm tra phân quyền",
			"idempotencyKey": key,
		}
	}
	reqA := create("staffA", advBody(wbUUID(t), "1000000"))
	reqB := create("staffB", advBody(wbUUID(t), "2000000"))

	decision := func(tok, id, body string, headers map[string]string) (int, map[string]any, string) {
		t.Helper()
		return rqDoH(t, srv, "POST", "/api/v1/workbench/requests/"+id+"/decision", tok, body, headers)
	}
	// 1. Chưa được giao bước active (hoặc không phải owner) phải 404/403 trước mọi so sánh version/trạng thái,
	// kể cả version cũ hay body sai; owner không tự duyệt.
	oracleCases := []struct {
		name, tok, id, body string
		headers             map[string]string
		wantStatus          int
		wantCode            string
	}{
		{"owner version cũ", "staffA", reqA, `{"version":999,"decision":"approve"}`, nil, 403, "FORBIDDEN"},
		{"người khác cùng công ty version cũ", "otherA", reqA, `{"version":999,"decision":"approve"}`, nil, 404, "NOT_FOUND"},
		{"người duyệt bước sau version cũ", "appr2A", reqA, `{"version":999,"decision":"approve"}`, nil, 404, "NOT_FOUND"},
		{"khác công ty version cũ", "staffB", reqA, `{"version":999,"decision":"approve"}`, nil, 404, "NOT_FOUND"},
		{"người khác body sai", "otherA", reqA, `{}`, nil, 404, "NOT_FOUND"},
		{"id không tồn tại body sai", "otherA", "999999999999", `{}`, nil, 404, "NOT_FOUND"},
		{"super cùng công ty không được giao", "superA", reqA, `{"version":999,"decision":"approve"}`, nil, 404, "NOT_FOUND"},
		{"super xem công ty B không được giao", "superA", reqB, `{"version":999,"decision":"approve"}`, map[string]string{"X-View-Company": ctB}, 404, "NOT_FOUND"},
	}
	for _, c := range oracleCases {
		st, out, raw := decision(c.tok, c.id, c.body, c.headers)
		if st != c.wantStatus || rqCode(out) != c.wantCode {
			t.Fatalf("%s: muốn %d %s, được %d %s", c.name, c.wantStatus, c.wantCode, st, raw)
		}
	}
	// Người được giao bước active vẫn nhận 409 khi version cũ.
	st, out, raw := decision("appr1A", reqA, `{"version":999,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("assignee version cũ phải 409: %d %s", st, raw)
	}
	// Duyệt bước 1: người cũ retry phải 409, người bước sau active nhận 409, người ngoài vẫn 404.
	st, out, raw = decision("appr1A", reqA, `{"version":1,"decision":"approve"}`, nil)
	if st != 200 || rqResult(t, out, raw)["version"] != float64(2) {
		t.Fatalf("duyệt bước 1: %d %s", st, raw)
	}
	st, out, raw = decision("appr1A", reqA, `{"version":1,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("người duyệt cũ retry version cũ phải 409: %d %s", st, raw)
	}
	st, out, raw = decision("appr1A", reqA, `{"version":2,"decision":"approve"}`, nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("người duyệt cũ version hiện tại nhưng không ở bước active phải 404: %d %s", st, raw)
	}
	st, out, raw = decision("appr2A", reqA, `{"version":1,"decision":"approve"}`, nil)
	if st != 409 || rqCode(out) != "VERSION_CONFLICT" {
		t.Fatalf("người duyệt active version cũ phải 409: %d %s", st, raw)
	}
	st, out, raw = decision("otherA", reqA, `{"version":2,"decision":"approve"}`, nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("người ngoài sau duyệt bước 1 phải 404: %d %s", st, raw)
	}
	// Từ chối bước 2 -> phiếu kết thúc; người ngoài vẫn 404 kể cả version cũ/đúng, owner 403.
	st, out, raw = decision("appr2A", reqA, `{"version":2,"decision":"reject","note":"Thiếu chứng từ"}`, nil)
	if st != 200 || rqResult(t, out, raw)["status"] != "rejected" {
		t.Fatalf("từ chối bước 2: %d %s", st, raw)
	}
	for _, c := range []struct {
		tok, body string
		want      int
		code      string
	}{
		{"appr2A", `{"version":3,"decision":"approve"}`, 409, "VERSION_CONFLICT"},
		{"appr1A", `{"version":3,"decision":"approve"}`, 409, "VERSION_CONFLICT"},
		{"otherA", `{"version":999,"decision":"approve"}`, 404, "NOT_FOUND"},
		{"staffA", `{"version":999,"decision":"approve"}`, 403, "FORBIDDEN"},
	} {
		st, out, raw = decision(c.tok, reqA, c.body, nil)
		if st != c.want || rqCode(out) != c.code {
			t.Fatalf("phiếu kết thúc %s: muốn %d %s, được %d %s", c.tok, c.want, c.code, st, raw)
		}
	}
	// Super xem công ty B đọc được chi tiết B; không có header thì 404.
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+reqB, "superA", "", map[string]string{"X-View-Company": ctB})
	if st != 200 || rqResult(t, out, raw)["id"] != reqB {
		t.Fatalf("super xem chi tiết B: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "GET", "/api/v1/workbench/requests/"+reqB, "superA", "", nil)
	if st != 404 || rqCode(out) != "NOT_FOUND" {
		t.Fatalf("super không header không được đọc B: %d %s", st, raw)
	}

	// 2. Policy list chỉ trả tài khoản active cùng công ty, tối thiểu id/name/username.
	checkAccounts := func(tok string, headers map[string]string, must, mustNot []string) {
		t.Helper()
		st, out, raw := rqDoH(t, srv, "GET", "/api/v1/workbench/requests/policies", tok, "", headers)
		if st != 200 {
			t.Fatalf("policies %s: %d %s", tok, st, raw)
		}
		res := rqResult(t, out, raw)
		accts, _ := res["accounts"].([]any)
		ids := map[string]bool{}
		for _, x := range accts {
			m := x.(map[string]any)
			badKey := false
			for k := range m {
				if k != "id" && k != "name" && k != "username" && k != "department" {
					badKey = true
				}
			}
			if badKey || m["id"] == nil || m["name"] == nil || m["username"] == nil {
				t.Fatalf("account lộ thêm trường/PII: %v", m)
			}
			if _, ok := m["department"].(string); !ok {
				t.Fatalf("account thiếu department chuỗi: %v", m)
			}
			ids[m["id"].(string)] = true
		}
		for _, id := range must {
			if !ids[id] {
				t.Fatalf("accounts thiếu %s: %v", id, ids)
			}
		}
		for _, id := range mustNot {
			if ids[id] {
				t.Fatalf("accounts lẫn khác công ty/inactive %s: %v", id, ids)
			}
		}
	}
	checkAccounts("superA", map[string]string{"X-View-Company": ctB},
		[]string{uApprB, uAdminB, uStaffB},
		[]string{uStaffA, uAdminA, uAppr1A, uAppr2A, uOtherA, uSuper, uInactiveA})
	checkAccounts("adminA", nil,
		[]string{uStaffA, uAdminA, uAppr1A, uAppr2A, uOtherA, uSuper},
		[]string{uApprB, uAdminB, uStaffB, uInactiveA})

	// 3. Tenant scope ở bảng con (steps/events/detail/idempotency) không lọt khi query bằng ngữ cảnh B.
	ctxA := tenant.With(ctx, tenant.Ctx{UID: uAppr1A, Role: "staff", CongTyID: ctA})
	ctxB := tenant.With(ctx, tenant.Ctx{UID: uApprB, Role: "staff", CongTyID: ctB})
	countRows := func(c context.Context, tbl, col string) int {
		t.Helper()
		rows, err := d.DB.Select(c, tbl, database.SelectOpt{Filter: database.Eq(col, reqA)})
		if err != nil {
			t.Fatalf("select %s: %v", tbl, err)
		}
		return len(rows)
	}
	if countRows(ctxA, "yc_don", "id") != 1 || countRows(ctxA, "yc_buoc", "don_id") < 1 ||
		countRows(ctxA, "yc_su_kien", "don_id") < 1 || countRows(ctxA, "yc_tam_ung", "don_id") != 1 ||
		countRows(ctxA, "yc_khoa_gui", "don_id") != 1 {
		t.Fatalf("ngữ cảnh A phải đọc được dữ liệu request của A")
	}
	if n := countRows(ctxB, "yc_don", "id"); n != 0 {
		t.Fatalf("yc_don lọt dữ liệu công ty A sang ngữ cảnh B: %d dòng", n)
	}
	for _, tbl := range []string{"yc_buoc", "yc_su_kien", "yc_tam_ung", "yc_khoa_gui"} {
		if n := countRows(ctxB, tbl, "don_id"); n != 0 {
			t.Fatalf("bảng con %s lọt dữ liệu công ty A sang ngữ cảnh B: %d dòng", tbl, n)
		}
	}

	// 4. Tài khoản inactive (kể cả super) bị 403 ở mọi route nghiệp vụ.
	for _, c := range []struct {
		method, path, tok, body string
	}{
		{"GET", "/api/v1/workbench/requests/catalog", "inactiveA", ""},
		{"GET", "/api/v1/workbench/requests/mine", "inactiveA", ""},
		{"GET", "/api/v1/workbench/requests/" + reqA, "inactiveA", ""},
		{"POST", "/api/v1/workbench/requests", "inactiveA", rqBody(advBody(wbUUID(t), "1000"))},
		{"POST", "/api/v1/workbench/requests/" + reqA + "/decision", "inactiveA", `{"version":1,"decision":"approve"}`},
		{"GET", "/api/v1/workbench/requests/policies", "superOff", ""},
	} {
		st, out, raw := rqDoH(t, srv, c.method, c.path, c.tok, c.body, nil)
		if st != 403 || rqCode(out) != "FORBIDDEN" {
			t.Fatalf("tài khoản inactive %s %s phải 403: %d %s", c.tok, c.path, st, raw)
		}
	}

	// 5. Hai người duyệt khác nhau trong cùng bước active race cùng version: 1 thắng, 1 VERSION_CONFLICT (không 404).
	attID := create("staffA", map[string]any{
		"type":           "attendance_explain",
		"fields":         map[string]any{"from": "2026-12-30", "start": "08:00"},
		"reason":         "Đua hai người duyệt",
		"idempotencyKey": wbUUID(t),
	})
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	raws := make([]string, 2)
	toks := []string{"appr1A", "appr2A"}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			statuses[i], raws[i] = rqDo(srv, "POST", "/api/v1/workbench/requests/"+attID+"/decision", toks[i], `{"version":1,"decision":"approve"}`)
		}(i)
	}
	wg.Wait()
	okN, conflictN := 0, 0
	for i, st := range statuses {
		if st == 200 {
			okN++
		} else if st == 409 && strings.Contains(raws[i], `"VERSION_CONFLICT"`) {
			conflictN++
		} else {
			t.Fatalf("race hai người duyệt lạ: %d %s", st, raws[i])
		}
	}
	if okN != 1 || conflictN != 1 {
		t.Fatalf("race hai người duyệt muốn 1 thắng 1 conflict: %v %v", statuses, raws)
	}

	// 6. Replay idempotent vẫn trả phiếu cũ sau khi policy bị tắt; cùng key khác payload vẫn conflict.
	replayKey := wbUUID(t)
	replayBody := advBody(replayKey, "3000000")
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", rqBody(replayBody), nil)
	if st != 200 {
		t.Fatalf("tạo replay: %d %s", st, raw)
	}
	replayID := rqResult(t, out, raw)["id"].(string)
	st, raw = rqDo(srv, "PUT", "/api/v1/workbench/requests/policies/advance", "adminA",
		rqPolicyBody(false, 1))
	if st != 200 {
		t.Fatalf("tắt policy advance: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", rqBody(replayBody), nil)
	if st != 200 || rqResult(t, out, raw)["id"] != replayID {
		t.Fatalf("replay sau khi tắt policy: %d %s", st, raw)
	}
	st, out, raw = rqDoH(t, srv, "POST", "/api/v1/workbench/requests", "staffA", rqBody(advBody(replayKey, "4000000")), nil)
	if st != 409 || rqCode(out) != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("replay khác payload phải conflict: %d %s", st, raw)
	}

	// 7. Query filter/cursor/mine vẫn strict.
	for _, path := range []string{
		"/api/v1/workbench/requests/mine?status=bad",
		"/api/v1/workbench/requests/mine?limit=0",
		"/api/v1/workbench/requests/mine?foo=1",
		"/api/v1/workbench/requests/mine?limit=1&limit=2",
	} {
		st, out, raw := rqDoH(t, srv, "GET", path, "staffA", "", nil)
		if st != 400 || rqCode(out) != "INVALID_INPUT" {
			t.Fatalf("query sai %s phải 400 INVALID_INPUT: %d %s", path, st, raw)
		}
	}
}
