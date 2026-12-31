package companies

import (
	"context"
	"net/http/httptest"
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

// nccRepo: dkRepo + danh sách nhà cung cấp, tài khoản, sản phẩm.
type nccRepo struct {
	*dkRepo
	cts, us, sps []*omap.Map
	chep         []*omap.Map
	idsChep      []any
	nChep        int
	loai         string
	ids          []any
}

func (r *nccRepo) CongTyTheoLoai(_ context.Context, loai string) ([]*omap.Map, error) {
	r.loai = loai
	return r.cts, nil
}
func (r *nccRepo) TaiKhoanCuaCacCongTy(_ context.Context, ids []any) ([]*omap.Map, error) {
	r.ids = ids
	return r.us, nil
}
func (r *nccRepo) BanChepDezon(_ context.Context, ids []any) ([]*omap.Map, error) {
	r.idsChep = ids
	r.nChep++
	return r.chep, nil
}
func (r *nccRepo) SanPhamCuaCacCongTy(context.Context, []any) ([]*omap.Map, error) { return r.sps, nil }

// nccCreator: như users.AdminCreateUser, ghi lại người tạo + ngữ cảnh công ty.
type nccCreator struct {
	calls []*omap.Map
	a     *actor.Actor
	ct    any
	err   error
}

func (c *nccCreator) AdminCreateUser(ctx context.Context, a *actor.Actor, d *omap.Map) (*omap.Map, error) {
	c.calls, c.a, c.ct = append(c.calls, d.Clone()), a, tenant.TenantID(ctx)
	if c.err != nil {
		return nil, c.err
	}
	return omap.Of("id", "U-NEW", "username", d.Val("username"), "hoTen", d.Val("hoTen"), "role", "admin", "perms", []any{}), nil
}

func nccBody(kv ...any) *omap.Map {
	b := omap.Of("ten", "LYK", "username", "chu", "password", "abcd")
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

func newNccSvc() (*Service, *dkRepo, *nccCreator, *auditStub) {
	repo := newDkRepo()
	s, _, au := newDkSvc(repo)
	cr := &nccCreator{}
	s.creator = cr
	return s, repo, cr, au
}

func TestCreateSupplierAccount(t *testing.T) {
	s, repo, cr, au := newNccSvc()
	bat := true
	co := true
	s.shareCol = &co
	grants := omap.Of("qs", omap.Of("import", []any{"view"}))
	ps := &pkgStub{pkg: contracts.NewCompanyPkg{TinhNang: []string{"boc", " import "}, GioiHanUser: 3, Quyen: grants, DungSpDezon: &bat,
		ChiaSe: omap.Of("projects", "all")}}
	cs, sh, cat := &ceilStub{}, &shareStub{}, &catalogStub{}
	s.newCompany, s.ceiling, s.dezonShare, s.catalog = ps, cs, sh, cat
	sa := &actor.Actor{UID: "u1", U: "SA", R: "super", CT: "DEZON"}
	// super đang xem như công ty khác: tài khoản vẫn thuộc công ty vừa tạo
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "super", CongTyID: "DEZON", ViewAs: "KHAC"})
	out, err := s.CreateSupplierAccount(ctx, sa, nccBody("username", " Chu ", "email", "Lyk@LYK.vn"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"ten":"LYK","ma":"lyk","logo_url":"","email":"lyk@lyk.vn","sdt":"","tinh_nang":"boc,import,sanpham","gioi_han_user":3,` +
		`"active":true,"han_dung":null,"ghi_chu":"","phan_loai":"ncc","nguoi_phu_trach":"sa"}`
	if got := js(t, repo.inserted); got != want {
		t.Errorf("dòng chèn\n Go:  %s\n cần: %s", got, want)
	}
	if len(ps.loais) != 1 || ps.loais[0] != "ncc" {
		t.Errorf("đọc gói %v", ps.loais)
	}
	if len(cr.calls) != 1 || js(t, cr.calls[0]) !=
		`{"username":"chu.lyk","password":"abcd","role":"admin","congTyId":"CT-NEW","hoTen":"LYK","email":"lyk@lyk.vn"}` ||
		cr.a != sa || cr.ct != "CT-NEW" {
		t.Errorf("tạo tài khoản %s, người tạo %v, ngữ cảnh %v", js(t, cr.calls), cr.a, cr.ct)
	}
	if len(cs.ids) != 1 || cs.ids[0] != "CT-NEW" || cs.grants[0] != any(grants) || cs.cts[0] != "CT-NEW" {
		t.Errorf("trần quyền: id %v, ngữ cảnh %v, grants %v", cs.ids, cs.cts, cs.grants)
	}
	if len(sh.ids) != 0 || cat.n != 0 {
		t.Errorf("không đụng kho / chia sẻ Dezon: %v, %d", sh.ids, cat.n)
	}
	if len(au.calls) != 1 || js(t, au.calls[0]) !=
		`{"action":"create_supplier_account","detail":"Tạo tài khoản nhà cung cấp LYK (chu.lyk)","uid":"u1"}` || au.cts[0] != "CT-NEW" {
		t.Errorf("nhật ký %s %v", js(t, au.calls), au.cts)
	}
	ct := jsval.AsMap(out.Val("company"))
	if js(t, out.Val("user")) != `{"id":"U-NEW","username":"chu.lyk","hoTen":"LYK"}` || ct.Val("id") != "CT-NEW" || ct.Val("phanLoai") != "ncc" ||
		ct.Val("active") != true || ct.Val("dungSpDezon") != false || ct.Val("trangThaiDk") != "" || ct.Val("nguoiPhuTrachTen") != "Quản trị Dezon" {
		t.Errorf("kết quả %s", js(t, out))
	}
	if strings.Contains(js(t, out), "abcd") {
		t.Error("kết quả lộ mật khẩu")
	}
}

func TestTinhNangNcc(t *testing.T) {
	for in, want := range map[string]string{
		"": "", " , ": "", "sanpham,import": "sanpham,import", "boc": "boc,sanpham,import", "import,boc": "import,boc,sanpham",
	} {
		if got := tinhNangNcc(strings.Split(in, ",")); got != want {
			t.Errorf("%q -> %q, muốn %q", in, got, want)
		}
	}
}

// Tên dài: mã cắt 32 ký tự rơi đúng dấu "-". Giao diện gửi cả mã lẫn tên đăng nhập theo mã chưa bỏ "-" cuối: máy chủ bỏ dấu đó và không
// nối đuôi hai lần; không gửi mã cũng ra cùng mã.
func TestCreateSupplierAccountMaCat(t *testing.T) {
	const ten, ma = "Cong ty TNHH thiet bi ve sinh A B", "cong-ty-tnhh-thiet-bi-ve-sinh-a"
	for _, c := range [][2]string{{ma + "-", "admin." + ma + "-"}, {"", "admin"}, {ma, "admin." + ma}, {"", "admin." + ma}} {
		s, repo, cr, _ := newNccSvc()
		if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody("ten", ten, "ma", c[0], "username", c[1])); err != nil {
			t.Fatal(err)
		}
		if repo.inserted.Val("ma") != ma || cr.calls[0].Val("username") != "admin."+ma {
			t.Errorf("gửi %v: mã %v, tên đăng nhập %v", c, repo.inserted.Val("ma"), cr.calls[0].Val("username"))
		}
	}
	s, repo, _, _ := newNccSvc()
	if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody("ten", ten, "ma", ma+"-", "username", "."+ma+"-")); statusOf(err) != 400 || repo.inserted != nil {
		t.Errorf("chỉ có đuôi: %v", err)
	}
}

func TestCreateSupplierAccountValidate(t *testing.T) {
	cases := []struct {
		body any
		st   int
		msg  string
	}{
		{nil, 400, msgNccTen},
		{nccBody("ten", "  "), 400, msgNccTen},
		{nccBody("ten", strings.Repeat("a", 201)), 400, msgDkDai},
		{nccBody("ma", "!!!"), 400, msgDkMa},
		{nccBody("ma", "qs"), 400, msgMaDanhRiengA + "qs" + msgMaDanhRiengB},
		{nccBody("email", "a b@c"), 400, msgDkEmailSai},
		{nccBody("sdt", "12345678"), 400, msgDkSdtSai},
		{nccBody("username", ""), 400, msgDkUser},
		{nccBody("username", ".lyk"), 400, msgDkUser},
		{nccBody("username", "chủ"), 400, msgNccUser},
		{nccBody("password", ""), 400, msgDkPw},
		{nccBody("password", "abc"), 400, msgDkPw},
		{nccBody("ma", "da-co"), 409, `Mã công ty "da-co" đã tồn tại`},
		{nccBody("username", "trung"), 409, `Tên đăng nhập "trung.lyk" đã có người dùng — chọn tên khác`},
	}
	for i, c := range cases {
		s, repo, cr, au := newNccSvc()
		repo.ct["C9"] = omap.Of("id", "C9", "ma", "da-co")
		repo.users["trung.lyk"] = ""
		_, err := s.CreateSupplierAccount(context.Background(), super, c.body)
		if err == nil || err.Error() != c.msg || statusOf(err) != c.st {
			t.Errorf("ca %d: muốn %d %q, được %v (%d)", i, c.st, c.msg, err, statusOf(err))
		}
		if repo.inserted != nil || len(cr.calls) != 0 || len(au.calls) != 0 {
			t.Errorf("ca %d: bị từ chối thì không ghi gì", i)
		}
	}
}

func TestCreateSupplierAccountLoi(t *testing.T) {
	s, repo, cr, _ := newNccSvc()
	s.newCompany = &pkgStub{err: apperr.New("đọc mặc định lỗi")}
	if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody()); err == nil || err.Error() != "đọc mặc định lỗi" ||
		repo.inserted != nil || len(cr.calls) != 0 {
		t.Errorf("đọc gói lỗi phải dừng: %v", err)
	}
	s, _, _, au := newNccSvc()
	s.creator = &nccCreator{err: apperr.New("tạo tài khoản lỗi")}
	if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody()); err == nil || err.Error() != "tạo tài khoản lỗi" || len(au.calls) != 0 {
		t.Errorf("tạo tài khoản lỗi: %v, nhật ký %d", err, len(au.calls))
	}
	s, _, _, au = newNccSvc()
	s.newCompany, s.ceiling = &pkgStub{pkg: contracts.NewCompanyPkg{Quyen: omap.Of()}}, &ceilStub{err: apperr.New("ghi trần quyền lỗi")}
	if _, err := s.CreateSupplierAccount(context.Background(), super, nccBody()); err == nil || err.Error() != "ghi trần quyền lỗi" || len(au.calls) != 0 {
		t.Errorf("trần quyền lỗi: %v, nhật ký %d", err, len(au.calls))
	}
}

func TestListSupplierAccounts(t *testing.T) {
	repo := &nccRepo{dkRepo: newDkRepo(),
		cts: []*omap.Map{
			omap.Of("id", "B", "ten", "Hãng B", "ma", "b", "active", false, "trang_thai_dk", "pending", "dung_sp_dezon", true),
			omap.Of("id", "A", "ten", "Hãng A", "ma", "a", "active", true, "trang_thai_dk", nil, "dung_sp_dezon", false),
			omap.Of("id", "C", "ten", "Hãng C", "ma", "c"),
		},
		us: []*omap.Map{
			omap.Of("id", "1", "cong_ty_id", "A", "username", "sep", "ho_ten", "Sếp", "role", "super", "active", true),
			omap.Of("id", "2", "cong_ty_id", "A", "username", "chu.a", "ho_ten", "Chủ A", "role", "admin", "active", true, "password_hash", "$2x"),
			omap.Of("id", "3", "cong_ty_id", "B", "username", "chu.b", "ho_ten", nil, "role", nil, "active", false),
			omap.Of("id", "4", "cong_ty_id", "A", "username", "nv.a", "ho_ten", "NV", "role", "staff", "active", true),
		},
		sps: []*omap.Map{
			omap.Of("cong_ty_id", "A", "da_duyet", true), omap.Of("cong_ty_id", "A", "da_duyet", nil), omap.Of("cong_ty_id", "A", "da_duyet", false),
			omap.Of("cong_ty_id", "B", "da_duyet", true),
		}}
	br := newAssignStub()
	// Lyk chỉ định cho cả hai tài khoản: ở cấp công ty đếm một lần
	br.own["A"] = map[string][]string{"2": {"Laman", "Lyk"}, "4": {"Lyk"}}
	// bản chép ở kho Dezon của sản phẩm chính công ty đó tạo: không hiện ở tài khoản đó nên không đếm; của công ty khác thì vẫn đếm
	repo.chep = []*omap.Map{omap.Of("cong_ty_id", "A", "nha_cung_cap", " LYK"), omap.Of("cong_ty_id", "A", "nha_cung_cap", "Lyk"),
		omap.Of("cong_ty_id", "A", "nha_cung_cap", "Caesar"), omap.Of("cong_ty_id", "B", "nha_cung_cap", "Laman")}
	s := &Service{repo: repo, assigner: br}
	out, err := s.ListSupplierAccounts(context.Background(), super)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"suppliers":[{"id":"B","ten":"Hãng B","ma":"b","active":false,"trangThaiDk":"pending","dungSpDezon":true,"soSp":1,"choDuyet":0,` +
		`"taiKhoan":[{"id":"3","username":"chu.b","hoTen":"","role":"staff","active":false,"nhaCungCap":[],"soChiDinh":0,"thuongHieuNcc":{}}],"nhaCungCap":[],"soChiDinh":0,"thuongHieuNcc":{}},` +
		`{"id":"A","ten":"Hãng A","ma":"a","active":true,"trangThaiDk":"","dungSpDezon":false,"soSp":3,"choDuyet":2,` +
		`"taiKhoan":[{"id":"2","username":"chu.a","hoTen":"Chủ A","role":"admin","active":true,"nhaCungCap":["Laman","Lyk"],"soChiDinh":42,"thuongHieuNcc":{}},` +
		`{"id":"4","username":"nv.a","hoTen":"NV","role":"staff","active":true,"nhaCungCap":["Lyk"],"soChiDinh":24,"thuongHieuNcc":{}}],"nhaCungCap":["Laman","Lyk"],"soChiDinh":42,"thuongHieuNcc":{}},` +
		`{"id":"C","ten":"Hãng C","ma":"c","active":true,"trangThaiDk":"","dungSpDezon":false,"soSp":0,"choDuyet":0,"taiKhoan":[],"nhaCungCap":[],"soChiDinh":0,"thuongHieuNcc":{}}]}`
	if got := js(t, out); got != want {
		t.Errorf("danh sách\n Go:  %s\n cần: %s", got, want)
	}
	if br.reads != 1 || repo.nChep != 1 {
		t.Errorf("đọc chỉ định %d lần, bản chép %d lần: phải đọc gộp một lần", br.reads, repo.nChep)
	}
	if js(t, repo.idsChep) != `["A"]` {
		t.Errorf("chỉ đọc bản chép của công ty có chỉ định: %s", js(t, repo.idsChep))
	}
	if repo.loai != "ncc" || js(t, repo.ids) != `["B","A","C"]` {
		t.Errorf("điều kiện đọc: %s %s", repo.loai, js(t, repo.ids))
	}
}

// HTTP: cả hai route chỉ super; người khác 403 và không ghi gì (service cũng tự chặn khi gọi thẳng).
func TestSupplierAccountsHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, dk, cr, _ := newNccSvc()
	s.repo = &nccRepo{dkRepo: dk}
	call := func(a *actor.Actor, method, body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/supplier-accounts", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	const body = `{"ten":"LYK","username":"chu","password":"abcd"}`
	for _, role := range []string{"admin", "subadmin", "staff"} {
		a := &actor.Actor{UID: "u2", U: "x.y", R: role, CT: "C1"}
		for _, m := range []string{"GET", "POST"} {
			if code, out := call(a, m, body); code != 403 || out != `{"error":"Chỉ quản trị hệ thống"}` {
				t.Errorf("%s %s = %d %s", role, m, code, out)
			}
		}
		if _, err := s.CreateSupplierAccount(context.Background(), a, nccBody()); statusOf(err) != 403 {
			t.Errorf("%s gọi thẳng tạo: %v", role, err)
		}
		if _, err := s.ListSupplierAccounts(context.Background(), a); statusOf(err) != 403 {
			t.Errorf("%s gọi thẳng danh sách: %v", role, err)
		}
	}
	if dk.inserted != nil || len(cr.calls) != 0 {
		t.Fatal("bị chặn mà vẫn ghi")
	}
	if code, out := call(super, "GET", ""); code != 200 || out != `{"ok":true,"result":{"suppliers":[]}}` {
		t.Errorf("super xem = %d %s", code, out)
	}
	if code, out := call(super, "POST", `{"ten":""}`); code != 400 || out != `{"error":"`+msgNccTen+`"}` {
		t.Errorf("thiếu tên = %d %s", code, out)
	}
	if code, out := call(super, "POST", body); code != 200 || !strings.Contains(out, `"user":{"id":"U-NEW","username":"chu.lyk","hoTen":"LYK"}`) {
		t.Errorf("super tạo = %d %s", code, out)
	}
	if code, _ := call(super, "POST", body); code != 409 {
		t.Errorf("tạo trùng mã = %d", code)
	}
}
