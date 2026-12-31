package access

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// msgCmodsNoRepo: service dựng không có kho đọc lô (kho giả của module khác) -> 503 như msgRoleNoRepo.
const msgCmodsNoRepo = "Chưa cấu hình kho phân quyền công ty"

// CompanyModules: phân hệ (module của danh mục) mà từng công ty được dùng, cho cột Phân hệ ở Quản lý công ty ->
// {modules: [{key, label}], companies: [{id, modules: [khoá module], custom}]}. Module được tính khi có ít nhất 1 tab được "view"
// trong trần HIỆU LỰC của công ty (như companyCeiling): có dòng trần riêng -> theo dòng đó (custom true); chưa có -> suy từ
// tinh_nang (custom false). Đọc theo lô: 1 lần công ty, 1 lần dòng trần. Chỉ super.
func (s *Service) CompanyModules(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if !a.IsSuper() {
		return nil, apperr.Forbidden(msgOnlyAdmins)
	}
	if s.cmods == nil {
		return nil, apperr.E(503, msgCmodsNoRepo)
	}
	cts, err := s.cmods.AllCompanies(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.cmods.CompanyCeilingRows(ctx)
	if err != nil {
		return nil, err
	}
	ceil := map[string]any{}
	for _, r := range rows {
		if id := jsval.Str(r.Val("cong_ty_id")); id != "" {
			ceil[id] = r.Val("quyen")
		}
	}
	mods := make([]any, len(cat.Modules))
	for i, m := range cat.Modules {
		mods[i] = omap.Of("key", m.Key, "label", m.Label)
	}
	view := actionBit["view"]
	out := make([]any, 0, len(cts))
	for _, ct := range cts {
		id := jsval.Str(ct.Val("id"))
		q, custom := ceil[id]
		var set Set
		if custom {
			set = expand(q)
		} else {
			set = legacyCompany(ct.Val("tinh_nang"))
		}
		keys := []any{}
		for _, m := range cat.Modules {
			if set.any(m.Key, view) {
				keys = append(keys, m.Key)
			}
		}
		out = append(out, omap.Of("id", id, "modules", keys, "custom", custom))
	}
	return omap.Of("modules", mods, "companies", out), nil
}
