package materials

import (
	"context"
	"encoding/json"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Danh sách chờ lưu của màn Nhập dữ liệu (phiếu IT #60, chỉ bản Go): mỗi tài khoản 1 dòng nhap_cho (migration 0064),
// giao diện ghi đè cả danh sách mỗi khi thay đổi. nhap_cho nằm trong TenantTables nên tự lọc / gắn công ty của phiên.
const (
	maxDraftItems = 2000
	maxDraftBytes = 20 << 20
)

// draftOwner: tài khoản sở hữu danh sách; super không gắn công ty thì không có chỗ lưu (trả rỗng, bỏ qua khi ghi).
func draftOwner(ctx context.Context, a *actor.Actor) (string, bool) {
	if a == nil || a.U == "" || !jsval.Truthy(tenant.TenantID(ctx)) {
		return "", false
	}
	return a.U, true
}

// GetImportDraft -> {items, updatedAt}.
func (s *Service) GetImportDraft(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	u, ok := draftOwner(ctx, a)
	if !ok || s.db == nil {
		return omap.Of("items", []any{}, "updatedAt", nil), nil
	}
	rows, err := s.db.Select(ctx, "nhap_cho", database.SelectOpt{Filter: database.Eq("nguoi_dung", u), Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return omap.Of("items", []any{}, "updatedAt", nil), nil
	}
	items := rows[0].Val("du_lieu")
	if jsval.AsArray(items) == nil {
		items = []any{}
	}
	return omap.Of("items", items, "updatedAt", rows[0].Val("cap_nhat")), nil
}

// SaveImportDraft: ghi đè danh sách của tài khoản -> {count, updatedAt}.
func (s *Service) SaveImportDraft(ctx context.Context, a *actor.Actor, items any) (*omap.Map, error) {
	list := jsval.AsArray(items)
	if list == nil {
		if items != nil && !jsval.IsUndefined(items) {
			return nil, apperr.BadRequest("items phải là mảng")
		}
		list = []any{}
	}
	if len(list) > maxDraftItems {
		return nil, apperr.BadRequest("Danh sách chờ quá dài (tối đa 2000 dòng) — lưu bớt vào Database trước")
	}
	if b, err := json.Marshal(list); err != nil || len(b) > maxDraftBytes {
		return nil, apperr.BadRequest("Danh sách chờ quá lớn để đồng bộ (tối đa 20 MB)")
	}
	u, ok := draftOwner(ctx, a)
	if !ok || s.db == nil {
		return omap.Of("count", float64(len(list)), "updatedAt", nil), nil
	}
	now := jsval.NowISO()
	row := omap.Of("du_lieu", list, "so_dong", float64(len(list)), "cap_nhat", now)
	upd, err := s.db.Update(ctx, "nhap_cho", database.Eq("nguoi_dung", u), row)
	if err != nil {
		return nil, err
	}
	if len(upd) == 0 {
		if _, err := s.db.InsertOne(ctx, "nhap_cho", row.Set("nguoi_dung", u)); err != nil {
			return nil, err
		}
	}
	return omap.Of("count", float64(len(list)), "updatedAt", now), nil
}
