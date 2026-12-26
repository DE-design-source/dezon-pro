package integration

import (
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhân sự Marketing qua HTTP trên database thật: đúng quyền (cả quyền kiểu cũ, quản trị bị giới hạn), không lẫn công ty, sửa cùng lúc chỉ
// một người được, xoá tài khoản giữ tên, xoá công ty sạch bảng.
func TestMarketingNhanSu_DB(t *testing.T) {
	e := newMktEnv(t)
	js := func(v any) string { s, _ := omap.MarshalString(omap.Of("v", v)); return s }
	tokens := tokSessions{}
	for _, k := range []string{"a_lead", "a_lead2", "a_my", "a_khac", "b_lead"} {
		tokens[k] = &actor.Actor{UID: e.id[k], U: k, R: "staff", CT: e.a}
	}
	tokens["b_lead"].CT = e.b
	tokens["a_admin"] = &actor.Actor{UID: e.id["a_admin"], U: "a_admin", R: "admin", CT: e.a}
	// a_ngoai: quyền kiểu cũ có Marketing (không có dòng phân quyền)
	e.exec(`delete from access_grants where user_id = $1`, e.id["a_ngoai"])
	e.exec(`update users set permissions = 'marketing' where id = $1`, e.id["a_ngoai"])
	tokens["a_ngoai"] = &actor.Actor{UID: e.id["a_ngoai"], U: "a_ngoai", R: "staff", CT: e.a}
	e.srv.Deps().Sessions.Set(tokens)

	const path = "/marketing/staff"
	find := func(tok, name string) *omap.Map {
		t.Helper()
		for _, x := range jsval.AsArray(e.must("GET", path, tok, "").Val("staff")) {
			if m := jsval.AsMap(x); m.Val("name") == name {
				return m
			}
		}
		return nil
	}
	my := path + "/accounts/" + e.id["a_my"]
	const hoang = `{"name":"ZZ Hoàng","position":"ctv","team":"THAU"}`
	state := `select count(*)::text || coalesce(string_agg(company_id::text || staff_name || coalesce(team_key, '') || status || updated_at::text, ',' order by id), '') from marketing_staff`

	no := map[string]int{"a_my": 403, "a_ngoai": 403, "a_khac": 403, "": 401}
	e.refuse("GET", path, "", state, no)
	e.refuse("POST", path, hoang, state, no)
	e.refuse("PUT", my, `{"team":"THAU"}`, state, map[string]int{"a_my": 403, "a_ngoai": 403, "": 401, "b_lead": 404})

	e.must("POST", path, "a_lead", hoang)
	e.must("PUT", my, "a_lead", `{"position":"media","team":"BRANDS"}`)
	h, m := find("a_admin", "ZZ Hoàng"), find("a_lead2", "Trần ZZMy")
	if h == nil || h.Val("position") != "ctv" || m.Val("team") != "BRANDS" || m.Val("position") != "media" {
		t.Fatalf("máy khác đọc lại: %s %s", js(h), js(m))
	}
	if b := js(e.must("GET", path, "b_lead", "").Val("staff")); strings.Contains(b, "Hoàng") || strings.Contains(b, "ZZMy") {
		t.Errorf("công ty B thấy nhân sự của A: %s", b)
	}
	hp := path + "/" + jsval.Str(h.Val("id"))
	edit := func(p string, x *omap.Map, kv string) string {
		return `{"updatedAt":"` + jsval.Str(x.Val("updatedAt")) + `",` + kv + `}`
	}
	e.refuse("PATCH", hp, edit(hp, h, `"team":"ALL"`), state, map[string]int{"b_lead": 404, "a_my": 403, "a_ngoai": 403})
	r := e.must("PATCH", hp, "a_admin", edit(hp, h, `"status":"left","leftDate":"2026-12-01"`))
	if r.Val("leftDate") != "2026-12-01" {
		t.Errorf("ngày nghỉ: %s", js(r))
	}
	// updatedAt trả về từ lệnh sửa dùng được ngay cho lần sửa sau
	e.must("PATCH", hp, "a_admin", edit(hp, r, `"status":"trial","trialEnd":"2027-01-31"`))
	e.refuse("PATCH", hp, edit(hp, r, `"team":"ALL"`), state, map[string]int{"a_lead": 409})

	// nghỉ không khoá tài khoản
	mp := path + "/" + jsval.Str(m.Val("id"))
	e.must("PATCH", mp, "a_lead", edit(mp, m, `"status":"left","leftDate":"2026-12-01"`))
	e.must("GET", "/marketing/tasks", "a_my", "")
	if on := e.one(`select is_active::text from users where id = $1`, e.id["a_my"]); on != "true" {
		t.Errorf("tài khoản đã nghỉ bị khoá: %s", on)
	}

	// cùng lúc: đúng một người được
	race := func(method, p, body string) {
		t.Helper()
		var wg sync.WaitGroup
		codes := make([]int, 3)
		for i, tok := range []string{"a_lead", "a_lead2", "a_admin"} {
			wg.Add(1)
			go func() { defer wg.Done(); codes[i], _, _ = e.call(method, p, tok, body) }()
		}
		wg.Wait()
		ok := 0
		for _, c := range codes {
			if c == 200 {
				ok++
			} else if c != 409 {
				t.Errorf("%s %s cùng lúc: %v", method, p, codes)
			}
		}
		if ok != 1 {
			t.Errorf("%s %s cùng lúc: %d người được, muốn 1", method, p, ok)
		}
	}
	race("PUT", path+"/accounts/"+e.id["a_vu"], `{"team":"ALL"}`)
	v := find("a_lead", "Phạm ZZVũ")
	race("PATCH", path+"/"+jsval.Str(v.Val("id")), edit("", v, `"team":"THAU"`))

	// quản trị bị giới hạn, không được tick Marketing
	e.exec(`insert into access_grants (company_id, user_id, grants) values ($1, $2, '{"hr":{"employees":["view"]}}'::jsonb)`, e.a, e.id["a_admin"])
	e.srv.Deps().Sessions.Set(tokens)
	e.refuse("GET", path, "", state, map[string]int{"a_admin": 403})
	e.refuse("POST", path, hoang, state, map[string]int{"a_admin": 403})

	// xoá tài khoản: dòng giữ tên đã lưu
	e.exec(`delete from users where id = $1`, e.id["a_vu"])
	if v = find("a_lead", "Phạm ZZVũ"); v == nil || v.Val("userId") != nil {
		t.Errorf("tài khoản đã xoá: %s", js(v))
	}

	e.must("PUT", path+"/accounts/"+e.id["b_lead"], "b_lead", `{"team":"ALL"}`)
	e.srv.Deps().Sessions.Set(tokSessions{"sup": &actor.Actor{UID: e.id["b_lead"], U: "zz_sup", R: "super"}})
	e.must("DELETE", "/companies/"+e.a, "sup", "")
	if n := e.one(`select (select count(*) from marketing_staff where company_id = $1)::text || '/' || (select count(*) from marketing_staff where company_id = $2)::text`, e.a, e.b); n != "0/1" {
		t.Errorf("xoá công ty A: còn %s dòng (A/B), muốn 0/1", n)
	}
}
