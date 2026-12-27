package integration

import (
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Giao việc cho CTV không có tài khoản trên database thật: chọn được, nộp thay, đúng người, không lẫn công ty, nối tài khoản.
func TestMarketingCtv_DB(t *testing.T) {
	e := newMktEnv(t)
	add := func(tok string) string {
		return jsval.Str(e.must("POST", "/marketing/staff", tok, `{"name":"ZZ Hoàng","position":"ctv","team":"ALL"}`).Val("id"))
	}
	one, two, other := add("a_head"), add("a_head"), add("b_head") // hai người cùng tên ở A, một ở B
	ctvs := jsval.AsArray(e.must("GET", "/marketing/members", "a_my", "").Val("ctvs"))
	if len(ctvs) != 2 || jsval.AsMap(ctvs[1]).Val("id") != "s:"+two {
		t.Fatalf("ctvs: %v", ctvs)
	}
	task := func(who string) string {
		return `{"title":"ZZ video","page":"decox","type":"video","contentBy":null,"deadline":"2026-12-30","assignees":["s:` + who + `"]}`
	}
	const state = `select (select count(*) from marketing_tasks)::text || '/' || (select count(*) from marketing_task_submissions)::text || (select count(*) from marketing_task_sessions)::text`
	e.refuse("POST", "/marketing/tasks", task(other), state, map[string]int{"a_head": 400})
	e.refuse("POST", "/marketing/tasks", task(one), state, map[string]int{"a_my": 403, "b_head": 400})

	path := "/marketing/tasks/" + jsval.Str(e.must("POST", "/marketing/tasks", "a_head", task(two)).Val("id"))
	send := `{"lastVersion":0,"items":[{"kind":"link","name":"","url":"https://drive.google.com/x"}]}`
	e.refuse("POST", path+"/submit", send, state, map[string]int{"a_my": 403, "b_head": 404, "": 401})
	e.refuse("POST", path+"/start", "", state, map[string]int{"a_head": 403})
	if d := e.must("GET", path, "a_head2", ""); d.Val("canSubmit") != true || d.Val("canWork") != false {
		t.Errorf("Head: canSubmit %v, canWork %v", d.Val("canSubmit"), d.Val("canWork"))
	}
	e.must("POST", path+"/submit", "a_head", send)
	d := e.must("POST", path+"/approve", "a_admin", `{"lastVersion":1,"stars":4}`)
	who := jsval.AsMap(jsval.AsArray(d.Val("assignees"))[0])
	if who.Val("id") != "s:"+two || who.Val("name") != "ZZ Hoàng" || len(jsval.AsArray(d.Val("sessions"))) != 0 {
		t.Errorf("việc sau khi duyệt: %v", who)
	}

	seenOf := func(id string) (seen string) {
		t.Helper()
		for _, x := range jsval.AsArray(e.must("GET", "/marketing/staff", "a_head", "").Val("staff")) {
			if m := jsval.AsMap(x); jsval.Str(m.Val("id")) == id {
				seen = jsval.Str(m.Val("updatedAt"))
			}
		}
		return seen
	}
	// vừa giao việc vừa nối cùng người đó: việc không được kẹt lại ở dòng đã gắn tài khoản
	for range 6 {
		id := add("a_head")
		e.exec(`delete from marketing_staff where user_id = $1`, e.id["a_my"])
		seen := seenOf(id)
		var wg sync.WaitGroup
		var made, linked int
		wg.Add(2)
		go func() {
			defer wg.Done()
			made, _, _ = e.call("POST", "/marketing/tasks", "a_head2", task(id))
		}()
		go func() {
			defer wg.Done()
			linked, _, _ = e.call("POST", "/marketing/staff/"+id+"/link", "a_head", `{"userId":"`+e.id["a_my"]+`","updatedAt":"`+seen+`"}`)
		}()
		wg.Wait()
		if linked != 200 || (made != 200 && made != 400) {
			t.Errorf("cùng lúc: giao %d, nối %d", made, linked)
		}
	}
	if n := e.one(`select count(*)::text from marketing_task_members m join marketing_staff s on s.id = m.staff_id where s.user_id is not null`); n != "0" {
		t.Errorf("%s việc kẹt ở người đã nối tài khoản", n)
	}

	// nối đúng người: người cùng tên không có việc nào, người kia chuyển việc sang tài khoản
	link := func(id string) any {
		t.Helper()
		return e.must("POST", "/marketing/staff/"+id+"/link", "a_head", `{"userId":"`+e.id["a_vu"]+`","updatedAt":"`+seenOf(id)+`"}`).Val("tasks")
	}
	if a, b := link(one), link(two); a != 0.0 || b != 1.0 {
		t.Errorf("số việc chuyển: %v %v", a, b)
	}
	if _, _, raw := e.call("GET", path, "a_vu", ""); !strings.Contains(raw, `"id":"`+e.id["a_vu"]+`"`) || strings.Contains(raw, `"s:`) {
		t.Errorf("sau khi nối: %s", raw)
	}
}
