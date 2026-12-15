package estimates

import (
	"context"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/omap"
)

/* Xuất Excel thư viện công tác (route chỉ bản Go POST /api/v1/work-items/export). */

func cxRepo() *fakeRepo {
	return &fakeRepo{list: func() ([]*omap.Map, error) {
		return []*omap.Map{
			omap.Of("id", "c1", "loai", "kt_sobo", "che_do", "item", "ma_nhom", "I", "hang_muc", "Prilem", "ten", "Giàn ép cọc",
				"dvt", "bộ", "nha_cung_cap", "NT A", "khoi_luong", 2.0, "don_gia_nha_thau", 135000.0, "don_gia", 162000.0,
				"ghi_chu", "ghi chú 1", "hinh_anh", "/files/a.jpg", "thong_so", "## Thông tin chính\nLắp giàn\n\nVận chuyển",
				"pham_vi", "Nhà phố", "thu_tu", 3.0, "ma_sp", "KSHT-01",
				"gia_cost", 150000.0, "ck_nha_thau_pct", 10.0, "ln_muc_tieu_pct", 20.0, "ck_khach_pct", 5.0),
			omap.Of("id", "c2", "loai", "kt_chitiet", "che_do", "area", "hang_muc", "Sơn", "ten", "Sơn tường", "dvt", "m2",
				"dien_tich", 50.0, "he_so", 1.2, "don_gia", 80000.0),
		}, nil
	}}
}

// cxRows: id c2, dòng dựng sẵn, id lạ (công ty khác / đã xoá: bỏ), id c1, null, chuỗi -> 3 dòng c2, mẫu, c1.
func cxRows() []any {
	return []any{
		omap.Of("id", "c2"),
		omap.Of("ten", "Mẫu dựng sẵn", "hangMuc", "Nhóm mẫu", "loai", "dt_nhancong", "mode", "item", "kl", 3.0,
			"dg", 100000.0, "dgnt", 70000.0, "gc", "tpl"),
		omap.Of("id", "zz"), omap.Of("id", "c1"), nil, "x",
	}
}

// cxRead: tiêu đề -> giá trị thô của từng dòng dữ liệu; cả file nối thành 1 chuỗi để dò số bị ẩn.
func cxRead(t *testing.T, buf []byte) ([]map[string]string, []string, string) {
	t.Helper()
	f, err := excelize.OpenReader(strings.NewReader(string(buf)))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := f.GetRows(exportSheet, excelize.Options{RawCellValue: true})
	if err != nil || len(rows) == 0 {
		t.Fatalf("đọc file: %v", err)
	}
	var out []map[string]string
	for _, r := range rows[1:] {
		m := map[string]string{}
		for i, h := range rows[0] {
			if i < len(r) {
				m[h] = r[i]
			}
		}
		out = append(out, m)
	}
	var all []string
	for _, r := range rows {
		all = append(all, strings.Join(r, "|"))
	}
	return out, rows[0], strings.Join(all, "\n")
}

func TestExportWorkItems(t *testing.T) {
	s, _ := newSvc(cxRepo(), fakePerms{})
	s.access = itemAccess{}
	res, err := s.ExportWorkItemsXlsx(context.Background(), testActor, cxRows())
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 3 || res.Name != "cong-tac-xay-dung.xlsx" {
		t.Errorf("count / name: %d %s", res.Count, res.Name)
	}
	if st := exportParts(t, res.Buf)["xl/styles.xml"]; strings.Count(st, `<name val="Calibri">`) != strings.Count(st, "<font>") {
		t.Errorf("styles.xml: font thiếu tên (WPS vỡ dấu tiếng Việt): %s", st)
	}
	rows, head, _ := cxRead(t, res.Buf)
	if len(head) != len(cxCols) || head[0] != "STT" || head[1] != "Mã sản phẩm" || head[3] != "Tên sản phẩm" {
		t.Errorf("tiêu đề: %v", head)
	}
	if len(rows) != 3 || rows[0]["Tên sản phẩm"] != "Sơn tường" || rows[1]["Tên sản phẩm"] != "Mẫu dựng sẵn" || rows[2]["Tên sản phẩm"] != "Giàn ép cọc" {
		t.Fatalf("dòng: %v", rows)
	}
	want := map[string]string{
		"STT": "3", "Mã sản phẩm": "KSHT-01", "Dòng sản phẩm": "Prilem", "Mô tả": "1. Lắp giàn\n2. Vận chuyển",
		"Nhà cung cấp / nhà thầu": "NT A", "Đơn vị tính": "bộ", "Khối lượng": "2", "Giá cost nhà thầu": "150000",
		"Chiết khấu của nhà thầu (%)": "10", "Giá đại lý (giá Dezon)": "135000", "Lợi nhuận/giá vốn mục tiêu (%)": "20",
		"Đơn giá (Dezon)": "162000", "Chiết khấu cho khách hàng (%)": "5", "Đơn giá (sau chiết khấu)": "153900",
		"LN sau CK/giá vốn - Markup (%)": "14", "LN sau CK/giá bán - Margin (%)": "12.28", "Lợi nhuận (VND)": "18900",
		"Ghi chú": "ghi chú 1", "Loại báo giá": "Khái toán sơ bộ", "Cách tính": "Khối lượng × đơn giá", "Số hạng mục": "I",
		"Thứ tự": "3", "Phạm vi ứng dụng": "Nhà phố", "Hình ảnh": "/files/a.jpg",
	}
	for k, v := range want {
		if rows[2][k] != v {
			t.Errorf("c1 %s: %q, cần %q", k, rows[2][k], v)
		}
	}
	// dòng dựng sẵn: %LN mục tiêu chưa lưu thì để trống (Markup tính ra vẫn có); kiểu "area" không có giá tính ra
	if r := rows[1]; r["Lợi nhuận/giá vốn mục tiêu (%)"] != "" || r["LN sau CK/giá vốn - Markup (%)"] != "42.86" || r["LN sau CK/giá bán - Margin (%)"] != "30" || r["Loại báo giá"] != "Dự toán · Nhân công" {
		t.Errorf("dòng mẫu: %v", r)
	}
	if r := rows[0]; r["Diện tích"] != "50" || r["Hệ số"] != "1.2" || r["Đơn giá (sau chiết khấu)"] != "" || r["Cách tính"] != "Diện tích × hệ số" {
		t.Errorf("c2: %v", r)
	}

	// nhập lại qua /work-items/import/parse
	imp, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	r, err := parseB(t, imp, res.Buf, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	if len(got) != 3 || len(loi) != 0 {
		t.Fatalf("nhập lại: %d dòng, lỗi %v", len(got), js(t, loi))
	}
	c1 := got[2]
	for k, v := range map[string]any{
		"ten": "Giàn ép cọc", "hangMuc": "Prilem", "maNhom": "I", "loai": "kt_sobo", "mode": "item", "dvt": "bộ", "ncc": "NT A",
		"kl": 2.0, "dg": 162000.0, "dgnt": 135000.0, "gc": "ghi chú 1", "phamVi": "Nhà phố", "hinhAnh": "/files/a.jpg",
		"thuTu": 3.0, "maSP": "KSHT-01", "giaNCC": 150000.0, "ckNT": 10.0, "mkPct": 20.0, "ckKH": 5.0,
		"thongSo": "## Thông tin chính\nLắp giàn\n\nVận chuyển", // cột Thông số kỹ thuật nguyên văn
	} {
		if c1.Val(k) != v {
			t.Errorf("nhập lại c1 %s: %v, cần %v", k, c1.Val(k), v)
		}
	}
	if got[0].Val("mode") != "area" || got[0].Val("dt") != 50.0 || got[0].Val("hs") != 1.2 || got[0].Val("dg") != 80000.0 ||
		got[1].Val("loai") != "dt_nhancong" || got[1].Val("mkPct") != "" || got[1].Val("dg") != 100000.0 {
		t.Errorf("nhập lại c2 / mẫu: %s / %s", js(t, got[0]), js(t, got[1]))
	}
}

// Cột giá bị ẩn theo quyền: không có cột, không lộ số ở bất kỳ ô nào (kể cả dòng dựng sẵn do client gửi).
func TestExportWorkItemsAnQuyen(t *testing.T) {
	von := []string{"Giá cost nhà thầu", "Chiết khấu của nhà thầu (%)", "Giá đại lý (giá Dezon)", "Lợi nhuận/giá vốn mục tiêu (%)"}
	ban := []string{"Đơn giá (Dezon)", "Chiết khấu cho khách hàng (%)", "Đơn giá (sau chiết khấu)"}
	ln := []string{"LN sau CK/giá vốn - Markup (%)", "LN sau CK/giá bán - Margin (%)", "Lợi nhuận (VND)"}
	soVon := []string{"150000", "135000", "70000", "18900"}
	soBan := []string{"162000", "153900", "100000", "18900"}
	for _, c := range []struct {
		ten              string
		acc              itemAccess
		anVon, anBan     bool
		khongCo, vanCo   []string
		soKhong, soVanCo []string
	}{
		{"nhóm pt bị ẩn", itemAccess{pt: true}, true, false, append(append([]string{}, von...), ln...), ban, soVon, []string{"162000"}},
		{"bỏ xem ptDgnt", itemAccess{bo: tap("sanpham/ptDgnt/view")}, true, false, append(append([]string{}, von...), ln...), ban, soVon, []string{"162000"}},
		{"bỏ xem ptDg", itemAccess{bo: tap("sanpham/ptDg/view")}, false, true, append(append([]string{}, ban...), ln...), von, soBan, []string{"150000"}},
	} {
		s, _ := newSvc(cxRepo(), fakePerms{})
		s.access = c.acc
		res, err := s.ExportWorkItemsXlsx(context.Background(), testActor, cxRows())
		if err != nil {
			t.Fatalf("%s: %v", c.ten, err)
		}
		_, head, all := cxRead(t, res.Buf)
		hs := "|" + strings.Join(head, "|") + "|"
		for _, h := range c.khongCo {
			if strings.Contains(hs, "|"+h+"|") {
				t.Errorf("%s: còn cột %q", c.ten, h)
			}
		}
		for _, h := range c.vanCo {
			if !strings.Contains(hs, "|"+h+"|") {
				t.Errorf("%s: mất cột %q", c.ten, h)
			}
		}
		for _, so := range c.soKhong {
			if strings.Contains(all, so) {
				t.Errorf("%s: lộ số %s", c.ten, so)
			}
		}
		for _, so := range c.soVanCo {
			if !strings.Contains(all, so) {
				t.Errorf("%s: mất số %s", c.ten, so)
			}
		}
	}
	// lỗi đọc quyền số nhạy cảm: trả lỗi, không xuất file thiếu / đủ giá
	s, _ := newSvc(cxRepo(), fakePerms{})
	s.access = errAccess{}
	if res, err := s.ExportWorkItemsXlsx(context.Background(), testActor, cxRows()); err == nil || res != nil {
		t.Errorf("lỗi đọc quyền phải trả lỗi: %v", err)
	}
}

func TestExportWorkItemsRoute(t *testing.T) {
	s, _ := newSvc(cxRepo(), fakePerms{})
	s.access = itemAccess{}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	n := 0
	for _, r := range reg.GoRoutes() {
		if r.Name == "ctExportXlsx" {
			n++
			if r.Method != "POST" || r.Path != "/work-items/export" || r.Perm != rpc.Login {
				t.Errorf("GoRoute: %+v", r)
			}
		}
	}
	if n != 1 {
		t.Errorf("chưa khai GoRoute ctExportXlsx")
	}
	e := testEngine(s)
	url := "/api/v1/work-items/export"
	if w := do(e, "POST", url, `{"rows":[{"id":"c1"}]}`, false); w.Code != 401 {
		t.Errorf("chưa đăng nhập: %d %s", w.Code, w.Body)
	}
	for _, body := range []string{``, `{}`, `{"rows":[]}`, `{"rows":"x"}`, `{"rows":[{"id":"zz"},null]}`} {
		if w := do(e, "POST", url, body, true); w.Code != 400 || w.Body.String() != `{"error":"Không có dòng nào để xuất"}` {
			t.Errorf("thân %q: %d %s", body, w.Code, w.Body)
		}
	}
	w := do(e, "POST", url, `{"rows":[{"id":"c1"},{"ten":"Mẫu","hangMuc":"N"}]}`, true)
	h := w.Header()
	if w.Code != 200 || h.Get("Content-Type") != xlsxMime || h.Get("Content-Disposition") != `attachment; filename="cong-tac-xay-dung.xlsx"` ||
		h.Get("X-Row-Count") != "2" || !strings.HasPrefix(w.Body.String(), "PK") {
		t.Errorf("200: %d %v", w.Code, h)
	}
	// không có quyền xuất ở QS -> 403, không đọc database
	s2, r2 := cxSvcNoExport()
	if w := do(testEngine(s2), "POST", url, `{"rows":[{"id":"c1"}]}`, true); w.Code != 403 || w.Body.String() != `{"error":"Tài khoản không có quyền xuất ở QS"}` || len(r2.calls) != 0 {
		t.Errorf("không quyền xuất: %d %s %v", w.Code, w.Body, r2.calls)
	}
}

func cxSvcNoExport() (*Service, *fakeRepo) {
	r := cxRepo()
	s, _ := newSvc(r, fakePerms{})
	s.access = itemAccess{khong: tap("/export")}
	return s, r
}

// Xuất rồi nhập lại giữ dữ liệu: mã SP không giống mã ("ksht", "Cọc-01") giữ nguyên; Thông số kỹ thuật có tiêu đề nhóm "##"
// giữ nguyên văn; %LN mục tiêu chưa lưu (NULL) để trống, không ghi số suy ra (dg < dgnt -> âm, nhập lại báo lỗi); Đơn giá
// thấp hơn Giá đại lý giữ nguyên.
func TestExportWorkItemsVongNhap(t *testing.T) {
	ts1 := "## Vật liệu\nCọc BTCT 250x250\n## Thi công\nÉp tĩnh\nNghiệm thu"
	repo := &fakeRepo{list: func() ([]*omap.Map, error) {
		return []*omap.Map{
			omap.Of("id", "c1", "che_do", "item", "hang_muc", "Prilem", "ten", "Khảo sát hiện trạng", "ma_sp", "ksht",
				"thong_so", ts1, "don_gia_nha_thau", 100000.0, "don_gia", 90000.0, "gia_cost", 100000.0, "ck_khach_pct", 5.0),
			omap.Of("id", "c2", "che_do", "item", "hang_muc", "Ép cọc", "ten", "Cọc thử", "ma_sp", "Cọc-01", "thong_so", "Việc A",
				"don_gia_nha_thau", 100000.0, "don_gia", 126000.0, "ln_muc_tieu_pct", 25.5),
			omap.Of("id", "c3", "che_do", "item", "hang_muc", "Ép cọc", "ten", "Chưa có đơn giá", "don_gia_nha_thau", 100000.0),
		}, nil
	}}
	s, _ := newSvc(repo, fakePerms{})
	s.access = itemAccess{}
	res, err := s.ExportWorkItemsXlsx(context.Background(), testActor, []any{omap.Of("id", "c1"), omap.Of("id", "c2"), omap.Of("id", "c3")})
	if err != nil {
		t.Fatal(err)
	}
	rows, head, _ := cxRead(t, res.Buf)
	if head[len(head)-1] != "Thông số kỹ thuật" || rows[0]["Thông số kỹ thuật"] != ts1 {
		t.Errorf("cột Thông số kỹ thuật: %v / %q", head, rows[0]["Thông số kỹ thuật"])
	}
	// %LN mục tiêu chỉ ghi số đã lưu; cột tính ra vẫn có
	if rows[0]["Lợi nhuận/giá vốn mục tiêu (%)"] != "" || rows[2]["Lợi nhuận/giá vốn mục tiêu (%)"] != "" ||
		rows[1]["Lợi nhuận/giá vốn mục tiêu (%)"] != "25.5" || rows[0]["Lợi nhuận (VND)"] != "-14500" {
		t.Errorf("%%LN mục tiêu: %v", rows)
	}

	imp, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	r, err := parseB(t, imp, res.Buf, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	if len(got) != 3 || len(loi) != 0 {
		t.Fatalf("nhập lại: %s / lỗi %s", js(t, got), js(t, loi))
	}
	want := []map[string]any{
		{"ten": "Khảo sát hiện trạng", "hangMuc": "Prilem", "maSP": "ksht", "thongSo": ts1, "dgnt": 100000.0, "dg": 90000.0,
			"mkPct": "", "giaNCC": 100000.0, "ckNT": "", "ckKH": 5.0, "mode": "item"},
		{"ten": "Cọc thử", "hangMuc": "Ép cọc", "maSP": "Cọc-01", "thongSo": "Việc A", "dgnt": 100000.0, "dg": 126000.0, "mkPct": 25.5},
		{"ten": "Chưa có đơn giá", "hangMuc": "Ép cọc", "maSP": "", "thongSo": "", "dgnt": 100000.0, "dg": "", "mkPct": ""},
	}
	for i, w := range want {
		for k, v := range w {
			if got[i].Val(k) != v {
				t.Errorf("dòng %d %s: %#v, cần %#v", i+1, k, got[i].Val(k), v)
			}
		}
	}
}
