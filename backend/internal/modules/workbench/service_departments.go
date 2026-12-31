package workbench

import (
	"context"
	"strconv"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ListDepartments: danh sách phòng ban tối thiểu cho việc cá nhân. Quyền/phạm vi do
// nguồn HR quyết định; Workbench chỉ chuyển tiếp actor và không tin quyền từ client.
func (s *Service) ListDepartments(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if _, err := s.guard(ctx, a, ""); err != nil {
		return nil, err
	}
	items, err := s.departmentList(ctx, a)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(items))
	for _, d := range items {
		id := strings.TrimSpace(d.ID)
		name := strings.TrimSpace(d.Name)
		if id == "" || name == "" {
			continue
		}
		out = append(out, omap.Of("id", id, "name", name))
	}
	return omap.Of("items", out), nil
}

func (s *Service) departmentList(ctx context.Context, a *actor.Actor) ([]contracts.WorkbenchDepartment, error) {
	if s.departments == nil {
		return nil, apperr.E(403, "Chưa thể đọc phòng ban tại Bàn làm việc", "FORBIDDEN")
	}
	list, err := s.departments.WorkbenchDepartments(ctx, a)
	if err != nil {
		if isAppErr(err) {
			status, code := apperr.Status(err)
			switch status {
			case 401:
				return nil, apperr.E(401, apperr.Message(err), "NOAUTH")
			case 403:
				return nil, apperr.E(403, apperr.Message(err), "FORBIDDEN")
			}
			if code != "" {
				return nil, err
			}
		}
		return nil, s.fail(err)
	}
	return list, nil
}

func canonicalDepartmentID(raw int64) string { return strconv.FormatInt(raw, 10) }

func departmentIDFromRow(row *omap.Map) string {
	if row == nil {
		return ""
	}
	v := row.Val("phong_ban_id")
	if v == nil || jsval.IsNullish(v) {
		return ""
	}
	return strings.TrimSpace(idString(v))
}

func parseDepartmentIDValue(v any) (*int64, error) {
	if v == nil {
		return nil, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, invalidInput("departmentId phải là chuỗi ID hoặc null")
	}
	s = strings.TrimSpace(s)
	if !rePositiveID.MatchString(s) {
		return nil, invalidInput("departmentId phải là chuỗi ID hợp lệ")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return nil, invalidInput("departmentId phải là chuỗi ID hợp lệ")
	}
	return &n, nil
}

// departmentsForRows chỉ gọi nguồn HR khi thực sự có ít nhất một việc gắn phòng ban.
// Lỗi/không có quyền trả map rỗng: việc cũ vẫn đọc được và không lộ tên phòng ban.
func (s *Service) departmentsForRows(ctx context.Context, a *actor.Actor, rows []*omap.Map) map[string]contracts.WorkbenchDepartment {
	need := false
	for _, row := range rows {
		if departmentIDFromRow(row) != "" {
			need = true
			break
		}
	}
	if !need || s.departments == nil {
		return nil
	}
	list, err := s.departments.WorkbenchDepartments(ctx, a)
	if err != nil {
		return nil
	}
	out := make(map[string]contracts.WorkbenchDepartment, len(list))
	for _, d := range list {
		id := strings.TrimSpace(d.ID)
		name := strings.TrimSpace(d.Name)
		if id != "" && name != "" {
			out[id] = contracts.WorkbenchDepartment{ID: id, Name: name}
		}
	}
	return out
}

func (s *Service) lookupDepartment(ctx context.Context, a *actor.Actor, id int64) (contracts.WorkbenchDepartment, error) {
	items, err := s.departmentList(ctx, a)
	if err != nil {
		return contracts.WorkbenchDepartment{}, err
	}
	want := canonicalDepartmentID(id)
	for _, d := range items {
		if strings.TrimSpace(d.ID) == want && strings.TrimSpace(d.Name) != "" {
			return contracts.WorkbenchDepartment{ID: want, Name: strings.TrimSpace(d.Name)}, nil
		}
	}
	return contracts.WorkbenchDepartment{}, invalidInput("Phòng ban không hợp lệ")
}
