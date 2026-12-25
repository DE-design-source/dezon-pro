package marketing

import (
	"context"
	"math"
	"net/url"
	"strings"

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

// review: lead xét bản nộp mới nhất, báo n cho người của việc (n.text chưa có tên việc: thay %s); lý do trả lại hiện cả ở khung
// trao đổi. Việc không còn Chờ duyệt hoặc đã có bản mới hơn bản lead đang thấy -> 409, không ghi gì.
// -> chi tiết việc + missed (tên gọi trượt trong lý do, xem mentions).
func (s *Service) review(ctx context.Context, a *actor.Actor, rawID string, body, result *omap.Map, next string, n notice) (*omap.Map, error) {
	last, ok := body.Val("lastVersion").(float64)
	if !ok || last < 1 || last != math.Trunc(last) {
		return nil, apperr.BadRequest("Thiếu số bản đang xem (lastVersion)")
	}
	missed := []any{}
	out, err := s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		subs, err := s.repo.Submissions(ctx, id)
		if err != nil {
			return err
		}
		if jsval.Str(task.Val("trang_thai")) != "review" || float64(len(subs)) != last {
			return errStale
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		at := s.nowISO()
		result.Set("nguoi_duyet", actorID(a)).Set("ten_nguoi_duyet", name).Set("ngay_duyet", at)
		if err := s.repo.ReviewSubmission(ctx, subs[len(subs)-1].Val("id"), result); err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("trang_thai", next, "cap_nhat", at)); err != nil {
			return err
		}
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		n.task, n.to = task.Val("id"), personIDs(people, "")
		n.text = strings.Replace(n.text, "%s", quoted(task.Val("tieu_de")), 1)
		s.notify(ctx, a, n)
		reason, line := jsval.Str(result.Val("ly_do_tra")), "duyệt bản v"+jsval.Str(last)+", "+jsval.Str(result.Val("sao"))+" sao"
		if reason != "" {
			line = "trả lại bản v" + jsval.Str(last) + ": " + reason
		}
		if err := s.record(ctx, a, name, task.Val("id"), line); err != nil {
			return err
		}
		if reason != "" {
			missed, err = s.addComment(ctx, a, task, people, norm.NFC.String(reason), n.to)
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out.Set("missed", missed), nil
}

// ApproveTask: lead duyệt, chấm 1-5 sao -> việc sang Đã duyệt.
func (s *Service) ApproveTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowLead(ctx, a, "Chỉ lead Marketing được duyệt việc"); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	stars, ok := body.Val("stars").(float64)
	if !ok || stars < 1 || stars > 5 || stars != math.Trunc(stars) {
		return nil, apperr.BadRequest("Chấm từ 1 đến 5 sao")
	}
	return s.review(ctx, a, rawID, body, omap.Of("ket_qua", "approved", "sao", stars), "approved",
		notice{kind: kindApprove, title: "Việc đã được duyệt", text: "duyệt %s " + jsval.Str(stars) + " sao"})
}

// ReturnTask: lead trả lại kèm lý do -> việc sang Cần sửa, người của việc nộp tiếp được bản mới.
func (s *Service) ReturnTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowLead(ctx, a, "Chỉ lead Marketing được trả lại việc"); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	reason, ok := text(body, "reason")
	if !ok || reason == "" {
		return nil, apperr.BadRequest("Cần ghi lý do trả lại")
	}
	if runeLen(reason) > maxReason {
		return nil, apperr.BadRequest("Lý do tối đa 1000 ký tự")
	}
	return s.review(ctx, a, rawID, body, omap.Of("ket_qua", "returned", "sao", nil, "ly_do_tra", reason), "fix",
		notice{kind: kindReturn, title: "Việc cần sửa", text: "trả lại %s: " + clip(reason)})
}

// PostTask: lead hoặc người của việc dán link bài -> việc Đã duyệt sang Đã đăng. Việc ở trạng thái khác -> 409.
func (s *Service) PostTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	link, ok := text(body, "url")
	if ok && link == "" {
		return nil, apperr.BadRequest("Cần link bài đã đăng")
	}
	if _, err := url.Parse(link); !ok || err != nil || runeLen(link) > maxURL || !reLink.MatchString(link) {
		return nil, apperr.BadRequest(msgBadLink)
	}
	lead, err := s.isLead(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if !lead {
			people, err := s.repo.People(ctx, []any{task.Val("id")})
			if err != nil {
				return err
			}
			if !isMember(people, jsval.Str(a.UID)) {
				return apperr.Forbidden("Chỉ lead hoặc người được giao việc này mới đánh dấu Đã đăng được")
			}
		}
		if jsval.Str(task.Val("trang_thai")) != "approved" {
			return errStale
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		at := s.nowISO()
		if err := s.repo.UpdateTask(ctx, id, omap.Of("trang_thai", "posted", "link_bai", link, "nguoi_dang", actorID(a),
			"ten_nguoi_dang", name, "dang_luc", at, "cap_nhat", at)); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "đánh dấu Đã đăng: "+link)
	})
}
