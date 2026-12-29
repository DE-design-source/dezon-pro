package marketing

import (
	"context"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	errNotMine = apperr.Forbidden("Chỉ người được giao việc này mới thao tác được")

	errNoTask = apperr.NotFound("Không tìm thấy việc")
	errStale  = apperr.E(409, "Việc vừa được người khác thay đổi, xem lại rồi thử lại")
)

// workable: trạng thái còn bấm giờ, nộp duyệt được.
func workable(status any) bool {
	switch jsval.Str(status) {
	case "todo", "doing", "fix":
		return true
	}
	return false
}

// submittable: nộp bản mới được khi việc đang làm, hoặc đang Chờ duyệt mà chưa có bản nộp nào (kéo thẻ / bấm bước sang Chờ duyệt,
// việc nhập từ Lark): nộp bản đầu để Head có sản phẩm mà duyệt, việc vẫn ở Chờ duyệt.
func submittable(status any, subs int) bool {
	return workable(status) || (jsval.Str(status) == "review" && subs == 0)
}

// isMember: uid (tài khoản, hoặc "s:<mã nhân sự>" của người không có tài khoản) là người làm hoặc người viết content của việc.
func isMember(people []*omap.Map, uid string) bool {
	for _, p := range people {
		if uid != "" && strings.EqualFold(memberRef(p), uid) {
			return true
		}
	}
	return false
}

// taskID: mã việc trên đường dẫn; sai dạng coi như không có.
func taskID(ctx context.Context, raw string) (float64, error) {
	if !scoped(ctx) || !reID.MatchString(raw) {
		return 0, errNoTask
	}
	id, _ := strconv.ParseFloat(raw, 64)
	return id, nil
}

// GetTask: object việc như ListTasks + sessions (lượt bấm giờ, cũ trước), submissions (bản nộp, v1 trước, kèm review = kết quả duyệt),
// canWork (a bấm giờ / nộp được), canSubmit (a nộp được, kể cả nộp thay người không có tài khoản), post (link bài đã đăng, null = chưa đăng), comments (trao đổi, cũ trước),
// history (lịch sử, mới trước).
func (s *Service) GetTask(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	id, err := taskID(ctx, rawID)
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, a, id)
}

func (s *Service) detail(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	row, err := s.repo.GetTask(ctx, id, false)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errNoTask
	}
	people, err := s.repo.People(ctx, []any{row.Val("id")})
	if err != nil {
		return nil, err
	}
	sess, err := s.repo.Sessions(ctx, id)
	if err != nil {
		return nil, err
	}
	subs, err := s.repo.Submissions(ctx, id)
	if err != nil {
		return nil, err
	}
	cms, err := s.repo.Comments(ctx, id, maxComments)
	if err != nil {
		return nil, err
	}
	costs, err := s.repo.Costs(ctx, id)
	if err != nil {
		return nil, err
	}
	evs, err := s.repo.Events(ctx, id, maxEvents)
	if err != nil {
		return nil, err
	}
	us, err := s.repo.Users(ctx, false)
	if err != nil {
		return nil, err
	}
	users := byID(us)
	sessions := make([]any, len(sess))
	for i, x := range sess {
		var end any
		if v := jsval.Str(x.Val("ket_thuc")); v != "" {
			end = v
		}
		sessions[i] = omap.Of("user", personOut(x.Val("tai_khoan_id"), x.Val("ten"), users), "startedAt", jsval.Str(x.Val("bat_dau")), "endedAt", end)
	}
	submissions := make([]any, len(subs))
	for i, x := range subs {
		items := []any{}
		for _, v := range jsval.AsArray(x.Val("tep")) { // jsonb không giữ thứ tự khoá: dựng lại
			m := jsval.AsMap(v)
			items = append(items, omap.Of("kind", m.Val("kind"), "name", m.Val("name"), "url", m.Val("url"), "size", m.Val("size")))
		}
		submissions[i] = omap.Of("version", x.Val("ban"), "caption", jsval.Str(x.Val("noi_dung")), "note", jsval.Str(x.Val("ghi_chu")),
			"items", items, "by", personOut(x.Val("nguoi_nop"), x.Val("ten_nguoi_nop"), users), "at", jsval.Str(x.Val("ngay_nop")),
			"review", reviewOut(x, users))
	}
	var post any
	if jsval.Str(row.Val("dang_luc")) != "" { // việc nhập từ Lark đã đăng mà không có link: url rỗng
		post = omap.Of("url", jsval.Str(row.Val("link_bai")), "by", personOut(row.Val("nguoi_dang"), row.Val("ten_nguoi_dang"), users), "at", jsval.Str(row.Val("dang_luc")))
	}
	able := workable(row.Val("trang_thai"))
	member := isMember(people, jsval.Str(a.UID))
	submit := false
	if submittable(row.Val("trang_thai"), len(subs)) {
		if submit, err = s.maySubmit(ctx, a, people); err != nil {
			return nil, err
		}
	}
	owner, err := s.ownsCosts(ctx, a, row)
	if err != nil {
		return nil, err
	}
	out := taskOut(row, people, users)
	if err := s.withShootOptions(ctx, out); err != nil {
		return nil, err
	}
	return out.Set("sessions", sessions).Set("submissions", submissions).
		Set("canWork", able && member).Set("post", post).
		Set("comments", commentsOut(cms, users)).Set("history", historyOut(evs, users)).Set("canSubmit", submit).
		Set("costs", costsOut(a, costs, users, owner)).Set("canAddCost", owner || member), nil
}

// addWork: thêm khoá work vào từng việc của danh sách: {doneMs, openAt, myMs, myLastAt} - doneMs, myMs = tổng các lượt đã đóng của mọi
// người / của a; openAt = giờ bắt đầu các lượt đang chạy; myLastAt = lần dừng gần nhất của a (null = chưa có). tasks cùng thứ tự với rows.
func (s *Service) addWork(ctx context.Context, a *actor.Actor, rows []*omap.Map, tasks []any) error {
	ids := make([]any, len(rows))
	for i, r := range rows {
		ids[i] = r.Val("id")
	}
	list, err := s.repo.SessionsOf(ctx, ids)
	if err != nil {
		return err
	}
	of := map[string][]*omap.Map{}
	for _, x := range list {
		k := jsval.Str(x.Val("cong_viec_id"))
		of[k] = append(of[k], x)
	}
	uid := jsval.Str(a.UID)
	for i, r := range rows {
		var done, mine int64
		var last time.Time
		openAt := []any{}
		for _, x := range of[jsval.Str(r.Val("id"))] {
			from, err := time.Parse(time.RFC3339Nano, jsval.Str(x.Val("bat_dau")))
			if err != nil {
				return err
			}
			end := jsval.Str(x.Val("ket_thuc"))
			if end == "" {
				openAt = append(openAt, jsval.ToISOString(from))
				continue
			}
			to, err := time.Parse(time.RFC3339Nano, end)
			if err != nil {
				return err
			}
			ms := max(0, to.Sub(from).Milliseconds())
			done += ms
			if uid != "" && strings.EqualFold(jsval.Str(x.Val("tai_khoan_id")), uid) {
				mine += ms
				if to.After(last) {
					last = to
				}
			}
		}
		var lastAt any
		if !last.IsZero() {
			lastAt = jsval.ToISOString(last)
		}
		jsval.AsMap(tasks[i]).Set("work", omap.Of("doneMs", float64(done), "openAt", openAt, "myMs", float64(mine), "myLastAt", lastAt))
	}
	return nil
}

// work: như locked, thêm kiểm a xem được tab và là người của việc.
func (s *Service) work(ctx context.Context, a *actor.Actor, rawID string, fn func(ctx context.Context, id float64, uid string, task *omap.Map) error) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		uid := jsval.Str(a.UID)
		if !isMember(people, uid) {
			return errNotMine
		}
		return fn(ctx, id, uid, task)
	})
}

// locked: chạy fn trong 1 transaction đã khoá dòng việc -> chi tiết việc sau khi ghi. Nơi gọi tự kiểm quyền.
func (s *Service) locked(ctx context.Context, a *actor.Actor, rawID string, fn func(ctx context.Context, id float64, task *omap.Map) error) (*omap.Map, error) {
	id, err := taskID(ctx, rawID)
	if err != nil {
		return nil, err
	}
	err = s.tx(ctx, func(ctx context.Context) error {
		task, err := s.repo.GetTask(ctx, id, true)
		if err != nil {
			return err
		}
		if task == nil {
			return errNoTask
		}
		return fn(ctx, id, task)
	})
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, a, id)
}

func (s *Service) nowISO() string { return jsval.ToISOString(s.now()) }

// myName: tên hiện của người đang thao tác, lưu kèm lượt giờ / bản nộp.
func (s *Service) myName(ctx context.Context, a *actor.Actor) (string, error) {
	us, err := s.repo.Users(ctx, true)
	if err != nil {
		return "", err
	}
	return actorName(a, byID(us)), nil
}

// StartTask: bắt đầu / tiếp tục bấm giờ, việc sang Đang làm. Lượt a đang chạy ở việc khác tự đóng; đang chạy đúng việc này thì giữ nguyên.
func (s *Service) StartTask(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	return s.work(ctx, a, rawID, func(ctx context.Context, id float64, uid string, task *omap.Map) error {
		if !workable(task.Val("trang_thai")) {
			return errStale
		}
		run, err := s.repo.RunningOf(ctx, uid)
		if err != nil {
			return err
		}
		if run != nil && jsval.Str(run.Val("cong_viec_id")) == jsval.Str(task.Val("id")) {
			return nil
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		sess, err := s.repo.Sessions(ctx, id)
		if err != nil {
			return err
		}
		// lấy giờ sau khi đã khoá: giờ kết thúc không thể trước giờ bắt đầu của lượt vừa mở ở nơi khác
		at := s.nowISO()
		if run != nil {
			if err := s.repo.EndRunningOf(ctx, uid, at); err != nil {
				return err
			}
		}
		if err := s.repo.InsertSession(ctx, omap.Of("cong_viec_id", task.Val("id"), "tai_khoan_id", uid, "ten", name, "bat_dau", at)); err != nil {
			return err
		}
		// lịch sử: chỉ lần đầu của người này hoặc khi việc chuyển sang Đang làm, bấm tiếp tục thì không
		if jsval.Str(task.Val("trang_thai")) == "doing" {
			if isMember(sess, uid) {
				return nil
			}
			return s.record(ctx, a, name, task.Val("id"), "bắt đầu làm")
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("trang_thai", "doing", "cap_nhat", at)); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "bắt đầu làm")
	})
}

// PauseTask: đóng lượt giờ đang chạy của a ở việc này; không có lượt nào thì không đổi gì.
func (s *Service) PauseTask(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	return s.work(ctx, a, rawID, func(ctx context.Context, id float64, uid string, _ *omap.Map) error {
		if err := s.repo.LockRunningIn(ctx, id); err != nil {
			return err
		}
		return s.repo.EndRunningIn(ctx, id, uid, s.nowISO())
	})
}
