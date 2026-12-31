package assistant

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// catData: đèn cam / đen / trắng, bộ nguồn bị xếp vào Thiết bị đèn, ổ cắm.
func catData() *fakeData {
	mk := func(id, ten, muc, hm, mau, moTa string) *omap.Map {
		return omap.Of("recordId", id, "ma", "M-"+id, "ten", ten, "muc", muc, "hangMuc", hm, "mauSac", mau, "moTa", moTa, "daDuyet", true)
	}
	d := newData()
	d.products = []any{
		mk("1", "Bộ nguồn điện 17W", "Thiết bị đèn", "Bộ nguồn", "", "Cắm trực tiếp, dùng đến 220V"),
		mk("2", "Đèn âm trần 17W", "Thiết bị đèn", "Đèn âm trần", "Đen", "Màu sắc bền"),
		mk("3", "Đèn thả bàn ăn 7W", "Thiết bị đèn", "Đèn thả", "Cam", ""),
		mk("4", "Ổ cắm điện đôi", "Công tắc - ổ cắm", "Ổ cắm", "Trắng", "Mẫu ổ cắm điện"),
		mk("5", "Ổ cắm điện màu cam", "Công tắc - ổ cắm", "Ổ cắm", "Cam", ""),
		mk("6", "Máy điều hòa 1 chiều", "Điện lạnh", "Máy lạnh", "", ""),
	}
	return d
}

func ids(t *testing.T, s *Service, args map[string]any) string {
	t.Helper()
	v, err := s.runTool(ctxCo(), &turn{a: staff}, call("searchProducts", args))
	if err != nil {
		t.Fatal(err)
	}
	m := jsval.AsMap(v)
	if m.Has("error") {
		return "lỗi: " + jsval.S(m.Val("error"))
	}
	var out []string
	for _, p := range jsval.AsArray(m.Val("products")) {
		out = append(out, strings.TrimPrefix(jsval.S(jsval.AsMap(p).Val("khoa")), "sp:"))
	}
	return strings.Join(out, ",")
}

func TestSearchInCategory(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, catData())
	den := []any{"3.2.6.1"}
	for _, c := range []struct {
		ten  string
		args map[string]any
		want string
	}{
		{"cam không khớp cắm", map[string]any{"danhMuc": den, "q": "màu cam"}, "3,2"},
		{"chỉ màu", map[string]any{"danhMuc": den, "q": "màu cam", "limit": 1.0}, "3"},
		{"đen không khớp đèn, đến", map[string]any{"danhMuc": den, "q": "đen"}, "2"},
		{"gõ dấu kiểu khác", map[string]any{"q": "điều hoà"}, "6"},
		{"không dấu", map[string]any{"danhMuc": []any{"3.2.6.1 | Đèn thả (1)"}, "q": "mau cam"}, "3"},
		{"7W khác 17W", map[string]any{"danhMuc": den, "q": "7 W"}, "3"},
		{"cả danh mục", map[string]any{"danhMuc": den}, "1,2,3"},
		{"nhiều danh mục", map[string]any{"danhMuc": []any{"3.2.6.1 | Đèn thả", "3.2.6.2"}, "q": "cam"}, "3,5"},
		{"theo mã, không danh mục", map[string]any{"q": "m-4"}, "4"},
		{"danh mục lạ", map[string]any{"danhMuc": []any{"3.2.6.1 | Tủ lạnh"}}, "lỗi: Không có danh mục \"3.2.6.1 | Tủ lạnh\": chọn lại đúng dòng trong danh sách danh mục sản phẩm"},
	} {
		if got := ids(t, s, c.args); got != c.want {
			t.Errorf("%s: %q, muốn %q", c.ten, got, c.want)
		}
	}
	if got := runJS(t, s, "searchProducts", map[string]any{"danhMuc": den, "q": "tím"}); got != `{"total":0,"products":[],"truncated":false,"soTrongDanhMuc":3}` {
		t.Errorf("không có: %s", got)
	}
}

// Trường bị ẩn (mục nhỏ hoặc theo người tạo) không dùng để tìm, không có trong danh sách danh mục.
func TestSearchCategoryPerms(t *testing.T) {
	d := catData()
	s := newSvc(nil, &fakeAccess{denied: map[string]bool{"sanpham/thongSo": true, "sanpham/hang_muc": true}}, d)
	if got := ids(t, s, map[string]any{"danhMuc": "3.2.6.1", "q": "cam"}); strings.Contains(got, "3") {
		t.Errorf("tìm theo màu bị ẩn: %q", got)
	}
	if got := ids(t, s, map[string]any{"danhMuc": "3.2.6.1 | Đèn thả"}); !strings.HasPrefix(got, "lỗi: Bạn không có quyền") {
		t.Errorf("hạng mục bị ẩn: %q", got)
	}
	if got := s.catPrompt(ctxCo(), &turn{a: staff, s: s, memo: map[string]any{}}); !strings.Contains(got, "3.2.6.1 Thiết bị đèn (3)") || strings.Contains(got, "|") {
		t.Errorf("danh mục khi ẩn hạng mục: %s", got)
	}
	d.products[2].(*omap.Map).Set("_an", []any{"mauSac", "hangMuc"})
	s = newSvc(nil, &fakeAccess{}, d)
	if got := ids(t, s, map[string]any{"danhMuc": "3.2.6.1", "q": "cam"}); strings.Contains(got, "3") {
		t.Errorf("màu ẩn theo người tạo: %q", got)
	}
	if got := catList(d.products, spDeny{}); strings.Contains(got, "Đèn thả") || !strings.Contains(got, "3.2.6.2 | Ổ cắm (2)") {
		t.Errorf("danh mục: %s", got)
	}
}

func TestCatListLimit(t *testing.T) {
	var rows []any
	for i := range maxCatLines + 1 {
		rows = append(rows, omap.Of("muc", "Thiết bị đèn", "hangMuc", fmt.Sprintf("Loại %d", i)))
	}
	if got, want := catList(rows, spDeny{}), fmt.Sprintf("3.2.6.1 Thiết bị đèn (%d)", maxCatLines+1); got != want {
		t.Errorf("%s", got)
	}
}

// Chỉ thẻ model chọn được hiện; khoá lạ bị bỏ; dòng CHON không lộ ra câu trả lời.
func TestChatShowsOnlyPicked(t *testing.T) {
	run := func(reply string) (*omap.Map, *fakeAI) {
		ai := &fakeAI{script: []*gemini.Reply{calls(call("searchProducts", map[string]any{"danhMuc": []any{"3.2.6.1"}})), say(reply)}}
		r, err := newSvc(ai, &fakeAccess{}, catData()).Chat(ctxCo(), staff, ask("tìm đèn điện màu cam"))
		if err != nil {
			t.Fatal(err)
		}
		return r, ai
	}
	r, ai := run("Có 1 đèn màu cam.\n[[CHON: sp:3, sp:5, sp:999]]")
	if cards := jsval.AsArray(r.Val("products")); len(cards) != 1 || jsval.AsMap(cards[0]).Val("key") != "3" {
		t.Errorf("thẻ: %v", cards)
	}
	if r.Val("reply") != "Có 1 đèn màu cam." {
		t.Errorf("câu trả lời: %q", r.Val("reply"))
	}
	if !strings.Contains(ai.system[0], "3.2.6.1 | Đèn thả (1)") {
		t.Error("chỉ dẫn thiếu danh sách danh mục")
	}
	if r, _ = run("Không có đèn màu cam."); r.Has("products") {
		t.Error("không chọn mà vẫn hiện thẻ")
	}
	if r, _ = run("Có.\n[[CHON: sp:3"); r.Val("reply") != "Có." || len(jsval.AsArray(r.Val("products"))) != 1 {
		t.Errorf("dòng CHON bị cắt: %v", r.Val("reply"))
	}
	if r, _ = run("[[CHON: sp:3]]"); r.Val("reply") != pickedReply {
		t.Errorf("chỉ có dòng CHON: %v", r.Val("reply"))
	}
}

func bigRows(n int) []any {
	mau := []string{"Trắng", "Đen", "Cam", "Vàng"}
	rows := make([]any, n)
	for i := range rows {
		rows[i] = omap.Of("recordId", fmt.Sprint(i), "ma", fmt.Sprintf("SP-%05d", i), "ten", fmt.Sprintf("Đèn âm trần chống ẩm %dW", i%40), "muc", "Thiết bị đèn",
			"hangMuc", fmt.Sprintf("Đèn loại %d", i%60), "thuongHieu", "Philips", "ncc", "Công ty Điện A", "mauSac", mau[i%4], "congSuat", "9W", "daDuyet", true,
			"moTa", "Chip LED: Bridgelux COB, CRI 90\nCông suất: 9W\nNhiệt độ màu: 3000K\nGóc chiếu: 36°\nQuang thông: 900lm\nChất liệu nhôm đúc sơn tĩnh điện")
	}
	return rows
}

// go test ./internal/modules/assistant -run '^$' -bench Search20k
func BenchmarkSearch20k(b *testing.B) {
	d := newData()
	d.products = bigRows(20000)
	s := newSvc(nil, &fakeAccess{}, d)
	b.Run("danhMuc", func(b *testing.B) {
		for range b.N {
			catList(d.products, spDeny{})
		}
	})
	for _, q := range []string{"màu cam 9W", "mau cam 9W"} {
		b.Run(q, func(b *testing.B) {
			t0 := time.Now()
			for range b.N {
				if _, err := s.runTool(ctxCo(), &turn{a: staff}, call("searchProducts", map[string]any{"danhMuc": "3.2.6.1", "q": q})); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(time.Since(t0).Milliseconds())/float64(b.N), "ms/lần")
		})
	}
}
