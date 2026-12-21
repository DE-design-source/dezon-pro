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
	spellcheckMaxBytes        = 15 << 20 // 15 MB
	spellcheckMaxSheets       = 8
	spellcheckMaxRowsPerSheet = 300
	spellcheckMaxTotalRows    = 400
	spellcheckMaxCols         = 30
	spellcheckMaxCellRunes    = 400
	spellcheckLongProseRunes  = 350
	spellcheckChunkRows       = 40
	spellcheckMaxChunks       = 5
	spellcheckHeaderCtxRows   = 12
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
		return nil, apperr.E(413, "File quá lớn (tối đa 15MB)")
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
		rawRows, err := f.GetRows(name)
		if err != nil {
			wb.Warnings = append(wb.Warnings, "Không đọc được sheet \""+clip(name, 60)+"\", đã bỏ qua")
			continue
		}
		sh, ok := buildSheetData(name, rawRows, limit)
		if !ok {
			continue
		}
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

func formatExcelRow(sh excelSheetData, row excelRowData) string {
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
			b.WriteString(formatExcelRow(sh, r))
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
		hdr.WriteString(formatExcelRow(sh, r))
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
			b.WriteString(formatExcelRow(sh, r))
			b.WriteByte('\n')
		}
		chunks = append(chunks, b.String())
	}
	return chunks
}
