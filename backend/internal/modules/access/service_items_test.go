package access

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// Mục nhỏ trong tab (N21 cấp 4): danh sách bỏ ở khoá "!" của module.

// gd: grants g(spec) + các mục bị bỏ deny ("tab.mục:act,act;...") ở khoá "!" của module qs; deny "{}" = gửi "!" rỗng.
func gd(spec, deny string) *omap.Map {
	out := g(spec)
	mo, _ := out.Val("qs").(*omap.Map)
	if mo == nil {
		mo = omap.New()
		out.Set("qs", mo)
	}
	if deny == "{}" {
		mo.Set(DenyKey, omap.New())
	} else {
		mo.Set(DenyKey, g(deny))
	}
	return out
}

func decode(t *testing.T, s string) *omap.Map {
	t.Helper()
	v, err := omap.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return v.(*omap.Map)
}

func raw(t *testing.T, f *fakeRepo, key string) string {
	t.Helper()
	if f.grants[key] == nil {
		return "nil"
	}
	return js(t, f.grants[key].Val("quyen"))
}

func TestItemsCatalog(t *testing.T) {
	n := 0
	for _, m := range cat.Modules {
		for _, tb := range m.Tabs {
			n += len(tb.Items)
			for _, it := range tb.Items {
				if b := itemMask[m.Key][itemID(tb.Key, it.Key)]; b == 0 || b&^tabMask[m.Key][tb.Key] != 0 {
					t.Errorf("%s/%s#%s: thao tác của mục ngoài thao tác của tab", m.Key, tb.Key, it.Key)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("danh mục không có mục nhỏ nào")
	}
	out := js(t, catOut)
	if !strings.Contains(out, `{"key":"giaNCC","label":"Giá bán lẻ","group":"`) || !strings.Contains(out, `"actions":["view","edit"],"secure":"giaNCC"}`) {
		t.Error("CatalogOut thiếu items")
	}
	if strings.Count(out, `"items":[]`) != 0 {
		t.Error("tab không có mục thì không được có khoá items")
	}
	// mục nhỏ không phải tab
	if tabMask["qs"]["boc#giaNCC"] != 0 || legacyStaff("boc#giaNCC").Out().Len() != 0 {
		t.Error("ô mục nhỏ lọt vào danh sách tab")
	}
	if got := tabLabel(modIdx["qs"], "boc#giaNCC"); got != "Bóc tách > Giá bán lẻ" {
		t.Errorf("nhãn = %s", got)
	}
}

func TestItemsCatalogValidation(t *testing.T) {
	v, e := []string{"view"}, []string{"view", "edit"}
	bits := actionBit["view"] | actionBit["edit"]
	ok := itemsOf("m", Tab{Key: "t", Items: []Item{{Key: "a", Actions: v}, {Key: "b", Actions: e, Secure: "pt"}}}, bits)
	if ok["t#a"] != actionBit["view"] || ok["t#b"] != bits {
		t.Errorf("mặt nạ = %v", ok)
	}
	for name, items := range map[string][]Item{
		"trùng":        {{Key: "a", Actions: v}, {Key: "a", Actions: v}},
		"khoá rỗng":    {{Key: "", Actions: v}},
		"có #":         {{Key: "a#b", Actions: v}},
		"có !":         {{Key: "a!", Actions: v}},
		"ngoài tab":    {{Key: "a", Actions: []string{"view", "delete"}}},
		"thao tác lạ":  {{Key: "a", Actions: []string{"view", "fly"}}},
		"không view":   {{Key: "a", Actions: []string{"edit"}}},
		"không gì":     {{Key: "a"}},
		"secure lạ":    {{Key: "a", Actions: v, Secure: "x"}},
		"secure rỗng ": {{Key: "a", Actions: v, Secure: " "}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: phải panic", name)
				}
			}()
			itemsOf("m", Tab{Key: "t", Items: items}, bits)
		}()
	}
}

func TestItemsParse(t *testing.T) {
	ok, err := parseGrants(decode(t, `{"qs":{"!":{"sanpham":{"gia_ban_le":["edit"]},
		"boc":{"ghiChu":["edit","edit"],"giaNCC":["view"],"lnVnd":[],"chietKhau":["edit","view"]},"dash":{"kpiVon":["view"]}},
		"boc":["edit","view"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	// thứ tự danh mục, "!" cuối module, view kéo theo edit, mục rỗng bỏ; tab chưa cấp vẫn giữ mục bị bỏ
	want := `{"qs":{"boc":["view","edit"],"!":{"dash":{"kpiVon":["view"]},"boc":{"giaNCC":["view","edit"],"chietKhau":["view","edit"],"ghiChu":["edit"]},"sanpham":{"gia_ban_le":["edit"]}}}}`
	if got := js(t, ok); got != want {
		t.Errorf("chuẩn hoá = %s", got)
	}
	if again, err := parseGrants(ok); err != nil || js(t, again) != want {
		t.Errorf("chuẩn hoá lần 2 = %s %v", js(t, again), err)
	}
	if ok, err = parseGrants(decode(t, `{"qs":{"boc":["view"],"!":{"boc":{"giaNCC":[]}}},"hr":{"employees":["view"],"!":{}}}`)); err != nil ||
		js(t, ok) != `{"hr":{"employees":["view"]},"qs":{"boc":["view"]}}` {
		t.Errorf("danh sách rỗng = %s %v", js(t, ok), err)
	}
	for _, c := range []struct{ in, msg string }{
		{`{"qs":{"!":null}}`, msgDenyShape},
		{`{"qs":{"!":["boc"]}}`, msgDenyShape},
		{`{"qs":{"!":{"boc":["giaNCC"]}}}`, msgDenyShape},
		{`{"qs":{"!":{"boc":{"giaNCC":"view"}}}}`, msgDenyShape},
		{`{"qs":{"!":{"la":{}}}}`, "Tab không có trong phân hệ QS: la"},
		{`{"qs":{"!":{"*":{}}}}`, "Tab không có trong phân hệ QS: *"},
		{`{"qs":{"!":{"boc":{"la":["view"]}}}}`, "Mục không có trong QS > Bóc tách: la"},
		{`{"qs":{"!":{"boc":{"giaNCC":["fly"]}}}}`, "Thao tác không hợp lệ: fly"},
		{`{"qs":{"!":{"boc":{"giaNCC":["delete"]}}}}`, "Thao tác Xoá không áp dụng cho QS > Bóc tách > Giá bán lẻ"},
		{`{"qs":{"!":{"boc":{"giaDaiLy":["edit"]}}}}`, "Thao tác Sửa không áp dụng cho QS > Bóc tách > Giá đại lý"},
		{`{"qs":{"boc#giaNCC":["view"]}}`, "Tab không có trong phân hệ QS: boc#giaNCC"},
	} {
		if _, err := parseGrants(decode(t, c.in)); err == nil || err.Error() != c.msg || status(err) != 400 {
			t.Errorf("%s: %v (%d), muốn %q", c.in, err, status(err), c.msg)
		}
	}
}

func TestItemsExpandAlgebra(t *testing.T) {
	// đọc dễ tính: tab / mục / dạng lạ bị bỏ qua; bỏ view = bỏ edit
	s := expand(decode(t, `{"qs":{"*":["view","edit"],"!":{"la":{"x":["view"]},"boc":{"la":["view"],"giaNCC":["view"],"ghiChu":"x"},"dash":7}},"hr":{"employees":["view"],"!":[]}}`))
	if s.denied("qs", "boc#giaNCC") != actionBit["view"]|actionBit["edit"] || len(s[DenyKey+"qs"]) != 1 || len(s[DenyKey+"hr"]) != 0 {
		t.Errorf("đọc = %v", s)
	}
	// mục không làm bẩn danh sách tab
	if s.any("qs", actionBit["approve"]) || s.any(DenyKey+"la", 255) || s.Out().Len() != 2 {
		t.Errorf("out = %s", js(t, s.Out()))
	}
	// Out: chỉ mục của tab được cấp, chỉ thao tác tab đang có
	a := expand(gd("qs.boc:view", "boc.giaNCC:view;boc.ghiChu:edit;sanpham.gia_ban_le:view"))
	if got := js(t, a.Out()); got != `{"qs":{"boc":["view"],"!":{"boc":{"giaNCC":["view"]}}}}` {
		t.Errorf("Out = %s", got)
	}
	// giao = hợp danh sách bỏ, kể cả khi danh sách bỏ ở tập sau
	b := expand(gd("qs.boc:view,edit", "boc.ghiChu:edit"))
	if got := js(t, intersect(b, expand(gd("qs.*:view,edit", "boc.lnVnd:view"))).Out()); got !=
		`{"qs":{"boc":["view","edit"],"!":{"boc":{"lnVnd":["view","edit"],"ghiChu":["edit"]}}}}` {
		t.Errorf("giao = %s", got)
	}
	// tập con: mục have bị bỏ mà want còn -> nêu "tab#mục"
	full := expand(g("qs.boc:view,edit"))
	if m, tb, act, bad := firstOutside(full, b); !bad || m != "qs" || tb != "boc#ghiChu" || act != "edit" {
		t.Errorf("vượt = %s %s %s %v", m, tb, act, bad)
	}
	if _, _, _, bad := firstOutside(b, full); bad {
		t.Error("bị bỏ mục là tập con của đủ mục")
	}
	if _, _, _, bad := firstOutside(full, b.tabsOnly()); bad {
		t.Error("chỉ so tab")
	}
	if got := js(t, minus(full, b).Out()); got != `{}` {
		t.Errorf("minus = %s", got)
	}
	for _, x := range []Set{fullSet(), legacyCompany(""), legacyCompany("boc"), legacyStaff("boc,qs,hr"), expand(g("qs.*:view"))} {
		if x.hasDenies() || strings.Contains(js(t, x.Out()), `"!"`) {
			t.Error("tập cách cũ / đủ quyền không được có mục bị bỏ")
		}
	}
}

func TestItemsEffective(t *testing.T) {
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "boc", "c1").user("u2", "staff", "boc,dash", "c1").
		user("m1", "subadmin", "", "c1").user("u3", "staff", "", "c1").user("u4", "staff", "", "c1")
	s := newSvc(f)
	// chưa ai bị bỏ gì: như cũ từng byte
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","create","edit","delete","export"],"guibaogia":["view","create","edit","delete"]}}` {
		t.Errorf("cách cũ = %s", got)
	}
	// trần công ty "*" + mục bị bỏ: áp cho mọi cấp, kể cả nhân viên chưa có dòng
	f.grant("c1", "", gd("qs.*:view,edit", "boc.giaNCC:view"), "s1")
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","edit"],"guibaogia":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"]},"guibaogia":{"giaNcc":["view"]}}}}` {
		t.Errorf("trần công ty = %s", got)
	}
	if got := eff(t, s, "a1"); !strings.HasSuffix(got, `"dsntk":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"]},"guibaogia":{"giaNcc":["view"]}}}}`) {
		t.Errorf("admin = %s", got)
	}
	// dòng admin bỏ thêm -> nhân viên do admin cấp: hợp cả ba
	f.grant("c1", "a1", gd("qs.*:view,edit", "boc.chietKhau:edit;dash.kpiVon:view"), "s1")
	f.grant("c1", "u1", gd("qs.boc:view,edit", "boc.ghiChu:edit"), "a1")
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"chietKhau":["edit"],"ghiChu":["edit"]}}}}` {
		t.Errorf("công ty + admin + nhân viên = %s", got)
	}
	// nhân viên do super cấp: không theo dòng admin
	f.grant("c1", "u2", g("qs.boc:view,edit"), "s1")
	if got := eff(t, s, "u2"); got != `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"]}}}}` {
		t.Errorf("super cấp = %s", got)
	}
	// người cấp là subadmin: theo mục bị bỏ của subadmin và của admin đã cấp subadmin
	f.grant("c1", "m1", gd("qs.boc:view,edit", "boc.lnVnd:view"), "a1")
	f.grant("c1", "u3", g("qs.boc:view,edit"), "m1")
	if got := eff(t, s, "u3"); got != `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"chietKhau":["edit"],"lnVnd":["view","edit"]}}}}` {
		t.Errorf("subadmin cấp = %s", got)
	}
	// Me trả kèm "!"; quyền tab "" / module không đổi
	ctx := context.Background()
	r, err := s.Me(ctx, subA)
	want := `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"chietKhau":["edit"],"lnVnd":["view","edit"]}}}}`
	if err != nil || js(t, r) != `{"grants":`+want+`,"grantable":`+want+`,"companyType":""}` {
		t.Errorf("Me = %s %v", js(t, r), err)
	}
	if ok, _ := s.Can(ctx, subA, "qs", "", "delete"); ok {
		t.Error("mục bị bỏ không được cộng thao tác cho module")
	}
	if ok, _ := s.Can(ctx, subA, "qs", "boc#ghiChu", "view"); ok {
		t.Error("mục nhỏ không phải tab")
	}
	if ok, _ := s.Can(ctx, subA, DenyKey+"qs", "", "view"); ok {
		t.Error("khoá mục bị bỏ không phải module")
	}
}

func TestItemDenied(t *testing.T) {
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "", "c1").user("u2", "staff", "boc", "c1")
	f.grant("c1", "u1", gd("qs.boc:view,edit,delete;qs.sanpham:view", "boc.giaNCC:view;boc.ghiChu:edit;boc.giaDaiLy:view;sanpham.gia_ban_le:edit;chiphi.giaNCC:view"), "a1")
	s := newSvc(f)
	ctx := context.Background()
	u2 := &actor.Actor{UID: "u2", R: "staff", CT: "c1"}
	for _, c := range []struct {
		a                         *actor.Actor
		module, tab, item, action string
		want                      bool
	}{
		{staffA, "qs", "boc", "giaNCC", "view", true},
		{staffA, "qs", "boc", "giaNCC", "", true},
		{staffA, "qs", "boc", "giaNCC", "edit", true},
		{staffA, "qs", "boc", "giaDaiLy", "edit", true}, // mục chỉ có xem, bỏ xem = bỏ mọi thao tác
		{staffA, "qs", "boc", "ghiChu", "view", false},
		{staffA, "qs", "boc", "ghiChu", "edit", true},
		{staffA, "qs", "boc", "chietKhau", "view", false},
		{staffA, "qs", "boc", "giaNCC", "export", false},       // không có quyền tab
		{staffA, "qs", "sanpham", "gia_ban_le", "edit", false}, // tab không có edit
		{staffA, "qs", "chiphi", "giaNCC", "view", false},      // không có tab
		{staffA, "qs", "boc", "la", "view", false},
		{staffA, "qs", "la", "giaNCC", "view", false},
		{staffA, "la", "boc", "giaNCC", "view", false},
		{staffA, "qs", "boc", "giaNCC", "fly", false},
		{u2, "qs", "boc", "giaNCC", "view", false},
		{adminA, "qs", "boc", "giaNCC", "view", false},
		{superA, "qs", "boc", "giaNCC", "view", false},
		{nil, "qs", "boc", "giaNCC", "view", false},
	} {
		if got := s.ItemDenied(ctx, c.a, c.module, c.tab, c.item, c.action); got != c.want {
			t.Errorf("ItemDenied(%v %s %s %s %s) = %v", c.a, c.module, c.tab, c.item, c.action, got)
		}
		if got := contracts.ItemDenied(s, ctx, c.a, c.module, c.tab, c.item, c.action); got != c.want {
			t.Errorf("contracts.ItemDenied(%s %s) = %v", c.tab, c.item, got)
		}
	}
}

func TestSecureHidden(t *testing.T) {
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "boc", "c1")
	s := newSvc(f)
	ctx := context.Background()
	hid := func(sec string) bool { return s.SecureHidden(ctx, staffA, "qs", sec) }
	// cách cũ / không bị bỏ gì
	if hid("giaNCC") || hid("von") || hid("pt") {
		t.Error("cách cũ: không ẩn")
	}
	// bỏ hết nhóm giaNCC ở boc, sanpham vẫn xem được -> chưa ẩn
	f.grant("c1", "u1", gd("qs.boc:view;qs.sanpham:view", "boc.giaNCC:view;boc.lnPct:view"), "a1")
	if hid("giaNCC") {
		t.Error("còn xem được ở sanpham")
	}
	// không có tab sanpham -> ẩn
	f.grant("c1", "u1", gd("qs.boc:view", "boc.giaNCC:view;boc.lnPct:view"), "a1")
	if !hid("giaNCC") || hid("von") || hid("pt") {
		t.Error("chỉ còn boc: ẩn giaNCC, không ẩn von / pt")
	}
	// còn 1 mục trong nhóm -> chưa ẩn; chỉ bỏ sửa -> chưa ẩn
	f.grant("c1", "u1", gd("qs.boc:view,edit", "boc.giaNCC:view;boc.lnPct:edit"), "a1")
	if hid("giaNCC") {
		t.Error("còn lnPct xem được")
	}
	// tab có sửa mà không có xem: không tính là xem được
	f.grant("c1", "u1", gd("qs.boc:view;qs.sanpham:edit", "boc.giaNCC:view;boc.lnPct:view"), "a1")
	if !hid("giaNCC") {
		t.Error("sanpham không có xem: vẫn ẩn")
	}
	// bỏ ở nhiều cấp: admin bỏ giaNCC, nhân viên bỏ lnPct
	f.grant("c1", "a1", gd("qs.*:view,edit", "boc.giaNCC:view"), "s1")
	f.grant("c1", "u1", gd("qs.boc:view", "boc.lnPct:view"), "a1")
	if !hid("giaNCC") {
		t.Error("hợp nhiều cấp: ẩn")
	}
	if hid("") || hid("la") || s.SecureHidden(ctx, staffA, "la", "von") || s.SecureHidden(ctx, superA, "qs", "giaNCC") ||
		s.SecureHidden(ctx, nil, "qs", "giaNCC") || s.SecureHidden(ctx, adminA, "qs", "giaNCC") {
		t.Error("super / nil / nhóm lạ / admin còn xem được ở tab khác: không ẩn")
	}
	if !contracts.SecureHidden(s, ctx, staffA, "qs", "giaNCC") || contracts.SecureHidden(nil, ctx, staffA, "qs", "giaNCC") ||
		contracts.ItemDenied(nil, ctx, staffA, "qs", "boc", "giaNCC", "view") {
		t.Error("contracts: nil -> false")
	}
	// bộ đệm theo request: không đọc lại
	r := &countRepo{fakeRepo: f}
	s2 := New(Deps{Repo: r})
	c2 := reqcache.With(ctx)
	for i := 0; i < 5; i++ {
		_ = s2.SecureHidden(c2, staffA, "qs", "von")
		_ = s2.ItemDenied(c2, staffA, "qs", "boc", "giaNCC", "view")
	}
	if r.n != 2 {
		t.Errorf("đọc tài khoản %d lần, muốn 2", r.n)
	}
}

// onlyChecker: AccessChecker không cài phần mục nhỏ (như kho giả trong test của module khác).
type onlyChecker struct{}

func (onlyChecker) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return true, nil
}
func (onlyChecker) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }

type errRepo struct{ *fakeRepo }

func (errRepo) UserByID(context.Context, string) (*omap.Map, error) {
	return nil, errors.New("mất kết nối")
}

func TestItemCheckerFallbacks(t *testing.T) {
	ctx := context.Background()
	if contracts.ItemDenied(onlyChecker{}, ctx, staffA, "qs", "boc", "giaNCC", "view") || contracts.SecureHidden(onlyChecker{}, ctx, staffA, "qs", "von") {
		t.Error("không cài ItemChecker: không bị bỏ gì")
	}
	// lỗi đọc quyền: đóng (super không đọc database nên vẫn mở)
	s := New(Deps{Repo: errRepo{newFake()}})
	if !s.ItemDenied(ctx, staffA, "qs", "boc", "giaNCC", "view") || !s.SecureHidden(ctx, staffA, "qs", "von") {
		t.Error("lỗi đọc quyền phải đóng")
	}
	if s.ItemDenied(ctx, superA, "qs", "boc", "giaNCC", "view") || s.SecureHidden(ctx, superA, "qs", "von") {
		t.Error("super luôn mở")
	}
}

func TestItemsSaveKeepReplace(t *testing.T) {
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "", "c1")
	s := newSvc(f)
	ctx := context.Background()
	const bocDeny = `"!":{"boc":{"ghiChu":["edit"]}}`
	put := func(a *actor.Actor, v any) {
		t.Helper()
		if _, err := s.SetUserAccess(ctx, a, "u1", v); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range []*actor.Actor{superA, adminA} {
		put(a, gd("qs.boc:view,edit", "boc.ghiChu:edit"))
		if got := raw(t, f, "c1|u1"); got != `{"qs":{"boc":["view","edit"],`+bocDeny+`}}` {
			t.Errorf("%s lưu = %s", a.U, got)
		}
		// máy khách cũ: không gửi "!" -> giữ; kể cả khi không gửi cả module
		put(a, g("qs.boc:view;chat.main:view"))
		if got := raw(t, f, "c1|u1"); got != `{"chat":{"main":["view"]},"qs":{"boc":["view"],`+bocDeny+`}}` {
			t.Errorf("%s giữ = %s", a.U, got)
		}
		put(a, g("chat.main:view"))
		if got := raw(t, f, "c1|u1"); got != `{"chat":{"main":["view"]},"qs":{`+bocDeny+`}}` {
			t.Errorf("%s giữ khi bỏ module = %s", a.U, got)
		}
		if got := eff(t, s, "u1"); got != `{"chat":{"main":["view"]}}` {
			t.Errorf("%s: chỉ còn danh sách bỏ thì không có quyền QS: %s", a.U, got)
		}
		// có "!" -> thay; {} -> bỏ hết
		put(a, gd("qs.boc:view", "boc.giaNCC:view"))
		if got := raw(t, f, "c1|u1"); got != `{"qs":{"boc":["view"],"!":{"boc":{"giaNCC":["view","edit"]}}}}` {
			t.Errorf("%s thay = %s", a.U, got)
		}
		put(a, gd("qs.boc:view", "{}"))
		if got := raw(t, f, "c1|u1"); got != `{"qs":{"boc":["view"]}}` {
			t.Errorf("%s xoá danh sách = %s", a.U, got)
		}
	}
	// dữ liệu đang lưu có mục lạ (danh mục đổi): giữ phần còn hiểu
	f.grant("c1", "u1", decode(t, `{"qs":{"!":{"boc":{"cu":["view"],"giaNCC":["view"]}},"boc":["view"]}}`), "s1")
	put(superA, g("qs.boc:view"))
	if got := raw(t, f, "c1|u1"); got != `{"qs":{"boc":["view"],"!":{"boc":{"giaNCC":["view","edit"]}}}}` {
		t.Errorf("mục lạ = %s", got)
	}
	// null = xoá dòng
	put(superA, nil)
	if got := raw(t, f, "c1|u1"); got != "nil" {
		t.Errorf("null = %s", got)
	}
	// trần công ty: cùng luật
	setCo := func(v any) {
		t.Helper()
		if _, err := s.SetCompanyAccess(ctx, superA, "c1", v); err != nil {
			t.Fatal(err)
		}
	}
	setCo(gd("qs.*:view", "dash.kpiVon:view"))
	setCo(g("qs.*:view,edit"))
	if got := raw(t, f, "c1|"); got != `{"qs":{"*":["view","edit"],"!":{"dash":{"kpiVon":["view"]}}}}` {
		t.Errorf("trần giữ = %s", got)
	}
	setCo(gd("qs.*:view", "{}"))
	if got := raw(t, f, "c1|"); got != `{"qs":{"*":["view"]}}` {
		t.Errorf("trần xoá danh sách = %s", got)
	}
	if _, err := s.SetCompanyAccess(ctx, superA, "c1", gd("qs.*:view", "boc.la:view")); status(err) != 400 {
		t.Errorf("mục lạ: %v", err)
	}
}

// Admin / subadmin bị bỏ mục: vẫn phân quyền được cho nhân viên, mục đó tự bị bỏ ở dòng nhân viên; không tự mở lại được.
func TestItemsGranterMerge(t *testing.T) {
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("m1", "subadmin", "", "c1").user("u1", "staff", "boc", "c1").
		user("u2", "staff", "", "c1").user("u3", "staff", "boc", "c1")
	f.grant("c1", "", gd("qs.*:view,create,edit,delete,export;chat.*:view", "dash.kpiVon:view"), "s1")
	f.grant("c1", "a1", gd("qs.*:view,create,edit,delete,export;chat.*:view", "boc.giaNCC:view"), "s1")
	s := newSvc(f)
	ctx := context.Background()
	// không gửi "!", gửi {}: đều tự bỏ mục của admin; mục trần công ty bỏ (kpiVon) không chép vào dòng
	for _, v := range []*omap.Map{g("qs.boc:view,edit;qs.dash:view"), gd("qs.boc:view,edit;qs.dash:view", "{}")} {
		r, err := s.SetUserAccess(ctx, adminA, "u2", v)
		if err != nil {
			t.Fatal(err)
		}
		if got := js(t, r); got != `{"grants":{"qs":{"dash":["view"],"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"]}}}},`+
			`"effective":{"qs":{"dash":["view"],"boc":["view","edit"],"!":{"dash":{"kpiVon":["view"]},"boc":{"giaNCC":["view","edit"]}}}}}` {
			t.Errorf("sau khi cấp = %s", got)
		}
	}
	// hợp với mục client bỏ thêm
	if _, err := s.SetUserAccess(ctx, adminA, "u2", gd("qs.boc:view,edit", "boc.ghiChu:edit")); err != nil {
		t.Fatal(err)
	}
	if got := raw(t, f, "c1|u2"); got != `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"ghiChu":["edit"]}}}}` {
		t.Errorf("hợp = %s", got)
	}
	// module không cấp thì không thêm khoá
	if _, err := s.SetUserAccess(ctx, adminA, "u3", g("chat.main:view")); err != nil || raw(t, f, "c1|u3") != `{"chat":{"main":["view"]}}` {
		t.Errorf("module không cấp = %s %v", raw(t, f, "c1|u3"), err)
	}
	// vượt quyền tab vẫn 403
	if _, err := s.SetUserAccess(ctx, adminA, "u2", g("hr.employees:view")); status(err) != 403 || err.Error() != msgExceed+"HR > Hồ sơ nhân sự > Xem" {
		t.Errorf("vượt tab: %v", err)
	}
	// null = về cách cũ -> nhân viên thấy lại mục admin bị bỏ: 403 nêu tên mục, không ghi
	f.grant("c1", "u1", g("qs.boc:view"), "a1")
	if _, err := s.SetUserAccess(ctx, adminA, "u1", nil); status(err) != 403 || err.Error() != msgExceed+"QS > Bóc tách > Giá bán lẻ > Xem" {
		t.Errorf("null: %v", err)
	}
	if raw(t, f, "c1|u1") != `{"qs":{"boc":["view"]}}` {
		t.Error("bị từ chối thì không được ghi")
	}
	// super mở lại mục ở trần công ty / cấp thẳng: không bị gộp
	if _, err := s.SetUserAccess(ctx, superA, "u2", gd("qs.boc:view", "{}")); err != nil || raw(t, f, "c1|u2") != `{"qs":{"boc":["view"]}}` {
		t.Errorf("super = %s %v", raw(t, f, "c1|u2"), err)
	}
	// subadmin: mục của nó và của admin cấp nó; nhân viên đang thấy mục đó (quyền tab nằm trong) vẫn phân quyền được, nhưng chưa
	// quản lý tài khoản (đặt mật khẩu) được cho tới khi bị bỏ các mục subadmin không thấy
	f.grant("c1", "m1", gd("qs.boc:view,edit", "boc.lnVnd:view"), "a1")
	if err := s.CheckUserWithin(ctx, subA, "u2"); status(err) != 403 || err.Error() != msgTargetExceed+"QS > Bóc tách > Giá bán lẻ > Xem" {
		t.Errorf("CheckUserWithin so cả mục nhỏ: %v", err)
	}
	if _, err := s.SetUserAccess(ctx, subA, "u2", gd("qs.boc:view,edit", "{}")); err != nil {
		t.Fatal(err)
	}
	if got := raw(t, f, "c1|u2"); got != `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"lnVnd":["view","edit"]}}}}` {
		t.Errorf("subadmin cấp = %s", got)
	}
	if err := s.CheckUserWithin(ctx, subA, "u2"); err != nil {
		t.Errorf("CheckUserWithin sau khi bỏ mục (mục trần công ty bỏ không chặn): %v", err)
	}
	// perms cũ: chỉ so quyền tab
	if err := s.CheckLegacyPerms(ctx, adminA, nil, []any{"boc"}); err != nil {
		t.Errorf("CheckLegacyPerms: %v", err)
	}
	if err := s.CheckLegacyPerms(ctx, subA, nil, []any{"boc"}); status(err) != 403 || err.Error() != msgExceed+"QS > Bóc tách > Tạo" {
		t.Errorf("CheckLegacyPerms vượt tab: %v", err)
	}
}

func TestItemsFreeze(t *testing.T) {
	ctx := context.Background()
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "", "c1").user("u2", "staff", "", "c1").
		user("u3", "staff", "", "c1")
	f.grant("c1", "", gd("qs.*:view,edit", "dash.kpiVon:view"), "s1")
	f.grant("c1", "a1", gd("qs.*:view,edit", "boc.giaNCC:view"), "s1")
	f.grant("c1", "u1", gd("qs.boc:view,edit;qs.dash:view", "boc.ghiChu:edit;sanpham.gia_ban_le:edit"), "a1")
	f.grant("c1", "u2", gd("qs.boc:view", "boc.giaNCC:view"), "a1") // đã bỏ sẵn: không cần ghi
	f.grant("c1", "u3", g("qs.dash:view"), "a1")                    // chỉ dính trần công ty: không ghi
	s := newSvc(f)
	before := eff(t, s, "u1")
	if err := s.FreezeGrantsBy(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.calls, ","); got != "save:c1|u1" {
		t.Errorf("lệnh = %s", got)
	}
	if got := raw(t, f, "c1|u1"); got != `{"qs":{"dash":["view"],"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"ghiChu":["edit"]},"sanpham":{"gia_ban_le":["edit"]}}}}` {
		t.Errorf("dòng u1 = %s", got)
	}
	delete(f.users, "a1")
	if got := eff(t, s, "u1"); got != before || !strings.Contains(got, `"giaNCC"`) {
		t.Errorf("quyền thực đổi: %s -> %s", before, got)
	}
	// cắt quyền tab cũng không làm mất danh sách bỏ của nhân viên
	f2 := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "", "c1")
	f2.grant("c1", "a1", g("qs.boc:view"), "s1")
	f2.grant("c1", "u1", gd("qs.boc:view,edit", "boc.giaNCC:view"), "a1")
	if err := newSvc(f2).FreezeGrantsBy(ctx, "a1"); err != nil || raw(t, f2, "c1|u1") != `{"qs":{"boc":["view"],"!":{"boc":{"giaNCC":["view","edit"]}}}}` {
		t.Errorf("cắt tab = %s %v", raw(t, f2, "c1|u1"), err)
	}
}

func TestItemsPin(t *testing.T) {
	ctx := context.Background()
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("m1", "subadmin", "", "c1").user("m2", "subadmin", "boc", "c1").
		user("u1", "staff", "boc,dash", "c1").user("u2", "staff", "boc", "c1").user("u3", "staff", "boc", "c1").user("a2", "admin", "", "c1")
	// chỉ trần công ty bỏ mục: admin không ghim (trần đã áp cho mọi tài khoản)
	f.grant("c1", "", gd("qs.*:view,edit", "dash.kpiVon:view"), "s1")
	s := newSvc(f)
	if err := s.PinGrantedBy(ctx, adminA, "u1"); err != nil || len(f.calls) != 0 {
		t.Fatalf("admin không bị bỏ mục riêng: %v %v", err, f.calls)
	}
	f.grant("c1", "a1", gd("qs.*:view,edit", "boc.giaNCC:view"), "s1")
	if err := s.PinGrantedBy(ctx, adminA, "u1"); err != nil {
		t.Fatal(err)
	}
	if got := raw(t, f, "c1|u1"); got != `{"qs":{"dash":["view"],"boc":["view","edit"],"guibaogia":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"]}}}}` || f.grants["c1|u1"].Val("nguoi_cap") != "a1" {
		t.Errorf("admin ghim = %s", got)
	}
	// subadmin chưa có dòng do admin tạo cũng ghim; admin khác / chính mình / super thì không
	if err := s.PinGrantedBy(ctx, adminA, "m2"); err != nil || raw(t, f, "c1|m2") != `{"qs":{"boc":["view","edit"],"guibaogia":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"]}}}}` {
		t.Errorf("admin ghim subadmin = %s %v", raw(t, f, "c1|m2"), err)
	}
	n := len(f.calls)
	for _, id := range []string{"a1", "a2", "u1"} {
		if err := s.PinGrantedBy(ctx, adminA, id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	if err := s.PinGrantedBy(ctx, superA, "u2"); err != nil || len(f.calls) != n {
		t.Errorf("không được ghi: %v %v", err, f.calls)
	}
	// đích đang có quyền tab ngoài quyền admin (super cấp trước): không ghim, không cắt
	f.user("u4", "staff", "boc,chiphi", "c1").user("u5", "staff", "boc,hr", "c1")
	f.grant("c1", "", gd("qs.*:view,edit;hr.*:view", "dash.kpiVon:view"), "s1")
	f.grant("c1", "a1", gd("qs.boc:view,edit", "boc.giaNCC:view"), "s1")
	for _, id := range []string{"u4", "u5"} {
		before := eff(t, s, id)
		if err := s.PinGrantedBy(ctx, adminA, id); err != nil || len(f.calls) != n || eff(t, s, id) != before {
			t.Errorf("%s vượt quyền admin: %v %v %s", id, err, f.calls, eff(t, s, id))
		}
	}
	f.grant("c1", "a1", gd("qs.*:view,edit", "boc.giaNCC:view"), "s1")
	// subadmin có mục bị bỏ: dòng ghim kèm mục của nó và của admin
	f.grant("c1", "m1", gd("qs.boc:view,edit", "boc.lnVnd:view"), "a1")
	if err := s.PinGrantedBy(ctx, subA, "u3"); err != nil || raw(t, f, "c1|u3") != `{"qs":{"boc":["view","edit"],"!":{"boc":{"giaNCC":["view","edit"],"lnVnd":["view","edit"]}}}}` {
		t.Errorf("subadmin ghim = %s %v", raw(t, f, "c1|u3"), err)
	}
}
