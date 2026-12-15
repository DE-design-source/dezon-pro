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
	"qspro-backend/internal/shared/specs"
)

// Ngành cua (Cửa nội thất, chỉ bản Go): đoán theo hạng mục, xét sau mọi ngành cũ; đề mục 3.2.8.2 cho cả 2 hạng mục.
func TestNganhCuaCua(t *testing.T) {
	for _, hm := range []any{"Cửa nội thất", "Phụ kiện cửa", "  phu kien cua ", "CỬA NỘI THẤT"} {
		if g := NganhCua("", hm); g != "cua" {
			t.Errorf("NganhCua(%q) = %q, muốn cua", hm, g)
		}
	}
	if g := NganhCua("den", "Cửa nội thất"); g != "den" {
		t.Errorf("ngành đã đóng dấu phải giữ: %q", g)
	}
	// hạng mục của ngành khác không bị nhận nhầm là cua
	for _, sp := range []*specs.Spec{specs.VS, specs.SON, specs.CT, specs.DL, specs.GACH} {
		for _, hm := range sp.HangMuc {
			if NganhCua("", hm) == "cua" {
				t.Errorf("hạng mục %q (%s) bị nhận là cua", hm, sp.Name)
			}
		}
	}
	if SpecNganh("cua") != specs.CUA || MucSP("cua", "Phụ kiện cửa") != "Cửa nội thất" {
		t.Error("SpecNganh / MucSP cua sai")
	}
	// nhãn mới của cua trỏ đúng cột; cột dùng chung quy_cach dùng đúng nhãn của ct (1 cột = 1 nhãn, không có nhãn thứ hai)
	if ColOf("CHẤT LIỆU CỐT CÁNH") != "cot_canh" || ColOf("QUY CÁCH ĐÓNG GÓI (cái/hộp)") != "quy_cach" || ColOf("QUY CÁCH ĐÓNG GÓI") != "" || LabelOf("quy_cach") != "QUY CÁCH ĐÓNG GÓI (cái/hộp)" ||
		LabelOf("loai_pk_cua") != "LOẠI PHỤ KIỆN" {
		t.Errorf("bảng nhãn cua: %q %q %q", ColOf("QUY CÁCH ĐÓNG GÓI (cái/hộp)"), LabelOf("quy_cach"), LabelOf("loai_pk_cua"))
	}
}

// File mẫu Cửa nội thất: mỗi hạng mục 1 sheet (tên = hạng mục), tiêu đề = nhãn cua-spec.js, + sheet Hướng dẫn cuối.
func TestCuaTemplateRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	New(Deps{}).RegisterRoutes(engine.Group("/api/v1"))
	get := func(q string) *excelize.File {
		t.Helper()
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/product-templates/cua"+q, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != xlsxMime ||
			w.Header().Get("Content-Disposition") != `attachment; filename="Mau-nhap-cua-noi-that-DezonQS.xlsx"` {
			t.Fatalf("%s: %d %v %s", q, w.Code, w.Header(), w.Body.String())
		}
		f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	hdr := func(f *excelize.File, sh string) (string, [][]string) {
		t.Helper()
		rows, err := f.GetRows(sh)
		if err != nil || len(rows) < 2 {
			t.Fatalf("sheet %s: %v", sh, err)
		}
		return "|" + strings.Join(rows[0], "|") + "|", rows
	}

	for _, q := range []string{"", "?hm=" + url.QueryEscape("Ổ cắm")} {
		f := get(q)
		if got := strings.Join(f.GetSheetList(), "|"); got != "Cửa nội thất|Phụ kiện cửa|Hướng dẫn" {
			t.Fatalf("%q: sheet %q", q, got)
		}
		h, rows := hdr(f, "Cửa nội thất")
		for _, lb := range specs.CUA.LabelsOf("Cửa nội thất") {
			if !strings.Contains(h, "|"+lb+"|") {
				t.Errorf("sheet Cửa thiếu cột %q: %s", lb, h)
			}
		}
		if strings.Contains(h, "|LOẠI PHỤ KIỆN|") || !strings.Contains(h, "|MÃ SẢN PHẨM|") || !strings.Contains(h, "|TÊN SẢN PHẨM|") {
			t.Errorf("sheet Cửa cột sai: %s", h)
		}
		if rows[1][2] != "Cửa nội thất" || !strings.HasPrefix(rows[1][4], specs.CUA.VD+" ") {
			t.Errorf("dòng ví dụ Cửa: %v", rows[1])
		}
		h, rows = hdr(f, "Phụ kiện cửa")
		if !strings.Contains(h, "|LOẠI PHỤ KIỆN|") || !strings.Contains(h, "|GÓC MỞ TỐI ĐA|") || strings.Contains(h, "|CHẤT LIỆU CỐT CÁNH|") {
			t.Errorf("sheet Phụ kiện cột sai: %s", h)
		}
		if rows[1][2] != "Phụ kiện cửa" {
			t.Errorf("dòng ví dụ Phụ kiện: %v", rows[1])
		}
		if a1, _ := f.GetCellValue("Hướng dẫn", "A1"); !strings.Contains(a1, "CỬA NỘI THẤT") {
			t.Errorf("tiêu đề Hướng dẫn: %q", a1)
		}
		f.Close()
	}

	f := get("?hm=" + url.QueryEscape("phụ kiện cửa"))
	if got := strings.Join(f.GetSheetList(), "|"); got != "Phụ kiện cửa|Hướng dẫn" {
		t.Errorf("chọn 1 hạng mục: sheet %q", got)
	}
	if a1, _ := f.GetCellValue("Hướng dẫn", "A1"); !strings.Contains(a1, "PHỤ KIỆN CỬA") {
		t.Errorf("tiêu đề Hướng dẫn: %q", a1)
	}
	f.Close()
}

// Route khai GoRoute khớp route gin.
func TestCuaTemplateGoRoute(t *testing.T) {
	reg := rpc.NewRegistry()
	New(Deps{}).RegisterRPC(reg)
	for _, g := range reg.GoRoutes() {
		if g.Name == "mauNhapCua" {
			if g.Method != "GET" || g.Path != "/product-templates/cua" || g.Perm != rpc.Public {
				t.Errorf("GoRoute sai: %+v", g)
			}
			return
		}
	}
	t.Error("thiếu GoRoute mauNhapCua")
}
