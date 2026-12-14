package sales

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0087): GET /public/bids chỉ trả khách của công ty chính (is_main) có trong
// kdOptions.moiThau của chính công ty đó (cách ly A / B: khách công ty khác, kể cả khi id lọt vào moiThau của Dezon, không ra),
// không đọc SĐT / email / địa chỉ, ghi chú chỉ ra làm mô tả sau khi bỏ SĐT / email; POST đăng ký ghi 1 dòng kd_dang_ky_thau,
// GET bid-registrations đọc lại được;
// bảng con không nhận dòng của khách công ty khác.
func TestMoiThau_DB(t *testing.T) {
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
	// công ty chính theo cờ is_main (không theo mã); chưa có thì tạo tạm 1 công ty chính, xoá khi xong
	if err := pool.QueryRow(bg, `select id::text from companies where is_main limit 1`).Scan(&dz); err != nil {
		dz = newCompany("ZZ_Dezon", "zz_main_bid")
		if _, err := pool.Exec(bg, `update companies set is_main = true where id = $1`, dz); err != nil {
			t.Fatal(err)
		}
	}
	other := newCompany("ZZ_Cong ty khac", "zz_khac_bid")
	lead := func(company, name, typ string) float64 {
		var id int64
		if err := pool.QueryRow(bg, `insert into sales_leads (company_id, customer_name, project_type, phone, email, address, note, bid_province)
			values ($1, $2, $3, '0912345678', 'zz@example.com', 'ZZ dia chi chi tiet', E'ZZ mo ta du an\nSĐT: 0912 345 678\nzz@example.com', 'Hà Nội') returning id`,
			company, name, typ).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from sales_leads where id = $1`, id) })
		return float64(id)
	}
	in := lead(dz, "ZZ_Dezon moi thau", "Nhà phố")
	out := lead(dz, "ZZ_Dezon khong moi", "")
	otherIn := lead(other, "ZZ_Khac moi thau", "")
	// kdOptions của từng công ty (giữ bản đang có của Dezon, trả lại khi xong)
	setOpt := func(company string, moiThau *omap.Map) {
		c := tenant.With(bg, tenant.Ctx{CongTyID: company})
		repo := newPgRepo(db)
		cur, err := repo.GetSetting(c, "kdOptions")
		if err != nil {
			t.Fatal(err)
		}
		if cur != nil {
			saved := cur.Val("gia_tri")
			t.Cleanup(func() { _ = repo.SaveSetting(c, "kdOptions", omap.Of("gia_tri", saved)) })
		} else {
			t.Cleanup(func() {
				_, _ = pool.Exec(bg, `delete from company_settings where company_id = $1 and setting_key = 'kdOptions'`, company)
			})
		}
		o, _ := omap.DeepClone(cur.Val("gia_tri")).(*omap.Map)
		if o == nil {
			o = omap.New()
		}
		if err := repo.SaveSetting(c, "kdOptions", omap.Of("gia_tri", o.Set("moiThau", moiThau))); err != nil {
			t.Fatal(err)
		}
	}
	key := func(id float64) string { return jsval.Str(id) }
	setOpt(dz, omap.Of(key(in), omap.Of("by", "ZZ", "at", "2026-12-01T02:00:00.000Z", "stage", "khong-chon"),
		key(otherIn), omap.Of("by", "ZZ", "at", "2026-12-01T02:00:00.000Z"))) // id công ty khác lọt vào moiThau của Dezon
	setOpt(other, omap.Of(key(otherIn), omap.Of("by", "ZZ", "at", "2026-12-01T02:00:00.000Z")))

	s := New(Deps{DB: db, Access: legacyAccess{}, Cfg: &config.Config{BidSyncKey: "zz-khoa"}})
	r, err := s.PublicBids(bg) // context không có phiên / công ty, như request công khai
	if err != nil {
		t.Fatal(err)
	}
	seen := map[float64]bool{}
	for _, x := range r.([]any) {
		seen[jsval.ToNumber(x.(*omap.Map).Val("id"))] = true
	}
	if !seen[in] || seen[out] || seen[otherIn] {
		t.Errorf("moiThau của Dezon %v, Dezon ngoài moiThau %v, công ty khác %v", seen[in], seen[out], seen[otherIn])
	}
	b, _ := omap.Marshal(r)
	for _, x := range []string{"0912345678", "0912 345 678", "zz@example.com", "ZZ dia chi", "ZZ_Khac", "ZZ_Dezon khong"} {
		if strings.Contains(string(b), x) {
			t.Errorf("API công khai lộ %q", x)
		}
	}
	if !strings.Contains(string(b), `"description":"ZZ mo ta du an"`) {
		t.Errorf("mô tả lấy từ ghi chú đã lọc: %s", b)
	}
	for _, x := range []string{`"title":"Nhà phố – ZZ_Dezon moi thau"`, `"province":"Hà Nội"`, `"openDate":"2026-12-01"`, `"deadline":"2026-12-31"`,
		`"bidStage":"Không chọn","closed":true`, `"publishedAt":"2026-12-01T09:00:00+07:00"`} {
		if !strings.Contains(string(b), x) {
			t.Errorf("thiếu %s: %s", x, b)
		}
	}
	rows, err := newPgRepo(db).PublicBidLeads(tenant.With(bg, tenant.Ctx{CongTyID: dz}), []float64{in, otherIn})
	if err != nil || len(rows) != 1 {
		t.Fatalf("PublicBidLeads: %v %v", rows, err)
	}
	// ghi_chu được đọc (làm mô tả qua bidScrub, kiểm ở trên); các cột liên hệ / nội bộ khác không bao giờ đọc
	for _, k := range []string{"sdt", "email", "dia_chi", "concept", "phu_trach", "cong_ty_id"} {
		if rows[0].Has(k) {
			t.Errorf("repo đọc cột không công khai %s", k)
		}
	}

	// ghi nhà thầu đăng ký: khách công ty khác (dù có trong moiThau của Dezon) -> 404; khách Dezon ngoài moiThau -> 404
	body := omap.Of("name", "ZZ Nhà thầu Minh Anh", "phone", "0912 345 678", "ref", "VT-1", "source", "Vua Thầu")
	for _, id := range []float64{otherIn, out} {
		if _, err := s.RegisterBid(bg, "zz-khoa", id, body); status(err) != 404 {
			t.Errorf("khách %v: %v", id, err)
		}
	}
	if _, err := s.RegisterBid(bg, "sai", in, body); status(err) != 403 {
		t.Errorf("sai khoá: %v", err)
	}
	res, err := s.RegisterBid(bg, "zz-khoa", in, body)
	if err != nil {
		t.Fatal(err)
	}
	regID := jsval.ToNumber(res.(*omap.Map).Val("id"))
	ctx, a := ctxAs("admin", dz)
	list, err := s.ListBidRegistrations(ctx, a, in)
	if err != nil {
		t.Fatal(err)
	}
	lb, _ := omap.Marshal(list)
	if len(list.([]any)) != 1 || !strings.Contains(string(lb), `"name":"ZZ Nhà thầu Minh Anh","phone":"0912345678","ref":"VT-1","source":"Vua Thầu"`) ||
		jsval.ToNumber(list.([]any)[0].(*omap.Map).Val("id")) != regID {
		t.Errorf("GET bid-registrations: %s", lb)
	}
	// công ty khác không đọc được (khách không thấy -> 404), không chèn được dòng con cho khách của Dezon
	octx, oa := ctxAs("admin", other)
	if _, err := s.ListBidRegistrations(octx, oa, in); status(err) != 404 {
		t.Errorf("công ty khác đọc: %v", err)
	}
	if _, err := newPgRepo(db).InsertBidRegistration(octx, omap.Of("khach_hang_id", in, "ten_nha_thau", "ZZ X", "sdt", "0912345678")); err == nil {
		t.Error("công ty khác chèn được dòng cho khách của Dezon")
	}
	// database chặn SĐT sai dạng
	if _, err := newPgRepo(db).InsertBidRegistration(ctx, omap.Of("khach_hang_id", in, "ten_nha_thau", "ZZ X", "sdt", "09-12")); err == nil {
		t.Error("database nhận SĐT sai dạng")
	}

	// thông tin đăng: ngày yyyy-mm-dd, "" -> null
	repo := newPgRepo(db)
	p := omap.New()
	if err := bidFields(omap.Of("bidTitle", "ZZ Tiêu đề", "bidOpenDate", "2026-12-03", "bidDeadline", "2027-01-15", "bidFinishDate", ""), p); err != nil {
		t.Fatal(err)
	}
	got, err := repo.UpdateLead(ctx, in, p)
	if err != nil || got == nil {
		t.Fatalf("ghi: %v %v", got, err)
	}
	if lo := leadOut(got, nil); lo.Val("bidTitle") != "ZZ Tiêu đề" || lo.Val("bidOpenDate") != "2026-12-03" || lo.Val("bidDeadline") != "2027-01-15" ||
		lo.Val("bidFinishDate") != "" {
		t.Errorf("leadOut sau khi ghi: %v", lo)
	}
	r, _ = s.PublicBids(bg)
	if b, _ := omap.Marshal(r); !strings.Contains(string(b), `"slug":"zz-tieu-de","title":"ZZ Tiêu đề"`) ||
		!strings.Contains(string(b), `"openDate":"2026-12-03","deadline":"2027-01-15"`) {
		t.Errorf("sau khi nhập thông tin đăng: %s", b)
	}
}
