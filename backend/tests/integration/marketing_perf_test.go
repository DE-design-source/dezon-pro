package integration

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Hiệu suất qua HTTP trên database thật: nộp, trả, duyệt, đăng rồi so số; đúng quyền; công ty khác không thấy.
func TestMarketingHieuSuat_DB(t *testing.T) {
	e := newMktEnv(t)
	const dec, jan = "/marketing/performance?from=2025-12-01&to=2025-12-31", "/marketing/performance?from=2026-01-01&to=2026-01-31"
	row := func(r *omap.Map, key string) *omap.Map {
		for _, x := range jsval.AsArray(r.Val("staff")) {
			if m := jsval.AsMap(x); m.Val("userId") == e.id[key] {
				return m
			}
		}
		return omap.New()
	}
	want := func(what string, m *omap.Map, kv ...any) {
		t.Helper()
		for i := 0; i < len(kv); i += 2 {
			if got := m.Val(kv[i].(string)); got != kv[i+1] {
				t.Errorf("%s: %s = %v, muốn %v", what, kv[i], got, kv[i+1])
			}
		}
	}
	ov := func(r *omap.Map) *omap.Map { return jsval.AsMap(r.Val("overview")) }
	page := func(r *omap.Map) *omap.Map {
		return jsval.AsMap(jsval.AsMap(jsval.AsArray(r.Val("pages"))[0]).Val("post"))
	}
	id := func(p string) string { return p[strings.LastIndex(p, "/")+1:] }
	// nộp rồi dời lúc nộp về quá khứ, giờ VN
	submit := func(p, last, when string) {
		t.Helper()
		e.must("POST", p+"/submit", "a_my", `{"lastVersion":`+last+`,"caption":"ZZ bài"}`)
		e.exec(`update marketing_task_submissions set submitted_at = $2::timestamptz where task_id = $1 and version_no = $3::int + 1`, id(p), when+"+07", last)
	}

	p := e.task("ZZ hai người", "a_my", "a_vu")
	e.exec(`update marketing_tasks set deadline = '2025-12-31', publish_date = '2025-12-31' where id = $1`, id(p))
	submit(p, "0", "2025-12-31 23:30")
	e.exec(`insert into marketing_task_sessions (task_id, user_id, user_name, started_at, ended_at) values
		($1, $2, 'ZZ', '2025-12-31 23:00+07', '2026-01-01 00:30+07'), ($1, $2, 'ZZ', '2026-01-01 00:00+07', '2026-01-01 05:00+07')`, id(p), e.id["a_my"])
	before := e.must("GET", dec, "a_head", "")
	want("trước khi duyệt", row(before, "a_my"), "points", 0.0, "hours", 1.5, "firstPass", nil)
	want("bài tới lịch chưa đăng", ov(before), "overdue", 1.0, "done", 0.0, "firstPass", nil)
	e.must("POST", p+"/approve", "a_admin", `{"lastVersion":1,"stars":5}`)
	r := e.must("GET", dec, "a_head", "")
	for _, k := range []string{"a_my", "a_vu"} {
		want(k, row(r, k), "post", 1.0, "points", 1.0, "stars", 5.0, "onTime", 1.0, "firstPass", 1.0)
	}
	want("cả phòng", ov(r), "done", 1.0, "points", 1.0, "postsWaiting", 1.0, "posts", 0.0)
	want("page", page(r), "done", 1.0, "kpi", 15.0, "target", 15.0)
	want("tháng sau", ov(e.must("GET", jan, "a_head", "")), "done", 0.0)

	// trả lại rồi nộp lại: tính vào lần nộp lại, trễ hạn
	q := e.task("ZZ trả lại", "a_my")
	e.exec(`update marketing_tasks set deadline = '2025-12-31' where id = $1`, id(q))
	submit(q, "0", "2025-12-30 10:00")
	e.must("POST", q+"/return", "a_admin", `{"lastVersion":1,"reason":"ZZ sai logo"}`)
	submit(q, "1", "2026-01-02 10:00")
	e.must("POST", q+"/approve", "a_admin", `{"lastVersion":2,"stars":4}`)
	want("trả lại", row(e.must("GET", jan, "a_head", ""), "a_my"), "post", 1.0, "onTime", 0.0, "firstPass", 0.0, "stars", 4.0)
	want("tháng 12 không đổi", ov(e.must("GET", dec, "a_head", "")), "done", 1.0)

	// đăng: tính vào ngày đăng, ngày hoàn thành giữ nguyên
	e.must("POST", p+"/post", "a_my", `{"url":"https://fb.com/zz"}`)
	e.exec(`update marketing_tasks set posted_at = '2025-12-31 23:59+07' where id = $1`, id(p))
	want("đã đăng", ov(e.must("GET", dec, "a_admin", "")), "posts", 1.0, "postsWaiting", 1.0, "onSchedule", 1.0, "overdue", 0.0, "done", 1.0)

	// quyền: nhân viên chỉ thấy mình, ads không thấy ai, người ngoài bị từ chối
	code, mine, raw := e.call("GET", dec, "a_my", "")
	if code != 200 || len(jsval.AsArray(mine.Val("staff"))) != 1 || mine.Val("scope") != "own" || mine.Val("canEdit") != false {
		t.Errorf("a_my: %d %s", code, raw)
	}
	want("a_my", row(mine, "a_my"), "post", 1.0)
	for key, uid := range e.id {
		if key != "a_my" && strings.Contains(raw, uid) {
			t.Errorf("a_my thấy %s: %s", key, raw)
		}
	}
	if strings.Contains(raw, "ZZVũ") || strings.Contains(raw, "ZZHead") {
		t.Errorf("a_my thấy tên người khác: %s", raw)
	}
	e.must("PUT", "/marketing/staff/accounts/"+e.id["a_vu"], "a_head", `{"position":"ads","team":"ADS"}`)
	ads := e.must("GET", dec, "a_vu", "")
	want("ads", ads, "scope", "none")
	if len(jsval.AsArray(ads.Val("staff"))) != 0 || ov(ads).Val("done") != 1.0 {
		t.Errorf("ads: %v", ads)
	}
	if row(e.must("GET", dec, "a_head", ""), "a_vu").Has("name") {
		t.Error("vị trí ads vẫn có dòng")
	}
	for tok, c := range map[string]int{"a_khac": 403, "": 401} {
		if got, _, raw := e.call("GET", dec, tok, ""); got != c {
			t.Errorf("%q: %d %s", tok, got, raw)
		}
	}
	// quản trị bị giới hạn: theo ô đã tick
	e.exec(`insert into access_grants (company_id, user_id, grants) values ($1, $2, '{"marketing":{"tasks":["view"]}}'::jsonb)`, e.a, e.id["a_admin"])
	if r := e.must("GET", dec, "a_admin", ""); r.Val("scope") != "own" || r.Val("canEdit") != false {
		t.Errorf("quản trị chỉ có ô Xem: %v %v", r.Val("scope"), r.Val("canEdit"))
	}
}

// Công ty khác không thấy số; tài khoản đã khoá mà có việc trong kỳ vẫn có dòng; việc đã xoá không tính.
func TestMarketingHieuSuatCongTy_DB(t *testing.T) {
	e := newMktEnv(t)
	const dec = "/marketing/performance?from=2025-12-01&to=2025-12-31"
	p := e.task("ZZ công ty", "a_my")
	id := p[strings.LastIndex(p, "/")+1:]
	e.exec(`update marketing_tasks set status = 'approved', completed_at = '2025-12-10 10:00+07' where id = $1`, id)
	_, b, raw := e.call("GET", dec, "b_head", "")
	if jsval.AsMap(b.Val("overview")).Val("done") != 0.0 || strings.Contains(raw, e.id["a_my"]) {
		t.Errorf("công ty B thấy: %s", raw)
	}
	e.exec(`update users set is_active = false where id = $1`, e.id["a_my"])
	has := func() (row bool, done any) {
		r := e.must("GET", dec, "a_head", "")
		for _, x := range jsval.AsArray(r.Val("staff")) {
			row = row || jsval.AsMap(x).Val("userId") == e.id["a_my"]
		}
		return row, jsval.AsMap(r.Val("overview")).Val("done")
	}
	if row, done := has(); !row || done != 1.0 {
		t.Errorf("tài khoản khoá: %v %v", row, done)
	}
	e.exec(`update marketing_tasks set deleted_at = now() where id = $1`, id)
	if row, done := has(); row || done != 0.0 {
		t.Errorf("việc đã xoá: %v %v", row, done)
	}
}
