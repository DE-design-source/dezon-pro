package assistant

// Nghiệp vụ kiểm tra lỗi chính tả sản phẩm từ file Excel / CSV tải lên trực tiếp trên Dezbot (RAM stateless).
// Luồng: đọc file trên RAM -> lọc rác -> Gemini trích xuất JSON chuẩn nguyên văn -> Go khử trùng lặp
// -> so khớp 3 tầng với danh mục sản phẩm (GetProductsFor) -> dựng báo cáo & thẻ đề xuất sửa (sp.sua).

import (
	"context"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const (
	spellcheckTimeout    = 90 * time.Second
	spellcheckMaxMissing = 30
)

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
			"db", clip(d.DBVal, maxPropStr),
			"excel", clip(d.ExcelVal, maxPropStr),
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
	chunksUsed := 0
	for _, sh := range wb.Sheets {
		chunks := formatSheetChunks(sh)
		for _, ch := range chunks {
			if chunksUsed >= spellcheckMaxChunks {
				warnings = append(warnings, "File quá dài: chỉ trích xuất tối đa "+strconv.Itoa(spellcheckMaxChunks)+" phần đầu")
				break
			}
			chunksUsed++
			prompt := ch
			if note != "" {
				prompt = "Ghi chú của người dùng: <<<" + note + ">>>\n\n" + ch
			}
			rawJSON, err := callExtractJSON(tctx, s.ai, spellcheckExtractSystem, prompt)
			if err != nil {
				logger.Infof("assistant", "spellcheck uid=%v ct=%v model=%s chunks=%d ms=%d kq=loi_gemini",
					a.UID, tenant.TenantID(ctx), s.ai.Model(), chunksUsed, time.Since(t0).Milliseconds())
				return nil, apperr.E(502, "Không gọi được Gemini: "+clip(err.Error(), 200))
			}
			rows, perr := parseExtractedJSON(rawJSON, sh.Name)
			if perr != nil {
				warnings = append(warnings, "Không đọc được JSON trích xuất ở sheet \""+clip(sh.Name, 40)+"\"")
				continue
			}
			extracted = append(extracted, rows...)
		}
		if chunksUsed >= spellcheckMaxChunks {
			break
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
		buildSpellcheckProposals(tctx, t, outcome.Errors, dn)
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
		"extracted", float64(outcome.Extracted),
		"matchedClean", float64(outcome.MatchedClean),
		"withErrors", float64(len(outcome.Errors)),
		"spellErrors", float64(nSpell),
		"formatErrors", float64(nFmt),
		"contentErrors", float64(nContent),
		"fuzzy", float64(len(outcome.Fuzzy)),
		"multiVariant", float64(len(outcome.MultiVariant)),
		"missing", float64(missN),
	)

	reply := buildSpellcheckReply(in.FileName, outcome, nSpell, nFmt, nContent, len(t.props), len(wb.SkippedHidden))
	logger.Infof("assistant", "spellcheck uid=%v ct=%v model=%s sheets=%d chunks=%d trich=%d loi=%d dx=%d ms=%d kq=ok",
		a.UID, tenant.TenantID(ctx), s.ai.Model(), len(wb.Sheets), chunksUsed, outcome.Extracted,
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
			"fuzzy", fuzzyList,
			"multiVariant", multiList,
			"missing", missList,
			"missingTotal", float64(missN),
			"warnings", warnAny,
		),
		"proposals", t.propCards(),
	), nil
}

func buildSpellcheckProposals(ctx context.Context, t *turn, items []spellErrorItem, dn spDeny) {
	type editEntry struct {
		it        spellErrorItem
		fs        []any
		chs       []spChange
		isApprove bool
	}
	var entries []editEntry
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
			if !d.Editable {
				continue
			}
			f, ok := spFieldByKey(d.Key)
			if !ok || spFieldLocked(ctx, t, f) {
				continue
			}
			if an[f.prop] || ran[f.col] || khoa[f.prop] || rkhoa[f.col] {
				continue
			}
			cur := spVal(p, f)
			sau := clip(strings.TrimSpace(d.ExcelVal), maxPropStr)
			if sau == "" || cur == sau {
				continue
			}
			chs = append(chs, spChange{f, cur, sau})
			fs = append(fs, omap.Of("truong", f.key, "lark", f.lark, "col", f.col, "money", f.money, "num", f.num,
				"truoc", cur, "sau", sau))
		}
		if len(fs) == 0 {
			continue
		}
		entries = append(entries, editEntry{it: it, fs: fs, chs: chs, isApprove: p.Val("daDuyet") == true})
	}
	if len(entries) == 0 {
		return
	}
	for start := 0; start < len(entries) && len(t.props) < maxProps; start += maxPropRows {
		end := start + maxPropRows
		if end > len(entries) {
			end = len(entries)
		}
		batch := entries[start:end]
		pr := newProposal("sp", "sua", "Sửa lỗi theo Excel ("+strconv.Itoa(len(batch))+" sản phẩm)")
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
		_, _ = t.offer(pr.exec(omap.Of("edits", edits)))
	}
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
	if nProps > 0 {
		b.WriteString(" Chọn dòng và bấm **Sửa** hoặc **Áp dụng đã chọn** ngay trên thẻ bên dưới.")
	} else if out.Extracted == 0 {
		b.WriteString(" Không trích xuất được dòng sản phẩm nào.")
	}
	return b.String()
}
