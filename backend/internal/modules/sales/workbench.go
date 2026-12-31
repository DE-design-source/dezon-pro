package sales

import (
	"context"
	"fmt"
	"sort"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func workbenchSalesPage() *omap.Map {
	return omap.Of("kind", "page", "path", "/kinh-doanh", "label", "Mở Kinh doanh")
}

func workbenchLeadDest(id any) *omap.Map {
	return omap.Of("kind", "record", "path", "/kinh-doanh?lead="+jsval.Str(id), "label", "Mở khách hàng")
}

// workbenchCanOpenLead: chỉ mở đích hồ sơ khách khi có quyền xem Pipeline (quyền màn và scope đã kiểm ở từng dòng).
func (s *Service) workbenchCanOpenLead(ctx context.Context, a *actor.Actor) (bool, error) {
	if err := s.allow(ctx, a, "view", "pipeline"); err != nil {
		if status, _ := apperr.Status(err); status == 403 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *Service) WorkbenchTasks(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	result := contracts.WorkbenchReadResult{Rows: []*omap.Map{}, Coverage: "unknown"}
	if err := s.allow(ctx, a, "view"); err != nil {
		return result, err
	}
	if !validRange(q.From, q.To) {
		return result, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	result.Destination = workbenchSalesPage()
	canLead, err := s.workbenchCanOpenLead(ctx, a)
	if err != nil {
		return result, err
	}
	scope, err := s.leadScope(ctx, a)
	if err != nil {
		return result, err
	}
	rows, err := s.repo.TasksForCalendar(ctx, q.From, q.To)
	if err != nil {
		return result, err
	}
	name := jsval.Trim(s.displayName(ctx, a))
	uid := jsval.Str(a.UID)
	ids := []float64{}
	seen := map[int64]bool{}
	selected := []*omap.Map{}
	for _, r := range rows {
		due := jsval.Str(jsval.Or(r.Val("han"), ""))
		done := jsval.Truthy(r.Val("xong"))
		lid, ok := leadKey(r.Val("khach_hang_id"))
		if !ok || (scope != nil && !scope[lid]) || due == "" || (!(due >= q.From && due <= q.To) && (done || due >= q.From)) {
			continue
		}
		assigned := isAssignee(r.Val("phu_trach"), a.U, name)
		if !assigned && (uid == "" || jsval.Str(r.Val("nguoi_tao")) != uid) {
			continue
		}
		selected = append(selected, r)
		if !seen[lid] {
			ids = append(ids, float64(lid))
			seen[lid] = true
		}
	}
	leads, err := s.repo.LeadNames(ctx, ids)
	if err != nil {
		return result, err
	}
	present := map[int64]bool{}
	for _, l := range leads {
		if id, ok := leadKey(l.Val("id")); ok {
			present[id] = true
		}
	}
	for _, r := range selected {
		lid, _ := leadKey(r.Val("khach_hang_id"))
		if !present[lid] {
			continue
		}
		var dest any
		if canLead {
			dest = workbenchLeadDest(float64(lid))
		}
		relation := "created"
		if isAssignee(r.Val("phu_trach"), a.U, name) {
			relation = "assigned"
		}
		done := jsval.Truthy(r.Val("xong"))
		status, label := "todo", "Cần làm"
		if done {
			status, label = "done", "Đã xong"
		}
		result.Rows = append(result.Rows, omap.Of("source", "sales", "sourceId", jsval.Str(r.Val("id")), "title", jsval.Str(r.Val("tieu_de")), "status", status, "statusLabel", label, "destination", dest, "relation", relation, "dueDate", jsval.Str(r.Val("han")), "done", done, "canComplete", false))
	}
	sort.SliceStable(result.Rows, func(i, j int) bool {
		x, y := result.Rows[i], result.Rows[j]
		if x.Val("dueDate") != y.Val("dueDate") {
			return jsval.Str(x.Val("dueDate")) < jsval.Str(y.Val("dueDate"))
		}
		return jsval.ToNumber(x.Val("sourceId")) < jsval.ToNumber(y.Val("sourceId"))
	})
	if q.Limit > 0 && len(result.Rows) > q.Limit {
		result.Rows = result.Rows[:q.Limit]
		result.Coverage = "truncated"
	}
	return result, nil
}

func workbenchSalesTime(day, hm string, allowEndOfDay bool) (time.Time, error) {
	d, err := time.ParseInLocation("2006-01-02", day, vn)
	if err != nil {
		return time.Time{}, fmt.Errorf("ngày lịch hẹn không hợp lệ: %w", err)
	}
	if allowEndOfDay && hm == "24:00" {
		return d.AddDate(0, 0, 1), nil
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hm, vn)
	if err != nil || t.Format("15:04") != hm {
		return time.Time{}, fmt.Errorf("giờ lịch hẹn không hợp lệ: %q", hm)
	}
	return t, nil
}

func (s *Service) WorkbenchAppointments(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	result := contracts.WorkbenchReadResult{Rows: []*omap.Map{}, Coverage: "unknown"}
	if err := s.allow(ctx, a, "view"); err != nil {
		return result, err
	}
	if !validRange(q.From, q.To) {
		return result, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	result.Destination = workbenchSalesPage()
	canLead, err := s.workbenchCanOpenLead(ctx, a)
	if err != nil {
		return result, err
	}
	rows, err := s.MyAppointments(ctx, a, q.From, q.To)
	if err != nil {
		return result, err
	}
	for _, r := range rows {
		day := jsval.Str(r.Val("date"))
		start := jsval.Trim(jsval.Str(r.Val("start")))
		end := jsval.Trim(jsval.Str(r.Val("end")))
		allDay := start == ""
		starts := day
		var ends any
		if allDay {
			d, e := time.Parse("2006-01-02", day)
			if e != nil {
				return result, fmt.Errorf("ngày lịch hẹn không hợp lệ: %w", e)
			}
			ends = d.AddDate(0, 0, 1).Format("2006-01-02")
		} else {
			t, e := workbenchSalesTime(day, start, false)
			if e != nil {
				return result, e
			}
			starts = t.UTC().Format(time.RFC3339Nano)
			if end != "" {
				x, e := workbenchSalesTime(day, end, true)
				if e != nil {
					return result, e
				}
				ends = x.UTC().Format(time.RFC3339Nano)
			}
		}
		var dest any
		if canLead {
			dest = workbenchLeadDest(r.Val("leadId"))
		}
		status := jsval.Str(r.Val("status"))
		label := "Đã lên lịch"
		if status == "done" {
			label = "Đã hoàn thành"
		}
		result.Rows = append(result.Rows, omap.Of("source", "salesAppointments", "sourceId", jsval.Str(r.Val("id")), "title", jsval.Str(r.Val("title")), "status", status, "statusLabel", label, "destination", dest, "occurrence", starts, "allDay", allDay, "startsAt", starts, "endsAt", ends, "response", nil, "canRespond", false))
	}
	if q.Limit > 0 && len(result.Rows) > q.Limit {
		result.Rows = result.Rows[:q.Limit]
		result.Coverage = "truncated"
	}
	return result, nil
}
