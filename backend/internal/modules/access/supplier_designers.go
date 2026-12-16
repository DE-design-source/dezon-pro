package access

// Đơn vị thiết kế của tài khoản nhà cung cấp (phiếu IT #115, migration 0096): trang QS > Đơn vị thiết kế của tài khoản nhà cung cấp
// mặc định chỉ hiện kiến trúc sư / studio đã hợp tác (dự án được thấy - đã lọc ở server, đối tác ghi ở hồ sơ nhà cung cấp của mình)
// cộng danh sách tự chọn thêm ở tab "Kiến trúc sư, studio khác". Danh sách chọn thêm lưu trên dòng quyen_ncc của tài khoản
// (cột ntk_kts, ntk_studio). Route GET / PUT /api/v1/access/me/designers.

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	msgNtkShape   = `Danh sách đơn vị thiết kế phải có dạng {"kts": ["tên kiến trúc sư", ...], "studio": ["tên studio", ...]}`
	msgNtkSeller  = "Chỉ tài khoản nhà cung cấp mới lưu danh sách đơn vị thiết kế riêng"
	msgNtkMig     = "Chưa có cột danh sách đơn vị thiết kế của nhà cung cấp (migration 0096_supplier_designer_picks). "
	msgNtkTooMany = "Quá nhiều đơn vị thiết kế (tối đa 2000 mỗi loại)"
)

// designerPickRepo: tuỳ chọn của SupplierRepository (pgRepo cài) - đọc / ghi danh sách chọn thêm.
type designerPickRepo interface {
	DesignerPicks(ctx context.Context, congTyID, uid string) (*omap.Map, error)
	SaveDesignerPicks(ctx context.Context, congTyID, uid string, kts, studio []string, by, at string) (bool, error)
}

func (r *pgRepo) DesignerPicks(ctx context.Context, congTyID, uid string) (*omap.Map, error) {
	// NoScope: như SupplierScope, công ty ghi rõ trong filter
	return first(r.db.Select(ctx, tblNcc, database.SelectOpt{Select: "ntk_kts,ntk_studio", Filter: nccFilter(congTyID, uid),
		Limit: 1, NoScope: true}))
}

// SaveDesignerPicks: chỉ sửa dòng đã có (tài khoản nhà cung cấp luôn có dòng quyen_ncc); false = không có dòng.
func (r *pgRepo) SaveDesignerPicks(ctx context.Context, congTyID, uid string, kts, studio []string, by, at string) (bool, error) {
	row := omap.Of("ntk_kts", strsOut(kts), "ntk_studio", strsOut(studio), "nguoi_sua", by, "cap_nhat", at)
	up, err := r.db.Update(ctx, tblNcc, nccFilter(congTyID, uid), row, database.Opt{NoScope: true})
	return len(up) > 0, err
}

func ntkMigErr(err error) error {
	if err == nil {
		return nil
	}
	m := err.Error()
	if database.CodeOf(err) == "42703" || (strings.Contains(m, "does not exist") && (strings.Contains(m, "picked_") || strings.Contains(m, "ntk_"))) {
		return apperr.New(msgNtkMig + apperr.HDMig)
	}
	return nccMigErr(err)
}

func ntkList(v any) []string {
	arr, _ := v.([]any)
	raw := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			raw = append(raw, s)
		}
	}
	out := []string{}
	for _, x := range nccClean(raw) {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

// MyDesigners: {supplierAccount, suppliers: nhà cung cấp đã mở, kts: [tên], studio: [tên]} của người đang đăng nhập.
// Không phải tài khoản nhà cung cấp -> {supplierAccount: false, suppliers: [], kts: [], studio: []} (trang giữ như cũ).
func (s *Service) MyDesigners(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, msgNoAuth, "NOAUTH")
	}
	none := omap.Of("supplierAccount", false, "suppliers", []any{}, "kts", []any{}, "studio", []any{})
	if a.IsAdmin() || jsval.Str(a.CT) == "" {
		return none, nil
	}
	st, err := s.nccOfActor(ctx, a)
	if err != nil {
		return nil, err
	}
	if !st.seller {
		return none, nil
	}
	kts, studio := []string{}, []string{}
	if p, ok := s.ncc.(designerPickRepo); ok {
		r, err := p.DesignerPicks(ctx, jsval.Str(a.CT), jsval.Str(a.UID))
		if err != nil {
			return nil, ntkMigErr(err)
		}
		if r != nil {
			kts, studio = ntkList(r.Val("ntk_kts")), ntkList(r.Val("ntk_studio"))
		}
	}
	return omap.Of("supplierAccount", true, "suppliers", strsOut(st.list), "kts", strsOut(kts), "studio", strsOut(studio)), nil
}

// SetMyDesigners: ghi đè danh sách chọn thêm (kts, studio: mảng tên; null / thiếu = []) của tài khoản nhà cung cấp đang đăng nhập;
// tài khoản khác -> 403. Trả như MyDesigners.
func (s *Service) SetMyDesigners(ctx context.Context, a *actor.Actor, kts, studio any) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, msgNoAuth, "NOAUTH")
	}
	parse := func(v any) ([]string, error) {
		if jsval.IsNullish(v) {
			return []string{}, nil
		}
		arr, ok := v.([]any)
		if !ok {
			return nil, apperr.BadRequest(msgNtkShape)
		}
		for _, x := range arr {
			if _, ok := x.(string); !ok {
				return nil, apperr.BadRequest(msgNtkShape)
			}
		}
		out := ntkList(arr)
		if len(out) > nccMax {
			return nil, apperr.BadRequest(msgNtkTooMany)
		}
		return out, nil
	}
	k, err := parse(kts)
	if err != nil {
		return nil, err
	}
	st, err := parse(studio)
	if err != nil {
		return nil, err
	}
	if a.IsAdmin() || jsval.Str(a.CT) == "" {
		return nil, apperr.Forbidden(msgNtkSeller)
	}
	cur, err := s.nccOfActor(ctx, a)
	if err != nil {
		return nil, err
	}
	if !cur.seller {
		return nil, apperr.Forbidden(msgNtkSeller)
	}
	p, ok := s.ncc.(designerPickRepo)
	if !ok {
		return nil, apperr.New(msgNtkMig + apperr.HDMig)
	}
	saved, err := p.SaveDesignerPicks(ctx, jsval.Str(a.CT), jsval.Str(a.UID), k, st, a.U, s.now())
	if err != nil {
		return nil, ntkMigErr(err)
	}
	if !saved {
		return nil, apperr.Forbidden(msgNtkSeller)
	}
	return s.MyDesigners(ctx, a)
}
