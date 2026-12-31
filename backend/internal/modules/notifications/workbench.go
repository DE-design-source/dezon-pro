package notifications

import (
	"context"
	"regexp"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var workbenchRefID = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)

func (s *Service) WorkbenchNotifications(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	if err := needActor(a); err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 10
	}
	rows, err := s.repo.WorkbenchByUser(ctx, uidOf(a), limit+1)
	if err != nil {
		return contracts.WorkbenchReadResult{}, err
	}
	result := contracts.WorkbenchReadResult{
		Rows: []*omap.Map{},
		// Không định tuyến theo refId sang trang khác công ty; đích page mở khối thông báo trong Bàn làm việc.
		Coverage:    "complete",
		Destination: omap.Of("kind", "page", "path", "/ban-lam-viec?tab=overview", "label", "Mở Bàn làm việc"),
	}
	if len(rows) > limit {
		rows, result.Coverage = rows[:limit], "truncated"
	}
	for _, row := range rows {
		createdAt, err := time.Parse(time.RFC3339Nano, jsval.AsString(row.Val("created_at")))
		if err != nil {
			return contracts.WorkbenchReadResult{}, err
		}
		// Chỉ dựng đích allowlist trong công ty hiệu lực và khi có quyền vào màn nguồn.
		// Màn nguồn tiếp tục kiểm tra phạm vi của bản ghi khi mở.
		var destination any
		company := tenant.TenantID(ctx)
		if jsval.Truthy(company) && jsval.Truthy(row.Val("cong_ty_id")) && jsval.Str(company) == jsval.Str(row.Val("cong_ty_id")) {
			kind := jsval.AsString(row.Val("kind"))
			ref := jsval.Str(row.Val("ref_id"))
			switch {
			case kind == "sp_cho_duyet" && a.IsAdmin():
				destination = omap.Of("kind", "page", "path", "/cai-dat?tab=qs-yeucau&review=sprv", "label", "Mở sản phẩm chờ duyệt")
			case workbenchRefID.MatchString(ref) && (kind == "it_ticket" || kind == "kd_assign"):
				module, tab, path, label := "it", "main", "/it?ticket="+ref+"&from=workbench", "Mở ticket"
				if kind == "kd_assign" {
					module, tab, path, label = "kinhdoanh", "pipeline", "/kinh-doanh?lead="+ref, "Mở khách hàng"
				}
				allowed := a.IsSuper()
				if !allowed && s.access != nil {
					var checkErr error
					allowed, checkErr = s.access.Can(ctx, a, module, tab, "view")
					if checkErr != nil {
						return contracts.WorkbenchReadResult{}, checkErr
					}
				}
				if allowed {
					destination = omap.Of("kind", "record", "path", path, "label", label)
				}
			}
		}
		result.Rows = append(result.Rows, omap.Of(
			"id", jsval.Str(row.Val("id")), "title", row.Val("title"), "createdAt", createdAt.UTC().Format(time.RFC3339Nano),
			"isRead", row.Val("is_read") == true, "destination", destination,
		))
	}
	return result, nil
}
