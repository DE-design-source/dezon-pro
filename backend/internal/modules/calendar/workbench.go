package calendar

import (
	"context"
	"fmt"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var workbenchTZ = time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)

func workbenchCalendarPage() *omap.Map {
	return omap.Of("kind", "page", "path", "/lich", "label", "Mở Lịch")
}

func workbenchClock(day, clock string, allowEndOfDay bool) (string, error) {
	d, err := time.ParseInLocation(dayFmt, day, workbenchTZ)
	if err != nil {
		return "", fmt.Errorf("ngày sự kiện không hợp lệ: %w", err)
	}
	if allowEndOfDay && clock == "24:00" {
		return d.AddDate(0, 0, 1).UTC().Format(time.RFC3339Nano), nil
	}
	if !reHHMM.MatchString(clock) {
		return "", fmt.Errorf("giờ sự kiện không hợp lệ: %q", clock)
	}
	t, err := time.ParseInLocation(dayFmt+" 15:04", day+" "+clock, workbenchTZ)
	if err != nil {
		return "", fmt.Errorf("giờ sự kiện không hợp lệ: %w", err)
	}
	return t.UTC().Format(time.RFC3339Nano), nil
}

func workbenchCalendarResponse(v any) (any, error) {
	resp := jsval.StrOr(v, "")
	switch resp {
	case "pending", "yes", "no", "maybe":
		return resp, nil
	default:
		return nil, fmt.Errorf("phản hồi khách mời không hợp lệ: %q", resp)
	}
}

// WorkbenchEvents trả lịch nội bộ, không trộn lịch hẹn Kinh doanh.
func (s *Service) WorkbenchEvents(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	var result contracts.WorkbenchReadResult
	if err := s.allow(ctx, a, "view"); err != nil {
		return result, err
	}
	if err := needCompany(ctx, a); err != nil {
		return result, err
	}
	f, t, err := dayRange(q.From, q.To)
	if err != nil {
		return result, err
	}
	uid := uidOf(a)
	if uid == "" {
		return result, errNotFound
	}
	grs, err := s.repo.GuestRowsOfUsers(ctx, []string{uid})
	if err != nil {
		return result, err
	}
	ids := make([]any, 0, len(grs))
	responses := make(map[string]string, len(grs))
	for _, g := range grs {
		id := jsval.Str(g.Val("su_kien_id"))
		ids = append(ids, g.Val("su_kien_id"))
		responses[id] = jsval.Str(g.Val("tra_loi"))
	}
	rows, err := s.repo.EventsInRange(ctx, q.From, q.To, []string{uid}, ids)
	if err != nil {
		return result, err
	}
	list := []*omap.Map{}
	for _, r := range rows {
		if r == nil {
			return result, fmt.Errorf("dữ liệu sự kiện rỗng")
		}
		id := jsval.Str(r.Val("id"))
		if id == "" {
			return result, fmt.Errorf("sự kiện thiếu id")
		}
		d0, ok := parseDay(jsval.Str(r.Val("ngay")))
		if !ok {
			return result, fmt.Errorf("ngày sự kiện không hợp lệ: %q", jsval.Str(r.Val("ngay")))
		}
		recur := jsval.Str(r.Val("lap_lai"))
		switch recur {
		case "none", "daily", "weekly", "monthly":
		default:
			return result, fmt.Errorf("kiểu lặp lại không hợp lệ: %q", recur)
		}
		response, guest := responses[id]
		var resp any
		if guest {
			resp, err = workbenchCalendarResponse(response)
			if err != nil {
				return result, err
			}
		}
		startClock := jsval.Trim(jsval.Str(r.Val("gio_bat_dau")))
		endClock := jsval.Trim(jsval.Str(r.Val("gio_ket_thuc")))
		for _, occ := range occurrences(d0, recur, f, t) {
			allDay := r.Val("ca_ngay") == true
			start, end := occ, any(nil)
			if allDay {
				d, _ := time.Parse(dayFmt, occ)
				end = d.AddDate(0, 0, 1).Format(dayFmt)
			} else {
				start, err = workbenchClock(occ, startClock, false)
				if err != nil {
					return result, err
				}
				if endClock != "" {
					end, err = workbenchClock(occ, endClock, true)
					if err != nil {
						return result, err
					}
				}
			}
			sortStart := startClock
			if allDay {
				sortStart = ""
			}
			row := omap.Of("source", "calendar", "sourceId", id, "title", jsval.Str(r.Val("tieu_de")), "status", "scheduled", "statusLabel", "Đã lên lịch", "destination", workbenchCalendarPage(), "occurrence", occ, "allDay", allDay, "startsAt", start, "endsAt", end, "response", resp, "canRespond", guest, "start", sortStart)
			list = append(list, row)
		}
	}
	sortEvents(list)
	for _, row := range list {
		row.Delete("start")
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	coverage := "complete"
	if len(rows) >= 5000 {
		coverage = "unknown" // EventsInRange giới hạn trước khi trải sự kiện lặp.
	}
	if len(list) > limit {
		list, coverage = list[:limit], "truncated"
	}
	result.Coverage = coverage
	result.Rows = list
	result.Destination = workbenchCalendarPage()
	return result, nil
}
