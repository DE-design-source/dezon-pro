package qscore

import (
	"archive/zip"
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// xlsxStyles: xlsx tối thiểu, dòng 1 có một ô số 10 ở mỗi cột, ô thứ i dùng style i+1 (numFmt 164+i = fmts[i]).
func xlsxStyles(t *testing.T, fmts []string) []byte {
	t.Helper()
	var nf, xf, cells strings.Builder
	xf.WriteString(`<xf numFmtId="0"/>`)
	for i, f := range fmts {
		id := strconv.Itoa(164 + i)
		f = strings.NewReplacer(`&`, `&amp;`, `"`, `&quot;`, `<`, `&lt;`).Replace(f)
		nf.WriteString(`<numFmt numFmtId="` + id + `" formatCode="` + f + `"/>`)
		xf.WriteString(`<xf numFmtId="` + id + `"/>`)
		cells.WriteString(`<c r="` + string(rune('A'+i)) + `1" s="` + strconv.Itoa(i+1) + `"><v>10</v></c>`)
	}
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	files := [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook ` + ns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="S" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/styles.xml", `<?xml version="1.0" encoding="UTF-8"?><styleSheet ` + ns + `><numFmts>` + nf.String() + `</numFmts><cellXfs>` + xf.String() + `</cellXfs></styleSheet>`},
		{"xl/worksheets/sheet1.xml", `<?xml version="1.0" encoding="UTF-8"?><worksheet ` + ns + `><sheetData><row r="1">` + cells.String() + `</row></sheetData></worksheet>`},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// "%" chỉ là chữ in ra ("\%", `"%"`, "[...]", "_%", "*%") thì ô không phải phần trăm nhân 100: ô 10 định dạng "0\%" hiện "10%".
// Định dạng ngày / số của SheetRows (numFmts đã bỏ dấu \) không đổi.
func TestSheetCellInfoPhanTram(t *testing.T) {
	fmts := []string{`0\%`, `0%`, `0"%"`, `0.0%`, `[$%-409]0`, `#,##0_%`, `0*%`, `0.00\%;-0%`, `0\\%`, `dd\/mm\/yyyy`}
	b := xlsxStyles(t, fmts)
	info := SheetCellInfo(b)
	if info == nil {
		t.Fatal("không đọc được xlsx")
	}
	want := []bool{false, true, false, true, false, false, false, true, true, false}
	for i, f := range fmts {
		if got := info.PhanTram[[2]int{1, i}]; got != want[i] {
			t.Errorf("%q: phần trăm = %v, mong %v", f, got, want[i])
		}
	}
	rs, err := SheetRows(b, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 1 || len(rs[0].Cells) != len(fmts) || rs[0].Cells[0] != 10.0 {
		t.Fatalf("SheetRows: %s", gridJSON(t, rs))
	}
	if _, la := rs[0].Cells[9].(float64); la {
		t.Errorf("ô ngày dd\\/mm\\/yyyy phải đọc ra ngày: %s", gridJSON(t, rs))
	}
}
