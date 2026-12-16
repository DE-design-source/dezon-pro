package materials

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tài khoản nhà cung cấp tự duyệt sản phẩm của mình (phiếu IT #114, migration 0093): cờ quyen_ncc.tu_duyet_sp (mặc định bật, quản
// trị tắt được ở Giá theo nhà cung cấp) cho tài khoản nhà cung cấp duyệt / bỏ duyệt sản phẩm có nhà cung cấp nằm trong danh sách đã
// mở - CHỈ những sản phẩm đó (sản phẩm chưa ghi NCC hoặc của NCC khác, kể cả do chính tài khoản tạo, vẫn chờ nhân sự Dezon duyệt).
// Không đổi SpApprovalRights (trợ lý / báo duyệt dùng nó như quyền duyệt toàn bộ); chỉ cửa ngõ SetSpDuyetGated và
// GET /product-approval-rights đọc thêm luật này.

const msgNccKhongDuyet = "Bạn chỉ duyệt được sản phẩm của nhà cung cấp của mình"

// nccApprover: tuỳ chọn của contracts.OwnerRules (access): tự duyệt theo nhà cung cấp của tài khoản nhà cung cấp.
type nccApprover interface {
	SupplierSelfApprove() bool
	SupplierOwns(ncc string) bool
}

// nccDuyet: luật tự duyệt của a; nil = a không phải tài khoản nhà cung cấp được tự duyệt.
func (s *Service) nccDuyet(ctx context.Context, a *actor.Actor) (nccApprover, error) {
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return nil, err
	}
	x, ok := r.(nccApprover)
	if !ok || !x.SupplierSelfApprove() {
		return nil, nil
	}
	return x, nil
}

// setSpDuyetNcc: SetSpDuyet chỉ trên dòng sản phẩm thuộc nhà cung cấp của tài khoản nhà cung cấp. Khoá là mã -> chỉ các biến thể
// cùng mã của nhà cung cấp mình; dòng khác báo lỗi từng khoá (tối đa như SetSpDuyet), không chặn cả lượt.
func (s *Service) setSpDuyetNcc(ctx context.Context, a *actor.Actor, x nccApprover, keys any, approve bool) (*omap.Map, error) {
	ids, denied := []any{}, 0
	errs := []any{}
	bad := func(k any, msg string) {
		if len(errs) < 5 {
			errs = append(errs, errItem(k, msg))
		}
	}
	for _, k := range asKeys(keys) {
		kt := jsval.Trim(jsval.ToString(k))
		f := database.Eq("ma_sp", kt)
		if isDigits(kt) {
			f = database.Eq("id", kt)
		}
		rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "id,nha_cung_cap", Filter: f, Order: "id.asc", Limit: 200})
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			bad(k, "Không tìm thấy sản phẩm")
			continue
		}
		some := false
		for _, r := range rows {
			if x.SupplierOwns(jsval.S(r.Val("nha_cung_cap"))) {
				ids = append(ids, jsval.ToString(r.Val("id")))
				some = true
			}
		}
		if !some {
			denied++
			bad(k, msgNccKhongDuyet)
		}
	}
	if len(ids) == 0 {
		if denied > 0 && denied == len(asKeys(keys)) {
			return nil, apperr.Forbidden(msgNccKhongDuyet)
		}
		out := omap.Of("ok", 0.0, "daDung", 0.0)
		if len(errs) > 0 {
			out.Set("errors", errs)
		}
		return out, nil
	}
	out, err := s.SetSpDuyet(ctx, a, ids, approve)
	if err != nil || len(errs) == 0 {
		return out, err
	}
	if prev, ok := out.Val("errors").([]any); ok {
		errs = append(prev, errs...)
	}
	return out.Set("errors", errs), nil
}
