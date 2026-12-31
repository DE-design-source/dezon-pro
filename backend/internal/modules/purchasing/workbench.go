package purchasing

import (
	"context"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// workbenchPendingRepo: truy vấn chuyên biệt cho hàng chờ Workbench (tùy chọn, không thêm vào Repository để không phá
// fake/golden của module nguồn). Chỉ đọc đơn/phiếu Chờ duyệt với cột tối thiểu, cap limit+1.
type workbenchPendingRepo interface {
	WorkbenchPendingOrders(ctx context.Context, projects []string, limit int) ([]*omap.Map, error)
	WorkbenchPendingProposals(ctx context.Context, projects []string, limit int) ([]*omap.Map, error)
}

func workbenchPurchasePage(canMuaHang bool) *omap.Map {
	if canMuaHang {
		return omap.Of("kind", "page", "path", "/mua-hang", "label", "Mở Mua hàng")
	}
	return omap.Of("kind", "page", "path", "/cai-dat?tab=qs-yeucau", "label", "Mở Yêu cầu mua hàng")
}

func (s *Service) workbenchCanMuaHangPage(ctx context.Context, a *actor.Actor) (bool, error) {
	if s.access == nil {
		return true, nil
	}
	if a == nil {
		return false, nil
	}
	return s.access.Can(ctx, a, "muahang", "", "view")
}

func (s *Service) workbenchCanQSView(ctx context.Context, a *actor.Actor) (bool, error) {
	if s.access == nil {
		return true, nil
	}
	if a == nil {
		return false, nil
	}
	return s.access.Can(ctx, a, "qs", "muahang", "view")
}

func workbenchRecordDest(path, label string) *omap.Map {
	return omap.Of("kind", "record", "path", path, "label", label)
}

func containsWB(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// WorkbenchApprovals: đơn mua hàng / phiếu đề xuất đang "Chờ duyệt" cho hàng chờ xử lý.
// Cổng: Admin (đúng RequireAdmin của nguồn) + quyền view + approve ở cổng Mua hàng (accMua).
// Chỉ đọc cột tối thiểu qua truy vấn pending/cap limit+1; không trả giá, chứng từ, items, ghi chú.
func (s *Service) WorkbenchApprovals(ctx context.Context, a *actor.Actor, q contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
	result := contracts.WorkbenchReadResult{Rows: []*omap.Map{}, Coverage: "unknown"}
	if a == nil {
		return result, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !jsval.Truthy(tenant.TenantID(ctx)) {
		return result, apperr.E(403, "Chưa xác định được công ty hiện hành", "TENANT_REQUIRED")
	}
	if err := s.accGate(ctx, a, "view", "Mua hàng", accMua); err != nil {
		return result, err
	}
	if !a.IsAdmin() {
		return result, apperr.Forbidden("Tài khoản không có quyền duyệt ở Mua hàng")
	}
	if err := s.accGate(ctx, a, "approve", "Mua hàng", accMua); err != nil {
		return result, err
	}
	wrepo, ok := s.repo.(workbenchPendingRepo)
	if !ok {
		return result, apperr.New("Chưa nối truy vấn hàng chờ Mua hàng")
	}
	if s.projs == nil {
		return result, apperr.New("Chưa nối bộ đọc dự án được thấy")
	}
	briefs, supplier, err := s.projs.VisibleProjects(ctx, a)
	if err != nil {
		return result, err
	}
	coverageUnknown := supplier
	visible := map[string]bool{}
	var projectFilter []string
	if supplier {
		projectFilter = make([]string, 0, len(briefs))
	}
	for _, p := range briefs {
		if p.MaDA == "" {
			continue
		}
		if !visible[p.MaDA] {
			visible[p.MaDA] = true
			if supplier {
				projectFilter = append(projectFilter, p.MaDA)
			}
		}
	}
	canPage, err := s.workbenchCanMuaHangPage(ctx, a)
	if err != nil {
		return result, err
	}
	qsView, err := s.workbenchCanQSView(ctx, a)
	if err != nil {
		return result, err
	}
	result.Destination = workbenchPurchasePage(canPage)

	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	fetch := limit + 1
	orders, err := wrepo.WorkbenchPendingOrders(ctx, projectFilter, fetch)
	if err != nil {
		return result, err
	}
	proposals, err := wrepo.WorkbenchPendingProposals(ctx, projectFilter, fetch)
	if err != nil {
		if !dxThieuBang(err) {
			return result, err
		}
		proposals = nil
		// Thiếu bảng đề xuất: chưa chứng minh được toàn bộ hàng chờ.
		coverageUnknown = true
	}

	type item struct {
		code, kind, title, project, sent string
		t                                time.Time
		okTime                           bool
	}
	items := make([]item, 0, len(orders)+len(proposals))
	bad := false
	parseSent := func(v any) (time.Time, bool) {
		s := jsval.Trim(jsval.Str(jsval.Or(v, "")))
		if s == "" {
			return time.Time{}, false
		}
		if t, e := time.Parse(time.RFC3339Nano, s); e == nil {
			return t, true
		}
		return time.Time{}, false
	}
	addRows := func(rows []*omap.Map, order bool) {
		for _, r := range rows {
			if r == nil {
				bad = true
				continue
			}
			var code, project, loai string
			if order {
				code, project = jsval.Trim(jsval.Str(r.Val("ma_don"))), jsval.Trim(jsval.Str(r.Val("ma_du_an")))
			} else {
				code, loai, project = jsval.Trim(jsval.Str(r.Val("ma_de_xuat"))), jsval.Str(r.Val("loai")), jsval.Trim(jsval.Str(r.Val("ma_du_an")))
			}
			if code == "" || (supplier && (project == "" || (len(projectFilter) > 0 && !containsWB(projectFilter, project)))) {
				bad = true
				continue
			}
			var kind, title string
			if order {
				kind, title = "purchaseOrder", "Đơn mua hàng "+code
			} else {
				switch loai {
				case "ck":
					kind, title = "purchaseProposal", "Đề xuất chiết khấu "+code
				case "tt":
					kind, title = "purchaseProposal", "Đề xuất thanh toán "+code
				default:
					bad = true
					continue
				}
			}
			t, tok := parseSent(r.Val("ngay_gui"))
			if !tok {
				bad = true
			}
			items = append(items, item{code: code, kind: kind, title: title, project: project, sent: jsval.Str(r.Val("ngay_gui")), t: t, okTime: tok})
		}
	}
	addRows(orders, true)
	addRows(proposals, false)
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.okTime != b.okTime {
			return a.okTime
		}
		if a.okTime && !a.t.Equal(b.t) {
			return a.t.Before(b.t)
		}
		if a.sent != b.sent {
			return a.sent < b.sent
		}
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		return a.code < b.code
	})
	coverage := "complete"
	if bad || coverageUnknown {
		// Tài khoản bị giới hạn dự án hoặc có dòng hỏng: không chứng minh đủ toàn bộ phạm vi.
		coverage = "unknown"
	}
	if len(items) > limit {
		items = items[:limit]
		if coverage == "complete" {
			coverage = "truncated"
		}
	}
	for _, it := range items {
		var dest *omap.Map
		if it.kind == "purchaseOrder" {
			if qsView && it.project != "" && visible[it.project] && !strings.HasPrefix(it.project, "__") {
				dest = workbenchRecordDest("/qs?da="+jsval.EncodeURIComponent(it.project)+"&tab=muahang&po="+jsval.EncodeURIComponent(it.code), "Mở đơn mua hàng")
			} else {
				dest = workbenchRecordDest("/cai-dat?tab=qs-yeucau&review=pur&order="+jsval.EncodeURIComponent(it.code), "Mở đơn mua hàng")
			}
		} else if qsView && it.project != "" && visible[it.project] && !strings.HasPrefix(it.project, "__") {
			dest = workbenchRecordDest("/qs?da="+jsval.EncodeURIComponent(it.project)+"&tab=muahang&dx="+jsval.EncodeURIComponent(it.code), "Mở đề xuất mua hàng")
		} else {
			dest = workbenchRecordDest("/cai-dat?tab=qs-yeucau&dx="+jsval.EncodeURIComponent(it.code), "Mở đề xuất mua hàng")
		}
		result.Rows = append(result.Rows, omap.Of("source", "purchasing", "sourceId", it.code, "kind", it.kind,
			"title", it.title, "status", ttChoDuyet, "statusLabel", ttChoDuyet, "destination", dest))
	}
	result.Coverage = coverage
	return result, nil
}
