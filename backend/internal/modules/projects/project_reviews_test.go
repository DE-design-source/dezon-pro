package projects

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// daRepo: coRepo (dự án theo công ty; công ty chính "A") + dòng duyệt dự án trong bộ nhớ.
type daRepo struct {
	coRepo
	main  string
	rv    []*omap.Map // mọi công ty, có cong_ty_id
	seq   float64
	thieu error // lỗi của mọi lệnh trên bảng duyệt
	nPeer int   // số lệnh đọc dự án chung
}

func (r *daRepo) MainCompanyID(context.Context) (string, error) { return r.main, nil }
func (r *daRepo) CompanyName(_ context.Context, id any) (string, error) {
	return "Cty " + jsval.S(id), nil
}
func (r *daRepo) ActiveSuperIDs(context.Context) ([]any, error) { return []any{"s1", "s2"}, nil }
func (r *daRepo) RequesterID(_ context.Context, ct any, u string) (any, error) {
	return "id:" + u + "@" + jsval.S(ct), nil
}

func (r *daRepo) khop(ctx context.Context, filter string) []*omap.Map {
	out := []*omap.Map{}
	for _, x := range r.rv {
		if ct := r.co(ctx); (ct == "" || jsval.S(x.Val("cong_ty_id")) == ct) && khop(x, daRvLoc(filter)) {
			out = append(out, x)
		}
	}
	return out
}
func (r *daRepo) DaReviews(ctx context.Context, filter string, limit int) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, x := range r.khop(ctx, filter) {
		if limit > 0 && len(out) == limit {
			break
		}
		out = append(out, x.Clone())
	}
	return out, r.thieu
}
func (r *daRepo) InsertDaReview(ctx context.Context, row *omap.Map) error {
	r.seq++
	r.rv = append(r.rv, row.Clone().Set("id", r.seq).Set("cong_ty_id", r.co(ctx)))
	return r.thieu
}
func (r *daRepo) UpdateDaReviews(ctx context.Context, filter string, patch *omap.Map) ([]*omap.Map, error) {
	xs := r.khop(ctx, filter)
	for _, x := range xs {
		patch.Each(func(k string, v any) { x.Set(k, v) })
	}
	return xs, r.thieu
}
func (r *daRepo) RemoveDaReviews(ctx context.Context, filter string) error {
	xs := r.khop(ctx, filter)
	r.rv = slices.DeleteFunc(r.rv, func(x *omap.Map) bool { return slices.Contains(xs, x) })
	return r.thieu
}
func (r *daRepo) LockProject(ctx context.Context, ma string) (*omap.Map, error) {
	rows, err := r.FindProject(ctx, ma)
	if len(rows) == 0 {
		return nil, err
	}
	return rows[0], err
}
func (r *daRepo) CompanyProjectCodes(_ context.Context, ct any) ([]string, error) {
	out := []string{}
	for _, p := range r.projs[jsval.S(ct)] {
		out = append(out, jsval.S(p.Val("ma_da")))
	}
	return out, nil
}
func (r *daRepo) LineCounts(_ context.Context, codes []string) (map[string]int, error) {
	return map[string]int{"BB1": 3}, nil
}
func (r *daRepo) ApprovedProjectRefs(context.Context) ([]*omap.Map, error) {
	r.nPeer++
	out := []*omap.Map{}
	for _, x := range r.rv {
		if khop(x, "loai=eq.da&trang_thai=eq.approved") {
			out = append(out, x.Clone())
		}
	}
	return out, r.thieu
}
func (r *daRepo) PeerProjects(_ context.Context, codes []string) ([]*omap.Map, error) {
	r.nPeer++
	out := []*omap.Map{}
	for _, co := range []string{"A", "B", "C"} {
		for _, p := range r.projs[co] {
			if slices.Contains(codes, jsval.S(p.Val("ma_da"))) {
				out = append(out, p.Clone().Set("cong_ty_id", co))
			}
		}
	}
	return out, nil
}
func (r *daRepo) DeleteProject(ctx context.Context, maDA any) error {
	co := r.co(ctx)
	r.projs[co] = slices.DeleteFunc(r.projs[co], func(p *omap.Map) bool { return p.Val("ma_da") == maDA })
	return nil
}

// ListProjects không có công ty (super chưa chọn): mọi dự án.
func (r *daRepo) ListProjects(ctx context.Context) ([]*omap.Map, error) {
	if r.co(ctx) != "" {
		return r.coRepo.ListProjects(ctx)
	}
	return append(append(slices.Clone(r.projs["A"]), r.projs["B"]...), r.projs["C"]...), nil
}
func (r *daRepo) ListProjectBriefs(ctx context.Context) ([]*omap.Map, error) {
	return r.ListProjects(ctx)
}

// daShare: cấu hình chia sẻ theo công ty của ctx (công ty chính / không có = nil).
type daShare map[string]*contracts.DezonShare

func (f daShare) ShareOf(ctx context.Context) (*contracts.DezonShare, error) {
	return f[coOf(ctx)], nil
}

// daSvc: công ty chính A (DZ1), B (BB1, BB2), C (CC1). C được chia sẻ dự án theo mode.
func daSvc(mode string) (*Service, *daRepo, *rvNotifier) {
	r := &daRepo{main: "A", coRepo: coRepo{fakeRepo: &fakeRepo{},
		projs: map[string][]*omap.Map{"A": {zzProj("DZ1", "ZZ Dezon")}, "B": {zzProj("BB1", "ZZ Nhà B"), zzProj("BB2", "ZZ Nhà B2")},
			"C": {zzProj("CC1", "ZZ Nhà C")}},
		data: map[string][]*omap.Map{}}}
	nt := &rvNotifier{}
	s := New(Deps{Repo: r, Lines: &stubLines{lines: []any{}}, Catalog: &stubCatalog{}, Notifier: nt,
		Share: daShare{"B": zzShare("none"), "C": zzShare(mode, "DZ1")}})
	return s, r, nt
}

// daCtx: 1 request mới (bộ đệm riêng) của tài khoản role ở công ty ct.
func daCtx(ct, role string) (context.Context, *actor.Actor) {
	a := &actor.Actor{UID: "u-" + ct + role, U: "zz_" + ct, R: role, CT: ct}
	return reqcache.With(actor.With(tenant.With(context.Background(), tenant.Ctx{UID: a.UID, Role: role, CongTyID: ct}), a)), a
}

// Vòng trạng thái: gửi -> chờ -> từ chối -> gửi lại -> duyệt -> gỡ; thông báo đúng người, refId = mã dự án.
func TestProjectReviewStates(t *testing.T) {
	s, r, nt := daSvc("none")
	gui := func() (*omap.Map, error) { c, a := daCtx("B", "user"); return s.RequestListProject(c, a, "BB1") }
	rut := func() (*omap.Map, error) { c, a := daCtx("B", "user"); return s.CancelListProject(c, a, "BB1", "") }
	duyet := func(ok bool, note string) (*omap.Map, error) {
		c, a := daCtx("B", "super")
		return s.ResolveProjectReview(c, a, "BB1", ok, note)
	}
	st := func() string {
		c, a := daCtx("B", "admin")
		list, err := s.GetProjectsFor(c, a)
		if err != nil {
			t.Fatal(err)
		}
		p := jsval.AsMap(list[0])
		if k := p.Keys(); k[len(k)-1] != "duyetDS" {
			t.Fatalf("duyetDS không ở cuối: %v", k)
		}
		return njs(p.Val("duyetDS"))
	}
	muon := func(what string, err error, code int) {
		t.Helper()
		if appStatus(err) != code {
			t.Fatalf("%s: %v, cần %d", what, err, code)
		}
	}
	if got := st(); got != `{"trangThai":"","lyDo":""}` {
		t.Fatalf("chưa gửi: %s", got)
	}
	_, err := duyet(true, "")
	muon("duyệt khi chưa gửi", err, 404)
	if x, err := gui(); err != nil || njs(x) != `{"trangThai":"cho"}` {
		t.Fatalf("gửi: %s %v", njs(x), err)
	}
	if len(nt.got) != 2 || nt.got[0].kind != "da_cho_duyet" || !strings.Contains(nt.got[0].body, "ZZ Nhà B") || !strings.Contains(nt.got[0].body, "Cty B") {
		t.Fatalf("báo super: %+v", nt.got)
	}
	_, err = gui()
	muon("gửi khi đang chờ", err, 409)
	_, err = duyet(false, " ")
	muon("từ chối thiếu lý do", err, 400)
	_, err = duyet(false, strings.Repeat("đ", 501))
	muon("lý do quá dài", err, 400)
	if _, err = duyet(false, "Thiếu ảnh"); err != nil {
		t.Fatal(err)
	}
	if got := st(); got != `{"trangThai":"tuChoi","lyDo":"Thiếu ảnh"}` {
		t.Fatalf("từ chối: %s", got)
	}
	if x := nt.got[len(nt.got)-1]; x.kind != "da_tu_choi" || x.uid != "id:zz_B@B" || !strings.Contains(x.body, "Thiếu ảnh") {
		t.Fatalf("báo từ chối: %+v", x)
	}
	_, err = duyet(true, "")
	muon("duyệt dự án đã từ chối", err, 409)
	_, err = duyet(false, "x")
	muon("từ chối lần 2", err, 409)
	if _, err = gui(); err != nil {
		t.Fatalf("gửi lại: %v", err)
	}
	if got := st(); got != `{"trangThai":"cho","lyDo":""}` || len(r.rv) != 1 {
		t.Fatalf("gửi lại: %s, %d dòng", got, len(r.rv))
	}
	if x, err := duyet(true, ""); err != nil || x.Val("trangThai") != "daDuyet" {
		t.Fatalf("duyệt: %s %v", njs(x), err)
	}
	if x := nt.got[len(nt.got)-1]; x.kind != "da_duyet" {
		t.Fatalf("báo duyệt: %+v", x)
	}
	_, err = duyet(true, "")
	muon("duyệt lần 2", err, 409)
	_, err = gui()
	muon("gửi khi đã duyệt", err, 409)
	c0, a0 := daCtx("B", "user") // màn hình còn hiện "chờ" mà dự án vừa được duyệt: rút không được gỡ dự án
	_, err = s.CancelListProject(c0, a0, "BB1", "cho")
	muon("rút theo trạng thái cũ", err, 409)
	if len(r.rv) != 1 {
		t.Fatal("rút theo trạng thái cũ mà mất dòng duyệt")
	}
	if x, err := duyet(false, "Sai ảnh"); err != nil || x.Val("trangThai") != "tuChoi" {
		t.Fatalf("gỡ: %s %v", njs(x), err)
	}
	for range 2 { // rút lần 2 không lỗi
		if x, err := rut(); err != nil || njs(x) != `{"trangThai":""}` {
			t.Fatalf("rút: %s %v", njs(x), err)
		}
	}
	if len(r.rv) != 0 {
		t.Fatalf("rút xong còn dòng: %v", r.rv)
	}
}

// Ai được làm gì: dự án công ty khác 404, công ty chính 400, không phải super 403, tài khoản mặc định "Ẩn" chỉ gửi dự án mình thấy.
func TestProjectReviewDenied(t *testing.T) {
	s, r, _ := daSvc("none")
	muon := func(what string, err error, code int) {
		t.Helper()
		if appStatus(err) != code {
			t.Errorf("%s: %v, cần %d", what, err, code)
		}
	}
	c, a := daCtx("C", "admin")
	_, err := s.RequestListProject(c, a, "BB1")
	muon("gửi dự án công ty khác", err, 404)
	_, err = s.CancelListProject(c, a, "BB1", "")
	muon("rút dự án công ty khác", err, 404)
	_, err = s.RequestListProject(c, a, " ")
	muon("thiếu mã", err, 400)
	c, a = daCtx("A", "super")
	_, err = s.RequestListProject(c, a, "DZ1")
	muon("công ty chính", err, 400)
	c, a = daCtx("", "super")
	_, err = s.RequestListProject(c, a, "BB1")
	muon("chưa chọn công ty", err, 400)
	c, a = daCtx("B", "admin")
	if _, err = s.RequestListProject(c, a, "BB1"); err != nil {
		t.Fatal(err)
	}
	_, err = s.ResolveProjectReview(c, a, "BB1", true, "")
	muon("admin tự duyệt", err, 403)
	c, a = daCtx("C", "super")
	_, err = s.ResolveProjectReview(c, a, "BB1", true, "")
	muon("duyệt nhầm công ty", err, 404)
	if len(r.rv) != 1 || r.rv[0].Val("trang_thai") != "pending" {
		t.Fatalf("dòng duyệt bị đổi: %v", r.rv)
	}
	// mức mặc định "Ẩn": BB2 không do mình tạo, không có dòng -> như không có
	s.access = statAccess{itemAccess: itemAccess{tabs: "*"}, rules: coCo{statHider{fakeNcc{viewer: "zz_B"}}, true}}
	r.projs["B"][0].Set("nguoi_tao", "zz_b")
	c, a = daCtx("B", "user")
	_, err = s.RequestListProject(c, a, "BB2")
	muon("dự án không được thấy", err, 404)
	if _, err = s.CancelListProject(c, a, "BB1", ""); err != nil {
		t.Errorf("dự án mình tạo: %v", err)
	}
}

// Route: gửi cần quyền sửa dự án; GET chỉ admin / super; duyệt chỉ super.
func TestProjectReviewRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	g := func(tab string, acts ...any) *omap.Map { return omap.Of("qs", omap.Of(tab, acts)) }
	for _, c := range []struct {
		name, role, method, path string
		grant                    *omap.Map
		want                     int
	}{
		{"nhân viên sửa được dự án", "user", "POST", "/projects/BB1/list-request", g("duan", "view", "edit"), 200},
		{"nhân viên chỉ xem", "user", "POST", "/projects/BB1/list-request", g("duan", "view"), 403},
		{"nhân viên chỉ xem, rút", "user", "DELETE", "/projects/BB1/list-request", g("duan", "view"), 403},
		{"nhân viên xem hàng chờ", "user", "GET", "/project-reviews", g("duan", "view", "edit"), 403},
		{"admin xem hàng chờ", "admin", "GET", "/project-reviews", nil, 200},
		{"admin duyệt", "admin", "POST", "/project-reviews/resolve", nil, 403},
	} {
		s, _, _ := daSvc("none")
		s.access = legacyAccess{grant: c.grant}
		e := gin.New()
		cx, a := daCtx("B", c.role)
		e.Use(func(x *gin.Context) { x.Request = x.Request.WithContext(cx); actor.Set(x, a) })
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(c.method, "/api/v1"+c.path, strings.NewReader(`{}`)))
		if w.Code != c.want {
			t.Errorf("%s: %d %s, cần %d", c.name, w.Code, w.Body.String(), c.want)
		}
	}
}

// Hàng chờ: chờ duyệt trước, tên đọc từ dự án đang có, dòng mồ côi bị bỏ, chỉ công ty của phiên; duyet chỉ super.
func TestProjectReviewList(t *testing.T) {
	s, r, _ := daSvc("none")
	rv := func(ma, st string) *omap.Map {
		return omap.Of("id", 9.0, "loai", "da", "cong_ty_id", "B", "khoa", ma, "ten", "tên cũ", "trang_thai", st, "nguoi_gui", "zz_B", "created_at", "t1")
	}
	r.rv = []*omap.Map{rv("BB2", "approved"), rv("MAT", "pending"), rv("BB1", "pending")}
	r.projs["B"][0].Set("dia_chi", "Số 1 Phố Kín, Hà Nội")
	c, a := daCtx("B", "admin")
	x, err := s.ListProjectReviews(c, a)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"items":[{"maDA":"BB1","ten":"ZZ Nhà B","khuVuc":"Hà Nội","nSP":3,"trangThai":"cho","lyDo":"","nguoiGui":"zz_B","ngayGui":"t1",` +
		`"nguoiDuyet":"","ngayDuyet":""},{"maDA":"BB2","ten":"ZZ Nhà B2","khuVuc":"Hà Nội","nSP":0,"trangThai":"daDuyet","lyDo":"",` +
		`"nguoiGui":"zz_B","ngayGui":"t1","nguoiDuyet":"","ngayDuyet":""}],"duyet":false}`
	if njs(x) != want {
		t.Fatalf("hàng chờ:\n got  %s\n want %s", njs(x), want)
	}
	c, a = daCtx("C", "super")
	if x, err = s.ListProjectReviews(c, a); err != nil || njs(x) != `{"items":[],"duyet":true}` {
		t.Fatalf("công ty khác: %s %v", njs(x), err)
	}
	// nhiều dòng đã xử lý hơn giới hạn: dòng chờ duyệt vẫn còn trong danh sách
	r.rv = nil
	for range daRvListMax + 1 {
		r.rv = append(r.rv, rv("BB2", "approved"))
	}
	r.rv = append(r.rv, rv("BB1", "pending"))
	c, a = daCtx("B", "super")
	if x, err = s.ListProjectReviews(c, a); err != nil || jsval.S(jsval.Get(jsval.AsArray(x.Val("items"))[0], "maDA")) != "BB1" {
		t.Fatalf("dòng chờ bị đẩy ra ngoài: %v", err)
	}
}

// duyetDS: công ty chính không có khoá; super chưa chọn công ty: chỉ dự án của công ty khác công ty chính; chưa migrate / chưa có công ty
// chính: như trước N63.
func TestDuyetDSKey(t *testing.T) {
	coKhoa := func(s *Service, ct, role string) string {
		c, a := daCtx(ct, role)
		list, err := s.GetProjectsFor(c, a)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, p := range list {
			if jsval.AsMap(p).Has("duyetDS") {
				out = append(out, jsval.S(jsval.Get(p, "maDA")))
			}
		}
		return strings.Join(out, ",")
	}
	s, r, _ := daSvc("none")
	for _, x := range [][3]string{{"A", "admin", ""}, {"B", "user", "BB1,BB2"}, {"", "super", "BB1,BB2,CC1"}} {
		if got := coKhoa(s, x[0], x[1]); got != x[2] {
			t.Errorf("%v: %q", x, got)
		}
	}
	r.thieu = errors.New(`DB GET duyet_dezon -> 404 {"message":"relation \"dezon_reviews\" does not exist"}`)
	if got := coKhoa(s, "B", "user"); got != "" {
		t.Errorf("chưa có bảng: %q", got)
	}
	r.thieu, r.main = nil, ""
	if got := coKhoa(s, "B", "user"); got != "" {
		t.Errorf("chưa có công ty chính: %q", got)
	}
}

// Dự án chung: ai thấy, chỉ khoá được phép, trùng mã thì dự án của mình thắng, xoá dự án / dòng mồ côi / đổi chủ thì hết, ghi 403.
func TestPeerProjects(t *testing.T) {
	s, r, _ := daSvc("selected")
	duyet := func(co, ma string) {
		r.seq++
		r.rv = append(r.rv, omap.Of("id", r.seq, "loai", "da", "cong_ty_id", co, "khoa", ma, "ten", "x", "trang_thai", "approved"))
	}
	duyet("B", "BB1")
	duyet("B", "CC1") // công ty B ghi mã của C: không đúng công ty sở hữu
	duyet("B", "MAT") // dự án đã xoá
	r.projs["B"][0].Set("dia_chi", "Số 9 ngõ Kín, Đống Đa, Hà Nội").Set("ghi_chu", "GHICHU").Set("ma_bao_gia", "MBG").Set("vat_pct", 8.0).
		Set("ten_ban_nhap", "NHAP").Set("nguoi_tao", "NGUOITAO")
	r.data["B"] = []*omap.Map{
		omap.Of("ma_da", "BB1", "khoa", "anhDuAn", "gia_tri", []any{"https://x/1.jpg", omap.Of("url", "https://x/2.jpg", "phong", "Bếp", "ghiChu", "LOANH")}),
		omap.Of("ma_da", "BB1", "khoa", "nccDezon", "gia_tri", []any{omap.Of("ten", "NCC A", "link", "https://noibo.vn/x", "moTa", "0912", "sdt", "0913")}),
		omap.Of("ma_da", "BB1", "khoa", "spDezon", "gia_tri", []any{omap.Of("ten", "Đèn", "link", "https://shop.dezon.vn/d", "gia", 999.0)}),
		omap.Of("ma_da", "BB1", "khoa", "nccThem", "gia_tri", []any{omap.Of("ten", "NCC Tay", "at", "t", "sdt", "0914")}),
		omap.Of("ma_da", "BB1", "khoa", "phanTho", "gia_tri", []any{omap.Of("ten", "PHANTHO")}),
		omap.Of("ma_da", "BB1", "khoa", "boqFiles", "gia_tri", []any{omap.Of("url", "BOQ")}),
		omap.Of("ma_da", "BB1", "khoa", "mhPay", "gia_tri", omap.Of("NCC", 777.0)),
	}
	thay := func(ct string) ([]any, string) {
		c, a := daCtx(ct, "admin")
		list, err := s.GetProjectsFor(c, a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := s.BootstrapFor(c, a, nil)
		if err != nil || njs(b.Val("projects")) != njs(list) {
			t.Fatalf("%s: bootstrap khác GET /projects: %v", ct, err)
		}
		return list, strings.Join(codesOf(list), ",")
	}
	if _, got := thay("B"); got != "BB1,BB2" {
		t.Errorf("B: %s", got)
	}
	if _, got := thay("A"); got != "DZ1,BB1" {
		t.Errorf("công ty chính: %s", got)
	}
	r.nPeer = 0
	list, got := thay("C")
	if got != "CC1,DZ1,BB1" || r.nPeer != 2 {
		t.Fatalf("C: %s, %d lệnh đọc dự án chung (cần 2 mỗi request)", got, r.nPeer)
	}
	p := jsval.AsMap(list[2])
	if tail := strings.Join(p.Keys()[p.Len()-4:], ","); tail != "dungChung,phanChiaSe,hienBangDK,duAnChung" || p.Has("duyetDS") {
		t.Errorf("khoá cuối: %v", p.Keys())
	}
	if njs(p.Val("phanChiaSe")) != `{"gia":false,"von":false,"khach":false,"boc":true,"anh":true,"taiLieu":false}` || p.Val("hienBangDK") != false {
		t.Errorf("phanChiaSe: %s", njs(p))
	}
	if p.Val("ten") != "ZZ Nhà B" || p.Val("diaChi") != "Hà Nội" {
		t.Errorf("tên / khu vực: %s", njs(p))
	}
	for _, x := range []string{"Ông Khách", "0909", "Kín", "Đống Đa", "GHICHU", "MBG", "NHAP", "NGUOITAO"} {
		if strings.Contains(njs(p), x) {
			t.Errorf("lộ %q: %s", x, njs(p))
		}
	}
	c, a := daCtx("C", "admin")
	d, err := s.GetProjDataFor(c, a, "BB1")
	if err != nil {
		t.Fatal(err)
	}
	if njs(d) != `{"anhDuAn":["https://x/1.jpg",{"url":"https://x/2.jpg","phong":"Bếp"}],"nccDezon":[{"ten":"NCC A"}],`+
		`"spDezon":[{"ten":"Đèn","link":"https://shop.dezon.vn/d"}],"nccThem":[{"ten":"NCC Tay"}],"_an":["von","giaNCC","pt","ban"]}` {
		t.Errorf("dữ liệu rời: %s", njs(d))
	}
	_, err = s.SetProjDataFor(c, a, "BB1", "anhDuAn", []any{})
	if appStatus(err) != http.StatusForbidden || err.Error() != contracts.MsgPeerShareRO {
		t.Errorf("ghi: %v", err)
	}
	for _, x := range []string{"CC1", "MAT", "BB2"} {
		if _, _, ok, _ := s.SharedProject(c, a, x); ok {
			t.Errorf("mở được %s", x)
		}
	}
	// chế độ none: không thấy, không mở được, ghi như dự án không có
	s.share = daShare{"C": zzShare("none")}
	if _, got := thay("C"); got != "CC1" {
		t.Errorf("none: %s", got)
	}
	c, a = daCtx("C", "admin")
	if _, _, ok, _ := s.SharedProject(c, a, "BB1"); ok {
		t.Error("none mà mở được")
	}
	// chưa ai cấu hình chia sẻ (Unset): không có dự án Dezon nhưng vẫn thấy dự án chung
	un := zzShare("none")
	un.Unset = true
	s.share = daShare{"C": un}
	if _, got := thay("C"); got != "CC1,BB1" {
		t.Errorf("chưa cấu hình: %s", got)
	}
	c, a = daCtx("C", "admin")
	if _, _, ok, _ := s.SharedProject(c, a, "BB1"); !ok {
		t.Error("chưa cấu hình mà không mở được")
	}
	// tài khoản bị giới hạn theo thương hiệu không thấy dự án chung
	s.share = daShare{"C": zzShare("all")}
	s.access = statAccess{itemAccess: itemAccess{tabs: "*"}, rules: coCo{statHider{fakeNcc{viewer: "zz_C"}}, true}}
	c, a = daCtx("C", "user")
	if l, err := s.GetProjectsFor(c, a); err != nil || len(l) != 0 {
		t.Errorf("mặc định Ẩn: %v %v", codesOf(l), err)
	}
	s.access = nil
	// xoá dự án: dòng duyệt đi theo, công ty khác hết thấy
	c, a = daCtx("B", "admin")
	if _, err := s.DeleteProjectFor(c, a, "BB1"); err != nil {
		t.Fatal(err)
	}
	if n := len(r.rv); n != 2 {
		t.Errorf("còn %d dòng duyệt, cần 2", n)
	}
	if _, got := thay("C"); got != "CC1,DZ1" {
		t.Errorf("sau khi xoá: %s", got)
	}
}

func TestKhuVucOf(t *testing.T) {
	for in, want := range map[string]string{"Số 1 Phố Huế, Hai Bà Trưng, Hà Nội": "Hà Nội", "Đà Nẵng": "Đà Nẵng", "12 Nguyễn Trãi": "", "": "",
		"Thủ Đức, Quận 9, ": "Quận 9", "Hà Nội, 0912 345 678": "", "Vinhomes Ocean Park, Số 12 ngõ 5": "",
		"Hà Nội, 12 Nguyễn Trãi": "", "TP HCM, p. 12": "p. 12", "Huế, " + strings.Repeat("ghi chú ", 10): ""} {
		if got := khuVucOf(in); got != want {
			t.Errorf("%q -> %q, cần %q", in, got, want)
		}
	}
}
