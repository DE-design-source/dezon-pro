package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// spVariantSvc: 4 biến thể cùng mã B347 (khác kích thước / màu / trạng thái duyệt, cùng thương hiệu); biến thể 4 ẩn màu theo người tạo.
func spVariantSvc(acc *fakeAccess) *Service {
	d := spPropData()
	v := func(id float64, kt, mau string, duyet bool, extra ...any) *omap.Map {
		return omap.Of(append([]any{"ma", "B347", "ten", "Lavabo B347", "thuongHieu", "Inax", "dvt", "Cái", "kichThuocVS", kt, "mauSac", mau,
			"recordId", id, "daDuyet", duyet, "raw", omap.Of("ten_sp", "Lavabo B347")}, extra...)...)
	}
	d.products = append(d.products, v(21, "600x400", "Trắng", true), v(22, "600x400", "Xám", true), v(23, "800x450", "Trắng", false),
		v(24, "800x450", "Đen", true, "_an", []any{"mauSac"}))
	s := newSvcView(nil, acc, d, nil)
	s.products = &spRightsData{fakeData: d, edit: true, duyet: true}
	return s
}

func cardOf(t *testing.T, s *Service, name string, args map[string]any) (*omap.Map, string) {
	t.Helper()
	tn := &turn{s: s, a: staff, tab: "sanpham"}
	v, err := s.runTool(ctxCo(), tn, call(name, args))
	if err != nil {
		t.Fatal(err)
	}
	res, _ := omap.MarshalString(v)
	cs := tn.propCards()
	if len(cs) != 1 {
		t.Fatalf("muốn 1 thẻ, có %d: %s", len(cs), res)
	}
	return cs[0].(*omap.Map), res
}

// Thẻ sửa 4 biến thể trùng mã: 4 id riêng, chiTiet khác nhau (chỉ thuộc tính khác nhau, luôn kèm mã, không có trường ẩn theo
// người tạo), thayDoi + item thucThi mang tid khớp; model nhận id + chiTiet, không có thucThi.
func TestProposalVariantTargets(t *testing.T) {
	s := spVariantSvc(&fakeAccess{})
	c, res := cardOf(t, s, "proposeProductUpdate", map[string]any{"maSP": []any{"sp:21", "sp:22", "sp:23", "sp:24"}, "ten": "Lavabo B347 mới"})
	dt := jsval.AsArray(c.Val("doiTuong"))
	if len(dt) != 4 {
		t.Fatalf("doiTuong: %s", mustJSON(dt))
	}
	want := []string{"B347 · Kích thước: 600x400 · Màu: Trắng · Duyệt: Đã duyệt", "B347 · Kích thước: 600x400 · Màu: Xám · Duyệt: Đã duyệt",
		"B347 · Kích thước: 800x450 · Màu: Trắng · Duyệt: Chưa duyệt", "B347 · Kích thước: 800x450 · Duyệt: Đã duyệt"}
	keyOf := map[string]string{}
	for i, x := range dt {
		o := jsval.AsMap(x)
		id := "t" + jsval.ToString(float64(i+1))
		if jsval.S(o.Val("id")) != id || jsval.S(o.Val("chiTiet")) != want[i] {
			t.Errorf("đối tượng %d: %s", i, mustJSON(o))
		}
		keyOf[id] = jsval.ToString(float64(21 + i))
	}
	for _, x := range jsval.AsArray(c.Val("thayDoi")) {
		o := jsval.AsMap(x)
		if keyOf[jsval.S(o.Val("tid"))] == "" {
			t.Errorf("thayDoi thiếu tid: %s", mustJSON(o))
		}
	}
	edits := jsval.AsArray(jsval.AsMap(c.Val("thucThi")).Val("edits"))
	if len(edits) != 4 {
		t.Fatalf("edits: %s", mustJSON(edits))
	}
	for _, x := range edits {
		o := jsval.AsMap(x)
		if tid := jsval.S(o.Val("tid")); keyOf[tid] == "" || keyOf[tid] != jsval.S(o.Val("key")) {
			t.Errorf("edit tid không khớp: %s", mustJSON(o))
		}
	}
	if strings.Contains(mustJSON(c), "Đen") || strings.Contains(res, "Đen") {
		t.Errorf("lộ màu bị ẩn theo người tạo: %s", mustJSON(c))
	}
	if strings.Contains(res, "thucThi") || !strings.Contains(res, `"id":"t4"`) || !strings.Contains(res, "Màu: Xám") {
		t.Errorf("bản cho model: %s", res)
	}

	// duyệt / xoá: item thucThi cũng mang tid
	c, _ = cardOf(t, s, "proposeProductApprove", map[string]any{"maSP": []any{"sp:23", "sp:24"}, "duyet": false})
	if !strings.Contains(mustJSON(c.Val("thucThi")), `"key":"24","ten":"Lavabo B347","truoc":{"daDuyet":true},"tid":"t1"`) {
		t.Errorf("duyệt: %s", mustJSON(c))
	}
	c, _ = cardOf(t, s, "proposeProductDelete", map[string]any{"maSP": []any{"sp:21", "sp:23"}})
	if !strings.Contains(mustJSON(c.Val("thucThi")), `"key":"23","ma":"B347","ten":"Lavabo B347","tid":"t2"`) ||
		!strings.Contains(mustJSON(c.Val("doiTuong")), `"chiTiet":"B347 · Kích thước: 800x450 · Duyệt: Chưa duyệt"`) {
		t.Errorf("xoá: %s", mustJSON(c))
	}
}

// Mục Thông số bị bỏ xem: kích thước / màu không vào chiTiet.
func TestProposalDetailHidden(t *testing.T) {
	s := spVariantSvc(&fakeAccess{denied: map[string]bool{"sanpham/thongSo": true}})
	c, _ := cardOf(t, s, "proposeProductUpdate", map[string]any{"maSP": []any{"sp:21", "sp:23"}, "ten": "X"})
	out := mustJSON(c.Val("doiTuong"))
	if strings.Contains(out, "Kích thước") || strings.Contains(out, "Màu") || !strings.Contains(out, `"chiTiet":"B347 · Duyệt: Chưa duyệt"`) {
		t.Errorf("chiTiet khi bỏ xem Thông số: %s", out)
	}
}

// detail / tidsOK: thuộc tính chỉ có ở 1 đối tượng vẫn là khác nhau; 1 đối tượng chiTiet rỗng; item thiếu / sai tid -> không hợp lệ.
func TestProposalDetailRules(t *testing.T) {
	p := newProposal("boc", "sua", "x").target("A", "Dòng 1", "Tầng", "1", "Phòng", "WC").target("B", "Dòng 2", "Tầng", "1")
	p.detail()
	if got := mustJSON(p.doiTuong); !strings.Contains(got, `"chiTiet":"Dòng 1 · Phòng: WC"`) || !strings.Contains(got, `"chiTiet":"Dòng 2"`) {
		t.Errorf("detail: %s", got)
	}
	one := newProposal("boc", "sua", "x").target("A", "Dòng 1", "Tầng", "1")
	one.detail()
	if jsval.S(one.doiTuong[0].Val("chiTiet")) != "" {
		t.Errorf("1 đối tượng phải rỗng")
	}
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	tn.init(s)
	bad := newProposal("boc", "sua", "x").target("A", "Dòng 1").exec(omap.Of("edits", []any{omap.Of("lineId", "L1")}))
	if o, _ := tn.offer(bad); !strings.Contains(mustJSON(o), "Đề xuất không hợp lệ") || len(tn.props) != 0 {
		t.Errorf("thiếu tid phải lỗi: %s", mustJSON(o))
	}
	bad = newProposal("boc", "sua", "x").target("A", "Dòng 1").exec(omap.Of("edits", []any{omap.Of("lineId", "L1", "tid", "t9")}))
	if o, _ := tn.offer(bad); !strings.Contains(mustJSON(o), "Đề xuất không hợp lệ") {
		t.Errorf("tid sai phải lỗi: %s", mustJSON(o))
	}
	ok := newProposal("boc", "sua", "x").target("A", "Dòng 1")
	ok.exec(omap.Of("edits", []any{ok.item(omap.Of("lineId", "L1"))}))
	if o, _ := tn.offer(ok); strings.Contains(mustJSON(o), "error") {
		t.Errorf("tid đúng: %s", mustJSON(o))
	}
}
