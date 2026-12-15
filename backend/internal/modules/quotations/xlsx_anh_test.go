package quotations

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"
)

func anhPng(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestNoiCotVaAnhDung(t *testing.T) {
	wb := &xBook{}
	if _, err := wb.addWorksheet("Tờ bìa"); err != nil {
		t.Fatal(err)
	}
	ws, err := wb.addWorksheet("3.2.2 Sơn nước")
	if err != nil {
		t.Fatal(err)
	}
	ws.setWidths([]float64{6.7, 12, 10, 12})
	ws.ySplit = 1
	for i, s := range []string{"SỐ LƯỢNG", "THÔNG SỐ", "ẢNH", "HẠNG MỤC"} {
		ws.cell(1, i+1).set(s)
		ws.cell(1, i+1).font(xFont{Name: "Arial", Bold: true, Size: 11})
	}
	ws.cell(2, 2).set(strings.Repeat("độ phủ gốc mỗi lớp ", 50))
	ws.cell(2, 2).align(xAlign{Wrap: true})
	ws.cell(2, 4).set("PHẦN HOÀN THIỆN CƠ BẢN")
	ws.cell(2, 5).set("x")
	ws.merge(4, 1, 4, 2)
	ws.cell(4, 1).set("TỔNG GIÁ TRỊ BÁO GIÁ — " + strings.Repeat("CHỊ HẠNH INFINITI ", 8))
	ws.cell(5, 4).set("Công ty Cổ phần Thương mại Thiết bị Chiếu sáng")
	ws.addImage(anhPng(t, 100, 200), "png", 2.1, 1.1) // ảnh đứng
	ws.addImage([]byte("hong"), "png", 2.1, 1.1)
	noiCot(wb)
	vuaDong(wb)
	anhDung(wb)

	if w := ws.widths[1]; w*cotPx-cotLe < tuDai("LƯỢNG", ws.cell(1, 1).st.Font) {
		t.Errorf("cột số lượng %v: tiêu đề còn gãy giữa từ", w)
	}
	if w := ws.widths[2]; w <= 12 || w > cotChuTo {
		t.Errorf("cột thông số %v: chưa nới", w)
	}
	if ws.cell(2, 4).st.Align == nil || !ws.cell(2, 4).st.Align.Wrap {
		t.Error("chữ bị cắt phải được xuống dòng")
	}
	for _, r := range []int{4, 5} {
		c := ws.cell(r, map[int]int{4: 1, 5: 4}[r])
		if c.st.Align == nil || !c.st.Align.Wrap || ws.row(r).ht <= dongMac {
			t.Errorf("dòng %d: ô gộp / cột cuối còn bị cắt hoặc tràn", r)
		}
	}
	im := ws.images[0]
	if im.cao != int(anhCao*emuPx) || im.rong*2 != im.cao {
		t.Errorf("ảnh %d x %d: sai tỉ lệ", im.rong, im.cao)
	}
	if im.rowOff == 0 || im.colOff == 0 {
		t.Error("ảnh phải nằm giữa ô")
	}
	if hong := ws.images[1]; hong.rong != 0 || !strings.Contains(anchorXML(hong, 1), `cx="571500" cy="457200"`) {
		t.Error("ảnh không đọc được cỡ phải giữ cỡ cũ")
	}
}
