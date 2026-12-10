package larkreport

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// itemsAccess: quyền giả - can["tab"] cho tab QS, legacy = chưa phân quyền N21, hidden = hạng mục bị ẩn ở Bóc tách.
type itemsAccess struct {
	can    map[string]bool
	legacy bool
	hidden map[string]bool
}

func (f *itemsAccess) Can(_ context.Context, _ *actor.Actor, module, tab, action string) (bool, error) {
	return module == "qs" && action == "view" && f.can[tab], nil
}
func (f *itemsAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) {
	return f.legacy, nil
}
func (f *itemsAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	if f.hidden == nil {
		return nil, nil
	}
	return itemsCats(f.hidden), nil
}

type itemsCats map[string]bool

func (c itemsCats) Can(string, string) bool                    { return true }
func (c itemsCats) Hidden(tab, code string) bool               { return tab == "boc" && c[code] }
func (c itemsCats) Denied(string, string, string, string) bool { return false }

// itemsLines: sản phẩm ghi danh có mã hạng mục.
type itemsLines struct{ contentFakeContent }

func (f *itemsLines) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{{Title: "A", cat: "3.1"}, {Title: "B", cat: "4.2"}, {Title: "C"}}, 3, nil
}

func itemsStatus(err error) int {
	var ae *apperr.AppError
	if errors.As(err, &ae) {
		return ae.Status
	}
	return 0
}

func TestItems(t *testing.T) {
	co := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	fc := &contentFakeContent{n: 2}
	acc := &itemsAccess{can: map[string]bool{"sanpham": true}}
	s := &Service{content: fc, access: acc}
	from, to := "1764460800", "1764547200" // 2025-11-30 00:00 -> 2025-12-01 00:00 UTC

	for _, c := range []struct{ key, from, to string }{
		{"la", from, to}, {KeySpMoi, "x", to}, {KeySpMoi, to, from}, {KeySpMoi, from, from}, {KeySpMoi, "1764460800", "1767225600"},
	} {
		if _, err := s.Items(co, a, c.key, c.from, c.to); itemsStatus(err) != 400 {
			t.Errorf("%+v: muốn 400, được %v", c, err)
		}
	}
	if _, err := s.Items(context.Background(), a, KeySpMoi, from, to); itemsStatus(err) != 400 || err.Error() != msgItemsCo {
		t.Errorf("không có công ty: %v", err)
	}
	if _, err := s.Items(co, nil, KeySpMoi, from, to); itemsStatus(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	if _, err := s.Items(co, a, KeyDuAnMoi, from, to); itemsStatus(err) != 403 || err.Error() != "Tài khoản không có quyền xem Dự án" {
		t.Errorf("không quyền tab Dự án: %v", err)
	}

	r, err := s.Items(co, a, KeySpMoi, from, to)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := omap.MarshalString(r)
	for _, want := range []string{`"key":"sp_moi"`, `"label":"Sản phẩm mới"`, `"from":"2025-11-30T00:00:00.000Z"`, `"to":"2025-12-01T00:00:00.000Z"`,
		`"cols":["Sản phẩm","Nhà cung ứng","Người tạo","Ngày tạo"]`, `"count":5`, `{"title":"sp_moi0","extra":"","who":"","at":null,"link":""}`} {
		if !strings.Contains(b, want) {
			t.Errorf("thiếu %s trong %s", want, b)
		}
	}
	if c := fc.calls[len(fc.calls)-1]; c.company != "c1" || c.from.Unix() != 1764460800 || c.to.Unix() != 1764547200 {
		t.Errorf("gọi đọc: %+v", c)
	}

	// chưa phân quyền N21 (vào được QS) -> xem được
	acc.legacy = true
	if _, err := s.Items(co, a, KeyDuAnMoi, from, to); err != nil {
		t.Errorf("legacy: %v", err)
	}

	// sản phẩm ghi danh: bỏ dòng của hạng mục bị ẩn ở Bóc tách
	s2 := &Service{content: &itemsLines{}, access: &itemsAccess{can: map[string]bool{"boc": true}, hidden: map[string]bool{"3.1": true}}}
	r, err = s2.Items(co, a, KeySpGhiDanh, from, to)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = omap.MarshalString(r)
	if strings.Contains(b, `"title":"A"`) || !strings.Contains(b, `"title":"B"`) || !strings.Contains(b, `"title":"C"`) || !strings.Contains(b, `"count":2`) {
		t.Errorf("lọc hạng mục: %s", b)
	}
}

// Mục còn dòng chưa hiện + có khoảng -> nút "Xem tất cả N mục" mở /qs?lark=..&from=..&to=.. thay cho dòng "…và N mục khác".
func TestCardSeeAll(t *testing.T) {
	r := contentSampleReport()
	r.appURL = "http://localhost:5173"
	r.Sections[1].From, r.Sections[1].To = contentT("2026-11-27T01:00:00Z"), contentT("2026-11-30T02:00:00Z")
	b, _ := omap.MarshalString(r.Card())
	if !strings.Contains(b, `"content":"Xem tất cả 25 mục"`) ||
		!strings.Contains(b, `"url":"http://localhost:5173/qs?from=1795741200&lark=sp_moi&to=1796004000"`) || strings.Contains(b, "…và 15 mục khác") {
		t.Errorf("nút xem tất cả: %s", b)
	}
}

// itemsOwnerAccess: itemsAccess có thêm contracts.OwnerChecker - deny["chủ|mục"] = mục bị bỏ Xem trên sản phẩm do chủ tạo.
type itemsOwnerAccess struct {
	*itemsAccess
	deny map[string]bool
	err  error
}

func (f *itemsOwnerAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if f.err != nil || f.deny == nil {
		return nil, f.err
	}
	return itemsOwnerRules(f.deny), nil
}

type itemsOwnerRules map[string]bool

// itemsOwnerRules: luật theo người tạo (khoá "người|mục"); chủ là khoá contracts.OwnerKey của sản phẩm -> so phần người tạo.
func (r itemsOwnerRules) Denied(tab, owner, item, _ string) bool {
	return tab == "sanpham" && r[contracts.OwnerUser(owner)+"|"+item]
}
func (r itemsOwnerRules) Has(owner string) bool {
	u := contracts.OwnerUser(owner)
	return r[u+"|ma_sp"] || r[u+"|thuong_hieu"]
}

// itemsOw: khoá chủ (người tạo + nhà cung cấp) của các sản phẩm nguồn do users tạo, như pgContent.
func itemsOw(users ...string) []string {
	out := make([]string, len(users))
	for i, u := range users {
		out[i] = contracts.OwnerKey(u, "NCC "+u)
	}
	return out
}

// itemsOwnerContent: dòng sản phẩm / nhà cung ứng / ghi danh có khoá chủ của sản phẩm nguồn.
type itemsOwnerContent struct{ contentFakeContent }

func (f *itemsOwnerContent) NewProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "SP-B", Extra: "HangB", Link: "sp=SP-B", owners: itemsOw("b"), ma: "SP-B"}, // tên trống -> hiện mã
		{Title: "Đèn B", Extra: "HangB", Link: "sp=SP-B2", owners: itemsOw("b"), ma: "SP-B2"},
		{Title: "SP-C", Extra: "HangC", Link: "sp=SP-C", owners: itemsOw("c"), ma: "SP-C"},
		{Title: "SP-X", Extra: "HangX", Link: "sp=SP-X", owners: itemsOw(""), ma: "SP-X"},            // không rõ chủ -> mở
		{Title: "RS86", Extra: "HangB", Link: "sp=RS86&spid=1411", owners: itemsOw("b"), ma: "RS86"}, // ẩn mã: giữ spid
	}, 5, nil
}
func (f *itemsOwnerContent) NewSuppliers(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "HangB", Extra: "1 sản phẩm", Link: "ncc=HangB", owners: itemsOw("b")},
		{Title: "HangBC", Extra: "2 sản phẩm", Link: "ncc=HangBC", owners: itemsOw("b", "c")}, // có sản phẩm thấy được
	}, 2, nil
}
func (f *itemsOwnerContent) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "SP-B", Extra: "Nhà A", Link: "da=A&tab=boc", owners: itemsOw("c", "b"), ma: "SP-B"}, // trùng mã nhiều chủ -> đóng
		{Title: "SP-C", Extra: "Nhà A", Link: "da=A&tab=boc", owners: itemsOw("c"), ma: "SP-C"},
		{Title: "Đèn B", Extra: "Nhà A", Link: "sp=SP-B&spid=7", owners: itemsOw("b"), ma: "SP-B"}, // có tên: giữ tên, bỏ mã khỏi link
	}, 3, nil
}

// Quyền theo người tạo (lỗ cũ #10): "Xem tất cả" không lộ mã SP / thương hiệu của sản phẩm do chủ bị bỏ Xem (chuỗi rỗng, giữ dòng);
// người không có luật / Access không cài OwnerChecker giữ nguyên; lỗi đọc luật -> lỗi.
func TestItemsOwnerRules(t *testing.T) {
	co := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	from, to := "1764460800", "1764547200"
	base := &itemsAccess{can: map[string]bool{"sanpham": true, "boc": true}}
	acc := &itemsOwnerAccess{itemsAccess: base, deny: map[string]bool{"b|ma_sp": true, "b|thuong_hieu": true}}
	s := &Service{content: &itemsOwnerContent{}, access: acc}
	rows := func(key string) string {
		t.Helper()
		r, err := s.Items(co, a, key, from, to)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if js, _ := omap.MarshalString(r); strings.Contains(js, "\x1f") || strings.Contains(js, `\u001f`) {
			t.Errorf("%s lọt khoá chủ ra JSON: %s", key, js)
		}
		out := []string{}
		for _, x := range r.Val("items").([]any) {
			m := x.(*omap.Map)
			out = append(out, m.Val("title").(string)+"/"+m.Val("extra").(string)+"/"+m.Val("link").(string))
		}
		return strings.Join(out, ";")
	}
	cases := map[string]string{
		KeySpMoi:     "//;Đèn B//;SP-C/HangC/sp=SP-C;SP-X/HangX/sp=SP-X;//spid=1411",
		KeyNccMoi:    "/1 sản phẩm/;HangBC/2 sản phẩm/ncc=HangBC",
		KeySpGhiDanh: "/Nhà A/da=A&tab=boc;SP-C/Nhà A/da=A&tab=boc;Đèn B/Nhà A/spid=7",
	}
	for key, want := range cases {
		if got := rows(key); got != want {
			t.Errorf("%s = %q, muốn %q", key, got, want)
		}
	}
	// không có luật: giữ nguyên
	acc.deny = nil
	if got := rows(KeySpMoi); got != "SP-B/HangB/sp=SP-B;Đèn B/HangB/sp=SP-B2;SP-C/HangC/sp=SP-C;SP-X/HangX/sp=SP-X;RS86/HangB/sp=RS86&spid=1411" {
		t.Errorf("không có luật: %q", got)
	}
	s.access = base // không cài OwnerChecker
	if got := rows(KeyNccMoi); got != "HangB/1 sản phẩm/ncc=HangB;HangBC/2 sản phẩm/ncc=HangBC" {
		t.Errorf("không cài OwnerChecker: %q", got)
	}
	acc.err = errors.New("hỏng")
	s.access = acc
	if _, err := s.Items(co, a, KeySpMoi, from, to); err == nil || err.Error() != "hỏng" {
		t.Errorf("lỗi đọc luật: %v", err)
	}
}

// itemsChanged: sản phẩm cập nhật có nội dung cập nhật (dòng 2 không có).
type itemsChanged struct{ contentFakeContent }

func (f *itemsChanged) UpdatedProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "A", Link: "cf=1&ct=2&sp=A&spid=1", Changes: []string{"Giá bán lẻ", "Tên sản phẩm"}, ma: "A", owners: itemsOw("u1")},
		{Title: "B", Link: "cf=1&ct=2&sp=B&spid=2"},
	}, 2, nil
}

// "changes" là khoá cuối của dòng, chỉ có khi khác rỗng; ẩn mã theo người tạo vẫn giữ nội dung cập nhật và khoảng của link.
func TestItemsChanges(t *testing.T) {
	co := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	acc := &itemsOwnerAccess{itemsAccess: &itemsAccess{can: map[string]bool{"sanpham": true}},
		deny: map[string]bool{"u1|ma_sp": true}}
	s := &Service{content: &itemsChanged{}, access: acc}
	r, err := s.Items(co, a, KeySpCapNhat, "1764460800", "1764547200")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := omap.MarshalString(r)
	for _, want := range []string{
		`{"title":"","extra":"","who":"","at":null,"link":"cf=1&ct=2&spid=1","changes":["Giá bán lẻ","Tên sản phẩm"]}`,
		`{"title":"B","extra":"","who":"","at":null,"link":"cf=1&ct=2&sp=B&spid=2"}`,
	} {
		if !strings.Contains(b, want) {
			t.Errorf("thiếu %s trong %s", want, b)
		}
	}
}

// itemsItemAccess: itemsAccess có thêm contracts.ItemChecker - deny["tab|mục"] = mục nhỏ bị bỏ Xem ở tab.
type itemsItemAccess struct {
	*itemsAccess
	deny map[string]bool
}

func (f *itemsItemAccess) ItemDenied(_ context.Context, _ *actor.Actor, module, tab, item, _ string) bool {
	return module == "qs" && f.deny[tab+"|"+item]
}
func (f *itemsItemAccess) SecureHidden(context.Context, *actor.Actor, string, string) bool {
	return false
}

// itemsMixed: dòng sản phẩm / nhà cung ứng / ghi danh (có ProjLink) / dự án cập nhật (có dòng bóc tách theo hạng mục).
type itemsMixed struct{ contentFakeContent }

func (f *itemsMixed) NewProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "SP-1", Sub: "HangA · Tạo bởi X", Extra: "HangA", Link: "sp=SP-1&spid=1", ma: "SP-1"}, // tên trống -> hiện mã
		{Title: "Đèn 2", Sub: "HangA", Extra: "HangA", Link: "sp=SP-2&spid=2", ma: "SP-2"},
	}, 2, nil
}
func (f *itemsMixed) NewSuppliers(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{{Title: "HangA", Extra: "2 sản phẩm", Link: "ncc=HangA"}}, 1, nil
}
func (f *itemsMixed) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{{Title: "SP-3", Extra: "Nhà B", Link: "sp=SP-3&spid=3", ProjLink: "da=DA-2&tab=dsduan", ma: "SP-3"}}, 1, nil
}
func (f *itemsMixed) UpdatedProjects(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	from, to := time.Unix(100, 0), time.Unix(200, 0)
	mk := func(title string, cats map[string]int, data bool) Item {
		u := &contentProjUpd{data: map[string]bool{}, cats: map[string]*contentCatLines{}, base: "DA-" + title, from: from, to: to}
		if data {
			u.data["Phần thô"] = true
			u.mark(time.Unix(110, 0), "DA-"+title)
		}
		for c, n := range cats {
			for i := 0; i < n; i++ {
				u.line(c, time.Unix(150, 0), "DA-"+title+"-2")
			}
		}
		it := Item{Title: title, upd: u}
		u.apply(&it, nil)
		return it
	}
	return []Item{mk("A", map[string]int{"3.1": 2, "4.2": 1}, true), mk("B", map[string]int{"3.1": 4}, false), mk("C", nil, true)}, 3, nil
}

// Quyền mục nhỏ của tab (ItemDenied): mã SP / thương hiệu bị bỏ Xem -> rỗng (link bỏ sp, giữ spid); ghi danh xét cả mục của
// Bóc tách; "projectLink" khoá cuối của dòng ghi danh. Dự án cập nhật: "Bóc tách: thêm N dòng" không đếm hạng mục bị ẩn, dự án
// chỉ có dòng bị ẩn thì bỏ, link theo thay đổi còn thấy.
func TestItemsItemRules(t *testing.T) {
	co := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	from, to := "1764460800", "1764547200"
	base := &itemsAccess{can: map[string]bool{"sanpham": true, "boc": true, "duan": true}}
	acc := &itemsItemAccess{itemsAccess: base, deny: map[string]bool{"sanpham|ma_sp": true, "sanpham|thuong_hieu": true}}
	s := &Service{content: &itemsMixed{}, access: acc}
	js := func(key string) string {
		t.Helper()
		r, err := s.Items(co, a, key, from, to)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		b, _ := omap.MarshalString(r.Val("items"))
		return b
	}
	cases := []struct{ key, want string }{
		{KeySpMoi, `[{"title":"","extra":"","who":"","at":null,"link":"spid=1"},{"title":"Đèn 2","extra":"","who":"","at":null,"link":"spid=2"}]`},
		{KeyNccMoi, `[{"title":"","extra":"2 sản phẩm","who":"","at":null,"link":""}]`},
		{KeySpGhiDanh, `[{"title":"","extra":"Nhà B","who":"","at":null,"link":"spid=3","projectLink":"da=DA-2&tab=dsduan"}]`},
	}
	for _, c := range cases {
		if got := js(c.key); got != c.want {
			t.Errorf("%s = %s\nmuốn %s", c.key, got, c.want)
		}
	}
	// ghi danh: chỉ bỏ mục mã SP ở Bóc tách cũng ẩn mã
	acc.deny = map[string]bool{"boc|maSP": true}
	if got := js(KeySpGhiDanh); !strings.Contains(got, `"title":"","extra":"Nhà B"`) {
		t.Errorf("ẩn maSP ở Bóc tách: %s", got)
	}
	if got := js(KeySpMoi); !strings.Contains(got, `"title":"SP-1","extra":"HangA"`) {
		t.Errorf("mục Bóc tách không áp cho sản phẩm mới: %s", got)
	}
	// Access không cài ItemChecker: giữ nguyên
	s.access = base
	if got := js(KeyNccMoi); got != `[{"title":"HangA","extra":"2 sản phẩm","who":"","at":null,"link":"ncc=HangA"}]` {
		t.Errorf("không cài ItemChecker: %s", got)
	}

	// dự án cập nhật, không ẩn hạng mục
	r, err := s.Items(co, a, KeyDuAnCapNhat, from, to)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := omap.MarshalString(r)
	for _, w := range []string{`"title":"A","extra":"","who":"","at":"1970-01-01T00:02:30.000Z","link":"cf=100&ct=200&da=DA-A-2&tab=dsduan","changes":["Phần thô","Bóc tách: thêm 3 dòng"]`,
		`"title":"B"`, `"count":3`} {
		if !strings.Contains(b, w) {
			t.Errorf("không ẩn: thiếu %s trong %s", w, b)
		}
	}
	// ẩn hạng mục 3.1: A còn 1 dòng; B chỉ có dòng 3.1 -> bỏ; C không có dòng -> giữ
	s.access = &itemsAccess{can: base.can, hidden: map[string]bool{"3.1": true}}
	r, err = s.Items(co, a, KeyDuAnCapNhat, from, to)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = omap.MarshalString(r)
	if !strings.Contains(b, `"link":"cf=100&ct=200&da=DA-A-2&tab=dsduan","changes":["Phần thô","Bóc tách: thêm 1 dòng"]`) ||
		strings.Contains(b, `"title":"B"`) || !strings.Contains(b, `"title":"C"`) || !strings.Contains(b, `"count":2`) {
		t.Errorf("ẩn hạng mục 3.1: %s", b)
	}
	// ẩn cả 4.2: A còn Phần thô, link về bản có thay đổi đó
	s.access = &itemsAccess{can: base.can, hidden: map[string]bool{"3.1": true, "4.2": true}}
	r, _ = s.Items(co, a, KeyDuAnCapNhat, from, to)
	b, _ = omap.MarshalString(r)
	if !strings.Contains(b, `"title":"A","extra":"","who":"","at":"1970-01-01T00:01:50.000Z","link":"cf=100&ct=200&da=DA-A&tab=dsduan","changes":["Phần thô"]`) {
		t.Errorf("ẩn 3.1, 4.2: %s", b)
	}
}
