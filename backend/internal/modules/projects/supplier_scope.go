package projects

// Tài khoản nhà cung cấp (migration 0084, phiếu IT #104): danh sách dự án (GET /projects, getProjects, bootstrap) chỉ còn dự án do
// chính tài khoản tạo (du_an.nguoi_tao) hoặc có dòng bóc tách (db_bao_gia.nha_cung_cap) của nhà cung cấp đã mở.
// Access báo qua tuỳ chọn HidesRow của contracts.OwnerRules (như userRuler).

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type rowHider interface{ HidesRow(owner string) bool }

// lineSupplierLister: tuỳ chọn của Repository (pgRepo cài): cặp {ma_du_an, nha_cung_cap} của mọi dòng bóc tách trong công ty.
// Kho không cài -> chỉ còn dự án tự tạo.
type lineSupplierLister interface {
	LineSuppliers(ctx context.Context) ([]*omap.Map, error)
}

// ponytail: đọc mọi dòng bóc tách mỗi lần tài khoản nhà cung cấp mở danh sách; thêm bảng tóm tắt NCC theo dự án nếu chậm.
func (r *pgRepo) LineSuppliers(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: "ma_du_an,nha_cung_cap"})
}

// duAnThay: mã dự án người xem a được thấy; limited = false -> không giới hạn (không phải tài khoản nhà cung cấp).
func (s *Service) duAnThay(ctx context.Context, a *actor.Actor) (map[string]bool, bool, error) {
	if s.access == nil || a == nil {
		return nil, false, nil
	}
	r, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil {
		return nil, false, err
	}
	h, ok := r.(rowHider)
	if !ok {
		return nil, false, nil
	}
	mo := map[string]bool{}
	rows, err := s.repo.ListProjects(ctx)
	if err != nil {
		return nil, false, err
	}
	me := strings.TrimSpace(a.U)
	for _, p := range rows {
		if me != "" && strings.EqualFold(strings.TrimSpace(jsval.S(p.Val("nguoi_tao"))), me) {
			mo[jsval.S(p.Val("ma_da"))] = true
		}
	}
	if l, ok := s.repo.(lineSupplierLister); ok {
		ls, err := l.LineSuppliers(ctx)
		if err != nil {
			return nil, false, err
		}
		for _, x := range ls {
			if !h.HidesRow(contracts.OwnerKey("", jsval.S(x.Val("nha_cung_cap")))) {
				mo[jsval.S(x.Val("ma_du_an"))] = true
			}
		}
	}
	return mo, true, nil
}

// locDuAn: bỏ dự án (dạng projToObj) không thuộc mo.
func locDuAn(list []any, mo map[string]bool) []any {
	out := []any{}
	for _, p := range list {
		if m := jsval.AsMap(p); m != nil && mo[jsval.S(m.Val("maDA"))] {
			out = append(out, p)
		}
	}
	return out
}

// GetProjectsFor: GetProjects cho người xem a (tài khoản nhà cung cấp: chỉ dự án được thấy).
func (s *Service) GetProjectsFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	list, err := s.GetProjects(ctx)
	if err != nil {
		return nil, err
	}
	mo, limited, err := s.duAnThay(ctx, a)
	if err != nil || !limited {
		return list, err
	}
	return locDuAn(list, mo), nil
}
