package takeoff

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeSup: nhà cung cấp của dự án theo công ty của ctx; ghi lại công ty của ctx mỗi lần đọc / thêm.
type fakeSup struct {
	names   map[string][]string
	readCts []string
	addCts  []string
	added   []string
	addErr  error
}

func (f *fakeSup) ProjectSupplierNames(ctx context.Context, maDA any) ([]string, error) {
	ct := jsval.Str(tenant.TenantID(ctx))
	f.readCts = append(f.readCts, ct)
	return f.names[ct+"/"+jsval.S(maDA)], nil
}

func (f *fakeSup) AddProjectSupplier(ctx context.Context, maDA any, ten string) error {
	f.addCts = append(f.addCts, jsval.Str(tenant.TenantID(ctx)))
	if f.addErr != nil {
		return f.addErr
	}
	f.added = append(f.added, jsval.S(maDA)+"/"+ten)
	return nil
}

// fakeOwn: nhà cung cấp trong tab Nhà cung cấp của công ty của ctx (thương hiệu sản phẩm; OwnSupplierNamer).
type fakeOwn struct {
	by  map[string][]string
	err error
}

func (f fakeOwn) OwnSupplierNames(ctx context.Context) ([]string, error) {
	return f.by[jsval.Str(tenant.TenantID(ctx))], f.err
}

// fakeShareR: DezonShareReader trả cấu hình cố định.
type fakeShareR struct{ sh *contracts.DezonShare }

func (f fakeShareR) ShareOf(context.Context) (*contracts.DezonShare, error) { return f.sh, nil }

type titledNotif struct{ ct, uid, kind, title, body string }

type fakeNotifT struct{ sent []titledNotif }

func (f *fakeNotifT) Notify(ctx context.Context, uid any, kind, title, body string, _ any) {
	f.sent = append(f.sent, titledNotif{jsval.Str(tenant.TenantID(ctx)), jsval.Str(uid), kind, title, body})
}

type nccFix struct {
	gdFix
	sup *fakeSup
	tn  *fakeNotifT
}

// zzNcc: như zzGd, chia sẻ phần "boc" (người xem thấy nccThem); dự án DZ1 (công ty A) đã có nhà cung cấp "Toto VN". Nhà cung cấp
// của công ty B (tab Nhà cung cấp của B): các tên dùng trong test.
func zzNcc() nccFix {
	f := nccFix{gdFix: zzGd(), sup: &fakeSup{names: map[string][]string{"A/DZ1": {"Toto VN"}}}, tn: &fakeNotifT{}}
	f.s.ownSup = fakeOwn{by: map[string][]string{"B": {"Toto VN", "Hùng Phát", "Hùng Phát Co", "Minh Long", "ABC", strings.Repeat("ạ", 200)},
		"C": {"Hùng Phát"}}}
	f.s.opener.(fakeOpener).sh.Parts = map[string]bool{"boc": true}
	f.s.SetProjectSuppliers(f.sup)
	f.s.notifier = f.tn
	return f
}

// Không thấy nccThem (dự án Dezon không chia sẻ phần "boc"): không kiểm trùng tên ở bước gửi, không đọc kho nhà cung cấp.
// Dự án chung (Peer) luôn thấy nccThem: vẫn kiểm trùng.
func TestSupplierRequestHiddenNames(t *testing.T) {
	bctx, ba := ctxCo("n1", "staff", "B")
	for _, parts := range []map[string]bool{nil, {"anh": true, "gia": true}} {
		f := zzNcc()
		f.s.opener.(fakeOpener).sh.Parts = parts
		if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "Toto VN"); err != nil {
			t.Fatalf("parts %v: tên đã có mà người xem không thấy nccThem vẫn bị chặn: %v", parts, err)
		}
		if len(f.sup.readCts) != 0 || len(f.en.rows) != 1 {
			t.Fatalf("parts %v: đọc kho %v, phiếu %d", parts, f.sup.readCts, len(f.en.rows))
		}
		_, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "toto vn")
		errIs(t, "gửi trùng khi đang chờ", err, 409, msgNccTrung)
	}

	f := zzNcc()
	sh := f.s.opener.(fakeOpener).sh
	sh.Peer, sh.Parts = true, nil
	_, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "toto vn")
	errIs(t, "dự án chung thấy nccThem", err, 409, msgNccDaCo)
	if strings.Join(f.sup.readCts, ",") != "A" || len(f.en.rows) != 0 {
		t.Fatalf("dự án chung: đọc kho %v, phiếu %d", f.sup.readCts, len(f.en.rows))
	}
}

// openShared chưa nối: 503, không 400 "không cần duyệt".
func TestSupplierRequestNoOpener(t *testing.T) {
	f := zzNcc()
	f.s.SetSharedOpener(nil)
	bctx, ba := ctxCo("n1", "staff", "B")
	_, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "Hùng Phát")
	errIs(t, "chưa nối openShared", err, 503, msgNccChuaNoi)
	if len(f.en.rows) != 0 || len(f.tn.sent) != 0 {
		t.Fatalf("chưa nối mà đã ghi: %v %v", f.en.rows, f.tn.sent)
	}
}

func TestSupplierRequestChecks(t *testing.T) {
	f := zzNcc()
	cctx, ca := ctxCo("c1", "admin", "C")
	_, err := f.s.SupplierRequestFor(cctx, ca, "DZ1", "Hùng Phát")
	errIs(t, "công ty không phải nhà cung cấp", err, 403, msgNccChiNcc)

	bctx, ba := ctxCo("n1", "staff", "B")
	_, err = f.s.SupplierRequestFor(bctx, ba, "BB1", "Hùng Phát")
	errIs(t, "dự án của chính công ty", err, 400, msgNccKhongCan)
	for _, ten := range []any{nil, "", "   "} {
		_, err = f.s.SupplierRequestFor(bctx, ba, "DZ1", ten)
		errIs(t, "tên rỗng", err, 400, msgNccNhapTen)
	}
	_, err = f.s.SupplierRequestFor(bctx, ba, "DZ1", strings.Repeat("ạ", 201))
	errIs(t, "tên quá dài", err, 400, msgNccTenDai)
	f.sup.readCts = nil
	_, err = f.s.SupplierRequestFor(bctx, ba, "DZ1", "  toto   vn ")
	errIs(t, "tên đã có trong dự án", err, 409, msgNccDaCo)
	if strings.Join(f.sup.readCts, ",") != "A" {
		t.Fatalf("đọc nhà cung cấp dưới công ty %v, cần A", f.sup.readCts)
	}
	if len(f.en.rows) != 0 || len(f.tn.sent) != 0 {
		t.Fatalf("lỗi mà đã ghi: %v %v", f.en.rows, f.tn.sent)
	}

	// 200 ký tự (đếm theo ký tự, không theo byte) vẫn nhận
	if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", strings.Repeat("ạ", 200)); err != nil {
		t.Fatalf("tên 200 ký tự: %v", err)
	}
	f.s.SetProjectSuppliers(nil)
	_, err = f.s.SupplierRequestFor(bctx, ba, "DZ1", "Hùng Phát")
	errIs(t, "chưa nối kho nhà cung cấp", err, 503, msgNccChuaNoi)
}

func TestSupplierRequestCreate(t *testing.T) {
	f := zzNcc()
	bctx, ba := ctxCo("n1", "staff", "B")
	r, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "  Hùng   Phát Co ")
	if err != nil {
		t.Fatal(err)
	}
	req := jsval.AsMap(r.Val("request"))
	keys := req.Keys()
	if keys[len(keys)-1] != "kind" || len(keys) != 20 {
		t.Fatalf("khoá phiếu: %v", keys)
	}
	for k, v := range map[string]any{"kind": "ncc", "companyId": "B", "companyName": "NCC B", "projectCode": "DZ1",
		"projectName": "Biệt thự Dezon", "productCode": "hùng phát co", "productName": "Hùng Phát Co", "brand": "", "quantity": 1.0,
		"status": "pending", "costPrice": 0.0, "discountPct": 0.0, "salePrice": 0.0, "lineId": nil} {
		if req.Val(k) != v {
			t.Fatalf("%s = %v, cần %v", k, req.Val(k), v)
		}
	}
	row := f.en.rows[0]
	if row.Val("loai") != "ncc" || row.Val("cong_ty_du_an_id") != "A" || jsval.AsMap(row.Val("san_pham")).Val("ten") != "Hùng Phát Co" {
		t.Fatalf("phiếu lưu: %v", row)
	}
	if len(f.tn.sent) != 2 || f.tn.sent[0].uid != "s1" || f.tn.sent[1].uid != "s2" {
		t.Fatalf("báo super: %+v", f.tn.sent)
	}
	n := f.tn.sent[0]
	if n.kind != kindGdCho || n.title != "Yêu cầu thêm nhà cung cấp vào dự án" || n.body != "Nhà cung cấp Một (NCC B) gửi duyệt thêm nhà cung cấp "+
		"Hùng Phát Co vào dự án Biệt thự Dezon (DZ1), vào Cài đặt > QS PRO > Yêu cầu để duyệt." {
		t.Fatalf("thông báo super: %+v", n)
	}
	_, err = f.s.SupplierRequestFor(bctx, ba, "DZ1", "HÙNG PHÁT CO")
	errIs(t, "gửi trùng khi đang chờ", err, 409, msgNccTrung)

	// phiếu sản phẩm cùng mã không chặn phiếu nhà cung cấp (khoá trùng theo loại)
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "abc"), 1.0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "ABC"); err != nil {
		t.Fatalf("phiếu sản phẩm cùng mã chặn phiếu nhà cung cấp: %v", err)
	}
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "hùng phát co"), 1.0); err != nil {
		t.Fatalf("phiếu nhà cung cấp chặn phiếu sản phẩm: %v", err)
	}

	// danh sách lọc theo loại
	sctx, sa := ctxCo("s1", "super", "")
	count := func(kind any) (int, string) {
		l := jsval.AsArray(must2(f.s.EnrollRequests(sctx, sa, "pending", kind)).Val("requests"))
		ks := []string{}
		for _, x := range l {
			ks = append(ks, jsval.S(jsval.AsMap(x).Val("kind")))
		}
		return len(l), strings.Join(ks, ",")
	}
	for _, c := range []struct {
		kind any
		n    int
		ks   string
	}{{"ncc", 2, "ncc,ncc"}, {"sp", 2, "sp,sp"}, {"all", 4, "sp,ncc,sp,ncc"}, {"", 4, "sp,ncc,sp,ncc"}, {"xyz", 4, "sp,ncc,sp,ncc"}} {
		if n, ks := count(c.kind); n != c.n || ks != c.ks {
			t.Fatalf("kind=%v: %d %s, cần %d %s", c.kind, n, ks, c.n, c.ks)
		}
	}
	// công ty khác không thấy phiếu của B
	cctx, ca := ctxCo("c1", "admin", "C")
	if l := jsval.AsArray(must2(f.s.EnrollRequests(cctx, ca, "all", "ncc")).Val("requests")); len(l) != 0 {
		t.Fatalf("công ty C thấy phiếu của B: %v", l)
	}
}

func TestSupplierResolve(t *testing.T) {
	f := zzNcc()
	bctx, ba := ctxCo("n1", "staff", "B")
	for _, ten := range []string{"Hùng Phát", "Minh Long"} {
		if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", ten); err != nil {
			t.Fatal(err)
		}
	}
	f.ck.ma["minh long"] = true // khoá trùng trùng mã sản phẩm chưa duyệt: phiếu ncc không hỏi duyệt sản phẩm
	f.tn.sent = nil
	sctx, sa := ctxCo("s1", "super", "")

	r, err := f.s.EnrollResolve(sctx, sa, "1", false, "Trùng")
	if err != nil {
		t.Fatal(err)
	}
	req := jsval.AsMap(r.Val("request"))
	if req.Val("status") != "rejected" || req.Val("kind") != "ncc" || len(f.sup.addCts) != 0 {
		t.Fatalf("từ chối: %v, thêm %v", req, f.sup.addCts)
	}
	if len(f.tn.sent) != 1 || f.tn.sent[0] != (titledNotif{"B", "n1", kindGdTuChoi, "Thêm nhà cung cấp bị từ chối",
		"Nhà cung cấp Hùng Phát không được duyệt thêm vào dự án Biệt thự Dezon (DZ1): Trùng"}) {
		t.Fatalf("báo từ chối: %+v", f.tn.sent)
	}

	f.tn.sent, f.en.upCts, f.ck.hoi = nil, nil, nil
	r, err = f.s.EnrollResolve(sctx, sa, "2", true, "")
	if err != nil {
		t.Fatal(err)
	}
	req = jsval.AsMap(r.Val("request"))
	if req.Val("status") != "approved" || req.Val("lineId") != nil || req.Val("kind") != "ncc" || req.Val("resolverName") != "Super Một" {
		t.Fatalf("duyệt: %v", req)
	}
	if strings.Join(f.sup.addCts, ",") != "A" || strings.Join(f.sup.added, ",") != "DZ1/Minh Long" {
		t.Fatalf("thêm nhà cung cấp dưới công ty %v: %v", f.sup.addCts, f.sup.added)
	}
	if len(f.lines.insCts) != 0 || len(f.ck.hoi) != 0 {
		t.Fatalf("phiếu ncc thêm dòng / hỏi duyệt sản phẩm: %v %v", f.lines.insCts, f.ck.hoi)
	}
	for _, ct := range f.en.upCts {
		if ct != "B" {
			t.Fatalf("ghi phiếu dưới công ty %q", ct)
		}
	}
	if len(f.tn.sent) != 1 || f.tn.sent[0] != (titledNotif{"B", "n1", kindGdDuyet, "Thêm nhà cung cấp đã được duyệt",
		"Nhà cung cấp Minh Long đã được thêm vào dự án Biệt thự Dezon (DZ1)"}) {
		t.Fatalf("báo duyệt: %+v", f.tn.sent)
	}
	_, err = f.s.EnrollResolve(sctx, sa, "2", true, "")
	errIs(t, "đã xử lý", err, 409, msgGdDaXuLy)
}

func TestSupplierResolveFails(t *testing.T) {
	f := zzNcc()
	bctx, ba := ctxCo("n1", "staff", "B")
	if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "Hùng Phát"); err != nil {
		t.Fatal(err)
	}
	sctx, sa := ctxCo("s1", "super", "")
	pending := func(name string) {
		t.Helper()
		if f.en.rows[0].Val("trang_thai") != "pending" || jsval.Truthy(f.en.rows[0].Val("duyet_luc")) {
			t.Fatalf("%s: phiếu không về chờ duyệt: %v", name, f.en.rows[0])
		}
	}
	f.sup.addErr = apperr.NotFound(apperr.DAMat)
	_, err := f.s.EnrollResolve(sctx, sa, "1", true, "")
	errIs(t, "dự án không còn", err, 404, apperr.DAMat)
	pending("dự án không còn")
	f.sup.addErr = errors.New("db hỏng")
	_, err = f.s.EnrollResolve(sctx, sa, "1", true, "")
	if err == nil || err.Error() != "db hỏng" {
		t.Fatalf("lỗi khác: %v", err)
	}
	pending("lỗi khác")

	f.sup.addErr = nil
	f.s.SetProjectSuppliers(nil)
	n := len(f.en.upCts)
	_, err = f.s.EnrollResolve(sctx, sa, "1", true, "")
	errIs(t, "chưa nối kho nhà cung cấp", err, 503, msgNccChuaNoi)
	pending("chưa nối")
	if len(f.en.upCts) != n {
		t.Fatal("chưa nối mà đã giành phiếu")
	}
	// từ chối không cần kho nhà cung cấp
	if r, err := f.s.EnrollResolve(sctx, sa, "1", false, "Không cần"); err != nil || jsval.AsMap(r.Val("request")).Val("status") != "rejected" {
		t.Fatalf("từ chối khi chưa nối: %v %v", r, err)
	}
}

// Route: GoRoute Login; POST /projects/:id/supplier-requests đọc {ten}; GET /enroll-requests?kind=ncc chỉ phiếu nhà cung cấp.
func TestSupplierRoutes(t *testing.T) {
	f := zzNcc()
	reg := rpc.NewRegistry()
	f.s.RegisterRPC(reg)
	found := false
	for _, g := range reg.GoRoutes() {
		if g.Name == "takeoffSupplierRequest" {
			found = g.Perm == rpc.Login && g.Method == "POST" && g.Path == "/projects/:id/supplier-requests"
		}
	}
	if !found {
		t.Fatal("thiếu GoRoute takeoffSupplierRequest (POST, Login)")
	}
	bctx, ba := ctxCo("n1", "staff", "B")
	if _, err := f.s.EnrollRequestFor(bctx, ba, "DZ1", omap.Of("ma", "SP1"), 1.0); err != nil {
		t.Fatal(err)
	}
	e := gdEngine(f.s, ba)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/projects/DZ1/supplier-requests", strings.NewReader(`{"ten":"Hùng Phát"}`))
	req.Header.Set("Content-Type", "application/json")
	e.ServeHTTP(w, req.WithContext(bctx))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"productName":"Hùng Phát"`) || !strings.HasSuffix(w.Body.String(), `"kind":"ncc"}}}`) {
		t.Fatalf("gửi phiếu qua REST: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/enroll-requests?status=all&kind=ncc", nil).WithContext(bctx))
	if w.Code != 200 || strings.Count(w.Body.String(), `"kind":"ncc"`) != 1 || strings.Contains(w.Body.String(), `"kind":"sp"`) {
		t.Fatalf("lọc kind=ncc: %d %s", w.Code, w.Body.String())
	}
}

// Chỉ thêm được nhà cung cấp của chính mình: các thẻ ở tab Nhà cung cấp (OwnSuppliers, gồm cả thương hiệu được chỉ định); tên nhà
// phân phối trong OwnNcc không tự vào danh sách; ngoài danh sách 403 không ghi gì; tên lưu theo danh sách.
func TestSupplierRequestOwnOnly(t *testing.T) {
	f := zzNcc()
	bctx, ba := ctxCo("n1", "staff", "B")
	for _, ten := range []string{"Viglacera", "Hùng Phát Co Ltd", "Toto"} {
		_, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", ten)
		errIs(t, "ngoài danh sách "+ten, err, 403, msgNccNgoai)
	}
	if len(f.en.rows) != 0 || len(f.tn.sent) != 0 || len(f.sup.readCts) != 0 {
		t.Fatalf("ngoài danh sách mà đã ghi / đọc: %v %v %v", f.en.rows, f.tn.sent, f.sup.readCts)
	}

	// khác hoa thường, khoảng trắng -> lưu tên chuẩn của danh sách
	if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "  hùng   PHÁT "); err != nil {
		t.Fatalf("tên của công ty: %v", err)
	}
	row := f.en.rows[0]
	if row.Val("ten_sp") != "Hùng Phát" || row.Val("ma_sp") != "hùng phát" || jsval.AsMap(row.Val("san_pham")).Val("ten") != "Hùng Phát" {
		t.Fatalf("tên lưu: %v", row)
	}

	// tên nhà phân phối được chỉ định (OwnNcc) không tự vào danh sách: tab gom dòng được chỉ định theo thương hiệu (materials)
	f.s.share = fakeShareR{sh: &contracts.DezonShare{MainID: "A", OwnNcc: []string{" Bảo  Tín "}}}
	_, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "bảo tín")
	errIs(t, "tên nhà phân phối OwnNcc", err, 403, msgNccNgoai)

	// chưa nối OwnSuppliers: không có nguồn nào
	f.s.ownSup = nil
	_, err = f.s.SupplierRequestFor(bctx, ba, "DZ1", "Minh Long")
	errIs(t, "không nối OwnSuppliers", err, 403, msgNccNgoai)

	// lỗi đọc danh sách trả lên
	f.s.ownSup = fakeOwn{err: errors.New("db hỏng")}
	if _, err := f.s.SupplierRequestFor(bctx, ba, "DZ1", "Minh Long"); err == nil || err.Error() != "db hỏng" {
		t.Fatalf("lỗi đọc danh sách: %v", err)
	}
}

// GET /supplier-requests/options: nhà cung cấp -> thẻ tab Nhà cung cấp (OwnSuppliers), bỏ trùng, A-Z tiếng Việt; OwnNcc thô không
// thêm vào; công ty khác loại -> [].
func TestSupplierOptions(t *testing.T) {
	f := zzNcc()
	f.s.ownSup = fakeOwn{by: map[string][]string{"B": {"Minh Long", "an phát", " Hùng  Phát", ""}, "C": {"Hùng Phát"}}}
	f.s.share = fakeShareR{sh: &contracts.DezonShare{MainID: "A", OwnNcc: []string{"HÙNG PHÁT", "Bảo Tín"}}}
	bctx, ba := ctxCo("n1", "staff", "B")
	r, err := f.s.SupplierOptions(bctx, ba)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, x := range jsval.AsArray(r.Val("names")) {
		got = append(got, jsval.S(x))
	}
	if strings.Join(got, "|") != "an phát|Hùng Phát|Minh Long" {
		t.Fatalf("names = %v", got)
	}
	cctx, ca := ctxCo("c1", "admin", "C")
	r, err = f.s.SupplierOptions(cctx, ca)
	if err != nil || len(jsval.AsArray(r.Val("names"))) != 0 {
		t.Fatalf("không phải nhà cung cấp: %v %v", r, err)
	}
	if _, err := f.s.SupplierOptions(bctx, nil); err == nil {
		t.Fatal("chưa đăng nhập mà không lỗi")
	}

	reg := rpc.NewRegistry()
	f.s.RegisterRPC(reg)
	found := false
	for _, g := range reg.GoRoutes() {
		if g.Name == "takeoffSupplierOptions" {
			found = g.Perm == rpc.Login && g.Method == "GET" && g.Path == "/supplier-requests/options"
		}
	}
	if !found {
		t.Fatal("thiếu GoRoute takeoffSupplierOptions (GET, Login)")
	}
	for _, c := range []struct {
		ctx  context.Context
		want string
	}{{bctx, `"names":["an phát","Hùng Phát","Minh Long"]`}, {cctx, `"names":[]`}} {
		w := httptest.NewRecorder()
		gdEngine(f.s, ba).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/supplier-requests/options", nil).WithContext(c.ctx))
		if w.Code != 200 || !strings.Contains(w.Body.String(), c.want) {
			t.Fatalf("REST options: %d %s, cần %s", w.Code, w.Body.String(), c.want)
		}
	}
}
