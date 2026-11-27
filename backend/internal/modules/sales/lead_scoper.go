package sales

// N25: projects đọc phạm vi khách hàng qua contracts.LeadScoper để lọc / gộp các map theo id khách trong cài đặt công ty kdOptions.

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
)

var _ contracts.LeadScoper = (*Service)(nil)

// VisibleLeads: nil = không giới hạn; khác nil = tập id khách a được thấy (bản sao, nơi gọi sửa thoải mái).
func (s *Service) VisibleLeads(ctx context.Context, a *actor.Actor) (map[int64]bool, error) {
	m, err := s.leadScope(ctx, a)
	if err != nil || m == nil {
		return nil, err
	}
	out := make(map[int64]bool, len(m))
	for k, v := range m {
		if v {
			out[k] = true
		}
	}
	return out, nil
}
