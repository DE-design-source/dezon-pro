package quoterequests

import (
	"context"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
)

// Cột thông số của danh mục sản phẩm gửi được cho nhà cung cấp: khoá "sp." + tên cột. specCols là danh sách CHO PHÉP duy nhất; thêm cột vào
// đây phải chắc không phải giá, chiết khấu, nhà cung cấp, ghi chú, trạng thái, người, ngày, file (TestCotThongSoAnToan).

const (
	specPrefix  = "sp."
	groupCommon = "Thông số chung"
)

type specCol struct{ key, col, label, group string }

// commonCols, lampCols: cột chung và cột Thiết bị đèn của form Nhập (DB_GROUPS ở frontend lib/productFields.js); đèn không có file *-spec.js.
var commonCols = [][2]string{{"dong_sp", "Dòng sản phẩm"}, {"nhom_sp", "Nhóm sản phẩm"}, {"hang_muc", "Hạng mục sản phẩm"}, {"tinh_nang", "Tính năng"},
	{"bao_hanh_nam", "Bảo hành (năm)"}}

var lampCols = [][2]string{
	{"cong_suat_w", "Công suất"}, {"nhiet_do_mau_k", "Nhiệt độ màu"}, {"goc_chieu_deg", "Góc chiếu"}, {"mau_sac", "Màu sắc"}, {"chat_lieu", "Chất liệu"},
	{"goc_nghieng_deg", "Góc nghiêng"}, {"chieu_cao_mm", "Chiều cao"}, {"duong_kinh_mm", "Đường kính"}, {"quang_thong_lm", "Quang thông"},
	{"chi_so_ip", "Chỉ số IP (chống bụi, nước)"}, {"cri", "CRI"}, {"hieu_suat_lm_w", "Hiệu suất phát quang (lm/W)"}, {"ugr", "UGR"}, {"sdcm", "SDCM"},
	{"coi", "COI"}, {"tuoi_tho", "Tuổi thọ"}, {"ten_chip_led", "Tên chip LED"}, {"loai_chip_led", "Loại chip LED"}, {"lap_nguon_roi", "Lắp nguồn rời"},
	{"ten_bo_nguon", "Tên bộ nguồn"}, {"ma_bo_nguon", "Mã bộ nguồn"}, {"hang_bo_nguon", "Hãng bộ nguồn"}, {"vi_tri_lap_nguon", "Vị trí lắp nguồn"},
	{"dieu_khien", "Tương thích điều khiển"}, {"dong_ra_max_ma", "Dòng ra tối đa (mA)"}, {"cutout_mm", "Lỗ khoét trần (Cutout)"},
	{"class_rating", "Cấp bảo vệ điện"},
}

// specSkip: cột METRIC không gửi: ghi chú.
var specSkip = map[string]bool{"gc_lap_dat": true}

// specProp: cột -> khoá đã định dạng sẵn (kèm đơn vị) của sản phẩm, như COL2PROP ở frontend; cột không có ở đây đọc khối raw.
var specProp = map[string]string{
	"dong_sp": "dongSanPham", "bao_hanh_nam": "baoHanh", "cong_suat_w": "congSuat", "nhiet_do_mau_k": "nhietDo", "goc_chieu_deg": "gocChieu",
	"goc_nghieng_deg": "gocNghieng", "mau_sac": "mauSac", "chat_lieu": "chatLieu", "chieu_cao_mm": "chieuCao", "duong_kinh_mm": "duongKinh",
	"cutout_mm": "loKhoet", "chi_so_ip": "capBaoVe", "cri": "cri", "hieu_suat_lm_w": "hieuSuat", "quang_thong_lm": "quangThong", "ugr": "ugr",
	"sdcm": "sdcm", "coi": "coi", "tuoi_tho": "tuoiTho", "ten_chip_led": "tenChip", "loai_chip_led": "chipLed", "class_rating": "capBaoVeDien",
	"lap_nguon_roi": "lapNguonRoi", "ten_bo_nguon": "tenBoNguon", "ma_bo_nguon": "maBoNguon", "hang_bo_nguon": "hangBoNguon",
	"vi_tri_lap_nguon": "viTriNguon", "dieu_khien": "tuongThich", "dong_ra_max_ma": "dongRa",
}

var (
	specCols  = buildSpecCols()
	specByKey = func() map[string]specCol {
		out := map[string]specCol{}
		for _, c := range specCols {
			out[c.key] = c
		}
		return out
	}()
)

// buildSpecCols: mỗi cột 1 lần. Cột có ở từ 2 ngành trở lên vào nhóm chung, đứng đầu, nhãn ngắn nhất trong các ngành.
func buildSpecCols() []specCol {
	type source struct {
		group string
		cols  [][2]string
	}
	srcs := []source{{groupCommon, commonCols}, {"Thiết bị đèn", lampCols}}
	for _, x := range []struct {
		group string
		spec  *specs.Spec
	}{{"Thiết bị vệ sinh", specs.VS}, {"Sơn nước", specs.SON2}, {"Công tắc - ổ cắm", specs.CT}, {"Điện lạnh", specs.DL}, {"Gạch ốp lát", specs.GACH},
		{"Cửa nội thất", specs.CUA}} {
		s := source{group: x.group}
		for _, lb := range x.spec.Metric.Keys() {
			if col := x.spec.MetricCol(lb); !specSkip[col] {
				s.cols = append(s.cols, [2]string{col, x.spec.MetricLabel(lb)})
			}
		}
		srcs = append(srcs, s)
	}
	at, list := map[string]int{}, []specCol{}
	for _, s := range srcs {
		for _, c := range s.cols {
			i, seen := at[c[0]]
			if !seen {
				at[c[0]] = len(list)
				list = append(list, specCol{specPrefix + c[0], c[0], c[1], s.group})
				continue
			}
			if list[i].group != s.group {
				list[i].group = groupCommon
			}
			if utf8.RuneCountInString(c[1]) < utf8.RuneCountInString(list[i].label) {
				list[i].label = c[1]
			}
		}
	}
	common, rest := []specCol{}, []specCol{}
	for _, c := range list {
		if c.group == groupCommon {
			common = append(common, c)
		} else {
			rest = append(rest, c)
		}
	}
	return append(common, rest...)
}

// Columns: {columns: [{key, label, group}]} mọi cột a chọn được khi gửi: cột của dòng bóc tách (group rỗng) rồi cột thông số (group = ngành),
// trừ cột a bị bỏ xem.
func (s *Service) Columns(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "view"); err != nil {
		return nil, err
	}
	out, hidden := []any{}, s.hiddenCols(ctx, a)
	for _, c := range sentCols {
		if !hidden[c.key] {
			out = append(out, omap.Of("key", c.key, "label", c.label, "group", ""))
		}
	}
	for _, c := range specCols {
		if !hidden[c.key] {
			out = append(out, omap.Of("key", c.key, "label", c.label, "group", c.group))
		}
	}
	prices, err := s.priceKindsOut(ctx, a)
	if err != nil {
		return nil, err
	}
	return omap.Of("columns", out, "prices", prices), nil
}

// sentSpecs: các cột thông số trong columns, giữ thứ tự gửi.
func sentSpecs(columns []any) []specCol {
	out := []specCol{}
	for _, k := range columns {
		if c, ok := specByKey[jsval.AsString(k)]; ok {
			out = append(out, c)
		}
	}
	return out
}

func specColumnsOut(cols []specCol) []any {
	out := make([]any, len(cols))
	for i, c := range cols {
		out[i] = omap.Of("key", c.key, "label", c.label)
	}
	return out
}

// specsOut: {khoá: chữ} của dòng hàng it, đúng các cột cols; yêu cầu gửi trước khi có cột thông số -> {}.
func specsOut(it *omap.Map, cols []specCol) *omap.Map {
	saved, out := jsval.AsMap(it.Val("thong_so")), omap.New()
	for _, c := range cols {
		out.Set(c.key, jsval.Str(saved.Val(c.key)))
	}
	return out
}

// hiddenIn: khoá k nằm trong "_an" của m (trường bị ẩn với người xem theo người tạo sản phẩm).
func hiddenIn(m *omap.Map, k string) bool {
	for _, x := range jsval.AsArray(m.Val("_an")) {
		if x == k {
			return true
		}
	}
	return false
}

// specValue: nội dung cột col của sản phẩm p trong danh mục (GetProductsFor), như ô của Danh sách sản phẩm; bị ẩn hoặc trống -> "".
func specValue(p *omap.Map, col string) string {
	raw, prop := jsval.AsMap(p.Val("raw")), specProp[col]
	if hiddenIn(p, col) || hiddenIn(raw, col) || (prop != "" && hiddenIn(p, prop)) {
		return ""
	}
	v := ""
	if prop != "" {
		v = jsval.Trim(jsval.Str(p.Val(prop)))
	}
	if v == "" {
		v = jsval.Trim(jsval.Str(raw.Val(col)))
	}
	if v == "" && col == "nhom_sp" { // để trống = lấy theo Dòng sản phẩm
		return specValue(p, "dong_sp")
	}
	return v
}

func codeKey(v any) string { return strings.ToLower(jsval.Trim(jsval.Str(v))) }

// fillSpecs: ghi thong_so vào các dòng items (bản chụp của lines) theo cột thông số trong columns, giá trị lấy từ danh mục mà a được xem.
// Dòng có extra.spId: đúng sản phẩm đó, không thấy thì trống (không đoán theo mã: sản phẩm nguồn có thể đang bị ẩn với a). Không có spId: theo
// mã, nhiều sản phẩm cùng mã thì chỉ lấy khi mọi sản phẩm cùng nội dung. Không chọn cột thông số nào -> không đọc danh mục.
// Dòng mà a bị ẩn mã, thông tin chính hoặc thông số thiết kế ở hạng mục: để trống. hidden = hiddenCols của a.
func (s *Service) fillSpecs(ctx context.Context, a *actor.Actor, lines []any, items []*omap.Map, columns []any, hidden map[string]bool) error {
	cols := sentSpecs(columns)
	if len(cols) == 0 {
		return nil
	}
	if s.products == nil {
		return apperr.E(503, "Chưa nối danh mục sản phẩm")
	}
	rules, err := s.itemRules(ctx, a, items)
	if err != nil {
		return err
	}
	list, err := s.products.GetProductsFor(ctx, a)
	if err != nil {
		return err
	}
	byID, byCode := map[string]*omap.Map{}, map[string][]*omap.Map{}
	for _, x := range list {
		p := jsval.AsMap(x)
		if p == nil {
			continue
		}
		if id := jsval.Str(p.Val("recordId")); id != "" {
			byID[id] = p
		}
		if k := codeKey(p.Val("ma")); k != "" {
			byCode[k] = append(byCode[k], p)
		}
	}
	spID := map[string]string{}
	for _, x := range lines {
		l := jsval.AsMap(x)
		spID[jsval.Str(l.Val("lineId"))] = jsval.Str(jsval.AsMap(l.Val("extra")).Val("spId"))
	}
	for i, it := range items {
		var from []*omap.Map
		if rules == nil || !specsBlank(rules[i].Blank) {
			if id := spID[jsval.Str(it.Val("dong_id"))]; id == "" {
				from = byCode[codeKey(it.Val("ma_sp"))]
			} else if p := byID[id]; p != nil {
				from = []*omap.Map{p}
			}
		}
		out := omap.New()
		for _, c := range cols {
			v := ""
			for i, p := range from {
				x := specValue(p, c.col)
				if c.col == "nhom_sp" && hidden[specPrefix+"dong_sp"] && jsval.Trim(jsval.Str(jsval.AsMap(p.Val("raw")).Val(c.col))) == "" {
					x = "" // nhóm trống lấy theo Dòng sản phẩm, mà người gửi bị bỏ xem cột đó
				}
				if i == 0 {
					v = x
				} else if x != v {
					v = ""
					break
				}
			}
			out.Set(c.key, v)
		}
		it.Set("thong_so", out)
	}
	return nil
}
