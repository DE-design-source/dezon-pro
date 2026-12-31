package assistant

// Đọc file Excel / CSV bất kỳ (báo giá, BOQ của nhà cung cấp) thành bảng nhập sản phẩm mới, hoàn toàn trên RAM, KHÔNG ghi.
// Giao diện đọc file theo mẫu bằng /product-imports/parse trước; file không theo mẫu mới tới đây. Dùng chung máy đọc của phần kiểm
// tra chính tả: bảng cột chuẩn không tốn token, bảng lạ thì Gemini xem vài dòng mẫu để sinh quy tắc, Go áp quy tắc cho cả sheet.
// Cột giá đọc theo tiêu đề hoặc cột model chỉ ra (giaCol, ckCol), giá trị luôn lấy từ ô của file, không lấy từ model.

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

const (
	importMaxRows  = 2000 // như giới hạn của importParse
	importMaxRules = 8    // lần gọi model tối đa mỗi file
	importGiaKey   = "_gia"
	importCKKey    = "_ck"
)

const importRuleSystem = spellcheckRuleSystem + `

BỔ SUNG (đang nhập sản phẩm MỚI vào danh mục), thêm 4 khoá ở gốc JSON:
- nganh: ngành của các sản phẩm trong bảng, một trong: ` + nganhFormMsg + `; không chắc thì "".
- hangMuc: loại sản phẩm nếu CẢ bảng cùng một loại (vd "Bồn cầu", "Sơn ngoại thất"), ngược lại "".
- giaCol: ký tự cột GIÁ BÁN LẺ / giá niêm yết / đơn giá của 1 đơn vị sản phẩm (KHÔNG lấy thành tiền, giá vốn, giá đại lý, giá sau chiết khấu nếu có cột giá gốc), không có thì "".
- ckCol: ký tự cột % chiết khấu của đại lý (KHÔNG lấy chiết khấu cho khách hàng), không có thì "".
Cột hạng mục (nếu có) ánh xạ vào field "hang_muc". Sheet chỉ là bảng mã màu, công trình, điều khoản thì skipSheet: true.`

// Tiêu đề cột giá / chiết khấu, ưu tiên từ trái sang (so theo normKVKey, bỏ phần trong ngoặc).
var (
	importGiaHeads = []string{"GIA BAN LE", "GIA NIEM YET", "DON GIA NIEM YET", "GIA LE", "DON GIA BAN LE", "DON GIA BAN", "GIA BAN", "DON GIA", "GIA", "UNIT PRICE", "PRICE"}
	importCKHeads  = []string{"CHIET KHAU DAI LY", "CHIET KHAU CUA DAI LY", "CK DAI LY", "CHIET KHAU", "%CHIET KHAU", "CK"}
	reNhomNghin    = regexp.MustCompile(`^\d{1,3}([.,]\d{3})+$`)
	reNghinLe      = regexp.MustCompile(`^(\d{1,3}(?:,\d{3})+)\.\d{1,2}$|^(\d{1,3}(?:\.\d{3})+),\d{1,2}$`)
)

// importGia: giá trong ô file -> đồng (0 = không đọc được). Excel hay hiện "500,000": dấu ngăn nhóm 3 số là hàng nghìn, khác
// qscore.ToNumber coi 1 dấu phẩy là dấu thập phân.
func importGia(s string) float64 {
	t := strings.Trim(strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || r == '.' || r == ',' || r == '-' {
			return r
		}
		return -1
	}, s), ".,")
	if m := reNghinLe.FindStringSubmatch(t); m != nil {
		t = m[1] + m[2]
	}
	if reNhomNghin.MatchString(t) {
		t = strings.NewReplacer(".", "", ",", "").Replace(t)
	}
	v := qscore.Round0(qscore.ToNumber(t))
	if v < 0 {
		return 0
	}
	return v
}

// headCol: cột có tiêu đề khớp heads (theo thứ tự ưu tiên của heads); "" = không có.
func headCol(sh excelSheetData, heads []string) string {
	if len(sh.Rows) == 0 {
		return ""
	}
	row := sh.Rows[detectTableHeaderIdx(sh)]
	for _, h := range heads {
		for _, c := range sh.ColLetters {
			if v := strings.ReplaceAll(row.Cells[c], "\n", " "); v != "" && (normKVKey(v) == h || normKVKey(stripParens(v)) == h) {
				return c
			}
		}
	}
	return ""
}

// importNganh: ngành theo hạng mục ghi trong file (quá nửa số dòng thuộc hạng mục của ngành); "" = không rõ.
func importNganh(items []excelProduct) string {
	for _, ng := range []string{"vs", "son2", "ct", "dl", "gach", "cua", "den"} {
		n := 0
		for _, it := range items {
			if formHM(ng, it.Extra["hang_muc"]) != "" {
				n++
			}
		}
		if n > 0 && n*2 >= len(items) {
			return ng
		}
	}
	return ""
}

// ImportExcel: file bất kỳ -> bảng nhập (POST /assistant/qs/product-import).
func (s *Service) ImportExcel(ctx context.Context, a *actor.Actor, in SpellcheckInput) (*omap.Map, error) {
	if s.ai == nil {
		return nil, apperr.E(503, "Chưa cấu hình Gemini (GEMINI_API_KEY) trên máy chủ")
	}
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !tenant.Scoped(ctx) {
		return nil, apperr.BadRequest("Chọn công ty trước khi nhập sản phẩm")
	}
	if s.access == nil {
		return nil, apperr.Forbidden(msgSpNoNhap)
	}
	t := &turn{s: s, a: a, tab: in.Tab}
	t.init(s)
	msg, err := formAllow(ctx, t)
	if err != nil {
		return nil, err
	}
	if msg != "" {
		return nil, apperr.Forbidden(msg)
	}
	if t.hid.von, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "von"); err != nil {
		return nil, err
	}
	if t.hid.gia, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "giaNCC"); err != nil {
		return nil, err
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
	items, nganh, hangMuc, warns, aiCalls, err := s.importRead(tctx, wb, clean(in.Note, 300))
	if err != nil {
		logger.Infof("assistant", "nhapfile uid=%v ct=%v model=%s ai=%d ms=%d kq=loi_gemini", a.UID, tenant.TenantID(ctx),
			s.ai.Model(), aiCalls, time.Since(t0).Milliseconds())
		return nil, err
	}
	if ng := importNganh(items); ng != "" {
		nganh = ng
	}
	if len(items) > importMaxRows {
		warns = append(warns, "File có "+strconv.Itoa(len(items))+" sản phẩm, chỉ lấy "+strconv.Itoa(importMaxRows)+" sản phẩm đầu")
		items = items[:importMaxRows]
	}

	showGia, showCK := !t.hid.gia && !itemOff(ctx, t, "import", "giaBanLe"), !t.hid.von && !itemOff(ctx, t, "import", "ckDaiLy")
	rows, ghepTen, anGia, anCK := make([]any, 0, len(items)), 0, false, false
	for _, it := range items {
		raw, ghep := importRaw(it, nganh, hangMuc)
		if ghep {
			ghepTen++
		}
		if v := importGia(it.Extra[importGiaKey]); v > 0 {
			if showGia {
				raw.Set(nhanFormGia, formNum(v))
			}
			anGia = anGia || !showGia
		}
		if v := strings.TrimSpace(it.Extra[importCKKey]); v != "" {
			if showCK {
				raw.Set(nhanFormCK, v)
			}
			anCK = anCK || !showCK
		}
		rows = append(rows, formRow(raw, clip(strings.Join(it.Sources, ", "), maxStr)))
	}
	if ghepTen > 0 {
		warns = append(warns, strconv.Itoa(ghepTen)+" sản phẩm không có tên trong file, tên được ghép từ loại / dòng / mã: hãy kiểm lại")
	}
	if anGia {
		warns = append(warns, ghiChuAnGia)
	}
	if anCK {
		warns = append(warns, ghiChuAnVon)
	}
	notes := make([]any, len(warns))
	for i, w := range warns {
		notes[i] = w
	}
	logger.Infof("assistant", "nhapfile uid=%v ct=%v model=%s sheets=%d ai=%d dong=%d ms=%d kq=ok", a.UID, tenant.TenantID(ctx),
		s.ai.Model(), len(wb.Sheets), aiCalls, len(rows), time.Since(t0).Milliseconds())
	return omap.Of("engine", "gemini", "model", s.ai.Model(), "remaining", float64(remaining),
		"productForm", omap.Of("loai", "file", "fileName", clip(in.FileName, 160), "nganh", nganh, "rows", rows, "canhBao", notes)), nil
}

// importRead: mọi sản phẩm của file (đã gộp dòng trùng) + ngành, hạng mục model nhận ra. Giá / %CK nằm ở Extra[_gia], Extra[_ck].
func (s *Service) importRead(ctx context.Context, wb *parsedWorkbook, note string) (out []excelProduct, nganh, hangMuc string, warns []string, aiCalls int, err error) {
	warns = append(warns, wb.Warnings...)
	bySig := map[string]*extractionSpec{}
	ruled := 0
	for _, sh := range wb.Sheets {
		spec := matchStandardSheetSpec(sh)
		if spec == nil {
			// khoá riêng: quy tắc nhập có thêm ngành / cột giá, không dùng lẫn với quy tắc kiểm tra chính tả
			sig := "nhap|" + sheetHeaderSig(sh)
			if spec = bySig[sig]; spec == nil {
				if spec = s.getCachedSpec(sig); spec == nil {
					if aiCalls >= importMaxRules {
						warns = append(warns, "File có nhiều mẫu bảng khác nhau, chỉ phân tích "+strconv.Itoa(importMaxRules)+" mẫu đầu")
						break
					}
					aiCalls++
					sample := formatSheetSample(sh)
					if note != "" {
						sample = "Ghi chú của người dùng: <<<" + note + ">>>\n\n" + sample
					}
					rawJSON, aerr := callExtractJSON(ctx, s.ai, importRuleSystem, sample)
					if aerr != nil {
						return nil, "", "", nil, aiCalls, apperr.E(502, "Không gọi được Gemini: "+clip(aerr.Error(), 200))
					}
					parsed, perr := parseExtractionSpec(rawJSON)
					if perr != nil {
						warns = append(warns, "Sheet \""+clip(sh.Name, 40)+"\": không nhận ra bảng sản phẩm, đã bỏ qua")
						continue
					}
					spec = parsed
					// ghi chú của người dùng ảnh hưởng quy tắc: chỉ nhớ lại khi không có ghi chú
					if note == "" {
						s.putCachedSpec(sig, spec)
					}
				}
				bySig[sig] = spec
			}
		}
		if spec.SkipSheet {
			continue
		}
		items := applyExtractionSpec(sh, spec, &warns)
		if len(items) == 0 {
			continue
		}
		ruled++
		if _, ok := formNganh[spec.Nganh]; ok && nganh == "" {
			nganh = spec.Nganh
		}
		if ruled == 1 {
			hangMuc = strings.TrimSpace(spec.HangMuc)
		} else if hangMuc != strings.TrimSpace(spec.HangMuc) {
			hangMuc = "" // các bảng khác loại: không áp một hạng mục cho cả file
		}
		importPrices(sh, spec, items)
		out = append(out, items...)
	}
	return dedupeExcelProducts(out), nganh, hangMuc, warns, aiCalls, nil
}

// importPrices: đọc ô giá / %CK của từng dòng theo tiêu đề cột, không có tiêu đề quen thì theo cột model chỉ ra.
func importPrices(sh excelSheetData, spec *extractionSpec, items []excelProduct) {
	gia, ck := normColKey(spec.GiaCol), normColKey(spec.CkCol)
	if gia == "" {
		gia = headCol(sh, importGiaHeads)
	}
	if ck == "" {
		ck = headCol(sh, importCKHeads)
	}
	cells := make(map[int]map[string]string, len(sh.Rows))
	for _, r := range sh.Rows {
		cells[r.RowNum] = r.Cells
	}
	for i := range items {
		c := cells[items[i].Row]
		for _, x := range [][2]string{{importGiaKey, gia}, {importCKKey, ck}} {
			if v := c[x[1]]; x[1] != "" && v != "" {
				if items[i].Extra == nil {
					items[i].Extra = map[string]string{}
				}
				items[i].Extra[x[0]] = v
			}
		}
	}
}

// importRaw: {nhãn cột lưu: giá trị} của 1 sản phẩm; ghep = file không có tên, tên ghép từ nhóm / dòng / mã.
func importRaw(it excelProduct, nganh, hangMuc string) (raw *omap.Map, ghep bool) {
	raw = omap.New()
	set := func(col, v string) {
		def, ok := productColByCol(col)
		if v = strings.TrimSpace(v); !ok || v == "" {
			return
		}
		raw.Set(def.Lark, formColVal(def, v))
	}
	ten := it.Ten
	if ten == "" {
		ghep = true
		ten = collapseSpace(strings.Join([]string{it.NhomSanPham, it.DongSanPham, it.Ma}, " "))
	}
	for _, x := range [][2]string{{"ten_sp", ten}, {"ma_sp", it.Ma}, {"thuong_hieu", it.ThuongHieu}, {"nha_cung_cap", it.NCC},
		{"dong_sp", it.DongSanPham}, {"nhom_sp", it.NhomSanPham}, {"dvt", it.DVT}, {"cong_suat_w", it.CongSuat}, {"nhiet_do_mau_k", it.NhietDo},
		{"goc_chieu_deg", it.GocChieu}, {"kich_thuoc", it.KichThuoc}, {"mau_sac", it.MauSac}, {"bao_hanh_nam", it.BaoHanh}} {
		set(x[0], x[1])
	}
	for _, col := range slices.Sorted(maps.Keys(it.Extra)) {
		set(col, it.Extra[col])
	}
	// hạng mục: ghi trong file, rồi loại chung model nhận ra, rồi tên sheet; không thuộc ngành thì giữ chữ của file để người dùng sửa
	hm := it.Extra["hang_muc"]
	for _, v := range []string{hm, hangMuc, it.Sheet} {
		if c := formHM(nganh, v); c != "" {
			hm = c
			break
		}
	}
	set("hang_muc", hm)
	return raw, ghep
}
