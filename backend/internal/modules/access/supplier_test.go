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

// nccFake: kho giả có thêm bảng quyen_ncc ("<công ty>|<tài khoản>" -> {tat_ca_ncc, ds_ncc}) và nhà cung cấp của sản phẩm.
type nccFake struct {
	*ownerFake
	scope   map[string]*omap.Map
	names   map[string][]string
	shared  map[string]string   // công ty -> công ty Dezon (được dùng kho chung)
	made    map[string][]string // "<công ty>|<username chữ thường>" -> nhà cung cấp của sản phẩm do username tạo
	madeErr error
	nReads  int
	nLoi    error
}

func newNccFake(base *fakeRepo) *nccFake {
	return &nccFake{ownerFake: &ownerFake{fakeRepo: base, owner: map[string][]*omap.Map{}}, scope: map[string]*omap.Map{},
		names: map[string][]string{}, shared: map[string]string{}, made: map[string][]string{}}
}

func (f *nccFake) SharedCatalogCompany(_ context.Context, ct string) (string, error) {
	return f.shared[ct], nil
}

func (f *nccFake) CreatorSuppliers(_ context.Context, cts []string, username string) ([]string, error) {
	if f.madeErr != nil {
		return nil, f.madeErr
	}
	var out []string
	for _, ct := range cts {
		out = append(out, f.made[ct+"|"+strings.ToLower(username)]...)
	}
	return out, nil
}

func (f *nccFake) CreatorNameInUse(_ context.Context, username string) (bool, error) {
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

func (f *nccFake) SupplierScope(_ context.Context, ct, uid string) (*omap.Map, error) {
	f.nReads++
	if f.nLoi != nil {
		return nil, f.nLoi
	}
	return f.scope[ct+"|"+uid], nil
}

func (f *nccFake) SaveSupplierScope(_ context.Context, ct, uid string, all, seller bool, list []string, by, at string) error {
	if f.nLoi != nil {
		return f.nLoi
	}
	f.scope[ct+"|"+uid] = omap.Of("tat_ca_ncc", all, "ds_ncc", strsOut(list), "tai_khoan_ncc", seller)
	return nil
}

func (f *nccFake) SupplierNames(_ context.Context, ct string) ([]string, error) {
	return f.names[ct], nil
}

// open: dòng phạm vi đã lưu.
func (f *nccFake) open(ct, uid string, all bool, list ...string) {
	f.scope[ct+"|"+uid] = omap.Of("tat_ca_ncc", all, "ds_ncc", strsOut(list))
}

func nccSvc(f *nccFake) *Service {
	s := New(Deps{Repo: f})
	s.now = func() string { return "2026-12-06T00:00:00.000Z" }
	return s
}

func sp(user, ncc string) string { return contracts.OwnerKey(user, ncc) }

func TestNccRulesDeniedHas(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	s := nccSvc(f)
	ctx := context.Background()
	// chưa có dòng = chưa mở nhà cung cấp nào: OwnerRules không còn nil
	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil {
		t.Fatalf("nhân viên chưa mở NCC: %v %v", ru, err)
	}
	checks := []struct {
		name, key, tab, item, action string
		want                         bool
	}{
		{"giá bán lẻ", sp("u_u2", "Dulux"), "sanpham", "gia_ban_le", "view", true},
		{"giá bán lẻ, action rỗng", sp("u_u2", "Dulux"), "sanpham", "gia_ban_le", "", true},
		{"giá bán lẻ sửa", sp("u_u2", "Dulux"), "sanpham", "gia_ban_le", "edit", true},
		{"%CK", sp("u_u2", "Dulux"), "sanpham", "ck_dai_ly_pct", "view", true},
		{"giá đại lý", sp("u_u2", "Dulux"), "sanpham", "giaDaiLy", "view", true},
		{"giá bộ nguồn", sp("u_u2", "Dulux"), "sanpham", "gia_ban_bo_nguon", "view", true},
		{"NCC sửa", sp("u_u2", "Dulux"), "sanpham", "nha_cung_cap", "edit", true},
		{"NCC xem", sp("u_u2", "Dulux"), "sanpham", "nha_cung_cap", "view", false},
		{"mã SP", sp("u_u2", "Dulux"), "sanpham", "ma_sp", "edit", false},
		{"chưa ghi NCC", sp("u_u2", ""), "sanpham", "gia_ban_le", "view", true},
		{"không rõ người tạo", sp("", "Dulux"), "sanpham", "gia_ban_le", "view", true},
		{"sản phẩm của chính mình", sp("NV", "Dulux"), "sanpham", "gia_ban_le", "view", false},
		{"NCC của sản phẩm mình", sp("nv", "Dulux"), "sanpham", "nha_cung_cap", "edit", false},
		{"không phải sản phẩm", "u_u2", "sanpham", "gia_ban_le", "view", false},
		{"tab khác", sp("u_u2", "Dulux"), "boc", "gia_ban_le", "view", false},
	}
	for _, c := range checks {
		if got := ru.Denied(c.tab, c.key, c.item, c.action); got != c.want {
			t.Errorf("%s: Denied = %v", c.name, got)
		}
	}
	if !ru.Has(sp("u_u2", "Dulux")) || ru.Has("u_u2") || ru.Has(sp("nv", "Dulux")) {
		t.Error("Has sai")
	}

	// mở "Dulux" (khác hoa thường, khoảng trắng) và "Chưa ghi NCC"
	f.open("c1", "u1", false, " dulux ", "")
	ru, _ = s.OwnerRules(ctx, staffA, "qs")
	if ru == nil || ru.Denied("sanpham", sp("u_u2", "  DULUX"), "gia_ban_le", "view") || ru.Denied("sanpham", sp("u_u2", " "), "giaDaiLy", "view") ||
		!ru.Denied("sanpham", sp("u_u2", "Jotun"), "gia_ban_le", "view") || ru.Has(sp("u_u2", "Dulux")) {
		t.Errorf("mở Dulux + chưa ghi NCC: %v", ru)
	}
	// Tất cả NCC, không có luật N46 -> nil
	f.open("c1", "u1", true)
	if ru, err := s.OwnerRules(ctx, staffA, "qs"); ru != nil || err != nil {
		t.Errorf("Tất cả NCC: %v %v", ru, err)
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
		t.Errorf("admin / super / module khác không đọc phạm vi NCC: %d", f.nReads)
	}
	// subadmin cũng bị giới hạn
	if ru, _ := s.OwnerRules(ctx, subA, "qs"); ru == nil || !ru.Denied("sanpham", sp("u_u2", "Dulux"), "gia_ban_le", "view") {
		t.Error("subadmin chưa mở NCC phải bị ẩn giá")
	}
}

// Luật N46 (theo người tạo) và luật NCC cộng dồn; luật N46 khớp phần username của khoá sản phẩm.
func TestNccWithOwnerRules(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.owner["c1|u1"] = []*omap.Map{muc("u2", omap.Of("ma_sp", []any{"edit"}, "dvt", []any{"view"}))}
	f.open("c1", "u1", true)
	s := nccSvc(f)
	ctx := context.Background()
	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil {
		t.Fatalf("%v %v", ru, err)
	}
	k := sp("U_U2", "Dulux")
	if !ru.Denied("sanpham", k, "ma_sp", "edit") || !ru.Denied("sanpham", k, "dvt", "view") || ru.Denied("sanpham", k, "gia_ban_le", "view") ||
		!ru.Has(k) || !ru.Has("u_u2") || ru.Has(sp("u_m1", "Dulux")) {
		t.Error("N46 + Tất cả NCC sai")
	}
	f.open("c1", "u1", false, "Jotun")
	ru, _ = s.OwnerRules(ctx, staffA, "qs")
	if !ru.Denied("sanpham", k, "dvt", "view") || !ru.Denied("sanpham", k, "gia_ban_le", "view") || ru.Denied("sanpham", sp("u_u2", "Jotun"), "gia_ban_le", "view") ||
		!ru.Denied("sanpham", sp("u_m1", "Dulux"), "giaDaiLy", "view") || ru.Denied("sanpham", sp("u_m1", "Dulux"), "dvt", "view") {
		t.Error("N46 + NCC giới hạn sai")
	}
}

func TestNccCachedAndErrors(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.open("c1", "u1", false, "Dulux")
	s := nccSvc(f)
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
	if _, err := s.SetSupplierAccess(ctx, adminA, "u1", true, nil, nil); err != nil {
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
	// chưa migrate 0079: báo đúng nguyên nhân cả đường đọc lẫn ghi
	f.nLoi = &database.Error{Msg: `relation "access_supplier_scopes" does not exist`, Code: "42P01", Status: 500}
	if _, err := s.OwnerRules(context.Background(), staffA, "qs"); err == nil || !strings.HasPrefix(err.Error(), msgNccMig) {
		t.Errorf("chưa migrate (đọc): %v", err)
	}
	if _, err := s.SetSupplierAccess(context.Background(), adminA, "u1", false, []any{}, nil); err == nil || !strings.HasPrefix(err.Error(), msgNccMig) {
		t.Errorf("chưa migrate (ghi): %v", err)
	}
}

func TestSetSupplierAccess(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.names["c1"] = []string{"Dulux", " dulux", "", "An Phát", "Jotun ", "Dulux"}
	f.names["c2"] = []string{"NCC công ty 2"}
	s := nccSvc(f)
	ctx := context.Background()
	r, err := s.SetSupplierAccess(ctx, adminA, "u1", false, []any{" Dulux", "dulux", "", "Jotun"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"all":false,"suppliers":["","Dulux","Jotun"],"options":["","An Phát","Dulux","Jotun"],"supplierAccount":false}`
	if got := js(t, r); got != want {
		t.Errorf("PUT = %s", got)
	}
	if g, err := s.SupplierAccess(ctx, adminA, "u1"); err != nil || js(t, g) != want {
		t.Errorf("GET = %v %v", g, err)
	}
	// chưa có dòng: all false, suppliers rỗng; admin công ty: all true
	if g, _ := s.SupplierAccess(ctx, adminA, "u2"); js(t, g) != `{"all":false,"suppliers":[],"options":["","An Phát","Dulux","Jotun"],"supplierAccount":false}` {
		t.Errorf("GET chưa có dòng = %s", js(t, g))
	}
	if g, _ := s.SupplierAccess(ctx, superA, "a1"); js(t, g) != `{"all":true,"suppliers":[],"options":["","An Phát","Dulux","Jotun"],"supplierAccount":false}` {
		t.Errorf("GET admin = %s", js(t, g))
	}
	// suppliers null = []
	if r, err := s.SetSupplierAccess(ctx, superA, "u2", true, nil, nil); err != nil || js(t, r.Val("suppliers")) != `[]` || r.Val("all") != true {
		t.Errorf("suppliers null: %v %v", r, err)
	}

	cases := []struct {
		name      string
		a         *actor.Actor
		id        string
		all, list any
		st        int
		msg       string
	}{
		{"all không phải bool", adminA, "u1", "true", []any{}, 400, msgNccShape},
		{"all thiếu", adminA, "u1", nil, []any{}, 400, msgNccShape},
		{"suppliers không phải mảng", adminA, "u1", false, "Dulux", 400, msgNccShape},
		{"phần tử không phải chuỗi", adminA, "u1", false, []any{"Dulux", 1.0}, 400, msgNccShape},
		{"đích admin", adminA, "a1", false, []any{}, 400, msgNccAdmin},
		{"đích super", superA, "s1", false, []any{}, 400, msgNccAdmin},
		{"subadmin đặt cho admin", subA, "a1", false, []any{}, 400, msgNccAdmin},
		{"nhân viên", staffA, "u2", true, []any{}, 403, msgOnlyAdmins},
		{"admin công ty khác", &actor.Actor{UID: "a2", U: "ad2", R: "admin", CT: "c2"}, "u1", true, nil, 403, msgOtherCompany},
		{"subadmin cho chính mình", subA, "m1", true, nil, 403, msgSubTarget},
		{"không có tài khoản", adminA, "zz", true, nil, 404, msgNoUser},
	}
	before := js(t, f.scope)
	for _, c := range cases {
		_, err := s.SetSupplierAccess(ctx, c.a, c.id, c.all, c.list, nil)
		if status(err) != c.st || !strings.HasPrefix(err.Error(), c.msg) {
			t.Errorf("%s: %v, muốn %d %q", c.name, err, c.st, c.msg)
		}
	}
	many := make([]any, nccMax+1)
	for i := range many {
		many[i] = "NCC " + strconv.Itoa(i)
	}
	if _, err := s.SetSupplierAccess(ctx, adminA, "u1", false, many, nil); status(err) != 400 {
		t.Errorf("quá nhiều: %v", err)
	}
	if js(t, f.scope) != before {
		t.Error("bị từ chối mà vẫn ghi")
	}
	// GET: nhân viên / công ty khác bị từ chối
	if _, err := s.SupplierAccess(ctx, staffA, "u1"); status(err) != 403 {
		t.Errorf("nhân viên GET: %v", err)
	}
	if _, err := s.SupplierAccess(ctx, &actor.Actor{UID: "a2", U: "ad2", R: "admin", CT: "c2"}, "u1"); status(err) != 403 {
		t.Errorf("công ty khác GET: %v", err)
	}
}

// Subadmin chỉ mở được nhà cung cấp trong phạm vi của mình; cái đích đang có thì giữ được; "Tất cả" chỉ khi chính mình "Tất cả".
func TestSetSupplierAccessSubAdmin(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.open("c1", "m1", false, "Dulux", "")
	f.open("c1", "u1", false, "Jotun")
	s := nccSvc(f)
	ctx := context.Background()
	ok := func(name string, all bool, list []any, want string) {
		t.Helper()
		r, err := s.SetSupplierAccess(ctx, subA, "u1", all, list, nil)
		if err != nil || js(t, r.Val("suppliers")) != want {
			t.Errorf("%s: %v %v", name, r, err)
		}
	}
	bad := func(name string, all bool, list []any, msg string) {
		t.Helper()
		_, err := s.SetSupplierAccess(ctx, subA, "u1", all, list, nil)
		if status(err) != 403 || err.Error() != msg {
			t.Errorf("%s: %v, muốn 403 %q", name, err, msg)
		}
	}
	ok("trong phạm vi + giữ cái đích đang có", false, []any{"DULUX", "Jotun", ""}, `["","DULUX","Jotun"]`)
	bad("NCC ngoài phạm vi", false, []any{"Dulux", "An Phát"}, msgNccExceed+"An Phát")
	bad("bật Tất cả", true, nil, msgNccAllExceed)
	ok("bỏ bớt", false, []any{"dulux"}, `["dulux"]`)
	bad("mở lại cái đã bỏ (ngoài phạm vi)", false, []any{"Jotun"}, msgNccExceed+"Jotun")
	f.open("c1", "m1", false, "Dulux")
	bad("Chưa ghi NCC ngoài phạm vi", false, []any{""}, msgNccExceed+nccEmptyLabel)
	// đích đang Tất cả (admin đặt): subadmin giữ được Tất cả
	f.open("c1", "u1", true)
	ok("giữ Tất cả của đích", true, nil, `[]`)
	// subadmin Tất cả: mở gì cũng được
	f.open("c1", "m1", true)
	f.open("c1", "u1", false)
	ok("subadmin Tất cả", false, []any{"An Phát", ""}, `["","An Phát"]`)
	ok("subadmin Tất cả bật Tất cả", true, nil, `[]`)
	// lỗi đọc phạm vi của subadmin: từ chối, không ghi
	f.nLoi = errors.New("hỏng")
	if _, err := s.SetSupplierAccess(ctx, subA, "u1", false, nil, nil); err == nil {
		t.Error("lỗi đọc: phải từ chối")
	}
}

// Subadmin chưa được xem giá mọi NCC: không đặt lại mật khẩu / đăng nhập thay được tài khoản xem được NCC ngoài phạm vi.
func TestNccSubAdminWithin(t *testing.T) {
	f := newNccFake(subFake())
	f.grant("c1", "u1", g("qs.boc:view"), "s1")
	f.open("c1", "m1", false, "Dulux", "")
	s := nccSvc(f)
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
		if status(err) != 403 || err.Error() != msgTargetExceed+"Giá theo nhà cung cấp > "+want {
			t.Errorf("%s: %v, muốn 403 %q", name, err, want)
		}
	}
	within("đích chưa mở NCC nào", "")
	// đích luôn thấy giá sản phẩm do chính mình tạo: NCC của các sản phẩm đó cũng phải trong phạm vi subadmin
	f.made["c1|u_u1"] = []string{" DULUX", ""}
	within("đích tự tạo sản phẩm NCC trong phạm vi", "")
	f.made["c1|u_u1"] = []string{"Dulux", "Jotun"}
	within("đích tự tạo sản phẩm NCC ngoài phạm vi", "Jotun (sản phẩm do u_u1 tạo)")
	f.made["c2|u_u1"], f.made["c1|u_u1"] = []string{"Kova"}, nil
	within("sản phẩm ở công ty khác không đọc được", "")
	f.shared["c1"], f.made["dz|u_u1"] = "dz", []string{"Toto"}
	within("sản phẩm kho chung do đích tạo", "Toto (sản phẩm do u_u1 tạo)")
	f.made["dz|u_u1"], f.madeErr = nil, errors.New("db hỏng")
	if err := s.CheckUserWithin(ctx, subA, "u1"); err == nil || err.Error() != "db hỏng" {
		t.Errorf("lỗi đọc sản phẩm của đích phải từ chối: %v", err)
	}
	f.madeErr = nil
	f.open("c1", "u1", false, "dulux ")
	within("đích trong phạm vi", "")
	f.open("c1", "u1", false, "Dulux", "Jotun")
	within("đích có NCC ngoài phạm vi", "Jotun")
	f.open("c1", "u1", true)
	within("đích Tất cả", nccAllLabel)
	f.open("c1", "m1", true)
	within("subadmin Tất cả", "")
	for _, a := range []*actor.Actor{adminA, superA} {
		if err := s.CheckUserWithin(ctx, a, "u1"); err != nil {
			t.Errorf("%s: %v", a.R, err)
		}
	}
}

// Subadmin tạo tài khoản: tài khoản mới nhận đúng phạm vi NCC của subadmin; subadmin chưa có dòng / người tạo không phải subadmin: không ghi.
func TestInheritSupplierScope(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.user("n1", "staff", "", "c1")
	s := nccSvc(f)
	ctx := reqcache.With(context.Background())
	n1 := &actor.Actor{UID: "n1", U: "u_n1", R: "staff", CT: "c1"}
	if err := s.InheritOwnerRules(context.Background(), subA, "n1"); err != nil || f.scope["c1|n1"] != nil {
		t.Errorf("subadmin chưa có dòng: %v %v", err, f.scope["c1|n1"])
	}
	f.open("c1", "m1", false, "Dulux", "")
	if ru, _ := s.OwnerRules(ctx, n1, "qs"); ru == nil || !ru.Denied("sanpham", sp("u_u2", "Dulux"), "gia_ban_le", "view") {
		t.Fatal("n1 chưa mở NCC")
	}
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil {
		t.Fatal(err)
	}
	if got := js(t, f.scope["c1|n1"]); got != `{"tat_ca_ncc":false,"ds_ncc":["","Dulux"],"tai_khoan_ncc":false}` {
		t.Errorf("chép phạm vi = %s", got)
	}
	if ru, _ := s.OwnerRules(ctx, n1, "qs"); ru == nil || ru.Denied("sanpham", sp("u_u2", "Dulux"), "gia_ban_le", "view") ||
		!ru.Denied("sanpham", sp("u_u2", "Jotun"), "gia_ban_le", "view") {
		t.Error("n1 sau khi chép: bộ đệm cũ / sai phạm vi")
	}
	ctx = context.Background()
	f.open("c1", "m1", true)
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil || f.scope["c1|n1"].Val("tat_ca_ncc") != true {
		t.Errorf("chép Tất cả: %v %v", err, f.scope["c1|n1"])
	}
	// kèm luật N46: chép cả hai
	f.owner["c1|m1"] = []*omap.Map{muc("u2", omap.Of("dvt", []any{"view"}))}
	delete(f.scope, "c1|n1")
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil || len(f.owner["c1|n1"]) != 1 || f.scope["c1|n1"] == nil {
		t.Errorf("chép N46 + NCC: %v %v %v", err, f.owner["c1|n1"], f.scope["c1|n1"])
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
	// lỗi đọc phạm vi: trả lỗi
	f.nLoi = errors.New("hỏng")
	if err := s.InheritOwnerRules(context.Background(), subA, "n1"); err == nil {
		t.Error("lỗi đọc: phải trả lỗi")
	}
}

// HTTP: route gắn RequireStaffManager, PUT thiếu all -> 400, PUT / GET trả {"ok":true,"result":...}.
func TestSupplierAccessHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newNccFake(newOwnerFake().fakeRepo)
	f.names["c1"] = []string{"Dulux"}
	s := nccSvc(f)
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
	if code, _ := call(staffA, "GET", "/api/v1/users/u1/supplier-access", ""); code != 403 {
		t.Errorf("nhân viên GET = %d", code)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/supplier-access", `{"suppliers":[]}`); code != 400 || !strings.Contains(out, "Giá theo nhà cung cấp phải có dạng") {
		t.Errorf("thiếu all = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/supplier-access", `{"all":"x"}`); code != 400 {
		t.Errorf("all sai dạng = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/a1/supplier-access", `{"all":false}`); code != 400 || !strings.Contains(out, msgNccAdmin) {
		t.Errorf("đích admin = %d %s", code, out)
	}
	code, out := call(adminA, "PUT", "/api/v1/users/u1/supplier-access", `{"all":false,"suppliers":["Dulux",""]}`)
	if code != 200 || out != `{"ok":true,"result":{"all":false,"suppliers":["","Dulux"],"options":["","Dulux"],"supplierAccount":false}}` {
		t.Errorf("PUT = %d %s", code, out)
	}
	if code, out2 := call(adminA, "GET", "/api/v1/users/u1/supplier-access", ""); code != 200 || out2 != out {
		t.Errorf("GET = %d %s", code, out2)
	}
	f.open("c1", "m1", false, "Dulux")
	if code, out := call(subA, "PUT", "/api/v1/users/u1/supplier-access", `{"all":false,"suppliers":["Jotun"]}`); code != 403 || !strings.Contains(out, "Jotun") {
		t.Errorf("subadmin vượt phạm vi = %d %s", code, out)
	}
}

// Công ty dùng kho sản phẩm chung: danh sách để chọn gồm cả nhà cung cấp của kho chung (Dezon); tên khác dạng Unicode
// (dựng sẵn / tổ hợp) hoặc khác khoảng trắng giữa là cùng một nhà cung cấp.
func TestSupplierOptionsSharedCatalog(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.names["c1"] = []string{"Dulux", "Cty  A"}
	f.names["dz"] = []string{"Toto VN", "dulux "}
	s := nccSvc(f)
	ctx := context.Background()
	if g, _ := s.SupplierAccess(ctx, adminA, "u1"); js(t, g.Val("options")) != `["","Cty  A","Dulux"]` {
		t.Errorf("không dùng kho chung: %s", js(t, g.Val("options")))
	}
	f.shared["c1"] = "dz"
	if g, _ := s.SupplierAccess(ctx, adminA, "u1"); js(t, g.Val("options")) != `["","Cty  A","Dulux","Toto VN"]` {
		t.Errorf("dùng kho chung: %s", js(t, g.Val("options")))
	}

	nfc, nfd := "Vĩnh Phát", "Vĩnh Phát"
	if nfc == nfd || nccNorm(nfc) != nccNorm(nfd) || nccNorm(" Cty   A ") != nccNorm("cty a") {
		t.Error("nccNorm phải gộp dạng Unicode và khoảng trắng giữa")
	}
	f.open("c1", "u1", false, nfc, "Cty A")
	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil || ru.Denied("sanpham", sp("u_u2", nfd), "gia_ban_le", "view") ||
		ru.Denied("sanpham", sp("u_u2", "CTY   a"), "gia_ban_le", "view") || !ru.Denied("sanpham", sp("u_u2", "Cty B"), "gia_ban_le", "view") {
		t.Errorf("mở theo dạng chuẩn: %v %v", ru, err)
	}
}

// Username còn là người tạo sản phẩm (tài khoản cũ đã xoá) -> CreatorNameInUse true; không có kho -> false.
func TestCreatorNameInUse(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	f.made["dz|nam"] = []string{"Dulux"}
	s := nccSvc(f)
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
