package assistant

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// msLeak: chuỗi liên hệ / link mồi không được lọt sang model.
var msLeak = []string{"0909", "@", "Lê Lợi", "MST-", "VCB", "http", "bi-mat", "daiDien", "Ông Tư"}

func msNoLeak(t *testing.T, got string) {
	t.Helper()
	for _, s := range msLeak {
		if strings.Contains(got, s) {
			t.Errorf("lộ %q: %s", s, got)
		}
	}
}

func msCty() *omap.Map {
	return omap.Of(
		"daPhuTrach", omap.Of("DA-1", omap.Of("ql", []any{"an"}, "dp", []any{"binh"}, "th", []any{})),
		"nccInfo", omap.Of("Philips", omap.Of("gioiThieu", "x", "xuatXu", "Hà Lan", "dienThoai", "0909111222", "email", "a@b.vn",
			"diaChi", "12 Lê Lợi", "website", "http://philips", "doiTac", []any{
				omap.Of("ten", "Studio Mây", "loai", "studio", "link", "http://may"),
				omap.Of("ten", "KTS Hùng", "loai", "kts")})),
		"ntkInfo", []any{
			omap.Of("id", "1", "loai", "kts", "ten", "KTS Hùng", "chucDanh", "KTS chủ trì", "khuVuc", "TP.HCM", "dienThoai", "0909333444",
				"zalo", "0909555", "email", "h@x.vn", "diaChi", "1 Lê Lợi", "website", "http://hung", "chungChi", "CC-1",
				"phongCach", []any{"Hiện đại"}, "danhGia", 4.0, "anh", "http://anh"),
			omap.Of("id", "2", "loai", "studio", "ten", "Studio Mây", "mst", "MST-0101", "tenPhapLy", "Cty TNHH Mây", "daiDien", "Ông Tư",
				"stk", "VCB 123", "khuVuc", "Hà Nội")},
	)
}

func msData() *fakeData {
	d := newData()
	p1 := d.projects[0].(*omap.Map)
	p1.Set("kienTrucSu", "KTS Hùng")
	p1.Set("studio", "Studio Mây")
	// bản nháp thứ 2 cùng dự án (cùng tên, khác hoa thường), tạo sau
	d.projects = append(d.projects, omap.Of("maDA", "DA-1b", "ten", "nhà phố q7", "khachHang", "Anh Bình", "trangThai", "Đang thực hiện",
		"ngayTao", "2026-03-01", "sdt", "0909000222"))
	return d
}

func msView() *fakeView {
	return &fakeView{projData: map[string]*omap.Map{
		"__cty": msCty(),
		"DA-1":  omap.Of("anhDuAn", []any{"http://a1", "http://a2"}, "boqFiles", []any{omap.Of("url", "http://boq", "name", "boq.xlsx")}),
	}}
}

func TestProjectDetail(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, msData(), msView())
	got := runView(s, nil, "duan", "DA-1", "projectDetail", nil)
	for _, want := range []string{`"maDA":"DA-1"`, `"giaiDoan":"Đang thực hiện"`, `"tienDo":40`, `"soBanNhap":2`,
		`"phuTrach":{"quanLy":["an"],"dieuPhoi":["binh"]}`, `"taiLieu":{"soAnhCongTrinh":2,"soFileBoq":1}`, `"kienTrucSu":"KTS Hùng"`} {
		if !strings.Contains(got, want) {
			t.Errorf("thiếu %s: %s", want, got)
		}
	}
	msNoLeak(t, got)

	// bỏ xem Thông tin nâng cao, tab Hình ảnh: không có trạng thái / tiến độ / giai đoạn / số ảnh
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"dsduan/infoAdv": true, "dsduan/tabImg": true}}, msData(), msView())
	got = runView(s, nil, "duan", "DA-1", "projectDetail", nil)
	for _, bad := range []string{"tienDo", "giaiDoan", "trangThai", "khachHang", "soAnhCongTrinh"} {
		if strings.Contains(got, bad) {
			t.Errorf("còn %s khi bị bỏ xem: %s", bad, got)
		}
	}
	// dự án lạ / không có quyền tab
	if got = runView(s, nil, "duan", "", "projectDetail", map[string]any{"projectCode": "DA-9"}); got != `{"error":"Không tìm thấy dự án DA-9"}` {
		t.Errorf("dự án lạ: %s", got)
	}
	v := msView()
	s = newSvcView(nil, &fakeAccess{noTab: map[string]bool{"duan": true, "dsduan": true, "dash": true}}, msData(), v)
	if got = runView(s, nil, "duan", "DA-1", "projectDetail", nil); got != `{"error":"Bạn không có quyền xem tab Dự án"}` || len(v.calls) != 0 {
		t.Errorf("không có quyền: %s %v", got, v.calls)
	}
}

func TestListSuppliers(t *testing.T) {
	d := msData()
	d.products = append(d.products,
		omap.Of("ma", "DEN-02", "ten", "Đèn ray", "hangMuc", "Đèn", "thuongHieu", "Philips", "ncc", "Nhà PP Sáng", "giaBanLe", bait),
		omap.Of("ma", "BC-01", "ten", "Bồn cầu", "hangMuc", "Thiết bị vệ sinh", "thuongHieu", "TOTO", "ncc", "TOTO VN", "_an", []any{"ncc"}),
		omap.Of("ma", "X", "ten", "Ẩn hãng", "thuongHieu", "Bí mật", "_an", []any{"thuongHieu"}))
	s := newSvcView(nil, &fakeAccess{}, d, msView())
	got := runView(s, nil, "dsncc", "", "listSuppliers", nil)
	for _, want := range []string{`"total":2`, `{"ten":"Philips","soSanPham":2,"nhomHang":["Đèn"],"nhaPhanPhoi":["Nhà PP Sáng","Philips VN"],"coHoSo":true,"xuatXu":"Hà Lan"}`,
		`{"ten":"TOTO","soSanPham":1,"nhomHang":["Thiết bị vệ sinh"],"nhaPhanPhoi":[]}`, `"tongSanPham":4`} {
		if !strings.Contains(got, want) {
			t.Errorf("thiếu %s: %s", want, got)
		}
	}
	if strings.Contains(got, "Bí mật") || strings.Contains(got, "777777") {
		t.Errorf("lộ dữ liệu ẩn: %s", got)
	}
	msNoLeak(t, got)
	if got = runView(s, nil, "dsncc", "", "listSuppliers", map[string]any{"q": "ve sinh"}); !strings.Contains(got, `"total":1`) || !strings.Contains(got, "TOTO") {
		t.Errorf("lọc từ khoá: %s", got)
	}
	// thương hiệu bị bỏ xem: không lập danh sách
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"sanpham/thuong_hieu": true}}, d, msView())
	if got = runView(s, nil, "dsncc", "", "listSuppliers", nil); !strings.Contains(got, `"error"`) {
		t.Errorf("thương hiệu bị ẩn: %s", got)
	}
	s = newSvcView(nil, &fakeAccess{noTab: map[string]bool{"dsncc": true}}, d, msView())
	if got = runView(s, nil, "dsncc", "", "listSuppliers", nil); got != `{"error":"Bạn không có quyền xem tab Nhà cung cấp"}` {
		t.Errorf("không có quyền: %s", got)
	}
}

func TestListDesigners(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, msData(), msView())
	got := runView(s, nil, "dsntk", "", "listDesigners", nil)
	for _, want := range []string{`"total":2`,
		`{"ten":"KTS Hùng","loai":"Kiến trúc sư","soDuAn":1,"coHoSo":true,"chucDanh":"KTS chủ trì","khuVuc":"TP.HCM","phongCach":["Hiện đại"],"danhGia":4,"doiTacThuongHieu":["Philips"]}`,
		`{"ten":"Studio Mây","loai":"Studio","soDuAn":1,"coHoSo":true,"khuVuc":"Hà Nội","doiTacThuongHieu":["Philips"]}`} {
		if !strings.Contains(got, want) {
			t.Errorf("thiếu %s: %s", want, got)
		}
	}
	for _, bad := range []string{"CC-1", "TNHH", "zalo", "website", `"anh"`} {
		if strings.Contains(got, bad) {
			t.Errorf("lộ %s: %s", bad, got)
		}
	}
	msNoLeak(t, got)
	if got = runView(s, nil, "dsntk", "", "listDesigners", map[string]any{"loai": "studio"}); !strings.Contains(got, `"total":1`) || strings.Contains(got, "KTS Hùng") {
		t.Errorf("lọc loại: %s", got)
	}
	if got = runView(s, nil, "dsntk", "", "listDesigners", map[string]any{"q": "ha noi"}); !strings.Contains(got, `"total":1`) || !strings.Contains(got, "Studio Mây") {
		t.Errorf("lọc khu vực: %s", got)
	}
	// bỏ xem đánh giá và tab Kiến trúc sư
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"dsntk/danhGia": true, "dsntk/tabKts": true}}, msData(), msView())
	if got = runView(s, nil, "dsntk", "", "listDesigners", nil); strings.Contains(got, "danhGia") || strings.Contains(got, "KTS Hùng") {
		t.Errorf("mục bị bỏ xem: %s", got)
	}
}

func TestCompanyInfo(t *testing.T) {
	v := msView()
	v.company = map[string]*omap.Map{"ct-1": omap.Of("id", "ct-1", "ten", "Cty A", "ma", "A", "logoUrl", "http://logo", "mauChinh", "#13406E",
		"tinhNang", []any{"qs", "chat"}, "gioiHanUser", 10.0, "active", true, "hanDung", "2027-01-01", "ghiChu", "nợ phí",
		"ngayTao", "2025-01-01", "email", "a@cty.vn", "sdt", "0909888", "dungSpDezon", false)}
	s := newSvcView(nil, &fakeAccess{}, msData(), v)
	// staff: không phải super -> không có quyền tab Công ty, không đọc
	if got := runView(s, nil, "congty", "", "companyInfo", nil); got != `{"error":"Bạn không có quyền xem tab Công ty"}` || len(v.calls) != 0 {
		t.Errorf("staff: %s %v", got, v.calls)
	}
	sup := &actor.Actor{UID: 1.0, U: "root", R: "super"}
	got := runView(s, sup, "congty", "", "companyInfo", nil)
	want := `{"ten":"Cty A","ma":"A","mauChinh":"#13406E","gioiHanUser":10,"active":true,"hanDung":"2027-01-01","ngayTao":"2025-01-01","dungSpDezon":false,"tinhNang":["qs","chat"],"hetHan":false}`
	if got != want {
		t.Errorf("super:\n got %s\nwant %s", got, want)
	}
	msNoLeak(t, got)
	// super chưa chọn công ty xem: không đọc
	tt := &turn{s: s, a: sup}
	r, err := s.runTool(tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "super"}), tt, call("companyInfo", nil))
	if out, _ := omap.MarshalString(r); err != nil || !strings.Contains(out, "Chưa chọn công ty") {
		t.Errorf("super không có công ty: %s %v", out, err)
	}
}

// Chữ tự do của dự án (ghi chú, nhu cầu, hiện trạng) không mang số điện thoại / email của khách ra ngoài.
func TestProjectDetailChuTuDo(t *testing.T) {
	d := newData()
	d.projects[0].(*omap.Map).Set("ghiChu", "Gọi anh Bình 0909 000 111 hoặc binh@khach.vn").Set("nhuCau", "STK 1903 5555 6666").Set("hienTrang", "Nhà 3 tầng")
	out := runView(newSvcView(nil, &fakeAccess{}, d, nil), nil, "duan", "DA-1", "projectDetail", nil)
	for _, bad := range []string{"0909", "binh@khach.vn", "1903 5555"} {
		if strings.Contains(out, bad) {
			t.Errorf("lộ %s: %s", bad, out)
		}
	}
	if !strings.Contains(out, "Gọi anh Bình (đã ẩn số) hoặc (đã ẩn email)") || !strings.Contains(out, "Nhà 3 tầng") {
		t.Errorf("ghi chú: %s", out)
	}
}
