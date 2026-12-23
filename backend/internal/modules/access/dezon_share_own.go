package access

// Nhà cung cấp được chỉ định cho TỪNG TÀI KHOẢN của công ty nhà cung cấp (bảng user_dezon_suppliers, migration 0104; code: chi_dinh_ncc;
// contracts.SupplierAssigner, module companies dùng). Sản phẩm vẫn là của công ty chính: tài khoản chỉ xem, không sao chép. Chỉ định theo
// TÊN NHÀ CUNG CẤP ghi trên sản phẩm (nhiều nhà cung cấp bán chung một thương hiệu), mỗi nhà cung cấp có thể giới hạn thêm theo THƯƠNG
// HIỆU (N65, cột thuong_hieu_ncc / supplier_brands, migration 0105): không có giới hạn = mọi thương hiệu của nhà cung cấp đó (kể cả thương
// hiệu mới sau này); có giới hạn = chỉ sản phẩm ghi thương hiệu trong danh sách, sản phẩm không ghi thương hiệu thì không thuộc phần chỉ
// định. ShareOf trả tên của người đang đăng nhập ở DezonShare.OwnNcc, giới hạn ở DezonShare.OwnNccBrands (sản phẩm thuộc phần chỉ định luôn
// ở mức price tại mọi nơi, DezonShare.OwnProductOf / ProductLevelOf); mức thương hiệu, nơi hiện và trần không đổi. Dòng của công ty cũ
// (tài khoản đã chuyển công ty) không tính. Chỉ có hiệu lực khi công ty còn là loại ncc: đổi sang loại khác thì ShareOf bỏ qua (danh
// sách vẫn lưu), đổi lại thì dùng tiếp.
// Cột dezon_shares.own_suppliers (chỉ định theo cả công ty, 0102) không còn đọc, không còn ghi.

import (
	"context"
	"slices"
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

	msgAssignBrandMig = "Chưa có cột thương hiệu được chỉ định cho tài khoản (migration 0105_user_dezon_supplier_brands). "
	msgBrandNotOwn    = "Nhà cung cấp được giới hạn thương hiệu phải có trong danh sách nhà cung cấp được chỉ định: "
	msgBrandEmpty     = "Chưa chọn thương hiệu nào cho nhà cung cấp "
	msgBrandBlank     = "Tên thương hiệu được chỉ định không được để trống (nhà cung cấp "
	msgBrandUnknown   = "Thương hiệu không có trong hàng của nhà cung cấp "
	msgBrandUnknown2  = " ở kho công ty chính (Dezon): "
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

// assignEntry: chỉ định đã đọc của một tài khoản: tên nhà cung cấp (như lưu) và giới hạn thương hiệu (khoá = tên trong names, chỉ nhà
// cung cấp có giới hạn; nil = không có).
type assignEntry struct {
	names  []string
	brands map[string][]string
}

// rowAssign: đọc một dòng chi_dinh_ncc.
func rowAssign(r *omap.Map) assignEntry {
	names := shareStrs(r.Val("nha_cung_cap"))
	return assignEntry{names: names, brands: brandLimits(r.Val("thuong_hieu_ncc"), names)}
}

// brandLimits: cột thuong_hieu_ncc -> tên nhà cung cấp (viết như trong names) -> thương hiệu (nccClean). Khoá không khớp tên nào trong
// names (nccNorm) hoặc danh sách rỗng bị bỏ (= không giới hạn). nil = không có giới hạn nào.
func brandLimits(v any, names []string) map[string][]string {
	m, ok := v.(*omap.Map)
	if !ok || len(names) == 0 {
		return nil
	}
	ten := make(map[string]string, len(names))
	for _, n := range names {
		ten[nccNorm(n)] = n
	}
	var out map[string][]string
	for _, k := range m.Keys() {
		n, ok := ten[nccNorm(k)]
		list := shareStrs(m.Val(k))
		if !ok || len(list) == 0 {
			continue
		}
		if out == nil {
			out = map[string][]string{}
		}
		out[n] = nccClean(append(append([]string{}, out[n]...), list...))
	}
	return out
}

// limitOf: giới hạn thương hiệu của nhà cung cấp ncc trong brands (so tên theo nccNorm); nil = mọi thương hiệu.
func limitOf(brands map[string][]string, ncc string) []string {
	k := nccNorm(ncc)
	for n, l := range brands {
		if nccNorm(n) == k && len(l) > 0 {
			return l
		}
	}
	return nil
}

// brandsOut: giới hạn thương hiệu theo thứ tự names -> {tên: [thương hiệu]} (cột thuong_hieu_ncc, khoá ownNccBrands); không có = {}.
func brandsOut(names []string, brands map[string][]string) *omap.Map {
	out := omap.New()
	for _, n := range names {
		if l := limitOf(brands, n); l != nil {
			out.Set(n, strsOut(l))
		}
	}
	return out
}

// ownOf: nhà cung cấp được chỉ định cho tài khoản uid ĐANG thuộc công ty ct (nơi gọi lấy ct từ phiên / dòng tài khoản), xếp theo tên, và
// giới hạn thương hiệu (nil = không có); uid "" = hợp mọi tài khoản đang thuộc ct (ownUnion).
func (s *Service) ownOf(ctx context.Context, ct, uid string) ([]string, map[string][]string, error) {
	var list []assignEntry
	if uid != "" {
		rows, err := s.assignRows(ctx, []string{ct}, uid)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range rows {
			list = append(list, rowAssign(r))
		}
	} else {
		all, err := s.assignAll(ctx, []string{ct})
		if err != nil {
			return nil, nil, err
		}
		for _, e := range all[ct] {
			list = append(list, e)
		}
	}
	names, lim := ownUnion(list)
	return names, lim, nil
}

// ownUnion: hợp các chỉ định: tên bỏ lặp, xếp theo tên; nhà cung cấp không giới hạn ở một chỉ định nào đó = không giới hạn, còn lại hợp
// các thương hiệu.
func ownUnion(list []assignEntry) ([]string, map[string][]string) {
	var in []string
	free, hieu := map[string]bool{}, map[string][]string{}
	for _, e := range list {
		for _, n := range e.names {
			in = append(in, n)
			k := nccNorm(n)
			if l := limitOf(e.brands, n); l != nil {
				hieu[k] = append(hieu[k], l...)
			} else {
				free[k] = true
			}
		}
	}
	sort.Strings(in) // map không giữ thứ tự: bỏ lặp ổn định
	names := nccClean(in)
	var lim map[string][]string
	for _, n := range names {
		k := nccNorm(n)
		if free[k] || len(hieu[k]) == 0 {
			continue
		}
		if lim == nil {
			lim = map[string][]string{}
		}
		sort.Strings(hieu[k])
		lim[n] = nccClean(hieu[k])
	}
	return names, lim
}

// assignAll: chỉ định của các tài khoản ĐANG thuộc công ty ghi ở dòng (không tính super, dòng không có tên nào): id công ty -> id tài
// khoản -> chỉ định.
func (s *Service) assignAll(ctx context.Context, companyIDs []string) (map[string]map[string]assignEntry, error) {
	out := map[string]map[string]assignEntry{}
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
		ct, e := jsval.Str(r.Val("cong_ty_id")), rowAssign(r)
		if ct == "" || ctOf[uids[i]] != ct || len(e.names) == 0 {
			continue
		}
		if out[ct] == nil {
			out[ct] = map[string]assignEntry{}
		}
		out[ct][uids[i]] = e
	}
	return out, nil
}

// OwnSuppliers (contracts.SupplierAssigner): id công ty -> id tài khoản -> nhà cung cấp được chỉ định; chưa có thì không có khoá. Chỉ tính
// tài khoản đang thuộc công ty ghi ở dòng, không tính super.
func (s *Service) OwnSuppliers(ctx context.Context, companyIDs []string) (map[string]map[string][]string, error) {
	all, err := s.assignAll(ctx, companyIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[string][]string, len(all))
	for ct, users := range all {
		out[ct] = make(map[string][]string, len(users))
		for uid, e := range users {
			out[ct][uid] = e.names
		}
	}
	return out, nil
}

// OwnSupplierBrands (contracts.SupplierAssigner, N65): id công ty -> id tài khoản -> tên nhà cung cấp (như OwnSuppliers) -> thương hiệu
// được chỉ định. Chỉ nhà cung cấp có giới hạn; tài khoản / công ty không có giới hạn nào thì không có khoá.
func (s *Service) OwnSupplierBrands(ctx context.Context, companyIDs []string) (map[string]map[string]map[string][]string, error) {
	all, err := s.assignAll(ctx, companyIDs)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]map[string][]string{}
	for ct, users := range all {
		for uid, e := range users {
			if len(e.brands) == 0 {
				continue
			}
			if out[ct] == nil {
				out[ct] = map[string]map[string][]string{}
			}
			out[ct][uid] = e.brands
		}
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
		soHieu     map[string]int // nccNorm(thương hiệu) -> số sản phẩm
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
			g = &nhom{viet: map[string]int{}, soHieu: map[string]int{}}
			by[k] = g
		}
		g.soSp++
		g.viet[name]++
		if b := strings.TrimSpace(jsval.Str(r.Val("thuong_hieu"))); b != "" {
			g.thuongHieu = append(g.thuongHieu, b)
			g.soHieu[nccNorm(b)]++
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
		th := nccClean(g.thuongHieu)
		so := make(map[string]int, len(th))
		for _, b := range th {
			so[b] = g.soHieu[nccNorm(b)]
		}
		out = append(out, contracts.MainSupplier{Ten: ten, SoSp: g.soSp, ThuongHieu: th, SoSpHieu: so})
	}
	sort.Slice(out, func(i, j int) bool { return nccLess(out[i].Ten, out[j].Ten) })
	s.mainNcc.Store(&mainNccCache{main: main, at: time.Now(), list: out})
	return out, nil
}

// ownBrands: thương hiệu được chỉ định trên sản phẩm kho công ty chính main của các nhà cung cấp own (DezonShare.OwnBrands): nhà cung
// cấp có giới hạn trong lim chỉ lấy thương hiệu trong giới hạn. Kho chính đọc lại sau ownTTL.
func (s *Service) ownBrands(ctx context.Context, main string, own []string, lim map[string][]string) ([]string, error) {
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
		if !in[nccNorm(m.Ten)] {
			continue
		}
		l := limitOf(lim, m.Ten)
		if l == nil {
			out = append(out, m.ThuongHieu...)
			continue
		}
		for _, b := range m.ThuongHieu {
			if slices.ContainsFunc(l, func(x string) bool { return nccNorm(x) == nccNorm(b) }) {
				out = append(out, b)
			}
		}
	}
	return nccClean(out), nil
}

// SetOwnSuppliers (contracts.SupplierAssigner): SetOwnSupplierBrands không giới hạn thương hiệu (xoá giới hạn đang lưu).
func (s *Service) SetOwnSuppliers(ctx context.Context, a *actor.Actor, companyID, userID string, names []string, onlyOwn bool) ([]string, error) {
	own, _, err := s.SetOwnSupplierBrands(ctx, a, companyID, userID, names, nil, onlyOwn)
	return own, err
}

// SetOwnSupplierBrands (contracts.SupplierAssigner, N65): super thay danh sách nhà cung cấp được chỉ định của tài khoản userID đang thuộc
// công ty companyID (không thuộc, là super hoặc Mod -> 404; Mod không thuộc công ty nào) cùng giới hạn thương hiệu brands (checkOwnBrands)
// -> danh sách đã lưu, viết như trong kho công ty chính, xếp theo tên, và giới hạn đã lưu (chỉ nhà cung cấp có giới hạn, không có = {}).
// onlyOwn (công ty chưa dùng kho Dezon) và có tên: ghi thêm cấu hình chia sẻ của công ty với mọi thứ là ẩn; không thì không đụng dòng
// chia_se_dezon. Danh sách rỗng = xoá dòng của tài khoản. Chạy trong transaction của nơi gọi nếu có.
func (s *Service) SetOwnSupplierBrands(ctx context.Context, a *actor.Actor, companyID, userID string, names []string, brands map[string][]string,
	onlyOwn bool) ([]string, map[string][]string, error) {
	// super, hoặc Mod của Dezon Pro với công ty nhà cung cấp được giao (nút Chỉ định ở trang Nhà cung cấp)
	if a == nil || !(a.IsSuper() || (a.Mod && slices.Contains(a.Cts, companyID))) {
		return nil, nil, apperr.Forbidden(msgOnlyAdmins)
	}
	main, err := s.shareTarget(ctx, companyID)
	if err != nil {
		return nil, nil, err
	}
	if main == "" {
		return nil, nil, apperr.BadRequest(msgShareNoMain)
	}
	if strings.EqualFold(main, companyID) {
		return nil, nil, apperr.BadRequest(msgShareMain)
	}
	var u *omap.Map
	if userID != "" {
		if u, err = s.repo.UserByID(ctx, userID); err != nil {
			return nil, nil, err
		}
	}
	if u == nil || roleOf(u) == "super" || !strings.EqualFold(jsval.Str(u.Val("cong_ty_id")), companyID) {
		return nil, nil, apperr.NotFound(msgNoUser)
	}
	own, all, err := s.checkOwn(ctx, main, names)
	if err != nil {
		return nil, nil, err
	}
	lim, err := checkOwnBrands(own, all, brands)
	if err != nil {
		return nil, nil, err
	}
	repo := s.assignRepo()
	if repo == nil {
		return nil, nil, apperr.New(msgAssignMig + apperr.HDMig)
	}
	if len(own) == 0 {
		err = repo.DeleteAssign(ctx, userID)
	} else {
		err = repo.SaveAssign(ctx, companyID, userID, own, lim, a.U, s.now())
	}
	if thieuBangChiDinh(err) {
		return nil, nil, apperr.New(msgAssignMig + apperr.HDMig)
	}
	if err != nil {
		return nil, nil, err
	}
	if onlyOwn && len(own) > 0 {
		hide := defaultShare()
		hide.brands = newBrandRow(lvHidden, nil)
		if err := s.shares.SaveShare(ctx, companyID, hide.row().Set("nguoi_sua", a.U).Set("cap_nhat", s.now())); err != nil {
			if thieuBangChiaSe(err) {
				return nil, nil, apperr.New(msgShareMig + apperr.HDMig)
			}
			return nil, nil, err
		}
	}
	reqcache.Forget(ctx, shareCacheKey)
	if lim == nil {
		lim = map[string][]string{}
	}
	return own, lim, nil
}

// checkOwnBrands: giới hạn thương hiệu brands của các nhà cung cấp own (đã qua checkOwn; all = nhà cung cấp kho công ty chính). Khoá phải
// khớp một tên trong own (nccNorm), danh sách không rỗng, thương hiệu khác rỗng và có trên sản phẩm của nhà cung cấp đó trong kho chính
// (brandKey); sai -> 400 nêu tên. Viết như trong kho, bỏ lặp, xếp theo tên, khoá = tên trong own; chọn đủ mọi thương hiệu của nhà cung cấp
// = không giới hạn (bỏ khoá). nil = không có giới hạn nào.
func checkOwnBrands(own []string, all []contracts.MainSupplier, brands map[string][]string) (map[string][]string, error) {
	if len(brands) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(brands))
	for k := range brands {
		keys = append(keys, k)
	}
	sort.Strings(keys) // lỗi nêu tên ổn định
	ten := make(map[string]string, len(own))
	for _, n := range own {
		ten[nccNorm(n)] = n
	}
	hieu := make(map[string][]string, len(all))
	for _, m := range all {
		hieu[nccNorm(m.Ten)] = m.ThuongHieu
	}
	gom := map[string][]string{}
	for _, k := range keys {
		n, ok := ten[nccNorm(k)]
		if !ok {
			return nil, apperr.BadRequest(msgBrandNotOwn + strings.TrimSpace(k))
		}
		if len(brands[k]) == 0 {
			return nil, apperr.BadRequest(msgBrandEmpty + n)
		}
		viet := map[string]string{}
		for _, b := range hieu[nccNorm(n)] {
			viet[nccNorm(b)] = b
		}
		unknown := []string{}
		for _, b := range brands[k] {
			if nccNorm(b) == "" {
				return nil, apperr.BadRequest(msgBrandBlank + n + ")")
			}
			if v, ok := viet[nccNorm(b)]; ok {
				gom[n] = append(gom[n], v)
			} else {
				unknown = append(unknown, strings.TrimSpace(b))
			}
		}
		if len(unknown) > 0 {
			if len(unknown) > 5 {
				unknown = append(unknown[:5], "...")
			}
			return nil, apperr.BadRequest(msgBrandUnknown + n + msgBrandUnknown2 + strings.Join(unknown, ", "))
		}
	}
	var out map[string][]string
	for n, l := range gom {
		l = nccClean(l)
		if len(l) >= len(hieu[nccNorm(n)]) { // đủ mọi thương hiệu = không giới hạn (gồm cả thương hiệu mới sau này)
			continue
		}
		if out == nil {
			out = map[string][]string{}
		}
		out[n] = l
	}
	return out, nil
}

// checkOwn: tên khác rỗng, có trong kho công ty chính main (tên lạ -> 400 nêu tên), viết như trong kho, bỏ lặp, tối đa ownMax. Trả kèm nhà
// cung cấp của kho chính (nil khi không có tên nào).
func (s *Service) checkOwn(ctx context.Context, main string, names []string) ([]string, []contracts.MainSupplier, error) {
	for _, n := range names {
		if nccNorm(n) == "" {
			return nil, nil, apperr.BadRequest(msgOwnBlank)
		}
	}
	want := nccClean(names)
	if len(want) == 0 {
		return want, nil, nil
	}
	if len(want) > ownMax {
		return nil, nil, apperr.BadRequest(msgOwnTooMany)
	}
	all, err := s.mainSuppliers(ctx, main)
	if err != nil {
		return nil, nil, err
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
		return nil, nil, apperr.BadRequest(msgOwnUnknown + strings.Join(unknown, ", "))
	}
	return own, all, nil
}
