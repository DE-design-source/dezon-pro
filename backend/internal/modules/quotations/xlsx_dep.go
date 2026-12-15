package quotations

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

/* Chuẩn hoá font và trang in của file báo giá, CHỈ khi có opts (giao diện luôn gửi); không có opts thì file giữ nguyên
   từng byte như bản Node (golden). */

const (
	fontMacDinh = "Arial"
	coMacDinh   = 11.0
	// Bề rộng in được của A4 dọc (~720 px) chia 0,8: rộng hơn mức này thì in dọc phải thu nhỏ dưới 80%, chuyển sang ngang.
	rongInDoc = 900.0
)

// xPrint: trang in A4 vừa 1 trang bề rộng + tắt cảnh báo "số lưu dạng chữ" của 1 sheet; nil = trang in mặc định của ExcelJS.
type xPrint struct {
	ngang   bool
	dongLap int // > 0: lặp dòng này ở đầu mỗi trang in
}

// fontDu: bản sao của f có đủ tên + cỡ. Luôn tạo mới, không sửa con trỏ có thể đang dùng chung.
func fontDu(f *xFont) *xFont {
	x := xFont{}
	if f != nil {
		x = *f
	}
	if x.Name == "" {
		x.Name = fontMacDinh
	}
	if x.Size == 0 {
		x.Size = coMacDinh
	}
	return &x
}

// lamDep đặt đủ tên + cỡ font cho mọi ô có giá trị hoặc style và mọi đoạn richText. Đoạn thiếu tên font thì WPS / Excel
// tự chọn font khác, vỡ dấu tiếng Việt.
func lamDep(wb *xBook) {
	for _, ws := range wb.sheets {
		for _, row := range ws.rows {
			for _, c := range row.cells {
				if c.val == nil && c.st.empty() {
					continue
				}
				c.st.Font = fontDu(c.st.Font)
				if runs, ok := c.val.([]xRun); ok {
					moi := make([]xRun, len(runs))
					for i, run := range runs {
						moi[i] = xRun{Text: run.Text, Font: fontDu(run.Font)}
					}
					c.val = moi
				}
			}
		}
	}
}

// trangIn bật trang in cho mọi sheet: Tờ bìa (sheet đầu) luôn dọc, sheet nhiều cột thì ngang, lặp dòng đầu bảng.
func trangIn(wb *xBook) {
	for i, ws := range wb.sheets {
		rong := 0.0
		for _, w := range ws.widths {
			rong += w*7 + 5
		}
		ws.in = &xPrint{ngang: i > 0 && rong > rongInDoc, dongLap: ws.ySplit}
	}
}

// ghi đặt trang in của sheet sh (gọi sau phần trang in mặc định trong write).
func (p *xPrint) ghi(f *excelize.File, sh string) error {
	huong := "portrait"
	if p.ngang {
		huong = "landscape"
	}
	if err := f.SetSheetProps(sh, &excelize.SheetPropsOptions{FitToPage: ptr(true)}); err != nil {
		return err
	}
	if err := f.SetPageMargins(sh, &excelize.PageLayoutMarginsOptions{
		Left: ptr(0.4), Right: ptr(0.4), Top: ptr(0.5), Bottom: ptr(0.5), Header: ptr(0.3), Footer: ptr(0.3),
	}); err != nil {
		return err
	}
	if err := f.SetPageLayout(sh, &excelize.PageLayoutOptions{
		Size: ptr(9), Orientation: ptr(huong), FitToWidth: ptr(1), FitToHeight: ptr(0), // 9 = A4, cao 0 = bao nhiêu trang cũng được
	}); err != nil {
		return err
	}
	if p.dongLap <= 0 {
		return nil
	}
	d := "$" + strconv.Itoa(p.dongLap)
	return f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", Scope: sh,
		RefersTo: "'" + strings.ReplaceAll(sh, "'", "''") + "'!" + d + ":" + d})
}

var reDimension = regexp.MustCompile(`<dimension ref="([^"]+)"`)

// boCanhBaoSo tắt tam giác xanh "số lưu dạng chữ" (mã hạng mục, STT). Theo schema worksheet, ignoredErrors đứng sau
// pageSetup và trước drawing.
func boCanhBaoSo(data []byte) []byte {
	vung := "A1:XFD1048576"
	if m := reDimension.FindSubmatch(data); m != nil {
		vung = string(m[1])
	}
	the := []byte(`<ignoredErrors><ignoredError sqref="` + vung + `" numberStoredAsText="1"></ignoredError></ignoredErrors>`)
	i := bytes.LastIndex(data, []byte("<drawing "))
	if i < 0 {
		i = bytes.LastIndex(data, []byte("</worksheet>"))
	}
	if i < 0 {
		return data
	}
	return append(append(append([]byte{}, data[:i]...), the...), data[i:]...)
}
