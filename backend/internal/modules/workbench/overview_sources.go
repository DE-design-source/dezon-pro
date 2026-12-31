package workbench

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	overviewWorkers = 4
	overviewBudget  = 5 * time.Second
	providerBudget  = 2 * time.Second
)

var (
	taskSourceKeys     = []string{"sales", "delivery", "marketing", "it"}
	approvalSourceKeys = []string{"hrApprovals", "marketingReview", "purchasing", "qs"}
	overviewLimits     = map[string]int{
		"sales": 50, "delivery": 50, "marketing": 50, "it": 50,
		"calendar": 50, "salesAppointments": 50, "hrRequests": 10,
		"hrAttendance": 7, "hrApprovals": 20, "marketingReview": 20,
		"purchasing": 20, "qs": 20, "notifications": 10,
	}
)

type sourceRead struct {
	state, coverage string
	rows            []*omap.Map
	destination     *omap.Map
}

func (r sourceRead) dto() *omap.Map {
	switch r.state {
	case "ok":
		return omap.Of("state", "ok", "coverage", r.coverage)
	case "error":
		return omap.Of("state", "error", "code", "PROVIDER_UNAVAILABLE", "retryable", true)
	default:
		return omap.Of("state", "forbidden")
	}
}

type overviewBundle struct {
	states map[string]sourceRead
}

func (s *Service) readOverviewSources(ctx context.Context, a *actor.Actor, input contracts.WorkbenchQuery) overviewBundle {
	ctx, cancel := context.WithTimeout(ctx, overviewBudget)
	defer cancel()

	type response struct {
		key  string
		read sourceRead
	}
	out := overviewBundle{states: make(map[string]sourceRead, len(s.providers))}
	results := make(chan response, len(s.providers))
	slots := make(chan struct{}, overviewWorkers)
	pending := 0
	for _, key := range sourceKeys {
		// Lịch đã bỏ khỏi Bàn làm việc: giữ key/field rỗng cho client cũ nhưng không gọi provider.
		if key == "calendar" || key == "salesAppointments" {
			out.states[key] = sourceRead{state: "forbidden"}
			continue
		}
		if s.sourceDisabled(key) {
			out.states[key] = sourceRead{state: "forbidden"}
			continue
		}
		read := s.providers[key]
		limit := overviewLimits[key]
		if read == nil || limit == 0 {
			continue
		}
		out.states[key] = sourceRead{state: "error"}
		pending++
		go func(key string, read contracts.WorkbenchReadFunc, limit int) {
			defer func() {
				if recover() != nil {
					results <- response{key: key, read: sourceRead{state: "error"}}
				}
			}()
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				return
			}
			q := input
			q.Limit = limit
			providerCtx, stop := context.WithTimeout(ctx, providerBudget)
			defer stop()
			res, err := read(providerCtx, a, q)
			if providerCtx.Err() != nil {
				err = providerCtx.Err()
			}
			results <- response{key: key, read: normalizeRead(key, res, err, limit)}
		}(key, read, limit)
	}
	for range pending {
		select {
		case got := <-results:
			out.states[got.key] = got.read
		case <-ctx.Done():
			return out
		}
	}
	return out
}

func validSourceRow(key string, row *omap.Map) bool {
	if row == nil {
		return false
	}
	switch key {
	case "sales", "delivery", "marketing", "it":
		return jsval.AsString(row.Val("source")) == key && jsval.AsString(row.Val("sourceId")) != ""
	case "calendar", "salesAppointments":
		if jsval.AsString(row.Val("source")) != key || jsval.AsString(row.Val("sourceId")) == "" {
			return false
		}
		occ := jsval.AsString(row.Val("occurrence"))
		if occ == "" {
			occ = jsval.AsString(row.Val("startsAt"))
		}
		return occ != ""
	case "hrApprovals", "marketingReview", "purchasing", "qs":
		return jsval.AsString(row.Val("source")) == key && jsval.AsString(row.Val("sourceId")) != "" &&
			jsval.AsString(row.Val("kind")) != ""
	case "hrRequests", "notifications":
		return jsval.AsString(row.Val("id")) != ""
	case "hrAttendance":
		return jsval.AsString(row.Val("date")) != ""
	default:
		return true
	}
}

func normalizeRead(key string, res contracts.WorkbenchReadResult, err error, limit int) sourceRead {
	if err != nil {
		status, code := apperr.Status(err)
		if status == 403 || code == "HR_PROFILE_REQUIRED" {
			return sourceRead{state: "forbidden"}
		}
		return sourceRead{state: "error"}
	}
	coverage := res.Coverage
	if coverage != "complete" && coverage != "truncated" {
		coverage = "unknown"
	}
	rows := make([]*omap.Map, 0, len(res.Rows))
	hadBad := false
	for _, row := range res.Rows {
		if !validSourceRow(key, row) {
			hadBad = true
			continue
		}
		rows = append(rows, row)
	}
	if hadBad && coverage == "complete" {
		coverage = "unknown"
	}
	if len(rows) > limit {
		rows, coverage = rows[:limit], "truncated"
	}
	return sourceRead{state: "ok", coverage: coverage, rows: rows, destination: res.Destination}
}

func (b overviewBundle) rows(keys ...string) []any {
	out := []any{}
	for _, key := range keys {
		for _, row := range b.states[key].rows {
			if row != nil {
				out = append(out, row)
			}
		}
	}
	return out
}

func validPageDestination(dest *omap.Map) bool {
	if dest == nil || dest.Val("kind") != "page" {
		return false
	}
	path := jsval.AsString(dest.Val("path"))
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.ContainsAny(path, "\\\r\n") {
		return false
	}
	for _, r := range path {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return strings.TrimSpace(jsval.AsString(dest.Val("label"))) != ""
}

func (b overviewBundle) destinations() *omap.Map {
	out := omap.New()
	for _, key := range sourceKeys {
		read := b.states[key]
		if read.state != "ok" || !validPageDestination(read.destination) {
			continue
		}
		out.Set(key, read.destination)
	}
	return out
}

func sourceIndex(key string) int {
	for i, k := range sourceKeys {
		if k == key {
			return i
		}
	}
	return len(sourceKeys)
}

func compareSourceID(a, b string) int {
	ai, ea := strconv.ParseInt(a, 10, 64)
	bi, eb := strconv.ParseInt(b, 10, 64)
	if ea == nil && eb == nil {
		switch {
		case ai < bi:
			return -1
		case ai > bi:
			return 1
		}
		return 0
	}
	return strings.Compare(a, b)
}

func collectionKey(kind string, row *omap.Map) string {
	source := jsval.AsString(row.Val("source"))
	id := jsval.AsString(row.Val("sourceId"))
	switch kind {
	case "tasks":
		if source == "" || id == "" {
			return ""
		}
		return source + "\x00" + id
	case "agenda":
		if source == "" || id == "" {
			return ""
		}
		occ := jsval.AsString(row.Val("occurrence"))
		if occ == "" {
			occ = jsval.AsString(row.Val("startsAt"))
		}
		if occ == "" {
			return ""
		}
		return source + "\x00" + id + "\x00" + occ
	case "approvals":
		kind := jsval.AsString(row.Val("kind"))
		if source == "" || id == "" || kind == "" {
			return ""
		}
		return source + "\x00" + kind + "\x00" + id
	case "hrRequests", "notifications":
		id := jsval.AsString(row.Val("id"))
		if id == "" {
			return ""
		}
		return id
	case "attendance":
		date := jsval.AsString(row.Val("date"))
		if date == "" {
			return ""
		}
		return date
	default:
		return source + "\x00" + id
	}
}

// collection: gom dòng từ các nguồn ok theo thứ tự chuẩn, khử trùng theo định danh và sắp xếp ổn định.
func (b overviewBundle) collection(kind string, keys ...string) []any {
	seen := map[string]struct{}{}
	rows := make([]*omap.Map, 0)
	for _, key := range keys {
		if b.states[key].state != "ok" {
			continue
		}
		for _, row := range b.states[key].rows {
			if row == nil {
				continue
			}
			k := collectionKey(kind, row)
			if k == "" {
				continue
			}
			if _, dup := seen[k]; dup {
				continue
			}
			seen[k] = struct{}{}
			rows = append(rows, row)
		}
	}
	switch kind {
	case "tasks":
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			da, db := jsval.AsString(a.Val("dueDate")), jsval.AsString(b.Val("dueDate"))
			if (da == "") != (db == "") {
				return db == ""
			}
			if da != db {
				return da < db
			}
			sa, sb := sourceIndex(jsval.AsString(a.Val("source"))), sourceIndex(jsval.AsString(b.Val("source")))
			if sa != sb {
				return sa < sb
			}
			return compareSourceID(jsval.AsString(a.Val("sourceId")), jsval.AsString(b.Val("sourceId"))) < 0
		})
	case "agenda":
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			ta, tb := jsval.AsString(a.Val("startsAt")), jsval.AsString(b.Val("startsAt"))
			if ta == "" {
				ta = jsval.AsString(a.Val("occurrence"))
			}
			if tb == "" {
				tb = jsval.AsString(b.Val("occurrence"))
			}
			if ta != tb {
				return ta < tb
			}
			sa, sb := sourceIndex(jsval.AsString(a.Val("source"))), sourceIndex(jsval.AsString(b.Val("source")))
			if sa != sb {
				return sa < sb
			}
			if c := compareSourceID(jsval.AsString(a.Val("sourceId")), jsval.AsString(b.Val("sourceId"))); c != 0 {
				return c < 0
			}
			return jsval.AsString(a.Val("occurrence")) < jsval.AsString(b.Val("occurrence"))
		})
	case "attendance":
		sort.SliceStable(rows, func(i, j int) bool {
			return jsval.AsString(rows[i].Val("date")) < jsval.AsString(rows[j].Val("date"))
		})
	}
	out := make([]any, len(rows))
	for i, row := range rows {
		out[i] = row
	}
	return out
}

func (b overviewBundle) countShown(keys []string, distinct func(*omap.Map) string) any {
	seen := map[string]struct{}{}
	anyOK, complete := false, true
	for _, source := range keys {
		read := b.states[source]
		switch read.state {
		case "ok":
			anyOK = true
			complete = complete && read.coverage == "complete"
			for _, row := range read.rows {
				if row == nil {
					continue
				}
				if id := distinct(row); id != "" {
					seen[source+"\x00"+id] = struct{}{}
				}
			}
		case "error":
			complete = false
		}
	}
	if len(seen) > 0 || (anyOK && complete) {
		return len(seen)
	}
	return nil
}

func (b overviewBundle) summary(today string) *omap.Map {
	assigned := b.countShown(taskSourceKeys, func(row *omap.Map) string {
		if row.Val("relation") == "assigned" {
			return jsval.AsString(row.Val("sourceId"))
		}
		return ""
	})
	overdue := b.countShown(taskSourceKeys, func(row *omap.Map) string {
		due := jsval.AsString(row.Val("dueDate"))
		if _, ok := parseDateOnly(due); ok && due < today && row.Val("done") == false {
			return jsval.AsString(row.Val("sourceId"))
		}
		return ""
	})
	invites := b.countShown([]string{"calendar"}, func(row *omap.Map) string {
		if row.Val("response") == "pending" && row.Val("canRespond") == true {
			return jsval.AsString(row.Val("sourceId"))
		}
		return ""
	})
	approvals := b.countShown(approvalSourceKeys, func(row *omap.Map) string {
		return jsval.AsString(row.Val("kind")) + "\x00" + jsval.AsString(row.Val("sourceId"))
	})
	return omap.Of("assignedShown", assigned, "overdueShown", overdue,
		"invitationsShown", invites, "approvalsShown", approvals)
}
