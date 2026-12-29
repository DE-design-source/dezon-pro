package marketing

import (
	"context"
	"math"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Loại việc Buổi quay (migration 0125): giờ quay, địa điểm, thiết bị mang theo; đi qua Cần làm -> Đang làm -> Đã quay xong (approved),
// hủy được (cancel, có lý do) và khôi phục. Nộp video được như việc khác: sang Chờ duyệt, Head duyệt (-> Đã quay xong) hoặc trả lại (Cần sửa).
// Không có lịch đăng, không đăng bài; Đã quay xong tính vào hiệu suất như việc hoàn thành.

const (
	typeShoot     = "quay"
	statusCancel  = "cancel"
	kindShootNote = "mk_shoot"

	maxShootPlace = 300
	maxShootItems = 50
	defaultShoot  = "09:00"
)

func isShoot(task *omap.Map) bool { return jsval.Str(task.Val("loai")) == typeShoot }

// shootFields: giờ, địa điểm, thiết bị của buổi quay trong body (khoá shootTime, shootPlace, shootEquipment) -> cột để ghi.
// Loại khác Buổi quay: xoá hết, ngày giờ đăng bỏ trống khi là buổi quay.
func shootFields(b *omap.Map, ty string) (*omap.Map, error) {
	if ty != typeShoot {
		return omap.Of("gio_quay", "", "dia_diem_quay", "", "thiet_bi_quay", []any{}), nil
	}
	tm, ok := text(b, "shootTime")
	if !ok || (tm != "" && !reHHMM.MatchString(tm)) {
		return nil, apperr.BadRequest("Giờ quay không hợp lệ")
	}
	if tm == "" {
		tm = defaultShoot
	}
	place, ok := text(b, "shootPlace")
	if !ok || runeLen(place) > maxShootPlace {
		return nil, apperr.BadRequest("Địa điểm quay tối đa 300 ký tự")
	}
	ids, err := equipmentIDs(b.Val("shootEquipment"))
	if err != nil {
		return nil, err
	}
	return omap.Of("gio_quay", tm, "dia_diem_quay", place, "thiet_bi_quay", ids,
		"ngay_dang", nil, "gio_dang", ""), nil
}

// equipmentIDs: mảng mã thiết bị (số nguyên dương), bỏ trùng, giữ thứ tự; thiếu / null = không mang gì.
func equipmentIDs(v any) ([]any, error) {
	bad := apperr.BadRequest("Thiết bị mang theo không hợp lệ")
	arr, ok := v.([]any)
	if !ok && !jsval.IsNullish(v) {
		return nil, bad
	}
	out := []any{}
	seen := map[float64]bool{}
	for _, x := range arr {
		n, ok := x.(float64)
		if !ok || n < 1 || n != math.Trunc(n) || n > 1e15 {
			return nil, bad
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	if len(out) > maxShootItems {
		return nil, apperr.BadRequest("Mỗi buổi quay mang tối đa 50 thiết bị")
	}
	return out, nil
}

// checkEquipment: mọi mã trong row (thiet_bi_quay) là thiết bị của công ty, chưa xoá, đánh dấu dùng khi quay ở một tháng nào đó.
func (s *Service) checkEquipment(ctx context.Context, row *omap.Map) error {
	ids := jsval.AsArray(row.Val("thiet_bi_quay"))
	if len(ids) == 0 {
		return nil
	}
	have, err := s.shootDevices(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, ok := have[jsval.ToNumber(id)]; !ok {
			return apperr.BadRequest("Thiết bị mang theo không có trong danh sách thiết bị quay")
		}
	}
	return nil
}

// shootDevices: mã thiết bị -> {tên, số lượng, đang dùng khi quay ở tháng gần nhất có thông tin} của công ty, thiết bị đã xoá không có.
func (s *Service) shootDevices(ctx context.Context) (map[float64]*omap.Map, error) {
	items, err := s.repo.Items(ctx)
	if err != nil {
		return nil, err
	}
	versions, err := s.repo.ItemVersions(ctx)
	if err != nil {
		return nil, err
	}
	of := map[float64][]*omap.Map{}
	for _, v := range versions {
		id := jsval.ToNumber(v.Val("vat_dung_id"))
		of[id] = append(of[id], v)
	}
	out := map[float64]*omap.Map{}
	for _, x := range items {
		if jsval.Str(x.Val("loai")) != itemEquip || jsval.Str(x.Val("bo_tu_thang")) != "" {
			continue
		}
		id := jsval.ToNumber(x.Val("id"))
		var last *omap.Map
		for _, v := range of[id] {
			if last == nil || monthStr(v) >= monthStr(last) {
				last = v
			}
		}
		if last != nil && last.Val("dung_quay") == true {
			out[id] = omap.Of("id", x.Val("id"), "name", jsval.Str(last.Val("ten")), "qty", jsval.ToNumber(last.Val("so_luong")))
		}
	}
	return out, nil
}

// shootOut: khối shoot của việc: {time, place, equipment: [mã], options: [{id, name, qty}]} (options chỉ khi có chi tiết).
func shootOut(r *omap.Map) *omap.Map {
	ids := []any{}
	for _, v := range jsval.AsArray(r.Val("thiet_bi_quay")) {
		ids = append(ids, jsval.ToNumber(v))
	}
	return omap.Of("time", jsval.Str(r.Val("gio_quay")), "place", jsval.Str(r.Val("dia_diem_quay")), "equipment", ids)
}

// withShootOptions: thêm options (thiết bị chọn được) vào khối shoot của chi tiết việc; thiết bị đã chọn mà bị xoá vẫn hiện để bỏ chọn được.
func (s *Service) withShootOptions(ctx context.Context, out *omap.Map) error {
	shoot, ok := out.Val("shoot").(*omap.Map)
	if !ok || shoot == nil {
		return nil
	}
	have, err := s.shootDevices(ctx)
	if err != nil {
		return err
	}
	ids := make([]float64, 0, len(have))
	for id := range have {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	options := make([]any, len(ids))
	for i, id := range ids {
		options[i] = have[id]
	}
	shoot.Set("options", options)
	return nil
}

func shootLine(r *omap.Map) string {
	line := jsval.Str(r.Val("gio_quay"))
	if p := jsval.Str(r.Val("dia_diem_quay")); p != "" {
		line += " · " + p
	}
	return line
}

// moveShoot: đổi trạng thái buổi quay theo Cần làm / Đang làm / Đã quay xong (approved); task đã khoá. Đã quay xong -> mọi đồng hồ dừng,
// ghi ngày hoàn thành, báo Head. Về Cần làm / Đang làm -> xoá ngày hoàn thành.
func (s *Service) moveShoot(ctx context.Context, a *actor.Actor, id float64, task *omap.Map, next, name string) error {
	was := jsval.Str(task.Val("trang_thai"))
	if was == statusCancel {
		return errShootCancelled
	}
	if next != "todo" && next != "doing" && next != "approved" {
		return apperr.BadRequest("Buổi quay chỉ có Cần làm, Đang làm, Đã quay xong")
	}
	if was == next {
		return nil
	}
	at := s.nowISO()
	if next != "doing" {
		if err := s.repo.LockRunningIn(ctx, id); err != nil {
			return err
		}
		if err := s.repo.EndRunningIn(ctx, id, "", at); err != nil {
			return err
		}
	}
	patch := omap.Of("trang_thai", next, "cap_nhat", at, "hoan_thanh_luc", nil)
	line := "đổi trạng thái từ " + shootStatus[was] + " thành " + shootStatus[next]
	if next == "approved" {
		patch.Set("hoan_thanh_luc", at)
		line = "bấm Đã quay xong"
		s.notify(ctx, a, notice{kind: kindShootNote, title: "Buổi quay đã xong", task: task.Val("id"), heads: true,
			text: "đã quay xong " + quoted(task.Val("tieu_de"))})
	}
	if err := s.repo.UpdateTask(ctx, id, patch); err != nil {
		return err
	}
	return s.record(ctx, a, name, task.Val("id"), line)
}

// shootMove: đổi trạng thái buổi quay đi đường riêng (moveShoot: Cần làm, Đang làm, Đã quay xong khi chưa có bản nộp) hay đường duyệt
// như việc khác (Chờ duyệt, Cần sửa, Đã quay xong khi có bản nộp: chấm sao bản mới nhất). Đã hủy, Đã đăng -> lỗi.
func (s *Service) shootMove(ctx context.Context, id float64, was, next string) (bool, error) {
	if was == statusCancel {
		return false, errShootCancelled
	}
	switch next {
	case "posted":
		return false, errShootNoPost
	case "approved":
		subs, err := s.repo.Submissions(ctx, id)
		return len(subs) == 0, err
	}
	return next == "todo" || next == "doing", nil
}

// shootStatus: tên trạng thái của buổi quay hiện cho người dùng.
var shootStatus = map[string]string{"todo": "Sắp quay", "doing": "Đang quay", "approved": "Đã quay xong", statusCancel: "Đã hủy",
	"review": "Chờ duyệt", "fix": "Cần sửa", "posted": "Đã đăng"}

var (
	errShootNoPost    = apperr.BadRequest("Buổi quay không có lịch đăng, không đăng bài")
	errShootCancelled = apperr.BadRequest("Buổi quay đã hủy, khôi phục lịch quay trước")
	errShootSent      = apperr.BadRequest("Buổi quay đã nộp video: nộp bản sửa hoặc chờ Head duyệt")
	errNotShoot       = apperr.BadRequest("Chỉ buổi quay mới có thao tác này")
	errNoReason       = apperr.BadRequest("Cần ghi lý do hủy")
)

// ShootDone: người của việc (hoặc Head) bấm Đã quay xong khi chưa nộp video; đã nộp (Chờ duyệt, Cần sửa) thì đi đường duyệt.
func (s *Service) ShootDone(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.isHead(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if !isShoot(task) {
			return errNotShoot
		}
		if err := s.mineOrHead(ctx, a, task, head); err != nil {
			return err
		}
		switch jsval.Str(task.Val("trang_thai")) {
		case "approved":
			return nil
		case "review", "fix":
			return errShootSent
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		return s.moveShoot(ctx, a, id, task, "approved", name)
	})
}

// mineOrHead: a là người của việc hoặc Head.
func (s *Service) mineOrHead(ctx context.Context, a *actor.Actor, task *omap.Map, head bool) error {
	if head {
		return nil
	}
	people, err := s.repo.People(ctx, []any{task.Val("id")})
	if err != nil {
		return err
	}
	if !isMember(people, jsval.Str(a.UID)) {
		return errNotMine
	}
	return nil
}

// CancelShoot: người của việc, người giao hoặc Head hủy buổi quay chưa quay xong. body = {reason}. Đồng hồ dừng, người của việc nhận thông báo.
// Khoản phát sinh đã nhập giữ nguyên.
func (s *Service) CancelShoot(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.isHead(ctx, a)
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	reason, ok := text(body, "reason")
	if !ok || reason == "" {
		return nil, errNoReason
	}
	if runeLen(reason) > maxReason {
		return nil, apperr.BadRequest("Lý do hủy tối đa 1000 ký tự")
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if !isShoot(task) {
			return errNotShoot
		}
		if st := jsval.Str(task.Val("trang_thai")); st == "approved" || st == statusCancel {
			return errStale
		}
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		uid := jsval.Str(a.UID)
		if !head && !isMember(people, uid) && !(uid != "" && strings.EqualFold(jsval.Str(task.Val("nguoi_tao")), uid)) {
			return apperr.Forbidden("Chỉ người đi quay, người giao việc hoặc Head mới hủy được buổi quay")
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		at := s.nowISO()
		if err := s.repo.LockRunningIn(ctx, id); err != nil {
			return err
		}
		if err := s.repo.EndRunningIn(ctx, id, "", at); err != nil {
			return err
		}
		var by any
		if uid != "" {
			by = uid
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("trang_thai", statusCancel, "ly_do_huy", reason, "nguoi_huy", by, "ten_nguoi_huy", name,
			"huy_luc", at, "hoan_thanh_luc", nil, "cap_nhat", at)); err != nil {
			return err
		}
		s.notify(ctx, a, notice{kind: kindShootNote, title: "Buổi quay bị hủy", task: task.Val("id"), to: personIDs(people, ""),
			text: "hủy buổi quay " + quoted(task.Val("tieu_de")) + ": " + clip(reason)})
		return s.record(ctx, a, name, task.Val("id"), "hủy buổi quay: "+reason)
	})
}

// RestoreShoot: người giao việc hoặc Head khôi phục buổi quay đã hủy: có lượt giờ thì về Đang làm, chưa có thì về Cần làm.
func (s *Service) RestoreShoot(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.isHead(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if !isShoot(task) {
			return errNotShoot
		}
		if jsval.Str(task.Val("trang_thai")) != statusCancel {
			return errStale
		}
		uid := jsval.Str(a.UID)
		if !head && !(uid != "" && strings.EqualFold(jsval.Str(task.Val("nguoi_tao")), uid)) {
			return apperr.Forbidden("Chỉ người giao việc hoặc Head mới khôi phục được lịch quay")
		}
		sess, err := s.repo.Sessions(ctx, id)
		if err != nil {
			return err
		}
		next := "todo"
		if len(sess) > 0 {
			next = "doing"
		}
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("trang_thai", next, "ly_do_huy", "", "nguoi_huy", nil, "ten_nguoi_huy", "", "huy_luc", nil,
			"cap_nhat", s.nowISO())); err != nil {
			return err
		}
		s.notify(ctx, a, notice{kind: kindShootNote, title: "Buổi quay được khôi phục", task: task.Val("id"), to: personIDs(people, ""),
			text: "khôi phục lịch quay " + quoted(task.Val("tieu_de"))})
		return s.record(ctx, a, name, task.Val("id"), "khôi phục lịch quay")
	})
}

// SetShootEquipment: người của việc (hoặc Head) chọn thiết bị mang theo. body = {equipment: [mã thiết bị]}. Buổi quay đã hủy hoặc xong vẫn đổi được
// (khấu hao tính theo thiết bị đã chọn).
func (s *Service) SetShootEquipment(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.isHead(ctx, a)
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	ids, err := equipmentIDs(body.Val("equipment"))
	if err != nil {
		return nil, err
	}
	row := omap.Of("thiet_bi_quay", ids)
	if err := s.checkEquipment(ctx, row); err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		if !isShoot(task) {
			return errNotShoot
		}
		if err := s.mineOrHead(ctx, a, task, head); err != nil {
			return err
		}
		if equalIDs(jsval.AsArray(task.Val("thiet_bi_quay")), ids) {
			return nil
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("thiet_bi_quay", ids, "cap_nhat", s.nowISO())); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "đổi thiết bị mang theo")
	})
}

// equalIDs: hai danh sách mã thiết bị giống nhau (không kể thứ tự).
func equalIDs(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	have := map[float64]bool{}
	for _, v := range a {
		have[jsval.ToNumber(v)] = true
	}
	for _, v := range b {
		if !have[jsval.ToNumber(v)] {
			return false
		}
	}
	return true
}

// shootTypeChange: đổi sang hoặc khỏi loại Buổi quay chỉ khi việc đang Cần làm / Đang làm (Đã đăng, Đã hủy chỉ có ở một bên; bản nộp,
// kết quả duyệt của loại cũ không mang sang loại mới).
func shootTypeChange(task, row *omap.Map) error {
	if isShoot(task) == (jsval.Str(row.Val("loai")) == typeShoot) {
		return nil
	}
	if st := jsval.Str(task.Val("trang_thai")); st != "todo" && st != "doing" {
		return apperr.BadRequest("Chỉ đổi sang hoặc khỏi Buổi quay khi việc đang Cần làm hoặc Đang làm")
	}
	return nil
}
