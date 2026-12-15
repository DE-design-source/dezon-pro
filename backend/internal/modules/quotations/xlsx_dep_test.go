package quotations

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/shared/jsval"
)

// xuatDep: xuất file có đủ Tờ bìa, Tổng cộng, 3.2, 3.1 Phần thô và các sheet hạng mục.
func xuatDep(t *testing.T, mau string, opts any) []byte {
	t.Helper()
	cs := loadCases(t)
	st := newStubs(cs)
	svc := newTestService(st, nil, &fakeRepo{})
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(mustDecode(t, `{"maDA":"ZZ_quotations_P1","ten":"ZZ Nhà phố chị Ngọc","khachHang":"Chị Nguyễn Thị Ngọc",
	  "quyMo":"1 trệt 3 lầu","hienTrang":"Nhà cấp 4 cũ, cần phá dỡ","dtBaoGia":"320"}`))
	st.media, st.fetched = []any{}, []any{}
	pt := mustDecode(t, `[{"ten":"Phần móng","tt":3000000,"items":[{"n":"Đào đất móng","dvt":"m3","kl":12.5,"dg":240000,"tt":3000000,"gc":"Bằng máy"}]}]`)
	tong := mustDecode(t, `[["Cộng (chưa VAT)",2286266],["TỔNG THANH TOÁN",2469135]]`)
	res, err := svc.ExportBaoGia(context.Background(), "ZZ_quotations_P1", nil, "xlsx", nil, pt, nil, tong, "ZZ Công ty", opts)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := base64.StdEncoding.DecodeString(res.Base64)
	if err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("QUOT_XLSX_OUT"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "dep-"+mau+".xlsx"), buf, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return buf
}

// xlsxPart: nội dung các phần của file theo tên trong zip.
func xlsxPart(t *testing.T, buf []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = string(b)
	}
	return out
}

const optsDep = `","vatBia":{"nhan":"8%","vat":1000},"vatHm":{"3.2.6.1":8},
  "org":{"ten":"ZZ Công ty","logo":"http://cdn.example.com/logo.png","lines":["12 Đường Số 1"]},
  "tongKet":{"ngay":"15/10/2026","hieuLuc":30,"nguoi":"Nguyễn Văn A","dot":[{"noiDung":"Tạm ứng","pct":100,"soTien":2469135}],"ghiChu":["Tạm tính."]}}`

var reDoanChu = regexp.MustCompile(`(?s)<r>.*?</r>`)

func TestExportDepFont(t *testing.T) {
	for _, mau := range []string{"m1", "m2"} {
		buf := xuatDep(t, mau, mustDecode(t, `{"coverMau":"`+mau+optsDep))
		f, err := excelize.OpenReader(bytes.NewReader(buf))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		soO, soRun := 0, 0
		for _, sh := range f.GetSheetList() {
			rows, err := f.GetRows(sh)
			if err != nil {
				t.Fatal(err)
			}
			for r, row := range rows {
				for c, v := range row {
					if v == "" {
						continue
					}
					at := cellName(c+1, r+1)
					soO++
					id, err := f.GetCellStyle(sh, at)
					if err != nil {
						t.Fatal(err)
					}
					st, err := f.GetStyle(id)
					if err != nil {
						t.Fatal(err)
					}
					if st.Font == nil || st.Font.Family != "Arial" || st.Font.Size == 0 {
						t.Errorf("%s %s!%s (%q): font ô %+v, cần Arial có cỡ", mau, sh, at, v, st.Font)
					}
				}
			}
		}
		// đoạn richText: đọc thẳng XML vì excelize trả chuỗi thường thành 1 đoạn không font
		for _, run := range reDoanChu.FindAllString(xlsxPart(t, buf)["xl/sharedStrings.xml"], -1) {
			soRun++
			if !strings.Contains(run, `<rFont val="Arial">`) || !strings.Contains(run, "<sz val=") {
				t.Errorf("%s: đoạn chữ thiếu font Arial / cỡ: %s", mau, run)
			}
		}
		if soO < 50 || soRun < 10 {
			t.Errorf("%s: chỉ kiểm được %d ô, %d đoạn", mau, soO, soRun)
		}
	}
	if fontHead.Size != 0 {
		t.Errorf("fontHead dùng chung bị sửa: %+v", fontHead)
	}
}

func TestLamDepGiuDinhDang(t *testing.T) {
	chung := &xFont{Bold: true, Color: mauNavy}
	wb := &xBook{}
	ws, err := wb.addWorksheet("ZZ")
	if err != nil {
		t.Fatal(err)
	}
	ws.cell(1, 1).set("a")
	ws.cell(1, 1).st.Font = chung
	ws.cell(1, 2).set([]xRun{{Text: "b", Font: chung}, {Text: "c"}})
	ws.cell(1, 3).set(1.0)
	ws.cell(1, 4).font(xFont{Name: "Arial", Italic: true, Size: 15})
	ws.cell(1, 5)
	lamDep(wb)
	if *chung != (xFont{Bold: true, Color: mauNavy}) {
		t.Errorf("font dùng chung bị sửa: %+v", *chung)
	}
	dam, thuong := xFont{Name: "Arial", Bold: true, Size: 11, Color: mauNavy}, xFont{Name: "Arial", Size: 11}
	runs := ws.cell(1, 2).val.([]xRun)
	for i, c := range []struct {
		got  *xFont
		want xFont
	}{{ws.cell(1, 1).st.Font, dam}, {runs[0].Font, dam}, {runs[1].Font, thuong}, {ws.cell(1, 3).st.Font, thuong},
		{ws.cell(1, 4).st.Font, xFont{Name: "Arial", Italic: true, Size: 15}}} {
		if c.got == nil || *c.got != c.want {
			t.Errorf("font %d = %+v, cần %+v", i, c.got, c.want)
		}
	}
	if !ws.cell(1, 5).st.empty() {
		t.Error("ô trống không style phải giữ nguyên")
	}
}

func TestExportDepTrangIn(t *testing.T) {
	part := xlsxPart(t, xuatDep(t, "in", mustDecode(t, `{"coverMau":"m1`+optsDep)))
	thuTu := regexp.MustCompile(`(?s)<pageMargins.*<pageSetup.*<ignoredErrors>.*</ignoredErrors>(<drawing |</worksheet>)`)
	n, ngang := 0, 0
	for name, x := range part {
		if !reSheetFile.MatchString(name) {
			continue
		}
		n++
		if !strings.Contains(x, `fitToPage="`) || !strings.Contains(x, `fitToHeight="0"`) || !strings.Contains(x, `paperSize="9"`) {
			t.Errorf("%s thiếu thiết lập A4 vừa 1 trang bề rộng", name)
		}
		if !thuTu.MatchString(x) {
			t.Errorf("%s: ignoredErrors sai chỗ", name)
		}
		if strings.Contains(x, `orientation="landscape"`) {
			ngang++
			if name == "xl/worksheets/sheet1.xml" {
				t.Error("Tờ bìa phải in dọc")
			}
		}
	}
	if n < 5 || ngang == 0 {
		t.Errorf("%d sheet, %d sheet in ngang", n, ngang)
	}
	if !strings.Contains(part["xl/workbook.xml"], "_xlnm.Print_Titles") {
		t.Error("thiếu dòng đầu bảng lặp khi in")
	}
	for name, x := range xlsxPart(t, xuatDep(t, "khong", nil)) {
		if strings.Contains(x, "ignoredErrors") || strings.Contains(x, "fitToPage") || strings.Contains(x, "Print_Titles") {
			t.Errorf("%s: không opts thì không có thiết lập in", name)
		}
	}
}
