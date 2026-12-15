package categories

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/shared/specs"
)

// Sơn nước (son2, chỉ bản Go): chỉ có khi đã đóng dấu ngành; hạng mục sơn chưa đóng dấu vẫn đoán là son.
func TestSon2Nganh(t *testing.T) {
	if SpecNganh("son2") != specs.SON2 || Muc("son2") != "Sơn nước" {
		t.Errorf("son2: spec %v, muc %q", SpecNganh("son2") == specs.SON2, Muc("son2"))
	}
	if g := NganhCua("son2", "Sơn lót"); g != "son2" {
		t.Errorf("NganhCua(son2, Sơn lót) = %q, muốn giữ son2", g)
	}
	if g := NganhCua("", "Sơn lót"); g != "son" {
		t.Errorf("NganhCua('', Sơn lót) = %q, muốn son", g)
	}
	for lb, col := range map[string]string{"PHÂN KHÚC": "phan_khuc_son", "VAI TRÒ": "vai_tro", "ĐỊNH MỨC (/M²)": "dinh_muc_m2",
		"SỐ LỚP MAX": "so_lop_max", "ĐỘ PHỦ": "do_phu", "SỐ LỚP": "so_lop"} {
		if ColOf(lb) != col || LabelOf(col) != lb {
			t.Errorf("%s: ColOf %q, LabelOf(%s) %q", lb, ColOf(lb), col, LabelOf(col))
		}
	}
}

// File mẫu son2: route /api/v1/product-templates/son-nuoc-test, cột của son + khối định mức, tên file không còn "-test"; file của son không có các cột này.
func TestSon2TemplateRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	New(Deps{}).RegisterRoutes(engine.Group("/api/v1"))
	get := func(q, ten string) []string {
		t.Helper()
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/product-templates/son-nuoc-test"+q, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != xlsxMime ||
			w.Header().Get("Content-Disposition") != `attachment; filename="`+ten+`-DezonQS.xlsx"` {
			t.Fatalf("%s: %d %v", q, w.Code, w.Header())
		}
		f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		hd, err := f.GetRows(sheetHD)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range hd {
			if s := strings.Join(r, " "); strings.Contains(strings.ToUpper(s), "SƠN NƯỚC TEST") {
				t.Errorf("sheet hướng dẫn còn chữ test: %s", s)
			}
		}
		rows, err := f.GetRows("San pham")
		if err != nil || len(rows) < 2 {
			t.Fatalf("sheet San pham: %v", err)
		}
		if !strings.HasPrefix(rows[1][4], specs.SON2.VD) {
			t.Errorf("dòng 2 phải là dòng ví dụ: %v", rows[1])
		}
		return rows[0]
	}
	moi := []string{"PHÂN KHÚC", "VAI TRÒ", "ĐỘ PHỦ MIN", "ĐỘ PHỦ MAX", "ĐƠN VỊ ĐỘ PHỦ", "CƠ SỞ ĐỘ PHỦ", "ĐỘ PHỦ DÙNG TÍNH",
		"ĐỊNH MỨC (/M²)", "ĐƠN VỊ ĐỊNH MỨC", "SỐ LỚP MIN", "SỐ LỚP MAX"}
	h := strings.Join(get("", "Mau-nhap-son-nuoc"), "|")
	for _, lb := range append([]string{"ĐỘ PHỦ", "THỜI GIAN KHÔ", "TRẠNG THÁI VẬT LÝ"}, moi...) {
		if !strings.Contains(h, lb) {
			t.Errorf("file gộp thiếu cột %s: %s", lb, h)
		}
	}
	h = strings.Join(get("?hm=dung%20moi%20%26%20phu%20gia", "Mau-nhap-Dung-moi-phu-gia"), "|")
	if !strings.Contains(h, "|PHÂN KHÚC|") || !strings.Contains(h, "|VAI TRÒ|") || strings.Contains(h, "ĐỊNH MỨC") || strings.Contains(h, "ĐỘ PHỦ") {
		t.Errorf("cột Dung môi & phụ gia sai: %s", h)
	}
	// file của son giữ nguyên: không có cột mới
	b, err := BuildSonTemplate("")
	if err != nil {
		t.Fatal(err)
	}
	f, _ := excelize.OpenReader(bytes.NewReader(b))
	rows, _ := f.GetRows("San pham")
	if s := strings.Join(rows[0], "|"); strings.Contains(s, "PHÂN KHÚC") || strings.Contains(s, "ĐỊNH MỨC") {
		t.Errorf("file mẫu son không được có cột son2: %s", s)
	}
}
