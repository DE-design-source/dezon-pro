package takeoff

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: mỗi phương thức là MỘT lệnh supa.* của store_supa.js trên bảng db_bao_gia, trả dòng thô.
// Mã dự án / id dòng để kiểu any vì Node đưa thẳng giá trị client vào supa.eq.
type Repository interface {
	ListLines(ctx context.Context, maDA any) ([]*omap.Map, error)                     // S:332
	MaxSortNo(ctx context.Context, maDA any) ([]*omap.Map, error)                     // S:351
	InsertLine(ctx context.Context, row *omap.Map) ([]*omap.Map, error)               // S:367
	FindLine(ctx context.Context, lineID any) ([]*omap.Map, error)                    // S:380
	UpdateLine(ctx context.Context, lineID any, patch *omap.Map) ([]*omap.Map, error) // S:402
	DeleteLine(ctx context.Context, lineID any) error                                 // S:405

	// chỉ bản Go (service_stats.go)
	ListAllLines(ctx context.Context, afterID any, limit int) ([]*omap.Map, error)
}

// EnrollRepository (chỉ bản Go, N67, service_enroll_requests.go): phiếu ghi danh sản phẩm của nhà cung cấp vào dự án được chia sẻ
// (bảng yeu_cau_ghi_danh = project_enroll_requests, migration 0108) + đọc tên để hiện. Tách khỏi Repository để kho giả của test
// cũ không phải cài thêm; nil = chưa nối database (route trả 503).
type EnrollRepository interface {
	// InsertEnroll: thêm phiếu theo công ty của ctx (công ty nhà cung cấp) -> dòng vừa thêm.
	InsertEnroll(ctx context.Context, row *omap.Map) (*omap.Map, error)
	// PendingEnroll: công ty của ctx đã có phiếu chờ duyệt cùng dự án + mã sản phẩm.
	PendingEnroll(ctx context.Context, maDA, maSP string) (bool, error)
	// ListEnroll: phiếu theo công ty của ctx (super không chọn công ty: mọi công ty), mới nhất trước; status "" = mọi trạng thái.
	ListEnroll(ctx context.Context, status string, limit int) ([]*omap.Map, error)
	// EnrollByID: phiếu theo id, mọi công ty (chỉ đường duyệt của super gọi); nil = không có.
	EnrollByID(ctx context.Context, id string) (*omap.Map, error)
	// UpdateEnroll: ghi patch vào phiếu id của công ty của ctx; pendingOnly = chỉ khi còn chờ duyệt -> các dòng đã ghi.
	UpdateEnroll(ctx context.Context, id string, pendingOnly bool, patch *omap.Map) ([]*omap.Map, error)
	// ActiveSuperIDs: id các tài khoản super đang hoạt động (mọi công ty).
	ActiveSuperIDs(ctx context.Context) ([]any, error)
	// UserName: họ tên (không có thì username) của tài khoản uid; "" = không thấy.
	UserName(ctx context.Context, uid any) (string, error)
	// CompanyNames: id công ty -> tên.
	CompanyNames(ctx context.Context, ids []string) (map[string]string, error)
	// ProjectNames: mã dự án -> tên, của công ty của ctx.
	ProjectNames(ctx context.Context, codes []string) (map[string]string, error)
}
