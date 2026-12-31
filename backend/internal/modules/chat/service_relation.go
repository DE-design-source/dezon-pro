package chat

import (
	"context"

	"github.com/jackc/pgx/v5"

	"qspro-backend/internal/shared/contracts"
)

// canonPair: thứ tự chuẩn của cặp chat_users.id cho lịch sử chống auto-friend lúc onboarding.
func canonPair(a, b int64) (int64, int64) {
	if a > b {
		return b, a
	}
	return a, b
}

// recordFriendSuppression: ghi cặp đã từ chối / hủy / chặn để onboarding sau không tự kết bạn lại.
func recordFriendSuppression(ctx context.Context, tx pgx.Tx, a, b int64) error {
	if a == b || a <= 0 || b <= 0 {
		return nil
	}
	low, high := canonPair(a, b)
	_, err := tx.Exec(ctx, `insert into chat_friend_suppressions (user_low, user_high) values ($1, $2)
		on conflict (user_low, user_high) do nothing`, low, high)
	return err
}

// removePendingWithSuppress: xóa lời mời pending from -> to; nếu thực sự có dòng bị xóa thì ghi suppression.
func (s *Service) removePendingWithSuppress(ctx context.Context, from, to int64) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, pairKey(from, to)); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `delete from chat_friendships where user_id = $1 and friend_id = $2 and status = 'pending'`, from, to)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			return recordFriendSuppression(ctx, tx, from, to)
		}
		return nil
	})
}

// unfriendPair: xóa accepted hai chiều; có dòng bị xóa thì ghi suppression.
func (s *Service) unfriendPair(ctx context.Context, a, b int64) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, pairKey(a, b)); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `delete from chat_friendships where status = 'accepted'
			and ((user_id = $1 and friend_id = $2) or (user_id = $2 and friend_id = $1))`, a, b)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			return recordFriendSuppression(ctx, tx, a, b)
		}
		return nil
	})
}

// unblockPair: bỏ chặn a -> b; nếu có dòng blocked bị xóa thì giữ suppression cho onboarding.
func (s *Service) unblockPair(ctx context.Context, a, b int64) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, pairKey(a, b)); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `delete from chat_friendships where user_id = $1 and friend_id = $2 and status = 'blocked'`, a, b)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			return recordFriendSuppression(ctx, tx, a, b)
		}
		return nil
	})
}

// ensureRelationIdentity: Chat sở hữu việc tạo/lấy mapping chat_users cho một users.id hợp lệ khi Newsfeed thực hiện
// thao tác ghi quan hệ bạn bè. Không tạo token/thiết bị/phiên, không kiểm/cấp quyền Chat, không auto-friend, không ghép OTP.
// Identity mới có onboarding_pending = true để lần DezonLogin đầu tiên chạy onboarding đúng một lần.
func (s *Service) ensureRelationIdentity(ctx context.Context, qsID, expectCompany string, allowSuper bool) (int64, error) {
	qsID = normPortID(qsID)
	expectCompany = normPortID(expectCompany)
	if !reUUID.MatchString(qsID) || expectCompany == "" {
		return 0, contracts.ErrFriendNotFound
	}
	var out int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, "qs:"+qsID); err != nil {
			return err
		}
		var actualCo, role, fullName, username string
		var active bool
		err := tx.QueryRow(ctx, `select coalesce(company_id::text, ''), role, coalesce(full_name, ''), username, is_active
			from users where id = $1::uuid`, qsID).Scan(&actualCo, &role, &fullName, &username, &active)
		if noRows(err) {
			return contracts.ErrFriendNotFound
		}
		if err != nil {
			return err
		}
		actualCo = normPortID(actualCo)
		if !active || (actualCo != expectCompany && !(allowSuper && role == "super")) {
			return contracts.ErrFriendNotFound
		}
		if actualCo != "" {
			if err := xactLock(ctx, tx, "qsco:"+actualCo); err != nil {
				return err
			}
		}
		err = tx.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, qsID).Scan(&out)
		if err == nil {
			return nil
		}
		if !noRows(err) {
			return err
		}
		if !s.relationProvision {
			return contracts.ErrFriendUnavailable
		}
		name := dezonName(fullName, username)
		if err := tx.QueryRow(ctx, `insert into chat_users (qs_user_id, qs_company_id, display_name, onboarding_pending)
			values ($1::uuid, nullif($2, '')::uuid, $3, true) returning id`, qsID, actualCo, name).Scan(&out); err != nil {
			return err
		}
		return nil
	})
	return out, err
}
