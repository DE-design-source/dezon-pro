package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func pdView() *fakeView {
	sp := func(ma, ten string) *omap.Map {
		return omap.Of("ma", ma, "ten", ten, "thuongHieu", "Philips", "dvt", "Cái", "giaBanLe", bait, "ckDaiLy", bait, "donGiaVon", bait, "comboSL", 2.0)
	}
	return &fakeView{
		combo:   map[string][]any{"DEN-01": {sp("DAY-1", "Dây nguồn")}},
		bienThe: map[string][]any{"DEN-01": {sp("DEN-02", "Đèn âm trần 12W")}},
		prodHist: map[string][]any{"DEN-01": {
			omap.Of("field", "GIÁ BÁN LẺ", "old", "777777", "new", "777777", "by", "An", "at", "2026-12-01"),
			omap.Of("field", "CHIẾT KHẤU ĐẠI LÝ (%)", "old", "777777", "new", "1", "by", "An", "at", "2026-12-01"),
			omap.Of("field", "TÊN SẢN PHẨM", "old", "Đèn 9W", "new", "Đèn âm trần 9W", "by", "An", "at", "2026-12-02"),
		}},
		workHist: map[string][]any{"7": {
			omap.Of("field", "ĐƠN GIÁ NHÀ THẦU", "old", "777777", "new", "777777", "by", "An", "at", "x"),
			omap.Of("field", "ĐƠN GIÁ", "old", "200000", "new", "250000", "by", "An", "at", "x"),
		}},
	}
}

func TestProductDetail(t *testing.T) {
	// đủ quyền: có giá, combo, biến thể, lịch sử
	g := runView(newSvcView(nil, &fakeAccess{}, newData(), pdView()), nil, "sanpham", "", "productDetail", map[string]any{"ma": "den-01"})
	for _, w := range []string{`"ma":"DEN-01"`, `"giaBanLe":777777`, `"Dây nguồn"`, `"soLuong":2`, `"Đèn âm trần 12W"`, `"TÊN SẢN PHẨM"`} {
		if !strings.Contains(g, w) {
			t.Errorf("thiếu %s: %s", w, g)
		}
	}
	// ẩn von + giaNCC: mọi giá "bị ẩn theo quyền", lịch sử không còn dòng đổi giá
	for _, acc := range []*fakeAccess{
		{hidden: map[string]bool{"von": true, "giaNCC": true}},
		{denied: map[string]bool{"sanpham/gia_ban_le": true, "sanpham/ck_dai_ly_pct": true, "sanpham/giaDaiLy": true}},
	} {
		g := runView(newSvcView(nil, acc, newData(), pdView()), nil, "sanpham", "", "productDetail", map[string]any{"ma": "Đèn âm trần 9W"})
		if strings.Contains(g, "777777") || !strings.Contains(g, `"giaBanLe":"bị ẩn theo quyền"`) || strings.Contains(g, "CHIẾT KHẤU") {
			t.Errorf("lộ giá: %s", g)
		}
		if !strings.Contains(g, `"TÊN SẢN PHẨM"`) {
			t.Errorf("mất lịch sử thường: %s", g)
		}
	}
	// chỉ ẩn giaNCC (giá bán lẻ ẩn, giá đại lý còn): không gửi % CK, nếu không giá đại lý / (1 - CK) ra lại giá bán lẻ
	g = runView(newSvcView(nil, &fakeAccess{hidden: map[string]bool{"giaNCC": true}}, newData(), pdView()), nil, "sanpham", "", "productDetail", map[string]any{"ma": "DEN-01"})
	if !strings.Contains(g, `"giaBanLe":"bị ẩn theo quyền"`) || !strings.Contains(g, `"ckDaiLy":"bị ẩn theo quyền"`) {
		t.Errorf("suy ngược được giá bán lẻ: %s", g)
	}
	// bỏ xem combo / biến thể / lịch sử: không đọc
	v := pdView()
	acc := &fakeAccess{denied: map[string]bool{"sanpham/combo": true, "sanpham/variants": true, "sanpham/history": true}}
	g = runView(newSvcView(nil, acc, newData(), v), nil, "sanpham", "", "productDetail", map[string]any{"ma": "DEN-01"})
	if strings.Contains(g, "combo") || strings.Contains(g, "bienThe") || strings.Contains(g, "lichSu") || len(v.calls) != 0 {
		t.Errorf("bỏ xem mà vẫn đọc: %s %v", g, v.calls)
	}
	// không có quyền tab / không thấy sản phẩm
	v = pdView()
	if g := runView(newSvcView(nil, &fakeAccess{noTab: map[string]bool{"sanpham": true}}, newData(), v), nil, "", "", "productDetail",
		map[string]any{"ma": "DEN-01"}); !strings.Contains(g, "không có quyền") || len(v.calls) != 0 {
		t.Errorf("không quyền tab: %s %v", g, v.calls)
	}
	if g := runView(newSvcView(nil, &fakeAccess{}, newData(), pdView()), nil, "", "", "productDetail", map[string]any{"ma": "XYZ"}); !strings.Contains(g, "Không tìm thấy") {
		t.Errorf("không thấy: %s", g)
	}
}

func TestWorkItemHistory(t *testing.T) {
	g := runView(newSvcView(nil, &fakeAccess{}, newData(), pdView()), nil, "sanpham", "", "workItemHistory", map[string]any{"id": "7"})
	if !strings.Contains(g, "ĐƠN GIÁ NHÀ THẦU") || !strings.Contains(g, `"congTac":"Xây tường 110"`) {
		t.Errorf("đủ quyền: %s", g)
	}
	g = runView(newSvcView(nil, &fakeAccess{hidden: map[string]bool{"pt": true}}, newData(), pdView()), nil, "sanpham", "", "workItemHistory", map[string]any{"id": "7"})
	if strings.Contains(g, "777777") || strings.Contains(g, "NHÀ THẦU") || !strings.Contains(g, "250000") {
		t.Errorf("ẩn pt: %s", g)
	}
	// công tác không có trong thư viện của người hỏi: không đọc lịch sử
	v := pdView()
	if g := runView(newSvcView(nil, &fakeAccess{}, newData(), v), nil, "", "", "workItemHistory", map[string]any{"id": "99"}); !strings.Contains(g, "Không tìm thấy") || len(v.calls) != 0 {
		t.Errorf("id lạ: %s %v", g, v.calls)
	}
}
