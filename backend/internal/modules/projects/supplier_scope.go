package projects

// Mức theo thương hiệu: người xem có mức MẶC ĐỊNH "Ẩn" (contracts.OwnerRules cài supplierAccounter, SupplierAccount() == true) chỉ
// còn dự án (GET /projects, getProjects, bootstrap) do chính mình tạo (du_an.nguoi_tao) hoặc có ít nhất một dòng bóc tách
// (db_bao_gia.thuong_hieu) mà thương hiệu không bị ẩn (tuỳ chọn HidesRow, như userRuler). Mặc định "Thấy" / "Thấy, có giá": không
// lọc dự án. Dòng bóc tách trong dự án không bị bỏ, chỉ ẩn giá (owner_scope.go).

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

// supplierAccounter: tuỳ chọn của contracts.OwnerRules (access): mức mặc định của người xem là "Ẩn".
type supplierAccounter interface{ SupplierAccount() bool }

// lineSupplierLister: tuỳ chọn của Repository (pgRepo cài): cặp {ma_du_an, thuong_hieu} của mọi dòng bóc tách trong công ty.
// Kho không cài -> chỉ còn dự án tự tạo.
type lineSupplierLister interface {
	LineSuppliers(ctx context.Context) ([]*omap.Map, error)
}

// ponytail: đọc mọi dòng bóc tách mỗi lần người xem mặc định "Ẩn" mở danh sách; thêm bảng tóm tắt thương hiệu theo dự án nếu chậm.
func (r *pgRepo) LineSuppliers(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: "ma_du_an,thuong_hieu"})
}

// duAnThay: mã dự án người xem a được thấy; limited = false -> không giới hạn (mức mặc định không phải "Ẩn").
func (s *Service) duAnThay(ctx context.Context, a *actor.Actor) (map[string]bool, bool, error) {
	return s.duAnThayTu(ctx, a, s.repo.ListProjects)
}

// duAnThayTu: duAnThay với danh sách dự án lấy từ doc (cần cột ma_da, nguoi_tao); chỉ gọi doc khi phải lọc.
func (s *Service) duAnThayTu(ctx context.Context, a *actor.Actor, doc func(context.Context) ([]*omap.Map, error)) (map[string]bool, bool, error) {
	if s.access == nil || a == nil {
		return nil, false, nil
	}
	r, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil {
		return nil, false, err
	}
	sa, ok := r.(supplierAccounter)
	if !ok || !sa.SupplierAccount() {
		return nil, false, nil
	}
	h, _ := r.(rowHider)
	mo := map[string]bool{}
	rows, err := doc(ctx)
	if err != nil {
		return nil, false, err
	}
	me := strings.TrimSpace(a.U)
	for _, p := range rows {
		if me != "" && strings.EqualFold(strings.TrimSpace(jsval.S(p.Val("nguoi_tao"))), me) {
			mo[jsval.S(p.Val("ma_da"))] = true
		}
	}
	if l, ok := s.repo.(lineSupplierLister); ok && h != nil {
		ls, err := l.LineSuppliers(ctx)
		if err != nil {
			return nil, false, err
		}
		for _, x := range ls {
			if !h.HidesRow(contracts.OwnerKey("", jsval.S(x.Val("thuong_hieu")))) {
				mo[jsval.S(x.Val("ma_du_an"))] = true
			}
		}
	}
	return mo, true, nil
}

// VisibleProjects (contracts.ProjectVisibility): dự án của GetProjectsFor (cùng phép lọc duAnThay, cùng thứ tự), chỉ đọc cột cần.
// supplier = true chỉ với người xem mặc định "Ẩn" (danh sách bị lọc); nhân viên mặc định "Thấy" có mức riêng từng thương hiệu: false.
func (s *Service) VisibleProjects(ctx context.Context, a *actor.Actor) ([]contracts.ProjectBrief, bool, error) {
	rows, err := s.repo.ListProjectBriefs(ctx)
	if err != nil {
		return nil, false, err
	}
	mo, limited, err := s.duAnThayTu(ctx, a, func(context.Context) ([]*omap.Map, error) { return rows, nil })
	if err != nil {
		return nil, false, err
	}
	list := make([]contracts.ProjectBrief, 0, len(rows))
	for _, r := range rows {
		if ma := jsval.S(r.Val("ma_da")); !limited || mo[ma] {
			list = append(list, contracts.ProjectBrief{MaDA: ma, Ten: jsval.S(r.Val("ten_du_an")), TenBanNhap: jsval.S(r.Val("ten_ban_nhap"))})
		}
	}
	return list, limited, nil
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

var (
	_ contracts.ProjectViewer = (*Service)(nil)
	_ contracts.ProjectLister = (*Service)(nil)
)

// GetProjectFor: GetProject cho người xem a (mức mặc định "Ẩn": chỉ dự án được thấy), hỗ trợ dự án Dezon chia sẻ (dungChung: true).
func (s *Service) GetProjectFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	p, err := s.GetProject(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if p != nil {
		mo, limited, err := s.duAnThay(ctx, a)
		if err != nil {
			return nil, err
		}
		if limited && !mo[jsval.S(p.Val("maDA"))] {
			return nil, nil
		}
		return p, nil
	}
	ctx2, sh, ok, err := s.SharedProject(ctx, a, maDA)
	if err != nil || !ok {
		return nil, err
	}
	rows, err := s.repo.FindProject(ctx2, maDA)
	if err != nil || len(rows) == 0 || rows[0] == nil {
		return nil, err
	}
	return shareObj(rows[0], sh), nil
}

// GetProjectsFor: GetProjects cho người xem a (mức mặc định "Ẩn": chỉ dự án được thấy), dự án của mình thêm "duyetDS"
// (project_reviews.go), nối dự án Dezon được chia sẻ + dự án chung ở cuối (shared_project.go, shared_peer.go).
func (s *Service) GetProjectsFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	own, err := s.GetProjects(ctx)
	if err != nil {
		return nil, err
	}
	mo, limited, err := s.duAnThay(ctx, a)
	if err != nil {
		return own, err
	}
	list := own
	if limited {
		list = locDuAn(own, mo)
	}
	return s.withShared(ctx, a, own, list)
}
