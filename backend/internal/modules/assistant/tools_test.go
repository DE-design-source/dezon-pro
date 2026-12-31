package assistant

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/omap"
)

// runAll: model gọi cả 5 công cụ trong 1 vòng rồi trả chữ; trả history lần gọi thứ 2 (chứa kết quả công cụ).
func runAll(t *testing.T, acc *fakeAccess, d *fakeData) string {
	t.Helper()
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("lineSummary", map[string]any{"projectCode": "DA-1"}), call("searchProducts", map[string]any{"q": "den am tran"}),
			call("searchWorkItems", map[string]any{"q": "tường"}), call("getProject", map[string]any{"projectCode": "DA-1"})),
		say("xong"),
	}}
	s := newSvc(ai, acc, d)
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); err != nil {
		t.Fatal(err)
	}
	if ai.calls != 2 {
		t.Fatalf("gọi Gemini %d lần", ai.calls)
	}
	return ai.allHist()
}

func hasKey(h, k string) bool { return strings.Contains(h, `"`+k+`":`) }

// leak: khoá k mang số (số bị ẩn phải là chuỗi "bị ẩn theo quyền" hoặc vắng mặt).
func leak(h, k string) bool { return regexp.MustCompile(`"` + k + `":-?\d`).MatchString(h) }

func TestToolsNoLeakAlways(t *testing.T) {
	h := runAll(t, &fakeAccess{}, newData())
	// không bao giờ gửi: thông tin liên hệ dự án, ảnh / link, dữ liệu thô, người tạo, giá nhà thầu chi tiết
	for _, k := range []string{"sdt", "diaChi", "linkDezon", "raw", "anhTatCa", "hinhAnh", "nguoiTao", "giaNCC", "ckNT", "mkPct", "giamGiaNcc", "extra"} {
		if hasKey(h, k) {
			t.Errorf("lộ khoá %s:\n%s", k, h)
		}
	}
	for _, v := range []string{"0909000111", "12 Lê Lợi", "http://bi-mat", "http://anh"} {
		if strings.Contains(h, v) {
			t.Errorf("lộ %s", v)
		}
	}
	// không bị ẩn gì: có đủ số
	for _, k := range []string{"donGia", "donGiaVon", "chietKhau", "lnPct", "thanhTienBan", "thanhTienVon", "tongTienBan", "tongVon", "loiNhuan",
		"giaBanLe", "ckDaiLy", "giaDaiLy", "dg", "dgnt"} {
		if !hasKey(h, k) {
			t.Errorf("thiếu khoá %s khi không bị ẩn:\n%s", k, h)
		}
	}
	for _, want := range []string{`"theoHangMuc":[{"nhom":"3.2.6","hangMuc":"Thiết bị điện","soDong":2,"tienBan":5000000},{"nhom":"3.2.1","hangMuc":"Trần thạch cao","soDong":1,"tienBan":1000000}]`,
		`"theoNcc":[{"ncc":"Đông Á","soDong":2,"tienBan":5000000},{"ncc":"Vĩnh Tường","soDong":1,"tienBan":1000000}]`,
		`"dongAnGia":0,"anTheoQuyen":[],"truncated":false`,
		`[getProject] {"maDA":"DA-1","ten":"Nhà phố Q7","khachHang":"Anh Bình","trangThai":"Đang thực hiện","tienDo":40,"vat":8,`} {
		if !strings.Contains(h, want) {
			t.Errorf("thiếu %s:\n%s", want, h)
		}
	}
}

func TestToolsHideVon(t *testing.T) {
	h := runAll(t, &fakeAccess{hidden: map[string]bool{"von": true}}, newData())
	for _, k := range []string{"chietKhau", "thanhTienVon", "tongVon", "loiNhuan", "ckDaiLy", "giaDaiLy"} {
		if leak(h, k) {
			t.Errorf("ẩn von mà lộ %s", k)
		}
	}
	if strings.Contains(h, "777777") {
		// donGiaVon (giaNCC) và dgnt (pt) vẫn được xem nên mồi chỉ được phép xuất hiện ở 2 khoá đó
		for _, seg := range strings.Split(h, ",") {
			if strings.Contains(seg, "777777") && !strings.Contains(seg, `"donGiaVon"`) && !strings.Contains(seg, `"giaBanLe"`) && !strings.Contains(seg, `"dgnt"`) {
				t.Errorf("mồi 777777 lọt ở %s", seg)
			}
		}
	}
	if !strings.Contains(h, `"anTheoQuyen":["von"]`) {
		t.Errorf("thiếu anTheoQuyen von")
	}
}

func TestToolsHideGia(t *testing.T) {
	h := runAll(t, &fakeAccess{hidden: map[string]bool{"giaNCC": true, "von": true, "pt": true}}, newData())
	for _, k := range []string{"donGiaVon", "lnPct", "giaBanLe", "dgnt", "chietKhau", "thanhTienVon", "tongVon", "ckDaiLy", "giaDaiLy"} {
		if leak(h, k) {
			t.Errorf("ẩn giá mà lộ %s", k)
		}
	}
	if strings.Contains(h, "777777") {
		t.Errorf("mồi 777777 lọt:\n%s", h)
	}
	if !strings.Contains(h, `"anTheoQuyen":["von","giaNCC","pt"]`) {
		t.Errorf("thiếu anTheoQuyen")
	}
	// giá bán, đơn giá công tác vẫn có
	for _, k := range []string{"thanhTienBan", "tongTienBan", "donGia", "dg"} {
		if !hasKey(h, k) {
			t.Errorf("thiếu %s", k)
		}
	}
}

func TestToolsHidePT(t *testing.T) {
	h := runAll(t, &fakeAccess{hidden: map[string]bool{"pt": true}}, newData())
	if leak(h, "dgnt") {
		t.Error("ẩn pt mà lộ dgnt")
	}
	if !hasKey(h, "dg") {
		t.Error("thiếu dg")
	}
}

func TestToolsItemDenied(t *testing.T) {
	h := runAll(t, &fakeAccess{denied: map[string]bool{"boc/thanhTien": true, "boc/donGia": true, "sanpham/gia_ban_le": true,
		"sanpham/ptDg": true, "boc/kpiLoiNhuan": true}}, newData())
	for _, k := range []string{"thanhTienBan", "tongTienBan", "tienBan", "donGia", "donGiaBan", "giaBanLe", "dg", "tongVon", "loiNhuan"} {
		if leak(h, k) {
			t.Errorf("bỏ mục mà lộ %s", k)
		}
	}
	if !hasKey(h, "thanhTienVon") || !hasKey(h, "dgnt") {
		t.Error("mục không bị bỏ phải còn")
	}
}

func TestToolsOwnerHiddenLine(t *testing.T) {
	d := newData()
	an := line(4, "3.2.1", "Tấm ẩn", "Vĩnh Tường", 999000)
	an.Set("thanhTienBan", 0.0).Set("donGiaBan", 0.0).Set("donGia", 0.0)
	an.Set("_an", []any{"donGiaBan", "donGia", "thanhTienBan", "lnPct"})
	cat := line(5, "3.2.1", "Tấm hạng mục", "Vĩnh Tường", 0)
	cat.Set("thanhTienBan", "").Set("donGia", "").Set("soLuong", "")
	d.lines["DA-1"] = append(d.lines["DA-1"], an, cat)
	ai := &fakeAI{script: []*gemini.Reply{calls(call("lineSummary", map[string]any{"projectCode": "DA-1", "nhom": "3.2.1"})), say("ok")}}
	s := newSvc(ai, &fakeAccess{}, d)
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); err != nil {
		t.Fatal(err)
	}
	h := ai.hist[1]
	for _, want := range []string{`"soDong":3,"boLoc":{"nhom":"3.2.1","ncc":"","q":""},"tongTienBan":1000000,"tongVon":777777,"loiNhuan":222223`,
		`"dongAnGia":2`,
		`{"lineId":"1","stt":4,"nhom":"3.2.1","tang":"","khuVuc":"Phòng khách","maSP":"SPTấm ẩn","ten":"Tấm ẩn","thuongHieu":"Hãng","ncc":"Vĩnh Tường","dvt":"Cái","soLuong":2,"donGiaBan":"bị ẩn theo quyền","ckKhach":0,"donGia":"bị ẩn theo quyền","donGiaVon":777777,"chietKhau":777777,"lnPct":"bị ẩn theo quyền","thanhTienBan":"bị ẩn theo quyền","thanhTienVon":777777,"trangThai":"","ghiChu":""}`,
		`{"lineId":"1","stt":5,"nhom":"3.2.1","tang":"","khuVuc":"Phòng khách","maSP":"SPTấm hạng mục","ten":"Tấm hạng mục","thuongHieu":"Hãng","ncc":"Vĩnh Tường","dvt":"Cái","donGiaBan":0,"ckKhach":0,"donGia":"bị ẩn theo quyền","donGiaVon":777777,"chietKhau":777777,"lnPct":30,"thanhTienBan":"bị ẩn theo quyền","thanhTienVon":777777,"trangThai":"","ghiChu":""}`} {
		if !strings.Contains(h, want) {
			t.Errorf("thiếu %s:\n%s", want, h)
		}
	}
	if strings.Contains(h, "999000") {
		t.Error("dòng ẩn giá theo người tạo bị cộng / gửi")
	}
}

func TestToolsSearchAndFilters(t *testing.T) {
	d := newData()
	s := newSvc(nil, &fakeAccess{}, d)
	tt := &turn{a: staff}
	ctx := ctxCo()
	js := func(v any, err error) string {
		if err != nil {
			t.Fatal(err)
		}
		out, _ := omap.MarshalString(v)
		return out
	}
	if got := js(s.runTool(ctx, tt, call("listProjects", map[string]any{"q": "thao dien"}))); got != `{"total":1,"projects":[{"maDA":"DA-2","ten":"Biệt thự Thảo Điền","khachHang":"Chị Lan","trangThai":"Hoàn thành","tienDo":100,"loaiHinh":"","quyMo":"","capNhat":""}],"truncated":false}` {
		t.Errorf("listProjects q: %s", got)
	}
	if got := js(s.runTool(ctx, tt, call("listProjects", map[string]any{"trangThai": "dang thuc hien", "limit": 99.0}))); !strings.HasPrefix(got, `{"total":1,"projects":[{"maDA":"DA-1"`) {
		t.Errorf("listProjects trangThai: %s", got)
	}
	if got := js(s.runTool(ctx, tt, call("getProject", map[string]any{"projectCode": "DA-9"}))); got != `{"error":"Không tìm thấy dự án DA-9"}` {
		t.Errorf("getProject không có: %s", got)
	}
	if got := js(s.runTool(ctx, tt, call("lineSummary", map[string]any{"projectCode": "DA-9"}))); got != `{"error":"Không tìm thấy dự án DA-9"}` {
		t.Errorf("lineSummary không có: %s", got)
	}
	if got := js(s.runTool(ctx, tt, call("searchProducts", map[string]any{"q": "  "}))); got != `{"error":"Thiếu từ khoá tìm"}` {
		t.Errorf("searchProducts rỗng: %s", got)
	}
	if got := js(s.runTool(ctx, tt, call("searchProducts", map[string]any{"q": "đèn", "ncc": "khác"}))); got != `{"total":0,"products":[],"truncated":false}` {
		t.Errorf("searchProducts ncc: %s", got)
	}
	if got := js(s.runTool(ctx, tt, call("lineSummary", map[string]any{"projectCode": "DA-1", "ncc": "dong a", "q": "lavabo", "limit": 0.0}))); !strings.HasPrefix(got,
		`{"maDA":"DA-1","soDong":1,"boLoc":{"nhom":"","ncc":"dong a","q":"lavabo"},"tongTienBan":2000000`) || !strings.Contains(got, `"dong":[]`) {
		t.Errorf("lineSummary lọc: %s", got)
	}
	// giá 0 (chưa nhập / ẩn theo người tạo) bỏ khoá
	p := d.products[0].(*omap.Map)
	p.Set("giaBanLe", 0.0).Set("ckDaiLy", 0.0).Set("donGiaVon", 0.0)
	if got := js(s.runTool(ctx, tt, call("searchProducts", map[string]any{"q": "philips"}))); strings.Contains(got, "giaBanLe") || strings.Contains(got, "giaDaiLy") || strings.Contains(got, "ckDaiLy") {
		t.Errorf("giá 0 phải bỏ khoá: %s", got)
	}
}

func TestFitTruncates(t *testing.T) {
	list := []any{}
	for i := 0; i < 400; i++ {
		list = append(list, omap.Of("ten", strings.Repeat("x", 100)))
	}
	m := fit(omap.Of("total", 400.0, "projects", list, "truncated", false), "projects")
	b, _ := omap.Marshal(m)
	if len(b) > maxResult || m.Val("truncated") != true || len(m.Val("projects").([]any)) == 0 {
		t.Errorf("fit: %d byte, truncated=%v", len(b), m.Val("truncated"))
	}
}

func TestCleanAndGroup(t *testing.T) {
	if got := clean("a<<<<<<b>>>>c >>>", 200); got != "ab>c" {
		t.Errorf("clean: %q", got)
	}
	if got := clean(strings.Repeat("ạ", 300), 200); len([]rune(got)) != 200 {
		t.Errorf("clean cắt: %d", len([]rune(got)))
	}
	// SĐT bị cắt ngang ở ký tự thứ n: không để lại đoạn số dở
	if got := clean(strings.Repeat("a", 194)+" 0912 345 678", 200); got != strings.Repeat("a", 194) {
		t.Errorf("clean cắt ngang số: %q", got)
	}
	for in, want := range map[string]string{"3.2.6.1": "3.2.6", "3.2": "3.2", "9.9": "9.9", "": ""} {
		if got, _ := groupOf(in); got != want {
			t.Errorf("groupOf(%s) = %s", in, got)
		}
	}
	// prompt: dự án mang <<< >>> bị rút
	if got := systemPrompt(time.Now(), "admin", "", "DA>>>-1", "x<<<y"); !strings.Contains(got, "<<<DA-1 - xy>>>") || !strings.Contains(got, "quản trị công ty") {
		t.Errorf("prompt: %s", got)
	}
}

// Ẩn nhóm "pt": dòng thêm từ công tác (extra.ctId) mang donGiaVon = giá nhà thầu -> bỏ nhóm giá vốn của dòng, không cộng vào tổng.
func TestToolsHidePTCtLine(t *testing.T) {
	d := newData()
	d.lines["DA-1"][1].(*omap.Map).Set("extra", omap.Of("ctId", "CT-1"))
	ai := &fakeAI{script: []*gemini.Reply{calls(call("lineSummary", map[string]any{"projectCode": "DA-1", "nhom": "3.2.6"})), say("ok")}}
	s := newSvc(ai, &fakeAccess{hidden: map[string]bool{"pt": true}}, d)
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); err != nil {
		t.Fatal(err)
	}
	h := ai.hist[1]
	for _, want := range []string{`"soDong":2,"boLoc":{"nhom":"3.2.6","ncc":"","q":""},"tongTienBan":2000000,"tongVon":777777,"loiNhuan":1222223`,
		`{"lineId":"1","stt":2,"nhom":"3.2.6.1","tang":"","khuVuc":"Phòng khách","maSP":"SPBồn cầu","ten":"Bồn cầu","thuongHieu":"Hãng","ncc":"Đông Á","dvt":"Cái","soLuong":2,"donGiaBan":1500000,"ckKhach":0,"donGia":1500000,"donGiaVon":"bị ẩn theo quyền","chietKhau":"bị ẩn theo quyền","lnPct":"bị ẩn theo quyền","thanhTienBan":3000000,"thanhTienVon":"bị ẩn theo quyền","trangThai":"","ghiChu":""}`,
		`{"lineId":"1","stt":3,"nhom":"3.2.6.1","tang":"","khuVuc":"Phòng khách","maSP":"SPLavabo","ten":"Lavabo","thuongHieu":"Hãng","ncc":"Đông Á","dvt":"Cái","soLuong":2,"donGiaBan":1000000,"ckKhach":0,"donGia":1000000,"donGiaVon":777777,`,
		`"dongAnGia":1,"anTheoQuyen":["pt"]`} {
		if !strings.Contains(h, want) {
			t.Errorf("thiếu %s:\n%s", want, h)
		}
	}
}

// Chỉ ẩn nhóm giaNCC: bỏ donGiaVon, lnPct, giaBanLe và % CK (suy ngược giá NCC); vốn vẫn xem được.
func TestToolsHideGiaOnly(t *testing.T) {
	h := runAll(t, &fakeAccess{hidden: map[string]bool{"giaNCC": true}}, newData())
	// % CK đi cùng giá đại lý / thành tiền vốn suy ra giá NCC nên cũng bị ẩn
	for _, k := range []string{"donGiaVon", "lnPct", "giaBanLe", "chietKhau", "ckDaiLy"} {
		if leak(h, k) {
			t.Errorf("ẩn giaNCC mà lộ %s", k)
		}
	}
	for _, k := range []string{"thanhTienVon", "tongVon", "giaDaiLy", "dgnt"} {
		if !hasKey(h, k) {
			t.Errorf("thiếu %s khi chỉ ẩn giaNCC", k)
		}
	}
	if !strings.Contains(h, `"anTheoQuyen":["giaNCC"]`) {
		t.Errorf("thiếu anTheoQuyen giaNCC")
	}
}
