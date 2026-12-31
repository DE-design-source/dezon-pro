package workbench

import (
	"errors"

	apperr "qspro-backend/internal/shared/errors"
)

// Module/tab dùng cho N21 của Bàn làm việc.
const (
	Module = "banlamviec"
	Tab    = "main"
)

// tblTodo: bảng việc cá nhân (db-map.json: wb_viec_ca_nhan -> workbench_personal_tasks).
const tblTodo = "wb_viec_ca_nhan"

// Thứ tự cố định của SourceKey trong overview.
var sourceKeys = []string{
	"sales", "delivery", "marketing", "it", "todos",
	"calendar", "salesAppointments", "hrRequests", "hrAttendance", "hrApprovals",
	"marketingReview", "purchasing", "qs", "notifications",
}

func invalidInput(msg string) error { return apperr.E(400, msg, "INVALID_INPUT") }
func invalidCursor() error {
	return apperr.E(400, "Con trỏ trang không hợp lệ, hãy tải lại từ đầu", "INVALID_CURSOR")
}
func errNoAuth() error { return apperr.E(401, "Chưa đăng nhập", "NOAUTH") }
func errForbidden() error {
	return apperr.E(403, "Không có quyền sử dụng Bàn làm việc", "FORBIDDEN")
}
func errWorkbenchDisabled() error {
	return apperr.E(403, "Bàn làm việc đang tạm tắt", "FORBIDDEN")
}
func errSourceDisabled(name string) error {
	return apperr.E(403, name+" đang tạm tắt tại Bàn làm việc", "FORBIDDEN")
}
func errTenantRequired() error {
	return apperr.E(403, "Chưa xác định được công ty hiện hành", "TENANT_REQUIRED")
}
func errNotFound() error {
	return apperr.E(404, "Không tìm thấy việc", "NOT_FOUND")
}
func errVersionConflict() error {
	return apperr.E(409, "Việc đã được thay đổi ở nơi khác, hãy tải lại", "VERSION_CONFLICT")
}

func isAppErr(err error) bool {
	var ae *apperr.AppError
	return errors.As(err, &ae)
}
