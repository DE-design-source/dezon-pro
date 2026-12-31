package notifications

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchNotificationsContractAndCap(t *testing.T) {
	repo := &fakeRepo{rows: []*omap.Map{
		omap.Of("id", "10", "title", "A", "created_at", "2026-12-29T02:00:00Z", "is_read", false),
		omap.Of("id", "9", "title", "B", "created_at", "2026-12-29T01:00:00Z", "is_read", true),
		omap.Of("id", "8", "title", "C", "created_at", "2026-12-29T00:00:00Z", "is_read", false),
	}}
	s := &Service{repo: repo}
	a := &actor.Actor{UID: "u-1", U: "an", R: "staff", CT: "ct-1"}
	got, err := s.WorkbenchNotifications(context.Background(), a, contracts.WorkbenchQuery{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Rows) != 2 || got.Coverage != "truncated" {
		t.Fatalf("kết quả: %+v", got)
	}
	if got.Destination == nil || got.Destination.Val("kind") != "page" ||
		got.Destination.Val("path") != "/ban-lam-viec?tab=overview" || got.Destination.Val("label") != "Mở Bàn làm việc" {
		t.Fatalf("đích trang: %v", got.Destination)
	}
	row := got.Rows[0]
	if row.Val("id") != "10" || row.Val("title") != "A" || row.Val("isRead") != false || row.Val("destination") != nil {
		t.Errorf("dòng thông báo: %v", row)
	}
	if _, has := row.Get("body"); has {
		t.Errorf("không được lộ body: %v", row)
	}
	// Lỗi dữ liệu nguồn phải báo lỗi, không đoán.
	repo.rows = []*omap.Map{omap.Of("id", "1", "title", "X", "created_at", "không-phải-giờ", "is_read", false)}
	if _, err := s.WorkbenchNotifications(context.Background(), a, contracts.WorkbenchQuery{Limit: 10}); err == nil {
		t.Fatal("created_at hỏng phải lỗi")
	}
	if _, err := s.WorkbenchNotifications(context.Background(), nil, contracts.WorkbenchQuery{Limit: 10}); err == nil {
		t.Fatal("thiếu actor phải lỗi")
	}
}

func TestWorkbenchNotificationDestinationBoundToCompanyAndRole(t *testing.T) {
	repo := &fakeRepo{rows: []*omap.Map{omap.Of("id", "1", "title", "SP", "kind", "sp_cho_duyet", "cong_ty_id", "c1", "created_at", "2026-12-29T02:00:00Z", "is_read", false)}}
	s := &Service{repo: repo}
	cases := []struct {
		name, role, company, kind string
		want                      bool
	}{
		{"cùng công ty", "admin", "c1", "sp_cho_duyet", true},
		{"khác công ty", "super", "c2", "sp_cho_duyet", false},
		{"không công ty", "super", "", "sp_cho_duyet", false},
		{"không quyền admin", "staff", "c1", "sp_cho_duyet", false},
		{"loại không hỗ trợ", "admin", "c1", "unknown", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo.rows[0].Set("kind", tc.kind)
			ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: tc.role, CongTyID: tc.company})
			got, err := s.WorkbenchNotifications(ctx, &actor.Actor{UID: "u1", R: tc.role}, contracts.WorkbenchQuery{})
			if err != nil {
				t.Fatal(err)
			}
			dest := got.Rows[0].Val("destination")
			if (dest != nil) != tc.want {
				t.Fatalf("destination = %v, want %v", dest, tc.want)
			}
			if tc.want && dest.(*omap.Map).Val("path") != "/cai-dat?tab=qs-yeucau&review=sprv" {
				t.Fatalf("sai đích: %v", dest)
			}
		})
	}
}

func TestWorkbenchNotificationUsesEffectiveCompany(t *testing.T) {
	repo := &fakeRepo{rows: []*omap.Map{omap.Of("id", "1", "title", "SP", "kind", "sp_cho_duyet", "cong_ty_id", "c2", "created_at", "2026-12-29T02:00:00Z", "is_read", false)}}
	s := &Service{repo: repo}
	a := &actor.Actor{UID: "u1", R: "super", CT: "c1"}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "super", CongTyID: "c1", ViewAs: "c2"})
	got, err := s.WorkbenchNotifications(ctx, a, contracts.WorkbenchQuery{})
	if err != nil || got.Rows[0].Val("destination") == nil {
		t.Fatalf("công ty đang xem: %v %v", got.Rows, err)
	}
}

type workbenchAccess struct{ allowed bool }

func (a workbenchAccess) Can(_ context.Context, _ *actor.Actor, _, _, _ string) (bool, error) {
	return a.allowed, nil
}
func (a workbenchAccess) LegacyAny(_ context.Context, _ *actor.Actor, _ string) (bool, error) {
	return false, nil
}

func TestWorkbenchStaffNotificationDestinations(t *testing.T) {
	repo := &fakeRepo{rows: []*omap.Map{omap.Of("id", "1", "title", "Thông báo", "kind", "kd_assign", "ref_id", "42", "cong_ty_id", "c1", "created_at", "2026-12-29T02:00:00Z", "is_read", false)}}
	a := &actor.Actor{UID: "u1", R: "staff", CT: "c1"}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "staff", CongTyID: "c1"})
	for _, tc := range []struct {
		kind, ref string
		allowed   bool
		want      string
	}{
		{"kd_assign", "42", true, "/kinh-doanh?lead=42"},
		{"it_ticket", "42", true, "/it?ticket=42&from=workbench"},
		{"it_ticket", "42", false, ""},
		{"kd_assign", "42&bad=1", true, ""},
		{"other", "42", true, ""},
	} {
		repo.rows[0].Set("kind", tc.kind)
		repo.rows[0].Set("ref_id", tc.ref)
		s := &Service{repo: repo, access: workbenchAccess{allowed: tc.allowed}}
		got, err := s.WorkbenchNotifications(ctx, a, contracts.WorkbenchQuery{})
		if err != nil {
			t.Fatal(err)
		}
		v := got.Rows[0].Val("destination")
		if tc.want == "" && v != nil {
			t.Fatalf("%s %q: unexpected destination %v", tc.kind, tc.ref, v)
		}
		if tc.want != "" && (v == nil || v.(*omap.Map).Val("path") != tc.want) {
			t.Fatalf("%s %q: destination %v", tc.kind, tc.ref, v)
		}
	}
	repo.rows[0].Set("kind", "kd_assign")
	repo.rows[0].Set("ref_id", "42")
	repo.rows[0].Set("cong_ty_id", "other")
	got, err := (&Service{repo: repo, access: workbenchAccess{allowed: true}}).WorkbenchNotifications(ctx, a, contracts.WorkbenchQuery{})
	if err != nil || got.Rows[0].Val("destination") != nil {
		t.Fatalf("cross-company destination: %v %v", got.Rows, err)
	}
}
