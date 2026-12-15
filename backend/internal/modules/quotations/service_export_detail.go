package quotations

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

/* Sheet chi tiết khớp bản in, CHỈ khi có opts (detailOpt khác nil); không có opts thì file giữ nguyên từng byte (golden). */

// detailOpt: ten = tên hạng mục (rỗng = chỉ có mã, tiêu đề + dòng tổng như cũ).
type detailOpt struct{ ten string }

const (
	fmtLe  = "#,##0.##"
	fmtLe4 = "#,##0.####"
)

// fmtSo: định dạng theo giá trị của số lượng và %. Số nguyên không dùng "#,##0.##" vì Excel hiện thừa dấu chấm ("35.").
func fmtSo(v any) string {
	f, ok := v.(float64)
	if !ok || f == math.Trunc(f) {
		return fmtInt
	}
	if math.Round(f*100)/100 == f {
		return fmtLe
	}
	// quá 2 số lẻ: hiện tới 4 số; làm tròn 4 số mà ra số nguyên (sai số dấu phẩy động) thì như số nguyên
	if r := math.Round(f*1e4) / 1e4; r == math.Trunc(r) {
		return fmtInt
	}
	return fmtLe4
}

// cotSoLe: cột số lượng và cột % của sheet chi tiết (cột tiền luôn là số nguyên).
var cotSoLe = map[string]bool{"soLuong": true, "chietKhau": true, "lnPct": true, "ckKhach": true, "markup": true, "margin": true}

// soLeSheet đổi định dạng số lẻ của sheet đã dựng (khối lượng Phần thô) theo giá trị từng ô.
func soLeSheet(ws *xSheet) {
	for _, row := range ws.rows {
		for _, c := range row.cells {
			if c.master == nil && c.st.NumFmt == fmtLe {
				c.numFmt(fmtSo(c.val))
			}
		}
	}
}

// tenHangMuc: tên của hạng mục mã ma; client trả lại chính mã khi không có tên -> rỗng.
func tenHangMuc(m *omap.Map, ma string) string {
	if m == nil {
		return ""
	}
	if ten := optStr(m.Val(ma), 200); ten != ma {
		return ten
	}
	return ""
}

// tenSheetHm: tên sheet "<mã> <tên>". Cắt ngắn có thể để dấu nháy đơn ở cuối, Excel không nhận.
func tenSheetHm(ma, ten string) string {
	return strings.TrimRight(sheetName(ma+" "+ten), "' ")
}

// khongTang: mọi dòng đều chưa có tầng.
func khongTang(items []any) bool {
	for _, l := range items {
		if jsval.Trim(jsval.StrOr(jsval.Get(l, "tang"), "")) != "" {
			return false
		}
	}
	return true
}

var reHex6 = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

// rgbMau: r, g, b của màu (0..255); ok = false khi thiếu hoặc sai.
func rgbMau(m *omap.Map) (c [3]int, ok bool) {
	for i, k := range []string{"r", "g", "b"} {
		v := m.Val(k)
		if jsval.IsNullish(v) || jsval.StrictEquals(v, "") {
			return c, false
		}
		n := jsval.ToNumber(v)
		if !(n >= 0 && n <= 255) {
			return c, false
		}
		c[i] = int(jsval.Round(n))
	}
	return c, true
}

// hexMau = hexOf (lib/paintColor.js): 6 ký tự viết hoa không '#', sai thì dựng từ RGB, thiếu cả hai -> rỗng.
func hexMau(m *omap.Map) string {
	if x := jsval.Trim(strings.TrimPrefix(jsval.StrOr(m.Val("hex"), ""), "#")); reHex6.MatchString(x) {
		return strings.ToUpper(x)
	}
	if c, ok := rgbMau(m); ok {
		return fmt.Sprintf("%02X%02X%02X", c[0], c[1], c[2])
	}
	return ""
}

// oMau = mauText (lib/paintColor.js): chữ của 4 cột màu sơn, đọc từ extra.mau; nen = hex để tô ô Màu. ok = false: không phải cột màu.
func oMau(l any, k string) (chu, nen string, ok bool) {
	khoa, ok := map[string]string{"mau": "hex", "maMau": "ma", "hieuUng": "hieuUng", "tenMau": "ten"}[k]
	if !ok {
		return "", "", false
	}
	m := jsval.AsMap(jsval.GetPath(l, "extra", "mau"))
	if m == nil || (!jsval.Truthy(m.Val("ma")) && !jsval.Truthy(m.Val("hex"))) {
		return "", "", true
	}
	if k != "mau" {
		return jsval.StrOr(m.Val(khoa), ""), "", true
	}
	if nen = hexMau(m); nen != "" {
		chu = "#" + nen
	}
	return chu, nen, true
}

// chuTrenNen: màu chữ đọc được trên nền hex (đen trên nền sáng, trắng trên nền tối).
func chuTrenNen(hex string) string {
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "%02X%02X%02X", &r, &g, &b); err == nil && r*299+g*587+b*114 < 128000 {
		return mauWhite
	}
	return "FF000000"
}
