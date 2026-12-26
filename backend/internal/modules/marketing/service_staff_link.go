package marketing

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nối người thêm tay với tài khoản: việc và giờ làm đứng tên người đó chuyển sang tài khoản, hai dòng nhân sự còn một. Việc khớp theo mã nhân
// sự; việc cũ chưa có mã và giờ làm chỉ lưu tên nên khớp theo tên (tài khoản đã xoá trùng tên cũng được chuyển theo). Không hoàn tác được.

var errSameName = apperr.E(409, "Có hai người thêm tay cùng tên, không biết việc nào của ai")

// LinkStaff: Head nối người thêm tay (mã dòng rawID) với tài khoản. body = {userId, updatedAt của dòng đang thấy} -> {tasks: số việc đã
// chuyển}. Tài khoản chưa có dòng nhân sự thì dùng luôn dòng thêm tay; đã có thì giữ dòng của tài khoản và bỏ dòng thêm tay.
func (s *Service) LinkStaff(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được nối người thêm tay với tài khoản"); err != nil {
		return nil, err
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	if !reID.MatchString(rawID) {
		return nil, errNoStaff
	}
	id := jsval.ToNumber(rawID)
	if body == nil {
		body = omap.New()
	}
	seen, _ := text(body, "updatedAt")
	if seen == "" {
		return nil, apperr.BadRequest(msgNoSeen)
	}
	uid, ok := text(body, "userId")
	if !ok || !reUUID.MatchString(uid) {
		return nil, apperr.BadRequest("Chọn tài khoản phòng Marketing để nối")
	}
	uid = strings.ToLower(uid)
	moved := 0
	err := s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.LockStaff(ctx, id)
		if err != nil {
			return err
		}
		if cur == nil || jsval.Str(cur.Val("tai_khoan_id")) != "" {
			return errStaleStaff
		}
		if jsval.Str(cur.Val("cap_nhat")) != seen {
			return errStaleStaff
		}
		u, err := s.staffUser(ctx, uid)
		if err != nil {
			return err
		}
		if u == nil {
			return apperr.BadRequest("Chọn tài khoản phòng Marketing để nối")
		}
		staff, err := s.repo.Staff(ctx)
		if err != nil {
			return err
		}
		old := jsval.Str(cur.Val("ten"))
		var saved *omap.Map // dòng đã có của tài khoản
		twin := false       // có người thêm tay khác cùng tên
		for _, r := range staff {
			switch owner := jsval.Str(r.Val("tai_khoan_id")); {
			case strings.EqualFold(owner, uid):
				saved = r
			case owner == "" && jsval.ToNumber(r.Val("id")) != id && foldSrc(jsval.Str(r.Val("ten"))) == foldSrc(old):
				twin = true
			}
		}
		pay, err := s.repo.SalariesOf(ctx, id)
		if err != nil {
			return err
		}
		kpis, err := s.repo.AdsKPIsOf(ctx, id)
		if err != nil {
			return err
		}
		if len(pay)+len(kpis) > 0 { // nối là chuyển cả lương, KPI Ads
			if ok, err := s.isHead(ctx, a); err != nil {
				return err
			} else if !ok {
				return errLinkPay
			}
		}
		if moved, err = s.moveWork(ctx, a, id, old, twin, uid, displayName(u)); err != nil {
			return err
		}
		if saved != nil {
			// khoá cả dòng của tài khoản: không ai nhập lương, KPI cho dòng đó giữa lúc chuyển
			if saved, err = s.repo.LockStaff(ctx, jsval.ToNumber(saved.Val("id"))); err != nil {
				return err
			}
			if saved == nil {
				return errStaleStaff
			}
			if err := s.moveSalaries(ctx, a, pay, saved); err != nil {
				return err
			}
			if err := s.moveAdsKPIs(ctx, kpis, saved.Val("id")); err != nil {
				return err
			}
			return s.repo.RemoveStaff(ctx, id)
		}
		_, err = s.repo.UpdateStaff(ctx, id, omap.Of("tai_khoan_id", uid, "ten", displayName(u), "nguoi_sua", actorID(a), "cap_nhat", s.nowISO()))
		return err
	})
	if errors.Is(err, errTaken) { // người khác vừa xếp vị trí cho tài khoản này
		return nil, errStaleStaff
	}
	if err != nil {
		return nil, err
	}
	return omap.Of("tasks", moved), nil
}

// moveWork: chuyển dòng người và giờ làm của người thêm tay (mã dòng id, tên old) sang tài khoản uid -> số việc đã đổi. twin = còn người
// thêm tay khác cùng tên: gặp dòng chỉ có tên thì không biết của ai -> 409.
func (s *Service) moveWork(ctx context.Context, a *actor.Actor, id float64, old string, twin bool, uid, name string) (int, error) {
	byName := func(x *omap.Map) bool {
		return memberRef(x) == "" && foldSrc(jsval.Str(x.Val("ten"))) == foldSrc(old)
	}
	mine := func(x *omap.Map) bool { return memberRef(x) == guestID(id) || byName(x) }
	people, err := s.repo.UnlinkedPeople(ctx)
	if err != nil {
		return 0, err
	}
	sessions, err := s.repo.UnlinkedSessions(ctx)
	if err != nil {
		return 0, err
	}
	tasks := map[float64]any{} // mã việc -> giá trị gốc
	for _, x := range slices.Concat(people, sessions) {
		if twin && byName(x) {
			return 0, errSameName
		}
		if mine(x) {
			tasks[jsval.ToNumber(x.Val("cong_viec_id"))] = x.Val("cong_viec_id")
		}
	}
	if len(tasks) == 0 {
		return 0, nil
	}
	order := slices.Sorted(maps.Keys(tasks))
	ids := make([]any, len(order))
	for i, t := range order { // khoá việc trước khi đổi dòng người, theo thứ tự mã
		if _, err := s.repo.GetTask(ctx, t, true); err != nil {
			return 0, err
		}
		ids[i] = tasks[t]
	}
	all, err := s.repo.People(ctx, ids) // đọc lại sau khi khoá
	if err != nil {
		return 0, err
	}
	has := map[string]bool{} // việc + vai trò mà tài khoản đã có
	for _, p := range all {
		if strings.EqualFold(jsval.Str(p.Val("tai_khoan_id")), uid) {
			has[jsval.Str(p.Val("cong_viec_id"))+jsval.Str(p.Val("vai_tro"))] = true
		}
	}
	patch := omap.Of("tai_khoan_id", uid, "ten", name)
	person := patch.Clone().Set("nhan_su_id", nil)
	var drop []any
	for _, p := range all {
		if !mine(p) {
			continue
		}
		key := jsval.Str(p.Val("cong_viec_id")) + jsval.Str(p.Val("vai_tro"))
		if has[key] {
			drop = append(drop, p.Val("id"))
			continue
		}
		has[key] = true
		if err := s.repo.UpdatePerson(ctx, p.Val("id"), person); err != nil {
			return 0, err
		}
	}
	if len(drop) > 0 {
		if err := s.repo.RemovePeople(ctx, drop); err != nil {
			return 0, err
		}
	}
	for _, x := range sessions {
		if mine(x) {
			if err := s.repo.UpdateSession(ctx, x.Val("id"), patch); err != nil {
				return 0, err
			}
		}
	}
	by, err := s.myName(ctx, a)
	if err != nil {
		return 0, err
	}
	for i, t := range order {
		// đổi mốc cập nhật: ngăn chi tiết đang mở bản cũ không ghi đè người vừa nối
		if err := s.repo.UpdateTask(ctx, t, omap.Of("cap_nhat", s.nowISO())); err != nil {
			return 0, err
		}
		if err := s.record(ctx, a, by, ids[i], "chuyển phần của "+old+" sang tài khoản "+name); err != nil {
			return 0, err
		}
	}
	return len(order), nil
}
