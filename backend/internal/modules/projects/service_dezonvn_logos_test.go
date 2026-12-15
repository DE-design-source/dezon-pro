package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/platform/storage"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// dzLogoMemRepo: thương hiệu, tên KTS / studio của dự án và cài đặt công ty trong bộ nhớ.
type dzLogoMemRepo struct {
	Repository
	mu       sync.Mutex
	brands   []string
	projects []*omap.Map
	cty      map[string]any
	reads    int
	onRead   func(n int, cty map[string]any) // lần đọc thứ n cài đặt công ty: giả người dùng sửa trong lúc tải ảnh
}

func (r *dzLogoMemRepo) ListBrandNames(context.Context) ([]string, error) { return r.brands, nil }
func (r *dzLogoMemRepo) ListDesignerNames(context.Context) ([]*omap.Map, error) {
	return r.projects, nil
}
func (r *dzLogoMemRepo) ListCompanySettingKeys(_ context.Context, keys []string, _ bool) ([]*omap.Map, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reads++
	if r.onRead != nil {
		r.onRead(r.reads, r.cty)
	}
	var out []*omap.Map
	for _, k := range keys {
		if v, ok := r.cty[k]; ok {
			out = append(out, omap.Of("khoa", k, "gia_tri", v))
		}
	}
	return out, nil
}
func (r *dzLogoMemRepo) FindCompanySetting(_ context.Context, loc string, _ bool) ([]*omap.Map, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k := range r.cty {
		if strings.Contains(loc, "khoa=eq."+k) {
			return []*omap.Map{omap.Of("khoa", k)}, nil
		}
	}
	return nil, nil
}
func (r *dzLogoMemRepo) put(row *omap.Map) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cty[jsval.S(row.Val("khoa"))] = row.Val("gia_tri")
	return nil
}
func (r *dzLogoMemRepo) UpdateCompanySetting(_ context.Context, _ string, row *omap.Map, _ bool) error {
	return r.put(row)
}
func (r *dzLogoMemRepo) InsertCompanySetting(_ context.Context, row *omap.Map, _ bool) error {
	return r.put(row)
}

func dzLogoJSON(t *testing.T, v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func dzLogoPage(fh *dzFakeHTTP, l dzLogoList, body string) {
	u := l.url + "&page=1"
	fh.pages[u] = body
	fh.hdr[u] = http.Header{"X-Wp-Totalpages": {"1"}}
}

func dzWP(title, slug, link, img string) map[string]any {
	return map[string]any{"id": 1, "title": map[string]any{"rendered": title}, "slug": slug, "link": link,
		"yoast_head_json": map[string]any{"og_image": []any{map[string]any{"url": img}}}}
}

func newDzLogoSvc(t *testing.T, repo *dzLogoMemRepo, fh *dzFakeHTTP) *Service {
	s := New(Deps{Repo: repo, Files: storage.New(t.TempDir())})
	s.dzLogo.client = &http.Client{Transport: fh}
	s.dzLogo.delay, s.dzLogo.retryWait = 0, time.Millisecond
	return s
}

func TestDezonLogosArgs(t *testing.T) {
	s := newDzLogoSvc(t, &dzLogoMemRepo{cty: map[string]any{}}, dzNewFake())
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	for _, v := range []any{nil, "", "khac"} {
		_, err := s.ImportDezonvnLogos(ctx, nil, v)
		if ae, ok := err.(*apperr.AppError); !ok || ae.Status != 400 || ae.Msg != "Thiếu hoặc sai loại cần lấy ảnh" {
			t.Fatalf("target %v: lỗi %v", v, err)
		}
	}
	if _, err := s.ImportDezonvnLogos(tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "super"}), nil, "suppliers"); err == nil {
		t.Fatal("super chưa chọn công ty phải bị từ chối")
	}
	if !dzLogoHostOK("shop.dezon.vn") || !dzLogoHostOK("dezon.vn") || dzLogoHostOK("evil.vn") || dzHostOK("shop.dezon.vn") {
		t.Fatal("dzLogoHostOK sai")
	}
	if dzNameKey("Spraying-Systems") != "sprayingsystems" || dzNameKey("Nguyễn Văn Đức") != "nguyenvanduc" {
		t.Fatal("dzNameKey sai")
	}
}

func TestDezonLogosSuppliers(t *testing.T) {
	png := string(dzPNG(t, 60, 40))
	up := "https://shop.dezon.vn/wp-content/uploads/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListSuppliers, dzLogoJSON(t, []any{
		dzWP("Inosteel", "inosteel", "", up+"2026/02/"+dzLogoSupDefault),
		dzWP("Ades &amp; Lighting", "ades-lighting", "", up+"2026/02/"+dzLogoSupDefault),
		dzWP("Lech Hoa", "lech-hoa", "", up+"lech.png"),
		dzWP("Có Sẵn", "co-san", "", up+"cosan.png"),
	}))
	dzLogoPage(fh, dzListBrands, dzLogoJSON(t, []any{
		map[string]any{"name": "Ades Lighting", "slug": "ades-lighting", "image": map[string]any{"src": up + "ades.png"}},
		map[string]any{"name": "Inosteel", "slug": "inosteel", "image": nil},
	}))
	for _, f := range []string{"ades.png", "lech.png", "cosan.png"} {
		fh.pages[up+f] = png
	}
	// "lệch hoa" khác hoa thường với thương hiệu "Lệch Hoa": trang Nhà cung cấp không hiện logo đó -> vẫn lấy, khoá cũ giữ nguyên
	repo := &dzLogoMemRepo{brands: []string{"ADES LIGHTING", "Có Sẵn", "Inosteel", "Lệch Hoa"},
		cty: map[string]any{"nccLogo": omap.Of("Có Sẵn", "/files/x.jpg", "Khác", "/files/k.jpg", "lệch hoa", "/files/l.jpg")}}
	s := newDzLogoSvc(t, repo, fh)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	r, err := s.ImportDezonvnLogos(ctx, &actor.Actor{U: "admin1", R: "admin"}, "suppliers")
	if err != nil {
		t.Fatal(err)
	}
	if got := dzLogoJSON(t, r); got != `{"target":"suppliers","total":4,"matched":2,"saved":2,"skipped":1,"failed":0,"errors":[]}` {
		t.Fatalf("kết quả %s", got)
	}
	m := jsval.AsMap(repo.cty["nccLogo"])
	for _, k := range []string{"ADES LIGHTING", "Lệch Hoa"} {
		if u := jsval.S(m.Val(k)); !strings.Contains(u, "dezonvn/logos/") || !strings.HasSuffix(u, "-f3.png") { // logo NCC chuẩn hoá vừa khung (-f3.png)
			t.Fatalf("logo %s: %s", k, dzLogoJSON(t, m))
		}
	}
	if m.Val("Khác") != "/files/k.jpg" || m.Val("Có Sẵn") != "/files/x.jpg" || m.Val("lệch hoa") != "/files/l.jpg" || dzHasStr(m.Val("Inosteel")) {
		t.Fatalf("nccLogo %s", dzLogoJSON(t, m))
	}
	// lần 2: thương hiệu đã có logo bỏ qua, không tải gì
	n := fh.imageHits()
	r, _ = s.ImportDezonvnLogos(ctx, nil, "suppliers")
	if jsval.ToNumber(r.Val("skipped")) != 3 || jsval.ToNumber(r.Val("saved")) != 0 || fh.imageHits() != n {
		t.Fatalf("lần 2: %s", dzLogoJSON(t, r))
	}
}

// Người dùng tự gắn logo / thêm khoá khác trong lúc máy chủ đang tải ảnh: không bị ghi đè, không mất.
func TestDezonLogosSuppliersConcurrentEdit(t *testing.T) {
	png := string(dzPNG(t, 60, 40))
	up := "https://shop.dezon.vn/wp-content/uploads/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListSuppliers, dzLogoJSON(t, []any{dzWP("Alpha", "alpha", "", up+"a.png"), dzWP("Beta", "beta", "", up+"b.png")}))
	dzLogoPage(fh, dzListBrands, `[]`)
	fh.pages[up+"a.png"], fh.pages[up+"b.png"] = png, png
	repo := &dzLogoMemRepo{brands: []string{"Alpha", "Beta"}, cty: map[string]any{}}
	repo.onRead = func(n int, cty map[string]any) {
		if n == 2 { // lần đọc lại ngay trước khi ghi
			cty["nccLogo"] = omap.Of("Alpha", "/files/tu-gan.jpg", "Moi", "/files/moi.jpg")
		}
	}
	s := newDzLogoSvc(t, repo, fh)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	r, err := s.ImportDezonvnLogos(ctx, &actor.Actor{U: "admin1", R: "admin"}, "suppliers")
	if err != nil {
		t.Fatal(err)
	}
	if got := dzLogoJSON(t, r); got != `{"target":"suppliers","total":2,"matched":2,"saved":1,"skipped":1,"failed":0,"errors":[]}` {
		t.Fatalf("kết quả %s", got)
	}
	m := jsval.AsMap(repo.cty["nccLogo"])
	if m.Val("Alpha") != "/files/tu-gan.jpg" || m.Val("Moi") != "/files/moi.jpg" || !strings.Contains(jsval.S(m.Val("Beta")), "dezonvn/logos/") {
		t.Fatalf("nccLogo %s", dzLogoJSON(t, m))
	}
}

// Ảnh tải lỗi / ảnh ở host ngoài dezon.vn (không tải): đếm failed, ghi lỗi theo tên; trang danh sách lỗi hết -> 502.
func TestDezonLogosFailures(t *testing.T) {
	up := "https://shop.dezon.vn/wp-content/uploads/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListSuppliers, dzLogoJSON(t, []any{dzWP("Alpha", "alpha", "", up+"mat.png"), dzWP("Gamma", "gamma", "", "http://127.0.0.1/x.png")}))
	dzLogoPage(fh, dzListBrands, `[]`)
	fh.pages["http://127.0.0.1/x.png"] = "x"
	repo := &dzLogoMemRepo{brands: []string{"Alpha", "Gamma"}, cty: map[string]any{}}
	s := newDzLogoSvc(t, repo, fh)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	r, err := s.ImportDezonvnLogos(ctx, nil, "suppliers")
	if err != nil {
		t.Fatal(err)
	}
	errs := jsval.AsArray(r.Val("errors"))
	if jsval.ToNumber(r.Val("failed")) != 2 || jsval.ToNumber(r.Val("saved")) != 0 || len(errs) != 2 || jsval.AsMap(errs[0]).Val("name") != "Alpha" {
		t.Fatalf("kết quả %s", dzLogoJSON(t, r))
	}
	if fh.hits["http://127.0.0.1/x.png"] != 0 {
		t.Fatal("không được tải ảnh ngoài dezon.vn")
	}
	if _, ok := repo.cty["nccLogo"]; ok {
		t.Fatal("không có ảnh nào thì không ghi nccLogo")
	}
	s2 := newDzLogoSvc(t, &dzLogoMemRepo{brands: []string{"Alpha"}, cty: map[string]any{}}, dzNewFake())
	if _, err := s2.ImportDezonvnLogos(ctx, nil, "suppliers"); func() bool { ae, ok := err.(*apperr.AppError); return !ok || ae.Status != 502 }() {
		t.Fatalf("mọi nguồn lỗi phải 502, được %v", err)
	}
}

func TestDezonLogosDesigners(t *testing.T) {
	png := string(dzPNG(t, 60, 40))
	up := "https://dezon.vn/wp-content/uploads/2026/05/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListPartners, dzLogoJSON(t, []any{
		dzWP("EDG Design", "edg-design", "https://dezon.vn/studio/edg-design/", up+"edg.png"),
		dzWP("Hai Studio", "hai-studio", "https://dezon.vn/studio/hai-studio/", up+"hai.png"),
	}))
	dzLogoPage(fh, dzListArchitects, dzLogoJSON(t, []any{
		dzWP("Nguyen Van A", "nguyen-van-a", "https://dezon.vn/architects/nguyen-van-a/", up+"a.png"),
		dzWP("John Hill", "john-hill", "https://dezon.vn/architects/john-hill/", up+"jh.png"),
		dzWP("Không Ảnh", "khong-anh", "https://dezon.vn/architects/khong-anh/", up+dzLogoNtkDefault),
	}))
	dzLogoPage(fh, dzListCreators, `[]`)
	for _, f := range []string{"edg.png", "hai.png", "a.png", "jh.png"} {
		fh.pages[up+f] = png
	}
	repo := &dzLogoMemRepo{cty: map[string]any{"ntkInfo": []any{
		omap.Of("id", "a", "loai", "kts", "ten", "Nguyễn Văn A", "anh", "", "gioiThieu", "giữ"),
		omap.Of("id", "b", "loai", "studio", "ten", "EDG Design", "anh", "/files/old.jpg"),
	}}, projects: []*omap.Map{
		omap.Of("kien_truc_su", "KTS John Hill", "studio", "Hai Studio"),
		omap.Of("kien_truc_su", "Không Ảnh", "studio", nil),
		omap.Of("kien_truc_su", "nguyen van a", "studio", "EDG design"),
	}}
	s := newDzLogoSvc(t, repo, fh)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	r, err := s.ImportDezonvnLogos(ctx, &actor.Actor{U: "admin1", R: "admin"}, "designers")
	if err != nil {
		t.Fatal(err)
	}
	if got := dzLogoJSON(t, r); got != `{"target":"designers","total":5,"matched":3,"saved":3,"skipped":1,"failed":0,"errors":[]}` {
		t.Fatalf("kết quả %s", got)
	}
	list := jsval.AsArray(repo.cty["ntkInfo"])
	if len(list) != 4 {
		t.Fatalf("ntkInfo %s", dzLogoJSON(t, list))
	}
	a, b := jsval.AsMap(list[0]), jsval.AsMap(list[1])
	if !strings.Contains(jsval.S(a.Val("anh")), "dezonvn/logos/") || a.Val("gioiThieu") != "giữ" || b.Val("anh") != "/files/old.jpg" {
		t.Fatalf("hồ sơ cũ %s", dzLogoJSON(t, list))
	}
	jh, hai := jsval.AsMap(list[2]), jsval.AsMap(list[3])
	if jh.Val("loai") != "kts" || jh.Val("ten") != "KTS John Hill" || jh.Val("website") != "https://dezon.vn/architects/john-hill/" ||
		!strings.HasPrefix(jsval.S(jh.Val("id")), "ntk") || jh.Val("danhGia") != 0 {
		t.Fatalf("hồ sơ mới KTS %s", dzLogoJSON(t, jh))
	}
	if hai.Val("loai") != "studio" || hai.Val("ten") != "Hai Studio" || !strings.Contains(jsval.S(hai.Val("anh")), "dezonvn/logos/") {
		t.Fatalf("hồ sơ mới studio %s", dzLogoJSON(t, hai))
	}
}

// Hồ sơ chưa có ảnh bị xoá trong lúc tải: không tạo lại; khoá khác của hồ sơ còn lại giữ nguyên.
func TestDezonLogosDesignersDeletedProfile(t *testing.T) {
	png := string(dzPNG(t, 60, 40))
	up := "https://dezon.vn/wp-content/uploads/2026/05/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListPartners, `[]`)
	dzLogoPage(fh, dzListArchitects, dzLogoJSON(t, []any{
		dzWP("Tran B", "tran-b", "", up+"b.png"), dzWP("Le C", "le-c", "", up+"c.png"),
	}))
	dzLogoPage(fh, dzListCreators, `[]`)
	fh.pages[up+"b.png"], fh.pages[up+"c.png"] = png, png
	repo := &dzLogoMemRepo{cty: map[string]any{"ntkInfo": []any{
		omap.Of("id", "b", "loai", "kts", "ten", "Trần B"),
		omap.Of("id", "c", "loai", "kts", "ten", "Lê C", "sdt", "0900"),
	}}}
	repo.onRead = func(n int, cty map[string]any) {
		if n == 2 {
			cty["ntkInfo"] = []any{omap.Of("id", "c", "loai", "kts", "ten", "Lê C", "sdt", "0911")}
		}
	}
	s := newDzLogoSvc(t, repo, fh)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	r, err := s.ImportDezonvnLogos(ctx, nil, "designers")
	if err != nil {
		t.Fatal(err)
	}
	list := jsval.AsArray(repo.cty["ntkInfo"])
	if jsval.ToNumber(r.Val("saved")) != 1 || len(list) != 1 {
		t.Fatalf("kết quả %s, ntkInfo %s", dzLogoJSON(t, r), dzLogoJSON(t, list))
	}
	c := jsval.AsMap(list[0])
	if c.Val("sdt") != "0911" || !strings.Contains(jsval.S(c.Val("anh")), "dezonvn/logos/") {
		t.Fatalf("hồ sơ %s", dzLogoJSON(t, c))
	}
}

// Logo giữ nguyên file gốc; ảnh quá lớn (cạnh / dung lượng) mới thu về JPEG; không phải ảnh -> lỗi.
func TestDzLogoBytes(t *testing.T) {
	small := dzPNG(t, 60, 40)
	data, ext, ctype, err := dzLogoBytes(small)
	if err != nil || ext != ".png" || ctype != "image/png" || !bytes.Equal(data, small) {
		t.Fatalf("PNG nhỏ: ext %q ctype %q err %v giữ nguyên %v", ext, ctype, err, bytes.Equal(data, small))
	}
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	if data, ext, ctype, err := dzLogoBytes(jb.Bytes()); err != nil || ext != ".jpg" || ctype != "image/jpeg" || !bytes.Equal(data, jb.Bytes()) {
		t.Fatalf("JPEG nhỏ: ext %q ctype %q err %v", ext, ctype, err)
	}
	for name, buf := range map[string][]byte{
		"cạnh dài":   dzPNG(t, dzLogoKeepEdge+1, 10),
		"dung lượng": append(append([]byte{}, small...), make([]byte, dzLogoKeepBytes)...),
	} {
		data, ext, ctype, err := dzLogoBytes(buf)
		if err != nil || ext != ".jpg" || ctype != "image/jpeg" {
			t.Fatalf("%s: ext %q ctype %q err %v", name, ext, ctype, err)
		}
		if c, f, err := image.DecodeConfig(bytes.NewReader(data)); err != nil || f != "jpeg" || max(c.Width, c.Height) > dzImgEdge || len(data) > dzLogoKeepBytes {
			t.Fatalf("%s: định dạng %q err %v %dx%d cỡ %d", name, f, err, c.Width, c.Height, len(data))
		}
	}
	if _, _, _, err := dzLogoBytes([]byte("<svg/>")); err != errDzImage {
		t.Fatalf("không phải ảnh: %v", err)
	}
}

func TestDzLogoOld(t *testing.T) {
	for v, want := range map[any]bool{
		"/files/dezonvn/logos/0123456789abcdef.jpg":                     true,
		"https://pro.dezon.vn/files/dezonvn/logos/0123456789abcdef.jpg": true,
		" /files/dezonvn/logos/0123456789abcdef.jpg ":                   true,
		"/files/dezonvn/logos/0123456789abcdef-g.png":                   false,
		"/files/dezonvn/logos/0123456789abcdef-g.jpg":                   false,
		"/files/dezonvn/12/0123456789abcdef.jpg":                        false,
		"/files/docs/x.jpg":                                             false,
		"":                                                              false,
		1.0:                                                             false,
		nil:                                                             false,
	} {
		if got := dzLogoOld(v); got != want {
			t.Errorf("dzLogoOld(%#v) = %v, cần %v", v, got, want)
		}
	}
	if dzLogoOld(omap.Of("url", "/files/dezonvn/logos/0123456789abcdef.jpg")) {
		t.Error("giá trị không phải chuỗi phải false")
	}
}

// Logo cũ đã nén mờ (dezonvn/logos/<16 hex>.jpg) được thay bằng file gốc; logo người dùng tự tải lên giữ nguyên.
func TestDezonLogosReplaceOld(t *testing.T) {
	png := string(dzPNG(t, 60, 40))
	old := "/files/dezonvn/logos/0123456789abcdef.jpg"
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})

	up := "https://shop.dezon.vn/wp-content/uploads/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListSuppliers, dzLogoJSON(t, []any{dzWP("Ades Lighting", "ades-lighting", "", up+"ades.png"), dzWP("Tu Tai", "tu-tai", "", up+"tutai.png")}))
	dzLogoPage(fh, dzListBrands, `[]`)
	fh.pages[up+"ades.png"], fh.pages[up+"tutai.png"] = png, png
	repo := &dzLogoMemRepo{brands: []string{"ADES LIGHTING", "Tu Tai"},
		cty: map[string]any{"nccLogo": omap.Of("ADES LIGHTING", old, "Tu Tai", "/files/docs/x.jpg")}}
	s := newDzLogoSvc(t, repo, fh)
	r, err := s.ImportDezonvnLogos(ctx, &actor.Actor{U: "admin1", R: "admin"}, "suppliers")
	if err != nil {
		t.Fatal(err)
	}
	if got := dzLogoJSON(t, r); got != `{"target":"suppliers","total":2,"matched":1,"saved":1,"skipped":1,"failed":0,"errors":[]}` {
		t.Fatalf("kết quả %s", got)
	}
	m := jsval.AsMap(repo.cty["nccLogo"])
	if u := jsval.S(m.Val("ADES LIGHTING")); u == old || !strings.HasPrefix(u, "/files/dezonvn/logos/") || !strings.HasSuffix(u, "-f3.png") {
		t.Fatalf("logo cũ chưa được thay: %s", dzLogoJSON(t, m))
	}
	if m.Val("Tu Tai") != "/files/docs/x.jpg" || fh.hits[up+"tutai.png"] != 0 {
		t.Fatalf("logo người dùng bị đụng: %s", dzLogoJSON(t, m))
	}
	f, _, err := s.dzLogo.files.Open(strings.TrimPrefix(jsval.S(m.Val("ADES LIGHTING")), "/files/"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if c, f, err := image.DecodeConfig(bytes.NewReader(b)); err != nil || f != "png" || c.Width != dzFitW || c.Height != dzFitH || string(b) == png {
		t.Fatal("file lưu phải là PNG đã chuẩn hoá vừa khung")
	}

	up2 := "https://dezon.vn/wp-content/uploads/2026/05/"
	fh2 := dzNewFake()
	dzLogoPage(fh2, dzListPartners, dzLogoJSON(t, []any{dzWP("EDG Design", "edg-design", "", up2+"edg.png")}))
	dzLogoPage(fh2, dzListArchitects, dzLogoJSON(t, []any{dzWP("Nguyen Van A", "nguyen-van-a", "", up2+"a.png")}))
	dzLogoPage(fh2, dzListCreators, `[]`)
	fh2.pages[up2+"edg.png"], fh2.pages[up2+"a.png"] = png, png
	oldAbs := "https://pro.dezon.vn/files/dezonvn/logos/fedcba9876543210.jpg"
	repo2 := &dzLogoMemRepo{cty: map[string]any{"ntkInfo": []any{
		omap.Of("id", "a", "loai", "kts", "ten", "Nguyễn Văn A", "anh", oldAbs, "gioiThieu", "giữ"),
		omap.Of("id", "b", "loai", "studio", "ten", "EDG Design", "anh", "/files/docs/edg.jpg"),
	}}}
	s2 := newDzLogoSvc(t, repo2, fh2)
	r, err = s2.ImportDezonvnLogos(ctx, nil, "designers")
	if err != nil {
		t.Fatal(err)
	}
	if got := dzLogoJSON(t, r); got != `{"target":"designers","total":2,"matched":1,"saved":1,"skipped":1,"failed":0,"errors":[]}` {
		t.Fatalf("kết quả %s", got)
	}
	list := jsval.AsArray(repo2.cty["ntkInfo"])
	a, b2 := jsval.AsMap(list[0]), jsval.AsMap(list[1])
	if u := jsval.S(a.Val("anh")); len(list) != 2 || !strings.HasSuffix(u, "-g.png") || a.Val("gioiThieu") != "giữ" ||
		b2.Val("anh") != "/files/docs/edg.jpg" || fh2.hits[up2+"edg.png"] != 0 {
		t.Fatalf("ntkInfo %s", dzLogoJSON(t, list))
	}

	// chạy lại: logo mới (-g.png) đã là file gốc -> bỏ qua, không tải lại
	n := fh.imageHits()
	r, _ = s.ImportDezonvnLogos(ctx, nil, "suppliers")
	if jsval.ToNumber(r.Val("skipped")) != 2 || jsval.ToNumber(r.Val("saved")) != 0 || fh.imageHits() != n {
		t.Fatalf("lần 2: %s", dzLogoJSON(t, r))
	}
}

// dzFitSrc: ảnh nguồn PNG w x h tô bg, khối fg kích thước bw x bh ở giữa.
func dzFitSrc(t *testing.T, w, h, bw, bh int, bg, fg color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	x, y := (w-bw)/2, (h-bh)/2
	draw.Draw(img, image.Rect(x, y, x+bw, y+bh), &image.Uniform{fg}, image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func dzFitOut(t *testing.T, name string, src []byte) image.Image {
	t.Helper()
	out, err := dzLogoFit(src)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	img, f, err := image.Decode(bytes.NewReader(out))
	if err != nil || f != "png" || img.Bounds().Dx() != dzFitW || img.Bounds().Dy() != dzFitH {
		t.Fatalf("%s: định dạng %q err %v cỡ %v", name, f, err, img.Bounds())
	}
	return img
}

func dzFitGray(img image.Image, x, y int) int {
	c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	return (int(c.R) + int(c.G) + int(c.B)) / 3
}

// Logo NCC chuẩn hoá vừa khung 16:10: cắt lề nền, logo phủ 82% rộng, nền khung = nền logo (trong suốt -> trắng).
func TestDzLogoFit(t *testing.T) {
	white, black := color.NRGBA{255, 255, 255, 255}, color.NRGBA{0, 0, 0, 255}
	img := dzFitOut(t, "nền trắng", dzFitSrc(t, 400, 400, 200, 40, white, black))
	if dzFitGray(img, 0, 0) < 250 || dzFitGray(img, dzFitW-1, dzFitH-1) < 250 || dzFitGray(img, dzFitW/2, dzFitH/2) > 5 {
		t.Fatal("nền trắng: góc phải trắng, giữa phải đen")
	}
	ink := 0
	for x := 0; x < dzFitW; x++ {
		if dzFitGray(img, x, dzFitH/2) < 128 {
			ink++
		}
	}
	if want := int(dzFitW * dzFitBoxW); ink < want-4 || ink > want+4 { // lề trắng 400x400 đã cắt, khối 200x40 phóng tới 82% rộng
		t.Fatalf("khối đen rộng %d px, cần ~%d", ink, want)
	}
	if dzFitGray(img, dzFitW/2, dzFitH/2-140) < 250 { // cao 40 x 6.56 = 262 px quanh tâm
		t.Fatal("khối đen cao quá")
	}

	img = dzFitOut(t, "nền đen", dzFitSrc(t, 300, 200, 100, 30, black, white))
	if dzFitGray(img, 0, 0) > 5 || dzFitGray(img, dzFitW-1, 0) > 5 || dzFitGray(img, dzFitW/2, dzFitH/2) < 250 {
		t.Fatal("nền đen: góc phải đen, giữa phải trắng")
	}

	img = dzFitOut(t, "nền trong suốt", dzFitSrc(t, 200, 100, 50, 20, color.NRGBA{}, color.NRGBA{200, 0, 0, 255}))
	if c := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); c != white {
		t.Fatalf("nền trong suốt: góc %v, cần trắng", c)
	}
	if c := color.NRGBAModel.Convert(img.At(dzFitW/2, dzFitH/2)).(color.NRGBA); c.R < 190 || c.G > 10 || c.A != 255 {
		t.Fatalf("nền trong suốt: giữa %v, cần đỏ", c)
	}

	// ảnh 1 px, ảnh toàn nền, ảnh dài mảnh: không lỗi, không tràn
	dzFitOut(t, "1 px", dzFitSrc(t, 1, 1, 1, 1, black, black))
	dzFitOut(t, "toàn nền", dzFitSrc(t, 50, 50, 0, 0, white, white))
	dzFitOut(t, "dài mảnh", dzFitSrc(t, 3000, 2, 2990, 1, white, black))
	dzFitOut(t, "cao mảnh", dzFitSrc(t, 1, 900, 1, 900, white, black))

	for name, buf := range map[string][]byte{"svg": []byte("<svg/>"), "rỗng": nil, "PNG hỏng": dzFitSrc(t, 20, 20, 5, 5, white, black)[:40]} {
		if _, err := dzLogoFit(buf); err != errDzImage {
			t.Fatalf("%s: lỗi %v, cần errDzImage", name, err)
		}
	}
}

func TestDzLogoOldNcc(t *testing.T) {
	for v, want := range map[any]bool{
		"/files/dezonvn/logos/0123456789abcdef.jpg":                       true,
		"/files/dezonvn/logos/0123456789abcdef-g.png":                     true,
		"https://pro.dezon.vn/files/dezonvn/logos/0123456789abcdef-g.jpg": true,
		" /files/dezonvn/logos/0123456789abcdef-g.webp ":                  true,
		"/files/dezonvn/logos/0123456789abcdef-g.gif":                     true,
		"/files/dezonvn/logos/0123456789abcdef-f.png":                     true,
		"/files/dezonvn/logos/0123456789abcdef-f2.png":                    true,
		"/files/dezonvn/logos/0123456789abcdef-f3.png":                    false,
		"/files/dezonvn/logos/0123456789abcdef-g.bmp":                     false,
		"/files/dezonvn/logos/0123456789ABCDEF-g.png":                     false,
		"/files/dezonvn/12/0123456789abcdef-g.png":                        false,
		"/files/docs/x.png":                                               false,
		"":                                                                false,
		1.0:                                                               false,
		nil:                                                               false,
	} {
		if got := dzLogoOldNcc(v); got != want {
			t.Errorf("dzLogoOldNcc(%#v) = %v, cần %v", v, got, want)
		}
	}
}

// Logo NCC bản cũ (<16 hex>.jpg, <16 hex>-g.<đuôi>) được thay bằng -f3.png; -f3.png và logo người dùng giữ nguyên;
// KTS / studio vẫn lưu file gốc -g.<đuôi>, ảnh -g.* đã có không bị tải lại.
func TestDezonLogosReplaceOldFit(t *testing.T) {
	png := string(dzPNG(t, 60, 40))
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "admin", CongTyID: "c1"})
	up := "https://shop.dezon.vn/wp-content/uploads/"
	fh := dzNewFake()
	dzLogoPage(fh, dzListSuppliers, dzLogoJSON(t, []any{
		dzWP("Alpha", "alpha", "", up+"alpha.png"), dzWP("Beta", "beta", "", up+"beta.png"),
		dzWP("Gamma", "gamma", "", up+"gamma.png"), dzWP("Delta", "delta", "", up+"delta.png"),
	}))
	dzLogoPage(fh, dzListBrands, `[]`)
	for _, f := range []string{"alpha.png", "beta.png", "gamma.png", "delta.png"} {
		fh.pages[up+f] = png
	}
	fitted := "/files/dezonvn/logos/aaaaaaaaaaaaaaaa-f3.png"
	repo := &dzLogoMemRepo{brands: []string{"Alpha", "Beta", "Gamma", "Delta"}, cty: map[string]any{"nccLogo": omap.Of(
		"Alpha", "/files/dezonvn/logos/0123456789abcdef-g.png",
		"Beta", "/files/dezonvn/logos/fedcba9876543210.jpg",
		"Gamma", "/files/docs/gamma.png",
		"Delta", fitted)}}
	s := newDzLogoSvc(t, repo, fh)
	r, err := s.ImportDezonvnLogos(ctx, nil, "suppliers")
	if err != nil {
		t.Fatal(err)
	}
	if got := dzLogoJSON(t, r); got != `{"target":"suppliers","total":4,"matched":2,"saved":2,"skipped":2,"failed":0,"errors":[]}` {
		t.Fatalf("kết quả %s", got)
	}
	m := jsval.AsMap(repo.cty["nccLogo"])
	for _, k := range []string{"Alpha", "Beta"} {
		if u := jsval.S(m.Val(k)); !strings.HasPrefix(u, "/files/dezonvn/logos/") || !strings.HasSuffix(u, "-f3.png") || dzLogoOldNcc(u) {
			t.Fatalf("logo %s chưa thay: %s", k, dzLogoJSON(t, m))
		}
	}
	if m.Val("Gamma") != "/files/docs/gamma.png" || m.Val("Delta") != fitted || fh.hits[up+"gamma.png"] != 0 || fh.hits[up+"delta.png"] != 0 {
		t.Fatalf("logo người dùng / -f3.png bị đụng: %s", dzLogoJSON(t, m))
	}

	up2 := "https://dezon.vn/wp-content/uploads/2026/05/"
	fh2 := dzNewFake()
	dzLogoPage(fh2, dzListPartners, dzLogoJSON(t, []any{dzWP("EDG Design", "edg-design", "", up2+"edg.png")}))
	dzLogoPage(fh2, dzListArchitects, dzLogoJSON(t, []any{dzWP("Nguyen Van A", "nguyen-van-a", "", up2+"a.png")}))
	dzLogoPage(fh2, dzListCreators, `[]`)
	fh2.pages[up2+"edg.png"], fh2.pages[up2+"a.png"] = png, png
	keepG := "/files/dezonvn/logos/0123456789abcdef-g.png"
	repo2 := &dzLogoMemRepo{cty: map[string]any{"ntkInfo": []any{
		omap.Of("id", "a", "loai", "kts", "ten", "Nguyễn Văn A", "anh", ""),
		omap.Of("id", "b", "loai", "studio", "ten", "EDG Design", "anh", keepG),
	}}}
	r, err = newDzLogoSvc(t, repo2, fh2).ImportDezonvnLogos(ctx, nil, "designers")
	if err != nil {
		t.Fatal(err)
	}
	list := jsval.AsArray(repo2.cty["ntkInfo"])
	a, b := jsval.AsMap(list[0]), jsval.AsMap(list[1])
	if u := jsval.S(a.Val("anh")); jsval.ToNumber(r.Val("saved")) != 1 || !strings.HasSuffix(u, "-g.png") || b.Val("anh") != keepG || fh2.hits[up2+"edg.png"] != 0 {
		t.Fatalf("designers %s, ntkInfo %s", dzLogoJSON(t, r), dzLogoJSON(t, list))
	}
}

func BenchmarkDzLogoFit(b *testing.B) {
	src := dzPNG(b, 3000, 2000)
	for i := 0; i < b.N; i++ {
		if _, err := dzLogoFit(src); err != nil {
			b.Fatal(err)
		}
	}
}

// Logo nằm trên "tấm" màu khác nền ngoài (viền đen, ô xám giữa có chữ trắng): khung lấy màu tấm, không còn ô lệch màu.
func TestDzLogoFitPanel(t *testing.T) {
	black, gray, white := color.NRGBA{0, 0, 0, 255}, color.NRGBA{60, 60, 60, 255}, color.NRGBA{255, 255, 255, 255}
	img := image.NewNRGBA(image.Rect(0, 0, 600, 600))
	draw.Draw(img, img.Bounds(), &image.Uniform{black}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(150, 150, 450, 450), &image.Uniform{gray}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(200, 280, 400, 320), &image.Uniform{white}, image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	out := dzFitOut(t, "tấm xám", b.Bytes())
	if g := dzFitGray(out, 0, 0); g < 55 || g > 65 {
		t.Fatalf("góc phải màu tấm xám (60), được %d", g)
	}
	if dzFitGray(out, dzFitW/2, dzFitH/2) < 250 {
		t.Fatal("giữa phải là chữ trắng")
	}
	// Logo là khối đặc trên nền khác (không có gì bên trong): giữ nguyên, không bóc mất logo.
	solid := dzFitOut(t, "khối đặc", dzFitSrc(t, 400, 400, 200, 40, white, black))
	if dzFitGray(solid, 0, 0) < 250 || dzFitGray(solid, dzFitW/2, dzFitH/2) > 5 {
		t.Fatal("khối đặc: góc trắng, giữa đen")
	}
}

// Tấm tô chuyển màu (Panasonic: ngoài xám, tấm đen -> xám rất đậm, chữ trắng; mép tấm có viền mảnh): nền khung = màu sát quanh chữ.
func TestDzLogoFitGradientPanel(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 800, 500))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{51, 51, 51, 255}}, image.Point{}, draw.Src)
	for y := 100; y < 400; y++ {
		d := y - 250
		if d < 0 {
			d = -d
		}
		v := uint8(d * 25 / 150)
		draw.Draw(img, image.Rect(150, y, 650, y+1), &image.Uniform{color.NRGBA{v, v, v, 255}}, image.Point{}, draw.Src)
	}
	draw.Draw(img, image.Rect(150, 399, 650, 400), &image.Uniform{color.NRGBA{120, 120, 120, 255}}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(220, 225, 580, 275), &image.Uniform{color.NRGBA{255, 255, 255, 255}}, image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	out := dzFitOut(t, "tấm chuyển màu", b.Bytes())
	if g := dzFitGray(out, 0, 0); g > 20 {
		t.Fatalf("góc phải gần đen như sát quanh chữ, được %d", g)
	}
	if dzFitGray(out, dzFitW/2, dzFitH/2) < 250 {
		t.Fatal("giữa phải là chữ trắng")
	}
}
