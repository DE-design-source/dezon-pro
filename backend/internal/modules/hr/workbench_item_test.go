package hr

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestWorkbenchRequestItemKnownAndUnknownSteps(t *testing.T) {
	base := func(steps any) *omap.Map {
		return omap.Of(
			"id", "9007199254740993", "loai", "leave", "tieu_de", "Đơn thử",
			"tu_ngay", "2026-12-29", "den_ngay", "2026-12-30", "loai_nghi", "annual",
			"so_ngay", 1.5, "so_gio", nil, "ly_do", "Lý do",
			"ngay_tao", "2026-12-29T03:00:00Z", "cac_buoc", steps,
		)
	}

	okCases := []struct {
		name       string
		steps      []any
		status     string
		wantStates []string
	}{
		{"approved", []any{omap.Of("state", "done", "name", "Bí mật", "note", "Ghi chú")}, "approved", []string{"done"}},
		{"pending active", []any{omap.Of("state", "done"), omap.Of("state", "active")}, "pending", []string{"done", "active"}},
		{"pending waiting", []any{omap.Of("state", "waiting")}, "pending", []string{"waiting"}},
		{"rejected wins", []any{omap.Of("state", "active"), omap.Of("state", "rejected")}, "rejected", []string{"active", "rejected"}},
	}
	for _, c := range okCases {
		item, err := workbenchRequestItem(base(c.steps), omap.Of("kind", "record", "path", "/cham-cong?request=9007199254740993#attendance", "label", "Mở đơn HR"))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if item.Val("status") != c.status || item.Val("progressState") != "available" || item.Val("id") != "9007199254740993" {
			t.Errorf("%s: status=%v progress=%v id=%v", c.name, item.Val("status"), item.Val("progressState"), item.Val("id"))
		}
		steps := jsval.AsArray(item.Val("steps"))
		if len(steps) != len(c.wantStates) {
			t.Fatalf("%s: steps=%v", c.name, steps)
		}
		for i, want := range c.wantStates {
			step := jsval.AsMap(steps[i])
			if step.Val("order") != i+1 || step.Val("state") != want || len(step.Keys()) != 2 {
				t.Errorf("%s step %d = %v", c.name, i, step)
			}
		}
		raw, _ := omap.MarshalString(item)
		for _, secret := range []string{"Bí mật", "Ghi chú", `"name"`, `"role"`, `"note"`, `"by"`, `"time"`} {
			if strings.Contains(raw, secret) {
				t.Errorf("%s lộ dữ liệu bước: %s", c.name, raw)
			}
		}
	}

	badSteps := []any{
		[]any{},
		"không phải mảng",
		nil,
		[]any{"x"},
		[]any{nil},
		[]any{omap.Of("state", "bogus", "name", "Bí mật")},
		[]any{omap.Of("state", "active"), omap.Of("state", "bogus")},
		[]any{omap.Of("name", "chỉ có tên", "note", "Ghi chú nội bộ")},
		[]any{omap.Of("state", 1.0)},
		[]any{omap.Of("state", "rejected"), "x"},
	}
	for _, steps := range badSteps {
		item, err := workbenchRequestItem(base(steps), nil)
		if err != nil {
			t.Fatalf("steps hỏng không được làm lỗi record: %v (%v)", err, steps)
		}
		if item.Val("status") != "unknown" || item.Val("progressState") != "unavailable" {
			t.Errorf("steps hỏng %v: status=%v progressState=%v", steps, item.Val("status"), item.Val("progressState"))
		}
		arr, ok := item.Val("steps").([]any)
		if !ok || len(arr) != 0 {
			t.Errorf("steps hỏng %v phải là mảng rỗng: %#v", steps, item.Val("steps"))
		}
		raw, _ := omap.MarshalString(item)
		if !strings.Contains(raw, `"steps":[]`) || !strings.Contains(raw, `"progressState":"unavailable"`) || !strings.Contains(raw, `"status":"unknown"`) {
			t.Errorf("JSON steps hỏng = %s", raw)
		}
		if strings.Contains(raw, "Bí mật") || strings.Contains(raw, "Ghi chú nội bộ") {
			t.Errorf("lộ nội dung bước hỏng: %s", raw)
		}
	}
}

func TestWorkbenchRequestIDOK(t *testing.T) {
	good := []string{"1", "9007199254740993", "9223372036854775807"}
	for _, id := range good {
		if !workbenchRequestIDOK(id) {
			t.Errorf("%q phải hợp lệ", id)
		}
	}
	for _, id := range []string{"", "0", "01", "-1", "1.0", "1e3", " 1", "1 ", "9223372036854775808", "abc"} {
		if workbenchRequestIDOK(id) {
			t.Errorf("%q phải không hợp lệ", id)
		}
	}
}
