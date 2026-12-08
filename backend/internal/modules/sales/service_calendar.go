package sales

// Lịch hẹn Kinh doanh hiện trong trang Lịch (contracts.CalendarAppointmentSource, module calendar dùng): đọc thẳng bảng
// kd_lich_hen nên lịch hẹn tạo / sửa / xoá ở Kinh doanh tự hiện trong Lịch, không cần đồng bộ.

import (
	"context"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const maxCalendarDays = 62

var _ contracts.CalendarAppointmentSource = (*Service)(nil)

// MyAppointments: lịch hẹn trong [from, to] (YYYY-MM-DD) của các khách a được thấy (quyền kinhdoanh view + phạm vi N25), mà a là
// người tạo hoặc tên hiển thị của a có trong members (so không phân biệt hoa thường); bỏ lịch hẹn đã huỷ. Không có quyền Kinh doanh
// (kể cả super chưa chọn công ty, tài khoản chưa gắn công ty) -> (nil, nil). Sắp theo ngày, giờ bắt đầu, id.
func (s *Service) MyAppointments(ctx context.Context, a *actor.Actor, from, to string) ([]*omap.Map, error) {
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
	rows, err := s.repo.AppointmentsInRange(ctx, from, to)
	if err != nil {
		return nil, err
	}
	uid := jsval.Str(a.UID)
	if !jsval.Truthy(a.UID) {
		uid = ""
	}
	name := ""
	mine := make([]*omap.Map, 0, len(rows))
	leadIDs := []float64{}
	seen := map[int64]bool{}
	for _, r := range rows {
		d := jsval.Str(r.Val("ngay"))
		if jsval.Str(r.Val("trang_thai")) == "cancelled" || d < from || d > to {
			continue
		}
		lid, ok := leadKey(r.Val("khach_hang_id"))
		if !ok || (scope != nil && !scope[lid]) {
			continue
		}
		if uid == "" || jsval.Str(r.Val("nguoi_tao")) != uid {
			if name == "" {
				name = jsval.Trim(s.displayName(ctx, a))
			}
			if !hasMember(r.Val("thanh_vien"), name) {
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
		out = append(out, omap.Of("id", r.Val("id"), "leadId", float64(lid), "leadName", ln, "date", jsval.Str(r.Val("ngay")),
			"start", jsval.Str(r.Val("gio_bat_dau")), "end", jsval.Str(r.Val("gio_ket_thuc")), "title", jsval.Str(r.Val("tieu_de")),
			"mode", jsval.Str(r.Val("hinh_thuc")), "place", jsval.Str(r.Val("dia_diem")), "goal", jsval.Str(r.Val("muc_tieu")),
			"members", orArr(r.Val("thanh_vien")), "status", jsval.Str(r.Val("trang_thai")), "by", jsval.Str(r.Val("nguoi_viet"))))
	}
	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i], out[j]
		if dx, dy := jsval.Str(x.Val("date")), jsval.Str(y.Val("date")); dx != dy {
			return dx < dy
		}
		if sx, sy := jsval.Str(x.Val("start")), jsval.Str(y.Val("start")); sx != sy {
			return sx < sy
		}
		return jsval.ToNumber(x.Val("id")) < jsval.ToNumber(y.Val("id"))
	})
	return out, nil
}

// validRange: from, to là ngày hợp lệ, to >= from, cách nhau không quá maxCalendarDays ngày.
func validRange(from, to string) bool {
	if !isDay(from) || !isDay(to) || to < from {
		return false
	}
	f, _ := time.Parse("2006-01-02", from)
	t, _ := time.Parse("2006-01-02", to)
	return t.Sub(f) <= maxCalendarDays*24*time.Hour
}

// hasMember: tên name (đã bỏ khoảng trắng đầu cuối) có trong mảng thành viên của lịch hẹn.
func hasMember(v any, name string) bool {
	if name == "" {
		return false
	}
	xs, _ := v.([]any)
	for _, x := range xs {
		if strings.EqualFold(jsval.Trim(jsval.Str(x)), name) {
			return true
		}
	}
	return false
}
