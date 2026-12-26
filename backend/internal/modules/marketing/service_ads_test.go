package marketing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeLeads: n khách của từng nguồn vào ngày đầu kỳ được hỏi.
type fakeLeads map[string]int

func (f fakeLeads) LeadSources(_ context.Context, from, _ string) (*contracts.LeadSources, error) {
	at, _ := parseAt(from)
	out := &contracts.LeadSources{}
	for src, n := range f {
		for range n {
			out.Leads = append(out.Leads, contracts.Lead{Source: src, Day: at.In(vn).Format(dayFmt)})
		}
	}
	return out, nil
}

func adsSvc(leads fakeLeads) (*Service, *fakeRepo) {
	s, r := staffSvc()
	s.leads = leads
	r.staff = []*omap.Map{
		omap.Of("id", 1.0, "tai_khoan_id", nil, "ten", "Nghĩa", "vi_tri", "ads", "nhom", "ADS", "trang_thai", stWork, "cap_nhat", "t1"),
		omap.Of("id", 2.0, "tai_khoan_id", nil, "ten", "Hoàng", "vi_tri", "ctv", "nhom", "ALL", "trang_thai", stWork, "cap_nhat", "t2")}
	r.salaries = []*omap.Map{omap.Of("id", 1.0, "nhan_su_id", 1.0, "thang", "2026-11-01", "loai", payMonth, "so_tien", 5e6)}
	return s, r
}

func setAds(key string, value, was any) *omap.Map {
	return omap.Of("staffId", 1.0, "month", "2026-12", "key", key, "value", value, "was", was)
}

// Bốn ví dụ Thưởng Ads trong spec; số lead bằng tab Hiệu suất của đúng page phụ trách.
func TestThuongAds(t *testing.T) {
	for n, want := range map[int][2]float64{40: {5e6, 9.25e6}, 77: {5e6, 87.32e6}, 32: {5e6, 0}, 28: {0, 0}} {
		s, _ := adsSvc(fakeLeads{"Facebook Decox": n, "Vua Thầu": 3, "Bạn giới thiệu": 9})
		a, ctx := as(uidHead, "head", "admin", "c1")
		out, err := s.SetAdsKPI(ctx, a, setAds("pages", []any{"decox"}, []any{}))
		if err != nil {
			t.Fatal(err)
		}
		l := out.Val("staff").([]any)
		x := l[0].(*omap.Map)
		if len(l) != 1 || x.Val("leads") != float64(n) || x.Val("baseDue") != want[0] || x.Val("bonus") != want[1] {
			t.Errorf("%d lead: %s", n, str(t, out))
		}
		p, err := s.Performance(ctx, a, "2026-12-01", "2026-12-31")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range jsval.AsArray(jsval.AsMap(p.Val("leads")).Val("rows")) {
			if m := jsval.AsMap(r); m.Val("id") == "decox" && m.Val("total") != x.Val("leads") {
				t.Errorf("lệch tab Hiệu suất: %v và %v", m.Val("total"), x.Val("leads"))
			}
		}
	}
	// mốc thấp hơn mức bắt đầu lũy tiến: phần lũy tiến là 0, không âm
	k := adsRow(nil, "2026-12").Set("lead_moc", 10.0)
	if _, b := adsBonus(k, 20); b != 5e6 {
		t.Errorf("dưới mức lũy tiến: %v", b)
	}
}

func TestKpiAdsTheoThang(t *testing.T) {
	s, r := adsSvc(fakeLeads{"Decox": 31})
	a, ctx := as(uidHead, "head", "admin", "c1")
	set := func(month, key string, value, was any) {
		t.Helper()
		if _, err := s.SetAdsKPI(ctx, a, setAds(key, value, was).Set("month", month)); err != nil {
			t.Fatal(err)
		}
	}
	set("2026-12", "pages", []any{"decox", "vt", "decox"}, []any{})
	set("2027-02", "min", 50.0, 30.0)
	set("2027-01", "h1", 1.0, 700000.0)
	for month, want := range map[string]string{
		"2026-11": `{"staffId":1,"name":"Nghĩa","base":5000000,"min":30,"moc":35,"atMoc":5000000,"start":35,"h1":700000,"h2":30000,"pages":[],"leads":0,"baseDue":0,"bonus":0}`,
		"2026-12": `{"staffId":1,"name":"Nghĩa","base":5000000,"min":30,"moc":35,"atMoc":5000000,"start":35,"h1":700000,"h2":30000,"pages":["decox","vt"],"leads":31,"baseDue":5000000,"bonus":0}`,
		"2027-01": `{"staffId":1,"name":"Nghĩa","base":5000000,"min":30,"moc":35,"atMoc":5000000,"start":35,"h1":1,"h2":30000,"pages":["decox","vt"],"leads":31,"baseDue":5000000,"bonus":0}`,
		"2027-03": `{"staffId":1,"name":"Nghĩa","base":5000000,"min":50,"moc":35,"atMoc":5000000,"start":35,"h1":700000,"h2":30000,"pages":["decox","vt"],"leads":31,"baseDue":0,"bonus":0}`,
	} {
		out, err := s.AdsKPI(ctx, a, month)
		if err != nil {
			t.Fatal(err)
		}
		if got := str(t, out.Val("staff").([]any)[0]); got != want {
			t.Errorf("tháng %s: %s", month, got)
		}
	}
	n := len(r.adsKPIs)
	set("2026-12", "pages", []any{"vt", "decox"}, []any{"decox", "vt"})
	if len(r.adsKPIs) != n {
		t.Error("chọn lại đúng các page cũ không được thêm dòng")
	}
	// chưa nhập lương: null, không phải 0; không có số lead thì không tính thưởng
	r.salaries, s.leads = nil, nil
	out, _ := s.AdsKPI(ctx, a, "2026-12")
	if x := out.Val("staff").([]any)[0].(*omap.Map); x.Val("base") != nil || x.Val("leads") != nil || x.Val("baseDue") != nil || x.Val("bonus") != nil {
		t.Errorf("chưa có số: %s", str(t, x))
	}
	// nghỉ thì không còn cột
	r.staff[0].Set("trang_thai", stLeft).Set("ngay_nghi", "2027-01-01")
	if out, _ = s.AdsKPI(ctx, a, "2027-01"); len(out.Val("staff").([]any)) != 0 {
		t.Errorf("đã nghỉ: %s", str(t, out))
	}
}

func TestKpiAdsTuChoi(t *testing.T) {
	s, r := adsSvc(fakeLeads{})
	head, ctx := as(uidHead, "head", "admin", "c1")
	good := func() *omap.Map { return setAds("min", 40.0, 30.0) }
	for name, c := range map[string]struct {
		b    *omap.Map
		code int
	}{
		"số âm": {good().Set("value", -1.0), 400}, "chữ": {good().Set("value", "abc"), 400}, "lẻ": {good().Set("value", 1.5), 400},
		"lead quá lớn": {good().Set("value", 1e6), 400}, "tham số lạ": {good().Set("key", "base"), 400}, "thiếu was": {good().Set("was", nil), 400},
		"tháng": {good().Set("month", "12-2026"), 400}, "page lạ": {setAds("pages", []any{"cua-cong-ty-khac"}, []any{}), 400},
		"page sai kiểu": {setAds("pages", "decox", []any{}), 400}, "bản cũ": {good().Set("was", 31.0), 409},
		"page bản cũ": {setAds("pages", []any{"vt"}, []any{"decox"}), 409}, "không chạy ads": {good().Set("staffId", 2.0), 404}, "mã lạ": {good().Set("staffId", 9.0), 404},
	} {
		if _, err := s.SetAdsKPI(ctx, head, c.b); status(err) != c.code || len(r.adsKPIs) != 0 {
			t.Errorf("%s: %v, muốn %d", name, err, c.code)
		}
	}
	// nhân viên có ô Tạo, người có ô Sửa của tab, quản trị không được tick: không xem, không sửa
	for _, x := range [][2]string{{uidHead, "staff"}, {uidQS, "staff"}, {uidMy, "staff"}, {uidMy, "admin"}} {
		a, actx := as(x[0], "u", x[1], "c1")
		if out, err := s.AdsKPI(actx, a, "2026-12"); status(err) != 403 || out != nil {
			t.Errorf("%v xem: %v", x, err)
		}
		if _, err := s.SetAdsKPI(actx, a, good()); status(err) != 403 || len(r.adsKPIs) != 0 {
			t.Errorf("%v sửa: %v", x, err)
		}
	}
}

// Nối người thêm tay với tài khoản đã có dòng: KPI theo sang; nhân viên có ô Tạo không nối được người đã có KPI Ads.
func TestNoiChuyenKpiAds(t *testing.T) {
	s, r := adsSvc(fakeLeads{})
	head, ctx := as(uidHead, "head", "admin", "c1")
	if _, err := s.SetAdsKPI(ctx, head, setAds("min", 40.0, 30.0)); err != nil {
		t.Fatal(err)
	}
	r.salaries = nil
	r.staff = append(r.staff, omap.Of("id", 5.0, "tai_khoan_id", uidMy, "ten", "Trần My", "vi_tri", "ads", "nhom", "ADS", "trang_thai", stWork, "cap_nhat", "t5"))
	link := omap.Of("userId", uidMy, "updatedAt", "t1")
	tao, tctx := as(uidHead, "head", "staff", "c1")
	if _, err := s.LinkStaff(tctx, tao, "1", link); status(err) != 403 {
		t.Errorf("nhân viên nối người có KPI Ads: %v", err)
	}
	if _, err := s.LinkStaff(ctx, head, "1", link); err != nil {
		t.Fatal(err)
	}
	if len(r.adsKPIs) != 1 || r.adsKPIs[0].Val("nhan_su_id") != 5.0 {
		t.Errorf("KPI sau khi nối: %s", str(t, r.adsKPIs))
	}
}
