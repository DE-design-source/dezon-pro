package sales

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0062): GET /public/bids chỉ trả khách đang đăng của công ty mã 'dezon'
// (cách ly A / B: khách đang đăng của công ty khác không lọt ra), không đọc SĐT / email / địa chỉ / ghi chú.
func TestPublicBids_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	newCompany := func(name, code string) string {
		var id string
		if err := pool.QueryRow(bg, `insert into companies (name, code) values ($1, $2) returning id::text`, name, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from companies where id = $1`, id) })
		return id
	}
	var dz string
	if err := pool.QueryRow(bg, `select id::text from companies where code = 'dezon' limit 1`).Scan(&dz); err != nil {
		dz = newCompany("ZZ_Dezon", "dezon")
	}
	other := newCompany("ZZ_Cong ty khac", "zz_khac_bid")
	lead := func(company string, published bool, name string) float64 {
		var id int64
		if err := pool.QueryRow(bg, `insert into sales_leads (company_id, customer_name, phone, email, address, note, bid_published, bid_title,
			bid_province, bid_deadline, bid_published_at) values ($1, $2, '0912345678', 'zz@example.com', 'ZZ dia chi chi tiet', 'ZZ ghi chu noi bo',
			$3, 'ZZ Dự án ' || $2, 'Hà Nội', '2027-03-22', case when $3 then now() end) returning id`, company, name, published).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from sales_leads where id = $1`, id) })
		return float64(id)
	}
	pub := lead(dz, true, "ZZ_Dezon dang")
	hidden := lead(dz, false, "ZZ_Dezon chua dang")
	otherPub := lead(other, true, "ZZ_Khac dang")

	rows, err := newPgRepo(db).PublicBids(bg)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[float64]bool{}
	for _, r := range rows {
		seen[jsval.ToNumber(r.Val("id"))] = true
		for _, k := range []string{"sdt", "email", "dia_chi", "ghi_chu", "concept", "phu_trach", "cong_ty_id"} {
			if r.Has(k) {
				t.Errorf("repo đọc cột không công khai %s", k)
			}
		}
	}
	if !seen[pub] || seen[hidden] || seen[otherPub] {
		t.Errorf("đang đăng của Dezon %v, chưa đăng %v, công ty khác %v", seen[pub], seen[hidden], seen[otherPub])
	}
	out, err := New(Deps{DB: db}).PublicBids(bg) // context không có phiên / công ty, như request công khai
	if err != nil {
		t.Fatal(err)
	}
	b, _ := omap.Marshal(out)
	for _, x := range []string{"0912345678", "zz@example.com", "ZZ dia chi", "ZZ ghi chu", "ZZ_Khac", "ZZ_Dezon chua"} {
		if strings.Contains(string(b), x) {
			t.Errorf("API công khai lộ %q", x)
		}
	}
	if !strings.Contains(string(b), `"title":"ZZ Dự án ZZ_Dezon dang"`) || !strings.Contains(string(b), `"deadline":"2027-03-22"`) {
		t.Errorf("thiếu dự án đang đăng: %s", b)
	}

	// ghi qua tầng database: ngày yyyy-mm-dd, "" -> null, bật đăng ghi thời điểm đăng
	ctx := tenant.With(bg, tenant.Ctx{CongTyID: dz})
	repo := newPgRepo(db)
	old, err := repo.GetLead(ctx, hidden)
	if err != nil || old == nil {
		t.Fatalf("đọc khách: %v %v", old, err)
	}
	p := omap.New()
	if err := bidFields(omap.Of("bidPublished", true, "bidOpenDate", "2026-12-01", "bidDeadline", "", "bidFinishDate", "2027-09-30"), p, old, time.Now()); err == nil {
		t.Fatal("bỏ hạn mà vẫn bật đăng được")
	}
	p = omap.New()
	if err := bidFields(omap.Of("bidPublished", true, "bidOpenDate", "2026-12-01", "bidFinishDate", ""), p, old, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, err := repo.UpdateLead(ctx, hidden, p)
	if err != nil || got == nil {
		t.Fatalf("ghi: %v %v", got, err)
	}
	if lo := leadOut(got, nil); lo.Val("bidPublished") != true || lo.Val("bidOpenDate") != "2026-12-01" || lo.Val("bidFinishDate") != "" ||
		lo.Val("bidDeadline") != "2027-03-22" || jsval.Str(lo.Val("bidPublishedAt")) == "" {
		t.Errorf("leadOut sau khi ghi: %v", lo)
	}
}
