package sales

// Task của khách hàng hiện ở tab Nhiệm vụ của trang Lịch (contracts.CalendarTaskSource, module calendar gom): đọc thẳng bảng
// kd_nhiem_vu_kh; tick xong đi qua UpdateTask nên dùng đúng quyền sửa + phạm vi khách N25 của khối "Danh sách Task".

import (
	"context"
	"sort"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const maxCalendarTasks = 200

var _ contracts.CalendarTaskSource = (*Service)(nil)

// TaskSourceKey: tiền tố id việc ở trang Lịch ("sales-12").
func (s *Service) TaskSourceKey() string { return "sales" }

// MyTasks: task của các khách a được thấy (quyền kinhdoanh view + phạm vi N25) mà a là người tạo hoặc có tên trong danh sách
// người làm (mục có username: so username = a.U; mục chỉ có tên: so tên hiển thị, không phân biệt hoa thường), có hạn trong
// [from, to], cộng task chưa xong quá hạn (hạn < from) hoặc không hạn. Không có quyền Kinh doanh -> (nil, nil).
// Sắp theo hạn tăng dần (không hạn cuối), tối đa 200.
func (s *Service) MyTasks(ctx context.Context, a *actor.Actor, from, to string) ([]*omap.Map, error) {
	if a == nil {
		return nil, nil
	}
	if err := s.allow(ctx, a, "view"); err != nil {
		if st, _ := apperr.Status(err); st == 400 || st == 401 || st == 403 {
			return nil, nil
		}
		return nil, err
	}
	if !validRange(from, to) {
		return nil, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	scope, err := s.leadScope(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.TasksForCalendar(ctx, from, to)
	if err != nil {
		return nil, err
	}
	uid := ""
	if jsval.Truthy(a.UID) {
		uid = jsval.Str(a.UID)
	}
	name, named := "", false
	mine := make([]*omap.Map, 0, len(rows))
	leadIDs := []float64{}
	seen := map[int64]bool{}
	for _, r := range rows {
		due := jsval.Str(jsval.Or(r.Val("han"), ""))
		done := jsval.Truthy(r.Val("xong"))
		if !(due >= from && due <= to) && (done || due >= from) { // ngoài khoảng: chỉ giữ việc chưa xong quá hạn / không hạn
			continue
		}
		lid, ok := leadKey(r.Val("khach_hang_id"))
		if !ok || (scope != nil && !scope[lid]) {
			continue
		}
		if uid == "" || jsval.Str(r.Val("nguoi_tao")) != uid {
			if !named {
				name, named = jsval.Trim(s.displayName(ctx, a)), true
			}
			if !isAssignee(r.Val("phu_trach"), a.U, name) {
				continue
			}
		}
		mine = append(mine, r)
		if !seen[lid] {
			seen[lid] = true
			leadIDs = append(leadIDs, float64(lid))
		}
	}
	if len(mine) == 0 {
		return []*omap.Map{}, nil
	}
	leads, err := s.repo.LeadNames(ctx, leadIDs)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, l := range leads {
		if k, ok := leadKey(l.Val("id")); ok {
			names[k] = jsval.Str(l.Val("ten_khach"))
		}
	}
	out := make([]*omap.Map, 0, len(mine))
	for _, r := range mine {
		lid, _ := leadKey(r.Val("khach_hang_id"))
		ln, ok := names[lid]
		if !ok { // khách không còn / không thuộc công ty đang làm việc
			continue
		}
		out = append(out, omap.Of("id", jsval.Str(r.Val("id")), "title", jsval.Str(r.Val("tieu_de")), "due", jsval.Str(jsval.Or(r.Val("han"), "")),
			"done", jsval.Truthy(r.Val("xong")), "context", ln, "contextId", jsval.Str(float64(lid)), "note", jsval.Str(r.Val("ghi_chu"))))
	}
	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i], out[j]
		if dx, dy := jsval.Str(x.Val("due")), jsval.Str(y.Val("due")); dx != dy {
			return dy == "" || (dx != "" && dx < dy)
		}
		return jsval.ToNumber(x.Val("id")) < jsval.ToNumber(y.Val("id"))
	})
	if len(out) > maxCalendarTasks {
		out = out[:maxCalendarTasks]
	}
	return out, nil
}

// SetTaskDone: tick xong / bỏ xong 1 task (id gốc, không tiền tố) qua UpdateTask: quyền sửa Kinh doanh + phạm vi khách N25,
// task ngoài công ty / ngoài phạm vi -> 404.
func (s *Service) SetTaskDone(ctx context.Context, a *actor.Actor, id string, done bool) error {
	n, ok := leadKey(strings.TrimSpace(id))
	if !ok || jsval.Str(float64(n)) != strings.TrimSpace(id) {
		return apperr.NotFound("Không tìm thấy task")
	}
	_, err := s.UpdateTask(ctx, a, float64(n), omap.Of("done", done))
	return err
}

// isAssignee: danh sách người làm [{name, username?}] hoặc [tên] có a (username trùng u; mục không username: tên trùng name).
func isAssignee(v any, u, name string) bool {
	xs, _ := v.([]any)
	for _, x := range xs {
		switch m := x.(type) {
		case string:
			if name != "" && strings.EqualFold(jsval.Trim(m), name) {
				return true
			}
		case *omap.Map:
			if un := str(m, "username"); un != "" {
				if u != "" && un == u {
					return true
				}
			} else if name != "" && strings.EqualFold(str(m, "name"), name) {
				return true
			}
		}
	}
	return false
}
