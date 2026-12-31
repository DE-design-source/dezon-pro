package newsfeed

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type reportInput struct {
	reason string
	detail string
}

func parseReportInput(b *omap.Map) (*reportInput, error) {
	if b == nil {
		b = omap.New()
	}
	if !b.Has("reason") {
		return nil, apperr.BadRequest("Thiếu lý do báo cáo")
	}
	reason, err := cleanLimited(b.Val("reason"), 200, "Lý do báo cáo")
	if err != nil {
		return nil, err
	}
	if reason == "" {
		return nil, apperr.BadRequest("Thiếu lý do báo cáo")
	}
	detail := ""
	if b.Has("detail") && !jsval.IsNullish(b.Val("detail")) {
		detail, err = cleanLimited(b.Val("detail"), 2000, "Chi tiết báo cáo")
		if err != nil {
			return nil, err
		}
	}
	return &reportInput{reason: reason, detail: detail}, nil
}

func reportOut(r *omap.Map) *omap.Map {
	return omap.Of(
		"id", jsval.Str(r.Val("id")),
		"postId", nullableID(r.Val("bai_viet_id")),
		"commentId", nullableID(r.Val("binh_luan_id")),
		"reason", jsval.Str(r.Val("ly_do")),
		"status", jsval.Str(r.Val("trang_thai")),
		"createdAt", normalizeISO(r.Val("ngay_tao")),
	)
}

// SetPostHide: ẩn / bỏ ẩn bài viết với riêng người gọi; không xoá bài, không đổi quyền người khác.
func (s *Service) SetPostHide(ctx context.Context, a *actor.Actor, postID float64, hide bool) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, postID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	if hide {
		err = s.repo.InsertHide(ctx, postID, uid, s.nowISO())
	} else {
		err = s.repo.RemoveHide(ctx, postID, uid)
	}
	if err != nil {
		return nil, err
	}
	return omap.Of("hidden", hide), nil
}

// ReportPost: ghi nhận báo cáo bài viết (không tự xoá/ẩn); báo cáo mở trùng của cùng người gửi trả lại bản cũ.
func (s *Service) ReportPost(ctx context.Context, a *actor.Actor, postID float64, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, postID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	in, err := parseReportInput(body)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindOpenPostReport(ctx, postID, uid)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return omap.Of("report", reportOut(existing)), nil
	}
	now := s.nowISO()
	created, err := s.repo.InsertReport(ctx, omap.Of(
		"bai_viet_id", postID, "nguoi_bao_cao_id", uid, "ly_do", in.reason, "chi_tiet", in.detail,
		"trang_thai", "open", "ngay_tao", now, "cap_nhat", now,
	))
	if err != nil {
		return nil, err
	}
	return omap.Of("report", reportOut(created)), nil
}

// ReportComment: ghi nhận báo cáo bình luận đang xem được; không tự xoá/ẩn.
func (s *Service) ReportComment(ctx context.Context, a *actor.Actor, commentID float64, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if _, err := s.commentVisible(ctx, commentID, uid, true); err != nil {
		return nil, err
	}
	in, err := parseReportInput(body)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindOpenCommentReport(ctx, commentID, uid)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return omap.Of("report", reportOut(existing)), nil
	}
	now := s.nowISO()
	created, err := s.repo.InsertReport(ctx, omap.Of(
		"binh_luan_id", commentID, "nguoi_bao_cao_id", uid, "ly_do", in.reason, "chi_tiet", in.detail,
		"trang_thai", "open", "ngay_tao", now, "cap_nhat", now,
	))
	if err != nil {
		return nil, err
	}
	return omap.Of("report", reportOut(created)), nil
}
