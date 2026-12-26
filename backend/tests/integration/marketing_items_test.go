package integration

import (
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Thiết bị, phần mềm, giờ chuẩn qua HTTP trên database thật: theo tháng, đúng quyền, không lẫn công ty, hai người cùng sửa, xoá công ty sạch bảng.
func TestMarketingThietBi_DB(t *testing.T) {
	e := newMktEnv(t)
	const path = "/marketing/items"
	const state = `select (select count(*)::text || coalesce(string_agg(removed_month::text || updated_at::text, ','), '') from marketing_items) ||
		(select coalesce(string_agg(item_name || price::text || quantity::text, ',' order by id), '') from marketing_item_versions) ||
		(select coalesce(string_agg(standard_hours::text, ',' order by id), '') from marketing_standard_hours)`
	equip := func(tok, month string) []any {
		return jsval.AsArray(e.must("GET", path+"?month="+month, tok, "").Val("equipment"))
	}
	mic := `{"kind":"equipment","month":"2026-12","name":"Mic","qty":2,"price":3750000,"years":3,"shoot":true}`
	no := map[string]int{"a_my": 403, "a_khac": 403, "": 401}
	e.refuse("POST", path, mic, state, no)
	e.refuse("GET", path+"?month=2026-12", "", state, no)
	x := jsval.AsMap(jsval.AsArray(e.must("POST", path, "a_head", mic).Val("equipment"))[0])
	if x.Val("monthly") != 208333.0 {
		t.Errorf("khấu hao: %v", x)
	}
	one := path + "/" + jsval.Str(x.Val("id"))
	body := func(month string, qty int, seen any) string {
		return `{"month":"` + month + `","qty":` + strconv.Itoa(qty) + `,"updatedAt":"` + jsval.Str(seen) + `"}`
	}
	seen := x.Val("updatedAt")
	e.refuse("PATCH", one, body("2027-01", 5, seen), state, map[string]int{"a_my": 403, "b_head": 404, "": 401})
	del := func(month string, seen any) string {
		return one + "?month=" + month + "&updatedAt=" + url.QueryEscape(jsval.Str(seen))
	}
	e.refuse("DELETE", del("2026-12", seen), "", state, map[string]int{"a_my": 403, "b_head": 404})
	if n := len(equip("b_head", "2026-12")); n != 0 {
		t.Errorf("công ty B thấy %d thiết bị của A", n)
	}

	// hai người cùng sửa: đúng một người được
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, tok := range []string{"a_admin", "a_head2"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _, _ = e.call("PATCH", one, tok, body("2027-01", 5+i, seen))
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 609 {
		t.Errorf("cùng lúc: %v, muốn một 200 một 409", codes)
	}
	now := jsval.AsMap(equip("a_head", "2027-01")[0])
	e.must("DELETE", del("2027-02", now.Val("updatedAt")), "a_head", "")
	for month, want := range map[string]int{"2026-11": 0, "2026-12": 1, "2027-01": 1, "2027-02": 0, "2027-05": 0} {
		if got := len(equip("a_admin", month)); got != want {
			t.Errorf("tháng %s: %d thiết bị, muốn %d", month, got, want)
		}
	}
	if q := jsval.AsMap(equip("a_admin", "2026-12")[0]).Val("qty"); q != 2.0 {
		t.Errorf("tháng trước bị đổi: %v", q)
	}
	r := e.must("POST", path, "a_head", `{"kind":"software","month":"2026-12","name":"Adobe","price":1600000,"cycle":"year"}`)
	if m := jsval.AsMap(jsval.AsArray(r.Val("software"))[0]); m.Val("monthly") != 133333.0 {
		t.Errorf("phần mềm: %v", m)
	}

	// giờ chuẩn
	hour := func(tok string) any {
		return jsval.AsMap(e.must("GET", path+"?month=2026-12", tok, "").Val("hours")).Val("quay")
	}
	const h = "/marketing/standard-hours"
	e.refuse("PATCH", h, `{"type":"quay","value":7.5,"was":6}`, state, no)
	e.must("PATCH", h, "a_head", `{"type":"quay","value":7.5,"was":6}`)
	e.refuse("PATCH", h, `{"type":"quay","value":9,"was":6}`, state, map[string]int{"a_admin": 409})
	if a, b := hour("a_head2"), hour("b_head"); a != 7.5 || b != 6.0 {
		t.Errorf("giờ chuẩn A = %v, B = %v", a, b)
	}

	e.srv.Deps().Sessions.Set(tokSessions{"sup": &actor.Actor{UID: e.id["b_head"], U: "zz_sup", R: "super"}})
	e.must("DELETE", "/companies/"+e.a, "sup", "")
	if n := e.one(`select ((select count(*) from marketing_items where company_id = $1) + (select count(*) from marketing_standard_hours where company_id = $1))::text`, e.a); n != "0" {
		t.Errorf("xoá công ty còn %s dòng", n)
	}
	if s, _ := omap.MarshalString(r); !strings.Contains(s, `"canEdit":true`) {
		t.Errorf("Head sửa được: %s", s)
	}
}
