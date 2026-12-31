package chat

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Adapter quan hệ bạn bè cho Newsfeed: dùng đúng chat_users / chat_friendships và state machine của Chat.
// Chỉ thao tác GHI (gửi lời mời / chặn) mới ensure identity Chat chờ onboarding; đọc danh sách/trạng thái không ghi DB.
// KHÔNG tạo token/thiết bị/phiên, KHÔNG kiểm/cấp quyền Chat, KHÔNG auto-friend hàng loạt.
type RelationPort struct{ s *Service }

// RelationPort: adapter cho module khác (Newsfeed) dùng chung quan hệ bạn bè / kiểm quyền quản trị nhóm Chat.
func (s *Service) RelationPort() *RelationPort { return &RelationPort{s: s} }

var (
	_ contracts.FriendRelationPort = (*RelationPort)(nil)
	_ contracts.ChatGroupLinkPort  = (*RelationPort)(nil)
)

func normPortID(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func (p *RelationPort) portAccount(ctx context.Context, userID, companyID string) (*omap.Map, error) {
	userID = normPortID(userID)
	companyID = normPortID(companyID)
	if !reUUID.MatchString(userID) || companyID == "" {
		return nil, contracts.ErrFriendNotFound
	}
	if p.s.users == nil {
		return nil, contracts.ErrFriendUnavailable
	}
	row, err := p.s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if row == nil || jsval.StrictEquals(row.Val("active"), false) {
		return nil, contracts.ErrFriendNotFound
	}
	return row, nil
}

// portActorValid: actor hoạt động và thuộc companyID (super được xem như công ty đang chọn). Không ghi DB.
func (p *RelationPort) portActorValid(ctx context.Context, actorID, companyID string) error {
	companyID = normPortID(companyID)
	row, err := p.portAccount(ctx, actorID, companyID)
	if err != nil {
		return err
	}
	if jsval.Str(row.Val("cong_ty_id")) != companyID && jsval.Str(row.Val("role")) != "super" {
		return contracts.ErrFriendNotFound
	}
	return nil
}

// portTargetValid: target hoạt động và phải thuộc đúng companyID. Không ghi DB.
func (p *RelationPort) portTargetValid(ctx context.Context, targetID, companyID string) error {
	companyID = normPortID(companyID)
	row, err := p.portAccount(ctx, targetID, companyID)
	if err != nil {
		return err
	}
	if jsval.Str(row.Val("cong_ty_id")) != companyID {
		return contracts.ErrFriendNotFound
	}
	return nil
}

// portActorTargetRead: đọc mapping hiện có, KHÔNG tạo chat_users. missing = một trong hai chưa có identity.
func (p *RelationPort) portActorTargetRead(ctx context.Context, actorID, companyID, targetID string) (a, b int64, missing bool, err error) {
	if err := p.portActorValid(ctx, actorID, companyID); err != nil {
		return 0, 0, false, err
	}
	if err := p.portTargetValid(ctx, targetID, companyID); err != nil {
		return 0, 0, false, err
	}
	pool, err := p.s.pool()
	if err != nil {
		return 0, 0, false, err
	}
	if err := pool.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, normPortID(actorID)).Scan(&a); err != nil {
		if noRows(err) {
			missing = true
		} else {
			return 0, 0, false, err
		}
	}
	if err := pool.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, normPortID(targetID)).Scan(&b); err != nil {
		if noRows(err) {
			missing = true
		} else {
			return 0, 0, false, err
		}
	}
	return a, b, missing, nil
}

// ensurePortTargets: chỉ gọi từ thao tác ghi; xác thực active/tenant trước rồi Chat ensure identity chờ onboarding.
func (p *RelationPort) ensurePortTargets(ctx context.Context, actorID, companyID, targetID string) (int64, int64, error) {
	companyID = normPortID(companyID)
	if err := p.portActorValid(ctx, actorID, companyID); err != nil {
		return 0, 0, err
	}
	if err := p.portTargetValid(ctx, targetID, companyID); err != nil {
		return 0, 0, err
	}
	a, err := p.s.ensureRelationIdentity(ctx, actorID, companyID, true)
	if err != nil {
		return 0, 0, err
	}
	b, err := p.s.ensureRelationIdentity(ctx, targetID, companyID, false)
	if err != nil {
		return 0, 0, err
	}
	return a, b, nil
}

// portActorChatRead: đọc mapping hiện có của actor, KHÔNG tạo chat_users.
func (p *RelationPort) portActorChatRead(ctx context.Context, actorID, companyID string) (int64, bool, error) {
	if err := p.portActorValid(ctx, actorID, companyID); err != nil {
		return 0, false, err
	}
	pool, err := p.s.pool()
	if err != nil {
		return 0, false, err
	}
	var a int64
	if err := pool.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, normPortID(actorID)).Scan(&a); err != nil {
		if noRows(err) {
			return 0, true, nil
		}
		return 0, false, err
	}
	return a, false, nil
}

// portActorChat: đọc mapping hiện có; thiếu thì ErrFriendUnavailable (dùng cho kiểm quyền nhóm Chat, không tạo identity).
func (p *RelationPort) portActorChat(ctx context.Context, actorID, companyID string) (int64, error) {
	a, missing, err := p.portActorChatRead(ctx, actorID, companyID)
	if err != nil {
		return 0, err
	}
	if missing {
		return 0, contracts.ErrFriendUnavailable
	}
	return a, nil
}

func (p *RelationPort) portPersons(ctx context.Context, q querier, sql string, args ...any) ([]contracts.FriendPerson, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []contracts.FriendPerson{}
	for rows.Next() {
		var person contracts.FriendPerson
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, err
		}
		if person.Name == "" {
			person.Name = person.ID
		}
		out = append(out, person)
	}
	return out, rows.Err()
}

func (p *RelationPort) Friends(ctx context.Context, actorID, companyID string) ([]contracts.FriendPerson, error) {
	uid, missing, err := p.portActorChatRead(ctx, actorID, companyID)
	if err != nil {
		return nil, err
	}
	if missing {
		return []contracts.FriendPerson{}, nil
	}
	pool, err := p.s.pool()
	if err != nil {
		return nil, err
	}
	return p.portPersons(ctx, pool, `select cu.qs_user_id::text, coalesce(nullif(trim(u.full_name), ''), u.username)
		from chat_friendships f join chat_users cu on cu.id = f.friend_id join users u on u.id = cu.qs_user_id
		where f.user_id = $1 and f.status = 'accepted' and u.is_active and u.company_id = $2::uuid
		order by lower(coalesce(nullif(trim(u.full_name), ''), u.username)), cu.id`, uid, normPortID(companyID))
}

func (p *RelationPort) FriendRequests(ctx context.Context, actorID, companyID string) ([]contracts.FriendPerson, []contracts.FriendPerson, error) {
	uid, missing, err := p.portActorChatRead(ctx, actorID, companyID)
	if err != nil {
		return nil, nil, err
	}
	if missing {
		return []contracts.FriendPerson{}, []contracts.FriendPerson{}, nil
	}
	pool, err := p.s.pool()
	if err != nil {
		return nil, nil, err
	}
	co := normPortID(companyID)
	in, err := p.portPersons(ctx, pool, `select cu.qs_user_id::text, coalesce(nullif(trim(u.full_name), ''), u.username)
		from chat_friendships f join chat_users cu on cu.id = f.user_id join users u on u.id = cu.qs_user_id
		where f.friend_id = $1 and f.status = 'pending' and u.is_active and u.company_id = $2::uuid
		order by f.created_at desc, cu.id`, uid, co)
	if err != nil {
		return nil, nil, err
	}
	out, err := p.portPersons(ctx, pool, `select cu.qs_user_id::text, coalesce(nullif(trim(u.full_name), ''), u.username)
		from chat_friendships f join chat_users cu on cu.id = f.friend_id join users u on u.id = cu.qs_user_id
		where f.user_id = $1 and f.status = 'pending' and u.is_active and u.company_id = $2::uuid
		order by f.created_at desc, cu.id`, uid, co)
	if err != nil {
		return nil, nil, err
	}
	return in, out, nil
}

func (p *RelationPort) FriendStatus(ctx context.Context, actorID, companyID, targetID string) (string, error) {
	if normPortID(actorID) == normPortID(targetID) {
		if err := p.portActorValid(ctx, actorID, companyID); err != nil {
			return "", err
		}
		return "self", nil
	}
	a, b, missing, err := p.portActorTargetRead(ctx, actorID, companyID, targetID)
	if err != nil {
		return "", err
	}
	if missing {
		return "none", nil
	}
	pool, err := p.s.pool()
	if err != nil {
		return "", err
	}
	mine, theirs, err := friendState(ctx, pool, a, b)
	if err != nil {
		return "", err
	}
	switch {
	case mine == "blocked":
		return "blocked-by-self", nil
	case theirs == "blocked":
		return "blocked-by-other", nil
	case mine == "accepted" || theirs == "accepted":
		return "friends", nil
	case mine == "pending":
		return "outgoing", nil
	case theirs == "pending":
		return "incoming", nil
	default:
		return "none", nil
	}
}

func (p *RelationPort) SendFriendRequest(ctx context.Context, actorID, companyID, targetID string) (string, error) {
	if normPortID(actorID) == normPortID(targetID) {
		return "", errBad("Không thể kết bạn với chính mình")
	}
	a, b, err := p.ensurePortTargets(ctx, actorID, companyID, targetID)
	if err != nil {
		return "", err
	}
	if p.s.friendLimit != nil && !p.s.friendLimit.allow(a) {
		return "", errRateLimit
	}
	status := ""
	err = p.s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, pairKey(a, b)); err != nil {
			return err
		}
		mine, theirs, err := friendState(ctx, tx, a, b)
		if err != nil {
			return err
		}
		switch {
		case theirs == "blocked":
			return contracts.ErrFriendBlockedByOther
		case mine == "blocked":
			return contracts.ErrFriendBlockedBySelf
		case mine == "accepted":
			status = "friends"
			return nil
		case theirs == "pending":
			status = "friends"
			if err := upsertFriend(ctx, tx, b, a, "accepted"); err != nil {
				return err
			}
			return upsertFriend(ctx, tx, a, b, "accepted")
		case mine == "pending":
			status = "outgoing"
			return nil
		default:
			status = "outgoing"
			return upsertFriend(ctx, tx, a, b, "pending")
		}
	})
	return status, err
}

func (p *RelationPort) AcceptFriendRequest(ctx context.Context, actorID, companyID, targetID string) error {
	a, b, missing, err := p.portActorTargetRead(ctx, actorID, companyID, targetID)
	if err != nil {
		return err
	}
	if missing {
		return contracts.ErrFriendRequestNotFound
	}
	return p.s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, pairKey(a, b)); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `update chat_friendships set status = 'accepted', updated_at = now()
			where user_id = $1 and friend_id = $2 and status = 'pending'`, b, a)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return contracts.ErrFriendRequestNotFound
		}
		return upsertFriend(ctx, tx, a, b, "accepted")
	})
}

func (p *RelationPort) RejectFriendRequest(ctx context.Context, actorID, companyID, targetID string) error {
	a, b, missing, err := p.portActorTargetRead(ctx, actorID, companyID, targetID)
	if err != nil {
		return err
	}
	if missing {
		return nil
	}
	return p.s.removePendingWithSuppress(ctx, b, a)
}

func (p *RelationPort) CancelFriendRequest(ctx context.Context, actorID, companyID, targetID string) error {
	a, b, missing, err := p.portActorTargetRead(ctx, actorID, companyID, targetID)
	if err != nil {
		return err
	}
	if missing {
		return nil
	}
	return p.s.removePendingWithSuppress(ctx, a, b)
}

func (p *RelationPort) Unfriend(ctx context.Context, actorID, companyID, targetID string) error {
	a, b, missing, err := p.portActorTargetRead(ctx, actorID, companyID, targetID)
	if err != nil {
		return err
	}
	if missing {
		return nil
	}
	if err := p.s.unfriendPair(ctx, a, b); err != nil {
		return err
	}
	p.s.recheckPresence(ctx, a, []int64{b})
	return nil
}

func (p *RelationPort) Blocks(ctx context.Context, actorID, companyID string) ([]contracts.FriendPerson, error) {
	uid, missing, err := p.portActorChatRead(ctx, actorID, companyID)
	if err != nil {
		return nil, err
	}
	if missing {
		return []contracts.FriendPerson{}, nil
	}
	pool, err := p.s.pool()
	if err != nil {
		return nil, err
	}
	return p.portPersons(ctx, pool, `select cu.qs_user_id::text, coalesce(nullif(trim(u.full_name), ''), u.username)
		from chat_friendships f join chat_users cu on cu.id = f.friend_id join users u on u.id = cu.qs_user_id
		where f.user_id = $1 and f.status = 'blocked' and u.is_active and u.company_id = $2::uuid
		order by f.updated_at desc, cu.id`, uid, normPortID(companyID))
}

func (p *RelationPort) Block(ctx context.Context, actorID, companyID, targetID string) error {
	if normPortID(actorID) == normPortID(targetID) {
		return errBad("Không thể tự chặn chính mình")
	}
	a, b, err := p.ensurePortTargets(ctx, actorID, companyID, targetID)
	if err != nil {
		return err
	}
	err = p.s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, pairKey(a, b)); err != nil {
			return err
		}
		if err := upsertFriend(ctx, tx, a, b, "blocked"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from chat_friendships where user_id = $1 and friend_id = $2 and status <> 'blocked'`, b, a); err != nil {
			return err
		}
		return recordFriendSuppression(ctx, tx, a, b)
	})
	if err != nil {
		return err
	}
	p.s.revokePresence(a, []int64{b})
	p.s.revokePresence(b, []int64{a})
	p.s.forgetDirect(ctx, a, b)
	return nil
}

func (p *RelationPort) Unblock(ctx context.Context, actorID, companyID, targetID string) error {
	a, b, missing, err := p.portActorTargetRead(ctx, actorID, companyID, targetID)
	if err != nil {
		return err
	}
	if missing {
		return nil
	}
	if err := p.s.unblockPair(ctx, a, b); err != nil {
		return err
	}
	p.s.forgetDirect(ctx, a, b)
	return nil
}

// ValidateChatGroupManager: actor phải còn quyền Chat, có danh tính Chat và là owner/admin đang hoạt động của
// nhóm Chat group chưa giải tán. Chỉ kiểm tra, không sửa dữ liệu Chat.
func (p *RelationPort) ValidateChatGroupManager(ctx context.Context, a *actor.Actor, companyID string, conversationID int64) error {
	if a == nil {
		return contracts.ErrChatGroupForbidden
	}
	if conversationID <= 0 {
		return contracts.ErrChatGroupNotFound
	}
	row, err := p.portAccount(ctx, jsval.Str(a.UID), companyID)
	if err != nil {
		if err == contracts.ErrFriendUnavailable || err == contracts.ErrFriendNotFound {
			return contracts.ErrChatGroupUnavailable
		}
		return err
	}
	if jsval.Str(row.Val("cong_ty_id")) != normPortID(companyID) && jsval.Str(row.Val("role")) != "super" {
		return contracts.ErrChatGroupUnavailable
	}
	ok, err := p.s.dezonAllowed(ctx, a)
	if err != nil {
		return err
	}
	if !ok {
		return contracts.ErrChatGroupForbidden
	}
	pool, err := p.s.pool()
	if err != nil {
		return err
	}
	var actorChat int64
	if err := pool.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, normPortID(jsval.Str(a.UID))).Scan(&actorChat); err != nil {
		if noRows(err) {
			return contracts.ErrChatGroupUnavailable
		}
		return err
	}
	var typ string
	var disbanded *string
	if err := pool.QueryRow(ctx, `select conversation_type, disbanded_at::text from chat_conversations where id = $1`, conversationID).Scan(&typ, &disbanded); err != nil {
		if noRows(err) {
			return contracts.ErrChatGroupNotFound
		}
		return err
	}
	if typ != "group" || disbanded != nil {
		return contracts.ErrChatGroupNotFound
	}
	var one int
	if err := pool.QueryRow(ctx, `select 1 from chat_conversation_members
		where conversation_id = $1 and user_id = $2 and left_at is null and member_role in ('owner', 'admin')`,
		conversationID, actorChat).Scan(&one); err != nil {
		if noRows(err) {
			return contracts.ErrChatGroupForbidden
		}
		return err
	}
	return nil
}

// ListManagedChatGroups không tạo phiên Chat/identity và chỉ liệt kê nhóm actor đang quản trị.
func (p *RelationPort) ListManagedChatGroups(ctx context.Context, a *actor.Actor, companyID string) ([]contracts.ChatGroup, error) {
	if a == nil {
		return nil, contracts.ErrChatGroupForbidden
	}
	ok, err := p.s.dezonAllowed(ctx, a)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, contracts.ErrChatGroupForbidden
	}
	uid, err := p.portActorChat(ctx, jsval.Str(a.UID), companyID)
	if err != nil {
		if err == contracts.ErrFriendUnavailable || err == contracts.ErrFriendNotFound {
			return nil, contracts.ErrChatGroupUnavailable
		}
		return nil, err
	}
	pool, err := p.s.pool()
	if err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, `select c.id::text, coalesce(nullif(trim(c.name), ''), 'Nhóm Chat')
		from chat_conversations c join chat_conversation_members m on m.conversation_id = c.id
		where m.user_id = $1 and m.left_at is null and m.member_role in ('owner', 'admin')
		and c.conversation_type = 'group' and c.disbanded_at is null order by lower(c.name), c.id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []contracts.ChatGroup{}
	for rows.Next() {
		var group contracts.ChatGroup
		if err := rows.Scan(&group.ID, &group.Name); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}
