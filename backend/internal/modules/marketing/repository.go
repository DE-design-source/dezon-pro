package marketing

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho việc Marketing. Mọi lệnh chạy trong công ty đang làm việc (mk_cong_viec thuộc TenantTables, mk_cong_viec_nguoi lọc
// công ty qua dòng cha). Tên bảng / cột theo code (tiếng Việt), db-map.json dịch sang tiếng Anh.
type Repository interface {
	// Tasks: việc của công ty, deadline mới trước, tối đa limit.
	Tasks(ctx context.Context, limit int) ([]*omap.Map, error)
	// People: dòng người của các việc, theo thứ tự thêm.
	People(ctx context.Context, taskIDs []any) ([]*omap.Map, error)
	InsertTask(ctx context.Context, row *omap.Map) (*omap.Map, error)
	InsertPeople(ctx context.Context, rows []*omap.Map) error
	// Users: tài khoản {id, username, ho_ten, phong_ban, role} của công ty theo tên; activeOnly = chỉ tài khoản đang hoạt động.
	Users(ctx context.Context, activeOnly bool) ([]*omap.Map, error)
}
