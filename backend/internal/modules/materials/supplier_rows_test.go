package materials

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// hiderRules: luật của người xem mặc định "Ẩn", chỉ mở thương hiệu "Dulux".
type hiderRules struct{}

func (hiderRules) Denied(_, _, _, _ string) bool { return false }
func (hiderRules) Has(string) bool               { return false }
func (hiderRules) HidesRow(owner string) bool {
	th, ok := contracts.OwnerBrand(owner)
	return ok && !strings.EqualFold(th, "Dulux")
}

type plainRules struct{ hiderRules }

func (plainRules) HidesRow() {} // không cài rowHider

// TestLocDong: người xem chỉ còn sản phẩm của thương hiệu không bị ẩn; luật không cài rowHider trả chính list.
func TestLocDong(t *testing.T) {
	list := []any{
		omap.Of("ma", "A", "nguoiTao", "x", "thuongHieu", "Dulux", "ncc", "Jotun"),
		omap.Of("ma", "B", "nguoiTao", "x", "thuongHieu", "Jotun", "ncc", "Dulux"),
		omap.Of("ma", "C", "nguoiTao", "x", "thuongHieu", "dulux"),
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
	if !anDong(hiderRules{}, chuDong(omap.Of("nguoi_tao", "x", "thuong_hieu", "Jotun", "nha_cung_cap", "Dulux"))) {
		t.Error("anDong dòng thô thương hiệu bị ẩn = false")
	}
}
