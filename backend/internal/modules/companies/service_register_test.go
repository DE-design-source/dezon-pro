package companies

import (
	"context"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// dkRepo: kho giả cho đăng ký / duyệt (migration 0092). ct = các dòng cong_ty theo id, users = tên đăng nhập -> họ tên.
type dkRepo struct {
	Repository
	ct       map[string]*omap.Map
	users    map[string]string
	inserted *omap.Map
	patched  *omap.Map
}

func newDkRepo() *dkRepo {
	return &dkRepo{ct: map[string]*omap.Map{}, users: map[string]string{"sa": "Quản trị Dezon", "lan.dezon": "Nguyễn Lan"}}
}

func (r *dkRepo) CongTyByMa(_ context.Context, ma string) ([]*omap.Map, error) {
	for _, c := range r.ct {
		if c.Val("ma") == ma {
			return []*omap.Map{c}, nil
		}
	}
	return nil, nil
}
func (r *dkRepo) CongTyByID(_ context.Context, id any) ([]*omap.Map, error) {
	if c := r.ct[jsval.ToString(id)]; c != nil {
		return []*omap.Map{c.Clone()}, nil
	}
	return nil, nil
}
func (r *dkRepo) UserIDsByName(_ context.Context, un string) ([]*omap.Map, error) {
	if _, ok := r.users[un]; ok {
		return []*omap.Map{omap.Of("id", "u-"+un)}, nil
	}
	return nil, nil
}
func (r *dkRepo) UsersByNames(_ context.Context, names []string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, n := range names {
		if ten, ok := r.users[n]; ok {
			out = append(out, omap.Of("id", "u-"+n, "username", n, "ho_ten", ten))
		}
	}
	return out, nil
}
func (r *dkRepo) InsertCongTy(_ context.Context, row *omap.Map) ([]*omap.Map, error) {
	r.inserted = row.Clone()
	c := omap.Assign(omap.Of("id", "CT-NEW"), row)
	r.ct["CT-NEW"] = c
	return []*omap.Map{c.Clone()}, nil
}
func (r *dkRepo) UpdateCongTy(_ context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	r.patched = patch.Clone()
	c := r.ct[jsval.ToString(id)]
	if c == nil {
		return nil, nil
	}
	omap.Assign(c, patch)
	return []*omap.Map{c.Clone()}, nil
}
func (r *dkRepo) UpdateCongTyCho(_ context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	c := r.ct[jsval.ToString(id)]
	if c == nil || c.Val("trang_thai_dk") != "pending" {
		return nil, nil
	}
	r.patched = patch.Clone()
	omap.Assign(c, patch)
	return []*omap.Map{c.Clone()}, nil
}
func (r *dkRepo) ListCongTy(context.Context) ([]*omap.Map, error) {
	return []*omap.Map{r.ct["C1"], r.ct["C2"]}, nil
}
func (r *dkRepo) UserRefs(context.Context) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", "x", "cong_ty_id", "C1", "role", "admin")}, nil
}

func newDkSvc(repo *dkRepo) (*Service, *creatorStub, *auditStub) {
	cr, au := &creatorStub{}, &auditStub{}
	return &Service{repo: repo, creator: cr, auditor: au, now: func() time.Time { return time.Date(2026, 12, 15, 3, 4, 5, 0, time.UTC) }}, cr, au
}

func regBody(kv ...any) *omap.Map {
	b := omap.Of("phanLoai", "xay-dung", "ten", "Công ty Xây Mới", "ma", "xay-moi", "email", "Chu@XayMoi.vn", "sdt", "0909 123 456",
		"hoTen", "Trần Chủ", "username", "chu.xay-moi", "password", "abcd")
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

func statusOf(err error) int {
	st, _ := apperr.Status(err)
	return st
}

func TestRegisterOK(t *testing.T) {
	repo := newDkRepo()
	s, cr, au := newDkSvc(repo)
	out, err := s.Register(context.Background(), regBody("username", " Chu "))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); got != `{"username":"chu.xay-moi","choDuyet":true}` {
		t.Errorf("kết quả %s", got)
	}
	want := `{"ten":"Công ty Xây Mới","ma":"xay-moi","logo_url":"","email":"chu@xaymoi.vn","sdt":"0909 123 456","tinh_nang":"",` +
		`"gioi_han_user":10,"active":false,"han_dung":null,"ghi_chu":"","phan_loai":"xay-dung","khach_hang":"Trần Chủ","trang_thai_dk":"pending"}`
	if got := js(t, repo.inserted); got != want {
		t.Errorf("dòng chèn\n Go:  %s\n cần: %s", got, want)
	}
	if len(cr.calls) != 1 || js(t, cr.calls[0]) !=
		`{"username":"chu.xay-moi","password":"abcd","role":"admin","congTyId":"CT-NEW","hoTen":"Trần Chủ","email":"chu@xaymoi.vn"}` {
		t.Errorf("tạo tài khoản %v", cr.calls)
	}
	if len(au.calls) != 1 || jsval.AsMap(au.calls[0]).Val("action") != "register_company" || au.cts[0] != "CT-NEW" {
		t.Errorf("nhật ký %s %v", js(t, au.calls), au.cts)
	}
}

// Tài khoản tạo khi đăng ký thuộc đúng công ty vừa tạo, kể cả khi request mang sẵn ngữ cảnh công ty khác.
type ctxCreator struct{ ct, actorCT any }

func (c *ctxCreator) AdminCreateUser(ctx context.Context, a *actor.Actor, d *omap.Map) (*omap.Map, error) {
	c.ct, c.actorCT = tenant.TenantID(ctx), a.CT
	return omap.Of("username", d.Val("username")), nil
}

func TestRegisterTenant(t *testing.T) {
	repo := newDkRepo()
	s, _, _ := newDkSvc(repo)
	cc := &ctxCreator{}
	s.creator = cc
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "super", CongTyID: "DEZON"})
	if _, err := s.Register(ctx, regBody()); err != nil {
		t.Fatal(err)
	}
	if cc.ct != "CT-NEW" || cc.actorCT != "CT-NEW" {
		t.Errorf("ngữ cảnh tạo tài khoản: công ty %v, actor %v", cc.ct, cc.actorCT)
	}
}

func TestRegisterValidate(t *testing.T) {
	repo := newDkRepo()
	repo.ct["C9"] = omap.Of("id", "C9", "ma", "da-co")
	repo.users["trung.xay-moi"] = ""
	cases := []struct {
		body *omap.Map
		st   int
		msg  string
	}{
		{regBody("phanLoai", ""), 400, msgPhanLoai},
		{regBody("phanLoai", "la"), 400, msgPhanLoai},
		{regBody("phanLoai", "khach"), 400, msgDkKhach},
		{regBody("ten", "  "), 400, msgDkTen},
		{regBody("hoTen", ""), 400, msgDkHoTen},
		{regBody("ma", "!!!", "ten", "###"), 400, msgDkMa},
		{regBody("ma", "qs"), 400, msgMaDanhRiengA + "qs" + msgMaDanhRiengB},
		{regBody("email", ""), 400, msgDkEmail},
		{regBody("email", "a b@c"), 400, msgDkEmailSai},
		{regBody("sdt", ""), 400, msgDkSdt},
		{regBody("sdt", "0909abc123"), 400, msgDkSdtSai},
		{regBody("sdt", "12345678"), 400, msgDkSdtSai},
		{regBody("password", "abc"), 400, msgDkPw},
		{regBody("username", ""), 400, msgDkUser},
		{regBody("ten", strings.Repeat("a", 201)), 400, msgDkDai},
		{regBody("ma", "da-co"), 409, `Mã công ty "da-co" đã tồn tại`},
		{regBody("username", "trung"), 409, `Tên đăng nhập "trung.xay-moi" đã có người dùng — chọn tên khác`},
	}
	for i, c := range cases {
		s, cr, au := newDkSvc(repo)
		repo.inserted = nil
		_, err := s.Register(context.Background(), c.body)
		if err == nil || err.Error() != c.msg || statusOf(err) != c.st {
			t.Errorf("ca %d: muốn %d %q, được %v (%d)", i, c.st, c.msg, err, statusOf(err))
		}
		if repo.inserted != nil || len(cr.calls) != 0 || len(au.calls) != 0 {
			t.Errorf("ca %d: bị từ chối thì không ghi gì", i)
		}
	}
	if _, err := (&Service{repo: repo}).Register(context.Background(), nil); err == nil || err.Error() != msgPhanLoai {
		t.Errorf("thân rỗng: %v", err)
	}
}

func TestApproveRejectCongTy(t *testing.T) {
	ctx := context.Background()
	sa := &actor.Actor{UID: "u1", U: "sa", R: "super"}
	for _, a := range []*actor.Actor{
		{UID: "u2", U: "ad.x", R: "admin", CT: "P1"}, {UID: "u3", U: "nv.x", R: "staff", CT: "P1"}, {UID: "u4", U: "sub.x", R: "subadmin", CT: "P1"},
	} {
		repo := newDkRepo()
		repo.ct["P1"] = omap.Of("id", "P1", "ten", "Cty Chờ", "ma", "cho", "active", false, "trang_thai_dk", "pending")
		s, _, au := newDkSvc(repo)
		for _, f := range []func(context.Context, *actor.Actor, any) (*omap.Map, error){s.ApproveCongTy, s.RejectCongTy} {
			if _, err := f(ctx, a, "P1"); err == nil || statusOf(err) != 403 || err.Error() != msgSuperOnly {
				t.Errorf("%s: muốn 403, được %v", a.R, err)
			}
		}
		if repo.patched != nil || len(au.calls) != 0 || repo.ct["P1"].Val("trang_thai_dk") != "pending" {
			t.Errorf("%s bị từ chối mà vẫn ghi", a.R)
		}
	}
	repo := newDkRepo()
	repo.ct["P1"] = omap.Of("id", "P1", "ten", "Cty Chờ", "ma", "cho", "active", false, "trang_thai_dk", "pending", "khach_hang", "Trần Chủ")
	repo.ct["P2"] = omap.Of("id", "P2", "ten", "Cty Tay", "ma", "tay", "active", true)
	repo.ct["P3"] = omap.Of("id", "P3", "ten", "Cty Bỏ", "ma", "bo", "active", false, "trang_thai_dk", "pending")
	s, _, au := newDkSvc(repo)
	if _, err := s.ApproveCongTy(ctx, nil, "P1"); err == nil {
		t.Error("actor nil phải lỗi")
	}
	out, err := s.ApproveCongTy(ctx, sa, "P1")
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, repo.patched); got != `{"active":true,"trang_thai_dk":"approved","nguoi_phu_trach":"sa","duyet_luc":"2026-12-15T03:04:05.000Z"}` {
		t.Errorf("ghi khi duyệt %s", got)
	}
	got := js(t, out)
	if !strings.HasSuffix(got, `"dungSpDezon":false,"phanLoai":"","khachHang":"Trần Chủ","nguoiPhuTrach":"sa","nguoiPhuTrachTen":"Quản trị Dezon",`+
		`"trangThaiDk":"approved","duyetLuc":"2026-12-15T03:04:05.000Z"}`) || !strings.Contains(got, `"active":true`) {
		t.Errorf("kết quả duyệt %s", got)
	}
	if len(au.calls) != 1 || jsval.AsMap(au.calls[0]).Val("action") != "approve_company" || au.cts[0] != "P1" {
		t.Errorf("nhật ký %s", js(t, au.calls))
	}
	// đã duyệt / tạo tay -> 409; không có -> 404
	for _, id := range []string{"P1", "P2"} {
		for _, f := range []func(context.Context, *actor.Actor, any) (*omap.Map, error){s.ApproveCongTy, s.RejectCongTy} {
			if _, err := f(ctx, sa, id); err == nil || statusOf(err) != 409 || err.Error() != msgDkKhongCho {
				t.Errorf("%s: muốn 409, được %v", id, err)
			}
		}
	}
	if _, err := s.RejectCongTy(ctx, sa, "KHONG"); err == nil || statusOf(err) != 404 || err.Error() != msgNotFound {
		t.Errorf("không có: %v", err)
	}
	out, err = s.RejectCongTy(ctx, sa, "P3")
	if err != nil {
		t.Fatal(err)
	}
	if js(t, repo.patched) != `{"trang_thai_dk":"rejected"}` || out.Val("active") != false || out.Val("trangThaiDk") != "rejected" {
		t.Errorf("từ chối: %s -> %s", js(t, repo.patched), js(t, out))
	}
}

func TestCreateUpdateNguoiPhuTrach(t *testing.T) {
	ctx := context.Background()
	sa := &actor.Actor{UID: "u1", U: "SA", R: "super"}
	repo := newDkRepo()
	s, _, _ := newDkSvc(repo)
	if _, err := s.CreateCongTy(ctx, sa, omap.Of("ten", "Cty Tay", "khachHang", " Lê Khách ", "phanLoai", "kts")); err != nil {
		t.Fatal(err)
	}
	if r := repo.inserted; r.Val("nguoi_phu_trach") != "sa" || r.Val("khach_hang") != "Lê Khách" || r.Val("phan_loai") != "kts" {
		t.Errorf("tạo tay: %s", js(t, r))
	}
	if _, err := s.CreateCongTy(ctx, sa, omap.Of("ten", "Cty Hai", "nguoiPhuTrach", "Lan.Dezon")); err != nil || repo.inserted.Val("nguoi_phu_trach") != "lan.dezon" {
		t.Errorf("giao người khác: %v %s", err, js(t, repo.inserted))
	}
	repo.inserted = nil
	if _, err := s.CreateCongTy(ctx, sa, omap.Of("ten", "Cty Ba", "nguoiPhuTrach", "khong-co")); err == nil || statusOf(err) != 400 || repo.inserted != nil {
		t.Errorf("người phụ trách không có: %v", err)
	}
	if _, err := s.CreateCongTy(ctx, sa, omap.Of("ten", "Cty Bốn", "phanLoai", "la")); err == nil || err.Error() != msgPhanLoai || repo.inserted != nil {
		t.Errorf("phân loại lạ: %v", err)
	}

	repo.ct["C1"] = omap.Of("id", "C1", "ten", "Cty Một", "ma", "mot", "nguoi_phu_trach", "sa", "khach_hang", "Cũ")
	// admin công ty: gửi người phụ trách -> 403, không ghi; khách hàng / phân loại bị bỏ qua như trường gói dịch vụ
	ad := &actor.Actor{UID: "u2", U: "ad.mot", R: "admin", CT: "C1"}
	repo.patched = nil
	if _, err := s.UpdateCongTy(ctx, ad, "C1", omap.Of("nguoiPhuTrach", "ad.mot")); err == nil || statusOf(err) != 403 || err.Error() != msgNguoiPTSuper {
		t.Errorf("admin đổi người phụ trách: %v", err)
	}
	if _, err := s.UpdateCongTy(ctx, ad, "C1", omap.Of("khachHang", "Mới", "phanLoai", "ncc")); err != nil || repo.patched != nil {
		t.Errorf("admin đổi khách hàng: %v %v", err, repo.patched)
	}
	// super: PATCH chỉ đụng khoá gửi lên
	if _, err := s.UpdateCongTy(ctx, sa, "C1", omap.Of("khachHang", " Mới ")); err != nil || js(t, repo.patched) != `{"khach_hang":"Mới"}` {
		t.Errorf("super đổi khách hàng: %v %s", err, js(t, repo.patched))
	}
	if _, err := s.UpdateCongTy(ctx, sa, "C1", omap.Of("nguoiPhuTrach", "", "phanLoai", "")); err != nil ||
		js(t, repo.patched) != `{"phan_loai":"","nguoi_phu_trach":""}` {
		t.Errorf("super bỏ giao: %v %s", err, js(t, repo.patched))
	}
	repo.patched = nil
	if _, err := s.UpdateCongTy(ctx, sa, "C1", omap.Of("nguoiPhuTrach", "ai-do")); err == nil || statusOf(err) != 400 || repo.patched != nil {
		t.Errorf("super giao tài khoản không có: %v", err)
	}
}

// Danh sách REST: khoá cũ + soUser giữ nguyên thứ tự, khoá đăng ký nối ở cuối; danh sách rpc (ListCongTy) không đổi.
func TestListCongTyDk(t *testing.T) {
	repo := newDkRepo()
	repo.ct["C1"] = omap.Of("id", "C1", "ten", "Một", "ma", "mot", "active", false, "trang_thai_dk", "pending", "khach_hang", "Trần Chủ", "phan_loai", "ncc")
	repo.ct["C2"] = omap.Of("id", "C2", "ten", "Hai", "ma", "hai", "nguoi_phu_trach", "lan.dezon", "duyet_luc", "2026-12-01T00:00:00+00:00")
	s, _, _ := newDkSvc(repo)
	sa := &actor.Actor{UID: "u1", U: "sa", R: "super"}
	if _, err := s.ListCongTyDk(context.Background(), &actor.Actor{U: "ad", R: "admin"}); err == nil || err.Error() != msgListSuper {
		t.Errorf("admin xem danh sách: %v", err)
	}
	old, err := s.ListCongTy(context.Background(), sa)
	if err != nil || strings.Contains(js(t, old), "khachHang") {
		t.Fatalf("ListCongTy phải giữ nguyên khoá: %v %s", err, js(t, old))
	}
	ds, err := s.ListCongTyDk(context.Background(), sa)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"id":"C1","ten":"Một","ma":"mot","logoUrl":"","mauChinh":"","tinhNang":[],"gioiHanUser":0,"active":false,"hanDung":"","ghiChu":"",` +
		`"ngayTao":"","email":"","sdt":"","dungSpDezon":false,"soUser":1,"phanLoai":"ncc","khachHang":"Trần Chủ","nguoiPhuTrach":"",` +
		`"nguoiPhuTrachTen":"","trangThaiDk":"pending","duyetLuc":""},` +
		`{"id":"C2","ten":"Hai","ma":"hai","logoUrl":"","mauChinh":"","tinhNang":[],"gioiHanUser":0,"active":true,"hanDung":"","ghiChu":"",` +
		`"ngayTao":"","email":"","sdt":"","dungSpDezon":false,"soUser":0,"phanLoai":"","khachHang":"","nguoiPhuTrach":"lan.dezon",` +
		`"nguoiPhuTrachTen":"Nguyễn Lan","trangThaiDk":"","duyetLuc":"2026-12-01T00:00:00+00:00"}]`
	if got := js(t, ds); got != want {
		t.Errorf("danh sách\n Go:  %s\n cần: %s", got, want)
	}
}

// Gói công ty mới theo hạng mục (Quản trị Dezon Pro): đăng ký tự phục vụ nhận đúng tính năng, giới hạn tài khoản, trần quyền.
type pkgStub struct {
	pkg   contracts.NewCompanyPkg
	err   error
	loais []string
}

func (p *pkgStub) NewCompanyPkg(_ context.Context, loai string) (contracts.NewCompanyPkg, error) {
	p.loais = append(p.loais, loai)
	return p.pkg, p.err
}

type ceilStub struct {
	err    error
	ids    []any
	grants []any
	cts    []any
	feats  []string
}

func (c *ceilStub) CeilingFeatures(any) []string { return c.feats }

func (c *ceilStub) SetCompanyCeiling(ctx context.Context, id any, grants any) error {
	c.ids, c.grants, c.cts = append(c.ids, id), append(c.grants, grants), append(c.cts, tenant.TenantID(ctx))
	return c.err
}

func TestRegisterGoiTheoLoai(t *testing.T) {
	grants := omap.Of("qs", omap.Of("view", true))
	repo := newDkRepo()
	s, cr, _ := newDkSvc(repo)
	ps := &pkgStub{pkg: contracts.NewCompanyPkg{TinhNang: []string{"qs", " ", " mua-hang "}, GioiHanUser: 3, Quyen: grants}}
	cs := &ceilStub{}
	s.SetNewCompanyDefaulter(ps)
	s.ceiling = cs
	if _, err := s.Register(context.Background(), regBody("phanLoai", "ncc")); err != nil {
		t.Fatal(err)
	}
	if len(ps.loais) != 1 || ps.loais[0] != "ncc" {
		t.Errorf("đọc gói theo hạng mục %v", ps.loais)
	}
	if r := repo.inserted; r.Val("tinh_nang") != "qs,mua-hang" || r.Val("gioi_han_user") != float64(3) || r.Val("phan_loai") != "ncc" {
		t.Errorf("dòng chèn %s", js(t, r))
	}
	if len(cs.ids) != 1 || cs.ids[0] != "CT-NEW" || cs.grants[0] != any(grants) || cs.cts[0] != "CT-NEW" {
		t.Errorf("trần quyền: id %v, ngữ cảnh %v, grants %v", cs.ids, cs.cts, cs.grants)
	}
	if len(cr.calls) != 1 {
		t.Errorf("tạo tài khoản %v", cr.calls)
	}
}

// Loại có trần quyền riêng: tính năng công ty suy từ trần, không lấy danh sách cũ còn lưu trong gói.
func TestRegisterTinhNangTheoTran(t *testing.T) {
	repo := newDkRepo()
	s, _, _ := newDkSvc(repo)
	s.newCompany = &pkgStub{pkg: contracts.NewCompanyPkg{TinhNang: []string{"boc", "hr"}, Quyen: omap.Of("qs", omap.Of("sanpham", []any{"view"}))}}
	s.ceiling = &ceilStub{feats: []string{"sanpham"}}
	if _, err := s.Register(context.Background(), regBody()); err != nil {
		t.Fatal(err)
	}
	if got := repo.inserted.Val("tinh_nang"); got != "sanpham" {
		t.Errorf("tinh_nang = %v, cần sanpham", got)
	}
}

func TestRegisterGoiKhongTran(t *testing.T) {
	repo := newDkRepo()
	s, _, _ := newDkSvc(repo)
	cs := &ceilStub{}
	s.newCompany, s.ceiling = &pkgStub{}, cs
	if _, err := s.Register(context.Background(), regBody()); err != nil {
		t.Fatal(err)
	}
	// gói trống: đủ tính năng, 10 tài khoản; Quyen nil -> không đặt trần quyền
	if r := repo.inserted; r.Val("tinh_nang") != "" || r.Val("gioi_han_user") != float64(10) {
		t.Errorf("dòng chèn %s", js(t, r))
	}
	if len(cs.ids) != 0 {
		t.Errorf("Quyen nil mà vẫn đặt trần quyền %v", cs.ids)
	}
}

func TestRegisterGoiLoi(t *testing.T) {
	repo := newDkRepo()
	s, cr, au := newDkSvc(repo)
	cs := &ceilStub{}
	s.newCompany, s.ceiling = &pkgStub{err: apperr.New("đọc mặc định lỗi")}, cs
	if _, err := s.Register(context.Background(), regBody()); err == nil || err.Error() != "đọc mặc định lỗi" {
		t.Errorf("lỗi đọc gói: %v", err)
	}
	if repo.inserted != nil || len(cr.calls) != 0 || len(cs.ids) != 0 || len(au.calls) != 0 {
		t.Error("đọc gói lỗi thì không được tạo công ty")
	}

	repo = newDkRepo()
	s, _, au = newDkSvc(repo)
	s.newCompany = &pkgStub{pkg: contracts.NewCompanyPkg{Quyen: omap.Of()}}
	s.ceiling = &ceilStub{err: apperr.New("ghi trần quyền lỗi")}
	if _, err := s.Register(context.Background(), regBody()); err == nil || err.Error() != "ghi trần quyền lỗi" {
		t.Errorf("lỗi trần quyền: %v", err)
	}
	if len(au.calls) != 0 {
		t.Error("trần quyền lỗi thì không ghi nhật ký đăng ký")
	}
}
