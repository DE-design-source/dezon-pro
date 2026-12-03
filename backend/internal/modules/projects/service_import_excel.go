package projects

import (
	"strconv"
	"strings"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"

	apperr "qspro-backend/internal/shared/errors"
)

// Nhập hàng loạt dự án từ Excel (phiếu IT #61, vd file xuất từ Lark Base): máy chủ chỉ ĐỌC file và dò cột theo tiêu đề,
// giao diện xem trước, bỏ tên đã có rồi tạo từng dự án qua POST /projects như form Nhập dự án.

// xlsCols: [khoá dự án, các tiêu đề nhận được (đã Normalize: IN HOA, bỏ dấu)]. Tiêu đề khớp đúng 1 bí danh thắng; không có thì
// lấy bí danh dài nhất nằm trong tiêu đề. Thứ tự = thứ tự cột trả về (mapped).
var xlsCols = []struct {
	key   string
	alias []string
}{
	{"ten", []string{"TEN DU AN", "DU AN", "TEN CONG TRINH", "CONG TRINH", "TEN", "PROJECT", "PROJECT NAME"}},
	{"diaChi", []string{"DIA DIEM", "DIA CHI", "VI TRI", "LOCATION", "ADDRESS"}},
	{"khuVuc", []string{"KHU VUC", "TINH THANH", "TINH / THANH", "TINH", "THANH PHO", "REGION"}},
	{"kienTrucSu", []string{"KIEN TRUC SU", "KTS", "ARCHITECT"}},
	{"studio", []string{"CONG TY", "STUDIO", "CONG TY THIET KE", "DON VI THIET KE", "VAN PHONG KIEN TRUC"}},
	{"nhomThietKe", []string{"NHOM THIET KE", "DESIGN TEAM"}},
	{"nhiepAnhGia", []string{"NHIEP ANH GIA", "NHIEP ANH", "PHOTOGRAPHER"}},
	{"nhaThauThiCong", []string{"NHA THAU THI CONG", "NHA THAU", "THI CONG", "CONTRACTOR"}},
	{"namHoanThien", []string{"NAM HOAN THIEN", "NAM HOAN THANH", "NAM", "YEAR"}},
	{"chuDauTu", []string{"CHU DAU TU", "KHACH HANG", "CHU NHA", "CLIENT"}},
	{"sdt", []string{"SO DIEN THOAI", "DIEN THOAI", "SDT", "PHONE"}},
	{"loaiHinh", []string{"LOAI HINH DU AN", "LOAI HINH", "LOAI DU AN", "LOAI CONG TRINH", "CONG NANG", "TYPE"}},
	{"phanKhuc", []string{"PHAN KHUC"}},
	{"quyMo", []string{"QUY MO"}},
	{"tongDT", []string{"TONG DIEN TICH", "DIEN TICH", "AREA"}},
	{"trangThai", []string{"TRANG THAI", "TINH TRANG", "STATUS"}},
	{"linkDezon", []string{"LINK DEZON", "LINK DU AN", "LINK", "URL", "WEBSITE"}},
	{"maBaoGia", []string{"MA BAO GIA"}},
	{"nhuCau", []string{"NHU CAU", "MO TA", "GIOI THIEU"}},
	{"ghiChu", []string{"GHI CHU", "NOTE", "NOTES"}},
}

// xlsColOf: khoá dự án của 1 tiêu đề ("" = bỏ qua cột) + điểm khớp (khớp đúng = 1000, nằm trong tiêu đề = độ dài bí danh).
// Khớp "nằm trong" chỉ dùng bí danh từ 2 chữ trở lên, trừ "DU AN" / "CONG TRINH" (tránh "Mã dự án", "Loại công trình"...).
func xlsColOf(h string) (string, int) {
	n := qscore.Normalize(h)
	if n == "" {
		return "", 0
	}
	for _, c := range xlsCols {
		for _, a := range c.alias {
			if n == a {
				return c.key, 1000
			}
		}
	}
	best, bestLen := "", 0
	for _, c := range xlsCols {
		for _, a := range c.alias {
			if !strings.Contains(a, " ") || a == "DU AN" || a == "CONG TRINH" {
				continue
			}
			if len(a) > bestLen && strings.Contains(" "+n+" ", " "+a+" ") {
				best, bestLen = c.key, len(a)
			}
		}
	}
	return best, bestLen
}

// xlsCell: ô -> chuỗi (số nguyên không có ".0", ô nhiều dòng gộp bằng ", ")
func xlsCell(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "Có"
		}
		return ""
	}
	s := strings.TrimSpace(jsval.AsString(v))
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", ", ")
	return strings.TrimSpace(s)
}

// xlsTrangThai: chữ trạng thái tự do của file -> 1 trong 3 trạng thái dự án
func xlsTrangThai(v string) string {
	n := qscore.Normalize(v)
	switch {
	case n == "":
		return ""
	case strings.Contains(n, "HOAN THANH") || strings.Contains(n, "DA THUC HIEN") || strings.Contains(n, "XONG") || strings.Contains(n, "DONE"):
		return "Hoàn thành"
	case strings.Contains(n, "DANG") || strings.Contains(n, "THI CONG") || strings.Contains(n, "PROGRESS"):
		return "Đang thực hiện"
	}
	return "Bản nháp"
}

// ProjectExcelParse: đọc sheet đầu của file (.xlsx / .csv, base64) -> {headers, mapped, rows, skipped}
//   - dòng tiêu đề = dòng đầu tiên (trong 15 dòng) có cột Tên dự án; không có -> lỗi
//   - mapped: [{col, header, key}] các cột nhận được; rows: [{dong, ...khoá dự án}] - bỏ dòng không có tên
//   - Khu vực: ghép vào cuối Địa điểm nếu Địa điểm chưa có (giao diện lấy Khu vực từ đoạn cuối Địa điểm);
//     Chủ đầu tư -> khachHang; Trạng thái quy về Bản nháp / Đang thực hiện / Hoàn thành
func (s *Service) ProjectExcelParse(base64Data, ext any) (*omap.Map, error) {
	buf := qscore.DecodeBase64(jsval.S(base64Data))
	if len(buf) == 0 {
		return nil, apperr.BadRequest("Chưa có nội dung file")
	}
	csv := strings.Contains(strings.ToLower(jsval.S(ext)), "csv")
	sr, err := qscore.SheetRows(buf, jsval.S(ext))
	switch {
	case err == nil:
	case err.Error() == "File không có sheet dữ liệu":
		return nil, apperr.BadRequest(err.Error())
	case csv:
		return nil, apperr.BadRequest("Không đọc được file CSV - hãy lưu lại bằng Excel dạng 'CSV UTF-8' rồi chọn lại")
	default:
		return nil, apperr.BadRequest("Không đọc được file Excel (.xlsx) - file hỏng hoặc không phải .xlsx. Hãy mở bằng Excel, lưu lại dạng .xlsx rồi chọn lại")
	}
	return projectExcelRows(sr)
}

func projectExcelRows(sr []qscore.SheetRow) (*omap.Map, error) {
	hr := -1
	var cols map[int]string
	for i := 0; i < len(sr) && i < 15; i++ {
		// mỗi khoá lấy cột khớp tốt nhất (khớp đúng hơn khớp "nằm trong"; bằng điểm thì cột trước)
		bestCol, bestSc := map[string]int{}, map[string]int{}
		for j, c := range sr[i].Cells {
			if k, sc := xlsColOf(xlsCell(c)); k != "" && sc > bestSc[k] {
				bestCol[k], bestSc[k] = j, sc
			}
		}
		m := map[int]string{}
		for k, j := range bestCol {
			m[j] = k
		}
		if _, ok := bestCol["ten"]; ok {
			hr, cols = i, m
			break
		}
	}
	if hr < 0 {
		return nil, apperr.BadRequest("Không thấy cột \"Tên dự án\" trong 15 dòng đầu của sheet đầu tiên - kiểm tra lại dòng tiêu đề")
	}
	headers := []any{}
	for _, c := range sr[hr].Cells {
		headers = append(headers, xlsCell(c))
	}
	mapped := []any{}
	for j := range sr[hr].Cells {
		if k, ok := cols[j]; ok {
			mapped = append(mapped, omap.Of("col", j, "header", xlsCell(sr[hr].Cells[j]), "key", k))
		}
	}
	rows := []any{}
	skipped := 0
	for _, r := range sr[hr+1:] {
		v := map[string]string{}
		for j, c := range r.Cells {
			if k, ok := cols[j]; ok {
				v[k] = xlsCell(c)
			}
		}
		if v["ten"] == "" {
			skipped++
			continue
		}
		dc, kv := v["diaChi"], v["khuVuc"]
		if kv != "" && !strings.Contains(qscore.Normalize(dc), qscore.Normalize(kv)) {
			if dc != "" {
				dc += ", " + kv
			} else {
				dc = kv
			}
		}
		o := omap.Of("dong", r.Dong, "ten", v["ten"])
		put := func(k, val string) {
			if val != "" {
				o.Set(k, val)
			}
		}
		put("diaChi", dc)
		put("khachHang", v["chuDauTu"])
		for _, k := range []string{"kienTrucSu", "studio", "nhomThietKe", "nhiepAnhGia", "nhaThauThiCong", "namHoanThien", "sdt",
			"loaiHinh", "phanKhuc", "quyMo", "tongDT", "linkDezon", "maBaoGia", "nhuCau", "ghiChu"} {
			put(k, v[k])
		}
		put("trangThai", xlsTrangThai(v["trangThai"]))
		rows = append(rows, o)
	}
	return omap.Of("headers", headers, "mapped", mapped, "rows", rows, "skipped", skipped), nil
}
