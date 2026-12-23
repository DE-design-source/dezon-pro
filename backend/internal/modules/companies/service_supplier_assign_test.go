package companies

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// assignStub: contracts.SupplierAssigner giả; kho Dezon có Laman 18 (thương hiệu Laman 18), Lyk 26 (Lyk 20, Dulux 5, 1 sản phẩm không ghi
// thương hiệu), Caesar 5 (không ghi thương hiệu) sản phẩm.
type assignStub struct {
	own       map[string]map[string][]string            // công ty -> tài khoản -> tên
	hieu      map[string]map[string]map[string][]string // công ty -> tài khoản -> tên -> thương hiệu (chỉ nhà cung cấp có giới hạn)
	reads     int
	hieuReads int
	calls     []string // "<công ty>|<tài khoản>|<nhà cung cấp>|<onlyOwn>|<công ty của ngữ cảnh>[|<ncc>:<thương hiệu>/...;...]"
	err       error
}

func newAssignStub() *assignStub {
	return &assignStub{own: map[string]map[string][]string{}, hieu: map[string]map[string]map[string][]string{}}
}

func (b *assignStub) MainSuppliers(context.Context) ([]contracts.MainSupplier, error) {
	return []contracts.MainSupplier{{Ten: "Caesar", SoSp: 5}, {Ten: "Laman", SoSp: 18, ThuongHieu: []string{"Laman"}, SoSpHieu: map[string]int{"Laman": 18}},
		{Ten: "Lyk", SoSp: 26, ThuongHieu: []string{"Lyk", "Dulux"}, SoSpHieu: map[string]int{"Lyk": 20, "Dulux": 5}}}, nil
}
func (b *assignStub) OwnSupplierBrands(_ context.Context, ids []string) (map[string]map[string]map[string][]string, error) {
	b.hieuReads++
	out := map[string]map[string]map[string][]string{}
	for _, id := range ids {
		if x := b.hieu[id]; len(x) > 0 {
			out[id] = x
		}
	}
	return out, nil
}
func (b *assignStub) OwnSuppliers(_ context.Context, ids []string) (map[string]map[string][]string, error) {
	b.reads++
	out := map[string]map[string][]string{}
	for _, id := range ids {
		if x := b.own[id]; len(x) > 0 {
			out[id] = x
		}
	}
	return out, nil
}
func (b *assignStub) SetOwnSuppliers(ctx context.Context, a *actor.Actor, id, uid string, names []string, only bool) ([]string, error) {
	luu, _, err := b.SetOwnSupplierBrands(ctx, a, id, uid, names, nil, only)
	return luu, err
}

// SetOwnSupplierBrands: như access - khoá phải là tên trong names, thương hiệu phải có ở nhà cung cấp đó, danh sách rỗng -> 400; chọn đủ mọi
// thương hiệu = không giới hạn (không lưu khoá).
func (b *assignStub) SetOwnSupplierBrands(ctx context.Context, _ *actor.Actor, id, uid string, names []string, brands map[string][]string,
	only bool) ([]string, map[string][]string, error) {
	call := id + "|" + uid + "|" + strings.Join(names, ",") + "|" + jsval.ToString(only) + "|" + jsval.ToString(tenant.TenantID(ctx))
	if len(brands) > 0 {
		var ks []string
		for k, v := range brands {
			ks = append(ks, k+":"+strings.Join(v, "/"))
		}
		slices.Sort(ks)
		call += "|" + strings.Join(ks, ";")
	}
	b.calls = append(b.calls, call)
	if b.err != nil {
		return nil, nil, b.err
	}
	main, _ := b.MainSuppliers(ctx)
	luu, luuHieu := []string{}, map[string][]string{}
	for _, x := range names {
		co := false
		for _, m := range main {
			if khoaTenNcc(m.Ten) == khoaTenNcc(x) {
				luu, co = append(luu, m.Ten), true
			}
		}
		if !co {
			return nil, nil, apperr.BadRequest(`Kho Dezon không có nhà cung cấp "` + x + `"`)
		}
	}
	for k, list := range brands {
		i := slices.IndexFunc(main, func(m contracts.MainSupplier) bool {
			return khoaTenNcc(m.Ten) == khoaTenNcc(k) && slices.ContainsFunc(luu, func(n string) bool { return n == m.Ten })
		})
		if i < 0 || len(list) == 0 {
			return nil, nil, apperr.BadRequest("Thương hiệu chỉ định không hợp lệ")
		}
		var hieu []string
		for _, x := range list {
			j := slices.IndexFunc(main[i].ThuongHieu, func(h string) bool { return khoaTenNcc(h) == khoaTenNcc(x) })
			if j < 0 {
				return nil, nil, apperr.BadRequest(`Nhà cung cấp "` + main[i].Ten + `" không có thương hiệu "` + x + `"`)
			}
			hieu = append(hieu, main[i].ThuongHieu[j])
		}
		if hieu = boLap(hieu); len(hieu) < len(main[i].ThuongHieu) {
			luuHieu[main[i].Ten] = hieu
		}
	}
	if b.own[id] == nil {
		b.own[id] = map[string][]string{}
	}
	if b.hieu[id] == nil {
		b.hieu[id] = map[string]map[string][]string{}
	}
	if b.own[id][uid] = luu; len(luu) == 0 {
		delete(b.own[id], uid)
	}
	if b.hieu[id][uid] = luuHieu; len(luuHieu) == 0 {
		delete(b.hieu[id], uid)
	}
	return luu, luuHieu, nil
}

func (r *dkRepo) KhoaCongTy(ctx context.Context, id any) ([]*omap.Map, error) {
	return r.CongTyByID(ctx, id)
}

// TaiKhoanCuaCacCongTy: mỗi công ty X có admin X-1 (chu.x), nhân viên X-2 (nv.x) và một super X-S.
func (r *dkRepo) TaiKhoanCuaCacCongTy(_ context.Context, ids []any) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, x := range ids {
		id := jsval.ToString(x)
		d := strings.ToLower(id)
		out = append(out, omap.Of("id", id+"-1", "cong_ty_id", id, "username", "chu."+d, "role", "admin"),
			omap.Of("id", id+"-2", "cong_ty_id", id, "username", "nv."+d, "role", "staff"),
			omap.Of("id", id+"-S", "cong_ty_id", id, "username", "sep", "role", "super"))
	}
	return out, nil
}

func (r *dkRepo) BanChepDezon(context.Context, []any) ([]*omap.Map, error) { return nil, nil }

// Tạo kèm chỉ định: bật dung_sp_dezon ngay ở dòng chèn, lưu chỉ định cho đúng tài khoản admin vừa tạo trong ngữ cảnh công ty mới, xoá danh mục đệm, nhật ký.
func TestCreateSupplierAccountChiDinh(t *testing.T) {
	s, repo, _, au := newNccSvc()
	br, cat := newAssignStub(), &catalogStub{}
	s.assigner, s.catalog = br, cat
	out, err := s.CreateSupplierAccount(context.Background(), super, nccBody("nhaCungCap", []any{"lyk", "Laman"}))
	if err != nil {
		t.Fatal(err)
	}
	if repo.inserted.Val("dung_sp_dezon") != true || strings.Join(br.calls, " ") != "CT-NEW|U-NEW|lyk,Laman|true|CT-NEW" || cat.n != 1 {
		t.Errorf("dung_sp_dezon %v, chỉ định %v, xoá đệm %d", repo.inserted.Val("dung_sp_dezon"), br.calls, cat.n)
	}
	if js(t, out.Val("nhaCungCap")) != `["Lyk","Laman"]` || out.Val("soChiDinh") != 44.0 || jsval.AsMap(out.Val("company")).Val("dungSpDezon") != true {
		t.Errorf("kết quả %s", js(t, out))
	}
	if len(au.calls) != 2 || js(t, au.calls[1]) != `{"action":"set_supplier_assign","detail":"Chỉ định sản phẩm kho Dezon cho tài khoản chu.lyk (nhà cung cấp LYK): Lyk, Laman","uid":"u1"}` ||
		au.cts[1] != "CT-NEW" {
		t.Errorf("nhật ký %s %v", js(t, au.calls), au.cts)
	}

	// không chỉ định (thiếu khoá, null, mảng rỗng): như trước, không bật kho Dezon
	for _, v := range []any{jsval.Undefined, nil, []any{}} {
		s, repo, _, au := newNccSvc()
		br, cat := newAssignStub(), &catalogStub{}
		s.assigner, s.catalog = br, cat
		out, err := s.CreateSupplierAccount(context.Background(), super, nccBody("nhaCungCap", v))
		if err != nil {
			t.Fatal(err)
		}
		if repo.inserted.Has("dung_sp_dezon") || len(br.calls) != 0 || cat.n != 0 || len(au.calls) != 1 ||
			js(t, out.Val("nhaCungCap")) != "[]" || out.Val("soChiDinh") != 0.0 {
			t.Errorf("%v: chèn %s, chỉ định %v, kết quả %s", v, js(t, repo.inserted), br.calls, js(t, out))
		}
	}
	for _, v := range []any{"Lyk", []any{1.0}, omap.Of("a", "b")} {
		s, repo, _, _ := newNccSvc()
		s.assigner = newAssignStub()
		if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody("nhaCungCap", v)); statusOf(err) != 400 || repo.inserted != nil {
			t.Errorf("%v: %v", v, err)
		}
	}
	// tên lạ / lưu lỗi: trả đúng lỗi, không nhật ký, không xoá đệm (huỷ cả transaction: TestSupplierAccountsDB)
	s, _, _, au = newNccSvc()
	s.assigner, s.catalog = newAssignStub(), &catalogStub{}
	if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody("nhaCungCap", []any{"Lạ"})); statusOf(err) != 400 ||
		!strings.Contains(err.Error(), `"Lạ"`) || len(au.calls) != 0 {
		t.Errorf("tên lạ: %v, nhật ký %d", err, len(au.calls))
	}
}

func TestSetSupplierAssign(t *testing.T) {
	moi := func() (*Service, *dkRepo, *assignStub, *catalogStub, *auditStub) {
		s, repo, _, au := newNccSvc()
		repo.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc", "dung_sp_dezon", false)
		repo.ct["N1"] = omap.Of("id", "N1", "ten", "Hãng B", "phan_loai", "ncc", "dung_sp_dezon", true)
		repo.ct["X"] = omap.Of("id", "X", "ten", "Xây dựng", "phan_loai", "xay-dung")
		br, cat := newAssignStub(), &catalogStub{}
		s.assigner, s.catalog = br, cat
		return s, repo, br, cat, au
	}
	for _, c := range []struct {
		id    string
		uid   string
		th    []any
		call  string
		patch string
		out   string
	}{
		{"N0", "N0-1", []any{"Lyk"}, "N0|N0-1|Lyk|true|N0", `{"dung_sp_dezon":true}`,
			`{"nhaCungCap":["Lyk"],"soChiDinh":26,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":26,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
		{"N1", "N1-2", []any{"LAMAN", "Caesar"}, "N1|N1-2|LAMAN,Caesar|false|N1", "null",
			`{"nhaCungCap":["Laman","Caesar"],"soChiDinh":23,"congTy":{"nhaCungCap":["Caesar","Laman"],"soChiDinh":23,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
		{"N1", "N1-1", []any{}, "N1|N1-1||false|N1", "null", // bỏ hết: giữ cờ
			`{"nhaCungCap":[],"soChiDinh":0,"congTy":{"nhaCungCap":[],"soChiDinh":0,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
		{"N0", "N0-1", []any{}, "N0|N0-1||false|N0", "null", // chưa dùng kho: không bật cờ
			`{"nhaCungCap":[],"soChiDinh":0,"congTy":{"nhaCungCap":[],"soChiDinh":0,"dungSpDezon":false,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
	} {
		s, repo, br, cat, au := moi()
		out, err := s.SetSupplierAssign(context.Background(), super, c.id, c.uid, omap.Of("nhaCungCap", c.th))
		if err != nil {
			t.Fatal(err)
		}
		patch := "null"
		if repo.patched != nil {
			patch = js(t, repo.patched)
		}
		if strings.Join(br.calls, " ") != c.call || patch != c.patch || js(t, out) != c.out || cat.n != 1 {
			t.Errorf("%s %v: gọi %v, ghi %s, kết quả %s, xoá đệm %d", c.id, c.th, br.calls, patch, js(t, out), cat.n)
		}
		ten := map[string]string{"N0-1": "chu.n0 (nhà cung cấp LYK)", "N1-1": "chu.n1 (nhà cung cấp Hãng B)", "N1-2": "nv.n1 (nhà cung cấp Hãng B)"}[c.uid]
		if len(au.calls) != 1 || jsval.AsMap(au.calls[0]).Val("action") != "set_supplier_assign" || au.cts[0] != c.id ||
			!strings.Contains(jsval.S(jsval.AsMap(au.calls[0]).Val("detail")), "tài khoản "+ten) {
			t.Errorf("nhật ký %s %v", js(t, au.calls), au.cts)
		}
	}
	for _, c := range []struct {
		id   string
		uid  string
		data any
		st   int
	}{
		{"X", "X-1", omap.Of("nhaCungCap", []any{"Lyk"}), 404}, {"KHONG-CO", "KHONG-CO-1", omap.Of("nhaCungCap", []any{"Lyk"}), 404},
		// tài khoản của công ty khác, không có, super
		{"N0", "N1-1", omap.Of("nhaCungCap", []any{"Lyk"}), 404}, {"N0", "N1-1", omap.Of("nhaCungCap", []any{}), 404},
		{"N0", "la", omap.Of("nhaCungCap", []any{"Lyk"}), 404}, {"N0", "N0-S", omap.Of("nhaCungCap", []any{"Lyk"}), 404},
		{"N0", "N0-1", omap.Of(), 400}, {"N0", "N0-1", nil, 400}, {"N0", "N0-1", omap.Of("nhaCungCap", nil), 400},
		{"N0", "N0-1", omap.Of("nhaCungCap", "Lyk"), 400}, {"N0", "N0-1", omap.Of("nhaCungCap", []any{"Lyk", 2.0}), 400},
		{"N0", "N0-1", omap.Of("nhaCungCap", []any{"Lạ"}), 400},
	} {
		s, repo, br, cat, au := moi()
		if _, err := s.SetSupplierAssign(context.Background(), super, c.id, c.uid, c.data); statusOf(err) != c.st {
			t.Errorf("%s %s %v: muốn %d, được %v", c.id, c.uid, c.data, c.st, err)
		}
		if repo.patched != nil || len(br.own) != 0 || cat.n != 0 || len(au.calls) != 0 {
			t.Errorf("%s %s %v: bị từ chối mà vẫn ghi", c.id, c.uid, c.data)
		}
	}
}

// Hai tài khoản cùng công ty chỉ định khác nhau: mỗi tài khoản một danh sách, cấp công ty là hợp (tên trùng đếm một lần, trừ bản chép); cờ chỉ
// bật ở lần đầu; bỏ hết của một tài khoản không đụng tài khoản kia.
func TestSetSupplierAssignTungTaiKhoan(t *testing.T) {
	s, dk, _, _ := newNccSvc()
	dk.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc", "dung_sp_dezon", false)
	repo := &assignRepo{dkRepo: dk, chep: []*omap.Map{omap.Of("cong_ty_id", "N0", "nha_cung_cap", "LYK")}}
	br := newAssignStub()
	s.repo, s.assigner = repo, br
	for i, c := range []struct {
		uid   string
		th    []any
		call  string
		patch bool
		out   string
	}{
		{"N0-1", []any{"Lyk"}, "N0|N0-1|Lyk|true|N0", true,
			`{"nhaCungCap":["Lyk"],"soChiDinh":25,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":25,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
		{"N0-2", []any{"Lyk", "Caesar"}, "N0|N0-2|Lyk,Caesar|false|N0", false,
			`{"nhaCungCap":["Lyk","Caesar"],"soChiDinh":30,"congTy":{"nhaCungCap":["Caesar","Lyk"],"soChiDinh":30,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
		{"N0-1", []any{"Laman"}, "N0|N0-1|Laman|false|N0", false,
			`{"nhaCungCap":["Laman"],"soChiDinh":18,"congTy":{"nhaCungCap":["Caesar","Laman","Lyk"],"soChiDinh":48,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
		{"N0-2", []any{}, "N0|N0-2||false|N0", false,
			`{"nhaCungCap":[],"soChiDinh":0,"congTy":{"nhaCungCap":["Laman"],"soChiDinh":18,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
	} {
		dk.patched, br.calls = nil, nil
		out, err := s.SetSupplierAssign(context.Background(), super, "N0", c.uid, omap.Of("nhaCungCap", c.th))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(br.calls, " ") != c.call || (dk.patched != nil) != c.patch || js(t, out) != c.out {
			t.Errorf("bước %d: gọi %v, ghi công ty %v, kết quả %s", i, br.calls, dk.patched != nil, js(t, out))
		}
		if c.patch {
			dk.ct["N0"].Set("dung_sp_dezon", true)
		}
	}
	if len(br.own["N0"]) != 1 || strings.Join(br.own["N0"]["N0-1"], ",") != "Laman" {
		t.Errorf("còn lại %v", br.own)
	}
}

// assignRepo: dkRepo + bản chép ở kho Dezon.
type assignRepo struct {
	*dkRepo
	chep []*omap.Map
}

func (r *assignRepo) BanChepDezon(context.Context, []any) ([]*omap.Map, error) { return r.chep, nil }

// HTTP: route mới chỉ super; supplier-options không bị ":id" che.
func TestSupplierAssignHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, dk, _, _ := newNccSvc()
	dk.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc")
	br := newAssignStub()
	s.assigner = br
	call := func(role, method, path, body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, &actor.Actor{UID: "u1", U: "sa", R: role, CT: "C1"}) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/supplier-accounts"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	const body = `{"nhaCungCap":["Lyk"]}`
	for _, role := range []string{"admin", "subadmin", "staff"} {
		if code, _ := call(role, "GET", "/supplier-options", ""); code != 403 {
			t.Errorf("%s xem lựa chọn = %d", role, code)
		}
		if code, _ := call(role, "PUT", "/N0/accounts/N0-1/suppliers", body); code != 403 {
			t.Errorf("%s chỉ định = %d", role, code)
		}
		a := &actor.Actor{UID: "u2", U: "x.y", R: role, CT: "N0"}
		if _, err := s.SetSupplierAssign(context.Background(), a, "N0", "N0-1", omap.Of("nhaCungCap", []any{"Lyk"})); statusOf(err) != 403 {
			t.Errorf("%s gọi thẳng: %v", role, err)
		}
		if _, err := s.SupplierOptions(context.Background(), a); statusOf(err) != 403 {
			t.Errorf("%s gọi thẳng: %v", role, err)
		}
	}
	if len(br.calls) != 0 || dk.patched != nil {
		t.Fatal("bị chặn mà vẫn ghi")
	}
	if code, out := call("super", "GET", "/supplier-options", ""); code != 200 || out != `{"ok":true,"result":{"suppliers":[{"ten":"Caesar","soSp":5,"thuongHieu":[],"thuongHieuSp":[]},`+
		`{"ten":"Laman","soSp":18,"thuongHieu":["Laman"],"thuongHieuSp":[{"ten":"Laman","soSp":18}]},`+
		`{"ten":"Lyk","soSp":26,"thuongHieu":["Lyk","Dulux"],"thuongHieuSp":[{"ten":"Dulux","soSp":5},{"ten":"Lyk","soSp":20}]}]}}` {
		t.Errorf("lựa chọn = %d %s", code, out)
	}
	if code, out := call("super", "PUT", "/N0/accounts/N0-1/suppliers", body); code != 200 || out != `{"ok":true,"result":{"nhaCungCap":["Lyk"],"soChiDinh":26,`+
		`"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":26,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}}` {
		t.Errorf("chỉ định = %d %s", code, out)
	}
	if code, out := call("super", "PUT", "/N0/accounts/N1-1/suppliers", body); code != 404 || out != `{"error":"Không tìm thấy tài khoản"}` {
		t.Errorf("tài khoản công ty khác = %d %s", code, out)
	}
	if code, _ := call("super", "PUT", "/N0/suppliers", body); code != 404 {
		t.Errorf("route cũ theo công ty phải bỏ: %d", code)
	}
	if code, _ := call("super", "PUT", "/N0/accounts/N0-1/suppliers", `{}`); code != 400 {
		t.Errorf("thiếu nhaCungCap = %d", code)
	}
}
