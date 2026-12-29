package marketing

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// statusNames: tên trạng thái hiện cho người dùng (khớp ST ở giao diện).
var statusNames = map[string]string{"todo": "Cần làm", "doing": "Đang làm", "review": "Chờ duyệt", "fix": "Cần sửa", "approved": "Đã duyệt", "posted": "Đã đăng"}

var errOnlyHead = apperr.Forbidden("Chỉ tài khoản quản trị được duyệt, trả lại hoặc đổi trạng thái việc đã duyệt. Nhân viên chuyển được tới Chờ duyệt")

// leavePosted: phần cần xoá khi việc rời Đã đăng (link chỉ có ở việc Đã đăng); việc khác thì trống.
func leavePosted(task *omap.Map) *omap.Map {
	if jsval.Str(task.Val("trang_thai")) != "posted" {
		return omap.New()
	}
	return omap.Of("link_bai", "", "nguoi_dang", nil, "ten_nguoi_dang", "", "dang_luc", nil)
}

// staffStatus: trạng thái nhân viên được chuyển qua lại; Cần sửa, Đã duyệt, Đã đăng là kết quả duyệt của Head.
func staffStatus(st string) bool { return st == "todo" || st == "doing" || st == "review" }

// SetTaskStatus: Head chuyển việc sang trạng thái bất kỳ, tới hay lùi. Người của việc và người có ô Tạo chỉ chuyển được tới Chờ duyệt
// (từ Cần làm, Đang làm, Chờ duyệt, Cần sửa), việc đã duyệt / đã đăng thì không đụng được. Bản nộp, trao đổi, giờ làm giữ nguyên; sang trạng thái khác Đang làm
// thì mọi đồng hồ của việc dừng. body = {status, updatedAt} + stars (sang Đã duyệt: bắt buộc khi có bản nộp, chưa có thì không chấm),
// reason (sang Cần sửa), url (sang Đã đăng). Việc đã đổi sau bản đang thấy -> 409; đang đúng trạng thái đó thì không đổi gì.
// -> chi tiết việc + missed (tên gọi trượt trong lý do).
func (s *Service) SetTaskStatus(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.isHead(ctx, a)
	if err != nil {
		return nil, err
	}
	manage, err := s.canManage(ctx, a)
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	next, _ := text(body, "status")
	if statusNames[next] == "" {
		return nil, apperr.BadRequest("Trạng thái không hợp lệ")
	}
	if !head && !staffStatus(next) {
		return nil, errOnlyHead
	}
	seen, _ := text(body, "updatedAt")
	if seen == "" {
		return nil, apperr.BadRequest(msgNoSeen)
	}
	var link string
	v := verdict{decision: "approved"}
	switch {
	case next == "fix":
		v.decision = "returned"
		v.reason, err = parseReason(body)
	case next == "posted":
		link, err = parsePostURL(body)
	case next == "approved" && !jsval.IsNullish(body.Val("stars")):
		v.stars, err = parseStars(body)
	}
	if err != nil {
		return nil, err
	}
	missed := []any{}
	out, err := s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		was := jsval.Str(task.Val("trang_thai"))
		if !head {
			people, err := s.repo.People(ctx, []any{task.Val("id")})
			if err != nil {
				return err
			}
			if !manage && !isMember(people, jsval.Str(a.UID)) {
				return errNotMine
			}
		}
		if jsval.Str(task.Val("cap_nhat")) != seen {
			return errStale
		}
		if !head && !staffStatus(was) && was != "fix" {
			return errOnlyHead
		}
		names := statusNames
		if isShoot(task) {
			own, err := s.shootMove(ctx, id, was, next)
			if err != nil {
				return err
			}
			if own {
				name, err := s.myName(ctx, a)
				if err != nil {
					return err
				}
				return s.moveShoot(ctx, a, id, task, next, name)
			}
			names = shootStatus
		}
		if was == next {
			return nil
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if next != "doing" {
			if err := s.repo.LockRunningIn(ctx, id); err != nil {
				return err
			}
			if err := s.repo.EndRunningIn(ctx, id, "", s.nowISO()); err != nil {
				return err
			}
		}
		line := "đổi trạng thái từ " + names[was] + " thành " + names[next]
		if link := jsval.Str(task.Val("link_bai")); was == "posted" && link != "" {
			line += ", gỡ link bài " + link
		}
		switch next {
		case "fix", "approved":
			subs, err := s.repo.Submissions(ctx, id)
			if err != nil {
				return err
			}
			if next == "fix" {
				line += ": " + v.reason
			} else if len(subs) == 0 && v.stars > 0 {
				return apperr.BadRequest("Việc chưa có sản phẩm gửi duyệt nên không chấm sao")
			} else if len(subs) > 0 {
				if v.stars == 0 {
					return apperr.BadRequest("Chấm từ 1 đến 5 sao")
				}
				line += ", bản v" + jsval.Str(subs[len(subs)-1].Val("ban")) + " " + jsval.Str(v.stars) + " sao"
			}
			missed, err = s.applyVerdict(ctx, a, id, task, subs, v, name, line)
			return err
		case "posted":
			subs, err := s.repo.Submissions(ctx, id)
			if err != nil {
				return err
			}
			at := s.nowISO()
			if err := s.repo.UpdateTask(ctx, id, postCols(a, name, link, at).Set("hoan_thanh_luc", completedAt(task, subs, at))); err != nil {
				return err
			}
			line += ": " + link
		default:
			if err := s.repo.UpdateTask(ctx, id, leavePosted(task).Set("trang_thai", next).Set("hoan_thanh_luc", nil).Set("cap_nhat", s.nowISO())); err != nil {
				return err
			}
			if next == "review" {
				s.notify(ctx, a, notice{kind: kindSubmit, title: "Việc chờ duyệt", task: task.Val("id"), heads: true,
					text: "chuyển " + quoted(task.Val("tieu_de")) + " sang Chờ duyệt"})
			}
		}
		return s.record(ctx, a, name, task.Val("id"), line)
	})
	if err != nil {
		return nil, err
	}
	return out.Set("missed", missed), nil
}
