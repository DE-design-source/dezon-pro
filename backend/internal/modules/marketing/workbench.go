package marketing

import (
	"context"
	"sort"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func workbenchPage() *omap.Map {
	return omap.Of("kind", "page", "path", "/marketing", "label", "Mở Marketing")
}

func workbenchTaskDestination(id any) *omap.Map {
	sid := jsval.Str(id)
	if !reID.MatchString(sid) {
		return nil
	}
	return omap.Of("kind", "record", "path", "/marketing?task="+sid, "label", "Mở việc Marketing")
}

func cmpIDString(x, y string) int {
	if len(x) != len(y) {
		if len(x) < len(y) {
			return -1
		}
		return 1
	}
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	}
	return 0
}

// workbenchRows: việc Marketing của doer/content theo UID (lọc tại nguồn), hoặc hàng chờ duyệt cho Head.
// Không lấy danh sách công ty có cap 2000 rồi lọc; không cần bản nộp cho hàng chờ duyệt.
func (s *Service) workbenchRows(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery, review bool) (contracts.WorkbenchReadResult, error) {
	out := contracts.WorkbenchReadResult{Coverage: "complete", Destination: workbenchPage()}
	if err := s.allowView(ctx, a); err != nil {
		return out, err
	}
	if err := needCompany(ctx, a); err != nil {
		return out, err
	}
	if !validDay(q.From) || !validDay(q.To) || q.To < q.From {
		return out, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	if s.db == nil {
		return out, apperr.New("Nguồn Marketing chưa sẵn sàng")
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	label := func(st string) string {
		if name := statusNames[st]; name != "" {
			return name
		}
		return st
	}

	if review {
		head, err := s.isHead(ctx, a)
		if err != nil {
			return out, err
		}
		if !head {
			return out, apperr.Forbidden("Tài khoản không có quyền duyệt Marketing")
		}
		rows, err := s.db.Select(ctx, tblTask, database.SelectOpt{
			Select: taskCols, Filter: liveOnly + "&trang_thai=eq.review", Order: "ngay_tao.asc,id.asc",
			Limit: limit + 1, TextCols: []string{"id"},
		})
		if err != nil {
			return out, err
		}
		if len(rows) > limit {
			rows, out.Coverage = rows[:limit], "truncated"
		}
		for _, r := range rows {
			st := jsval.Str(r.Val("trang_thai"))
			out.Rows = append(out.Rows, omap.Of(
				"source", "marketingReview", "kind", "marketingTask", "sourceId", jsval.Str(r.Val("id")),
				"title", jsval.Str(r.Val("tieu_de")), "status", st, "statusLabel", label(st),
				"destination", workbenchTaskDestination(r.Val("id")),
			))
		}
		return out, nil
	}

	members, err := s.db.Select(ctx, tblMember, database.SelectOpt{
		Select: "cong_viec_id", Filter: database.Eq("tai_khoan_id", jsval.Str(a.UID)) + "&vai_tro=in.(doer,content)",
		TextCols: []string{"cong_viec_id"},
	})
	if err != nil {
		return out, err
	}
	ids := make([]any, 0, len(members))
	seen := map[string]bool{}
	for _, m := range members {
		id := jsval.Str(m.Val("cong_viec_id"))
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	var rows []*omap.Map
	for len(ids) > 0 {
		n := len(ids)
		if n > 200 {
			n = 200
		}
		part, err := s.db.Select(ctx, tblTask, database.SelectOpt{
			Select:   taskCols,
			Filter:   liveOnly + "&trang_thai=neq.approved&trang_thai=neq.posted&han=lte." + q.To + "&" + inIDs("id", ids[:n]),
			TextCols: []string{"id"},
		})
		if err != nil {
			return out, err
		}
		rows = append(rows, part...)
		ids = ids[n:]
	}
	sort.SliceStable(rows, func(i, j int) bool {
		x, y := jsval.Str(rows[i].Val("han")), jsval.Str(rows[j].Val("han"))
		if x != y {
			return x < y
		}
		return cmpIDString(jsval.Str(rows[i].Val("id")), jsval.Str(rows[j].Val("id"))) < 0
	})
	for _, r := range rows {
		st := jsval.Str(r.Val("trang_thai"))
		if st == "approved" || st == "posted" {
			continue
		}
		due := jsval.Str(r.Val("han"))
		if due == "" || due > q.To {
			continue
		}
		if len(out.Rows) >= limit {
			out.Coverage = "truncated"
			break
		}
		var date any = due
		if due == "" {
			date = nil
		}
		out.Rows = append(out.Rows, omap.Of(
			"source", "marketing", "sourceId", jsval.Str(r.Val("id")),
			"title", jsval.Str(r.Val("tieu_de")), "status", st, "statusLabel", label(st),
			"destination", workbenchTaskDestination(r.Val("id")),
			"relation", "assigned", "dueDate", date, "done", false, "canComplete", false,
		))
	}
	return out, nil
}

func (s *Service) WorkbenchTasks(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	return s.workbenchRows(ctx, a, q, false)
}

func (s *Service) WorkbenchReview(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	return s.workbenchRows(ctx, a, q, true)
}
