package marketing

import (
	"context"
	"slices"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Loại thông báo chuông của tab Nhiệm vụ, ref_id = mã việc. Giao diện mở /marketing?task=<mã> với mọi loại mk_*.
const (
	kindAssign  = "mk_assign"
	kindSubmit  = "mk_submit"
	kindApprove = "mk_approve"
	kindReturn  = "mk_return"
	kindContent = "mk_content"
	kindMention = "mk_mention"

	maxNoticeText = 200
)

// notice: 1 thông báo. text = phần sau tên người thao tác; to = mã tài khoản nhận (trùng, đã khoá, khác công ty thì bỏ);
// heads = gửi thêm cho mọi Head.
type notice struct {
	kind, title, text string
	task              any
	to                []string
	heads             bool
}

// notify: gửi n sau khi transaction của ctx ghi xong (huỷ thì không gửi). Người thao tác không tự nhận. Lỗi chỉ ghi log.
func (s *Service) notify(ctx context.Context, a *actor.Actor, n notice) {
	if s.notifier == nil {
		return
	}
	send := func(ctx context.Context) {
		if err := s.sendNotice(context.WithoutCancel(ctx), a, n); err != nil {
			logger.Error("marketing", "gửi thông báo lỗi:", err.Error())
		}
	}
	if s.db == nil {
		send(ctx)
		return
	}
	s.db.AfterCommit(ctx, send)
}

func (s *Service) sendNotice(ctx context.Context, a *actor.Actor, n notice) error {
	us, err := s.repo.Users(ctx, true)
	if err != nil {
		return err
	}
	me, body := jsval.Str(a.UID), actorName(a, byID(us))+" "+n.text
	for _, u := range us {
		id := jsval.Str(u.Val("id"))
		if id == me {
			continue
		}
		ok := slices.Contains(n.to, id)
		if !ok && n.heads && jsval.Str(u.Val("role")) != "super" {
			if ok, err = s.canManage(ctx, userActor(u, a.CT)); err != nil {
				logger.Error("marketing", "đọc quyền để gửi thông báo lỗi:", id, err.Error()) // người khác vẫn nhận
				continue
			}
		}
		if ok {
			s.notifier.Notify(ctx, id, n.kind, n.title, body, jsval.Str(n.task))
		}
	}
	return nil
}

// userActor: tài khoản u của công ty ct, để hỏi quyền của người khác.
func userActor(u *omap.Map, ct any) *actor.Actor {
	return &actor.Actor{UID: jsval.Str(u.Val("id")), U: jsval.Str(u.Val("username")), R: jsval.Str(u.Val("role")), CT: ct}
}

// personIDs: mã tài khoản của các dòng người; role "" = mọi vai.
func personIDs(people []*omap.Map, role string) []string {
	out := []string{}
	for _, p := range people {
		if role == "" || jsval.Str(p.Val("vai_tro")) == role {
			out = append(out, jsval.Str(p.Val("tai_khoan_id")))
		}
	}
	return out
}

func quoted(title any) string { return `"` + jsval.Str(title) + `"` }

// shortDay: "2026-12-30" -> "30/12".
func shortDay(v any) string {
	d := jsval.Str(v)
	if len(d) < 10 {
		return d
	}
	return d[8:10] + "/" + d[5:7]
}

func clip(v string) string {
	r := []rune(v)
	if len(r) <= maxNoticeText {
		return v
	}
	return string(r[:maxNoticeText]) + "…"
}

func assigned(id any, row *omap.Map, to []string) notice {
	return notice{kind: kindAssign, title: "Bạn được giao việc Marketing", task: id, to: to,
		text: "giao cho bạn " + quoted(row.Val("tieu_de")) + ", hạn " + shortDay(row.Val("han"))}
}

// ContentDone: người viết content (không phải người làm) xong phần của mình -> dừng giờ của mình, báo người làm; trạng thái việc giữ nguyên.
func (s *Service) ContentDone(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	return s.work(ctx, a, rawID, func(ctx context.Context, id float64, uid string, task *omap.Map) error {
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		doers := personIDs(people, roleDoer)
		if slices.Contains(doers, uid) {
			return apperr.Forbidden("Chỉ người viết content của việc này mới báo xong phần content được")
		}
		if !workable(task.Val("trang_thai")) {
			return errStale
		}
		sess, err := s.repo.Sessions(ctx, id)
		if err != nil {
			return err
		}
		if !isMember(sess, uid) {
			return apperr.BadRequest("Bấm giờ phần content trước")
		}
		if err := s.repo.LockRunningIn(ctx, id); err != nil {
			return err
		}
		if err := s.repo.EndRunningIn(ctx, id, uid, s.nowISO()); err != nil {
			return err
		}
		s.notify(ctx, a, notice{kind: kindContent, title: "Phần content đã xong", task: task.Val("id"), to: doers,
			text: "đã xong content cho " + quoted(task.Val("tieu_de"))})
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "xong phần content")
	})
}
