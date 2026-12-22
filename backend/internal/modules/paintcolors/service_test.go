package paintcolors

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type fakeRepo struct {
	rows     []*omap.Map
	brand    string
	replaced []*omap.Map
}

func (f *fakeRepo) List(_ context.Context, brand string) ([]*omap.Map, error) {
	f.brand = brand
	return f.rows, nil
}
func (f *fakeRepo) Brands(context.Context) ([]string, error) { return []string{"Dulux"}, nil }
func (f *fakeRepo) SharedID(context.Context) (any, error)    { return nil, nil }
func (f *fakeRepo) ListOf(context.Context, any, string) ([]*omap.Map, error) {
	return nil, errors.New("không được đọc bảng chung")
}
func (f *fakeRepo) BrandsOf(context.Context, any) ([]string, error) {
	return nil, errors.New("không được đọc bảng chung")
}
func (f *fakeRepo) Replace(_ context.Context, brand string, rows []*omap.Map) (int, error) {
	f.brand, f.replaced = brand, rows
	return len(rows), nil
}

func status(err error) int {
	var e *apperr.AppError
	if errors.As(err, &e) {
		st, _ := apperr.Status(err)
		return st
	}
	return 0
}

func ctxOf(ct any) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ct})
}

var admin = &actor.Actor{U: "zz", R: "admin", CT: "c1"}

func as(xs ...any) []any { return xs }

func okColor() *omap.Map {
	return omap.Of("code", "00YY 41/475", "effect", "Thường", "name", "WHISKERS", "originalName", "WHISKERS",
		"r", 224.0, "g", 152.0, "b", 81.0, "hex", "E09851", "c", 0.0, "m", 0.3214, "y", 0.6384, "k", 0.1216)
}

func TestQuyen(t *testing.T) {
	ctx := ctxOf("c1")
	body := omap.Of("brand", "Dulux", "colors", as(okColor()))
	for _, c := range []struct {
		ten         string
		a           *actor.Actor
		ctx         context.Context
		read, write int
	}{
		{"chưa đăng nhập", nil, ctx, 401, 401},
		{"nhân viên: chỉ xem", &actor.Actor{R: "staff", CT: "c1"}, ctx, 0, 403},
		{"subadmin: chỉ xem", &actor.Actor{R: "subadmin", CT: "c1"}, ctx, 0, 403},
		{"admin", admin, ctx, 0, 0},
		{"nhân viên chưa gắn công ty", &actor.Actor{R: "staff"}, ctxOf(nil), 403, 403},
		{"super chưa chọn công ty", &actor.Actor{R: "super"}, ctxOf(nil), 400, 400},
		{"super đã chọn công ty", &actor.Actor{R: "super"}, ctx, 0, 0},
	} {
		s := New(Deps{Repo: &fakeRepo{}})
		if _, err := s.List(c.ctx, c.a, "Dulux"); status(err) != c.read {
			t.Errorf("%s: xem = %v, mong %d", c.ten, err, c.read)
		}
		if _, err := s.Import(c.ctx, c.a, body); status(err) != c.write {
			t.Errorf("%s: nhập = %v, mong %d", c.ten, err, c.write)
		}
	}
}

func TestKiemNhap(t *testing.T) {
	s := New(Deps{Repo: &fakeRepo{}})
	imp := func(b *omap.Map) error { _, err := s.Import(ctxOf("c1"), admin, b); return err }
	for k, v := range map[string]any{"code": " ", "hex": "E0985", "r": 256.0, "g": 1.5, "b": "abc", "c": 1.2, "k": -0.1,
		"name": strings.Repeat("x", 301), "effect": as("x")} {
		if err := imp(omap.Of("brand", "Dulux", "colors", as(okColor().Set(k, v)))); status(err) != 400 {
			t.Errorf("%s = %v phải 400: %v", k, v, err)
		}
	}
	if err := imp(omap.Of("brand", "Dulux", "colors", as(okColor().Set("r", 1.0)))); status(err) != 400 ||
		!strings.Contains(err.Error(), "không khớp mã HEX") {
		t.Errorf("RGB lệch HEX phải 400: %v", err)
	}
	if err := imp(omap.Of("brand", "Dulux", "colors", as(okColor().Set("g", nil).Set("hex", nil)))); status(err) != 400 {
		t.Errorf("thiếu G phải 400: %v", err)
	}
	if err := imp(omap.Of("brand", " ", "colors", as(okColor()))); status(err) != 400 {
		t.Errorf("thiếu hãng phải 400: %v", err)
	}
	if err := imp(omap.Of("brand", "Dulux", "colors", as())); status(err) != 400 {
		t.Errorf("rỗng phải 400: %v", err)
	}
	many := make([]any, maxRows+1)
	for i := range many {
		many[i] = okColor()
	}
	if err := imp(omap.Of("brand", "Dulux", "colors", many)); status(err) != 400 {
		t.Errorf("quá %d dòng phải 400: %v", maxRows, err)
	}
	if err := imp(omap.Of("brand", "Dulux", "colors", as(okColor(), "x"))); status(err) != 400 || !strings.HasPrefix(err.Error(), "Dòng 2:") {
		t.Errorf("lỗi phải ghi số dòng: %v", err)
	}
}

func TestNhapChuanHoa(t *testing.T) {
	f := &fakeRepo{}
	s := New(Deps{Repo: f})
	r, err := s.Import(ctxOf("c1"), admin, omap.Of("brand", " Dulux ", "colors", as(
		okColor(),
		okColor().Set("name", "Whiskers").Set("originalName", "Whiskers"),        // trùng (chỉ khác hoa / thường) -> bỏ
		okColor().Set("effect", "LINEN").Set("name", "KHAKI"),                    // cùng mã + HEX, khác hiệu ứng -> giữ
		omap.Of("code", 72180.0, "status", "Thiếu RGB"),                          // thiếu RGB -> giữ, để trống
		omap.Of("code", "X1", "hex", "#a1b2c3", "effect", ""),                    // chỉ HEX -> tự tính RGB
		omap.Of("code", "X2", "r", 1.0, "g", 2.0, "b", "255", "c", "", "m", nil), // chỉ RGB -> tự tính HEX
	)))
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(*omap.Map); m.Val("brand") != "Dulux" || m.Val("count") != 5.0 || m.Val("duplicates") != 1.0 {
		t.Errorf("kết quả = %v", m)
	}
	if f.brand != "Dulux" || len(f.replaced) != 5 {
		t.Fatalf("thay %q: %d dòng", f.brand, len(f.replaced))
	}
	want := []string{
		`{"thuong_hieu":"Dulux","ma_mau":"00YY 41/475","hieu_ung":"Thường","ten_mau":"WHISKERS","ten_goc":"WHISKERS","tinh_trang":null,"r":224,"g":152,"b":81,"hex":"E09851","c":0,"m":0.3214,"y":0.6384,"k":0.1216}`,
		`{"thuong_hieu":"Dulux","ma_mau":"00YY 41/475","hieu_ung":"LINEN","ten_mau":"KHAKI","ten_goc":"WHISKERS","tinh_trang":null,"r":224,"g":152,"b":81,"hex":"E09851","c":0,"m":0.3214,"y":0.6384,"k":0.1216}`,
		`{"thuong_hieu":"Dulux","ma_mau":"72180","hieu_ung":null,"ten_mau":null,"ten_goc":null,"tinh_trang":"Thiếu RGB","r":null,"g":null,"b":null,"hex":null,"c":null,"m":null,"y":null,"k":null}`,
		`{"thuong_hieu":"Dulux","ma_mau":"X1","hieu_ung":null,"ten_mau":null,"ten_goc":null,"tinh_trang":null,"r":161,"g":178,"b":195,"hex":"A1B2C3","c":null,"m":null,"y":null,"k":null}`,
		`{"thuong_hieu":"Dulux","ma_mau":"X2","hieu_ung":null,"ten_mau":null,"ten_goc":null,"tinh_trang":null,"r":1,"g":2,"b":255,"hex":"0102FF","c":null,"m":null,"y":null,"k":null}`,
	}
	for i, w := range want {
		if got, _ := omap.MarshalString(f.replaced[i]); got != w {
			t.Errorf("dòng %d:\n got %s\nwant %s", i+1, got, w)
		}
	}
}

func TestDanhSach(t *testing.T) {
	f := &fakeRepo{rows: []*omap.Map{
		omap.Of("thuong_hieu", "Dulux", "ma_mau", "00YY 41/475", "hieu_ung", "Thường", "ten_mau", "WHISKERS", "hex", "E09851",
			"r", 224.0, "g", 152.0, "b", 81.0, "c", 0.0, "m", 0.32, "y", 0.64, "k", 0.12, "tinh_trang", nil),
		omap.Of("thuong_hieu", "Dulux", "ma_mau", "72180", "hieu_ung", nil, "ten_mau", nil, "hex", nil,
			"r", nil, "g", nil, "b", nil, "c", nil, "m", nil, "y", nil, "k", nil, "tinh_trang", "Thiếu RGB"),
	}}
	s := New(Deps{Repo: f})
	r, err := s.List(ctxOf("c1"), &actor.Actor{R: "staff", CT: "c1"}, " Dulux ")
	if err != nil {
		t.Fatal(err)
	}
	if f.brand != "Dulux" {
		t.Errorf("hãng = %q", f.brand)
	}
	got, _ := omap.MarshalString(r)
	want := `{"colors":[{"code":"00YY 41/475","effect":"Thường","name":"WHISKERS","hex":"E09851","r":224,"g":152,"b":81,"c":0,"m":0.32,"y":0.64,"k":0.12,"status":""},` +
		`{"code":"72180","effect":"","name":"","hex":"","r":null,"g":null,"b":null,"c":null,"m":null,"y":null,"k":null,"status":"Thiếu RGB"}],"brands":["Dulux"],"shared":[]}`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

// chungRepo: công ty c2 bật Kho SP Dezon, công ty chính "dz" có bảng màu Dulux + Jotun; c2 tự nạp Jotun.
type chungRepo struct {
	own, dz map[string][]*omap.Map
	sharedT any
	gotCT   any
}

func mau(brand, code string) *omap.Map { return omap.Of("thuong_hieu", brand, "ma_mau", code) }

func keys(m map[string][]*omap.Map) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
func pick(m map[string][]*omap.Map, brand string) []*omap.Map {
	if brand != "" {
		return m[brand]
	}
	var out []*omap.Map
	for _, k := range keys(m) {
		out = append(out, m[k]...)
	}
	return out
}
func (f *chungRepo) List(_ context.Context, brand string) ([]*omap.Map, error) {
	return pick(f.own, brand), nil
}
func (f *chungRepo) Brands(context.Context) ([]string, error) { return keys(f.own), nil }
func (f *chungRepo) SharedID(context.Context) (any, error)    { return f.sharedT, nil }
func (f *chungRepo) ListOf(_ context.Context, ct any, brand string) ([]*omap.Map, error) {
	f.gotCT = ct
	return pick(f.dz, brand), nil
}
func (f *chungRepo) BrandsOf(_ context.Context, ct any) ([]string, error) { return keys(f.dz), nil }
func (f *chungRepo) Replace(context.Context, string, []*omap.Map) (int, error) {
	return 0, nil
}

func codes(t *testing.T, r any) string {
	t.Helper()
	m := r.(*omap.Map)
	var out []string
	for _, c := range m.Val("colors").([]any) {
		out = append(out, jsval.Str(c.(*omap.Map).Val("code")))
	}
	b, _ := omap.MarshalString(omap.Of("brands", m.Val("brands"), "shared", m.Val("shared")))
	return strings.Join(out, ",") + " " + b
}

// Bảng màu chung theo Kho SP Dezon: hãng chưa có thì lấy của công ty chính, hãng tự nạp thì dùng bản riêng;
// công ty không bật kho chung thì không thấy gì của công ty khác.
func TestBangMauChung(t *testing.T) {
	dz := map[string][]*omap.Map{"Dulux": {mau("Dulux", "D1"), mau("Dulux", "D2")}, "Jotun": {mau("Jotun", "JDZ")}}
	own := map[string][]*omap.Map{"Jotun": {mau("Jotun", "J1")}}
	st := &actor.Actor{R: "staff", CT: "c2"}
	cases := []struct{ name, brand, want string }{
		{"Dulux lấy chung", "Dulux", `D1,D2 {"brands":["Dulux","Jotun"],"shared":["Dulux"]}`},
		{"Jotun dùng bản riêng", "Jotun", `J1 {"brands":["Dulux","Jotun"],"shared":["Dulux"]}`},
		{"mọi hãng", "", `D1,D2,J1 {"brands":["Dulux","Jotun"],"shared":["Dulux"]}`},
		{"hãng lạ", "Kova", ` {"brands":["Dulux","Jotun"],"shared":["Dulux"]}`},
	}
	for _, c := range cases {
		f := &chungRepo{own: own, dz: dz, sharedT: "dz"}
		r, err := New(Deps{Repo: f}).List(ctxOf("c2"), st, c.brand)
		if err != nil {
			t.Fatal(err)
		}
		if got := codes(t, r); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		if f.gotCT != nil && f.gotCT != "dz" {
			t.Errorf("%s: đọc bảng chung của %v", c.name, f.gotCT)
		}
	}
	// Không bật kho chung: chỉ thấy bảng của mình.
	f := &chungRepo{own: own, dz: dz}
	r, err := New(Deps{Repo: f}).List(ctxOf("c2"), st, "Dulux")
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(t, r); got != ` {"brands":["Jotun"],"shared":[]}` || f.gotCT != nil {
		t.Errorf("không bật kho chung: %s (đọc %v)", got, f.gotCT)
	}
}

type shareStub struct {
	sh  *contracts.DezonShare
	err error
}

func (f shareStub) ShareOf(context.Context) (*contracts.DezonShare, error) { return f.sh, f.err }

// Tài khoản của công ty nhà cung cấp: chỉ thấy hãng thuộc phần được chỉ định cho mình (OwnBrands) và hãng không Ẩn; đồng nghiệp chưa được
// chỉ định không thấy hãng Ẩn nào. Công ty loại khác vẫn thấy mọi hãng như trước dù mức Ẩn, trừ khi chia sẻ ẩn hết mọi hãng ở mọi nơi.
func TestBangMauChungChiDinh(t *testing.T) {
	dz := map[string][]*omap.Map{"Dulux": {mau("Dulux", "D1")}, "Jotun": {mau("Jotun", "J1")}, "Kova": {mau("Kova", "K1")}}
	st := &actor.Actor{R: "staff", CT: "c2"}
	an := func(own, brands []string) *contracts.DezonShare {
		return &contracts.DezonShare{MainID: "dz", Ncc: true, BrandDefault: "hidden", BrandLevels: map[string]string{"kova": "view"}, OwnNcc: own, OwnBrands: brands}
	}
	het := func(lv map[string]string, noi map[string]contracts.PlaceLevels) *contracts.DezonShare {
		return &contracts.DezonShare{MainID: "dz", BrandDefault: "hidden", BrandLevels: lv, BrandNoi: noi}
	}
	khong := ` {"brands":[],"shared":[]}`
	du := `D1,J1,K1 {"brands":["Dulux","Jotun","Kova"],"shared":["Dulux","Jotun","Kova"]}`
	for _, c := range []struct {
		ten, brand string
		sh         *contracts.DezonShare
		want       string
	}{
		{"chỉ định: Dulux của mình + Kova không Ẩn", "", an([]string{"NCC A"}, []string{"dulux"}), `D1,K1 {"brands":["Dulux","Kova"],"shared":["Dulux","Kova"]}`},
		{"chỉ định: hỏi thẳng hãng Ẩn", "Jotun", an([]string{"NCC A"}, []string{"dulux"}), ` {"brands":["Dulux","Kova"],"shared":["Dulux","Kova"]}`},
		{"đồng nghiệp chưa được chỉ định: chỉ hãng không Ẩn", "", an(nil, nil), `K1 {"brands":["Kova"],"shared":["Kova"]}`},
		{"đồng nghiệp chưa được chỉ định: hỏi thẳng hãng của người khác", "Dulux", an(nil, nil), ` {"brands":["Kova"],"shared":["Kova"]}`},
		{"nhà cung cấp, tắt cả hai nơi dù mức chung có giá", "", &contracts.DezonShare{MainID: "dz", Ncc: true, BrandDefault: "price",
			SpNoi: map[string]bool{"sanpham": false, "boc": false}}, khong},
		{"công ty loại khác: như trước", "", het(map[string]string{"kova": "view"}, nil), du},
		{"không có cấu hình", "", nil, du},
		{"đã bỏ chỉ định, mọi hãng Ẩn", "", het(nil, nil), khong},
		{"đã bỏ chỉ định, hỏi thẳng hãng", "Dulux", het(nil, nil), khong},
		{"mọi hãng và mọi nơi Ẩn", "", het(map[string]string{"kova": "hidden"}, map[string]contracts.PlaceLevels{"ncc": {Default: "hidden"},
			"sanpham": {Default: "hidden", Levels: map[string]string{"Dulux": "hidden"}}}), khong},
		{"còn một hãng thấy được: như trước", "", het(map[string]string{"Toto": "view"}, nil), du},
		{"còn thấy ở tab Nhà cung cấp: như trước", "", het(nil, map[string]contracts.PlaceLevels{"ncc": {Default: "view"}}), du},
		{"còn một hãng thấy ở Bóc tách: như trước", "", het(nil, map[string]contracts.PlaceLevels{"boc": {Default: "hidden",
			Levels: map[string]string{"Toto": "price"}}}), du},
	} {
		r, err := New(Deps{Repo: &chungRepo{dz: dz, sharedT: "dz"}, Share: shareStub{sh: c.sh}}).List(ctxOf("c2"), st, c.brand)
		if err != nil {
			t.Fatal(err)
		}
		if got := codes(t, r); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.ten, got, c.want)
		}
	}
	loi := errors.New("đọc chia sẻ lỗi")
	if _, err := New(Deps{Repo: &chungRepo{dz: dz, sharedT: "dz"}, Share: shareStub{err: loi}}).List(ctxOf("c2"), st, ""); !errors.Is(err, loi) {
		t.Errorf("lỗi đọc chia sẻ phải báo lên: %v", err)
	}
}

// HTTP: route gắn đúng middleware (staff xem được, không nhập được), thân trả lời qua response.
func TestHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := &fakeRepo{}
	s := New(Deps{Repo: f})
	engine := func(a *actor.Actor) *gin.Engine {
		e := gin.New()
		e.Use(middleware.JSONBody(middleware.JSONBodyLimit), func(c *gin.Context) { actor.Set(c, a) }, middleware.Tenant())
		s.RegisterRoutes(e.Group("/api/v1"))
		return e
	}
	call := func(a *actor.Actor, method, url, body string) (int, string) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		engine(a).ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	staff := &actor.Actor{U: "nv", R: "staff", CT: "c1"}
	if st, b := call(staff, "GET", "/api/v1/paint-colors?brand=Dulux", ""); st != 200 || b != `{"ok":true,"result":{"colors":[],"brands":["Dulux"],"shared":[]}}` || f.brand != "Dulux" {
		t.Errorf("GET = %d %s (hãng %q)", st, b, f.brand)
	}
	if st, b := call(nil, "GET", "/api/v1/paint-colors", ""); st != 401 || !strings.Contains(b, "NOAUTH") {
		t.Errorf("GET chưa đăng nhập = %d %s", st, b)
	}
	body := `{"brand":"Dulux","colors":[{"code":"A1","hex":"ffffff"}]}`
	if st, b := call(staff, "POST", "/api/v1/paint-colors/import", body); st != 403 || b != `{"error":"Không có quyền (chỉ Admin)"}` {
		t.Errorf("staff nhập = %d %s", st, b)
	}
	if st, b := call(admin, "POST", "/api/v1/paint-colors/import", body); st != 200 || b != `{"ok":true,"result":{"brand":"Dulux","count":1,"duplicates":0}}` {
		t.Errorf("admin nhập = %d %s", st, b)
	}
	if st, b := call(admin, "POST", "/api/v1/paint-colors/import", `{"brand":"Dulux","colors":[{"code":"A1","hex":"xyz"}]}`); st != 400 ||
		b != `{"error":"Dòng 1: mã HEX phải gồm 6 ký tự 0-9, A-F"}` {
		t.Errorf("HEX sai = %d %s", st, b)
	}
}

// Rule 28 (database-rules.md): công ty A không đọc / không thay được bảng màu của B; nhập lại thay hẳn bản cũ; ràng buộc database
// chặn dòng trùng. Chạy trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0075), cần 2 công ty có sẵn.
func TestCachLyCongTy_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	const brand = "ZZ_mau_thu"
	t.Cleanup(func() {
		if pool, err := db.Pool(); err == nil {
			_, _ = pool.Exec(bg, `delete from paint_colors where brand = $1`, brand)
		}
	})
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	s := New(Deps{DB: db})
	ctxA, ctxB := ctxOf(cts[0].Val("id")), ctxOf(cts[1].Val("id"))

	imp := func(ctx context.Context, colors ...any) (any, error) {
		return s.Import(ctx, admin, omap.Of("brand", brand, "colors", colors))
	}
	codes := func(ctx context.Context) []string {
		r, err := s.List(ctx, admin, brand)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, x := range r.(*omap.Map).Val("colors").([]any) {
			m := x.(*omap.Map)
			out = append(out, m.Val("code").(string)+"/"+m.Val("effect").(string)+"/"+m.Val("hex").(string))
		}
		return out
	}
	if _, err := imp(ctxB, okColor(), okColor().Set("effect", "LINEN"), omap.Of("code", "000", "status", "Thiếu RGB")); err != nil {
		t.Fatal(err)
	}
	if _, err := imp(ctxA, omap.Of("code", "A-1", "hex", "FFFFFF")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(codes(ctxB), " "); got != "000// 00YY 41/475/Thường/E09851 00YY 41/475/LINEN/E09851" {
		t.Errorf("B thấy %q", got)
	}
	if got := strings.Join(codes(ctxA), " "); got != "A-1//FFFFFF" {
		t.Errorf("A thấy %q (không được thấy của B)", got)
	}
	r, err := s.List(ctxB, admin, brand)
	if err != nil {
		t.Fatal(err)
	}
	if c := r.(*omap.Map).Val("colors").([]any)[1].(*omap.Map); c.Val("r") != 224.0 || c.Val("m") != 0.3214 {
		t.Errorf("số đọc ra sai: %v", c)
	}
	// nhập lại ở A chỉ thay màu của A
	if _, err := imp(ctxA, omap.Of("code", "A-2", "hex", "000000")); err != nil {
		t.Fatal(err)
	}
	if got := len(codes(ctxB)); got != 3 {
		t.Errorf("A nhập lại làm đổi màu của B: còn %d", got)
	}
	if got := strings.Join(codes(ctxA), " "); got != "A-2//000000" {
		t.Errorf("nhập lại phải thay hẳn: %q", got)
	}
	// database chặn trùng (service đã lọc, chèn thẳng để kiểm ràng buộc)
	row := omap.Of("thuong_hieu", brand, "ma_mau", "A-2", "hex", "000000", "r", 0.0, "g", 0.0, "b", 0.0)
	if _, err := db.Insert(ctxA, "mau_son", []*omap.Map{row}); err == nil {
		t.Error("database phải chặn dòng trùng mã + HEX")
	}
}
