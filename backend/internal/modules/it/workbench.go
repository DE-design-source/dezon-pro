package it

import (
	"context"
	"fmt"
	"sort"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var workbenchStatusLabel = map[string]string{
	"moi":       "Mới",
	"dangxuly":  "Đang xử lý",
	"chodoi":    "Chờ linh kiện",
	"hoanthanh": "Hoàn thành",
	"dong":      "Đóng",
}

func workbenchDateRange(from, to string) bool {
	if !isoDate.MatchString(from) || !isoDate.MatchString(to) || to < from {
		return false
	}
	f, err1 := time.Parse("2006-01-02", from)
	t, err2 := time.Parse("2006-01-02", to)
	return err1 == nil && err2 == nil && !t.Before(f)
}

func workbenchTicketPage() *omap.Map {
	return omap.Of("kind", "page", "path", "/it", "label", "Mở IT")
}

// workbenchTicketDest: marker from=workbench để trang IT mở chỉ đọc, không tự đánh dấu đã tiếp nhận (PATCH received).
func workbenchTicketDest(id string) *omap.Map {
	return omap.Of("kind", "record", "path", "/it?ticket="+jsval.EncodeURIComponent(id)+"&from=workbench", "label", "Mở ticket")
}

// WorkbenchTasks: ticket cá nhân (mình gửi hoặc được giao theo tên đăng nhập trong vai trò), tách quan hệ
// assigned > created. Không đọc danh sách toàn công ty để suy việc cá nhân; không trả thiết bị.
func (s *Service) WorkbenchTasks(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	result := contracts.WorkbenchReadResult{Rows: []*omap.Map{}, Coverage: "unknown"}
	if err := member(ctx, a); err != nil {
		return result, err
	}
	if !workbenchDateRange(q.From, q.To) {
		return result, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	canManage, err := s.isIT(ctx, a, "main", "view")
	if err != nil {
		return result, err
	}
	if canManage {
		result.Destination = workbenchTicketPage()
	}
	rows, err := s.ownAndAssigned(ctx, a)
	if err != nil {
		return result, err
	}
	type taskRow struct {
		row   *omap.Map
		due   string
		idNum float64
	}
	kept := make([]taskRow, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			return result, fmt.Errorf("dữ liệu yêu cầu IT rỗng")
		}
		id := jsval.Trim(jsval.Str(r.Val("id")))
		if id == "" {
			return result, fmt.Errorf("yêu cầu IT thiếu id")
		}
		status := jsval.Str(r.Val("trang_thai"))
		label, ok := workbenchStatusLabel[status]
		if !ok || !statuses[status] {
			return result, fmt.Errorf("trạng thái yêu cầu IT không hợp lệ: %q", status)
		}
		if status == "hoanthanh" || status == "dong" {
			continue
		}
		created := createdBy(r, a)
		assigned := assignedTo(r, a)
		if !created && !assigned {
			continue
		}
		due := jsval.Trim(jsval.Str(jsval.Or(r.Val("han_xu_ly"), "")))
		if due != "" {
			if !isoDate.MatchString(due) {
				return result, fmt.Errorf("hạn xử lý IT không hợp lệ: %q", due)
			}
			if _, e := time.Parse("2006-01-02", due); e != nil || due > q.To {
				if e != nil {
					return result, fmt.Errorf("hạn xử lý IT không hợp lệ: %q", due)
				}
				continue
			}
		}
		relation := "created"
		if assigned {
			relation = "assigned"
		}
		// /it?ticket=<id> mở được khi có tab IT; nếu chỉ dùng hộp Báo lỗi thì chỉ phiếu được giao mới mở từ tab "Được giao cho tôi".
		var dest any
		if canManage || assigned {
			dest = workbenchTicketDest(id)
		}
		var dueDate any
		if due != "" {
			dueDate = due
		}
		title := jsval.Str(r.Val("tieu_de"))
		kept = append(kept, taskRow{
			row: omap.Of("source", "it", "sourceId", id, "title", title, "status", status, "statusLabel", label,
				"destination", dest, "relation", relation, "dueDate", dueDate, "done", false, "canComplete", false),
			due:   due,
			idNum: jsval.ToNumber(r.Val("id")),
		})
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].due != kept[j].due {
			if kept[i].due == "" {
				return false
			}
			if kept[j].due == "" {
				return true
			}
			return kept[i].due < kept[j].due
		}
		return kept[i].idNum < kept[j].idNum
	})
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	if len(kept) > limit {
		kept, result.Coverage = kept[:limit], "truncated"
	}
	for _, x := range kept {
		result.Rows = append(result.Rows, x.row)
	}
	return result, nil
}
