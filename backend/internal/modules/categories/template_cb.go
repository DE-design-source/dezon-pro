package categories

import (
	"strings"

	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
)

// CbTemplateName = tên file tải về của /api/v1/product-templates/cb-tu-dien, chưa gồm "-DezonQS.xlsx".
const CbTemplateName = "Mau-nhap-cb-tu-dien"

// cbDsHM: hạng mục của file mẫu "CB - tủ điện" (ngành giao diện riêng, lưu là ngành ct + hạng mục CB).
// hm là 1 hạng mục CB thì chỉ hạng mục đó; hạng mục khác / trống = mọi hạng mục CB của ct-spec.
func cbDsHM(hm string) []string {
	sp := specs.CT
	if hm != "" && hmRieng(sp, hm) {
		return []string{hm}
	}
	ds := []string{}
	for _, x := range sp.HangMuc {
		if hmRieng(sp, x) {
			ds = append(ds, x)
		}
	}
	return ds
}

// cbCotMau: cột file mẫu CB - tủ điện, cùng độ rộng như ctCotMau.
func cbCotMau(ds []string) []cot {
	sp := specs.CT
	cols := cotDau(20, 22, 20)
	var metric []string
	if len(ds) == 1 {
		metric = metricCua(sp, ds[0])
	} else {
		metric = metricCuaDS(sp, ds)
	}
	for _, lb := range metric {
		w := 16.0
		if sp.MetricKind(lb) == "sel" {
			w = 20
		}
		cols = append(cols, cot{lb, batBuocDS(sp, lb, ds), w})
	}
	return append(cols, cotCuoi()...)
}

// BuildCbTemplate: file mẫu nhập hàng loạt ngành "CB - tủ điện" (chỉ bản Go), chỉ gồm các hạng mục CB / tủ điện của ct-spec.
func BuildCbTemplate(hangMuc any) ([]byte, error) {
	sp := specs.CT
	ds := cbDsHM(sp.ChuanHM(hangMuc))
	hm := ""
	if len(ds) == 1 {
		hm = ds[0]
	}
	base := omap.Of("THƯƠNG HIỆU", "Panasonic", "NHÀ CUNG CẤP", "Công ty ABC", "HẠNG MỤC", "",
		"CHIẾT KHẤU ĐẠI LÝ (%)", 25.0, "BẢO HÀNH (năm)", 2.0, "TRẠNG THÁI", "Đang kinh doanh")
	dong := []*omap.Map{}
	for _, x := range ds {
		dong = append(dong, mk(sp, base, x, nil))
	}
	b := newBook()
	b.sheetSanPham(cbCotMau(ds), danhDauVD(sp, dong))

	title := "HƯỚNG DẪN NHẬP HÀNG LOẠT — CB - TỦ ĐIỆN"
	if hm != "" {
		title += " · " + upper(hm)
	}
	gd := b.sheetHuongDan([]float64{5, 30, 110}, title+" — DEZON QS PRO", 40)
	gd.line(`Điền vào sheet "San pham"`, `Mỗi dòng = 1 sản phẩm (1 mã). Tiêu đề XANH SÁNG là bắt buộc, xanh đậm là tuỳ chọn. Các dòng ví dụ (chữ nghiêng, tên bắt đầu "`+sp.VD+`") được hệ thống TỰ BỎ QUA khi nhập.`, 0)
	if hm != "" {
		gd.line("Hạng mục (quan trọng)", `File này dành RIÊNG cho hạng mục "`+hm+`". Giữ nguyên cột HẠNG MỤC; muốn nhập hạng mục khác thì tải file mẫu của hạng mục đó.`, 58)
	} else {
		gd.line("Hạng mục (quan trọng)", `Cột HẠNG MỤC phải là 1 trong: "`+strings.Join(ds, `" hoặc "`)+`". Hạng mục quyết định thông số nào được nhận (thiết bị đóng cắt và tủ điện có bộ thông số khác nhau) — cột của hạng mục kia bị bỏ qua.`, 58)
	}
	gd.line("Giá & chiết khấu", "GIÁ BÁN LẺ nhập số (vd 185000). Giá đại lý hệ thống TỰ TÍNH = Giá bán lẻ × (1 − Chiết khấu %).", 30)
	gd.line("Biến thể", "Mỗi biến thể (số cực, dòng định mức, sức chứa, kiểu lắp...) là 1 mã riêng, 1 dòng. Trùng mã → CẬP NHẬT dòng cũ.", 30)
	gd.line("Ảnh sản phẩm", "Có thể dán link ảnh ở cột ẢNH SẢN PHẨM, hoặc tải ảnh cho từng sản phẩm sau khi tải file lên.", 30)
	gd.line("Tải lên", `Lưu file → tab "Nhập dữ liệu" → chọn ngành "CB - tủ điện" → mục "Nhập hàng loạt từ file" → chọn file này.`, 28)
	ctBangThongSo(gd, sp, hm, ds)
	return b.finish()
}
