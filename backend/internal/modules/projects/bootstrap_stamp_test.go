package projects

import (
	"context"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

var reStamp = regexp.MustCompile(`,"stamp":"([0-9a-f]{32})"}}$`)

// getBoot: GET /api/v1/bootstrap<q> qua route thật, người xem a.
func getBoot(t *testing.T, s *Service, a *actor.Actor, q string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(func(c *gin.Context) { actor.Set(c, a) })
	s.RegisterRoutes(e.Group("/api/v1"))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/bootstrap"+q, nil))
	if w.Code != 200 {
		t.Fatalf("%s: %d %s", q, w.Code, w.Body.String())
	}
	return w.Body.String()
}

func stampOf(t *testing.T, body string) string {
	t.Helper()
	m := reStamp.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("không có stamp ở cuối: %.300s", body)
	}
	return m[1]
}

func TestBootstrapStamp(t *testing.T) {
	a := kdStaff()
	prods := func(gia float64) []any {
		return []any{omap.Of("ma", "M", "nhom", "A", "giaBanLe", gia), omap.Of("ma", "N", "nhom", "B", "giaBanLe", 5.0)}
	}
	lines := []any{omap.Of("lineId", "1", "donGiaVon", 7.0)}
	mk := func(acc itemAccess, gia float64) *Service {
		return New(Deps{Repo: &fakeRepo{}, Catalog: &viewCatalog{stubCatalog{products: prods(gia)}},
			Lines: &viewLines{stubLines{lines: lines}}, Access: acc})
	}
	full := itemAccess{tabs: "*"}
	s := mk(full, 9)

	// không gửi stamp / v: byte y như cũ (không có khoá stamp), cổng rpc cũng vậy
	old := getBoot(t, s, a, "?maDA=DA")
	if strings.Contains(old, `"stamp"`) {
		t.Errorf("không gửi stamp mà vẫn có stamp: %s", old)
	}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	if r, err := reg.Call(context.Background(), "bootstrap", a, "DA"); err != nil || strings.Contains(mustJSON(t, r), "stamp") {
		t.Errorf("rpc bootstrap đổi: %v", err)
	}

	// stamp rỗng: đủ dữ liệu, cùng byte cũ, thêm stamp ở cuối
	b1 := getBoot(t, s, a, "?maDA=DA&stamp=")
	st := stampOf(t, b1)
	if want := strings.TrimSuffix(old, "}}") + `,"stamp":"` + st + `"}}`; b1 != want {
		t.Errorf("stamp rỗng:\n  %s\n  %s", b1, want)
	}
	// v=2 cũng có stamp, cùng giá trị
	if b := getBoot(t, s, a, "?maDA=DA&v=2"); stampOf(t, b) != st {
		t.Errorf("v=2: %s", b)
	}
	// cùng dữ liệu, gửi lại stamp: chỉ báo không đổi
	if b := getBoot(t, s, a, "?maDA=DA&stamp="+st); b != `{"ok":true,"result":{"unchanged":true,"stamp":"`+st+`"}}` {
		t.Errorf("không đổi: %s", b)
	}
	// stamp sai: trả đủ
	if b := getBoot(t, s, a, "?maDA=DA&stamp=abc"); b != b1 {
		t.Errorf("stamp sai: %s", b)
	}
	// dự án đổi theo maDA không ảnh hưởng stamp (dòng không nằm trong băm, client tải /lines riêng)
	if b := getBoot(t, s, a, "?stamp="+st); !strings.Contains(b, `"unchanged":true`) {
		t.Errorf("không maDA: %s", b)
	}

	// đổi 1 sản phẩm: trả đủ, stamp mới
	s2 := mk(full, 10)
	b2 := getBoot(t, s2, a, "?maDA=DA&stamp="+st)
	if st2 := stampOf(t, b2); st2 == st || !strings.Contains(b2, `"giaBanLe":10`) {
		t.Errorf("đổi sản phẩm: %s", b2)
	}

	// người xem bị ẩn giá vốn: danh mục khác -> stamp khác, gửi stamp của người xem đủ quyền thì vẫn nhận đủ (đã cắt)
	s3 := mk(itemAccess{tabs: "*", hide: "von"}, 9)
	b3 := getBoot(t, s3, a, "?maDA=DA&stamp="+st)
	if st3 := stampOf(t, b3); st3 == st || !strings.Contains(b3, `"giaBanLe":0`) || strings.Contains(b3, `"giaBanLe":9`) {
		t.Errorf("khác quyền: %s", b3)
	}
}

// v=3: raw bỏ ô "", rawBlank kê cột đã bỏ, dấu bản riêng; danh mục đệm không bị sửa nên v=2 vẫn đủ ô.
func TestBootstrapTrimRaw(t *testing.T) {
	a := kdStaff()
	prods := []any{
		omap.Of("ma", "M", "nhom", "A", "raw", omap.Of("mau", "", "cao", "10", "so", 0.0, "rong", "")),
		omap.Of("ma", "N", "nhom", "B", "raw", omap.Of("mau", "Đỏ", "cao", "", "so", nil, "rong", "")),
		omap.Of("ma", "K", "nhom", "B"),
	}
	s := New(Deps{Repo: &fakeRepo{}, Catalog: &viewCatalog{stubCatalog{products: prods}},
		Lines: &viewLines{stubLines{}}, Access: itemAccess{tabs: "*"}})
	v2 := getBoot(t, s, a, "?v=2")
	v3 := getBoot(t, s, a, "?v=3")
	for _, w := range []string{`"raw":{"cao":"10","so":0}`, `"raw":{"mau":"Đỏ","so":null}`, `"rawBlank":["mau","rong","cao"],"stamp":`} {
		if !strings.Contains(v3, w) {
			t.Errorf("v=3 thiếu %s: %s", w, v3)
		}
	}
	if stampOf(t, v3) == stampOf(t, v2) {
		t.Error("v=2 và v=3 phải khác dấu bản")
	}
	if b := getBoot(t, s, a, "?v=2"); b != v2 || strings.Contains(b, "rawBlank") || !strings.Contains(b, `"mau":""`) {
		t.Errorf("v=2 đổi sau khi gọi v=3: %s", b)
	}
	if b := getBoot(t, s, a, "?v=3&stamp="+stampOf(t, v3)); !strings.Contains(b, `"unchanged":true`) {
		t.Errorf("v=3 không đổi: %s", b)
	}
	if b := getBoot(t, s, a, "?v=3&stamp="+stampOf(t, v2)); b != v3 {
		t.Errorf("v=3 gửi dấu v=2 phải trả đủ: %s", b)
	}
}

// BenchmarkBootstrapStamp: dựng + mã hoá + băm cỡ danh mục thật (~4200 sản phẩm, mỗi cái ~5 KB cả "raw").
// Chạy: go test ./internal/modules/projects/ -run '^$' -bench BootstrapStamp -benchmem
func BenchmarkBootstrapStamp(b *testing.B) {
	gin.SetMode(gin.TestMode)
	prods := make([]any, 4200)
	for i := range prods {
		raw := omap.New()
		for k := 0; k < 60; k++ {
			raw.Set("cot_"+strconv.Itoa(k), strings.Repeat("giá trị ", 8)+strconv.Itoa(i))
		}
		prods[i] = omap.Of("ma", "SP"+strconv.Itoa(i), "ten", "Sản phẩm "+strconv.Itoa(i), "nhom", "N"+strconv.Itoa(i%20),
			"giaBanLe", float64(i*1000), "raw", raw)
	}
	s := New(Deps{Repo: &fakeRepo{}, Catalog: &stubCatalog{products: prods}, Lines: &stubLines{}})
	e := gin.New()
	e.Use(func(c *gin.Context) { actor.Set(c, kdStaff()) })
	s.RegisterRoutes(e.Group("/api/v1"))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/bootstrap?stamp=", nil))
	st := reStamp.FindStringSubmatch(w.Body.String())[1]
	b.Logf("thân %d byte", w.Body.Len())
	for _, c := range []struct{ name, q string }{{"cu", ""}, {"stamp-rong", "?stamp="}, {"khong-doi", "?stamp=" + st}} {
		b.Run(c.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				w := httptest.NewRecorder()
				e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/bootstrap"+c.q, nil))
			}
		})
	}
}
