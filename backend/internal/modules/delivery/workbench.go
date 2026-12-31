package delivery

import (
	"context"
	"sort"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func workbenchDeliveryPage(design, construction bool) *omap.Map {
	if construction {
		return omap.Of("kind", "page", "path", "/du-an", "label", "Mở Quản lý dự án")
	}
	if design {
		return omap.Of("kind", "page", "path", "/quan-ly-thiet-ke", "label", "Mở Quản lý thiết kế")
	}
	return nil
}

func (s *Service) WorkbenchTasks(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	result := contracts.WorkbenchReadResult{Rows: []*omap.Map{}, Coverage: "unknown"}
	if !isoDate.MatchString(q.From) || !isoDate.MatchString(q.To) || q.To < q.From {
		return result, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	projects := map[string]*omap.Map{}
	ids := []any{}
	allowed := false
	allowedKinds := map[string]bool{}
	for _, kind := range []string{"design", "construction"} {
		if err := s.allow(ctx, a, kind, "view"); err != nil {
			if st, _ := apperr.Status(err); st == 403 {
				continue
			}
			return result, err
		}
		allowed = true
		allowedKinds[kind] = true
		ps, err := s.repo.ListProjects(ctx, kind)
		if err != nil {
			return result, err
		}
		for _, p := range ps {
			projects[jsval.Str(p.Val("id"))] = p
			ids = append(ids, p.Val("id"))
		}
	}
	if !allowed {
		return result, apperr.Forbidden("Không có quyền xem dự án triển khai")
	}
	result.Destination = workbenchDeliveryPage(allowedKinds["design"], allowedKinds["construction"])
	if len(ids) == 0 {
		return result, nil
	}
	canProgress := map[string]bool{}
	for kind := range allowedKinds {
		if err := s.allow(ctx, a, kind, "view", "tiendo"); err != nil {
			if st, _ := apperr.Status(err); st == 403 {
				continue
			}
			return result, err
		}
		canProgress[kind] = true
	}
	names, err := s.myNames(ctx, a)
	if err != nil {
		return result, err
	}
	rows, err := s.repo.CalendarTasks(ctx, ids, q.From, q.To)
	if err != nil {
		return result, err
	}
	for _, t := range rows {
		p := projects[jsval.Str(t.Val("du_an_id"))]
		due := dateOnly(t.Val("ket_thuc"))
		done := jsval.ToNumber(t.Val("tien_do")) >= 100
		if p == nil || due == "" || due > q.To || !ownedBy(t.Val("phu_trach"), names) || due < q.From && (done || jsval.Str(p.Val("trang_thai")) == "hoan-tat") {
			continue
		}
		kind := jsval.Str(p.Val("loai"))
		var dest any
		if canProgress[kind] {
			path := "/quan-ly-thiet-ke"
			if kind == "construction" {
				path = "/du-an"
			}
			path += "?da=" + jsval.Str(p.Val("id")) + "&cv=" + jsval.Str(t.Val("id")) + "#tiendo"
			dest = omap.Of("kind", "record", "path", path, "label", "Mở công việc ở Tiến độ")
		}
		status, label := "todo", "Đang thực hiện"
		if done {
			status, label = "done", "Đã xong"
		}
		result.Rows = append(result.Rows, omap.Of("source", "delivery", "sourceId", jsval.Str(t.Val("id")), "title", jsval.Str(t.Val("ten")), "status", status, "statusLabel", label, "destination", dest, "relation", "assigned", "dueDate", due, "done", done, "canComplete", false))
	}
	sort.SliceStable(result.Rows, func(i, j int) bool {
		a, b := result.Rows[i], result.Rows[j]
		if a.Val("dueDate") != b.Val("dueDate") {
			return jsval.Str(a.Val("dueDate")) < jsval.Str(b.Val("dueDate"))
		}
		return jsval.ToNumber(a.Val("sourceId")) < jsval.ToNumber(b.Val("sourceId"))
	})
	if q.Limit > 0 && len(result.Rows) > q.Limit {
		result.Rows = result.Rows[:q.Limit]
		result.Coverage = "truncated"
	}
	return result, nil
}
