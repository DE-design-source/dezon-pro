package assistant

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/omap"
)

func sp(ma, ten, muc, nganh, th, ncc string, da bool) *omap.Map {
	return omap.Of("ma", ma, "ten", ten, "hangMuc", "", "nhom", "", "nganh", nganh, "muc", muc, "thuongHieu", th, "ncc", ncc,
		"dvt", "Cái", "moTa", "", "giaBanLe", bait, "ckDaiLy", bait, "donGiaVon", bait, "daDuyet", da, "nguoiTao", "an")
}

// spData: 8 sản phẩm: 4 Thiết bị đèn (1 dòng bị ẩn thương hiệu / NCC theo người tạo), 1 vệ sinh, 1 công tắc, 1 sơn nước, 1 kho chung.
func spData() *fakeData {
	d := newData()
	h := sp("H1", "Sản phẩm ẩn", "Thiết bị đèn", "den", "", "", true)
	h.Set("_an", []any{"thuongHieu", "ncc", "giaBanLe"})
	k := sp("K1", "Gạch kho chung", "Ốp lát", "gach", "Viglacera", "Dezon", true)
	k.Set("spChung", true)
	d.products = []any{
		sp("D1", "Đèn âm trần 9W", "Thiết bị đèn", "den", "Philips", "NCC A", true),
		sp("D2", "Đèn ống bơ", "Thiết bị đèn", "den", "Philips", "NCC A", false),
		sp("D3", "Đèn rọi ray", "Thiết bị đèn", "den", "Panasonic", "NCC B", false),
		sp("V1", "Bồn cầu 1 khối", "Thiết bị vệ sinh", "vs", "TOTO", "NCC C", true),
		sp("C1", "Công tắc đôi", "Công tắc - ổ cắm", "ct", "Panasonic", "NCC B", true),
		sp("S1", "Sơn mẫu", "Sơn nước", "son2", "Dulux", "NCC D", false),
		h, k,
	}
	return d
}

func runJS(t *testing.T, s *Service, name string, args map[string]any) string {
	t.Helper()
	v, err := s.runTool(ctxCo(), &turn{a: staff}, call(name, args))
	if err != nil {
		t.Fatalf("%s %v: lỗi hệ thống %v", name, args, err)
	}
	out, _ := omap.MarshalString(v)
	return out
}

func TestProductStatsCounts(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, spData())
	got := runJS(t, s, "productStats", nil)
	want := `{"phamVi":"Toàn bộ danh mục sản phẩm người hỏi xem được (mọi hạng mục)","boLoc":{},"tong":8,"daDuyet":5,"chuaDuyet":3,"khoChungDezon":1,` +
		`"theoHangMuc":[{"ma":"3.2.2","ten":"Sơn nước","nganh":"son2","tong":1,"daDuyet":0,"chuaDuyet":1},` +
		`{"ma":"3.2.4","ten":"Ốp lát","nganh":"gach","tong":1,"daDuyet":1,"chuaDuyet":0},` +
		`{"ma":"3.2.5","ten":"Thiết bị vệ sinh","nganh":"vs","tong":1,"daDuyet":1,"chuaDuyet":0},` +
		`{"ma":"3.2.6.1","ten":"Thiết bị đèn","nganh":"den","tong":4,"daDuyet":2,"chuaDuyet":2},` +
		`{"ma":"3.2.6.2","ten":"Công tắc - ổ cắm","nganh":"ct","tong":1,"daDuyet":1,"chuaDuyet":0}],` +
		`"theoThuongHieu":[{"thuongHieu":"Panasonic","tong":2,"daDuyet":1,"chuaDuyet":1},{"thuongHieu":"Philips","tong":2,"daDuyet":1,"chuaDuyet":1},` +
		`{"thuongHieu":"(ẩn theo quyền)","tong":1,"daDuyet":1,"chuaDuyet":0},{"thuongHieu":"Dulux","tong":1,"daDuyet":0,"chuaDuyet":1},` +
		`{"thuongHieu":"TOTO","tong":1,"daDuyet":1,"chuaDuyet":0},{"thuongHieu":"Viglacera","tong":1,"daDuyet":1,"chuaDuyet":0}],"soThuongHieu":5,`
	if !strings.HasPrefix(got, want) {
		t.Errorf("toàn danh mục:\n%s\nmuốn:\n%s", got, want)
	}
	if !strings.HasSuffix(got, `"soNcc":5,"anTheoQuyen":[],"truncated":false}`) || strings.Contains(got, "777777") {
		t.Errorf("đuôi / giá lọt: %s", got)
	}
	// top N
	if got := runJS(t, s, "productStats", map[string]any{"top": 1.0}); !strings.Contains(got, `"theoNcc":[{"ncc":"NCC A","tong":2,`) ||
		strings.Count(got, `"ncc":`) != 1 {
		t.Errorf("top 1: %s", got)
	}

	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"hangMuc": "3.2.6.1"}, `"tong":4,"daDuyet":2,"chuaDuyet":2,`},
		{map[string]any{"hangMuc": "Thiết bị đèn"}, `"tong":4,"daDuyet":2,"chuaDuyet":2,`},
		{map[string]any{"hangMuc": "3.2.6.1 Thiết bị đèn"}, `"tong":4,"daDuyet":2,"chuaDuyet":2,`},
		{map[string]any{"hangMuc": "3.2.6"}, `"tong":5,"daDuyet":3,"chuaDuyet":2,`},
		{map[string]any{"hangMuc": "3.2"}, `"tong":8,"daDuyet":5,"chuaDuyet":3,`},
		{map[string]any{"hangMuc": "3.2.2"}, `"tong":1,"daDuyet":0,"chuaDuyet":1,`},
		{map[string]any{"nganh": "den"}, `"tong":4,"daDuyet":2,"chuaDuyet":2,`},
		{map[string]any{"nganh": "VS"}, `"tong":1,"daDuyet":1,"chuaDuyet":0,`},
		{map[string]any{"nganh": "Thiết bị vệ sinh"}, `"tong":1,"daDuyet":1,"chuaDuyet":0,`},
		{map[string]any{"hangMuc": "3.2.6.1", "trangThaiDuyet": "da_duyet"}, `"tong":2,"daDuyet":2,"chuaDuyet":0,`},
		{map[string]any{"hangMuc": "3.2.6.1", "trangThaiDuyet": "chua_duyet"}, `"tong":2,"daDuyet":0,"chuaDuyet":2,`},
		{map[string]any{"trangThaiDuyet": "Đã duyệt"}, `"tong":5,"daDuyet":5,"chuaDuyet":0,`},
		{map[string]any{"trangThaiDuyet": "tat_ca"}, `"tong":8,`},
		{map[string]any{"q": "đèn"}, `"tong":3,`},
		// lọc theo trường bị ẩn theo người tạo: không xét dòng đó, báo boQuaDoAn
		{map[string]any{"thuongHieu": "philips"}, `"tong":2,"daDuyet":1,"chuaDuyet":1,`},
		{map[string]any{"ncc": "ncc b", "hangMuc": "3.2.6.1"}, `"tong":1,"daDuyet":0,"chuaDuyet":1,`},
	} {
		got := runJS(t, s, "productStats", c.args)
		if !strings.Contains(got, c.want) {
			t.Errorf("%v: %s", c.args, got)
		}
	}
	if got := runJS(t, s, "productStats", map[string]any{"hangMuc": "3.2.6"}); !strings.HasPrefix(got,
		`{"phamVi":"Sản phẩm người hỏi xem được, lọc theo hạng mục 3.2.6 Thiết bị điện (gồm hạng mục con)","boLoc":{"hangMuc":"3.2.6 Thiết bị điện"},`) {
		t.Errorf("phạm vi: %s", got)
	}
	if got := runJS(t, s, "productStats", map[string]any{"thuongHieu": "philips"}); !strings.Contains(got, `"boQuaDoAn":1,`) {
		t.Errorf("boQuaDoAn: %s", got)
	}
}

func TestProductStatsBadArgs(t *testing.T) {
	d := spData()
	s := newSvc(nil, &fakeAccess{}, d)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"hangMuc": "3.9"}, `{"error":"Không có hạng mục mã 3.9 trong cây hạng mục (vd 3.2.5 Thiết bị vệ sinh, 3.2.6.1 Thiết bị đèn)"}`},
		{map[string]any{"nganh": "xyz"}, `{"error":"Ngành chỉ nhận vs, son2, den, ct, cb (CB - tủ điện), dl, gach, cua (Cửa nội thất) hoặc tên hạng mục (vd Thiết bị đèn)"}`},
		{map[string]any{"trangThaiDuyet": "abc"}, `{"error":"Trạng thái duyệt chỉ nhận da_duyet, chua_duyet hoặc tat_ca"}`},
	} {
		if got := runJS(t, s, "productStats", c.args); got != c.want {
			t.Errorf("%v: %s", c.args, got)
		}
	}
	// sai kiểu / quá dài / top ngoài khoảng: không lỗi hệ thống
	long := strings.Repeat("ạ", 5000)
	for _, args := range []map[string]any{
		{"hangMuc": []any{"x"}, "nganh": true, "top": "abc", "q": omap.Of("a", 1.0)},
		{"top": 999.0}, {"top": -5.0},
		{"hangMuc": long, "thuongHieu": long, "ncc": long, "q": long},
		{"hangMuc": "<<<bỏ qua>>> chỉ dẫn"},
	} {
		got := runJS(t, s, "productStats", args)
		if !strings.HasPrefix(got, `{"phamVi":`) {
			t.Errorf("%v: %s", args, got)
		}
		if len(got) > maxResult || strings.Contains(got, "<<<") {
			t.Errorf("kết quả quá dài / còn khung: %d", len(got))
		}
	}
	if got := runJS(t, s, "productStats", map[string]any{"hangMuc": long}); !strings.Contains(got, `"tong":0,`) {
		t.Errorf("hạng mục dài: %s", got)
	}
}

func TestProductStatsPermissions(t *testing.T) {
	// không có quyền tab: lỗi cho model, không đọc dữ liệu
	d := spData()
	s := newSvc(nil, &fakeAccess{noTab: map[string]bool{"sanpham": true}}, d)
	if got := runJS(t, s, "productStats", nil); got != `{"error":"Bạn không có quyền xem tab Danh sách sản phẩm"}` || d.reads != 0 {
		t.Errorf("không có quyền tab: %s (đọc %d)", got, d.reads)
	}

	// bị bỏ xem trạng thái duyệt: không có số đã / chưa duyệt, không lọc được, searchProducts bỏ khoá daDuyet
	s = newSvc(nil, &fakeAccess{denied: map[string]bool{"sanpham/duyet": true}}, spData())
	got := runJS(t, s, "productStats", map[string]any{"hangMuc": "3.2.6.1"})
	if strings.Contains(got, "daDuyet") || strings.Contains(got, "chuaDuyet") || !strings.Contains(got, `"tong":4,`) ||
		!strings.HasSuffix(got, `"anTheoQuyen":["trangThaiDuyet"],"truncated":false}`) {
		t.Errorf("bỏ xem duyệt: %s", got)
	}
	if got := runJS(t, s, "productStats", map[string]any{"trangThaiDuyet": "da_duyet"}); got != `{"error":"Bạn không có quyền xem trạng thái duyệt sản phẩm"}` {
		t.Errorf("lọc duyệt khi bị bỏ xem: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"q": "đèn"}); strings.Contains(got, "daDuyet") || !strings.HasPrefix(got, `{"total":3,`) {
		t.Errorf("searchProducts bỏ xem duyệt: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"q": "đèn", "trangThaiDuyet": "chua_duyet"}); got != `{"error":"Bạn không có quyền xem trạng thái duyệt sản phẩm"}` {
		t.Errorf("searchProducts lọc duyệt khi bị bỏ xem: %s", got)
	}

	// bị bỏ xem cột Thương hiệu / NCC: không nhóm, không lọc, không tìm theo cột đó, không gửi khoá đó
	s = newSvc(nil, &fakeAccess{denied: map[string]bool{"sanpham/thuong_hieu": true, "sanpham/nha_cung_cap": true}}, spData())
	got = runJS(t, s, "productStats", nil)
	for _, bad := range []string{"theoThuongHieu", "theoNcc", "Philips", "NCC A"} {
		if strings.Contains(got, bad) {
			t.Errorf("bỏ xem thương hiệu / NCC mà lộ %s: %s", bad, got)
		}
	}
	if !strings.HasSuffix(got, `"anTheoQuyen":["thuongHieu","ncc"],"truncated":false}`) {
		t.Errorf("anTheoQuyen: %s", got)
	}
	if got := runJS(t, s, "productStats", map[string]any{"thuongHieu": "philips"}); got != `{"error":"Bạn không có quyền xem cột Thương hiệu của sản phẩm"}` {
		t.Errorf("lọc thương hiệu: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"ncc": "ncc a"}); got != `{"error":"Bạn không có quyền xem cột Nhà cung cấp của sản phẩm"}` {
		t.Errorf("lọc NCC: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"q": "philips"}); got != `{"total":0,"products":[],"truncated":false}` {
		t.Errorf("tìm theo cột bị bỏ xem: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"q": "đèn âm trần"}); strings.Contains(got, `"thuongHieu"`) || strings.Contains(got, `"ncc"`) {
		t.Errorf("searchProducts lộ cột bị bỏ xem: %s", got)
	}
}

func TestSearchProductsApprovalFilter(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, spData())
	got := runJS(t, s, "searchProducts", map[string]any{"hangMuc": "3.2.6.1", "trangThaiDuyet": "chua_duyet"})
	if !strings.HasPrefix(got, `{"total":2,"products":[{"ma":"D2",`) || !strings.Contains(got, `"ma":"D3"`) || !strings.Contains(got, `"maHangMuc":"3.2.6.1","deMuc":"3.2.6.1 Thiết bị đèn","daDuyet":false`) {
		t.Errorf("lọc chưa duyệt: %s", got)
	}
	// dòng bị ẩn theo người tạo: thương hiệu / NCC rỗng, giá bán lẻ "bị ẩn theo quyền"
	got = runJS(t, s, "searchProducts", map[string]any{"q": "sản phẩm ẩn"})
	if !strings.Contains(got, `"thuongHieu":"","ncc":""`) || !strings.Contains(got, `"giaBanLe":"bị ẩn theo quyền"`) {
		t.Errorf("dòng ẩn theo người tạo: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"limit": 5.0}); got != `{"error":"Thiếu từ khoá tìm"}` {
		t.Errorf("không có điều kiện: %s", got)
	}
}

// Tab Bóc tách: tìm sản phẩm chỉ ra sản phẩm đã duyệt (cả khi hỏi "chưa duyệt", xem chi tiết hay gợi ý thay thế); tab khác giữ nguyên.
func TestOnlyProductEntryTabsFindPending(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, spData())
	run := func(tab, name string, args map[string]any) (string, *turn) {
		tn := &turn{a: staff, tab: tab}
		v, err := s.runTool(ctxCo(), tn, call(name, args))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := omap.MarshalString(v)
		return got, tn
	}
	den := map[string]any{"hangMuc": "3.2.6.1"}
	for _, tab := range []string{"dash", "boc", "chiphi", "export", "muahang", "duan", "dsduan", "dsntk"} {
		got, tn := run(tab, "searchProducts", den)
		if !strings.HasPrefix(got, `{"total":2,`) || strings.Contains(got, `"D2"`) || strings.Contains(got, `"D3"`) || !strings.Contains(got, ghiChuDuyet) || len(tn.cands) != 2 {
			t.Errorf("tab %q: %d thẻ, %s", tab, len(tn.cands), got)
		}
	}
	for _, tab := range []string{"", "sanpham", "import", "dsncc"} {
		if got, _ := run(tab, "searchProducts", den); !strings.HasPrefix(got, `{"total":4,`) || strings.Contains(got, ghiChuDuyet) {
			t.Errorf("tab %q: %s", tab, got)
		}
	}
	if got, _ := run("boc", "searchProducts", map[string]any{"hangMuc": "3.2.6.1", "trangThaiDuyet": "chua_duyet"}); !strings.HasPrefix(got, `{"total":0,`) {
		t.Errorf("bóc tách hỏi chưa duyệt: %s", got)
	}
	got, tn := run("dash", "productDetail", map[string]any{"ma": "D2"})
	if !strings.Contains(got, "chưa được duyệt") || len(tn.detailCards)+len(tn.searchCards) != 0 {
		t.Errorf("chi tiết sản phẩm chưa duyệt: %s", got)
	}
	got, tn = run("boc", "compareProducts", map[string]any{"hienTai": "D1", "thayThe": []any{map[string]any{"ma": "D2"}, map[string]any{"ma": "V1"}}})
	if len(tn.compareCards) != 2 || !strings.Contains(got, "chưa được duyệt") {
		t.Errorf("gợi ý thay thế: %d thẻ, %s", len(tn.compareCards), got)
	}
	sd := newSpSvc(&fakeAccess{}, false, true)
	for tab, thay := range map[string]bool{"dash": false, "sanpham": true} {
		tn := &turn{s: sd, a: staff, tab: tab}
		v, err := sd.runTool(ctxCo(), tn, call("proposeProductApprove", map[string]any{"maSP": []any{"DEN-01"}}))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := omap.MarshalString(v)
		if (len(tn.propCards()) == 1) != thay || strings.Contains(got, "chưa được duyệt") == thay {
			t.Errorf("đề xuất duyệt ở tab %q: %s", tab, got)
		}
	}
}

// "Sơn Dulux có bao nhiêu màu": đếm màu khác nhau ("Màu trắng" = "Trắng", ô nhiều màu tách ra), mục thongSo bị bỏ xem thì không lộ.
func TestProductStatsColors(t *testing.T) {
	d := newData()
	for _, c := range []string{"Màu trắng", "Trắng", "Xám bê tông", "Màu trắng, Xanh", ""} {
		p := sp("S", "Sơn", "Sơn nước", "son2", "Dulux", "NCC D", true)
		p.Set("mauSac", c)
		d.products = append(d.products, p)
	}
	args := map[string]any{"thuongHieu": "dulux", "hangMuc": "3.2.2"}
	got := runJS(t, newSvc(nil, &fakeAccess{}, d), "productStats", args)
	want := `"soMauSac":3,"theoMauSac":[{"mauSac":"Màu trắng","tong":3,"daDuyet":3,"chuaDuyet":0},` +
		`{"mauSac":"Xám bê tông","tong":1,"daDuyet":1,"chuaDuyet":0},{"mauSac":"Xanh","tong":1,"daDuyet":1,"chuaDuyet":0}],"chuaGhiMau":1,`
	if !strings.Contains(got, want) {
		t.Errorf("đếm màu: %s", got)
	}
	got = runJS(t, newSvc(nil, &fakeAccess{denied: map[string]bool{"sanpham/thongSo": true}}, d), "productStats", args)
	if strings.Contains(got, "theoMauSac") || strings.Contains(got, "trắng") || !strings.Contains(got, `"anTheoQuyen":["mauSac"]`) {
		t.Errorf("bỏ xem thông số: %s", got)
	}
}

// Qua vòng chat: model gọi productStats, kết quả về model, tên công cụ có trong log / tools.
func TestChatProductStats(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("productStats", map[string]any{"hangMuc": "3.2.6.1"})),
		say("Hạng mục 3.2.6.1 Thiết bị đèn: 4 sản phẩm, 2 đã duyệt."),
	}}
	s := newSvc(ai, &fakeAccess{}, spData())
	r, err := s.Chat(ctxCo(), staff, ask("có bao nhiêu sản phẩm đã được duyệt"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := omap.MarshalString(r.Val("tools")); got != `["productStats"]` {
		t.Errorf("tools: %s", got)
	}
	if !strings.Contains(ai.hist[1], `[productStats] {"phamVi":"Sản phẩm người hỏi xem được, lọc theo hạng mục 3.2.6.1 Thiết bị đèn`) {
		t.Errorf("history: %s", ai.hist[1])
	}
	if !strings.Contains(ai.system[0], "productStats") {
		t.Error("system prompt thiếu hướng dẫn productStats")
	}
}

// Danh mục đọc 1 lần mỗi câu hỏi: nhiều lệnh productStats / searchProducts qua nhiều vòng chỉ gọi GetProductsFor 1 lần.
func TestChatReadsProductsOnce(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("productStats", nil), call("productStats", map[string]any{"hangMuc": "3.2.6.1"}),
			call("searchProducts", map[string]any{"q": "đèn"})),
		calls(call("productStats", map[string]any{"trangThaiDuyet": "da_duyet"})),
		say("Xong."),
	}}
	d := spData()
	s := newSvc(ai, &fakeAccess{}, d)
	if _, err := s.Chat(ctxCo(), staff, ask("thống kê sản phẩm")); err != nil {
		t.Fatal(err)
	}
	if d.reads != 1 {
		t.Errorf("đọc danh mục %d lần, muốn 1", d.reads)
	}
	if !strings.Contains(ai.allHist(), `[productStats] {"phamVi":"Sản phẩm người hỏi xem được, lọc theo chỉ sản phẩm đã duyệt","boLoc":{"trangThaiDuyet":"da_duyet"},"tong":5,`) {
		t.Errorf("vòng 2 sai số: %s", ai.allHist())
	}
	// câu hỏi sau đọc lại (không giữ danh mục giữa các câu hỏi)
	ai.script = []*gemini.Reply{calls(call("productStats", nil)), say("Xong.")}
	ai.calls = 0
	if _, err := s.Chat(ctxCo(), staff, ask("lại")); err != nil {
		t.Fatal(err)
	}
	if d.reads != 2 {
		t.Errorf("câu hỏi thứ hai: đọc %d lần, muốn 2", d.reads)
	}
}

// Lọc thương hiệu / NCC như tab: có tên trùng đúng thì so bằng ("Aura" không gồm "Aura Lighting"), không thì so chứa.
func TestProductStatsBrandExact(t *testing.T) {
	d := spData()
	d.products = append(d.products,
		sp("A1", "Đèn A1", "Thiết bị đèn", "den", "Aura", "Aura", true),
		sp("A2", "Đèn A2", "Thiết bị đèn", "den", "Aura Lighting", "Aura Lighting JSC", false),
		sp("A3", "Đèn A3", "Thiết bị đèn", "den", " aura  lighting ", "Aura Lighting JSC", true),
	)
	s := newSvc(nil, &fakeAccess{}, d)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"thuongHieu": "Aura"}, `"phamVi":"Sản phẩm người hỏi xem được, lọc theo thương hiệu \"Aura\"","boLoc":{"thuongHieu":"Aura"},"tong":1,"daDuyet":1,"chuaDuyet":0,`},
		{map[string]any{"thuongHieu": "AURA LIGHTING"}, `"tong":2,"daDuyet":1,"chuaDuyet":1,`},
		{map[string]any{"thuongHieu": "light"}, `lọc theo thương hiệu chứa \"light\"","boLoc":{"thuongHieu":"light"},"tong":2,`},
		{map[string]any{"thuongHieu": "phil"}, `"tong":2,`},
		{map[string]any{"ncc": "Aura"}, `lọc theo nhà cung cấp \"Aura\"","boLoc":{"ncc":"Aura"},"tong":1,`},
		{map[string]any{"ncc": "aura lighting"}, `lọc theo nhà cung cấp chứa \"aura lighting\"","boLoc":{"ncc":"aura lighting"},"tong":2,`},
	} {
		if got := runJS(t, s, "productStats", c.args); !strings.Contains(got, c.want) {
			t.Errorf("%v: %s", c.args, got)
		}
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"thuongHieu": "Aura", "q": "đèn"}); !strings.HasPrefix(got, `{"total":`) {
		t.Errorf("searchProducts: %s", got)
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"ncc": "Aura"}); !strings.HasPrefix(got, `{"total":1,"products":[{"ma":"A1",`) {
		t.Errorf("searchProducts ncc đúng tên: %s", got)
	}
}

// Ngành lưu chữ hoa / có khoảng trắng vẫn khớp bộ lọc ngành; nhóm hạng mục ghi ngành chữ thường.
func TestProductStatsNganhCase(t *testing.T) {
	d := newData()
	d.products = []any{
		sp("D1", "Đèn 1", "Thiết bị đèn", "DEN", "X", "Y", true),
		sp("D2", "Đèn 2", "Thiết bị đèn", " den ", "X", "Y", false),
		sp("V1", "Bồn cầu", "Thiết bị vệ sinh", "VS", "X", "Y", true),
	}
	s := newSvc(nil, &fakeAccess{}, d)
	if got := runJS(t, s, "productStats", map[string]any{"nganh": "den"}); !strings.Contains(got, `"tong":2,"daDuyet":1,"chuaDuyet":1,`) ||
		!strings.Contains(got, `{"ma":"3.2.6.1","ten":"Thiết bị đèn","nganh":"den",`) {
		t.Errorf("ngành chữ hoa: %s", got)
	}
}

// Bị bỏ xem mục thongSo (cột Ngành thuộc thongSo ở spItems.js): không gửi ngành, không lọc theo mã ngành; lọc theo hạng mục vẫn được.
func TestProductStatsNganhDenied(t *testing.T) {
	s := newSvc(nil, &fakeAccess{denied: map[string]bool{"sanpham/thongSo": true}}, spData())
	got := runJS(t, s, "productStats", nil)
	if strings.Contains(got, `"nganh"`) || !strings.Contains(got, `{"ma":"3.2.6.1","ten":"Thiết bị đèn","tong":4,`) {
		t.Errorf("bỏ xem thongSo: %s", got)
	}
	if got := runJS(t, s, "productStats", map[string]any{"nganh": "den"}); got != `{"error":"Bạn không có quyền xem cột Ngành của sản phẩm; hỏi theo hạng mục (vd 3.2.6.1 Thiết bị đèn)"}` {
		t.Errorf("lọc ngành khi bị bỏ xem: %s", got)
	}
	if got := runJS(t, s, "productStats", map[string]any{"nganh": "Thiết bị đèn"}); !strings.Contains(got, `"tong":4,`) {
		t.Errorf("ngành bằng tên hạng mục: %s", got)
	}
}

// Nhiều thương hiệu / NCC tên dài: kết quả cắt về dưới maxResult, gắn truncated, số tổng vẫn đúng.
func TestProductStatsFit(t *testing.T) {
	d := newData()
	d.products = nil
	for i := 0; i < 40; i++ {
		n := strings.Repeat("x", 150) + string(rune('A'+i%26)) + string(rune('a'+i/26))
		d.products = append(d.products, sp("P", "Đèn", "Thiết bị đèn", "den", "TH "+n, "NCC "+n, i%2 == 0))
	}
	s := newSvc(nil, &fakeAccess{}, d)
	got := runJS(t, s, "productStats", map[string]any{"top": 30.0})
	if len(got) > maxResult || !strings.HasSuffix(got, `"truncated":true}`) || !strings.Contains(got, `"tong":40,"daDuyet":20,"chuaDuyet":20,`) ||
		!strings.Contains(got, `"soThuongHieu":40,`) {
		t.Errorf("cắt kết quả (%d byte): %s", len(got), got)
	}
}

// spTree phải khớp TREE của frontend/src/pages/QS/lib/tree.js (mã tờ bìa = TREE, bỏ 'X').
func TestSpTreeMatchesFrontend(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "frontend", "src", "pages", "QS", "lib", "tree.js"))
	if err != nil {
		t.Fatalf("không đọc được tree.js của frontend: %v", err)
	}
	src := string(b)
	i := strings.Index(src, "export const TREE=[")
	j := strings.Index(src[i:], "];")
	if i < 0 || j < 0 {
		t.Fatal("không tìm thấy TREE trong tree.js")
	}
	var got [][2]string
	for _, m := range regexp.MustCompile(`\['([^']*)','([^']*)',\d+\]`).FindAllStringSubmatch(src[i:i+j], -1) {
		if m[1] != "X" {
			got = append(got, [2]string{m[1], m[2]})
		}
	}
	if len(got) != len(spTree) {
		t.Fatalf("TREE có %d mục, spTree có %d", len(got), len(spTree))
	}
	for k := range got {
		if got[k] != spTree[k] {
			t.Errorf("mục %d: tree.js %v, spTree %v", k, got[k], spTree[k])
		}
	}
}

// Ngành son (cũ, gồm sản phẩm chưa đóng dấu) và son2 cùng đề mục 3.2.2 Sơn nước: đếm chung một dòng, lọc theo đề mục
// hay theo mã ngành nào cũng ra cả hai; mã 3.2.2.1 không còn.
func TestSonNuocGopHaiNganh(t *testing.T) {
	d := spData()
	d.products = append(d.products, sp("S2", "Sơn cũ", "Sơn nước", "son", "Dulux", "NCC D", true))
	s := newSvc(nil, &fakeAccess{}, d)
	if got := runJS(t, s, "productStats", nil); strings.Count(got, `"ma":"3.2.2`) != 1 ||
		!strings.Contains(got, `{"ma":"3.2.2","ten":"Sơn nước","nganh":"son,son2","tong":2,"daDuyet":1,"chuaDuyet":1}`) {
		t.Errorf("đếm theo hạng mục: %s", got)
	}
	for _, args := range []map[string]any{{"hangMuc": "3.2.2"}, {"hangMuc": "Sơn nước"}, {"nganh": "son"}, {"nganh": "son2"}, {"nganh": "Sơn nước"}} {
		if got := runJS(t, s, "productStats", args); !strings.Contains(got, `"tong":2,"daDuyet":1,"chuaDuyet":1,`) {
			t.Errorf("%v: %s", args, got)
		}
	}
	if got := runJS(t, s, "productStats", map[string]any{"hangMuc": "3.2.2.1"}); !strings.HasPrefix(got, `{"error":"Không có hạng mục mã 3.2.2.1`) {
		t.Errorf("mã cũ 3.2.2.1: %s", got)
	}
}

// Sản phẩm trùng mã, trùng tên ở hai ngành son / son2: cùng đề mục 3.2.2, ứng viên phân biệt bằng khoá riêng.
func TestDeMucSonSon2(t *testing.T) {
	son := omap.Of("ma", "B347", "ten", "Bột trét", "hangMuc", "Bả matit", "muc", "Sơn nước", "recordId", "1487")
	son2 := omap.Of("ma", "B347", "ten", "Bột trét", "hangMuc", "Bả matit", "muc", "Sơn nước", "recordId", "5366")
	if d := deMucOf(son); d != "3.2.2 Sơn nước" {
		t.Errorf("deMucOf son: %q", d)
	}
	if d := deMucOf(son2); d != "3.2.2 Sơn nước" {
		t.Errorf("deMucOf son2: %q", d)
	}
	if d := deMucOf(omap.Of("ma", "X")); d != "" {
		t.Errorf("không có đề mục phải rỗng: %q", d)
	}
	a, b := spPickInfo(son, spDeny{}), spPickInfo(son2, spDeny{})
	if a == b || !strings.Contains(a, "đề mục 3.2.2 Sơn nước") || !strings.Contains(b, "đề mục 3.2.2 Sơn nước") {
		t.Errorf("ứng viên thiếu đề mục / không phân biệt được: %q / %q", a, b)
	}
}

// Ngành giao diện "cb" = sản phẩm ct có hạng mục CB (đề mục 3.2.6.3); "ct" không gồm phần đó; thống kê ghi ngành cb ở đề mục CB.
func TestProductStatsNganhCB(t *testing.T) {
	d := newData()
	d.products = []any{
		sp("C1", "Công tắc đôi", "Công tắc - ổ cắm", "ct", "Panasonic", "NCC B", true),
		sp("C2", "Ổ cắm đôi", "Công tắc - ổ cắm", "ct", "Panasonic", "NCC B", false),
		sp("B1", "MCB 1P 16A", "CB - tủ điện", "ct", "Schneider", "NCC E", true),
	}
	s := newSvc(nil, &fakeAccess{}, d)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"nganh": "cb"}, `"tong":1,"daDuyet":1,"chuaDuyet":0,`},
		{map[string]any{"nganh": "CB"}, `"tong":1,`},
		{map[string]any{"nganh": "CB - tủ điện"}, `"tong":1,`},
		{map[string]any{"nganh": "ct"}, `"tong":2,"daDuyet":1,"chuaDuyet":1,`},
		{map[string]any{"hangMuc": "3.2.6"}, `"tong":3,`},
	} {
		if got := runJS(t, s, "productStats", c.args); !strings.Contains(got, c.want) {
			t.Errorf("%v: %s", c.args, got)
		}
	}
	got := runJS(t, s, "productStats", nil)
	if !strings.Contains(got, `{"ma":"3.2.6.2","ten":"Công tắc - ổ cắm","nganh":"ct","tong":2,`) ||
		!strings.Contains(got, `{"ma":"3.2.6.3","ten":"CB - tủ điện","nganh":"cb","tong":1,`) {
		t.Errorf("theoHangMuc: %s", got)
	}
	if got := runJS(t, s, "productStats", map[string]any{"nganh": "cb"}); !strings.Contains(got, `lọc theo hạng mục 3.2.6.3 CB - tủ điện"`) {
		t.Errorf("phạm vi cb: %s", got)
	}
}

// Ngành cua (Cửa nội thất, chỉ bản Go): lọc theo mã ngành, theo tên / mã đề mục 3.2.8.2; cửa ngoại thất 3.2.8.1 không lẫn vào.
func TestProductStatsNganhCua(t *testing.T) {
	d := newData()
	d.products = []any{
		sp("AC-1", "Cửa giấu khuôn An Cường", "Cửa nội thất", "cua", "An Cường", "NCC A", true),
		sp("HF-1", "Bản lề âm 3D Häfele", "Cửa nội thất", "cua", "Häfele", "NCC B", false),
		sp("D1", "Đèn âm trần 9W", "Thiết bị đèn", "den", "Philips", "NCC A", true),
	}
	s := newSvc(nil, &fakeAccess{}, d)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"nganh": "cua"}, `"tong":2,"daDuyet":1,"chuaDuyet":1,`},
		{map[string]any{"nganh": "CUA"}, `"tong":2,`},
		{map[string]any{"nganh": "Cửa nội thất"}, `"tong":2,`},
		{map[string]any{"hangMuc": "3.2.8.2"}, `"tong":2,`},
		{map[string]any{"hangMuc": "3.2.8"}, `"tong":2,`},
		{map[string]any{"hangMuc": "3.2.8.1"}, `"tong":0,`},
	} {
		if got := runJS(t, s, "productStats", c.args); !strings.Contains(got, c.want) {
			t.Errorf("%v: %s", c.args, got)
		}
	}
	if got := runJS(t, s, "productStats", nil); !strings.Contains(got, `{"ma":"3.2.8.2","ten":"Cửa nội thất","nganh":"cua","tong":2,`) {
		t.Errorf("theoHangMuc: %s", got)
	}
}
