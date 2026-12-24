package assistant

// Nghiệp vụ kiểm tra lỗi chính tả sản phẩm từ file Excel / CSV tải lên trực tiếp trên Dezbot (RAM stateless).
// Luồng: đọc file trên RAM -> lọc rác -> Gemini trích xuất JSON chuẩn nguyên văn -> Go khử trùng lặp
// -> so khớp 3 tầng với danh mục sản phẩm (GetProductsFor) -> dựng báo cáo & thẻ đề xuất sửa (sp.sua).

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

const (
	spellcheckTimeout      = 90 * time.Second
	spellcheckMaxMissing   = 500
	spellcheckMaxSpecCache = 64
)

func (s *Service) getCachedSpec(sig string) *extractionSpec {
	if sig == "" {
		return nil
	}
	s.specMu.Lock()
	defer s.specMu.Unlock()
	if s.specCache == nil {
		return nil
	}
	return s.specCache[sig]
}

func (s *Service) putCachedSpec(sig string, spec *extractionSpec) {
	if sig == "" || spec == nil {
		return
	}
	s.specMu.Lock()
	defer s.specMu.Unlock()
	if s.specCache == nil || len(s.specCache) >= spellcheckMaxSpecCache {
		s.specCache = map[string]*extractionSpec{}
	}
	s.specCache[sig] = spec
}

func callExtractJSON(ctx context.Context, ai AIClient, system, prompt string) (string, error) {
	rep, err := ai.Chat(ctx, "", system, []gemini.Message{{Role: gemini.RoleUser, Text: prompt}}, nil,
		gemini.ChatOptions{MaxOutputTokens: 4096, Thinking: "low", NoTools: true})
	if err != nil {
		return "", err
	}
	return rep.Text, nil
}

// SpellcheckInput: dữ liệu file đọc trên RAM từ route multipart /assistant/qs/spellcheck.
type SpellcheckInput struct {
	FileName string
	Data     []byte
	Note     string
	Tab      string
}

func spFieldByKey(key string) (spField, bool) {
	for _, f := range spFields {
		if f.key == key {
			return f, true
		}
	}
	return spField{}, false
}

func spFieldByKeyOrCol(key, col string) (spField, bool) {
	if f, ok := spFieldByKey(key); ok {
		return f, true
	}
	if col != "" {
		for _, f := range spFields {
			if f.col == col {
				return f, true
			}
		}
	}
	return spField{}, false
}

// parseExcelNumber trích xuất đúng 1 token số không âm từ chuỗi Excel (vd "850 lm" -> 850,
// "1.200 lm" -> 1200, "12,5 mm." -> 12.5, "Ø114mm" -> 114). Trả (0, false) nếu có 0 hoặc >=2 token số,
// hoặc có dấu âm ngay trước số.
func parseExcelNumber(s string) (float64, bool) {
	v, _, _, ok := parseExcelNumberParts(s)
	return v, ok
}

func parseExcelNumberParts(s string) (float64, string, string, bool) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, "", "", false
	}
	var token string
	startIdx, endIdx := 0, 0
	count := 0
	for i := 0; i < len(t); {
		c := t[i]
		if c >= '0' && c <= '9' {
			if i > 0 && t[i-1] == '-' {
				return 0, "", "", false
			}
			start := i
			i++
			for i < len(t) {
				ch := t[i]
				if ch >= '0' && ch <= '9' {
					i++
					continue
				}
				if (ch == '.' || ch == ',') && i+1 < len(t) && t[i+1] >= '0' && t[i+1] <= '9' {
					i++
					continue
				}
				break
			}
			count++
			if count > 1 {
				return 0, "", "", false
			}
			token = t[start:i]
			startIdx, endIdx = start, i
			continue
		}
		i++
	}
	if count != 1 {
		return 0, "", "", false
	}
	v := qscore.ToNumber(token)
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, "", "", false
	}
	prefix := strings.TrimSpace(t[:startIdx])
	unit := strings.TrimRight(strings.TrimSpace(t[endIdx:]), ".,;:!")
	return v, prefix, unit, true
}

func normSpecUnit(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(normNFC(s)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if r == 'đ' || r == 'Đ' {
			b.WriteByte('d')
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	out := collapseSpace(b.String())
	out = strings.ReplaceAll(out, " / ", "/")
	out = strings.ReplaceAll(out, " /", "/")
	out = strings.ReplaceAll(out, "/ ", "/")
	return out
}

func validNumPrefix(col, prefix string) bool {
	p := strings.TrimRight(normSpecUnit(prefix), ":= ")
	switch p {
	case "", "~", "≈", "=", ":", "≤", "≥", "<=", ">=", "<", ">", "±", "max", "min", "toi da", "khoang":
		return true
	}
	if col == "chieu_cao_mm" || col == "duong_kinh_mm" {
		switch p {
		case "ø", "φ", "ϕ", "d", "h", "l", "w", "phi", "duong kinh", "chieu cao":
			return true
		}
	}
	return false
}

func parseExcelNumberForCol(col, s string) (float64, bool) {
	if col == "bao_hanh_nam" {
		m, ok := warrantyMonths(s)
		if !ok || m < 0 {
			return 0, false
		}
		return math.Round((m/12)*100) / 100, true
	}
	val, prefix, rawUnit, ok := parseExcelNumberParts(s)
	if !ok || !validNumPrefix(col, prefix) {
		return 0, false
	}
	u := normSpecUnit(rawUnit)
	factor := 0.0
	switch col {
	case "chieu_cao_mm", "duong_kinh_mm":
		switch u {
		case "", "mm", "milimet", "millimeter", "millimeters", "millimetre", "millimetres":
			factor = 1
		case "cm", "centimet", "centimeter", "centimeters", "centimetre", "centimetres":
			factor = 10
		case "dm", "decimet":
			factor = 100
		case "m", "met", "meter", "meters", "metre", "metres":
			factor = 1000
		case "in", "inch", "inches", "\"":
			factor = 25.4
		default:
			return 0, false
		}
	case "quang_thong_lm":
		switch u {
		case "", "lm", "lumen", "lumens":
			factor = 1
		case "klm", "kilolumen", "kilolumens":
			factor = 1000
		default:
			return 0, false
		}
	case "hieu_suat_lm_w":
		switch u {
		case "", "lm/w", "lumen/w", "lumens/w":
			factor = 1
		default:
			return 0, false
		}
	case "dong_ra_max_ma":
		switch u {
		case "", "ma", "milliamp", "milliamps", "milliampere", "milliamperes":
			factor = 1
		case "a", "amp", "amps", "ampere", "amperes":
			factor = 1000
		default:
			return 0, false
		}
	default:
		if u != "" {
			return 0, false
		}
		factor = 1
	}
	return math.Round(val*factor*1e4) / 1e4, true
}

func sourcesToAny(list []string) []any {
	out := make([]any, len(list))
	for i, s := range list {
		out[i] = s
	}
	return out
}

func diffsToAny(list []spellDiff) []any {
	out := make([]any, len(list))
	for i, d := range list {
		out[i] = omap.Of(
			"field", d.Key,
			"label", d.Label,
			"kind", d.Kind,
			"db", clip(d.DBVal, spellcheckMaxCellRunes),
			"excel", clip(d.ExcelVal, spellcheckMaxCellRunes),
			"editable", d.Editable,
		)
	}
	return out
}

// SpellcheckExcel: kiểm tra lỗi chính tả sản phẩm từ file Excel / CSV đối chiếu với danh mục DB.
func (s *Service) SpellcheckExcel(ctx context.Context, a *actor.Actor, in SpellcheckInput) (*omap.Map, error) {
	if s.ai == nil {
		return nil, apperr.E(503, "Chưa cấu hình Gemini (GEMINI_API_KEY) trên máy chủ")
	}
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !tenant.Scoped(ctx) {
		return nil, apperr.BadRequest("Chọn công ty trước khi kiểm tra file")
	}
	if s.access == nil {
		return nil, apperr.Forbidden("Bạn không có quyền xem Danh sách sản phẩm")
	}
	okQS, err := s.access.Can(ctx, a, "qs", "", "view")
	if err != nil {
		return nil, err
	}
	if !okQS {
		return nil, apperr.Forbidden("Bạn không có quyền xem Danh sách sản phẩm")
	}
	okSP, err := s.access.Can(ctx, a, "qs", "sanpham", "view")
	if err != nil {
		return nil, err
	}
	if !okSP {
		return nil, apperr.Forbidden("Bạn không có quyền xem Danh sách sản phẩm")
	}
	if s.products == nil {
		return nil, apperr.BadRequest("Chưa có dữ liệu sản phẩm để đối chiếu")
	}

	release, remaining, err := s.lim.acquire(limitKey(a), s.now())
	if err != nil {
		return nil, err
	}
	defer release()

	t0 := time.Now()
	wb, err := readExcelForSpellcheck(in.FileName, in.Data)
	if err != nil {
		return nil, err
	}

	tctx, cancel := context.WithTimeout(ctx, spellcheckTimeout)
	defer cancel()

	note := clean(in.Note, 300)
	warnings := append([]string{}, wb.Warnings...)
	var extracted []excelProduct
	specBySig := map[string]*extractionSpec{}
	aiCalls := 0
	for _, sh := range wb.Sheets {
		// Đường nhanh 0-token: nhận diện bảng cột chuẩn (lõi + toàn bộ 7 ngành specs.*)
		if std := matchStandardSheetSpec(sh); std != nil {
			extracted = append(extracted, applyExtractionSpec(sh, std, &warnings)...)
			continue
		}
		sig := sheetHeaderSig(sh)
		spec, cached := specBySig[sig]
		if !cached && sig != "" {
			if sc := s.getCachedSpec(sig); sc != nil {
				spec, cached = sc, true
				specBySig[sig] = sc
			}
		}
		if sig == "" || !cached {
			if aiCalls >= spellcheckMaxRuleCalls {
				warnings = append(warnings, "File có nhiều mẫu bảng khác nhau, chỉ phân tích tối đa "+strconv.Itoa(spellcheckMaxRuleCalls)+" mẫu đầu")
				break
			}
			aiCalls++
			sample := formatSheetSample(sh)
			if note != "" {
				sample = "Ghi chú của người dùng: <<<" + note + ">>>\n\n" + sample
			}
			rawJSON, err := callExtractJSON(tctx, s.ai, spellcheckRuleSystem, sample)
			if err != nil {
				logger.Infof("assistant", "spellcheck uid=%v ct=%v model=%s ai=%d ms=%d kq=loi_gemini",
					a.UID, tenant.TenantID(ctx), s.ai.Model(), aiCalls, time.Since(t0).Milliseconds())
				return nil, apperr.E(502, "Không gọi được Gemini: "+clip(err.Error(), 200))
			}
			parsed, perr := parseExtractionSpec(rawJSON)
			if perr != nil {
				// Fallback an toàn: bóc trực tiếp chunk đầu nếu AI trả JSON quy tắc không hợp lệ
				warnings = append(warnings, "Sheet \""+clip(sh.Name, 40)+"\": không dựng được quy tắc tự động, chuyển sang trích xuất trực tiếp phần đầu")
				chunks := formatSheetChunks(sh)
				if len(chunks) > 0 {
					fbPrompt := chunks[0]
					if note != "" {
						fbPrompt = "Ghi chú của người dùng: <<<" + note + ">>>\n\n" + fbPrompt
					}
					fbRaw, fbErr := callExtractJSON(tctx, s.ai, spellcheckExtractSystem, fbPrompt)
					aiCalls++
					if fbErr == nil {
						if rows, rerr := parseExtractedJSON(fbRaw, sh.Name); rerr == nil {
							extracted = append(extracted, rows...)
						}
					}
				}
				continue
			}
			spec = parsed
			if sig != "" {
				specBySig[sig] = spec
				s.putCachedSpec(sig, spec)
			}
		}
		if spec != nil && !spec.SkipSheet {
			extracted = append(extracted, applyExtractionSpec(sh, spec, &warnings)...)
		}
	}

	deduped := dedupeExcelProducts(extracted)
	t := &turn{s: s, a: a, tab: in.Tab}
	t.init(s)
	if t.hid.von, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "von"); err != nil {
		return nil, err
	}
	if t.hid.gia, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "giaNCC"); err != nil {
		return nil, err
	}
	if t.hid.pt, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "pt"); err != nil {
		return nil, err
	}

	dbRows, err := s.spRows(tctx, t)
	if err != nil {
		return nil, err
	}
	dn := s.spDenied(tctx, t)
	outcome := matchAndDiffProducts(tctx, t, deduped, dbRows, dn)

	// Đếm loại lỗi để hiển thị tóm tắt
	nSpell, nFmt, nContent := 0, 0, 0
	for _, it := range outcome.Errors {
		for _, d := range it.Diffs {
			switch d.Kind {
			case "chinh_ta":
				nSpell++
			case "dinh_dang":
				nFmt++
			default:
				nContent++
			}
		}
	}

	// Dựng thẻ đề xuất sửa (sp.sua) khi người dùng có quyền sửa sản phẩm
	canEditTab, err := s.access.Can(tctx, a, "qs", "sanpham", "edit")
	if err != nil {
		return nil, err
	}
	canEditSp := false
	if canEditTab {
		canEditSp, err = spCanEdit(tctx, t)
		if err != nil {
			return nil, err
		}
	}
	if canEditTab && canEditSp {
		errEntries := collectSpellcheckEntries(tctx, t, outcome.Errors, dn, false)
		refEntries := collectSpellcheckEntries(tctx, t, outcome.Reference, dn, true)
		errMax := maxProps
		if len(errEntries) > 0 && len(refEntries) > 0 {
			errMax = maxProps - 1
		}
		offered := offerSpellcheckEntries(tctx, t, errEntries, dn, "errors", "Sửa lỗi theo Excel", errMax)
		offered += offerSpellcheckEntries(tctx, t, refEntries, dn, "reference", "Sửa thông số tham khảo theo Excel", maxProps-len(t.props))
		if totalEdit := len(errEntries) + len(refEntries); totalEdit > offered {
			warnings = append(warnings, "Có "+strconv.Itoa(totalEdit)+" sản phẩm sửa được, đợt này tạo đề xuất cho "+
				strconv.Itoa(offered)+" sản phẩm đầu — áp dụng xong hãy quét lại để sửa tiếp")
		}
	}

	// Chuyển kết quả thành JSON an toàn cho UI
	errList := make([]any, 0, len(outcome.Errors))
	for _, it := range outcome.Errors {
		errList = append(errList, omap.Of(
			"key", it.Key,
			"ma", clip(it.Ma, maxStr),
			"ten", clip(it.Ten, maxStr),
			"spChung", it.SpChung,
			"sources", sourcesToAny(it.Excel.Sources),
			"diffs", diffsToAny(it.Diffs),
		))
	}
	refList := make([]any, 0, len(outcome.Reference))
	for _, it := range outcome.Reference {
		refList = append(refList, omap.Of(
			"key", it.Key,
			"ma", clip(it.Ma, maxStr),
			"ten", clip(it.Ten, maxStr),
			"spChung", it.SpChung,
			"sources", sourcesToAny(it.Excel.Sources),
			"diffs", diffsToAny(it.Diffs),
		))
	}
	fuzzyList := make([]any, 0, len(outcome.Fuzzy))
	for _, it := range outcome.Fuzzy {
		fuzzyList = append(fuzzyList, omap.Of(
			"key", it.Key,
			"ma", clip(it.Ma, maxStr),
			"ten", clip(it.Ten, maxStr),
			"excelMa", clip(it.Excel.Ma, maxStr),
			"excelTen", clip(it.Excel.Ten, maxStr),
			"score", float64(it.Score),
			"sources", sourcesToAny(it.Excel.Sources),
			"diffs", diffsToAny(it.Diffs),
		))
	}
	multiList := make([]any, 0, len(outcome.MultiVariant))
	for _, it := range outcome.MultiVariant {
		cs := make([]any, 0, len(it.Candidates))
		for _, p := range it.Candidates {
			ten, ma := spLabel(p, dn)
			cs = append(cs, omap.Of(
				"key", spKeyOf(p),
				"ma", clip(ma, maxStr),
				"ten", clip(ten, maxStr),
				"thongSo", clip(strings.Join(spAttrs(tctx, t, p, dn), " "), maxStr),
			))
		}
		multiList = append(multiList, omap.Of(
			"excelMa", clip(it.Excel.Ma, maxStr),
			"excelTen", clip(it.Excel.Ten, maxStr),
			"sources", sourcesToAny(it.Excel.Sources),
			"candidates", cs,
		))
	}
	missN := len(outcome.Missing)
	missCap := missN
	if missCap > spellcheckMaxMissing {
		missCap = spellcheckMaxMissing
	}
	missList := make([]any, 0, missCap)
	for _, ex := range outcome.Missing[:missCap] {
		missList = append(missList, omap.Of(
			"ma", clip(ex.Ma, maxStr),
			"ten", clip(ex.Ten, maxStr),
			"thuongHieu", clip(ex.ThuongHieu, maxStr),
			"sources", sourcesToAny(ex.Sources),
		))
	}
	warnAny := make([]any, len(warnings))
	for i, w := range warnings {
		warnAny[i] = w
	}

	summary := omap.Of(
		"sheets", float64(len(wb.Sheets)),
		"skippedHidden", float64(len(wb.SkippedHidden)),
		"aiCalls", float64(aiCalls),
		"extracted", float64(outcome.Extracted),
		"matchedClean", float64(outcome.MatchedClean),
		"withErrors", float64(len(outcome.Errors)),
		"reference", float64(len(outcome.Reference)),
		"spellErrors", float64(nSpell),
		"formatErrors", float64(nFmt),
		"contentErrors", float64(nContent),
		"fuzzy", float64(len(outcome.Fuzzy)),
		"multiVariant", float64(len(outcome.MultiVariant)),
		"missing", float64(missN),
	)

	reply := buildSpellcheckReply(in.FileName, outcome, nSpell, nFmt, nContent, len(t.props), len(wb.SkippedHidden))
	logger.Infof("assistant", "spellcheck uid=%v ct=%v model=%s sheets=%d ai=%d trich=%d loi=%d dx=%d ms=%d kq=ok",
		a.UID, tenant.TenantID(ctx), s.ai.Model(), len(wb.Sheets), aiCalls, outcome.Extracted,
		len(outcome.Errors), len(t.props), time.Since(t0).Milliseconds())

	return omap.Of(
		"reply", reply,
		"engine", "gemini",
		"model", s.ai.Model(),
		"fileName", clip(in.FileName, 160),
		"remaining", float64(remaining),
		"spellcheck", omap.Of(
			"fileName", clip(in.FileName, 160),
			"summary", summary,
			"errors", errList,
			"reference", refList,
			"fuzzy", fuzzyList,
			"multiVariant", multiList,
			"missing", missList,
			"missingTotal", float64(missN),
			"warnings", warnAny,
		),
		"proposals", t.propCards(),
	), nil
}

type spellEditEntry struct {
	it        spellErrorItem
	fs        []any
	chs       []spChange
	isApprove bool
}

func collectSpellcheckEntries(ctx context.Context, t *turn, items []spellErrorItem, dn spDeny, includeRef bool) []spellEditEntry {
	var entries []spellEditEntry
	for _, it := range items {
		if it.SpChung || it.DB == nil {
			continue
		}
		p := it.DB
		an, khoa := anSet(p), strSet(p, "_khoa")
		raw := jsval.AsMap(p.Val("raw"))
		ran, rkhoa := strSet(raw, "_an"), strSet(raw, "_khoa")
		var fs []any
		var chs []spChange
		for _, d := range it.Diffs {
			if !includeRef && !d.Editable {
				continue
			}
			var f spField
			if sf, ok := spFieldByKeyOrCol(d.Key, d.Col); ok {
				f = sf
			} else if d.Lark != "" && d.Col != "" {
				def, dok := productColByCol(d.Col)
				if !dok {
					continue
				}
				f = spField{key: d.Key, nhan: d.Label, lark: d.Lark, col: d.Col, prop: def.Prop, item: def.Item, num: def.Numeric}
			} else {
				continue
			}
			if f.secure != "" || excludedProductCols[f.col] {
				continue
			}
			if spFieldLocked(ctx, t, f) {
				continue
			}
			if (f.prop != "" && (an[f.prop] || khoa[f.prop])) || ran[f.col] || rkhoa[f.col] {
				continue
			}
			cur := spVal(p, f)
			var sau any
			if f.num {
				v, ok := parseExcelNumberForCol(f.col, d.ExcelVal)
				if !ok || math.Abs(qscore.N(cur)-v) < 1e-6 {
					continue
				}
				sau = v
			} else {
				sVal := clip(strings.TrimSpace(d.ExcelVal), spellcheckMaxCellRunes)
				if sVal == "" {
					continue
				}
				if len(f.opt) > 0 {
					matched := ""
					for _, o := range f.opt {
						if qscore.Normalize(o) == qscore.Normalize(sVal) {
							matched = o
							break
						}
					}
					if matched == "" {
						continue
					}
					sVal = matched
				}
				if cur == sVal {
					continue
				}
				sau = sVal
			}
			chs = append(chs, spChange{f, cur, sau})
			fs = append(fs, omap.Of("truong", f.key, "lark", f.lark, "col", f.col, "money", f.money, "num", f.num,
				"truoc", cur, "sau", sau))
		}
		if len(fs) == 0 {
			continue
		}
		entries = append(entries, spellEditEntry{it: it, fs: fs, chs: chs, isApprove: p.Val("daDuyet") == true})
	}
	return entries
}

func offerSpellcheckEntries(ctx context.Context, t *turn, entries []spellEditEntry, dn spDeny, scope, titlePrefix string, maxCards int) int {
	if len(entries) == 0 || maxCards <= 0 {
		return 0
	}
	offered := 0
	created := 0
	for start := 0; start < len(entries) && created < maxCards && len(t.props) < maxProps; start += maxPropRows {
		end := start + maxPropRows
		if end > len(entries) {
			end = len(entries)
		}
		batch := entries[start:end]
		pr := newProposal("sp", "sua", titlePrefix+" ("+strconv.Itoa(len(batch))+" sản phẩm)")
		var edits []any
		hasApproved := false
		for _, e := range batch {
			ten, ma := spLabel(e.it.DB, dn)
			lb := ma
			if lb == "" {
				lb = ten
			}
			pr.target(ten, ma, spAttrs(ctx, t, e.it.DB, dn)...)
			for _, c := range e.chs {
				pr.change(lb, c.f.key, c.f.nhan, c.truoc, c.sau)
			}
			edits = append(edits, pr.item(omap.Of("key", e.it.Key, "ten", ten, "fields", e.fs)))
			if e.isApprove {
				hasApproved = true
			}
		}
		if hasApproved {
			pr.warn("Sản phẩm đang duyệt khi sửa nội dung sẽ chuyển về Chưa duyệt")
		}
		_, _ = t.offer(pr.exec(omap.Of("scope", scope, "edits", edits)))
		offered += len(batch)
		created++
	}
	return offered
}

func buildSpellcheckReply(fileName string, out *spellcheckOutcome, nSpell, nFmt, nContent, nProps, nHidden int) string {
	var b strings.Builder
	b.WriteString("Đã đối chiếu **")
	b.WriteString(clip(fileName, 80))
	b.WriteString("** (")
	b.WriteString(strconv.Itoa(out.Extracted))
	b.WriteString(" SP")
	if nHidden > 0 {
		b.WriteString(", bỏ ")
		b.WriteString(strconv.Itoa(nHidden))
		b.WriteString(" sheet ẩn")
	}
	b.WriteString("): **")
	b.WriteString(strconv.Itoa(out.MatchedClean))
	b.WriteString("** khớp chuẩn, **")
	b.WriteString(strconv.Itoa(len(out.Errors)))
	b.WriteString("** có sai lệch.")
	if len(out.Reference) > 0 {
		b.WriteString(" **")
		b.WriteString(strconv.Itoa(len(out.Reference)))
		b.WriteString("** cần đối chiếu thông số tham khảo.")
	}
	if nProps > 0 {
		b.WriteString(" Chọn dòng và bấm **Sửa** hoặc **Áp dụng đã chọn** ngay trên thẻ bên dưới.")
	} else if out.Extracted == 0 {
		b.WriteString(" Không trích xuất được dòng sản phẩm nào.")
	}
	return b.String()
}
