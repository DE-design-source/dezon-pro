package contracts

import "context"

// UsernameRenamer - chủ: mỗi module lưu tên đăng nhập dạng chữ làm khoá (materials, estimates, projects, it, sales,
// delivery...). users / companies gọi (qua UsernameCascader) khi tên đăng nhập của một tài khoản đổi, để luật "ẩn giá
// sản phẩm do X tạo", dự án "của mình", nháp nhập, phiếu IT, người phụ trách... vẫn khớp đúng người.
//
// Đổi mọi chỗ lưu tên đăng nhập oldName -> newName trong dữ liệu của công ty companyID. Tên đăng nhập là duy nhất toàn hệ
// thống và luật ẩn giá tra người tạo -> tên đăng nhập hiện tại ở MỌI công ty, nên users gọi hàm này cho TỪNG công ty (dữ liệu
// ở công ty cũ của tài khoản đã chuyển công ty vẫn phải mang tên mới). Chạy TRONG transaction của ctx
// (không tự mở transaction mới, không gọi mạng). Hàm tự đặt ngữ cảnh công ty companyID như sales.UserRenamed
// (tenant.With(ctx, tenant.Ctx{UID: tenant.UID(ctx), Role: "super", CongTyID: companyID, ViewAs: companyID})) rồi dùng
// Select / Update bình thường (có lọc công ty tự động). companyID falsy hoặc oldName == newName -> không làm gì.
// Lỗi -> trả lỗi: nơi gọi huỷ cả transaction (kể cả việc đổi tên tài khoản).
type UsernameRenamer interface {
	RenameUsername(ctx context.Context, companyID any, oldName, newName string) error
}

// UsernameCascader - chủ: users. Nơi gọi: users.AdminUpdateUser, companies.UpdateCongTy (đổi mã công ty -> đổi đuôi tên
// hàng loạt).
type UsernameCascader interface {
	// CascadeUsername: với TỪNG công ty trong hệ thống gọi lần lượt mọi UsernameRenamer đã đăng ký (cùng ctx, cùng
	// transaction), dừng ở lỗi đầu tiên. companyID = công ty của tài khoản: chỉ dùng để đổi TÊN HIỂN THỊ đã lưu (tài khoản
	// chưa có họ tên) trong công ty đó; falsy -> không làm gì.
	CascadeUsername(ctx context.Context, companyID any, oldName, newName string) error
	// UsernameFree: nil nếu name chưa thuộc tài khoản nào (mọi công ty) VÀ chưa là "người tạo" còn lưu trong dữ liệu (tên của
	// tài khoản đã xoá); trùng -> lỗi 409 với câu báo sẵn có của users. Lỗi đọc -> trả lỗi. Gọi TRƯỚC khi ghi tên mới.
	UsernameFree(ctx context.Context, name string) error
	// ForgetUserSession: xoá đệm phiên của tài khoản uid (gọi SAU khi transaction xong) để actor.U đọc tên mới ngay.
	ForgetUserSession(uid any)
}
