package requests

import (
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	Module = "banlamviec"
	Tab    = "main"
)

// 8 loại đơn request-only của trung tâm yêu cầu.
const (
	TypeAttendanceExplain = "attendance_explain"
	TypeBusinessTrip      = "business_trip"
	TypeAdvance           = "advance"
	TypeReimbursement     = "reimbursement"
	TypePaymentRequest    = "payment_request"
	TypePurchaseRequest   = "purchase_request"
	TypeEquipmentRequest  = "equipment_request"
	TypeResignation       = "resignation"
)

type typeDef struct {
	Key         string
	Label       string
	Description string
}

var typeOrder = []typeDef{
	{TypeAttendanceExplain, "Giải trình chấm công", "Quên chấm công, máy chấm lỗi, làm ngoài công trường"},
	{TypeBusinessTrip, "Đi công tác", "Công tác công trường, khảo sát, làm việc với đối tác"},
	{TypeAdvance, "Tạm ứng", "Đề nghị tạm ứng lương / công tác phí"},
	{TypeReimbursement, "Hoàn ứng", "Quyết toán khoản đã tạm ứng trước đó"},
	{TypePaymentRequest, "Đề nghị thanh toán", "Thanh toán cho nhà cung cấp, thầu phụ, chi phí phát sinh"},
	{TypePurchaseRequest, "Đề xuất mua sắm", "Mua vật tư, dụng cụ, văn phòng phẩm"},
	{TypeEquipmentRequest, "Cấp phát thiết bị", "Laptop, điện thoại, đồ bảo hộ, dụng cụ thi công"},
	{TypeResignation, "Đề nghị thôi việc", "Đề nghị nghỉ việc và bàn giao"},
}

var typeByKey = func() map[string]typeDef {
	out := make(map[string]typeDef, len(typeOrder))
	for _, t := range typeOrder {
		out[t.Key] = t
	}
	return out
}()

func typeLabel(key string) string {
	if t, ok := typeByKey[key]; ok {
		return t.Label
	}
	return "Yêu cầu"
}

// Bảng chi tiết theo từng loại (mỗi loại một bảng riêng theo quy tắc database).
var detailByType = map[string]struct {
	table  string
	cols   string
	amount []string
}{
	TypeAttendanceExplain: {"yc_cham_cong", "don_id,ngay,gio_vao,gio_ra", nil},
	TypeBusinessTrip:      {"yc_cong_tac", "don_id,dia_diem,tu_ngay,den_ngay,du_tru", []string{"du_tru"}},
	TypeAdvance:           {"yc_tam_ung", "don_id,ngay_can_nhan,so_tien", []string{"so_tien"}},
	TypeReimbursement:     {"yc_hoan_ung", "don_id,ngay_hoan,so_tien,don_tam_ung_id", []string{"so_tien"}},
	TypePaymentRequest:    {"yc_thanh_toan", "don_id,nguoi_nhan,so_tien,han_thanh_toan", []string{"so_tien"}},
	TypePurchaseRequest:   {"yc_mua_sam", "don_id,hang_hoa,so_luong,du_toan,can_truoc_ngay", []string{"du_toan"}},
	TypeEquipmentRequest:  {"yc_cap_phat", "don_id,loai_thiet_bi,mo_ta,can_truoc_ngay", nil},
	TypeResignation:       {"yc_thoi_viec", "don_id,ngay_nghi,ghi_chu_ban_giao", nil},
}

const (
	tblPolicy      = "yc_chinh_sach"
	tblSubmission  = "yc_don"
	tblIdempotency = "yc_khoa_gui"
	tblStep        = "yc_buoc"
	tblEvent       = "yc_su_kien"
)

func badInput(msg string) error { return apperr.E(400, msg, "INVALID_INPUT") }
func missingKey() error         { return apperr.E(400, "Thiếu idempotencyKey", "IDEMPOTENCY_KEY_REQUIRED") }
func invalidCursor() error {
	return apperr.E(400, "Con trỏ trang không hợp lệ, hãy tải lại từ đầu", "INVALID_CURSOR")
}
func notFound() error { return apperr.E(404, "Không tìm thấy phiếu", "NOT_FOUND") }
func policyNotConfigured() error {
	return apperr.E(409, "Chưa cấu hình quy trình duyệt cho loại yêu cầu này", "POLICY_NOT_CONFIGURED")
}
func versionConflict() error {
	return apperr.E(409, "Phiếu đã thay đổi ở nơi khác, hãy tải lại", "VERSION_CONFLICT")
}
func policyVersionConflict() error {
	return apperr.E(409, "Cấu hình đã thay đổi ở nơi khác, hãy tải lại", "VERSION_CONFLICT")
}
func idempotencyConflict() error {
	return apperr.E(409, "Mã chống gửi trùng đã dùng cho nội dung khác", "IDEMPOTENCY_CONFLICT")
}
func errWorkbenchDisabled() error {
	return apperr.E(403, "Bàn làm việc đang tạm tắt", "FORBIDDEN")
}
func errForbidden(msg string) error { return apperr.E(403, msg, "FORBIDDEN") }
func errTenantRequired() error {
	return apperr.E(403, "Chưa xác định được công ty hiện hành", "TENANT_REQUIRED")
}

func detailRowFor(typeKey string, fields *omap.Map) (*omap.Map, error) {
	row := omap.Of("don_id", nil)
	switch typeKey {
	case TypeAttendanceExplain:
		row.Set("ngay", fields.Val("from")).Set("gio_vao", nilValue(fields.Val("start"))).Set("gio_ra", nilValue(fields.Val("end")))
	case TypeBusinessTrip:
		row.Set("dia_diem", fields.Val("place")).Set("tu_ngay", fields.Val("from")).Set("den_ngay", fields.Val("to")).Set("du_tru", nilValue(fields.Val("amount")))
	case TypeAdvance:
		row.Set("ngay_can_nhan", fields.Val("from")).Set("so_tien", fields.Val("amount"))
	case TypeReimbursement:
		row.Set("ngay_hoan", fields.Val("from")).Set("so_tien", fields.Val("amount")).Set("don_tam_ung_id", nilValue(fields.Val("advanceRefId")))
	case TypePaymentRequest:
		row.Set("nguoi_nhan", fields.Val("payee")).Set("so_tien", fields.Val("amount")).Set("han_thanh_toan", fields.Val("from"))
	case TypePurchaseRequest:
		row.Set("hang_hoa", fields.Val("item")).Set("so_luong", fields.Val("qty")).Set("du_toan", nilValue(fields.Val("amount"))).Set("can_truoc_ngay", fields.Val("from"))
	case TypeEquipmentRequest:
		row.Set("loai_thiet_bi", fields.Val("kind")).Set("mo_ta", fields.Val("item")).Set("can_truoc_ngay", fields.Val("from"))
	case TypeResignation:
		row.Set("ngay_nghi", fields.Val("leaveDate")).Set("ghi_chu_ban_giao", nilValue(fields.Val("handoverNote")))
	default:
		return nil, badInput("Loại đơn không hợp lệ")
	}
	return row, nil
}

func fieldsFromDetail(typeKey string, row *omap.Map) *omap.Map {
	var v func(key string) any
	if row == nil {
		v = func(string) any { return nil }
	} else {
		v = func(key string) any { return nilValue(row.Val(key)) }
	}
	out := omap.New()
	switch typeKey {
	case TypeAttendanceExplain:
		out.Set("from", v("ngay")).Set("start", v("gio_vao")).Set("end", v("gio_ra"))
	case TypeBusinessTrip:
		out.Set("place", v("dia_diem")).Set("from", v("tu_ngay")).Set("to", v("den_ngay")).Set("amount", amountOut(v("du_tru")))
	case TypeAdvance:
		out.Set("from", v("ngay_can_nhan")).Set("amount", amountOut(v("so_tien")))
	case TypeReimbursement:
		ref := v("don_tam_ung_id")
		if ref != nil {
			ref = jsvalString(ref)
		}
		out.Set("from", v("ngay_hoan")).Set("amount", amountOut(v("so_tien"))).Set("advanceRefId", ref)
	case TypePaymentRequest:
		out.Set("payee", v("nguoi_nhan")).Set("amount", amountOut(v("so_tien"))).Set("from", v("han_thanh_toan"))
	case TypePurchaseRequest:
		out.Set("item", v("hang_hoa")).Set("qty", v("so_luong")).Set("amount", amountOut(v("du_toan"))).Set("from", v("can_truoc_ngay"))
	case TypeEquipmentRequest:
		out.Set("kind", v("loai_thiet_bi")).Set("item", v("mo_ta")).Set("from", v("can_truoc_ngay"))
	case TypeResignation:
		out.Set("leaveDate", v("ngay_nghi")).Set("handoverNote", v("ghi_chu_ban_giao"))
	}
	return out
}

func nilValue(v any) any {
	if jsval.IsNullish(v) {
		return nil
	}
	return v
}

func amountOut(v any) any {
	if jsval.IsNullish(v) {
		return nil
	}
	if s, ok := v.(string); ok {
		return s
	}
	return jsvalString(v)
}

func jsvalString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		return jsval.Str(x)
	}
}
