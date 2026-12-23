package companies

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// modAssign: assignStub + ghi lại actor gửi sang access (access chỉ nhận super).
type modAssign struct {
	*assignStub
	as []*actor.Actor
}

func (b *modAssign) SetOwnSupplierBrands(ctx context.Context, a *actor.Actor, id, uid string, names []string, brands map[string][]string,
	only bool) ([]string, map[string][]string, error) {
	b.as = append(b.as, a)
	return b.assignStub.SetOwnSupplierBrands(ctx, a, id, uid, names, brands, only)
}

// Mod của Dezon Pro: xem lựa chọn, chỉ định ở công ty được giao; công ty không được giao 404 như không phải nhà cung cấp; tạo vẫn chỉ super.
func TestSupplierAssignMod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, dk, _, au := newNccSvc()
	dk.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc", "dung_sp_dezon", false)
	dk.ct["N1"] = omap.Of("id", "N1", "ten", "Hãng B", "phan_loai", "ncc", "dung_sp_dezon", true)
	br := &modAssign{assignStub: newAssignStub()}
	s.assigner = br
	mod := &actor.Actor{UID: "m1", U: "mod.dz", R: "staff", CT: "N0", Mod: true, Cts: []string{"N0", "X"}}
	call := func(a *actor.Actor, method, path, body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/supplier-accounts"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	const body = `{"nhaCungCap":["Lyk"]}`
	if code, out := call(mod, "GET", "/supplier-options", ""); code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"suppliers":[{"ten":"Caesar"`) {
		t.Errorf("Mod xem lựa chọn = %d %s", code, out)
	}
	if code, out := call(mod, "PUT", "/N1/accounts/N1-1/suppliers", body); code != 404 || out != `{"error":"Không tìm thấy nhà cung cấp"}` {
		t.Errorf("Mod chỉ định công ty không được giao = %d %s", code, out)
	}
	if len(br.calls) != 0 || dk.patched != nil || len(au.calls) != 0 {
		t.Fatal("công ty không được giao mà vẫn ghi")
	}
	if code, out := call(mod, "PUT", "/N0/accounts/N0-1/suppliers", body); code != 200 || out != `{"ok":true,"result":{"nhaCungCap":["Lyk"],"soChiDinh":26,`+
		`"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":26,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}}` {
		t.Errorf("Mod chỉ định = %d %s", code, out)
	}
	if len(br.as) != 1 || br.as[0] != mod || br.as[0].IsSuper() { // access nhận đúng actor Mod (không đổi vai), tự kiểm công ty được giao
		t.Errorf("actor gửi access %+v, actor gốc %+v", br.as, mod)
	}
	if len(au.calls) != 1 || jsval.AsMap(au.calls[0]).Val("uid") != "m1" || au.cts[0] != "N0" {
		t.Errorf("nhật ký %s %v", js(t, au.calls), au.cts)
	}
	if code, out := call(mod, "POST", "", `{}`); code != 403 || out != `{"error":"Chỉ quản trị hệ thống"}` {
		t.Errorf("Mod tạo tài khoản nhà cung cấp = %d %s", code, out)
	}
	// không phải Mod (cờ Mod chỉ bật khi có công ty được giao), admin, nhân viên, chưa đăng nhập: chặn như trước
	for _, a := range []*actor.Actor{{UID: "u2", U: "x", R: "staff", CT: "N0", Cts: []string{"N0"}}, {UID: "u3", U: "y", R: "admin", CT: "N0"}} {
		for _, p := range []string{"", "/supplier-options"} {
			if code, out := call(a, "GET", p, ""); code != 403 || out != `{"error":"Chỉ quản trị hệ thống"}` {
				t.Errorf("%s GET %q = %d %s", a.R, p, code, out)
			}
		}
		if code, _ := call(a, "PUT", "/N0/accounts/N0-1/suppliers", body); code != 403 {
			t.Errorf("%s chỉ định = %d", a.R, code)
		}
		if _, err := s.ListSupplierAccounts(context.Background(), a); statusOf(err) != 403 {
			t.Errorf("%s gọi thẳng danh sách: %v", a.R, err)
		}
	}
	if code, out := call(nil, "GET", "", ""); code != 401 || out != `{"error":"Chưa đăng nhập","code":"NOAUTH"}` {
		t.Errorf("chưa đăng nhập = %d %s", code, out)
	}
}

// Danh sách của Mod chỉ gồm công ty được giao, chỉ đọc dữ liệu của các công ty đó.
func TestListSupplierAccountsMod(t *testing.T) {
	repo := &nccRepo{dkRepo: newDkRepo(),
		cts: []*omap.Map{omap.Of("id", "B", "ten", "Hãng B", "ma", "b"), omap.Of("id", "A", "ten", "Hãng A", "ma", "a")},
		us:  []*omap.Map{omap.Of("id", "2", "cong_ty_id", "A", "username", "chu.a", "role", "admin")},
	}
	s := &Service{repo: repo, assigner: newAssignStub()}
	mod := &actor.Actor{UID: "m1", U: "mod.dz", R: "staff", CT: "A", Mod: true, Cts: []string{"A", "C"}}
	out, err := s.ListSupplierAccounts(context.Background(), mod)
	if err != nil {
		t.Fatal(err)
	}
	ds := jsval.AsArray(out.Val("suppliers"))
	if len(ds) != 1 || jsval.AsMap(ds[0]).Val("id") != "A" || js(t, repo.ids) != `["A"]` {
		t.Errorf("Mod thấy %s, đọc tài khoản của %s", js(t, out), js(t, repo.ids))
	}
	if len(repo.cts) != 2 {
		t.Errorf("lọc làm đổi dữ liệu repo: %d", len(repo.cts))
	}
	mod.Cts = []string{"C"}
	if out, err = s.ListSupplierAccounts(context.Background(), mod); err != nil || js(t, out) != `{"suppliers":[]}` {
		t.Errorf("Mod không được giao nhà cung cấp nào: %v %v", out, err)
	}
	if out, err = s.ListSupplierAccounts(context.Background(), super); err != nil || len(jsval.AsArray(out.Val("suppliers"))) != 2 {
		t.Errorf("super: %v %v", out, err)
	}
}

// newModNcc: hai công ty nhà cung cấp A, B; mỗi công ty một admin (A-1, B-1) và một nhân viên (A-2, B-2); A-1 được chỉ định Lyk, B-1 Laman.
func newModNcc() (*Service, *nccRepo, *assignStub, *catalogStub, *auditStub) {
	s, dk, _, au := newNccSvc()
	dk.ct["A"] = omap.Of("id", "A", "ten", "Hãng A", "ma", "a", "phan_loai", "ncc", "dung_sp_dezon", true)
	dk.ct["B"] = omap.Of("id", "B", "ten", "Hãng B", "ma", "b", "phan_loai", "ncc", "dung_sp_dezon", true)
	dk.ct["X"] = omap.Of("id", "X", "ten", "Xây dựng", "phan_loai", "xay-dung")
	repo := &nccRepo{dkRepo: dk,
		cts: []*omap.Map{dk.ct["B"].Clone(), dk.ct["A"].Clone()},
		us: []*omap.Map{
			omap.Of("id", "A-1", "cong_ty_id", "A", "username", "chu.a", "role", "admin", "active", true),
			omap.Of("id", "A-2", "cong_ty_id", "A", "username", "nv.a", "role", "staff", "active", true),
			omap.Of("id", "B-1", "cong_ty_id", "B", "username", "chu.b", "role", "admin", "active", true),
			omap.Of("id", "B-2", "cong_ty_id", "B", "username", "nv.b", "role", "staff", "active", true),
		}}
	br, cat := newAssignStub(), &catalogStub{}
	br.own["A"] = map[string][]string{"A-1": {"Lyk"}}
	br.own["B"] = map[string][]string{"B-1": {"Laman"}}
	s.repo, s.assigner, s.catalog = repo, br, cat
	return s, repo, br, cat, au
}

// biChan: không phải super / Mod: admin (kể cả admin của chính công ty nhà cung cấp), subadmin, nhân viên, nhân viên có Cts mà không phải Mod.
func biChan() map[string]*actor.Actor {
	return map[string]*actor.Actor{
		"admin công ty ncc": {UID: "u2", U: "chu.a", R: "admin", CT: "A"},
		"admin công ty":     {UID: "u3", U: "chu.x", R: "admin", CT: "X"},
		"subadmin":          {UID: "u4", U: "pho.x", R: "subadmin", CT: "X"},
		"nhân viên":         {UID: "u5", U: "nv.x", R: "staff", CT: "X"},
		"không phải Mod":    {UID: "u6", U: "nv.dz", R: "staff", CT: "DZ", Cts: []string{"DZ", "A"}},
	}
}

// Mod "Tất cả công ty" (Cts = mọi công ty) thấy như super; Mod chỉ được giao A không lộ tài khoản / chỉ định của B.
func TestSupplierModListPhamVi(t *testing.T) {
	ids := func(out *omap.Map) string {
		var xs []string
		for _, x := range jsval.AsArray(out.Val("suppliers")) {
			xs = append(xs, jsval.ToString(jsval.AsMap(x).Val("id")))
		}
		return strings.Join(xs, ",")
	}
	s, _, _, _, _ := newModNcc()
	modA := &actor.Actor{UID: "m1", U: "mod.dz", R: "staff", CT: "DZ", Mod: true, Cts: []string{"DZ", "A"}}
	out, err := s.ListSupplierAccounts(context.Background(), modA)
	if got := js(t, out); err != nil || ids(out) != "A" || strings.Contains(got, "chu.b") || strings.Contains(got, "Laman") ||
		!strings.Contains(got, `"nhaCungCap":["Lyk"]`) {
		t.Errorf("Mod được giao A: %v %s", err, got)
	}
	tatCa := &actor.Actor{UID: "m3", U: "mod3.dz", R: "staff", CT: "DZ", Mod: true, Cts: []string{"DZ", "A", "B", "X"}}
	for name, a := range map[string]*actor.Actor{"super": super, "Mod tất cả": tatCa} {
		s, _, _, _, _ := newModNcc()
		if out, err := s.ListSupplierAccounts(context.Background(), a); err != nil || ids(out) != "B,A" {
			t.Errorf("%s: %v %s", name, err, js(t, out))
		}
	}
	for name, a := range biChan() {
		s, _, _, _, _ := newModNcc()
		if _, err := s.ListSupplierAccounts(context.Background(), a); statusOf(err) != 403 || err.Error() != msgSuperOnly {
			t.Errorf("%s xem danh sách: %v (%d)", name, err, statusOf(err))
		}
		if _, err := s.SupplierOptions(context.Background(), a); statusOf(err) != 403 || err.Error() != msgSuperOnly {
			t.Errorf("%s xem lựa chọn: %v (%d)", name, err, statusOf(err))
		}
	}
}

// Mod gọi thẳng service: công ty không được giao / không có / không phải nhà cung cấp -> cùng 404, không ghi gì; super vẫn sửa được B;
// người khác 403 "Chỉ quản trị hệ thống" kể cả qua HTTP (subadmin).
func TestSupplierModAssignPhamVi(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := omap.Of("nhaCungCap", []any{"Caesar"})
	modA := &actor.Actor{UID: "m1", U: "mod.dz", R: "staff", CT: "DZ", Mod: true, Cts: []string{"DZ", "A", "X"}}
	for _, id := range []string{"B", "KHONG-CO", "X"} {
		s, repo, br, cat, au := newModNcc()
		if _, err := s.SetSupplierAssign(context.Background(), modA, id, id+"-1", body); statusOf(err) != 404 || err.Error() != msgKhongPhaiNcc {
			t.Errorf("Mod chỉ định %s: %v (%d)", id, err, statusOf(err))
		}
		if len(br.calls) != 0 || repo.patched != nil || cat.n != 0 || len(au.calls) != 0 {
			t.Errorf("Mod chỉ định %s bị từ chối mà vẫn ghi: %v", id, br.calls)
		}
	}
	s, _, br, _, _ := newModNcc()
	if _, err := s.SetSupplierAssign(context.Background(), modA, "A", "A-2", body); err != nil || strings.Join(br.own["A"]["A-2"], ",") != "Caesar" {
		t.Errorf("Mod chỉ định A: %v %v", err, br.own["A"])
	}
	s, _, br, _, _ = newModNcc()
	if _, err := s.SetSupplierAssign(context.Background(), super, "B", "B-2", body); err != nil || strings.Join(br.own["B"]["B-2"], ",") != "Caesar" {
		t.Errorf("super chỉ định B: %v %v", err, br.own["B"])
	}
	for name, a := range biChan() {
		s, repo, br, cat, au := newModNcc()
		if _, err := s.SetSupplierAssign(context.Background(), a, "A", "A-2", body); statusOf(err) != 403 || err.Error() != msgSuperOnly {
			t.Errorf("%s chỉ định: %v (%d)", name, err, statusOf(err))
		}
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		for _, c := range []struct{ method, path, body string }{
			{"GET", "", ""}, {"GET", "/supplier-options", ""}, {"PUT", "/A/accounts/A-2/suppliers", `{"nhaCungCap":["Caesar"]}`},
		} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(c.method, "/api/v1/supplier-accounts"+c.path, strings.NewReader(c.body))
			req.Header.Set("Content-Type", "application/json")
			e.ServeHTTP(w, req)
			if w.Code != 403 || w.Body.String() != `{"error":"Chỉ quản trị hệ thống"}` {
				t.Errorf("%s %s %q = %d %s", name, c.method, c.path, w.Code, w.Body.String())
			}
		}
		if len(br.calls) != 0 || repo.patched != nil || cat.n != 0 || len(au.calls) != 0 {
			t.Errorf("%s bị chặn mà vẫn ghi", name)
		}
	}
}

// Mod không còn công ty nào (auth không dựng được: withMod chỉ đánh dấu khi Cts khác rỗng): nếu có thì không thấy, không sửa được công ty nào.
func TestSupplierModKhongCts(t *testing.T) {
	m := &actor.Actor{UID: "m2", U: "mod2.dz", R: "staff", CT: "DZ", Mod: true}
	s, repo, br, cat, au := newModNcc()
	if out, err := s.ListSupplierAccounts(context.Background(), m); err == nil && len(jsval.AsArray(out.Val("suppliers"))) != 0 {
		t.Errorf("Mod không công ty thấy %s", js(t, out))
	}
	for _, id := range []string{"A", "B"} {
		if _, err := s.SetSupplierAssign(context.Background(), m, id, id+"-2", omap.Of("nhaCungCap", []any{"Caesar"})); err == nil {
			t.Errorf("Mod không công ty chỉ định được %s", id)
		}
	}
	if len(br.calls) != 0 || repo.patched != nil || cat.n != 0 || len(au.calls) != 0 {
		t.Error("Mod không công ty mà vẫn ghi")
	}
}
