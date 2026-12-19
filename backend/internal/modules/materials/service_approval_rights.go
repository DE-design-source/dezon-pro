package materials

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Duyệt sản phẩm theo phân cấp (chỉ bản Go, roadmap M14.6, migration 0051):
//   - quản trị hệ thống (super): luôn duyệt được và giao được quyền duyệt (sp_duyet) cho nhân viên;
//   - admin công ty: chỉ khi super đã giao (users.duoc_duyet_sp) - khi đó duyệt và giao tiếp được;
//   - nhân viên: chỉ khi có quyền sp_duyet (bỏ ngoại lệ "chưa cấu hình gì thì được duyệt" của spPerms_); không giao được.
// Công ty hiện hành KHÔNG phải công ty chính (có công ty chính khác): chỉ super duyệt / giao duyệt (duyệt xong SP lên kho Dezon);
// admin, nhân viên công ty đó chỉ xem trạng thái. Công ty chính giữ luật trên.
// spMyPerms / SpPerms giữ nguyên như bản Node (đầu ra đóng băng); quyền duyệt thật đọc ở đây.

const msgKhongDuyet = "Tài khoản không có quyền duyệt sản phẩm"

var _ contracts.ApprovalChecker = (*Service)(nil)

// SpApprovalRights: duyet = được duyệt / bỏ duyệt sản phẩm; giaoDuyet = được cấp quyền sp_duyet cho nhân viên.
func (s *Service) SpApprovalRights(ctx context.Context, a *actor.Actor) (duyet, giaoDuyet bool, err error) {
	if a == nil {
		return false, false, nil
	}
	if a.R == "super" {
		return true, true, nil
	}
	if con, err := s.laCongTyCon(ctx, a); err != nil || con {
		return false, false, err
	}
	u, err := s.users.GetByID(ctx, a.UID)
	if err != nil || u == nil {
		return false, false, err
	}
	if a.R == "admin" {
		ok := u.Val("duoc_duyet_sp") == true
		return ok, ok, nil
	}
	for _, p := range s.userFmt.PermsArr(u.Val("perms")) {
		if p == "sp_duyet" {
			return true, false, nil
		}
	}
	return false, false, nil
}

// laCongTyCon: công ty hiện hành (tenant, không có thì công ty của a) có trong danh mục, không mang cờ la_cong_ty_chinh,
// và hệ thống có công ty chính. Không xác định được công ty / chưa có công ty chính -> false (giữ luật cũ).
func (s *Service) laCongTyCon(ctx context.Context, a *actor.Actor) (bool, error) {
	t := tenant.TenantID(ctx)
	if !jsval.Truthy(t) {
		t = a.CT
	}
	if !jsval.Truthy(t) {
		return false, nil
	}
	// NoScope: đọc cờ của chính công ty hiện hành (lọc tường minh theo id) và công ty chính (khác công ty hiện hành)
	me, err := s.repo.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,la_cong_ty_chinh", Filter: database.Eq("id", t), Limit: 1, NoScope: true})
	if err != nil || len(me) == 0 || me[0].Val("la_cong_ty_chinh") == true {
		return false, err
	}
	dz, err := s.repo.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil {
		return false, err
	}
	return len(dz) > 0, nil
}

// SpApprovalRightsOut: GET /product-approval-rights -> {duyet, giaoDuyet}.
func (s *Service) SpApprovalRightsOut(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	duyet, giao, err := s.SpApprovalRights(ctx, a)
	if err != nil {
		return nil, err
	}
	return omap.Of("duyet", duyet, "giaoDuyet", giao), nil
}

// ChuaDuyet (contracts.ApprovalChecker): mã có trong danh mục của công ty trong ctx mà chưa dòng nào được duyệt.
func (s *Service) ChuaDuyet(ctx context.Context, ma string) (bool, error) {
	ma = strings.TrimSpace(ma)
	if ma == "" {
		return false, nil
	}
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "id,da_duyet", Filter: database.Eq("ma_sp", ma), Limit: 50})
	if err != nil || len(rows) == 0 {
		return false, err
	}
	for _, r := range rows {
		if r.Val("da_duyet") == true {
			return false, nil
		}
	}
	return true, nil
}
