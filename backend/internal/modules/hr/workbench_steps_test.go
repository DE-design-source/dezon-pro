package hr

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestWorkbenchRequestStepsShapeAndStates(t *testing.T) {
	row := omap.Of("cac_buoc", []any{
		omap.Of("name", "Quản lý bí mật", "role", "Quản lý trực tiếp", "state", "done", "note", "ghi chú", "time", "01/01/2026 · 08:00", "by", "secret"),
		omap.Of("name", "HR", "role", "Nhân sự", "state", "active"),
		omap.Of("state", "waiting"),
	})
	steps, err := workbenchRequestSteps(row)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("steps = %d", len(steps))
	}
	want := []struct {
		order int
		state string
	}{{1, "done"}, {2, "active"}, {3, "waiting"}}
	for i, w := range want {
		m := steps[i].(*omap.Map)
		if m.Val("order") != w.order || m.Val("state") != w.state || len(m.Keys()) != 2 {
			t.Errorf("step %d = %v", i, m)
		}
		if jsval.Str(m.Val("name")) != "" || m.Has("role") || m.Has("note") || m.Has("by") {
			t.Errorf("step lộ trường nhạy cảm: %v", m)
		}
	}
	for _, bad := range []any{
		[]any{},
		[]any{omap.Of("state", "bogus")},
		[]any{"không phải object"},
		[]any{omap.Of("name", "x")},
	} {
		if _, err := workbenchRequestSteps(omap.Of("cac_buoc", bad)); err == nil {
			t.Errorf("steps hỏng phải lỗi: %v", bad)
		}
	}
}
