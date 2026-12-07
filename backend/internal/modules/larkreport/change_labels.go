package larkreport

import "strings"

// Nhãn tiếng Việt cho "nội dung cập nhật" của dự án / sản phẩm (thẻ Lark, "Xem tất cả", GET /lark-reports/changes).

// changeDataLabels: khoá dữ liệu dự án (du_an_data.khoa) -> phần của dự án người dùng nhìn thấy.
var changeDataLabels = map[string]string{
	"anhDuAn":    "Ảnh dự án",
	"boqFiles":   "File BOQ",
	"nccDezon":   "Nhà cung cấp của dự án",
	"nccThem":    "Nhà cung cấp thêm tay",
	"nccInfo":    "Thông tin nhà cung cấp",
	"nccLogo":    "Logo nhà cung cấp",
	"spDezon":    "Sản phẩm của dự án",
	"ntkInfo":    "Đơn vị thiết kế",
	"phanTho":    "Phần thô",
	"ptVat":      "Phần thô (vật tư)",
	"btFmt":      "Định dạng bảng bóc tách",
	"bgHist":     "Lịch sử báo giá",
	"bgCfg":      "Cài đặt báo giá",
	"bgTuy":      "Tuỳ chọn báo giá",
	"mhPay":      "Thanh toán mua hàng",
	"mkAds":      "Marketing",
	"kdOptions":  "Thông tin kinh doanh",
	"daPhuTrach": "Người phụ trách",
	"daBanChinh": "Bản chính của dự án",
	"area":       "Bảng diện tích",
	"ptInfo":     "Thông tin công tác (Phần thô)",
	"cpCfg":      "Cài đặt chi phí",
	"bgOrg":      "Thông tin đơn vị trên báo giá",
	"vatHm":      "VAT theo hạng mục",
	"mhExtra":    "Mua hàng: phần thêm tay",
}

// changeDataLabel: nhãn của khoá dữ liệu dự án; khoá lạ -> "Dữ liệu khác".
func changeDataLabel(k string) string {
	if s, ok := changeDataLabels[strings.TrimSpace(k)]; ok {
		return s
	}
	return "Dữ liệu khác"
}

// changeFieldLabel: tên trường của lịch sử sản phẩm (db_san_pham_history.field, đang lưu IN HOA) -> viết thường, hoa chữ đầu.
func changeFieldLabel(f string) string {
	f = strings.TrimSpace(f)
	if f == "" {
		return ""
	}
	r := []rune(strings.ToLower(f))
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return string(r)
}

// changeDataSkip: khoá dữ liệu dự án chỉ là cách hiện bảng (không phải dữ liệu) -> không tính là "cập nhật dữ liệu dự án".
func changeDataSkip(k string) bool {
	switch strings.TrimSpace(k) {
	case "btFmt":
		return true
	}
	return false
}
