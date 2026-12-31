package workbench

import (
	"context"
	"errors"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func (s *Service) CreateTodo(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	if err := rejectUnknownKeys(body, "title", "note", "dueDate", "priority", "departmentId"); err != nil {
		return nil, err
	}
	tv, ok := body.Get("title")
	if !ok {
		return nil, invalidInput("Thiếu title")
	}
	title, err := parseTitle(tv)
	if err != nil {
		return nil, err
	}
	note := ""
	if v, ok := body.Get("note"); ok {
		if note, err = parseNote(v); err != nil {
			return nil, err
		}
	}
	var due any = nil
	if v, ok := body.Get("dueDate"); ok {
		if due, err = parseDueDateValue(v); err != nil {
			return nil, err
		}
	}
	priority := "med"
	if v, ok := body.Get("priority"); ok {
		if priority, err = parsePriority(v); err != nil {
			return nil, err
		}
	}
	var deptVal any = nil
	var deptMap map[string]contracts.WorkbenchDepartment
	if v, ok := body.Get("departmentId"); ok {
		id, err := parseDepartmentIDValue(v)
		if err != nil {
			return nil, err
		}
		if id != nil {
			d, err := s.lookupDepartment(ctx, a, *id)
			if err != nil {
				return nil, err
			}
			deptVal = *id
			deptMap = map[string]contracts.WorkbenchDepartment{d.ID: d}
		}
	}
	now := formatTS(s.now())
	row := omap.Of(
		"cong_ty_id", sc.company,
		"tai_khoan_id", sc.user,
		"tieu_de", title,
		"ghi_chu", note,
		"ngay_den_han", due,
		"uu_tien", priority,
		"da_xong", false,
		"xong_luc", nil,
		"phien_ban", 1,
		"phong_ban_id", deptVal,
		"ngay_tao", now,
		"cap_nhat", now,
	)
	out, err := s.repo.InsertTodo(ctx, sc.company, sc.user, row)
	if err != nil {
		return nil, s.fail(err)
	}
	if out == nil {
		return nil, s.fail(errors.New("workbench: insert todo không trả dòng"))
	}
	return todoOut(out, deptMap), nil
}

func (s *Service) ListTodos(ctx context.Context, a *actor.Actor, statusRaw, limitRaw, cursorRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	status := statusRaw
	if status == "" {
		status = "open"
	}
	if status != "open" && status != "done" && status != "all" {
		return nil, invalidInput("status phải là open, done hoặc all")
	}
	limit, err := parseLimitRaw(limitRaw)
	if err != nil {
		return nil, err
	}
	var after *cursorPos
	if cursorRaw != "" {
		pos, err := s.decodeTodoCursor(cursorRaw, sc.company, sc.user, status)
		if err != nil {
			return nil, err
		}
		after = &pos
	}
	rows, err := s.repo.ListTodos(ctx, sc.company, sc.user, status, limit+1, after)
	if err != nil {
		return nil, s.fail(err)
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	departments := s.departmentsForRows(ctx, a, rows)
	items := make([]any, len(rows))
	for i, row := range rows {
		items[i] = todoOut(row, departments)
	}
	var next any = nil
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		next = s.encodeTodoCursor(cursorPos{
			CreatedAt: formatTSFromRow(last.Val("ngay_tao")),
			ID:        idString(last.Val("id")),
		}, sc.company, sc.user, status)
	}
	return omap.Of("items", items, "nextCursor", next), nil
}

func formatTSFromRow(v any) string {
	if t, ok := parseTimestamp(v); ok {
		return formatTS(t)
	}
	return jsval.Str(v)
}

type todoPatch struct {
	titleSet      bool
	title         string
	noteSet       bool
	note          string
	dueSet        bool
	due           *string
	prioritySet   bool
	priority      string
	doneSet       bool
	done          bool
	departmentSet bool
	departmentID  *int64
}

func (s *Service) UpdateTodo(ctx context.Context, a *actor.Actor, idRaw string, body *omap.Map) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "edit")
	if err != nil {
		return nil, err
	}
	id, err := parseID(idRaw)
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	if err := rejectUnknownKeys(body, "version", "title", "note", "dueDate", "priority", "done", "departmentId"); err != nil {
		return nil, err
	}
	vv, ok := body.Get("version")
	if !ok {
		return nil, invalidInput("Thiếu version")
	}
	version, err := parseVersionJSON(vv)
	if err != nil {
		return nil, err
	}
	var p todoPatch
	if v, ok := body.Get("title"); ok {
		p.titleSet = true
		if p.title, err = parseTitle(v); err != nil {
			return nil, err
		}
	}
	if v, ok := body.Get("note"); ok {
		p.noteSet = true
		if p.note, err = parseNote(v); err != nil {
			return nil, err
		}
	}
	if v, ok := body.Get("dueDate"); ok {
		p.dueSet = true
		due, err := parseDueDateValue(v)
		if err != nil {
			return nil, err
		}
		if due != nil {
			s := due.(string)
			p.due = &s
		}
	}
	if v, ok := body.Get("priority"); ok {
		p.prioritySet = true
		if p.priority, err = parsePriority(v); err != nil {
			return nil, err
		}
	}
	if v, ok := body.Get("done"); ok {
		p.doneSet = true
		if p.done, err = parseBoolField(v, "done"); err != nil {
			return nil, err
		}
	}
	if v, ok := body.Get("departmentId"); ok {
		p.departmentSet = true
		id, err := parseDepartmentIDValue(v)
		if err != nil {
			return nil, err
		}
		if id != nil {
			if _, err := s.lookupDepartment(ctx, a, *id); err != nil {
				return nil, err
			}
			p.departmentID = id
		}
	}
	if !p.titleSet && !p.noteSet && !p.dueSet && !p.prioritySet && !p.doneSet && !p.departmentSet {
		return nil, invalidInput("Thiếu trường để sửa")
	}

	var out *omap.Map
	err = s.repo.Tx(ctx, func(ctx context.Context) error {
		row, err := s.repo.FindTodo(ctx, sc.company, sc.user, id, true)
		if err != nil {
			return err
		}
		if row == nil {
			return errNotFound()
		}
		curVersion := intVal(row.Val("phien_ban"))
		if curVersion != version {
			return errVersionConflict()
		}
		curTitle := jsval.Str(row.Val("tieu_de"))
		curNote := jsval.StrOr(row.Val("ghi_chu"), "")
		curDue := duePtr(row.Val("ngay_den_han"))
		curPriority := jsval.StrOr(row.Val("uu_tien"), "med")
		curDone := boolVal(row.Val("da_xong"))
		curDept := departmentIDFromRow(row)

		patch := omap.New()
		changed := false
		nowStr := formatTS(s.now())
		if p.titleSet && p.title != curTitle {
			patch.Set("tieu_de", p.title)
			changed = true
		}
		if p.noteSet && p.note != curNote {
			patch.Set("ghi_chu", p.note)
			changed = true
		}
		if p.dueSet {
			changedDue := (curDue == nil) != (p.due == nil) || (curDue != nil && *curDue != *p.due)
			if changedDue {
				if p.due == nil {
					patch.Set("ngay_den_han", nil)
				} else {
					patch.Set("ngay_den_han", *p.due)
				}
				changed = true
			}
		}
		if p.prioritySet && p.priority != curPriority {
			patch.Set("uu_tien", p.priority)
			changed = true
		}
		if p.doneSet && p.done != curDone {
			patch.Set("da_xong", p.done)
			if p.done {
				patch.Set("xong_luc", nowStr)
			} else {
				patch.Set("xong_luc", nil)
			}
			changed = true
		}
		if p.departmentSet {
			target := ""
			if p.departmentID != nil {
				target = canonicalDepartmentID(*p.departmentID)
			}
			if curDept != target {
				if p.departmentID == nil {
					patch.Set("phong_ban_id", nil)
				} else {
					patch.Set("phong_ban_id", *p.departmentID)
				}
				changed = true
			}
		}
		if !changed {
			out = row
			return nil
		}
		patch.Set("phien_ban", curVersion+1)
		patch.Set("cap_nhat", nowStr)
		updated, err := s.repo.UpdateTodo(ctx, sc.company, sc.user, id, curVersion, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return errVersionConflict()
		}
		out = updated
		return nil
	})
	if err != nil {
		return nil, s.fail(err)
	}
	return todoOut(out, s.departmentsForRows(ctx, a, []*omap.Map{out})), nil
}

func (s *Service) DeleteTodo(ctx context.Context, a *actor.Actor, idRaw, versionRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "delete")
	if err != nil {
		return nil, err
	}
	id, err := parseID(idRaw)
	if err != nil {
		return nil, err
	}
	version, err := parseVersionQuery(versionRaw)
	if err != nil {
		return nil, err
	}
	err = s.repo.Tx(ctx, func(ctx context.Context) error {
		row, err := s.repo.FindTodo(ctx, sc.company, sc.user, id, true)
		if err != nil {
			return err
		}
		if row == nil {
			return errNotFound()
		}
		if intVal(row.Val("phien_ban")) != version {
			return errVersionConflict()
		}
		ok, err := s.repo.DeleteTodo(ctx, sc.company, sc.user, id, version)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound()
		}
		return nil
	})
	if err != nil {
		return nil, s.fail(err)
	}
	return omap.Of("deleted", true), nil
}
