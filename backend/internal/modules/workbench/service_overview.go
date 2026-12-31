package workbench

import (
	"context"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

var vnLoc = time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)

func parseDateOnly(s string) (time.Time, bool) {
	if !reDate.MatchString(s) {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.Year() < 1 || t.Format("2006-01-02") != s {
		return time.Time{}, false
	}
	return t, true
}

func (s *Service) Overview(ctx context.Context, a *actor.Actor, fromRaw, toRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	now := s.now().In(vnLoc)
	today := now.Format("2006-01-02")
	from := today
	to := now.AddDate(0, 0, 7).Format("2006-01-02")
	if fromRaw != "" || toRaw != "" {
		if fromRaw == "" || toRaw == "" {
			return nil, invalidInput("from và to phải có cùng lúc hoặc cùng vắng")
		}
		ft, ok1 := parseDateOnly(fromRaw)
		tt, ok2 := parseDateOnly(toRaw)
		if !ok1 || !ok2 {
			return nil, invalidInput("from/to phải là ngày hợp lệ YYYY-MM-DD")
		}
		if tt.Before(ft) {
			return nil, invalidInput("to phải lớn hơn hoặc bằng from")
		}
		if int(tt.Sub(ft).Hours()/24)+1 > 62 {
			return nil, invalidInput("Khoảng ngày tối đa 62 ngày")
		}
		from, to = fromRaw, toRaw
	}

	todoCreate, err := s.can(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	todoEdit, err := s.can(ctx, a, "edit")
	if err != nil {
		return nil, err
	}
	todoDelete, err := s.can(ctx, a, "delete")
	if err != nil {
		return nil, err
	}
	hrRequestCreate := s.hrRequestCreateAllowed(ctx, a)

	todoState := omap.Of("state", "ok", "coverage", "complete")
	todos := make([]any, 0)
	rows, err := s.repo.ListTodos(ctx, sc.company, sc.user, "open", 11, nil)
	if err != nil {
		todoState = omap.Of("state", "error", "code", "PROVIDER_UNAVAILABLE", "retryable", true)
	} else {
		if len(rows) > 10 {
			rows = rows[:10]
			todoState = omap.Of("state", "ok", "coverage", "truncated")
		}
		departments := s.departmentsForRows(ctx, a, rows)
		for _, row := range rows {
			todos = append(todos, todoOut(row, departments))
		}
	}

	bundle := s.readOverviewSources(ctx, a, contracts.WorkbenchQuery{From: from, To: to, Today: today})
	sources := omap.New()
	for _, key := range sourceKeys {
		if key == "todos" {
			sources.Set(key, todoState)
			continue
		}
		sources.Set(key, bundle.states[key].dto())
	}

	var attendance any
	if bundle.states["hrAttendance"].state == "ok" {
		local := now.AddDate(0, 0, -(int(now.Weekday())+6)%7)
		attendance = omap.Of("from", local.Format("2006-01-02"),
			"to", local.AddDate(0, 0, 6).Format("2006-01-02"), "days", bundle.collection("attendance", "hrAttendance"))
	}

	return omap.Of(
		"today", today,
		"range", omap.Of("from", from, "to", to),
		"sources", sources,
		"capabilities", omap.Of(
			"todoCreate", todoCreate,
			"todoEdit", todoEdit,
			"todoDelete", todoDelete,
			"hrRequestCreate", hrRequestCreate,
			"workbenchPrefs", s.prefsReady,
		),
		"tasks", bundle.collection("tasks", taskSourceKeys...),
		"todos", todos,
		"agenda", bundle.collection("agenda", "calendar", "salesAppointments"),
		"approvals", bundle.collection("approvals", approvalSourceKeys...),
		"hrRequests", bundle.collection("hrRequests", "hrRequests"),
		"attendance", attendance,
		"notifications", bundle.collection("notifications", "notifications"),
		"sourceDestinations", bundle.destinations(),
		"summary", bundle.summary(today),
	), nil
}
