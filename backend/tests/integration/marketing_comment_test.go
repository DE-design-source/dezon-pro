package integration

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Trao đổi qua HTTP trên database thật: người ngoài việc gửi được, người được gọi nhận chuông; không quyền, công ty khác bị từ chối và không
// ghi gì; gọi người công ty khác không trúng; trả lại thì lý do nằm ở khung trao đổi.
func TestMarketingTraoDoi_DB(t *testing.T) {
	e := newMktEnv(t)
	p := e.task("ZZ trao đổi", "a_my")
	id := p[strings.LastIndex(p, "/")+1:]
	e.exec(`delete from notifications where company_id in ($1, $2)`, e.a, e.b)
	noted := func() string {
		t.Helper()
		v := e.one(`select coalesce(string_agg(user_id::text || '|' || kind || '|' || ref_id, ','), '') from notifications where company_id in ($1, $2)`, e.a, e.b)
		e.exec(`delete from notifications where company_id in ($1, $2)`, e.a, e.b)
		return v
	}
	before := jsval.Str(e.must("GET", p, "a_my", "").Val("updatedAt"))

	r := e.must("POST", p+"/comments", "a_ngoai", `{"text":"@ZZMy xem lại\nlogo, @Phạm ZZVũ và @ZZHeadB, @ZZKhoá, @ZZKhác"}`)
	cs := jsval.AsArray(r.Val("comments"))
	if len(cs) != 1 {
		t.Fatalf("trao đổi: %v", r)
	}
	c := jsval.AsMap(cs[0])
	if at := jsval.AsArray(c.Val("mentions")); len(at) != 2 || at[0] != "@ZZMy" || at[1] != "@Phạm ZZVũ" || jsval.AsMap(c.Val("by")).Val("id") != e.id["a_ngoai"] ||
		!strings.Contains(jsval.Str(c.Val("text")), "xem lại\nlogo") {
		t.Errorf("dòng trao đổi: %v", c)
	}
	if r.Val("updatedAt") != before {
		t.Errorf("trao đổi làm đổi updatedAt: %v -> %v", before, r.Val("updatedAt"))
	}
	got := noted()
	if strings.Count(got, "mk_mention") != 2 || !strings.Contains(got, e.id["a_my"]+"|mk_mention|"+id) || !strings.Contains(got, e.id["a_vu"]+"|mk_mention|"+id) {
		t.Errorf("người nhận: %s", got)
	}

	const state = `select (select count(*) from marketing_task_comments)::text || '/' || (select count(*) from notifications)::text`
	say := `{"text":"@ZZMy x"}`
	e.refuse("POST", p+"/comments", say, state, map[string]int{"a_khac": 403, "b_head": 404, "": 401})
	e.refuse("POST", p+"/comments", `{"text":"  "}`, state, map[string]int{"a_my": 400})
	e.refuse("POST", p+"/comments", `{"text":"`+strings.Repeat("a", 2001)+`"}`, state, map[string]int{"a_my": 400})
	e.refuse("POST", "/marketing/tasks/999999999/comments", say, state, map[string]int{"a_my": 404})

	e.must("POST", p+"/submit", "a_my", `{"lastVersion":0,"caption":"v1"}`)
	noted()
	r = e.must("POST", p+"/return", "a_admin", `{"lastVersion":1,"reason":"Sai logo @ZZMy"}`)
	if cs = jsval.AsArray(r.Val("comments")); len(cs) != 2 || jsval.AsMap(cs[1]).Val("text") != "Sai logo @ZZMy" {
		t.Errorf("lý do trả lại ở khung trao đổi: %v", cs)
	}
	if got = noted(); got != e.id["a_my"]+"|mk_return|"+id {
		t.Errorf("trả lại chỉ báo một lần: %s", got)
	}

	// xoá tài khoản người gửi: giữ dòng và tên; xoá việc: trao đổi xoá theo
	e.exec(`delete from access_grants where user_id = $1`, e.id["a_ngoai"])
	e.exec(`delete from users where id = $1`, e.id["a_ngoai"])
	cs = jsval.AsArray(e.must("GET", p, "a_my", "").Val("comments"))
	if by := jsval.AsMap(jsval.AsMap(cs[0]).Val("by")); by.Val("id") != nil || by.Val("name") != "Hồ ZZNgoài" {
		t.Errorf("tài khoản đã xoá: %v", by)
	}
	e.exec(`delete from marketing_tasks where id = $1`, id)
	if n := e.one(`select count(*)::text from marketing_task_comments where task_id = $1`, id); n != "0" {
		t.Errorf("còn %s trao đổi của việc đã xoá", n)
	}

	// tên gọi trượt trả về người gửi: tài khoản không xem được tab, tài khoản đã khoá; gọi trúng thì trống
	missed := func(path, tok, body string) string {
		r := e.must("POST", path, tok, body)
		v, _ := omap.MarshalString(omap.Of("m", r.Val("missed")))
		return v
	}
	p = e.task("ZZ gọi trượt", "a_my")
	if v := missed(p+"/comments", "a_head", `{"text":"@Vũ ZZKhác và @Võ ZZKhoá, @Trần ZZMy xem"}`); v != `{"m":["@Vũ ZZKhác","@Võ ZZKhoá"]}` {
		t.Errorf("trao đổi, tên gọi trượt: %s", v)
	}
	e.must("POST", p+"/submit", "a_my", `{"lastVersion":0,"caption":"c"}`)
	if v := missed(p+"/return", "a_admin", `{"lastVersion":1,"reason":"sửa màu @Vũ ZZKhác"}`); v != `{"m":["@Vũ ZZKhác"]}` {
		t.Errorf("trả lại, tên gọi trượt: %s", v)
	}
}
