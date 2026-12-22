package quotations

import (
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
)

// Dự án chung của công ty khác (N63): tờ bìa không chi phí, mô tả tự gõ bị bỏ; xuất báo giá và lưu -> 403.
func TestPeerCover(t *testing.T) {
	s, ctx, a := zzShareQuote(map[string]bool{"boc": true})
	s.opener.(zzOpener).sh.Peer = true
	s.repo.(coCover).rows[0].Set("mo_ta", "Trọn gói 900 triệu, gọi 0909")
	cv, err := s.GetCoverOrInitFor(ctx, a, "DZ1")
	if err != nil || len(cv) != 1 {
		t.Fatalf("tờ bìa: %v %v", cv, err)
	}
	if jsval.Get(cv[0], "moTa") != "" || jsval.Get(cv[0], "chiPhi") != 0.0 || jsval.Get(cv[0], "hangMuc") != "Thiết bị" {
		t.Errorf("tờ bìa: %v", cv[0])
	}
	if _, err := s.SaveCoverFor(ctx, a, "DZ1", []any{}); err == nil || err.Error() != contracts.MsgPeerShareRO {
		t.Errorf("lưu tờ bìa: %v", err)
	}
	if _, err := s.ExportBaoGiaFor(ctx, a, "DZ1", []any{}, nil, nil, nil, nil, nil, nil, nil); err == nil || err.Error() != msgPeerExport {
		t.Errorf("xuất: %v", err)
	}
}
