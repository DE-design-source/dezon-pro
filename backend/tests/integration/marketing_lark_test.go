package integration

import (
	"context"
	"os"
	"strings"
	"testing"

	"qspro-backend/internal/modules/marketing"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/tenant"
)

// Nhập việc Lark vào database thật: đủ 361 việc, đúng số đối chiếu, chạy lại không thêm, thiếu người thì không ghi, công ty khác không thấy.
func TestMarketingNhapLark_DB(t *testing.T) {
	e := newMktEnv(t)
	data, err := os.ReadFile("../../../frontend/src/pages/Marketing/data/mktRealData.js")
	if err != nil {
		t.Fatal(err)
	}
	for team, keys := range map[string]string{"BRANDS": "design dezon indust mas", "THAU": "dc kp smt hmc hmp tn vt"} {
		for _, k := range strings.Fields(keys) {
			e.exec(`insert into marketing_pages (company_id, page_key, page_name, team_key, page_code) values ($1, $2, $2, $3, $2)`, e.a, k, team)
		}
	}
	staff := func(name, pos, status string, left any) {
		e.exec(`insert into marketing_staff (company_id, staff_name, position_key, status, left_date) values ($1, $2, $3, $4, $5::date)`,
			e.a, name, pos, status, left)
	}
	for _, x := range [][2]string{{"Minh Hằng", "head"}, {"Thái", "media"}, {"Vũ", "media"}, {"Phượng", "content"}, {"Hồng Minh", "intern_media"},
		{"Quỳnh", "intern_media"}, {"Thảo", "content"}, {"My", "intern_content"}, {"Hoàng", "ctv"}} {
		staff(x[0], x[1], "work", nil)
	}
	svc := marketing.New(marketing.Deps{DB: e.srv.Deps().DB})
	ctx := tenant.With(context.Background(), tenant.Ctx{CongTyID: e.a})
	count := func(company string) string {
		return e.one(`select count(*)::text from marketing_tasks where company_id = $1`, company)
	}

	if _, err := svc.ImportLark(ctx, data, nil, true); err == nil || !strings.Contains(err.Error(), "Đại") || count(e.a) != "0" {
		t.Fatalf("thiếu Đại: %v, %s việc", err, count(e.a))
	}
	staff("Đại", "media", "left", "2026-12-01")
	r, err := svc.ImportLark(ctx, data, nil, true)
	if err != nil || r.New() != 361 || count(e.a) != "361" || count(e.b) != "0" {
		t.Fatalf("nhập: %+v %v, A %s, B %s", r, err, count(e.a), count(e.b))
	}
	if r, err = svc.ImportLark(ctx, data, nil, true); err != nil || r.New() != 0 || count(e.a) != "361" {
		t.Fatalf("chạy lại: %+v %v", r, err)
	}

	perf := e.must("GET", "/marketing/performance?from=2026-11-01&to=2026-11-30", "a_head", "")
	ov := jsval.AsMap(perf.Val("overview"))
	if ov.Val("done") != 213.0 || ov.Val("points") != 300.0 {
		t.Errorf("tổng quan: %v", ov)
	}
	want := map[string]float64{"Phượng": 118, "Thảo": 184, "Thái": 68, "Vũ": 89, "My": 51, "Hồng Minh": 20, "Quỳnh": 0, "Đại": 8}
	for _, x := range jsval.AsArray(perf.Val("staff")) {
		m := jsval.AsMap(x)
		if p, ok := want[jsval.Str(m.Val("name"))]; ok {
			if m.Val("points") != p {
				t.Errorf("%v: %v điểm, muốn %v", m.Val("name"), m.Val("points"), p)
			}
			delete(want, jsval.Str(m.Val("name")))
		}
	}
	if len(want) > 0 {
		t.Errorf("thiếu dòng: %v", want)
	}

	// việc đã đăng không có link: mở được, kéo lùi trạng thái được
	id := e.one(`select id::text from marketing_tasks where company_id = $1 and source_ref = 'lark:T1'`, e.a)
	d := e.must("GET", "/marketing/tasks/"+id, "a_head", "")
	if d.Val("postedNoLink") != true { // giao diện dựa vào khoá này để hỏi trước khi làm mất ngày cũ
		t.Errorf("postedNoLink: %v", d.Val("postedNoLink"))
	}
	if post := jsval.AsMap(d.Val("post")); post == nil || post.Val("url") != "" {
		t.Errorf("việc đã đăng: %v", d.Val("post"))
	}
	d = e.must("POST", "/marketing/tasks/"+id+"/status", "a_admin", `{"status":"doing","updatedAt":"`+jsval.Str(d.Val("updatedAt"))+`"}`)
	if d.Val("status") != "doing" || d.Val("post") != nil || d.Has("postedNoLink") {
		t.Errorf("kéo lùi: %v %v", d.Val("status"), d.Val("post"))
	}
}
