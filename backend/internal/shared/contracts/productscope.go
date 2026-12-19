package contracts

import (
	"context"

	"qspro-backend/internal/shared/actor"
)

// ProductScope (N60): phạm vi Danh sách sản phẩm của tài khoản đang đăng nhập.
// Mode: "" hoặc "all" = mọi sản phẩm, "own" = chỉ sản phẩm của công ty do chính tài khoản nhập (người tạo = username),
// "none" = không thấy sản phẩm nào (kể cả Kho SP Dezon). Dezon: có thấy dòng Kho SP Dezon (kho chung) hay không.
type ProductScope struct {
	Mode  string
	Dezon bool
}

// Limited: phạm vi có cắt danh mục không.
func (p ProductScope) Limited() bool { return p.Mode == "own" || p.Mode == "none" || !p.Dezon }

// ProductScopeReader: đọc phạm vi sản phẩm của a. Super, admin công ty, Mod, tài khoản chưa đặt -> {Mode: "all", Dezon: true}, nil.
// Đọc lỗi -> trả lỗi (nơi gọi không được trả danh mục đầy đủ). Có bộ đệm theo request (reqcache).
type ProductScopeReader interface {
	ProductScopeOf(ctx context.Context, a *actor.Actor) (ProductScope, error)
}
