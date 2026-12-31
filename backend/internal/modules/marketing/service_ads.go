package marketing

import (
	"context"
	"math"
	"slices"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// KPI, page phụ trách và thưởng của nhân sự chạy ads (migration 0122). Quyền như lương: chỉ Head (tài khoản quản trị) và super. Sửa ở tháng
// nào thì áp dụng từ tháng đó tới lần đổi kế tiếp. Lead đếm đúng như tab Hiệu suất (leadsOut).

const maxLeads = 100000

// adsParam: khoá ở API, cột, số dùng khi chưa nhập, là số lead (không thì là tiền).
type adsParam struct {
	key, col string
	base     float64
	leads    bool
}

var adsParams = []adsParam{
	{"min", "lead_toi_thieu", 30, true}, {"moc", "lead_moc", 35, true}, {"atMoc", "thuong_moc", 5e6, false},
	{"start", "luy_tien_tu", 35, true}, {"h1", "he_so_1", 7e5, false}, {"h2", "he_so_2", 3e4, false},
}

var errStaleAds = apperr.E(409, "KPI Ads này vừa được người khác sửa, xem lại rồi thử lại")

// adsRow: các cột tham số và page đang áp dụng ở tháng month trong các dòng của một người.
func adsRow(rows []*omap.Map, month string) *omap.Map {
	cur := lastPay(rows, month)
	out := omap.New()
	for _, p := range adsParams {
		v := p.base
		if cur != nil {
			v = jsval.ToNumber(cur.Val(p.col))
		}
		out.Set(p.col, v)
	}
	pages := []any{}
	if cur != nil {
		pages = append(pages, jsval.AsArray(cur.Val("trang"))...)
	}
	return out.Set("trang", pages)
}

// adsBonus: đủ lead tối thiểu thì được lương cứng; đạt mốc thì thưởng = thưởng mốc + hệ số 1 × x + hệ số 2 × x², x = lead vượt mức bắt đầu
// lũy tiến (không âm).
func adsBonus(k *omap.Map, leads float64) (paid bool, bonus float64) {
	n := func(col string) float64 { return jsval.ToNumber(k.Val(col)) }
	if leads >= n("lead_moc") {
		x := math.Max(0, leads-n("luy_tien_tu"))
		bonus = n("thuong_moc") + n("he_so_1")*x + n("he_so_2")*x*x
	}
	return leads >= n("lead_toi_thieu"), bonus
}

// monthPeriod: từ ngày 1 đến hết tháng month (YYYY-MM).
func monthPeriod(month string) period {
	from, _ := time.ParseInLocation(dayFmt, month+"-01", vn)
	return period{from, from.AddDate(0, 1, -1)}
}

// pageLeads: số lead của từng page trong tháng; nil = máy chủ không có số lead.
func (s *Service) pageLeads(ctx context.Context, pages []*omap.Map, month string) (map[string]float64, error) {
	if s.leads == nil {
		return nil, nil
	}
	p := monthPeriod(month)
	from, to := p.span()
	src, err := s.leads.LeadSources(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out := map[string]float64{}
	for _, r := range jsval.AsArray(leadsOut(pages, src, p).Val("rows")) {
		m := jsval.AsMap(r)
		out[jsval.Str(m.Val("id"))] = jsval.ToNumber(m.Val("total"))
	}
	return out, nil
}

// AdsKPI: {month, staff: [{staffId, name, base (lương tháng, null = chưa nhập), min, moc, atMoc, start, h1, h2, pages, leads (null = không có
// số lead), baseDue (lương cứng được nhận, null = chưa tính được), bonus}], pages: [{id, name}]}: người đang ở vị trí Chạy ads chưa nghỉ ở
// tháng month. Tài khoản đã khoá / rời phòng còn lương thì vẫn có, như bảng lương.
func (s *Service) AdsKPI(ctx context.Context, a *actor.Actor, month string) (*omap.Map, error) {
	if err := s.allowSalary(ctx, a, month); err != nil {
		return nil, err
	}
	us, err := s.staffUsers(ctx)
	if err != nil {
		return nil, err
	}
	staff, err := s.repo.Staff(ctx)
	if err != nil {
		return nil, err
	}
	pays, err := s.repo.Salaries(ctx)
	if err != nil {
		return nil, err
	}
	kpis, err := s.repo.AdsKPIs(ctx)
	if err != nil {
		return nil, err
	}
	pages, err := s.repo.Pages(ctx)
	if err != nil {
		return nil, err
	}
	leads, err := s.pageLeads(ctx, pages, month)
	if err != nil {
		return nil, err
	}
	active := byID(us)
	out := []any{}
	for _, r := range staff {
		if jsval.Str(r.Val("vi_tri")) != posAds || goneIn(r, month) {
			continue
		}
		mine := func(x *omap.Map) bool { return jsval.ToNumber(x.Val("nhan_su_id")) == jsval.ToNumber(r.Val("id")) }
		kind, base := payAt(only(pays, mine), posAds, month)
		if kind != payMonth { // còn là CTV ở tháng này: giá job không phải lương cứng
			base = nil
		}
		name := jsval.Str(r.Val("ten"))
		if uid := jsval.Str(r.Val("tai_khoan_id")); uid != "" {
			if u := active[uid]; u != nil {
				name = displayName(u)
			} else if base == nil {
				continue
			}
		}
		k := adsRow(only(kpis, mine), month)
		m := omap.Of("staffId", r.Val("id"), "name", name, "base", base)
		for _, p := range adsParams {
			m.Set(p.key, k.Val(p.col))
		}
		m.Set("pages", k.Val("trang"))
		var n, due, bonus any
		if leads != nil {
			sum := 0.0
			for _, key := range k.Val("trang").([]any) {
				sum += leads[jsval.Str(key)]
			}
			paid, b := adsBonus(k, sum)
			n, bonus, due = sum, b, base
			if !paid {
				due = 0.0
			}
		}
		out = append(out, m.Set("leads", n).Set("baseDue", due).Set("bonus", bonus))
	}
	ps := make([]any, len(pages))
	for i, p := range pages {
		ps[i] = omap.Of("id", jsval.Str(p.Val("khoa")), "name", jsval.Str(p.Val("ten")))
	}
	return omap.Of("month", month, "staff", out, "pages", ps), nil
}

func only(rows []*omap.Map, ok func(*omap.Map) bool) []*omap.Map {
	out := []*omap.Map{}
	for _, x := range rows {
		if ok(x) {
			out = append(out, x)
		}
	}
	return out
}

// pageKeys: mảng khoá page, bỏ trùng; ok false = không phải mảng chuỗi.
func pageKeys(v any) (out []string, ok bool) {
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	for _, x := range arr {
		k, is := x.(string)
		if !is {
			return nil, false
		}
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out, true
}

func sameKeys(a, b []string) bool {
	a, b = slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b))
	return slices.Equal(a, b)
}

// SetAdsKPI: sửa một tham số, áp dụng từ tháng month. body = {staffId, month, key, value, was}; was = giá trị đang thấy, máy chủ đã khác
// -> 409. Trả như AdsKPI của tháng đó.
func (s *Service) SetAdsKPI(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if body == nil {
		body = omap.New()
	}
	month, _ := text(body, "month")
	if err := s.allowSalary(ctx, a, month); err != nil {
		return nil, err
	}
	staffID, ok := body.Val("staffId").(float64)
	if !ok {
		return nil, errNoStaff
	}
	key, _ := text(body, "key")
	i := slices.IndexFunc(adsParams, func(p adsParam) bool { return p.key == key })
	var set func(cur *omap.Map) (changed bool, err error)
	switch {
	case key == "pages":
		want, ok := pageKeys(body.Val("value"))
		was, okWas := pageKeys(body.Val("was"))
		if !okWas {
			return nil, apperr.BadRequest("Thiếu giá trị đang thấy (was)")
		}
		pages, err := s.repo.Pages(ctx)
		if err != nil {
			return nil, err
		}
		for _, k := range want {
			ok = ok && find(pages, k) != nil
		}
		if !ok {
			return nil, apperr.BadRequest("Page không hợp lệ")
		}
		set = func(cur *omap.Map) (bool, error) {
			now, _ := pageKeys(cur.Val("trang"))
			if !sameKeys(now, was) {
				return false, errStaleAds
			}
			vals := make([]any, len(want))
			for i, k := range want {
				vals[i] = k
			}
			cur.Set("trang", vals)
			return !sameKeys(now, want), nil
		}
	case i >= 0:
		p := adsParams[i]
		hi, msg := maxPay, "Số tiền không hợp lệ"
		if p.leads {
			hi, msg = maxLeads, "Số lead không hợp lệ"
		}
		v, ok := body.Val("value").(float64)
		if !ok || v < 0 || v > hi || v != math.Trunc(v) {
			return nil, apperr.BadRequest(msg)
		}
		was, ok := body.Val("was").(float64)
		if !ok {
			return nil, apperr.BadRequest("Thiếu giá trị đang thấy (was)")
		}
		set = func(cur *omap.Map) (bool, error) {
			now := jsval.ToNumber(cur.Val(p.col))
			if now != was {
				return false, errStaleAds
			}
			cur.Set(p.col, v)
			return now != v, nil
		}
	default:
		return nil, apperr.BadRequest("Tham số không hợp lệ")
	}
	err := s.tx(ctx, func(ctx context.Context) error {
		r, err := s.repo.LockStaff(ctx, staffID)
		if err != nil {
			return err
		}
		if r == nil || jsval.Str(r.Val("vi_tri")) != posAds || goneIn(r, month) {
			return errNoStaff
		}
		rows, err := s.repo.AdsKPIsOf(ctx, staffID)
		if err != nil {
			return err
		}
		row := adsRow(rows, month)
		if changed, err := set(row); err != nil || !changed {
			return err
		}
		row.Set("nguoi_sua", actorID(a)).Set("cap_nhat", s.nowISO())
		if cur := lastPay(rows, month); cur != nil && monthStr(cur) == month {
			return s.repo.UpdateAdsKPI(ctx, cur.Val("id"), row)
		}
		return s.repo.InsertAdsKPI(ctx, row.Set("nhan_su_id", r.Val("id")).Set("thang", month+"-01"))
	})
	if err != nil {
		return nil, err
	}
	return s.AdsKPI(ctx, a, month)
}

// moveAdsKPIs: như moveSalaries: chuyển các tháng trước lần nhập đầu của dòng to, từ đó trở đi giữ số của dòng to.
func (s *Service) moveAdsKPIs(ctx context.Context, from []*omap.Map, to any) error {
	mine, err := s.repo.AdsKPIsOf(ctx, jsval.ToNumber(to))
	if err != nil {
		return err
	}
	first := ""
	for _, r := range mine {
		if m := monthStr(r); first == "" || m < first {
			first = m
		}
	}
	for _, r := range from {
		if first != "" && monthStr(r) >= first {
			continue
		}
		if err := s.repo.UpdateAdsKPI(ctx, r.Val("id"), omap.Of("nhan_su_id", to)); err != nil {
			return err
		}
	}
	return nil
}
