package access

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo hạng mục (cây TREE của QS, mã "3.2.6.1") ở tab có "cats": true trong catalog.json (QS: boc, chiphi, export).
//
// Dạng lưu / trả client: khoá dành riêng "^" của module {"<tab>": {"<mã hạng mục>": {"*": ["view"], "<mục cột>": ["view", "edit"]}}}.
//   - "*": ["view"] = ẩn mọi dòng của hạng mục ở tab đó.
//   - "<mục cột>": thao tác bị bỏ của cột (mục nhóm "Cột của bảng" của tab) ở hạng mục đó; bỏ "view" = bỏ mọi thao tác.
//   - Con theo cha: hạng mục không có mục riêng dùng mục của cha gần nhất có đặt; {} = đặt riêng, không bỏ gì (gỡ giới hạn của cha
//     trong cùng một dòng phân quyền). Giữa các cấp (trần công ty, người cấp, tài khoản) chỉ cộng thêm phần bị bỏ, không gỡ được.
//
// Trong Set: khoá CatKey+module -> "tab@mã" (đánh dấu có đặt) và "tab@mã#mục" (thao tác bị bỏ; mục "*" = dòng).

// CatKey: khoá dành riêng "^" của 1 module trong grants = quyền theo hạng mục.
const CatKey = "^"

// CatRow: "mục" dòng trong quyền hạng mục (bỏ "view" = ẩn dòng).
const CatRow = "*"

const catSep = "@"

// catMark: giá trị ô "tab@mã" (đánh dấu hạng mục có đặt riêng); không trùng bit thao tác (tối đa 8 thao tác nhưng danh mục
// dùng 6, kiểm ở init).
const catMark mask = 1 << 7

// catColGroup: nhóm mục được đặt theo hạng mục (cột của bảng).
const catColGroup = "Cột của bảng"

const maxCats = 300

var (
	catItems = map[string]map[string]map[string]mask{} // module -> tab -> mục ("*" = dòng) -> thao tác được bỏ
	codeRe   = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{1,3}){0,5}$`)
)

func initCats() {
	if len(cat.Actions) > 7 {
		panic("access/catalog.json: quyền hạng mục cần tối đa 7 thao tác")
	}
	for _, m := range cat.Modules {
		for _, t := range m.Tabs {
			if !t.Cats {
				continue
			}
			if catItems[m.Key] == nil {
				catItems[m.Key] = map[string]map[string]mask{}
			}
			its := map[string]mask{CatRow: actionBit["view"]}
			for _, it := range t.Items {
				if it.Group == catColGroup {
					its[it.Key] = itemMask[m.Key][itemID(t.Key, it.Key)]
				}
			}
			catItems[m.Key][t.Key] = its
		}
	}
}

func catID(tab, code string) string { return tab + catSep + code }

// parentCode: mã cha ("3.2.6.1" -> "3.2.6"; gốc -> "").
func parentCode(code string) string {
	if i := strings.LastIndexByte(code, '.'); i > 0 {
		return code[:i]
	}
	return ""
}

// catEntry: mã gần nhất (chính nó hoặc cha) có đặt riêng ở tab; "" = không có.
func (s Set) catEntry(m, tab, code string) string {
	cs := s[CatKey+m]
	if len(cs) == 0 {
		return ""
	}
	for c := code; c != ""; c = parentCode(c) {
		if _, ok := cs[catID(tab, c)]; ok {
			return c
		}
	}
	return ""
}

// catDenied: thao tác bị bỏ của mục item ("*" = dòng) ở hạng mục code của tab theo quyền hạng mục (dòng ẩn = mọi thao tác).
func (s Set) catDenied(m, tab, code, item string) mask {
	e := s.catEntry(m, tab, code)
	if e == "" {
		return 0
	}
	cs := s[CatKey+m]
	id := catID(tab, e)
	if cs[id+itemSep+CatRow]&actionBit["view"] != 0 {
		return 0x7f
	}
	return cs[id+itemSep+item]
}

// setCat: đánh dấu hạng mục code có đặt riêng ở tab, thêm thao tác bị bỏ b của mục item (item "" = chỉ đánh dấu).
func (s Set) setCat(m, tab, code, item string, b mask) {
	if s[CatKey+m] == nil {
		s[CatKey+m] = map[string]mask{}
	}
	id := catID(tab, code)
	s[CatKey+m][id] = catMark
	if item == "" {
		return
	}
	full := catItems[m][tab][item]
	if b&actionBit["view"] != 0 {
		b = full
	}
	if b &= full; b != 0 {
		s[CatKey+m][id+itemSep+item] |= b
	}
}

func (s Set) hasCats() bool {
	for k, v := range s {
		if strings.HasPrefix(k, CatKey) && len(v) > 0 {
			return true
		}
	}
	return false
}

// catCodes: các mã có đặt riêng ở tab của s.
func (s Set) catCodes(m, tab string, into map[string]bool) {
	pre := tab + catSep
	for k := range s[CatKey+m] {
		if rest, ok := strings.CutPrefix(k, pre); ok && !strings.Contains(rest, itemSep) {
			into[rest] = true
		}
	}
}

// addCats: gộp quyền hạng mục của các tập o vào s (giao các cấp). Mỗi mã có đặt ở bất kỳ tập nào được trải ra = hợp phần bị bỏ
// của từng tập TẠI mã đó (mỗi tập tự tính con theo cha) -> tra mã gần nhất trên tập gộp cho đúng kết quả của từng cấp.
func (s Set) addCats(o ...Set) {
	all := append([]Set{s.onlyCats()}, o...)
	for m, tabs := range catItems {
		for tab, items := range tabs {
			codes := map[string]bool{}
			for _, x := range all {
				x.catCodes(m, tab, codes)
			}
			for code := range codes {
				s.setCat(m, tab, code, "", 0)
				for it := range items {
					var b mask
					for _, x := range all {
						b |= x.catDenied(m, tab, code, it)
					}
					if b != 0 {
						s.setCat(m, tab, code, it, b)
					}
				}
			}
		}
	}
}

// onlyCats: bản sao chỉ phần quyền hạng mục.
func (s Set) onlyCats() Set {
	out := Set{}
	for k, v := range s {
		if strings.HasPrefix(k, CatKey) {
			c := make(map[string]mask, len(v))
			for id, b := range v {
				c[id] = b
			}
			out[k] = c
		}
	}
	return out
}

// readCats: thêm quyền hạng mục từ khoá "^" {"<tab>": {"<mã>": {"<mục>": [thao tác]}}} của module mk; khoá lạ bị bỏ qua.
func (s Set) readCats(mk string, v any) {
	d, ok := v.(*omap.Map)
	if !ok {
		return
	}
	for tab, items := range catItems[mk] {
		codes, ok := d.Val(tab).(*omap.Map)
		if !ok {
			continue
		}
		for _, code := range codes.Keys() {
			e, ok := codes.Val(code).(*omap.Map)
			if !ok || !codeRe.MatchString(code) {
				continue
			}
			s.setCat(mk, tab, code, "", 0)
			for it := range items {
				if b := maskOf(e.Val(it)); b != 0 {
					s.setCat(mk, tab, code, it, b)
				}
			}
		}
	}
}

const msgCatShape = `Quyền hạng mục phải có dạng {"^": {"tab": {"mã hạng mục": {"cột": ["view", ...]}}}}`

// checkCats: kiểm khoá "^" của module m client gửi; tab / mã / cột / thao tác lạ -> 400.
func checkCats(m *Module, v any) error {
	d, ok := v.(*omap.Map)
	if !ok {
		return apperr.BadRequest(msgCatShape)
	}
	n := 0
	for _, tk := range d.Keys() {
		items := catItems[m.Key][tk]
		if items == nil {
			return apperr.BadRequest("Tab không đặt quyền theo hạng mục được: " + tabLabel(m, tk))
		}
		codes, ok := d.Val(tk).(*omap.Map)
		if !ok {
			return apperr.BadRequest(msgCatShape)
		}
		for _, code := range codes.Keys() {
			if !codeRe.MatchString(code) {
				return apperr.BadRequest("Mã hạng mục không hợp lệ: " + code)
			}
			if n++; n > maxCats {
				return apperr.BadRequest("Quá nhiều hạng mục đặt riêng (tối đa " + strconv.Itoa(maxCats) + ")")
			}
			e, ok := codes.Val(code).(*omap.Map)
			if !ok {
				return apperr.BadRequest(msgCatShape)
			}
			for _, ik := range e.Keys() {
				allowed, ok := items[ik]
				if !ok {
					return apperr.BadRequest("Cột không đặt theo hạng mục được ở " + tabLabel(m, tk) + ": " + ik)
				}
				arr, ok := e.Val(ik).([]any)
				if !ok {
					return apperr.BadRequest(msgCatShape)
				}
				if err := checkActions(arr, allowed, m, tk); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// codeLess: thứ tự cây (3.2.10 sau 3.2.9).
func codeLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x < y
		}
	}
	return len(pa) < len(pb)
}

// catOut: quyền hạng mục của module m {"<tab>": {"<mã>": {"*"?: ["view"], "<mục>": [thao tác]}}} theo thứ tự danh mục / cây; nil = không có.
// all = false: chỉ tab đang được cấp, thao tác giới hạn theo quyền tab (bản trả client); true: mọi tab (bản lưu).
func (s Set) catOut(m Module, all bool) *omap.Map {
	if len(s[CatKey+m.Key]) == 0 {
		return nil
	}
	cs := s[CatKey+m.Key]
	out := omap.New()
	for _, t := range m.Tabs {
		if catItems[m.Key][t.Key] == nil || (!all && s.get(m.Key, t.Key) == 0) {
			continue
		}
		set := map[string]bool{}
		s.catCodes(m.Key, t.Key, set)
		if len(set) == 0 {
			continue
		}
		codes := make([]string, 0, len(set))
		for c := range set {
			codes = append(codes, c)
		}
		sort.Slice(codes, func(i, j int) bool { return codeLess(codes[i], codes[j]) })
		to := omap.New()
		for _, code := range codes {
			id := catID(t.Key, code)
			e := omap.New()
			if cs[id+itemSep+CatRow]&actionBit["view"] != 0 {
				e.Set(CatRow, []any{"view"})
			} else {
				for _, it := range t.Items {
					b := cs[id+itemSep+it.Key]
					if !all {
						b &= s.get(m.Key, t.Key)
					}
					if b != 0 {
						e.Set(it.Key, actionsOf(b))
					}
				}
			}
			to.Set(code, e)
		}
		out.Set(t.Key, to)
	}
	if out.Len() == 0 {
		return nil
	}
	return out
}

// catRules: luật hạng mục đã tính của 1 người (contracts.CatRules).
type catRules struct {
	eff    Set
	module string
}

func (r catRules) Can(tab, action string) bool {
	if action == "" {
		action = "view"
	}
	return r.eff.get(r.module, tab)&actionBit[action] != 0
}

func (r catRules) Hidden(tab, code string) bool {
	return !r.Can(tab, "view") || r.eff.catDenied(r.module, tab, code, CatRow)&actionBit["view"] != 0
}

// CatDenied (contracts.CatExplicit).
func (r catRules) CatDenied(tab, code, item string) bool {
	return r.eff.catDenied(r.module, tab, code, item)&actionBit["view"] != 0
}

func (r catRules) Denied(tab, code, item, action string) bool {
	if action == "" {
		action = "view"
	}
	bit, view := actionBit[action], actionBit["view"]
	if !r.Can(tab, action) || r.Hidden(tab, code) {
		return true
	}
	if itemMask[r.module][itemID(tab, item)] == 0 {
		return false
	}
	return (r.eff.denied(r.module, itemID(tab, item))|r.eff.catDenied(r.module, tab, code, item))&(bit|view) != 0
}
