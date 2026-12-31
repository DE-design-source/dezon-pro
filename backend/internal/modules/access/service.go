// Package access: phân quyền 3 cấp (roadmap N21). Quản trị hệ thống (super) đặt TRẦN quyền cho từng công ty và từng
// quản trị công ty; quản trị công ty cấp cho nhân viên tập con quyền của chính mình. Quyền theo Module > Tab > Thao tác
// (danh mục: catalog.json). Quyền thực = giao các cấp, tính lúc đọc:
//
//	công ty  = dòng trần công ty (phan_quyen.tai_khoan_id null) hoặc, chưa có dòng, suy từ companies.features
//	admin    = công ty ∩ dòng của admin (chưa có dòng = mọi thứ trong trần công ty)
//	nhân viên = công ty ∩ dòng của nhân viên ∩ quyền thực của admin đã cấp (nguoi_cap là admin cùng công ty);
//	           chưa có dòng = công ty ∩ suy từ users.permissions
//	subadmin = như nhân viên (nhãn giao diện "Admin", M14.7)
//	super    = mọi thứ
//
// Người cấp là subadmin cùng công ty: dòng của nhân viên còn giao thêm quyền THỰC của subadmin (tính đệ quy, chống vòng,
// sâu quá maxGranterDepth hoặc gặp vòng = rỗng). Subadmin chỉ xem / phân quyền nhân viên công ty mình (đọc được cả chính
// mình), chỉ trong quyền thực của mình, không đặt null (theo mặc định cũ) và không chạm nhân viên có quyền vượt mình.
//
// Mục nhỏ trong tab (cấp 4, catalog.json "items"): mặc định theo quyền tab, chỉ lưu phần bị bỏ ở khoá "!" của module trong grants
// {"qs": {"boc": ["view","edit"], "!": {"boc": {"chietKhau": ["view","edit"]}}}}. Giao các cấp = hợp danh sách bỏ. Người cấp bị bỏ
// mục nào thì dòng nó lưu cho nhân viên tự bỏ luôn mục đó (prepare). Hỏi bằng ItemDenied / SecureHidden (contracts.ItemChecker).
//
// Duyệt sản phẩm (M14.6: users.duoc_duyet_sp, quyền sp_duyet) và duyệt sửa dự án KHÔNG thuộc ma trận này.
// Chỉ bản Go: REST /api/v1/access/..., /companies/:id/access, /users/:id/access (không có hàm /api/:fn).
package access

import (
	"context"
	"slices"
	"strings"
	"sync/atomic"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Thông báo lỗi.
const (
	msgNoAuth       = "Chưa đăng nhập"
	msgNoCompany    = "Không tìm thấy công ty"
	msgNoUser       = "Không tìm thấy tài khoản"
	msgSuperTarget  = "Không phân quyền cho tài khoản quản trị hệ thống (luôn có mọi quyền)"
	msgUserNoCt     = "Tài khoản chưa gắn với công ty nào"
	msgOtherCompany = "Chỉ phân quyền được cho tài khoản trong công ty của bạn"
	msgAdminTarget  = "Chỉ quản trị hệ thống mới phân quyền được cho quản trị công ty"
	msgOnlyAdmins   = "Không có quyền phân quyền"
	msgExceed       = "Không cấp được quyền vượt quá quyền của bạn: "
	msgMig          = "Chưa có bảng phân quyền (migration 0052_access_grants). "
	msgNoGrants     = "Thiếu grants (gửi null để bỏ phân quyền riêng)"
)

// Thông báo lỗi của vai trò subadmin (nhãn "Admin", M14.7).
const (
	msgSubTarget     = "Admin chỉ phân quyền được cho tài khoản nhân viên khác trong công ty"
	msgSubScopeWider = "Admin bị giới hạn khách hàng chỉ quản lý được nhân viên có phạm vi khách nằm trong phạm vi của mình"
	msgSubNoDefault  = "Admin phải chọn quyền cụ thể, không đặt được theo mặc định cũ"
	msgTargetExceed  = "Tài khoản này có quyền vượt quá quyền của bạn: "
)

// maxGranterDepth: số cấp người cấp là subadmin tối đa khi tính quyền thực (sâu hơn = rỗng).
const maxGranterDepth = 3

// Deps: do internal/server/routes.go truyền vào. Repo chỉ dùng trong test (bỏ trống = Postgres).
type Deps struct {
	DB   *database.DB
	Cfg  *config.Config
	Repo Repository
	// OwnerRepo: kho quyền theo người tạo; bỏ trống = Repo nếu Repo cài OwnerRepository, không thì Postgres khi có DB.
	OwnerRepo OwnerRepository
	// BrandRepo: kho mức xem theo thương hiệu; bỏ trống = Repo nếu Repo cài BrandRepository, không thì Postgres khi có DB.
	BrandRepo BrandRepository
	// RoleRepo: kho vai trò tự tạo; bỏ trống = Repo nếu Repo cài RoleRepository, không thì Postgres khi có DB.
	RoleRepo RoleRepository
	// ShareRepo: kho chia sẻ dữ liệu của công ty chính; bỏ trống = Repo nếu Repo cài ShareRepository, không thì Postgres khi có DB.
	ShareRepo ShareRepository
}

// Service: nghiệp vụ phân quyền 3 cấp; cài contracts.AccessChecker.
type Service struct {
	repo   Repository
	owners OwnerRepository // quyền theo người tạo (owner.go); nil = không có luật nào
	brands BrandRepository // mức xem theo thương hiệu (supplier.go); nil = không giới hạn theo thương hiệu
	roles  RoleRepository  // vai trò tự tạo (roles.go); nil = không có vai trò nào
	shares ShareRepository // chia sẻ dữ liệu của công ty chính (dezon_share.go); nil = không chia sẻ gì
	// cmods: đọc lô cho cột Phân hệ (service_company_modules.go); nil = không đọc được
	cmods  CompanyModulesRepository
	now    func() string
	scopes contracts.LeadScopeManager    // N25: phạm vi khách hàng Kinh doanh (sales); nil = không kiểm
	ctypes contracts.CompanyTypeChecker  // loại công ty tự thêm (settings, roles.go); nil = chỉ nhận loại có sẵn
	nc     contracts.NewCompanyDefaulter // chia sẻ Dezon mặc định theo loại = trần của công ty (settings, dezon_share.go); nil = không có trần

	mainNcc atomic.Pointer[mainNccCache] // nhà cung cấp của kho công ty chính (dezon_share_own.go)
}

// SetLeadScopeManager (N25): nối sales sau khi dựng (access dựng trước sales trong routes.go).
func (s *Service) SetLeadScopeManager(m contracts.LeadScopeManager) { s.scopes = m }

// SetNewCompanyDefaulter: nối settings sau khi dựng (settings dựng sau access trong routes.go); trần chia sẻ Dezon theo loại công ty.
func (s *Service) SetNewCompanyDefaulter(d contracts.NewCompanyDefaulter) { s.nc = d }

var (
	_ contracts.AccessChecker      = (*Service)(nil)
	_ contracts.AccessGranter      = (*Service)(nil)
	_ contracts.ItemChecker        = (*Service)(nil)
	_ contracts.CatChecker         = (*Service)(nil)
	_ contracts.OwnerChecker       = (*Service)(nil)
	_ contracts.CreatorNameChecker = (*Service)(nil)
	_ contracts.CustomRoleReader   = (*Service)(nil)
	_ contracts.UserAccessDropper  = (*Service)(nil)
	_ contracts.StaffRoleChecker   = (*Service)(nil)
	_ contracts.RoleCompanyChecker = (*Service)(nil)
	_ contracts.DezonShareReader   = (*Service)(nil)

	_ contracts.CompanyCeilingSetter = (*Service)(nil)
)

// New tạo service.
func New(d Deps) *Service {
	repo := d.Repo
	if repo == nil {
		repo = NewRepository(d.DB)
	}
	owners := d.OwnerRepo
	if owners == nil {
		if o, ok := repo.(OwnerRepository); ok {
			owners = o
		} else if d.DB != nil {
			owners = &pgRepo{db: d.DB}
		}
	}
	brands := d.BrandRepo
	if brands == nil {
		if o, ok := repo.(BrandRepository); ok {
			brands = o
		} else if d.DB != nil {
			brands = &pgRepo{db: d.DB}
		}
	}
	roles := d.RoleRepo
	if roles == nil {
		if o, ok := repo.(RoleRepository); ok {
			roles = o
		} else if d.DB != nil {
			roles = &pgRepo{db: d.DB}
		}
	}
	shares := d.ShareRepo
	if shares == nil {
		if o, ok := repo.(ShareRepository); ok {
			shares = o
		} else if d.DB != nil {
			shares = &pgRepo{db: d.DB}
		}
	}
	cmods, _ := repo.(CompanyModulesRepository)
	if cmods == nil && d.DB != nil {
		cmods = &pgRepo{db: d.DB}
	}
	return &Service{repo: repo, owners: owners, brands: brands, roles: roles, shares: shares, cmods: cmods, now: jsval.NowISO}
}

// ---------- tính quyền thực ----------

func roleOf(u *omap.Map) string {
	if r := jsval.Str(u.Val("role")); r != "" {
		return r
	}
	return "staff"
}

// companyCeiling: trần công ty (+ dòng thô, nil = chưa có dòng). Công ty không có -> nil, nil, nil.
func (s *Service) companyCeiling(ctx context.Context, ctID string) (Set, *omap.Map, error) {
	ct, err := s.repo.CompanyByID(ctx, ctID)
	if err != nil || ct == nil {
		return nil, nil, err
	}
	row, err := s.repo.GrantRow(ctx, ctID, "")
	if err != nil {
		return nil, nil, err
	}
	if row != nil {
		return expand(row.Val("quyen")), row, nil
	}
	return legacyCompany(ct.Val("tinh_nang")), nil, nil
}

// userEffective: quyền thực của tài khoản u (dòng users {id, role, perms, cong_ty_id}) + dòng phan_quyen thô của nó.
func (s *Service) userEffective(ctx context.Context, u *omap.Map) (Set, *omap.Map, error) {
	st, err := s.userState(ctx, u)
	return st.eff, st.row, err
}

// state: quyền thực + dòng riêng (nil = chưa có) + legacy (chưa phân quyền: không có dòng riêng lẫn dòng trần công ty).
// own: mục bị bỏ do dòng riêng và chuỗi người cấp, KHÔNG gồm trần công ty (trần luôn giao lại lúc đọc nên không chép vào dòng
// của người khác, tránh kẹt lại khi công ty được mở mục đó).
// Tài khoản gắn vai trò tự tạo (roleID khác rỗng, roles.go): eff = trần công ty ∩ quyền vai trò, row = {quyen: quyền vai trò}.
type state struct {
	eff      Set
	row      *omap.Map
	legacy   bool
	own      Set
	roleID   string
	roleName string
}

func (s *Service) userState(ctx context.Context, u *omap.Map) (state, error) {
	return s.userStateD(ctx, u, nil)
}

// userStateD: userState với seen = các tài khoản đang tính dở trên chuỗi người cấp (chống vòng khi người cấp là subadmin).
func (s *Service) userStateD(ctx context.Context, u *omap.Map, seen map[string]bool) (state, error) {
	role := roleOf(u)
	if role == "super" {
		return state{eff: fullSet()}, nil
	}
	ctID := jsval.Str(u.Val("cong_ty_id"))
	if ctID == "" {
		return state{eff: Set{}}, nil
	}
	ceil, ceilRow, err := s.companyCeiling(ctx, ctID)
	if err != nil || ceil == nil {
		return state{eff: Set{}}, err
	}
	// vai trò tự tạo: bỏ qua dòng riêng và chuỗi người cấp
	if rid := jsval.Str(u.Val("vai_tro_id")); rid != "" {
		return s.roleState(ctx, ceil, rid)
	}
	uid := jsval.Str(u.Val("id"))
	row, err := s.repo.GrantRow(ctx, ctID, uid)
	if err != nil {
		return state{}, err
	}
	legacy := row == nil && ceilRow == nil
	if role == "admin" {
		if row == nil {
			return state{eff: ceil, legacy: legacy}, nil
		}
		g := expand(row.Val("quyen"))
		return state{eff: intersect(ceil, g), row: row, own: g.onlyDenies()}, nil
	}
	if row == nil {
		return state{eff: intersect(ceil, legacyStaff(u.Val("perms"))), legacy: legacy}, nil
	}
	g := expand(row.Val("quyen"))
	eff, own := intersect(ceil, g), g.onlyDenies()
	// admin đã cấp bị thu bớt quyền -> nhân viên mất theo; người cấp là super / không còn là admin cùng công ty -> chỉ trần công ty
	// (admin bị xoá / hạ vai trò / chuyển công ty: FreezeGrantsBy đã cắt sẵn dòng của nhân viên theo quyền cuối của admin;
	// hạ xuống subadmin: ReleaseGrantsBy chuyển người cấp sang người hạ, không bị cắt tiếp theo quyền subadmin)
	if by := jsval.Str(row.Val("nguoi_cap")); by != "" && by != uid {
		g, err := s.repo.UserByID(ctx, by)
		if err != nil {
			return state{}, err
		}
		if g != nil && roleOf(g) == "admin" && jsval.Str(g.Val("cong_ty_id")) == ctID {
			gRow, err := s.granterRow(ctx, ctID, g)
			if err != nil {
				return state{}, err
			}
			if gRow != nil {
				gSet := expand(gRow.Val("quyen"))
				eff = intersect(eff, gSet)
				own.addDenies(gSet)
			}
		} else if g != nil && roleOf(g) == actor.RoleSubAdmin && jsval.Str(g.Val("cong_ty_id")) == ctID {
			// người cấp là subadmin: giao quyền THỰC của subadmin (kể cả khi nó chưa có dòng riêng); vòng / quá sâu = rỗng
			if seen[by] || len(seen) >= maxGranterDepth {
				eff = Set{}
			} else {
				next := make(map[string]bool, len(seen)+1)
				for k := range seen {
					next[k] = true
				}
				next[uid] = true
				gSt, err := s.userStateD(ctx, g, next)
				if err != nil {
					return state{}, err
				}
				eff = intersect(eff, gSt.eff)
				own.addDenies(gSt.own)
			}
		}
	}
	return state{eff: eff, row: row, own: own}, nil
}

// cacheKey: khoá bộ đệm theo request (reqcache) của quyền thực người đăng nhập.
const cacheKey = "access.eff:"

// actorState: quyền thực của người đăng nhập (super: mọi thứ, không đọc database). Tính 1 lần mỗi request khi context có
// bộ đệm (middleware.RequestContext); lần ghi phân quyền trong request bỏ bộ đệm (save).
func (s *Service) actorState(ctx context.Context, a *actor.Actor) (state, error) {
	if a.IsSuper() {
		return state{eff: fullSet()}, nil
	}
	uid := jsval.Str(a.UID)
	if uid == "" {
		return state{eff: Set{}}, nil
	}
	if v, ok := reqcache.Get(ctx, cacheKey+uid); ok {
		return v.(state), nil
	}
	u, err := s.repo.UserByID(ctx, uid)
	if err != nil || u == nil {
		return state{eff: Set{}}, err
	}
	if a.Mod { // Mod của Dezon Pro không thuộc công ty nào: quyền = trần công ty đang làm việc ∩ quyền vai trò
		u = u.Clone().Set("cong_ty_id", a.CT)
	}
	st, err := s.userState(ctx, u)
	if err != nil {
		return state{}, err
	}
	reqcache.Set(ctx, cacheKey+uid, st)
	return st, nil
}

// actorEffective: quyền thực của người đang đăng nhập.
func (s *Service) actorEffective(ctx context.Context, a *actor.Actor) (Set, error) {
	st, err := s.actorState(ctx, a)
	return st.eff, err
}

// Can: người đăng nhập có thao tác action ở module / tab không (contracts.AccessChecker). Super luôn true.
// tab "" hoặc "*" = ở ít nhất 1 tab của module. action "" = view.
func (s *Service) Can(ctx context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	if a == nil {
		return false, nil
	}
	if a.IsSuper() {
		return true, nil
	}
	if action == "" {
		action = "view"
	}
	bit := actionBit[action]
	if bit == 0 || modIdx[module] == nil {
		return false, nil
	}
	eff, err := s.actorEffective(ctx, a)
	if err != nil {
		return false, err
	}
	if tab == "" || tab == TabAll {
		return eff.any(module, bit), nil
	}
	return eff.get(module, tab)&bit != 0, nil
}

// UserCan: quyền thực của một tài khoản khác theo dòng users {id, role, perms, cong_ty_id, vai_tro_id} (contracts.UserAccessChecker).
// Dùng cho danh sách người được phép duyệt của Workbench; không ghi, lỗi database trả nguyên.
func (s *Service) UserCan(ctx context.Context, u *omap.Map, module, tab, action string) (bool, error) {
	if u == nil {
		return false, nil
	}
	if action == "" {
		action = "view"
	}
	bit := actionBit[action]
	if bit == 0 || modIdx[module] == nil {
		return false, nil
	}
	st, err := s.userState(ctx, u)
	if err != nil {
		return false, err
	}
	if tab == "" || tab == TabAll {
		return st.eff.any(module, bit), nil
	}
	return st.eff.get(module, tab)&bit != 0, nil
}

// LegacyAny: tài khoản chưa phân quyền theo N21 (không có dòng riêng, công ty không có dòng trần) và xem được ít nhất 1 tab
// của module -> true (contracts.AccessChecker). Cổng ghi của QS (accGate) chỉ dùng cho admin / subadmin để giữ cách cũ (vào được
// QS là ghi được); nhân viên cũ ghi theo Can (tab trong users.perms, legacyStaff).
// Super / a nil -> false.
func (s *Service) LegacyAny(ctx context.Context, a *actor.Actor, module string) (bool, error) {
	if a == nil || a.IsSuper() || modIdx[module] == nil {
		return false, nil
	}
	st, err := s.actorState(ctx, a)
	if err != nil {
		return false, err
	}
	return st.legacy && st.eff.any(module, actionBit["view"]), nil
}

// ItemDenied (contracts.ItemChecker): tài khoản có thao tác action ở tab nhưng mục nhỏ item của tab bị bỏ thao tác đó (bỏ "view" =
// bỏ mọi thao tác). Không có quyền tab / mục lạ / a nil / super -> false. Lỗi đọc quyền -> true (đóng).
func (s *Service) ItemDenied(ctx context.Context, a *actor.Actor, module, tab, item, action string) bool {
	if a == nil || a.IsSuper() || itemMask[module][itemID(tab, item)] == 0 {
		return false
	}
	if action == "" {
		action = "view"
	}
	bit := actionBit[action]
	eff, err := s.actorEffective(ctx, a)
	if err != nil {
		logger.Error("phân quyền", "đọc quyền mục nhỏ lỗi:", err.Error())
		return true
	}
	return eff.get(module, tab)&bit != 0 && eff.denied(module, itemID(tab, item))&(bit|actionBit["view"]) != 0
}

// SecureHidden (contracts.ItemChecker): nhóm số nhạy cảm secure của module bị ẩn với a - có mục nhóm đó bị bỏ "view" và không còn
// mục nào của nhóm xem được ở tab nào a xem được. a nil / super -> false. Lỗi đọc quyền -> true (đóng).
func (s *Service) SecureHidden(ctx context.Context, a *actor.Actor, module, secure string) bool {
	hidden, err := s.SecureHiddenErr(ctx, a, module, secure)
	if err != nil {
		logger.Error("phân quyền", "đọc quyền số nhạy cảm lỗi:", err.Error())
		return true
	}
	return hidden
}

// SecureHiddenErr (contracts.SecureReader): như SecureHidden, lỗi đọc quyền trả nguyên.
func (s *Service) SecureHiddenErr(ctx context.Context, a *actor.Actor, module, secure string) (bool, error) {
	m := modIdx[module]
	if a == nil || a.IsSuper() || m == nil || secure == "" {
		return false, nil
	}
	eff, err := s.actorEffective(ctx, a)
	if err != nil {
		return false, err
	}
	if len(eff[DenyKey+module]) == 0 {
		return false, nil
	}
	view, hidden := actionBit["view"], false
	for _, t := range m.Tabs {
		for _, it := range t.Items {
			if it.Secure != secure {
				continue
			}
			switch {
			case eff.denied(module, itemID(t.Key, it.Key))&view != 0:
				hidden = true
			case eff.get(module, t.Key)&view != 0:
				return false, nil
			}
		}
	}
	return hidden, nil
}

// CatRules (contracts.CatChecker): luật hạng mục của a ở module; nil khi không có hạng mục nào bị giới hạn (super, chưa đặt).
// Lỗi đọc quyền trả nguyên (đường đọc báo lỗi, không trả dữ liệu).
func (s *Service) CatRules(ctx context.Context, a *actor.Actor, module string) (contracts.CatRules, error) {
	if a == nil || a.IsSuper() || modIdx[module] == nil {
		return nil, nil
	}
	eff, err := s.actorEffective(ctx, a)
	if err != nil {
		return nil, err
	}
	if len(eff[CatKey+module]) == 0 {
		return nil, nil
	}
	return catRules{eff: eff, module: module}, nil
}

// ---------- route ----------

// CatalogOut: danh mục quyền {actions: [{key, label}], modules: [{key, label, tabs: [{key, label, actions,
// items?: [{key, label, group?, actions, secure?}]}]}]}.
func (s *Service) CatalogOut() *omap.Map { return catOut }

// Me: {grants: quyền thực, grantable: quyền được phép cấp cho người khác (super: mọi thứ; admin, subadmin: quyền thực của
// mình; nhân viên: {}), supplierAccount: true chỉ khi mức mặc định theo thương hiệu là Ẩn, brandScope: {defaultLevel, brands:
// {"<tên>": "<mức>"}} chỉ khi bị giới hạn theo thương hiệu (supplier.go), companyType: loại công ty của phiên (N67)}.
func (s *Service) Me(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, msgNoAuth, "NOAUTH")
	}
	eff, err := s.actorEffective(ctx, a)
	if err != nil {
		return nil, err
	}
	grantable := omap.New()
	if a.CanManageStaff() {
		grantable = eff.Out()
	}
	out := omap.Of("grants", eff.Out(), "grantable", grantable)
	// mức xem theo thương hiệu (supplier.go, migration 0093): mặc định Ẩn = tài khoản nhà cung cấp (supplierAccount: true, client chọn
	// sẵn ngành hàng ở Nhập dữ liệu); còn bị giới hạn thì thêm brandScope để client ẩn thẻ thương hiệu bị ẩn
	if !a.IsAdmin() && jsval.Str(a.CT) != "" {
		st, err := s.brandOfActor(ctx, a)
		if err != nil {
			return nil, err
		}
		if st.def == lvHidden {
			out.Set("supplierAccount", true)
		}
		if !st.free() {
			out.Set("brandScope", omap.Of("defaultLevel", levelKeys[st.def], "brands", st.levelsOut()))
		}
	}
	// N67: loại công ty của phiên (cong_ty.phan_loai) để client nhận ra công ty nhà cung cấp ("ncc"), kể cả admin của công ty đó
	loai, err := s.sessionCompanyType(ctx, a)
	if err != nil {
		return nil, err
	}
	out.Set("companyType", loai)
	return out, nil
}

// sessionCompanyType: loại công ty đang làm việc của a; super chỉ có loại khi "xem như" (x-view-company), không có công ty -> "".
func (s *Service) sessionCompanyType(ctx context.Context, a *actor.Actor) (string, error) {
	ct := a.CT
	if a.IsSuper() {
		ct = tenant.From(ctx).ViewAs
	}
	if jsval.Str(ct) == "" {
		return "", nil
	}
	loai, _, err := s.CompanyType(ctx, ct)
	return loai, err
}

func rawOrNil(row *omap.Map) any {
	if row == nil {
		return nil
	}
	if g, ok := row.Val("quyen").(*omap.Map); ok {
		return g
	}
	return omap.New()
}

// CompanyAccess: trần quyền của công ty -> {grants: dòng đã lưu | null (chưa đặt = theo tính năng công ty), effective}.
// Chỉ super (gắn ở route).
func (s *Service) CompanyAccess(ctx context.Context, id string) (*omap.Map, error) {
	ceil, row, err := s.companyCeiling(ctx, id)
	if err != nil {
		return nil, err
	}
	if ceil == nil {
		return nil, apperr.NotFound(msgNoCompany)
	}
	return omap.Of("grants", rawOrNil(row), "effective", ceil.Out()), nil
}

// SetCompanyAccess: đặt trần quyền của công ty; grants null / thiếu = xoá (về theo tính năng công ty). Chỉ super.
func (s *Service) SetCompanyAccess(ctx context.Context, a *actor.Actor, id string, grants any) (*omap.Map, error) {
	if !a.IsSuper() {
		return nil, apperr.Forbidden(msgOnlyAdmins)
	}
	ct, err := s.repo.CompanyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if ct == nil {
		return nil, apperr.NotFound(msgNoCompany)
	}
	if err := s.save(ctx, a, id, "", grants); err != nil {
		return nil, err
	}
	return s.CompanyAccess(ctx, id)
}

// systemActor: người ghi khi hệ thống tự đặt trần quyền (không có người đăng nhập): super nội bộ, không có id (người cấp null).
var systemActor = &actor.Actor{U: "he-thong", R: "super"}

// SetCompanyCeiling (contracts.CompanyCeilingSetter): hệ thống đặt trần quyền của công ty companyID (vd lúc đăng ký tự phục vụ,
// theo gói công ty mới ở Quản trị Dezon Pro). grants nil / null = không làm gì; sai dạng -> 400 như SetCompanyAccess.
// Không kiểm công ty tồn tại (công ty có thể vừa thêm trong cùng Tx của ctx); repo ghi rõ công ty trong filter (NoScope)
// nên không cần ngữ cảnh công ty trong ctx.
func (s *Service) SetCompanyCeiling(ctx context.Context, companyID any, grants any) error {
	if jsval.IsNullish(grants) {
		return nil
	}
	id := jsval.Str(companyID)
	if id == "" {
		return apperr.NotFound(msgNoCompany)
	}
	return s.save(ctx, systemActor, id, "", grants)
}

// CeilingFeatures (contracts.CompanyCeilingSetter): ngược của legacyCompany, khớp companyFeats của giao diện (admin/accessUtil.js):
// tab QS được xem -> khoá của nó (trang phụ: tab nó dùng chung quyền); module khoá theo tính năng có tab được xem -> khoá module.
func (s *Service) CeilingFeatures(grants any) []string {
	set, view := expand(grants), actionBit["view"]
	var out []string
	add := func(k string) {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	for _, m := range cat.Modules {
		if legacyFeatureModules[m.Key] && set.any(m.Key, view) {
			add(m.Key)
		}
		if m.Key != legacyQsModule {
			continue
		}
		for _, t := range m.Tabs {
			if set.get(m.Key, t.Key)&view == 0 {
				continue
			}
			k := t.Key
			for goc, phu := range legacyQsAlias {
				if slices.Contains(phu, k) {
					k = goc
					break
				}
			}
			add(k)
		}
	}
	return out
}

// UserAccess: quyền của 1 tài khoản -> {grants: dòng đã lưu | null (chưa đặt = cách cũ), effective}.
// super: mọi tài khoản; admin: tài khoản cùng công ty; subadmin: nhân viên cùng công ty và chính mình.
func (s *Service) UserAccess(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	st, err := s.userState(ctx, u)
	if err != nil {
		return nil, err
	}
	out := omap.Of("grants", rawOrNil(st.row), "effective", st.eff.Out())
	// tài khoản theo vai trò tự tạo: grants = quyền của vai trò (sửa ở vai trò, PUT /users/:id/access báo 409)
	if st.roleID != "" {
		out.Set("roleId", st.roleID).Set("roleName", st.roleName)
	}
	return out, nil
}

// SetUserAccess: đặt quyền của 1 tài khoản; grants null / thiếu = xoá (về cách cũ).
// super, Mod ở công ty được giao (trong quyền thực của Mod): đặt cho admin và nhân viên; admin: chỉ nhân viên (kể cả subadmin) cùng công ty, chỉ tập con quyền thực của mình;
// subadmin: chỉ nhân viên KHÁC cùng công ty, quyền hiện tại của nhân viên không vượt mình, grants phải cụ thể (không null),
// chỉ tập con quyền thực của mình; không ai đặt cho tài khoản super.
func (s *Service) SetUserAccess(ctx context.Context, a *actor.Actor, id string, grants any) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, true)
	if err != nil {
		return nil, err
	}
	role := roleOf(u)
	if role == "super" {
		return nil, apperr.BadRequest(msgSuperTarget)
	}
	if err := s.refuseRoleLinked(ctx, u); err != nil {
		return nil, err
	}
	ctID := jsval.Str(u.Val("cong_ty_id"))
	if ctID == "" {
		return nil, apperr.BadRequest(msgUserNoCt)
	}
	if !a.IsSuper() {
		// Mod của Dezon Pro ở công ty được giao phân quyền được cho quản trị công ty, trong quyền thực của chính Mod
		if role == "admin" && !a.ModInCompany() {
			return nil, apperr.Forbidden(msgAdminTarget)
		}
		if a.IsSubAdmin() {
			// null = về users.perms: perms cũ không bị người cấp giới hạn -> subadmin không được đặt
			if jsval.IsNullish(grants) {
				return nil, apperr.Forbidden(msgSubNoDefault)
			}
			// chỉ so quyền tab: mục nhỏ a bị bỏ được prepare thêm vào dòng sắp lưu
			if err := s.checkWithin(ctx, a, u.Val("id"), false); err != nil {
				return nil, err
			}
			// N25: subadmin bị giới hạn khách hàng không phân quyền cho tài khoản thấy nhiều khách hơn mình
			if s.scopes != nil {
				ok, err := s.scopes.LeadScopeWithin(ctx, a, jsval.Str(u.Val("id")))
				if err != nil {
					return nil, err
				}
				if !ok {
					return nil, apperr.Forbidden(msgSubScopeWider)
				}
			}
		}
		if !jsval.IsNullish(grants) {
			g, err := s.prepare(ctx, a, ctID, jsval.Str(u.Val("id")), grants)
			if err != nil {
				return nil, migErr(err)
			}
			have, err := s.actorEffective(ctx, a)
			if err != nil {
				return nil, err
			}
			// chỉ so quyền tab: mục nhỏ a bị bỏ đã được prepare thêm vào g, mục trần công ty bỏ thì giao lại lúc đọc
			if err := exceed(msgExceed, expand(g), have.tabsOnly()); err != nil {
				return nil, err
			}
			if err := s.write(ctx, a, ctID, jsval.Str(u.Val("id")), g); err != nil {
				return nil, err
			}
			return s.UserAccess(ctx, a, id)
		}
		// bỏ phân quyền riêng = về users.perms: quyền suy ra từ perms cũng không được vượt quyền của admin (kể cả mục nhỏ admin
		// bị bỏ: về cách cũ thì tài khoản thấy lại mục đó -> 403)
		ceil, _, err := s.companyCeiling(ctx, ctID)
		if err != nil {
			return nil, err
		}
		have, err := s.actorEffective(ctx, a)
		if err != nil {
			return nil, err
		}
		want := intersect(ceil, legacyStaff(u.Val("perms")))
		if role == "admin" { // admin không có dòng riêng = trọn trần công ty
			want = ceil
		}
		if err := exceed(msgExceed, want, have); err != nil {
			return nil, err
		}
	}
	if err := s.save(ctx, a, ctID, jsval.Str(u.Val("id")), grants); err != nil {
		return nil, err
	}
	return s.UserAccess(ctx, a, id)
}

// exceed: want vượt have -> 403 msg + "phân hệ > tab [> mục] > thao tác" của ô đầu tiên vượt.
func exceed(msg string, want, have Set) error {
	if m, t, act, bad := firstOutside(want, have); bad {
		return apperr.Forbidden(msg + modIdx[m].Label + " > " + tabLabel(modIdx[m], t) + " > " + actionLabel(act))
	}
	return nil
}

// CheckLegacyPerms (contracts.AccessGranter): admin / subadmin công ty (a không phải super) cấp users.perms cho nhân viên công ty mình -
// phần quyền perms cấp THÊM so với cur (nil khi tạo mới), giao trần công ty, phải nằm trong quyền thực của a; không thì 403.
// perms / cur: mảng của client hoặc chuỗi "a,b" của database. a nil / super -> nil.
func (s *Service) CheckLegacyPerms(ctx context.Context, a *actor.Actor, cur, perms any) error {
	if a == nil || a.IsSuper() {
		return nil
	}
	ctID := jsval.Str(a.CT)
	if ctID == "" {
		return apperr.Forbidden(msgOnlyAdmins)
	}
	ceil, _, err := s.companyCeiling(ctx, ctID)
	if err != nil {
		return err
	}
	want := minus(intersect(ceil, legacyStaff(permsStr(perms))), legacyStaff(permsStr(cur)))
	have, err := s.actorEffective(ctx, a)
	if err != nil {
		return err
	}
	return exceed(msgExceed, want, have.tabsOnly()) // chỉ so quyền tab: users.perms không có mục nhỏ
}

// permsStr: mảng khoá quyền của client -> chuỗi "a,b" như cột users.perms.
func permsStr(v any) any {
	arr, ok := v.([]any)
	if !ok {
		return v
	}
	parts := make([]string, 0, len(arr))
	for _, x := range arr {
		parts = append(parts, jsval.ToString(x))
	}
	return strings.Join(parts, ",")
}

// FreezeGrantsBy (contracts.AccessGranter): gọi TRƯỚC khi tài khoản admin công ty adminID bị xoá / đổi vai trò / chuyển
// công ty. Quyền thực của nhân viên do admin này cấp đang bị giới hạn thêm bởi quyền của admin (đọc lúc tính); sau thao tác
// đó giới hạn này mất (granted_by thành null hoặc không còn là admin cùng công ty) -> cắt sẵn dòng của nhân viên theo quyền
// thực cuối của admin. Quyền thực của nhân viên không đổi (giao đã có sẵn). Subadmin (người cấp có giới hạn như admin) cũng
// vậy; mục nhỏ người cấp bị bỏ cũng được chép sang. Không phải admin / subadmin, chưa gắn công ty -> nil.
func (s *Service) FreezeGrantsBy(ctx context.Context, adminID any) error {
	uid := jsval.Str(adminID)
	if uid == "" {
		return nil
	}
	u, err := s.repo.UserByID(ctx, uid)
	if err != nil || u == nil {
		return err
	}
	if r := roleOf(u); r != "admin" && r != actor.RoleSubAdmin {
		return nil
	}
	ctID := jsval.Str(u.Val("cong_ty_id"))
	if ctID == "" {
		return nil
	}
	st, err := s.userState(ctx, u)
	if err != nil {
		return err
	}
	limit := st.eff.tabsOnly()
	limit.addDenies(st.own)
	rows, err := s.repo.GrantsBy(ctx, ctID, uid)
	if err != nil {
		return err
	}
	for _, r := range rows {
		tid := jsval.Str(r.Val("tai_khoan_id"))
		if tid == "" || tid == uid {
			continue
		}
		cur := expand(r.Val("quyen"))
		clipped := intersect(cur, limit)
		if _, _, _, extra := firstOutside(cur, clipped); !extra {
			continue
		}
		g := clipped.tabsOnly().Out()
		g = withDenies(withDenies(g, cur), st.own.deniesIn(g))
		if err := s.repo.SaveGrant(ctx, ctID, tid, omap.Of("quyen", g, "cap_nhat", s.now())); err != nil {
			return migErr(err)
		}
	}
	reqcache.Forget(ctx, cacheKey)
	return nil
}

// ReleaseGrantsBy (contracts.AccessGranter, M14.7): gọi SAU khi tài khoản admin công ty granterID đã bị hạ xuống subadmin.
// Nhân viên do nó cấp đã được FreezeGrantsBy cắt theo quyền admin cuối; nếu vẫn ghi người cấp = nó thì từ nay bị giới hạn thêm
// theo quyền subadmin (thường nhỏ hơn, vd perms cũ rỗng) -> chuyển người cấp sang a để quyền thực của họ không đổi.
// a nil / tài khoản không phải subadmin / chưa gắn công ty -> nil.
func (s *Service) ReleaseGrantsBy(ctx context.Context, a *actor.Actor, granterID any) error {
	uid := jsval.Str(granterID)
	if a == nil || uid == "" {
		return nil
	}
	u, err := s.repo.UserByID(ctx, uid)
	if err != nil || u == nil {
		return err
	}
	if roleOf(u) != actor.RoleSubAdmin {
		return nil
	}
	ctID := jsval.Str(u.Val("cong_ty_id"))
	if ctID == "" {
		return nil
	}
	rows, err := s.repo.GrantsBy(ctx, ctID, uid)
	if err != nil {
		return err
	}
	var by any
	if v := jsval.Str(a.UID); v != "" && v != uid {
		by = v
	}
	for _, r := range rows {
		tid := jsval.Str(r.Val("tai_khoan_id"))
		if tid == "" || tid == uid {
			continue
		}
		if err := s.repo.SaveGrant(ctx, ctID, tid, omap.Of("nguoi_cap", by, "nguoi_sua", a.U, "cap_nhat", s.now())); err != nil {
			return migErr(err)
		}
	}
	reqcache.Forget(ctx, cacheKey)
	return nil
}

// targetUser: tài khoản được xem (write false) / phân quyền (write true), kiểm người thao tác được chạm tới nó.
// Subadmin: xem nhân viên cùng công ty và chính mình; phân quyền nhân viên khác cùng công ty (admin để SetUserAccess báo
// msgAdminTarget).
func (s *Service) targetUser(ctx context.Context, a *actor.Actor, id string, write bool) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, msgNoAuth, "NOAUTH")
	}
	if !a.CanManageStaff() {
		return nil, apperr.Forbidden(msgOnlyAdmins)
	}
	if id == "" {
		return nil, apperr.NotFound(msgNoUser)
	}
	u, err := s.repo.UserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// tài khoản super thuộc 1 công ty (Decox) nhưng người không phải super không được thấy: coi như không có
	// (Chỉ bản Go (2026-12-10))
	if u == nil || (!a.IsSuper() && roleOf(u) == "super") {
		return nil, apperr.NotFound(msgNoUser)
	}
	if !a.IsSuper() {
		own := jsval.Str(a.CT)
		if own == "" || jsval.Str(u.Val("cong_ty_id")) != own {
			return nil, apperr.Forbidden(msgOtherCompany)
		}
	}
	if a.IsSubAdmin() {
		self := jsval.Str(u.Val("id")) == jsval.Str(a.UID)
		role := roleOf(u)
		if write && (self || (role != "staff" && role != "admin")) {
			return nil, apperr.Forbidden(msgSubTarget)
		}
		if !write && !self && role != "staff" {
			return nil, apperr.Forbidden(msgSubTarget)
		}
	}
	return u, nil
}

// CheckUserWithin (contracts.AccessGranter): a là subadmin -> quyền thực hiện tại của tài khoản targetID phải nằm trong quyền
// thực của a, kể cả mục nhỏ (đích thấy mục a bị bỏ thì a không được đặt mật khẩu rồi đăng nhập thay), không thì 403 nêu ô đầu
// tiên vượt (msgTargetExceed); đích cũng phải bị bỏ mọi mục theo người tạo mà a đang bị bỏ (ownerWithin).
// a nil / không phải subadmin -> nil.
func (s *Service) CheckUserWithin(ctx context.Context, a *actor.Actor, targetID any) error {
	return s.checkWithin(ctx, a, targetID, true)
}

// checkWithin: CheckUserWithin; items false = chỉ so quyền tab.
func (s *Service) checkWithin(ctx context.Context, a *actor.Actor, targetID any, items bool) error {
	if a == nil || !a.IsSubAdmin() {
		return nil
	}
	uid := jsval.Str(targetID)
	if uid == "" {
		return apperr.NotFound(msgNoUser)
	}
	u, err := s.repo.UserByID(ctx, uid)
	if err != nil {
		return err
	}
	if u == nil {
		return apperr.NotFound(msgNoUser)
	}
	eff, _, err := s.userEffective(ctx, u)
	if err != nil {
		return err
	}
	have, err := s.actorEffective(ctx, a)
	if err != nil {
		return err
	}
	if !items {
		have = have.tabsOnly()
	}
	if err := exceed(msgTargetExceed, eff, have); err != nil || !items {
		return err
	}
	if err := s.ownerWithin(ctx, a, u); err != nil {
		return err
	}
	return s.nccWithin(ctx, a, u)
}

// PinGrantedBy (contracts.AccessGranter): a là subadmin vừa tạo / sửa perms nhân viên userID cùng công ty mà nhân viên chưa có
// dòng phân quyền riêng -> ghi dòng = trần công ty ∩ suy từ users.perms ∩ quyền thực của a, người cấp = a (để sau này vẫn bị
// giới hạn theo a). Đã có dòng / a nil / không phải subadmin / tài khoản không phải nhân viên khác -> nil.
// a là admin công ty có mục nhỏ bị bỏ (dòng riêng): cũng ghim như vậy (nhân viên / subadmin chưa có dòng không thấy nhiều hơn a);
// admin không bị bỏ mục nào -> nil như cũ; đích đang có quyền tab ngoài quyền admin (super cấp) -> không ghim, không cắt của đích.
func (s *Service) PinGrantedBy(ctx context.Context, a *actor.Actor, userID any) error {
	if a == nil || a.IsSuper() || !a.CanManageStaff() {
		return nil
	}
	if !a.IsSubAdmin() {
		st, err := s.actorState(ctx, a)
		if err != nil || !st.own.hasDenies() {
			return err
		}
	}
	uid := jsval.Str(userID)
	if uid == "" || uid == jsval.Str(a.UID) {
		return nil
	}
	u, err := s.repo.UserByID(ctx, uid)
	if err != nil {
		return err
	}
	if u == nil {
		return apperr.NotFound(msgNoUser)
	}
	if r := roleOf(u); r != "staff" && (a.IsSubAdmin() || r != actor.RoleSubAdmin) {
		return nil
	}
	if jsval.Str(u.Val("vai_tro_id")) != "" { // theo vai trò tự tạo: dòng riêng không được dùng, không ghim
		return nil
	}
	ctID := jsval.Str(u.Val("cong_ty_id"))
	if ctID == "" || ctID != jsval.Str(a.CT) {
		return apperr.Forbidden(msgOtherCompany)
	}
	row, err := s.repo.GrantRow(ctx, ctID, uid)
	if err != nil {
		return migErr(err)
	}
	if row != nil {
		return nil
	}
	ceil, _, err := s.companyCeiling(ctx, ctID)
	if err != nil || ceil == nil {
		return err
	}
	have, err := s.actorEffective(ctx, a)
	if err != nil {
		return err
	}
	want := intersect(ceil, legacyStaff(u.Val("perms")))
	if !a.IsSubAdmin() {
		if _, _, _, out := firstOutside(want, have.tabsOnly()); out {
			return nil
		}
	}
	return s.save(ctx, a, ctID, uid, intersect(want, have).tabsOnly().Out())
}

// prepare: grants client gửi -> bản chuẩn hoá để lưu cho tài khoản uid ("" = trần công ty).
//   - Module client không gửi khoá "!" (giao diện cũ) -> giữ mục bị bỏ đang lưu của module đó; có gửi (kể cả {}) -> thay.
//     Khoá "^" (quyền hạng mục) cũng vậy.
//   - Người lưu không phải super: mục người lưu bị bỏ (state.own) được thêm vào module có cấp quyền, không báo vượt quyền.
func (s *Service) prepare(ctx context.Context, a *actor.Actor, ctID, uid string, grants any) (*omap.Map, error) {
	g, err := parseGrants(grants)
	if err != nil {
		return nil, err
	}
	row, err := s.repo.GrantRow(ctx, ctID, uid)
	if err != nil {
		return nil, err
	}
	if row != nil {
		g = keepStored(g, grants, row.Val("quyen"))
	}
	if a == nil || a.IsSuper() {
		return g, nil
	}
	st, err := s.actorState(ctx, a)
	if err != nil {
		return nil, err
	}
	return withDenies(g, st.own.deniesIn(g)), nil
}

// save: chuẩn hoá + ghi (grants null / thiếu = xoá dòng).
func (s *Service) save(ctx context.Context, a *actor.Actor, ctID, uid string, grants any) error {
	if jsval.IsNullish(grants) {
		reqcache.Forget(ctx, cacheKey)
		return migErr(s.repo.DeleteGrant(ctx, ctID, uid))
	}
	g, err := s.prepare(ctx, a, ctID, uid, grants)
	if err != nil {
		return migErr(err)
	}
	return s.write(ctx, a, ctID, uid, g)
}

// write: ghi dòng phân quyền đã chuẩn hoá (prepare), người cấp = a.
func (s *Service) write(ctx context.Context, a *actor.Actor, ctID, uid string, g *omap.Map) error {
	var by any
	if v := jsval.Str(a.UID); v != "" {
		by = v
	}
	row := omap.Of("quyen", g, "nguoi_cap", by, "nguoi_sua", a.U, "cap_nhat", s.now())
	reqcache.Forget(ctx, cacheKey)
	return migErr(s.repo.SaveGrant(ctx, ctID, uid, row))
}

// migErr: chưa chạy migration 0052 -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func migErr(err error) error {
	if err != nil && thieuBang(err) {
		return apperr.New(msgMig + apperr.HDMig)
	}
	return err
}
