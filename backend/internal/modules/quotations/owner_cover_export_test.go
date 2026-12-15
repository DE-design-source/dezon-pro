package quotations

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// Mục tờ bìa sửa tay bị ẩn theo người tạo ("_an":["chiPhi"], số 0): file Excel Tờ bìa (4 và 6 cột) và 3.2 để trống ô chi phí /
// tỷ trọng, không in 0; mục cha và tổng cộng như số máy chủ trả (bỏ qua mục bị ẩn).
func TestCoverAnXuatDeTrong(t *testing.T) {
	rows := []any{
		omap.Of("stt", "3", "hangMuc", "PHẦN XÂY DỰNG", "moTa", "", "chiPhi", 0.0),
		omap.Of("stt", "3.2", "hangMuc", "Hoàn thiện", "moTa", "", "chiPhi", 0.0),
		omap.Of("stt", "3.2.1", "hangMuc", "Sơn", "moTa", "", "chiPhi", 900000.0),
		omap.Of("stt", "3.2.2", "hangMuc", "Gạch", "moTa", "", "chiPhi", 100000.0),
	}
	lines := []any{
		omap.Of("nhom", "3.2.1", "thanhTienBan", 0.0, "_an", []any{"thanhTienBan"}),
		omap.Of("nhom", "3.2.2", "thanhTienBan", 100000.0),
	}
	oc := ownerCov{tay: func(st string) bool { return st == "3.2.1" }}
	cut := ownerCoverRows(rows, lines, func(string) bool { return false }, oc)
	if !dongAn(cut[2], "chiPhi") || dongAn(cut[3], "chiPhi") {
		t.Fatalf("chỉ mục 3.2.1 bị ẩn: %v", cut)
	}
	// tim: dòng có ô cột ten chứa chuỗi s
	tim := func(ws *xSheet, ten int, s string) *xRow {
		for _, row := range ws.rows {
			c := row.cells[ten]
			if c == nil {
				continue
			}
			switch v := c.val.(type) {
			case string:
				if strings.Contains(v, s) {
					return row
				}
			case []xRun:
				if len(v) > 0 && strings.Contains(v[0].Text, s) {
					return row
				}
			}
		}
		t.Fatalf("không thấy dòng %q", s)
		return nil
	}
	val := func(row *xRow, c int) any {
		if row.cells[c] == nil {
			return nil
		}
		return row.cells[c].val
	}
	for _, m := range []struct {
		ten          string
		o            *exportOpts
		ten2, cp, tt int
	}{{"4 cột", nil, 2, 3, 4}, {"Mẫu 1", &exportOpts{m1: true}, 3, 4, 5}} {
		ws := &xSheet{name: "Tờ bìa", widths: map[int]float64{}, rows: map[int]*xRow{}}
		buildCoverSheet(ws, omap.New(), cut, m.o, nil)
		son, gach := tim(ws, m.ten2, "Sơn"), tim(ws, m.ten2, "Gạch")
		if val(son, m.cp) != nil || val(son, m.tt) != nil {
			t.Errorf("%s: mục bị ẩn phải để trống: chi phí %v, tỷ trọng %v", m.ten, val(son, m.cp), val(son, m.tt))
		}
		if val(gach, m.cp) != 100000.0 || val(gach, m.tt) != 1.0 {
			t.Errorf("%s: mục thấy được giữ số: chi phí %v, tỷ trọng %v", m.ten, val(gach, m.cp), val(gach, m.tt))
		}
		if cha := tim(ws, m.ten2, "Hoàn thiện"); val(cha, m.cp) != 100000.0 {
			t.Errorf("%s: mục cha bỏ qua mục bị ẩn: %v", m.ten, val(cha, m.cp))
		}
	}
	ws := &xSheet{name: "3.2", widths: map[int]float64{}, rows: map[int]*xRow{}}
	buildSection32(ws, omap.New(), cut, lines, nil, nil)
	son, gach := tim(ws, 2, "Sơn"), tim(ws, 2, "Gạch")
	if val(son, 7) != nil || val(son, 8) != nil {
		t.Errorf("3.2: mục bị ẩn phải để trống: chi phí %v, tỷ trọng %v", val(son, 7), val(son, 8))
	}
	if val(gach, 7) != 100000.0 || val(gach, 8) != 1.0 {
		t.Errorf("3.2: mục thấy được giữ số: chi phí %v, tỷ trọng %v", val(gach, 7), val(gach, 8))
	}
	if tong := tim(ws, 2, "PHẦN HOÀN THIỆN CƠ BẢN"); val(tong, 7) != 100000.0 {
		t.Errorf("3.2: dòng tổng bỏ qua mục bị ẩn: %v", val(tong, 7))
	}
}
