package newsfeed

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// SetPostFlag: ghim / tiêu điểm. Chưa có quyền biên tập riêng được duyệt nên dùng quyền sửa bài của tác giả;
// luôn kiểm ACL khi đọc (highlights/feed).
func (s *Service) SetPostFlag(ctx context.Context, a *actor.Actor, id float64, field string, value bool) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "edit")
	if err != nil {
		return nil, err
	}
	if field != "ghim" && field != "tieu_diem" {
		return nil, apperr.BadRequest("Cờ bài viết không hợp lệ")
	}
	now := s.nowISO()
	var outRow *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetPost(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil || jsval.Str(cur.Val("trang_thai")) == "deleted" {
			return errNotFound
		}
		status := jsval.Str(cur.Val("trang_thai"))
		if jsval.Str(cur.Val("nguoi_tao_id")) != uid {
			if status == "draft" {
				return errNotFound
			}
			return apperr.Forbidden("Chỉ người tạo được ghim / chọn tiêu điểm bài viết")
		}
		if status != "published" {
			return apperr.BadRequest("Chỉ bài đã đăng mới ghim / chọn tiêu điểm được")
		}
		ok, err := s.visiblePost(ctx, cur, uid)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound
		}
		curV := int(jsval.ToNumber(cur.Val("phien_ban")))
		patch := omap.Of(field, value, "phien_ban", float64(curV+1), "cap_nhat", now)
		updated, err := s.repo.UpdatePost(ctx, id, curV, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Bài viết vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		outRow = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.postResult(ctx, outRow, uid)
}

// SetPostSave: lưu / bỏ lưu bài viết, idempotent; chỉ cho bài người gọi đang xem được.
func (s *Service) SetPostSave(ctx context.Context, a *actor.Actor, id float64, save bool) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	row, err := s.repo.GetPost(ctx, id, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, row, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	if save {
		err = s.repo.InsertSave(ctx, id, uid, s.nowISO())
	} else {
		err = s.repo.RemoveSave(ctx, id, uid)
	}
	if err != nil {
		return nil, err
	}
	return omap.Of("saved", save), nil
}

func (s *Service) checkFollowTarget(ctx context.Context, ct, uid, target string) error {
	if target == "" {
		return apperr.BadRequest("Thiếu mã tài khoản")
	}
	if target == uid {
		return apperr.BadRequest("Không thể theo dõi chính mình")
	}
	if s.users == nil {
		return nil
	}
	u, err := s.users.GetByID(ctx, target)
	if err != nil {
		return err
	}
	if u == nil || jsval.StrictEquals(u.Val("active"), false) {
		return apperr.NotFound("Không tìm thấy tài khoản")
	}
	if jsval.Str(u.Val("role")) != "super" && jsval.Str(u.Val("cong_ty_id")) != ct {
		return apperr.NotFound("Không tìm thấy tài khoản")
	}
	return nil
}

// SetFollow: theo dõi / bỏ theo dõi tác giả, idempotent; chỉ tài khoản hoạt động cùng công ty.
func (s *Service) SetFollow(ctx context.Context, a *actor.Actor, target string, follow bool) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := s.checkFollowTarget(ctx, ct, uid, target); err != nil {
		return nil, err
	}
	if follow {
		err = s.repo.InsertFollow(ctx, uid, target, s.nowISO())
	} else {
		err = s.repo.RemoveFollow(ctx, uid, target)
	}
	if err != nil {
		return nil, err
	}
	return omap.Of("following", follow), nil
}

// Following: danh sách tài khoản đang theo dõi của người gọi.
func (s *Service) Following(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	ids, err := s.repo.FollowingIDs(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return omap.Of("userIds", out), nil
}
