package access

import (
	"context"
	"errors"
	"net/http/httptest"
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

// ownerFake: kho giả có thêm bảng phan_quyen_chu ("<công ty>|<người xem>" -> dòng {chu_id, muc_bo}).
type ownerFake struct {
	*fakeRepo
	owner map[string][]*omap.Map
	reads int
	loi   error // lỗi đọc luật
}

func newOwnerFake() *ownerFake {
	f := newFake().company("c1", "").company("c2", "").
		user("s1", "super", "", "").user("a1", "admin", "", "c1").user("u1", "staff", "", "c1").
		user("u2", "staff", "", "c1").user("m1", actor.RoleSubAdmin, "", "c1").user("x1", "staff", "", "c2").
		user("a2", "admin", "", "c2")
	return &ownerFake{fakeRepo: f, owner: map[string][]*omap.Map{}}
}

func (f *ownerFake) OwnerGrants(_ context.Context, ct, viewer string) ([]*omap.Map, error) {
	f.reads++
	if f.loi != nil {
		return nil, f.loi
	}
	return f.owner[ct+"|"+viewer], nil
}
func (f *ownerFake) UsersByIDs(_ context.Context, ids []string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, id := range ids {
		if u := f.users[id]; u != nil {
			out = append(out, omap.Of("id", id, "username", u.Val("username"), "ho_ten", "Tên "+id))
		}
	}
	return out, nil
}
func (f *ownerFake) ReplaceOwnerGrants(_ context.Context, ct, viewer string, rows []*omap.Map, by, at string) error {
	f.owner[ct+"|"+viewer] = rows
	return nil
}

func (f *ownerFake) OwnerGrantsByOwner(_ context.Context, ownerID string) ([]*omap.Map, error) {
	if f.loi != nil {
		return nil, f.loi
	}
	out := []*omap.Map{}
	for k, rows := range f.owner {
		for _, r := range rows {
			if r.Val("chu_id") == ownerID {
				out = append(out, omap.Of("nguoi_xem_id", k[strings.Index(k, "|")+1:], "muc_bo", r.Val("muc_bo")))
			}
		}
	}
	return out, nil
}

func ownerSvc(f *ownerFake) *Service {
	s := New(Deps{Repo: f})
	s.now = func() string { return "2026-12-04T00:00:00.000Z" }
	return s
}

// rule: 1 phần tử rules {ownerId, denied: {"qs": {"sanpham": items}}}.
func rule(owner string, items *omap.Map) *omap.Map {
	return omap.Of("ownerId", owner, "denied", omap.Of("qs", omap.Of("sanpham", items)))
}

func TestOwnerItemsMatchCatalog(t *testing.T) {
	if len(ownerItemsOut) != 19 || len(ownerMask["qs"]) != 19 {
		t.Fatalf("số mục = %d / %d", len(ownerItemsOut), len(ownerMask["qs"]))
	}
	if ownerMask["qs"]["sanpham#thumb"] != actionBit["view"] || ownerMask["qs"]["sanpham#giaDaiLy"] != actionBit["view"] {
		t.Error("thumb / giaDaiLy chỉ có view")
	}
	if ownerMask["qs"]["sanpham#ma_sp"] != actionBit["view"]|actionBit["edit"] {
		t.Error("ma_sp phải có view + edit")
	}
	if ownerMask["qs"]["sanpham#duyet"] != 0 {
		t.Error("duyet không thuộc quyền theo người tạo")
	}
}

func TestParseOwnerDenied(t *testing.T) {
	d, err := parseOwnerDenied(omap.Of("qs", omap.Of("sanpham", omap.Of(
		"ma_sp", []any{"edit"}, "gia_ban_le", []any{"view", "edit"}, "giaDaiLy", []any{"view", "edit"}, "dvt", []any{}))), true)
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, d.out()); got != `{"qs":{"sanpham":{"ma_sp":["edit"],"gia_ban_le":["view"],"giaDaiLy":["view"]}}}` {
		t.Errorf("chuẩn hoá = %s", got)
	}
	bad := []struct {
		v    any
		want string
	}{
		{"x", msgOwnerShape},
		{omap.Of("kd", omap.New()), msgOwnerModule + "kd"},
		{omap.Of("qs", omap.Of("sanpham", omap.Of("duyet", []any{"view"}))), msgOwnerItem},
		{omap.Of("qs", omap.Of("boc", omap.Of("giaNCC", []any{"view"}))), msgOwnerItem},
		{omap.Of("qs", omap.Of("sanpham", omap.Of("ma_sp", []any{"delete"}))), msgOwnerAction},
		{omap.Of("qs", omap.Of("sanpham", omap.Of("thumb", []any{"edit"}))), msgOwnerNoEdit},
		{omap.Of("qs", omap.Of("sanpham", omap.Of("ma_sp", "view"))), msgOwnerShape},
		{omap.Of("qs", omap.Of("sanpham", []any{"ma_sp"})), msgOwnerShape},
	}
	for i, c := range bad {
		_, err := parseOwnerDenied(c.v, true)
		if status(err) != 400 || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("#%d: %v, muốn 400 %q", i, err, c.want)
		}
	}
	// dữ liệu đã lưu: khoá lạ bỏ qua, không lỗi
	d, err = parseOwnerDenied(omap.Of("kd", 1, "qs", omap.Of("sanpham", omap.Of("duyet", []any{"view"}, "dvt", []any{"view", "zz"}))), false)
	if err != nil || js(t, d.out()) != `{"qs":{"sanpham":{"dvt":["view"]}}}` {
		t.Errorf("đọc bản lưu = %v %v", d, err)
	}
}

func TestSetOwnerAccessAndRules(t *testing.T) {
	f := newOwnerFake()
	s := ownerSvc(f)
	ctx := context.Background()
	// u1 (người xem) bị bỏ xem giá bán lẻ + sửa mã SP trên dòng do u2 tạo; chiều ngược lại không có luật
	r, err := s.SetOwnerAccess(ctx, adminA, "u1", []any{
		rule("u2", omap.Of("gia_ban_le", []any{"view"}, "ma_sp", []any{"edit"})),
		rule("m1", omap.New()), // không bỏ mục nào = không có dòng
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"rules":[{"ownerId":"u2","ownerName":"u_u2","fullName":"Tên u2","denied":{"qs":{"sanpham":{"ma_sp":["edit"],"gia_ban_le":["view"]}}}}],` +
		`"items":[{"module":"qs","tab":"sanpham","key":"thumb"},`
	if got := js(t, r); !strings.HasPrefix(got, want) {
		t.Errorf("kết quả = %s", got)
	}
	if rows := f.owner["c1|u1"]; len(rows) != 1 {
		t.Fatalf("dòng lưu = %d", len(rows))
	}

	ru, err := s.OwnerRules(ctx, staffA, "qs")
	if err != nil || ru == nil {
		t.Fatalf("luật u1: %v %v", ru, err)
	}
	checks := []struct {
		owner, item, action string
		want                bool
	}{
		{"u_u2", "gia_ban_le", "view", true},
		{"U_U2", "gia_ban_le", "", true},        // không phân biệt hoa thường, "" = view
		{"u_u2", "ck_dai_ly_pct", "view", true}, // nhóm giá suy ra được: ẩn cả nhóm
		{"u_u2", "giaDaiLy", "view", true},      // như trên
		{"u_u2", "gia_ban_bo_nguon", "view", false},
		{"u_u2", "ma_sp", "view", false},
		{"u_u2", "ma_sp", "edit", true},
		{"u_u2", "dvt", "edit", false},
		{"u_m1", "gia_ban_le", "view", false},
		{"", "gia_ban_le", "view", false},
	}
	for _, c := range checks {
		if got := ru.Denied("sanpham", c.owner, c.item, c.action); got != c.want {
			t.Errorf("Denied(%s, %s, %s) = %v", c.owner, c.item, c.action, got)
		}
	}
	if !ru.Has("u_u2") || ru.Has("u_m1") || ru.Has("") {
		t.Error("Has sai")
	}
	// bất đối xứng: u2 xem dòng do u1 tạo không bị gì
	if ru2, err := s.OwnerRules(ctx, &actor.Actor{UID: "u2", U: "u_u2", R: "staff", CT: "c1"}, "qs"); err != nil || ru2 != nil {
		t.Errorf("u2 không có luật: %v %v", ru2, err)
	}
	// module khác / super -> nil
	if ru3, _ := s.OwnerRules(ctx, staffA, "kd"); ru3 != nil {
		t.Error("module kd không có luật")
	}
	if ru4, _ := s.OwnerRules(ctx, superA, "qs"); ru4 != nil {
		t.Error("super không bao giờ bị giới hạn")
	}
	var _ contracts.OwnerRules = ru
	if got, _ := contracts.OwnerRulesOf(s, ctx, staffA, "qs"); got == nil {
		t.Error("OwnerRulesOf phải thấy luật")
	}

	// GET như PUT trả
	g, err := s.OwnerAccess(ctx, adminA, "u1")
	if err != nil || js(t, g) != js(t, r) {
		t.Errorf("GET = %v %v", g, err)
	}
	// rules [] = xoá hết
	if r, err := s.SetOwnerAccess(ctx, adminA, "u1", []any{}); err != nil || len(r.Val("rules").([]any)) != 0 {
		t.Errorf("xoá hết: %v %v", r, err)
	}
	if ru, _ := s.OwnerRules(ctx, staffA, "qs"); ru != nil {
		t.Error("đã xoá luật")
	}
}

func TestSetOwnerAccessRejects(t *testing.T) {
	f := newOwnerFake()
	s := ownerSvc(f)
	ctx := context.Background()
	gia := omap.Of("gia_ban_le", []any{"view"})
	cases := []struct {
		name  string
		a     *actor.Actor
		id    string
		rules any
		st    int
		msg   string
	}{
		{"chủ khác công ty", adminA, "u1", []any{rule("x1", gia)}, 400, msgOwnerOtherCt},
		{"chủ là người xem", adminA, "u1", []any{rule("u1", gia)}, 400, msgOwnerSelf},
		{"chủ là super", superA, "u1", []any{rule("s1", gia)}, 400, msgOwnerSuper},
		{"chủ không có", adminA, "u1", []any{rule("zz", gia)}, 400, msgOwnerNoUser},
		{"thiếu ownerId", adminA, "u1", []any{omap.Of("denied", omap.New())}, 400, msgOwnerNoID},
		{"chủ lặp", adminA, "u1", []any{rule("u2", gia), rule("u2", omap.New())}, 400, msgOwnerDup},
		{"rules sai dạng", adminA, "u1", omap.New(), 400, msgOwnerShape},
		{"phần tử sai dạng", adminA, "u1", []any{"u2"}, 400, msgOwnerShape},
		{"mục lạ", adminA, "u1", []any{rule("u2", omap.Of("sku", []any{"view"}))}, 400, msgOwnerItem},
		{"nhân viên không quản lý", staffA, "u2", []any{rule("a1", gia)}, 403, msgOnlyAdmins},
		{"admin công ty khác", &actor.Actor{UID: "a2", U: "ad2", R: "admin", CT: "c2"}, "u1", []any{}, 403, msgOtherCompany},
		{"admin đặt cho admin", adminA, "a1", []any{}, 400, msgOwnerAdmin},
		{"super đặt cho admin", superA, "a1", []any{rule("u1", gia)}, 400, msgOwnerAdmin},
		{"subadmin đặt cho admin", subA, "a1", []any{}, 400, msgOwnerAdmin},
		{"người xem super", superA, "s1", []any{}, 400, msgSuperTarget},
		{"subadmin đặt cho chính mình", subA, "m1", []any{}, 403, msgSubTarget},
		{"người xem không có", adminA, "zz", []any{}, 404, msgNoUser},
	}
	for _, c := range cases {
		_, err := s.SetOwnerAccess(ctx, c.a, c.id, c.rules)
		if status(err) != c.st || !strings.HasPrefix(err.Error(), c.msg) {
			t.Errorf("%s: %v, muốn %d %q", c.name, err, c.st, c.msg)
		}
	}
	if len(f.owner) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", f.owner)
	}
	// GET: nhân viên / công ty khác bị từ chối
	if _, err := s.OwnerAccess(ctx, staffA, "u1"); status(err) != 403 {
		t.Errorf("nhân viên GET: %v", err)
	}
	if _, err := s.OwnerAccess(ctx, &actor.Actor{UID: "a2", U: "ad2", R: "admin", CT: "c2"}, "u1"); status(err) != 403 {
		t.Errorf("admin công ty khác GET: %v", err)
	}
	// subadmin đặt cho nhân viên, super đặt cho subadmin: được
	if _, err := s.SetOwnerAccess(ctx, subA, "u1", []any{rule("u2", gia)}); err != nil {
		t.Errorf("subadmin -> nhân viên: %v", err)
	}
	if _, err := s.SetOwnerAccess(ctx, superA, "m1", []any{rule("u2", gia)}); err != nil {
		t.Errorf("super -> subadmin: %v", err)
	}
}

// Luật theo người tạo chỉ áp cho nhân viên và subadmin: admin công ty có dòng luật (lưu từ trước) vẫn không bị giới hạn,
// GET vẫn trả dòng đã lưu; subadmin có luật thì bị giới hạn.
func TestOwnerRulesOnlyStaffSubadmin(t *testing.T) {
	f := newOwnerFake()
	gia := omap.Of("gia_ban_le", []any{"view"})
	f.owner["c1|a1"] = []*omap.Map{muc("u2", gia)}
	f.owner["c1|m1"] = []*omap.Map{muc("u2", gia)}
	s := ownerSvc(f)
	ctx := context.Background()
	if ru, err := s.OwnerRules(ctx, adminA, "qs"); ru != nil || err != nil {
		t.Errorf("admin công ty không bị giới hạn: %v %v", ru, err)
	}
	if ru, _ := contracts.OwnerRulesOf(s, ctx, adminA, "qs"); ru != nil {
		t.Error("OwnerRulesOf admin công ty phải nil")
	}
	if ru, err := s.OwnerRules(ctx, subA, "qs"); err != nil || ru == nil || !ru.Denied("sanpham", "u_u2", "gia_ban_le", "view") {
		t.Errorf("subadmin bị giới hạn: %v %v", ru, err)
	}
	g, err := s.OwnerAccess(ctx, superA, "a1")
	if err != nil || len(g.Val("rules").([]any)) != 1 {
		t.Errorf("GET admin công ty: %v %v", g, err)
	}
}

func TestOwnerRulesCachedPerRequest(t *testing.T) {
	f := newOwnerFake()
	f.owner["c1|u1"] = []*omap.Map{omap.Of("chu_id", "u2", "muc_bo", omap.Of("qs", omap.Of("sanpham", omap.Of("dvt", []any{"view"}))))}
	s := ownerSvc(f)
	ctx := reqcache.With(context.Background())
	for i := 0; i < 4; i++ {
		ru, err := s.OwnerRules(ctx, staffA, "qs")
		if err != nil || ru == nil || !ru.Denied("sanpham", "u_u2", "dvt", "view") {
			t.Fatalf("lần %d: %v %v", i, ru, err)
		}
	}
	if f.reads != 1 {
		t.Errorf("đọc %d lần, muốn 1", f.reads)
	}
	// lưu trong cùng request -> bỏ bộ đệm
	if _, err := s.SetOwnerAccess(ctx, adminA, "u1", []any{}); err != nil {
		t.Fatal(err)
	}
	if ru, _ := s.OwnerRules(ctx, staffA, "qs"); ru != nil {
		t.Error("sau khi lưu: bộ đệm cũ")
	}
	// không có bộ đệm: mỗi lần đọc lại
	f.reads = 0
	for i := 0; i < 3; i++ {
		_, _ = s.OwnerRules(context.Background(), staffA, "qs")
	}
	if f.reads != 3 {
		t.Errorf("không bộ đệm: %d lần", f.reads)
	}
}

// Kho giả của module khác chỉ cài Repository: không có luật, không lỗi.
func TestOwnerRulesWithoutOwnerRepo(t *testing.T) {
	s := newSvc(newFake().company("c1", "").user("u1", "staff", "", "c1"))
	s.owners = nil
	if ru, err := s.OwnerRules(context.Background(), staffA, "qs"); ru != nil || err != nil {
		t.Errorf("%v %v", ru, err)
	}
	if _, err := s.SetOwnerAccess(context.Background(), superA, "u1", []any{}); err == nil {
		t.Error("không có kho: phải báo lỗi")
	}
}

// HTTP: route gắn RequireStaffManager (nhân viên bị chặn), PUT thiếu rules -> 400, PUT / GET trả {"ok":true,"result":...}.
func TestOwnerAccessHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newOwnerFake()
	s := ownerSvc(f)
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
	if code, _ := call(staffA, "GET", "/api/v1/users/u1/owner-access", ""); code != 403 {
		t.Errorf("nhân viên GET = %d", code)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/owner-access", `{}`); code != 400 || !strings.Contains(out, msgOwnerNoRules) {
		t.Errorf("thiếu rules = %d %s", code, out)
	}
	code, out := call(adminA, "PUT", "/api/v1/users/u1/owner-access",
		`{"rules":[{"ownerId":"u2","denied":{"qs":{"sanpham":{"ptDg":["view"]}}}}]}`)
	if code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"rules":[{"ownerId":"u2","ownerName":"u_u2","fullName":"Tên u2",`+
		`"denied":{"qs":{"sanpham":{"ptDg":["view"]}}}}],"items":[`) {
		t.Errorf("PUT = %d %s", code, out)
	}
	if code, out2 := call(adminA, "GET", "/api/v1/users/u1/owner-access", ""); code != 200 || out2 != out {
		t.Errorf("GET = %d %s", code, out2)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/owner-access", `{"rules":[{"ownerId":"x1","denied":{}}]}`); code != 400 ||
		!strings.Contains(out, "cùng công ty") {
		t.Errorf("chủ khác công ty = %d %s", code, out)
	}
}

// muc: dòng luật đã lưu {chu_id, muc_bo: {"qs": {"sanpham": items}}}.
func muc(owner string, items *omap.Map) *omap.Map {
	return omap.Of("chu_id", owner, "muc_bo", omap.Of("qs", omap.Of("sanpham", items)))
}

// Subadmin m1 bị bỏ xem giá bán lẻ + bỏ sửa mã SP trên dòng do b1 tạo: không đặt lại mật khẩu / đăng nhập thay được tài khoản
// không chịu cùng hạn chế, không bỏ bớt được hạn chế đó khi đặt quyền theo người tạo cho nhân viên.
func TestOwnerSubAdminWithin(t *testing.T) {
	f := &ownerFake{fakeRepo: subFake().user("b1", "staff", "", "c1"), owner: map[string][]*omap.Map{}}
	f.grant("c1", "u1", g("qs.boc:view"), "s1")
	f.owner["c1|m1"] = []*omap.Map{muc("b1", omap.Of("gia_ban_le", []any{"view"}, "ma_sp", []any{"edit"}))}
	s := ownerSvc(f)
	ctx := context.Background()
	within := func(name string, want string) {
		t.Helper()
		err := s.CheckUserWithin(ctx, subA, "u1")
		if want == "" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			return
		}
		if status(err) != 403 || !strings.HasPrefix(err.Error(), msgTargetExceed) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, muốn 403 chứa %q", name, err, want)
		}
	}
	within("đích không bị luật nào", "(dữ liệu do u_b1 tạo)")
	f.owner["c1|u1"] = []*omap.Map{muc("b1", omap.Of("gia_ban_le", []any{"view"}))}
	within("đích thiếu bỏ sửa mã SP", "> Sửa (dữ liệu do u_b1 tạo)")
	f.owner["c1|u1"] = []*omap.Map{muc("b1", omap.Of("ma_sp", []any{"edit"}, "dvt", []any{"view"}))}
	within("đích thiếu bỏ xem giá", "> Xem (dữ liệu do u_b1 tạo)")
	f.owner["c1|u1"] = []*omap.Map{muc("b1", omap.Of("gia_ban_le", []any{"view"}, "ma_sp", []any{"edit"}))}
	within("đích chịu đúng hạn chế", "")
	// nhóm giá: bỏ xem giá đại lý = bỏ xem cả giá bán lẻ; bỏ xem mã SP = bỏ cả sửa
	f.owner["c1|u1"] = []*omap.Map{muc("b1", omap.Of("giaDaiLy", []any{"view"}, "ma_sp", []any{"view"}))}
	within("đích chịu hạn chế rộng hơn", "")
	// a cũng bị luật với chủ là chính đích: đăng nhập thay đích sẽ thấy dữ liệu của đích
	f.owner["c1|m1"] = append(f.owner["c1|m1"], muc("u1", omap.Of("dvt", []any{"view"})))
	within("chủ là chính đích", "(dữ liệu do u_u1 tạo)")
	// admin / super không bị so
	for _, a := range []*actor.Actor{adminA, superA} {
		if err := s.CheckUserWithin(ctx, a, "u1"); err != nil {
			t.Errorf("%s: %v", a.R, err)
		}
	}

	// SetOwnerAccess của subadmin: máy chủ tự gộp mọi hạn chế của m1 vào luật lưu (trừ luật với chủ là chính đích), không báo lỗi
	m1b1 := `{"chu_id":"b1","muc_bo":{"qs":{"sanpham":{"ma_sp":["edit"],"gia_ban_le":["view"]}}}}`
	set := func(name string, rules []any, want string) {
		t.Helper()
		f.owner["c1|u1"] = nil
		if _, err := s.SetOwnerAccess(ctx, subA, "u1", rules); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if got := js(t, f.owner["c1|u1"]); got != want {
			t.Errorf("%s: lưu %s, muốn %s", name, got, want)
		}
	}
	set("xoá hết", []any{}, "["+m1b1+"]")
	set("bỏ bớt bỏ xem giá", []any{rule("b1", omap.Of("ma_sp", []any{"edit"}))}, "["+m1b1+"]")
	set("giữ đủ", []any{rule("b1", omap.Of("gia_ban_le", []any{"view"}, "ma_sp", []any{"edit"}))}, "["+m1b1+"]")
	set("chủ khác + gộp", []any{rule("u2", omap.Of("dvt", []any{"view"}))},
		`[{"chu_id":"u2","muc_bo":{"qs":{"sanpham":{"dvt":["view"]}}}},`+m1b1+"]")
	set("rộng hơn", []any{rule("b1", omap.Of("ck_dai_ly_pct", []any{"view"}, "ma_sp", []any{"view"}, "dvt", []any{"view"}))},
		`[{"chu_id":"b1","muc_bo":{"qs":{"sanpham":{"ma_sp":["view"],"gia_ban_le":["view"],"ck_dai_ly_pct":["view"],"dvt":["view"]}}}}]`)
	// sau khi gộp: đích chịu đủ hạn chế của m1 (bỏ luật chủ là chính đích) -> m1 quản lý được đích
	f.owner["c1|m1"] = f.owner["c1|m1"][:1]
	set("xoá hết (lần 2)", []any{}, "["+m1b1+"]")
	within("sau khi gộp", "")
	// admin công ty: không gộp gì
	if _, err := s.SetOwnerAccess(ctx, adminA, "u1", []any{}); err != nil || len(f.owner["c1|u1"]) != 0 {
		t.Errorf("admin xoá hết: %v %v", err, f.owner["c1|u1"])
	}
	// lỗi đọc luật: từ chối, không ghi
	f.loi = errors.New("đọc luật lỗi")
	f.owner["c1|u1"] = nil
	if _, err := s.SetOwnerAccess(ctx, subA, "u1", []any{}); err == nil || f.owner["c1|u1"] != nil {
		t.Errorf("lỗi đọc luật khi lưu: %v", err)
	}
	if err := s.CheckUserWithin(ctx, subA, "u1"); err == nil {
		t.Error("lỗi đọc luật khi kiểm đích: phải báo lỗi")
	}
}

// uuidFake: UserByID báo lỗi 22P02 (id không phải uuid) như Postgres.
type uuidFake struct{ *ownerFake }

func (f uuidFake) UserByID(ctx context.Context, id string) (*omap.Map, error) {
	if id == "khong-phai-uuid" {
		return nil, &database.Error{Msg: "invalid input syntax for type uuid", Code: "22P02", Status: 400}
	}
	return f.ownerFake.UserByID(ctx, id)
}

func TestSetOwnerAccessBadUUID(t *testing.T) {
	f := newOwnerFake()
	s := New(Deps{Repo: uuidFake{f}})
	_, err := s.SetOwnerAccess(context.Background(), adminA, "u1", []any{rule("khong-phai-uuid", omap.Of("dvt", []any{"view"}))})
	if status(err) != 400 || err.Error() != msgOwnerNoUser+"khong-phai-uuid" {
		t.Errorf("ownerId không phải uuid: %v", err)
	}
	if len(f.owner) != 0 {
		t.Error("không được ghi")
	}
}

// Subadmin tạo tài khoản mới: tài khoản mới nhận đúng luật theo người tạo subadmin đang chịu; admin / super / subadmin không có
// luật: không làm gì; lỗi đọc luật trả lỗi (users huỷ tài khoản).
func TestInheritOwnerRules(t *testing.T) {
	f := newOwnerFake()
	f.user("n1", "staff", "", "c1")
	f.owner["c1|m1"] = []*omap.Map{muc("u2", omap.Of("giaDaiLy", []any{"view"}, "ma_sp", []any{"edit"})), muc("n1", omap.Of("dvt", []any{"view"}))}
	s := ownerSvc(f)
	ctx := reqcache.With(context.Background())
	// đọc luật của n1 trước (bộ đệm theo request) -> sau khi chép phải đọc lại
	if ru, _ := s.OwnerRules(ctx, &actor.Actor{UID: "n1", U: "u_n1", R: "staff", CT: "c1"}, "qs"); ru != nil {
		t.Fatal("n1 chưa có luật")
	}
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil {
		t.Fatal(err)
	}
	if got := js(t, f.owner["c1|n1"]); got != `[{"chu_id":"u2","muc_bo":{"qs":{"sanpham":{"ma_sp":["edit"],"giaDaiLy":["view"]}}}}]` {
		t.Errorf("chép luật = %s", got)
	}
	ru, err := s.OwnerRules(ctx, &actor.Actor{UID: "n1", U: "u_n1", R: "staff", CT: "c1"}, "qs")
	if err != nil || ru == nil || !ru.Denied("sanpham", "u_u2", "gia_ban_le", "view") {
		t.Errorf("luật n1 sau khi chép: %v %v", ru, err)
	}
	if err := s.CheckUserWithin(ctx, subA, "n1"); err != nil && strings.Contains(err.Error(), "u_u2") {
		t.Errorf("đích đã chịu luật với u2: %v", err)
	}
	// admin / super / nhân viên tạo: không chép
	f.owner["c1|n1"] = nil
	for _, a := range []*actor.Actor{adminA, superA, staffA} {
		if err := s.InheritOwnerRules(ctx, a, "n1"); err != nil || f.owner["c1|n1"] != nil {
			t.Errorf("%s: %v %v", a.R, err, f.owner["c1|n1"])
		}
	}
	// tài khoản khác công ty: từ chối, không ghi
	if err := s.InheritOwnerRules(ctx, subA, "x1"); status(err) != 403 || f.owner["c2|x1"] != nil {
		t.Errorf("khác công ty: %v", err)
	}
	// lỗi đọc luật: trả lỗi, không ghi
	f.loi = errors.New("đọc luật lỗi")
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err == nil || f.owner["c1|n1"] != nil {
		t.Errorf("lỗi đọc luật: %v", err)
	}
	// subadmin không có luật: không ghi
	f.loi = nil
	f.owner["c1|m1"] = nil
	if err := s.InheritOwnerRules(ctx, subA, "n1"); err != nil || f.owner["c1|n1"] != nil {
		t.Errorf("không có luật: %v %v", err, f.owner["c1|n1"])
	}
}

// Chủ không còn tài khoản (dòng luật còn mà UsersByIDs không trả): GET vẫn liệt kê luật, tên hiển thị "(tài khoản đã xoá)".
func TestOwnerAccessDeletedOwner(t *testing.T) {
	f := newOwnerFake()
	s := ownerSvc(f)
	f.owner["c1|u1"] = []*omap.Map{muc("zz", omap.Of("gia_ban_le", []any{"view"}))}
	r, err := s.OwnerAccess(context.Background(), adminA, "u1")
	if err != nil {
		t.Fatal(err)
	}
	want := `{"rules":[{"ownerId":"zz","ownerName":"","fullName":"(tài khoản đã xoá)","denied":{"qs":{"sanpham":{"gia_ban_le":["view"]}}}}],`
	if got := js(t, r); !strings.HasPrefix(got, want) {
		t.Errorf("GET = %s", got)
	}
}

// OwnerRuleCount: đếm người xem (không lặp) có luật bỏ ít nhất 1 mục với chủ; dòng không bỏ gì / chủ khác không tính; lỗi đọc trả nguyên.
func TestOwnerRuleCount(t *testing.T) {
	f := newOwnerFake()
	s := ownerSvc(f)
	ctx := context.Background()
	f.owner["c1|u1"] = []*omap.Map{muc("u2", omap.Of("gia_ban_le", []any{"view"}))}
	f.owner["c1|m1"] = []*omap.Map{muc("u2", omap.Of("ma_sp", []any{"edit"})), muc("u1", omap.Of("dvt", []any{"view"}))}
	f.owner["c1|a1"] = []*omap.Map{muc("u2", omap.Of())}
	for owner, want := range map[string]int{"u2": 2, "u1": 1, "m1": 0, "": 0} {
		if n, err := s.OwnerRuleCount(ctx, owner); err != nil || n != want {
			t.Errorf("OwnerRuleCount(%q) = %d, %v; muốn %d", owner, n, err, want)
		}
	}
	f.loi = errors.New("hỏng")
	if _, err := s.OwnerRuleCount(ctx, "u2"); err == nil {
		t.Error("lỗi đọc luật phải trả lỗi")
	}
	s.owners = nil
	if n, err := s.OwnerRuleCount(ctx, "u2"); n != 0 || err != nil {
		t.Errorf("không có kho luật: %d %v", n, err)
	}
}
