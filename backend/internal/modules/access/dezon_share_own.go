package access

// Nhà cung cấp được chỉ định cho TỪNG TÀI KHOẢN của công ty nhà cung cấp (bảng user_dezon_suppliers, migration 0104; code: chi_dinh_ncc;
// contracts.SupplierAssigner, module companies dùng). Sản phẩm vẫn là của công ty chính: tài khoản chỉ xem, không sao chép. Chỉ định theo
// TÊN NHÀ CUNG CẤP ghi trên sản phẩm, không theo thương hiệu: nhiều nhà cung cấp bán chung một thương hiệu. ShareOf trả tên của người đang
// đăng nhập ở DezonShare.OwnNcc (sản phẩm ghi tên đó luôn ở mức price tại mọi nơi, DezonShare.ProductLevelOf); mức thương hiệu, nơi hiện và
// trần không đổi. Dòng của công ty cũ (tài khoản đã chuyển công ty) không tính. Chỉ có hiệu lực khi công ty còn là loại ncc: đổi sang loại
// khác thì ShareOf bỏ qua (danh sách vẫn lưu), đổi lại thì dùng tiếp.
// Cột dezon_shares.own_suppliers (chỉ định theo cả công ty, 0102) không còn đọc, không còn ghi.

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

const (
	loaiNcc       = "ncc" // cong_ty.phan_loai của công ty nhà cung cấp (contracts/newcompany.go)
	ownMax        = 200
	ownTTL        = time.Minute // thương hiệu của nhà cung cấp trong kho chính: bộ đệm trong tiến trình
	msgOwnBlank   = "Tên nhà cung cấp được chỉ định không được để trống"
	msgOwnUnknown = "Nhà cung cấp không có trong kho sản phẩm của công ty chính (Dezon): "
	msgAssignMig  = "Chưa có bảng nhà cung cấp được chỉ định cho tài khoản (migration 0104_user_dezon_suppliers). "
)

var (
	msgOwnTooMany = "Quá nhiều nhà cung cấp được chỉ định (tối đa " + strconv.Itoa(ownMax) + ")"

	_ contracts.SupplierAssigner = (*Service)(nil)
)

// mainNccCache: nhà cung cấp của kho công ty chính main, đọc lúc at (Service.mainNcc).
type mainNccCache struct {
	main string
	at   time.Time
	list []contracts.MainSupplier
}

// shareUnset: chưa có dòng, hoặc dòng có phan_du_an là {}: bản server dùng own_suppliers (0102) từng tạo dòng như vậy chỉ để giữ chỉ
// định, và chúng còn trong database. Dòng do saveShare ghi luôn có đủ các phần nên không nhầm. Coi như chưa có dòng (đúng trần hiện hành
// của loại công ty).
func shareUnset(row *omap.Map) bool {
	if row == nil {
		return true
	}
	m, ok := row.Val("phan_du_an").(*omap.Map)
	return ok && len(m.Keys()) == 0
}

func (s *Service) assignRepo() SupplierAssignRepository {
	r, _ := s.shares.(SupplierAssignRepository)
	return r
}

// assignRows: như AssignRows; chưa có bảng (chưa migrate 0104) = chưa chỉ định ai.
func (s *Service) assignRows(ctx context.Context, congTyIDs []string, uid string) ([]*omap.Map, error) {
	repo := s.assignRepo()
	if repo == nil || len(congTyIDs) == 0 {
		return nil, nil
	}
	rows, err := repo.AssignRows(ctx, congTyIDs, uid)
	if thieuBangChiDinh(err) {
		return nil, nil
	}
	return rows, err
}

// ownOf: nhà cung cấp được chỉ định cho tài khoản uid ĐANG thuộc công ty ct (nơi gọi lấy ct từ phiên / dòng tài khoản), xếp theo tên;
// uid "" = hợp mọi tài khoản đang thuộc ct.
func (s *Service) ownOf(ctx context.Context, ct, uid string) ([]string, error) {
	var in []string
	if uid != "" {
		rows, err := s.assignRows(ctx, []string{ct}, uid)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			in = append(in, shareStrs(r.Val("nha_cung_cap"))...)
		}
	} else {
		by, err := s.OwnSuppliers(ctx, []string{ct})
		if err != nil {
			return nil, err
		}
		for _, users := range by {
			for _, names := range users {
				in = append(in, names...)
			}
		}
	}
	sort.Strings(in) // map không giữ thứ tự: bỏ lặp ổn định
	return nccClean(in), nil
}

// OwnSuppliers (contracts.SupplierAssigner): id công ty -> id tài khoản -> nhà cung cấp được chỉ định; chưa có thì không có khoá. Chỉ tính
// tài khoản đang thuộc công ty ghi ở dòng, không tính super.
func (s *Service) OwnSuppliers(ctx context.Context, companyIDs []string) (map[string]map[string][]string, error) {
	out := map[string]map[string][]string{}
	rows, err := s.assignRows(ctx, shareStrs(companyIDs), "")
	if err != nil || len(rows) == 0 {
		return out, err
	}
	uids := make([]string, len(rows))
	for i, r := range rows {
		uids[i] = jsval.Str(r.Val("nguoi_dung_id"))
	}
	users, err := s.assignRepo().AssignUsers(ctx, uids)
	if err != nil {
		return nil, err
	}
	ctOf := make(map[string]string, len(users))
	for _, u := range users {
		if roleOf(u) != "super" {
			ctOf[jsval.Str(u.Val("id"))] = jsval.Str(u.Val("cong_ty_id"))
		}
	}
	for i, r := range rows {
		ct, names := jsval.Str(r.Val("cong_ty_id")), shareStrs(r.Val("nha_cung_cap"))
		if ct == "" || ctOf[uids[i]] != ct || len(names) == 0 {
			continue
		}
		if out[ct] == nil {
			out[ct] = map[string][]string{}
		}
		out[ct][uids[i]] = names
	}
	return out, nil
}

// MainSuppliers (contracts.SupplierAssigner): nhà cung cấp trong kho công ty chính, xếp theo tên. Tên chỉ khác hoa thường / khoảng
// trắng (nccNorm) là một: lấy cách viết của nhiều sản phẩm nhất. Sản phẩm chưa ghi nhà cung cấp không tính; chưa có công ty chính -> rỗng.
func (s *Service) MainSuppliers(ctx context.Context) ([]contracts.MainSupplier, error) {
	if s.shares == nil {
		return []contracts.MainSupplier{}, nil
	}
	main, err := s.shares.MainCompanyID(ctx)
	if err != nil {
		return nil, err
	}
	return s.mainSuppliers(ctx, main)
}

// mainSuppliers: luôn đọc kho công ty chính main, làm mới bộ đệm mainNcc.
func (s *Service) mainSuppliers(ctx context.Context, main string) ([]contracts.MainSupplier, error) {
	out := []contracts.MainSupplier{}
	if main == "" {
		return out, nil
	}
	rows, err := s.shares.ProductSuppliers(ctx, main)
	if err != nil {
		return nil, err
	}
	type nhom struct {
		soSp       int
		viet       map[string]int
		thuongHieu []string
	}
	by := map[string]*nhom{}
	for _, r := range rows {
		name := strings.TrimSpace(jsval.Str(r.Val("nha_cung_cap")))
		k := nccNorm(name)
		if k == "" {
			continue
		}
		g := by[k]
		if g == nil {
			g = &nhom{viet: map[string]int{}}
			by[k] = g
		}
		g.soSp++
		g.viet[name]++
		if b := strings.TrimSpace(jsval.Str(r.Val("thuong_hieu"))); b != "" {
			g.thuongHieu = append(g.thuongHieu, b)
		}
	}
	for _, g := range by {
		ten := ""
		for v, n := range g.viet {
			if ten == "" || n > g.viet[ten] || (n == g.viet[ten] && nccLess(v, ten)) {
				ten = v
			}
		}
		sort.Strings(g.thuongHieu) // bỏ lặp ổn định, không theo thứ tự dòng đọc
		out = append(out, contracts.MainSupplier{Ten: ten, SoSp: g.soSp, ThuongHieu: nccClean(g.thuongHieu)})
	}
	sort.Slice(out, func(i, j int) bool { return nccLess(out[i].Ten, out[j].Ten) })
	s.mainNcc.Store(&mainNccCache{main: main, at: time.Now(), list: out})
	return out, nil
}

// ownBrands: thương hiệu trên sản phẩm kho công ty chính main của các nhà cung cấp own (DezonShare.OwnBrands). Kho chính đọc lại sau ownTTL.
func (s *Service) ownBrands(ctx context.Context, main string, own []string) ([]string, error) {
	var list []contracts.MainSupplier
	if c := s.mainNcc.Load(); c != nil && c.main == main && time.Since(c.at) < ownTTL {
		list = c.list
	} else {
		var err error
		if list, err = s.mainSuppliers(ctx, main); err != nil {
			return nil, err
		}
	}
	in := make(map[string]bool, len(own))
	for _, n := range own {
		in[nccNorm(n)] = true
	}
	var out []string
	for _, m := range list {
		if in[nccNorm(m.Ten)] {
			out = append(out, m.ThuongHieu...)
		}
	}
	return nccClean(out), nil
}

// SetOwnSuppliers (contracts.SupplierAssigner): super thay danh sách nhà cung cấp được chỉ định của tài khoản userID đang thuộc công ty
// companyID (không thuộc, là super hoặc Mod -> 404; Mod không thuộc công ty nào) -> danh sách đã lưu, viết như trong kho công ty chính, xếp
// theo tên. onlyOwn (công ty chưa dùng kho Dezon) và có tên: ghi thêm cấu hình chia sẻ của công ty với mọi thứ là ẩn; không thì không đụng
// dòng chia_se_dezon. Danh sách rỗng = xoá dòng của tài khoản. Chạy trong transaction của nơi gọi nếu có.
func (s *Service) SetOwnSuppliers(ctx context.Context, a *actor.Actor, companyID, userID string, names []string, onlyOwn bool) ([]string, error) {
	if a == nil || !a.IsSuper() {
		return nil, apperr.Forbidden(msgOnlyAdmins)
	}
	main, err := s.shareTarget(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if main == "" {
		return nil, apperr.BadRequest(msgShareNoMain)
	}
	if strings.EqualFold(main, companyID) {
		return nil, apperr.BadRequest(msgShareMain)
	}
	var u *omap.Map
	if userID != "" {
		if u, err = s.repo.UserByID(ctx, userID); err != nil {
			return nil, err
		}
	}
	if u == nil || roleOf(u) == "super" || !strings.EqualFold(jsval.Str(u.Val("cong_ty_id")), companyID) {
		return nil, apperr.NotFound(msgNoUser)
	}
	own, err := s.checkOwn(ctx, main, names)
	if err != nil {
		return nil, err
	}
	repo := s.assignRepo()
	if repo == nil {
		return nil, apperr.New(msgAssignMig + apperr.HDMig)
	}
	if len(own) == 0 {
		err = repo.DeleteAssign(ctx, userID)
	} else {
		err = repo.SaveAssign(ctx, companyID, userID, own, a.U, s.now())
	}
	if thieuBangChiDinh(err) {
		return nil, apperr.New(msgAssignMig + apperr.HDMig)
	}
	if err != nil {
		return nil, err
	}
	if onlyOwn && len(own) > 0 {
		hide := defaultShare()
		hide.brands = newBrandRow(lvHidden, nil)
		if err := s.shares.SaveShare(ctx, companyID, hide.row().Set("nguoi_sua", a.U).Set("cap_nhat", s.now())); err != nil {
			if thieuBangChiaSe(err) {
				return nil, apperr.New(msgShareMig + apperr.HDMig)
			}
			return nil, err
		}
	}
	reqcache.Forget(ctx, shareCacheKey)
	return own, nil
}

// checkOwn: tên khác rỗng, có trong kho công ty chính main (tên lạ -> 400 nêu tên), viết như trong kho, bỏ lặp, tối đa ownMax.
func (s *Service) checkOwn(ctx context.Context, main string, names []string) ([]string, error) {
	for _, n := range names {
		if nccNorm(n) == "" {
			return nil, apperr.BadRequest(msgOwnBlank)
		}
	}
	want := nccClean(names)
	if len(want) == 0 {
		return want, nil
	}
	if len(want) > ownMax {
		return nil, apperr.BadRequest(msgOwnTooMany)
	}
	all, err := s.mainSuppliers(ctx, main)
	if err != nil {
		return nil, err
	}
	ten := make(map[string]string, len(all))
	for _, m := range all {
		ten[nccNorm(m.Ten)] = m.Ten
	}
	own, unknown := []string{}, []string{}
	for _, n := range want {
		if t, ok := ten[nccNorm(n)]; ok {
			own = append(own, t)
		} else {
			unknown = append(unknown, n)
		}
	}
	if len(unknown) > 0 {
		if len(unknown) > 5 {
			unknown = append(unknown[:5], "...")
		}
		return nil, apperr.BadRequest(msgOwnUnknown + strings.Join(unknown, ", "))
	}
	return own, nil
}
