package workbench

import (
	"context"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	reUUIDv4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	reUUID   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	reHMM    = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

func optStrFrom(m *omap.Map, key string, max int) (string, error) {
	v, ok := m.Get(key)
	if !ok || jsval.IsNullish(v) {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", invalidInput(key + " phải là chuỗi")
	}
	s = jsval.Trim(s)
	if utf8.RuneCountInString(s) > max {
		return "", invalidInput(key + " quá dài")
	}
	return s, nil
}

func parseHRCreateBody(body *omap.Map) (contracts.WorkbenchHRRequestInput, error) {
	var in contracts.WorkbenchHRRequestInput
	if body == nil {
		return in, invalidInput("Thân yêu cầu phải là object")
	}
	tv, ok := body.Get("type")
	if !ok {
		return in, invalidInput("Thiếu type")
	}
	kind, ok := tv.(string)
	if !ok {
		return in, invalidInput("Loại đơn không hợp lệ")
	}
	kind = strings.TrimSpace(kind)
	var allowed []string
	switch kind {
	case "leave":
		allowed = []string{"type", "idempotencyKey", "from", "to", "leaveKind", "days", "reason", "steps"}
	case "late":
		allowed = []string{"type", "idempotencyKey", "from", "reason", "kind", "time", "steps"}
	case "ot":
		allowed = []string{"type", "idempotencyKey", "from", "hours", "reason", "start", "end", "project", "steps"}
	default:
		return in, invalidInput("Loại đơn không hợp lệ")
	}
	if err := rejectUnknownKeys(body, allowed...); err != nil {
		return in, err
	}

	kv, ok := body.Get("idempotencyKey")
	if !ok {
		return in, apperr.E(400, "Thiếu idempotencyKey", "IDEMPOTENCY_KEY_REQUIRED")
	}
	key, ok := kv.(string)
	if !ok {
		return in, invalidInput("idempotencyKey phải là UUID v4")
	}
	key = strings.ToLower(strings.TrimSpace(key))
	if key == "" {
		return in, apperr.E(400, "Thiếu idempotencyKey", "IDEMPOTENCY_KEY_REQUIRED")
	}
	if !reUUIDv4.MatchString(key) {
		return in, invalidInput("idempotencyKey phải là UUID v4")
	}

	fv, ok := body.Get("from")
	if !ok {
		return in, invalidInput("Thiếu from")
	}
	from, ok := fv.(string)
	if !ok {
		return in, invalidInput("from phải là ngày hợp lệ YYYY-MM-DD")
	}
	from = strings.TrimSpace(from)
	if _, ok := parseDateOnly(from); !ok {
		return in, invalidInput("from phải là ngày hợp lệ YYYY-MM-DD")
	}
	in = contracts.WorkbenchHRRequestInput{Type: kind, From: from, To: from, IdempotencyKey: key}

	if rv, ok := body.Get("reason"); ok {
		rs, ok := rv.(string)
		if !ok {
			return in, invalidInput("reason phải là chuỗi")
		}
		if utf8.RuneCountInString(rs) > 2000 {
			return in, invalidInput("reason tối đa 2000 ký tự")
		}
		in.Reason = jsval.Trim(rs)
	}

	optStr := func(key string, max int) (string, error) {
		v, ok := body.Get(key)
		if !ok || jsval.IsNullish(v) {
			return "", nil
		}
		s, ok := v.(string)
		if !ok {
			return "", invalidInput(key + " phải là chuỗi")
		}
		s = jsval.Trim(s)
		if utf8.RuneCountInString(s) > max {
			return "", invalidInput(key + " quá dài")
		}
		return s, nil
	}

	switch kind {
	case "leave":
		tv, ok := body.Get("to")
		if ok {
			ts, ok := tv.(string)
			if !ok {
				return in, invalidInput("to phải là ngày hợp lệ YYYY-MM-DD")
			}
			ts = strings.TrimSpace(ts)
			if _, ok := parseDateOnly(ts); !ok {
				return in, invalidInput("to phải là ngày hợp lệ YYYY-MM-DD")
			}
			if ts < from {
				return in, invalidInput("to phải lớn hơn hoặc bằng from")
			}
			in.To = ts
		}
		lv, ok := body.Get("leaveKind")
		if !ok {
			return in, invalidInput("Thiếu leaveKind")
		}
		lk, ok := lv.(string)
		if !ok {
			return in, invalidInput("Loại nghỉ không hợp lệ")
		}
		lk = strings.TrimSpace(lk)
		if lk != "annual" && lk != "sick" && lk != "unpaid" && lk != "other" {
			return in, invalidInput("Loại nghỉ không hợp lệ")
		}
		in.LeaveKind = lk

		dv, ok := body.Get("days")
		if !ok || !jsval.IsNumber(dv) {
			return in, invalidInput("days phải là số")
		}
		d := jsval.ToNumber(dv)
		if math.IsNaN(d) || math.IsInf(d, 0) || d <= 0 || d > 366 || d*2 != math.Trunc(d*2) {
			return in, invalidInput("Số ngày nghỉ phải > 0, bước 0,5 ngày")
		}
		in.Days = &d
	case "late":
		lk, e := optStr("kind", 20)
		if e != nil {
			return in, e
		}
		if lk != "" && lk != "late" && lk != "early" {
			return in, invalidInput("kind phải là late hoặc early")
		}
		in.LateKind = lk
		tm, e := optStr("time", 5)
		if e != nil {
			return in, e
		}
		if tm != "" && !reHMM.MatchString(tm) {
			return in, invalidInput("time phải là giờ HH:MM")
		}
		in.Time = tm
	case "ot":
		hv, ok := body.Get("hours")
		if !ok || !jsval.IsNumber(hv) {
			return in, invalidInput("hours phải là số")
		}
		h := jsval.ToNumber(hv)
		if math.IsNaN(h) || math.IsInf(h, 0) || h <= 0 || h > 24 {
			return in, invalidInput("Số giờ OT phải từ 0 đến 24")
		}
		in.Hours = &h
		st, e := optStr("start", 5)
		if e != nil {
			return in, e
		}
		en, e := optStr("end", 5)
		if e != nil {
			return in, e
		}
		if (st == "") != (en == "") {
			return in, invalidInput("Cần nhập đủ start và end")
		}
		if st != "" && (!reHMM.MatchString(st) || !reHMM.MatchString(en)) {
			return in, invalidInput("start/end phải là giờ HH:MM")
		}
		if st != "" && en <= st {
			return in, invalidInput("end phải sau start")
		}
		in.Start, in.End = st, en
		pr, e := optStr("project", 300)
		if e != nil {
			return in, e
		}
		in.Project = pr
	}

	if sv, ok := body.Get("steps"); ok {
		arr, ok := sv.([]any)
		if !ok || len(arr) < 1 || len(arr) > 10 {
			return in, invalidInput("steps phải là mảng 1..10 bước")
		}
		steps := make([]contracts.WorkbenchHRStep, 0, len(arr))
		for _, raw := range arr {
			m, ok := raw.(*omap.Map)
			if !ok {
				return in, invalidInput("Bước duyệt không hợp lệ")
			}
			for _, k := range m.Keys() {
				if k != "label" && k != "approverIds" {
					return in, invalidInput("Trường không hợp lệ trong bước duyệt: " + k)
				}
			}
			label, e := optStrFrom(m, "label", 100)
			if e != nil || label == "" {
				return in, invalidInput("Nhãn bước bắt buộc, tối đa 100 ký tự")
			}
			idsRaw, ok := m.Val("approverIds").([]any)
			if !ok || len(idsRaw) < 1 || len(idsRaw) > 50 {
				return in, invalidInput("Mỗi bước phải có 1..50 người duyệt")
			}
			seen := map[string]bool{}
			ids := make([]string, 0, len(idsRaw))
			for _, idv := range idsRaw {
				s, ok := idv.(string)
				if !ok {
					return in, invalidInput("UUID người duyệt không hợp lệ")
				}
				s = strings.ToLower(strings.TrimSpace(s))
				if !reUUID.MatchString(s) {
					return in, invalidInput("UUID người duyệt không hợp lệ")
				}
				if seen[s] {
					return in, invalidInput("Người duyệt bị trùng trong một bước")
				}
				seen[s] = true
				ids = append(ids, s)
			}
			steps = append(steps, contracts.WorkbenchHRStep{Label: label, ApproverIDs: ids})
		}
		in.Steps = steps
	}
	return in, nil
}

func (s *Service) CreateHRRequest(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if _, err := s.guard(ctx, a, ""); err != nil {
		return nil, err
	}
	if s.sourceDisabled(hrCursorKind) {
		return nil, errSourceDisabled("Đơn HR")
	}
	if s.hrWriter == nil {
		return nil, apperr.E(403, "Chưa thể tạo đơn HR tại Bàn làm việc", "FORBIDDEN")
	}
	in, err := parseHRCreateBody(body)
	if err != nil {
		return nil, err
	}
	out, err := s.hrWriter.WorkbenchCreateRequest(ctx, a, in)
	if err != nil {
		if isAppErr(err) {
			status, code := apperr.Status(err)
			switch status {
			case 401:
				return nil, apperr.E(401, apperr.Message(err), "NOAUTH")
			case 403:
				return nil, apperr.E(403, apperr.Message(err), "FORBIDDEN")
			case 400:
				if code == "" {
					return nil, apperr.E(400, apperr.Message(err), "INVALID_INPUT")
				}
			}
			return nil, err
		}
		return nil, s.fail(err)
	}
	if out == nil {
		return nil, s.fail(apperr.New("workbench: HR không trả đơn vừa tạo"))
	}
	return out, nil
}

func (s *Service) hrRequestCreateAllowed(ctx context.Context, a *actor.Actor) bool {
	if s.sourceDisabled(hrCursorKind) || s.hrWriter == nil {
		return false
	}
	ok, err := s.hrWriter.WorkbenchCanCreateRequest(ctx, a)
	return err == nil && ok
}
