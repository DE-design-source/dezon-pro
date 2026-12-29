package marketing

import (
	"context"
	"slices"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tab Chi phí: chia lương, thiết bị, phần mềm, phát sinh và ads của kỳ cho từng page. Quyền như lương: chỉ Head (tài khoản quản trị) và super.
//   - Lương: theo ngày trong kỳ, chia theo điểm việc hoàn thành của từng người; content tính mọi việc của team mình; Head chia đôi hai team rồi
//     chia theo điểm của page; Ads (lương cứng + thưởng) chia theo chi tiêu của các page phụ trách.
//   - CTV trả theo job và khoản ghi trong việc: phát sinh, tính thẳng cho page của việc.
//   - Thiết bị dùng khi quay: khấu hao cả kỳ chia đều cho các buổi Đã quay xong có Ngày quay trong kỳ đã chọn thiết bị (addItems). Thiết bị khác,
//     phần mềm chia theo điểm.
//   - Ads, lead: theo kênh; kênh không phải page là dòng nguồn riêng.

// pageCost: 1 dòng của bảng (page hoặc nguồn riêng).
type pageCost struct {
	id, name, team                                     string
	source                                             bool
	staff, equipment, software, extra, ads, leads, won float64
	points                                             float64
	count, kindPoints                                  map[string]float64
}

func (r *pageCost) inner() float64 { return r.staff + r.equipment + r.software + r.extra }

// costSheet: bảng đang cộng; rest = phần chưa chia được cho page nào.
type costSheet struct {
	rows []*pageCost
	at   map[string]*pageCost
	rest pageCost
}

func (c *costSheet) row(id, name, team string, source bool) *pageCost {
	if c.at[id] == nil {
		c.at[id] = &pageCost{id: id, name: name, team: team, source: source, count: map[string]float64{}, kindPoints: map[string]float64{}}
		c.rows = append(c.rows, c.at[id])
	}
	return c.at[id]
}

func newCostSheet(pages []*omap.Map, jobs []*job) *costSheet {
	c := &costSheet{at: map[string]*pageCost{}}
	for _, p := range pages {
		c.row(jsval.Str(p.Val("khoa")), jsval.Str(p.Val("ten")), jsval.Str(p.Val("nhom")), false)
	}
	for _, j := range jobs {
		if r := c.at[j.page]; r != nil {
			r.points += j.points
			r.count[j.kind]++
			r.kindPoints[j.kind] += j.points
		}
	}
	return c
}

type costCol func(*pageCost) *float64

func colStaff(r *pageCost) *float64     { return &r.staff }
func colEquipment(r *pageCost) *float64 { return &r.equipment }
func colSoftware(r *pageCost) *float64  { return &r.software }

// split: chia amount cho các dòng theo weight; tổng weight = 0 thì vào phần chưa phân bổ.
func (c *costSheet) split(amount float64, col costCol, weight func(*pageCost) float64) {
	sum := 0.0
	for _, r := range c.rows {
		sum += weight(r)
	}
	if sum <= 0 {
		*col(&c.rest) += amount
		return
	}
	for _, r := range c.rows {
		*col(r) += amount * weight(r) / sum
	}
}

// addSources: chi tiêu của kênh và số lead trong kỳ; kênh không phải page thành dòng nguồn riêng. Google, Zalo, Hotline luôn có dòng.
func (c *costSheet) addSources(pages []*omap.Map, src *contracts.LeadSources, p period) {
	m := newSourceMap(pages, src.Channels)
	of := func(x *leadRow) *pageCost { return c.row(x.id, x.name, x.team, true) }
	for _, ch := range src.Channels {
		sum := 0.0
		for day, v := range ch.Spend {
			if day >= p.first() && day <= p.last() {
				sum += v
			}
		}
		if x := m.channel(ch.Name); sum != 0 || c.at[x.id] != nil {
			of(x).ads += sum
		}
	}
	for _, n := range []string{adsSite, "Zalo", "Hotline"} {
		of(m.row(n))
	}
	for _, l := range src.Leads {
		r := of(m.row(l.Source))
		r.leads++
		if l.Closed {
			r.won++
		}
	}
}

// staffDays: kỳ p trừ các ngày từ ngày nghỉ của r trở đi, chia theo tháng.
func staffDays(r *omap.Map, p period) []share {
	if day := jsval.Str(r.Val("ngay_nghi")); jsval.Str(r.Val("trang_thai")) == stLeft && day != "" {
		off, err := time.ParseInLocation(dayFmt, day, vn)
		if err == nil && !off.After(p.to) {
			p.to = off.AddDate(0, 0, -1)
		}
	}
	if p.to.Before(p.from) {
		return nil
	}
	return p.shares()
}

// ownTeams: các team mà người content r viết: team đã chọn r, và team của r nếu team đó chưa chọn ai.
func ownTeams(r *omap.Map, writers []*omap.Map) []string {
	out := []string{}
	for _, team := range writerTeams {
		uid := ""
		for _, w := range writers {
			if jsval.Str(w.Val("nhom")) == team {
				uid = jsval.Str(w.Val("tai_khoan_id"))
			}
		}
		if (uid != "" && strings.EqualFold(uid, jsval.Str(r.Val("tai_khoan_id")))) || (uid == "" && jsval.Str(r.Val("nhom")) == team) {
			out = append(out, team)
		}
	}
	return out
}

// costInput: các bảng riêng của tab Chi phí.
type costInput struct {
	pays, kpis, writers, items, versions, extras, extraTasks []*omap.Map
	leads                                                    map[string]map[string]float64 // tháng -> page -> số lead cả tháng (thưởng Ads)
	submitted                                                map[string]any                // việc Chờ duyệt có khoản phát sinh -> lúc nộp bản mới nhất
}

// addStaff: lương, thưởng và giá job của nhân sự r. short = kỳ có tháng chưa nhập lương / giá job.
func (c *costSheet) addStaff(r *omap.Map, key string, jobs []*job, in *costInput, p period) (short bool) {
	mine := func(x *omap.Map) bool { return jsval.ToNumber(x.Val("nhan_su_id")) == jsval.ToNumber(r.Val("id")) }
	pays, kpis := only(in.pays, mine), only(in.kpis, mine)
	pos := jsval.Str(r.Val("vi_tri"))
	_, role := roleOf(pos)

	for _, j := range jobs { // giá job theo tháng việc hoàn thành, kể cả người đã nghỉ
		if kind, amount := payAt(pays, pos, j.month); kind == payJob && j.doers[key] {
			if row := c.at[j.page]; amount != nil && row != nil {
				row.extra += amount.(float64)
			}
			short = short || amount == nil
		}
	}
	sum := 0.0
	for _, x := range staffDays(r, p) {
		kind, amount := payAt(pays, pos, x.month)
		if kind != payMonth {
			continue
		}
		base, _ := amount.(float64)
		short = short || amount == nil
		if role != "ads" {
			sum += base * x.part
			continue
		}
		k, n := adsRow(kpis, x.month), 0.0
		pages, _ := pageKeys(k.Val("trang"))
		for _, id := range pages {
			n += in.leads[x.month][id]
		}
		paid, bonus := adsBonus(k, n)
		if !paid {
			base = 0
		}
		spend := func(row *pageCost) float64 {
			if !slices.Contains(pages, row.id) {
				return 0
			}
			return row.ads
		}
		none := !slices.ContainsFunc(c.rows, func(row *pageCost) bool { return spend(row) > 0 })
		c.split((base+bonus)*x.part, colStaff, func(row *pageCost) float64 {
			if none && slices.Contains(pages, row.id) { // các page phụ trách chưa chi đồng nào: chia đều
				return 1
			}
			return spend(row)
		})
	}
	if sum == 0 {
		return short
	}
	if role == "head" {
		for _, team := range writerTeams {
			c.split(sum/float64(len(writerTeams)), colStaff, func(row *pageCost) float64 {
				if row.source || row.team != team {
					return 0
				}
				return row.points
			})
		}
		return short
	}
	teams := []string{}
	if role == "content" {
		teams = ownTeams(r, in.writers)
	}
	done := map[string]float64{}
	for _, j := range jobs {
		row := c.at[j.page]
		if _, in := j.people[key]; row != nil && (in || slices.Contains(teams, row.team)) {
			done[j.page] += j.points
		}
	}
	c.split(sum, colStaff, func(row *pageCost) float64 { return done[row.id] })
	return short
}

// addItems: thiết bị, phần mềm theo khấu hao từng tháng trong kỳ. Tháng thiết bị đánh dấu dùng khi quay: khấu hao cộng cả kỳ rồi chia đều cho
// các buổi Đã quay xong có Ngày quay trong kỳ (shoots) đã chọn thiết bị; không buổi nào chọn, hoặc page của buổi không còn thì vào Chưa phân bổ.
func (c *costSheet) addItems(in *costInput, p period, shoots []*omap.Map) {
	byPoints := func(r *pageCost) float64 { return r.points }
	for _, x := range in.items {
		id := jsval.ToNumber(x.Val("id"))
		vs := only(in.versions, func(v *omap.Map) bool { return jsval.ToNumber(v.Val("vat_dung_id")) == id })
		pool := 0.0
		for _, m := range p.shares() {
			v := lastPay(vs, m.month)
			if v == nil || goneItem(x, m.month) {
				continue
			}
			amount := jsval.ToNumber(itemOut(x, v).Val("monthly")) * m.part
			switch {
			case jsval.Str(x.Val("loai")) == itemSoft:
				c.split(amount, colSoftware, byPoints)
			case v.Val("dung_quay") == true:
				pool += amount
			default:
				c.split(amount, colEquipment, byPoints)
			}
		}
		used := only(shoots, func(t *omap.Map) bool {
			return jsval.Str(t.Val("trang_thai")) == "approved" &&
				slices.ContainsFunc(jsval.AsArray(t.Val("thiet_bi_quay")), func(e any) bool { return jsval.ToNumber(e) == id })
		})
		if len(used) == 0 {
			c.rest.equipment += pool
		}
		for _, t := range used {
			if r := c.at[jsval.Str(t.Val("trang"))]; r != nil && !r.source {
				r.equipment += pool / float64(len(used))
			} else {
				c.rest.equipment += pool / float64(len(used))
			}
		}
	}
}

// taskDay: ngày tính khoản phát sinh của việc t (giờ VN), như thiết kế: buổi quay theo Ngày quay, việc đã xong theo ngày hoàn thành, Chờ duyệt
// theo lúc nộp bản mới nhất (submitted), còn lại theo hạn.
func taskDay(t *omap.Map, submitted map[string]any) (string, error) {
	done := jsval.Str(t.Val("hoan_thanh_luc"))
	if jsval.Str(t.Val("trang_thai")) == "review" {
		done = jsval.Str(submitted[jsval.Str(t.Val("id"))])
	}
	if isShoot(t) || done == "" {
		return jsval.Str(t.Val("han")), nil
	}
	at, err := parseAt(done)
	if err != nil {
		return "", err
	}
	return at.In(vn).Format(dayFmt), nil
}

// addExtras: khoản ghi trong việc, tính cho page của việc vào ngày của việc (taskDay), không theo ngày ghi khoản.
func (c *costSheet) addExtras(in *costInput, p period) error {
	tasks := byID(in.extraTasks)
	for _, x := range in.extras {
		t := tasks[jsval.Str(x.Val("cong_viec_id"))]
		if t == nil {
			continue
		}
		day, err := taskDay(t, in.submitted)
		if err != nil {
			return err
		}
		if r := c.at[jsval.Str(t.Val("trang"))]; r != nil && day >= p.first() && day <= p.last() {
			r.extra += jsval.ToNumber(x.Val("so_tien"))
		}
	}
	return nil
}

// out: kinds = {loại việc: {count, cost}}, cost = phần chi phí nội bộ của page chia cho loại đó theo điểm (việc 0 điểm: chia đều theo số việc).
// Phần của buổi quay dồn vào Video ngắn, Video dài theo tỷ lệ chi phí hai loại; không có video thì vào Post, không có cả hai thì vào Video ngắn.
func (r *pageCost) out() *omap.Map {
	weight, sum := r.kindPoints, r.points
	if sum <= 0 {
		weight, sum = r.count, 0
		for _, v := range r.count {
			sum += v
		}
	}
	cost := map[string]float64{}
	if sum > 0 {
		for _, k := range pointTypes {
			cost[k] = r.inner() * weight[k] / sum
		}
	}
	if q, vids := cost[typeShoot], cost["video"]+cost["long"]; q > 0 {
		switch {
		case vids > 0:
			cost["video"], cost["long"] = cost["video"]+q*cost["video"]/vids, cost["long"]+q*cost["long"]/vids
		case cost["post"] > 0:
			cost["post"] += q
		default:
			cost["video"] += q
		}
	}
	kinds := omap.New()
	for _, k := range kpiTypes {
		kinds.Set(k, omap.Of("count", r.count[k], "cost", cost[k]))
	}
	return omap.Of("id", r.id, "name", r.name, "team", r.team, "source", r.source, "staff", r.staff, "equipment", r.equipment,
		"software", r.software, "extra", r.extra, "ads", r.ads, "leads", r.leads, "won", r.won, "points", r.points, "kinds", kinds)
}

func (s *Service) costInput(ctx context.Context, d *perfData, p period) (*costInput, error) {
	in := &costInput{leads: map[string]map[string]float64{}}
	var err error
	for _, x := range []struct {
		dst  *[]*omap.Map
		read func(context.Context) ([]*omap.Map, error)
	}{{&in.pays, s.repo.Salaries}, {&in.kpis, s.repo.AdsKPIs}, {&in.writers, s.repo.Writers}, {&in.items, s.repo.Items},
		{&in.versions, s.repo.ItemVersions}, {&in.extras, s.repo.AllCosts}} {
		if *x.dst, err = x.read(ctx); err != nil {
			return nil, err
		}
	}
	ids, seen := []any{}, map[string]bool{}
	for _, x := range in.extras {
		if k := jsval.Str(x.Val("cong_viec_id")); !seen[k] {
			seen[k] = true
			ids = append(ids, x.Val("cong_viec_id"))
		}
	}
	if in.extraTasks, err = s.repo.TasksByID(ctx, ids); err != nil {
		return nil, err
	}
	review := []any{}
	for _, t := range in.extraTasks {
		if jsval.Str(t.Val("trang_thai")) == "review" {
			review = append(review, t.Val("id"))
		}
	}
	subs, err := s.repo.SubmissionsOf(ctx, review)
	if err != nil {
		return nil, err
	}
	in.submitted = map[string]any{}
	for _, x := range subs { // v1 trước: còn lại là bản mới nhất
		in.submitted[jsval.Str(x.Val("cong_viec_id"))] = x.Val("ngay_nop")
	}
	if slices.ContainsFunc(d.staff, func(r *omap.Map) bool { return jsval.Str(r.Val("vi_tri")) == posAds }) {
		for _, x := range p.shares() {
			if in.leads[x.month], err = s.pageLeads(ctx, d.lists.pages, x.month); err != nil {
				return nil, err
			}
		}
	}
	return in, nil
}

// CostReport: {from, to, rows: [{id, name, team, source, staff, equipment, software, extra, ads, leads, won, points, kinds}], unallocated:
// {staff, equipment, software}, noPay: [tên người còn thiếu lương / giá job trong kỳ]} của kỳ from..to (YYYY-MM-DD, giờ VN). rows: page
// theo thứ tự danh sách rồi tới nguồn riêng. Số tiền chưa làm tròn.
func (s *Service) CostReport(ctx context.Context, a *actor.Actor, from, to string) (*omap.Map, error) {
	if err := s.allowPay(ctx, a, "chi phí"); err != nil {
		return nil, err
	}
	p, err := parsePeriod(from, to)
	if err != nil {
		return nil, err
	}
	d, err := s.perfData(ctx, p)
	if err != nil {
		return nil, err
	}
	jobs, err := d.jobs()
	if err != nil {
		return nil, err
	}
	in, err := s.costInput(ctx, d, p)
	if err != nil {
		return nil, err
	}
	src := &contracts.LeadSources{}
	if s.leads != nil {
		a, b := p.span()
		if src, err = s.leads.LeadSources(ctx, a, b); err != nil {
			return nil, err
		}
	}
	c := newCostSheet(d.lists.pages, jobs)
	c.addSources(d.lists.pages, src, p) // trước lương: lương Ads chia theo chi tiêu
	users, noPay := byID(d.users), []any{}
	for _, r := range d.staff {
		key, name, here := guestID(r.Val("id")), jsval.Str(r.Val("ten")), true
		if uid := jsval.Str(r.Val("tai_khoan_id")); uid != "" {
			key = personKey(uid, nil)
			u := users[uid]
			if here = u != nil && u.Val("active") == true && assignable(u); u != nil {
				name = displayName(u)
			}
		}
		if c.addStaff(r, key, jobs, in, p) && here {
			noPay = append(noPay, name)
		}
	}
	c.addItems(in, p, d.shoots)
	if err := c.addExtras(in, p); err != nil {
		return nil, err
	}
	slices.SortStableFunc(c.rows, func(x, y *pageCost) int {
		rank := func(r *pageCost) int {
			switch {
			case !r.source:
				return 0
			case r.id != "other":
				return 1
			}
			return 2
		}
		return rank(x) - rank(y)
	})
	rows := make([]any, len(c.rows))
	for i, r := range c.rows {
		rows[i] = r.out()
	}
	return omap.Of("from", p.first(), "to", p.last(), "rows", rows,
		"unallocated", omap.Of("staff", c.rest.staff, "equipment", c.rest.equipment, "software", c.rest.software), "noPay", noPay), nil
}
