package requests

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	cursorKindMine  = "requests-mine"
	cursorKindInbox = "requests-inbox"
	defaultLimit    = 25
	maxLimit        = 100
)

var rePositiveDec = regexp.MustCompile(`^[1-9][0-9]*$`)

func parseLimit(raw string) (int, error) {
	if raw == "" {
		return defaultLimit, nil
	}
	if !rePositiveDec.MatchString(raw) {
		return 0, badInput("limit phải từ 1 đến 100")
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxLimit {
		return 0, badInput("limit phải từ 1 đến 100")
	}
	return n, nil
}

func parseStatus(raw string) (string, error) {
	if raw == "" {
		return "all", nil
	}
	switch raw {
	case "all", "pending", "approved", "rejected":
		return raw, nil
	default:
		return "", badInput("status phải là all, pending, approved hoặc rejected")
	}
}

func parseID(raw string) (string, error) {
	if !rePositiveDec.MatchString(raw) {
		return "", badInput("id phải là số nguyên dương")
	}
	if _, err := strconv.ParseInt(raw, 10, 64); err != nil {
		return "", badInput("id phải là số nguyên dương")
	}
	return raw, nil
}

func cursorTS(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", errors.New("requests: thiếu thời điểm tạo hợp lệ")
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", errors.New("requests: thời điểm tạo không hợp lệ")
	}
	return t.UTC().Format(time.RFC3339Nano), nil
}

func (s *Service) ListMine(ctx context.Context, a *actor.Actor, statusRaw, limitRaw, cursorRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	status, err := parseStatus(statusRaw)
	if err != nil {
		return nil, err
	}
	limit, err := parseLimit(limitRaw)
	if err != nil {
		return nil, err
	}
	var after *requestCursorPos
	if cursorRaw != "" {
		pos, e := s.decodeCursor(cursorRaw, cursorKindMine, sc.company, sc.user, status)
		if e != nil {
			return nil, e
		}
		after = &pos
	}
	rows, err := s.repo.ListMine(ctx, sc.company, sc.user, status, limit+1, after)
	if err != nil {
		return nil, s.fail(err)
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]any, 0, len(rows))
	for _, row := range rows {
		view, e := s.buildView(ctx, a, row)
		if e != nil {
			return nil, s.fail(e)
		}
		items = append(items, view)
	}
	var next any
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		ts, e := cursorTS(last.Val("ngay_tao"))
		if e != nil {
			return nil, s.fail(e)
		}
		next = s.encodeCursor(requestCursorPos{CreatedAt: ts, ID: jsval.Str(last.Val("id"))}, cursorKindMine, sc.company, sc.user, status)
	}
	return omap.Of("items", items, "nextCursor", next), nil
}

func (s *Service) ListInbox(ctx context.Context, a *actor.Actor, limitRaw, cursorRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	limit, err := parseLimit(limitRaw)
	if err != nil {
		return nil, err
	}
	var after *requestCursorPos
	if cursorRaw != "" {
		pos, e := s.decodeCursor(cursorRaw, cursorKindInbox, sc.company, sc.user, "")
		if e != nil {
			return nil, e
		}
		after = &pos
	}
	steps, err := s.repo.FindInboxSteps(ctx, sc.user, limit+1, after)
	if err != nil {
		return nil, s.fail(err)
	}
	hasMore := len(steps) > limit
	if hasMore {
		steps = steps[:limit]
	}
	ids := make([]string, 0, len(steps))
	for _, st := range steps {
		if id := jsval.Str(st.Val("don_id")); id != "" {
			ids = append(ids, id)
		}
	}
	subs, err := s.repo.FindSubmissionsByIDs(ctx, ids)
	if err != nil {
		return nil, s.fail(err)
	}
	byID := make(map[string]*omap.Map, len(subs))
	for _, sub := range subs {
		byID[jsval.Str(sub.Val("id"))] = sub
	}
	items := make([]any, 0, len(steps))
	var lastStep *omap.Map
	for _, st := range steps {
		sub := byID[jsval.Str(st.Val("don_id"))]
		if sub == nil {
			continue
		}
		view, e := s.buildView(ctx, a, sub)
		if e != nil {
			return nil, s.fail(e)
		}
		items = append(items, view)
		lastStep = st
	}
	var next any
	if hasMore && lastStep != nil {
		ts, e := cursorTS(lastStep.Val("ngay_tao_don"))
		if e != nil {
			return nil, s.fail(e)
		}
		next = s.encodeCursor(requestCursorPos{CreatedAt: ts, ID: jsval.Str(lastStep.Val("don_id"))}, cursorKindInbox, sc.company, sc.user, "")
	}
	return omap.Of("items", items, "nextCursor", next), nil
}

func (s *Service) canViewRequest(ctx context.Context, a *actor.Actor, sub *omap.Map) (bool, error) {
	uid := jsval.Str(a.UID)
	if jsval.Str(sub.Val("nguoi_gui")) == uid {
		return true, nil
	}
	if a.IsAdmin() {
		ok, err := s.can(ctx, a, "edit")
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	steps, err := s.repo.ListSteps(ctx, jsval.Str(sub.Val("id")))
	if err != nil {
		return false, err
	}
	for _, st := range steps {
		if approverHas(st.Val("nguoi_duyet"), uid) {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) Get(ctx context.Context, a *actor.Actor, idRaw string) (*omap.Map, error) {
	if _, err := s.guard(ctx, a, ""); err != nil {
		return nil, err
	}
	id, err := parseID(idRaw)
	if err != nil {
		return nil, err
	}
	sub, err := s.repo.FindSubmission(ctx, id, false)
	if err != nil {
		return nil, s.fail(err)
	}
	if sub == nil {
		return nil, notFound()
	}
	ok, err := s.canViewRequest(ctx, a, sub)
	if err != nil {
		return nil, s.fail(err)
	}
	if !ok {
		return nil, notFound()
	}
	view, err := s.buildView(ctx, a, sub)
	if err != nil {
		return nil, s.fail(err)
	}
	return view, nil
}
