package quoterequests

import (
	"context"
	"errors"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
)

// fakeProducts: danh mục mỗi tài khoản được xem; đếm số lần đọc.
type fakeProducts struct {
	by    map[string][]any
	err   error
	reads int
}

func (f *fakeProducts) GetProductsFor(_ context.Context, a *actor.Actor) ([]any, error) {
	f.reads++
	return f.by[jsval.Str(a.UID)], f.err
}

// product: sản phẩm danh mục với khối raw và các khoá định dạng sẵn kv.
func product(id, ma string, raw *omap.Map, kv ...any) *omap.Map {
	p := omap.Of("ma", ma, "recordId", id, "giaBanLe", bait, "donGiaVon", bait, "ncc", "BAIT-ncc", "raw", raw)
	for i := 0; i < len(kv); i += 2 {
		p.Set(kv[i].(string), kv[i+1])
	}
	return p
}

// lineSpID: fakeLines với extra.spId cho dòng 11.
type lineSpID struct {
	fakeLines
	id any
}

func (l lineSpID) GetLinesFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	out, err := l.fakeLines.GetLinesFor(ctx, a, maDA)
	jsval.AsMap(out[0]).Set("extra", omap.Of("spId", l.id))
	return out, err
}

// specsSeen: gửi dòng 11 với columns -> khối specs của dòng ở bên gửi, đã so giống hệt bên nhận.
func (e *env) specsSeen(columns string) string {
	e.t.Helper()
	id, err := e.sendCols(columns)
	if err != nil {
		e.t.Fatal(err)
	}
	got := js(e.t, item(e.get("a1", id), 0).Val("specs"))
	if ncc := js(e.t, item(e.supplierGet("x1", id), 0).Val("specs")); ncc != got {
		e.t.Errorf("hai bên khác nhau: gửi %s, nhận %s", got, ncc)
	}
	return got
}

// Không cột nào là giá, chiết khấu, nhà cung cấp, ghi chú, trạng thái, SKU, người, ngày, file; khoá không trùng, nằm trong khối raw của sản phẩm.
func TestCotThongSoAnToan(t *testing.T) {
	inRaw, basic := map[string]bool{}, map[string]bool{}
	for _, c := range categories.DBLabel2Col {
		inRaw[c.Col] = true
	}
	for _, c := range sentCols {
		basic[c.label] = true
	}
	badCol := regexp.MustCompile(`^(gia|ck|ln)_|_(gia|ck|ncc)(_|$)|^(ma_sp|ten_sp|thuong_hieu|nha_cung_cap|nganh|dvt|sku|anh_sp|trang_thai|da_duyet|nhom_bt|cong_ty_id|id|thong_so_file|huong_dan_lap_dat)$|ghi_chu|^nguoi_|^ngay_|_at$|^link|^file`)
	badLabel := regexp.MustCompile(`\b(gia|chiet khau|loi nhuan|nha cung cap|ncc|ghi chu|trang thai|sku|nguoi|ngay|file|link|tai lieu|catalogue)\b`)
	okName := map[string]bool{"gia_do_dan_nong": true, "trang_thai_vat_ly": true} // "Giá đỡ dàn nóng", "Trạng thái vật lý"
	seen := map[string]bool{}
	for _, c := range specCols {
		if seen[c.key] || c.key != "sp."+c.col || c.label == "" || c.group == "" || len(c.key) >= 40 {
			t.Errorf("cột hỏng hoặc trùng: %+v", c)
		}
		seen[c.key] = true
		if !okName[c.col] && (badCol.MatchString(c.col) || badLabel.MatchString(specs.BoDau(c.label))) {
			t.Errorf("cột không được gửi cho nhà cung cấp: %+v", c)
		}
		if !inRaw[c.col] || basic[c.label] {
			t.Errorf("cột không có trong sản phẩm, hoặc trùng nhãn cột cơ bản: %+v", c)
		}
	}
	for _, col := range []string{"gia_ban_le", "gia_dai_ly", "ck_dai_ly_pct", "gia_ban_bo_nguon", "nha_cung_cap", "ghi_chu", "gc_lap_dat", "trang_thai", "ma_sp",
		"nguoi_tao", "ngay_tao", "link_datasheet", "file_ban_ve", "thong_so_file"} {
		if seen["sp."+col] {
			t.Errorf("%s nằm trong danh sách cho phép", col)
		}
	}
	for _, s := range []*specs.Spec{specs.VS, specs.SON2, specs.CT, specs.DL, specs.GACH, specs.CUA} {
		for _, lb := range s.Metric.Keys() {
			if col := s.MetricCol(lb); !seen["sp."+col] && !specSkip[col] {
				t.Errorf("thiếu thông số %s của %s", col, s.Name)
			}
		}
	}
	for col := range specProp {
		if !seen["sp."+col] {
			t.Errorf("specProp có cột lạ %s", col)
		}
	}
}

// GET /quote-requests/columns: không bị /:id nuốt; đủ cột cơ bản (group rỗng) rồi cột thông số; quyền như danh sách yêu cầu.
func TestDanhMucCotHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := newEnv(t)
	call := func(uid string) (int, string) {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			ctx, a := as(uid)
			c.Request = c.Request.WithContext(ctx)
			actor.Set(c, a)
		})
		e.s.RegisterRoutes(r.Group("/api/v1"))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/quote-requests/columns", nil))
		return w.Code, w.Body.String()
	}
	for uid, want := range map[string]int{"a1": 200, "xem": 200, "khong": 403, "x1": 403} {
		if code, body := call(uid); code != want {
			t.Errorf("%s: %d %s", uid, code, body)
		}
	}
	_, body := call("a1")
	list := jsval.AsArray(jsval.AsMap(obj(t, body).Val("result")).Val("columns"))
	if len(list) != len(sentCols)+len(specCols) || js(t, list[0]) != `{"key":"image","label":"Ảnh","group":""}` ||
		js(t, list[9]) != `{"key":"unit","label":"ĐVT","group":""}` || js(t, list[10]) != `{"key":"sp.dong_sp","label":"Dòng sản phẩm","group":"Thông số chung"}` {
		t.Errorf("danh mục cột: %s", body)
	}
	for _, want := range []string{`{"key":"sp.mau_sac","label":"Màu sắc","group":"Thông số chung"}`, `{"key":"sp.he_thong_xa","label":"Hệ thống xả","group":"Thiết bị vệ sinh"}`,
		`{"key":"sp.cri","label":"CRI","group":"Thiết bị đèn"}`} {
		if strings.Count(body, want) != 1 {
			t.Errorf("thiếu hoặc lặp %s", want)
		}
	}
}

func TestCotThongSoKhongHopLe(t *testing.T) {
	e := newEnv(t)
	e.s.products = &fakeProducts{}
	for _, k := range []string{"sp.gia_ban_le", "sp.gia_dai_ly", "sp.ck_dai_ly_pct", "sp.gia_ban_bo_nguon", "sp.nha_cung_cap", "sp.ghi_chu", "sp.gc_lap_dat", "sp.trang_thai",
		"sp.nguoi_tao", "sp.file_ban_ve", "sp.khong_co", "sp.", "kieu_lap_dat", "SP.kieu_lap_dat"} {
		if _, err := e.sendCols(`["image","` + k + `"]`); err == nil || err.Error() != "Cột gửi cho nhà cung cấp không hợp lệ" {
			t.Errorf("%s: %v", k, err)
		} else {
			e.code(err, 400)
		}
	}
	keys := func(n int) string {
		out := []string{"image", "image"}
		for _, c := range specCols[:n-1] {
			out = append(out, c.key, c.key)
		}
		return `["` + strings.Join(out, `","`) + `"]`
	}
	if _, err := e.sendCols(keys(41)); err == nil || err.Error() != "Mỗi yêu cầu gửi tối đa 40 cột" {
		t.Errorf("41 cột: %v", err)
	} else {
		e.code(err, 400)
	}
	if len(e.r.reqs) != 0 {
		t.Error("cột sai mà vẫn ghi")
	}
	if _, err := e.sendCols(keys(40)); err != nil {
		t.Errorf("40 cột: %v", err)
	}
}

func TestThongSoTuDanhMuc(t *testing.T) {
	const cols = `["sp.kieu_lap_dat","brand","sp.cong_suat_w"]`
	treo, dat := omap.Of("kieu_lap_dat", "Treo tường", "cong_suat_w", "7"), omap.Of("kieu_lap_dat", "Đặt sàn", "cong_suat_w", "7")
	for name, c := range map[string]struct {
		products []any
		spID     any
		want     string
	}{
		"theo mã, không phân biệt hoa thường": {[]any{product("p1", " sp-11 ", treo, "congSuat", "7W")}, nil, `{"sp.kieu_lap_dat":"Treo tường","sp.cong_suat_w":"7W"}`},
		"theo spId giữa nhiều biến thể": {[]any{product("p1", "SP-11", treo, "congSuat", "7W"), product("p2", "SP-11", dat, "congSuat", "7W")}, "p2",
			`{"sp.kieu_lap_dat":"Đặt sàn","sp.cong_suat_w":"7W"}`},
		"spId là số":                     {[]any{product("7", "KHAC", dat)}, 7.0, `{"sp.kieu_lap_dat":"Đặt sàn","sp.cong_suat_w":"7"}`},
		"cùng mã, chỉ lấy ô giống nhau":  {[]any{product("p1", "SP-11", treo, "congSuat", "7W"), product("p2", "SP-11", dat, "congSuat", "7W")}, nil, `{"sp.kieu_lap_dat":"","sp.cong_suat_w":"7W"}`},
		"cùng mã, một bản để trống":      {[]any{product("p1", "SP-11", treo), product("p2", "SP-11", omap.New())}, nil, `{"sp.kieu_lap_dat":"","sp.cong_suat_w":""}`},
		"spId bị ẩn, không đoán theo mã": {[]any{product("p1", "SP-11", treo)}, "p-an", `{"sp.kieu_lap_dat":"","sp.cong_suat_w":""}`},
		"sản phẩm bị ẩn với người gửi":   {[]any{product("p9", "SP-99", treo)}, nil, `{"sp.kieu_lap_dat":"","sp.cong_suat_w":""}`},
		"raw thiếu khoá ô trống":         {[]any{product("p1", "SP-11", omap.New())}, nil, `{"sp.kieu_lap_dat":"","sp.cong_suat_w":""}`},
		"ô bị ẩn theo người tạo": {[]any{product("p1", "SP-11", treo.Clone().Set("_an", []any{"kieu_lap_dat"}), "congSuat", "7W", "_an", []any{"congSuat"})}, nil,
			`{"sp.kieu_lap_dat":"","sp.cong_suat_w":""}`},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			// tài khoản khác thấy đủ: chứng minh đọc theo quyền của người gửi
			f := &fakeProducts{by: map[string][]any{"a1": c.products, "xem": {product("p-an", "SP-11", treo)}}}
			e.s.products = f
			if c.spID != nil {
				e.s.lines = lineSpID{id: c.spID}
			}
			if got := e.specsSeen(cols); got != c.want {
				t.Errorf("specs = %s, muốn %s", got, c.want)
			}
			if f.reads != 1 {
				t.Errorf("đọc danh mục %d lần", f.reads)
			}
		})
	}
}

// Nhóm sản phẩm để trống lấy theo Dòng sản phẩm, trừ khi ô bị ẩn.
func TestNhomSanPhamTheoDong(t *testing.T) {
	p := product("p1", "A", omap.New(), "dongSanPham", "Neo")
	if got := specValue(p, "nhom_sp"); got != "Neo" {
		t.Errorf("nhóm trống: %q", got)
	}
	p.Set("raw", omap.Of("nhom_sp", "", "_an", []any{"nhom_sp"}))
	if got := specValue(p, "nhom_sp"); got != "" {
		t.Errorf("nhóm bị ẩn: %q", got)
	}
}

// Chi tiết hai bên: columns, specColumns đúng thứ tự gửi, specs ngay sau drawingCode; nhà cung cấp chỉ nhận cột đã chọn.
func TestChiTietCotThongSo(t *testing.T) {
	e := newEnv(t)
	e.s.products = &fakeProducts{by: map[string][]any{"a1": {product("p1", "SP-11", omap.Of("kieu_lap_dat", "Treo tường", "tam_xa", "BAIT-305", "ghi_chu", "BAIT-gc"))}}}
	id, err := e.sendCols(`["sp.kieu_lap_dat","unit","sp.cri","image","sp.kieu_lap_dat"]`)
	if err != nil {
		t.Fatal(err)
	}
	line := `"items":[{"id":` + jsval.Str(item(e.get("a1", id), 0).Val("id")) + `,"unitPrice":1000}]`
	for when, d := range map[string]*omap.Map{"bên gửi": e.get("a1", id), "GET": e.supplierGet("x1", id),
		"PUT": e.ok(e.save("x1", id, `{"version":1,"submit":true,`+line+`}`)), "decline": e.ok(e.decline("x1", id, `{"version":2,"reason":"Hết"}`))} {
		if got := js(t, d.Val("columns")); got != `["image","unit","sp.kieu_lap_dat","sp.cri"]` {
			t.Errorf("%s: columns %s", when, got)
		}
		if got := js(t, d.Val("specColumns")); got != `[{"key":"sp.kieu_lap_dat","label":"Kiểu lắp đặt"},{"key":"sp.cri","label":"CRI"}]` {
			t.Errorf("%s: specColumns %s", when, got)
		}
		if k := d.Keys(); slices.Index(k, "specColumns") != slices.Index(k, "columns")+1 {
			t.Errorf("%s: thứ tự khoá %v", when, k)
		}
		it := item(d, 0)
		if k := it.Keys(); slices.Index(k, "specs") != slices.Index(k, "drawingCode")+1 || js(t, it.Val("specs")) != `{"sp.kieu_lap_dat":"Treo tường","sp.cri":""}` {
			t.Errorf("%s: specs %s", when, js(t, it))
		}
		if raw := js(t, d); when != "bên gửi" && (strings.Contains(raw, "BAIT") || strings.Contains(raw, "777777") || strings.Contains(raw, "SP-11")) {
			t.Errorf("%s: lộ cột không chọn: %s", when, raw)
		}
	}
}

func TestDocDanhMucKhiCan(t *testing.T) {
	e := newEnv(t)
	f := &fakeProducts{err: errors.New("hỏng")}
	e.s.products = f
	for _, columns := range []string{"", "[]", `["image","unit"]`} {
		if got := e.specsSeen(columns); got != "{}" || f.reads != 0 {
			t.Errorf("%s: specs %s, đọc danh mục %d lần", columns, got, f.reads)
		}
	}
	n := len(e.r.reqs)
	if _, err := e.sendCols(`["sp.cri"]`); err == nil || f.reads != 1 || len(e.r.reqs) != n {
		t.Errorf("đọc danh mục lỗi mà vẫn gửi: %v", err)
	}
	e.s.products = nil
	_, err := e.sendCols(`["sp.cri"]`)
	e.code(err, 503)
}
