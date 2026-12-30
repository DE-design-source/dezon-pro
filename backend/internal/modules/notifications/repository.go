package notifications

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: những truy vấn service cần (A:450-464). AdminUsers, Insert có phạm vi công ty của ctx; UnreadIDs,
// ListByUser, MarkRead, MarkAllRead chỉ lọc theo user_id của người nhận, không theo công ty (thông báo của riêng
// người nhận, có thể do công ty khác gửi tới super).
type Repository interface {
	// AdminUsers: users có role = admin, không limit (A:450).
	AdminUsers(ctx context.Context) ([]*omap.Map, error)
	Insert(ctx context.Context, row *omap.Map) error
	// UnreadIDs: id các thông báo chưa đọc của uid, limit 500 (A:456).
	UnreadIDs(ctx context.Context, uid any) ([]*omap.Map, error)
	// ListByUser: order created_at.desc (A:460).
	ListByUser(ctx context.Context, uid any, limit int) ([]*omap.Map, error)
	MarkRead(ctx context.Context, id, uid any) error
	MarkAllRead(ctx context.Context, uid any) error
	// UnreadOfKind: {ref_id} các thông báo chưa đọc loại kind của uid, limit 500.
	UnreadOfKind(ctx context.Context, uid any, kind string) ([]*omap.Map, error)
	MarkRefRead(ctx context.Context, uid any, kind, ref string) error
}
