package auth

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tài khoản Mod của Dezon Pro (migration 0091): users.mod_he_thong, không thuộc công ty nào (cong_ty_id rỗng). Mỗi request Mod làm
// việc trong đúng một công ty được giao, coi như nhân viên của công ty đó: SessionActor đặt Actor.CT = công ty được giao đầu tiên
// (không bao giờ để rỗng: tầng dữ liệu không lọc khi không có công ty), middleware.ActorOf đổi sang công ty ở header x-view-company.
// Chỉ tính công ty đang hoạt động và còn hạn; không còn công ty nào thì không đăng nhập được, phiên đang mở cũng hết hiệu lực.

const msgModNoCompany = "Tài khoản Mod chưa được giao công ty nào đang hoạt động — liên hệ quản trị Dezon Pro"

// isMod: dòng users là tài khoản Mod.
func isMod(u *omap.Map) bool { return u != nil && u.Val("mod_he_thong") == true }

// modCompanies: công ty Mod u đang vào được (ctOut của CompanyReader), theo thứ tự tên.
func (s *Service) modCompanies(ctx context.Context, u *omap.Map) ([]*omap.Map, error) {
	ids, err := s.repo.ModCompanyIDs(ctx, u.Val("id"), u.Val("mod_tat_ca_ct") == true)
	if err != nil {
		return nil, err
	}
	out := make([]*omap.Map, 0, len(ids))
	for _, id := range ids {
		ct, err := s.companies.GetCongTy(ctx, id)
		if err != nil {
			return nil, err
		}
		if ct != nil && jsval.Truthy(ct.Val("active")) && !s.companies.HetHan(ct) {
			out = append(out, ct)
		}
	}
	return out, nil
}

func companyIDs(cts []*omap.Map) []any {
	ids := make([]any, len(cts))
	for i, ct := range cts {
		ids[i] = ct.Val("id")
	}
	return ids
}

// modOut: phần thêm vào thông tin đăng nhập của Mod: danh sách công ty để chọn (không kèm thông tin khác của công ty) và
// modTatCaCt = được giao mọi công ty (giao diện dùng để cho Mod giao "Tất cả công ty" khi tạo Mod khác).
func modOut(u *omap.Map, cts []*omap.Map) *omap.Map {
	list := make([]any, len(cts))
	for i, ct := range cts {
		list[i] = omap.Of("id", ct.Val("id"), "ten", ct.Val("ten"), "ma", ct.Val("ma"))
	}
	return omap.Of("mod", true, "modCongTy", list, "modTatCaCt", u.Val("mod_tat_ca_ct") == true)
}

// modMe (Me): công ty đang làm việc của Mod (Actor.CT của request) + danh sách công ty được giao.
func (s *Service) modMe(ctx context.Context, a *actor.Actor, u *omap.Map) (*omap.Map, *omap.Map, error) {
	cts, err := s.modCompanies(ctx, u)
	if err != nil {
		return nil, nil, err
	}
	for _, ct := range cts {
		if jsval.ToString(ct.Val("id")) == jsval.ToString(a.CT) {
			return ct, modOut(u, cts), nil
		}
	}
	return nil, nil, apperr.New(msgBadSession)
}
