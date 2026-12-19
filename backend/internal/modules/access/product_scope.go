package access

// N60: phạm vi Danh sách sản phẩm theo tài khoản (bảng user_product_scopes, migration 0097; code: pham_vi_san_pham).
// Quản trị viên đặt cho mỗi tài khoản nhân viên (kể cả Admin phụ): mode all (mọi sản phẩm) | own (chỉ sản phẩm của công ty do chính
// tài khoản đó nhập) | none (không thấy sản phẩm nào); dezon = có thấy dòng Kho SP Dezon hay không. Không có dòng = all + dezon true.
// Super, admin công ty, Mod Dezon Pro không bị giới hạn. Cài contracts.ProductScopeReader; module materials cắt danh mục theo đó.
// Route GET / PUT /api/v1/users/:id/product-scope (ai sửa được như /users/:id/brand-access).

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Thông báo lỗi của phạm vi sản phẩm.
const (
	msgPScopeMode   = "Phạm vi sản phẩm phải là all, own hoặc none"
	msgPScopeDezon  = "Thấy Kho SP Dezon phải là true hoặc false"
	msgPScopeStaff  = "Chỉ đặt phạm vi sản phẩm cho tài khoản nhân viên"
	msgPScopeExceed = "Bạn chỉ cấp được phạm vi sản phẩm trong phạm vi của mình"
	msgPScopeMig    = "Chưa có bảng phạm vi sản phẩm (migration 0097_user_product_scopes). "
)

const (
	tblPScope      = "pham_vi_san_pham"
	pscopeCacheKey = "access.pscope:"
)

// ProductScopeRepository: kho phạm vi sản phẩm. Service dùng Repo (hoặc kho thương hiệu / người tạo) nếu nó cài interface này.
type ProductScopeRepository interface {
	// ProductScope: dòng {che_do, thay_dezon} của tài khoản uid trong công ty; nil = chưa có dòng (all + dezon true).
	ProductScope(ctx context.Context, congTyID, uid string) (*omap.Map, error)
	// SaveProductScope: ghi đè (chưa có thì thêm) dòng của tài khoản uid.
	SaveProductScope(ctx context.Context, congTyID, uid, mode string, dezon bool, by, at string) error
	// DeleteProductScope: xoá dòng của tài khoản uid (về mặc định).
	DeleteProductScope(ctx context.Context, uid string) error
}

var _ contracts.ProductScopeReader = (*Service)(nil)

var pscopeAll = contracts.ProductScope{Mode: "all", Dezon: true}

func (s *Service) pscopeRepo() ProductScopeRepository {
	for _, x := range []any{s.repo, s.brands, s.owners} {
		if r, ok := x.(ProductScopeRepository); ok {
			return r
		}
	}
	return nil
}

// pscopeState: phạm vi của tài khoản uid ở công ty ct (bộ đệm theo request). Chưa có bảng (chưa migrate) = chưa ai đặt = all.
func (s *Service) pscopeState(ctx context.Context, uid, ct string) (contracts.ProductScope, error) {
	repo := s.pscopeRepo()
	if repo == nil || uid == "" || ct == "" {
		return pscopeAll, nil
	}
	key := pscopeCacheKey + uid + "|" + ct
	if v, ok := reqcache.Get(ctx, key); ok {
		return v.(contracts.ProductScope), nil
	}
	r, err := repo.ProductScope(ctx, ct, uid)
	if err != nil && !pscopeNoTable(err) {
		return contracts.ProductScope{}, err
	}
	out := pscopeAll
	if r != nil {
		if m := jsval.Str(r.Val("che_do")); m == "own" || m == "none" {
			out.Mode = m
		}
		if d, ok := r.Val("thay_dezon").(bool); ok {
			out.Dezon = d
		}
	}
	reqcache.Set(ctx, key, out)
	return out, nil
}

// ProductScopeOf (contracts.ProductScopeReader): phạm vi sản phẩm của người đang đăng nhập.
func (s *Service) ProductScopeOf(ctx context.Context, a *actor.Actor) (contracts.ProductScope, error) {
	if a == nil || a.IsAdmin() || a.Mod {
		return pscopeAll, nil
	}
	return s.pscopeState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
}

func pscopeOut(p contracts.ProductScope) *omap.Map {
	m := p.Mode
	if m == "" {
		m = "all"
	}
	return omap.Of("mode", m, "dezon", p.Dezon)
}

// pscopeTarget: tài khoản đích (ai xem / sửa được như /users/:id/brand-access); khác công ty đang làm việc -> 404.
func (s *Service) pscopeTarget(ctx context.Context, a *actor.Actor, id string, write bool) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, write)
	if err != nil {
		var e *apperr.AppError
		if apperr.As(err, &e) && e.Msg == msgOtherCompany {
			return nil, apperr.NotFound(msgNoUser)
		}
		return nil, err
	}
	if a.IsSuper() {
		if cur := jsval.Str(tenant.TenantID(ctx)); cur != "" && cur != jsval.Str(u.Val("cong_ty_id")) {
			return nil, apperr.NotFound(msgNoUser)
		}
	}
	return u, nil
}

// pscopeStaff: tài khoản đặt được phạm vi (nhân viên / Admin phụ có công ty; không phải admin, super, Mod).
func pscopeStaff(u *omap.Map) bool {
	r := roleOf(u)
	return r != "admin" && r != "super" && u.Val("mod_he_thong") != true && jsval.Str(u.Val("cong_ty_id")) != ""
}

// ProductScope: GET /users/:id/product-scope -> {mode, dezon}. Admin công ty / super / Mod: all + true.
func (s *Service) ProductScope(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	u, err := s.pscopeTarget(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	if !pscopeStaff(u) {
		return pscopeOut(pscopeAll), nil
	}
	p, err := s.pscopeState(ctx, jsval.Str(u.Val("id")), jsval.Str(u.Val("cong_ty_id")))
	if err != nil {
		return nil, err
	}
	return pscopeOut(p), nil
}

func pscopeRank(p contracts.ProductScope) int {
	switch p.Mode {
	case "none":
		return 0
	case "own":
		return 1
	}
	return 2
}

// pscopeWithin: want không rộng hơn mine (mode none coi như không thấy Kho Dezon).
func pscopeWithin(want, mine contracts.ProductScope) bool {
	if pscopeRank(want) > pscopeRank(mine) {
		return false
	}
	wantDezon := want.Dezon && want.Mode != "none"
	return !wantDezon || (mine.Dezon && mine.Mode != "none")
}

// SetProductScope: PUT /users/:id/product-scope {mode, dezon} -> như GET. mode bắt buộc (all | own | none); dezon thiếu / null = true.
// all + dezon true = xoá dòng. Admin phụ chỉ cấp trong phạm vi của mình (giữ nguyên phạm vi đích đang có thì được) -> 403.
func (s *Service) SetProductScope(ctx context.Context, a *actor.Actor, id string, mode, dezon any) (*omap.Map, error) {
	u, err := s.pscopeTarget(ctx, a, id, true)
	if err != nil {
		return nil, err
	}
	if !pscopeStaff(u) {
		return nil, apperr.BadRequest(msgPScopeStaff)
	}
	m, _ := mode.(string)
	if m != "all" && m != "own" && m != "none" {
		return nil, apperr.BadRequest(msgPScopeMode)
	}
	want := contracts.ProductScope{Mode: m, Dezon: true}
	if !jsval.IsNullish(dezon) {
		d, ok := dezon.(bool)
		if !ok {
			return nil, apperr.BadRequest(msgPScopeDezon)
		}
		want.Dezon = d
	}
	ct, uid := jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id"))
	if a.IsSubAdmin() {
		mine, err := s.ProductScopeOf(ctx, a)
		if err != nil {
			return nil, err
		}
		if !pscopeWithin(want, mine) {
			cur, err := s.pscopeState(ctx, uid, ct)
			if err != nil {
				return nil, err
			}
			if cur != want {
				return nil, apperr.Forbidden(msgPScopeExceed)
			}
		}
	}
	repo := s.pscopeRepo()
	if repo == nil {
		return nil, apperr.New(msgPScopeMig + apperr.HDMig)
	}
	if want == pscopeAll {
		err = repo.DeleteProductScope(ctx, uid)
	} else {
		err = repo.SaveProductScope(ctx, ct, uid, want.Mode, want.Dezon, a.U, s.now())
	}
	if pscopeNoTable(err) {
		return nil, apperr.New(msgPScopeMig + apperr.HDMig)
	}
	if err != nil {
		return nil, err
	}
	reqcache.Forget(ctx, pscopeCacheKey)
	return pscopeOut(want), nil
}

// pscopeNoTable: database chưa chạy migration 0097. Bảng không có trong danh mục cột của tầng dữ liệu báo PGRST205 (không phải
// 42P01, mã đó chỉ có khi bảng mất sau lúc nạp danh mục).
func pscopeNoTable(err error) bool {
	switch database.CodeOf(err) {
	case "42P01", "PGRST205":
		return true
	}
	return false
}
