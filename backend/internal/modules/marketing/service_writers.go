package marketing

import (
	"context"
	"errors"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Người viết content của mỗi team (tab Nhân sự & thiết lập). Việc tạo mới, hoặc đổi sang page của team khác, tự gắn người này.

var writerTeams = []string{"BRANDS", "THAU"}

var errStaleWriter = apperr.E(409, "Content của team này vừa được người khác đổi, xem lại rồi thử lại")

// teamOf: team của page, "" = không có page.
func teamOf(l *lists, page string) string {
	if p := find(l.pages, page); p != nil {
		return jsval.Str(p.Val("nhom"))
	}
	return ""
}

// writerFor: mã người viết content của team; chưa chọn, hoặc người đã chọn không còn giao được -> "".
func (s *Service) writerFor(ctx context.Context, team string, users map[string]*omap.Map) (string, error) {
	rows, err := s.repo.Writers(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range rows {
		if jsval.Str(r.Val("nhom")) != team {
			continue
		}
		uid := strings.ToLower(jsval.Str(r.Val("tai_khoan_id")))
		if u := users[uid]; u != nil && assignable(u) {
			return uid, nil
		}
	}
	return "", nil
}

// TeamWriters: {teams: [{team, userId, name, available}], members: [{id, username, name}], canEdit}. Ai xem được tab Nhân sự & thiết lập.
// available = false: người đã chọn bị khoá hoặc rời phòng, việc mới không gắn.
func (s *Service) TeamWriters(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	view, _, err := s.staffRights(ctx, a)
	if err != nil {
		return nil, err
	}
	if !view {
		return nil, apperr.Forbidden("Tài khoản không có quyền xem nhân sự Marketing")
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	head, err := s.canManage(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.writersOut(ctx, head)
}

func (s *Service) writersOut(ctx context.Context, head bool) (*omap.Map, error) {
	rows, err := s.repo.Writers(ctx)
	if err != nil {
		return nil, err
	}
	us, err := s.repo.Users(ctx, false)
	if err != nil {
		return nil, err
	}
	users := byID(us)
	chosen := map[string]string{}
	for _, r := range rows {
		chosen[jsval.Str(r.Val("nhom"))] = strings.ToLower(jsval.Str(r.Val("tai_khoan_id")))
	}
	teams := make([]any, len(writerTeams))
	for i, t := range writerTeams {
		uid, name, ok := chosen[t], "", false
		if u := users[uid]; u != nil {
			name, ok = displayName(u), u.Val("active") == true && assignable(u)
		}
		teams[i] = omap.Of("team", t, "userId", uid, "name", name, "available", ok)
	}
	members := []any{}
	for _, u := range us {
		if u.Val("active") == true && assignable(u) {
			members = append(members, memberOut(u))
		}
	}
	return omap.Of("teams", teams, "members", members, "canEdit", head), nil
}

// SetTeamWriter: Head chọn người viết content của 1 team. body = {team, userId ("" = bỏ chọn), was (mã đang thấy)}; đã khác -> 409.
func (s *Service) SetTeamWriter(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được chọn content theo team"); err != nil {
		return nil, err
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	team, _ := text(body, "team")
	if team != "BRANDS" && team != "THAU" {
		return nil, apperr.BadRequest("Team không hợp lệ")
	}
	uid, ok := text(body, "userId")
	if !ok || !body.Has("userId") || (uid != "" && !reUUID.MatchString(uid)) {
		return nil, apperr.BadRequest(msgBadContent)
	}
	uid = strings.ToLower(uid)
	was, ok := text(body, "was")
	if !ok || !body.Has("was") {
		return nil, apperr.BadRequest("Thiếu người đang thấy (was)")
	}
	err := s.tx(ctx, func(ctx context.Context) error {
		row, err := s.repo.LockWriter(ctx, team)
		if err != nil {
			return err
		}
		cur := ""
		if row != nil {
			cur = strings.ToLower(jsval.Str(row.Val("tai_khoan_id")))
		}
		if cur != strings.ToLower(was) {
			return errStaleWriter
		}
		if cur == uid {
			return nil
		}
		if uid == "" {
			return s.repo.RemoveWriter(ctx, row.Val("id"))
		}
		us, err := s.repo.Users(ctx, true)
		if err != nil {
			return err
		}
		if u := byID(us)[uid]; u == nil || !assignable(u) {
			return apperr.BadRequest(msgBadContent)
		}
		patch := omap.Of("tai_khoan_id", uid, "nguoi_sua", actorID(a), "cap_nhat", s.nowISO())
		if row != nil {
			return s.repo.UpdateWriter(ctx, row.Val("id"), patch)
		}
		return s.repo.InsertWriter(ctx, patch.Set("nhom", team))
	})
	if errors.Is(err, errTaken) { // người khác vừa chọn cho team này
		return nil, errStaleWriter
	}
	if err != nil {
		return nil, err
	}
	return s.writersOut(ctx, true)
}
