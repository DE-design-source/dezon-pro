package quotations

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const chiTietLines = `[
 {"nhom":"3.2.2","ten":"Sơn A","soLuong":35.28,"donGiaBan":1000,"thanhTienBan":35280,"chietKhau":2.5,"lnPct":10,"ckKhach":0,
  "extra":{"mau":{"ma":"8281","hieuUng":"Bóng","ten":"Trắng kem","hex":"#f2ecde"}}},
 {"nhom":"3.2.2","ten":"Sơn B","soLuong":1200,"donGiaBan":1000,"thanhTienBan":1200000,"chietKhau":0,"lnPct":0,"ckKhach":2.5,
  "extra":{"mau":{"ma":"01","hex":"","r":0,"g":16,"b":255}}},
 {"nhom":"3.2.2","ten":"Không màu","soLuong":1,"donGiaBan":5,"thanhTienBan":5},
 {"nhom":"3.2.1","ten":"Gạch","tang":"Tầng 1","soLuong":1,"donGiaBan":5,"thanhTienBan":5},
 {"nhom":"9.9","ten":"Lạ","soLuong":1,"donGiaBan":5,"thanhTienBan":5}]`

const chiTietCols = `[{"key":"stt"},{"key":"ten"},{"key":"soLuong"},{"key":"chietKhau"},{"key":"lnPct"},{"key":"ckKhach"},
 {"key":"mau","label":"MÀU"},{"key":"maMau"},{"key":"hieuUng"},{"key":"tenMau"},{"key":"thanhTien"}]`

func chiTietBook(t *testing.T, opts any) *xBook {
	t.Helper()
	st := newStubs(loadCases(t))
	st.lines = jsval.AsArray(mustDecode(t, chiTietLines))
	st.project = omap.Of("maDA", "ZZ", "ten", "ZZ")
	pt := mustDecode(t, `[{"ten":"Móng","tt":10,"items":[{"n":"a","kl":1200,"dg":1,"tt":1},{"n":"b","kl":35.28,"dg":1,"tt":1}]}]`)
	wb, _, err := newTestService(st, nil, &fakeRepo{}).buildBaoGia(context.Background(), "ZZ", mustDecode(t, chiTietCols), nil, pt, nil, nil, nil, opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wb.write(); err != nil {
		t.Fatal(err)
	}
	return wb
}

func sheetTen(t *testing.T, wb *xBook, ten string) *xSheet {
	t.Helper()
	var co []string
	for _, ws := range wb.sheets {
		if ws.name == ten {
			return ws
		}
		co = append(co, ws.name)
	}
	t.Fatalf("không có sheet %q: %q", ten, co)
	return nil
}

func canO(t *testing.T, ws *xSheet, r, c int, val any, nf string) {
	t.Helper()
	if x := ws.cell(r, c); x.val != val || x.st.NumFmt != nf {
		t.Errorf("%s!%s = %v (%q), cần %v (%q)", ws.name, cellName(c, r), x.val, x.st.NumFmt, val, nf)
	}
}

func TestExportChiTietCoOpts(t *testing.T) {
	wb := chiTietBook(t, mustDecode(t, `{"tenHm":{"3.2.2":"Sơn nước","3.2.1":"Gạch ốp lát","9.9":"9.9"}}`))
	ws := sheetTen(t, wb, "3.2.2 Sơn nước")
	canO(t, ws, 2, 1, "BÁO GIÁ CHI TIẾT — 3.2.2 SƠN NƯỚC", "")
	canO(t, ws, 6, 2, "HẠNG MỤC", "")
	// dòng 7: số lẻ; dòng 8: số nguyên; 0% in 0
	canO(t, ws, 7, 3, 35.28, fmtLe)
	canO(t, ws, 7, 4, 2.5, fmtLe)
	canO(t, ws, 7, 5, 10.0, fmtInt)
	canO(t, ws, 7, 6, 0.0, fmtInt)
	canO(t, ws, 8, 3, 1200.0, fmtInt)
	canO(t, ws, 8, 6, 2.5, fmtLe)
	canO(t, ws, 7, 11, 35280.0, fmtInt)
	canO(t, ws, 10, 10, "TỔNG SƠN NƯỚC", "")
	for c, v := range map[int]string{7: "#F2ECDE", 8: "8281", 9: "Bóng", 10: "Trắng kem"} {
		canO(t, ws, 7, c, v, "")
	}
	if x := ws.cell(7, 7).st; x.Fill != "FFF2ECDE" || x.Font.Color != "FF000000" {
		t.Errorf("ô màu sáng: nền %s chữ %s", x.Fill, x.Font.Color)
	}
	// dòng sọc: nền ô Màu vẫn theo hex (dựng từ RGB), ô khác vẫn có sọc
	if x := ws.cell(8, 7).st; x.Fill != "FF0010FF" || x.Font.Color != mauWhite || ws.cell(8, 8).st.Fill != mauStripe {
		t.Errorf("ô màu dòng sọc: nền %s chữ %s", x.Fill, x.Font.Color)
	}
	canO(t, ws, 9, 7, "", "")

	canO(t, sheetTen(t, wb, "3.2.1 Gạch ốp lát"), 6, 2, "Tầng 1", "")
	// client gửi lại chính mã: coi như không có tên
	la := sheetTen(t, wb, "9.9")
	canO(t, la, 2, 1, "BÁO GIÁ CHI TIẾT — 9.9", "")
	canO(t, la, 8, 10, "TỔNG 9.9", "")

	pt := sheetTen(t, wb, "3.1 Phần thô")
	canO(t, pt, 6, 4, 1200.0, fmtInt)
	canO(t, pt, 7, 4, 35.28, fmtLe)
}

func TestExportChiTietKhongOpts(t *testing.T) {
	wb := chiTietBook(t, nil)
	ws := sheetTen(t, wb, "3.2.2")
	canO(t, ws, 2, 1, "BÁO GIÁ CHI TIẾT — 3.2.2", "")
	canO(t, ws, 6, 2, "CHƯA PHÂN TẦNG", "")
	canO(t, ws, 7, 3, 35.28, fmtInt)
	canO(t, ws, 7, 6, "", fmtInt)
	canO(t, ws, 7, 7, "", "")
	canO(t, sheetTen(t, wb, "3.1 Phần thô"), 6, 4, 1200.0, fmtLe)
}

func TestExportChiTietTenSheet(t *testing.T) {
	dai := strings.Repeat("Hạng mục rất dài ", 4)
	opts := omap.Of("tenHm", omap.Of("3.2.2", dai, "3.2.1", "A/B: 'C'", "9.9", "Đèn"))
	wb := chiTietBook(t, opts)
	for _, ws := range wb.sheets {
		if jsval.Len16(ws.name) > 31 {
			t.Errorf("tên sheet quá 31 ký tự: %q", ws.name)
		}
	}
	sheetTen(t, wb, "3.2.1 A B  'C")
	for v, can := range map[float64]string{35: fmtInt, 35.28: fmtLe, 0.30000000000000004: fmtLe4, 1.001: fmtLe4, 2.0000000001: fmtInt} {
		if g := fmtSo(v); g != can {
			t.Errorf("fmtSo(%v) = %q, cần %q", v, g, can)
		}
	}
}

// hai hạng mục cắt ngắn ra cùng tên sheet: cái sau thêm số.
func TestExportChiTietTrungTenSheet(t *testing.T) {
	st := newStubs(loadCases(t))
	st.lines = jsval.AsArray(mustDecode(t, `[{"nhom":"a","ten":"x"},{"nhom":"A","ten":"y"}]`))
	st.project = omap.Of("maDA", "ZZ")
	dai := strings.Repeat("b", 40)
	wb, _, err := newTestService(st, nil, &fakeRepo{}).buildBaoGia(context.Background(), "ZZ", nil, nil, nil, nil, nil, nil,
		omap.Of("tenHm", omap.Of("a", dai, "A", dai)))
	if err != nil {
		t.Fatal(err)
	}
	sheetTen(t, wb, "a "+strings.Repeat("b", 28))
	sheetTen(t, wb, "A "+strings.Repeat("b", 24)+" 2")
}
