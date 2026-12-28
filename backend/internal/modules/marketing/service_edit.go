package marketing

import (
	"context"
	"slices"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const msgNoSeen = "Thiếu thời điểm của bản đang xem (updatedAt)"

// EditTask: Head sửa thông tin việc, ở mọi trạng thái. body = khoá muốn đổi (như CreateTask, thiếu khoá
// = giữ nguyên) + updatedAt của bản đang thấy; việc đã đổi sau đó -> 409, không ghi gì. -> chi tiết việc.
func (s *Service) EditTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được sửa thông tin việc"); err != nil {
		return nil, err
	}
	id, err := taskID(ctx, rawID)
	if err != nil {
		return nil, err
	}
	seen := ""
	if body != nil {
		seen, _ = text(body, "updatedAt")
	}
	if seen == "" {
		return nil, apperr.BadRequest(msgNoSeen)
	}
	l, err := s.lists(ctx)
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
		if jsval.Str(task.Val("cap_nhat")) != seen {
			return errStale
		}
		row, err := parseFields(merged(task, body), l)
		if err != nil {
			return err
		}
		if err := s.checkEquipment(ctx, row); err != nil {
			return err
		}
		if err := shootTypeChange(task, row); err != nil {
			return err
		}
		lines := fieldChanges(task, row, l) // trước UpdateTask: task là bản cũ
		before, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		people, err := s.withTeamWriter(ctx, l, jsval.Str(task.Val("trang")), jsval.Str(row.Val("trang")), body)
		if err != nil {
			return err
		}
		added, err := s.editPeople(ctx, id, task.Val("id"), people)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, row.Set("cap_nhat", s.nowISO())); err != nil {
			return err
		}
		if len(added) > 0 {
			s.notify(ctx, a, assigned(task.Val("id"), row, added))
		}
		after, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), append(lines, peopleChanges(before, after)...)...)
	})
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, a, id)
}

// withTeamWriter: đổi sang page của team khác mà không chọn người viết content -> thêm khoá contentBy theo team mới ("" = bỏ trống).
func (s *Service) withTeamWriter(ctx context.Context, l *lists, from, to string, body *omap.Map) (*omap.Map, error) {
	if body.Has("contentBy") || teamOf(l, from) == teamOf(l, to) {
		return body, nil
	}
	us, err := s.repo.Users(ctx, true)
	if err != nil {
		return nil, err
	}
	uid, err := s.writerFor(ctx, teamOf(l, to), byID(us))
	if err != nil {
		return nil, err
	}
	return body.Clone().Set("contentBy", uid), nil
}

// merged: các trường của việc đang lưu, ghi đè bằng khoá có trong body. Bỏ ngày đăng thì giờ đăng bỏ theo.
func merged(task, body *omap.Map) *omap.Map {
	m := omap.Of("title", task.Val("tieu_de"), "page", task.Val("trang"), "type", task.Val("loai"), "deadline", task.Val("han"),
		"publishDate", task.Val("ngay_dang"), "publishTime", task.Val("gio_dang"), "description", task.Val("mo_ta"),
		"shootTime", task.Val("gio_quay"), "shootPlace", task.Val("dia_diem_quay"), "shootEquipment", task.Val("thiet_bi_quay"))
	for _, k := range m.Keys() {
		if body.Has(k) {
			m.Set(k, body.Val(k))
		}
	}
	if d, ok := text(m, "publishDate"); ok && d == "" && !body.Has("publishTime") {
		m.Set("publishTime", "")
	}
	return m
}

// editPeople: đổi người làm / người viết content khi body có khoá tương ứng. Người đang có trong việc thì giữ được dù đã khoá hay đổi phòng;
// người mới phải giao được. Người không có tài khoản: "s:<mã nhân sự>". Dòng của tài khoản đã xoá (không còn mã) giữ nguyên ở người làm. Ai rời hẳn việc thì đồng hồ ở việc này dừng.
// -> mã người trước đó chưa có trong việc.
func (s *Service) editPeople(ctx context.Context, id float64, rowID any, body *omap.Map) ([]string, error) {
	want := map[string][]string{}
	if body.Has("assignees") {
		ids, err := assigneeIDs(body.Val("assignees"))
		if err != nil {
			return nil, err
		}
		want[roleDoer] = ids
	}
	if body.Has("contentBy") {
		c, err := contentID(body)
		if err != nil {
			return nil, err
		}
		want[roleContent] = []string{}
		if c != "" {
			want[roleContent] = []string{c}
		}
	}
	if len(want) == 0 {
		return nil, nil
	}
	people, err := s.repo.People(ctx, []any{rowID})
	if err != nil {
		return nil, err
	}
	us, err := s.repo.Users(ctx, true)
	if err != nil {
		return nil, err
	}
	users := byID(us)
	staff, err := s.staffFor(ctx, slices.DeleteFunc(slices.Clone(want[roleDoer]), func(id string) bool { return isMember(people, id) }))
	if err != nil {
		return nil, err
	}
	var gone []any
	left := map[string]bool{}  // tài khoản có dòng bị bỏ
	stays := map[string]bool{} // tài khoản còn trong việc
	have := map[string]bool{}
	for _, p := range people {
		uid, role := memberRef(p), jsval.Str(p.Val("vai_tro"))
		ids, change := want[role]
		if !change || slices.Contains(ids, uid) || (uid == "" && role == roleDoer) {
			have[role+uid], stays[uid] = true, true
			continue
		}
		gone = append(gone, p.Val("id"))
		left[uid] = true
	}
	var add []*omap.Map
	var added []string
	for _, r := range []struct{ role, msg string }{{roleDoer, msgBadAssignee}, {roleContent, msgBadContent}} {
		for _, uid := range want[r.role] {
			stays[uid] = true
			if have[r.role+uid] {
				continue
			}
			p := s.newMember(users, staff, uid, r.role)
			if p == nil {
				return nil, apperr.BadRequest(r.msg)
			}
			if !isMember(people, uid) {
				added = append(added, uid)
			}
			add = append(add, p.Set("cong_viec_id", rowID))
		}
	}
	if len(gone) > 0 {
		if err := s.repo.RemovePeople(ctx, gone); err != nil {
			return nil, err
		}
	}
	if len(add) > 0 {
		if err := s.repo.InsertPeople(ctx, add); err != nil {
			return nil, err
		}
	}
	if len(left) == 0 {
		return added, nil
	}
	if err := s.repo.LockRunningIn(ctx, id); err != nil {
		return nil, err
	}
	at := s.nowISO()
	for uid := range left {
		if uid != "" && !reGuest.MatchString(uid) && !stays[uid] {
			if err := s.repo.EndRunningIn(ctx, id, uid, at); err != nil {
				return nil, err
			}
		}
	}
	return added, nil
}
