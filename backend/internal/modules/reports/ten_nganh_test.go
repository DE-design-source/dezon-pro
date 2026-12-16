package reports

import (
	"testing"

	"qspro-backend/internal/shared/omap"
)

// Báo cáo ngày theo ngành hàng: SP ct có hạng mục CB / tủ điện tách thành "CB - tủ điện" (đề mục 3.2.6.3).
func TestTenNganhCB(t *testing.T) {
	cases := []struct{ ng, hm, want string }{
		{"ct", "Thiết bị đóng cắt", "CB - tủ điện"},
		{"ct", "Tủ điện / Vỏ tủ điện", "CB - tủ điện"},
		{"ct", "Ổ cắm", "Công tắc - ổ cắm"},
		{"den", "", "Thiết bị đèn"},
	}
	for _, c := range cases {
		if got := tenNganh(omap.Of("nganh", c.ng, "hang_muc", c.hm)); got != c.want {
			t.Errorf("tenNganh(%q, %q) = %q, muốn %q", c.ng, c.hm, got, c.want)
		}
	}
}
