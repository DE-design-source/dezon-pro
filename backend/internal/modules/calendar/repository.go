package calendar

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho sự kiện Lịch. Mọi lệnh chạy trong công ty đang làm việc (lich_su_kien thuộc TenantTables,
// lich_khach_moi lọc công ty qua dòng cha). Tên bảng / cột theo code (tiếng Việt), db-map.json dịch sang tiếng Anh.
type Repository interface {
	// GuestRowsOfUsers: dòng khách {su_kien_id, tai_khoan_id, tra_loi} của các tài khoản userIDs.
	GuestRowsOfUsers(ctx context.Context, userIDs []string) ([]*omap.Map, error)
	// EventsInRange: sự kiện có thể có lần rơi vào [from, to] (không lặp: ngay trong khoảng; lặp: ngay <= to)
	// mà người tạo thuộc creators hoặc id thuộc ids.
	EventsInRange(ctx context.Context, from, to string, creators []string, ids []any) ([]*omap.Map, error)
	// GuestsOf: khách mời của các sự kiện, theo thứ tự thêm.
	GuestsOf(ctx context.Context, eventIDs []any) ([]*omap.Map, error)
	// GetEvent: 1 sự kiện (nil = không thấy); lock = khoá dòng tới hết transaction.
	GetEvent(ctx context.Context, id float64, lock bool) (*omap.Map, error)
	InsertEvent(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateEvent(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	// DeleteEvent: xoá sự kiện (khách xoá dây chuyền) -> số dòng đã xoá.
	DeleteEvent(ctx context.Context, id float64) (int, error)
	// ReplaceGuests: xoá mọi khách của sự kiện rồi chèn rows.
	ReplaceGuests(ctx context.Context, eventID any, rows []*omap.Map) error
	// SetResponse: ghi câu trả lời của khách userID -> số dòng đã sửa (0 = không phải khách).
	SetResponse(ctx context.Context, eventID float64, userID, response string) (int, error)
	// ActiveUsers: tài khoản đang hoạt động {id, username, ho_ten, email}; ids nil = mọi tài khoản của công ty.
	ActiveUsers(ctx context.Context, ids []string) ([]*omap.Map, error)
}
