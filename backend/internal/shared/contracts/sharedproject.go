package contracts

import (
	"context"

	"qspro-backend/internal/shared/actor"
)

// MsgDezonShareRO: ghi vào dự án của công ty chính (Dezon) được chia sẻ cho công ty của phiên (chỉ xem).
const MsgDezonShareRO = "Dự án của Dezon chỉ được xem, không sửa được"

// MsgPeerShareRO: ghi vào dự án chung của công ty khác (DezonShare.Peer, N63).
const MsgPeerShareRO = "Dự án của công ty khác chỉ được xem, không sửa được"

// ROMsg: câu báo 403 khi ghi vào dự án được chia sẻ theo cấu hình s.
func (s *DezonShare) ROMsg() string {
	if s != nil && s.Peer {
		return MsgPeerShareRO
	}
	return MsgDezonShareRO
}

// SharedProjectOpener - chủ: projects. Dự án maDA không thuộc công ty của phiên mà là dự án của công ty chính được chia sẻ
// (DezonShare.ProjectShared + dự án có thật ở công ty chính) -> shared = true, ctx2 = ngữ cảnh công ty chính CHỈ ĐỂ ĐỌC (không bao
// giờ ghi dưới ctx2, vai trò không phải super), share = cấu hình chia sẻ (dùng chung theo request, không sửa). Dự án chung đã duyệt của công
// ty khác (N63) cũng vậy: ctx2 = công ty sở hữu, share.Peer = true. Dự án của chính công ty
// của phiên, không chia sẻ, hoặc không có: shared = false, ctx2 = ctx. Đọc share TRƯỚC khi đổi công ty (gọi với ctx của request).
// Nơi dùng: takeoff, quotations, purchasing.
type SharedProjectOpener interface {
	SharedProject(ctx context.Context, a *actor.Actor, maDA any) (ctx2 context.Context, share *DezonShare, shared bool, err error)
}
