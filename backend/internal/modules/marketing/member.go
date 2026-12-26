package marketing

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Người của việc: tài khoản (mã tài khoản) hoặc người không có tài khoản (cộng tác viên), ở API mang mã "s:<mã dòng nhân sự>".

var reGuest = regexp.MustCompile(`^s:[1-9][0-9]{0,14}$`)

func guestID(staffID any) string { return "s:" + jsval.Str(staffID) }

// guestRef: mã của dòng người p khi p không có tài khoản mà biết dòng nhân sự, không thì "".
func guestRef(p *omap.Map) string {
	if jsval.Str(p.Val("tai_khoan_id")) != "" || jsval.Str(p.Val("nhan_su_id")) == "" {
		return ""
	}
	return guestID(p.Val("nhan_su_id"))
}

// memberRef: mã tài khoản (chữ thường) hoặc guestRef; "" = chỉ còn tên đã lưu.
func memberRef(p *omap.Map) string {
	if uid := jsval.Str(p.Val("tai_khoan_id")); uid != "" {
		return strings.ToLower(uid)
	}
	return guestRef(p)
}

// hasGuestDoer: việc có người làm không có tài khoản (kể cả việc cũ chỉ còn tên), nên phải có người nộp thay.
func hasGuestDoer(people []*omap.Map) bool {
	for _, p := range people {
		if jsval.Str(p.Val("tai_khoan_id")) == "" && jsval.Str(p.Val("vai_tro")) == roleDoer {
			return true
		}
	}
	return false
}

// left: dòng nhân sự r đã nghỉ tính tới hôm nay (giờ VN).
func (s *Service) left(r *omap.Map) bool {
	return jsval.Str(r.Val("trang_thai")) == stLeft && jsval.Str(r.Val("ngay_nghi")) <= s.now().In(vn).Format(dayFmt)
}

// freeCtv: r là cộng tác viên không có tài khoản, chưa nghỉ.
func (s *Service) freeCtv(r *omap.Map) bool {
	return jsval.Str(r.Val("vi_tri")) == posCtv && jsval.Str(r.Val("tai_khoan_id")) == "" && !s.left(r)
}

// goneCtv: tài khoản uid là cộng tác viên đã nghỉ.
func (s *Service) goneCtv(staff []*omap.Map, uid string) bool {
	for _, r := range staff {
		if strings.EqualFold(jsval.Str(r.Val("tai_khoan_id")), uid) {
			return jsval.Str(r.Val("vi_tri")) == posCtv && s.left(r)
		}
	}
	return false
}

// staffFor: danh sách nhân sự để giao việc cho ids, đọc sau khi khoá dòng của những người không có tài khoản trong đó: không ai nối họ với
// tài khoản giữa lúc ghi việc. Khoá theo thứ tự mã để hai lượt giao cùng lúc không chờ nhau.
func (s *Service) staffFor(ctx context.Context, ids []string) ([]*omap.Map, error) {
	guests := []float64{}
	for _, id := range ids {
		if reGuest.MatchString(id) {
			guests = append(guests, jsval.ToNumber(id[2:]))
		}
	}
	slices.Sort(guests)
	for _, id := range guests {
		if _, err := s.repo.LockStaff(ctx, id); err != nil {
			return nil, err
		}
	}
	return s.repo.Staff(ctx)
}

// newMember: dòng người mới của việc theo mã id; nil = không giao được. Người viết content phải có tài khoản.
func (s *Service) newMember(users map[string]*omap.Map, staff []*omap.Map, id, role string) *omap.Map {
	if !reGuest.MatchString(id) {
		u := users[id]
		if u == nil || !assignable(u) || (role == roleDoer && s.goneCtv(staff, id)) {
			return nil
		}
		return omap.Of("tai_khoan_id", id, "nhan_su_id", nil, "ten", displayName(u), "vai_tro", role)
	}
	for _, r := range staff {
		if role == roleDoer && guestID(r.Val("id")) == id && s.freeCtv(r) {
			return omap.Of("tai_khoan_id", nil, "nhan_su_id", r.Val("id"), "ten", jsval.Str(r.Val("ten")), "vai_tro", role)
		}
	}
	return nil
}
