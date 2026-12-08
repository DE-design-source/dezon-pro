package assistant

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// spRightsData: nguồn sản phẩm giả có quyền sửa / duyệt theo tài khoản (như materials.SpPerms / SpApprovalRights).
type spRightsData struct {
	*fakeData
	edit, duyet bool
}

func (d *spRightsData) SpPerms(ctx context.Context, a *actor.Actor) (bool, bool, bool, error) {
	return d.edit, d.duyet, a.IsAdmin(), nil
}

func (d *spRightsData) SpApprovalRights(ctx context.Context, a *actor.Actor) (bool, bool, error) {
	return d.duyet, false, nil
}

var spAdmin = &actor.Actor{UID: 1.0, U: "sep", R: "admin", CT: "ct-1"}

func spPropData() *fakeData {
	d := newData()
	d.products = []any{
		omap.Of("ma", "DEN-01", "ten", "Đèn âm trần", "thuongHieu", "Philips", "ncc", "Philips VN", "dvt", "Cái", "giaBanLe", 100000.0,
			"ckDaiLy", 20.0, "donGiaVon", 80000.0, "recordId", 11.0, "daDuyet", false,
			"raw", omap.Of("ten_sp", "Đèn âm trần", "thuong_hieu", "Philips", "gia_ban_le", "100000", "ck_dai_ly_pct", "20",
				"ghi_chu", "gọi 0909123456", "trang_thai", "Đang kinh doanh", "dvt", "Cái")),
		omap.Of("ma", "DEN-02", "ten", "Đèn kho chung", "recordId", 12.0, "spChung", true, "raw", omap.New()),
		omap.Of("ma", "DEN-03", "ten", "Đèn của người khác", "giaBanLe", 0.0, "recordId", 13.0, "daDuyet", true,
			"raw", omap.Of("gia_ban_le", "", "_an", []any{"gia_ban_le"}), "_an", []any{"giaBanLe"}),
		omap.Of("ma", "SKU-X", "ten", "Biến thể 1", "recordId", 14.0, "raw", omap.New()),
		omap.Of("ma", "SKU-X", "ten", "Biến thể 2", "recordId", 15.0, "raw", omap.New()),
	}
	return d
}

func newSpSvc(acc *fakeAccess, edit, duyet bool) *Service {
	s := newSvcView(nil, acc, spPropData(), nil)
	s.products = &spRightsData{fakeData: spPropData(), edit: edit, duyet: duyet}
	return s
}

// runProp: chạy 1 công cụ đề xuất ở tab Danh sách sản phẩm; trả JSON gửi model và JSON thẻ gửi giao diện.
func runProp(s *Service, a *actor.Actor, name string, args map[string]any) (res, cards string) {
	if a == nil {
		a = staff
	}
	tn := &turn{s: s, a: a, tab: "sanpham"}
	if fa, ok := s.access.(*fakeAccess); ok {
		tn.hid = hideSet{von: fa.hidden["von"], gia: fa.hidden["giaNCC"], pt: fa.hidden["pt"]}
	}
	v, err := s.runTool(ctxCo(), tn, call(name, args))
	if err != nil {
		return "ERR:" + err.Error(), ""
	}
	res, _ = omap.MarshalString(v)
	cards, _ = omap.MarshalString(omap.Of("c", tn.propCards()))
	return res, cards
}

func TestProposeProductUpdate(t *testing.T) {
	s := newSpSvc(&fakeAccess{}, true, false)
	res, cards := runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01", "DEN-02", "SKU-X", "KHONG-CO"},
		"giaBanLe": 120000.4, "ghiChu": "mới"})
	if strings.Contains(res, "thucThi") || strings.Contains(res, "0909123456") || !strings.Contains(res, "CHƯA ghi") {
		t.Errorf("bản cho model: %s", res)
	}
	for _, w := range []string{`"nhom":"sp","thaoTac":"sua"`, `"truong":"giaBanLe","nhan":"Giá bán lẻ","truoc":100000,"sau":120000`,
		`"lark":"GIÁ BÁN LẺ","col":"gia_ban_le","money":true`, `"key":"11"`, `"truong":"ghiChu"`, `kho chung Dezon`, `khớp 2 sản phẩm`,
		`Không tìm thấy sản phẩm KHONG-CO`, `phải duyệt lại`, `"soDong":1`} {
		if !strings.Contains(cards, w) {
			t.Errorf("thẻ thiếu %s: %s", w, cards)
		}
	}
	// giá trị mới trùng giá trị đang có -> không đề xuất
	res, cards = runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01"}, "trangThai": "dang kinh doanh"})
	if !strings.Contains(res, "giá trị mới trùng") || cards != `{"c":[]}` {
		t.Errorf("trùng giá trị: %s %s", res, cards)
	}
	if res, _ = runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01"}, "trangThai": "Bỏ"}); !strings.Contains(res, "chỉ nhận") {
		t.Errorf("trạng thái lạ: %s", res)
	}
	if res, _ = runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01"}, "ckDaiLy": 120.0}); !strings.Contains(res, "từ 0 đến 100") {
		t.Errorf("CK > 100: %s", res)
	}
	many := []any{}
	for i := 0; i < 21; i++ {
		many = append(many, "DEN-01")
	}
	if res, _ = runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": many, "ghiChu": "x"}); !strings.Contains(res, "tối đa 20") {
		t.Errorf("quá 20: %s", res)
	}
}

// Quyền: tab Sửa, quyền sửa sản phẩm của tài khoản, mục nhỏ, nhóm số ẩn, ẩn theo người tạo.
func TestProposeProductUpdateDenied(t *testing.T) {
	cases := []struct {
		name string
		acc  *fakeAccess
		edit bool
		args map[string]any
		want string
	}{
		{"không Sửa ở tab", &fakeAccess{noAct: map[string]bool{"sanpham/edit": true}}, true, map[string]any{"ghiChu": "x"},
			"Bạn không có quyền Sửa ở QS > Danh sách sản phẩm"},
		{"không sp_edit", &fakeAccess{}, false, map[string]any{"ghiChu": "x"}, msgSpNoEdit},
		{"mục nhỏ ghi chú", &fakeAccess{denied: map[string]bool{"sanpham/ghi_chu": true}}, true, map[string]any{"ghiChu": "x"},
			"Bạn không được sửa Ghi chú"},
		{"giaNCC ẩn", &fakeAccess{hidden: map[string]bool{"giaNCC": true}}, true, map[string]any{"giaBanLe": 1.0}, "không được sửa Giá bán lẻ"},
		{"von ẩn", &fakeAccess{hidden: map[string]bool{"von": true}}, true, map[string]any{"ckDaiLy": 5.0}, "không được sửa % Chiết khấu"},
		{"giá bán lẻ bỏ xem -> không sửa CK", &fakeAccess{denied: map[string]bool{"sanpham/gia_ban_le": true}}, true,
			map[string]any{"ckDaiLy": 5.0}, "không được sửa % Chiết khấu"},
	}
	for _, c := range cases {
		s := newSpSvc(c.acc, c.edit, false)
		c.args["maSP"] = []any{"DEN-01"}
		res, cards := runProp(s, nil, "proposeProductUpdate", c.args)
		if !strings.Contains(res, c.want) || strings.Contains(cards, `"id"`) {
			t.Errorf("%s: %s %s", c.name, res, cards)
		}
	}
	// không cài quyền sửa sản phẩm (nguồn khác materials) -> không đề xuất
	s := newSvcView(nil, &fakeAccess{}, spPropData(), nil)
	if res, _ := runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01"}, "ghiChu": "x"}); !strings.Contains(res, msgSpNoEdit) {
		t.Errorf("thiếu quyền sửa SP: %s", res)
	}
	// giá ẩn theo người tạo: bỏ qua, không đưa số lên thẻ
	s = newSpSvc(&fakeAccess{}, true, false)
	res, cards := runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-03"}, "giaBanLe": 5.0})
	if !strings.Contains(res, "bị ẩn / khoá theo người tạo") || cards != `{"c":[]}` {
		t.Errorf("ẩn theo người tạo: %s %s", res, cards)
	}
	// tool không gửi cho model khi thiếu quyền Sửa
	s = newSpSvc(&fakeAccess{noAct: map[string]bool{"sanpham/edit": true}}, true, false)
	ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "sanpham"}, "sanpham")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(toolNamesOf(ts), "proposeProductUpdate") {
		t.Errorf("thiếu quyền Sửa mà vẫn gửi proposeProductUpdate")
	}
}

func TestProposeProductApprove(t *testing.T) {
	s := newSpSvc(&fakeAccess{}, true, false)
	if res, _ := runProp(s, nil, "proposeProductApprove", map[string]any{"maSP": []any{"DEN-01"}}); !strings.Contains(res, msgSpNoDuyet) {
		t.Errorf("không có quyền duyệt: %s", res)
	}
	s = newSpSvc(&fakeAccess{}, false, true)
	res, cards := runProp(s, nil, "proposeProductApprove", map[string]any{"maSP": []any{"DEN-01", "DEN-03"}})
	for _, w := range []string{`"thaoTac":"duyet"`, `"truoc":"Chưa duyệt","sau":"Đã duyệt"`, `"approve":true`, `"key":"11"`,
		`"truoc":{"daDuyet":false}`, `DEN-03 đã ở trạng thái Đã duyệt`} {
		if !strings.Contains(cards, w) {
			t.Errorf("thẻ duyệt thiếu %s: %s", w, cards)
		}
	}
	if strings.Contains(res, "thucThi") {
		t.Errorf("model thấy thucThi: %s", res)
	}
	res, cards = runProp(s, nil, "proposeProductApprove", map[string]any{"maSP": []any{"DEN-03"}, "duyet": false})
	if !strings.Contains(cards, `"truoc":"Đã duyệt","sau":"Chưa duyệt"`) || !strings.Contains(cards, `"approve":false`) {
		t.Errorf("bỏ duyệt: %s %s", res, cards)
	}
	s = newSpSvc(&fakeAccess{denied: map[string]bool{"sanpham/duyet": true}}, false, true)
	if res, _ = runProp(s, nil, "proposeProductApprove", map[string]any{"maSP": []any{"DEN-01"}}); !strings.Contains(res, "Trạng thái duyệt") {
		t.Errorf("cột duyệt bị bỏ xem: %s", res)
	}
}

func TestProposeProductDelete(t *testing.T) {
	s := newSpSvc(&fakeAccess{}, true, false)
	_, cards := runProp(s, nil, "proposeProductDelete", map[string]any{"maSP": []any{"DEN-01"}, "lyDo": "trùng mã"})
	for _, w := range []string{`"thaoTac":"xoa"`, `"nguyHiem":true`, `"mode":"yeuCau"`, `"lyDo":"trùng mã"`, `Gửi yêu cầu xoá 1 sản phẩm`} {
		if !strings.Contains(cards, w) {
			t.Errorf("staff xoá thiếu %s: %s", w, cards)
		}
	}
	_, cards = runProp(s, spAdmin, "proposeProductDelete", map[string]any{"maSP": []any{"DEN-01", "DEN-02"}})
	for _, w := range []string{`"mode":"xoa"`, `Xoá 1 sản phẩm khỏi danh mục`, `không hoàn tác được`, `kho chung Dezon`} {
		if !strings.Contains(cards, w) {
			t.Errorf("admin xoá thiếu %s: %s", w, cards)
		}
	}
	s = newSpSvc(&fakeAccess{noAct: map[string]bool{"sanpham/delete": true}}, true, false)
	res, cards := runProp(s, spAdmin, "proposeProductDelete", map[string]any{"maSP": []any{"DEN-01"}})
	if !strings.Contains(res, "Bạn không có quyền Xoá ở QS > Danh sách sản phẩm") || cards != `{"c":[]}` {
		t.Errorf("thiếu quyền Xoá: %s %s", res, cards)
	}
}

// Nhiều sản phẩm trùng mã (biến thể): mã trần thì bỏ qua kèm danh sách ứng viên có khoá sp:...; khoá sp:<recordId> chọn đúng 1 sản phẩm.
func TestProposeProductTrungMa(t *testing.T) {
	s := newSpSvc(&fakeAccess{}, true, false)
	res, cards := runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"SKU-X"}, "ghiChu": "x"})
	for _, w := range []string{"khớp 2 sản phẩm", "sp:14 = Biến thể 1", "sp:15 = Biến thể 2", "chưa duyệt"} {
		if !strings.Contains(res, w) {
			t.Errorf("thiếu %q: %s", w, res)
		}
	}
	if cards != `{"c":[]}` {
		t.Errorf("mã trần trùng không được ra thẻ: %s", cards)
	}
	res, cards = runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"sp:15"}, "ghiChu": "x"})
	if !strings.Contains(cards, `"key":"15"`) || strings.Contains(cards, `"key":"14"`) || !strings.Contains(cards, "Biến thể 2") {
		t.Errorf("khoá sp:15: %s | %s", res, cards)
	}
	if res, _ = runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"sp:99"}, "ghiChu": "x"}); !strings.Contains(res, "Không tìm thấy sản phẩm sp:99") {
		t.Errorf("khoá lạ: %s", res)
	}
	// searchProducts trả khoá riêng cho từng biến thể
	if got := runJS(t, s, "searchProducts", map[string]any{"q": "SKU-X"}); !strings.Contains(got, `"khoa":"sp:14"`) || !strings.Contains(got, `"khoa":"sp:15"`) {
		t.Errorf("searchProducts thiếu khoa: %s", got)
	}
}
