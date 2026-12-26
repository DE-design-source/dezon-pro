package integration

import (
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// KPI, điểm qua HTTP trên database thật: sửa rồi đọc bằng tài khoản khác, tháng trước không đổi, cách ly công ty, hai Head cùng sửa.
func TestMarketingChiTieu_DB(t *testing.T) {
	e := newMktEnv(t)
	const path = "/marketing/targets"
	post := func(tok string) any {
		t.Helper()
		return jsval.AsMap(jsval.AsArray(e.must("GET", path, tok, "").Val("pages"))[0]).Val("post")
	}
	set := func(tok, value, was string) int {
		t.Helper()
		code, _, _ := e.call("PATCH", path, tok, `{"kind":"page_kpi","subject":"decox","type":"post","value":`+value+`,"was":`+was+`}`)
		return code
	}
	if got := post("a_my"); got != 15.0 {
		t.Fatalf("mặc định: %v", got)
	}
	e.must("PATCH", path, "a_head", `{"kind":"page_kpi","subject":"decox","type":"post","value":20,"was":15}`)
	if a, b := post("a_head2"), post("b_head"); a != 20.0 || b != 15.0 {
		t.Errorf("máy khác thấy %v, công ty B thấy %v", a, b)
	}
	for _, c := range []struct {
		tok, value, was string
		code            int
	}{{"a_head2", "30", "15", 409}, {"a_my", "30", "20", 403}, {"a_khac", "30", "20", 403}, {"", "30", "20", 401}, {"a_head", "-1", "20", 400}, {"a_head", "1.5", "20", 400}, {"a_head", `"30"`, "20", 400}} {
		if got := set(c.tok, c.value, c.was); got != c.code {
			t.Errorf("%+v: %d", c, got)
		}
	}
	if got := post("a_head"); got != 20.0 {
		t.Errorf("bị từ chối mà số đổi: %v", got)
	}
	if code := set("b_head", "33", "15"); code != 200 || post("a_head") != 20.0 || post("b_head") != 33.0 {
		t.Errorf("công ty B sửa: %d, A = %v, B = %v", code, post("a_head"), post("b_head"))
	}
	if code, _, _ := e.call("GET", path, "a_khac", ""); code != 403 {
		t.Errorf("không có quyền mà đọc được: %d", code)
	}

	// dời lần sửa về tháng 1/2026: tháng 12/2025 vẫn số mặc định
	e.exec(`update marketing_targets set effective_month = '2026-01-01' where company_id = $1`, e.a)
	kpi := func(q string) any {
		r := e.must("GET", "/marketing/performance?"+q, "a_head", "")
		return jsval.AsMap(jsval.AsMap(jsval.AsArray(r.Val("pages"))[0]).Val("post")).Val("target")
	}
	if a, b, c := kpi("from=2025-12-01&to=2025-12-31"), kpi("from=2026-01-01&to=2026-01-31"), kpi("from=2025-12-01&to=2026-01-31"); a != 15.0 || b != 20.0 || c != 35.0 {
		t.Errorf("theo tháng: %v %v %v", a, b, c)
	}

	// điểm lẻ 0,5, buổi quay
	r := e.must("PATCH", path, "a_admin", `{"kind":"points","type":"video","value":2.5,"was":2}`)
	if jsval.AsMap(r.Val("points")).Val("video") != 2.5 {
		t.Errorf("điểm: %v", r)
	}
	r = e.must("PATCH", path, "a_head", `{"kind":"team_shoot","subject":"THAU","value":6,"was":4}`)
	if jsval.AsMap(jsval.AsArray(r.Val("shoots"))[1]).Val("kpi") != 6.0 {
		t.Errorf("buổi quay: %v", r)
	}

	// nhiều Head cùng sửa một ô: đúng một người được, cả khi tháng này chưa có dòng lẫn đã có dòng
	for _, was := range []string{"20", ""} {
		if was == "" {
			was = jsval.Str(post("a_head"))
		}
		var wg sync.WaitGroup
		codes := make([]int, 6)
		for i := range codes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				codes[i], _, _ = e.call("PATCH", path, []string{"a_head", "a_head2"}[i%2],
					`{"kind":"page_kpi","subject":"decox","type":"post","value":`+jsval.Str(float64(40+len(was)*100+i))+`,"was":`+was+`}`)
			}()
		}
		wg.Wait()
		ok := 0
		for _, c := range codes {
			if c == 200 {
				ok++
			} else if c != 409 {
				t.Errorf("sửa cùng lúc: %v", codes)
			}
		}
		if ok != 1 {
			t.Errorf("sửa cùng lúc từ %s: %v", was, codes)
		}
	}
}

// Quản trị bị giới hạn chỉ có ô Xem không sửa được; người sửa được nhân sự mà không phải Head cũng vậy.
func TestMarketingChiTieuQuyen_DB(t *testing.T) {
	e := newMktEnv(t)
	const body = `{"kind":"points","type":"post","value":3,"was":1}`
	e.exec(`insert into access_grants (company_id, user_id, grants) values ($1, $2, '{"marketing":{"tasks":["view"]}}'::jsonb)`, e.a, e.id["a_admin"])
	e.exec(`update access_grants set grants = '{"marketing":{"staff":["view","edit"]}}'::jsonb where user_id = $1`, e.id["a_khac"])
	for _, k := range []string{"a_admin", "a_khac"} {
		if code, _, raw := e.call("PATCH", "/marketing/targets", k, body); code != 403 || !strings.Contains(raw, "Head") {
			t.Errorf("%s sửa: %d %s", k, code, raw)
		}
		var r *omap.Map = e.must("GET", "/marketing/targets", k, "")
		if r.Val("canEdit") != false || jsval.AsMap(r.Val("points")).Val("post") != 1.0 {
			t.Errorf("%s xem: %v", k, r)
		}
	}
}
