package quotations

import (
	"archive/zip"
	"bytes"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/shared/omap"
)

var reBangFont = regexp.MustCompile(`(?s)<font>.*?</font>`)

func bangThu(t *testing.T, body string) []byte {
	t.Helper()
	v, err := omap.Decode([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	wb, err := buildBang(v)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := wb.write()
	if err != nil {
		t.Fatal(err)
	}
	return buf
}

// Hồi quy: font không có tên làm WPS hiện chữ Việt vỡ dấu. Cờ dep (Chi phí, Dự án) và font (Bóc tách, Mua hàng) phải ghi đủ tên + cỡ.
func TestBangCoTenFont(t *testing.T) {
	for _, co := range []string{`"dep":true`, `"font":true`} {
		buf := bangThu(t, `{`+co+`,"ten":"BẢNG CHI PHÍ","cols":[{"label":"STT"},{"label":"Tên sản phẩm"},{"label":"Đơn giá","num":true}],
			"rows":[{"group":"I. Tầng trệt"},{"cells":["1.1","Đèn",1000]}],"tong":[["Tổng",1000]]}`)
		zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
		if err != nil {
			t.Fatal(err)
		}
		rc, err := zr.Open("xl/styles.xml")
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		fonts := reBangFont.FindAllString(string(b), -1)
		if len(fonts) < 5 {
			t.Fatalf("%s: chỉ có %d font", co, len(fonts))
		}
		for _, f := range fonts {
			if !strings.Contains(f, `<name val="Calibri">`) || !strings.Contains(f, `<sz val="`) {
				t.Errorf("%s: font thiếu tên / cỡ: %s", co, f)
			}
		}
	}
}

// Hồi quy: dòng có ảnh cao cố định 52 làm khuất ô chữ dài hơn 3 dòng.
func TestBangDongAnhDuCao(t *testing.T) {
	const dau = `{"dep":true,"cols":[{"label":"STT"},{"label":"Thông tin chính","w":20},{"label":"Hình ảnh","img":true}],"rows":[{"cells":["1.1","`
	for chu, muon := range map[string]float64{"Đèn": 52, `a\nb\nc\nd\ne\nf`: 94, strings.Repeat("chữ dài ", 800): 409} {
		f, err := excelize.OpenReader(bytes.NewReader(bangThu(t, dau+chu+`","http://127.0.0.1:9/a.jpg"]}]}`)))
		if err != nil {
			t.Fatal(err)
		}
		if h, _ := f.GetRowHeight("Bang", 2); h != muon {
			t.Errorf("%.20q: cao %v, muốn %v", chu, h, muon)
		}
		f.Close()
	}
}
