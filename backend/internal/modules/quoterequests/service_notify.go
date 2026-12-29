package quoterequests

import (
	"context"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Loại thông báo chuông, ref_id = mã yêu cầu. Gọi SAU khi transaction đã ghi xong; dòng thông báo thuộc công ty của NGƯỜI NHẬN.
// Lỗi chỉ ghi log: dữ liệu đã lưu, không báo lỗi cho người thao tác.
const (
	kindNew      = "rfq_new"
	kindChosen   = "rfq_chosen"
	kindClosed   = "rfq_closed"
	kindQuoted   = "rfq_quoted"
	kindDeclined = "rfq_declined"
)

// toSupplier: báo mọi tài khoản đang hoạt động của công ty nhà cung cấp nhận yêu cầu r. Nội dung chỉ có tên công ty gửi và tên dự án.
func (s *Service) toSupplier(ctx context.Context, a *actor.Actor, r *omap.Map, kind, title, text string) {
	if s.notifier == nil {
		return
	}
	ncc, own := jsval.Str(r.Val("ncc_id")), jsval.Str(r.Val("cong_ty_id"))
	us, err := s.repo.ActiveUsers(ctx, []string{ncc})
	if err != nil {
		logger.Error("yêu cầu báo giá", "đọc tài khoản nhà cung cấp để báo lỗi:", err.Error())
		return
	}
	names, err := s.repo.CompanyNames(ctx, []string{own})
	if err != nil {
		logger.Error("yêu cầu báo giá", "đọc tên công ty gửi để báo lỗi:", err.Error())
	}
	body := jsval.StrOr(names[own], "Công ty gửi") + " " + text + ": " + jsval.Str(r.Val("ten_du_an"))
	to := companyCtx(ctx, a.UID, ncc)
	for _, u := range us {
		s.notifier.Notify(to, u.Val("id"), kind, title, body, jsval.Str(r.Val("id")))
	}
}

// toSender: báo người đã gửi yêu cầu r (tài khoản còn hoạt động và còn thuộc công ty gửi).
func (s *Service) toSender(ctx context.Context, r *omap.Map, kind, title, text string) {
	if s.notifier == nil {
		return
	}
	u, err := s.repo.User(ctx, jsval.Str(r.Val("nguoi_tao")))
	if err != nil {
		logger.Error("yêu cầu báo giá", "đọc người gửi để báo lỗi:", err.Error())
		return
	}
	if u == nil || jsval.StrictEquals(u.Val("active"), false) {
		return
	}
	// super / Mod gửi hộ công ty khác: chuông nằm ở công ty của chính tài khoản đó. Người gửi đã chuyển sang công ty khác thì không báo:
	// tên dự án, nhà cung cấp và lý do là dữ liệu của công ty cũ
	ct := jsval.Or(u.Val("cong_ty_id"), r.Val("cong_ty_id"))
	if jsval.Str(u.Val("role")) != "super" && jsval.Str(ct) != jsval.Str(r.Val("cong_ty_id")) {
		return
	}
	s.notifier.Notify(companyCtx(ctx, u.Val("id"), ct), u.Val("id"), kind, title, jsval.Str(r.Val("ten_ncc"))+" "+text, jsval.Str(r.Val("id")))
}
