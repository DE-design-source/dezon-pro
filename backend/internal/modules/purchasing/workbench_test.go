package purchasing

import (
	"context"
	"sort"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type wbPurchRepo struct {
	*fakeRepo
	wbOrders, wbProposals []*omap.Map
}

func wbPendingRows(rows []*omap.Map, projects []string, limit int) []*omap.Map {
	if projects != nil && len(projects) == 0 {
		return []*omap.Map{}
	}
	in := map[string]bool{}
	for _, p := range projects {
		in[p] = true
	}
	out := []*omap.Map{}
	for _, r := range rows {
		if jsval.Str(r.Val("trang_thai")) != ttChoDuyet {
			continue
		}
		if projects != nil && !in[jsval.Str(r.Val("ma_du_an"))] {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := jsval.Str(out[i].Val("ngay_gui")), jsval.Str(out[j].Val("ngay_gui"))
		if a != b {
			if a == "" {
				return false
			}
			if b == "" {
				return true
			}
			return a < b
		}
		return jsval.ToNumber(out[i].Val("id")) < jsval.ToNumber(out[j].Val("id"))
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (r *wbPurchRepo) WorkbenchPendingOrders(_ context.Context, projects []string, limit int) ([]*omap.Map, error) {
	if r.failOrder != nil {
		return nil, r.failOrder
	}
	return wbPendingRows(r.wbOrders, projects, limit), nil
}

func (r *wbPurchRepo) WorkbenchPendingProposals(_ context.Context, projects []string, limit int) ([]*omap.Map, error) {
	if r.failList != nil {
		return nil, r.failList
	}
	return wbPendingRows(r.wbProposals, projects, limit), nil
}

func wbOrder(code, project, status, sent string) *omap.Map {
	return omap.Of("id", 1.0, "ma_don", code, "ma_du_an", project, "ten_du_an", "Dự án "+project, "nha_cung_cap", "NCC bí mật",
		"trang_thai", status, "ngay_gui", sent, "ghi_chu", "ghi chú nội bộ bí mật", "tong_cong", 123456.0, "so_sp", 3.0)
}

func wbProposal(code, loai, project, status, sent string) *omap.Map {
	return omap.Of("id", 1.0, "ma_de_xuat", code, "loai", loai, "ma_du_an", project, "ten_du_an", "Dự án "+project,
		"nha_cung_cap", "NCC bí mật", "trang_thai", status, "ngay_gui", sent, "ghi_chu", "ghi chú nội bộ bí mật", "tong_cong", 999999.0)
}

func TestWorkbenchApprovalsPurchasingGatesQueueLinksAndPrivacy(t *testing.T) {
	repo := &wbPurchRepo{
		fakeRepo: &fakeRepo{},
		wbOrders: []*omap.Map{
			wbOrder("MH-2", "DA-1", ttChoDuyet, "2026-12-29T01:00:00Z"),
			wbOrder("MH-1", "DA-2", ttChoDuyet, "2026-12-28T01:00:00Z"),
			wbOrder("MH-3", "", ttChoDuyet, "2026-12-28T00:00:00Z"),
			wbOrder("MH-DONE", "DA-1", ttDaDuyet, "2026-12-27T00:00:00Z"),
			wbOrder("MH-REJ", "DA-1", ttTuChoi, "2026-12-27T01:00:00Z"),
		},
		wbProposals: []*omap.Map{
			wbProposal("CK-2", "ck", "DA-1", ttChoDuyet, "2026-12-29T02:00:00Z"),
			wbProposal("TT-2", "tt", "DA-2", ttChoDuyet, "2026-12-27T02:00:00Z"),
			wbProposal("CK-DONE", "ck", "DA-1", ttDaDuyet, "2026-12-26T00:00:00Z"),
		},
	}
	s := New(Deps{Repo: repo, Access: legacyAccess{}, Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}, {MaDA: "DA-2"}}}})
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "admin", CongTyID: "ct-1"})
	admin := &actor.Actor{UID: "u1", U: "admin", R: "admin", CT: "ct-1"}

	res, err := s.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if res.Coverage != "complete" || len(res.Rows) != 5 {
		t.Fatalf("rows=%d coverage=%q", len(res.Rows), res.Coverage)
	}
	if res.Destination == nil || res.Destination.Val("kind") != "page" || res.Destination.Val("path") != "/mua-hang" || res.Destination.Val("label") != "Mở Mua hàng" {
		t.Fatalf("đích trang: %v", res.Destination)
	}
	if res.Rows[0].Val("sourceId") != "TT-2" {
		t.Errorf("phải xếp mục chờ cũ trước: %v", res.Rows[0].Val("sourceId"))
	}
	byID := map[string]*omap.Map{}
	for _, r := range res.Rows {
		byID[jsval.Str(r.Val("sourceId"))] = r
		keys := strings.Join(r.Keys(), ",")
		if keys != "source,sourceId,kind,title,status,statusLabel,destination" {
			t.Errorf("lộ trường ngoài hợp đồng: %s", keys)
		}
		if strings.Contains(mustJSONWB(r), "NCC") || strings.Contains(mustJSONWB(r), "123456") || strings.Contains(mustJSONWB(r), "999999") ||
			strings.Contains(mustJSONWB(r), "ghi chú") || strings.Contains(mustJSONWB(r), "items") {
			t.Errorf("lộ giá/chứng từ/body: %s", mustJSONWB(r))
		}
	}
	if byID["MH-2"] == nil || byID["MH-2"].Val("kind") != "purchaseOrder" || byID["MH-2"].Val("source") != "purchasing" ||
		byID["MH-2"].Val("status") != "Chờ duyệt" || byID["MH-2"].Val("statusLabel") != "Chờ duyệt" {
		t.Errorf("đơn mua hàng: %v", byID["MH-2"])
	}
	if d := jsval.AsMap(byID["MH-2"].Val("destination")); d == nil || d.Val("kind") != "record" || d.Val("path") != "/qs?da=DA-1&tab=muahang&po=MH-2" || d.Val("label") != "Mở đơn mua hàng" {
		t.Errorf("đích đơn: %v", byID["MH-2"].Val("destination"))
	}
	if byID["CK-2"].Val("kind") != "purchaseProposal" || byID["CK-2"].Val("title") != "Đề xuất chiết khấu CK-2" {
		t.Errorf("đề xuất CK: %v", byID["CK-2"])
	}
	if d := jsval.AsMap(byID["CK-2"].Val("destination")); d == nil || d.Val("path") != "/qs?da=DA-1&tab=muahang&dx=CK-2" || d.Val("label") != "Mở đề xuất mua hàng" {
		t.Errorf("đích đề xuất: %v", byID["CK-2"].Val("destination"))
	}
	if byID["TT-2"].Val("title") != "Đề xuất thanh toán TT-2" ||
		byID["MH-3"].Val("destination").(*omap.Map).Val("path") != "/cai-dat?tab=qs-yeucau&review=pur&order=MH-3" {
		t.Errorf("đề xuất TT / đơn thiếu dự án: %v %v", byID["TT-2"], byID["MH-3"])
	}
	if byID["MH-DONE"] != nil || byID["MH-REJ"] != nil || byID["CK-DONE"] != nil {
		t.Errorf("chỉ mục Chờ duyệt mới vào hàng chờ")
	}

	// Thiếu admin / thiếu approve / thiếu view ở nguồn -> 403 (không lộ mục).
	staff := &actor.Actor{UID: "u2", U: "nv", R: "staff", CT: "ct-1"}
	staffSvc := New(Deps{Repo: repo, Access: legacyAccess{perms: "boc", grant: omap.Of("muahang", omap.Of("main", []any{"view", "approve"}))},
		Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}}}})
	if _, err := staffSvc.WorkbenchApprovals(ctx, staff, contracts.WorkbenchQuery{Limit: 20}); statusWB(err) != 403 {
		t.Errorf("nhân viên dù có approve cũng không qua cổng Admin của nguồn: %v", err)
	}
	noApprove := New(Deps{Repo: repo, Access: legacyAccess{grant: omap.Of("muahang", omap.Of("main", []any{"view"}))},
		Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}}}})
	if _, err := noApprove.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20}); statusWB(err) != 403 {
		t.Errorf("admin thiếu approve phải 403: %v", err)
	}
	noView := New(Deps{Repo: repo, Access: legacyAccess{grant: omap.Of("muahang", omap.Of("main", []any{"approve"}))},
		Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}}}})
	if _, err := noView.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20}); statusWB(err) != 403 {
		t.Errorf("admin thiếu view phải 403: %v", err)
	}

	// Không có quyền trang /mua-hang (chỉ quyền QS > Mua hàng): đích nguồn fallback trang Cài đặt > Yêu cầu (admin đã chứng minh quyền).
	pageOnly := New(Deps{Repo: repo, Access: legacyAccess{grant: omap.Of("qs", omap.Of("muahang", []any{"view", "approve"}))},
		Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}, {MaDA: "DA-2"}}}})
	resPage, err := pageOnly.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if resPage.Destination == nil || resPage.Destination.Val("path") != "/cai-dat?tab=qs-yeucau" || resPage.Destination.Val("label") != "Mở Yêu cầu mua hàng" {
		t.Errorf("fallback đích trang: %v", resPage.Destination)
	}
	for _, r := range resPage.Rows {
		d := jsval.AsMap(r.Val("destination"))
		if d == nil || d.Val("kind") != "record" || (!strings.HasPrefix(d.Val("path").(string), "/cai-dat?tab=qs-yeucau&") &&
			!strings.HasPrefix(d.Val("path").(string), "/qs?da=")) {
			t.Errorf("đích record phải mở đúng phiếu: %v", r.Val("destination"))
		}
	}
	// Thiếu quyền QS > Mua hàng: đề xuất fallback đúng phiếu ở Cài đặt > Yêu cầu (admin đã chứng minh quyền).
	noQS := New(Deps{Repo: repo, Access: legacyAccess{grant: omap.Of("muahang", omap.Of("main", []any{"view", "approve"}))},
		Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}, {MaDA: "DA-2"}}}})
	resNoQS, err := noQS.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range resNoQS.Rows {
		if r.Val("kind") == "purchaseOrder" {
			if d := jsval.AsMap(r.Val("destination")); d == nil || !strings.HasPrefix(d.Val("path").(string), "/cai-dat?tab=qs-yeucau&review=pur&order=") {
				t.Errorf("thiếu quyền QS phải mở dòng đơn trong Cài đặt: %v", r.Val("destination"))
			}
		}
		if r.Val("kind") != "purchaseProposal" {
			continue
		}
		if d := jsval.AsMap(r.Val("destination")); d == nil || !strings.HasPrefix(d.Val("path").(string), "/cai-dat?tab=qs-yeucau&dx=") {
			t.Errorf("thiếu quyền QS phải fallback Cài đặt > Yêu cầu: %v", r.Val("destination"))
		}
	}

	// Tài khoản NCC bị giới hạn dự án: bỏ đơn/phiếu ngoài phạm vi, kể cả không gắn dự án; coverage unknown.
	repoNCC := &wbPurchRepo{fakeRepo: &fakeRepo{}, wbOrders: repo.wbOrders, wbProposals: repo.wbProposals}
	sNCC := New(Deps{Repo: repoNCC, Access: legacyAccess{}, Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}}, supplier: true}})
	resNCC, err := sNCC.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if resNCC.Coverage != "unknown" || len(resNCC.Rows) != 2 {
		t.Fatalf("phạm vi NCC: rows=%d coverage=%q", len(resNCC.Rows), resNCC.Coverage)
	}
	for _, r := range resNCC.Rows {
		if r.Val("sourceId") == "MH-3" || r.Val("sourceId") == "MH-1" || r.Val("sourceId") == "TT-2" {
			t.Errorf("lọt mục ngoài phạm vi dự án: %v", r.Val("sourceId"))
		}
	}

	// Trần sau lọc + dòng hỏng: cắt và báo truncated/unknown.
	repoBad := &wbPurchRepo{fakeRepo: &fakeRepo{}, wbOrders: []*omap.Map{
		wbOrder("", "DA-1", ttChoDuyet, "2026-12-26T00:00:00Z"),
		wbOrder("MH-OLD", "DA-1", ttChoDuyet, "2026-12-27T00:00:00Z"),
		wbOrder("MH-NEW", "DA-1", ttChoDuyet, "2026-12-29T00:00:00Z"),
	}}
	sBad := New(Deps{Repo: repoBad, Access: legacyAccess{}, Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA-1"}}}})
	one, err := sBad.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 1})
	if err != nil || len(one.Rows) != 1 || one.Rows[0].Val("sourceId") != "MH-OLD" || one.Coverage != "unknown" {
		t.Fatalf("trần/dòng hỏng: %+v %v", one, err)
	}

	// Thiếu bộ đọc dự án / thiếu tenant -> lỗi (không mở hàng chờ).
	sNoProj := New(Deps{Repo: repo, Access: legacyAccess{}})
	if _, err := sNoProj.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20}); err == nil {
		t.Error("thiếu bộ đọc dự án phải lỗi")
	}
	sNoRepo := New(Deps{Repo: &fakeRepo{}, Access: legacyAccess{}, Projects: duAnGia{}})
	if _, err := sNoRepo.WorkbenchApprovals(ctx, admin, contracts.WorkbenchQuery{Limit: 20}); err == nil {
		t.Error("repo chưa có truy vấn pending phải lỗi")
	}
	if _, err := s.WorkbenchApprovals(context.Background(), admin, contracts.WorkbenchQuery{Limit: 20}); err == nil {
		t.Error("thiếu tenant phải lỗi")
	}
}

func mustJSONWB(v any) string {
	b, _ := omap.MarshalString(v)
	return string(b)
}

func statusWB(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}
