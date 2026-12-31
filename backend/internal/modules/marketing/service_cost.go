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

const (
	maxCost  = 1e10
	maxCosts = 100 // số khoản mỗi việc
)

// costLabels: các loại khoản phát sinh (COST_LABELS ở giao diện).
var costLabels = []string{"Booking diễn viên", "Booking quay chụp", "CTV dựng video", "Thuê địa điểm", "Khác"}

var (
	errCostRight = apperr.Forbidden("Chỉ người của việc, người giao việc hoặc Head được ghi chi phí phát sinh")
	errDropCost  = apperr.Forbidden("Chỉ người đã ghi, người giao việc hoặc Head được xóa khoản này")
	errCostGone  = apperr.E(409, "Khoản này không còn, có thể vừa được người khác xóa")
)

func sameUser(a *actor.Actor, id any) bool {
	uid := jsval.Str(a.UID)
	return uid != "" && strings.EqualFold(uid, jsval.Str(id))
}

// ownsCosts: Head hoặc người giao việc, xoá được mọi khoản của việc.
func (s *Service) ownsCosts(ctx context.Context, a *actor.Actor, task *omap.Map) (bool, error) {
	if sameUser(a, task.Val("nguoi_tao")) {
		return true, nil
	}
	return s.canManage(ctx, a)
}

func costText(x *omap.Map) string {
	return jsval.Str(x.Val("khoan")) + " " + jsval.FormatVN(jsval.ToNumber(x.Val("so_tien"))) + " đ"
}

// AddCost: ghi 1 khoản phát sinh, ở mọi trạng thái, không cần duyệt. body = {label (một trong costLabels), amount}. updatedAt của việc không đổi
// để người đang sửa việc không bị báo bản cũ. -> chi tiết việc.
func (s *Service) AddCost(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	label, _ := text(body, "label")
	if !slices.Contains(costLabels, label) {
		return nil, apperr.BadRequest("Khoản phát sinh không hợp lệ")
	}
	amount, ok := body.Val("amount").(float64)
	if !ok || amount < 1 || amount > maxCost || amount != math.Trunc(amount) {
		return nil, apperr.BadRequest("Số tiền phải là số nguyên từ 1 đến 10 tỷ")
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		if !isMember(people, jsval.Str(a.UID)) {
			if ok, err := s.ownsCosts(ctx, a, task); err != nil {
				return err
			} else if !ok {
				return errCostRight
			}
		}
		costs, err := s.repo.Costs(ctx, id)
		if err != nil {
			return err
		}
		if len(costs) >= maxCosts {
			return apperr.BadRequest("Mỗi việc tối đa 100 khoản phát sinh")
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		row := omap.Of("cong_viec_id", task.Val("id"), "khoan", label, "so_tien", amount, "nguoi_tao", actorID(a), "ten_nguoi_tao", name, "ngay_tao", s.nowISO())
		if err := s.repo.InsertCost(ctx, row); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "thêm phát sinh "+costText(row))
	})
}

// RemoveCost: xoá 1 khoản của việc: người đã ghi khoản đó, người giao việc hoặc Head. Khoản không có trong việc -> 409. -> chi tiết việc.
func (s *Service) RemoveCost(ctx context.Context, a *actor.Actor, rawID, costID string) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	return s.locked(ctx, a, rawID, func(ctx context.Context, id float64, task *omap.Map) error {
		costs, err := s.repo.Costs(ctx, id)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(costs, func(x *omap.Map) bool { return jsval.Str(x.Val("id")) == costID })
		if i < 0 {
			return errCostGone
		}
		if !sameUser(a, costs[i].Val("nguoi_tao")) {
			if ok, err := s.ownsCosts(ctx, a, task); err != nil {
				return err
			} else if !ok {
				return errDropCost
			}
		}
		if err := s.repo.RemoveCost(ctx, costs[i].Val("id")); err != nil {
			return err
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "xóa phát sinh "+costText(costs[i]))
	})
}

// costsOut: các khoản phát sinh, cũ trước: [{id, label, amount, by, at, canRemove}]. owner = a xoá được mọi khoản.
func costsOut(a *actor.Actor, rows []*omap.Map, users map[string]*omap.Map, owner bool) []any {
	out := make([]any, len(rows))
	for i, x := range rows {
		out[i] = omap.Of("id", x.Val("id"), "label", jsval.Str(x.Val("khoan")), "amount", jsval.ToNumber(x.Val("so_tien")),
			"by", personOut(x.Val("nguoi_tao"), x.Val("ten_nguoi_tao"), users), "at", jsval.Str(x.Val("ngay_tao")),
			"canRemove", owner || sameUser(a, x.Val("nguoi_tao")))
	}
	return out
}
