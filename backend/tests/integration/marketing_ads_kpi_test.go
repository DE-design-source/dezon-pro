package integration

import (
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// KPI Ads qua HTTP trên database thật: thưởng theo khách thật của page phụ trách, chỉ Head, không lẫn công ty, cùng sửa, xoá công ty sạch bảng.
func TestMarketingKpiAds_DB(t *testing.T) {
	e := newMktEnv(t)
	t.Cleanup(func() { _, _ = e.pool.Exec(t.Context(), `delete from sales_leads where customer_name = 'ZZAds'`) })
	// hai quản trị của A, một của B; a_head là nhân viên có ô Tạo
	tokens := tokSessions{}
	for _, k := range []string{"a_head", "a_my"} {
		tokens[k] = &actor.Actor{UID: e.id[k], U: k, R: "staff", CT: e.a}
	}
	for k, ct := range map[string]string{"a_admin": e.a, "a_head2": e.a, "b_head": e.b} {
		e.exec(`update users set role = 'admin' where id = $1`, e.id[k])
		e.exec(`delete from access_grants where user_id = $1`, e.id[k])
		tokens[k] = &actor.Actor{UID: e.id[k], U: k, R: "admin", CT: ct}
	}
	e.srv.Deps().Sessions.Set(tokens)
	leads := func(company string, n int, at string) {
		e.exec(`insert into sales_leads (id, company_id, customer_name, phone, estimated_value_vnd, lead_source, stage, created_at)
			select (select coalesce(max(id), 0) from sales_leads) + g, $1, 'ZZAds', '0', 0, 'Facebook Decox', 'tiep-can', $3::timestamptz from generate_series(1, $2) g`, company, n, at)
	}
	leads(e.a, 40, "2025-12-31 23:30+07")
	leads(e.a, 5, "2026-01-01 00:30+07")
	leads(e.b, 7, "2025-12-10 10:00+07")

	const path = "/marketing/ads-kpi"
	id := jsval.Str(e.must("PUT", "/marketing/staff/accounts/"+e.id["a_vu"], "a_admin", `{"position":"ads"}`).Val("id"))
	e.must("PUT", "/marketing/salaries", "a_admin", `{"staffId":`+id+`,"month":"2025-11","amount":5000000,"kind":"month","was":null}`)
	body := func(key, value, was string) string {
		return `{"staffId":` + id + `,"month":"2025-12","key":"` + key + `","value":` + value + `,"was":` + was + `}`
	}
	const state = `select count(*)::text || coalesce(string_agg(min_leads::text || page_keys::text, ',' order by id), '') from marketing_ads_kpis`
	e.refuse("PUT", path, body("pages", `["decox"]`, `[]`), state, map[string]int{"a_head": 403, "a_my": 403, "": 401, "b_head": 404})
	e.refuse("GET", path+"?month=2025-12", "", state, map[string]int{"a_head": 403, "a_my": 403, "": 401})
	row := func(tok, month string) *omap.Map {
		t.Helper()
		l := jsval.AsArray(e.must("GET", path+"?month="+month, tok, "").Val("staff"))
		if len(l) != 1 {
			t.Fatalf("%s tháng %s: %d người", tok, month, len(l))
		}
		return jsval.AsMap(l[0])
	}
	e.must("PUT", path, "a_admin", body("pages", `["decox"]`, `[]`))
	if x := row("a_head2", "2025-12"); x.Val("leads") != 40.0 || x.Val("baseDue") != 5e6 || x.Val("bonus") != 9.25e6 {
		s, _ := omap.MarshalString(x)
		t.Errorf("40 lead: %s", s)
	}
	if x := row("a_admin", "2026-01"); x.Val("leads") != 5.0 || x.Val("baseDue") != 0.0 || x.Val("bonus") != 0.0 {
		t.Errorf("tháng 1: %v lead", x.Val("leads"))
	}
	if x := row("a_admin", "2025-11"); len(jsval.AsArray(x.Val("pages"))) != 0 {
		t.Error("tháng trước bị đổi")
	}
	if _, _, raw := e.call("GET", path+"?month=2025-12", "b_head", ""); strings.Contains(raw, "Vũ") || strings.Contains(raw, "9250000") {
		t.Errorf("công ty B thấy KPI của A: %s", raw)
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, tok := range []string{"a_admin", "a_head2"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _, _ = e.call("PUT", path, tok, body("min", []string{"41", "42"}[i], "30"))
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 609 {
		t.Errorf("cùng lúc: %v, muốn một 200 một 409", codes)
	}

	e.srv.Deps().Sessions.Set(tokSessions{"sup": &actor.Actor{UID: e.id["b_head"], U: "zz_sup", R: "super"}})
	e.must("DELETE", "/companies/"+e.a, "sup", "")
	if n := e.one(`select count(*)::text from marketing_ads_kpis k where not exists (select 1 from marketing_staff s where s.id = k.staff_id)`); n != "0" {
		t.Errorf("còn %s dòng mồ côi", n)
	}
}
