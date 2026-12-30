package quoterequests

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestTenHangMucKhopCay(t *testing.T) {
	src, err := os.ReadFile("../../../../frontend/src/pages/QS/lib/tree.js")
	if err != nil {
		t.Fatal(err)
	}
	_, tree, _ := strings.Cut(string(src), "export const TREE=[")
	tree, _, _ = strings.Cut(tree, "];")
	n := 0
	for _, m := range regexp.MustCompile(`\['([^']+)','([^']+)',\d\]`).FindAllStringSubmatch(tree, -1) {
		if m[1] == "X" {
			continue
		}
		n++
		if categoryNames[m[1]] != m[2] {
			t.Errorf("%s: server %q, giao diện %q", m[1], categoryNames[m[1]], m[2])
		}
	}
	if n == 0 || n != len(categoryNames) {
		t.Errorf("server %d hạng mục, giao diện %d", len(categoryNames), n)
	}
}

// Dòng chưa ghi loại: bên nhận thấy tên hạng mục, chỉ khi cột Loại sản phẩm được gửi; không bao giờ thấy mã.
func TestLoaiTrongLayTenHangMuc(t *testing.T) {
	if !strings.Contains(supplierItemCols, ",hang_muc,") { // kho giả trả đủ cột nên phải kiểm riêng câu đọc thật
		t.Error("supplierItemCols thiếu hang_muc")
	}
	for _, c := range []struct{ code, columns, want string }{
		{"3.2.7", `["productType"]`, "Điện lạnh"}, {"Cây xanh", `["productType"]`, "Cây xanh"}, {"3.2.7", `["brand"]`, ""},
	} {
		e := newEnv(t)
		id, err := e.sendCols(c.columns)
		if err != nil {
			t.Fatal(err)
		}
		e.r.items[0].Set("loai", "").Set("hang_muc", c.code)
		d := e.supplierGet("x1", id)
		wantVals(t, c.code+" "+c.columns, item(d, 0), "productType", c.want)
		if strings.Contains(js(t, d), "3.2.7") {
			t.Errorf("lộ mã hạng mục: %s", js(t, d))
		}
	}
}
