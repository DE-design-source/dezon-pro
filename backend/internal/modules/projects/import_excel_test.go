package projects

import (
	"testing"

	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// Nhập dự án từ Excel (phiếu IT #61): dò dòng tiêu đề, "Mã dự án" không bị nhận là Tên, Khu vực ghép vào Địa điểm,
// Chủ đầu tư -> khachHang, trạng thái quy về 3 giá trị, bỏ dòng không tên.
func TestProjectExcelRows(t *testing.T) {
	sr := []qscore.SheetRow{
		{Dong: 1, Cells: []any{"Danh sách dự án (xuất từ Lark)"}},
		{Dong: 2, Cells: []any{"Mã dự án", "Tên dự án", "Địa điểm", "Khu vực", "Kiến trúc sư", "Chủ đầu tư", "Năm hoàn thiện", "Trạng thái", "Cột lạ"}},
		{Dong: 3, Cells: []any{"X1", "T-Villa Di Linh", "Di Linh", "Lâm Đồng", "KTS A", "Anh B", 2023.0, "Đã hoàn thành", "z"}},
		{Dong: 4, Cells: []any{"X2", "", "Q1", "Hồ Chí Minh"}},
		{Dong: 5, Cells: []any{"X3", "Nhà phố C", "Q1, Hồ Chí Minh", "Hồ Chí Minh", "", "", "", "Đang thi công"}},
	}
	r, err := projectExcelRows(sr)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := omap.MarshalString(r.Val("rows"))
	want := `[{"dong":3,"ten":"T-Villa Di Linh","diaChi":"Di Linh, Lâm Đồng","khachHang":"Anh B","kienTrucSu":"KTS A","namHoanThien":"2023","trangThai":"Hoàn thành"},` +
		`{"dong":5,"ten":"Nhà phố C","diaChi":"Q1, Hồ Chí Minh","trangThai":"Đang thực hiện"}]`
	if got != want {
		t.Errorf("rows\n got %s\nwant %s", got, want)
	}
	if r.Val("skipped") != 1 {
		t.Errorf("skipped = %v, cần 1", r.Val("skipped"))
	}
	if _, err := projectExcelRows([]qscore.SheetRow{{Dong: 1, Cells: []any{"Mã dự án", "Ghi chú"}}}); err == nil {
		t.Error("không có cột Tên dự án phải báo lỗi")
	}
}
