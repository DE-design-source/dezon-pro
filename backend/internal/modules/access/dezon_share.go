package access

// Chia sẻ dữ liệu của công ty chính (Dezon, cong_ty.la_cong_ty_chinh) cho công ty khác (bảng dezon_shares, migration 0095):
// quản trị hệ thống đặt cho mỗi công ty nhận được XEM gì của công ty chính. Chỉ xem, công ty nhận không bao giờ ghi.
//   - Dự án: che_do_du_an none | all | selected (ma_du_an) + phần được xem phan_du_an {gia, von, khach, boc, anh, taiLieu}.
//   - Thương hiệu của kho sản phẩm chung (chỉ có nghĩa khi cong_ty.dung_sp_dezon): muc_mac_dinh + muc_thuong_hieu, mỗi mức
//     hidden | view | price (tên so khớp như supplier.go: nccNorm). Sản phẩm / thương hiệu của chính công ty nhận không bị ảnh hưởng.
//   - Nơi hiện sản phẩm kho chung (noi_sp, migration 0098): {sanpham, boc} (tab Danh sách sản phẩm, danh mục Bóc tách); tắt cả hai =
//     materials coi dòng kho chung như mức hidden; tắt một nơi = giao diện lọc ở nơi đó (GET /api/v1/dezon-share/mine).
//   - Mức thương hiệu theo nơi (muc_noi, migration 0099): {ncc, sanpham, boc} (tab Nhà cung cấp, Danh sách sản phẩm, Bóc tách), mỗi nơi
//     {default, levels} như mức chung; nơi chưa đặt = theo mức chung (contracts.DezonShare.LevelAt).
//   - Dự án ở Bảng điều khiển (hien_bang_dk, migration 0101, khoá "projectDash"): mặc định false = dự án Dezon chỉ có ở Danh sách dự án.
// Không có dòng = dự án none, thương hiệu price (như trước 0095). Module khác đọc qua contracts.DezonShareReader (ShareOf).
// Trần theo loại công ty (dezon_share_ceiling.go): chia sẻ mặc định của loại ở Quản trị Dezon Pro (newCompany.theoLoai[loai].chiaSe)
// áp NGAY cho mọi công ty thuộc loại; dòng riêng của công ty chỉ hẹp hơn trần (capShare), chưa có dòng = đúng trần.
// Nhà cung cấp được chỉ định cho từng tài khoản của công ty nhà cung cấp (chi_dinh_ncc, migration 0104): dezon_share_own.go.
// Route GET / PUT /api/v1/companies/:id/dezon-share (chỉ super).

import (
	"context"
	"sort"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Thông báo lỗi của chia sẻ dữ liệu Dezon.
const (
	msgShareMain      = "Không chia sẻ dữ liệu Dezon cho chính công ty chính"
	msgShareNoMain    = "Chưa có công ty chính (Dezon) để chia sẻ dữ liệu"
	msgShareShape     = `Chia sẻ dữ liệu Dezon phải có dạng {"projects": "none" | "all" | "selected", "projectCodes": ["mã dự án"], "parts": {"gia" | "von" | "khach" | "boc" | "anh" | "taiLieu": true | false}, "brandDefault": "hidden" | "view" | "price", "brandLevels": {"tên thương hiệu": "hidden" | "view" | "price"}}`
	msgShareProject   = "Dự án không thuộc công ty chính (Dezon): "
	msgShareTooMany   = "Quá nhiều dự án hoặc thương hiệu (tối đa 2000)"
	msgShareMig       = "Chưa có bảng chia sẻ dữ liệu Dezon (migration 0095_dezon_shares). "
	msgShareSpNoi     = `Nơi hiện sản phẩm Dezon phải có dạng {"spNoi": {"sanpham": true | false, "boc": true | false}}`
	msgShareNoiMig    = "Chưa có cột nơi hiện sản phẩm Dezon (migration 0098_dezon_share_places). "
	msgShareBrandNoi  = `Mức nhà cung cấp theo nơi phải có dạng {"brandNoi": {"ncc" | "sanpham" | "boc": {"default": "hidden" | "view" | "price", "levels": {"tên thương hiệu": "hidden" | "view" | "price"}}}}`
	msgShareMucNoiMig = "Chưa có cột mức nhà cung cấp theo nơi (migration 0099_dezon_share_brand_places). "
	msgShareDash      = `Hiện dự án Dezon ở Bảng điều khiển phải có dạng {"projectDash": true | false}`
	msgShareDashMig   = "Chưa có cột hiện dự án Dezon ở Bảng điều khiển (migration 0101_dezon_share_dashboard). "
)

const (
	shareCacheKey = "access.share:"
	shareMax      = 2000
)

// shareParts: các phần của dự án, theo thứ tự trả client; shareDefaults: giá trị khi dòng mới được tạo.
var (
	shareParts    = []string{"gia", "von", "khach", "boc", "anh", "taiLieu"}
	shareDefaults = map[string]bool{"gia": true, "von": false, "khach": false, "boc": true, "anh": true, "taiLieu": true}
	shareModes    = map[string]bool{"none": true, "all": true, "selected": true}
	// shareNoi: nơi hiện sản phẩm kho chung Dezon, theo thứ tự trả client; mặc định (chưa đặt) mọi nơi true.
	shareNoi = []string{"sanpham", "boc"}
)

// shareCfg: cấu hình đã đọc của 1 công ty nhận.
type shareCfg struct {
	mode   string
	codes  []string
	parts  map[string]bool
	brands brandRow
	noi    map[string]bool
	byNoi  map[string]brandRow // mức thương hiệu theo nơi (contracts.DezonPlaces), chỉ nơi đã đặt
	dash   bool                // dự án Dezon hiện cả ở Bảng điều khiển (false: chỉ ở Danh sách dự án)
}

func defaultNoi() map[string]bool {
	out := make(map[string]bool, len(shareNoi))
	for _, k := range shareNoi {
		out[k] = true
	}
	return out
}

// noiMacDinh: mọi nơi đều true (cũng là giá trị mặc định của cột noi_sp).
func noiMacDinh(noi map[string]bool) bool {
	for _, k := range shareNoi {
		if v, ok := noi[k]; ok && !v {
			return false
		}
	}
	return true
}

func defaultShare() shareCfg {
	parts := make(map[string]bool, len(shareDefaults))
	for k, v := range shareDefaults {
		parts[k] = v
	}
	return shareCfg{mode: "none", codes: []string{}, parts: parts, brands: newBrandRow(lvPrice, nil), noi: defaultNoi()}
}

// shareStrs: cột text[] đọc từ database / kho giả -> chuỗi đã bỏ khoảng trắng đầu cuối, bỏ rỗng, bỏ lặp (giữ thứ tự).
func shareStrs(v any) []string {
	var in []string
	switch x := v.(type) {
	case []any:
		for _, it := range x {
			in = append(in, jsval.Str(it))
		}
	case []string:
		in = x
	}
	out := []string{}
	seen := map[string]bool{}
	for _, c := range in {
		c = strings.TrimSpace(c)
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// shareFromRow: dòng chia_se_dezon -> cấu hình (giá trị lạ: theo mặc định; CHECK của 0095 giữ giá trị hợp lệ).
func shareFromRow(r *omap.Map) shareCfg {
	out := defaultShare()
	if r == nil {
		return out
	}
	if m := jsval.Str(r.Val("che_do_du_an")); shareModes[m] {
		out.mode = m
	}
	out.codes = shareStrs(r.Val("ma_du_an"))
	if m, ok := r.Val("phan_du_an").(*omap.Map); ok {
		for _, k := range shareParts {
			if b, ok := m.Val(k).(bool); ok {
				out.parts[k] = b
			}
		}
	}
	def, ok := parseLevel(r.Val("muc_mac_dinh"))
	if !ok {
		def = lvPrice
	}
	var entries []brandEntry
	if m, ok := r.Val("muc_thuong_hieu").(*omap.Map); ok {
		for _, k := range m.Keys() {
			if lv, ok := parseLevel(m.Val(k)); ok {
				entries = append(entries, brandEntry{k, lv})
			}
		}
	}
	out.brands = newBrandRow(def, brandDedup(entries))
	if m, ok := r.Val("noi_sp").(*omap.Map); ok {
		for _, k := range shareNoi {
			if b, ok := m.Val(k).(bool); ok {
				out.noi[k] = b
			}
		}
	}
	if m, ok := r.Val("muc_noi").(*omap.Map); ok {
		for _, p := range contracts.DezonPlaces {
			pm, ok := m.Val(p).(*omap.Map)
			if !ok {
				continue
			}
			pdef, ok := parseLevel(pm.Val("default"))
			if !ok {
				pdef = out.brands.def
			}
			var pe []brandEntry
			if lm, ok := pm.Val("levels").(*omap.Map); ok {
				for _, k := range lm.Keys() {
					if lv, ok := parseLevel(lm.Val(k)); ok {
						pe = append(pe, brandEntry{k, lv})
					}
				}
			}
			out.setNoi(p, newBrandRow(pdef, brandDedup(pe)))
		}
	}
	out.dash = r.Val("hien_bang_dk") == true
	return out
}

// setNoi: đặt mức thương hiệu của nơi p (không sửa map đang dùng chung với bản khác).
func (c *shareCfg) setNoi(p string, b brandRow) {
	m := make(map[string]brandRow, len(c.byNoi)+1)
	for k, v := range c.byNoi {
		m[k] = v
	}
	m[p] = b
	c.byNoi = m
}

// placeRow: mức thương hiệu hiệu lực của nơi p (chưa tính spNoi): nơi đã đặt thì theo nó, không thì mức chung.
func (c shareCfg) placeRow(p string) brandRow {
	if b, ok := c.byNoi[p]; ok {
		return b
	}
	return c.brands
}

// byNoiOut: {"<nơi>": {default, levels}} theo thứ tự contracts.DezonPlaces, chỉ nơi đã đặt.
func (c shareCfg) byNoiOut() *omap.Map {
	out := omap.New()
	for _, p := range contracts.DezonPlaces {
		if b, ok := c.byNoi[p]; ok {
			out.Set(p, omap.Of("default", levelKeys[b.def], "levels", b.levelsOut()))
		}
	}
	return out
}

func (c shareCfg) partsOut() *omap.Map {
	out := omap.New()
	for _, k := range shareParts {
		out.Set(k, c.parts[k])
	}
	return out
}

// noiOut: {sanpham, boc} theo thứ tự shareNoi (khoá thiếu = true).
func (c shareCfg) noiOut() *omap.Map {
	out := omap.New()
	for _, k := range shareNoi {
		v, ok := c.noi[k]
		out.Set(k, !ok || v)
	}
	return out
}

// out: dạng trả client {projects, projectCodes, parts, brandDefault, brandLevels, spNoi, brandNoi, projectDash}.
func (c shareCfg) out() *omap.Map {
	return omap.Of("projects", c.mode, "projectCodes", strsOut(c.codes), "parts", c.partsOut(),
		"brandDefault", levelKeys[c.brands.def], "brandLevels", c.brands.levelsOut(), "spNoi", c.noiOut(), "brandNoi", c.byNoiOut(),
		"projectDash", c.dash)
}

// row: dạng lưu (không gồm nguoi_sua, cap_nhat).
func (c shareCfg) row() *omap.Map {
	return omap.Of("che_do_du_an", c.mode, "ma_du_an", strsOut(c.codes), "phan_du_an", c.partsOut(),
		"muc_mac_dinh", levelKeys[c.brands.def], "muc_thuong_hieu", c.brands.levelsOut(), "noi_sp", c.noiOut(), "muc_noi", c.byNoiOut(),
		"hien_bang_dk", c.dash)
}

func (c shareCfg) contract(mainID string) *contracts.DezonShare {
	parts := make(map[string]bool, len(c.parts))
	for k, v := range c.parts {
		parts[k] = v
	}
	levels := make(map[string]string, len(c.brands.list))
	for _, e := range c.brands.list {
		levels[e.name] = levelKeys[e.lv]
	}
	noi := make(map[string]bool, len(shareNoi))
	for _, k := range shareNoi {
		v, ok := c.noi[k]
		noi[k] = !ok || v
	}
	var byNoi map[string]contracts.PlaceLevels
	if len(c.byNoi) > 0 {
		byNoi = make(map[string]contracts.PlaceLevels, len(c.byNoi))
		for p, b := range c.byNoi {
			lv := make(map[string]string, len(b.list))
			for _, e := range b.list {
				lv[e.name] = levelKeys[e.lv]
			}
			byNoi[p] = contracts.PlaceLevels{Default: levelKeys[b.def], Levels: lv}
		}
	}
	return &contracts.DezonShare{MainID: mainID, Projects: c.mode, ProjectCodes: append([]string{}, c.codes...), Parts: parts,
		BrandDefault: levelKeys[c.brands.def], BrandLevels: levels, SpNoi: noi, BrandNoi: byNoi, ProjectDash: c.dash}
}

// ShareOf (contracts.DezonShareReader): cấu hình chia sẻ của công ty hiện hành trong ctx (tenant.TenantID: công ty "xem như" của
// super, không thì công ty của phiên). nil, nil = không có công ty, chưa có công ty chính, hoặc công ty hiện hành là công ty chính.
// Chưa có dòng = dự án none, thương hiệu price. OwnNcc theo NGƯỜI trong ctx (shareUID): mỗi tài khoản chỉ có chỉ định của chính mình.
// Bộ đệm theo request; kết quả dùng chung, người gọi không sửa.
func (s *Service) ShareOf(ctx context.Context) (*contracts.DezonShare, error) {
	return s.shareOfUser(ctx, jsval.Str(tenant.TenantID(ctx)), shareUID(ctx))
}

// shareUID: tài khoản để đọc nhà cung cấp được chỉ định; "" = hợp mọi tài khoản của công ty: super (đang xem như công ty), Mod Dezon Pro,
// hoặc ctx không có người (job Lark theo công ty).
func shareUID(ctx context.Context) string {
	if a := actor.From(ctx); tenant.IsSuper(ctx) || (a != nil && a.Mod) {
		return ""
	}
	return jsval.Str(tenant.UID(ctx))
}

// shareOfUser: như ShareOf cho công ty ct bất kỳ và tài khoản uid của công ty đó ("" = hợp mọi tài khoản).
func (s *Service) shareOfUser(ctx context.Context, ct, uid string) (*contracts.DezonShare, error) {
	if s.shares == nil || ct == "" {
		return nil, nil
	}
	key := shareCacheKey + ct + "|" + uid
	if v, ok := reqcache.Get(ctx, key); ok {
		return v.(*contracts.DezonShare), nil
	}
	main, err := s.shares.MainCompanyID(ctx)
	if err != nil {
		return nil, err
	}
	var out *contracts.DezonShare
	if main != "" && !strings.EqualFold(main, ct) { // id uuid: so không phân biệt hoa thường
		row, err := s.shares.ShareRow(ctx, ct)
		if err != nil {
			return nil, err
		}
		co, err := s.repo.CompanyByID(ctx, ct)
		if err != nil {
			return nil, err
		}
		loai := companyTypeOf(co)
		ceil, err := s.shareCeiling(ctx, loai, main)
		if err != nil {
			return nil, err
		}
		out = effectiveShare(ceil, row).contract(main)
		out.Unset = ceil == nil && shareUnset(row)
		out.Ncc = loai == loaiNcc
		if out.Ncc { // công ty đã đổi loại: chỉ định vẫn lưu nhưng không được vượt trần của loại mới
			own, lim, err := s.ownOf(ctx, ct, uid)
			if err != nil {
				return nil, err
			}
			if len(own) > 0 {
				out.OwnNcc, out.OwnNccBrands = own, lim
				if out.OwnBrands, err = s.ownBrands(ctx, main, own, lim); err != nil {
					return nil, err
				}
			}
		}
	}
	reqcache.Set(ctx, key, out)
	return out, nil
}

// effectiveShare: cấu hình hiệu lực = dòng riêng row của công ty cắt bởi trần ceil (nil = không có trần, như trước);
// chưa có dòng (shareUnset) mà có trần = đúng trần.
func effectiveShare(ceil *shareCfg, row *omap.Map) shareCfg {
	switch {
	case ceil == nil:
		return shareFromRow(row)
	case shareUnset(row):
		return *ceil
	}
	return capShare(*ceil, shareFromRow(row))
}

// companyTypeOf: loại công ty (cong_ty.phan_loai) của dòng CompanyByID; "" = chưa phân loại / không có công ty.
func companyTypeOf(co *omap.Map) string {
	if co == nil {
		return ""
	}
	return jsval.Trim(jsval.Str(co.Val("phan_loai")))
}

// shareCeiling: trần chia sẻ của loại công ty loai = chia sẻ mặc định ở Quản trị Dezon Pro (newCompany.theoLoai[loai].chiaSe, không có
// thì gốc newCompany.chiaSe), áp ngay cho mọi công ty thuộc loại; mã dự án không còn thuộc công ty chính main bị bỏ.
// nil = chưa đặt hoặc chưa nối settings (không có trần). Lỗi đọc settings -> trả lỗi, không âm thầm bỏ trần.
func (s *Service) shareCeiling(ctx context.Context, loai, main string) (*shareCfg, error) {
	if s.nc == nil {
		return nil, nil
	}
	pkg, err := s.nc.NewCompanyPkg(ctx, loai)
	if err != nil {
		return nil, err
	}
	if jsval.IsNullish(pkg.ChiaSe) {
		return nil, nil
	}
	m, ok := pkg.ChiaSe.(*omap.Map)
	if !ok {
		return nil, apperr.BadRequest(msgShareShape)
	}
	t, err := parseShare(defaultShare(), m)
	if err != nil {
		return nil, err
	}
	if len(t.codes) > 0 {
		_, codes, err := s.mainProjects(ctx, main)
		if err != nil {
			return nil, err
		}
		kept := []string{}
		for _, c := range t.codes {
			if codes[c] {
				kept = append(kept, c)
			}
		}
		t.codes = kept
	}
	return &t, nil
}

// MyDezonShare: nơi hiện sản phẩm kho chung Dezon của công ty hiện hành (ShareOf) -> {spNoi: {sanpham, boc}, brandNoi: {sanpham, boc,
// ncc: {default, levels}}, ownNcc: [tên], ownNccBrands: {tên: [thương hiệu]}}; không có chia sẻ (công ty chính, chưa có công ty chính, super chưa chọn công ty) = mọi nơi true, mức price.
// brandNoi ở dạng hiệu lực (đã tính spNoi, mức chung khi nơi chưa đặt, trần): default = mức của thương hiệu không có mức riêng,
// levels = mọi tên có mức riêng (ở nơi hoặc ở chung) -> LevelAt. ownNcc: nhà cung cấp được chỉ định cho người gọi (DezonShare.OwnNcc, [] = không có):
// giao diện luôn giữ dòng kho chung ghi các tên này ở mọi nơi, brandNoi / spNoi không tính chúng. ownNccBrands (N65): {tên nhà cung cấp:
// [thương hiệu]} chỉ nhà cung cấp có giới hạn thương hiệu (DezonShare.OwnNccBrands, {} = không có): dòng của nhà cung cấp đó chỉ được giữ
// khi thương hiệu nằm trong danh sách. Người đăng nhập bất kỳ (gắn ở route).
func (s *Service) MyDezonShare(ctx context.Context) (*omap.Map, error) {
	sh, err := s.ShareOf(ctx)
	if err != nil {
		return nil, err
	}
	noi, byNoi := omap.New(), omap.New()
	for _, k := range shareNoi {
		noi.Set(k, sh.SpAt(k))
		levels := omap.New()
		for _, name := range shareNames(sh, k) {
			levels.Set(name, sh.LevelAt(k, name))
		}
		byNoi.Set(k, omap.Of("default", placeDefault(sh, k), "levels", levels))
	}
	// ncc (tab Nhà cung cấp): thẻ nhà cung cấp gom từ danh mục, giao diện bỏ dòng kho chung của thương hiệu Ẩn ở nơi này
	levels := omap.New()
	for _, name := range shareNames(sh, "ncc") {
		levels.Set(name, sh.LevelAt("ncc", name))
	}
	byNoi.Set("ncc", omap.Of("default", placeDefault(sh, "ncc"), "levels", levels))
	own, ownB := []any{}, omap.New()
	if sh != nil {
		own, ownB = strsOut(sh.OwnNcc), brandsOut(sh.OwnNcc, sh.OwnNccBrands)
	}
	return omap.Of("spNoi", noi, "brandNoi", byNoi, "ownNcc", own, "ownNccBrands", ownB), nil
}

// placeDefault: mức ở nơi p của thương hiệu không có mức riêng nào (cùng luật contracts.DezonShare.LevelAt).
func placeDefault(sh *contracts.DezonShare, p string) string {
	switch {
	case sh == nil:
		return "price"
	case !sh.SpAt(p):
		return "hidden"
	}
	def := sh.BrandDefault
	if pl, ok := sh.BrandNoi[p]; ok {
		def = pl.Default
	}
	if def == "" {
		return "price"
	}
	return def
}

// shareNames: tên có mức riêng ở nơi p hoặc ở mức chung (bỏ lặp theo nccNorm, xếp theo nccLess).
func shareNames(sh *contracts.DezonShare, p string) []string {
	if sh == nil {
		return nil
	}
	var in []string
	for name := range sh.BrandNoi[p].Levels {
		in = append(in, name)
	}
	for name := range sh.BrandLevels {
		in = append(in, name)
	}
	sort.Strings(in) // map không giữ thứ tự: bỏ lặp ổn định
	return nccClean(in)
}

// shareTarget: công ty id phải có (404) và kho phải có (chưa migrate -> lỗi msgShareMig) -> id công ty chính ("" = chưa có).
func (s *Service) shareTarget(ctx context.Context, id string) (string, error) {
	main, _, err := s.shareTargetCo(ctx, id)
	return main, err
}

// shareTargetCo: như shareTarget, trả thêm dòng công ty id (CompanyByID).
func (s *Service) shareTargetCo(ctx context.Context, id string) (string, *omap.Map, error) {
	ct, err := s.repo.CompanyByID(ctx, id)
	if err != nil {
		return "", nil, err
	}
	if ct == nil {
		return "", nil, apperr.NotFound(msgNoCompany)
	}
	if s.shares == nil {
		return "", nil, apperr.New(msgShareMig + apperr.HDMig)
	}
	main, err := s.shares.MainCompanyID(ctx)
	return main, ct, err
}

// mainProjects: dự án của công ty chính -> [{maDA, ten}] theo tên + tập mã.
func (s *Service) mainProjects(ctx context.Context, main string) ([]any, map[string]bool, error) {
	out, codes := []any{}, map[string]bool{}
	if main == "" {
		return out, codes, nil
	}
	rows, err := s.shares.CompanyProjects(ctx, main)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range rows {
		code := strings.TrimSpace(jsval.Str(r.Val("ma_da")))
		if code == "" || codes[code] {
			continue
		}
		codes[code] = true
		out = append(out, omap.Of("maDA", code, "ten", jsval.Str(r.Val("ten_du_an"))))
	}
	return out, codes, nil
}

// DezonShare: cấu hình chia sẻ dữ liệu Dezon cho công ty id -> {share, options: {projects: [{maDA, ten}], brands: [tên]}, isMain,
// ceiling, typeKey, ownSuppliers}. share: giá trị lưu riêng của công ty (chưa cắt theo trần, để super sửa); chưa có dòng = trần nếu có, không thì
// mặc định (none, phần mặc định, price); projectCodes chỉ gồm mã còn là dự án của công ty chính. ceiling: trần của loại công ty
// (shareCeiling, null = không có trần); typeKey: cong_ty.phan_loai ("" = chưa phân loại).
// ownSuppliers: nhà cung cấp được chỉ định, hợp mọi tài khoản của công ty (dezon_share_own.go), chỉ đọc: PUT dezon-share bỏ qua.
// Công ty id là công ty chính -> share null, options rỗng, isMain true, ceiling null. Chỉ super (gắn ở route).
func (s *Service) DezonShare(ctx context.Context, id string) (*omap.Map, error) {
	main, co, err := s.shareTargetCo(ctx, id)
	if err != nil {
		return nil, err
	}
	loai := companyTypeOf(co)
	if strings.EqualFold(main, id) {
		return omap.Of("share", nil, "options", omap.Of("projects", []any{}, "brands", []any{}), "isMain", true,
			"ceiling", nil, "typeKey", loai, "ownSuppliers", []any{}), nil
	}
	row, err := s.shares.ShareRow(ctx, id)
	if err != nil {
		return nil, err
	}
	ceil, err := s.shareCeiling(ctx, loai, main)
	if err != nil {
		return nil, err
	}
	own, _, err := s.ownOf(ctx, id, "")
	if err != nil {
		return nil, err
	}
	projects, codes, err := s.mainProjects(ctx, main)
	if err != nil {
		return nil, err
	}
	brands := []string{}
	if main != "" {
		names, err := s.shares.BrandNames(ctx, main)
		if err != nil {
			return nil, err
		}
		brands = nccClean(names)
	}
	cfg := shareFromRow(row)
	if shareUnset(row) && ceil != nil {
		cfg = *ceil
	}
	kept := []string{}
	for _, c := range cfg.codes {
		if codes[c] {
			kept = append(kept, c)
		}
	}
	cfg.codes = kept
	var ceilOut any
	if ceil != nil {
		ceilOut = ceil.out()
	}
	return omap.Of("share", cfg.out(), "options", omap.Of("projects", projects, "brands", strsOut(brands)), "isMain", false,
		"ceiling", ceilOut, "typeKey", loai, "ownSuppliers", strsOut(own)), nil
}

// DezonShareOptions: danh sách chọn của chia sẻ dữ liệu Dezon không gắn công ty nhận (chia sẻ mặc định theo loại ở Quản trị Dezon Pro,
// form tạo công ty) -> {projects: [{maDA, ten}], brands: [tên]}, như options của DezonShare; chưa có công ty chính -> rỗng. Chỉ super (gắn ở route).
func (s *Service) DezonShareOptions(ctx context.Context) (*omap.Map, error) {
	if s.shares == nil {
		return nil, apperr.New(msgShareMig + apperr.HDMig)
	}
	main, err := s.shares.MainCompanyID(ctx)
	if err != nil {
		return nil, err
	}
	projects, _, err := s.mainProjects(ctx, main)
	if err != nil {
		return nil, err
	}
	brands := []string{}
	if main != "" {
		names, err := s.shares.BrandNames(ctx, main)
		if err != nil {
			return nil, err
		}
		brands = nccClean(names)
	}
	return omap.Of("projects", projects, "brands", strsOut(brands)), nil
}

// parseShare: áp thân PUT lên cấu hình đang có cur (khoá không gửi = giữ như đang có; null = mặc định của khoá đó).
// Sai dạng -> 400 msgShareShape (spNoi sai dạng -> 400 msgShareSpNoi); quá shareMax -> 400 msgShareTooMany.
func parseShare(cur shareCfg, b *omap.Map) (shareCfg, error) {
	bad := apperr.BadRequest(msgShareShape)
	out := cur
	if b.Has("projects") {
		m, ok := b.Val("projects").(string)
		if !ok || !shareModes[m] {
			return out, bad
		}
		out.mode = m
	}
	if b.Has("projectCodes") {
		v := b.Val("projectCodes")
		arr, ok := v.([]any)
		if !ok && !jsval.IsNullish(v) {
			return out, bad
		}
		for _, x := range arr {
			if _, ok := x.(string); !ok {
				return out, bad
			}
		}
		if len(arr) > shareMax {
			return out, apperr.BadRequest(msgShareTooMany)
		}
		out.codes = shareStrs(arr)
	}
	if b.Has("parts") {
		v := b.Val("parts")
		parts := make(map[string]bool, len(shareDefaults))
		for k, x := range cur.parts {
			parts[k] = x
		}
		if jsval.IsNullish(v) {
			for k, x := range shareDefaults {
				parts[k] = x
			}
		} else {
			m, ok := v.(*omap.Map)
			if !ok {
				return out, bad
			}
			for _, k := range m.Keys() {
				x, ok := m.Val(k).(bool)
				if _, known := shareDefaults[k]; !ok || !known {
					return out, bad
				}
				parts[k] = x
			}
		}
		out.parts = parts
	}
	def := cur.brands.def
	if b.Has("brandDefault") {
		lv, ok := parseLevel(b.Val("brandDefault"))
		if !ok {
			return out, bad
		}
		def = lv
	}
	entries := cur.brands.list
	if b.Has("brandLevels") {
		v := b.Val("brandLevels")
		entries = nil
		if !jsval.IsNullish(v) {
			m, ok := v.(*omap.Map)
			if !ok {
				return out, bad
			}
			if len(m.Keys()) > shareMax {
				return out, apperr.BadRequest(msgShareTooMany)
			}
			for _, k := range m.Keys() {
				lv, ok := parseLevel(m.Val(k))
				if !ok {
					return out, bad
				}
				entries = append(entries, brandEntry{k, lv})
			}
		}
	}
	out.brands = newBrandRow(def, brandDedup(entries))
	if b.Has("brandNoi") {
		byNoi, err := parseBrandNoi(out.byNoi, out.brands.def, b.Val("brandNoi"))
		if err != nil {
			return out, err
		}
		out.byNoi = byNoi
	}
	if b.Has("spNoi") {
		noi, err := parseNoi(cur.noi, b.Val("spNoi"))
		if err != nil {
			return out, err
		}
		out.noi = noi
	}
	if b.Has("projectDash") {
		v := b.Val("projectDash")
		x, ok := v.(bool)
		if !ok && !jsval.IsNullish(v) {
			return out, apperr.BadRequest(msgShareDash)
		}
		out.dash = x // null = mặc định (false)
	}
	return out, nil
}

// parseBrandNoi: khoá brandNoi của thân PUT áp lên cur: null = bỏ hết cấu hình theo nơi; nơi không gửi = giữ; nơi null = bỏ cấu hình
// của nơi đó (theo mức chung); nơi gửi {default, levels} = thay cả nơi (default thiếu = mức chung def; levels bỏ lặp theo nccNorm giữ
// mục sau cùng, bỏ mục bằng default của nơi). Nơi / khoá lạ, mức sai -> 400 msgShareBrandNoi; levels quá shareMax -> 400 msgShareTooMany.
func parseBrandNoi(cur map[string]brandRow, def level, v any) (map[string]brandRow, error) {
	bad := apperr.BadRequest(msgShareBrandNoi)
	if jsval.IsNullish(v) {
		return nil, nil
	}
	m, ok := v.(*omap.Map)
	if !ok {
		return nil, bad
	}
	out := make(map[string]brandRow, len(contracts.DezonPlaces))
	for k, x := range cur {
		out[k] = x
	}
	known := make(map[string]bool, len(contracts.DezonPlaces))
	for _, p := range contracts.DezonPlaces {
		known[p] = true
	}
	for _, p := range m.Keys() {
		if !known[p] {
			return nil, bad
		}
		pv := m.Val(p)
		if jsval.IsNullish(pv) {
			delete(out, p)
			continue
		}
		pm, ok := pv.(*omap.Map)
		if !ok {
			return nil, bad
		}
		pdef := def
		var entries []brandEntry
		for _, k := range pm.Keys() {
			switch k {
			case "default":
				lv, ok := parseLevel(pm.Val(k))
				if !ok {
					return nil, bad
				}
				pdef = lv
			case "levels":
				lv := pm.Val(k)
				if jsval.IsNullish(lv) {
					continue
				}
				lm, ok := lv.(*omap.Map)
				if !ok {
					return nil, bad
				}
				if len(lm.Keys()) > shareMax {
					return nil, apperr.BadRequest(msgShareTooMany)
				}
				for _, name := range lm.Keys() {
					x, ok := parseLevel(lm.Val(name))
					if !ok {
						return nil, bad
					}
					entries = append(entries, brandEntry{name, x})
				}
			default:
				return nil, bad
			}
		}
		out[p] = newBrandRow(pdef, brandDedup(entries))
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// parseNoi: khoá spNoi của thân PUT áp lên cur: null = mặc định (mọi nơi true); khoá con không gửi = giữ; khoá con lạ hoặc
// không phải bool -> 400 msgShareSpNoi.
func parseNoi(cur map[string]bool, v any) (map[string]bool, error) {
	out := defaultNoi()
	if jsval.IsNullish(v) {
		return out, nil
	}
	m, ok := v.(*omap.Map)
	if !ok {
		return nil, apperr.BadRequest(msgShareSpNoi)
	}
	for _, k := range shareNoi {
		if x, ok := cur[k]; ok {
			out[k] = x
		}
	}
	for _, k := range m.Keys() {
		x, ok := m.Val(k).(bool)
		if _, known := out[k]; !ok || !known {
			return nil, apperr.BadRequest(msgShareSpNoi)
		}
		out[k] = x
	}
	return out, nil
}

// SetDezonShare: super đặt cấu hình chia sẻ dữ liệu Dezon cho công ty id (thêm dòng nếu chưa có) -> share như GET.
// Thân {projects, projectCodes, parts, brandDefault, brandLevels, spNoi, brandNoi, projectDash}: khoá không gửi = giữ như đang có (chưa có dòng: mặc định).
// projectCodes phải là mã dự án của công ty chính (mã lạ -> 400 nêu tên); brandLevels bỏ lặp tên (giữ mục sau cùng) và bỏ mục
// bằng brandDefault. Công ty id là công ty chính / chưa có công ty chính -> 400.
func (s *Service) SetDezonShare(ctx context.Context, a *actor.Actor, id string, body *omap.Map) (*omap.Map, error) {
	if a == nil || !a.IsSuper() {
		return nil, apperr.Forbidden(msgOnlyAdmins)
	}
	main, err := s.shareTarget(ctx, id)
	if err != nil {
		return nil, err
	}
	if main == "" {
		return nil, apperr.BadRequest(msgShareNoMain)
	}
	if strings.EqualFold(main, id) {
		return nil, apperr.BadRequest(msgShareMain)
	}
	cfg, err := s.saveShare(ctx, id, main, body, a.U, false)
	if err != nil {
		return nil, err
	}
	return cfg.out(), nil
}

// saveShare: áp body (nil = {}) lên dòng đang có của công ty id rồi lưu (người sửa nguoiSua). Mã dự án không thuộc công ty chính main:
// dropUnknown thì bỏ mã đó (mặc định hệ thống áp lúc đăng ký), không thì 400 nêu tên (super đặt tay).
func (s *Service) saveShare(ctx context.Context, id, main string, body *omap.Map, nguoiSua string, dropUnknown bool) (shareCfg, error) {
	if body == nil {
		body = omap.New()
	}
	row, err := s.shares.ShareRow(ctx, id)
	if err != nil {
		return shareCfg{}, err
	}
	cfg, err := parseShare(shareFromRow(row), body)
	if err != nil {
		return shareCfg{}, err
	}
	if len(cfg.codes) > 0 {
		_, codes, err := s.mainProjects(ctx, main)
		if err != nil {
			return shareCfg{}, err
		}
		var unknown, kept []string
		for _, c := range cfg.codes {
			if codes[c] {
				kept = append(kept, c)
			} else {
				unknown = append(unknown, c)
			}
		}
		if dropUnknown {
			cfg.codes = append([]string{}, kept...)
		} else if len(unknown) > 0 {
			if len(unknown) > 5 {
				unknown = append(unknown[:5], "...")
			}
			return shareCfg{}, apperr.BadRequest(msgShareProject + strings.Join(unknown, ", "))
		}
	}
	save := cfg.row().Set("nguoi_sua", nguoiSua).Set("cap_nhat", s.now())
	if err := s.shares.SaveShare(ctx, id, save); err != nil {
		if thieuBangChiaSe(err) {
			return shareCfg{}, apperr.New(msgShareMig + apperr.HDMig)
		}
		return shareCfg{}, err
	}
	reqcache.Forget(ctx, shareCacheKey)
	return cfg, nil
}
