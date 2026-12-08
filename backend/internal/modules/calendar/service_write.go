package calendar

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

/* ---------------- Ghi ---------------- */

// CreateEvent: tạo sự kiện + khách mời trong 1 transaction -> object sự kiện như ListEvents.
func (s *Service) CreateEvent(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allow(ctx, a, "create"); err != nil {
		return nil, err
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	row, err := eventFields(body, nil)
	if err != nil {
		return nil, err
	}
	var id float64
	err = s.tx(ctx, func(ctx context.Context) error {
		uid := uidOf(a)
		name := a.U
		me, err := s.repo.ActiveUsers(ctx, []string{uid})
		if err != nil {
			return err
		}
		if len(me) > 0 {
			name = displayName(me[0])
		}
		var guests []*omap.Map
		if body.Has("guests") {
			if guests, err = s.guestRows(ctx, body.Val("guests"), uid, nil); err != nil {
				return err
			}
		}
		at := s.nowISO()
		row.Set("nguoi_tao", nullable(uid)).Set("ten_nguoi_tao", name).Set("ngay_tao", at).Set("cap_nhat", at)
		ev, err := s.repo.InsertEvent(ctx, row)
		if err != nil {
			return err
		}
		id = jsval.ToNumber(ev.Val("id"))
		for _, g := range guests {
			g.Set("su_kien_id", ev.Val("id"))
		}
		if len(guests) > 0 {
			return s.repo.ReplaceGuests(ctx, ev.Val("id"), guests)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.one(ctx, a, id)
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// UpdateEvent: chỉ người tạo; PATCH chỉ đụng khoá gửi lên; guests = thay toàn bộ (giữ trả lời của khách còn lại);
// version (= updatedAt đã đọc) lệch -> 409.
func (s *Service) UpdateEvent(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (*omap.Map, error) {
	if err := s.allow(ctx, a, "edit"); err != nil {
		return nil, err
	}
	if !scoped(ctx) {
		return nil, errNotFound
	}
	if body == nil {
		body = omap.New()
	}
	err := s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetEvent(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil {
			return errNotFound
		}
		uid := uidOf(a)
		if jsval.Str(cur.Val("nguoi_tao")) != uid || uid == "" {
			return apperr.Forbidden("Chỉ người tạo được sửa sự kiện")
		}
		if v, has := body.Get("version"); has && !jsval.IsNullish(v) && !sameVersion(jsval.Str(v), jsval.Str(cur.Val("cap_nhat"))) {
			return apperr.E(409, "Sự kiện vừa được người khác sửa, tải lại rồi thử lại")
		}
		patch, err := eventFields(body, cur)
		if err != nil {
			return err
		}
		if body.Has("guests") {
			old, err := s.repo.GuestsOf(ctx, []any{cur.Val("id")})
			if err != nil {
				return err
			}
			guests, err := s.guestRows(ctx, body.Val("guests"), uid, old)
			if err != nil {
				return err
			}
			for _, g := range guests {
				g.Set("su_kien_id", cur.Val("id"))
			}
			if err := s.repo.ReplaceGuests(ctx, cur.Val("id"), guests); err != nil {
				return err
			}
		}
		patch.Set("cap_nhat", s.nowISO())
		_, err = s.repo.UpdateEvent(ctx, id, patch)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.one(ctx, a, id)
}

// DeleteEvent: chỉ người tạo -> {ok: true}.
func (s *Service) DeleteEvent(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	if err := s.allow(ctx, a, "delete"); err != nil {
		return nil, err
	}
	if !scoped(ctx) {
		return nil, errNotFound
	}
	err := s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetEvent(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil {
			return errNotFound
		}
		if uid := uidOf(a); jsval.Str(cur.Val("nguoi_tao")) != uid || uid == "" {
			return apperr.Forbidden("Chỉ người tạo được xoá sự kiện")
		}
		n, err := s.repo.DeleteEvent(ctx, id)
		if err == nil && n == 0 {
			err = errNotFound
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("ok", true), nil
}

// Respond: khách (a) trả lời lời mời: yes / no / maybe / pending -> object sự kiện. Không phải khách -> 404.
func (s *Service) Respond(ctx context.Context, a *actor.Actor, id float64, response string) (*omap.Map, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if !responses[response] {
		return nil, apperr.BadRequest("Câu trả lời không hợp lệ (yes / no / maybe / pending)")
	}
	if !scoped(ctx) || uidOf(a) == "" {
		return nil, errNotFound
	}
	n, err := s.repo.SetResponse(ctx, id, uidOf(a), response)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNotFound
	}
	return s.one(ctx, a, id)
}
