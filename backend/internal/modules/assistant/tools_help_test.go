package assistant

import (
	"strings"
	"testing"
)

// qsHelp: mỗi tab có hướng dẫn; trống = tab đang mở; nhận cả tên tab; không quyền tab thì báo lỗi; không rõ tab thì liệt kê tab xem được.
func TestQsHelp(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"muahang": true}}, newData(), nil)
	for _, k := range helpOrder {
		if k == "muahang" {
			continue
		}
		h := helpTabs[k]
		if h.moTa == "" || len(h.buoc) == 0 || tabLabels[k] == "" {
			t.Errorf("tab %s thiếu hướng dẫn", k)
		}
		g := runView(s, nil, "", "", "qsHelp", map[string]any{"tab": k})
		if !strings.Contains(g, `"tenTab":"`+tabLabels[k]+`"`) || !strings.Contains(g, `"buoc":["`) {
			t.Errorf("tab %s: %s", k, g)
		}
	}
	if g := runView(s, nil, "boc", "", "qsHelp", nil); !strings.Contains(g, `"tab":"boc"`) || !strings.Contains(g, "Thêm vào bóc tách") {
		t.Errorf("trống = tab đang mở: %s", g)
	}
	if g := runView(s, nil, "", "", "qsHelp", map[string]any{"tab": "Xuất báo giá"}); !strings.Contains(g, `"tab":"export"`) {
		t.Errorf("nhận tên tab: %s", g)
	}
	if g := runView(s, nil, "dsduan", "", "qsHelp", nil); !strings.Contains(g, `"tab":"duan"`) {
		t.Errorf("dsduan -> duan: %s", g)
	}
	if g := runView(s, nil, "", "", "qsHelp", map[string]any{"tab": "muahang"}); g != `{"error":"Bạn không có quyền xem tab Mua hàng"}` {
		t.Errorf("không quyền tab: %s", g)
	}
	g := runView(s, nil, "", "", "qsHelp", nil)
	if !strings.Contains(g, `"error":"Chưa rõ tab cần hướng dẫn"`) || !strings.Contains(g, "Bóc tách") || strings.Contains(g, "Mua hàng") {
		t.Errorf("không rõ tab: %s", g)
	}
	// công cụ chung: gửi ở mọi tab
	for _, tab := range []string{"", "boc", "muahang", "import"} {
		ts, err := s.toolsFor(ctxCo(), &turn{a: staff}, tab)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(","+toolNamesOf(ts)+",", ",qsHelp,") {
			t.Errorf("tab %q thiếu qsHelp", tab)
		}
	}
}
