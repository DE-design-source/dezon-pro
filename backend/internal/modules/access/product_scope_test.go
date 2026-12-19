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
	"qspro-backend/internal/shared/tenant"
)

// pscopeFake: kho giả có bảng pham_vi_san_pham (uid -> {cong_ty_id, che_do, thay_dezon}).
type pscopeFake struct {
	*fakeRepo
	rows   map[string]*omap.Map
	nReads int
	err    error
}

func newPScopeFake() *pscopeFake {
	f := newFake().company("c1", "").company("c2", "").
		user("a1", "admin", "", "c1").user("u1", "staff", "", "c1").user("u2", "staff", "", "c1").
		user("m1", actor.RoleSubAdmin, "", "c1").user("s1", "super", "", "").user("b1", "staff", "", "c2")
	return &pscopeFake{fakeRepo: f, rows: map[string]*omap.Map{}}
}

func (f *pscopeFake) ProductScope(_ context.Context, ct, uid string) (*omap.Map, error) {
	f.nReads++
	if f.err != nil {
		return nil, f.err
	}
	r := f.rows[uid]
	if r == nil || r.Val("cong_ty_id") != ct {
		return nil, nil
	}
	return r, nil
}

func (f *pscopeFake) SaveProductScope(_ context.Context, ct, uid, mode string, dezon bool, _, _ string) error {
	if f.err != nil {
		return f.err
	}
	f.rows[uid] = omap.Of("cong_ty_id", ct, "che_do", mode, "thay_dezon", dezon)
	return nil
}

func (f *pscopeFake) DeleteProductScope(_ context.Context, uid string) error {
	if f.err != nil {
		return f.err
	}
	delete(f.rows, uid)
	return nil
}

func pscopeSvc(f *pscopeFake) *Service {
	s := New(Deps{Repo: f})
	s.now = func() string { return "2026-12-17T00:00:00.000Z" }
	return s
}

func TestProductScopeOf(t *testing.T) {
	f := newPScopeFake()
	s := pscopeSvc(f)
	f.rows["u1"] = omap.Of("cong_ty_id", "c1", "che_do", "own", "thay_dezon", false)
	f.rows["a1"] = omap.Of("cong_ty_id", "c1", "che_do", "none", "thay_dezon", false) // dòng lạ của admin: không áp
	all := contracts.ProductScope{Mode: "all", Dezon: true}
	ctx := reqcache.With(context.Background())
	cases := []struct {
		n    string
		a    *actor.Actor
		want contracts.ProductScope
	}{
		{"nil", nil, all},
		{"super", superA, all},
		{"admin", adminA, all},
		{"Mod", &actor.Actor{UID: "u1", R: "staff", CT: "c1", Mod: true, Cts: []string{"c1"}}, all},
		{"nhân viên có dòng", staffA, contracts.ProductScope{Mode: "own", Dezon: false}},
		{"nhân viên chưa đặt", &actor.Actor{UID: "u2", R: "staff", CT: "c1"}, all},
		{"dòng của công ty khác", &actor.Actor{UID: "u1", R: "staff", CT: "c2"}, all},
	}
	for _, c := range cases {
		got, err := s.ProductScopeOf(ctx, c.a)
		if err != nil || got != c.want {
			t.Errorf("%s: %+v %v, muốn %+v", c.n, got, err, c.want)
		}
	}
	// super / admin / Mod không đọc kho
	f.nReads = 0
	_, _ = s.ProductScopeOf(context.Background(), adminA)
	_, _ = s.ProductScopeOf(context.Background(), superA)
	if f.nReads != 0 {
		t.Errorf("tài khoản không bị giới hạn đọc kho %d lần", f.nReads)
	}
	// bộ đệm theo request: đọc 1 lần
	f.nReads = 0
	ctx = reqcache.With(context.Background())
	for i := 0; i < 3; i++ {
		_, _ = s.ProductScopeOf(ctx, staffA)
	}
	if f.nReads != 1 {
		t.Errorf("đọc kho %d lần, muốn 1", f.nReads)
	}
	// đọc lỗi -> trả lỗi, không coi như all
	f.err = errors.New("hỏng")
	if _, err := s.ProductScopeOf(reqcache.With(context.Background()), staffA); err == nil {
		t.Error("đọc lỗi phải trả lỗi")
	}
}

func TestSetProductScope(t *testing.T) {
	f := newPScopeFake()
	s := pscopeSvc(f)
	ctx := reqcache.With(context.Background())
	got, err := s.SetProductScope(ctx, adminA, "u1", "own", false)
	if err != nil || js(t, got) != `{"mode":"own","dezon":false}` {
		t.Fatalf("đặt own = %v %v", got, err)
	}
	if p, _ := s.ProductScopeOf(ctx, staffA); p != (contracts.ProductScope{Mode: "own"}) {
		t.Errorf("sau khi đặt (bộ đệm phải được xoá) = %+v", p)
	}
	if got, err := s.ProductScope(ctx, adminA, "u1"); err != nil || js(t, got) != `{"mode":"own","dezon":false}` {
		t.Errorf("GET = %v %v", got, err)
	}
	// dezon thiếu = true; all + true = xoá dòng
	if got, err := s.SetProductScope(ctx, adminA, "u1", "all", nil); err != nil || js(t, got) != `{"mode":"all","dezon":true}` {
		t.Errorf("về mặc định = %v %v", got, err)
	}
	if _, ok := f.rows["u1"]; ok {
		t.Error("all + dezon true phải xoá dòng")
	}
	// lỗi đầu vào / đích không hợp lệ
	for _, c := range []struct {
		n      string
		a      *actor.Actor
		id     string
		mode   any
		dezon  any
		status int
		msg    string
	}{
		{"mode sai", adminA, "u1", "some", true, 400, msgPScopeMode},
		{"mode thiếu", adminA, "u1", nil, true, 400, msgPScopeMode},
		{"dezon sai", adminA, "u1", "own", "x", 400, msgPScopeDezon},
		{"đích admin", adminA, "a1", "own", true, 400, msgPScopeStaff},
		{"đích super", superA, "s1", "own", true, 400, msgPScopeStaff},
		{"khác công ty", adminA, "b1", "own", true, 404, msgNoUser},
		{"không có tài khoản", adminA, "zz", "own", true, 404, msgNoUser},
		{"nhân viên gọi", staffA, "u2", "own", true, 403, msgOnlyAdmins},
		{"Mod công ty khác", &actor.Actor{UID: "x", R: "staff", CT: "c2", Mod: true, Cts: []string{"c2"}}, "u1", "own", true, 404, msgNoUser},
	} {
		_, err := s.SetProductScope(ctx, c.a, c.id, c.mode, c.dezon)
		if err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s: %v, muốn %s", c.n, err, c.msg)
			continue
		}
		if st := status(err); st != c.status {
			t.Errorf("%s: status %d, muốn %d", c.n, st, c.status)
		}
	}
	// Mod ở công ty được giao, super đặt được
	mod := &actor.Actor{UID: "x", U: "mod", R: "staff", CT: "c1", Mod: true, Cts: []string{"c1"}}
	if _, err := s.SetProductScope(ctx, mod, "u2", "none", false); err != nil {
		t.Errorf("Mod đặt = %v", err)
	}
	if _, err := s.SetProductScope(ctx, superA, "b1", "own", true); err != nil {
		t.Errorf("super đặt = %v", err)
	}
	// super đang xem công ty c1 (x-view-company): tài khoản c2 -> 404
	sctx := tenant.With(ctx, tenant.Ctx{Role: "super", ViewAs: "c1"})
	if _, err := s.ProductScope(sctx, superA, "b1"); status(err) != 404 {
		t.Errorf("super xem công ty khác = %v", err)
	}
	// ghi lỗi -> trả lỗi
	f.err = errors.New("hỏng")
	if _, err := s.SetProductScope(reqcache.With(context.Background()), adminA, "u1", "own", true); err == nil {
		t.Error("ghi lỗi phải trả lỗi")
	}
}

// Admin phụ: không cấp rộng hơn phạm vi của mình; giữ phạm vi đích đang có thì được.
func TestSetProductScopeSubAdmin(t *testing.T) {
	f := newPScopeFake()
	s := pscopeSvc(f)
	f.rows["m1"] = omap.Of("cong_ty_id", "c1", "che_do", "own", "thay_dezon", false)
	f.rows["u1"] = omap.Of("cong_ty_id", "c1", "che_do", "own", "thay_dezon", true)
	ctx := reqcache.With(context.Background())
	if _, err := s.SetProductScope(ctx, subA, "u2", "all", false); status(err) != 403 {
		t.Errorf("cấp all vượt own = %v", err)
	}
	if _, err := s.SetProductScope(ctx, subA, "u2", "own", true); status(err) != 403 {
		t.Errorf("cấp Dezon khi mình không thấy = %v", err)
	}
	if _, err := s.SetProductScope(ctx, subA, "u2", "none", true); err != nil {
		t.Errorf("cấp none = %v", err)
	}
	if _, err := s.SetProductScope(ctx, subA, "u1", "own", true); err != nil {
		t.Errorf("giữ phạm vi đích đang có = %v", err)
	}
	if _, err := s.SetProductScope(ctx, subA, "m1", "all", true); status(err) != 403 {
		t.Errorf("tự đặt cho mình = %v", err)
	}
}

func TestProductScopeHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newPScopeFake()
	s := pscopeSvc(f)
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
	if code, _ := call(staffA, "GET", "/api/v1/users/u2/product-scope", ""); code != 403 {
		t.Errorf("nhân viên GET = %d", code)
	}
	if code, _ := call(staffA, "PUT", "/api/v1/users/u2/product-scope", `{"mode":"own"}`); code != 403 {
		t.Errorf("nhân viên PUT = %d", code)
	}
	if code, out := call(adminA, "GET", "/api/v1/users/u1/product-scope", ""); code != 200 || out != `{"ok":true,"result":{"mode":"all","dezon":true}}` {
		t.Errorf("GET mặc định = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/u1/product-scope", `{"mode":"x"}`); code != 400 || !strings.Contains(out, msgPScopeMode) {
		t.Errorf("mode sai = %d %s", code, out)
	}
	if code, out := call(adminA, "PUT", "/api/v1/users/a1/product-scope", `{"mode":"own"}`); code != 400 || !strings.Contains(out, msgPScopeStaff) {
		t.Errorf("đích admin = %d %s", code, out)
	}
	if code, _ := call(adminA, "GET", "/api/v1/users/b1/product-scope", ""); code != 404 {
		t.Errorf("khác công ty = %d", code)
	}
	code, out := call(adminA, "PUT", "/api/v1/users/u1/product-scope", `{"mode":"own","dezon":false}`)
	if code != 200 || out != `{"ok":true,"result":{"mode":"own","dezon":false}}` {
		t.Errorf("PUT = %d %s", code, out)
	}
	if code, out2 := call(adminA, "GET", "/api/v1/users/u1/product-scope", ""); code != 200 || out2 != out {
		t.Errorf("GET sau PUT = %d %s", code, out2)
	}
}

// Database chưa migrate 0097: tầng dữ liệu báo PGRST205 (bảng không có trong danh mục cột), không phải 42P01. Đọc = chưa ai đặt
// (all); ghi = câu báo thiếu migration.
func TestProductScopeNoTable(t *testing.T) {
	for _, code := range []string{"PGRST205", "42P01"} {
		f := newPScopeFake()
		s := pscopeSvc(f)
		f.err = &database.Error{Msg: "thiếu bảng", Code: code, Status: 404}
		got, err := s.ProductScopeOf(reqcache.With(context.Background()), staffA)
		if err != nil || got != (contracts.ProductScope{Mode: "all", Dezon: true}) {
			t.Errorf("%s: đọc = %+v %v, muốn all", code, got, err)
		}
		_, err = s.SetProductScope(reqcache.With(context.Background()), adminA, "u1", "own", true)
		if err == nil || !strings.Contains(err.Error(), msgPScopeMig) {
			t.Errorf("%s: ghi = %v, muốn câu thiếu migration", code, err)
		}
	}
}
