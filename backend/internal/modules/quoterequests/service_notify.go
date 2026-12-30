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

// Unread: {ids} yêu cầu có báo giá nhà cung cấp vừa gửi mà chính a chưa mở xem = số đếm trên tab. Dựa trên thông báo chưa đọc của a nên chỉ người
// đã gửi yêu cầu có số; yêu cầu đã chọn / từ chối, đã xoá hoặc không còn được thấy thì không tính.
func (s *Service) Unread(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "view"); err != nil {
		return nil, err
	}
	ids := []any{}
	if s.notices == nil {
		return omap.Of("ids", ids), nil
	}
	refs, err := s.notices.UnreadRefs(ctx, a.UID, kindQuoted)
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return omap.Of("ids", ids), nil
	}
	see, err := s.requestFilter(ctx, a)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Requests(ctx, allCompanies(ctx, a))
	if err != nil {
		return nil, err
	}
	unread := map[string]bool{}
	for _, ref := range refs {
		unread[ref] = true
	}
	for _, r := range rows {
		if unread[jsval.Str(r.Val("id"))] && jsval.Str(r.Val("trang_thai")) == stQuoted && (see == nil || see(r)) {
			ids = append(ids, r.Val("id"))
		}
	}
	return omap.Of("ids", ids), nil
}

// View: a đã mở xem yêu cầu -> thông báo báo giá của yêu cầu đó thành đã đọc, số trên tab và chuông giảm theo.
func (s *Service) View(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "view"); err != nil {
		return nil, err
	}
	id, err := parseID(rawID)
	if err != nil {
		return nil, err
	}
	r, err := s.senderRow(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	if s.notices != nil {
		if err := s.notices.ReadByRef(ctx, a.UID, kindQuoted, id); err != nil {
			return nil, err
		}
	}
	return omap.Of("id", r.Val("id")), nil
}
