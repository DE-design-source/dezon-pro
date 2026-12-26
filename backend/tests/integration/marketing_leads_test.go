package integration

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
)

// Số lead của tab Hiệu suất trên database thật: xếp nguồn, giờ VN, không lộ dữ liệu khách, không lẫn công ty.
func TestMarketingLead_DB(t *testing.T) {
	e := newMktEnv(t)
	t.Cleanup(func() {
		_, _ = e.pool.Exec(t.Context(), `delete from sales_leads where customer_name like 'ZZKhach%'`)
	})
	e.exec(`insert into marketing_pages (company_id, page_key, page_name, team_key, page_code) values ($1, 'hmc', 'HMcons', 'THAU', 'HMC')`, e.a)
	lead := func(company, source, stage, at string) {
		e.exec(`insert into sales_leads (id, company_id, customer_name, phone, estimated_value_vnd, lead_source, stage, created_at)
			values ((select coalesce(max(id), 0) + 1 from sales_leads), $1, 'ZZKhach bí mật', '0900111222', 987654321, $2, $3, $4::timestamptz)`,
			company, source, stage, at)
	}
	e.exec(`insert into company_settings (id, company_id, setting_key, setting_value) values
		((select coalesce(max(id), 0) + 1 from company_settings), $1, 'mkAds', '{"kenh":["Page HM mới"],"biDanh":{"Page HM mới":["Facebook HM Cons"]}}'::jsonb)`, e.a)
	lead(e.a, "Page HM mới", "chot-hd", "2025-12-01 00:30+07")
	lead(e.a, "HM Cons", "tiep-can", "2025-12-31 23:30+07")
	lead(e.a, "Chị ZZNguồn Riêng", "tiep-can", "2025-12-10 10:00+07")
	lead(e.a, "HM Cons", "tiep-can", "2025-11-30 23:30+07")
	lead(e.a, "HM Cons", "tiep-can", "2026-01-01 00:30+07")
	lead(e.b, "HM Cons", "tiep-can", "2025-12-10 10:00+07")

	const dec = "/marketing/performance?from=2025-12-01&to=2025-12-31"
	code, r, raw := e.call("GET", dec, "a_my", "")
	if code != 200 {
		t.Fatalf("%d %s", code, raw)
	}
	l := jsval.AsMap(r.Val("leads"))
	rows := jsval.AsArray(l.Val("rows"))
	if l.Val("total") != 3.0 || l.Val("fromPages") != 2.0 || len(rows) != 2 {
		t.Fatalf("lead: %s", raw)
	}
	hmc := jsval.AsMap(rows[0])
	if hmc.Val("id") != "hmc" || hmc.Val("total") != 2.0 || hmc.Val("won") != 1.0 || jsval.AsMap(l.Val("top")).Val("id") != "hmc" {
		t.Errorf("HMcons: %s", raw)
	}
	for _, secret := range []string{"ZZKhach", "0900111222", "987654321", "ZZNguồn"} {
		if strings.Contains(raw, secret) {
			t.Errorf("lộ %q: %s", secret, raw)
		}
	}
	if b := jsval.AsMap(e.must("GET", dec, "b_lead", "").Val("leads")); b.Val("total") != 1.0 {
		t.Errorf("công ty B: %v", b)
	}
	if code, _, raw := e.call("GET", dec, "a_khac", ""); code != 403 {
		t.Errorf("không quyền: %d %s", code, raw)
	}
}
