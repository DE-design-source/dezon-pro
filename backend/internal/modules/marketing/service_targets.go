package marketing

import (
	"context"
	"errors"
	"math"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// KPI tháng và điểm quy đổi của công ty, dùng chung cho tab Hiệu suất và Nhân sự & thiết lập. Sửa ở tháng nào thì áp dụng từ tháng đó (giờ VN);
// tháng chưa có lần sửa nào trước đó dùng số mặc định ở perf_calc.go. Ai xem được một trong hai tab đều đọc được, chỉ Head sửa.

const (
	kindPage   = "page_kpi"
	kindShoot  = "team_shoot"
	kindPoints = "points"

	maxTarget = 1000
)

// cell: một ô chỉ tiêu. page_kpi: subject = page, typ = loại việc; team_shoot: subject = team; points: typ = loại việc.
type cell struct{ kind, subject, typ string }

// monthValue: giá trị áp dụng từ tháng month (YYYY-MM).
type monthValue struct {
	month string
	value float64
}

// targets: các lần sửa của từng ô, tháng cũ trước.
type targets map[cell][]monthValue

func newTargets(rows []*omap.Map) targets {
	t := targets{}
	for _, r := range rows {
		c := cell{jsval.Str(r.Val("loai")), jsval.Str(r.Val("doi_tuong")), jsval.Str(r.Val("loai_viec"))}
		t[c] = append(t[c], monthValue{jsval.Str(r.Val("thang"))[:7], jsval.ToNumber(r.Val("gia_tri"))})
	}
	return t
}

// at: giá trị của ô c ở tháng month (YYYY-MM).
func (t targets) at(c cell, month string) float64 {
	v := defaultOf(c)
	for _, x := range t[c] {
		if x.month <= month {
			v = x.value
		}
	}
	return v
}

func defaultOf(c cell) float64 {
	switch c.kind {
	case kindPoints:
		return basePoints[c.typ]
	case kindShoot:
		for _, x := range shootKPI {
			if x.team == c.subject {
				return x.kpi
			}
		}
	case kindPage:
		for i, k := range kpiTypes {
			if k == c.typ {
				return pageKPI[c.subject][i]
			}
		}
	}
	return 0
}

func monthOf(t time.Time) string { return t.In(vn).Format("2006-01") }

func (s *Service) targets(ctx context.Context) (targets, error) {
	if !scoped(ctx) {
		return targets{}, nil
	}
	rows, err := s.repo.Targets(ctx)
	if err != nil {
		return nil, err
	}
	return newTargets(rows), nil
}

func needTargetCompany(ctx context.Context, a *actor.Actor) error {
	if !scoped(ctx) && a.IsSuper() {
		return apperr.BadRequest("Chọn công ty (Xem như công ty) để xem KPI Marketing")
	}
	return needCompany(ctx, a)
}

// Targets: {month, points: {post, video, long, quay}, pages: [{id, name, team, post, video, long}], shoots: [{team, kpi}], canEdit} đang áp dụng tháng này.
func (s *Service) Targets(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	view, err := s.can(ctx, a, "view")
	if err == nil && !view {
		view, _, err = s.staffRights(ctx, a)
	}
	if err != nil {
		return nil, err
	}
	if !view {
		return nil, apperr.Forbidden("Tài khoản không có quyền xem KPI Marketing")
	}
	if err := needTargetCompany(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.canManage(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.targetsOut(ctx, head)
}

func (s *Service) targetsOut(ctx context.Context, head bool) (*omap.Map, error) {
	t, err := s.targets(ctx)
	if err != nil {
		return nil, err
	}
	pages, err := s.repo.Pages(ctx)
	if err != nil {
		return nil, err
	}
	month := monthOf(s.now())
	points := omap.New()
	for _, k := range pointTypes {
		points.Set(k, t.at(cell{kindPoints, "", k}, month))
	}
	ps := make([]any, len(pages))
	for i, p := range pages {
		key := jsval.Str(p.Val("khoa"))
		row := omap.Of("id", key, "name", jsval.Str(p.Val("ten")), "team", jsval.Str(p.Val("nhom")))
		for _, k := range kpiTypes {
			row.Set(k, t.at(cell{kindPage, key, k}, month))
		}
		ps[i] = row
	}
	shoots := make([]any, len(shootKPI))
	for i, x := range shootKPI {
		shoots[i] = omap.Of("team", x.team, "kpi", t.at(cell{kindShoot, x.team, ""}, month))
	}
	return omap.Of("month", month, "points", points, "pages", ps, "shoots", shoots, "canEdit", head), nil
}

// cellOf: ô trong body, đã kiểm có thật trong công ty.
func (s *Service) cellOf(ctx context.Context, body *omap.Map) (cell, error) {
	kind, _ := text(body, "kind")
	subject, _ := text(body, "subject")
	typ, _ := text(body, "type")
	c := cell{kind, subject, typ}
	switch kind {
	case kindPage:
		pages, err := s.repo.Pages(ctx)
		if err != nil {
			return c, err
		}
		if find(pages, subject) == nil {
			return c, apperr.BadRequest("Page không hợp lệ")
		}
	case kindShoot:
		if subject != "BRANDS" && subject != "THAU" {
			return c, apperr.BadRequest("Team không hợp lệ")
		}
		c.typ = ""
		return c, nil
	case kindPoints:
		c.subject = ""
	default:
		return c, apperr.BadRequest("Chỉ tiêu không hợp lệ")
	}
	if _, ok := basePoints[typ]; !ok || (kind == kindPage && typ == typeShoot) {
		return c, apperr.BadRequest("Loại việc không hợp lệ")
	}
	return c, nil
}

func targetValue(c cell, v any) (float64, error) {
	n, ok := v.(float64)
	in := ok && n >= 0 && n <= maxTarget
	if c.kind == kindPoints {
		if !in || n*2 != math.Trunc(n*2) {
			return 0, apperr.BadRequest("Điểm phải từ 0 đến 1000, lẻ tới 0,5")
		}
		return n, nil
	}
	if !in || n != math.Trunc(n) {
		return 0, apperr.BadRequest("KPI phải là số nguyên từ 0 đến 1000")
	}
	return n, nil
}

// SetTarget: Head sửa một ô, áp dụng từ tháng này. body = {kind, subject, type, value, was, month}; month (nên gửi) = tháng đang thấy, đã sang tháng khác -> 409; was = số đang thấy, máy chủ đã khác -> 409, không ghi.
func (s *Service) SetTarget(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được sửa KPI và điểm quy đổi"); err != nil {
		return nil, err
	}
	if err := needTargetCompany(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	c, err := s.cellOf(ctx, body)
	if err != nil {
		return nil, err
	}
	value, err := targetValue(c, body.Val("value"))
	if err != nil {
		return nil, err
	}
	was, ok := body.Val("was").(float64)
	if !ok {
		return nil, apperr.BadRequest("Thiếu số đang thấy (was)")
	}
	stale := apperr.E(409, "Số này vừa được người khác sửa, xem lại rồi thử lại")
	month := monthOf(s.now())
	if seen, _ := text(body, "month"); seen != "" && seen != month {
		return nil, apperr.E(409, "Đã sang tháng mới, xem lại số rồi thử lại")
	}
	err = s.tx(ctx, func(ctx context.Context) error {
		rows, err := s.repo.LockTargets(ctx, c.kind, c.subject, c.typ)
		if err != nil {
			return err
		}
		cur := newTargets(rows).at(c, month)
		if cur != was {
			return stale
		}
		if cur == value {
			return nil
		}
		row := omap.Of("gia_tri", value, "nguoi_sua", actorID(a), "cap_nhat", s.nowISO())
		for _, r := range rows {
			if jsval.Str(r.Val("thang"))[:7] == month {
				return s.repo.UpdateTarget(ctx, r.Val("id"), row)
			}
		}
		return s.repo.InsertTarget(ctx, row.Set("loai", c.kind).Set("doi_tuong", c.subject).Set("loai_viec", c.typ).Set("thang", month+"-01"))
	})
	if errors.Is(err, errTaken) { // người khác vừa thêm dòng của tháng này
		return nil, stale
	}
	if err != nil {
		return nil, err
	}
	return s.targetsOut(ctx, true)
}
