package marketing

import (
	"context"
	"math"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type fakeSources contracts.LeadSources

func (f *fakeSources) LeadSources(context.Context, string, string) (*contracts.LeadSources, error) {
	return (*contracts.LeadSources)(f), nil
}

// costSvc: tháng 12/2026, decox (BRANDS) 3 điểm: 1 post + 1 video của My; vt (THAU) 1 điểm: 1 post của My và CTV Hoàng.
func costSvc() (*Service, *fakeRepo) {
	s, r := staffSvc()
	task := func(id float64, page, kind, done, due string) *omap.Map {
		return omap.Of("id", id, "trang", page, "loai", kind, "trang_thai", "approved", "hoan_thanh_luc", done, "han", due)
	}
	r.tasks = []*omap.Map{task(1, "decox", "post", "2026-12-05T03:00:00.000Z", "2026-12-05"), task(2, "decox", "video", "2026-12-06T03:00:00.000Z", "2026-12-06"),
		task(3, "vt", "post", "2026-12-07T03:00:00.000Z", "2026-12-07"), task(4, "vt", "post", "2026-11-30T03:00:00.000Z", "2026-12-02"),
		task(5, "vt", "post", "", "2026-12-20"), task(6, "vt", "post", "", "2027-01-02")}
	who := func(id, task float64, uid, staff any, role string) *omap.Map {
		return omap.Of("id", id, "cong_viec_id", task, "tai_khoan_id", uid, "nhan_su_id", staff, "ten", "x", "vai_tro", role)
	}
	r.people = []*omap.Map{who(1, 1, uidMy, nil, roleDoer), who(2, 2, uidMy, nil, roleDoer), who(3, 3, uidMy, nil, roleDoer), who(4, 3, nil, 2.0, roleDoer)}
	staff := func(id float64, uid any, pos, team string) *omap.Map {
		return omap.Of("id", id, "tai_khoan_id", uid, "ten", "NS"+jsval.Str(id), "vi_tri", pos, "nhom", team, "trang_thai", stWork)
	}
	r.staff = []*omap.Map{staff(1, uidMy, "media", "ALL"), staff(2, nil, "ctv", "ALL"), staff(3, uidVu, "content", "ALL"), staff(4, uidHead, "head", "ALL"), staff(5, nil, "ads", "ADS")}
	pay := func(id float64, kind string, amount float64) *omap.Map {
		return omap.Of("id", id, "nhan_su_id", id, "thang", "2026-11-01", "loai", kind, "so_tien", amount)
	}
	r.salaries = []*omap.Map{pay(1, payMonth, 9e6), pay(2, payJob, 3e5), pay(3, payMonth, 3e6), pay(4, payMonth, 8e6), pay(5, payMonth, 5e6)}
	r.writers = []*omap.Map{omap.Of("id", 1.0, "nhom", "BRANDS", "tai_khoan_id", uidVu)}
	r.adsKPIs = []*omap.Map{omap.Of("id", 1.0, "nhan_su_id", 5.0, "thang", "2026-11-01", "lead_toi_thieu", 2.0, "lead_moc", 35.0, "thuong_moc", 5e6,
		"luy_tien_tu", 35.0, "he_so_1", 7e5, "he_so_2", 3e4, "trang", []any{"decox", "vt"})}
	r.items = []*omap.Map{omap.Of("id", 1.0, "loai", itemEquip), omap.Of("id", 2.0, "loai", itemEquip), omap.Of("id", 3.0, "loai", itemSoft)}
	ver := func(id, price float64, shoot bool) *omap.Map {
		return omap.Of("id", id, "vat_dung_id", id, "thang", "2026-11-01", "ten", "x", "gia", price, "so_luong", 1.0, "so_nam", 1.0, "dung_quay", shoot, "chu_ky", "month")
	}
	r.itemVers = []*omap.Map{ver(1, 12e6, false), ver(2, 24e6, true), ver(3, 4e5, false)}
	cost := func(task, amount float64, at string) *omap.Map {
		return omap.Of("id", amount, "cong_viec_id", task, "so_tien", amount, "ngay_tao", at)
	}
	// tính theo ngày của việc, giờ VN: việc 5 chưa xong theo hạn 20/12; khoản 111 của việc 4 xong tháng 11 không vào; khoản 222 ghi 1/1
	// vào việc 1 xong tháng 12 vẫn vào tháng 12
	r.costs = []*omap.Map{cost(1, 2e6, "2026-12-03T03:00:00.000Z"), cost(4, 111, "2026-11-30T16:59:00.000Z"),
		cost(5, 5e5, "2026-11-30T17:00:00.000Z"), cost(1, 222, "2026-12-31T17:00:00.000Z")}
	s.leads = &fakeSources{
		Leads: []contracts.Lead{{Source: "Facebook Decox", Day: "2026-12-03", Closed: true}, {Source: "Vua Thầu", Day: "2026-12-03"},
			{Source: "Zalo Decox", Day: "2026-12-03"}, {Source: "Bạn giới thiệu", Day: "2026-12-03"}},
		Channels: []contracts.LeadChannel{{Name: "Facebook Decox", Spend: map[string]float64{"2026-12-01": 1e6, "2026-12-31": 2e6, "2026-11-30": 9e6, "2027-01-01": 9e6}},
			{Name: "Vua Thầu", Spend: map[string]float64{"2026-12-02": 1e6}}, {Name: adsSite, Spend: map[string]float64{"2026-12-02": 7e5}}},
	}
	return s, r
}

func report(t *testing.T, s *Service, from, to string) (rows map[string]*omap.Map, order []string, out *omap.Map) {
	t.Helper()
	a, ctx := as(uidHead, "head", "admin", "c1")
	out, err := s.CostReport(ctx, a, from, to)
	if err != nil {
		t.Fatal(err)
	}
	rows = map[string]*omap.Map{}
	for _, x := range jsval.AsArray(out.Val("rows")) {
		m := jsval.AsMap(x)
		rows[jsval.Str(m.Val("id"))] = m
		order = append(order, jsval.Str(m.Val("id")))
	}
	return rows, order, out
}

func near(t *testing.T, what string, got any, want float64) {
	t.Helper()
	if n, ok := got.(float64); !ok || math.Abs(n-want) > 0.01 {
		t.Errorf("%s = %v, muốn %v", what, got, want)
	}
}

func TestChiPhi_phanBo(t *testing.T) {
	s, _ := costSvc()
	rows, order, out := report(t, s, "2026-12-01", "2026-12-31")
	want := map[string]map[string]float64{
		// lương decox = My 9tr × 3/4 + Vũ (content team BRANDS) 3tr + Head 4tr + Ads 5tr × 3/4; vt = 9tr × 1/4 + 4tr + 5tr × 1/4
		"decox":         {"staff": 17.5e6, "equipment": 750e3, "software": 300e3, "extra": 2e6 + 222, "ads": 3e6, "leads": 1, "won": 1, "points": 3},
		"vt":            {"staff": 7.5e6, "equipment": 250e3, "software": 100e3, "extra": 300e3 + 500e3, "ads": 1e6, "leads": 1, "won": 0, "points": 1},
		"ch:" + adsSite: {"staff": 0, "equipment": 0, "software": 0, "extra": 0, "ads": 7e5, "leads": 0},
		"ch:Zalo":       {"staff": 0, "ads": 0, "leads": 1},
		"ch:Hotline":    {"ads": 0, "leads": 0},
		"other":         {"staff": 0, "ads": 0, "leads": 1},
	}
	if len(order) != 6 || order[0] != "decox" || order[1] != "vt" || order[5] != "other" {
		t.Fatalf("thứ tự dòng: %v", order)
	}
	for id, w := range want {
		for k, v := range w {
			near(t, id+"."+k, rows[id].Val(k), v)
		}
	}
	kinds := jsval.AsMap(rows["decox"].Val("kinds"))
	near(t, "chi phí post decox", jsval.AsMap(kinds.Val("post")).Val("cost"), (20.55e6+222)/3)
	near(t, "chi phí video decox", jsval.AsMap(kinds.Val("video")).Val("cost"), (20.55e6+222)*2/3)
	un := jsval.AsMap(out.Val("unallocated"))
	near(t, "thiết bị quay chưa chia", un.Val("equipment"), 2e6)
	near(t, "lương chưa chia", un.Val("staff"), 0)
	if l := jsval.AsArray(out.Val("noPay")); len(l) != 0 {
		t.Errorf("thiếu lương: %v", l)
	}
}

// Buổi quay xong có CTV trả theo job là người làm: tính 1 job như post / video (theo thiết kế), điểm page gồm buổi quay; tháng chỉ có buổi quay
// mà CTV chưa có giá job thì báo thiếu.
func TestChiPhi_buoiQuayTinhGiaJob(t *testing.T) {
	s, r := costSvc()
	r.tasks = append(r.tasks, omap.Of("id", 7.0, "trang", "vt", "loai", typeShoot, "trang_thai", "approved", "hoan_thanh_luc", "2026-12-08T03:00:00.000Z",
		"han", "2026-12-08"), omap.Of("id", 8.0, "trang", "vt", "loai", typeShoot, "trang_thai", "approved",
		"hoan_thanh_luc", "2027-01-08T03:00:00.000Z", "han", "2027-01-08"))
	r.people = append(r.people, omap.Of("id", 5.0, "cong_viec_id", 7.0, "nhan_su_id", 2.0, "ten", "x", "vai_tro", roleDoer),
		omap.Of("id", 6.0, "cong_viec_id", 8.0, "nhan_su_id", 2.0, "ten", "x", "vai_tro", roleDoer))
	rows, _, _ := report(t, s, "2026-12-01", "2026-12-31")
	near(t, "phát sinh vt", rows["vt"].Val("extra"), 2*300e3+500e3)
	near(t, "điểm vt", rows["vt"].Val("points"), 4)
	r.salaries[1].Set("thang", "2027-02-01") // CTV chưa có giá job trước tháng 2
	_, _, out := report(t, s, "2027-01-01", "2027-01-31")
	if l := jsval.AsArray(out.Val("noPay")); len(l) != 1 || l[0] != "NS2" {
		t.Errorf("tháng chỉ có buổi quay, CTV chưa có giá job phải báo thiếu: %v", l)
	}
}

// Khoản phát sinh vào tháng của việc, không theo ngày ghi: việc xong tháng 11 ghi khoản tháng 12 thì vào tháng 11; việc chưa xong theo hạn;
// Chờ duyệt theo lúc nộp bản mới nhất; buổi quay theo Ngày quay dù bấm xong tháng sau.
func TestChiPhi_phatSinhTheoThangViec(t *testing.T) {
	s, r := costSvc()
	r.tasks = append(r.tasks, omap.Of("id", 7.0, "trang", "decox", "loai", typeShoot, "trang_thai", "approved",
		"hoan_thanh_luc", "2027-01-03T03:00:00.000Z", "han", "2026-12-28"))
	r.costs = []*omap.Map{
		omap.Of("id", 1.0, "cong_viec_id", 4.0, "so_tien", 1e5, "ngay_tao", "2026-12-29T03:00:00.000Z"), // việc 4 (vt) xong 30/11
		omap.Of("id", 2.0, "cong_viec_id", 6.0, "so_tien", 2e5, "ngay_tao", "2026-12-10T03:00:00.000Z"), // việc 6 (vt) chưa xong, hạn 2/1
		omap.Of("id", 3.0, "cong_viec_id", 7.0, "so_tien", 4e5, "ngay_tao", "2027-01-03T03:00:00.000Z"), // buổi quay decox, Ngày quay 28/12
	}
	// Chờ duyệt: việc 9 nộp 28/11 (hạn 5/12) theo ngày nộp bản mới nhất; việc 10 Chờ duyệt chưa có bản nộp theo hạn 6/12
	r.tasks = append(r.tasks, omap.Of("id", 9.0, "trang", "decox", "loai", "post", "trang_thai", "review", "han", "2026-12-05"),
		omap.Of("id", 10.0, "trang", "decox", "loai", "post", "trang_thai", "review", "han", "2026-12-06"))
	r.submissions = []*omap.Map{omap.Of("id", 1.0, "cong_viec_id", 9.0, "ban", 1.0, "ngay_nop", "2026-11-20T03:00:00.000Z"),
		omap.Of("id", 2.0, "cong_viec_id", 9.0, "ban", 2.0, "ngay_nop", "2026-11-28T03:00:00.000Z")}
	r.costs = append(r.costs, omap.Of("id", 4.0, "cong_viec_id", 9.0, "so_tien", 8e5, "ngay_tao", "2026-12-10T03:00:00.000Z"),
		omap.Of("id", 5.0, "cong_viec_id", 10.0, "so_tien", 16e5, "ngay_tao", "2026-11-10T03:00:00.000Z"))
	r.staff = nil // chỉ xét phát sinh, bỏ giá job CTV
	nov, _, _ := report(t, s, "2026-11-01", "2026-11-30")
	near(t, "tháng 11 vt", nov["vt"].Val("extra"), 1e5)
	near(t, "tháng 11 decox (Chờ duyệt nộp 28/11)", nov["decox"].Val("extra"), 8e5)
	dec, _, _ := report(t, s, "2026-12-01", "2026-12-31")
	near(t, "tháng 12 vt", dec["vt"].Val("extra"), 0)
	near(t, "tháng 12 decox (buổi quay 28/12 + Chờ duyệt chưa nộp, hạn 6/12)", dec["decox"].Val("extra"), 4e5+16e5)
	jan, _, _ := report(t, s, "2027-01-01", "2027-01-31")
	near(t, "tháng 1 vt", jan["vt"].Val("extra"), 2e5)
	near(t, "tháng 1 decox", jan["decox"].Val("extra"), 0)
}

// Kỳ nửa tháng tính theo ngày, trừ ngày đã nghỉ; không có điểm thì vào Chưa phân bổ; thiếu lương thì báo tên.
func TestChiPhi_theoNgay(t *testing.T) {
	s, r := costSvc()
	r.staff[0].Set("trang_thai", stLeft).Set("ngay_nghi", "2026-12-11")
	rows, _, _ := report(t, s, "2026-12-01", "2026-12-15")
	sum := jsval.ToNumber(rows["decox"].Val("staff")) + jsval.ToNumber(rows["vt"].Val("staff"))
	near(t, "lương nửa tháng", sum, 9e6*10/31+(3e6+8e6+5e6)*15/31)

	s, r = costSvc()
	r.tasks, r.people, r.costs, r.salaries = nil, nil, nil, r.salaries[1:]
	rows, _, out := report(t, s, "2026-12-01", "2026-12-31")
	un := jsval.AsMap(out.Val("unallocated"))
	near(t, "lương chưa chia", un.Val("staff"), 11e6) // Ads vẫn chia theo chi tiêu
	near(t, "thiết bị chưa chia", un.Val("equipment"), 3e6)
	near(t, "phần mềm chưa chia", un.Val("software"), 4e5)
	near(t, "lương Ads", rows["decox"].Val("staff"), 3.75e6)
	if l := jsval.AsArray(out.Val("noPay")); len(l) != 1 || l[0] != "Trần My" {
		t.Errorf("thiếu lương: %v", l)
	}

	// chưa đủ lead tối thiểu: không có lương cứng; page chưa chi đồng nào: chia đều
	s, r = costSvc()
	r.adsKPIs[0].Set("lead_toi_thieu", 3.0)
	s.leads.(*fakeSources).Channels = nil
	r.staff = r.staff[4:]
	if rows, _, _ = report(t, s, "2026-12-01", "2026-12-31"); rows["decox"].Val("staff") != 0.0 {
		t.Errorf("chưa đủ lead: %v", rows["decox"])
	}
	r.adsKPIs[0].Set("lead_toi_thieu", 2.0)
	rows, _, _ = report(t, s, "2026-12-01", "2026-12-31")
	near(t, "chia đều decox", rows["decox"].Val("staff"), 2.5e6)
	near(t, "chia đều vt", rows["vt"].Val("staff"), 2.5e6)
}

func TestChiPhi_quyen(t *testing.T) {
	s, _ := costSvc()
	for _, x := range []struct {
		uid, role, ct string
		want          int
	}{{uidHead, "staff", "c1", 403}, {uidMy, "staff", "c1", 403}, {uidQS, "staff", "c1", 403}, {uidSup, "super", "", 400}} {
		a, ctx := as(x.uid, "u", x.role, x.ct)
		if _, err := s.CostReport(ctx, a, "2026-12-01", "2026-12-31"); status(err) != x.want {
			t.Errorf("%s: %v, muốn %d", x.role, err, x.want)
		}
	}
	a, ctx := as(uidHead, "head", "admin", "c1")
	for _, p := range [][2]string{{"", ""}, {"2026-12-02", "2026-12-01"}, {"2025-01-01", "2026-12-31"}} {
		if _, err := s.CostReport(ctx, a, p[0], p[1]); status(err) != 400 {
			t.Errorf("kỳ %v: %v", p, err)
		}
	}
}

// Thiết bị dùng khi quay (thiết bị 2: 2 triệu / tháng) chia đều cho buổi Đã quay xong có Ngày quay trong kỳ đã chọn nó; buổi Đang quay, Đã hủy không
// nhận; kỳ hai tháng gộp cả kỳ; không buổi nào chọn hoặc page đã xoá thì vào Chưa phân bổ.
func TestChiPhi_thietBiQuay(t *testing.T) {
	s, r := costSvc()
	r.items = r.items[1:] // bỏ thiết bị 1 (chia theo điểm) để cột Thiết bị chỉ còn phần buổi quay
	shoot := func(id float64, page, st, due string) *omap.Map {
		done := ""
		if st == "approved" {
			done = due + "T03:00:00.000Z"
		}
		return omap.Of("id", id, "trang", page, "loai", typeShoot, "trang_thai", st, "hoan_thanh_luc", done, "han", due, "thiet_bi_quay", []any{2.0})
	}
	r.tasks = append(r.tasks, shoot(11, "decox", "approved", "2026-12-10"), shoot(12, "decox", "approved", "2026-12-11"),
		shoot(13, "vt", "approved", "2026-12-12"), shoot(14, "vt", "doing", "2026-12-13"), omap.Of("id", 15.0, "trang", "decox", "loai", typeShoot,
			"trang_thai", statusCancel, "han", "2026-12-14", "thiet_bi_quay", []any{2.0}),
		omap.Of("id", 16.0, "trang", "vt", "loai", typeShoot, "trang_thai", "approved", "han", "2026-12-15", "thiet_bi_quay", []any{1.0}))
	check := func(from, to string, decox, vt, rest float64) {
		t.Helper()
		rows, _, out := report(t, s, from, to)
		near(t, from+" thiết bị decox", rows["decox"].Val("equipment"), decox)
		near(t, from+" thiết bị vt", rows["vt"].Val("equipment"), vt)
		near(t, from+" thiết bị chưa chia", jsval.AsMap(out.Val("unallocated")).Val("equipment"), rest)
	}
	check("2026-12-01", "2026-12-31", 2e6*2/3, 2e6/3, 0)
	r.tasks = append(r.tasks, shoot(17, "vt", "approved", "2027-01-05"))
	check("2026-12-01", "2027-01-31", 2e6, 2e6, 0)
	r.tasks = r.tasks[:len(r.tasks)-1]
	check("2027-01-01", "2027-01-31", 0, 0, 2e6)
	r.tasks = append(r.tasks, shoot(18, "gone", "approved", "2026-12-20"))
	check("2026-12-01", "2026-12-31", 1e6, 5e5, 5e5)
}

// Khối kinds: phần của buổi quay dồn vào video theo tỷ lệ chi phí hai loại video, không có video thì vào post, không có cả hai thì vào video ngắn;
// điểm page 0 thì theo số việc, cũng dồn như vậy.
func TestChiPhi_buoiQuayVaoVideo(t *testing.T) {
	kinds := func(staff float64, count, points map[string]float64) map[string]float64 {
		r := &pageCost{staff: staff, count: count, kindPoints: points}
		for _, v := range points {
			r.points += v
		}
		out := map[string]float64{}
		m := jsval.AsMap(r.out().Val("kinds"))
		for _, k := range kpiTypes {
			out[k] = jsval.ToNumber(jsval.AsMap(m.Val(k)).Val("cost"))
		}
		return out
	}
	for _, c := range []struct {
		name          string
		count, points map[string]float64
		want          [3]float64 // post, video, long
	}{
		{"post, video ngắn, buổi quay", map[string]float64{"post": 5, "video": 2, typeShoot: 1}, map[string]float64{"post": 5, "video": 4, typeShoot: 3},
			[3]float64{10e6 * 5 / 12, 10e6 * 7 / 12, 0}},
		{"hai loại video", map[string]float64{"video": 1, "long": 1, typeShoot: 1}, map[string]float64{"video": 2, "long": 16, typeShoot: 3},
			[3]float64{0, 10e6 * 2 / 18, 10e6 * 16 / 18}},
		{"chỉ post", map[string]float64{"post": 1, typeShoot: 1}, map[string]float64{"post": 1, typeShoot: 3}, [3]float64{10e6, 0, 0}},
		{"chỉ buổi quay", map[string]float64{typeShoot: 2}, map[string]float64{typeShoot: 6}, [3]float64{0, 10e6, 0}},
		{"điểm 0: theo số việc", map[string]float64{"post": 1, "video": 1, typeShoot: 2}, map[string]float64{}, [3]float64{2.5e6, 7.5e6, 0}},
		{"không có việc", map[string]float64{}, map[string]float64{}, [3]float64{0, 0, 0}},
	} {
		got := kinds(10e6, c.count, c.points)
		for i, k := range kpiTypes {
			near(t, c.name+" "+k, got[k], c.want[i])
		}
	}
}
