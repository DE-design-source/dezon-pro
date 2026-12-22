package takeoff

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Dự án chung của công ty khác (N63): cùng số khoá, thứ tự như dòng thường; tiền, ghi chú, extra, mã bản vẽ không ra JSON; ghi -> 403 riêng.
func TestPeerLines(t *testing.T) {
	a := &actor.Actor{UID: "u", U: "b", R: "admin", CT: "B"}
	s, ctx := zzShareLines(map[string]bool{"gia": true, "von": true, "boc": true})
	r := s.repo.(coLines).by["A"][0]
	r.Set("ghi_chu", "GHICHU").Set("ma_so_ban_ve", "BANVE").Set("nha_cung_cap", "NCC A").Set("thuong_hieu", "TH A").
		Set("extra", omap.Of("link", "https://noibo.vn/LINK", "giaDeXuat", 777.0))
	goc := jsval.AsMap(must(s.GetLinesFor(ctx, a, "DZ1"))[0])
	sh := s.opener.(fakeOpener).sh
	sh.Peer, sh.Parts = true, map[string]bool{"boc": true, "anh": true}
	l := jsval.AsMap(must(s.GetLinesFor(ctx, a, "DZ1"))[0])
	if got, want := strings.Join(l.Keys(), ","), strings.Join(goc.Keys(), ",")+",_an"; got != want {
		t.Fatalf("khoá:\n got  %s\n want %s", got, want)
	}
	for _, k := range peerNum {
		if l.Val(k) != 0.0 {
			t.Errorf("%s = %v", k, l.Val(k))
		}
	}
	if l.Val("ten") != "Đèn" || l.Val("soLuong") != 2.0 || l.Val("ncc") != "NCC A" || l.Val("thuongHieu") != "TH A" || len(jsval.AsArray(l.Val("_an"))) != len(peerNum) {
		t.Errorf("sản phẩm / _an: %v", l)
	}
	js, err := omap.MarshalString(l)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{"GHICHU", "BANVE", "LINK", "777", "1000", "1200", "2400", "700"} {
		if strings.Contains(js, x) {
			t.Errorf("lộ %q: %s", x, js)
		}
	}
	if _, err := s.AddBlankLineFor(ctx, a, "DZ1", nil); err == nil || err.Error() != contracts.MsgPeerShareRO {
		t.Errorf("thêm dòng: %v", err)
	}
}
