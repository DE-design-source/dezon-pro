package assistant

// Bảng nhập sản phẩm mới của Dezbot: openProductForm trả giao diện một bảng các trường cần điền (khoá "productForm" của
// /assistant/qs/chat), điền sẵn đúng những gì người dùng đã nêu. KHÔNG ghi: người dùng điền tiếp rồi bấm Thêm sản phẩm, giao diện
// ghi qua POST /product-imports/commit như tab Nhập dữ liệu (dezbot/productEntry.js); máy chủ kiểm lại mọi quyền khi ghi.
// Quyền như route đó: QS > Nhập dữ liệu > Thêm + quyền sửa sản phẩm của tài khoản (SpPerms).

import (
	"context"
	"strconv"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	qspecs "qspro-backend/internal/shared/specs"
)

const (
	formMaxRows  = 20
	msgSpNoNhap  = "Tài khoản không có quyền nhập sản phẩm"
	msgFormTab   = "Tab này không tạo sản phẩm mới: thêm sản phẩm là thêm vào bóc tách; muốn tạo mới thì mở tab Danh sách sản phẩm hoặc Nhập dữ liệu"
	nhanFormTen  = "TÊN SẢN PHẨM"
	nhanFormHM   = "HẠNG MỤC"
	nhanFormGia  = "GIÁ BÁN LẺ"
	nhanFormCK   = "CHIẾT KHẤU ĐẠI LÝ (%)"
	ghiChuAnGia  = "Giá bán lẻ bị ẩn theo quyền của bạn nên không điền sẵn"
	ghiChuAnVon  = "Chiết khấu đại lý bị ẩn theo quyền của bạn nên không điền sẵn"
	nganhFormMsg = "den = thiết bị đèn, vs = thiết bị vệ sinh, son2 = sơn nước, ct = công tắc - ổ cắm, cb = CB - tủ điện, " +
		"dl = điện lạnh, gach = gạch ốp lát, cua = cửa nội thất"
)

// formNganh: ngành của bảng nhập (khoá ngành giao diện, IMP_LOAI) -> bộ thông số; đèn không có bộ thông số theo hạng mục.
var formNganh = map[string]*qspecs.Spec{"den": nil, "vs": qspecs.VS, "son2": qspecs.SON2, "ct": qspecs.CT, "cb": qspecs.CT,
	"dl": qspecs.DL, "gach": qspecs.GACH, "cua": qspecs.CUA}

var denHangMuc = []string{"Đèn nội thất", "Đèn ngoại thất", "Đèn kỹ thuật"}

// formFields: trường chung model điền được -> nhãn cột lưu.
var formFields = []struct{ key, lark, desc string }{
	{"ten", nhanFormTen, "Tên sản phẩm"}, {"ma", "MÃ SẢN PHẨM", "Mã sản phẩm"}, {"hangMuc", nhanFormHM, "Hạng mục của ngành"},
	{"thuongHieu", "THƯƠNG HIỆU", "Thương hiệu"}, {"ncc", "NHÀ CUNG CẤP", "Nhà cung cấp"},
	{"dongSanPham", "DÒNG SẢN PHẨM", "Dòng sản phẩm"}, {"dvt", "ĐƠN VỊ TÍNH", "Đơn vị tính"},
}

func init() {
	item := map[string]*gemini.Schema{
		"giaBanLe": {Type: gemini.TypeNumber, Description: "Giá bán lẻ (đồng)"},
		"ckDaiLy":  {Type: gemini.TypeNumber, Description: "% chiết khấu đại lý, 0-100"},
		"thongSo": {Type: gemini.TypeArray, Description: "Thông số khác người dùng nêu (công suất, nhiệt độ màu, kích thước, màu sắc, chất liệu, bảo hành...)",
			Items: obj([]string{"nhan", "giaTri"}, map[string]*gemini.Schema{"nhan": str("Tên thông số"), "giaTri": str("Giá trị đúng như người dùng nêu")})},
	}
	for _, f := range formFields {
		item[f.key] = str(f.desc)
	}
	nganh := str("Ngành hàng: " + nganhFormMsg + "; không rõ thì bỏ trống để người dùng tự chọn")
	nganh.Enum = []string{"den", "vs", "son2", "ct", "cb", "dl", "gach", "cua"}
	register(toolSpec{Name: "openProductForm", Tabs: []string{"import"}, Show: []string{"sanpham", "import", "dsncc"},
		Desc: "Mở BẢNG NHẬP để người dùng thêm sản phẩm MỚI vào danh mục (chưa ghi gì): giao diện hiện các trường cần điền theo ngành, " +
			"người dùng điền rồi tự bấm Thêm sản phẩm. Gọi ngay khi người dùng muốn thêm / nhập / tạo sản phẩm mới vào danh mục, kể cả khi " +
			"chưa đủ thông tin (đừng hỏi từng trường); chỉ điền sẵn điều người dùng đã nêu, trường nào chưa có thì bỏ trống. " +
			"Không dùng để thêm sản phẩm vào bóc tách / dự án.",
		Params: obj(nil, map[string]*gemini.Schema{
			"nganh":   nganh,
			"soDong":  integer("Số sản phẩm cần nhập, 1-20 (mặc định bằng số sản phẩm đã nêu, ít nhất 1)"),
			"sanPham": {Type: gemini.TypeArray, Items: obj(nil, item), Description: "Các sản phẩm người dùng đã nêu, tối đa 20"},
		}),
		Run: formRun})
}

// formAllow: quyền nhập sản phẩm của tài khoản (như ImportGated); "" = được. Kiểm trong Run / ImportExcel chứ không khai Act / Allow:
// công cụ này không ra thẻ đề xuất ghi.
func formAllow(ctx context.Context, t *turn) (string, error) {
	if msg, err := needAct(ctx, t, "create", "import"); err != nil || msg != "" {
		return msg, err
	}
	ok, err := spCanEdit(ctx, t)
	if err != nil || ok {
		return "", err
	}
	return msgSpNoNhap, nil
}

// formHM: hạng mục chuẩn của ngành ("" = không thuộc ngành).
func formHM(nganh, v string) string {
	if sp := formNganh[nganh]; sp != nil {
		hm := sp.ChuanHM(v)
		if hm == "" && nganh == "son2" && strings.TrimSpace(v) != "" { // file sơn hay ghi "Ngoại thất", "Chống thấm"
			hm = sp.ChuanHM("Sơn " + v)
		}
		return hm
	}
	for _, h := range denHangMuc {
		if normLoose(h) == normLoose(v) {
			return h
		}
	}
	return ""
}

// formHangMuc: danh sách hạng mục của ngành.
func formHangMuc(nganh string) []string {
	if sp := formNganh[nganh]; sp != nil {
		return sp.HangMuc
	}
	return denHangMuc
}

// formNum: số > 0 thành chuỗi ghi vào ô ("" = không có).
func formNum(v any) string {
	f, ok := v.(float64)
	if !ok || f <= 0 {
		return ""
	}
	return strings.Replace(strconv.FormatFloat(f, 'f', -1, 64), ".", ",", 1)
}

func formRow(raw *omap.Map, nguon string) *omap.Map {
	return omap.Of("nguon", nguon, "raw", raw)
}

func formRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.tab != "" && !tabSanPham[t.tab] {
		return errRes(msgFormTab), nil
	}
	if msg, err := formAllow(ctx, t); err != nil || msg != "" {
		return errRes(msg), err
	}
	nganh := argStr(args, "nganh")
	if _, ok := formNganh[nganh]; !ok {
		nganh = ""
	}
	showGia, showCK := !t.hid.gia && !itemOff(ctx, t, "import", "giaBanLe"), !t.hid.von && !itemOff(ctx, t, "import", "ckDaiLy")
	rows, notes, boQua := []any{}, []any{}, []any{}
	saiHM, anGia, anCK := false, false, false
	for _, x := range jsval.AsArray(args["sanPham"]) {
		p, ok := x.(map[string]any)
		if !ok || len(rows) >= formMaxRows {
			continue
		}
		raw := omap.New()
		for _, f := range formFields {
			v := argStr(p, f.key)
			if v == "" {
				continue
			}
			if f.lark == nhanFormHM && nganh != "" {
				hm := formHM(nganh, v)
				if hm == "" {
					saiHM = true
					continue
				}
				v = hm
			}
			raw.Set(f.lark, v)
		}
		if v := formNum(p["giaBanLe"]); v != "" {
			if showGia {
				raw.Set(nhanFormGia, v)
			}
			anGia = anGia || !showGia
		}
		if v := formNum(p["ckDaiLy"]); v != "" {
			if showCK {
				raw.Set(nhanFormCK, v)
			}
			anCK = anCK || !showCK
		}
		for _, y := range jsval.AsArray(p["thongSo"]) {
			ts, _ := y.(map[string]any)
			nhan, v := argStr(ts, "nhan"), argStr(ts, "giaTri")
			if nhan == "" || v == "" {
				continue
			}
			def, ok := lookupProductCol(nhan)
			if !ok {
				boQua = append(boQua, nhan)
				continue
			}
			if trimField(jsval.S(raw.Val(def.Lark))) == "" {
				raw.Set(def.Lark, formColVal(def, v))
			}
		}
		rows = append(rows, formRow(raw, ""))
	}
	for n := argInt(args, "soDong", 1, 1, formMaxRows); len(rows) < n; {
		rows = append(rows, formRow(omap.New(), ""))
	}
	if anGia {
		notes = append(notes, ghiChuAnGia)
	}
	if anCK {
		notes = append(notes, ghiChuAnVon)
	}
	t.form = omap.Of("loai", "tay", "nganh", nganh, "rows", rows, "canhBao", notes)

	res := omap.Of("daMoBangNhap", true, "soDong", float64(len(rows)),
		"ghiChu", "Bảng nhập đã hiện cho người dùng, CHƯA lưu sản phẩm nào. Trả lời 1-2 câu: nhắc điền các ô còn trống (có dấu *) rồi bấm Thêm sản phẩm.")
	if nganh == "" {
		res.Set("chuaRoNganh", "Nhắc người dùng chọn ngành hàng trên bảng")
	}
	if saiHM {
		res.Set("hangMucKhongKhop", "Hạng mục đã nêu không thuộc ngành, người dùng tự chọn trên bảng: "+strings.Join(formHangMuc(nganh), ", "))
	}
	if len(boQua) > 0 {
		res.Set("thongSoKhongNhanRa", boQua)
	}
	return res, nil
}

// formColVal: giá trị ghi vào ô; cột số đọc được cả đơn vị ("24 tháng" -> 2 năm, "0,9 m" -> 900 mm), không chắc thì giữ nguyên văn.
func formColVal(def productColDef, v string) string {
	if def.Numeric {
		if f, ok := parseExcelNumberForCol(def.Col, v); ok {
			return formNum(f)
		}
	}
	return v
}
