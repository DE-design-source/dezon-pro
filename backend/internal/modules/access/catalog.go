package access

import (
	_ "embed"
	"encoding/json"
	"strings"

	"qspro-backend/internal/shared/omap"
)

// catalogJSON: danh mục quyền Module > Tab > Thao tác - nguồn DUY NHẤT (giao diện đọc qua GET /api/v1/access/catalog).
// Khoá module = khoá quyền trang cũ (users.perms / data/navigation.js perm); khoá tab = khoá tab của trang (data/pageTabs.js...).
//
//go:embed catalog.json
var catalogJSON []byte

// Action: 1 thao tác (view, create, edit, delete, approve, export).
type Action struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Tab: 1 tab của module cùng các thao tác tab đó hỗ trợ.
type Tab struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Actions []string `json:"actions"`
	Items   []Item   `json:"items"`
	Cats    bool     `json:"cats"` // đặt được quyền theo hạng mục (cats.go)
}

// Item: mục nhỏ trong tab (cột, khối, trường; cấp 4). Mặc định theo quyền tab, chỉ lưu phần BỊ BỎ (khoá "!" của module).
// Secure: nhóm số nhạy cảm ("von" giá vốn / lợi nhuận, "giaNCC" giá bán lẻ, "pt" giá nhà thầu Phần thô; "" = không).
type Item struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Group   string   `json:"group"`
	Actions []string `json:"actions"`
	Secure  string   `json:"secure"`
}

// Module: 1 trang / phân hệ.
type Module struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Tabs  []Tab  `json:"tabs"`
}

// Catalog: toàn bộ danh mục quyền.
type Catalog struct {
	Actions []Action `json:"actions"`
	Modules []Module `json:"modules"`
}

// TabAll: khoá tab "*" trong grants = mọi tab của module.
const TabAll = "*"

// DenyKey: khoá dành riêng "!" của 1 module trong grants = các mục nhỏ bị bỏ {"<tab>": {"<mục>": ["view", "edit"]}}.
const DenyKey = "!"

// itemSep: nối tab và mục thành 1 ô ("boc#giaNCC") trong Set và trong thông báo vượt quyền.
const itemSep = "#"

func itemID(tab, item string) string { return tab + itemSep + item }

// mask: tập thao tác dạng bit (bit i = Actions[i] của danh mục).
type mask uint8

var (
	cat       Catalog
	actionBit = map[string]mask{}
	modIdx    = map[string]*Module{}
	tabMask   = map[string]map[string]mask{} // module -> tab -> thao tác hỗ trợ
	modMask   = map[string]mask{}            // module -> hợp thao tác của mọi tab (dùng cho tab "*")
	itemMask  = map[string]map[string]mask{} // module -> "tab#mục" -> thao tác mục hỗ trợ
	catOut    *omap.Map

	secureGroups = map[string]bool{"": true, "von": true, "giaNCC": true, "pt": true}
)

// badKey: khoá danh mục không được rỗng, không chứa "#" / "!" (dành cho mục nhỏ và danh sách bỏ).
func badKey(k string) bool { return k == "" || strings.ContainsAny(k, itemSep+DenyKey+CatKey+catSep) }

// itemsOf: mặt nạ các mục của 1 tab ("tab#mục" -> thao tác); lỗi danh mục -> panic.
func itemsOf(module string, t Tab, tabBits mask) map[string]mask {
	out := map[string]mask{}
	for _, it := range t.Items {
		id := itemID(t.Key, it.Key)
		at := module + "/" + id
		if badKey(it.Key) || out[id] != 0 {
			panic("access/catalog.json: mục sai hoặc trùng " + at)
		}
		if !secureGroups[it.Secure] {
			panic("access/catalog.json: nhóm secure lạ " + it.Secure + " ở " + at)
		}
		var b mask
		for _, a := range it.Actions {
			if tabBits&actionBit[a] == 0 {
				panic("access/catalog.json: thao tác " + a + " không có ở tab của mục " + at)
			}
			b |= actionBit[a]
		}
		if b&actionBit["view"] == 0 {
			panic("access/catalog.json: mục phải có thao tác view " + at)
		}
		out[id] = b
	}
	return out
}

func init() {
	if err := json.Unmarshal(catalogJSON, &cat); err != nil {
		panic("access/catalog.json hỏng: " + err.Error())
	}
	if len(cat.Actions) > 8 {
		panic("access/catalog.json: tối đa 8 thao tác")
	}
	for i, a := range cat.Actions {
		actionBit[a.Key] = 1 << i
	}
	for i := range cat.Modules {
		m := &cat.Modules[i]
		if modIdx[m.Key] != nil {
			panic("access/catalog.json: trùng module " + m.Key)
		}
		if badKey(m.Key) {
			panic("access/catalog.json: khoá module sai " + m.Key)
		}
		modIdx[m.Key] = m
		tabMask[m.Key] = map[string]mask{}
		itemMask[m.Key] = map[string]mask{}
		for _, t := range m.Tabs {
			if t.Key == TabAll || badKey(t.Key) || tabMask[m.Key][t.Key] != 0 {
				panic("access/catalog.json: tab sai hoặc trùng " + m.Key + "/" + t.Key)
			}
			var b mask
			for _, a := range t.Actions {
				if actionBit[a] == 0 {
					panic("access/catalog.json: thao tác lạ " + a)
				}
				b |= actionBit[a]
			}
			if b == 0 {
				panic("access/catalog.json: tab không có thao tác " + m.Key + "/" + t.Key)
			}
			tabMask[m.Key][t.Key] = b
			modMask[m.Key] |= b
			for id, ib := range itemsOf(m.Key, t, b) {
				itemMask[m.Key][id] = ib
			}
		}
	}
	initCats()
	initOwnerItems()
	catOut = buildCatalogOut()
}

// GetCatalog: bản sao danh mục (dùng trong Go: module khác / test).
func GetCatalog() Catalog { return cat }

func buildCatalogOut() *omap.Map {
	acts := make([]any, len(cat.Actions))
	for i, a := range cat.Actions {
		acts[i] = omap.Of("key", a.Key, "label", a.Label)
	}
	mods := make([]any, len(cat.Modules))
	for i, m := range cat.Modules {
		tabs := make([]any, len(m.Tabs))
		for j, t := range m.Tabs {
			to := omap.Of("key", t.Key, "label", t.Label, "actions", anyList(t.Actions))
			if len(t.Items) > 0 {
				to.Set("items", itemsOut(t.Items))
			}
			if t.Cats {
				to.Set("cats", true)
			}
			tabs[j] = to
		}
		mods[i] = omap.Of("key", m.Key, "label", m.Label, "tabs", tabs)
	}
	return omap.Of("actions", acts, "modules", mods)
}

func itemsOut(items []Item) []any {
	out := make([]any, len(items))
	for i, it := range items {
		o := omap.Of("key", it.Key, "label", it.Label)
		if it.Group != "" {
			o.Set("group", it.Group)
		}
		o.Set("actions", anyList(it.Actions))
		if it.Secure != "" {
			o.Set("secure", it.Secure)
		}
		out[i] = o
	}
	return out
}

func anyList(l []string) []any {
	out := make([]any, len(l))
	for i, x := range l {
		out[i] = x
	}
	return out
}

func actionLabel(a string) string {
	for _, x := range cat.Actions {
		if x.Key == a {
			return x.Label
		}
	}
	return a
}

// tabLabel: nhãn tab, hoặc "nhãn tab > nhãn mục" với ô "tab#mục".
func tabLabel(m *Module, tab string) string {
	tk, ik, isItem := strings.Cut(tab, itemSep)
	tk, code, isCat := strings.Cut(tk, catSep)
	for _, t := range m.Tabs {
		if t.Key != tk {
			continue
		}
		pre := t.Label
		if isCat {
			pre += " > Hạng mục " + code
		}
		if !isItem || (isCat && ik == CatRow) {
			return pre
		}
		for _, it := range t.Items {
			if it.Key == ik {
				return pre + " > " + it.Label
			}
		}
	}
	return tab
}
