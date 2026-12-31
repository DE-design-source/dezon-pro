package auth

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

type prefUsers struct{ row *omap.Map }

func TestWorkbenchPrefOriginalCards(t *testing.T) {
	all := []any{"missions", "hrAttendance", "tasks", "leave", "todos", "otherStats", "hrRequests", "approvals", "notifications"}
	if !workbenchPrefOK(omap.Of("version", float64(1), "hidden", []any{"leave"}, "order", all)) {
		t.Fatal("không lưu được thứ tự và ẩn card giao diện gốc")
	}
	if workbenchPrefOK(omap.Of("version", float64(1), "hidden", []any{}, "order", append(all, "agenda", "unknown"))) {
		t.Fatal("không được chấp nhận thêm widget ngoài danh mục")
	}
}

func (f prefUsers) GetByID(context.Context, any) (*omap.Map, error) { return f.row, nil }

type prefRepo struct {
	*fakeRepo
	calls   int
	lastKey string
	lastVal any
	prefs   *omap.Map
}

func (r *prefRepo) SetPref(_ context.Context, _ any, key string, value any) (*omap.Map, error) {
	r.calls++
	r.lastKey, r.lastVal = key, value
	r.prefs = omap.Of("workbench", omap.Of("version", float64(1), "hidden", []any{}, "order", []any{}))
	if value != nil {
		r.prefs.Set(key, value)
	}
	return r.prefs, nil
}

func TestSetMyPrefWorkbenchValidationAndAtomicWriter(t *testing.T) {
	repo := &prefRepo{fakeRepo: &fakeRepo{}}
	s := New(Deps{Users: prefUsers{row: omap.Of("id", "11111111-1111-4111-8111-111111111111")}})
	s.repo = repo
	a := &actor.Actor{UID: "11111111-1111-4111-8111-111111111111", R: "staff"}
	ctx := context.Background()

	valid := omap.Of("version", float64(1), "hidden", []any{"notifications"}, "order", []any{"tasks", "agenda"})
	out, err := s.SetMyPref(ctx, a, "workbench", valid)
	if err != nil || repo.calls != 1 || repo.lastKey != "workbench" || out.Val("ok") != true {
		t.Fatalf("workbench hợp lệ: %v, gọi %d, key %q", err, repo.calls, repo.lastKey)
	}
	if got := omap.Of("ok", true, "uiPrefs", repo.prefs); got.Val("uiPrefs") == nil {
		t.Fatal("thiếu uiPrefs")
	}

	// value null xoá key qua đúng đường cập nhật nguyên tử
	if _, err := s.SetMyPref(ctx, a, "workbench", nil); err != nil || repo.calls != 2 || repo.lastVal != nil {
		t.Fatalf("xoá workbench: %v, gọi %d, value %v", err, repo.calls, repo.lastVal)
	}

	// key QS cũ giữ nguyên validation và đường ghi
	if _, err := s.SetMyPref(ctx, a, "tkCols", []any{"a", "b"}); err != nil || repo.calls != 3 || repo.lastKey != "tkCols" {
		t.Fatalf("key QS cũ: %v, gọi %d", err, repo.calls)
	}
	if _, err := s.SetMyPref(ctx, a, "tkPresets", []any{omap.Of("name", "Bộ 1", "cols", []any{"a"})}); err != nil || repo.lastKey != "tkPresets" {
		t.Fatalf("tkPresets cũ: %v", err)
	}
	if _, err := s.SetMyPref(ctx, a, "bgBiaMau", []any{omap.Of("id", "m1", "ten", "Mẫu", "cfg", omap.New())}); err != nil || repo.lastKey != "bgBiaMau" {
		t.Fatalf("bgBiaMau cũ: %v", err)
	}

	for _, bad := range []any{
		omap.Of("version", float64(2), "hidden", []any{}, "order", []any{}),
		omap.Of("version", float64(1), "hidden", []any{}, "order", []any{}).Set("unknown", true),
		omap.Of("version", float64(1), "hidden", []any{}, "order", []any{"tasks", "tasks"}),
		omap.Of("version", float64(1), "hidden", []any{"nope"}, "order", []any{}),
		omap.Of("version", float64(1), "hidden", []any{"tasks", "todos", "agenda", "approvals", "hrRequests", "hrAttendance", "notifications", "tasks"}, "order", []any{}),
		omap.Of("version", float64(1), "hidden", []any{float64(1)}, "order", []any{}),
		omap.Of("version", float64(1), "order", []any{}),
		omap.Of("version", "1", "hidden", []any{}, "order", []any{}),
		[]any{omap.Of("version", float64(1), "hidden", []any{}, "order", []any{})},
	} {
		before := repo.calls
		_, err := s.SetMyPref(ctx, a, "workbench", bad)
		if err == nil || err.Error() != msgPrefCols || repo.calls != before || !strings.Contains(err.Error(), "Bộ cột") {
			t.Fatalf("shape xấu %v: err=%v, writer gọi thêm %d", bad, err, repo.calls-before)
		}
	}
	for key, bad := range map[string]any{
		"tkCols":    []any{float64(1)},
		"tkPresets": omap.Of("name", "Bộ", "cols", []any{float64(1)}),
	} {
		before := repo.calls
		if _, err := s.SetMyPref(ctx, a, key, bad); err == nil || repo.calls != before {
			t.Fatalf("key QS cũ %s nhận %v: %v", key, bad, err)
		}
	}
}
