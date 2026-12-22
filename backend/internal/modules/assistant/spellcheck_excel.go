package assistant

// Đọc file Excel (.xlsx) / CSV hoàn toàn trên RAM cho chức năng kiểm tra lỗi chính tả sản phẩm.
// Không ghi file tạm ra ổ đĩa, không nạp ảnh nhúng, tự bỏ sheet ẩn / sheet "Hướng dẫn", cột rỗng hoàn toàn
// và các dòng văn xuôi dài (như khối điều khoản thương mại trong báo giá nhà cung cấp).

import (
	"bytes"
	"encoding/csv"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/qscore"
)

const (
	spellcheckMaxBytes        = 30 << 20 // 30 MB
	spellcheckMaxSheets       = 100
	spellcheckMaxRowsPerSheet = 50000
	spellcheckMaxTotalRows    = 100000
	spellcheckMaxCols         = 200
	spellcheckMaxCellRunes    = 4000
	spellcheckSampleCellRunes = 250
	spellcheckLongProseRunes  = 350
	spellcheckChunkRows       = 40
	spellcheckMaxChunks       = 5
	spellcheckHeaderCtxRows   = 12
	spellcheckMaxRuleCalls    = 30
	spellcheckSampleDataRows  = 8
	spellcheckSampleAllLimit  = 14
	spellcheckHeaderScanLimit = 25
)

type excelRowData struct {
	RowNum int
	Cells  map[string]string
}

type excelSheetData struct {
	Name       string
	ColLetters []string
	Rows       []excelRowData
	Truncated  bool
}

type parsedWorkbook struct {
	Sheets        []excelSheetData
	SkippedHidden []string
	Warnings      []string
	TotalRows     int
}

func colLetter(idx int) string {
	n := idx + 1
	var buf [8]byte
	pos := len(buf)
	for n > 0 {
		n--
		pos--
		buf[pos] = byte('A' + n%26)
		n /= 26
	}
	return string(buf[pos:])
}

func cleanExcelCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Gộp dòng trắng liên tiếp bên trong ô đa dòng nhưng giữ nguyên từng ký tự chữ / dấu câu
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, " \t")
		if strings.TrimSpace(ln) != "" {
			out = append(out, ln)
		}
	}
	joined := strings.Join(out, "\n")
	if utf8.RuneCountInString(joined) > spellcheckMaxCellRunes {
		rs := []rune(joined)
		joined = string(rs[:spellcheckMaxCellRunes])
	}
	return joined
}

func buildSheetData(name string, rawRows [][]string, rowLimit int) (excelSheetData, bool) {
	sh := excelSheetData{Name: name}
	usedCols := make([]bool, spellcheckMaxCols)
	truncated := false

	for i, raw := range rawRows {
		if len(sh.Rows) >= rowLimit {
			truncated = true
			break
		}
		maxC := len(raw)
		if maxC > spellcheckMaxCols {
			maxC = spellcheckMaxCols
		}
		cells := map[string]string{}
		nonEmptyCount := 0
		longestRaw := 0
		for ci := 0; ci < maxC; ci++ {
			rRaw := strings.TrimSpace(raw[ci])
			if rRaw == "" {
				continue
			}
			if n := utf8.RuneCountInString(rRaw); n > longestRaw {
				longestRaw = n
			}
			v := cleanExcelCell(rRaw)
			if v == "" {
				continue
			}
			nonEmptyCount++
			cells[colLetter(ci)] = v
		}
		if nonEmptyCount == 0 {
			continue
		}
		// Bỏ qua dòng chỉ có 1 ô văn bản dài (thường là điều khoản thương mại / ghi chú cuối file báo giá)
		if nonEmptyCount == 1 && longestRaw > spellcheckLongProseRunes {
			continue
		}
		for ci := 0; ci < maxC; ci++ {
			if _, ok := cells[colLetter(ci)]; ok {
				usedCols[ci] = true
			}
		}
		sh.Rows = append(sh.Rows, excelRowData{RowNum: i + 1, Cells: cells})
	}

	for ci := 0; ci < spellcheckMaxCols; ci++ {
		if usedCols[ci] {
			sh.ColLetters = append(sh.ColLetters, colLetter(ci))
		}
	}
	sh.Truncated = truncated
	return sh, len(sh.Rows) > 0
}

func readExcelForSpellcheck(fileName string, data []byte) (*parsedWorkbook, error) {
	if len(data) == 0 {
		return nil, apperr.BadRequest("File trống, không có dữ liệu để kiểm tra")
	}
	if len(data) > spellcheckMaxBytes {
		return nil, apperr.E(413, "File quá lớn (tối đa 30MB)")
	}
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(fileName)))
	wb := &parsedWorkbook{}

	switch ext {
	case ".xls":
		return nil, apperr.BadRequest("Định dạng .xls cũ chưa hỗ trợ — hãy lưu lại thành .xlsx rồi tải lên")
	case ".csv":
		buf := bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
		r := csv.NewReader(bytes.NewReader(buf))
		r.FieldsPerRecord = -1
		r.LazyQuotes = true
		var rawRows [][]string
		for {
			rec, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, apperr.BadRequest("Không đọc được file CSV: " + clip(err.Error(), 120))
			}
			rawRows = append(rawRows, rec)
			if len(rawRows) >= spellcheckMaxTotalRows+50 {
				break
			}
		}
		sh, ok := buildSheetData("CSV", rawRows, spellcheckMaxRowsPerSheet)
		if !ok {
			return nil, apperr.BadRequest("File Excel không có dữ liệu sản phẩm để kiểm tra")
		}
		if sh.Truncated {
			wb.Warnings = append(wb.Warnings, "File CSV quá dài, chỉ đọc tối đa "+strconv.Itoa(spellcheckMaxRowsPerSheet)+" dòng dữ liệu đầu")
		}
		wb.Sheets = append(wb.Sheets, sh)
		wb.TotalRows = len(sh.Rows)
		return wb, nil
	case ".xlsx", "":
		// Mặc định đọc dạng .xlsx qua excelize (hoàn toàn trên RAM)
	default:
		return nil, apperr.BadRequest("Chỉ hỗ trợ file .xlsx hoặc .csv")
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, apperr.BadRequest("Không đọc được file Excel (.xlsx) — kiểm tra lại file có bị lỗi hoặc đặt mật khẩu không")
	}
	defer func() { _ = f.Close() }()

	sheetNames := f.GetSheetList()
	for _, name := range sheetNames {
		if len(wb.Sheets) >= spellcheckMaxSheets {
			wb.Warnings = append(wb.Warnings, "File có quá nhiều sheet, chỉ kiểm tra tối đa "+strconv.Itoa(spellcheckMaxSheets)+" sheet đầu")
			break
		}
		vis, err := f.GetSheetVisible(name)
		if err == nil && !vis {
			wb.SkippedHidden = append(wb.SkippedHidden, name)
			continue
		}
		if qscore.Normalize(name) == "HUONG DAN" {
			continue
		}
		remain := spellcheckMaxTotalRows - wb.TotalRows
		if remain <= 0 {
			wb.Warnings = append(wb.Warnings, "Đã đạt giới hạn "+strconv.Itoa(spellcheckMaxTotalRows)+" dòng, các sheet sau được bỏ qua")
			break
		}
		limit := spellcheckMaxRowsPerSheet
		if remain < limit {
			limit = remain
		}
		iter, err := f.Rows(name)
		if err != nil {
			wb.Warnings = append(wb.Warnings, "Không đọc được sheet \""+clip(name, 60)+"\", đã bỏ qua")
			continue
		}
		sh := excelSheetData{Name: name}
		usedCols := make([]bool, spellcheckMaxCols)
		truncated := false
		rowNum := 0
		for iter.Next() {
			rowNum++
			if len(sh.Rows) >= limit {
				truncated = true
				break
			}
			raw, rerr := iter.Columns()
			if rerr != nil {
				continue
			}
			maxC := len(raw)
			if maxC > spellcheckMaxCols {
				maxC = spellcheckMaxCols
			}
			cells := map[string]string{}
			nonEmptyCount := 0
			longestRaw := 0
			for ci := 0; ci < maxC; ci++ {
				rRaw := strings.TrimSpace(raw[ci])
				if rRaw == "" {
					continue
				}
				if n := utf8.RuneCountInString(rRaw); n > longestRaw {
					longestRaw = n
				}
				v := cleanExcelCell(rRaw)
				if v == "" {
					continue
				}
				nonEmptyCount++
				cells[colLetter(ci)] = v
			}
			if nonEmptyCount == 0 {
				continue
			}
			if nonEmptyCount == 1 && longestRaw > spellcheckLongProseRunes {
				continue
			}
			for ci := 0; ci < maxC; ci++ {
				if _, ok := cells[colLetter(ci)]; ok {
					usedCols[ci] = true
				}
			}
			sh.Rows = append(sh.Rows, excelRowData{RowNum: rowNum, Cells: cells})
		}
		_ = iter.Close()
		if len(sh.Rows) == 0 {
			continue
		}
		for ci := 0; ci < spellcheckMaxCols; ci++ {
			if usedCols[ci] {
				sh.ColLetters = append(sh.ColLetters, colLetter(ci))
			}
		}
		sh.Truncated = truncated
		if sh.Truncated {
			wb.Warnings = append(wb.Warnings, "Sheet \""+clip(name, 60)+"\" quá dài, chỉ đọc "+strconv.Itoa(limit)+" dòng đầu")
		}
		wb.Sheets = append(wb.Sheets, sh)
		wb.TotalRows += len(sh.Rows)
	}

	if len(wb.Sheets) == 0 {
		return nil, apperr.BadRequest("File Excel không có dữ liệu sản phẩm để kiểm tra")
	}
	return wb, nil
}

func formatExcelRow(sh excelSheetData, row excelRowData, maxCellRunes int) string {
	var b strings.Builder
	b.WriteByte('R')
	b.WriteString(strconv.Itoa(row.RowNum))
	b.WriteString(": ")
	first := true
	for _, col := range sh.ColLetters {
		v, ok := row.Cells[col]
		if !ok || v == "" {
			continue
		}
		if maxCellRunes > 0 && utf8.RuneCountInString(v) > maxCellRunes {
			rs := []rune(v)
			v = string(rs[:maxCellRunes]) + "…"
		}
		if !first {
			b.WriteString(" | ")
		}
		first = false
		b.WriteString(col)
		b.WriteByte('=')
		b.WriteString(strconv.Quote(v))
	}
	return b.String()
}

func formatSheetChunks(sh excelSheetData) []string {
	if len(sh.Rows) == 0 {
		return nil
	}
	if len(sh.Rows) <= spellcheckChunkRows {
		var b strings.Builder
		b.WriteString("SHEET: ")
		b.WriteString(strconv.Quote(sh.Name))
		b.WriteByte('\n')
		for _, r := range sh.Rows {
			b.WriteString(formatExcelRow(sh, r, 400))
			b.WriteByte('\n')
		}
		return []string{b.String()}
	}

	ctxEnd := spellcheckHeaderCtxRows
	if ctxEnd > len(sh.Rows) {
		ctxEnd = len(sh.Rows)
	}
	var hdr strings.Builder
	hdr.WriteString("SHEET: ")
	hdr.WriteString(strconv.Quote(sh.Name))
	hdr.WriteString("\n[NGỮ CẢNH ĐẦU BẢNG]\n")
	for _, r := range sh.Rows[:ctxEnd] {
		hdr.WriteString(formatExcelRow(sh, r, 400))
		hdr.WriteByte('\n')
	}
	hdr.WriteString("[DỮ LIỆU CẦN TRÍCH XUẤT]\n")
	headerText := hdr.String()

	var chunks []string
	// Chunk 1 gồm luôn ctxEnd dòng đầu để không bỏ sót sản phẩm nằm trong 12 dòng đầu (vd bảng phẳng bắt đầu từ dòng 2)
	for start := 0; start < len(sh.Rows); start += spellcheckChunkRows {
		end := start + spellcheckChunkRows
		if end > len(sh.Rows) {
			end = len(sh.Rows)
		}
		var b strings.Builder
		if start == 0 {
			b.WriteString("SHEET: ")
			b.WriteString(strconv.Quote(sh.Name))
			b.WriteByte('\n')
		} else {
			b.WriteString(headerText)
		}
		for _, r := range sh.Rows[start:end] {
			b.WriteString(formatExcelRow(sh, r, 400))
			b.WriteByte('\n')
		}
		chunks = append(chunks, b.String())
	}
	return chunks
}

func detectTableHeaderIdx(sh excelSheetData) int {
	limit := spellcheckHeaderScanLimit
	if limit > len(sh.Rows) {
		limit = len(sh.Rows)
	}
	bestIdx := 0
	bestCount := 0
	for i := 0; i < limit; i++ {
		n := len(sh.Rows[i].Cells)
		if n < 4 || n <= bestCount {
			continue
		}
		hasDataBelow := false
		for j := i + 1; j <= i+2 && j < len(sh.Rows); j++ {
			if len(sh.Rows[j].Cells) >= 4 {
				hasDataBelow = true
				break
			}
		}
		if hasDataBelow {
			bestIdx = i
			bestCount = n
		}
	}
	return bestIdx
}

func sheetHeaderSig(sh excelSheetData) string {
	if len(sh.Rows) == 0 {
		return ""
	}
	hRow := sh.Rows[detectTableHeaderIdx(sh)]
	parts := make([]string, 0, len(sh.ColLetters))
	for _, col := range sh.ColLetters {
		v := strings.TrimSpace(hRow.Cells[col])
		if v == "" {
			continue
		}
		parts = append(parts, col+"="+collapseSpace(qscore.Normalize(v)))
	}
	return strings.Join(parts, "|")
}

func isSummaryMarkerRow(row excelRowData) bool {
	for _, v := range row.Cells {
		n := collapseSpace(qscore.Normalize(v))
		if strings.Contains(n, "TONG TIEN") ||
			strings.Contains(n, "TONG CONG") ||
			strings.Contains(n, "CHIET KHAU") ||
			strings.Contains(n, "SUBTOTAL") ||
			n == "TOTAL" || strings.HasPrefix(n, "TOTAL ") {
			return true
		}
	}
	return false
}

func formatSheetSample(sh excelSheetData) string {
	if len(sh.Rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("SHEET: ")
	b.WriteString(strconv.Quote(sh.Name))
	b.WriteString(" (tổng ")
	b.WriteString(strconv.Itoa(len(sh.Rows)))
	b.WriteString(" dòng)\n")

	if len(sh.Rows) <= spellcheckSampleAllLimit {
		for _, r := range sh.Rows {
			b.WriteString(formatExcelRow(sh, r, spellcheckSampleCellRunes))
			b.WriteByte('\n')
		}
		return b.String()
	}

	picked := map[int]bool{}
	hIdx := detectTableHeaderIdx(sh)
	if hIdx > 0 {
		picked[hIdx-1] = true
	}
	picked[hIdx] = true

	// Tìm vùng kết thúc dữ liệu (dòng tổng cộng đầu tiên sau header)
	endData := len(sh.Rows)
	summaryIdxs := make([]int, 0, 2)
	for i := hIdx + 1; i < len(sh.Rows); i++ {
		if isSummaryMarkerRow(sh.Rows[i]) {
			endData = i
			summaryIdxs = append(summaryIdxs, i)
			if i+1 < len(sh.Rows) {
				summaryIdxs = append(summaryIdxs, i+1)
			}
			break
		}
	}
	if len(summaryIdxs) == 0 && len(sh.Rows)-1 > hIdx {
		if len(sh.Rows)-2 > hIdx {
			summaryIdxs = append(summaryIdxs, len(sh.Rows)-2)
		}
		summaryIdxs = append(summaryIdxs, len(sh.Rows)-1)
	}

	// Lấy tối đa 8 dòng dữ liệu đại diện: 4 dòng đầu + tối đa 4 dòng giãn đều ở phần còn lại
	dataStart := hIdx + 1
	dataCount := endData - dataStart
	if dataCount > 0 {
		firstN := 4
		if firstN > dataCount {
			firstN = dataCount
		}
		for i := 0; i < firstN; i++ {
			picked[dataStart+i] = true
		}
		remStart := dataStart + firstN
		remCount := endData - remStart
		need := spellcheckSampleDataRows - firstN
		if remCount > 0 && need > 0 {
			if remCount <= need {
				for i := remStart; i < endData; i++ {
					picked[i] = true
				}
			} else {
				for k := 0; k < need; k++ {
					pos := remStart + (k*(remCount-1))/(need-1)
					if need == 1 {
						pos = remStart + remCount/2
					}
					picked[pos] = true
				}
			}
		}
	}

	for _, si := range summaryIdxs {
		picked[si] = true
	}

	for i := 0; i < len(sh.Rows); i++ {
		if !picked[i] {
			continue
		}
		b.WriteString(formatExcelRow(sh, sh.Rows[i], spellcheckSampleCellRunes))
		b.WriteByte('\n')
	}
	return b.String()
}
