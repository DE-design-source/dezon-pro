package integration

import (
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Thông báo chuông của việc Marketing, đọc lại bằng tài khoản người nhận qua HTTP: đúng người, đúng việc; công ty khác, tài khoản khoá, người
// không phải Head không nhận gì; thao tác bị từ chối không sinh thông báo.
func TestMarketingThongBao_DB(t *testing.T) {
	e := newMktEnv(t)
	taken := func() []string { // người nhận|loại của các thông báo mới, rồi xoá
		t.Helper()
		out := []string{}
		for _, x := range strings.Split(e.one(`select coalesce(string_agg(user_id::text || '|' || kind || '|' || ref_id, ','), '') from notifications where company_id in ($1, $2)`, e.a, e.b), ",") {
			if p := strings.SplitN(x, "|", 2); len(p) == 2 {
				out = append(out, e.name[p[0]]+"|"+p[1])
			}
		}
		e.exec(`delete from notifications where company_id in ($1, $2)`, e.a, e.b)
		slices.Sort(out)
		return out
	}
	same := func(name string, want ...string) {
		t.Helper()
		if got := taken(); !slices.Equal(got, want) {
			t.Errorf("%s: %v, muốn %v", name, got, want)
		}
	}
	p := e.task("ZZ báo", "a_head", "a_my", "a_vu")
	id := p[strings.LastIndex(p, "/")+1:]

	if n := jsval.Str(e.must("GET", "/notifications/unread-count", "a_my", "").Val("unread")); n != "1" {
		t.Errorf("số chưa đọc của My: %s", n)
	}
	if _, _, raw := e.call("GET", "/notifications?limit=5", "a_my", ""); !strings.Contains(raw, `"kind":"mk_assign","title":"Bạn được giao việc Marketing","body":"Lê ZZHead giao cho bạn \"ZZ báo\", hạn 30/12","refId":"`+id+`","read":false`) {
		t.Errorf("thông báo của My: %s", raw)
	}
	same("giao việc", "a_my|mk_assign|"+id, "a_vu|mk_assign|"+id)

	const state = `select count(*)::text from notifications`
	e.refuse("POST", p+"/submit", `{"lastVersion":0,"caption":"x"}`, state, map[string]int{"a_ngoai": 403, "a_khac": 403, "b_head": 404, "": 401})
	e.refuse("POST", p+"/content-done", "", state, map[string]int{"a_my": 403, "a_ngoai": 403, "a_khac": 403, "b_head": 404, "": 401})
	e.refuse("POST", p+"/approve", `{"lastVersion":1,"stars":5}`, state, map[string]int{"a_head": 409, "a_my": 403})

	e.must("POST", p+"/submit", "a_my", `{"lastVersion":0,"caption":"v1"}`)
	same("nộp", "a_admin|mk_submit|"+id, "a_head2|mk_submit|"+id, "a_head|mk_submit|"+id)
	e.must("POST", p+"/return", "a_admin", `{"lastVersion":1,"reason":"Sai logo"}`)
	same("trả lại", "a_head|mk_return|"+id, "a_my|mk_return|"+id, "a_vu|mk_return|"+id)
	e.must("POST", p+"/submit", "a_vu", `{"lastVersion":1,"caption":"v2"}`)
	taken()
	e.must("POST", p+"/approve", "a_head", `{"lastVersion":2,"stars":5}`)
	same("duyệt", "a_my|mk_approve|"+id, "a_vu|mk_approve|"+id)

	// người viết content xong phần mình -> báo người làm
	q := e.task("ZZ content", "a_vu")
	d := e.must("GET", q, "a_head", "")
	e.must("PATCH", q, "a_head", `{"updatedAt":"`+jsval.Str(d.Val("updatedAt"))+`","contentBy":"`+e.id["a_my"]+`"}`)
	qid := q[strings.LastIndex(q, "/")+1:]
	same("thêm người viết content", "a_my|mk_assign|"+qid, "a_vu|mk_assign|"+qid)
	e.must("POST", q+"/start", "a_my", "")
	e.must("POST", q+"/content-done", "a_my", "")
	same("xong content", "a_vu|mk_content|"+qid)
	if n := e.one(`select count(*)::text from marketing_task_sessions where task_id = $1 and ended_at is null`, qid); n != "0" {
		t.Errorf("còn %s đồng hồ chạy", n)
	}
}
