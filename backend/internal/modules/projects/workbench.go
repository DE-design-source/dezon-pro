package projects

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func workbenchProjectEditDest(maDA, ycID string) *omap.Map {
	return omap.Of("kind", "record",
		"path", "/qs?da="+jsval.EncodeURIComponent(maDA)+"&tab=dsduan&yc="+jsval.EncodeURIComponent(ycID),
		"label", "Mở yêu cầu sửa dự án")
}

func workbenchProjectPage() *omap.Map {
	return omap.Of("kind", "page", "path", "/qs", "label", "Mở QS")
}

// workbenchCanViewDsduan: trang đích /qs?tab=dsduan cần cả quyền xem tab dự án (qs/duan - qsCan) và tab danh sách dự án
// (qs/dsduan - canTab) theo đúng cổng FE; chưa nối Access (test golden) coi như không chặn thêm.
func (s *Service) workbenchCanViewDsduan(ctx context.Context, a *actor.Actor) (bool, error) {
	if s.access == nil {
		return true, nil
	}
	if a == nil {
		return false, nil
	}
	for _, tab := range []string{"duan", "dsduan"} {
		ok, err := s.access.Can(ctx, a, "qs", tab, "view")
		if err != nil || !ok {
			return ok, err
		}
	}
	return true, nil
}

// WorkbenchApprovals: hàng chờ duyệt yêu cầu sửa thông tin dự án (projectEdit) qua đúng cổng Projects hiện có.
// Cần quyền duyệt sửa dự án (admin / super / da_duyet) + quyền xem tab dsduan; chỉ trả các dự án trong phạm vi được xem
// (bỏ hẳn tên/đích của dự án ngoài quyền), payload tối thiểu WorkRef, không trả changes/oldValues/lý do.
func (s *Service) WorkbenchApprovals(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	result := contracts.WorkbenchReadResult{Rows: []*omap.Map{}, Coverage: "unknown"}
	if a == nil {
		return result, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !jsval.Truthy(tenant.TenantID(ctx)) {
		return result, apperr.E(403, "Chưa xác định được công ty hiện hành", "TENANT_REQUIRED")
	}
	if err := s.needDB(); err != nil {
		return result, err
	}
	duyet, err := s.CanApproveEdit(ctx, a)
	if err != nil {
		return result, err
	}
	if !duyet {
		return result, apperr.Forbidden("Tài khoản không có quyền duyệt sửa dự án")
	}
	viewOK, err := s.workbenchCanViewDsduan(ctx, a)
	if err != nil {
		return result, err
	}
	if !viewOK {
		return result, apperr.Forbidden("Tài khoản không có quyền xem Danh sách dự án")
	}
	if s.repo == nil {
		return result, apperr.New("Chưa nối database")
	}
	briefs, supplier, err := s.VisibleProjects(ctx, a)
	if err != nil {
		return result, err
	}
	visible := map[string]bool{}
	codes := make([]string, 0, len(briefs))
	for _, p := range briefs {
		if p.MaDA == "" || strings.HasPrefix(p.MaDA, "__") {
			continue
		}
		if !visible[p.MaDA] {
			visible[p.MaDA] = true
			codes = append(codes, p.MaDA)
		}
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	coverageUnknown := supplier || len(briefs) >= 2000
	result.Destination = workbenchProjectPage()
	if len(codes) == 0 {
		if coverageUnknown {
			result.Coverage = "unknown"
		} else {
			result.Coverage = "complete"
		}
		return result, nil
	}
	rows, err := s.db.Select(ctx, tblYcSua, database.SelectOpt{
		Select:   "id,ma_du_an,ten_du_an,status",
		TextCols: []string{"id"},
		Filter:   database.Eq("status", "pending") + "&ma_du_an=in.(" + quotedIn(codes) + ")",
		Order:    "created_at.asc,id.asc",
		Limit:    limit + 1,
	})
	if err != nil {
		return result, ycErr(err)
	}
	bad := false
	kept := make([]*omap.Map, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			bad = true
			continue
		}
		id := jsval.Trim(jsval.Str(r.Val("id")))
		ma := jsval.Trim(jsval.Str(r.Val("ma_du_an")))
		if id == "" || ma == "" || !visible[ma] {
			bad = true
			continue
		}
		ten := jsval.Trim(jsval.Str(r.Val("ten_du_an")))
		if ten == "" {
			ten = ma
		}
		kept = append(kept, omap.Of("source", "qs", "sourceId", id, "kind", "projectEdit",
			"title", "Yêu cầu sửa thông tin dự án "+ten, "status", "pending", "statusLabel", "Chờ duyệt",
			"destination", workbenchProjectEditDest(ma, id)))
	}
	coverage := "complete"
	if bad || coverageUnknown {
		coverage = "unknown"
	}
	if len(kept) > limit {
		kept = kept[:limit]
		if coverage == "complete" {
			coverage = "truncated"
		}
	}
	result.Rows = kept
	result.Coverage = coverage
	return result, nil
}
