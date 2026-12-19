package purchasing

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

/* Phân quyền mục nhỏ (chỉ bản Go): tài khoản không được xem nhóm số "von" (giá đại lý / chiết khấu) của QS thì cổng rpc / REST
   trả giá và tổng tiền mua hàng = 0, và không tạo được đơn / phiếu đề xuất (giá gửi nhà cung cấp do máy khách tính từ giá đại lý).
   Hàm lõi giữ nguyên như bản Node. */

const errAnGia = "Tài khoản không được xem giá đại lý nên không tạo được đơn mua hàng và phiếu đề xuất"

// khoá tiền của đầu phiếu (đơn mua hàng, đề xuất) và của dòng hàng
var (
	giaHead = []string{"tongTruocVat", "vat", "tongCong", "total", "tongGoc", "tongDeXuat", "tienGiam"}
	giaItem = []string{"donGiaGoc", "pct", "donGia", "thanhTien"}
)

// anGia: a không được xem giá đại lý (cửa ngõ ghi: lỗi đọc quyền cũng chặn).
func (s *Service) anGia(ctx context.Context, a *actor.Actor) bool {
	return contracts.SecureHidden(s.access, ctx, a, "qs", "von")
}

// giaFor: kết quả đọc theo quyền của a (1 phiếu hoặc danh sách phiếu, hàm lõi dựng mới mỗi lần nên sửa tại chỗ). Lỗi đọc quyền
// -> trả lỗi, không gửi giá 0.
func (s *Service) giaFor(ctx context.Context, a *actor.Actor, r any, err error) (any, error) {
	if err != nil {
		return r, err
	}
	an, err := contracts.SecureHiddenErr(s.access, ctx, a, "qs", "von")
	if err != nil {
		return nil, err
	}
	if !an {
		return s.giaChuFor(ctx, a, r)
	}
	if m, ok := r.(*omap.Map); ok {
		boGia(m)
	}
	for _, x := range jsval.AsArray(r) {
		if m, ok := x.(*omap.Map); ok {
			boGia(m)
		}
	}
	return r, nil
}

// giaChuFor: phần quyền theo người tạo của giaFor (owner_scope.go): dòng hàng bị ẩn giá = 0 + "_an", tổng phiếu = 0 + "an".
func (s *Service) giaChuFor(ctx context.Context, a *actor.Actor, r any) (any, error) {
	v, err := s.chuGiaOf(ctx, a)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return r, nil
	}
	list := jsval.AsArray(r)
	if m, ok := r.(*omap.Map); ok {
		list = []any{m}
	}
	for _, x := range list {
		if m, ok := x.(*omap.Map); ok {
			if err := s.boGiaChu(ctx, v, m); err != nil {
				return nil, err
			}
		}
	}
	return r, nil
}

// boGia: số tiền -> 0, giữ nguyên thứ tự khoá; thêm khoá an ở cuối để giao diện không vẽ số 0.
func boGia(m *omap.Map) {
	zero(m, giaHead)
	for _, it := range jsval.AsArray(m.Val("items")) {
		if im, ok := it.(*omap.Map); ok {
			zero(im, giaItem)
		}
	}
	m.Set("an", []any{"von"})
}

func zero(m *omap.Map, keys []string) {
	for _, k := range keys {
		if m.Has(k) {
			m.Set(k, 0.0)
		}
	}
}

// SendPurchaseRequestGated / SendDeXuatGated: cửa ngõ rpc / REST của gửi đơn mua hàng / gửi phiếu đề xuất (chiết khấu, thanh toán).
func (s *Service) SendPurchaseRequestGated(ctx context.Context, a *actor.Actor, order any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, jsval.Get(order, "maDA")); err != nil {
		return nil, err
	}
	if s.anGia(ctx, a) {
		return nil, apperr.Forbidden(errAnGia)
	}
	var items []any
	for _, od := range jsval.AsArray(jsval.Get(order, "orders")) {
		items = append(items, jsval.AsArray(jsval.Get(od, "items"))...)
	}
	if err := s.chanChu(ctx, a, jsval.Get(order, "maDA"), items); err != nil {
		return nil, err
	}
	return s.SendPurchaseRequest(ctx, a, order)
}

func (s *Service) SendDeXuatGated(ctx context.Context, a *actor.Actor, dx any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, jsval.Get(dx, "maDA")); err != nil {
		return nil, err
	}
	if s.anGia(ctx, a) {
		return nil, apperr.Forbidden(errAnGia)
	}
	if err := s.chanChu(ctx, a, jsval.Get(dx, "maDA"), jsval.AsArray(jsval.Get(dx, "items"))); err != nil {
		return nil, err
	}
	if err := s.chanTT(ctx, a, dx); err != nil {
		return nil, err
	}
	return s.SendDeXuat(ctx, a, dx)
}

// shareRO: maDA là dự án Dezon được chia sẻ cho công ty của phiên (chỉ xem) -> 403; chưa nối bộ mở dự án = không kiểm.
func (s *Service) shareRO(ctx context.Context, a *actor.Actor, maDA any) error {
	if s.shared == nil || !jsval.Truthy(maDA) {
		return nil
	}
	_, _, ok, err := s.shared.SharedProject(ctx, a, maDA)
	if err != nil {
		return err
	}
	if ok {
		return apperr.Forbidden(contracts.MsgDezonShareRO)
	}
	return nil
}
