package marketing

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tab Nhân sự & thiết lập: danh sách = tài khoản phòng Marketing đang hoạt động (tự có, chưa xếp vị trí thì chưa có dòng lưu) + người không
// có tài khoản. Quyền: Head của tab Nhiệm vụ xem và sửa được; người khác theo ô Xem / Sửa của tab staff.

const (
	posAds  = "ads"
	teamAds = "ADS"
	teamAll = "ALL"

	stWork  = "work"
	stTrial = "trial"
	stLeft  = "left"
)

// positions: vị trí {khoá, tên, nhóm}; nhóm quyết định ai có trong bảng hiệu suất. Khoá đã lưu trong database, không đổi.
var positions = [][3]string{
	{"content", "Content Creator", "content"}, {"media", "Media", "prod"}, {"intern_media", "Intern Media", "prod"},
	{"intern_content", "Intern Content Creator", "prod"}, {"intern_video", "Intern Video", "prod"}, {posAds, "Chạy ads", "ads"},
	{"ctv", "CTV trả theo job", "ctv"}, {"head", "Head Marketing", "head"},
}

var (
	errNoStaff    = apperr.NotFound("Không tìm thấy nhân sự")
	errStaleStaff = apperr.E(409, "Nhân sự này vừa được người khác thay đổi, xem lại rồi thử lại")
)

func positionsOut() []any {
	out := make([]any, len(positions))
	for i, p := range positions {
		out[i] = omap.Of("id", p[0], "name", p[1], "role", p[2])
	}
	return out
}

func validPosition(k string) bool {
	for _, p := range positions {
		if p[0] == k {
			return true
		}
	}
	return false
}

// staffRights: a xem / sửa được danh sách nhân sự không.
func (s *Service) staffRights(ctx context.Context, a *actor.Actor) (view, edit bool, err error) {
	if a.IsSuper() {
		return true, true, nil
	}
	if s.access == nil {
		return false, false, nil
	}
	if head, err := s.canManage(ctx, a); err != nil || head {
		return head, head, err
	}
	if view, err = s.access.Can(ctx, a, Module, TabStaff, "view"); err != nil || !view {
		return false, false, err
	}
	edit, err = s.access.Can(ctx, a, Module, TabStaff, "edit")
	return view, edit, err
}

func (s *Service) allowStaffEdit(ctx context.Context, a *actor.Actor) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	_, edit, err := s.staffRights(ctx, a)
	if err != nil {
		return err
	}
	if !edit {
		return apperr.Forbidden("Tài khoản không có quyền sửa nhân sự Marketing")
	}
	return needCompany(ctx, a)
}

// staffUsers: tài khoản tự có trong danh sách của công ty đang làm việc, theo tên.
func (s *Service) staffUsers(ctx context.Context) ([]*omap.Map, error) {
	us, err := s.repo.Users(ctx, true)
	if err != nil {
		return nil, err
	}
	out := []*omap.Map{}
	for _, u := range us {
		if assignable(u) {
			out = append(out, u)
		}
	}
	return out, nil
}

// staffOut: 1 người. r nil = tài khoản chưa xếp; u nil = không có tài khoản.
func staffOut(r, u *omap.Map) *omap.Map {
	m := omap.Of("id", nil, "userId", nil, "username", "", "name", "", "position", "", "team", "", "status", stWork,
		"trialEnd", "", "leftDate", "", "updatedAt", "")
	if r != nil {
		m.Set("id", r.Val("id")).Set("name", jsval.Str(r.Val("ten"))).Set("position", jsval.Str(r.Val("vi_tri"))).
			Set("team", jsval.Str(r.Val("nhom"))).Set("status", jsval.Str(r.Val("trang_thai"))).
			Set("trialEnd", jsval.Str(r.Val("het_thu_viec"))).Set("leftDate", jsval.Str(r.Val("ngay_nghi"))).
			Set("updatedAt", jsval.Str(r.Val("cap_nhat")))
	}
	if u != nil {
		m.Set("userId", jsval.Str(u.Val("id"))).Set("username", jsval.Str(u.Val("username"))).Set("name", displayName(u))
	}
	return m
}

// ListStaff: {staff, positions, canEdit, canLink (Head: nối người thêm tay với tài khoản), canMoney (xem, sửa được lương)}. Tài khoản đã khoá / rời phòng không hiện, dòng đã xếp vẫn giữ trong kho.
func (s *Service) ListStaff(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	view, edit, err := s.staffRights(ctx, a)
	if err != nil {
		return nil, err
	}
	if !view {
		return nil, apperr.Forbidden("Tài khoản không có quyền xem nhân sự Marketing")
	}
	out := []any{}
	if scoped(ctx) {
		us, err := s.staffUsers(ctx)
		if err != nil {
			return nil, err
		}
		rows, err := s.repo.Staff(ctx)
		if err != nil {
			return nil, err
		}
		saved := map[string]*omap.Map{}
		for _, r := range rows {
			if uid := jsval.Str(r.Val("tai_khoan_id")); uid != "" {
				saved[uid] = r
			}
		}
		for _, u := range us {
			out = append(out, staffOut(saved[jsval.Str(u.Val("id"))], u))
		}
		for _, r := range rows {
			if jsval.Str(r.Val("tai_khoan_id")) == "" {
				out = append(out, staffOut(r, nil))
			}
		}
	}
	head, err := s.canManage(ctx, a)
	if err != nil {
		return nil, err
	}
	money, err := s.isHead(ctx, a)
	if err != nil {
		return nil, err
	}
	return omap.Of("staff", out, "positions", positionsOut(), "canEdit", edit && scoped(ctx), "canLink", head && scoped(ctx),
		"canMoney", money && scoped(ctx)), nil
}

// staffFields: vị trí, team, trạng thái, ngày sau khi đổi các khoá có trong body; cur = dòng đang lưu (nil = chưa có).
func staffFields(cur, body *omap.Map) (*omap.Map, error) {
	old := staffOut(cur, nil)
	get := func(k, msg string) (string, error) {
		if !body.Has(k) {
			return jsval.Str(old.Val(k)), nil
		}
		v, ok := text(body, k)
		if !ok {
			return "", apperr.BadRequest(msg)
		}
		return v, nil
	}
	const badPos, badTeam, badStatus, badDay = "Vị trí không hợp lệ", "Team không hợp lệ", "Trạng thái không hợp lệ", "Ngày không hợp lệ"
	pos, err := get("position", badPos)
	if err != nil {
		return nil, err
	}
	if !validPosition(pos) && (pos != "" || body.Has("position")) {
		return nil, apperr.BadRequest(badPos)
	}
	team, err := get("team", badTeam)
	if err != nil {
		return nil, err
	}
	switch {
	case pos == posAds:
		team = teamAds
	case team == teamAds && !body.Has("team"):
		team = teamAll
	case team == "BRANDS", team == "THAU", team == teamAll, team == "" && !body.Has("team"):
	default:
		return nil, apperr.BadRequest(badTeam)
	}
	st, err := get("status", badStatus)
	if err != nil {
		return nil, err
	}
	var trialEnd, leftDate any
	switch st {
	case stWork:
	case stTrial:
		d, err := get("trialEnd", badDay)
		if err != nil {
			return nil, err
		}
		if d != "" {
			if !validDay(d) {
				return nil, apperr.BadRequest(badDay)
			}
			trialEnd = d
		}
	case stLeft:
		d, err := get("leftDate", badDay)
		if err != nil {
			return nil, err
		}
		if d == "" {
			return nil, apperr.BadRequest("Chưa chọn ngày nghỉ")
		}
		if !validDay(d) {
			return nil, apperr.BadRequest(badDay)
		}
		leftDate = d
	default:
		return nil, apperr.BadRequest(badStatus)
	}
	return omap.Of("vi_tri", orNull(pos), "nhom", orNull(team), "trang_thai", st, "het_thu_viec", trialEnd, "ngay_nghi", leftDate), nil
}

func orNull(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// insertStaff: thêm dòng mới; tài khoản đã có dòng (người khác vừa xếp) -> 409.
func (s *Service) insertStaff(ctx context.Context, a *actor.Actor, userID any, name string, fields, u *omap.Map) (*omap.Map, error) {
	now := s.nowISO()
	fields.Set("tai_khoan_id", userID).Set("ten", name).Set("nguoi_tao", actorID(a)).Set("ngay_tao", now).
		Set("nguoi_sua", actorID(a)).Set("cap_nhat", now)
	r, err := s.repo.InsertStaff(ctx, fields)
	if errors.Is(err, errTaken) {
		return nil, errStaleStaff
	}
	if err != nil {
		return nil, err
	}
	return staffOut(r, u), nil
}

// AddStaff: thêm người không có tài khoản. body = {name, position, team, status, trialEnd, leftDate} -> người vừa thêm.
func (s *Service) AddStaff(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowStaffEdit(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	name, ok := text(body, "name")
	name = norm.NFC.String(strings.Join(strings.Fields(name), " "))
	if !ok || name == "" {
		return nil, apperr.BadRequest("Chưa nhập họ tên")
	}
	if runeLen(name) > maxStaffName {
		return nil, apperr.BadRequest("Họ tên tối đa 100 ký tự")
	}
	if !body.Has("position") {
		return nil, apperr.BadRequest("Vị trí không hợp lệ")
	}
	fields, err := staffFields(nil, body)
	if err != nil {
		return nil, err
	}
	if fields.Val("nhom") == nil {
		return nil, apperr.BadRequest("Team không hợp lệ")
	}
	return s.insertStaff(ctx, a, nil, name, fields, nil)
}

// SetAccountStaff: xếp lần đầu cho tài khoản phòng Marketing chưa có dòng lưu; đã có -> 409.
func (s *Service) SetAccountStaff(ctx context.Context, a *actor.Actor, userID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowStaffEdit(ctx, a); err != nil {
		return nil, err
	}
	u, err := s.staffUser(ctx, strings.ToLower(userID))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errNoStaff
	}
	if body == nil {
		body = omap.New()
	}
	fields, err := staffFields(nil, body)
	if err != nil {
		return nil, err
	}
	return s.insertStaff(ctx, a, jsval.Str(u.Val("id")), displayName(u), fields, u)
}

func (s *Service) staffUser(ctx context.Context, id string) (*omap.Map, error) {
	us, err := s.staffUsers(ctx)
	if err != nil {
		return nil, err
	}
	return byID(us)[id], nil
}

// onlyLeave: body chỉ đánh dấu đã nghỉ.
func onlyLeave(body *omap.Map) bool {
	for _, k := range body.Keys() {
		if k != "updatedAt" && k != "status" && k != "leftDate" {
			return false
		}
	}
	st, _ := text(body, "status")
	return st == stLeft
}

// EditStaff: đổi các khoá position, team, status, trialEnd, leftDate có trong body; updatedAt của bản đang thấy, đã đổi sau đó -> 409.
func (s *Service) EditStaff(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowStaffEdit(ctx, a); err != nil {
		return nil, err
	}
	if !reID.MatchString(rawID) {
		return nil, errNoStaff
	}
	id := jsval.ToNumber(rawID)
	seen := ""
	if body != nil {
		seen, _ = text(body, "updatedAt")
	}
	if seen == "" {
		return nil, apperr.BadRequest(msgNoSeen)
	}
	var out *omap.Map
	err := s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.LockStaff(ctx, id)
		if err != nil {
			return err
		}
		if cur == nil {
			return errNoStaff
		}
		var u *omap.Map
		if uid := jsval.Str(cur.Val("tai_khoan_id")); uid != "" {
			if u, err = s.staffUser(ctx, uid); err != nil {
				return err
			}
			if u == nil { // tài khoản đã khoá / rời phòng: Head chỉ còn đặt ngày nghỉ, để dừng tính lương
				head, err := s.isHead(ctx, a)
				if err != nil {
					return err
				}
				if !head || !onlyLeave(body) {
					return errNoStaff
				}
			}
		}
		if jsval.Str(cur.Val("cap_nhat")) != seen {
			return errStaleStaff
		}
		fields, err := staffFields(cur, body)
		if err != nil {
			return err
		}
		r, err := s.repo.UpdateStaff(ctx, id, fields.Set("nguoi_sua", actorID(a)).Set("cap_nhat", s.nowISO()))
		if err != nil {
			return err
		}
		if err := s.alignPayKind(ctx, a, id, jsval.Str(r.Val("vi_tri"))); err != nil {
			return err
		}
		out = staffOut(r, u)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
