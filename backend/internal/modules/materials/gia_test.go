package materials

import (
	"testing"

	"qspro-backend/internal/shared/omap"
)

// Phiếu IT #54: giá bán lẻ âm, %chiết khấu ngoài 0-100 bị chặn ở cửa ngõ Gated / nhập file.
func TestKiemGia(t *testing.T) {
	for _, c := range []struct {
		lb  string
		v   any
		loi bool
	}{
		{"GIÁ BÁN LẺ", "-1500000", true}, {"GIÁ BÁN LẺ", "-1.500.000", true}, {"GIÁ BÁN LẺ", -1.0, true},
		{"GIÁ BÁN LẺ", "1.500.000", false}, {"GIÁ BÁN LẺ", "0", false}, {"GIÁ BÁN LẺ", "", false}, {"TÊN SẢN PHẨM", "-5", false},
		{"CHIẾT KHẤU ĐẠI LÝ (%)", "-1", true}, {"CHIẾT KHẤU ĐẠI LÝ (%)", "101", true}, {"CHIẾT KHẤU ĐẠI LÝ (%)", "40", false}, {"CHIẾT KHẤU ĐẠI LÝ (%)", "18%", false},
	} {
		if err := kiemGia(omap.Of(c.lb, c.v)); (err != nil) != c.loi {
			t.Errorf("%s = %v: %v", c.lb, c.v, err)
		}
	}
	if err := kiemGia(nil); err != nil {
		t.Errorf("nil: %v", err)
	}
}
