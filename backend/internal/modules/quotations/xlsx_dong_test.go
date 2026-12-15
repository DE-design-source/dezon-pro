package quotations

import (
	"strings"
	"testing"
)

func dongSheet(t *testing.T, w ...float64) (*xBook, *xSheet) {
	t.Helper()
	wb := &xBook{}
	ws, err := wb.addWorksheet("Thử")
	if err != nil {
		t.Fatal(err)
	}
	ws.setWidths(w)
	return wb, ws
}

const dongDai = "Bồn cầu một khối nắp êm, men chống bám bẩn, xả xoáy 3.8 / 6 lít, tâm thoát 300 mm, kèm vòi xịt và bộ phụ kiện lắp đặt"

func TestDongGianTheoNoiDung(t *testing.T) {
	wb, ws := dongSheet(t, 20, 60)
	for r := 1; r <= 3; r++ {
		ws.row(r).ht = 40
	}
	ws.cell(1, 1).set(dongDai)
	ws.cell(1, 1).align(xAlign{Wrap: true, V: "middle"})
	ws.cell(2, 1).set("Ngắn")
	ws.cell(2, 1).align(xAlign{Wrap: true, V: "middle"})
	ws.cell(3, 1).set(dongDai) // không Wrap: 1 dòng
	ws.cell(4, 1).set("a\nb\r\nc")
	ws.cell(5, 2).set(strings.Repeat("dài ", 3000))
	ws.cell(5, 2).align(xAlign{Wrap: true})
	ws.cell(6, 1).set("")
	ws.cell(7, 1).set(123456789.0)
	ws.cell(7, 1).align(xAlign{Wrap: true})
	vuaDong(wb)
	if h := ws.rows[1].ht; h < 6*15 || h > 10*15 {
		t.Errorf("ô Wrap dài: ht = %v", h)
	}
	if ws.rows[2].ht != 40 || ws.rows[3].ht != 40 {
		t.Errorf("dòng đủ chỗ phải giữ 40: %v, %v", ws.rows[2].ht, ws.rows[3].ht)
	}
	if h := ws.rows[4].ht; h != 49 { // 3 dòng × 11 × 1.36 + 4
		t.Errorf("3 dòng \\n: ht = %v", h)
	}
	if ws.rows[5].ht != 409 {
		t.Errorf("trần 409: %v", ws.rows[5].ht)
	}
	if ws.rows[6].ht != 0 {
		t.Errorf("dòng trống không đặt chiều cao: %v", ws.rows[6].ht)
	}
	if ws.rows[7].ht != 19 {
		t.Errorf("ô số chỉ 1 dòng: %v", ws.rows[7].ht)
	}
}

func TestDongGopO(t *testing.T) {
	cao := func(gop bool) float64 {
		wb, ws := dongSheet(t, 20, 20, 20)
		if gop {
			ws.merge(1, 1, 1, 4) // cột 4 chưa đặt = 9
		}
		ws.cell(1, 1).set(dongDai)
		ws.cell(1, 1).align(xAlign{Wrap: true})
		vuaDong(wb)
		return ws.rows[1].ht
	}
	if g, d := cao(true), cao(false); g < 2*15 || g >= d {
		t.Errorf("ô gộp phải tính tổng bề rộng: gộp %v, đơn %v", g, d)
	}

	// gộp dọc: phần thiếu chia cho các dòng, tổng đủ chỗ
	wb, ws := dongSheet(t, 12)
	ws.merge(1, 1, 3, 1)
	ws.cell(1, 1).set(dongDai)
	ws.cell(1, 1).align(xAlign{Wrap: true})
	can := caoO(ws.cell(1, 1), 12)
	vuaDong(wb)
	tong := ws.rows[1].ht + ws.rows[2].ht + ws.rows[3].ht
	if tong < can || tong > can+3 || ws.rows[1].ht != ws.rows[3].ht {
		t.Errorf("gộp dọc: cần %v, có %v", can, tong)
	}
}

func TestDongCoChuVaDam(t *testing.T) {
	ht := func(f xFont) float64 {
		wb, ws := dongSheet(t, 30)
		ws.cell(1, 1).set([]xRun{{Text: "Khách hàng: ", Font: &xFont{Bold: true}}, {Text: dongDai, Font: &f}})
		ws.cell(1, 1).align(xAlign{Wrap: true})
		vuaDong(wb)
		return ws.rows[1].ht
	}
	if a, b := ht(xFont{}), ht(xFont{Size: 16}); b <= a {
		t.Errorf("cỡ 16 phải cao hơn cỡ mặc định: %v, %v", b, a)
	}
	thuong := dongChu([]xRun{{Text: strings.Repeat("n", 100)}}, nil, 100)
	dam := dongChu([]xRun{{Text: strings.Repeat("n", 100)}}, &xFont{Bold: true}, 100)
	if len(dam) <= len(thuong) || len(thuong) < 8 {
		t.Errorf("từ dài phải ngắt giữa từ, đậm rộng hơn: %d, %d", len(dam), len(thuong))
	}
}

func TestDongCanGiua(t *testing.T) {
	wb, ws := dongSheet(t, 20, 20)
	chung := &xAlign{H: "right", Wrap: true}
	ws.merge(1, 1, 1, 2)
	ws.cell(1, 1).st.Align = chung
	ws.cell(2, 1).align(xAlign{V: "top"})
	ws.cell(3, 1).set(1.0)
	vuaDong(wb)
	if a := ws.cell(1, 2).st.Align; *a != (xAlign{H: "right", V: "middle", Wrap: true}) {
		t.Errorf("ô gộp: %+v", *a)
	}
	if chung.V != "" {
		t.Error("không được sửa xAlign dùng chung")
	}
	if ws.cell(2, 1).st.Align.V != "top" || ws.cell(3, 1).st.Align.V != "middle" {
		t.Error("giữ căn dọc đã đặt, ô chưa đặt thì căn giữa")
	}
}

func TestDongCoAnh(t *testing.T) {
	wb, ws := dongSheet(t, 20)
	ws.row(2).ht = 52
	ws.addImage(nil, "png", 0.1, 0.1)
	ws.addImage(nil, "png", 0.1, 1.1)
	vuaDong(wb)
	if ws.rows[1].ht != 40 || ws.rows[2].ht != 52 {
		t.Errorf("dòng có ảnh: %v, %v", ws.rows[1].ht, ws.rows[2].ht)
	}
}
