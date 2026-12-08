package purchasing

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
)

// Cổng CHỈ ĐỌC cho module khác (contracts.PurchaseViewer, trợ lý Dezbot N54): cùng kiểm như GET /projects/:id/purchase-orders và
// GET /projects/:id/proposals - quyền xem Mua hàng (accGate view: tab Mua hàng của QS hoặc trang Mua hàng, tài khoản chưa phân quyền
// theo cách cũ) rồi cắt giá theo quyền (giaFor: nhóm "von" bị ẩn -> số tiền 0 + "an": ["von"]; ẩn theo người tạo -> "_an" ở dòng,
// "an" ở đầu phiếu). Lỗi đọc quyền -> trả lỗi, không trả giá 0.

// PurchaseOrdersFor: đơn mua hàng (kèm dòng hàng) của dự án maDA cho người xem a. Không có quyền xem Mua hàng -> 403.
func (s *Service) PurchaseOrdersFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if err := s.accGate(ctx, a, "view", "Mua hàng", accMua); err != nil {
		return nil, err
	}
	r, err := s.GetPurchaseOrders(ctx, maDA)
	out, err := s.giaFor(ctx, a, r, err)
	if err != nil {
		return nil, err
	}
	return jsval.AsArray(out), nil
}

// ProposalsFor: phiếu đề xuất (chiết khấu / thanh toán, kèm dòng) của dự án maDA cho người xem a. Không có quyền xem Mua hàng -> 403.
func (s *Service) ProposalsFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if err := s.accGate(ctx, a, "view", "Mua hàng", accMua); err != nil {
		return nil, err
	}
	r, err := s.GetDeXuatList(ctx, maDA)
	out, err := s.giaFor(ctx, a, r, err)
	if err != nil {
		return nil, err
	}
	return jsval.AsArray(out), nil
}
