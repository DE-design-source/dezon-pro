package sales

// contracts.LeadScopeManager (N25, sales -> users): subadmin bị giới hạn khách hàng không tạo / quản lý được tài khoản thấy
// nhiều khách hơn mình (không thì đặt lại mật khẩu rồi đăng nhập thay là vượt phạm vi).

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

var _ contracts.LeadScopeManager = (*Service)(nil)

// InheritLeadScope: creator đang bị giới hạn -> tài khoản mới newUID nhận đúng phạm vi của creator (công ty đang làm việc);
// không giới hạn -> không làm gì.
func (s *Service) InheritLeadScope(ctx context.Context, creator *actor.Actor, newUID string) error {
	mine, err := s.leadScope(ctx, creator)
	if err != nil || mine == nil {
		return err
	}
	defer reqcache.Forget(ctx, scopeCacheKey)
	_, err = s.repo.SaveLeadScope(ctx, newUID, omap.Of("khach_hang_ids", sortedIDs(mine, nil), "nguoi_sua", creator.U,
		"cap_nhat", s.nowISO()))
	return err
}

// LeadScopeWithin: a không bị giới hạn -> true; a bị giới hạn -> true khi targetUID cũng bị giới hạn và mọi khách (còn tồn tại)
// trong phạm vi của targetUID đều nằm trong phạm vi của a.
func (s *Service) LeadScopeWithin(ctx context.Context, a *actor.Actor, targetUID string) (bool, error) {
	mine, err := s.leadScope(ctx, a)
	if err != nil || mine == nil {
		return err == nil, err
	}
	row, err := s.repo.GetLeadScope(ctx, targetUID)
	if err != nil || row == nil {
		return false, err
	}
	extra := map[int64]bool{}
	for k := range idSet(row.Val("khach_hang_ids")) {
		if !mine[k] {
			extra[k] = true
		}
	}
	if len(extra) == 0 {
		return true, nil
	}
	// id khách đã xoá còn sót trong phạm vi của đích không tính
	leads, err := s.repo.ListLeads(ctx)
	if err != nil {
		return false, err
	}
	for _, l := range leads {
		if k, ok := leadKey(l.Val("id")); ok && extra[k] {
			return false, nil
		}
	}
	return true, nil
}
