package materials

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// hiderRules: luật của tài khoản nhà cung cấp chỉ mở NCC "Dulux".
type hiderRules struct{}

func (hiderRules) Denied(_, _, _, _ string) bool { return false }
func (hiderRules) Has(string) bool               { return false }
func (hiderRules) HidesRow(owner string) bool {
	ncc, ok := contracts.OwnerNcc(owner)
	return ok && !strings.EqualFold(ncc, "Dulux")
}

type plainRules struct{ hiderRules }

func (plainRules) HidesRow() {} // không cài rowHider

// TestLocDong: tài khoản nhà cung cấp chỉ còn sản phẩm của NCC đã mở; luật không cài rowHider trả chính list.
func TestLocDong(t *testing.T) {
	list := []any{
		omap.Of("ma", "A", "nguoiTao", "x", "ncc", "Dulux"),
		omap.Of("ma", "B", "nguoiTao", "x", "ncc", "Jotun"),
		omap.Of("ma", "C", "nguoiTao", "x", "ncc", "dulux"),
	}
	got := locDong(hiderRules{}, list, chuAny)
	if len(got) != 2 || got[0].(*omap.Map).Val("ma") != "A" || got[1].(*omap.Map).Val("ma") != "C" {
		t.Errorf("locDong = %v", got)
	}
	if len(list) != 3 {
		t.Error("list gốc bị sửa")
	}
	if got := locDong(contracts.OwnerRules(plainRules{}), list, chuAny); len(got) != 3 {
		t.Errorf("luật thường bỏ dòng: %v", got)
	}
	if !anDong(hiderRules{}, chuDong(omap.Of("nguoi_tao", "x", "nha_cung_cap", "Jotun"))) {
		t.Error("anDong dòng thô NCC chưa mở = false")
	}
}
