package integration

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Content theo team trên database thật: tự gắn khi tạo, duyệt xong người đó có điểm, công ty khác không thấy, không chọn chéo công ty.
func TestMarketingContentTeam_DB(t *testing.T) {
	e := newMktEnv(t)
	const path = "/marketing/team-writers"
	body := `{"team":"BRANDS","userId":"` + e.id["a_vu"] + `","was":""}`
	if code, _, raw := e.call("PATCH", path, "a_my", body); code != 403 {
		t.Errorf("nhân viên sửa: %d %s", code, raw)
	}
	if code, _, raw := e.call("PATCH", path, "b_lead", body); code != 400 {
		t.Errorf("người công ty khác: %d %s", code, raw)
	}
	e.must("PATCH", path, "a_lead", body)
	if code, _, raw := e.call("PATCH", path, "a_lead", body); code != 409 {
		t.Errorf("bản cũ: %d %s", code, raw)
	}
	if _, _, raw := e.call("GET", path, "b_lead", ""); strings.Contains(raw, e.id["a_vu"]) {
		t.Errorf("công ty B thấy: %s", raw)
	}

	p := e.task("ZZ content tự gắn", "a_my")
	id := p[strings.LastIndex(p, "/")+1:]
	got := e.must("GET", p, "a_lead", "")
	if c := jsval.AsMap(got.Val("contentBy")); c == nil || c.Val("id") != e.id["a_vu"] {
		t.Fatalf("việc không tự gắn: %v", got.Val("contentBy"))
	}
	e.exec(`update marketing_tasks set status = 'approved', completed_at = '2025-12-10 10:00+07' where id = $1`, id)
	r := e.must("GET", "/marketing/performance?from=2025-12-01&to=2025-12-31", "a_lead", "")
	for _, x := range jsval.AsArray(r.Val("staff")) {
		if m := jsval.AsMap(x); m.Val("userId") == e.id["a_vu"] && m.Val("points") != 1.0 {
			t.Errorf("người viết content chưa có điểm: %v", m)
		}
	}
	e.must("PATCH", path, "a_lead", `{"team":"BRANDS","userId":"","was":"`+e.id["a_vu"]+`"}`)
}
