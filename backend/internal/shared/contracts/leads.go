package contracts

import "context"

// LeadCounter - chủ: sales. Cho Marketing đếm lead theo nguồn (tab Hiệu suất) mà không đọc bảng của Kinh doanh.
// Chỉ trả nguồn, ngày tạo, đã chốt và danh sách kênh: không tên, số điện thoại, giá trị hay mã khách.
type LeadCounter interface {
	// LeadSources: khách của công ty đang làm việc tạo trong [from, to) (thời điểm ISO).
	LeadSources(ctx context.Context, from, to string) (*LeadSources, error)
}

type LeadSources struct {
	Leads    []Lead
	Channels []LeadChannel // kênh ở Marketing ▸ Chi tiêu quảng cáo (cài đặt công ty mkAds)
}

type Lead struct {
	Source string // ô "Nguồn khách hàng", chữ gõ tự do
	Day    string // ngày tạo YYYY-MM-DD, giờ VN
	Closed bool   // đã chốt theo báo cáo Hiệu quả kênh
}

type LeadChannel struct {
	Name string
	Old  []string // tên cũ trước khi đổi
	// Spend: chi tiêu đã nhập theo ngày YYYY-MM-DD (VND), không giới hạn trong khoảng đang hỏi.
	Spend map[string]float64
}
