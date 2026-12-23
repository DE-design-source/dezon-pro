package access

import (
	"context"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// shareFake: kho giả có công ty chính, dòng chia_se_dezon theo công ty nhận, dự án và thương hiệu theo công ty.
type shareFake struct {
	*fakeRepo
	main     string
	rows     map[string]*omap.Map
	projects map[string][]*omap.Map
	names    map[string][]string
	sp       map[string][][2]string // công ty -> {nhà cung cấp, thương hiệu} ghi trên từng sản phẩm
	nSp      int                    // số lần đọc ProductSuppliers
	nRows    int

	assign    map[string]*omap.Map // chi_dinh_ncc: id tài khoản -> dòng
	assignErr error
	nAssign   int // số lần đọc AssignRows
}

func newShareFake() *shareFake {
	f := &shareFake{fakeRepo: newFake().company("dz", "").company("c1", "").company("c2", ""), main: "dz",
		rows: map[string]*omap.Map{}, projects: map[string][]*omap.Map{}, names: map[string][]string{}, assign: map[string]*omap.Map{}}
	f.projects["dz"] = []*omap.Map{omap.Of("ma_da", "DA1", "ten_du_an", "Biệt thự A"), omap.Of("ma_da", "DA2", "ten_du_an", "Nhà phố B")}
	f.projects["c1"] = []*omap.Map{omap.Of("ma_da", "C1-1", "ten_du_an", "Dự án riêng c1")}
	f.names["dz"] = []string{"Toto", "toto ", "Inax", ""}
	return f
}

func (f *shareFake) MainCompanyID(context.Context) (string, error) { return f.main, nil }
func (f *shareFake) ShareRow(_ context.Context, ct string) (*omap.Map, error) {
	f.nRows++
	return f.rows[ct], nil
}
func (f *shareFake) SaveShare(_ context.Context, ct string, row *omap.Map) error {
	f.put(ct, row)
	return nil
}

// put: ghi các cột của row lên dòng đang có (như UPDATE), chưa có dòng thì thêm.
func (f *shareFake) put(ct string, row *omap.Map) {
	cur := f.rows[ct]
	if cur == nil {
		f.rows[ct] = row.Clone()
		return
	}
	cur = cur.Clone()
	for _, k := range row.Keys() {
		cur.Set(k, row.Val(k))
	}
	f.rows[ct] = cur
}

// chiDinh: đặt thẳng dòng chi_dinh_ncc của tài khoản uid, ghi ở công ty ct (không qua service).
func (f *shareFake) chiDinh(ct, uid string, names ...string) {
	f.assign[uid] = omap.Of("cong_ty_id", ct, "nguoi_dung_id", uid, "nha_cung_cap", strsOut(names))
}
func (f *shareFake) AssignRows(_ context.Context, cts []string, uid string) ([]*omap.Map, error) {
	f.nAssign++
	if f.assignErr != nil {
		return nil, f.assignErr
	}
	var out []*omap.Map
	for u, r := range f.assign {
		if (uid == "" || u == uid) && slices.Contains(cts, r.Val("cong_ty_id").(string)) {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *shareFake) AssignUsers(_ context.Context, uids []string) ([]*omap.Map, error) {
	var out []*omap.Map
	for _, id := range uids {
		if u := f.users[id]; u != nil {
			out = append(out, u)
		}
	}
	return out, nil
}
func (f *shareFake) SaveAssign(_ context.Context, ct, uid string, names []string, brands map[string][]string, by, at string) error {
	if f.assignErr != nil {
		return f.assignErr
	}
	f.chiDinh(ct, uid, names...)
	f.assign[uid].Set("cap_nhat_boi", by).Set("cap_nhat_luc", at).Set("thuong_hieu_ncc", brandsOut(names, brands))
	return nil
}

// chiDinhHieu: như chiDinh, kèm cột thuong_hieu_ncc (tên nhà cung cấp -> thương hiệu) đặt thẳng.
func (f *shareFake) chiDinhHieu(ct, uid string, brands *omap.Map, names ...string) {
	f.chiDinh(ct, uid, names...)
	f.assign[uid].Set("thuong_hieu_ncc", brands)
}
func (f *shareFake) DeleteAssign(_ context.Context, uid string) error {
	if f.assignErr != nil {
		return f.assignErr
	}
	delete(f.assign, uid)
	return nil
}
func (f *shareFake) ProductSuppliers(_ context.Context, ct string) ([]*omap.Map, error) {
	var out []*omap.Map
	f.nSp++
	for _, x := range f.sp[ct] {
		out = append(out, omap.Of("nha_cung_cap", x[0], "thuong_hieu", x[1]))
	}
	return out, nil
}
func (f *shareFake) CompanyProjects(_ context.Context, ct string) ([]*omap.Map, error) {
	return f.projects[ct], nil
}
func (f *shareFake) BrandNames(_ context.Context, ct string) ([]string, error) {
	return f.names[ct], nil
}

func shareSvc(f *shareFake) *Service {
	s := New(Deps{Repo: f.fakeRepo, ShareRepo: f})
	s.now = func() string { return "2026-12-17T00:00:00.000Z" }
	return s
}

func TestDezonShareGetDefaults(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	out, err := s.DezonShare(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	want := `{"share":{"projects":"none","projectCodes":[],"parts":{"gia":true,"von":false,"khach":false,"boc":true,"anh":true,"taiLieu":true},` +
		`"brandDefault":"price","brandLevels":{},"spNoi":{"sanpham":true,"boc":true},"brandNoi":{},"projectDash":false},"options":{"projects":[{"maDA":"DA1","ten":"Biệt thự A"},{"maDA":"DA2","ten":"Nhà phố B"}],` +
		`"brands":["","Inax","Toto"]},"isMain":false,"ceiling":null,"typeKey":"","ownSuppliers":[]}`
	if got := js(t, out); got != want {
		t.Fatalf("GET mặc định:\n%s\nmuốn\n%s", got, want)
	}
	out, err = s.DezonShare(context.Background(), "dz")
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); got != `{"share":null,"options":{"projects":[],"brands":[]},"isMain":true,"ceiling":null,"typeKey":"","ownSuppliers":[]}` {
		t.Fatalf("GET công ty chính: %s", got)
	}
	if _, err := s.DezonShare(context.Background(), "khong-co"); status(err) != 404 {
		t.Fatalf("công ty không có: %v", err)
	}
}

func TestDezonShareSet(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	bg := context.Background()
	body := omap.Of("projects", "selected", "projectCodes", []any{" DA2 ", "DA2", "DA1"}, "parts", omap.Of("von", true, "anh", false),
		"brandDefault", "view", "brandLevels", omap.Of("Toto", "hidden", " toto", "price", "Inax", "view"))
	out, err := s.SetDezonShare(bg, superA, "c1", body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"projects":"selected","projectCodes":["DA2","DA1"],"parts":{"gia":true,"von":true,"khach":false,"boc":true,"anh":false,"taiLieu":true},` +
		`"brandDefault":"view","brandLevels":{"toto":"price"},"spNoi":{"sanpham":true,"boc":true},"brandNoi":{},"projectDash":false}`
	if got := js(t, out); got != want {
		t.Fatalf("PUT:\n%s\nmuốn\n%s", got, want)
	}
	if r := f.rows["c1"]; r == nil || r.Val("nguoi_sua") != "sa" || r.Val("che_do_du_an") != "selected" {
		t.Fatalf("dòng lưu: %v", r)
	}
	// khoá không gửi = giữ; GET trả đúng như PUT
	if out, err = s.SetDezonShare(bg, superA, "c1", omap.Of("parts", omap.Of("khach", true))); err != nil {
		t.Fatal(err)
	}
	if got := js(t, out.Val("parts")); got != `{"gia":true,"von":true,"khach":true,"boc":true,"anh":false,"taiLieu":true}` {
		t.Fatalf("PUT 1 khoá: %s", got)
	}
	g, err := s.DezonShare(bg, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if js(t, g.Val("share")) != js(t, out) {
		t.Fatalf("GET khác PUT: %s / %s", js(t, g.Val("share")), js(t, out))
	}
	// dự án bị xoá khỏi công ty chính: GET bỏ mã đó
	f.projects["dz"] = f.projects["dz"][:1]
	if g, _ = s.DezonShare(bg, "c1"); js(t, g.Val("share").(*omap.Map).Val("projectCodes")) != `["DA1"]` {
		t.Fatalf("GET bỏ mã không còn: %s", js(t, g.Val("share")))
	}
	// null = mặc định của khoá
	if out, err = s.SetDezonShare(bg, superA, "c1", omap.Of("projectCodes", nil, "parts", nil, "brandLevels", nil)); err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); got != `{"projects":"selected","projectCodes":[],"parts":{"gia":true,"von":false,"khach":false,"boc":true,"anh":true,"taiLieu":true},"brandDefault":"view","brandLevels":{},"spNoi":{"sanpham":true,"boc":true},"brandNoi":{},"projectDash":false}` {
		t.Fatalf("PUT null: %s", got)
	}
}

func TestDezonShareSetRejects(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	bg := context.Background()
	cases := []struct {
		name   string
		a      *actor.Actor
		id     string
		body   *omap.Map
		status int
		msg    string
	}{
		{"admin", adminA, "c1", omap.Of("projects", "all"), 403, msgOnlyAdmins},
		{"nhân viên", staffA, "c1", omap.Of("projects", "all"), 403, msgOnlyAdmins},
		{"công ty chính", superA, "dz", omap.Of("projects", "all"), 400, msgShareMain},
		{"không có công ty", superA, "zz", omap.Of("projects", "all"), 404, msgNoCompany},
		{"mã lạ", superA, "c1", omap.Of("projects", "selected", "projectCodes", []any{"DA1", "C1-1", "XX"}), 400, msgShareProject + "C1-1, XX"},
		{"mode sai", superA, "c1", omap.Of("projects", "some"), 400, msgShareShape},
		{"mode không phải chuỗi", superA, "c1", omap.Of("projects", 1), 400, msgShareShape},
		{"mã không phải chuỗi", superA, "c1", omap.Of("projectCodes", []any{1}), 400, msgShareShape},
		{"codes không phải mảng", superA, "c1", omap.Of("projectCodes", "DA1"), 400, msgShareShape},
		{"phần lạ", superA, "c1", omap.Of("parts", omap.Of("gia", true, "abc", true)), 400, msgShareShape},
		{"phần không bool", superA, "c1", omap.Of("parts", omap.Of("gia", "true")), 400, msgShareShape},
		{"mức mặc định sai", superA, "c1", omap.Of("brandDefault", "all"), 400, msgShareShape},
		{"mức thương hiệu sai", superA, "c1", omap.Of("brandLevels", omap.Of("Toto", "x")), 400, msgShareShape},
		{"brandLevels mảng", superA, "c1", omap.Of("brandLevels", []any{}), 400, msgShareShape},
	}
	for _, c := range cases {
		_, err := s.SetDezonShare(bg, c.a, c.id, c.body)
		if status(err) != c.status || err.Error() != c.msg {
			t.Errorf("%s: %d %v, muốn %d %q", c.name, status(err), err, c.status, c.msg)
		}
	}
	if len(f.rows) != 0 {
		t.Fatalf("bị từ chối mà vẫn ghi: %v", f.rows)
	}
	f.main = ""
	if _, err := s.SetDezonShare(bg, superA, "c1", omap.New()); status(err) != 400 || err.Error() != msgShareNoMain {
		t.Fatalf("chưa có công ty chính: %v", err)
	}
	if _, err := New(Deps{Repo: f.fakeRepo}).SetDezonShare(bg, superA, "c1", omap.New()); err == nil ||
		!strings.HasPrefix(err.Error(), msgShareMig) {
		t.Fatalf("không có kho: %v", err)
	}
}

func TestDezonShareOf(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	ctxOf := func(ct, viewAs any) context.Context {
		return reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: "x", Role: "admin", CongTyID: ct, ViewAs: viewAs}))
	}
	for _, ctx := range []context.Context{context.Background(), ctxOf(nil, nil), ctxOf("dz", nil), ctxOf("c2", "dz")} {
		if sh, err := s.ShareOf(ctx); sh != nil || err != nil {
			t.Fatalf("phải nil: %+v %v", sh, err)
		}
	}
	sh, err := s.ShareOf(ctxOf("c2", nil))
	if err != nil || sh == nil {
		t.Fatalf("chưa có dòng: %+v %v", sh, err)
	}
	if sh.MainID != "dz" || sh.Projects != "none" || sh.ProjectShared("DA1") || !sh.Part("gia") || sh.Part("von") ||
		sh.BrandLevel("Toto") != "price" {
		t.Fatalf("mặc định sai: %+v", sh)
	}
	if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("projects", "selected", "projectCodes", []any{"DA2"},
		"parts", omap.Of("boc", false), "brandDefault", "hidden", "brandLevels", omap.Of("Inax", "price"))); err != nil {
		t.Fatal(err)
	}
	ctx := ctxOf("c1", nil)
	sh, err = s.ShareOf(ctx)
	if err != nil || sh == nil {
		t.Fatal(sh, err)
	}
	if !sh.ProjectShared("DA2") || sh.ProjectShared("DA1") || sh.Part("boc") || sh.BrandLevel(" INAX ") != "price" || sh.BrandLevel("Toto") != "hidden" {
		t.Fatalf("c1 sai: %+v", sh)
	}
	// super "xem như" c1 thấy như c1; c2 không thấy dòng của c1
	if sh, _ := s.ShareOf(ctxOf("dz", "c1")); sh == nil || !sh.ProjectShared("DA2") {
		t.Fatalf("xem như c1: %+v", sh)
	}
	if sh, _ := s.ShareOf(ctxOf("c2", nil)); sh == nil || sh.ProjectShared("DA2") || sh.BrandLevel("Toto") != "price" {
		t.Fatalf("c2 thấy dòng của c1: %+v", sh)
	}
	// bộ đệm theo request: đọc lại không gọi kho
	n := f.nRows
	if _, err := s.ShareOf(ctx); err != nil || f.nRows != n {
		t.Fatalf("không dùng bộ đệm: %d -> %d", n, f.nRows)
	}
	if New(Deps{Repo: newFake()}).shares != nil {
		t.Fatal("kho giả không cài ShareRepository phải để nil")
	}
	if sh, err := New(Deps{Repo: newFake()}).ShareOf(ctx); sh != nil || err != nil {
		t.Fatal("không có kho: nil, nil")
	}
}

// errShare: kho trả lỗi khi đọc công ty chính.
type errShare struct{ *shareFake }

func (errShare) MainCompanyID(context.Context) (string, error) { return "", errors.New("db hỏng") }

func TestDezonShareOfError(t *testing.T) {
	f := &errShare{newShareFake()}
	s := New(Deps{Repo: f.fakeRepo, ShareRepo: f})
	ctx := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	if _, err := s.ShareOf(ctx); err == nil {
		t.Fatal("lỗi database phải trả lên")
	}
}

// HTTP: route gắn RequireSuper; GET / PUT trả {"ok":true,"result":...}.
func TestDezonShareHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := shareSvc(newShareFake())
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
	for _, a := range []*actor.Actor{adminA, staffA} {
		if code, _ := call(a, "GET", "/api/v1/companies/c1/dezon-share", ""); code != 403 {
			t.Errorf("%s GET = %d", a.R, code)
		}
		if code, _ := call(a, "PUT", "/api/v1/companies/c1/dezon-share", `{"projects":"all"}`); code != 403 {
			t.Errorf("%s PUT = %d", a.R, code)
		}
	}
	code, out := call(superA, "PUT", "/api/v1/companies/c1/dezon-share", `{"projects":"all","parts":{"khach":true}}`)
	if code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"projects":"all","projectCodes":[],"parts":{"gia":true,"von":false,"khach":true`) {
		t.Fatalf("PUT = %d %s", code, out)
	}
	code, out = call(superA, "GET", "/api/v1/companies/c1/dezon-share", "")
	if code != 200 || !strings.Contains(out, `"share":{"projects":"all"`) || !strings.Contains(out, `"isMain":false`) {
		t.Fatalf("GET = %d %s", code, out)
	}
	if code, out = call(superA, "PUT", "/api/v1/companies/dz/dezon-share", `{"projects":"all"}`); code != 400 || !strings.Contains(out, msgShareMain) {
		t.Fatalf("PUT công ty chính = %d %s", code, out)
	}
	if code, out = call(superA, "PUT", "/api/v1/companies/c1/dezon-share", `{"projects":"selected","projectCodes":["ZZ9"]}`); code != 400 ||
		!strings.Contains(out, msgShareProject+"ZZ9") {
		t.Fatalf("PUT mã lạ = %d %s", code, out)
	}
	if code, _ = call(superA, "GET", "/api/v1/companies/zz/dezon-share", ""); code != 404 {
		t.Fatalf("GET công ty không có = %d", code)
	}
}

// id công ty là uuid: công ty chính nhận ra kể cả khi khác hoa thường (header x-view-company, đường dẫn gõ tay).
func TestDezonShareMainCaseInsensitive(t *testing.T) {
	f := newShareFake()
	f.main = "DZ"
	s := shareSvc(f)
	if _, err := s.SetDezonShare(context.Background(), superA, "dz", omap.Of("projects", "all")); err == nil ||
		err.Error() != msgShareMain {
		t.Fatalf("PUT công ty chính: %v", err)
	}
	if r, err := s.DezonShare(context.Background(), "dz"); err != nil || r.Val("isMain") != true {
		t.Fatalf("GET công ty chính: %v %v", r, err)
	}
	ctx := reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: "x", Role: "admin", CongTyID: "dz"}))
	if sh, err := s.ShareOf(ctx); sh != nil || err != nil {
		t.Fatalf("công ty chính đọc chia sẻ: %+v %v", sh, err)
	}
}
