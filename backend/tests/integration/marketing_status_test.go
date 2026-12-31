package integration

import (
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Head đổi trạng thái qua HTTP trên database thật: mọi cặp trạng thái qua được ràng buộc của bảng, đúng quyền, không lẫn công ty,
// hai Head đổi cùng lúc chỉ một người được.
func TestMarketingDoiTrangThai_DB(t *testing.T) {
	e := newMktEnv(t)
	extra := map[string]string{"fix": `,"reason":"ZZ sai logo"`, "posted": `,"url":"https://fb.com/zz"`}
	body := func(st, seen, more string) string {
		return `{"status":"` + st + `","updatedAt":"` + seen + `"` + more + `}`
	}
	all := []string{"todo", "doing", "review", "fix", "approved", "posted"}
	for _, versions := range []int{0, 1} {
		p := e.task("ZZ trạng thái", "a_my")
		stars := ""
		if versions == 1 {
			e.must("POST", p+"/submit", "a_my", `{"lastVersion":0,"caption":"ZZ bài"}`)
			stars = `,"stars":3`
		}
		move := func(to string) {
			t.Helper()
			seen := jsval.Str(e.must("GET", p, "a_head", "").Val("updatedAt"))
			more := extra[to]
			if to == "approved" {
				more = stars
			}
			r := e.must("POST", p+"/status", "a_admin", body(to, seen, more))
			if r.Val("status") != to || len(jsval.AsArray(r.Val("submissions"))) != versions || (r.Val("post") != nil) != (to == "posted") {
				t.Errorf("sang %s (%d bản): %v %v", to, versions, r.Val("status"), r.Val("post"))
			}
		}
		for _, from := range all {
			for _, to := range all {
				move(from)
				move(to)
			}
		}
	}

	p := e.task("ZZ quyền", "a_my")
	id := p[strings.LastIndex(p, "/")+1:]
	seen := jsval.Str(e.must("POST", p+"/start", "a_my", "").Val("updatedAt"))
	state := `select (select string_agg(id::text || status || updated_at::text, ',' order by id) from marketing_tasks) || (select count(*) from marketing_task_events)::text ||
		(select count(*) from marketing_task_sessions where ended_at is null)::text`
	e.refuse("POST", p+"/status", body("todo", seen, ""), state, map[string]int{"a_ngoai": 403, "a_khac": 403, "b_head": 404, "": 401})
	e.refuse("POST", p+"/status", body("fix", seen, `,"reason":"x"`), state, map[string]int{"a_my": 403, "a_head": 403})
	e.refuse("POST", p+"/status", body("todo", "2020-01-01T00:00:00.000Z", ""), state, map[string]int{"a_head": 409})
	e.refuse("POST", p+"/status", body("approved", seen, `,"stars":5`), state, map[string]int{"a_admin": 400, "a_head": 403, "b_admin": 404}) // a_admin: chưa có bản nộp, huỷ cả việc dừng đồng hồ

	// sang Chờ duyệt: tài khoản quản trị nhận chuông, người khác thì không
	q := e.task("ZZ chuông", "a_my")
	qid := q[strings.LastIndex(q, "/")+1:]
	r := e.must("GET", q, "a_head", "")
	e.must("POST", q+"/status", "a_head", body("review", jsval.Str(r.Val("updatedAt")), ""))
	got := e.one(`select coalesce(string_agg(user_id::text, ','), '') from notifications where kind = 'mk_submit' and ref_id = $1`, qid)
	for k, want := range map[string]bool{"a_head2": false, "a_admin": true, "a_head": false, "a_my": false, "a_khoa": false, "b_head": false} {
		if strings.Contains(got, e.id[k]) != want {
			t.Errorf("chuông Chờ duyệt của %s: muốn %v", k, want)
		}
	}

	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, c := range []struct{ tok, to string }{{"a_head", "review"}, {"a_head2", "todo"}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _, _ = e.call("POST", p+"/status", c.tok, body(c.to, seen, ""))
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 200+409 {
		t.Errorf("hai Head cùng lúc: %v", codes)
	}
	if n := e.one(`select count(*)::text from marketing_task_sessions where task_id = $1 and ended_at is null`, id); n != "0" {
		t.Errorf("còn %s đồng hồ chạy", n)
	}
	last := jsval.AsMap(jsval.AsArray(e.must("GET", p, "a_my", "").Val("history"))[0])
	if got := jsval.Str(last.Val("text")); !strings.HasPrefix(got, "đổi trạng thái từ Đang làm thành ") {
		t.Errorf("lịch sử: %s", got)
	}
}
