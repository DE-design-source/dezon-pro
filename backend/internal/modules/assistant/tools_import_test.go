package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func impView() *fakeView {
	return &fakeView{draft: omap.Of("updatedAt", "2026-12-08T01:00:00Z", "items", []any{
		omap.Of("uid", "p1", "kind", "form", "ten", "Bồn cầu A", "ma", "BC-1", "thuongHieu", "Toto", "ncc", "Toto VN", "nganh", "vs",
			"hinhAnh", "http://anh", "data", omap.Of("GIÁ BÁN LẺ", "777777", "CHIẾT KHẤU ĐẠI LÝ (%)", "10", "SĐT", "0909000111"),
			"combo", []any{omap.Of("recordId", 1.0)}, "ghi", omap.Of("maDAs", []any{"DA-1"}, "qty", 2.0, "prod", omap.Of("donGiaVon", bait))),
		omap.Of("uid", "p2", "kind", "file", "ten", "Lavabo B", "ma", "LB-1", "prod", omap.Of("giaBanLe", 500000.0), "loi", "Trùng mã"),
	})}
}

func TestImportDraft(t *testing.T) {
	g := runView(newSvcView(nil, &fakeAccess{}, newData(), impView()), nil, "import", "", "importDraft", nil)
	for _, w := range []string{`"giaBanLe":777777`, `"ckDaiLy":10`, `"giaDaiLy":699999`, `"ghiDanhDuAn":["DA-1"]`, `"soSpDiKem":1`,
		`"nguon":"Nhập từ file"`, `"loiLanLuuTruoc":"Trùng mã"`, `"tuFile":1`} {
		if !strings.Contains(g, w) {
			t.Errorf("thiếu %s: %s", w, g)
		}
	}
	if strings.Contains(g, "0909") || strings.Contains(g, "http://anh") {
		t.Errorf("lộ dữ liệu thô: %s", g)
	}
	for _, acc := range []*fakeAccess{
		{hidden: map[string]bool{"giaNCC": true, "von": true}},
		{denied: map[string]bool{"import/giaBanLe": true, "import/ckDaiLy": true}},
	} {
		g := runView(newSvcView(nil, acc, newData(), impView()), nil, "import", "", "importDraft", nil)
		if strings.Contains(g, "777777") || strings.Contains(g, "699999") || strings.Contains(g, "500000") || !strings.Contains(g, `"giaBanLe":"bị ẩn theo quyền"`) {
			t.Errorf("lộ giá: %s", g)
		}
	}
	// chỉ ẩn giá bán lẻ: không suy ra được từ giá đại lý + chiết khấu
	g = runView(newSvcView(nil, &fakeAccess{hidden: map[string]bool{"giaNCC": true}}, newData(), impView()), nil, "import", "", "importDraft", nil)
	if strings.Contains(g, "699999") || strings.Contains(g, "777777") {
		t.Errorf("suy ngược giá bán lẻ: %s", g)
	}
	v := impView()
	if g := runView(newSvcView(nil, &fakeAccess{noTab: map[string]bool{"import": true}}, newData(), v), nil, "", "", "importDraft", nil); !strings.Contains(g, "không có quyền") || len(v.calls) != 0 {
		t.Errorf("không quyền tab: %s %v", g, v.calls)
	}
	if g := runView(newSvcView(nil, &fakeAccess{}, newData(), impView()), nil, "import", "", "importDraft", map[string]any{"q": "lavabo"}); !strings.Contains(g, `"total":1`) || strings.Contains(g, "Bồn cầu") {
		t.Errorf("lọc: %s", g)
	}
}
