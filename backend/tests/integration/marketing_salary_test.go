package integration

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Lương Marketing qua HTTP trên database thật: chỉ Head (quản trị), không lẫn công ty, giữ từng lần đổi, xoá công ty sạch bảng.
func TestMarketingLuong_DB(t *testing.T) {
	e := newMktEnv(t)
	js := func(v any) string { s, _ := omap.MarshalString(omap.Of("v", v)); return s }
	tokens := tokSessions{}
	for _, k := range []string{"a_head", "a_my", "a_khac", "b_head"} {
		tokens[k] = &actor.Actor{UID: e.id[k], U: k, R: "staff", CT: e.a}
	}
	// a_head là nhân viên có ô Tạo; hai quản trị (Head) của A (không bị đặt quyền riêng), một quản trị của B
	for _, k := range []string{"a_admin", "a_head2", "b_head"} {
		e.exec(`update users set role = 'admin' where id = $1`, e.id[k])
		e.exec(`delete from access_grants where user_id = $1`, e.id[k])
		tokens[k] = &actor.Actor{UID: e.id[k], U: k, R: "admin", CT: e.a}
	}
	tokens["b_head"].CT = e.b
	e.srv.Deps().Sessions.Set(tokens)

	// tháng theo giờ VN
	now := time.Now().In(time.FixedZone("VN", 7*3600))
	m := func(k int) string {
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, k, 0).Format("2006-01")
	}
	get := func(month string) *omap.Map { return e.must("GET", "/marketing/salaries?month="+month, "a_admin", "") }
	const path = "/marketing/salaries"
	r := e.must("PUT", "/marketing/staff/accounts/"+e.id["a_vu"], "a_admin", `{"position":"media","team":"BRANDS"}`)
	id := jsval.Str(r.Val("id"))
	body := func(month, amount, was string) string {
		return `{"staffId":` + id + `,"month":"` + month + `","amount":` + amount + `,"kind":"month","was":` + was + `}`
	}
	nine := body(m(-2), "9000000", "null")
	state := `select count(*)::text || coalesce(string_agg(coalesce(amount, -1)::text || effective_month::text, ',' order by id), '') from marketing_salaries`
	no := map[string]int{"a_head": 403, "a_khac": 403, "a_my": 403, "": 401, "b_head": 404}
	e.refuse("PUT", path, nine, state, no)
	delete(no, "b_head")
	e.refuse("GET", path+"?month="+m(0), "", state, no)

	if got := e.must("PUT", path, "a_admin", nine); got.Val("total") != 9000000.0 {
		t.Errorf("sau khi nhập: %s", js(got))
	}
	e.must("PUT", path, "a_head2", body(m(2), "10000000", "9000000"))
	e.refuse("PUT", path, body(m(2), "1", "9000000"), state, map[string]int{"a_admin": 409})
	for month, want := range map[string]float64{m(-3): 0, m(1): 9000000, m(3): 10000000} {
		if x := get(month); x.Val("total") != want {
			t.Errorf("tháng %s: %s", month, js(x))
		}
	}
	// ghi cùng lúc cùng một ô: đúng một người được
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, tok := range []string{"a_head2", "a_admin"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _, _ = e.call("PUT", path, tok, body(m(0), strconv.Itoa(9100000+i), "9000000"))
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 609 {
		t.Errorf("cùng lúc: %v, muốn một 200 một 409", codes)
	}
	// công ty B không thấy số nào của A; danh sách nhân sự không chứa số tiền
	if b := js(e.must("GET", path+"?month="+m(3), "b_head", "")); strings.Contains(b, "10000000") {
		t.Errorf("công ty B thấy lương của A: %s", b)
	}
	if s := js(e.must("GET", "/marketing/staff", "a_head", "")); strings.Contains(s, "9000000") {
		t.Errorf("danh sách nhân sự lộ lương: %s", s)
	}
	// nhật ký chung: có dòng đổi lương, không có số
	if n := e.one(`select count(*)::text || '/' || count(*) filter (where detail ~ '000000')::text from audit_logs where company_id = $1 and action = 'Đổi lương nhân sự Marketing'`, e.a); n != "3/0" {
		t.Errorf("nhật ký (dòng / dòng có số): %s", n)
	}

	// chuyển phòng: vẫn tính tới khi quản trị đặt ngày nghỉ
	e.exec(`update users set department = 'QS' where id = $1`, e.id["a_vu"])
	former := jsval.AsArray(get(m(3)).Val("former"))
	if len(former) != 1 {
		t.Fatalf("người đã rời phòng: %s", js(get(m(3))))
	}
	leave := `{"updatedAt":"` + jsval.Str(jsval.AsMap(former[0]).Val("updatedAt")) + `","status":"left","leftDate":"` + m(1) + `-01"}`
	e.refuse("PATCH", "/marketing/staff/"+id, leave, state, map[string]int{"a_head": 404, "a_my": 403, "b_head": 404})
	e.must("PATCH", "/marketing/staff/"+id, "a_admin", leave)
	if x := get(m(0)); len(jsval.AsArray(x.Val("former"))) != 1 {
		t.Errorf("tháng trước ngày nghỉ: %s", js(x))
	}
	if x := get(m(1)); len(jsval.AsArray(x.Val("former"))) != 0 || x.Val("total") != 0.0 {
		t.Errorf("từ ngày nghỉ: %s", js(x))
	}

	e.srv.Deps().Sessions.Set(tokSessions{"sup": &actor.Actor{UID: e.id["b_head"], U: "zz_sup", R: "super"}})
	e.must("DELETE", "/companies/"+e.a, "sup", "")
	if n := e.one(`select count(*)::text from marketing_salaries s where not exists (select 1 from marketing_staff x where x.id = s.staff_id)`); n != "0" {
		t.Errorf("xoá công ty còn dòng lương mồ côi: %s", n)
	}
}
