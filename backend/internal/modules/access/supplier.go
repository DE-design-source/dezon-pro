package access

// Phân quyền 3 mức theo thương hiệu (thay "Giá theo nhà cung cấp" N47; bảng access_supplier_scopes, migration 0079 / 0084 / 0093):
// quản trị viên đặt cho mỗi tài khoản nhân viên / Admin phụ mức xem sản phẩm theo thương hiệu (trường thuong_hieu; "" = "Chưa ghi
// thương hiệu"): hidden (Ẩn: không thấy sản phẩm), view (Thấy, không giá), price (Thấy, có giá). Mỗi tài khoản có 1 mức mặc định
// (thương hiệu không đặt riêng, kể cả thương hiệu thêm sau) + mức riêng từng thương hiệu. Không có dòng = mặc định view.
// Sản phẩm do chính người xem tạo luôn thấy cả giá. Admin công ty, super, Mod Dezon Pro không bị giới hạn.
// Áp qua contracts.OwnerRules (owner.go): khoá chủ của sản phẩm là contracts.OwnerKey(người tạo, thương hiệu); mức < price ->
// bỏ Xem nhóm giá của tab sanpham, bỏ Sửa thuong_hieu (không tự đổi thương hiệu để mở giá); mức hidden -> HidesRow (bỏ cả dòng).
// Dòng lưu: {cong_ty_id, tai_khoan_id, muc_mac_dinh, muc_thuong_hieu: {"<tên>": "<mức>"}}; route GET / PUT /api/v1/users/:id/brand-access.
// Cột cũ tat_ca_ncc, ds_ncc, tai_khoan_ncc: deprecated từ 0093, không đọc / ghi nữa.

import (
	"context"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// Thông báo lỗi của mức xem theo thương hiệu.
const (
	msgBrandShape     = `Thương hiệu được xem phải có dạng {"defaultLevel": "hidden" | "view" | "price", "brands": [{"name": "tên thương hiệu", "level": "hidden" | "view" | "price"}]}`
	msgBrandAdmin     = "Mức xem theo thương hiệu chỉ áp cho nhân viên và Admin phụ"
	msgBrandMig       = "Chưa có cột mức xem theo thương hiệu (migration 0093_access_brand_levels). "
	msgBrandTooMany   = "Quá nhiều thương hiệu (tối đa 2000)"
	msgBrandExceed    = "Bạn chỉ cấp được mức xem thương hiệu trong phạm vi của mình: "
	brandEmptyLabel   = "Chưa ghi thương hiệu" // tên hiển thị của mục "" (sản phẩm chưa ghi thương hiệu)
	brandDefaultLabel = "Mức mặc định"         // cho câu báo lỗi vượt quyền ở mức mặc định
	brandMax          = 2000
)

const (
	brandModule   = "qs"
	brandTab      = "sanpham"
	brandCacheKey = "access.brand:"
)

// brandGia: mục nhóm giá của tab sanpham bị ẩn khi mức < price; brandItem: mục thương hiệu (bị bỏ Sửa cùng điều kiện).
var brandGia = map[string]bool{"gia_ban_le": true, "ck_dai_ly_pct": true, "giaDaiLy": true, "gia_ban_bo_nguon": true}

const brandItem = "thuong_hieu"

// level: mức xem theo thương hiệu, thứ tự hidden < view < price.
type level int8

const (
	lvHidden level = iota
	lvView
	lvPrice
)

var (
	levelKeys   = [...]string{"hidden", "view", "price"}
	levelLabels = [...]string{"Ẩn", "Thấy, không giá", "Thấy, có giá"}
)

func parseLevel(v any) (level, bool) {
	s, _ := v.(string)
	for i, k := range levelKeys {
		if s == k {
			return level(i), true
		}
	}
	return lvView, false
}

// nccNorm: dạng so sánh tên thương hiệu: NFC (dấu tiếng Việt dựng sẵn / tổ hợp như nhau), gộp khoảng trắng, chữ thường.
func nccNorm(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

func nccLabel(s string) string {
	if s == "" {
		return brandEmptyLabel
	}
	return s
}

// nccLess: thứ tự hiển thị: theo dạng so sánh, rồi theo cách viết.
func nccLess(x, y string) bool {
	a, b := nccNorm(x), nccNorm(y)
	if a != b {
		return a < b
	}
	return x < y
}

// nccClean: bỏ khoảng trắng đầu cuối, bỏ lặp (theo nccNorm, giữ cách viết gặp trước), "" đứng đầu, còn lại theo chữ thường.
func nccClean(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range in {
		x = strings.TrimSpace(x)
		k := nccNorm(x)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, x)
	}
	sort.SliceStable(out, func(i, j int) bool { return nccLess(out[i], out[j]) })
	return out
}

func strsOut(in []string) []any {
	out := make([]any, len(in))
	for i, x := range in {
		out[i] = x
	}
	return out
}

// brandEntry: mức riêng của 1 thương hiệu (tên đã bỏ khoảng trắng đầu cuối).
type brandEntry struct {
	name string
	lv   level
}

// brandRow: mức đã tính của 1 tài khoản: has = có dòng lưu; levels: nccNorm(tên) -> mức riêng (khác def); list: mục riêng theo thứ tự hiển thị.
type brandRow struct {
	has    bool
	def    level
	levels map[string]level
	list   []brandEntry
}

// newBrandRow: entries đã bỏ lặp (brandDedup); bỏ mục bằng mặc định, xếp theo nccLess.
func newBrandRow(def level, entries []brandEntry) brandRow {
	out := brandRow{def: def, levels: map[string]level{}}
	for _, e := range entries {
		if e.lv == def {
			continue
		}
		out.levels[nccNorm(e.name)] = e.lv
		out.list = append(out.list, e)
	}
	sort.SliceStable(out.list, func(i, j int) bool { return nccLess(out.list[i].name, out.list[j].name) })
	return out
}

// brandDedup: bỏ khoảng trắng đầu cuối, lặp tên (theo nccNorm) -> giữ mục sau cùng.
func brandDedup(in []brandEntry) []brandEntry {
	at := map[string]int{}
	out := []brandEntry{}
	for _, e := range in {
		e.name = strings.TrimSpace(e.name)
		k := nccNorm(e.name)
		if i, ok := at[k]; ok {
			out[i] = e
			continue
		}
		at[k] = len(out)
		out = append(out, e)
	}
	return out
}

// of: mức của thương hiệu brand.
func (b brandRow) of(brand string) level {
	if lv, ok := b.levels[nccNorm(brand)]; ok {
		return lv
	}
	return b.def
}

// free: không giới hạn gì (mặc định price, không có mục riêng).
func (b brandRow) free() bool { return b.def == lvPrice && len(b.levels) == 0 }

// levelsOut: dạng lưu {"<tên>": "<mức>"} theo thứ tự hiển thị.
func (b brandRow) levelsOut() *omap.Map {
	out := omap.New()
	for _, e := range b.list {
		out.Set(e.name, levelKeys[e.lv])
	}
	return out
}

// listOut: dạng trả client [{name, level}].
func (b brandRow) listOut() []any {
	out := make([]any, len(b.list))
	for i, e := range b.list {
		out[i] = omap.Of("name", e.name, "level", levelKeys[e.lv])
	}
	return out
}

// brandScope: giới hạn của 1 người xem: viewer = username chữ thường.
type brandScope struct {
	viewer string
	row    brandRow
}

// levelOf: mức áp cho dòng có khoá chủ key: khoá không phải của sản phẩm (contracts.OwnerBrand) / sản phẩm do người xem tạo -> price.
func (n *brandScope) levelOf(key string) level {
	if n == nil {
		return lvPrice
	}
	brand, ok := contracts.OwnerBrand(key)
	if !ok || (n.viewer != "" && ownerKey(contracts.OwnerUser(key)) == n.viewer) {
		return lvPrice
	}
	return n.row.of(brand)
}

// hidesPrice: dòng bị ẩn giá (mức < price).
func (n *brandScope) hidesPrice(key string) bool { return n.levelOf(key) < lvPrice }

// hidesRow: dòng bị bỏ hẳn (mức hidden).
func (n *brandScope) hidesRow(key string) bool { return n.levelOf(key) == lvHidden }

// denied: luật thương hiệu của Denied (action đã chuẩn hoá, "" -> "view").
func (n *brandScope) denied(tab, key, item, action string) bool {
	if tab != brandTab || (!brandGia[item] && (item != brandItem || action != "edit")) {
		return false
	}
	return n.hidesPrice(key)
}

// brandState: mức của tài khoản uid ở công ty ct (bộ đệm theo request). Không có kho -> không giới hạn (price).
// Chưa migrate 0093 -> lỗi msgBrandMig; lỗi khác trả nguyên.
func (s *Service) brandState(ctx context.Context, uid, ct string) (brandRow, error) {
	if s.brands == nil {
		return brandRow{def: lvPrice}, nil
	}
	key := brandCacheKey + uid + "|" + ct
	if v, ok := reqcache.Get(ctx, key); ok {
		return v.(brandRow), nil
	}
	r, err := s.brands.BrandScope(ctx, ct, uid)
	if err != nil {
		return brandRow{}, brandMigErr(err)
	}
	out := newBrandRow(lvView, nil)
	if r != nil {
		def, _ := parseLevel(r.Val("muc_mac_dinh")) // CHECK của 0093 giữ giá trị hợp lệ; lạ -> view
		var entries []brandEntry
		if m, ok := r.Val("muc_thuong_hieu").(*omap.Map); ok {
			for _, k := range m.Keys() {
				if lv, ok := parseLevel(m.Val(k)); ok {
					entries = append(entries, brandEntry{k, lv})
				}
			}
		}
		out = newBrandRow(def, brandDedup(entries))
		out.has = true
	}
	reqcache.Set(ctx, key, out)
	return out, nil
}

// brandOfActor: mức của người đang đăng nhập. Mod của Dezon Pro: không giới hạn theo thương hiệu (không có màn hình cấp riêng cho
// Mod ở từng công ty) - giá vốn / giá NCC vẫn theo mục nhỏ của vai trò.
func (s *Service) brandOfActor(ctx context.Context, a *actor.Actor) (brandRow, error) {
	if a.Mod {
		return brandRow{def: lvPrice}, nil
	}
	return s.brandState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
}

// BrandAccess: mức xem theo thương hiệu của tài khoản id -> {defaultLevel, brands: [{name, level}], options} (options: thương
// hiệu đang có trên sản phẩm của công ty + kho chung (chỉ thương hiệu Dezon mà tài khoản được thấy, sharedBrands), "" đứng đầu). Admin công ty / super: price, brands []. Ai xem được: như GET /users/:id/access.
func (s *Service) BrandAccess(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	return s.brandOut(ctx, u)
}

func (s *Service) brandOut(ctx context.Context, u *omap.Map) (*omap.Map, error) {
	ct, uid := jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id"))
	st := brandRow{def: lvPrice}
	if r := roleOf(u); r != "admin" && r != "super" {
		var err error
		if st, err = s.brandState(ctx, uid, ct); err != nil {
			return nil, err
		}
	}
	opts := []string{""}
	if s.brands != nil && ct != "" {
		cts, err := s.nccCompanies(ctx, ct)
		if err != nil {
			return nil, err
		}
		for _, c := range cts {
			names, err := s.brands.BrandNames(ctx, c)
			if err != nil {
				return nil, err
			}
			if c != ct {
				own := uid
				if roleOf(u) == "super" {
					own = ""
				}
				if names, err = s.sharedBrands(ctx, ct, own, names); err != nil {
					return nil, err
				}
			}
			opts = append(opts, names...)
		}
		opts = nccClean(opts)
	}
	return omap.Of("defaultLevel", levelKeys[st.def], "brands", st.listOut(), "options", strsOut(opts)), nil
}

// sharedBrands: trong names (thương hiệu của công ty chính) chỉ giữ tên công ty ct được thấy ở ít nhất 1 nơi hoặc thuộc nhà cung cấp
// được chỉ định cho tài khoản uid ("" = hợp mọi tài khoản của ct), để danh sách chọn không lộ tên thương hiệu đang ẩn.
func (s *Service) sharedBrands(ctx context.Context, ct, uid string, names []string) ([]string, error) {
	sh, err := s.shareOfUser(ctx, ct, uid)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		see := sh.OwnBrand(n)
		for _, p := range contracts.DezonPlaces {
			see = see || sh.LevelAt(p, n) != "hidden"
		}
		if see {
			out = append(out, n)
		}
	}
	return out, nil
}

// parseBrands: brands client gửi (null / thiếu = []) -> mục đã bỏ lặp (giữ mục sau cùng). Sai dạng -> 400 msgBrandShape.
func parseBrands(v any) ([]brandEntry, error) {
	arr, ok := v.([]any)
	if !ok && !jsval.IsNullish(v) {
		return nil, apperr.BadRequest(msgBrandShape)
	}
	out := make([]brandEntry, 0, len(arr))
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok {
			return nil, apperr.BadRequest(msgBrandShape)
		}
		name, ok := m.Val("name").(string)
		if !ok {
			return nil, apperr.BadRequest(msgBrandShape)
		}
		lv, ok := parseLevel(m.Val("level"))
		if !ok {
			return nil, apperr.BadRequest(msgBrandShape)
		}
		out = append(out, brandEntry{name, lv})
	}
	return brandDedup(out), nil
}

// SetBrandAccess: đặt mức xem theo thương hiệu của tài khoản id (nhân viên / Admin phụ; admin công ty / super -> 400).
// defaultLevel: "hidden" | "view" | "price"; brands: [{name, level}] (null / thiếu = []), lặp tên giữ mục sau cùng, mục bằng mặc
// định bị bỏ. Ai sửa được: như PUT /users/:id/access. Người gọi là subadmin còn bị giới hạn: không cấp mức cao hơn mức của chính
// mình (mặc định và từng thương hiệu); mức đích đang có thì giữ được -> 403.
func (s *Service) SetBrandAccess(ctx context.Context, a *actor.Actor, id string, defaultLevel, brands any) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, true)
	if err != nil {
		return nil, err
	}
	switch roleOf(u) {
	case "super", "admin":
		return nil, apperr.BadRequest(msgBrandAdmin)
	}
	ct, vid := jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id"))
	if ct == "" {
		return nil, apperr.BadRequest(msgUserNoCt)
	}
	def, ok := parseLevel(defaultLevel)
	if !ok {
		return nil, apperr.BadRequest(msgBrandShape)
	}
	entries, err := parseBrands(brands)
	if err != nil {
		return nil, err
	}
	if len(entries) > brandMax {
		return nil, apperr.BadRequest(msgBrandTooMany)
	}
	want := newBrandRow(def, entries)
	if a.IsSubAdmin() {
		mine, err := s.brandState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
		if err != nil {
			return nil, err
		}
		if !mine.free() {
			cur, err := s.brandState(ctx, vid, ct)
			if err != nil {
				return nil, err
			}
			if name, lv, bad := brandExceed(want, mine, cur); bad {
				return nil, apperr.Forbidden(msgBrandExceed + name + " (" + levelLabels[lv] + ")")
			}
		}
	}
	if s.brands == nil {
		return nil, apperr.New(msgBrandMig + apperr.HDMig)
	}
	if err := s.brands.SaveBrandScope(ctx, ct, vid, levelKeys[want.def], want.levelsOut(), a.U, s.now()); err != nil {
		return nil, brandMigErr(err)
	}
	reqcache.Forget(ctx, brandCacheKey)
	return s.brandOut(ctx, u)
}

// brandNames: tên thương hiệu của các mục riêng trong rows (bỏ lặp theo nccNorm, thứ tự hiển thị).
func brandNames(rows ...brandRow) []string {
	var names []string
	for _, r := range rows {
		for _, e := range r.list {
			names = append(names, e.name)
		}
	}
	return nccClean(names)
}

// brandExceed: mức mới want vượt cả mức của subadmin mine lẫn mức đích đang có cur ở đâu: mặc định trước, rồi từng thương hiệu
// có mục riêng ở một trong ba bên -> (nhãn, mức mới, true).
func brandExceed(want, mine, cur brandRow) (string, level, bool) {
	if want.def > mine.def && want.def > cur.def {
		return brandDefaultLabel, want.def, true
	}
	for _, n := range brandNames(want, mine, cur) {
		if w := want.of(n); w > mine.of(n) && w > cur.of(n) {
			return nccLabel(n), w, true
		}
	}
	return "", 0, false
}

// nccWithin: a (subadmin) còn bị giới hạn theo thương hiệu thì mọi mức của tài khoản đích u (mặc định và từng thương hiệu) không
// được cao hơn mức của a, và thương hiệu của sản phẩm do u tự tạo (u luôn thấy giá) phải có mức price ở a; không thì 403 msgTargetExceed.
func (s *Service) nccWithin(ctx context.Context, a *actor.Actor, u *omap.Map) error {
	mine, err := s.brandState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
	if err != nil || mine.free() {
		return err
	}
	pre := msgTargetExceed + "Thương hiệu được xem > "
	if r := roleOf(u); r == "admin" || r == "super" {
		return apperr.Forbidden(pre + brandDefaultLabel + " (" + levelLabels[lvPrice] + ")")
	}
	theirs, err := s.brandState(ctx, jsval.Str(u.Val("id")), jsval.Str(u.Val("cong_ty_id")))
	if err != nil {
		return err
	}
	if theirs.def > mine.def {
		return apperr.Forbidden(pre + brandDefaultLabel + " (" + levelLabels[theirs.def] + ")")
	}
	for _, n := range brandNames(mine, theirs) {
		if lv := theirs.of(n); lv > mine.of(n) {
			return apperr.Forbidden(pre + nccLabel(n) + " (" + levelLabels[lv] + ")")
		}
	}
	// u luôn thấy giá sản phẩm do chính u tạo: đăng nhập thay u sẽ thấy giá các thương hiệu đó
	name := jsval.Str(u.Val("username"))
	if name == "" || s.brands == nil {
		return nil
	}
	cts, err := s.nccCompanies(ctx, jsval.Str(u.Val("cong_ty_id")))
	if err != nil {
		return err
	}
	own, err := s.brands.CreatorBrands(ctx, cts, name)
	if err != nil {
		return err
	}
	for _, x := range nccClean(own) {
		if mine.of(x) < lvPrice {
			return apperr.Forbidden(pre + nccLabel(x) + " (sản phẩm do " + name + " tạo)")
		}
	}
	return nil
}

// nccCompanies: công ty ct + công ty chính (la_cong_ty_chinh) nếu ct được dùng kho sản phẩm chung (nơi tài khoản của ct đọc được sản phẩm).
func (s *Service) nccCompanies(ctx context.Context, ct string) ([]string, error) {
	if ct == "" {
		return nil, nil
	}
	dz, err := s.brands.SharedCatalogCompany(ctx, ct)
	if err != nil {
		return nil, err
	}
	if dz == "" {
		return []string{ct}, nil
	}
	return []string{ct, dz}, nil
}

// CreatorNameInUse (contracts.CreatorNameChecker): username đang là người tạo của sản phẩm nào đó (mọi công ty). Tài khoản mới
// mang username này sẽ được coi là người tạo các sản phẩm đó và thấy giá bất kể mức theo thương hiệu.
func (s *Service) CreatorNameInUse(ctx context.Context, username string) (bool, error) {
	if s.brands == nil {
		return false, nil
	}
	return s.brands.CreatorNameInUse(ctx, strings.TrimSpace(username))
}

// brandMigErr: chưa chạy migration 0093 (hoặc 0079) -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func brandMigErr(err error) error {
	if thieuCotThuongHieu(err) {
		return apperr.New(msgBrandMig + apperr.HDMig)
	}
	return err
}
