package marketing

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tab Hiệu suất. Ai xem được tab Nhiệm vụ đều xem được số cả phòng, KPI page và số lead (xem leadsOut); bảng nhân sự cắt ở máy chủ theo người gọi.

const maxPerfDays = 366

func sortedKeys(m map[string]string) []string { return slices.Sorted(maps.Keys(m)) }

func parsePeriod(from, to string) (period, error) {
	if !validDay(from) || !validDay(to) {
		return period{}, apperr.BadRequest("Chọn ngày bắt đầu và ngày kết thúc của kỳ xem")
	}
	a, _ := time.ParseInLocation(dayFmt, from, vn)
	b, _ := time.ParseInLocation(dayFmt, to, vn)
	if b.Before(a) {
		return period{}, apperr.BadRequest("Ngày kết thúc phải từ ngày bắt đầu trở đi")
	}
	if b.Sub(a) >= maxPerfDays*24*time.Hour {
		return period{}, apperr.BadRequest("Kỳ xem tối đa 366 ngày")
	}
	return period{a, b}, nil
}

// perfData: đọc mọi thứ cần để tính kỳ p của công ty đang làm việc.
func (s *Service) perfData(ctx context.Context, p period) (*perfData, error) {
	d := &perfData{}
	from, to := p.span()
	var err error
	read := func(dst *[]*omap.Map, fn func() ([]*omap.Map, error)) {
		if err == nil {
			*dst, err = fn()
		}
	}
	read(&d.done, func() ([]*omap.Map, error) { return s.repo.CompletedTasks(ctx, from, to) })
	read(&d.posted, func() ([]*omap.Map, error) { return s.repo.PostedTasks(ctx, from, to) })
	read(&d.overdue, func() ([]*omap.Map, error) {
		return s.repo.OverdueTasks(ctx, p.first(), min(p.last(), s.now().In(vn).Format(dayFmt)))
	})
	read(&d.waiting, func() ([]*omap.Map, error) { return s.repo.WaitingTasks(ctx) })
	read(&d.sessions, func() ([]*omap.Map, error) { return s.repo.ClosedSessions(ctx, from, to) })
	read(&d.shoots, func() ([]*omap.Map, error) { return s.repo.ShootsDue(ctx, p.first(), p.last()) })
	ids := make([]any, len(d.done))
	for i, t := range d.done {
		ids[i] = t.Val("id")
	}
	read(&d.people, func() ([]*omap.Map, error) { return s.repo.People(ctx, ids) })
	read(&d.subs, func() ([]*omap.Map, error) { return s.repo.SubmissionsOf(ctx, ids) })
	read(&d.staff, func() ([]*omap.Map, error) { return s.repo.Staff(ctx) })
	read(&d.users, func() ([]*omap.Map, error) { return s.repo.Users(ctx, false) })
	if err != nil {
		return nil, err
	}
	if d.targets, err = s.targets(ctx); err != nil {
		return nil, err
	}
	d.lists, err = s.lists(ctx)
	d.nameKeys(p)
	return d, err
}

// Performance: {from, to, workdays, months, scope, canEdit, overview, staff, pages, shoots, points, leads} của kỳ from..to (YYYY-MM-DD, giờ VN).
// scope = bảng nhân sự trả về: "all" (Head), "none" (vị trí ads), "own" (người khác, chỉ dòng của mình).
func (s *Service) Performance(ctx context.Context, a *actor.Actor, from, to string) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	if !scoped(ctx) {
		if a.IsSuper() {
			return nil, apperr.BadRequest("Chọn công ty (Xem như công ty) để xem hiệu suất Marketing")
		}
		return nil, apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
	}
	p, err := parsePeriod(from, to)
	if err != nil {
		return nil, err
	}
	head, err := s.canManage(ctx, a)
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
	var leads any
	if s.leads != nil {
		from, to := p.span()
		src, err := s.leads.LeadSources(ctx, from, to)
		if err != nil {
			return nil, err
		}
		leads = leadsOut(d.lists.pages, src, p)
	}
	days, in := p.workdays(), p.shares()
	view, err := d.overview(jobs, days)
	if err != nil {
		return nil, err
	}
	sums, names, err := d.perPerson(jobs)
	if err != nil {
		return nil, err
	}
	scope := d.scopeOf(a, head)
	rows := []any{}
	for _, x := range d.roster(p, names) {
		if scope == "all" || (scope == "own" && x.uid != "" && strings.EqualFold(x.uid, jsval.Str(a.UID))) {
			rows = append(rows, x.out(sums[x.key], days))
		}
	}
	return omap.Of("from", p.first(), "to", p.last(), "workdays", days, "months", p.months(), "scope", scope, "canEdit", head,
		"overview", view, "staff", rows, "pages", d.pageRows(jobs, in), "shoots", d.shootRows(jobs, in), "points", d.pointsOut(in), "leads", leads), nil
}

func (d *perfData) scopeOf(a *actor.Actor, head bool) string {
	if head {
		return "all"
	}
	for _, r := range d.staff {
		if uid := jsval.Str(r.Val("tai_khoan_id")); uid != "" && strings.EqualFold(uid, jsval.Str(a.UID)) && jsval.Str(r.Val("vi_tri")) == posAds {
			return "none"
		}
	}
	return "own"
}
