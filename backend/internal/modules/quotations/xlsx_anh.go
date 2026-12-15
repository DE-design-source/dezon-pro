package quotations

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strings"
)

/* Cột đủ rộng cho chữ và ảnh đúng tỉ lệ, CHỈ khi xuất có opts (bản Node ép mọi ảnh về 60 x 48 px, golden khoá hành vi đó). */

const (
	emuPx    = 9525.0 // 1 px
	anhCao   = 48.0   // ảnh sản phẩm: cao tối đa (px), vừa dòng có ảnh
	logoRong = 200.0  // logo tờ bìa: rộng tối đa (px)
	cotChuTo = 62.0   // cột chữ dài nới tối đa tới đây (đơn vị cột Excel)
	dongGon  = 150.0  // dòng cao hơn mức này (pt) thì nới cột chữ
)

// noiCot: gọi trước vuaDong. Tiêu đề cột không gãy giữa từ, cột chữ dài nới rộng để dòng không cao cả trang.
func noiCot(wb *xBook) {
	for _, ws := range wb.sheets {
		for _, m := range ws.merges {
			gopXuongDong(ws, m)
		}
		if ws.ySplit <= 0 {
			continue
		}
		gop := map[int]bool{}
		for _, m := range ws.merges {
			for r := m[0]; r <= m[2]; r++ {
				gop[r] = true
			}
		}
		cuoi := 0
		for r := range ws.rows {
			cuoi = max(cuoi, r)
		}
		for c := range ws.widths {
			if h := ws.rows[ws.ySplit].cells[c]; h != nil && h.master == nil {
				if s, ok := h.val.(string); ok {
					ws.widths[c] = math.Max(ws.widths[c], math.Ceil((tuDai(s, h.st.Font)/cotDuPhan+cotLe)/cotPx*10)/10)
				}
			}
			for r := ws.ySplit + 1; r <= cuoi; r++ {
				if ws.rows[r] == nil || gop[r] {
					continue
				}
				o := ws.rows[r].cells[c]
				if o == nil || o.master != nil {
					continue
				}
				choXuongDong(ws, r, c, o)
				for ws.widths[c] < cotChuTo && o.st.Align != nil && o.st.Align.Wrap && caoO(o, ws.widths[c]) > dongGon {
					ws.widths[c] = math.Min(ws.widths[c]+4, cotChuTo)
				}
			}
		}
	}
}

// choXuongDong: ô chữ dài hơn cột mà ô bên phải có viền / giá trị sẽ bị cắt; chữ căn trái thì cho xuống dòng.
func choXuongDong(ws *xSheet, r, c int, o *xCell) {
	s, ok := o.val.(string)
	if !ok || (o.st.Align != nil && (o.st.Align.Wrap || o.st.Align.H == "right")) {
		return
	}
	_, conCot := ws.widths[c+1]
	phai := ws.rows[r].cells[c+1]
	if conCot && (phai == nil || phai.val == nil) { // tràn được sang ô trống bên phải; cột cuối thì không cho tràn ra ngoài bảng
		return
	}
	if rongChuoi(s, o.st.Font) <= ws.widths[c]*cotPx-cotLe {
		return
	}
	batXuongDong(o)
}

// gopXuongDong: ô gộp một dòng không tràn ra ngoài vùng gộp, chữ dài hơn (tên dự án dài) thì cho xuống dòng.
func gopXuongDong(ws *xSheet, m [4]int) {
	o := ws.cell(m[0], m[1])
	s, ok := o.val.(string)
	if !ok || m[0] != m[2] || (o.st.Align != nil && o.st.Align.Wrap) {
		return
	}
	rong := 0.0
	for c := m[1]; c <= m[3]; c++ {
		rong += ws.widths[c]
	}
	if rongChuoi(s, o.st.Font) > rong*cotPx-cotLe {
		batXuongDong(o)
	}
}

// batXuongDong: thay bằng xAlign mới vì con trỏ cũ có thể đang dùng chung.
func batXuongDong(o *xCell) {
	a := xAlign{}
	if o.st.Align != nil {
		a = *o.st.Align
	}
	a.Wrap = true
	o.st.Align = &a
}

func rongChuoi(s string, f *xFont) float64 {
	co, heSo, w := dongCo, 1.0, 0.0
	if f != nil {
		if f.Size > 0 {
			co = f.Size
		}
		if f.Bold {
			heSo = dongDam
		}
	}
	for _, r := range s {
		w += rongChu(r) * co * 96 / 72 * heSo
	}
	return w
}

// tuDai: bề rộng (px) của từ dài nhất.
func tuDai(s string, f *xFont) float64 {
	m := 0.0
	for _, t := range strings.Fields(s) {
		m = math.Max(m, rongChuoi(t, f))
	}
	return m
}

// anhDung: gọi sau vuaDong. Sheet đầu là Tờ bìa, ảnh ở đó là logo.
func anhDung(wb *xBook) {
	for i, ws := range wb.sheets {
		anhDungSheet(ws, i == 0)
	}
}

// anhDungSheet: ảnh giữ đúng tỉ lệ, nằm giữa ô (logo giữ góc trái). Không đọc được cỡ ảnh thì để như cũ.
func anhDungSheet(ws *xSheet, logo bool) {
	for k := range ws.images {
		im := &ws.images[k]
		cf, _, err := image.DecodeConfig(bytes.NewReader(im.buf))
		if err != nil || cf.Width <= 0 || cf.Height <= 0 {
			continue
		}
		w, ok := ws.widths[im.col+1]
		if !ok {
			w = 9
		}
		oRong, oCao := w*cotPx+cotLe, caoDong(ws.row(im.row+1))*96/72
		toiDa := oRong - 4
		if logo {
			toiDa = logoRong
		}
		tl := math.Min(toiDa/float64(cf.Width), anhCao/float64(cf.Height))
		rong, cao := float64(cf.Width)*tl, float64(cf.Height)*tl
		im.rong, im.cao = int(rong*emuPx), int(cao*emuPx)
		if !logo {
			im.colOff = int(math.Max(0, (oRong-rong)/2) * emuPx)
			im.rowOff = int(math.Max(0, (oCao-cao)/2) * emuPx)
		}
	}
}
