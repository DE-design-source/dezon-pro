package integration

import (
	"net/url"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Xoá, hoàn tác, lịch sử, page và loại việc qua HTTP trên database thật: đúng quyền, không lẫn công ty, làm cùng lúc chỉ một bên được,
// xoá công ty sạch mọi bảng.
func TestMarketingXoaLichSuPage_DB(t *testing.T) {
	e := newMktEnv(t)
	js := func(v any) string { s, _ := omap.MarshalString(omap.Of("v", v)); return s }
	p := e.task("ZZ xoá", "a_my")
	id := p[strings.LastIndex(p, "/")+1:]
	e.must("POST", p+"/start", "a_my", "")
	e.must("POST", p+"/comments", "a_my", `{"text":"ZZ chào"}`)
	before := e.must("GET", p, "a_lead", "")
	seen := "?updatedAt=" + url.QueryEscape(jsval.Str(before.Val("updatedAt"))) // "...+00:00": dấu + phải mã hoá

	state := `select (select count(*) from marketing_task_events)::text || '/' || (select count(*) from marketing_tasks where deleted_at is not null)::text ||
		'/' || (select count(*) from marketing_pages)::text || '/' || (select count(*) from marketing_task_types)::text`
	e.refuse("DELETE", p+seen, "", state, map[string]int{"a_my": 403, "a_ngoai": 403, "a_khac": 403, "b_lead": 404, "": 401})
	e.refuse("DELETE", p+"?updatedAt=2020-01-01T00:00:00.000Z", "", state, map[string]int{"a_lead": 409})
	e.refuse("DELETE", p, "", state, map[string]int{"a_lead": 400})
	const page, kind = `{"name":"ZZ Page mới","team":"THAU","code":""}`, `{"name":"ZZ Reels","points":3}`
	for path, body := range map[string]string{"/marketing/pages": page, "/marketing/types": kind} {
		e.refuse("POST", path, body, state, map[string]int{"a_my": 403, "a_khac": 403, "": 401})
	}

	e.must("DELETE", p+seen, "a_lead2", "")
	e.refuse("GET", p, "", state, map[string]int{"a_lead": 404, "a_my": 404})
	e.refuse("POST", p+"/start", "", state, map[string]int{"a_my": 404})
	e.refuse("POST", p+"/restore", "", state, map[string]int{"a_my": 403, "b_lead": 404, "": 401})
	if l := js(e.must("GET", "/marketing/tasks", "a_my", "").Val("tasks")); l != `{"v":[]}` {
		t.Errorf("danh sách còn việc đã xoá: %s", l)
	}
	if n := e.one(`select count(*)::text from marketing_task_sessions where task_id = $1 and ended_at is null`, id); n != "0" {
		t.Errorf("xoá xong còn %s đồng hồ chạy", n)
	}
	after := e.must("POST", p+"/restore", "a_lead", "")
	for _, k := range []string{"title", "status", "assignees", "comments", "submissions", "deadline"} {
		if js(after.Val(k)) != js(before.Val(k)) {
			t.Errorf("hoàn tác, %s: %s, trước đó %s", k, js(after.Val(k)), js(before.Val(k)))
		}
	}
	var lines []string
	for _, x := range jsval.AsArray(after.Val("history")) {
		m := jsval.AsMap(x)
		lines = append(lines, jsval.Str(jsval.AsMap(m.Val("by")).Val("name"))+": "+jsval.Str(m.Val("text")))
	}
	if got := strings.Join(lines, "|"); got != "Lê ZZLead: hoàn tác xoá|Đỗ ZZLeadhai: xoá việc|Trần ZZMy: bắt đầu làm|Lê ZZLead: tạo việc" {
		t.Errorf("lịch sử: %s", got)
	}
	e.exec(`update marketing_tasks set deleted_at = now() - interval '31 seconds' where id = $1`, id)
	e.refuse("POST", p+"/restore", "", state, map[string]int{"a_lead": 409})

	// hai lead thêm cùng tên cùng lúc: đúng một dòng; công ty B không thấy và không dùng được
	both := func(calls ...func() int) (ok int) {
		var wg sync.WaitGroup
		codes := make([]int, len(calls))
		for i, f := range calls {
			wg.Add(1)
			go func() { defer wg.Done(); codes[i] = f() }()
		}
		wg.Wait()
		for _, c := range codes {
			if c == 200 {
				ok++
			} else if c != 409 && c != 404 {
				t.Errorf("làm cùng lúc: mã %v", codes)
			}
		}
		return ok
	}
	send := func(method, path, tok, body string) func() int {
		return func() int { c, _, _ := e.call(method, path, tok, body); return c }
	}
	for path, body := range map[string]string{"/marketing/pages": page, "/marketing/types": kind} {
		if n := both(send("POST", path, "a_lead", body), send("POST", path, "a_lead2", strings.NewReplacer("Page mới", "PAGE MỚI", "Reels", "reels").Replace(body)), send("POST", path, "a_admin", body)); n != 1 {
			t.Errorf("%s: %d lần thêm được, muốn 1", path, n)
		}
	}
	l := e.must("GET", "/marketing/tasks", "a_my", "")
	last := func(k string) *omap.Map { v := jsval.AsArray(l.Val(k)); return jsval.AsMap(v[len(v)-1]) }
	newPage, newType := last("pages"), last("types")
	if newPage.Val("code") != "ZPM.F" || newType.Val("points") != 3.0 {
		t.Errorf("page, loại vừa thêm: %s %s", js(newPage), js(newType))
	}
	job := func(who string) string {
		return `{"title":"ZZ page mới","page":"` + jsval.Str(newPage.Val("id")) + `","type":"` + jsval.Str(newType.Val("id")) + `","assignees":["` + e.id[who] + `"],"deadline":"2026-12-30"}`
	}
	e.must("POST", "/marketing/tasks", "a_lead", job("a_my"))
	e.refuse("POST", "/marketing/tasks", job("b_lead"), `select count(*)::text from marketing_tasks`, map[string]int{"b_lead": 400})
	if b := js(e.must("GET", "/marketing/tasks", "b_lead", "").Val("pages")); b != `{"v":[{"id":"decox","name":"Decox","team":"BRANDS","code":"D.F"}]}` {
		t.Errorf("page của công ty B: %s", b)
	}

	// xoá cùng lúc với nộp duyệt: chỉ một bên được
	for range 5 {
		q := e.task("ZZ tranh nhau", "a_my")
		at := url.QueryEscape(jsval.Str(e.must("GET", q, "a_lead", "").Val("updatedAt")))
		if n := both(send("DELETE", q+"?updatedAt="+at, "a_lead", ""), send("POST", q+"/submit", "a_my", `{"lastVersion":0,"caption":"c"}`)); n != 1 {
			t.Errorf("xoá cùng lúc với nộp: %d bên được, muốn 1", n)
		}
	}

	// xoá công ty A qua service thật: không còn dòng nào, công ty B còn nguyên
	tok := tokSessions{"sup": &actor.Actor{UID: e.id["b_lead"], U: "zz_sup", R: "super"}}
	e.srv.Deps().Sessions.Set(tok)
	e.must("DELETE", "/companies/"+e.a, "sup", "")
	left := e.one(`select (select count(*) from marketing_tasks where company_id = $1)::text || '/' || (select count(*) from marketing_pages where company_id = $1)::text || '/' ||
		(select count(*) from marketing_task_types where company_id = $1)::text || '/' || (select count(*) from marketing_task_events where task_id = $2)::text`, e.a, id)
	if left != "0/0/0/0" {
		t.Errorf("xoá công ty còn dữ liệu: %s", left)
	}
	if n := e.one(`select count(*)::text from marketing_pages where company_id = $1`, e.b); n != "1" {
		t.Errorf("page của công ty B: %s", n)
	}
}
