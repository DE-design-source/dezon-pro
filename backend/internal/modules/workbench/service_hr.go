package workbench

import (
	"context"
	"errors"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const hrCursorKind = "hrRequests"

func normalizeHRStatus(raw string) (string, error) {
	switch raw {
	case "all", "pending", "approved", "rejected", "unknown":
		return raw, nil
	default:
		return "", invalidInput("status phải là all, pending, approved, rejected hoặc unknown")
	}
}

func hrCursorFilter(status string) string {
	if status == "all" {
		return ""
	}
	return status
}

// ListHRRequests giữ chữ ký cũ (tương đương status=all, cursor cũ vẫn hợp lệ).
func (s *Service) ListHRRequests(ctx context.Context, a *actor.Actor, limitRaw, cursorRaw string) (*omap.Map, error) {
	return s.ListHRRequestsFiltered(ctx, a, "all", limitRaw, cursorRaw)
}

func (s *Service) ListHRRequestsFiltered(ctx context.Context, a *actor.Actor, statusRaw, limitRaw, cursorRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	if s.sourceDisabled(hrCursorKind) {
		return nil, errSourceDisabled("Đơn HR")
	}
	status, err := normalizeHRStatus(statusRaw)
	if err != nil {
		return nil, err
	}
	limit, err := parseLimitRaw(limitRaw)
	if err != nil {
		return nil, err
	}
	cursorFilter := hrCursorFilter(status)
	q := contracts.WorkbenchQuery{Limit: limit, Status: status}
	if cursorRaw != "" {
		after, err := s.decodeCursor(cursorRaw, hrCursorKind, sc.company, sc.user, cursorFilter)
		if err != nil {
			return nil, err
		}
		q.AfterCreatedAt, q.AfterID = after.CreatedAt, after.ID
	}
	read := s.providers[hrCursorKind]
	if read == nil {
		return nil, apperr.E(403, "Chưa thể đọc đơn HR tại Bàn làm việc", "FORBIDDEN")
	}
	page, err := read(ctx, a, q)
	if err != nil {
		if status, _ := apperr.Status(err); status == 403 {
			return nil, apperr.E(403, apperr.Message(err), "FORBIDDEN")
		}
		return nil, s.fail(err)
	}
	rows := page.Rows
	coverage := page.Coverage
	if len(rows) > limit {
		rows, coverage = rows[:limit], "truncated"
	}
	items := make([]any, len(rows))
	for i, row := range rows {
		items[i] = row
	}
	var next any
	if coverage == "truncated" && len(rows) > 0 {
		last := rows[len(rows)-1]
		pos := cursorPos{CreatedAt: jsval.AsString(last.Val("createdAt")), ID: jsval.AsString(last.Val("id"))}
		if _, ok := parseTimestamp(last.Val("createdAt")); !ok || !rePositiveID.MatchString(pos.ID) {
			return nil, s.fail(errors.New("workbench: dòng HR thiếu vị trí phân trang hợp lệ"))
		}
		next = s.encodeCursor(pos, hrCursorKind, sc.company, sc.user, cursorFilter)
	}
	return omap.Of("items", items, "nextCursor", next), nil
}

func (s *Service) GetHRRequest(ctx context.Context, a *actor.Actor, idRaw string) (*omap.Map, error) {
	if _, err := s.guard(ctx, a, ""); err != nil {
		return nil, err
	}
	if s.sourceDisabled(hrCursorKind) {
		return nil, errSourceDisabled("Đơn HR")
	}
	id, err := parseID(idRaw)
	if err != nil {
		return nil, err
	}
	if s.hrRequests == nil {
		return nil, apperr.E(403, "Chưa thể đọc đơn HR tại Bàn làm việc", "FORBIDDEN")
	}
	row, err := s.hrRequests.WorkbenchRequestDetail(ctx, a, id)
	if err != nil {
		if status, _ := apperr.Status(err); status == 403 {
			return nil, apperr.E(403, apperr.Message(err), "FORBIDDEN")
		}
		if status, _ := apperr.Status(err); status == 404 {
			return nil, apperr.E(404, "Không tìm thấy đơn HR", "NOT_FOUND")
		}
		return nil, s.fail(err)
	}
	return row, nil
}
