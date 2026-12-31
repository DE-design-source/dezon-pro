package integration

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
)

func TestWorkbenchAdjustmentsDepartmentsCalendarAndHRSteps(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-adjust"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var ok bool
	if err := pool.QueryRow(ctx, `select exists(select 1 from information_schema.columns
		where table_schema='public' and table_name='workbench_personal_tasks' and column_name='department_id')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("database thử chưa migrate 0128_workbench_todo_department: %v", err)
	}
	if err := pool.QueryRow(ctx, `select exists(select 1 from pg_constraint where conrelid='public.workbench_personal_tasks'::regclass
		and conname='ck_workbench_personal_tasks_department_id')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("thiếu CHECK department_id: %v", err)
	}

	tag := strings.ToLower(wbUUID(t)[:8])
	mkCompany := func(s string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`,
			"ZZ WB ADJ "+s+" "+tag, "zz-wbadj-"+s+"-"+tag).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctA, ctB := mkCompany("a"), mkCompany("b")
	mkUnit := func(ct, key, label, kind string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind)
			values ($1::uuid,$2,$3,$4) returning id::text`, ct, key, label, kind).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	deptA := mkUnit(ctA, "zz_a", "Phòng A", "dept")
	deptA2 := mkUnit(ctA, "zz_a2", "Phòng A2", "dept")
	execA := mkUnit(ctA, "zz_exec", "Khối A", "exec")
	deptB := mkUnit(ctB, "zz_a", "Phòng B", "dept")
	_ = execA

	mkUser := func(ct, name, perms string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,company_id,permissions,full_name)
			values ($1,'x','staff',$2::uuid,$3,$1) returning id::text`, name, ct, perms).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	uAdminA := mkUser(ctA, "zz_wbadj_ha_"+tag, "banlamviec,hr")
	uEmpA := mkUser(ctA, "zz_wbadj_emp_"+tag, "banlamviec,hr")
	uEmp2A := mkUser(ctA, "zz_wbadj_emp2_"+tag, "banlamviec,hr")
	uNoHR := mkUser(ctA, "zz_wbadj_nohr_"+tag, "banlamviec")
	uCalA := mkUser(ctA, "zz_wbadj_cal_"+tag, "banlamviec,lich")
	uAdminB := mkUser(ctB, "zz_wbadj_hb_"+tag, "banlamviec,hr")
	mkProfile := func(ct, code, name, dept, uid, role string) string {
		var id string
		if err := pool.QueryRow(ctx, `insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role)
			values ($1::uuid,$2,$3,$4,'2026-01-01',$5::uuid,$6) returning id::text`, ct, code, name, dept, uid, role).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	empA := mkProfile(ctA, "ZZ_WBADJ_HA_"+tag, "HR A", "zz_a", uAdminA, "hradmin")
	_ = mkProfile(ctA, "ZZ_WBADJ_EMP_"+tag, "NV A", "zz_a", uEmpA, "employee")
	_ = mkProfile(ctA, "ZZ_WBADJ_EMP2_"+tag, "NV A2", "zz_a", uEmp2A, "employee")
	_ = mkProfile(ctB, "ZZ_WBADJ_HB_"+tag, "HR B", "zz_a", uAdminB, "hradmin")

	// Đơn HR của chính tài khoản hradmin, có bước kèm dữ liệu nhạy cảm phải bị lọc.
	var hrReqID string
	if err := pool.QueryRow(ctx, `insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		values ($1::bigint,'late',$2,'2026-12-29','2026-12-29','Lý do thử',$3::jsonb,$4::uuid,now()) returning id::text`,
		empA, "Đơn bí mật "+tag, `[{"name":"Quản lý bí mật","role":"Quản lý trực tiếp","state":"done","time":"29/12/2026 · 08:00","by":"zz_secret","note":"Ghi chú nội bộ"},{"name":"HR bí mật","role":"Nhân sự","state":"active"}]`, uAdminA).Scan(&hrReqID); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from workbench_personal_tasks where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_request_idempotency where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_requests where employee_id in (select id from hr_employees where company_id in ($1::uuid,$2::uuid))`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_employees where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from hr_org_units where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id in ($1::uuid,$2::uuid) or username like 'zz_wbadj_%'`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id in ($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid)`, uAdminA, uEmpA, uEmp2A, uNoHR, uCalA, uAdminB)
		_, _ = pool.Exec(ctx, `delete from users where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(ctx, `delete from companies where id in ($1::uuid,$2::uuid)`, ctA, ctB)
	})
	d.Sessions.Set(wbSessions{
		"adm":   {UID: uAdminA, U: "zz_wbadj_ha_" + tag, R: "staff", CT: ctA},
		"emp":   {UID: uEmpA, U: "zz_wbadj_emp_" + tag, R: "staff", CT: ctA},
		"emp2":  {UID: uEmp2A, U: "zz_wbadj_emp2_" + tag, R: "staff", CT: ctA},
		"nohr":  {UID: uNoHR, U: "zz_wbadj_nohr_" + tag, R: "staff", CT: ctA},
		"cal":   {UID: uCalA, U: "zz_wbadj_cal_" + tag, R: "staff", CT: ctA},
		"admB":  {UID: uAdminB, U: "zz_wbadj_hb_" + tag, R: "staff", CT: ctB},
		"super": {UID: uAdminA, U: "zz_wbadj_super_" + tag, R: "super", CT: ctA},
	})

	// 1) Bỏ lịch khỏi Workbench overview, giữ field rỗng; module Lịch riêng vẫn chạy.
	calFrom, calTo := "2026-12-29", "2026-12-30"
	st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/overview?from="+calFrom+"&to="+calTo, "cal", "")
	if st != 200 {
		t.Fatalf("overview cal: %d %s", st, raw)
	}
	ov := hrTestResult(t, out, raw)
	rawJSON, _ := json.Marshal(ov)
	raw = string(rawJSON)
	if !strings.Contains(raw, `"calendar":{"state":"forbidden"}`) || !strings.Contains(raw, `"salesAppointments":{"state":"forbidden"}`) {
		t.Fatalf("nguồn lịch phải forbidden: %s", raw)
	}
	if !strings.Contains(raw, `"agenda":[]`) || !strings.Contains(raw, `"invitationsShown":null`) {
		t.Fatalf("field lịch phải rỗng/null: %s", raw)
	}
	if strings.Contains(raw, `"Mở Lịch"`) {
		t.Fatalf("không trả dữ liệu/đích lịch: %s", raw)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/calendar/events?from="+calFrom+"&to="+calTo, "cal", "")
	if st != 200 {
		t.Fatalf("API Lịch riêng bị ảnh hưởng: %d %s", st, raw)
	}
	if _, ok := out["result"].(map[string]any); !ok {
		t.Fatalf("Lịch API result sai: %s", raw)
	}

	// 2) Danh sách phòng ban: quyền HR org + phạm vi; tenant/cross-tenant; không lộ đơn vị không phải dept.
	deptResp := func(tok string, wantStatus int) []map[string]any {
		t.Helper()
		st, out, raw := hrTestDo(t, srv, "GET", "/api/v1/workbench/departments", tok, "")
		if st != wantStatus {
			t.Fatalf("departments %s: %d %s", tok, st, raw)
		}
		if wantStatus != 200 {
			return nil
		}
		res := hrTestResult(t, out, raw)
		arr, _ := res["items"].([]any)
		items := make([]map[string]any, 0, len(arr))
		for _, x := range arr {
			m, ok := x.(map[string]any)
			if !ok {
				t.Fatalf("department item sai: %v", x)
			}
			items = append(items, m)
		}
		return items
	}
	hasDept := func(items []map[string]any, id, name string) bool {
		for _, m := range items {
			if m["id"] == id && m["name"] == name {
				return true
			}
		}
		return false
	}
	items := deptResp("adm", 200)
	if !hasDept(items, deptA, "Phòng A") || !hasDept(items, deptA2, "Phòng A2") || hasDept(items, execA, "Khối A") || hasDept(items, deptB, "Phòng B") {
		t.Fatalf("departments hradmin A sai: %v", items)
	}
	if items := deptResp("emp", 200); len(items) != 1 || !hasDept(items, deptA, "Phòng A") || hasDept(items, deptB, "Phòng B") {
		t.Fatalf("departments employee chỉ được phòng mình: %v", items)
	}
	deptResp("nohr", 403)
	if items := deptResp("admB", 200); len(items) != 1 || !hasDept(items, deptB, "Phòng B") || hasDept(items, deptA, "Phòng A") {
		t.Fatalf("departments tenant B sai: %v", items)
	}
	// Super dùng x-view-company phải lấy đúng tenant đang xem, không lẫn phòng ban tenant gốc.
	{
		req := httptest.NewRequest("GET", "/api/v1/workbench/departments", nil)
		req.Header.Set("Authorization", "Bearer super")
		req.Header.Set("x-view-company", ctB)
		rw := httptest.NewRecorder()
		srv.Engine().ServeHTTP(rw, req)
		if rw.Code != 200 {
			t.Fatalf("super view-company departments: %d %s", rw.Code, rw.Body.String())
		}
		var parsed struct {
			Result struct {
				Items []map[string]any `json:"items"`
			} `json:"result"`
		}
		if err := json.Unmarshal(rw.Body.Bytes(), &parsed); err != nil {
			t.Fatal(err)
		}
		if len(parsed.Result.Items) != 1 || !hasDept(parsed.Result.Items, deptB, "Phòng B") || hasDept(parsed.Result.Items, deptA, "Phòng A") {
			t.Fatalf("super view-company departments sai: %v (%s)", parsed.Result.Items, rw.Body.String())
		}
	}

	// 3) Todo: gán/giữ/xóa phòng; validate, CAS, quyền và dữ liệu cũ/không có quyền không lộ tên.
	mkTodo := func(tok, body string, want int) map[string]any {
		t.Helper()
		st, out, raw := hrTestDo(t, srv, "POST", "/api/v1/workbench/todos", tok, body)
		if st != want {
			t.Fatalf("POST todo %s: %d %s", body, st, raw)
		}
		if want != 200 {
			return nil
		}
		return hrTestResult(t, out, raw)
	}
	created := mkTodo("adm", `{"title":"Việc phòng A2","departmentId":"`+deptA2+`"}`, 200)
	todoID, _ := created["id"].(string)
	dep, _ := created["department"].(map[string]any)
	if todoID == "" || dep == nil || dep["id"] != deptA2 || dep["name"] != "Phòng A2" {
		t.Fatalf("todo tạo phòng sai: %v", created)
	}
	plain := mkTodo("adm", `{"title":"Việc không phòng"}`, 200)
	if plain["department"] != nil {
		t.Fatalf("todo không phòng phải null: %v", plain)
	}
	mkTodo("adm", `{"title":"Việc phòng khác","departmentId":"`+deptB+`"}`, 400)
	mkTodo("admB", `{"title":"Việc phòng tenant khác","departmentId":"`+deptA+`"}`, 400)
	mkTodo("emp", `{"title":"Việc phòng ngoài phạm vi","departmentId":"`+deptA2+`"}`, 400)
	mkTodo("adm", `{"title":"Việc đơn vị exec","departmentId":"`+execA+`"}`, 400)
	mkTodo("adm", `{"title":"Việc id sai","departmentId":123}`, 400)
	mkTodo("nohr", `{"title":"Việc không quyền HR","departmentId":"`+deptA+`"}`, 403)
	if out := mkTodo("nohr", `{"title":"Việc không phòng vẫn được"}`, 200); out["department"] != nil {
		t.Fatalf("nohr vẫn tạo được việc không phòng: %v", out)
	}
	// PATCH không gửi departmentId giữ nguyên; null xóa; gán lại; CAS cũ chặn và không đổi phòng.
	patchTodo := func(tok, id string, body map[string]any, want int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		st, out, raw := hrTestDo(t, srv, "PATCH", "/api/v1/workbench/todos/"+id, tok, string(b))
		if st != want {
			t.Fatalf("PATCH todo %v: %d %s", body, st, raw)
		}
		if want != 200 {
			return nil
		}
		return hrTestResult(t, out, raw)
	}
	up1 := patchTodo("adm", todoID, map[string]any{"version": 1, "title": "Đổi tên"}, 200)
	if up1["version"] != float64(2) || up1["department"] == nil {
		t.Fatalf("PATCH giữ phòng sai: %v", up1)
	}
	up2 := patchTodo("adm", todoID, map[string]any{"version": 2, "departmentId": nil}, 200)
	if up2["department"] != nil || up2["version"] != float64(3) {
		t.Fatalf("PATCH xóa phòng sai: %v", up2)
	}
	up3 := patchTodo("adm", todoID, map[string]any{"version": 3, "departmentId": deptA}, 200)
	if dep := up3["department"].(map[string]any); dep == nil || dep["id"] != deptA || up3["version"] != float64(4) {
		t.Fatalf("PATCH gán lại phòng sai: %v", up3)
	}
	patchTodo("adm", todoID, map[string]any{"version": 3, "departmentId": nil}, 409)
	if p := patchTodo("adm", todoID, map[string]any{"version": 4, "departmentId": deptA}, 200); p["department"] == nil {
		t.Fatalf("CAS cũ làm mất phòng: %v", p)
	}
	patchTodo("emp", todoID, map[string]any{"version": 5, "title": "Chiếm việc"}, 404)

	// 4) Mất quyền HR: việc cũ vẫn đọc/sửa được, department null, không lộ tên; DB vẫn giữ liên kết.
	var empTodo string
	if err := pool.QueryRow(ctx, `insert into workbench_personal_tasks(company_id,user_id,title,note,priority,is_done,version,department_id,created_at,updated_at)
		values ($1::uuid,$2::uuid,'Việc cũ emp','', 'med', false, 1, $3::bigint, now(), now()) returning id::text`, ctA, uEmpA, deptA).Scan(&empTodo); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `update users set permissions='banlamviec' where id=$1::uuid`, uEmpA); err != nil {
		t.Fatal(err)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/todos?status=all", "emp", "")
	if st != 200 || strings.Contains(raw, "Phòng A") || !strings.Contains(raw, "Việc cũ emp") {
		t.Fatalf("mất quyền HR lộ tên hoặc chặn việc cũ: %d %s", st, raw)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/todos?status=all", "emp", "")
	empList := hrTestResult(t, out, raw)
	foundEmp := false
	for _, x := range empList["items"].([]any) {
		m := x.(map[string]any)
		if m["id"] == empTodo {
			foundEmp = true
			if m["department"] != nil {
				t.Fatalf("không có quyền xem phòng mà trả department: %s", raw)
			}
		}
	}
	if !foundEmp {
		t.Fatalf("không thấy việc cũ của emp: %s", raw)
	}
	if p := patchTodo("emp", empTodo, map[string]any{"version": 1, "title": "Vẫn sửa được"}, 200); p["department"] != nil {
		t.Fatalf("sửa việc cũ khi mất quyền phòng lộ department: %v", p)
	}
	// Đổi tên phòng: response đọc lại tên hiện hành (không lưu snapshot cũ trong todo).
	var renameTodo string
	if err := pool.QueryRow(ctx, `insert into workbench_personal_tasks(company_id,user_id,title,note,priority,is_done,version,department_id,created_at,updated_at)
		values ($1::uuid,$2::uuid,'Việc đổi tên phòng','', 'med', false, 1, $3::bigint, now(), now()) returning id::text`, ctA, uAdminA, deptA2).Scan(&renameTodo); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `update hr_org_units set label=$2 where id=$1::bigint`, deptA2, "Phòng A2 đổi tên"); err != nil {
		t.Fatal(err)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/todos?status=all", "adm", "")
	if st != 200 || !strings.Contains(raw, "Phòng A2 đổi tên") || !strings.Contains(raw, renameTodo) {
		t.Fatalf("đổi tên phòng chưa phản ánh trong todo: %d %s", st, raw)
	}
	// Phòng bị xoá: việc cũ vẫn đọc/sửa, không lộ tên.
	if _, err := pool.Exec(ctx, `delete from hr_org_units where id=$1::bigint`, deptA2); err != nil {
		t.Fatal(err)
	}
	var afterDel map[string]any
	// adm còn tạo phòng A? todoID đang gắn deptA, dùng một todo gắn deptA2 mới tạo trước khi xoá không cần; kiểm tra việc gắn deptA bị xoá thật.
	if _, err := pool.Exec(ctx, `update workbench_personal_tasks set department_id=$1::bigint where id=$2::bigint`, deptA2, todoID); err != nil {
		t.Fatal(err)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/todos?status=all", "adm", "")
	if st != 200 || strings.Contains(raw, "Phòng A2") {
		t.Fatalf("phòng xoá vẫn lộ tên: %d %s", st, raw)
	}
	for _, x := range hrTestResult(t, out, raw)["items"].([]any) {
		m := x.(map[string]any)
		if m["id"] == todoID {
			afterDel = m
		}
	}
	if afterDel == nil || afterDel["department"] != nil {
		t.Fatalf("việc phòng đã xoá phải department null: %v", afterDel)
	}
	if p := patchTodo("adm", todoID, map[string]any{"version": 4, "title": "Sửa sau khi phòng xoá"}, 200); p["department"] != nil {
		t.Fatalf("sửa việc phòng xoá lộ department: %v", p)
	}

	// 5) Steps HR: chỉ {order,state} thật; không tên/vai trò/ghi chú/by; giữ quyền HR.
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?limit=100", "adm", "")
	if st != 200 {
		t.Fatalf("GET HR requests: %d %s", st, raw)
	}
	itemsRaw := hrTestResult(t, out, raw)["items"]
	var foundSteps map[string]any
	for _, x := range itemsRaw.([]any) {
		m := x.(map[string]any)
		if m["id"] == hrReqID {
			foundSteps = m
		}
	}
	if foundSteps == nil {
		t.Fatalf("không thấy đơn HR: %s", raw)
	}
	steps, ok := foundSteps["steps"].([]any)
	if !ok || len(steps) != 2 {
		t.Fatalf("steps sai: %v", foundSteps["steps"])
	}
	wantSteps := []struct {
		order float64
		state string
	}{{1, "done"}, {2, "active"}}
	for i, w := range wantSteps {
		m := steps[i].(map[string]any)
		if len(m) != 2 || m["order"] != w.order || m["state"] != w.state {
			t.Fatalf("step %d sai: %v", i, m)
		}
	}
	if strings.Contains(raw, "Quản lý bí mật") || strings.Contains(raw, "HR bí mật") || strings.Contains(raw, "Ghi chú nội bộ") || strings.Contains(raw, "zz_secret") {
		t.Fatalf("steps lộ tên/vai trò/ghi chú: %s", raw)
	}
	st, out, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests?limit=100", "emp2", "")
	if st != 200 || strings.Contains(raw, hrReqID) || strings.Contains(raw, "Đơn bí mật") {
		t.Fatalf("emp2 thấy đơn/steps người khác: %d %s", st, raw)
	}
	st, _, raw = hrTestDo(t, srv, "GET", "/api/v1/workbench/hr/requests", "nohr", "")
	if st != 403 {
		t.Fatalf("thiếu quyền HR phải 403: %d %s", st, raw)
	}
}
