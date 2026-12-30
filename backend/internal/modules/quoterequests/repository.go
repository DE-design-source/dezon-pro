package quoterequests

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho dữ liệu. Nhóm bên gửi tự lọc theo công ty của ctx (all = true: mọi công ty, chỉ super không "xem như"); nhóm bên nhận (Supplier...) đọc xuyên công ty nên BẮT BUỘC có ncc = mã
// công ty nhà cung cấp của phiên, rỗng thì lỗi.
type Repository interface {
	// bên gửi
	Requests(ctx context.Context, all bool) ([]*omap.Map, error)
	Request(ctx context.Context, id string, lock, all bool) (*omap.Map, error)
	// Items: full = mọi cột cho chi tiết; không thì chỉ cột để đếm và cắt quyền.
	Items(ctx context.Context, reqIDs []any, full, all bool) ([]*omap.Map, error)
	InsertRequest(ctx context.Context, row *omap.Map) (*omap.Map, error)
	InsertItems(ctx context.Context, rows []*omap.Map) error
	UpdateRequest(ctx context.Context, id string, patch *omap.Map) (*omap.Map, error)
	RemoveRequest(ctx context.Context, id string) error

	// bên nhận
	SupplierRequests(ctx context.Context, ncc string) ([]*omap.Map, error)
	SupplierRequest(ctx context.Context, ncc, id string, lock bool) (*omap.Map, error)
	// SupplierItems: dòng hàng của các yêu cầu ĐÃ đọc bằng SupplierRequest(s) của ncc.
	SupplierItems(ctx context.Context, ncc string, reqIDs []any, full bool) ([]*omap.Map, error)
	SupplierUpdate(ctx context.Context, ncc, id string, patch *omap.Map) (*omap.Map, error)
	SupplierUpdateItem(ctx context.Context, ncc, reqID string, itemID any, patch *omap.Map) error
	// SupplierInsertItems: thêm dòng của nhà cung cấp vào yêu cầu reqID gửi cho ncc.
	SupplierInsertItems(ctx context.Context, ncc, reqID string, rows []*omap.Map) error
	// SupplierRemoveItems: xoá dòng do nhà cung cấp thêm; dòng của bên gửi không bao giờ bị xoá ở đây.
	SupplierRemoveItems(ctx context.Context, ncc, reqID string, itemIDs []any) error
	// MarkViewed: ghi giờ xem lần đầu, đã có thì giữ nguyên.
	MarkViewed(ctx context.Context, ncc, id, at string) error

	// danh bạ
	// Suppliers: công ty loại nhà cung cấp đang bật {id, ten, han_dung, trang_thai_dk}; service tự bỏ công ty không đăng nhập được.
	Suppliers(ctx context.Context) ([]*omap.Map, error)
	ActiveUsers(ctx context.Context, companyIDs []string) ([]*omap.Map, error)
	User(ctx context.Context, id string) (*omap.Map, error)
	CompanyNames(ctx context.Context, ids []string) (map[string]string, error)
}
