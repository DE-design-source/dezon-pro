package requests

import (
	"context"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func formatTSFromRow(v any) any {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return v
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return s
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func approversOut(v any) []any {
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return []any{}
	}
	out := make([]any, 0, len(arr))
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			continue
		}
		id := jsval.Str(m.Val("id"))
		name := jsval.Str(m.Val("name"))
		if id == "" && name == "" {
			continue
		}
		out = append(out, omap.Of("id", id, "name", name))
	}
	return out
}

func approverHas(v any, uid string) bool {
	for _, x := range approversOut(v) {
		if m, ok := x.(*omap.Map); ok && jsval.Str(m.Val("id")) == uid {
			return true
		}
	}
	return false
}

func stepOut(row *omap.Map) *omap.Map {
	var decidedBy any
	if id := jsval.Str(row.Val("nguoi_quyet_dinh")); id != "" {
		decidedBy = omap.Of("id", id, "name", jsval.Str(row.Val("ten_nguoi_quyet_dinh")))
	}
	out := omap.Of(
		"stepNo", intVal(row.Val("buoc_so")),
		"label", jsval.Str(row.Val("nhan")),
		"state", jsval.Str(row.Val("trang_thai")),
		"approvers", approversOut(row.Val("nguoi_duyet")),
		"decidedBy", decidedBy,
		"decidedAt", formatTSFromRow(row.Val("quyet_dinh_luc")),
		"note", nullableText(row.Val("ghi_chu")),
	)
	return out
}

func nullableText(v any) any {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return nil
	}
	return s
}

func eventOut(row *omap.Map) *omap.Map {
	var stepNo any
	if row.Val("buoc_so") != nil {
		stepNo = intVal(row.Val("buoc_so"))
	}
	return omap.Of(
		"event", jsval.Str(row.Val("su_kien")),
		"stepNo", stepNo,
		"actor", omap.Of("id", jsval.Str(row.Val("nguoi_thuc_hien")), "name", jsval.Str(row.Val("ten_nguoi_thuc_hien"))),
		"at", formatTSFromRow(row.Val("thoi_diem")),
		"note", nullableText(row.Val("ghi_chu")),
	)
}

func (s *Service) buildView(ctx context.Context, viewer *actor.Actor, sub *omap.Map) (*omap.Map, error) {
	id := jsval.Str(sub.Val("id"))
	typ := jsval.Str(sub.Val("loai"))
	detail, err := s.repo.FindDetail(ctx, typ, id)
	if err != nil {
		return nil, err
	}
	fields := fieldsFromDetail(typ, detail)
	stepRows, err := s.repo.ListSteps(ctx, id)
	if err != nil {
		return nil, err
	}
	eventRows, err := s.repo.ListEvents(ctx, id)
	if err != nil {
		return nil, err
	}
	steps := make([]any, 0, len(stepRows))
	canDecide := false
	viewerUID := ""
	if viewer != nil {
		viewerUID = jsval.Str(viewer.UID)
	}
	for _, row := range stepRows {
		steps = append(steps, stepOut(row))
		if jsval.Str(row.Val("trang_thai")) == "active" && viewerUID != "" &&
			viewerUID != jsval.Str(sub.Val("nguoi_gui")) && approverHas(row.Val("nguoi_duyet"), viewerUID) {
			canDecide = true
		}
	}
	events := make([]any, 0, len(eventRows))
	for _, row := range eventRows {
		events = append(events, eventOut(row))
	}
	return omap.Of(
		"id", id,
		"type", typ,
		"typeLabel", typeLabel(typ),
		"title", jsval.Str(sub.Val("tieu_de")),
		"status", jsval.Str(sub.Val("trang_thai")),
		"version", intVal(sub.Val("phien_ban")),
		"requesterId", jsval.Str(sub.Val("nguoi_gui")),
		"requesterName", jsval.Str(sub.Val("ten_nguoi_gui")),
		"reason", jsval.Str(sub.Val("ly_do")),
		"fields", fields,
		"policyVersion", intVal(sub.Val("phien_ban_chinh_sach")),
		"createdAt", formatTSFromRow(sub.Val("ngay_tao")),
		"updatedAt", formatTSFromRow(sub.Val("cap_nhat")),
		"resolvedAt", formatTSFromRow(sub.Val("xu_ly_luc")),
		"steps", steps,
		"timeline", events,
		"canDecide", canDecide,
	), nil
}
