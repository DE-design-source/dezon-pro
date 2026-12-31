package newsfeed

import (
	"context"
	"errors"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

func mapFriendErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, contracts.ErrFriendUnavailable):
		return apperr.E(409, "Tài khoản chưa có danh tính Chat nên chưa dùng được bạn bè Newsfeed", "FRIEND_IDENTITY_UNAVAILABLE")
	case errors.Is(err, contracts.ErrFriendNotFound):
		return apperr.NotFound("Không tìm thấy tài khoản")
	case errors.Is(err, contracts.ErrFriendBlockedByOther):
		return apperr.Forbidden("Không thể gửi lời mời")
	case errors.Is(err, contracts.ErrFriendBlockedBySelf):
		return apperr.Forbidden("Bạn đã chặn người này, bỏ chặn trước khi kết bạn")
	case errors.Is(err, contracts.ErrFriendRequestNotFound):
		return apperr.NotFound("Không có lời mời kết bạn từ người này")
	default:
		return err
	}
}

func (s *Service) requireFriends() error {
	if s.friends == nil {
		return apperr.E(503, "Chưa nối dịch vụ quan hệ bạn bè của Chat", "FRIEND_UNAVAILABLE")
	}
	return nil
}

func personList(persons []contracts.FriendPerson) []any {
	out := make([]any, 0, len(persons))
	for _, p := range persons {
		out = append(out, omap.Of("id", p.ID, "name", p.Name))
	}
	return out
}

func checkUserID(id string) error {
	if !reGroupUUID.MatchString(strings.ToLower(strings.TrimSpace(id))) {
		return apperr.NotFound("Không tìm thấy tài khoản")
	}
	return nil
}

// Friends: danh sách bạn bè từ nguồn Chat (chỉ người cùng công ty còn hoạt động, có danh tính Chat).
func (s *Service) Friends(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	list, err := s.friends.Friends(ctx, uid, ct)
	if err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("friends", personList(list)), nil
}

func (s *Service) FriendRequests(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	in, out, err := s.friends.FriendRequests(ctx, uid, ct)
	if err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("incoming", personList(in), "outgoing", personList(out)), nil
}

func (s *Service) FriendStatus(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if targetID == uid {
		return omap.Of("status", "self"), nil
	}
	st, err := s.friends.FriendStatus(ctx, uid, ct, targetID)
	if err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", st), nil
}

func (s *Service) SendFriendRequest(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	st, err := s.friends.SendFriendRequest(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID)))
	if err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", st), nil
}

func (s *Service) AcceptFriendRequest(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	if err := s.friends.AcceptFriendRequest(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID))); err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", "friends"), nil
}

func (s *Service) RejectFriendRequest(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	if err := s.friends.RejectFriendRequest(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID))); err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", "none"), nil
}

func (s *Service) CancelFriendRequest(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	if err := s.friends.CancelFriendRequest(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID))); err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", "none"), nil
}

func (s *Service) Unfriend(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	if err := s.friends.Unfriend(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID))); err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", "none"), nil
}

func (s *Service) Blocks(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	list, err := s.friends.Blocks(ctx, uid, ct)
	if err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("blocks", personList(list)), nil
}

func (s *Service) BlockUser(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	if err := s.friends.Block(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID))); err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", "blocked-by-self"), nil
}

func (s *Service) UnblockUser(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if err := s.requireFriends(); err != nil {
		return nil, err
	}
	if err := s.friends.Unblock(ctx, uid, ct, strings.ToLower(strings.TrimSpace(targetID))); err != nil {
		return nil, mapFriendErr(err)
	}
	return omap.Of("status", "none"), nil
}

// Directory: danh bạ tối thiểu người đang hoạt động cùng công ty (allowlist users, không email/số điện thoại/quyền).
func (s *Service) Directory(ctx context.Context, a *actor.Actor, q string) (*omap.Map, error) {
	ct, _, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if s.directory == nil {
		return nil, apperr.E(503, "Chưa nối danh bạ tài khoản", "DIRECTORY_UNAVAILABLE")
	}
	people, err := s.directory.DirectoryPeople(ctx, ct)
	if err != nil {
		return nil, err
	}
	kw := strings.ToLower(strings.TrimSpace(q))
	out := make([]any, 0, len(people))
	for _, p := range people {
		if kw != "" {
			hay := strings.ToLower(p.Name + " " + p.Username + " " + p.Department)
			if !strings.Contains(hay, kw) {
				continue
			}
		}
		out = append(out, omap.Of("id", p.ID, "name", p.Name, "username", p.Username, "department", p.Department))
		if len(out) >= 200 {
			break
		}
	}
	return omap.Of("people", out), nil
}

// Profile: hồ sơ tối thiểu lấy users (allowlist) + HR optional (chức danh/đơn vị nếu có mapping), kèm trạng thái bạn bè Chat.
func (s *Service) Profile(ctx context.Context, a *actor.Actor, targetID string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if err := checkUserID(targetID); err != nil {
		return nil, err
	}
	if s.directory == nil {
		return nil, apperr.E(503, "Chưa nối danh bạ tài khoản", "DIRECTORY_UNAVAILABLE")
	}
	person, err := s.directory.DirectoryUser(ctx, ct, targetID)
	if err != nil {
		return nil, err
	}
	if person == nil {
		return nil, apperr.NotFound("Không tìm thấy tài khoản")
	}
	jobTitle, orgUnit := "", ""
	if s.hrDirectory != nil {
		if jt, ou, err := s.hrDirectory.DirectoryProfile(ctx, ct, targetID); err == nil {
			jobTitle, orgUnit = jt, ou
		}
	}
	friendStatus := "unavailable"
	if targetID == uid {
		friendStatus = "self"
	} else if s.friends != nil {
		if st, err := s.friends.FriendStatus(ctx, uid, ct, targetID); err == nil {
			friendStatus = st
		} else if errors.Is(err, contracts.ErrFriendNotFound) {
			return nil, apperr.NotFound("Không tìm thấy tài khoản")
		}
	}
	profile := omap.Of(
		"id", person.ID,
		"name", person.Name,
		"username", person.Username,
		"department", person.Department,
		"jobTitle", jobTitle,
		"orgUnit", orgUnit,
		"friendStatus", friendStatus,
		"isSelf", targetID == uid,
	)
	return omap.Of("profile", profile), nil
}
