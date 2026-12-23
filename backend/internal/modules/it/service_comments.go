package it

import (
	"context"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const maxCommentRunes = 4000

// ticketFor: yêu cầu mà a được xem (phòng IT, người tạo, người yêu cầu, người được giao); không thấy = 404 như không có.
func (s *Service) ticketFor(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	if err := member(ctx, a); err != nil {
		return nil, err
	}
	t, err := s.repo.GetTicket(ctx, id)
	if err != nil {
		return nil, err
	}
	if t != nil && !createdBy(t, a) && !assignedTo(t, a) && (a.U == "" || str(t, "nguoi_yeu_cau_tk") != a.U) {
		ok, err := s.isIT(ctx, a, "main", "view")
		if err != nil {
			return nil, err
		}
		if !ok {
			t = nil
		}
	}
	if t == nil {
		return nil, apperr.NotFound("Không tìm thấy yêu cầu")
	}
	return t, nil
}

// ListComments: bình luận của 1 yêu cầu, cũ trước: {comments: [{id, author, username, body, images, at, mine}]}.
func (s *Service) ListComments(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if _, err := s.ticketFor(ctx, a, id); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListComments(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, commentOut(r, a))
	}
	return omap.Of("comments", out), nil
}

// AddComment: viết bình luận (ai xem được yêu cầu thì viết được, kể cả khi yêu cầu đã xong / đóng); báo người yêu cầu,
// người trong vai trò và người đã bình luận trước (trừ chính người viết).
func (s *Service) AddComment(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (any, error) {
	t, err := s.ticketFor(ctx, a, id)
	if err != nil {
		return nil, err
	}
	text := str(body, "body")
	if len([]rune(text)) > maxCommentRunes {
		return nil, apperr.BadRequest("Bình luận dài quá 4000 ký tự")
	}
	if text == "" && len(asArr(body.Val("images"))) == 0 {
		return nil, apperr.BadRequest("Nhập nội dung hoặc đính kèm ảnh")
	}
	imgs, err := s.imagesIn(ctx, body.Val("images"))
	if err != nil {
		return nil, err
	}
	row := omap.Of("yeu_cau_id", id, "ten_nguoi_viet", s.displayName(ctx, a), "tk_nguoi_viet", a.U,
		"noi_dung", text, "hinh_anh", imgs, "ngay_tao", s.now().UTC().Format(time.RFC3339Nano))
	if jsval.Truthy(a.UID) {
		row.Set("nguoi_viet", a.UID)
	}
	c, err := s.repo.InsertComment(ctx, row)
	if err != nil {
		return nil, err
	}
	if text == "" {
		text = "(đã gửi ảnh)"
	}
	s.notifyComment(ctx, a, t, text)
	return commentOut(c, a), nil
}

func (s *Service) notifyComment(ctx context.Context, a *actor.Actor, t *omap.Map, text string) {
	if s.notifier == nil {
		return
	}
	users := append([]string{s.creatorUsernameOf(ctx, t), str(t, "nguoi_yeu_cau_tk")}, roleUsers(t)...)
	if prev, err := s.repo.ListComments(ctx, jsval.ToNumber(t.Val("id"))); err == nil {
		for _, r := range prev {
			users = append(users, str(r, "tk_nguoi_viet"))
		}
	}
	staff, err := s.repo.ListStaff(ctx)
	if err != nil {
		return
	}
	ref := jsval.Str(t.Val("id"))
	s.send(ctx, a, staff, users, "it_comment", s.displayName(ctx, a)+" bình luận yêu cầu IT #"+ref, cut(text, 140), ref)
}

func commentOut(r *omap.Map, a *actor.Actor) *omap.Map {
	return omap.Of("id", r.Val("id"), "author", r.Val("ten_nguoi_viet"), "username", r.Val("tk_nguoi_viet"),
		"body", r.Val("noi_dung"), "images", orArr(r.Val("hinh_anh")), "at", r.Val("ngay_tao"),
		"mine", a != nil && a.U != "" && jsval.Str(r.Val("tk_nguoi_viet")) == a.U)
}

func asArr(v any) []any { a, _ := v.([]any); return a }
