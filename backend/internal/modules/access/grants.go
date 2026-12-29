package access

import (
	"sort"
	"strings"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Set: quyền đã TRẢI RA theo danh mục: module -> tab (không có "*") -> tập thao tác (bit).
// Chỉ chứa ô khác 0; thao tác tab không hỗ trợ đã bị bỏ.
//
// Mục nhỏ bị bỏ nằm ở khoá riêng "!<module>" -> "tab#mục" -> thao tác bị bỏ (không lẫn vào khoá tab, nên any / tab "" / Out
// không đếm nhầm mục là tab). Tập không có khoá này (cách cũ, trần "*", super) = mọi mục theo quyền tab.
type Set map[string]map[string]mask

func (s Set) put(m, t string, b mask) {
	b &= tabMask[m][t]
	if b == 0 {
		return
	}
	if s[m] == nil {
		s[m] = map[string]mask{}
	}
	s[m][t] |= b
}

func (s Set) get(m, t string) mask { return s[m][t] }

// deny: bỏ thêm thao tác b của mục id ("tab#mục"); bỏ "view" = bỏ mọi thao tác của mục.
func (s Set) deny(m, id string, b mask) {
	full := itemMask[m][id]
	if b&actionBit["view"] != 0 {
		b = full
	}
	if b &= full; b == 0 {
		return
	}
	if s[DenyKey+m] == nil {
		s[DenyKey+m] = map[string]mask{}
	}
	s[DenyKey+m][id] |= b
}

// denyCarry: mục của tab ra đời sau, chứa cùng loại số với một mục cũ: bỏ "view" ở mục cũ (from) là bỏ luôn mục mới (khoá). Nhờ vậy người /
// công ty đã bị ẩn giá nhà cung cấp ở Bóc tách không thấy lại qua Gửi yêu cầu báo giá (N73), dù có tab đó nhờ quyền cũ, nhờ "*" hay nhờ
// dòng quyền lưu trước khi có tab. Chỉ tính lúc đọc, không chép vào dòng quyền lưu (mở lại mục cũ thì mục mới tự mở).
var denyCarry = map[string]string{"qs/" + itemID("guibaogia", "giaNcc"): itemID("boc", "giaNCC")}

// denied: thao tác bị bỏ của mục id (gồm cả phần kéo theo từ denyCarry).
func (s Set) denied(m, id string) mask {
	if from := denyCarry[m+"/"+id]; from != "" && s[DenyKey+m][from]&actionBit["view"] != 0 {
		return itemMask[m][id]
	}
	return s[DenyKey+m][id]
}

// addDenies: thêm mọi mục bị bỏ của các tập o (giao quyền các cấp = hợp danh sách bỏ).
func (s Set) addDenies(o ...Set) {
	for _, x := range o {
		for k, items := range x {
			m, ok := strings.CutPrefix(k, DenyKey)
			if !ok {
				continue
			}
			for id, b := range items {
				s.deny(m, id, b)
			}
		}
	}
	s.addCats(o...)
}

// tabsOnly: chỉ phần quyền tab (không mục nào bị bỏ).
func (s Set) tabsOnly() Set {
	out := Set{}
	for k, tabs := range s {
		if !strings.HasPrefix(k, DenyKey) && !strings.HasPrefix(k, CatKey) {
			out[k] = tabs
		}
	}
	return out
}

// onlyDenies: chỉ các mục bị bỏ (cả quyền hạng mục).
func (s Set) onlyDenies() Set {
	out := Set{}
	out.addDenies(s)
	return out
}

func (s Set) hasDenies() bool {
	for k := range s {
		if strings.HasPrefix(k, DenyKey) {
			return true
		}
	}
	return s.hasCats()
}

// fullSet: mọi thao tác của mọi tab (super; công ty / admin chưa bị giới hạn).
func fullSet() Set {
	out := Set{}
	for _, m := range cat.Modules {
		for _, t := range m.Tabs {
			out.put(m.Key, t.Key, tabMask[m.Key][t.Key])
		}
	}
	return out
}

// intersect: giao các tập (thu quyền ở cấp trên thì cấp dưới tự mất); mục bị bỏ ở bất kỳ tập nào = bị bỏ.
func intersect(sets ...Set) Set {
	if len(sets) == 0 {
		return Set{}
	}
	out := Set{}
	for m, tabs := range sets[0] {
		for t, b := range tabs {
			for _, o := range sets[1:] {
				b &= o.get(m, t)
			}
			out.put(m, t, b) // khoá "!<module>" không có trong tabMask -> bỏ qua
		}
	}
	out.addDenies(sets...)
	return out
}

// minus: ô của a không có trong b (chỉ quyền tab, không tính mục nhỏ).
func minus(a, b Set) Set {
	out := Set{}
	for m, tabs := range a {
		for t, x := range tabs {
			out.put(m, t, x&^b.get(m, t))
		}
	}
	return out
}

// firstOutside: ô đầu tiên (theo thứ tự danh mục; tab rồi tới các mục của tab, mục có tab = "tab#mục") có trong want mà
// không có trong have; ok = false khi want là tập con. Chỉ so quyền tab: truyền have.tabsOnly().
func firstOutside(want, have Set) (module, tab, action string, ok bool) {
	for _, m := range cat.Modules {
		dens := len(have[DenyKey+m.Key]) > 0
		for _, t := range m.Tabs {
			w := want.get(m.Key, t.Key)
			if a := firstAction(w &^ have.get(m.Key, t.Key)); a != "" {
				return m.Key, t.Key, a, true
			}
			if w == 0 {
				continue
			}
			if dens {
				for _, it := range t.Items {
					id := itemID(t.Key, it.Key)
					if a := firstAction(w & have.denied(m.Key, id) &^ want.denied(m.Key, id)); a != "" {
						return m.Key, id, a, true
					}
				}
			}
			if id, a := catOutside(m, t, w, want, have); a != "" {
				return m.Key, id, a, true
			}
		}
	}
	return "", "", "", false
}

// catOutside: hạng mục đầu tiên (thứ tự cây) mà have bỏ (dòng / cột) còn want không bỏ, ở tab t (thao tác tab của want: w).
// Xét mã của cả hai bên: want đặt riêng {} ở con (3.2) của mã have bỏ (3) cũng là vượt.
func catOutside(m Module, t Tab, w mask, want, have Set) (string, string) {
	items := catItems[m.Key][t.Key]
	if items == nil || len(have[CatKey+m.Key]) == 0 {
		return "", ""
	}
	set := map[string]bool{}
	have.catCodes(m.Key, t.Key, set)
	want.catCodes(m.Key, t.Key, set)
	codes := make([]string, 0, len(set))
	for c := range set {
		codes = append(codes, c)
	}
	sort.Slice(codes, func(i, j int) bool { return codeLess(codes[i], codes[j]) })
	for _, code := range codes {
		id := catID(t.Key, code)
		if a := firstAction(w & have.catDenied(m.Key, t.Key, code, CatRow) & actionBit["view"] &^ want.catDenied(m.Key, t.Key, code, CatRow)); a != "" {
			return id + itemSep + CatRow, a
		}
		for _, it := range t.Items {
			if items[it.Key] == 0 {
				continue
			}
			hb := have.catDenied(m.Key, t.Key, code, it.Key) & items[it.Key]
			wb := want.catDenied(m.Key, t.Key, code, it.Key) | want.denied(m.Key, itemID(t.Key, it.Key))
			if wb&actionBit["view"] != 0 {
				continue
			}
			if a := firstAction(w & hb &^ wb); a != "" {
				return id + itemSep + it.Key, a
			}
		}
	}
	return "", ""
}

func firstAction(b mask) string {
	for _, a := range cat.Actions {
		if b&actionBit[a.Key] != 0 {
			return a.Key
		}
	}
	return ""
}

// any: có thao tác act ở ít nhất 1 tab của module.
func (s Set) any(module string, act mask) bool {
	for _, b := range s[module] {
		if b&act != 0 {
			return true
		}
	}
	return false
}

// Out: dạng JSON trả client {"<module>": {"<tab>": ["view", ...]}}, đúng thứ tự danh mục, không có "*". Tab được cấp mà có
// mục bị bỏ -> thêm khoá "!" cuối module (không có mục bị bỏ: không có khoá này).
func (s Set) Out() *omap.Map {
	out := omap.New()
	for _, m := range cat.Modules {
		tabs := s[m.Key]
		if len(tabs) == 0 {
			continue
		}
		mo := omap.New()
		for _, t := range m.Tabs {
			if b := tabs[t.Key]; b != 0 {
				mo.Set(t.Key, actionsOf(b))
			}
		}
		if d := s.denyOut(m, false); d != nil {
			mo.Set(DenyKey, d)
		}
		if c := s.catOut(m, false); c != nil {
			mo.Set(CatKey, c)
		}
		out.Set(m.Key, mo)
	}
	return out
}

// denyOut: các mục bị bỏ của module m theo thứ tự danh mục {"<tab>": {"<mục>": [thao tác]}}; nil = không có.
// all = false: chỉ thao tác tab đang được cấp; true: mọi mục (bản lưu).
func (s Set) denyOut(m Module, all bool) *omap.Map {
	dens := s[DenyKey+m.Key]
	if len(dens) == 0 {
		return nil
	}
	out := omap.New()
	for _, t := range m.Tabs {
		to := omap.New()
		for _, it := range t.Items {
			b := dens[itemID(t.Key, it.Key)]
			if !all {
				b = s.denied(m.Key, itemID(t.Key, it.Key)) & s.get(m.Key, t.Key)
			}
			if b != 0 {
				to.Set(it.Key, actionsOf(b))
			}
		}
		if to.Len() > 0 {
			out.Set(t.Key, to)
		}
	}
	if out.Len() == 0 {
		return nil
	}
	return out
}

// withDenies: grants dạng lưu g thêm mục bị bỏ của d vào khoá "!" từng module (hợp với mục đã bỏ sẵn trong g). Module chưa có
// trong g cũng được thêm (chỉ có "!", chưa cấp tab nào). d không có mục nào -> trả nguyên g.
func withDenies(g *omap.Map, d Set) *omap.Map {
	if !d.hasDenies() {
		return g
	}
	all := expand(g).onlyDenies()
	all.addDenies(d)
	out := omap.New()
	for _, m := range cat.Modules {
		mo, _ := g.Val(m.Key).(*omap.Map)
		dm, cm := all.denyOut(m, true), all.catOut(m, true)
		if dm != nil || cm != nil {
			if mo == nil {
				mo = omap.New()
			} else {
				mo = mo.Clone()
				mo.Delete(DenyKey)
				mo.Delete(CatKey)
			}
			if dm != nil {
				mo.Set(DenyKey, dm)
			}
			if cm != nil {
				mo.Set(CatKey, cm)
			}
		}
		if mo != nil {
			out.Set(m.Key, mo)
		}
	}
	return out
}

// deniesIn: các mục bị bỏ của s thuộc module có trong grants g.
func (s Set) deniesIn(g *omap.Map) Set {
	out := Set{}
	for _, m := range cat.Modules {
		if !g.Has(m.Key) {
			continue
		}
		if d := s[DenyKey+m.Key]; len(d) > 0 {
			out[DenyKey+m.Key] = d
		}
		if c := s[CatKey+m.Key]; len(c) > 0 {
			out[CatKey+m.Key] = c
		}
	}
	return out
}

func actionsOf(b mask) []any {
	out := []any{}
	for _, a := range cat.Actions {
		if b&actionBit[a.Key] != 0 {
			out = append(out, a.Key)
		}
	}
	return out
}

// expand: grants đã lưu (dạng {"module": {"tab" | "*": [thao tác]}}) -> Set. Khoá / thao tác lạ bị bỏ qua
// (dữ liệu cũ sau khi danh mục đổi không làm hỏng việc đọc). Khoá "!" của module = các mục bị bỏ.
func expand(v any) Set {
	out := Set{}
	g, ok := v.(*omap.Map)
	if !ok {
		return out
	}
	for _, m := range cat.Modules {
		tabs, ok := g.Val(m.Key).(*omap.Map)
		if !ok {
			continue
		}
		star := maskOf(tabs.Val(TabAll))
		for _, t := range m.Tabs {
			out.put(m.Key, t.Key, star|maskOf(tabs.Val(t.Key)))
		}
		out.readDenies(m.Key, tabs.Val(DenyKey))
		out.readCats(m.Key, tabs.Val(CatKey))
	}
	return out
}

// readDenies: thêm các mục bị bỏ từ khoá "!" {"<tab>": {"<mục>": [thao tác]}} của module mk; khoá lạ bị bỏ qua.
func (s Set) readDenies(mk string, v any) {
	d, ok := v.(*omap.Map)
	if !ok {
		return
	}
	for _, t := range modIdx[mk].Tabs {
		items, ok := d.Val(t.Key).(*omap.Map)
		if !ok {
			continue
		}
		for _, it := range t.Items {
			s.deny(mk, itemID(t.Key, it.Key), maskOf(items.Val(it.Key)))
		}
	}
}

func maskOf(v any) mask {
	arr, _ := v.([]any)
	var b mask
	for _, x := range arr {
		if s, ok := x.(string); ok {
			b |= actionBit[s]
		}
	}
	return b
}

const msgShape = `Quyền phải có dạng {"phân hệ": {"tab": ["view", ...]}}`

const msgDenyShape = `Mục bị bỏ phải có dạng {"!": {"tab": {"mục": ["view", ...]}}}`

// parseGrants: kiểm grants client gửi theo danh mục -> bản chuẩn hoá để lưu (đúng thứ tự danh mục, bỏ trùng,
// bỏ ô rỗng; giữ "*"; khoá "!" đứng cuối module, bỏ "view" thì bỏ luôn "edit"). Khoá / thao tác lạ -> lỗi 400 tiếng Việt.
func parseGrants(v any) (*omap.Map, error) {
	g, ok := v.(*omap.Map)
	if !ok {
		return nil, apperr.BadRequest(msgShape)
	}
	for _, mk := range g.Keys() {
		m := modIdx[mk]
		if m == nil {
			return nil, apperr.BadRequest("Phân hệ không có trong danh mục quyền: " + mk)
		}
		tabs, ok := g.Val(mk).(*omap.Map)
		if !ok {
			return nil, apperr.BadRequest(msgShape)
		}
		for _, tk := range tabs.Keys() {
			if tk == DenyKey {
				if err := checkDenies(m, tabs.Val(tk)); err != nil {
					return nil, err
				}
				continue
			}
			if tk == CatKey {
				if err := checkCats(m, tabs.Val(tk)); err != nil {
					return nil, err
				}
				continue
			}
			allowed := modMask[mk]
			if tk != TabAll {
				if tabMask[mk][tk] == 0 {
					return nil, apperr.BadRequest("Tab không có trong phân hệ " + m.Label + ": " + tk)
				}
				allowed = tabMask[mk][tk]
			}
			arr, ok := tabs.Val(tk).([]any)
			if !ok {
				return nil, apperr.BadRequest(msgShape)
			}
			if err := checkActions(arr, allowed, m, tk); err != nil {
				return nil, err
			}
		}
	}
	out := omap.New()
	for _, m := range cat.Modules {
		tabs, ok := g.Val(m.Key).(*omap.Map)
		if !ok {
			continue
		}
		mo := omap.New()
		if b := maskOf(tabs.Val(TabAll)); b != 0 {
			mo.Set(TabAll, actionsOf(b))
		}
		for _, t := range m.Tabs {
			if b := maskOf(tabs.Val(t.Key)); b != 0 {
				mo.Set(t.Key, actionsOf(b))
			}
		}
		dens := Set{}
		dens.readDenies(m.Key, tabs.Val(DenyKey))
		if d := dens.denyOut(m, true); d != nil {
			mo.Set(DenyKey, d)
		}
		dens.readCats(m.Key, tabs.Val(CatKey))
		if c := dens.catOut(m, true); c != nil {
			mo.Set(CatKey, c)
		}
		if mo.Len() > 0 {
			out.Set(m.Key, mo)
		}
	}
	return out, nil
}

// checkActions: mọi phần tử là thao tác trong allowed; tab = khoá tab / "*" / "tab#mục" (cho câu báo lỗi).
func checkActions(arr []any, allowed mask, m *Module, tab string) error {
	for _, x := range arr {
		s, ok := x.(string)
		if !ok || actionBit[s] == 0 {
			return apperr.BadRequest("Thao tác không hợp lệ: " + jsval.ToString(x))
		}
		if allowed&actionBit[s] == 0 {
			return apperr.BadRequest("Thao tác " + actionLabel(s) + " không áp dụng cho " + m.Label + " > " + tabName(m, tab))
		}
	}
	return nil
}

// checkDenies: kiểm khoá "!" của module m client gửi; tab / mục / thao tác lạ -> 400.
func checkDenies(m *Module, v any) error {
	d, ok := v.(*omap.Map)
	if !ok {
		return apperr.BadRequest(msgDenyShape)
	}
	for _, tk := range d.Keys() {
		if tabMask[m.Key][tk] == 0 {
			return apperr.BadRequest("Tab không có trong phân hệ " + m.Label + ": " + tk)
		}
		items, ok := d.Val(tk).(*omap.Map)
		if !ok {
			return apperr.BadRequest(msgDenyShape)
		}
		for _, ik := range items.Keys() {
			id := itemID(tk, ik)
			if itemMask[m.Key][id] == 0 {
				return apperr.BadRequest("Mục không có trong " + m.Label + " > " + tabLabel(m, tk) + ": " + ik)
			}
			arr, ok := items.Val(ik).([]any)
			if !ok {
				return apperr.BadRequest(msgDenyShape)
			}
			if err := checkActions(arr, itemMask[m.Key][id], m, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func tabName(m *Module, tab string) string {
	if tab == TabAll {
		return "Mọi tab"
	}
	return tabLabel(m, tab)
}

// ---------- tương thích cách cũ (chưa có dòng access_grants) ----------

// legacyFeatureModules: module bị khoá theo tính năng công ty (companies.features) - giống canPage của giao diện
// (services/workSession.js FEATURE_KEYS = tab QS + WORK_TABS; trang Mua hàng chung khoá 'muahang' với tab Mua hàng của QS).
// Module khác (newsfeed, chat, marketing, ...) không bị khoá theo công ty.
var legacyFeatureModules = map[string]bool{"kinhdoanh": true, "thietke": true, "thicong": true, "hr": true, "muahang": true}

// legacyQsModule: module QS - mỗi tab là 1 khoá tính năng / quyền cũ (PERM_TABS của store QS).
const legacyQsModule = "qs"

func splitList(v any) []string {
	out := []string{}
	for _, x := range strings.Split(jsval.Str(v), ",") {
		if x = jsval.Trim(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func grantModule(s Set, mk string) {
	if m := modIdx[mk]; m != nil {
		for _, t := range m.Tabs {
			s.put(mk, t.Key, tabMask[mk][t.Key])
		}
	}
}

// legacyCompany: trần công ty suy ra từ companies.features (tinh_nang). Rỗng = mọi thứ.
// Có danh sách: tab QS chỉ còn tab có trong danh sách; module khoá theo tính năng chỉ còn khi có khoá của nó;
// module còn lại giữ nguyên.
// legacyQsAlias: trang phụ của QS trước N21 dùng chung quyền tab cũ (store.js tabAlias): Dự án -> Danh sách dự án,
// Đơn vị thiết kế; Danh sách sản phẩm -> Nhà cung cấp. Bóc tách -> Gửi yêu cầu báo giá (N73).
var legacyQsAlias = map[string][]string{"duan": {"dsduan", "dsntk"}, "sanpham": {"dsncc"}, "boc": {"guibaogia"}}

// putQsLegacy: tab QS k (kèm các trang phụ dùng chung quyền của nó) với mọi thao tác tab hỗ trợ.
func putQsLegacy(out Set, k string) {
	for _, t := range append([]string{k}, legacyQsAlias[k]...) {
		if tabMask[legacyQsModule][t] != 0 {
			out.put(legacyQsModule, t, tabMask[legacyQsModule][t])
		}
	}
}

func legacyCompany(tinhNang any) Set {
	list := splitList(tinhNang)
	if len(list) == 0 {
		return fullSet()
	}
	has := map[string]bool{}
	for _, x := range list {
		has[x] = true
	}
	out := Set{}
	for _, m := range cat.Modules {
		switch {
		case m.Key == legacyQsModule:
			for _, t := range m.Tabs {
				if has[t.Key] {
					putQsLegacy(out, t.Key)
				}
			}
		case legacyFeatureModules[m.Key]:
			if has[m.Key] {
				grantModule(out, m.Key)
			}
		default:
			grantModule(out, m.Key)
		}
	}
	return out
}

// legacyStaffLimit: tab mà quyền kiểu cũ của nhân viên chỉ được các thao tác này (module -> tab -> thao tác). Marketing > Nhiệm vụ:
// "create" = lead giao việc, quản trị công ty phải tick riêng; nhân viên cũ có Marketing chỉ xem, không tự thành lead.
// Marketing > Nhân sự & thiết lập: không thao tác nào, quản trị phải tick.
var legacyStaffLimit = map[string]map[string][]any{"marketing": {"tasks": {"view"}, "staff": {}}}

// legacyStaff: quyền nhân viên suy ra từ users.permissions (perms): mỗi khoá trang (= khoá module) cho mọi thao tác
// của module (trừ legacyStaffLimit); mỗi khoá tab QS cho mọi thao tác của tab đó; 'muahang' cho cả tab Mua hàng của QS lẫn trang Mua hàng.
// Khoá khác (sp_duyet - duyệt sản phẩm M14.6, không thuộc ma trận) bỏ qua.
func legacyStaff(perms any) Set {
	out := Set{}
	for _, k := range splitList(perms) {
		if tabMask[legacyQsModule][k] != 0 {
			putQsLegacy(out, k)
		}
		if k != legacyQsModule {
			grantModule(out, k)
		}
	}
	for m, tabs := range legacyStaffLimit {
		for t, acts := range tabs {
			if out.get(m, t) != 0 {
				out[m][t] &= maskOf(acts)
			}
		}
	}
	return out
}
