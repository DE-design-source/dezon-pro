package access

import (
	"context"
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// brandFake: kho giả có thêm bảng quyen_ncc ("<công ty>|<tài khoản>" -> {muc_mac_dinh, muc_thuong_hieu}) và thương hiệu của sản phẩm.
type brandFake struct {
	*ownerFake
	scope   map[string]*omap.Map
	names   map[string][]string
	shared  map[string]string   // công ty -> công ty Dezon (được dùng kho chung)
	made    map[string][]string // "<công ty>|<username chữ thường>" -> thương hiệu của sản phẩm do username tạo
	madeErr error
	nReads  int
	nLoi    error
}

func newBrandFake(base *fakeRepo) *brandFake {
	return &brandFake{ownerFake: &ownerFake{fakeRepo: base, owner: map[string][]*omap.Map{}}, scope: map[string]*omap.Map{},
		names: map[string][]string{}, shared: map[string]string{}, made: map[string][]string{}}
}

func (f *brandFake) SharedCatalogCompany(_ context.Context, ct string) (string, error) {
	return f.shared[ct], nil
}

func (f *brandFake) CreatorBrands(_ context.Context, cts []string, username string) ([]string, error) {
	if f.madeErr != nil {
		return nil, f.madeErr
	}
	var out []string
	for _, ct := range cts {
		out = append(out, f.made[ct+"|"+strings.ToLower(username)]...)
	}
	return out, nil
}

func (f *brandFake) CreatorNameInUse(_ context.Context, username string) (bool, error) {
	if f.madeErr != nil {
		return false, f.madeErr
	}
	for k := range f.made {
		if strings.HasSuffix(k, "|"+strings.ToLower(username)) {
			return true, nil
		}
	}
	return false, nil
}

func (f *brandFake) BrandScope(_ context.Context, ct, uid string) (*omap.Map, error) {
	f.nReads++
	if f.nLoi != nil {
		return nil, f.nLoi
	}
	return f.scope[ct+"|"+uid], nil
}

func (f *brandFake) SaveBrandScope(_ context.Context, ct, uid, def string, levels *omap.Map, by, at string) error {
	if f.nLoi != nil {
		return f.nLoi
	}
	f.scope[ct+"|"+uid] = omap.Of("muc_mac_dinh", def, "muc_thuong_hieu", levels)
	return nil
}

func (f *brandFake) BrandNames(_ context.Context, ct string) ([]string, error) {
	return f.names[ct], nil
}

// set: dòng đã lưu: mặc định def + cặp tên, mức.
func (f *brandFake) set(ct, uid, def string, kv ...string) {
	m := omap.New()
	for i := 0; i+1 < len(kv); i += 2 {
		m.Set(kv[i], kv[i+1])
	}
	f.scope[ct+"|"+uid] = omap.Of("muc_mac_dinh", def, "muc_thuong_hieu", m)
}

func brandSvc(f *brandFake) *Service {
	s := New(Deps{Repo: f})
	s.now = func() string { return "2026-12-16T00:00:00.000Z" }
	return s
}

func sp(user, brand string) string { return contracts.OwnerKey(user, brand) }

// lv: mục brands client gửi.
func lv(name, level string) *omap.Map { return omap.Of("name", name, "level", level) }

func brandList(xs ...*omap.Map) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

type rowHiderT interface{ HidesRow(owner string) bool }

type supplierAccountT interface{ SupplierAccount() bool }

func TestBrandRulesDeniedHas(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	s := brandSvc(f)
	ctx := context.Background()
	// chưa có dòng = mặc định view: thấy sản phẩm, ẩn giá của người khác tạo
	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil {
		t.Fatalf("nhân viên chưa có dòng: %v %v", ru, err)
	}
	checks := []struct {
		name, key, tab, item, action string
		want                         bool
	}{
		{"giá bán lẻ", sp("u_u2", "Uten"), "sanpham", "gia_ban_le", "view", true},
		{"giá bán lẻ, action rỗng", sp("u_u2", "Uten"), "sanpham", "gia_ban_le", "", true},
		{"giá bán lẻ sửa", sp("u_u2", "Uten"), "sanpham", "gia_ban_le", "edit", true},
		{"%CK", sp("u_u2", "Uten"), "sanpham", "ck_dai_ly_pct", "view", true},
		{"giá đại lý", sp("u_u2", "Uten"), "sanpham", "giaDaiLy", "view", true},
		{"giá bộ nguồn", sp("u_u2", "Uten"), "sanpham", "gia_ban_bo_nguon", "view", true},
		{"thương hiệu sửa", sp("u_u2", "Uten"), "sanpham", "thuong_hieu", "edit", true},
		{"thương hiệu xem", sp("u_u2", "Uten"), "sanpham", "thuong_hieu", "view", false},
		{"NCC sửa: không còn khoá theo luật này", sp("u_u2", "Uten"), "sanpham", "nha_cung_cap", "edit", false},
		{"mã SP", sp("u_u2", "Uten"), "sanpham", "ma_sp", "edit", false},
		{"chưa ghi thương hiệu", sp("u_u2", ""), "sanpham", "gia_ban_le", "view", true},
		{"không rõ người tạo", sp("", "Uten"), "sanpham", "gia_ban_le", "view", true},
		{"sản phẩm của chính mình", sp("NV", "Uten"), "sanpham", "gia_ban_le", "view", false},
		{"thương hiệu của sản phẩm mình", sp("nv", "Uten"), "sanpham", "thuong_hieu", "edit", false},
		{"không phải sản phẩm", "u_u2", "sanpham", "gia_ban_le", "view", false},
		{"tab khác", sp("u_u2", "Uten"), "boc", "gia_ban_le", "view", false},
	}
	for _, c := range checks {
		if got := ru.Denied(c.tab, c.key, c.item, c.action); got != c.want {
			t.Errorf("%s: Denied = %v", c.name, got)
		}
	}
	h := ru.(rowHiderT)
	if !ru.Has(sp("u_u2", "Uten")) || ru.Has("u_u2") || ru.Has(sp("nv", "Uten")) || h.HidesRow(sp("u_u2", "Uten")) ||
		ru.(supplierAccountT).SupplierAccount() {
		t.Error("mặc định view: Has / HidesRow / SupplierAccount sai")
	}

	// mặc định view, Uten Ẩn, Dulux (khác hoa thường, khoảng trắng) + Chưa ghi thương hiệu có giá
	f.set("c1", "u1", "view", "Uten", "hidden", " dulux ", "price", "", "price")
	ru, _ = s.OwnerRules(ctx, staffA, "qs")
	h = ru.(rowHiderT)
	for _, c := range []struct {
		key           string
		denied, hides bool
	}{
		{sp("u_u2", "  DULUX"), false, false},
		{sp("u_u2", " "), false, false},
		{sp("u_u2", "Jotun"), true, false},
		{sp("u_u2", "uten"), true, true},
		{sp("", "Uten"), true, true}, // dòng bóc tách của thương hiệu Ẩn
		{sp("NV", "Uten"), false, false},
		{"u_u2", false, false},
	} {
		if ru.Denied("sanpham", c.key, "gia_ban_le", "view") != c.denied || h.HidesRow(c.key) != c.hides {
			t.Errorf("%q: Denied / HidesRow sai", c.key)
		}
	}
	if ru.(supplierAccountT).SupplierAccount() {
		t.Error("mặc định view không phải tài khoản nhà cung cấp")
	}
	// mặc định price, không mục riêng, không có luật N46 -> nil
	f.set("c1", "u1", "price")
	if ru, err := s.OwnerRules(ctx, staffA, "qs"); ru != nil || err != nil {
		t.Errorf("mặc định price: %v %v", ru, err)
	}
	// mặc định price + Uten Ẩn: thương hiệu khác thấy giá
	f.set("c1", "u1", "price", "Uten", "hidden")
	ru, _ = s.OwnerRules(ctx, staffA, "qs")
	if ru == nil || ru.Denied("sanpham", sp("u_u2", "Jotun"), "gia_ban_le", "view") || !ru.Denied("sanpham", sp("u_u2", "Uten"), "gia_ban_le", "view") ||
		!ru.(rowHiderT).HidesRow(sp("u_u2", "Uten")) || ru.(rowHiderT).HidesRow(sp("u_u2", "Jotun")) {
		t.Errorf("mặc định price + Uten Ẩn: %v", ru)
	}
	// mặc định Ẩn = tài khoản nhà cung cấp; Toto có giá
	f.set("c1", "u1", "hidden", "Toto", "price")
	ru, _ = s.OwnerRules(ctx, staffA, "qs")
	if !ru.(supplierAccountT).SupplierAccount() || !ru.(rowHiderT).HidesRow(sp("u_u2", "Jotun")) || ru.(rowHiderT).HidesRow(sp("u_u2", "toto")) ||
		ru.(rowHiderT).HidesRow(sp("nv", "Jotun")) || ru.Denied("sanpham", sp("u_u2", "Toto"), "giaDaiLy", "view") {
		t.Error("mặc định Ẩn sai")
	}
	// admin / super / module khác: nil, không đọc kho
	f.nReads = 0
	for _, a := range []*actor.Actor{adminA, superA} {
		if ru, err := s.OwnerRules(ctx, a, "qs"); ru != nil || err != nil {
			t.Errorf("%s: %v %v", a.R, ru, err)
		}
	}
	if ru, _ := s.OwnerRules(ctx, staffA, "kd"); ru != nil {
		t.Error("module kd")
	}
	if f.nReads != 0 {
		t.Errorf("admin / super / module khác không đọc mức thương hiệu: %d", f.nReads)
	}
	// Mod Dezon Pro: không giới hạn
	if ru, _ := s.OwnerRules(ctx, &actor.Actor{UID: "u1", U: "nv", R: "staff", CT: "c1", Mod: true}, "qs"); ru != nil {
		t.Error("Mod không bị giới hạn theo thương hiệu")
	}
	// subadmin cũng bị giới hạn
	if ru, _ := s.OwnerRules(ctx, subA, "qs"); ru == nil || !ru.Denied("sanpham", sp("u_u2", "Uten"), "gia_ban_le", "view") {
		t.Error("subadmin chưa có dòng phải bị ẩn giá")
	}
}

// Luật N46 (theo người tạo) và luật thương hiệu cộng dồn; luật N46 khớp phần username của khoá sản phẩm.
func TestBrandWithOwnerRules(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.owner["c1|u1"] = []*omap.Map{muc("u2", omap.Of("ma_sp", []any{"edit"}, "dvt", []any{"view"}))}
	f.set("c1", "u1", "price")
	s := brandSvc(f)
	ctx := context.Background()
	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil {
		t.Fatalf("%v %v", ru, err)
	}
	k := sp("U_U2", "Uten")
	if !ru.Denied("sanpham", k, "ma_sp", "edit") || !ru.Denied("sanpham", k, "dvt", "view") || ru.Denied("sanpham", k, "gia_ban_le", "view") ||
		!ru.Has(k) || !ru.Has("u_u2") || ru.Has(sp("u_m1", "Uten")) || ru.(rowHiderT).HidesRow(k) {
		t.Error("N46 + mặc định price sai")
	}
	f.set("c1", "u1", "view", "Jotun", "price")
	ru, _ = s.OwnerRules(ctx, staffA, "qs")
	if !ru.Denied("sanpham", k, "dvt", "view") || !ru.Denied("sanpham", k, "gia_ban_le", "view") || ru.Denied("sanpham", sp("u_u2", "Jotun"), "gia_ban_le", "view") ||
		!ru.Denied("sanpham", sp("u_m1", "Uten"), "giaDaiLy", "view") || ru.Denied("sanpham", sp("u_m1", "Uten"), "dvt", "view") {
		t.Error("N46 + thương hiệu giới hạn sai")
	}
}

func TestBrandCachedAndErrors(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.set("c1", "u1", "view", "Uten", "price")
	s := brandSvc(f)
	ctx := reqcache.With(context.Background())
	for i := 0; i < 4; i++ {
		if ru, err := s.OwnerRules(ctx, staffA, "qs"); err != nil || ru == nil {
			t.Fatalf("lần %d: %v %v", i, ru, err)
		}
	}
	if f.nReads != 1 {
		t.Errorf("đọc %d lần, muốn 1", f.nReads)
	}
	// lưu trong cùng request -> bỏ bộ đệm
	if _, err := s.SetBrandAccess(ctx, adminA, "u1", "price", nil); err != nil {
		t.Fatal(err)
	}
	if ru, _ := s.OwnerRules(ctx, staffA, "qs"); ru != nil {
		t.Error("sau khi lưu: bộ đệm cũ")
	}
	// lỗi đọc: trả lỗi (không coi là không giới hạn)
	f.nLoi = errors.New("hỏng")
	if ru, err := s.OwnerRules(context.Background(), staffA, "qs"); err == nil || ru != nil {
		t.Errorf("lỗi đọc: %v %v", ru, err)
	}
	if _, err := s.Me(context.Background(), staffA); err == nil {
		t.Error("Me: lỗi đọc phải trả lỗi")
	}
	// chưa migrate 0079 / 0093: báo đúng nguyên nhân cả đường đọc lẫn ghi
	for _, e := range []error{
		&database.Error{Msg: `relation "access_supplier_scopes" does not exist`, Code: "42P01", Status: 500},
		&database.Error{Msg: `column quyen_ncc.muc_mac_dinh does not exist`, Code: "42703", Status: 400},
	} {
		f.nLoi = e
		if _, err := s.OwnerRules(context.Background(), staffA, "qs"); err == nil || !strings.HasPrefix(err.Error(), msgBrandMig) {
			t.Errorf("chưa migrate (đọc): %v", err)
		}
		if _, err := s.SetBrandAccess(context.Background(), adminA, "u1", "view", []any{}); err == nil || !strings.HasPrefix(err.Error(), msgBrandMig) {
			t.Errorf("chưa migrate (ghi): %v", err)
		}
	}
}

func TestSetBrandAccess(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.names["c1"] = []string{"Uten", " uten", "", "An Phát", "Jotun ", "Uten"}
	f.names["c2"] = []string{"Thương hiệu công ty 2"}
	s := brandSvc(f)
	ctx := context.Background()
	opts := `"options":["","An Phát","Jotun","Uten"]`
	// lặp tên giữ mục sau cùng; mục bằng mặc định bị bỏ; tên bỏ khoảng trắng đầu cuối
	r, err := s.SetBrandAccess(ctx, adminA, "u1", "view",
		brandList(lv(" Uten", "price"), lv("uten ", "hidden"), lv("", "price"), lv("Jotun", "view"), lv("An Phát", "hidden")))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"defaultLevel":"view","brands":[{"name":"","level":"price"},{"name":"An Phát","level":"hidden"},{"name":"uten","level":"hidden"}],` + opts + `}`
	if got := js(t, r); got != want {
		t.Errorf("PUT = %s", got)
	}
	if g, err := s.BrandAccess(ctx, adminA, "u1"); err != nil || js(t, g) != want {
		t.Errorf("GET = %v %v", g, err)
	}
	if got := js(t, f.scope["c1|u1"]); got != `{"muc_mac_dinh":"view","muc_thuong_hieu":{"":"price","An Phát":"hidden","uten":"hidden"}}` {
		t.Errorf("dòng lưu = %s", got)
	}
	// chưa có dòng: view, brands rỗng; admin công ty: price
	if g, _ := s.BrandAccess(ctx, adminA, "u2"); js(t, g) != `{"defaultLevel":"view","brands":[],`+opts+`}` {
		t.Errorf("GET chưa có dòng = %s", js(t, g))
	}
	if g, _ := s.BrandAccess(ctx, superA, "a1"); js(t, g) != `{"defaultLevel":"price","brands":[],`+opts+`}` {
		t.Errorf("GET admin = %s", js(t, g))
	}
	// brands null = []
	if r, err := s.SetBrandAccess(ctx, superA, "u2", "hidden", nil); err != nil || js(t, r.Val("brands")) != `[]` || r.Val("defaultLevel") != "hidden" {
		t.Errorf("brands null: %v %v", r, err)
	}

	other := &actor.Actor{UID: "a2", U: "ad2", R: "admin", CT: "c2"}
	cases := []struct {
		name   string
		a      *actor.Actor
		id     string
		def    any
		brands any
		st     int
		msg    string
	}{
		{"defaultLevel lạ", adminA, "u1", "all", []any{}, 400, msgBrandShape},
		{"defaultLevel không phải chuỗi", adminA, "u1", true, []any{}, 400, msgBrandShape},
		{"defaultLevel thiếu", adminA, "u1", nil, []any{}, 400, msgBrandShape},
		{"brands không phải mảng", adminA, "u1", "view", "Uten", 400, msgBrandShape},
		{"phần tử không phải object", adminA, "u1", "view", []any{"Uten"}, 400, msgBrandShape},
		{"thiếu name", adminA, "u1", "view", brandList(omap.Of("level", "view")), 400, msgBrandShape},
		{"name không phải chuỗi", adminA, "u1", "view", brandList(omap.Of("name", 1.0, "level", "view")), 400, msgBrandShape},
		{"level lạ", adminA, "u1", "view", brandList(lv("Uten", "all")), 400, msgBrandShape},
		{"đích admin", adminA, "a1", "view", []any{}, 400, msgBrandAdmin},
		{"đích super", superA, "s1", "view", []any{}, 400, msgBrandAdmin},
		{"subadmin đặt cho admin", subA, "a1", "view", []any{}, 400, msgBrandAdmin},
		{"nhân viên", staffA, "u2", "price", []any{}, 403, msgOnlyAdmins},
		{"admin công ty khác (cách ly A / B)", other, "u1", "price", nil, 403, msgOtherCompany},
		{"subadmin cho chính mình", subA, "m1", "price", nil, 403, msgSubTarget},
		{"không có tài khoản", adminA, "zz", "price", nil, 404, msgNoUser},
	}
	before := js(t, f.scope)
	for _, c := range cases {
		_, err := s.SetBrandAccess(ctx, c.a, c.id, c.def, c.brands)
		if status(err) != c.st || !strings.HasPrefix(err.Error(), c.msg) {
			t.Errorf("%s: %v, muốn %d %q", c.name, err, c.st, c.msg)
		}
	}
	many := make([]any, brandMax+1)
	for i := range many {
		many[i] = lv("TH "+strconv.Itoa(i), "price")
	}
	if _, err := s.SetBrandAccess(ctx, adminA, "u1", "view", many); status(err) != 400 || err.Error() != msgBrandTooMany {
		t.Errorf("quá nhiều: %v", err)
	}
	if js(t, f.scope) != before {
		t.Error("bị từ chối mà vẫn ghi")
	}
	// GET: nhân viên / công ty khác bị từ chối
	if _, err := s.BrandAccess(ctx, staffA, "u1"); status(err) != 403 {
		t.Errorf("nhân viên GET: %v", err)
	}
	if _, err := s.BrandAccess(ctx, other, "u1"); status(err) != 403 {
		t.Errorf("công ty khác GET: %v", err)
	}
	// admin công ty B đặt cho nhân viên công ty B: chỉ ghi dòng của B, thương hiệu để chọn là của B
	r, err = s.SetBrandAccess(ctx, other, "x1", "price", brandList(lv("Uten", "hidden")))
	if err != nil || js(t, r.Val("options")) != `["","Thương hiệu công ty 2"]` || f.scope["c2|x1"] == nil || js(t, f.scope["c1|u1"]) != js(t, omap.Of(
		"muc_mac_dinh", "view", "muc_thuong_hieu", omap.Of("", "price", "An Phát", "hidden", "uten", "hidden"))) {
		t.Errorf("công ty B: %v %v", r, err)
	}
}

// Subadmin còn bị giới hạn: không cấp mức cao hơn mức của mình (mặc định, từng thương hiệu); mức đích đang có thì giữ được.
func TestSetBrandAccessSubAdmin(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.set("c1", "m1", "view", "Uten", "price", "", "price", "Jotun", "hidden")
	f.set("c1", "u1", "hidden", "Toto", "price")
	s := brandSvc(f)
	ctx := context.Background()
	ok := func(name, def string, list []any, want string) {
		t.Helper()
		r, err := s.SetBrandAccess(ctx, subA, "u1", def, list)
		if err != nil || js(t, r.Val("brands")) != want {
			t.Errorf("%s: %v %v", name, r, err)
		}
	}
	bad := func(name, def string, list []any, msg string) {
		t.Helper()
		_, err := s.SetBrandAccess(ctx, subA, "u1", def, list)
		if status(err) != 403 || err.Error() != msg {
			t.Errorf("%s: %v, muốn 403 %q", name, err, msg)
		}
	}
	ok("trong phạm vi + giữ cái đích đang có", "hidden", brandList(lv("UTEN", "price"), lv("Toto", "price"), lv("", "view")),
		`[{"name":"","level":"view"},{"name":"Toto","level":"price"},{"name":"UTEN","level":"price"}]`)
	bad("thương hiệu vượt mức", "hidden", brandList(lv("An Phát", "price")), msgBrandExceed+"An Phát (Thấy, có giá)")
	bad("mặc định vượt mức", "price", nil, msgBrandExceed+brandDefaultLabel+" (Thấy, có giá)")
	bad("mặc định view làm Jotun (Ẩn ở subadmin) thành Thấy", "view", nil, msgBrandExceed+"Jotun (Thấy, không giá)")
	ok("mặc định view, giữ Jotun Ẩn", "view", brandList(lv("Jotun", "hidden")), `[{"name":"Jotun","level":"hidden"}]`)
	ok("bỏ bớt", "hidden", brandList(lv("uten", "view")), `[{"name":"uten","level":"view"}]`)
	bad("mở lại Toto (đã bỏ, vượt mức)", "hidden", brandList(lv("Toto", "price")), msgBrandExceed+"Toto (Thấy, có giá)")
	f.set("c1", "m1", "view", "Uten", "price")
	bad("Chưa ghi thương hiệu vượt mức", "hidden", brandList(lv("", "price")), msgBrandExceed+brandEmptyLabel+" (Thấy, có giá)")
	// đích đang mặc định price (admin đặt): subadmin giữ được price
	f.set("c1", "u1", "price")
	ok("giữ mặc định price của đích", "price", nil, `[]`)
	// đích price nhưng Toto Ẩn: subadmin (mặc định view) không đưa Toto lên price bằng cách bỏ mục riêng
	f.set("c1", "u1", "price", "Toto", "hidden")
	bad("bỏ mục Ẩn của đích", "price", nil, msgBrandExceed+"Toto (Thấy, có giá)")
	// subadmin mặc định price có mục Ẩn: vẫn bị trần ở thương hiệu đó
	f.set("c1", "m1", "price", "Jotun", "hidden")
	f.set("c1", "u1", "view")
	bad("subadmin price nhưng Jotun Ẩn", "price", nil, msgBrandExceed+"Jotun (Thấy, có giá)")
	ok("subadmin price nhưng Jotun Ẩn: giữ Jotun Ẩn", "price", brandList(lv("Jotun", "hidden")), `[{"name":"Jotun","level":"hidden"}]`)
	// subadmin không giới hạn: cấp gì cũng được
	f.set("c1", "m1", "price")
	ok("subadmin không giới hạn", "price", brandList(lv("An Phát", "hidden")), `[{"name":"An Phát","level":"hidden"}]`)
	// lỗi đọc mức của subadmin: từ chối, không ghi
	f.nLoi = errors.New("hỏng")
	if _, err := s.SetBrandAccess(ctx, subA, "u1", "hidden", nil); err == nil {
		t.Error("lỗi đọc: phải từ chối")
	}
}

// Subadmin còn bị giới hạn: không đặt lại mật khẩu / đăng nhập thay được tài khoản có mức cao hơn của mình.
func TestBrandSubAdminWithin(t *testing.T) {
	f := newBrandFake(subFake())
	f.grant("c1", "u1", g("qs.boc:view"), "s1")
	f.set("c1", "m1", "view", "Uten", "price", "", "price", "Jotun", "hidden")
	s := brandSvc(f)
	ctx := context.Background()
	within := func(name, want string) {
		t.Helper()
		err := s.CheckUserWithin(ctx, subA, "u1")
		if want == "" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			return
		}
		if status(err) != 403 || err.Error() != msgTargetExceed+"Thương hiệu được xem > "+want {
			t.Errorf("%s: %v, muốn 403 %q", name, err, want)
		}
	}
	f.set("c1", "u1", "view", "Jotun", "hidden")
	within("đích bằng mức subadmin", "")
	// đích luôn thấy giá sản phẩm do chính mình tạo: thương hiệu của các sản phẩm đó phải có giá ở subadmin
	f.made["c1|u_u1"] = []string{" UTEN", ""}
	within("đích tự tạo sản phẩm thương hiệu có giá", "")
	f.made["c1|u_u1"] = []string{"Uten", "Toto"}
	within("đích tự tạo sản phẩm thương hiệu không giá", "Toto (sản phẩm do u_u1 tạo)")
	f.made["c2|u_u1"], f.made["c1|u_u1"] = []string{"Kova"}, nil
	within("sản phẩm ở công ty khác không đọc được", "")
	f.shared["c1"], f.made["dz|u_u1"] = "dz", []string{"Kova"}
	within("sản phẩm kho chung do đích tạo", "Kova (sản phẩm do u_u1 tạo)")
	f.made["dz|u_u1"], f.madeErr = nil, errors.New("db hỏng")
	if err := s.CheckUserWithin(ctx, subA, "u1"); err == nil || err.Error() != "db hỏng" {
		t.Errorf("lỗi đọc sản phẩm của đích phải từ chối: %v", err)
	}
	f.madeErr = nil
	delete(f.scope, "c1|u1")
	within("đích chưa có dòng: Jotun = view > Ẩn", "Jotun (Thấy, không giá)")
	f.set("c1", "u1", "hidden", "uten ", "price")
	within("đích thấp hơn", "")
	f.set("c1", "u1", "hidden", "Toto", "price")
	within("đích có thương hiệu vượt mức", "Toto (Thấy, có giá)")
	f.set("c1", "u1", "price", "Jotun", "hidden")
	within("đích mặc định price", brandDefaultLabel+" (Thấy, có giá)")
	f.set("c1", "m1", "price")
	within("subadmin không giới hạn", "")
	for _, a := range []*actor.Actor{adminA, superA} {
		if err := s.CheckUserWithin(ctx, a, "u1"); err != nil {
			t.Errorf("%s: %v", a.R, err)
		}
	}
}

// Subadmin tạo tài khoản: tài khoản mới nhận đúng mặc định + mức riêng của subadmin; subadmin chưa có dòng / người tạo không phải subadmin: không ghi.
func TestInheritBrandScope(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.user("n1", "staff", "", "c1")
	s := brandSvc(f)
	ctx := reqcache.With(context.Background())
	n1 := &actor.Actor{UID: "n1", U: "u_n1", R: "staff", CT: "c1"}
	if err := s.InheritOwnerRules(context.Background(), subA, "n1"); err != nil || f.scope["c1|n1"] != nil {
		t.Errorf("subadmin chưa có dòng: %v %v", err, f.scope["c1|n1"])
	}
	f.set("c1", "m1", "hidden", "Uten", "price", "", "view")
	if ru, _ := s.OwnerRules(ctx, n1, "qs"); ru == nil || ru.(rowHiderT).HidesRow(sp("u_u2", "Jotun")) {
		t.Fatal("n1 chưa có dòng = mặc định view")
	}
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil {
		t.Fatal(err)
	}
	if got := js(t, f.scope["c1|n1"]); got != `{"muc_mac_dinh":"hidden","muc_thuong_hieu":{"":"view","Uten":"price"}}` {
		t.Errorf("chép mức = %s", got)
	}
	if ru, _ := s.OwnerRules(ctx, n1, "qs"); ru == nil || ru.Denied("sanpham", sp("u_u2", "Uten"), "gia_ban_le", "view") ||
		!ru.(rowHiderT).HidesRow(sp("u_u2", "Jotun")) {
		t.Error("n1 sau khi chép: bộ đệm cũ / sai mức")
	}
	ctx = context.Background()
	f.set("c1", "m1", "price")
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil || f.scope["c1|n1"].Val("muc_mac_dinh") != "price" {
		t.Errorf("chép mặc định price: %v %v", err, f.scope["c1|n1"])
	}
	// kèm luật N46: chép cả hai
	f.owner["c1|m1"] = []*omap.Map{muc("u2", omap.Of("dvt", []any{"view"}))}
	delete(f.scope, "c1|n1")
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil || len(f.owner["c1|n1"]) != 1 || f.scope["c1|n1"] == nil {
		t.Errorf("chép N46 + thương hiệu: %v %v %v", err, f.owner["c1|n1"], f.scope["c1|n1"])
	}
	// người tạo không phải subadmin: không chép
	delete(f.scope, "c1|n1")
	for _, a := range []*actor.Actor{adminA, superA, staffA} {
		if err := s.InheritOwnerRules(ctx, a, "n1"); err != nil || f.scope["c1|n1"] != nil {
			t.Errorf("%s: %v", a.R, err)
		}
	}
	// khác công ty: từ chối, không ghi
	if err := s.InheritOwnerRules(ctx, subA, "x1"); status(err) != 403 || f.scope["c2|x1"] != nil {
		t.Errorf("khác công ty: %v", err)
	}
	// lỗi đọc mức: trả lỗi
	f.nLoi = errors.New("hỏng")
	if err := s.InheritOwnerRules(context.Background(), subA, "n1"); err == nil {
		t.Error("lỗi đọc: phải trả lỗi")
	}
}

// Me: supplierAccount khi mặc định Ẩn; brandScope khi còn bị giới hạn; admin / Mod / mặc định price không mục riêng: không có.
func TestBrandMe(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	s := brandSvc(f)
	ctx := context.Background()
	me := func(a *actor.Actor) *omap.Map {
		t.Helper()
		m, err := s.Me(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	if m := me(staffA); m.Has("supplierAccount") || js(t, m.Val("brandScope")) != `{"defaultLevel":"view","brands":{}}` {
		t.Errorf("chưa có dòng: %s", js(t, m))
	}
	f.set("c1", "u1", "hidden", "Uten", "price", "Jotun", "view")
	m := me(staffA)
	if m.Val("supplierAccount") != true || js(t, m.Val("brandScope")) != `{"defaultLevel":"hidden","brands":{"Jotun":"view","Uten":"price"}}` {
		t.Errorf("mặc định Ẩn: %s", js(t, m))
	}
	if keys := m.Keys(); keys[len(keys)-2] != "brandScope" || keys[len(keys)-1] != "companyType" {
		t.Errorf("brandScope phải đứng trước khoá cuối companyType (N67): %v", keys)
	}
	f.set("c1", "u1", "price")
	if m := me(staffA); m.Has("supplierAccount") || m.Has("brandScope") {
		t.Errorf("mặc định price: %s", js(t, m))
	}
	f.set("c1", "u1", "price", "Uten", "hidden")
	if m := me(staffA); m.Has("supplierAccount") || js(t, m.Val("brandScope")) != `{"defaultLevel":"price","brands":{"Uten":"hidden"}}` {
		t.Errorf("mặc định price + Uten Ẩn: %s", js(t, m))
	}
	f.set("c1", "u1", "hidden")
	for _, a := range []*actor.Actor{adminA, superA, {UID: "u1", U: "nv", R: "staff", CT: "c1", Mod: true}} {
		if m := me(a); m.Has("supplierAccount") || m.Has("brandScope") {
			t.Errorf("%s (Mod %v): %s", a.R, a.Mod, js(t, m))
		}
	}
}

// HTTP: route gắn RequireStaffManager, PUT thiếu defaultLevel -> 400, PUT / GET trả {"ok":true,"result":...}; route cũ không còn.
func TestBrandAccessHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.names["c1"] = []string{"Uten"}
	s := brandSvc(f)
	call := func(a *actor.Actor, method, path, body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	if code, _ := call(staffA, "GET", "/api/v1/users/u1/brand-access", ""); code != 403 {
		t.Errorf("nhân viên GET = %d", code)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/brand-access", `{"brands":[]}`); code != 400 || !strings.Contains(out, "Thương hiệu được xem phải có dạng") {
		t.Errorf("thiếu defaultLevel = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/brand-access", `{"defaultLevel":"x"}`); code != 400 {
		t.Errorf("defaultLevel sai dạng = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/brand-access", `{"defaultLevel":"view","brands":[{"name":"Uten","level":1}]}`); code != 400 {
		t.Errorf("level sai dạng = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/a1/brand-access", `{"defaultLevel":"view"}`); code != 400 || !strings.Contains(out, msgBrandAdmin) {
		t.Errorf("đích admin = %d %s", code, out)
	}
	code, out := call(adminA, "PUT", "/api/v1/users/u1/brand-access", `{"defaultLevel":"view","brands":[{"name":"Uten","level":"hidden"},{"name":"","level":"view"}]}`)
	if code != 200 || out != `{"ok":true,"result":{"defaultLevel":"view","brands":[{"name":"Uten","level":"hidden"}],"options":["","Uten"]}}` {
		t.Errorf("PUT = %d %s", code, out)
	}
	if code, out2 := call(adminA, "GET", "/api/v1/users/u1/brand-access", ""); code != 200 || out2 != out {
		t.Errorf("GET = %d %s", code, out2)
	}
	f.set("c1", "m1", "view", "Uten", "price")
	if code, out := call(subA, "PUT", "/api/v1/users/u1/brand-access", `{"defaultLevel":"view","brands":[{"name":"Jotun","level":"price"}]}`); code != 403 || !strings.Contains(out, "Jotun") {
		t.Errorf("subadmin vượt mức = %d %s", code, out)
	}
	for _, m := range []string{"GET", "PUT"} {
		if code, _ := call(adminA, m, "/api/v1/users/u1/supplier-access", `{"all":true}`); code != 404 {
			t.Errorf("route cũ %s supplier-access = %d, muốn 404", m, code)
		}
	}
}

// Công ty dùng kho sản phẩm chung: danh sách để chọn gồm cả thương hiệu của kho chung (Dezon); tên khác dạng Unicode
// (dựng sẵn / tổ hợp) hoặc khác khoảng trắng giữa là cùng một thương hiệu.
func TestBrandOptionsSharedCatalog(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.names["c1"] = []string{"Uten", "Cty  A"}
	f.names["dz"] = []string{"Toto VN", "uten "}
	s := brandSvc(f)
	ctx := context.Background()
	if g, _ := s.BrandAccess(ctx, adminA, "u1"); js(t, g.Val("options")) != `["","Cty  A","Uten"]` {
		t.Errorf("không dùng kho chung: %s", js(t, g.Val("options")))
	}
	f.shared["c1"] = "dz"
	if g, _ := s.BrandAccess(ctx, adminA, "u1"); js(t, g.Val("options")) != `["","Cty  A","Toto VN","Uten"]` {
		t.Errorf("dùng kho chung: %s", js(t, g.Val("options")))
	}

	nfc, nfd := "V\u0129nh Ph\u00e1t", "Vi\u0303nh Pha\u0301t"
	if nfc == nfd || nccNorm(nfc) != nccNorm(nfd) || nccNorm(" Cty   A ") != nccNorm("cty a") {
		t.Error("nccNorm phải gộp dạng Unicode và khoảng trắng giữa")
	}
	f.set("c1", "u1", "hidden", nfc, "price", "Cty A", "view")
	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil || ru.Denied("sanpham", sp("u_u2", nfd), "gia_ban_le", "view") ||
		!ru.Denied("sanpham", sp("u_u2", "CTY   a"), "gia_ban_le", "view") || ru.(rowHiderT).HidesRow(sp("u_u2", "CTY   a")) ||
		!ru.(rowHiderT).HidesRow(sp("u_u2", "Cty B")) {
		t.Errorf("so tên theo dạng chuẩn: %v %v", ru, err)
	}
}

// Username còn là người tạo sản phẩm (tài khoản cũ đã xoá) -> CreatorNameInUse true; không có kho -> false.
func TestCreatorNameInUse(t *testing.T) {
	f := newBrandFake(newOwnerFake().fakeRepo)
	f.made["dz|nam"] = []string{"Uten"}
	s := brandSvc(f)
	ctx := context.Background()
	if used, err := s.CreatorNameInUse(ctx, "NAM"); !used || err != nil {
		t.Errorf("nam: %v %v", used, err)
	}
	if used, err := s.CreatorNameInUse(ctx, "lan"); used || err != nil {
		t.Errorf("lan: %v %v", used, err)
	}
	f.madeErr = errors.New("db hỏng")
	if _, err := s.CreatorNameInUse(ctx, "lan"); err == nil {
		t.Error("lỗi đọc phải trả lỗi")
	}
	if used, err := (&Service{}).CreatorNameInUse(ctx, "nam"); used || err != nil {
		t.Errorf("không có kho: %v %v", used, err)
	}
}

// Kho không cài BrandRepository (kho giả của module khác): không giới hạn theo thương hiệu, PUT báo thiếu migration.
func TestBrandNoRepo(t *testing.T) {
	s := New(Deps{Repo: newOwnerFake().fakeRepo})
	ctx := context.Background()
	if ru, err := s.OwnerRules(ctx, staffA, "qs"); ru != nil || err != nil {
		t.Errorf("không có kho: %v %v", ru, err)
	}
	if g, err := s.BrandAccess(ctx, adminA, "u1"); err != nil || js(t, g) != `{"defaultLevel":"price","brands":[],"options":[""]}` {
		t.Errorf("GET không có kho: %v %v", g, err)
	}
	if _, err := s.SetBrandAccess(ctx, adminA, "u1", "view", nil); err == nil || !strings.HasPrefix(err.Error(), msgBrandMig) {
		t.Errorf("PUT không có kho: %v", err)
	}
}
