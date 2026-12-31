package assistant

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// bocData: dữ liệu mẫu với mã dòng L1..L3 (line() của service_test gán cùng lineId "1").
func bocData() *fakeData {
	d := newData()
	for i, x := range d.lines["DA-1"] {
		x.(*omap.Map).Set("lineId", "L"+strconv.Itoa(i+1))
	}
	return d
}

// catAccess: fakeAccess + quyền theo hạng mục (CatChecker): hide = hạng mục bị ẩn, deny = "hạngMục/mục" bị bỏ sửa.
type catAccess struct {
	*fakeAccess
	hide map[string]bool
	deny map[string]bool
}

func (c *catAccess) CatRules(ctx context.Context, a *actor.Actor, module string) (contracts.CatRules, error) {
	return catRules{c}, nil
}

type catRules struct{ c *catAccess }

func (r catRules) Can(tab, action string) bool  { return true }
func (r catRules) Hidden(tab, code string) bool { return r.c.hide[code] }
func (r catRules) Denied(tab, code, item, action string) bool {
	return r.c.hide[code] || r.c.deny[code+"/"+item]
}

// bocRun: chạy công cụ với staff ở tab, dự án đang mở DA-1; trả JSON cho model + thẻ gửi giao diện.
func bocRun(t *testing.T, s *Service, tab, name string, args map[string]any) (string, string) {
	t.Helper()
	tn := &turn{s: s, a: staff, tab: tab, maDA: "DA-1"}
	if fa, ok := s.access.(*fakeAccess); ok {
		tn.hid = hideSet{von: fa.hidden["von"], gia: fa.hidden["giaNCC"], pt: fa.hidden["pt"]}
	}
	res, err := s.runTool(ctxCo(), tn, call(name, args))
	if err != nil {
		t.Fatal(err)
	}
	return mustJSON(res), mustJSON(tn.propCards())
}

func bocSvc(acc contracts.AccessChecker, d *fakeData) *Service {
	s := newSvcView(nil, &fakeAccess{}, d, nil)
	s.access = acc
	return s
}

// Sửa số lượng theo STT: thẻ có trước -> sau, thucThi có lineId + giá trị trước; model không thấy thucThi.
func TestProposeLineUpdate(t *testing.T) {
	s := bocSvc(&fakeAccess{}, bocData())
	out, cards := bocRun(t, s, "boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0, 2.0}, "soLuong": 5.0, "ghiChu": "giao tuần sau"})
	if !strings.Contains(out, `"deXuat":"dx_`) || strings.Contains(out, "thucThi") || strings.Contains(out, "L1") {
		t.Errorf("model: %s", out)
	}
	for _, want := range []string{`"nhom":"boc","thaoTac":"sua","tieuDe":"Sửa số lượng, ghi chú 2 dòng"`,
		`{"truong":"soLuong","nhan":"Số lượng","truoc":2,"sau":5,"ma":"Dòng 1","tid":"t1"}`,
		`"thucThi":{"maDA":"DA-1","edits":[{"lineId":"L1","truoc":{"soLuong":2,"ghiChu":""},"fields":{"soLuong":5,"ghiChu":"giao tuần sau"},"tid":"t1"}`,
		`{"lineId":"L2"`, `"ma":"Dòng 2","id":"t2","chiTiet":"Dòng 2 · Mã SP: SPBồn cầu · NCC: Đông Á · Hạng mục: 3.2.6.1 `} {
		if !strings.Contains(cards, want) {
			t.Errorf("thẻ thiếu %s: %s", want, cards)
		}
	}
	if strings.Contains(cards, "L3") || strings.Contains(cards, "777777") {
		t.Errorf("thẻ thừa dòng / lộ số ẩn: %s", cards)
	}
	// đơn giá bán: giá trị trước là giá bán (không phải giá vốn mồi)
	_, cards = bocRun(t, s, "boc", "proposeLineUpdate", map[string]any{"q": "lavabo", "donGia": 1200000.0})
	if !strings.Contains(cards, `"fields":{"donGiaBan":1200000}`) || !strings.Contains(cards, `"truoc":{"donGiaBan":1000000}`) {
		t.Errorf("đơn giá: %s", cards)
	}
	// không đổi gì -> lỗi, không thẻ
	out, cards = bocRun(t, s, "boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0}, "soLuong": 2.0})
	if !strings.Contains(out, "Không có dòng nào cần sửa") || cards != "[]" {
		t.Errorf("không đổi: %s %s", out, cards)
	}
}

// Thẻ nhiều dòng: chiTiet có STT + tầng / phòng khác nhau; cột mã SP bị bỏ xem không vào chiTiet; tid khớp từng dòng.
func TestProposeLineDetail(t *testing.T) {
	d := bocData()
	for i, x := range d.lines["DA-1"] {
		x.(*omap.Map).Set("tang", []string{"Tầng 1", "", "Tầng 2"}[i%3]).Set("khuVuc", "WC "+strconv.Itoa(i+1))
	}
	s := bocSvc(&fakeAccess{denied: map[string]bool{"boc/maSP": true}}, d)
	_, cards := bocRun(t, s, "boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0, 2.0}, "soLuong": 7.0})
	for _, want := range []string{`"ma":"Dòng 1","id":"t1","chiTiet":"Dòng 1 · Tầng: Tầng 1 · Phòng: WC 1`,
		`"ma":"Dòng 2","id":"t2","chiTiet":"Dòng 2 · Tầng: Chưa phân tầng · Phòng: WC 2`,
		`"ma":"Dòng 2","tid":"t2"}`, `{"lineId":"L1"`, `"fields":{"soLuong":7},"tid":"t1"}`, `"fields":{"soLuong":7},"tid":"t2"}`} {
		if !strings.Contains(cards, want) {
			t.Errorf("thẻ thiếu %s: %s", want, cards)
		}
	}
	if strings.Contains(cards, "Mã SP:") {
		t.Errorf("lộ mã SP bị bỏ xem: %s", cards)
	}
}

// Bị từ chối: không quyền Sửa (theo tab đang mở), cột bị bỏ sửa, dòng ẩn giá theo người tạo, dự án khác, quá 20 dòng.
func TestProposeLineUpdateDenied(t *testing.T) {
	d := bocData()
	cases := []struct {
		acc  contracts.AccessChecker
		tab  string
		args map[string]any
		want string
	}{
		{&fakeAccess{noAct: map[string]bool{"boc/edit": true}}, "boc", map[string]any{"stt": []any{1.0}, "soLuong": 3.0}, "Bạn không có quyền Sửa ở QS > Bóc tách"},
		{&fakeAccess{noAct: map[string]bool{"chiphi/edit": true}}, "chiphi", map[string]any{"stt": []any{1.0}, "soLuong": 3.0}, "Bạn không có quyền Sửa ở QS > Chi phí"},
		{&fakeAccess{denied: map[string]bool{"boc/soLuong": true}}, "boc", map[string]any{"stt": []any{1.0}, "soLuong": 3.0}, "Bạn không được sửa cột Số lượng"},
		{&fakeAccess{denied: map[string]bool{"boc/donGia": true, "boc/markup": true, "boc/margin": true, "boc/lnVnd": true, "boc/lnPct": true}}, "boc", map[string]any{"stt": []any{1.0}, "donGia": 3.0}, "Bạn không được sửa cột Đơn giá bán"},
		{&fakeAccess{}, "boc", map[string]any{"projectCode": "DA-2", "stt": []any{1.0}, "soLuong": 3.0}, "Chỉ đề xuất sửa được dự án đang mở"},
		{&fakeAccess{}, "boc", map[string]any{"soLuong": 3.0}, "Hãy chỉ rõ dòng"},
		{&fakeAccess{}, "boc", map[string]any{"stt": []any{1.0}, "soLuong": -1.0}, "Số lượng không hợp lệ"},
		{&catAccess{fakeAccess: &fakeAccess{}, deny: map[string]bool{"3.2.1/soLuong": true}}, "boc", map[string]any{"stt": []any{1.0}, "soLuong": 3.0}, "không được sửa cột Số lượng ở hạng mục này"},
		{&catAccess{fakeAccess: &fakeAccess{}, hide: map[string]bool{"3.2.1": true}}, "boc", map[string]any{"stt": []any{1.0}, "soLuong": 3.0}, "Không có dòng nào khớp"},
		// tab Mua hàng không có mục soLuong / ghiChu: máy chủ vẫn chặn khi mục bị bỏ ở mọi tab có mục đó (takeoff itemLocked)
		{&fakeAccess{denied: map[string]bool{"boc/soLuong": true, "chiphi/soLuong": true, "export/soLuong": true, "duan/soLuong": true}}, "muahang", map[string]any{"stt": []any{1.0}, "soLuong": 3.0}, "Bạn không được sửa cột Số lượng ở QS > Mua hàng"},
		{&fakeAccess{denied: map[string]bool{"boc/ghiChu": true}, noAct: map[string]bool{"export/edit": true}}, "muahang", map[string]any{"stt": []any{1.0}, "ghiChu": "x"}, "Bạn không được sửa cột Ghi chú"},
	}
	for i, c := range cases {
		out, cards := bocRun(t, bocSvc(c.acc, d), c.tab, "proposeLineUpdate", c.args)
		if !strings.Contains(out, c.want) || cards != "[]" {
			t.Errorf("case %d: %s | %s", i, out, cards)
		}
	}
	// mục bị bỏ ở 1 tab nhưng còn tab khác sửa được (máy chủ cho ghi): vẫn đề xuất được từ tab Mua hàng
	mOut, mCards := bocRun(t, bocSvc(&fakeAccess{denied: map[string]bool{"boc/soLuong": true}}, d), "muahang", "proposeLineUpdate", map[string]any{"stt": []any{1.0}, "soLuong": 3.0})
	if !strings.Contains(mCards, `"fields":{"soLuong":3}`) {
		t.Errorf("muahang soLuong: %s | %s", mOut, mCards)
	}
	// không quyền Sửa ở mọi tab: không gửi công cụ cho model
	s := bocSvc(&fakeAccess{noAct: map[string]bool{"*/edit": true}}, d)
	ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "boc"}, "boc")
	if err != nil {
		t.Fatal(err)
	}
	if n := toolNamesOf(ts); strings.Contains(n, "proposeLineUpdate") || !strings.Contains(n, "proposeLineDelete") {
		t.Errorf("công cụ gửi model: %s", n)
	}

	// dòng bị ẩn giá theo người tạo: không đề xuất sửa giá (bỏ qua + cảnh báo), vẫn sửa số lượng được
	d2 := bocData()
	d2.lines["DA-1"][1].(*omap.Map).Set("_an", []any{"donGia", "donGiaBan"})
	s2 := bocSvc(&fakeAccess{}, d2)
	_, cards := bocRun(t, s2, "boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0, 2.0}, "donGia": 9.0})
	if !strings.Contains(cards, "Dòng 2 bị ẩn giá theo người tạo") || strings.Contains(cards, `"lineId":"L2"`) || !strings.Contains(cards, `"lineId":"L1"`) {
		t.Errorf("dòng _an sửa giá: %s", cards)
	}
	_, cards = bocRun(t, s2, "boc", "proposeLineUpdate", map[string]any{"stt": []any{2.0}, "soLuong": 9.0})
	if !strings.Contains(cards, `"lineId":"L2"`) {
		t.Errorf("dòng _an sửa số lượng: %s", cards)
	}

	// quá 20 dòng khớp
	d3 := bocData()
	for i := 0; i < 25; i++ {
		l := line(float64(10+i), "3.2.1", "Tấm "+strconv.Itoa(i), "X", 1)
		l.Set("lineId", "M"+strconv.Itoa(i))
		d3.lines["DA-1"] = append(d3.lines["DA-1"], l)
	}
	out, _ := bocRun(t, bocSvc(&fakeAccess{}, d3), "boc", "proposeLineUpdate", map[string]any{"nhom": "3.2.1", "soLuong": 1.0})
	if !strings.Contains(out, "tối đa 20 dòng") {
		t.Errorf("quá 20 dòng: %s", out)
	}
}

// Xoá: thẻ nguy hiểm, thucThi có tên + số lượng để kiểm dữ liệu đổi; dòng ẩn giá bỏ qua; không quyền Xoá -> lỗi.
func TestProposeLineDelete(t *testing.T) {
	d := bocData()
	d.lines["DA-1"][2].(*omap.Map).Set("_an", []any{"donGia"})
	s := bocSvc(&fakeAccess{}, d)
	_, cards := bocRun(t, s, "boc", "proposeLineDelete", map[string]any{"nhom": "3.2.6.1"})
	for _, want := range []string{`"thaoTac":"xoa","tieuDe":"Xoá 1 dòng bóc tách"`, `"nguyHiem":true`, `"ten":"Bồn cầu (SL 2)","ma":"Dòng 2"`,
		`"thucThi":{"maDA":"DA-1","lines":[{"lineId":"L2","ten":"Bồn cầu","soLuong":2,"tang":"","khuVuc":"Phòng khách","donGiaBan":1500000,"tid":"t1"}]}`, "Dòng 3 " + msgAnXoa} {
		if !strings.Contains(cards, want) {
			t.Errorf("thẻ thiếu %s: %s", want, cards)
		}
	}
	out, cards := bocRun(t, bocSvc(&fakeAccess{noAct: map[string]bool{"boc/delete": true}}, d), "boc", "proposeLineDelete", map[string]any{"stt": []any{1.0}})
	if !strings.Contains(out, "Bạn không có quyền Xoá ở QS > Bóc tách") || cards != "[]" {
		t.Errorf("không quyền xoá: %s", out)
	}
	out, _ = bocRun(t, s, "boc", "proposeLineDelete", map[string]any{"stt": []any{3.0}})
	if !strings.Contains(out, "Không có dòng nào xoá được") {
		t.Errorf("chỉ dòng ẩn giá: %s", out)
	}
}

// Thêm sản phẩm: thẻ có số lượng / tầng / hạng mục, cảnh báo tầng mới; SP chưa duyệt, không quyền Thêm -> lỗi; không lộ giá.
func TestProposeAddProduct(t *testing.T) {
	d := bocData()
	d.products[0].(*omap.Map).Set("recordId", 42.0).Set("muc", "Đèn")
	s := bocSvc(&fakeAccess{}, d)
	out, cards := bocRun(t, s, "sanpham", "proposeAddProduct", map[string]any{"ma": "DEN-01", "soLuong": 3.0, "tang": "Tầng 1"})
	if strings.Contains(out, "error") {
		t.Fatalf("model: %s", out)
	}
	for _, want := range []string{`"thaoTac":"them","tieuDe":"Thêm Đèn âm trần 9W vào dự án DA-1"`, `"ten":"Đèn âm trần 9W","ma":"DEN-01"`,
		`{"truong":"soLuong","nhan":"Số lượng","truoc":null,"sau":3,"tid":""}`, "Tầng Tầng 1 chưa có trong dự án",
		`"thucThi":{"maDA":"DA-1","recordId":"42","ma":"DEN-01","ten":"Đèn âm trần 9W","soLuong":3,"tang":"Tầng 1"}`} {
		if !strings.Contains(cards, want) {
			t.Errorf("thẻ thiếu %s: %s", want, cards)
		}
	}
	if strings.Contains(cards+out, "777777") {
		t.Errorf("lộ giá: %s", cards)
	}
	d.products[0].(*omap.Map).Set("daDuyet", false)
	// kể cả đang ở Danh sách sản phẩm (tab thấy được SP chờ duyệt) cũng không đề xuất thêm vào bóc tách
	for _, tab := range []string{"boc", "sanpham", "import", "dsncc"} {
		if out, cards = bocRun(t, s, tab, "proposeAddProduct", map[string]any{"ma": "DEN-01"}); !strings.Contains(out, "chưa được duyệt") || strings.Contains(cards, "thucThi") {
			t.Errorf("chưa duyệt ở tab %s: %s %s", tab, out, cards)
		}
	}
	d.products[0].(*omap.Map).Set("daDuyet", true)
	out, _ = bocRun(t, bocSvc(&fakeAccess{noAct: map[string]bool{"boc/create": true}}, d), "boc", "proposeAddProduct", map[string]any{"ma": "DEN-01"})
	if !strings.Contains(out, "Bạn không có quyền Thêm ở QS > Bóc tách") {
		t.Errorf("không quyền thêm: %s", out)
	}
	if out, _ = bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "không có"}); !strings.Contains(out, "Không tìm thấy sản phẩm") {
		t.Errorf("không thấy: %s", out)
	}
}
