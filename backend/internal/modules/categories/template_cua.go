package categories

import (
	"math"
	"strings"

	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
)

// CuaTemplateName = tên file tải về của /api/v1/product-templates/cua, chưa gồm "-DezonQS.xlsx".
const CuaTemplateName = "Mau-nhap-cua-noi-that"

// cuaGia: giá bán lẻ của dòng ví dụ theo hạng mục (cua-spec.js không ghi giá mẫu).
var cuaGia = map[string]float64{"Cửa nội thất": 6500000, "Phụ kiện cửa": 450000}

// cuaCotMau: cột sheet của 1 hạng mục cửa = cột cố định + thông số của hạng mục (chinh rồi tk, đúng thứ tự cua-spec.js).
func cuaCotMau(hm string) []cot {
	sp := specs.CUA
	cols := cotDau(16, 26, 22)
	for _, lb := range metricCua(sp, hm) {
		w := 18.0
		if sp.MetricKind(lb) == "sel" {
			w = 22
		}
		cols = append(cols, cot{lb, batBuoc(sp, lb, hm), w})
	}
	return append(cols, cotCuoi()...)
}

// BuildCuaTemplate: file mẫu nhập hàng loạt ngành Cửa nội thất (chỉ bản Go, đề mục 3.2.8.2). Mỗi hạng mục 1 sheet
// (tên sheet = tên hạng mục, như file An Cường có 2 sheet Cửa / Phụ kiện); chọn 1 hạng mục thì chỉ có sheet đó.
// Hạng mục lạ / bỏ trống -> mọi hạng mục.
func BuildCuaTemplate(hangMuc any) ([]byte, error) {
	sp := specs.CUA
	hm := sp.ChuanHM(hangMuc)
	ds := dsHM(sp, hm)
	b := newBookSheets(ds...)
	base := omap.Of("NHÀ CUNG CẤP", "Công ty ABC", "HẠNG MỤC", "", "CHIẾT KHẤU ĐẠI LÝ (%)", 20.0, "TRẠNG THÁI", "Đang kinh doanh")
	for _, x := range ds {
		b.sheetSanPhamTen(x, cuaCotMau(x), danhDauVD(sp, []*omap.Map{mk(sp, base, x, omap.Of("GIÁ BÁN LẺ", cuaGia[x]))}))
	}

	title := "HƯỚNG DẪN NHẬP HÀNG LOẠT — CỬA NỘI THẤT"
	if hm != "" {
		title += " · " + upper(hm)
	}
	gd := b.sheetHuongDan([]float64{5, 30, 110}, title+" — DEZON QS PRO", 40)
	gd.line(`Điền vào sheet theo hạng mục`, `Mỗi sheet = 1 hạng mục ("`+strings.Join(ds, `", "`)+`"), mỗi dòng = 1 sản phẩm (1 mã). Tiêu đề XANH SÁNG là bắt buộc, xanh đậm là tuỳ chọn. Các dòng ví dụ (chữ nghiêng, tên bắt đầu "`+sp.VD+`") được hệ thống TỰ BỎ QUA khi nhập.`, 0)
	if hm != "" {
		gd.line("Hạng mục (quan trọng)", `File này dành RIÊNG cho hạng mục "`+hm+`". Giữ nguyên cột HẠNG MỤC; muốn nhập hạng mục khác thì tải file mẫu của hạng mục đó.`, 58)
	} else {
		gd.line("Hạng mục (quan trọng)", `Cột HẠNG MỤC phải là "`+strings.Join(ds, `" hoặc "`)+`" (bỏ trống thì lấy theo tên sheet). Hạng mục quyết định thông số nào được nhận — cột của hạng mục kia bị bỏ qua.`, 44)
	}
	gd.line("Giá & chiết khấu", "GIÁ BÁN LẺ nhập số, tính theo ĐƠN VỊ TÍNH (cửa: bộ; phụ kiện: cái / bộ). Giá đại lý hệ thống TỰ TÍNH = Giá bán lẻ × (1 − Chiết khấu %).", 30)
	gd.line("Bảo hành", `THỜI GIAN BẢO HÀNH ghi chữ (vd "12 tháng"). BẢO HÀNH (năm) bỏ trống thì hệ thống tự đổi từ THỜI GIAN BẢO HÀNH (12 tháng = 1 năm).`, 30)
	gd.line("Biến thể", "Mỗi biến thể (cốt cánh, bề mặt, khung bao, kiểu mở, màu...) là 1 mã riêng, 1 dòng. Trùng mã → CẬP NHẬT dòng cũ.", 30)
	gd.line("File An Cường", `Nhận cả file theo mẫu "Dữ liệu mẫu cửa giấu khuôn An Cường" (tiêu đề "Mã SKU", "Tính năng nổi bật", "Chất liệu cốt cánh (Biến thể 1)", "Link hình ảnh"...): hệ thống tự đổi về cột tương ứng; dòng gợi ý "VD: ..." được bỏ qua.`, 44)
	gd.line("Ảnh sản phẩm", "Có thể dán link ảnh ở cột ẢNH SẢN PHẨM, hoặc tải ảnh cho từng sản phẩm sau khi tải file lên.", 30)
	gd.line("Tải lên", `Lưu file → tab "Nhập dữ liệu" → chọn ngành "Cửa nội thất" → mục "Nhập hàng loạt từ file" → chọn file này.`, 28)

	gd.bang("THÔNG SỐ THEO HẠNG MỤC", "(* = bắt buộc · trong ngoặc = giá trị gợi ý · biến thể = trục tách mã)", false)
	for _, x := range ds {
		h := sp.HMGet(x)
		txt := mapJoin(metricCua(sp, x), tenThongSo(sp, h), "\n")
		if bt := sp.HMList(x, "bt"); len(bt) > 0 {
			ten := make([]string, len(bt))
			for i, lb := range bt {
				ten[i] = sp.MetricLabel(lb)
			}
			txt += "\nBiến thể: " + strings.Join(ten, " · ")
		}
		gd.dongBang(x, txt, math.Max(caoDong(txt, 60, 100, 30), 15*float64(strings.Count(txt, "\n")+1)+10), true)
	}
	return b.finish()
}
