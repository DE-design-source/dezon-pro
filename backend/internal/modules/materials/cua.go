package materials

import (
	"regexp"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// reThoiGianBH: "12 tháng", "1,5 năm", "24 THANG (bản lề)" sau qscore.Normalize (bỏ dấu, chữ hoa).
var reThoiGianBH = regexp.MustCompile(`^\s*(\d+(?:[.,]\d+)?)\s*(THANG|NAM)\b`)

// cuaNamBH: THỜI GIAN BẢO HÀNH dạng chữ của file cửa -> số năm (12 tháng = 1, 18 tháng = 1.5); không đọc được -> 0, false.
func cuaNamBH(v any) (float64, bool) {
	m := reThoiGianBH.FindStringSubmatch(qscore.Normalize(jsval.Trim(jsval.S(v))))
	if m == nil {
		return 0, false
	}
	n := qscore.ToNumber(m[1]) // khớp tkNum_: "1,5" = 1.5
	if n <= 0 {
		return 0, false
	}
	if m[2] == "THANG" {
		n = jsval.Round(n/12*100) / 100
	}
	return n, true
}

// cuaBaoHanhNam: ngành cua (chỉ bản Go) - file An Cường chỉ có "Thời gian bảo hành" (chữ, lưu thoi_gian_bh); BẢO HÀNH (năm)
// trống thì điền số năm đổi từ đó để cột Bảo hành của Bóc tách / panel SP có giá trị. Đã ghi số năm thì giữ nguyên.
func cuaBaoHanhNam(data *omap.Map) {
	const nhanNam = "BẢO HÀNH (năm)"
	if trimS(data.Val(nhanNam)) != "" {
		return
	}
	if n, ok := cuaNamBH(data.Val("THỜI GIAN BẢO HÀNH")); ok {
		data.Set(nhanNam, n)
	}
}

// cuaDvt: file An Cường không có cột ĐƠN VỊ TÍNH -> hạng mục Cửa nội thất mặc định "Bộ" (khớp form Nhập dữ liệu), Phụ kiện cửa giữ "Cái".
// Chỉ đổi khi tạo mới, file không có ĐƠN VỊ TÍNH (macDinh có dvt) và dvt của dòng trống hoặc là "Cái" do qscore.ImportParse tự điền.
func cuaDvt(macDinh *omap.Map, hm string, dvtGui any) {
	if d := trimS(dvtGui); hm == "Cửa nội thất" && macDinh.Has("dvt") && (d == "" || d == "Cái") {
		macDinh.Set("dvt", "Bộ")
	}
}
