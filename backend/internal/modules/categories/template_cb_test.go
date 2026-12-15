package categories

import (
	"bytes"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/server/rpc"
)

// File mẫu "CB - tủ điện" (chỉ bản Go): route /api/v1, chỉ 2 hạng mục CB của ct-spec; file mẫu ct không gồm 2 hạng mục này.
func TestCbTemplateRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	New(Deps{}).RegisterRoutes(engine.Group("/api/v1"))
	get := func(q string) *excelize.File {
		t.Helper()
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/product-templates/cb-tu-dien"+q, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != xlsxMime ||
			w.Header().Get("Content-Disposition") != `attachment; filename="Mau-nhap-cb-tu-dien-DezonQS.xlsx"` {
			t.Fatalf("%s: %d %v", q, w.Code, w.Header())
		}
		f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	rowsOf := func(f *excelize.File) [][]string {
		t.Helper()
		rows, err := f.GetRows("San pham")
		if err != nil || len(rows) < 2 {
			t.Fatalf("sheet San pham: %v", err)
		}
		return rows
	}
	hmCot := func(rows [][]string) []string {
		ds := []string{}
		for _, r := range rows[1:] {
			ds = append(ds, r[2])
		}
		return ds
	}

	for _, q := range []string{"", "?hm=" + url.QueryEscape("Ổ cắm điện")} { // trống / hạng mục không phải CB = cả 2 hạng mục CB
		f := get(q)
		rows := rowsOf(f)
		h := strings.Join(rows[0], "|")
		if !strings.Contains(h, "SỐ CỰC") || !strings.Contains(h, "SỨC CHỨA") || strings.Contains(h, "SỐ Ổ CẮM (ổ)") || strings.Contains(h, "LOẠI CẤU KIỆN") {
			t.Errorf("%q: cột phải là của CB + tủ điện: %s", q, h)
		}
		if got := strings.Join(hmCot(rows), "|"); got != "Thiết bị đóng cắt|Tủ điện / Vỏ tủ điện" {
			t.Errorf("%q: dòng ví dụ phải gồm đúng 2 hạng mục CB, có %q", q, got)
		}
		if a1, _ := f.GetCellValue("Hướng dẫn", "A1"); !strings.Contains(a1, "CB - TỦ ĐIỆN") {
			t.Errorf("%q: tiêu đề Hướng dẫn: %q", q, a1)
		}
		f.Close()
	}

	f := get("?hm=" + url.QueryEscape("Thiết bị đóng cắt"))
	rows := rowsOf(f)
	if h := strings.Join(rows[0], "|"); !strings.Contains(h, "SỐ CỰC") || strings.Contains(h, "SỨC CHỨA") {
		t.Errorf("Thiết bị đóng cắt: cột sai: %s", h)
	}
	if got := strings.Join(hmCot(rows), "|"); got != "Thiết bị đóng cắt" {
		t.Errorf("Thiết bị đóng cắt: dòng ví dụ %q", got)
	}
	f.Close()
}

// File mẫu ct không chọn hạng mục bỏ 2 hạng mục CB; chọn hạng mục CB thì ra nội dung file mẫu CB - tủ điện.
func TestCtTemplateKhongGomCb(t *testing.T) {
	buf, err := BuildCtTemplate("")
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := f.GetRows("San pham")
	if h := strings.Join(rows[0], "|"); strings.Contains(h, "SỐ CỰC") || strings.Contains(h, "SỨC CHỨA") {
		t.Errorf("file mẫu ct không được có cột của CB: %s", h)
	}
	f.Close()

	buf, err = BuildCtTemplate("Tủ điện / Vỏ tủ điện")
	if err != nil {
		t.Fatal(err)
	}
	f, err = excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	if a1, _ := f.GetCellValue("Hướng dẫn", "A1"); !strings.Contains(a1, "CB - TỦ ĐIỆN") {
		t.Errorf("ct ?hm=Tủ điện phải dùng file mẫu CB - tủ điện: %q", a1)
	}
	f.Close()
}

// Route khai GoRoute khớp route gin.
func TestCbTemplateGoRoute(t *testing.T) {
	reg := rpc.NewRegistry()
	New(Deps{}).RegisterRPC(reg)
	for _, g := range reg.GoRoutes() {
		if g.Name == "mauNhapCbTuDien" {
			if g.Method != "GET" || g.Path != "/product-templates/cb-tu-dien" || g.Perm != rpc.Public {
				t.Errorf("GoRoute sai: %+v", g)
			}
			return
		}
	}
	t.Error("thiếu GoRoute mauNhapCbTuDien")
}
