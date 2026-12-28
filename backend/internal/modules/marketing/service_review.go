package marketing

import (
	"context"
	"math"
	"net/url"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// reviewOut: kết quả duyệt của 1 bản nộp {decision, stars, reason, by, at}; chưa xét -> nil.
func reviewOut(x *omap.Map, users map[string]*omap.Map) any {
	d := jsval.Str(x.Val("ket_qua"))
	if d == "" {
		return nil
	}
	return omap.Of("decision", d, "stars", x.Val("sao"), "reason", jsval.Str(x.Val("ly_do_tra")),
		"by", personOut(x.Val("nguoi_duyet"), x.Val("ten_nguoi_duyet"), users), "at", jsval.Str(x.Val("ngay_duyet")))
}

// actorID: mã người thao tác để lưu; phiên không có mã thì null.
func actorID(a *actor.Actor) any {
	if uid := jsval.Str(a.UID); uid != "" {
		return uid
	}
	return nil
}

// verdict: kết quả Head xét 1 việc, đã kiểm: duyệt kèm sao (0 = không chấm) hoặc trả lại kèm lý do.
type verdict struct {
	decision, reason string
	stars            float64
}

// next: trạng thái việc sau khi xét.
func (v verdict) next() string {
	if v.decision == "approved" {
		return "approved"
	}
	return "fix"
}

// notice: thông báo cho người của việc.
func (v verdict) notice(title any) notice {
	if v.decision != "approved" {
		return notice{kind: kindReturn, title: "Việc cần sửa", text: "trả lại " + quoted(title) + ": " + clip(v.reason)}
	}
	text := "duyệt " + quoted(title)
	if v.stars > 0 {
		text += " " + jsval.Str(v.stars) + " sao"
	}
	return notice{kind: kindApprove, title: "Việc đã được duyệt", text: text}
}

func parseStars(b *omap.Map) (float64, error) {
	stars, ok := b.Val("stars").(float64)
	if !ok || stars < 1 || stars > 5 || stars != math.Trunc(stars) {
		return 0, apperr.BadRequest("Chấm từ 1 đến 5 sao")
	}
	return stars, nil
}

func parseReason(b *omap.Map) (string, error) {
	reason, ok := text(b, "reason")
	if !ok || reason == "" {
		return "", apperr.BadRequest("Cần ghi lý do trả lại")
	}
	if runeLen(reason) > maxReason {
		return "", apperr.BadRequest("Lý do tối đa 1000 ký tự")
	}
	return reason, nil
}

func parsePostURL(b *omap.Map) (string, error) {
	link, ok := text(b, "url")
	if ok && link == "" {
		return "", apperr.BadRequest("Cần link bài đã đăng")
	}
	if _, err := url.Parse(link); !ok || err != nil || runeLen(link) > maxURL || !reLink.MatchString(link) {
		return "", apperr.BadRequest(msgBadLink)
	}
	return link, nil
}

// postCols: các cột của việc Đã đăng.
func postCols(a *actor.Actor, name, link, at string) *omap.Map {
	return omap.Of("trang_thai", "posted", "link_bai", link, "nguoi_dang", actorID(a), "ten_nguoi_dang", name, "dang_luc", at, "cap_nhat", at)
}

// completedAt: ngày hoàn thành của việc Đã duyệt / Đã đăng = lúc nộp bản mới nhất; chưa có bản nào thì giữ ngày đang có, chưa có nữa thì at.
func completedAt(task *omap.Map, subs []*omap.Map, at string) any {
	if len(subs) > 0 {
		return subs[len(subs)-1].Val("ngay_nop")
	}
	if v := task.Val("hoan_thanh_luc"); !jsval.IsNullish(v) {
		return v
	}
	return at
}

// applyVerdict: ghi v vào bản nộp mới nhất (thay kết quả cũ của bản đó; việc chưa có bản nào thì bỏ qua), đổi trạng thái việc, báo người
// của việc, ghi câu line vào lịch sử, lý do trả lại hiện cả ở khung trao đổi. Chạy trong transaction đã khoá dòng việc.
// -> tên gọi trượt trong lý do (xem mentions).
func (s *Service) applyVerdict(ctx context.Context, a *actor.Actor, id float64, task *omap.Map, subs []*omap.Map, v verdict, name, line string) ([]any, error) {
	at := s.nowISO()
	if len(subs) > 0 {
		var stars any
		if v.stars > 0 {
			stars = v.stars
		}
		if err := s.repo.ReviewSubmission(ctx, subs[len(subs)-1].Val("id"), omap.Of("ket_qua", v.decision, "sao", stars, "ly_do_tra", v.reason,
			"nguoi_duyet", actorID(a), "ten_nguoi_duyet", name, "ngay_duyet", at)); err != nil {
			return nil, err
		}
	}
	var done any
	if v.decision == "approved" {
		done = completedAt(task, subs, at)
	}
	patch := leavePosted(task).Set("trang_thai", v.next()).Set("hoan_thanh_luc", done).Set("cap_nhat", at)
	if err := s.repo.UpdateTask(ctx, id, patch); err != nil {
		return nil, err
	}
	people, err := s.repo.People(ctx, []any{task.Val("id")})
	if err != nil {
		return nil, err
	}
	n := v.notice(task.Val("tieu_de"))
	n.task, n.to = task.Val("id"), personIDs(people, "")
	s.notify(ctx, a, n)
	if err := s.record(ctx, a, name, task.Val("id"), line); err != nil {
		return nil, err
	}
	if v.reason == "" {
		return []any{}, nil
	}
	return s.addComment(ctx, a, task, people, norm.NFC.String(v.reason), n.to)
}

// review: Head xét bản nộp mới nhất của việc Chờ duyệt. Việc không còn Chờ duyệt hoặc đã có bản mới hơn bản Head đang thấy, hoặc body
// có updatedAt mà việc đã đổi sau đó (Head khác vừa xét rồi đưa về Chờ duyệt) -> 409, không ghi gì. -> chi tiết việc + missed (tên gọi trượt trong lý do).
func (s *Service) review(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map, v verdict) (*omap.Map, error) {
	last, ok := body.Val("lastVersion").(float64)
	if !ok || last < 1 || last != math.Trunc(last) {
		return nil, apperr.BadRequest("Thiếu số bản đang xem (lastVersion)")
	}
	seen, _ := text(body, "updatedAt")
	missed := []any{}
	out, err := s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if isShoot(task) {
			return errShootNoReview
		}
		subs, err := s.repo.Submissions(ctx, id)
		if err != nil {
			return err
		}
		if jsval.Str(task.Val("trang_thai")) != "review" || float64(len(subs)) != last ||
			(seen != "" && jsval.Str(task.Val("cap_nhat")) != seen) {
			return errStale
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		line := "duyệt bản v" + jsval.Str(last) + ", " + jsval.Str(v.stars) + " sao"
		if v.reason != "" {
			line = "trả lại bản v" + jsval.Str(last) + ": " + v.reason
		}
		missed, err = s.applyVerdict(ctx, a, id, task, subs, v, name, line)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out.Set("missed", missed), nil
}

// ApproveTask: Head duyệt, chấm 1-5 sao -> việc sang Đã duyệt.
func (s *Service) ApproveTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowApprove(ctx, a, "Chỉ tài khoản quản trị được duyệt việc"); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	stars, err := parseStars(body)
	if err != nil {
		return nil, err
	}
	return s.review(ctx, a, rawID, body, verdict{decision: "approved", stars: stars})
}

// ReturnTask: Head trả lại kèm lý do -> việc sang Cần sửa, người của việc nộp tiếp được bản mới.
func (s *Service) ReturnTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowApprove(ctx, a, "Chỉ tài khoản quản trị được trả lại việc"); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	reason, err := parseReason(body)
	if err != nil {
		return nil, err
	}
	return s.review(ctx, a, rawID, body, verdict{decision: "returned", reason: reason})
}

// PostTask: Head hoặc người của việc dán link bài -> việc Đã duyệt sang Đã đăng. Việc ở trạng thái khác -> 409.
func (s *Service) PostTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	link, err := parsePostURL(body)
	if err != nil {
		return nil, err
	}
	head, err := s.canManage(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if isShoot(task) {
			return errShootNoReview
		}
		if !head {
			people, err := s.repo.People(ctx, []any{task.Val("id")})
			if err != nil {
				return err
			}
			if !isMember(people, jsval.Str(a.UID)) {
				return apperr.Forbidden("Chỉ Head hoặc người được giao việc này mới đánh dấu Đã đăng được")
			}
		}
		if jsval.Str(task.Val("trang_thai")) != "approved" {
			return errStale
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, postCols(a, name, link, s.nowISO())); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "đánh dấu Đã đăng: "+link)
	})
}
