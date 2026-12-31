// Command generate creates a synthetic BOQ workbook without reading external assets.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate() (err error) {
	path := "internal/modules/assistant/testdata/ades_boq_synthetic.xlsx"
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: go run ./internal/modules/assistant/testdata/generate.go [output.xlsx]")
	}
	if len(os.Args) == 2 {
		path = os.Args[1]
	}
	f := excelize.NewFile()
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = fmt.Errorf("close workbook: %w (prior error: %v)", closeErr, err)
		}
	}()
	if err = f.SetSheetName("Sheet1", "Op 1"); err != nil {
		return err
	}
	wrap, err := f.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})
	if err != nil {
		return err
	}
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.Set(x, y, color.RGBA{R: 80, G: 140, B: 200, A: 255})
		}
	}
	var pic bytes.Buffer
	if err = png.Encode(&pic, img); err != nil {
		return err
	}
	for _, sheet := range []string{"Op 1", "Op 2"} {
		if sheet != "Op 1" {
			if _, err = f.NewSheet(sheet); err != nil {
				return err
			}
		}
		if err = populate(f, sheet); err != nil {
			return fmt.Errorf("populate %s: %w", sheet, err)
		}
		if err = f.SetCellStyle(sheet, "A1", "N37", wrap); err != nil {
			return err
		}
		for _, width := range []struct {
			first, last string
			value       float64
		}{{"A", "B", 8}, {"C", "D", 22}, {"E", "F", 12}, {"G", "H", 34}, {"I", "N", 16}} {
			if err = f.SetColWidth(sheet, width.first, width.last, width.value); err != nil {
				return err
			}
		}
		if err = f.SetRowHeight(sheet, 12, 36); err != nil {
			return err
		}
		for row := 13; row <= 30; row++ {
			if err = f.SetRowHeight(sheet, row, 90); err != nil {
				return err
			}
		}
		if err = f.AddPictureFromBytes(sheet, "E13", &excelize.Picture{Extension: ".png", File: pic.Bytes(), Format: &excelize.GraphicOptions{AltText: "Synthetic solid square"}}); err != nil {
			return err
		}
	}
	for _, sheet := range []string{"Synthetic hidden 1", "Synthetic hidden 2"} {
		if _, err = f.NewSheet(sheet); err != nil {
			return err
		}
		if err = f.SetCellValue(sheet, "A1", "Synthetic hidden content"); err != nil {
			return err
		}
		if err = f.SetSheetVisible(sheet, false); err != nil {
			return err
		}
	}
	if err = f.SaveAs(path); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func populate(f *excelize.File, sheet string) error {
	set := func(row int, col, value string) error {
		return f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, row), value)
	}
	if err := f.MergeCell(sheet, "A1", "N1"); err != nil {
		return err
	}
	if err := set(1, "A", "BOQ GIẢ LẬP — CHỈ DÙNG KIỂM THỬ"); err != nil {
		return err
	}
	headers := []string{"STT", "Khu vực", "Thương hiệu", "Tên\nMã SP", "Ảnh minh họa 1", "Ảnh minh họa 2", "Thông số", "Giá trị", "ĐVT", "Số lượng", "Ghi chú", "Nhóm", "Tùy chọn", "Tham chiếu"}
	for i, value := range headers {
		col, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			return err
		}
		if err := set(12, col, value); err != nil {
			return err
		}
	}
	for row := 13; row <= 30; row++ {
		brand, code := "Synthetic", fmt.Sprintf("TEST-%02d", row)
		keys, values := "Loại đèn\nCông suất\nNhiệt độ màu", "Đèn giả lập\n8W\n4000K"
		switch row {
		case 13:
			brand, code = "ADES\nNew", "Mars\nM9515A"
			keys = "Loại đèn\nCông suất\nNhiệt độ màu\nLỗ khoét trần\nLoại chip LED"
			values = "Đèn âm trần\n15W\n4000K\nØ95mm\nRa 95"
		case 14, 15, 17, 18:
			brand, code = "ADES\nNew", "Mars\nM7512A"
			values = "Đèn âm trần\n10W\n3000K"
			if row == 14 {
				values = "Đèn âm trần\n12W\n4000K"
			} else if row == 15 {
				values = "Đèn âm trần\n10W\n4000K"
			}
		case 16:
			brand, code = "ADES", "RW13506-02"
			keys, values = "Loại đèn", "Gắn tường ,  IP65, white"
		case 28:
			brand, code = "Osram", "Element\n 60/220-\n240/24 G2"
			keys, values = "Power max\nChỉ số IP", "60W\n20"
		case 29:
			brand, code = "Kawasan", "CẢM BIẾN"
			keys, values = "", ""
		}
		for _, cell := range []struct{ col, value string }{{"A", fmt.Sprint(row - 12)}, {"C", brand}, {"D", code}, {"G", keys}, {"H", values}, {"I", "Bộ"}, {"J", "1"}} {
			if err := set(row, cell.col, cell.value); err != nil {
				return err
			}
		}
	}
	for _, cell := range []struct {
		row        int
		col, value string
	}{{31, "D", "TỔNG TIỀN HÀNG"}, {32, "D", "POST-TOTAL-SHOULD-SKIP"}, {32, "C", "Synthetic"}, {32, "G", "Loại đèn"}, {32, "H", "Đèn sau tổng"}, {37, "A", strings.Repeat("Nội dung giả lập dài để kiểm tra bộ lọc điều khoản. ", 12)}} {
		if err := set(cell.row, cell.col, cell.value); err != nil {
			return err
		}
	}
	return nil
}
