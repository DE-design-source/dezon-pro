package sales

import (
	"context"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// H1/N62: bước tiếp theo bắt buộc khi ghi nhận chăm sóc / hoàn thành task trên khách đang hoạt động.
// Khách ở giai đoạn kết thúc + log hệ thống tự sinh được miễn; vẫn giữ 2 cột cũ next_follow_up_date / next_note để tương thích.

var terminalStages = set("khong-tham-gia", "truot-thau", "spam")

var stageLabels = map[string]string{
	"tiep-can": "Tiếp cận", "giao-ns": "NV KD phụ trách", "tu-van": "Tư vấn (Concept)", "bao-gia": "Báo giá TK",
	"dam-phan": "Đàm phán", "chot-hd": "Chốt hợp đồng", "bao-gia-thi-cong": "Báo giá TC", "thiet-ke": "Dự án (TK)",
	"thi-cong": "Dự án (TC)", "khong-tham-gia": "Không tham gia", "truot-thau": "Đã trượt thầu", "spam": "Spam",
}

func nextStepRequired(stage string) bool {
	return !terminalStages[jsval.Trim(stage)]
}

// isAutoLogActivity: log / ghi chú hệ thống tự sinh -> miễn bắt buộc bước tiếp theo. Gồm log hệ thống (isSystemActivity)
// và ghi chú "Yêu cầu nhân sự KD phụ trách" (confirmStaffReq) / "Khách liên hệ lại" (gộp khách trùng ở giao diện).
func isAutoLogActivity(kind, title, by string) bool {
	if jsval.Trim(by) == "Hệ thống" {
		return true
	}
	t := jsval.Trim(title)
	if jsval.Str(kind) != "note" {
		return false
	}
	return strings.HasPrefix(t, "Phân công") || strings.HasPrefix(t, "Chuyển giai đoạn") ||
		strings.HasPrefix(t, "Yêu cầu nhân sự KD phụ trách") || strings.HasPrefix(t, "Khách liên hệ lại")
}

func isAutoLogRow(r *omap.Map) bool {
	if r == nil {
		return true
	}
	return isAutoLogActivity(jsval.Str(r.Val("loai")), jsval.Str(r.Val("tieu_de")), jsval.Str(r.Val("nguoi_viet")))
}

// nextStepInput: bước tiếp theo sau khi chuẩn hoá + kiểm. Date/Note là 2 cột cũ (next_follow_up_date / next_note) ghi song song.
type nextStepInput struct {
	Step string
	Due  *time.Time
	Date string
	Note string
}

func (n nextStepInput) dateAny() any {
	if n.Date == "" {
		return nil
	}
	return n.Date
}

func (n nextStepInput) dueAny() any {
	if n.Due == nil {
		return nil
	}
	return *n.Due
}

// parseDueAt: ISO 8601 (RFC3339 kèm múi giờ) hoặc yyyy-mm-ddTHH:mm / yyyy-mm-dd HH:mm hiểu là giờ Việt Nam.
func parseDueAt(raw string) (time.Time, bool) {
	s := jsval.Trim(raw)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02 15:04:05"} {
		if t, err := time.ParseInLocation(layout, s, vn); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// parseTimeAny: giá trị timestamptz từ database (chuỗi ISO) hoặc time.Time trong test.
func parseTimeAny(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, !x.IsZero()
	case *time.Time:
		return *x, x != nil && !x.IsZero()
	case string:
		return parseDueAt(x)
	}
	return time.Time{}, false
}

func dateOnly(v any) string {
	switch x := v.(type) {
	case time.Time:
		return x.In(vn).Format("2006-01-02")
	case *time.Time:
		if x == nil {
			return ""
		}
		return x.In(vn).Format("2006-01-02")
	case string:
		s := jsval.Trim(x)
		if len(s) >= 10 && isoDate.MatchString(s[:10]) {
			return s[:10]
		}
	}
	return ""
}

// readNextStep: đọc nextStep/nextDueAt (mới) + next/nextNote (cũ) từ body; kiểm theo giai đoạn khách và cờ log tự sinh.
func (s *Service) readNextStep(body *omap.Map, stage string, autoLog bool) (nextStepInput, error) {
	var out nextStepInput
	legacyNext := str(body, "next")
	if legacyNext != "" && !isoDate.MatchString(legacyNext) {
		return out, apperr.BadRequest("Ngày hẹn không hợp lệ")
	}
	step := str(body, "nextStep")
	legacyNote := str(body, "nextNote")
	if step == "" {
		step = legacyNote // client cũ: "Việc cần làm" chính là bước tiếp theo
	}
	if n := len([]rune(step)); n > 200 {
		return out, apperr.BadRequest("Bước tiếp theo tối đa 200 ký tự")
	}
	var due *time.Time
	if raw := str(body, "nextDueAt"); raw != "" {
		t, ok := parseDueAt(raw)
		if !ok {
			return out, apperr.BadRequest("Hạn chót bước tiếp theo không hợp lệ")
		}
		due = &t
	} else if legacyNext != "" {
		t, err := time.ParseInLocation("2006-01-02", legacyNext, vn)
		if err != nil {
			return out, apperr.BadRequest("Hạn chót bước tiếp theo không hợp lệ")
		}
		d := time.Date(t.Year(), t.Month(), t.Day(), 9, 0, 0, 0, vn)
		due = &d
	}
	if !autoLog && nextStepRequired(stage) {
		if step == "" {
			return out, apperr.BadRequest("Vui lòng chọn hoặc nhập bước tiếp theo")
		}
		if due == nil {
			return out, apperr.BadRequest("Hạn chót bước tiếp theo không hợp lệ")
		}
		if !due.After(s.now()) {
			return out, apperr.BadRequest("Hạn chót phải sau thời điểm hiện tại")
		}
	}
	out.Step, out.Due = step, due
	if legacyNote != "" {
		out.Note = legacyNote
	} else {
		out.Note = step
	}
	if legacyNext != "" {
		out.Date = legacyNext
	} else if due != nil {
		out.Date = due.In(vn).Format("2006-01-02")
	}
	return out, nil
}

// activityDueAt: hạn chót của 1 lần chăm sóc - ưu tiên next_due_at (han_buoc_tiep), cũ thì next_follow_up_date lúc 09:00 VN.
func activityDueAt(r *omap.Map) (time.Time, bool) {
	if t, ok := parseTimeAny(r.Val("han_buoc_tiep")); ok {
		return t, true
	}
	d := dateOnly(r.Val("hen_tiep"))
	if d == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02", d, vn)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 9, 0, 0, 0, vn), true
}

func appointmentPlanned(r *omap.Map) bool {
	st := jsval.Str(r.Val("trang_thai"))
	return st == "" || st == "planned"
}

// appointmentDueAt: ngày + giờ bắt đầu lịch hẹn (giờ VN); thiếu giờ -> cuối ngày để lịch hôm nay chưa bị coi là quá hạn.
func appointmentDueAt(r *omap.Map) (time.Time, bool) {
	d := dateOnly(r.Val("ngay"))
	if d == "" {
		return time.Time{}, false
	}
	start := jsval.Trim(jsval.Str(r.Val("gio_bat_dau")))
	if !hhmm.MatchString(start) {
		start = "23:59"
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", d+" "+start, vn)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

type nextWorkItem struct {
	Step   string
	Due    time.Time
	HasDue bool
	Source string // appointment / activity / task
}

type nextWorkState struct {
	HasFuture  bool
	Future     nextWorkItem
	HasOverdue bool
	Overdue    nextWorkItem
}

func betterFuture(cand nextWorkItem, cur nextWorkItem, curSet bool) bool {
	if !curSet {
		return true
	}
	if cand.HasDue != cur.HasDue {
		return cand.HasDue // việc có hạn gần hơn việc chưa đặt hạn
	}
	return cand.HasDue && cand.Due.Before(cur.Due)
}

// leadNextWork: đánh giá điều kiện 4.3 của spec H1 cho 1 khách (trừ task excludeTaskID đang được đánh dấu xong).
func (s *Service) leadNextWork(ctx context.Context, leadID, excludeTaskID float64, now time.Time) (nextWorkState, error) {
	var st nextWorkState
	today := now.In(vn).Format("2006-01-02")
	appts, err := s.repo.ListAppointments(ctx, leadID)
	if err != nil {
		return st, err
	}
	for _, r := range appts {
		if r == nil || !appointmentPlanned(r) {
			continue
		}
		due, ok := appointmentDueAt(r)
		if !ok {
			continue
		}
		step := jsval.Trim(jsval.Str(r.Val("tieu_de")))
		if step == "" {
			step = "Lịch hẹn"
		}
		it := nextWorkItem{Step: step, Due: due, HasDue: true, Source: "appointment"}
		if !due.Before(now) {
			if !st.HasFuture || betterFuture(it, st.Future, true) {
				st.HasFuture, st.Future = true, it
			}
		} else if !st.HasOverdue || due.Before(st.Overdue.Due) {
			st.HasOverdue, st.Overdue = true, it
		}
	}
	acts, err := s.repo.ListActivities(ctx, leadID)
	if err != nil {
		return st, err
	}
	for _, r := range acts {
		if r == nil || isAutoLogRow(r) {
			continue
		}
		due, ok := activityDueAt(r)
		if !ok {
			continue
		}
		step := jsval.Trim(jsval.Str(r.Val("buoc_tiep")))
		if step == "" {
			step = jsval.Trim(jsval.Str(r.Val("ghi_chu_hen")))
		}
		if step == "" {
			step = jsval.Trim(jsval.Str(r.Val("tieu_de")))
		}
		if step == "" {
			step = "Theo dõi sau"
		}
		it := nextWorkItem{Step: step, Due: due, HasDue: true, Source: "activity"}
		if !due.Before(now) {
			if !st.HasFuture || betterFuture(it, st.Future, true) {
				st.HasFuture, st.Future = true, it
			}
		} else if !st.HasOverdue || due.Before(st.Overdue.Due) {
			st.HasOverdue, st.Overdue = true, it
		}
	}
	tasks, err := s.repo.ListTasks(ctx, leadID)
	if err != nil {
		return st, err
	}
	for _, r := range tasks {
		if r == nil || jsval.Truthy(r.Val("xong")) {
			continue
		}
		if excludeTaskID > 0 && jsval.ToNumber(r.Val("id")) == excludeTaskID {
			continue
		}
		step := jsval.Trim(jsval.Str(r.Val("tieu_de")))
		if step == "" {
			step = "Task"
		}
		day := dateOnly(r.Val("han"))
		if day == "" {
			it := nextWorkItem{Step: step, HasDue: false, Source: "task"} // Q-H1-5: task chưa hạn vẫn tính đang mở
			if !st.HasFuture || betterFuture(it, st.Future, true) {
				st.HasFuture, st.Future = true, it
			}
			continue
		}
		t, err := time.ParseInLocation("2006-01-02", day, vn)
		if err != nil {
			continue
		}
		due := time.Date(t.Year(), t.Month(), t.Day(), 9, 0, 0, 0, vn)
		it := nextWorkItem{Step: step, Due: due, HasDue: true, Source: "task"}
		if day >= today {
			if !st.HasFuture || betterFuture(it, st.Future, true) {
				st.HasFuture, st.Future = true, it
			}
		} else if !st.HasOverdue || due.Before(st.Overdue.Due) {
			st.HasOverdue, st.Overdue = true, it
		}
	}
	return st, nil
}

func overdueDays(due, now time.Time) int {
	d, n := due.In(vn), now.In(vn)
	a := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, vn)
	b := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, vn)
	days := int(b.Sub(a).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return days
}

func dueOut(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// NextStepSummary: GET /api/v1/sales/leads/:id/next-step - trạng thái việc tiếp theo của 1 khách theo luật 4.3.
func (s *Service) NextStepSummary(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if err := s.leadVisible(ctx, a, id); err != nil {
		return nil, err
	}
	lead, err := s.leadOr404(ctx, id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	st, err := s.leadNextWork(ctx, id, 0, now)
	if err != nil {
		return nil, err
	}
	status, step, days := "missing", "", 0
	var due any
	item := nextWorkItem{}
	switch {
	case st.HasFuture:
		status, item = "ok", st.Future
	case st.HasOverdue:
		status, item = "overdue", st.Overdue
	}
	if status != "missing" {
		step = item.Step
		if item.HasDue {
			due = dueOut(item.Due)
		}
		if status == "overdue" {
			days = overdueDays(item.Due, now)
		}
	}
	return omap.Of("leadId", id, "required", nextStepRequired(jsval.Str(lead.Val("giai_doan"))), "status", status,
		"nextStep", step, "nextDueAt", due, "overdueDays", days, "source", item.Source), nil
}

// ListNextStepBoard: GET /api/v1/sales/leads/next-steps - khách đang hoạt động đang chờ việc tiếp theo (quá hạn / chưa có).
// Quyền xem Kinh doanh + phạm vi khách N25; kdOptions.projName / rating (nếu có) dùng để hiển thị + ưu tiên khách 5 sao.
func (s *Service) ListNextStepBoard(ctx context.Context, a *actor.Actor, filter string, limit, offset int) (any, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if filter == "" {
		filter = "waiting"
	}
	if filter != "waiting" && filter != "overdue" && filter != "missing" {
		return nil, apperr.BadRequest("Bộ lọc không hợp lệ (waiting / overdue / missing)")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	scope, err := s.leadScope(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListLeads(ctx)
	if err != nil {
		return nil, err
	}
	projNames, ratings := s.boardOptions(ctx)
	now := s.now()
	overdue, missing := []*omap.Map{}, []*omap.Map{}
	type meta struct {
		dueDays int
		rating  float64
		changed string
		leadID  float64
	}
	oMeta, mMeta := []meta{}, []meta{}
	nOverdue, nMissing := 0, 0
	for _, r := range rows {
		if r == nil {
			continue
		}
		leadID := jsval.ToNumber(r.Val("id"))
		if scope != nil && !scope[int64(leadID)] {
			continue
		}
		stage := jsval.Str(r.Val("giai_doan"))
		if !nextStepRequired(stage) {
			continue
		}
		st, err := s.leadNextWork(ctx, leadID, 0, now)
		if err != nil {
			return nil, err
		}
		if st.HasFuture {
			continue
		}
		key := jsval.Str(r.Val("id"))
		project := ""
		if v, ok := projNames[key]; ok {
			project = v
		}
		rating := ratings[key]
		item := omap.Of("leadId", leadID, "name", jsval.Str(r.Val("ten_khach")), "projectName", project,
			"stage", stage, "stageLabel", stageLabels[stage], "nextStep", "", "nextDueAt", nil, "overdueDays", 0, "status", "missing")
		if st.HasOverdue {
			days := overdueDays(st.Overdue.Due, now)
			item.Set("nextStep", st.Overdue.Step).Set("nextDueAt", dueOut(st.Overdue.Due)).Set("overdueDays", days).Set("status", "overdue")
			overdue = append(overdue, item)
			oMeta = append(oMeta, meta{dueDays: days, rating: rating, changed: jsval.Str(r.Val("ngay_doi_giai_doan")), leadID: leadID})
			nOverdue++
		} else {
			missing = append(missing, item)
			mMeta = append(mMeta, meta{rating: rating, changed: jsval.Str(r.Val("ngay_doi_giai_doan")), leadID: leadID})
			nMissing++
		}
	}
	// quá hạn lâu nhất lên đầu; khách 5 sao / ở giai đoạn lâu hơn trước ở nhóm chưa có việc tiếp theo
	order := func(items []*omap.Map, ms []meta, overdueGrp bool) {
		idx := make([]int, len(items))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(i, j int) bool {
			x, y := ms[idx[i]], ms[idx[j]]
			if overdueGrp && x.dueDays != y.dueDays {
				return x.dueDays > y.dueDays
			}
			if x.rating != y.rating {
				return x.rating > y.rating
			}
			if overdueGrp {
				return x.changed < y.changed
			}
			if x.changed != y.changed {
				return x.changed < y.changed
			}
			return x.leadID < y.leadID
		})
		orig := append([]*omap.Map(nil), items...)
		for i, k := range idx {
			items[i] = orig[k]
		}
	}
	order(overdue, oMeta, true)
	order(missing, mMeta, false)
	var picked []*omap.Map
	switch filter {
	case "overdue":
		picked = overdue
	case "missing":
		picked = missing
	default:
		picked = append(append([]*omap.Map{}, overdue...), missing...)
	}
	page := []any{}
	if offset < len(picked) {
		end := offset + limit
		if end > len(picked) {
			end = len(picked)
		}
		for _, m := range picked[offset:end] {
			page = append(page, m)
		}
	}
	return omap.Of("summary", omap.Of("overdue", nOverdue, "missing", nMissing), "items", page), nil
}

// boardOptions: tên dự án + số sao theo khách từ kdOptions của công ty (cài đặt công ty, khoá kdOptions).
func (s *Service) boardOptions(ctx context.Context) (map[string]string, map[string]float64) {
	proj, rating := map[string]string{}, map[string]float64{}
	row, err := s.repo.GetSetting(ctx, "kdOptions")
	if err != nil || row == nil {
		return proj, rating
	}
	opt, _ := row.Val("gia_tri").(*omap.Map)
	if opt == nil {
		return proj, rating
	}
	if m, ok := opt.Val("projName").(*omap.Map); ok {
		m.Each(func(k string, v any) {
			if t := jsval.Trim(jsval.Str(v)); t != "" {
				proj[k] = t
			}
		})
	}
	if m, ok := opt.Val("rating").(*omap.Map); ok {
		m.Each(func(k string, v any) {
			if n := jsval.ToNumber(v); n > 0 {
				rating[k] = n
			}
		})
	}
	return proj, rating
}

// hasNextWork: sau khi trừ task đang hoàn thành, khách còn việc tiếp theo theo 4.3 không (lịch hẹn planned / bước tiếp theo / task mở).
func (s *Service) hasNextWork(ctx context.Context, leadID, excludeTaskID float64, now time.Time) (bool, error) {
	st, err := s.leadNextWork(ctx, leadID, excludeTaskID, now)
	if err != nil {
		return false, err
	}
	return st.HasFuture, nil
}

// insertNextStepActivity: tạo 1 lần chăm sóc ghi chú "Bước tiếp theo" khi tạo kèm từ PATCH task done=true.
func (s *Service) insertNextStepActivity(ctx context.Context, a *actor.Actor, leadID float64, ns nextStepInput, now time.Time, note string) error {
	row := omap.Of("khach_hang_id", leadID, "ngay", now.In(vn).Format("2006-01-02"), "loai", "note",
		"tieu_de", clip("Bước tiếp theo: "+ns.Step, 500), "noi_dung", note, "ket_qua", "", "hen_tiep", ns.dateAny(), "ghi_chu_hen", ns.Note,
		"buoc_tiep", ns.Step, "han_buoc_tiep", ns.dueAny(), "nguoi_viet", clip(s.displayName(ctx, a), 200), "nguoi_tao", a.UID)
	_, err := s.repo.InsertActivity(ctx, row)
	return err
}
