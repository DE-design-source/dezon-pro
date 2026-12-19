package contracts

import "context"

// DezonShareChecker - chủ: access. Kiểm cấu hình chia sẻ dữ liệu Dezon body (cùng dạng thân PUT /companies/:id/dezon-share)
// theo đúng luật hình dạng của PUT, không đọc database (mã dự án chỉ kiểm khi áp). nil / null = hợp lệ (chưa đặt).
// Sai -> lỗi 400 có câu tiếng Việt. settings dùng khi lưu mặc định hệ thống newCompany.theoLoai[loai].chiaSe.
type DezonShareChecker interface {
	CheckDezonShare(body any) error
}

// DezonShareSetter - chủ: access. Hệ thống (không có người đăng nhập, vd đăng ký tự phục vụ) đặt chia sẻ dữ liệu Dezon cho
// công ty companyID theo body (cùng dạng PUT dezon-share; nil = không làm gì). Chưa có công ty chính hoặc companyID là công ty chính
// -> bỏ qua, không lỗi; mã dự án không còn thuộc công ty chính -> bỏ mã đó. Chạy trong Tx của ctx nếu có.
type DezonShareSetter interface {
	SetCompanyDezonShare(ctx context.Context, companyID any, body any) error
}
