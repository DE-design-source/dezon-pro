package assistant

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func newFormSvc(ai *fakeAI, acc *fakeAccess, edit bool) *Service {
	deps := Deps{Access: acc, Products: &spellSpData{fakeData: newData(), canEdit: edit}, Now: (&clock{}).now}
	if ai != nil {
		deps.AI = ai
	}
	return New(deps)
}

func runForm(t *testing.T, acc *fakeAccess, edit bool, args map[string]any) (string, *omap.Map) {
	t.Helper()
	tn := &turn{s: newFormSvc(nil, acc, edit), a: staff, tab: "sanpham"}
	tn.hid = hideSet{von: acc.hidden["von"], gia: acc.hidden["giaNCC"]}
	v, err := tn.s.runTool(ctxCo(), tn, call("openProductForm", args))
	if err != nil {
		t.Fatal(err)
	}
	return mustJSON(v), tn.form
}

func formRaw(t *testing.T, form *omap.Map, i int) *omap.Map {
	t.Helper()
	rows := jsval.AsArray(form.Val("rows"))
	if i >= len(rows) {
		t.Fatalf("thiếu dòng %d: %s", i, mustJSON(form))
	}
	return jsval.AsMap(jsval.AsMap(rows[i]).Val("raw"))
}

func TestOpenProductForm(t *testing.T) {
	args := map[string]any{"nganh": "vs", "soDong": 3.0, "sanPham": []any{map[string]any{
		"ten": "Bồn cầu treo tường", "ma": "MS885", "thuongHieu": "TOTO", "hangMuc": "bồn cầu", "giaBanLe": 12500000.0, "ckDaiLy": 20.5,
		"thongSo": []any{map[string]any{"nhan": "Bảo hành", "giaTri": "24 tháng"}, map[string]any{"nhan": "zzz lạ", "giaTri": "1"}},
	}}}
	res, form := runForm(t, &fakeAccess{}, true, args)
	if form == nil || form.Val("nganh") != "vs" || len(jsval.AsArray(form.Val("rows"))) != 3 {
		t.Fatalf("form = %s, res = %s", mustJSON(form), res)
	}
	raw := formRaw(t, form, 0)
	for k, want := range map[string]string{"TÊN SẢN PHẨM": "Bồn cầu treo tường", "MÃ SẢN PHẨM": "MS885", "HẠNG MỤC": "Bồn cầu",
		"GIÁ BÁN LẺ": "12500000", "CHIẾT KHẤU ĐẠI LÝ (%)": "20,5", "BẢO HÀNH (năm)": "2"} {
		if raw.Val(k) != want {
			t.Errorf("%s = %v, muốn %s", k, raw.Val(k), want)
		}
	}
	if !strings.Contains(res, "zzz lạ") {
		t.Errorf("thông số không nhận ra phải báo model: %s", res)
	}
	// hạng mục không thuộc ngành: không điền, báo danh sách đúng
	res, form = runForm(t, &fakeAccess{}, true, map[string]any{"nganh": "gach", "sanPham": []any{map[string]any{"ten": "A", "hangMuc": "Bồn cầu"}}})
	if formRaw(t, form, 0).Has("HẠNG MỤC") || !strings.Contains(res, "Gạch lát nền") {
		t.Errorf("hạng mục sai ngành: %s | %s", mustJSON(form), res)
	}
	// không nêu gì: vẫn mở 1 dòng trống
	if _, form = runForm(t, &fakeAccess{}, true, map[string]any{}); len(jsval.AsArray(form.Val("rows"))) != 1 {
		t.Errorf("form trống = %s", mustJSON(form))
	}
}

func TestOpenProductFormDenied(t *testing.T) {
	args := map[string]any{"nganh": "den", "sanPham": []any{map[string]any{"ten": "Đèn", "giaBanLe": 987654.0, "ckDaiLy": 37.0}}}
	if res, form := runForm(t, &fakeAccess{noAct: map[string]bool{"import/create": true}}, true, args); form != nil || !strings.Contains(res, "không có quyền") {
		t.Errorf("thiếu quyền Nhập dữ liệu: %s", res)
	}
	if res, form := runForm(t, &fakeAccess{}, false, args); form != nil || !strings.Contains(res, msgSpNoNhap) {
		t.Errorf("tài khoản không sửa sản phẩm: %s", res)
	}
	for _, acc := range []*fakeAccess{
		{hidden: map[string]bool{"von": true, "giaNCC": true}},
		{denied: map[string]bool{"import/giaBanLe": true, "import/ckDaiLy": true}},
	} {
		res, form := runForm(t, acc, true, args)
		if s := mustJSON(form) + res; strings.Contains(s, "987654") || strings.Contains(s, `"37"`) || !strings.Contains(s, "bị ẩn theo quyền") {
			t.Errorf("giá bị ẩn vẫn ra bảng: %s", s)
		}
	}
}

func TestChatProductForm(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{calls(call("openProductForm", map[string]any{"nganh": "den"})), say("Bạn điền bảng nhé")}}
	r, err := newFormSvc(ai, &fakeAccess{}, true).Chat(ctxCo(), staff, ask("thêm sản phẩm đèn mới"))
	if err != nil {
		t.Fatal(err)
	}
	if f := jsval.AsMap(r.Val("productForm")); f == nil || f.Val("nganh") != "den" {
		t.Fatalf("thiếu productForm: %s", mustJSON(r))
	}
	r, err = newFormSvc(&fakeAI{script: []*gemini.Reply{say("chào")}}, &fakeAccess{}, true).Chat(ctxCo(), staff, ask("chào"))
	if err != nil || r.Has("productForm") {
		t.Fatalf("không gọi công cụ thì không có productForm: %v %s", err, mustJSON(r))
	}
}

func xlsxOf(t *testing.T, sheet string, rows [][]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	_ = f.SetSheetName("Sheet1", sheet)
	for i := range rows {
		c, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow(sheet, c, &rows[i]); err != nil {
			t.Fatal(err)
		}
	}
	var b bytes.Buffer
	if err := f.Write(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func importOf(t *testing.T, ai *fakeAI, acc *fakeAccess, data []byte) *omap.Map {
	t.Helper()
	r, err := newFormSvc(ai, acc, true).ImportExcel(ctxCo(), staff, SpellcheckInput{FileName: "bao-gia.xlsx", Data: data})
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsMap(r.Val("productForm"))
}

func TestImportExcelAI(t *testing.T) {
	data := xlsxOf(t, "Bang gia", [][]any{{"CÔNG TY ABC"}, {"No", "Item", "Ref", "Niêm yết", "Thành tiền", "Off"},
		{1, "Sơn phủ bóng", "S-01", "1,250,000", "2,500,000", "35%"}, {2, "Sơn phủ mờ", "S-02", "980.000", "980.000", "35%"}})
	rule := `{"skipSheet":false,"headerRow":2,"dataStartRow":3,"columns":[{"col":"B","field":"ten","mode":"direct"},{"col":"C","field":"ma","mode":"direct"}],
		"nganh":"son2","hangMuc":"Ngoại thất","giaCol":"D","ckCol":"F"}`
	ai := &fakeAI{script: []*gemini.Reply{say(rule)}}
	form := importOf(t, ai, &fakeAccess{}, data)
	if ai.calls != 1 || form.Val("nganh") != "son2" || len(jsval.AsArray(form.Val("rows"))) != 2 {
		t.Fatalf("ai=%d form=%s", ai.calls, mustJSON(form))
	}
	a, b := formRaw(t, form, 0), formRaw(t, form, 1)
	if a.Val("GIÁ BÁN LẺ") != "1250000" || b.Val("GIÁ BÁN LẺ") != "980000" || a.Val("CHIẾT KHẤU ĐẠI LÝ (%)") != "35%" || a.Val("HẠNG MỤC") != "Sơn ngoại thất" {
		t.Errorf("dòng = %s | %s", mustJSON(a), mustJSON(b))
	}
	form = importOf(t, &fakeAI{script: []*gemini.Reply{say(rule)}}, &fakeAccess{hidden: map[string]bool{"von": true, "giaNCC": true}}, data)
	if s := mustJSON(form); strings.Contains(s, "1250000") || strings.Contains(s, "35%") {
		t.Errorf("giá bị ẩn vẫn ra bảng: %s", s)
	}
}

func TestImportExcelDenied(t *testing.T) {
	data := makeFlatTestXLSX(t)
	in := SpellcheckInput{FileName: "a.xlsx", Data: data}
	for name, s := range map[string]*Service{
		"thiếu quyền Nhập dữ liệu": newFormSvc(&fakeAI{}, &fakeAccess{noAct: map[string]bool{"import/create": true}}, true),
		"không sửa sản phẩm":       newFormSvc(&fakeAI{}, &fakeAccess{}, false),
	} {
		if _, err := s.ImportExcel(ctxCo(), staff, in); code(err) != 403 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := newFormSvc(&fakeAI{}, &fakeAccess{}, true).ImportExcel(context.Background(), staff, in); code(err) != 400 {
		t.Errorf("chưa chọn công ty: %v", err)
	}
	if _, err := newFormSvc(nil, &fakeAccess{}, true).ImportExcel(ctxCo(), staff, in); code(err) != 503 {
		t.Errorf("chưa cấu hình AI: %v", err)
	}
}

func TestImportGia(t *testing.T) {
	for s, want := range map[string]float64{"500,000": 500000, "1.250.000 đ": 1250000, "1,250,000.00": 1250000, "850.000,50": 850000, "124,321,000": 124321000,
		"98000": 98000, "Liên hệ": 0, "": 0, "-5000": 0} {
		if g := importGia(s); g != want {
			t.Errorf("importGia(%q) = %v, muốn %v", s, g, want)
		}
	}
}

// "Thêm sản phẩm" ở tab Bóc tách là thêm vào bóc tách; chỉ tab quản lý sản phẩm mới mở bảng tạo sản phẩm mới.
func TestThemSanPhamTheoTab(t *testing.T) {
	for tab, moi := range map[string]bool{"sanpham": true, "import": true, "dsncc": true, "boc": false, "dash": false, "chiphi": false, "duan": false} {
		ai := &fakeAI{script: []*gemini.Reply{calls(call("openProductForm", map[string]any{"nganh": "vs"})), say("ok")}}
		s := newFormSvc(ai, &fakeAccess{}, true)
		r, err := s.Chat(ctxCo(), staff, omap.Of("tab", tab, "messages", []any{omap.Of("role", "user", "text", "thêm sản phẩm bồn cầu TOTO")}))
		if err != nil {
			t.Fatal(tab, err)
		}
		if r.Has("productForm") != moi {
			t.Errorf("%s: productForm = %v, muốn %v", tab, r.Has("productForm"), moi)
		}
		if sys := ai.system[0]; strings.Contains(sys, themMoi) != moi || strings.Contains(sys, themBoc) == moi {
			t.Errorf("%s: chỉ dẫn thêm sản phẩm sai tab", tab)
		}
		tools, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: tab}, tab)
		if err != nil {
			t.Fatal(tab, err)
		}
		co := false
		for _, x := range tools {
			co = co || x.Name == "openProductForm"
		}
		if co != moi {
			t.Errorf("%s: gửi openProductForm = %v, muốn %v", tab, co, moi)
		}
	}
}
