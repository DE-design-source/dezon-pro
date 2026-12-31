package delivery

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchTasksScopedAndReadOnly(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "user", CongTyID: "ct"})
	a := &actor.Actor{UID: "u", U: "an.nv", R: "user", CT: "ct"}
	s := New(Deps{Repo: newCalRepo(), Access: legacyAccess{perms: "thietke"}})
	res, err := s.WorkbenchTasks(ctx, a, contracts.WorkbenchQuery{From: "2026-12-07", To: "2026-12-13", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || res.Coverage != "truncated" || res.Rows[0].Val("sourceId") != "10" || res.Rows[0].Val("canComplete") != false {
		t.Fatalf("kết quả sai: %+v", res)
	}
}

func TestWorkbenchTasksDestinationsByKindAndProgress(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "user", CongTyID: "ct"})
	a := &actor.Actor{UID: "u", U: "an.nv", R: "user", CT: "ct"}
	q := contracts.WorkbenchQuery{From: "2026-12-07", To: "2026-12-13", Limit: 50}

	// Chỉ thiết kế: trang thiết kế, đích record mở đúng dự án/công việc ở tab Tiến độ.
	res, err := New(Deps{Repo: newCalRepo(), Access: legacyAccess{perms: "thietke"}}).WorkbenchTasks(ctx, a, q)
	if err != nil {
		t.Fatal(err)
	}
	if res.Coverage != "unknown" || res.Destination == nil || res.Destination.Val("path") != "/quan-ly-thiet-ke" || res.Destination.Val("label") != "Mở Quản lý thiết kế" {
		t.Fatalf("đích trang thiết kế: %+v", res)
	}
	if len(res.Rows) != 4 {
		t.Fatalf("số việc thiết kế = %d, muốn 4", len(res.Rows))
	}
	for _, r := range res.Rows {
		dest := r.Val("destination")
		if dest == nil {
			t.Fatalf("thiếu đích record: %v", r)
		}
		d := dest.(*omap.Map)
		path := d.Val("path").(string)
		if d.Val("kind") != "record" || !strings.HasPrefix(path, "/quan-ly-thiet-ke?da=") || !strings.Contains(path, "&cv=") || !strings.HasSuffix(path, "#tiendo") || d.Val("label") != "Mở công việc ở Tiến độ" {
			t.Errorf("đích record sai: %v", d)
		}
		if r.Val("canComplete") != false || r.Val("source") != "delivery" || r.Val("relation") != "assigned" {
			t.Errorf("dòng đọc-only sai: %v", r)
		}
	}

	// Cả hai trang: đích page chọn Quản lý dự án; việc thi công mở trang /du-an.
	res, err = New(Deps{Repo: newCalRepo(), Access: legacyAccess{perms: "thietke,thicong"}}).WorkbenchTasks(ctx, a, q)
	if err != nil {
		t.Fatal(err)
	}
	if res.Destination == nil || res.Destination.Val("path") != "/du-an" || res.Destination.Val("label") != "Mở Quản lý dự án" {
		t.Fatalf("đích cả hai trang: %v", res.Destination)
	}
	var construction *omap.Map
	for _, r := range res.Rows {
		if jsvalStr(r.Val("sourceId")) == "16" {
			construction = r
		}
	}
	if construction == nil || construction.Val("destination").(*omap.Map).Val("path") != "/du-an?da=2&cv=16#tiendo" {
		t.Fatalf("đích việc thi công: %v", construction)
	}

	// Có quyền xem trang nhưng không có tab Tiến độ: không mở record, vẫn có đích page.
	grant := legacyAccess{perms: "thietke", grant: omap.Of("thietke", omap.Of("list", []any{"view"}))}
	res, err = New(Deps{Repo: newCalRepo(), Access: grant}).WorkbenchTasks(ctx, a, q)
	if err != nil {
		t.Fatal(err)
	}
	if res.Destination == nil || res.Destination.Val("path") != "/quan-ly-thiet-ke" || len(res.Rows) != 4 {
		t.Fatalf("thiếu tab Tiến độ: %+v", res)
	}
	for _, r := range res.Rows {
		if r.Val("destination") != nil {
			t.Errorf("thiếu quyền Tiến độ phải bỏ đích record: %v", r.Val("destination"))
		}
	}

	// Không có quyền trang nào -> 403.
	if _, err := New(Deps{Repo: newCalRepo(), Access: legacyAccess{perms: "boc"}}).WorkbenchTasks(ctx, a, q); status(err) != 403 {
		t.Fatalf("thiếu quyền trang: %v", err)
	}
}

func jsvalStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
