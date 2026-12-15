package materials

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const hmSonNT = "Sơn ngoại thất"

func TestSonNuocSP(t *testing.T) {
	for _, c := range []struct {
		ten     string
		vao, ra *omap.Map
	}{
		{"không ngành + hạng mục sơn", omap.Of(nhanHangMuc, "son ngoai that"), omap.Of(nhanHangMuc, "son ngoai that", nhanNganh, "son2")},
		{"ngành trống + hạng mục sơn", omap.Of(nhanNganh, " ", nhanHangMuc, hmSonNT), omap.Of(nhanNganh, "son2", nhanHangMuc, hmSonNT)},
		{"son", omap.Of(nhanNganh, "son"), omap.Of(nhanNganh, "son2")},
		{"son có khoảng trắng", omap.Of(nhanNganh, " son "), omap.Of(nhanNganh, "son2")},
		{"không ngành + hạng mục khác", omap.Of(nhanHangMuc, "Đèn downlight"), omap.Of(nhanHangMuc, "Đèn downlight")},
		{"rỗng", omap.New(), omap.New()},
	} {
		if got := sonNuocSP(c.vao); got != any(c.vao) || js(got) != js(c.ra) {
			t.Errorf("%s: %s, muốn %s", c.ten, js(got), js(c.ra))
		}
	}
	// Ngành gửi lên thắng hạng mục
	for _, ng := range []string{"den", "vs", "ct", "dl", "gach", "son2"} {
		m := omap.Of(nhanNganh, ng, nhanHangMuc, hmSonNT)
		truoc := js(m)
		if sonNuocSP(m); js(m) != truoc {
			t.Errorf("sonNuocSP đổi ngành %s: %s", ng, js(m))
		}
		if sonNuocSua(m); js(m) != truoc {
			t.Errorf("sonNuocSua đổi ngành %s: %s", ng, js(m))
		}
	}
	// Thân không phải object giữ nguyên
	for _, v := range []any{nil, jsval.Undefined, "son", 1.0, true, (*omap.Map)(nil)} {
		if sonNuocSP(v) != v || sonNuocSua(v) != v || sonNuocNhap(v) != v {
			t.Errorf("thân %#v bị đổi", v)
		}
	}
	ds := []any{"son", 1.0}
	if js(sonNuocSP(ds)) != js([]any{"son", 1.0}) || js(sonNuocSua(ds)) != js([]any{"son", 1.0}) {
		t.Errorf("thân mảng bị đổi: %s", js(ds))
	}
}

func TestSonNuocSua(t *testing.T) {
	for _, c := range []struct{ vao, ra *omap.Map }{
		{omap.Of(nhanNganh, "son", nhanTen, "A"), omap.Of(nhanNganh, "son2", nhanTen, "A")},
		{omap.Of(nhanHangMuc, hmSonNT), omap.Of(nhanHangMuc, hmSonNT)}, // không gửi ngành thì không thêm khoá
		{omap.Of(nhanNganh, "", nhanHangMuc, hmSonNT), omap.Of(nhanNganh, "", nhanHangMuc, hmSonNT)},
		{omap.New(), omap.New()},
	} {
		if got := sonNuocSua(c.vao); js(got) != js(c.ra) {
			t.Errorf("%s, muốn %s", js(got), js(c.ra))
		}
	}
}

func TestSonNuocNhap(t *testing.T) {
	raw := func(kv ...any) *omap.Map { return omap.Of(kv...) }
	for _, c := range []struct {
		ten  string
		dong *omap.Map
		ng   any // _nganh sau khi chuẩn hoá
	}{
		{"_nganh son", omap.Of("_nganh", "son", "_raw", raw(nhanHangMuc, hmSonNT)), "son2"},
		{"hạng mục sơn trong file", omap.Of("_raw", raw(nhanHangMuc, hmSonNT)), "son2"},
		{"hạng mục sơn ngoài _raw", omap.Of("hangMuc", hmSonNT, "_raw", raw(nhanTen, "A")), "son2"},
		{"không có _raw", omap.Of("hangMuc", hmSonNT), "son2"},
		{"ngành son trong file", omap.Of("_nganh", "", "_raw", raw(nhanNganh, "son")), "son2"},
		// _nganh không có bộ thông số: ImportCommit bỏ qua rồi đoán theo file, không được lọt ra son
		{"_nganh den + hạng mục sơn", omap.Of("_nganh", "den", "_raw", raw(nhanHangMuc, hmSonNT)), "son2"},
		{"_nganh den, không _raw", omap.Of("_nganh", "den", "hangMuc", hmSonNT), "son2"},
		{"ngành den trong file", omap.Of("_nganh", "den", "_raw", raw(nhanNganh, "den", nhanHangMuc, hmSonNT)), "den"},
		{"đèn", omap.Of("_nganh", "den", "_raw", raw(nhanHangMuc, "Đèn downlight")), "den"},
		{"vs", omap.Of("_nganh", "vs", "_raw", raw(nhanHangMuc, hmSonNT)), "vs"},
		{"ct", omap.Of("_nganh", "ct", "_raw", raw(nhanHangMuc, hmSonNT)), "ct"},
		{"dl", omap.Of("_nganh", "dl", "_raw", raw(nhanHangMuc, hmSonNT)), "dl"},
		{"gach", omap.Of("_nganh", "gach", "_raw", raw(nhanHangMuc, hmSonNT)), "gach"},
		{"son2", omap.Of("_nganh", "son2", "_raw", raw(nhanHangMuc, hmSonNT)), "son2"},
	} {
		truoc := js(c.dong.Val("_raw"))
		sonNuocNhap([]any{nil, "x", c.dong})
		if c.dong.Val("_nganh") != c.ng || js(c.dong.Val("_raw")) != truoc {
			t.Errorf("%s: %s, muốn _nganh %v", c.ten, js(c.dong), c.ng)
		}
	}
}

// ghiSP: thân lệnh insert vào db_san_pham mà repo giả ghi lại ("" = không có).
func ghiSP(r *suaRepo) string {
	for _, c := range r.calls {
		if strings.HasPrefix(c, "insert db_san_pham {") {
			return c
		}
	}
	return ""
}

func TestSonNuocSaver(t *testing.T) {
	s, _, r, ctx := itemSvc(itemAccess{})
	sv := s.Saver()
	if _, err := sv.SaveDbProduct(ctx, itemActor, omap.Of(nhanTen, "Sơn A", nhanMa, "S-1", nhanHangMuc, hmSonNT), nil); err != nil {
		t.Fatal(err)
	}
	if g := ghiSP(r); !strings.Contains(g, `"nganh":"son2"`) {
		t.Errorf("ghi %s", g)
	}
	// takeoff hỏi thêm danh mục qua chính Saver (ép kiểu sang CatalogReader)
	if _, ok := sv.(contracts.CatalogReader); !ok {
		t.Error("Saver() mất contracts.CatalogReader")
	}
	if _, err := sv.SaveDbProduct(ctx, nil, nil, nil); err == nil || err.Error() != "Chưa có Tên sản phẩm." {
		t.Errorf("data nil: %v", err)
	}
}

// Route REST đã nối bước chuẩn hoá: không lệnh ghi nào còn ngành son. Cổng cũ POST /api/:fn cố ý giữ như Node (testdata/unit.json).
func TestSonNuocHandler(t *testing.T) {
	son := omap.Of("id", 7.0, "ma_sp", "S-1", "ten_sp", "Sơn A", "cong_ty_id", "c1", "nganh", "den", "hang_muc", hmSonNT)
	sp := func(ng string) string {
		return `{"TÊN SẢN PHẨM":"Sơn A","MÃ SẢN PHẨM":"S-1","HẠNG MỤC":"Sơn ngoại thất"` + ng + `}`
	}
	nhap := func(ng string) string {
		return `{"products":[{"_raw":{"TÊN SẢN PHẨM":"Sơn A","MÃ SẢN PHẨM":"S-1","HẠNG MỤC":"Sơn ngoại thất","MÀU SẮC":"Trắng","KÍCH THƯỚC":"18L","ĐỘ PHỦ":"11"}` + ng + `}]}`
	}
	for _, c := range []struct {
		ten, method, path, than string
		co                      bool // đã có sản phẩm: kiểm bản vá thay cho lệnh insert
	}{
		{"tạo, không ngành", "POST", "/products", sp(""), false},
		{"tạo, son", "POST", "/products", sp(`,"NGÀNH HÀNG":"son"`), false},
		{"sửa, son", "PATCH", "/products/7", `{"NGÀNH HÀNG":"son"}`, true},
		{"nhập, không ngành", "POST", "/product-imports/commit", nhap(""), false},
		{"nhập, son", "POST", "/product-imports/commit", nhap(`,"_nganh":"son"`), false},
		{"nhập, den", "POST", "/product-imports/commit", nhap(`,"_nganh":"den"`), false},
	} {
		var rows []*omap.Map
		if c.co {
			rows = append(rows, son)
		}
		s, _, r, _ := itemSvc(itemAccess{}, rows...)
		w := do(testEngine(s, itemActor), c.method, "/api/v1"+c.path, "application/json", []byte(c.than), true)
		if w.Code != 200 || strings.Contains(w.Body.String(), `"errors"`) {
			t.Errorf("%s: %d %s", c.ten, w.Code, w.Body.String())
		}
		if c.co {
			if len(r.va) != 1 || r.va[0].Val("nganh") != "son2" {
				t.Errorf("%s: bản vá %s", c.ten, js(r.va))
			}
		} else if g := ghiSP(r); !strings.Contains(g, `"nganh":"son2"`) {
			t.Errorf("%s: ghi %q", c.ten, g)
		}
	}
	// Sửa không gửi ngành: bản vá không có cột ngành
	s, _, r, _ := itemSvc(itemAccess{}, son)
	w := do(testEngine(s, itemActor), "PATCH", "/api/v1/products/7", "application/json", []byte(`{"TÊN SẢN PHẨM":"Sơn B","HẠNG MỤC":"Sơn ngoại thất"}`), true)
	if w.Code != 200 || len(r.va) != 1 || r.va[0].Has("nganh") || r.va[0].Val("ten_sp") != "Sơn B" {
		t.Errorf("sửa không ngành: %d %s %s", w.Code, w.Body.String(), js(r.va))
	}
}

// Trên qspro_gotest: đã có sản phẩm son2, lưu lại cùng mã + biến thể qua Saver() mà không gửi ngành (hoặc gửi son) thì cập nhật
// đúng dòng đó, không sinh dòng ngành son thứ hai. Dọn sạch ở cuối.
func TestSonNuocSaverDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	root := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	ns := database.Opt{NoScope: true}
	const ma, maCT = "ZZ_GOTEST_SONNUOC", "zz-gotest-sonnuoc"
	var ctID any
	don := func() {
		_, _ = db.Remove(root, "db_san_pham", database.Eq("ma_sp", ma), ns)
		_, _ = db.Remove(root, "db_san_pham_history", database.Eq("ma_sp", ma), ns)
		if ctID != nil {
			_, _ = db.Remove(root, "audit_log", database.Eq("cong_ty_id", ctID), ns)
		}
		_, _ = db.Remove(root, "cong_ty", database.Eq("ma", maCT), ns)
	}
	don()
	t.Cleanup(don)
	ct, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_GOTEST_SONNUOC", "ma", maCT), ns)
	if err != nil {
		t.Fatal(err)
	}
	ctID = ct[0].Val("id")
	deps := stubDeps{repo: db}
	s := New(Deps{DB: db, Auditor: deps, Users: deps, UserFmt: deps, Notifier: deps, Admins: deps, Uploader: &fakeUploader{}})
	a := &actor.Actor{U: "zz_sonnuoc_admin", R: "admin"}
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ctID})

	sp := func(gia float64) *omap.Map {
		return omap.Of(nhanTen, "ZZ sơn ngoại thất", nhanMa, ma, nhanHangMuc, hmSonNT, "MÀU SẮC", "Màu trắng", "KÍCH THƯỚC", "18L",
			"THƯƠNG HIỆU", "ZZ Dulux", "GIÁ BÁN LẺ", gia)
	}
	doc := func() []*omap.Map {
		t.Helper()
		rows, err := db.Select(root, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("ma_sp", ma), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	r, err := s.SaveDbProduct(ctx, a, sp(100).Set(nhanNganh, "son2"), nil)
	if err != nil || r.Val("created") != true {
		t.Fatalf("tạo: %v %s", err, js(r))
	}
	id := jsval.ToString(r.Val("id"))
	// có thương hiệu: lõi coi khác ngành là sản phẩm khác (sinh dòng thứ hai); không thương hiệu: lõi đè ngành dòng cũ thành son
	for i, d := range []*omap.Map{sp(200), sp(300).Set(nhanNganh, "son"), sp(400).Set("THƯƠNG HIỆU", "")} {
		gia := jsval.ToNumber(d.Val("GIÁ BÁN LẺ"))
		r, err := s.Saver().SaveDbProduct(ctx, a, d, nil)
		if err != nil || r.Val("updated") != true || jsval.ToString(r.Val("id")) != id {
			t.Fatalf("lưu lại %d: %v %s, muốn cập nhật id %s", i, err, js(r), id)
		}
		rows := doc()
		if len(rows) != 1 || rows[0].Val("nganh") != "son2" || jsval.ToNumber(rows[0].Val("gia_ban_le")) != gia {
			t.Fatalf("lưu lại %d: %d dòng %s", i, len(rows), js(rows))
		}
	}
}
