package marketing

import (
	"context"
	"math"
	"net/url"
	"strings"

	"qspro-backend/internal/platform/storage"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	msgBadFile = "File không hợp lệ"
	msgBadLink = "Link không hợp lệ"
)

// submitInput: 1 bản nộp đã kiểm. last = số bản đã nộp mà người gửi đang thấy.
type submitInput struct {
	last          float64
	caption, note string
	items         []any
}

func parseSubmit(b *omap.Map) (*submitInput, error) {
	if b == nil {
		b = omap.New()
	}
	last, ok := b.Val("lastVersion").(float64)
	if !ok || last < 0 || last != math.Trunc(last) {
		return nil, apperr.BadRequest("Thiếu số bản đã nộp (lastVersion)")
	}
	in := &submitInput{last: last}
	var err error
	if in.items, err = submitItems(b.Val("items")); err != nil {
		return nil, err
	}
	if in.caption, ok = text(b, "caption"); !ok {
		return nil, apperr.BadRequest("Caption không hợp lệ")
	}
	if runeLen(in.caption) > maxCaption {
		return nil, apperr.BadRequest("Caption tối đa 10000 ký tự")
	}
	if in.note, ok = text(b, "note"); !ok {
		return nil, apperr.BadRequest("Ghi chú không hợp lệ")
	}
	if runeLen(in.note) > maxNote {
		return nil, apperr.BadRequest("Ghi chú tối đa 1000 ký tự")
	}
	if len(in.items) == 0 && in.caption == "" {
		return nil, apperr.BadRequest("Cần ít nhất 1 file, link hoặc caption")
	}
	return in, nil
}

// submitItems: mảng [{kind: "file" | "link", name, url, size}]. file: url phải nằm trong kho của máy chủ (/files/..., như /upload/file
// trả về); link: http(s), tên trống thì lấy tên miền.
func submitItems(v any) ([]any, error) {
	out := []any{}
	if jsval.IsNullish(v) {
		return out, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest(msgBadFile)
	}
	if len(arr) > maxItems {
		return nil, apperr.BadRequest("Mỗi bản tối đa 20 file, link")
	}
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			return nil, apperr.BadRequest(msgBadFile)
		}
		kind, _ := text(m, "kind")
		name, okN := text(m, "name")
		u, okU := text(m, "url")
		bad := !okN || !okU || runeLen(name) > maxItemName || runeLen(u) > maxURL
		var size any
		switch kind {
		case "link":
			p, err := url.Parse(u)
			if bad || err != nil || !reLink.MatchString(u) {
				return nil, apperr.BadRequest(msgBadLink)
			}
			if name == "" {
				name = p.Hostname()
			}
		case "file":
			if _, ok := storage.PathOf(u); bad || !ok || name == "" || strings.Contains(u, "..") {
				return nil, apperr.BadRequest(msgBadFile)
			}
			if sv := m.Val("size"); !jsval.IsNullish(sv) {
				n, ok := sv.(float64)
				if !ok || n < 0 || math.IsInf(n, 0) || math.IsNaN(n) {
					return nil, apperr.BadRequest(msgBadFile)
				}
				size = n
			}
		default:
			return nil, apperr.BadRequest(msgBadFile)
		}
		out = append(out, omap.Of("kind", kind, "name", name, "url", u, "size", size))
	}
	return out, nil
}

// maySubmit: người của việc; Head với mọi việc; người giao việc được (ô Tạo) chỉ khi việc có người làm không có tài khoản.
func (s *Service) maySubmit(ctx context.Context, a *actor.Actor, people []*omap.Map) (bool, error) {
	if isMember(people, jsval.Str(a.UID)) {
		return true, nil
	}
	if hasGuestDoer(people) {
		return s.canManage(ctx, a)
	}
	return s.isHead(ctx, a)
}

// SubmitTask: nộp 1 bản sản phẩm -> việc sang Chờ duyệt, mọi lượt giờ đang chạy của việc đóng lại. Việc không còn nộp được hoặc đã có
// bản mới hơn bản người gửi đang thấy -> 409, không ghi gì. Ai nộp được: maySubmit; bản nộp ghi tên người gửi.
func (s *Service) SubmitTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	in, err := parseSubmit(body)
	if err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		if isShoot(task) {
			return errShootNoReview
		}
		if ok, err := s.maySubmit(ctx, a, people); err != nil {
			return err
		} else if !ok {
			return errNotMine
		}
		subs, err := s.repo.Submissions(ctx, id)
		if err != nil {
			return err
		}
		if !workable(task.Val("trang_thai")) || float64(len(subs)) != in.last {
			return errStale
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if err := s.repo.LockRunningIn(ctx, id); err != nil {
			return err
		}
		at := s.nowISO()
		if err := s.repo.EndRunningIn(ctx, id, "", at); err != nil {
			return err
		}
		if err := s.repo.InsertSubmission(ctx, omap.Of("cong_viec_id", task.Val("id"), "ban", in.last+1, "noi_dung", in.caption,
			"ghi_chu", in.note, "tep", in.items, "nguoi_nop", actorID(a), "ten_nguoi_nop", name, "ngay_nop", at)); err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("trang_thai", "review", "cap_nhat", at)); err != nil {
			return err
		}
		s.notify(ctx, a, notice{kind: kindSubmit, title: "Việc chờ duyệt", task: task.Val("id"), heads: true,
			text: "gửi duyệt " + quoted(task.Val("tieu_de")) + " (bản v" + jsval.Str(in.last+1) + ")"})
		return s.record(ctx, a, name, task.Val("id"), "gửi duyệt bản v"+jsval.Str(in.last+1))
	})
}
