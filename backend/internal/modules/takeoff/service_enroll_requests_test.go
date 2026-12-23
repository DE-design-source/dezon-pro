package takeoff

import (
	"context"
	"errors"
	"math"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeTyper: loại công ty theo id.
type fakeTyper map[string]string

func (f fakeTyper) CompanyType(_ context.Context, id any) (string, bool, error) {
	l, ok := f[jsval.Str(id)]
	return l, ok, nil
}

type sentNotif struct{ ct, uid, kind, body string }

type fakeNotif struct{ sent []sentNotif }

func (f *fakeNotif) Notify(ctx context.Context, uid any, kind, title, body string, refID any) {
	f.sent = append(f.sent, sentNotif{jsval.Str(tenant.TenantID(ctx)), jsval.Str(uid), kind, body})
}

// fakeEnroll: kho phiếu trong bộ nhớ, lọc theo công ty của ctx như bảng thuộc công ty.
type fakeEnroll struct {
	rows   []*omap.Map
	nextID float64
	upCts  []string // công ty của ctx mỗi lần UpdateEnroll
}

func (f *fakeEnroll) InsertEnroll(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	f.nextID++
	r := row.Clone().Set("id", f.nextID).Set("cong_ty_id", tenant.TenantID(ctx))
	f.rows = append(f.rows, r)
	return r.Clone(), nil
}

func (f *fakeEnroll) mine(ctx context.Context, r *omap.Map) bool {
	ct := tenant.TenantID(ctx)
	return ct == nil || jsval.Str(ct) == jsval.Str(r.Val("cong_ty_id"))
}

func (f *fakeEnroll) PendingEnroll(ctx context.Context, kind, maDA, maSP string) (bool, error) {
	for _, r := range f.rows {
		if f.mine(ctx, r) && r.Val("loai") == kind && r.Val("ma_du_an") == maDA && r.Val("ma_sp") == maSP && r.Val("trang_thai") == "pending" {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeEnroll) ListEnroll(ctx context.Context, status, kind string, limit int, all bool) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for i := len(f.rows) - 1; i >= 0; i-- {
		r := f.rows[i]
		if (all || f.mine(ctx, r)) && (status == "" || r.Val("trang_thai") == status) && (kind == "" || r.Val("loai") == kind) {
			out = append(out, r.Clone())
		}
	}
	return out, nil
}

func (f *fakeEnroll) EnrollByID(_ context.Context, id string) (*omap.Map, error) {
	for _, r := range f.rows {
		if jsval.Str(r.Val("id")) == id {
			return r.Clone(), nil
		}
	}
	return nil, nil
}

func (f *fakeEnroll) UpdateEnroll(ctx context.Context, id string, pendingOnly bool, patch *omap.Map) ([]*omap.Map, error) {
	f.upCts = append(f.upCts, jsval.Str(tenant.TenantID(ctx)))
	for _, r := range f.rows {
		if jsval.Str(r.Val("id")) == id && f.mine(ctx, r) && (!pendingOnly || r.Val("trang_thai") == "pending") {
			patch.Each(func(k string, v any) { r.Set(k, v) })
			return []*omap.Map{r.Clone()}, nil
		}
	}
	return nil, nil
}

func (f *fakeEnroll) ActiveSuperIDs(context.Context) ([]any, error) { return []any{"s1", "s2"}, nil }

func (f *fakeEnroll) UserName(_ context.Context, uid any) (string, error) {
	return map[string]string{"n1": "Nhà cung cấp Một", "s1": "Super Một"}[jsval.Str(uid)], nil
}

func (f *fakeEnroll) CompanyNames(_ context.Context, ids []string) (map[string]string, error) {
	return map[string]string{"B": "NCC B", "C": "Công ty C"}, nil
}

func (f *fakeEnroll) ProjectNames(ctx context.Context, codes []string) (map[string]string, error) {
	if jsval.Str(tenant.TenantID(ctx)) == "A" {
		return map[string]string{"DZ1": "Biệt thự Dezon"}, nil
	}
	return map[string]string{}, nil
}

// ctxLines: dòng bóc tách giả ghi lại công ty của ctx khi thêm dòng.
type ctxLines struct {
	*fakeRepo
	insCts []string
	insErr error
}

func (r *ctxLines) InsertLine(ctx context.Context, row *omap.Map) ([]*omap.Map, error) {
	r.insCts = append(r.insCts, jsval.Str(tenant.TenantID(ctx)))
	if r.insErr != nil {
		return nil, r.insErr
	}
	return r.fakeRepo.InsertLine(ctx, row)
}

type gdFix struct {
	s     *Service
	lines *ctxLines
	en    *fakeEnroll
	nt    *fakeNotif
	ck    *chuaDuyet
}

// zzGd: công ty B là nhà cung cấp, C là công ty thường; DZ1 là dự án của công ty A được chia sẻ.
func zzGd() gdFix { return zzGdAcc(nil) }

// zzGdAcc: như zzGd, có phân quyền acc (nil = không kiểm).
func zzGdAcc(acc contracts.AccessChecker) gdFix {
	f := gdFix{lines: &ctxLines{fakeRepo: &fakeRepo{}}, en: &fakeEnroll{}, nt: &fakeNotif{}, ck: &chuaDuyet{ma: map[string]bool{"SP_CHO": true}}}
	f.s = New(Deps{Repo: f.lines, Perms: stubPerms{}, Saver: &stubSaver{}, Approval: f.ck, EnrollRepo: f.en, Notifier: f.nt, Access: acc,
		CompanyTypes: fakeTyper{"B": contracts.CompanyTypeNcc, "C": "xay-dung"}})
	f.s.SetSharedOpener(fakeOpener{sh: &contracts.DezonShare{MainID: "A", Projects: "all"}})
	return f
}

func ctxCo(uid, role, ct string) (context.Context, *actor.Actor) {
	return tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: role, CongTyID: ct}), &actor.Actor{UID: uid, U: uid, R: role, CT: ct}
}

func errIs(t *testing.T, name string, err error, status int, msg string) {
	t.Helper()
	st, _ := apperr.Status(err)
	if err == nil || err.Error() != msg || st != status {
		t.Fatalf("%s: lỗi = %v (%d), cần %d %q", name, err, st, status, msg)
	}
}

func TestEnrollRequestChecks(t *testing.T) {
	f := zzGd()
	sp := omap.Of("ma", "SP1", "ten", "Lavabo", "thuongHieu", "Toto", "donGiaVon", 1000.0)
	cctx, ca := ctxCo("c1", "admin", "C")
	_, err := f.s.EnrollRequestFor(cctx, ca, "DZ1", sp, 1.0)
	errIs(t, "công ty không phải nhà cung cấp", err, 403, msgGdChiNcc)

	bctx, ba := ctxCo("n1", "staff", "B")
	_, err = f.s.EnrollRequestFor(bctx, ba, "BB1", sp, 1.0)
	errIs(t, "dự án của chính công ty", err, 400, msgGdKhongCan)
	_, err = f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ten", "x"), 1.0)
	errIs(t, "thiếu mã", err, 400, msgGdThieuMa)
	_, err = f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP_CHO"), 1.0)
	errIs(t, "sản phẩm chưa duyệt", err, 400, msgChuaDuyet)
	if len(f.en.rows) != 0 || len(f.lines.insCts) != 0 {
		t.Fatalf("lỗi mà đã ghi: %v %v", f.en.rows, f.lines.insCts)
	}

	// chưa nối CompanyTyper: không ai là nhà cung cấp
	s2 := New(Deps{Repo: &fakeRepo{}, Perms: stubPerms{}, Saver: &stubSaver{}, EnrollRepo: f.en})
	s2.SetSharedOpener(fakeOpener{sh: &contracts.DezonShare{MainID: "A", Projects: "all"}})
	_, err = s2.EnrollRequestFor(bctx, ba, "DZ1", sp, 1.0)
	errIs(t, "không có CompanyTyper", err, 403, msgGdChiNcc)

	// dự án được chia sẻ vẫn chỉ xem với đường ghi thẳng
	if _, err := f.s.AddLineFor(bctx, ba, "DZ1", sp, 1.0); err == nil || err.Error() != contracts.MsgDezonShareRO {
		t.Fatalf("ghi thẳng vào dự án chia sẻ: %v", err)
	}
}

func TestEnrollRequestCreate(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	sp := omap.Of("ma", " SP1 ", "ten", "Lavabo", "thuongHieu", "Toto", "donGiaVon", 1000.0, "tang", "Tầng 2", "khuVuc", "WC",
		"recordId", "r1", "nhom", "3.2.1")
	r, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", sp, 0.0)
	if err != nil {
		t.Fatal(err)
	}
	req := jsval.AsMap(r.Val("request"))
	want := []string{"id", "companyId", "companyName", "projectCode", "projectName", "productCode", "productName", "brand", "quantity",
		"status", "requesterName", "resolverName", "resolutionNote", "resolvedAt", "createdAt", "lineId", "costPrice", "discountPct", "salePrice", "kind"}
	if strings.Join(req.Keys(), ",") != strings.Join(want, ",") {
		t.Fatalf("khoá phiếu: %v", req.Keys())
	}
	for k, v := range map[string]any{"companyId": "B", "companyName": "NCC B", "projectCode": "DZ1", "projectName": "Biệt thự Dezon",
		"productCode": "SP1", "productName": "Lavabo", "brand": "Toto", "quantity": 1.0, "status": "pending", "requesterName": "Nhà cung cấp Một"} {
		if req.Val(k) != v {
			t.Fatalf("%s = %v, cần %v", k, req.Val(k), v)
		}
	}
	row := f.en.rows[0]
	snap := jsval.AsMap(row.Val("san_pham"))
	if row.Val("cong_ty_du_an_id") != "A" || snap.Val("tang") != "" || snap.Has("khuVuc") || snap.Has("recordId") || snap.Val("ma") != "SP1" {
		t.Fatalf("phiếu lưu: %v", row)
	}
	if len(f.nt.sent) != 2 || f.nt.sent[0].kind != kindGdCho || f.nt.sent[0].uid != "s1" ||
		!strings.Contains(f.nt.sent[0].body, "Nhà cung cấp Một (NCC B)") || !strings.Contains(f.nt.sent[0].body, "Biệt thự Dezon (DZ1)") {
		t.Fatalf("thông báo super: %+v", f.nt.sent)
	}
	_, err = f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1"), 2.0)
	errIs(t, "gửi trùng khi đang chờ", err, 409, msgGdTrung)

	// danh sách: công ty khác không thấy phiếu của B; super thấy mọi công ty
	cctx, ca := ctxCo("c1", "admin", "C")
	if l := jsval.AsArray(must2(f.s.EnrollRequests(cctx, ca, "", "")).Val("requests")); len(l) != 0 {
		t.Fatalf("công ty C thấy phiếu của B: %v", l)
	}
	sctx, sa := ctxCo("s1", "super", "")
	l := jsval.AsArray(must2(f.s.EnrollRequests(sctx, sa, "pending", "")).Val("requests"))
	if len(l) != 1 || jsval.AsMap(l[0]).Val("projectName") != "Biệt thự Dezon" {
		t.Fatalf("super xem phiếu: %v", l)
	}
	if l := jsval.AsArray(must2(f.s.EnrollRequests(sctx, sa, "approved", "")).Val("requests")); len(l) != 0 {
		t.Fatalf("lọc đã duyệt: %v", l)
	}
}

func must2(m *omap.Map, err error) *omap.Map {
	if err != nil {
		panic(err)
	}
	return m
}

func TestEnrollResolve(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	for _, ma := range []string{"SP1", "SP2"} {
		if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", ma, "ten", "Sen "+ma, "donGiaVon", 500.0), 3.0); err != nil {
			t.Fatal(err)
		}
	}
	f.nt.sent = nil
	_, err := f.s.EnrollResolve(bctx, ba, "1", true, "")
	errIs(t, "không phải super", err, 403, msgGdChiSuper)
	mctx, ma := ctxCo("m1", "staff", "B")
	ma.Mod, ma.Cts = true, []string{"B"}
	_, err = f.s.EnrollResolve(mctx, ma, "1", true, "")
	errIs(t, "Mod", err, 403, msgGdChiSuper)

	sctx, sa := ctxCo("s1", "super", "")
	_, err = f.s.EnrollResolve(sctx, sa, "1", false, "  ")
	errIs(t, "từ chối thiếu lý do", err, 400, msgGdNhapLyDo)
	_, err = f.s.EnrollResolve(sctx, sa, "1", false, strings.Repeat("ạ", 501))
	errIs(t, "lý do quá dài", err, 400, msgGdLyDoDai)
	_, err = f.s.EnrollResolve(sctx, sa, "99", true, "")
	errIs(t, "không có phiếu", err, 404, msgGdKhongThay)

	r, err := f.s.EnrollResolve(sctx, sa, "1", false, "Sai mã")
	if err != nil {
		t.Fatal(err)
	}
	req := jsval.AsMap(r.Val("request"))
	if req.Val("status") != "rejected" || req.Val("resolutionNote") != "Sai mã" || req.Val("resolverName") != "Super Một" || len(f.lines.insCts) != 0 {
		t.Fatalf("từ chối: %v, dòng %v", req, f.lines.insCts)
	}
	if len(f.nt.sent) != 1 || f.nt.sent[0] != (sentNotif{"B", "n1", kindGdTuChoi, "Sản phẩm Sen SP1 (SP1) không được duyệt ghi danh vào dự án Biệt thự Dezon (DZ1): Sai mã"}) {
		t.Fatalf("báo từ chối: %+v", f.nt.sent)
	}
	_, err = f.s.EnrollResolve(sctx, sa, "1", true, "")
	errIs(t, "đã xử lý", err, 409, msgGdDaXuLy)

	// duyệt: thêm dòng dưới công ty sở hữu dự án (A), ghi phiếu dưới công ty nhà cung cấp (B)
	f.nt.sent, f.en.upCts = nil, nil
	r, err = f.s.EnrollResolve(sctx, sa, "2", true, "")
	if err != nil {
		t.Fatal(err)
	}
	req = jsval.AsMap(r.Val("request"))
	if req.Val("status") != "approved" || req.Val("lineId") != 900.0 || strings.Join(f.lines.insCts, ",") != "A" {
		t.Fatalf("duyệt: %v, dòng thêm ở %v", req, f.lines.insCts)
	}
	for _, ct := range f.en.upCts {
		if ct != "B" {
			t.Fatalf("ghi phiếu dưới công ty %q", ct)
		}
	}
	ins := jsval.AsMap(jsval.AsArray(jsval.AsMap(f.lines.log[len(f.lines.log)-1]).Val("a"))[0])
	if ins.Val("ma_sp") != "SP2" || ins.Val("so_luong") != 3.0 || ins.Val("ma_du_an") != "DZ1" || ins.Val("tang") != "" {
		t.Fatalf("dòng thêm: %v", ins)
	}
	if len(f.nt.sent) != 1 || f.nt.sent[0].kind != kindGdDuyet || f.nt.sent[0].ct != "B" || f.nt.sent[0].uid != "n1" {
		t.Fatalf("báo duyệt: %+v", f.nt.sent)
	}
}

func TestEnrollResolveAddFails(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1"), 1.0); err != nil {
		t.Fatal(err)
	}
	sctx, sa := ctxCo("s1", "super", "")
	f.lines.insErr = errors.New(`DB POST db_bao_gia -> 409 {"code":"23503"}`)
	_, err := f.s.EnrollResolve(sctx, sa, "1", true, "")
	errIs(t, "dự án không còn", err, 404, apperr.DAMat)
	if f.en.rows[0].Val("trang_thai") != "pending" || jsval.Truthy(f.en.rows[0].Val("duyet_luc")) {
		t.Fatalf("phiếu không về chờ duyệt: %v", f.en.rows[0])
	}
	f.lines.insErr = errors.New("db hỏng")
	_, err = f.s.EnrollResolve(sctx, sa, "1", true, "")
	if err == nil || err.Error() != "db hỏng" || f.en.rows[0].Val("trang_thai") != "pending" {
		t.Fatalf("lỗi khác: %v, %v", err, f.en.rows[0])
	}
	f.lines.insErr = nil
	if _, err := f.s.EnrollResolve(sctx, sa, "1", true, ""); err != nil {
		t.Fatalf("duyệt lại: %v", err)
	}
}

// Route: duyệt chỉ super (Mod / admin bị RequireSuper chặn); 3 route khai GoRoute đúng Perm.
func TestEnrollRoutes(t *testing.T) {
	f := zzGd()
	reg := rpc.NewRegistry()
	f.s.RegisterRPC(reg)
	perms := map[string]rpc.Perm{}
	for _, g := range reg.GoRoutes() {
		perms[g.Name] = g.Perm
	}
	if perms["takeoffEnrollRequest"] != rpc.Login || perms["takeoffEnrollRequests"] != rpc.Login || perms["takeoffEnrollResolve"] != rpc.Super {
		t.Fatalf("GoRoute: %v", perms)
	}
	gin.SetMode(gin.TestMode)
	for _, a := range []*actor.Actor{{UID: "a1", U: "a1", R: "admin", CT: "B"}, {UID: "m1", U: "m1", R: "staff", CT: "B", Mod: true, Cts: []string{"B"}}} {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) })
		f.s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/enroll-requests/1/resolve", strings.NewReader(`{"approve":true}`)))
		if w.Code != 403 {
			t.Fatalf("%s duyệt qua REST: %d %s", a.U, w.Code, w.Body.String())
		}
	}
}

// gdAccess: phân quyền giả cho N67: view = được xem tab QS có dòng (super luôn được); hide = nhóm số bị ẩn; cat = hạng mục 3.2 bị
// ẩn ở mọi tab.
type gdAccess struct {
	view bool
	hide string
	cat  bool
}

func (g gdAccess) Can(_ context.Context, a *actor.Actor, _, _, _ string) (bool, error) {
	return a.IsSuper() || g.view, nil
}
func (g gdAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (g gdAccess) SecureHiddenErr(_ context.Context, a *actor.Actor, _, secure string) (bool, error) {
	return !a.IsSuper() && inList(g.hide, secure), nil
}
func (g gdAccess) CatRules(_ context.Context, a *actor.Actor, _ string) (contracts.CatRules, error) {
	if !g.cat || a.IsSuper() {
		return nil, nil
	}
	return gdCats{}, nil
}

type gdCats struct{}

func (gdCats) Can(string, string) bool                    { return true }
func (gdCats) Hidden(_, code string) bool                 { return strings.HasPrefix(code, "3.2") }
func (gdCats) Denied(string, string, string, string) bool { return false }

// Bản chụp bỏ id nội bộ của công ty nhà cung cấp khỏi extra; giữ khoá khác.
func TestEnrollSnapshotDropsIDs(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	ex := omap.Of("spId", "77", "ctId", "c9", "recordId", "r1", "lineId", "5", "nganh", "VS")
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1", "ctId", "c9", "extra", ex), 1.0); err != nil {
		t.Fatal(err)
	}
	snap := jsval.AsMap(f.en.rows[0].Val("san_pham"))
	got := jsval.AsMap(snap.Val("extra"))
	if strings.Join(got.Keys(), ",") != "nganh" || snap.Has("ctId") {
		t.Fatalf("extra lưu: %v, bản chụp %v", got, snap)
	}
	if !ex.Has("spId") {
		t.Fatal("sửa vào object client gửi")
	}
}

// Quyền theo hạng mục như AddLineFor: không được Thêm ở hạng mục nhom -> 403, không tạo phiếu.
func TestEnrollRequestCatRules(t *testing.T) {
	f := zzGdAcc(gdAccess{view: true, cat: true})
	bctx, ba := ctxCo("n1", "staff", "B")
	_, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1", "nhom", "3.2.1"), 1.0)
	errIs(t, "hạng mục bị ẩn", err, 403, catErr("create", "3.2.1").Error())
	if len(f.en.rows) != 0 || len(f.nt.sent) != 0 {
		t.Fatalf("bị chặn mà đã ghi: %v %v", f.en.rows, f.nt.sent)
	}
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1", "nhom", "3.1"), 1.0); err != nil {
		t.Fatalf("hạng mục được Thêm: %v", err)
	}
}

func TestEnrollRequestQuantity(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	for i, c := range []struct {
		in   any
		want float64
	}{{math.Inf(1), 1}, {math.Inf(-1), 1}, {math.NaN(), 1}, {-5.0, 1}, {nil, 1}, {"abc", 1}, {"2,5", 1}, {1e9, 1e9}, {3.5, 3.5}} {
		r, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "Q"+jsval.NumberToString(float64(i))), c.in)
		if err != nil {
			t.Fatalf("%v: %v", c.in, err)
		}
		if q := jsval.AsMap(r.Val("request")).Val("quantity"); q != c.want {
			t.Fatalf("%v: quantity = %v, cần %v", c.in, q, c.want)
		}
	}
	n := len(f.en.rows)
	for _, in := range []any{1e9 + 1, "1e12"} {
		_, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "QX"), in)
		errIs(t, "số lượng quá lớn", err, 400, msgGdSoLuong)
	}
	if len(f.en.rows) != n {
		t.Fatal("số lượng sai mà đã ghi phiếu")
	}
}

// Chỉ boolean true là duyệt: chuỗi "true" / "false", số 1 = không duyệt (phải có lý do, không thêm dòng).
func TestEnrollResolveApproveStrict(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1"), 1.0); err != nil {
		t.Fatal(err)
	}
	sctx, sa := ctxCo("s1", "super", "")
	for _, v := range []any{"false", "true", 1.0, "1", nil} {
		_, err := f.s.EnrollResolve(sctx, sa, "1", v, "")
		errIs(t, "approve "+jsval.S(v), err, 400, msgGdNhapLyDo)
	}
	r, err := f.s.EnrollResolve(sctx, sa, "1", "false", "Sai mã")
	if err != nil || jsval.AsMap(r.Val("request")).Val("status") != "rejected" || len(f.lines.insCts) != 0 {
		t.Fatalf("approve \"false\": %v %v, dòng %v", r, err, f.lines.insCts)
	}

	// qua REST: thân JSON {"approve":"false"} là từ chối, {"approve":true} là duyệt
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP2"), 1.0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP3"), 1.0); err != nil {
		t.Fatal(err)
	}
	e := gdEngine(f.s, sa)
	for _, c := range []struct{ id, body, status string }{{"2", `{"approve":"false","lyDo":"x"}`, "rejected"}, {"3", `{"approve":true}`, "approved"}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/v1/enroll-requests/"+c.id+"/resolve", strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"`+c.status+`"`) {
			t.Fatalf("%s: %d %s", c.body, w.Code, w.Body.String())
		}
	}
	if len(f.lines.insCts) != 1 {
		t.Fatalf("dòng thêm: %v", f.lines.insCts)
	}
}

func gdEngine(s *Service, a *actor.Actor) *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
	s.RegisterRoutes(e.Group("/api/v1"))
	return e
}

// GET /enroll-requests: cùng cổng xem dòng bóc tách (accMW view QS); không có quyền xem 403, super luôn qua.
func TestEnrollListGate(t *testing.T) {
	for _, c := range []struct {
		name string
		acc  gdAccess
		a    *actor.Actor
		code int
	}{
		{"không xem được QS", gdAccess{}, &actor.Actor{UID: "n1", U: "n1", R: "staff", CT: "B"}, 403},
		{"xem được QS", gdAccess{view: true}, &actor.Actor{UID: "n1", U: "n1", R: "staff", CT: "B"}, 200},
		{"super", gdAccess{}, &actor.Actor{UID: "s1", U: "s1", R: "super"}, 200},
	} {
		f := zzGdAcc(c.acc)
		w := httptest.NewRecorder()
		gdEngine(f.s, c.a).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/enroll-requests?status=all", nil))
		if w.Code != c.code {
			t.Fatalf("%s: %d %s", c.name, w.Code, w.Body.String())
		}
		if c.code == 200 && !strings.Contains(w.Body.String(), `"requests":[`) {
			t.Fatalf("%s: %s", c.name, w.Body.String())
		}
	}
}

// Giá trong phiếu (costPrice, discountPct, salePrice ở cuối) đọc từ bản chụp; super thấy đủ, người bị ẩn nhóm số thấy 0.
func TestEnrollPrices(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	sp := omap.Of("ma", "SP1", "donGiaVon", 1000.0, "chietKhau", 10.0, "donGiaBan", 1500.0)
	r, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", sp, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP2"), 1.0); err != nil {
		t.Fatal(err)
	}
	keys := jsval.AsMap(r.Val("request")).Keys()
	if strings.Join(keys[len(keys)-4:], ",") != "costPrice,discountPct,salePrice,kind" {
		t.Fatalf("khoá giá phải ở cuối: %v", keys)
	}
	price := func(m *omap.Map) [3]any { return [3]any{m.Val("costPrice"), m.Val("discountPct"), m.Val("salePrice")} }
	sctx, sa := ctxCo("s1", "super", "")
	l := jsval.AsArray(must2(f.s.EnrollRequests(sctx, sa, "pending", "")).Val("requests"))
	if len(l) != 2 || price(jsval.AsMap(l[1])) != [3]any{1000.0, 10.0, 1500.0} || price(jsval.AsMap(l[0])) != [3]any{0.0, 0.0, 0.0} {
		t.Fatalf("super xem giá: %v", l)
	}
	res, err := f.s.EnrollResolve(sctx, sa, "1", true, "")
	if err != nil || price(jsval.AsMap(res.Val("request"))) != [3]any{1000.0, 10.0, 1500.0} {
		t.Fatalf("duyệt: %v %v", res, err)
	}

	// người xem bị ẩn giá vốn + chiết khấu: không lộ giá trong bản chụp
	hid := gdOut(f.en.rows[0], "", "", lineHide{von: true, gia: true})
	if price(hid) != [3]any{0.0, 0.0, 1500.0} {
		t.Fatalf("ẩn nhóm số: %v", hid)
	}
	f2 := zzGdAcc(gdAccess{view: true, hide: "von giaNCC"})
	f2.en.rows = f.en.rows
	l = jsval.AsArray(must2(f2.s.EnrollRequests(bctx, ba, "all", "")).Val("requests"))
	for _, x := range l {
		if p := price(jsval.AsMap(x)); p[0] != 0.0 || p[1] != 0.0 {
			t.Fatalf("NCC bị ẩn giá thấy: %v", p)
		}
	}
}

// Super thuộc công ty Dezon (migration 0086) vẫn thấy phiếu của mọi công ty ở Cài đặt > Yêu cầu; super "xem như" 1 công ty chỉ thấy
// phiếu của công ty đó; nhà cung cấp chỉ thấy phiếu của mình.
func TestEnrollListSuperAllCompanies(t *testing.T) {
	f := zzGd()
	bctx, ba := ctxCo("n1", "staff", "B")
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1"), 1.0); err != nil {
		t.Fatal(err)
	}
	f.en.rows = append(f.en.rows, omap.Of("id", "99", "cong_ty_id", "C", "loai", "ncc", "ma_du_an", "DZ1", "ma_sp", "x", "ten_sp", "X",
		"trang_thai", "pending", "cong_ty_du_an_id", "A"))
	ids := func(ctx context.Context, a *actor.Actor) string {
		out := []string{}
		for _, x := range jsval.AsArray(must2(f.s.EnrollRequests(ctx, a, "pending", "")).Val("requests")) {
			out = append(out, jsval.Str(jsval.AsMap(x).Val("companyId")))
		}
		return strings.Join(out, ",")
	}
	sctx, sa := ctxCo("s1", "super", "A")
	if got := ids(sctx, sa); got != "C,B" {
		t.Fatalf("super thuộc công ty Dezon phải thấy phiếu mọi công ty: %q", got)
	}
	vctx := tenant.With(context.Background(), tenant.Ctx{UID: "s1", Role: "super", CongTyID: "A", ViewAs: "C"})
	if got := ids(vctx, sa); got != "C" {
		t.Fatalf("super xem như công ty C: %q", got)
	}
	if got := ids(bctx, ba); got != "B" {
		t.Fatalf("nhà cung cấp chỉ thấy phiếu của mình: %q", got)
	}
}
