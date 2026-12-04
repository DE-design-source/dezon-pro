package qscore

import "strings"

// SheetCells: thông tin thêm về ô ở sheet đầu của xlsx mà SheetRows không mang theo. Khoá = {số dòng thật (như
// SheetRow.Dong), cột tính từ 0 (như chỉ số trong SheetRow.Cells)}.
//   - Gop: ô nằm trong vùng gộp ô nhưng không phải ô đầu vùng (SheetRows chép giá trị ô đầu vào các ô này, như ExcelJS)
//   - PhanTram: ô có định dạng số phần trăm ("0%", "0.00%"...): Excel lưu 10% là 0.1
type SheetCells struct {
	Gop      map[[2]int]bool
	PhanTram map[[2]int]bool
}

// SheetCellInfo: đọc SheetCells của sheet đầu (cùng sheet với SheetRows). Không phải xlsx đọc được -> nil.
func SheetCellInfo(buf []byte) *SheetCells {
	ws, read := firstSheet(buf)
	if ws == nil {
		return nil
	}
	out := &SheetCells{Gop: map[[2]int]bool{}, PhanTram: map[[2]int]bool{}}
	var st *styles
	if b := read("xl/styles.xml"); b != nil {
		if s, err := parseStyles(b); err == nil {
			st = s
		}
	}
	for _, r := range ws.rows {
		if r.number != r.number || r.number < 1 {
			continue
		}
		for _, c := range r.cells {
			if !c.hasAddr || c.styleID <= 0 || !st.isPercent(c.styleID) {
				continue
			}
			if col, _, ok, _ := decodeAddress(c.addr); ok && col >= 1 {
				out.PhanTram[[2]int{int(r.number), col - 1}] = true
			}
		}
	}
	for _, ref := range ws.merges {
		if i := strings.LastIndex(ref, "!"); i >= 0 {
			ref = ref[i+1:]
		}
		a, b, _ := strings.Cut(ref, ":")
		c1, r1, _, _ := decodeAddress(a)
		c2, r2 := c1, r1
		if b != "" {
			c2, r2, _, _ = decodeAddress(b)
		}
		top, left, bottom, right := min(r1, r2), min(c1, c2), max(r1, r2), max(c1, c2)
		if top < 1 || left < 1 {
			continue
		}
		for i := top; i <= bottom; i++ {
			for j := left; j <= right; j++ {
				if i > top || j > left {
					out.Gop[[2]int{i, j - 1}] = true
				}
			}
		}
	}
	return out
}

// style của ô có phải định dạng phần trăm không (đọc mã định dạng nguyên bản fmtGoc, xem fmtNhan100).
func (st *styles) isPercent(styleID int) bool {
	if st == nil || styleID <= 0 || styleID >= len(st.xfs) {
		return false
	}
	id := st.xfs[styleID]
	if id == 0 {
		return false
	}
	f := st.fmtGoc[id]
	if f == "" {
		f = defaultNumFmt[id]
	}
	return fmtNhan100(f)
}

// fmtNhan100: mã định dạng có "%" làm Excel nhân 100 không. "%" trong ngoặc kép / ngoặc vuông, sau "\" (chữ %), sau "_"
// (chừa chỗ rộng bằng ký tự) hoặc "*" (ký tự lặp) chỉ là chữ in ra: "0\%" và `0"%"` hiện 10 thành "10%", không phải 1000%.
func fmtNhan100(f string) bool {
	for i := 0; i < len(f); i++ {
		switch f[i] {
		case '\\', '_', '*':
			i++
		case '"', '[':
			dong := byte('"')
			if f[i] == '[' {
				dong = ']'
			}
			j := strings.IndexByte(f[i+1:], dong)
			if j < 0 {
				return false
			}
			i += j + 1
		case '%':
			return true
		}
	}
	return false
}
