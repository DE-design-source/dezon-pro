package quotations

import (
	"math"
	"strings"
)

/* Chiều cao dòng theo nội dung: Excel không tự giãn dòng đã đặt chiều cao hay dòng có ô gộp, nên ước số dòng chữ từ bề rộng
   cột rồi đặt sẵn. Chỉ chạy khi xuất có opts (file không opts phải giữ nguyên từng byte). */

const (
	dongCo    = 11.0  // cỡ chữ khi ô / đoạn không khai báo
	dongGian  = 1.36  // chiều cao 1 dòng chữ so với cỡ chữ (11 -> 15pt như mặc định của Excel)
	dongDem   = 4.0   // đệm trên + dưới
	dongMac   = 15.0  // chiều cao dòng mặc định
	dongMax   = 409.0 // Excel không nhận cao hơn
	dongAnh   = 40.0  // dòng có ảnh
	dongDam   = 1.08  // chữ đậm rộng hơn chữ thường
	cotPx     = 7.0   // 1 đơn vị bề rộng cột = 7px
	cotLe     = 5.0   // lề trái + phải trong ô (px)
	cotDuPhan = 0.95  // chừa sai số font: thà dư 1 dòng còn hơn mất chữ
)

// vuaDong: nới chiều cao mọi dòng cho vừa chữ (không hạ dòng đã đặt) và căn giữa dọc ô chưa đặt căn dọc.
func vuaDong(wb *xBook) {
	for _, ws := range wb.sheets {
		vuaDongSheet(ws)
	}
}

func vuaDongSheet(ws *xSheet) {
	gop := map[[2]int][4]int{}
	for _, m := range ws.merges {
		gop[[2]int{m[0], m[1]}] = m
	}
	type oDoc struct {
		top, bottom int
		can         float64
	}
	var doc []oDoc // ô gộp nhiều dòng: chia phần thiếu sau khi các dòng đã có chiều cao riêng
	for _, r := range sortedKeys(ws.rows) {
		row := ws.rows[r]
		for _, c := range sortedKeys(row.cells) {
			cell := row.cells[c]
			if cell.master != nil {
				continue
			}
			giuaDoc(cell)
			m, ok := gop[[2]int{r, c}]
			if !ok {
				m = [4]int{r, c, r, c}
			}
			rong := 0.0
			for i := m[1]; i <= m[3]; i++ {
				if w, ok := ws.widths[i]; ok {
					rong += w
				} else {
					rong += 9
				}
			}
			can := caoO(cell, rong)
			if can == 0 {
				continue
			}
			if m[2] > m[0] {
				doc = append(doc, oDoc{m[0], m[2], can})
				continue
			}
			row.ht = math.Max(row.ht, math.Min(can, dongMax))
		}
	}
	for _, im := range ws.images {
		row := ws.row(im.row + 1)
		row.ht = math.Max(row.ht, dongAnh)
	}
	for _, o := range doc {
		co := 0.0
		for r := o.top; r <= o.bottom; r++ {
			co += caoDong(ws.row(r))
		}
		if o.can <= co {
			continue
		}
		them := math.Ceil((o.can - co) / float64(o.bottom-o.top+1))
		for r := o.top; r <= o.bottom; r++ {
			row := ws.row(r)
			row.ht = math.Max(row.ht, math.Min(caoDong(row)+them, dongMax))
		}
	}
}

func caoDong(r *xRow) float64 {
	if r.ht == 0 {
		return dongMac
	}
	return r.ht
}

// giuaDoc: thay bằng xAlign mới vì con trỏ cũ có thể đang dùng chung; ô phụ của vùng gộp chung style nên đổi theo.
func giuaDoc(c *xCell) {
	if c.st.Align == nil {
		c.st.Align = &xAlign{V: "middle"}
		return
	}
	if c.st.Align.V == "" {
		a := *c.st.Align
		a.V = "middle"
		c.st.Align = &a
	}
}

// caoO: chiều cao (pt) ô cần, gồm đệm; 0 = ô trống. rong = tổng bề rộng các cột của ô.
func caoO(c *xCell, rong float64) float64 {
	var runs []xRun
	wrap := c.st.Align != nil && c.st.Align.Wrap
	switch v := c.val.(type) {
	case string:
		runs = []xRun{{Text: v}}
	case []xRun:
		runs = v
	case float64, bool:
		runs, wrap = []xRun{{Text: "0"}}, false // số không bao giờ xuống dòng
	}
	coChu := false
	for _, x := range runs {
		coChu = coChu || strings.TrimSpace(x.Text) != ""
	}
	if !coChu {
		return 0
	}
	toiDa := math.Inf(1)
	if wrap {
		toiDa = math.Max(1, (rong*cotPx-cotLe)*cotDuPhan)
	}
	cao := 0.0
	for _, co := range dongChu(runs, c.st.Font, toiDa) {
		cao += co * dongGian
	}
	return math.Ceil(cao + dongDem)
}

// dongChu: ngắt chữ theo từ trong bề rộng toiDa (px), trả cỡ chữ lớn nhất của từng dòng. Từ dài hơn cả dòng thì ngắt giữa từ.
func dongChu(runs []xRun, goc *xFont, toiDa float64) []float64 {
	var out []float64
	x, tu := 0.0, 0.0     // bề rộng phần đã chốt trên dòng, bề rộng từ đang đọc
	coX, coTu := 0.0, 0.0 // cỡ chữ lớn nhất tương ứng
	co := dongCo
	xuong := func(h float64) {
		if h == 0 {
			h = co
		}
		out = append(out, h)
	}
	for _, run := range runs {
		f := run.Font
		if f == nil {
			f = goc
		}
		co = dongCo
		heSo := 1.0
		if f != nil {
			if f.Size > 0 {
				co = f.Size
			}
			if f.Bold {
				heSo = dongDam
			}
		}
		for _, r := range xlsStr(run.Text) {
			if r == '\n' {
				xuong(math.Max(coX, coTu))
				x, tu, coX, coTu = 0, 0, 0, 0
				continue
			}
			w := rongChu(r) * co * 96 / 72 * heSo
			if r == ' ' || r == '\t' {
				x, coX = x+tu+w, math.Max(coX, math.Max(coTu, co))
				tu, coTu = 0, 0
				continue
			}
			if x > 0 && x+tu+w > toiDa {
				xuong(coX)
				x, coX = 0, 0
			}
			if tu > 0 && tu+w > toiDa {
				xuong(coTu)
				tu, coTu = 0, 0
			}
			tu, coTu = tu+w, math.Max(coTu, co)
		}
	}
	xuong(math.Max(coX, coTu))
	return out
}

// rongChu: bề rộng 1 ký tự so với cỡ chữ, theo Arial (rộng hơn Calibri nên ước dư chứ không thiếu).
func rongChu(r rune) float64 {
	switch {
	case strings.ContainsRune("ijlìíỉĩị'|", r):
		return 0.23
	case strings.ContainsRune(" \tftI.,:;!/\\[]ÌÍỈĨỊ", r):
		return 0.28
	case strings.ContainsRune("r()-\"*", r):
		return 0.35
	case strings.ContainsRune("cksvxyzỳýỷỹỵ", r):
		return 0.5
	case strings.ContainsRune("wCDĐGHNOQRUÒÓỎÕỌÔỒỐỔỖỘƠỜỚỞỠỢÙÚỦŨỤ", r):
		return 0.76
	case strings.ContainsRune("mMW%@ƯỪỨỬỮỰ—…", r):
		return 0.9
	case r >= 0x2E80:
		return 1
	case r >= 'A' && r <= 'Z', strings.ContainsRune("ÀÁẢÃẠĂẰẮẲẴẶÂẦẤẨẪẬÈÉẺẼẸÊỀẾỂỄỆỲÝỶỸỴ", r):
		return 0.67
	case strings.ContainsRune("ưừứửữựơờớởỡợ", r):
		return 0.62
	}
	return 0.56
}
