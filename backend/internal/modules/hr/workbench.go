package hr

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const workbenchDay = "2006-01-02"

func workbenchHRPage() *omap.Map {
	return omap.Of("kind", "page", "path", "/cham-cong#attendance", "label", "Mở HR")
}

func workbenchHRRequestDest(id any) *omap.Map {
	return omap.Of("kind", "record", "path", "/cham-cong?request="+jsval.Str(id)+"#attendance", "label", "Mở đơn HR")
}

func (s *Service) workbenchSelf(ctx context.Context, a *actor.Actor) (string, error) {
	x, err := s.gate(ctx, a, "attendance", "view")
	if err != nil {
		return "", err
	}
	if x.me == nil {
		return "", apperr.E(409, "Chưa gắn hồ sơ nhân sự trong công ty hiện hành", "HR_PROFILE_REQUIRED")
	}
	return s.workbenchProfileID(ctx, a)
}

func (s *Service) workbenchProfileID(ctx context.Context, a *actor.Actor) (string, error) {
	rows, err := s.db.Select(ctx, "hr_nhan_vien", database.SelectOpt{
		Select: "id", TextCols: []string{"id"}, Filter: database.Eq("tai_khoan_id", a.UID), Limit: 2,
	})
	if err != nil {
		return "", err
	}
	if len(rows) != 1 {
		return "", apperr.E(409, "Cần xác nhận liên kết tài khoản với hồ sơ nhân sự", "HR_PROFILE_REQUIRED")
	}
	return jsval.AsString(rows[0].Val("id")), nil
}

func workbenchAttendanceTime(date string, value any) (any, error) {
	if jsval.IsNullish(value) {
		return nil, nil
	}
	t, err := time.ParseInLocation(workbenchDay+" 15:04:05", date+" "+jsval.AsString(value), vn)
	if err != nil {
		return nil, fmt.Errorf("giờ công không hợp lệ: %w", err)
	}
	return t.UTC().Format(time.RFC3339Nano), nil
}

func (s *Service) WorkbenchAttendance(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	empID, err := s.workbenchSelf(ctx, a)
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	today, err := time.ParseInLocation(workbenchDay, q.Today, vn)
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	from := monday.Format(workbenchDay)
	to := monday.AddDate(0, 0, 6).Format(workbenchDay)
	logs, err := s.db.Select(ctx, "hr_cham_cong", database.SelectOpt{
		Select: "ngay,gio_vao,gio_ra", Order: "ngay.asc", Limit: 7,
		Filter: database.Eq("nhan_vien_id", empID) + "&ngay=gte." + from + "&ngay=lte." + to,
	})
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	rows := make([]*omap.Map, 0, len(logs))
	for _, row := range logs {
		date := jsval.AsString(row.Val("ngay"))
		in, err := workbenchAttendanceTime(date, row.Val("gio_vao"))
		if err != nil {
			return contracts.WorkbenchReadResult{}, err
		}
		out, err := workbenchAttendanceTime(date, row.Val("gio_ra"))
		if err != nil {
			return contracts.WorkbenchReadResult{}, err
		}
		rows = append(rows, omap.Of("date", date, "firstInAt", in, "lastOutAt", out))
	}
	return contracts.WorkbenchReadResult{Rows: rows, Coverage: "complete", Destination: workbenchHRPage()}, nil
}

func workbenchRequestStatus(row *omap.Map) (status string, active bool, err error) {
	steps := orArr(row.Val("cac_buoc"))
	if len(steps) == 0 {
		return "", false, fmt.Errorf("đơn HR thiếu bước xử lý")
	}
	status = "approved"
	rejected := false
	for _, step := range steps {
		m, ok := step.(*omap.Map)
		if !ok || m == nil {
			return "", false, fmt.Errorf("bước xử lý HR không hợp lệ")
		}
		switch jsval.AsString(m.Val("state")) {
		case "done":
		case "waiting":
			status = "pending"
		case "active":
			active, status = true, "pending"
		case "rejected":
			rejected = true
		default:
			return "", false, fmt.Errorf("trạng thái bước HR không hợp lệ")
		}
	}
	if rejected {
		return "rejected", false, nil
	}
	return status, active, nil
}

// workbenchRequestSteps: chỉ trả thứ tự + trạng thái thật từ approval_steps; không lộ tên/vai trò/ghi chú.
func workbenchRequestSteps(row *omap.Map) ([]any, error) {
	steps := orArr(row.Val("cac_buoc"))
	if len(steps) == 0 {
		return nil, fmt.Errorf("đơn HR thiếu bước xử lý")
	}
	out := make([]any, 0, len(steps))
	for i, step := range steps {
		m, ok := step.(*omap.Map)
		if !ok || m == nil {
			return nil, fmt.Errorf("bước xử lý HR không hợp lệ")
		}
		state := jsval.AsString(m.Val("state"))
		switch state {
		case "done", "active", "waiting", "rejected":
		default:
			return nil, fmt.Errorf("trạng thái bước HR không hợp lệ")
		}
		out = append(out, omap.Of("order", i+1, "state", state))
	}
	return out, nil
}

// WorkbenchDepartments: danh sách phòng ban tối thiểu theo quyền/phạm vi cơ cấu tổ chức HR.
// Không đọc bảng nhân sự, không trả lương/đầu mối/mô tả; tenant do tầng database lọc.
func (s *Service) WorkbenchDepartments(ctx context.Context, a *actor.Actor) ([]contracts.WorkbenchDepartment, error) {
	x, err := s.gate(ctx, a, "", "")
	if err != nil {
		return nil, err
	}
	if err := x.needAt("employees", "org", "view"); err != nil {
		return nil, err
	}
	filter := database.Eq("loai", "dept")
	if x.scope != "all" {
		if x.me == nil {
			return nil, apperr.Forbidden("Tài khoản chưa gắn với hồ sơ nhân sự - nhờ quản trị HR gắn ở Phân quyền & bảo mật")
		}
		dept := jsval.Str(x.me.Val("phong_ban"))
		if dept == "" {
			return []contracts.WorkbenchDepartment{}, nil
		}
		filter += "&" + database.Eq("ma", dept)
	}
	rows, err := s.db.Select(ctx, "hr_don_vi", database.SelectOpt{
		Select: "id,nhan", Filter: filter, Order: "id.asc", Limit: 2000, TextCols: []string{"id"},
	})
	if err != nil {
		return nil, err
	}
	out := make([]contracts.WorkbenchDepartment, 0, len(rows))
	for _, row := range rows {
		id := jsval.AsString(row.Val("id"))
		name := jsval.AsString(row.Val("nhan"))
		if id == "" || name == "" {
			continue
		}
		out = append(out, contracts.WorkbenchDepartment{ID: id, Name: name})
	}
	return out, nil
}

func workbenchHRCreatedAt(row *omap.Map) (string, error) {
	createdAt, err := time.Parse(time.RFC3339Nano, jsval.AsString(row.Val("ngay_tao")))
	if err != nil {
		return "", err
	}
	return createdAt.UTC().Format(time.RFC3339Nano), nil
}

const workbenchRequestCols = "id,loai,loai_nghi,tieu_de,tu_ngay,den_ngay,so_ngay,so_gio,ly_do,ngay_tao,cac_buoc"

var reWorkbenchRequestID = regexp.MustCompile(`^[1-9][0-9]*$`)

func workbenchRequestIDOK(id string) bool {
	if !reWorkbenchRequestID.MatchString(id) {
		return false
	}
	_, err := strconv.ParseInt(id, 10, 64)
	return err == nil
}

func workbenchRequestStatusFilter(raw string) (string, error) {
	switch raw {
	case "", "all":
		return "all", nil
	case "pending", "approved", "rejected", "unknown":
		return raw, nil
	default:
		return "", apperr.E(400, "Bộ lọc trạng thái đơn HR không hợp lệ", "INVALID_INPUT")
	}
}

func workbenchRequestKeyset(afterCreatedAt, afterID string) string {
	if afterCreatedAt == "" {
		return ""
	}
	ts := jsval.EncodeURIComponent(afterCreatedAt)
	return "&or=(ngay_tao.lt." + ts + ",and(ngay_tao.eq." + ts + ",id.lt." + jsval.EncodeURIComponent(afterID) + "))"
}

const (
	workbenchStepNameMax      = 200
	workbenchStepRoleMax      = 200
	workbenchStepUserMax      = 200
	workbenchStepNoteMax      = 2000
	workbenchRequesterNameMax = 200
)

// workbenchSafeText rejects non-text/invalid/oversized values; it returns the actual text for React text rendering,
// never HTML-escapes it.
func workbenchSafeText(s string, maxRunes int) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxRunes {
		return "", false
	}
	for _, r := range s {
		if (r < 0x20 && r != '\n' && r != '\r' && r != '\t') || r == 0x7f {
			return "", false
		}
	}
	return s, true
}

func workbenchSafeMapText(m *omap.Map, key string, maxRunes int) (string, bool) {
	v, ok := m.Get(key)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	return workbenchSafeText(s, maxRunes)
}

// workbenchSafeStepTime accepts only the legacy HR display format dd/mm/yyyy · HH:MM in Vietnam local time.
// It never converts UTC or invents missing times.
func workbenchSafeStepTime(v any) (string, bool) {
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 64 {
		return "", false
	}
	t, err := time.ParseInLocation("02/01/2006 · 15:04", s, vn)
	if err != nil || t.Format("02/01/2006 · 15:04") != s || t.Year() < 1900 {
		return "", false
	}
	return s, true
}

func workbenchRequestDetailSteps(row *omap.Map) ([]any, error) {
	steps := orArr(row.Val("cac_buoc"))
	if len(steps) == 0 {
		return nil, fmt.Errorf("đơn HR thiếu bước xử lý")
	}
	out := make([]any, 0, len(steps))
	for i, step := range steps {
		m, ok := step.(*omap.Map)
		if !ok || m == nil {
			return nil, fmt.Errorf("bước xử lý HR không hợp lệ")
		}
		state := jsval.AsString(m.Val("state"))
		switch state {
		case "done", "active", "waiting", "rejected":
		default:
			return nil, fmt.Errorf("trạng thái bước HR không hợp lệ")
		}
		item := omap.Of("order", i+1, "state", state)
		if s, ok := workbenchSafeMapText(m, "name", workbenchStepNameMax); ok {
			item.Set("assigneeName", s)
		}
		if s, ok := workbenchSafeMapText(m, "role", workbenchStepRoleMax); ok {
			item.Set("assigneeRole", s)
		}
		if state == "done" || state == "rejected" {
			if s, ok := workbenchSafeMapText(m, "by", workbenchStepUserMax); ok {
				item.Set("handledBy", s)
			}
			if s, ok := workbenchSafeStepTime(m.Val("time")); ok {
				item.Set("handledAt", s)
			}
			if s, ok := workbenchSafeMapText(m, "note", workbenchStepNoteMax); ok {
				item.Set("note", s)
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func workbenchRequestItemBase(row *omap.Map, dest any, status string, steps []any, progressState string) (*omap.Map, error) {
	createdAt, err := workbenchHRCreatedAt(row)
	if err != nil {
		return nil, err
	}
	return omap.Of(
		"id", row.Val("id"), "type", row.Val("loai"), "title", row.Val("tieu_de"),
		"from", row.Val("tu_ngay"), "to", row.Val("den_ngay"), "leaveKind", row.Val("loai_nghi"),
		"days", row.Val("so_ngay"), "hours", row.Val("so_gio"), "reason", row.Val("ly_do"),
		"status", status, "createdAt", createdAt, "destination", dest,
		"steps", steps, "progressState", progressState,
	), nil
}

func workbenchRequestItem(row *omap.Map, dest any) (*omap.Map, error) {
	status, _, statusErr := workbenchRequestStatus(row)
	steps, stepsErr := workbenchRequestSteps(row)
	progressState := "available"
	if statusErr != nil || stepsErr != nil {
		logger.Error("hr", "đơn HR có bước xử lý không hợp lệ; trả trạng thái unknown", "id="+jsval.AsString(row.Val("id")))
		status, steps, progressState = "unknown", []any{}, "unavailable"
	}
	return workbenchRequestItemBase(row, dest, status, steps, progressState)
}

func workbenchRequestDetailItem(row *omap.Map, dest any, requesterName string) (*omap.Map, error) {
	status, _, statusErr := workbenchRequestStatus(row)
	steps, stepsErr := workbenchRequestDetailSteps(row)
	progressState := "available"
	if statusErr != nil || stepsErr != nil {
		logger.Error("hr", "đơn HR có bước xử lý không hợp lệ; trả trạng thái unknown", "id="+jsval.AsString(row.Val("id")))
		status, steps, progressState = "unknown", []any{}, "unavailable"
	}
	item, err := workbenchRequestItemBase(row, dest, status, steps, progressState)
	if err != nil {
		return nil, err
	}
	if requesterName != "" {
		item.Set("requesterName", requesterName)
	}
	return item, nil
}

// workbenchRequesterName reads only the owner's full name in the current tenant; missing/invalid data stays omitted.
func (s *Service) workbenchRequesterName(ctx context.Context, empID string) (string, error) {
	rows, err := s.db.Select(ctx, "hr_nhan_vien", database.SelectOpt{
		Select: "ho_ten", Filter: database.Eq("id", empID), Limit: 1,
	})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", nil
	}
	name, ok := workbenchSafeText(jsval.AsString(rows[0].Val("ho_ten")), workbenchRequesterNameMax)
	if !ok {
		return "", nil
	}
	return name, nil
}

func (s *Service) WorkbenchRequests(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	empID, err := s.workbenchSelf(ctx, a)
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	status, err := workbenchRequestStatusFilter(q.Status)
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 25
	}
	filter := database.Eq("nhan_vien_id", empID)
	if status != "all" {
		filter += "&" + database.Eq("trang_thai_workbench", status)
	}
	filter += workbenchRequestKeyset(q.AfterCreatedAt, q.AfterID)
	rows, err := s.db.Select(ctx, "hr_don_tu", database.SelectOpt{
		Select: workbenchRequestCols, TextCols: []string{"id"}, Filter: filter, Order: "ngay_tao.desc,id.desc", Limit: limit + 1,
	})
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	result := contracts.WorkbenchReadResult{Coverage: "complete", Destination: workbenchHRPage()}
	if len(rows) > limit {
		rows, result.Coverage = rows[:limit], "truncated"
	}
	for _, row := range rows {
		item, err := workbenchRequestItem(row, workbenchHRRequestDest(row.Val("id")))
		if err != nil {
			return contracts.WorkbenchReadResult{}, err
		}
		result.Rows = append(result.Rows, item)
	}
	return result, nil
}

// WorkbenchRequestDetail: đọc đúng một đơn của hồ sơ gắn UID trong tenant; sai chủ/tenant đều 404.
func (s *Service) WorkbenchRequestDetail(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	if !workbenchRequestIDOK(id) {
		return nil, apperr.E(400, "ID đơn HR không hợp lệ", "INVALID_INPUT")
	}
	empID, err := s.workbenchSelf(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Select(ctx, "hr_don_tu", database.SelectOpt{
		Select: workbenchRequestCols, TextCols: []string{"id"},
		Filter: database.Eq("id", id) + "&" + database.Eq("nhan_vien_id", empID), Limit: 1,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperr.E(404, "Không tìm thấy đơn HR", "NOT_FOUND")
	}
	row := rows[0]
	requesterName, err := s.workbenchRequesterName(ctx, empID)
	if err != nil {
		return nil, err
	}
	return workbenchRequestDetailItem(row, workbenchHRRequestDest(row.Val("id")), requesterName)
}

func (s *Service) WorkbenchApprovals(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	x, err := s.gate(ctx, a, "attendance", "view")
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	if err := x.need("attendance", "approve"); err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	result := contracts.WorkbenchReadResult{Coverage: "complete", Destination: workbenchHRPage()}
	if x.scope == "self" {
		return result, nil
	}
	filter := []string{"cac_buoc=cs." + jsval.EncodeURIComponent(`[{"state":"active"}]`)}
	if x.me != nil {
		empID, err := s.workbenchProfileID(ctx, a)
		if err != nil {
			return contracts.WorkbenchReadResult{}, err
		}
		filter = append(filter, "nhan_vien_id=neq."+empID)
	}
	if x.scope == "dept" {
		const maxEmployees = 10000
		employees, err := s.db.Select(ctx, "hr_nhan_vien", database.SelectOpt{
			Select: "id", TextCols: []string{"id"}, Order: "id.asc", Limit: maxEmployees + 1,
			Filter: database.Eq("phong_ban", x.me.Val("phong_ban")),
		})
		if err != nil {
			return contracts.WorkbenchReadResult{}, err
		}
		if len(employees) > maxEmployees {
			employees, result.Coverage = employees[:maxEmployees], "unknown"
		}
		if len(employees) == 0 {
			return result, nil
		}
		ids := make([]string, 0, len(employees))
		for _, employee := range employees {
			ids = append(ids, jsval.AsString(employee.Val("id")))
		}
		filter = append(filter, "nhan_vien_id=in.("+strings.Join(ids, ",")+")")
	}

	// SQL đã lọc bước active. Đọc thêm một dòng để phát hiện còn mục chờ.
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Select(ctx, "hr_don_tu", database.SelectOpt{
		Select: "id,tieu_de,cac_buoc", TextCols: []string{"id"}, Filter: strings.Join(filter, "&"),
		Order: "ngay_tao.asc,id.asc", Limit: limit + 1,
	})
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	if len(rows) > limit {
		result.Coverage = "truncated"
	}
	for _, row := range rows {
		_, active, err := workbenchRequestStatus(row)
		if err != nil {
			result.Coverage = "unknown"
			continue
		}
		if !active {
			continue
		}
		if len(result.Rows) == limit {
			result.Coverage = "truncated"
			break
		}
		result.Rows = append(result.Rows, omap.Of("source", "hrApprovals", "sourceId", row.Val("id"),
			"kind", "hrRequest", "title", row.Val("tieu_de"), "status", "pending",
			"statusLabel", "Trong phạm vi xử lý", "destination", workbenchHRRequestDest(row.Val("id"))))
	}
	return result, nil
}
