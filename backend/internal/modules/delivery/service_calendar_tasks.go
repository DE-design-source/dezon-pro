package delivery

import (
	"context"
	"math"
	"sort"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.CalendarTaskSource = (*Service)(nil)

const calendarTaskMax = 200

// TaskSourceKey: tiền tố id việc ở tab Nhiệm vụ của trang Lịch.
func (s *Service) TaskSourceKey() string { return "delivery" }

// MyTasks: công việc Gantt (tk_cong_viec) mà a có tên trong danh sách phụ trách (so họ tên / tên đăng nhập, không phân biệt hoa thường),
// ở các dự án thiết kế / thi công a được xem, hạn (ngày kết thúc) trong [from, to] cộng việc chưa xong quá hạn (bỏ dự án đã hoàn tất).
// Xong = tiến độ 100%. Không xem được trang nào -> (nil, nil).
func (s *Service) MyTasks(ctx context.Context, a *actor.Actor, from, to string) ([]*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !isoDate.MatchString(from) || !isoDate.MatchString(to) || to < from {
		return nil, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	if !jsval.Truthy(tenant.TenantID(ctx)) {
		return nil, nil
	}
	projects := map[string]*omap.Map{}
	ids := []any{}
	for _, kind := range []string{"design", "construction"} {
		if err := s.allow(ctx, a, kind, "view"); err != nil {
			if st, _ := apperr.Status(err); st == 403 {
				continue
			}
			return nil, err
		}
		rows, err := s.repo.ListProjects(ctx, kind)
		if err != nil {
			return nil, err
		}
		for _, p := range rows {
			projects[jsval.Str(p.Val("id"))] = p
			ids = append(ids, p.Val("id"))
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	names, err := s.myNames(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.CalendarTasks(ctx, ids, from, to)
	if err != nil {
		return nil, err
	}
	out := []*omap.Map{}
	for _, t := range rows {
		p := projects[jsval.Str(t.Val("du_an_id"))]
		due := dateOnly(t.Val("ket_thuc"))
		done := jsval.ToNumber(t.Val("tien_do")) >= 100
		if p == nil || due == "" || due > to || !ownedBy(t.Val("phu_trach"), names) {
			continue
		}
		if due < from && (done || jsval.Str(p.Val("trang_thai")) == "hoan-tat") {
			continue
		}
		out = append(out, omap.Of("id", jsval.Str(t.Val("id")), "title", jsval.Str(t.Val("ten")), "due", due, "done", done,
			"context", jsval.Str(p.Val("ten")), "contextId", jsval.Str(p.Val("id")), "note", jsval.StrOr(t.Val("mo_ta"), "")))
	}
	sort.SliceStable(out, func(i, j int) bool { return jsval.Str(out[i].Val("due")) < jsval.Str(out[j].Val("due")) })
	if len(out) > calendarTaskMax {
		out = out[:calendarTaskMax]
	}
	return out, nil
}

// SetTaskDone: xong = tiến độ 100%, bỏ xong (đang 100%) = 0%; đã đúng trạng thái thì không ghi. Quyền như sửa công việc ở tab Tiến độ (UpdateTask).
func (s *Service) SetTaskDone(ctx context.Context, a *actor.Actor, id string, done bool) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	n := jsval.ToNumber(id)
	if n != n || n <= 0 || n != math.Trunc(n) {
		return apperr.NotFound("Không tìm thấy công việc")
	}
	t, err := s.repo.TaskByID(ctx, n)
	if err != nil {
		return err
	}
	if t == nil {
		return apperr.NotFound("Không tìm thấy công việc")
	}
	project := jsval.ToNumber(t.Val("du_an_id"))
	if _, err := s.project(ctx, a, project, "edit", tabsProgress...); err != nil {
		return err
	}
	if (jsval.ToNumber(t.Val("tien_do")) >= 100) == done { // đã đúng trạng thái: không đè tiến độ dở (vd 60% khi bỏ xong)
		return nil
	}
	prog := 0.0
	if done {
		prog = 100
	}
	out, err := s.repo.Update(ctx, "tk_cong_viec", project, n, omap.Of("tien_do", prog, "cap_nhat", s.nowISO()))
	if err != nil {
		return err
	}
	if out == nil {
		return apperr.NotFound("Không tìm thấy công việc")
	}
	return nil
}

// myNames: tên của a có thể xuất hiện trong danh sách phụ trách (họ tên, tên đăng nhập), chữ thường.
func (s *Service) myNames(ctx context.Context, a *actor.Actor) (map[string]bool, error) {
	names := map[string]bool{}
	add := func(v any) {
		if n := strings.ToLower(jsval.Trim(jsval.StrOr(v, ""))); n != "" {
			names[n] = true
		}
	}
	add(a.U)
	if jsval.Truthy(a.UID) {
		u, err := s.repo.UserNames(ctx, a.UID)
		if err != nil {
			return nil, err
		}
		if u != nil {
			add(u.Val("ho_ten"))
			add(u.Val("username"))
		}
	}
	return names, nil
}

func ownedBy(owners any, names map[string]bool) bool {
	list, _ := owners.([]any)
	for _, o := range list {
		if names[strings.ToLower(jsval.Trim(jsval.StrOr(o, "")))] {
			return true
		}
	}
	return false
}

func dateOnly(v any) string {
	d := jsval.StrOr(v, "")
	if len(d) > 10 {
		d = d[:10]
	}
	if !isoDate.MatchString(d) {
		return ""
	}
	return d
}
