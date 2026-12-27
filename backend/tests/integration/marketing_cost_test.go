package integration

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Chi phí phát sinh qua HTTP trên database thật: người của việc ghi, người ngoài, không quyền và công ty khác bị từ chối mà không đổi gì;
// xoá đúng khoản; xoá tài khoản thì giữ tên; xoá việc thì khoản xoá theo.
func TestMarketingPhatSinh_DB(t *testing.T) {
	e := newMktEnv(t)
	p := e.task("ZZ phát sinh", "a_my")
	const body, state = `{"label":"Booking diễn viên","amount":44424552}`, `select coalesce(string_agg(id || ':' || amount, ',' order by id), '') from marketing_task_costs`
	first := func(tok string) (string, bool) {
		t.Helper()
		c := jsval.AsMap(jsval.AsArray(e.must("GET", p, tok, "").Val("costs"))[0])
		if c.Val("amount") != 44424552.0 || c.Val("label") != "Booking diễn viên" {
			t.Errorf("khoản: %v", c)
		}
		return jsval.Str(c.Val("id")), c.Val("canRemove") == true
	}

	e.refuse("POST", p+"/costs", body, state, map[string]int{"a_ngoai": 403, "a_khac": 403, "b_head": 404, "": 401})
	e.refuse("POST", p+"/costs", `{"label":"Khác","amount":0}`, state, map[string]int{"a_my": 400})
	e.must("POST", p+"/costs", "a_my", body)
	id, ok := first("a_my")
	if !ok {
		t.Error("người ghi không xoá được khoản của mình")
	}
	if _, ok = first("a_ngoai"); ok {
		t.Error("người ngoài việc xoá được")
	}
	e.refuse("DELETE", p+"/costs/"+id, "", state, map[string]int{"a_ngoai": 403, "a_khac": 403, "b_head": 404, "": 401})
	other := e.task("ZZ việc khác", "a_vu")
	e.refuse("DELETE", other+"/costs/"+id, "", state, map[string]int{"a_head": 409})
	if r := e.must("DELETE", p+"/costs/"+id, "a_head", ""); len(jsval.AsArray(r.Val("costs"))) != 0 {
		t.Errorf("chưa xoá: %v", r.Val("costs"))
	}

	e.must("POST", p+"/costs", "a_my", body)
	e.exec(`delete from access_grants where user_id = $1`, e.id["a_my"])
	e.exec(`delete from users where id = $1`, e.id["a_my"])
	c := jsval.AsMap(jsval.AsArray(e.must("GET", p, "a_head", "").Val("costs"))[0])
	if by := jsval.AsMap(c.Val("by")); by.Val("id") != nil || by.Val("name") != "Trần ZZMy" {
		t.Errorf("tài khoản đã xoá: %v", by)
	}
	e.exec(`delete from marketing_tasks where title = 'ZZ phát sinh' and company_id = $1`, e.a)
	if n := e.one(`select count(*)::text from marketing_task_costs where created_by_name = 'Trần ZZMy'`); n != "0" {
		t.Errorf("còn %s khoản của việc đã xoá", n)
	}
}

// Tab Chi phí trên database thật: chỉ tài khoản quản trị; số của công ty A không lộ sang B; cộng đúng khoản phát sinh, lương và chi tiêu ads.
func TestMarketingChiPhi_DB(t *testing.T) {
	e := newMktEnv(t)
	p := e.task("ZZ chi phí", "a_my")
	e.must("POST", p+"/costs", "a_my", `{"label":"Khác","amount":700000}`)
	e.must("POST", p+"/submit", "a_my", `{"lastVersion":0,"caption":"x"}`)
	e.must("POST", p+"/approve", "a_admin", `{"lastVersion":1,"stars":5}`)
	e.exec(`update marketing_tasks set completed_at = '2026-11-10 10:00+07' where company_id = $1`, e.a)
	e.exec(`update marketing_task_costs c set created_at = '2026-11-10 10:00+07' from marketing_tasks t where t.id = c.task_id and t.company_id = $1`, e.a)
	staff := e.one(`insert into marketing_staff (company_id, user_id, staff_name, position_key, team_key, status, updated_at) values ($1, $2, 'ZZ', 'media', 'ALL', 'work', now()) returning id::text`, e.a, e.id["a_my"])
	e.exec(`insert into marketing_salaries (staff_id, effective_month, pay_kind, amount, created_at) values ($1, '2026-10-01', 'month', 6000000, now())`, staff)
	e.exec(`insert into company_settings (company_id, setting_key, setting_value) values ($1, 'mkAds', '{"kenh":["Facebook Decox"],"ngay":[{"d":"2026-11-05","v":[250000]},{"d":"2026-12-05","v":[9]}]}')`, e.a)

	const path = "/marketing/costs?from=2026-11-01&to=2026-11-30"
	e.refuse("GET", path, "", `select '1'`, map[string]int{"a_head": 403, "a_my": 403, "a_khac": 403, "b_head": 403, "": 401})
	first := func(tok string) map[string]any {
		t.Helper()
		m := jsval.AsMap(jsval.AsArray(e.must("GET", path, tok, "").Val("rows"))[0])
		return map[string]any{"id": m.Val("id"), "staff": m.Val("staff"), "extra": m.Val("extra"), "ads": m.Val("ads"), "points": m.Val("points")}
	}
	for tok, want := range map[string]map[string]any{
		"a_admin": {"id": "decox", "staff": 6e6, "extra": 7e5, "ads": 250000.0, "points": 1.0},
		"b_admin": {"id": "decox", "staff": 0.0, "extra": 0.0, "ads": 0.0, "points": 0.0},
	} {
		got := first(tok)
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s.%s = %v, muốn %v", tok, k, got[k], v)
			}
		}
	}
}
