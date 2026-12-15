package materials

import (
	"testing"

	"qspro-backend/internal/shared/omap"
)

// CB / Aptomat / tủ điện (ngành ct): đề mục 3.2.6.3 "CB - tủ điện"; công tắc, ổ cắm giữ 3.2.6.2; ngành không đổi.
func TestProdToObjMucCtCB(t *testing.T) {
	for _, c := range []struct {
		nganh, hm, muc string
	}{
		{"ct", "Thiết bị đóng cắt", "CB - tủ điện"},
		{"ct", "Tủ điện / Vỏ tủ điện", "CB - tủ điện"},
		{"", "Thiết bị đóng cắt", "CB - tủ điện"},
		{"ct", "Ổ cắm", "Công tắc - ổ cắm"},
		{"ct", "", "Công tắc - ổ cắm"},
		{"den", "Thiết bị đóng cắt", "Thiết bị đèn"},
	} {
		p := prodToObj(omap.Of("ma_sp", "ZZ_CB", "ten_sp", "SP thử", "nganh", c.nganh, "hang_muc", c.hm))
		if p.Val("muc") != c.muc {
			t.Errorf("nganh %q, hang_muc %q: muc %v, muốn %q", c.nganh, c.hm, p.Val("muc"), c.muc)
		}
		if c.nganh == "" && p.Val("nganh") != "ct" {
			t.Errorf("hang_muc %q: nganh %v, muốn ct", c.hm, p.Val("nganh"))
		}
	}
}
