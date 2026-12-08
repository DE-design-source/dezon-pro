package calendar

import (
	"context"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// vn: giờ Việt Nam, để tính "hôm nay" khi đánh dấu việc quá hạn.
var vn = time.FixedZone("ICT", 7*3600)

var errTaskNotFound = apperr.NotFound("Không tìm thấy việc")

// ListTasks: {tasks: [...]} việc của a ở mọi nguồn (contracts.CalendarTaskSource) trong [from, to] + việc quá hạn chưa xong.
// Nguồn lỗi 403 bỏ qua, lỗi khác ghi log rồi bỏ qua. Sắp: chưa xong trước, rồi theo hạn ("" cuối).
func (s *Service) ListTasks(ctx context.Context, a *actor.Actor, from, to string) (*omap.Map, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if _, _, err := dayRange(from, to); err != nil {
		return nil, err
	}
	if !scoped(ctx) {
		return omap.Of("tasks", []any{}), nil
	}
	today := s.now().In(vn).Format(dayFmt)
	list := []*omap.Map{}
	for _, src := range s.tasks {
		if src == nil {
			continue
		}
		key := src.TaskSourceKey()
		items, err := src.MyTasks(ctx, a, from, to)
		if err != nil {
			if st, _ := apperr.Status(err); st != 403 {
				logger.Error("calendar", "đọc việc nguồn "+key+":", err.Error())
			}
			continue
		}
		for _, it := range items {
			if it != nil {
				list = append(list, taskObj(key, it, today))
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		x, y := list[i], list[j]
		if dx, dy := x.Val("done") == true, y.Val("done") == true; dx != dy {
			return !dx
		}
		ux, uy := jsval.Str(x.Val("due")), jsval.Str(y.Val("due"))
		if (ux == "") != (uy == "") {
			return uy == ""
		}
		return ux < uy
	})
	out := make([]any, len(list))
	for i, t := range list {
		out[i] = t
	}
	return omap.Of("tasks", out), nil
}

func taskObj(key string, it *omap.Map, today string) *omap.Map {
	due := jsval.Trim(jsval.Str(it.Val("due")))
	done := it.Val("done") == true
	return omap.Of(
		"id", key+"-"+jsval.Str(it.Val("id")),
		"source", key,
		"title", jsval.Str(it.Val("title")),
		"due", due,
		"done", done,
		"context", jsval.Str(it.Val("context")),
		"contextId", jsval.Str(it.Val("contextId")),
		"note", jsval.Str(it.Val("note")),
		"overdue", !done && due != "" && due < today,
	)
}

// doneOf: body {done: true / false} của PUT /calendar/tasks/:id/done (thiếu hoặc khác boolean -> 400).
func doneOf(b *omap.Map) (bool, error) {
	if v, ok := b.Get("done"); !ok || jsval.IsNullish(v) {
		return false, apperr.BadRequest("Thiếu giá trị done")
	}
	return boolOf(b, "done")
}

// SetTaskDone: id"<nguồn>-<id gốc>" -> SetTaskDone của nguồn đó (nguồn tự kiểm quyền sửa + phạm vi) -> {ok: true}.
func (s *Service) SetTaskDone(ctx context.Context, a *actor.Actor, id string, done bool) (*omap.Map, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	key, raw, ok := strings.Cut(jsval.Trim(id), "-")
	if !ok || raw == "" || !scoped(ctx) {
		return nil, errTaskNotFound
	}
	for _, src := range s.tasks {
		if src != nil && src.TaskSourceKey() == key {
			if err := src.SetTaskDone(ctx, a, raw, done); err != nil {
				return nil, err
			}
			return omap.Of("ok", true), nil
		}
	}
	return nil, errTaskNotFound
}
