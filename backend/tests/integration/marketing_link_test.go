package integration

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Nối người thêm tay với tài khoản trên database thật: việc, giờ làm chuyển sang tài khoản; công ty khác cùng tên không bị đụng.
func TestMarketingNoiNguoi_DB(t *testing.T) {
	e := newMktEnv(t)
	add := func(company, head string) (staff, task string) {
		staff = e.one(`insert into marketing_staff (company_id, staff_name, position_key) values ($1, 'ZZ Tay', 'media') returning id::text`, company)
		task = e.one(`insert into marketing_tasks (company_id, title, page_key, type_key, status, deadline, completed_at)
			values ($1, 'ZZ việc cũ', 'decox', 'post', 'approved', '2025-12-10', '2025-12-10 10:00+07') returning id::text`, company)
		e.exec(`insert into marketing_task_members (task_id, user_name, member_role) values ($1, 'ZZ Tay', 'doer')`, task)
		e.exec(`insert into marketing_task_sessions (task_id, user_name, started_at, ended_at)
			values ($1, 'ZZ Tay', '2025-12-10 08:00+07', '2025-12-10 09:00+07')`, task)
		return staff, task
	}
	staffA, taskA := add(e.a, "a_head")
	_, taskB := add(e.b, "b_head")
	unlinked := func(task string) string {
		return e.one(`select (select count(*) from marketing_task_members where task_id = $1 and user_id is null)::text ||
			(select count(*) from marketing_task_sessions where task_id = $1 and user_id is null)::text`, task)
	}

	list := e.must("GET", "/marketing/staff", "a_head", "")
	if list.Val("canLink") != true {
		t.Errorf("canLink: %v", list.Val("canLink"))
	}
	seen := ""
	for _, x := range jsval.AsArray(list.Val("staff")) {
		if m := jsval.AsMap(x); m.Val("name") == "ZZ Tay" {
			seen = jsval.Str(m.Val("updatedAt"))
		}
	}
	path := "/marketing/staff/" + staffA + "/link"
	body := `{"userId":"` + e.id["a_my"] + `","updatedAt":"` + seen + `"}`
	if code, _, raw := e.call("POST", path, "a_my", body); code != 403 {
		t.Errorf("nhân viên: %d %s", code, raw)
	}
	if code, _, raw := e.call("POST", path, "b_head", body); code == 200 || unlinked(taskA) != "11" {
		t.Errorf("công ty B: %d %s", code, raw)
	}
	if r := e.must("POST", path, "a_head", body); r.Val("tasks") != 1.0 {
		t.Errorf("số việc: %v", r)
	}
	if got := unlinked(taskA); got != "00" {
		t.Errorf("công ty A còn dòng chưa chuyển: %s", got)
	}
	if got := unlinked(taskB); got != "11" {
		t.Errorf("công ty B bị đụng: %s", got)
	}
	r := e.must("GET", "/marketing/performance?from=2025-12-01&to=2025-12-31", "a_my", "")
	mine := jsval.AsMap(jsval.AsArray(r.Val("staff"))[0])
	if mine.Val("points") != 1.0 || mine.Val("hours") != 1.0 {
		t.Errorf("nhân viên xem điểm cũ: %v", mine)
	}
	if code, _, raw := e.call("POST", path, "a_head", body); code == 200 || strings.Contains(raw, `"tasks"`) {
		t.Errorf("nối lần hai: %d %s", code, raw)
	}
}
