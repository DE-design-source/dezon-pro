package quotations

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func s32Thu(p *omap.Map, cover []any, o *exportOpts) *xSheet {
	ws := &xSheet{name: "3.2", widths: map[int]float64{}, rows: map[int]*xRow{}}
	buildSection32(ws, p, cover, nil, nil, o)
	return ws
}

func s32Bia(chiPhi float64, stts ...string) []any {
	out := []any{}
	for _, s := range stts {
		out = append(out, omap.Of("stt", s, "hangMuc", "Mục "+s, "moTa", "", "chiPhi", chiPhi))
	}
	return out
}

// Sheet 3.2 khi có opts: chỉ còn mục đang hiện trên tờ bìa, số khớp cột NO của tờ bìa. Dòng 5 = dòng tổng, từ dòng 6 = mục con.
// Dòng 3 trống (không tạo).
func TestS32OptsMucAnVaDanhSo(t *testing.T) {
	// thứ tự lưu lộn xộn: số vẫn theo thứ tự mã như tờ bìa
	cover := s32Bia(100, "3.2.7", "3.2.2", "3", "3.2")
	for _, m := range []struct {
		ten  string
		o    *exportOpts
		want []string
	}{
		{"giữ mã gốc", &exportOpts{}, []string{"3.2", "3.2.2", "3.2.7"}},
		{"đánh số lại", &exportOpts{soLai: true}, []string{"1.1", "1.1.1", "1.1.2"}},
	} {
		ws := s32Thu(omap.New(), cover, m.o)
		if len(ws.rows) != 3+len(m.want) {
			t.Errorf("%s: %d dòng, muốn %d", m.ten, len(ws.rows), 3+len(m.want))
		}
		for i, w := range m.want {
			if v := ws.cell(5+i, 1).val; v != w {
				t.Errorf("%s: dòng %d cột NO = %v, muốn %s", m.ten, 5+i, v, w)
			}
		}
		if v := ws.cell(1, 1).val; v != m.want[0]+". PHẦN HOÀN THIỆN CƠ BẢN" {
			t.Errorf("%s: tiêu đề %v", m.ten, v)
		}
		if v := ws.cell(5, 8).val; v != 1.0 {
			t.Errorf("%s: tỷ trọng dòng tổng %v", m.ten, v)
		}
	}
	if ws := s32Thu(omap.New(), cover, nil); len(ws.rows) != 3+9 {
		t.Errorf("không opts phải đủ 8 mục như bản Node: %d dòng", len(ws.rows))
	}
}

// Tổng 0 không in 100%; chưa có diện tích thì để trống KHỐI LƯỢNG, ĐƠN GIÁ; diện tích lẻ hiện phần thập phân.
func TestS32OptsSoLieu(t *testing.T) {
	for _, m := range []struct {
		dt          any
		chiPhi      float64
		kl, dg, tyT any
		fmt         string
	}{
		{"", 247.0, nil, nil, 1.0, "#,##0"},
		{"123.5", 247.0, 123.5, 2.0, 1.0, "#,##0.##"},
		{"100", 0, 100.0, 0.0, 0.0, "#,##0"},
	} {
		ws := s32Thu(omap.Of("dtBaoGia", m.dt), s32Bia(m.chiPhi, "3", "3.2", "3.2.1"), &exportOpts{})
		if kl, dg, ty := ws.cell(5, 5), ws.cell(5, 6).val, ws.cell(5, 8).val; kl.val != m.kl || dg != m.dg || ty != m.tyT || kl.st.NumFmt != m.fmt {
			t.Errorf("diện tích %q, chi phí %v: KL %v (%s), đơn giá %v, tỷ trọng %v", m.dt, m.chiPhi, kl.val, kl.st.NumFmt, dg, ty)
		}
	}
}

// Ẩn cả mục 3: không có sheet 3.2. Tên file giữ chữ Đ thành D khi có opts; không opts giữ như bản Node.
func TestS32OptsFile(t *testing.T) {
	cs := loadCases(t)
	st := newStubs(cs)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = omap.Of("maDA", "ZZ_1", "ten", "Thảo Điền đẹp")
	svc := newTestService(st, nil, &fakeRepo{})
	for _, m := range []struct {
		opts any
		ten  string
		co   bool
	}{
		{omap.Of("coverMau", "m2"), "BaoGia_Thao_Dien_dep.xlsx", false},
		{nil, "BaoGia_Thao_ien_ep.xlsx", true},
	} {
		f, err := svc.ExportBaoGia(context.Background(), "ZZ_1", nil, "xlsx", nil, nil, []any{"3"}, nil, nil, m.opts)
		if err != nil {
			t.Fatal(err)
		}
		if f.Name != m.ten {
			t.Errorf("tên file %q, muốn %q", f.Name, m.ten)
		}
		wb, _, err := svc.buildBaoGia(context.Background(), "ZZ_1", nil, nil, nil, []any{"3"}, nil, nil, m.opts)
		if err != nil {
			t.Fatal(err)
		}
		co := false
		for _, ws := range wb.sheets {
			co = co || ws.name == "3.2 Phần hoàn thiện"
		}
		if co != m.co {
			t.Errorf("opts %v: có sheet 3.2 = %v, muốn %v", m.opts, co, m.co)
		}
	}
}
