package estimates

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

/* Nhập công tác từ file mẫu (route chỉ bản Go POST /api/v1/work-items/import/parse, roadmap M5.1). */

// sha256 của public/mau-nhap-cong-tac.xlsx ở commit cuối còn app Node (83d264e).
const mauSHA = "3d4aa071033c6f08140bfa48d1626b6db7a0a75f25c2df424efaf78caabc1ded"

func parseB(t *testing.T, s *Service, b []byte, ext string) (*omap.Map, error) {
	t.Helper()
	return s.CtImportParse(context.Background(), testActor, base64.StdEncoding.EncodeToString(b), ext)
}

func rowsOf(t *testing.T, r *omap.Map) ([]*omap.Map, []*omap.Map) {
	t.Helper()
	var rows, loi []*omap.Map
	for _, x := range jsval.AsArray(r.Val("rows")) {
		rows = append(rows, jsval.AsMap(x))
	}
	for _, x := range jsval.AsArray(r.Val("loi")) {
		loi = append(loi, jsval.AsMap(x))
	}
	return rows, loi
}

func TestCtImportTemplate(t *testing.T) {
	sum := sha256.Sum256(mauNhapCongTac)
	if hex.EncodeToString(sum[:]) != mauSHA {
		t.Fatalf("file mẫu nhúng khác bản gốc: %x", sum)
	}
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	r, err := parseB(t, s, mauNhapCongTac, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	if len(loi) != 0 {
		t.Fatalf("file mẫu không được sinh lỗi (kể cả dòng 5 'Ghi chú:'): %s", js(t, loi))
	}
	if len(rows) != 3 {
		t.Fatalf("file mẫu phải ra đúng 3 công tác, được %d: %s", len(rows), js(t, rows))
	}
	want := []string{
		`{"ten":"Giàn tải, máy ép cọc Pmax 90T","hangMuc":"Công tác ép cọc","maNhom":"II","loai":"kt_sobo","mode":"item","dvt":"gói","kl":1,"dt":"","hs":"","ncc":"H77","dg":450000,"dgnt":405000,"gc":"Huy động, dựng và tháo giàn ép","thongSo":"Lực ép tối đa (Pmax): 90 tấn","phamVi":"Nhà phố, biệt thự","hinhAnh":""}`,
		`{"ten":"Thi công xây thô","hangMuc":"Thi công xây thô","maNhom":"IV","loai":"kt_sobo","mode":"area","dvt":"m2","kl":"","dt":178.56,"hs":1.7,"ncc":"","dg":4200000,"dgnt":"","gc":"Không gồm nhân công hoàn thiện","thongSo":"","phamVi":"","hinhAnh":""}`,
		`{"ten":"Xin phép xây dựng","hangMuc":"Công tác chuẩn bị","maNhom":"I","loai":"kt_chitiet","mode":"none","dvt":"gói","kl":"","dt":"","hs":"","ncc":"","dg":"","dgnt":"","gc":"Chưa bao gồm","thongSo":"","phamVi":"","hinhAnh":""}`,
	}
	for i, w := range want {
		if g := js(t, rows[i]); g != w {
			t.Errorf("dòng %d:\n  được %s\n  mong %s", i+1, g, w)
		}
	}
	// mỗi row qua ctToRow ra đúng mã loại / chế độ (lưu bằng ctSave không đổi giá trị)
	for _, x := range rows {
		db, err := ctToRow(x)
		if err != nil || db.Val("loai") != x.Val("loai") || db.Val("che_do") != x.Val("mode") {
			t.Errorf("ctToRow(%s) = %s %v", js(t, x), js(t, db), err)
		}
	}
}

// Mọi nhãn mà dòng ghi chú của file mẫu liệt kê đều phải ánh xạ được (đọc nhãn từ chính file).
func TestCtImportTemplateNoteLabels(t *testing.T) {
	var note string
	grid := mustGrid(t, mauNhapCongTac, "xlsx")
	for _, r := range grid {
		if a := cellStr(r, 0); strings.HasPrefix(a, "Ghi chú:") {
			note = a
		}
	}
	if note == "" {
		t.Fatal("file mẫu không còn dòng 'Ghi chú:'")
	}
	m := regexp.MustCompile(`Loại báo giá: (.+?)\. Cách tính: (.+?)\.$`).FindStringSubmatch(note)
	if m == nil {
		t.Fatalf("dòng ghi chú đổi dạng: %q", note)
	}
	check := func(list string, tbl map[string]string, want []string) {
		labels := strings.Split(list, " / ")
		if len(labels) != len(want) {
			t.Fatalf("số nhãn %q: %d", list, len(labels))
		}
		for i, l := range labels {
			if got := tbl[ctKey(l)]; got != want[i] {
				t.Errorf("nhãn %q -> %q, mong %q", l, got, want[i])
			}
		}
	}
	check(m[1], ctLoaiByLabel, []string{"kt_chitiet", "kt_sobo", "dt_nhancong", "dt_vattu"})
	check(m[2], ctModeByLabel, []string{"item", "area", "area0", "none"})
}

func mustGrid(t *testing.T, b []byte, ext string) [][]any {
	t.Helper()
	r, err := qscore.SheetRows(b, ext)
	if err != nil {
		t.Fatal(err)
	}
	g := make([][]any, len(r))
	for i, x := range r {
		g[i] = x.Cells
	}
	return g
}

func TestCtImportCSV(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := strings.Join([]string{
		`Ghi chú: file thử`,
		`  NỘI DUNG  công VIỆC ,hạng mục,Loại báo giá,CÁCH TÍNH,Khối lượng,Giá bán lẻ,Đơn giá nhà thầu,Nhà thầu`,
		`A1,HM,Dự toán · Nhân công,Chỉ tính khối lượng,"1.234,5",450000,,ZZ_NT`,
		`A2,HM,Khái toán xyz,Khối lượng × đơn giá,2,10,8,`,
		`A3,HM,,cách lạ,,,,`,
		`A4,,Dự toán · Vật tư,,,,,`,
		`,HM,Dự toán · Vật tư,,,,,`,
		`Ghi chú: khác,HM,,,,,,`,
		`Ghi chú: cuối file,,,,,,,`,
		`a5,hm,DỰ TOÁN·VẬT TƯ,khối lượng×đơn giá,,,,`,
	}, "\n")
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	got := []string{}
	for _, x := range rows {
		got = append(got, jsval.S(x.Val("ten"))+"|"+jsval.S(x.Val("loai"))+"|"+jsval.S(x.Val("mode"))+"|"+jsval.S(x.Val("kl"))+"|"+jsval.S(x.Val("dg"))+"|"+jsval.S(x.Val("dgnt"))+"|"+jsval.S(x.Val("ncc")))
	}
	// dòng tiêu đề nằm ở dòng 2; dòng "Ghi chú: khác" có ô khác không trống nên vẫn là công tác
	want := []string{"A1|dt_nhancong|area0|1234.5|450000||ZZ_NT", "Ghi chú: khác|kt_chitiet|item||||", "a5|dt_vattu|item||||"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows:\n%s\nmong:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	wantLoi := []string{
		`4 A2 Loại báo giá 'Khái toán xyz' không hợp lệ loai=`,
		`5 A3 Cách tính 'cách lạ' không hợp lệ loai=kt_chitiet`,
		`6 A4 Thiếu Hạng mục loai=dt_vattu`,
	}
	gl := []string{}
	for _, x := range loi {
		gl = append(gl, jsval.S(x.Val("dong"))+" "+jsval.S(x.Val("ten"))+" "+jsval.S(x.Val("msg"))+" loai="+jsval.S(jsval.AsMap(x.Val("row")).Val("loai")))
	}
	if strings.Join(gl, "\n") != strings.Join(wantLoi, "\n") {
		t.Errorf("loi:\n%s\nmong:\n%s", strings.Join(gl, "\n"), strings.Join(wantLoi, "\n"))
	}
}

// Ô số: chuỗi đọc kiểu Việt Nam như form ("450.000" = 450000 cả ở CSV); chữ hoặc số âm -> loi, ô đó để trống trong row.
// dong = số dòng thật của file kể cả dòng trống xen giữa.
func TestCtImportNumbers(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := "Nội dung công việc,Hạng mục,Giá bán lẻ,Đơn giá nhà thầu,Khối lượng,Hệ số\n" +
		"A,H,450.000,\"1.200.000\",\"12,5\",1.5\n" +
		"B,H,450.000 đ,1 200 000,1.2E+03,\n" +
		"\n\n" +
		"C,H,-5,abc,2,x\n" +
		"\n" +
		"D,H,10,true,,\n"
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	got := []string{}
	for _, x := range rows {
		got = append(got, jsval.S(x.Val("ten"))+"|"+jsval.S(x.Val("dg"))+"|"+jsval.S(x.Val("dgnt"))+"|"+jsval.S(x.Val("kl"))+"|"+jsval.S(x.Val("hs")))
	}
	if g := strings.Join(got, ","); g != "A|450000|1200000|12.5|1.5,B|450000|1200000|1200|" {
		t.Errorf("rows: %s", g)
	}
	gl := []string{}
	for _, x := range loi {
		row := jsval.AsMap(x.Val("row"))
		gl = append(gl, jsval.S(x.Val("dong"))+" "+jsval.S(x.Val("ten"))+": "+jsval.S(x.Val("msg"))+" | dg="+jsval.S(row.Val("dg"))+" dgnt="+jsval.S(row.Val("dgnt"))+" kl="+jsval.S(row.Val("kl")))
	}
	want := "6 C: Hệ số 'x' không phải số; Giá bán lẻ '-5' không được âm; Đơn giá nhà thầu 'abc' không phải số | dg= dgnt= kl=2\n" +
		"8 D: Đơn giá nhà thầu 'true' không phải số | dg=10 dgnt= kl="
	if g := strings.Join(gl, "\n"); g != want {
		t.Errorf("loi:\n%s\nmong:\n%s", g, want)
	}
}

// xlsx có dòng trống xen giữa: dong = số dòng Excel (<row r>), không phải số thứ tự dòng có dữ liệu.
func TestCtImportXLSXRowNumbers(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	b := xlsxOf(t, []xlsxRow{
		{1, []string{"Nội dung công việc", "Hạng mục", "Loại báo giá"}},
		{2, []string{"A", "H", "Khái toán sơ bộ"}},
		{5, []string{"B", "H", "Loại lạ"}},
		{9, []string{"C", "", ""}},
	})
	r, err := parseB(t, s, b, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	gl := []string{}
	for _, x := range loi {
		gl = append(gl, jsval.S(x.Val("dong"))+" "+jsval.S(x.Val("ten")))
	}
	if len(rows) != 1 || strings.Join(gl, ",") != "5 B,9 C" {
		t.Errorf("rows=%d loi=%s", len(rows), strings.Join(gl, ","))
	}
}

// Cột "Thứ tự" tuỳ chọn: số nguyên không âm -> thuTu; giá trị khác -> loi; ô trống thì row không có khoá thuTu.
func TestCtImportThuTu(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	r, err := parseB(t, s, []byte("Nội dung công việc,Hạng mục,THỨ  TỰ\nA,H,3\nB,H,\nC,H,1.5\nD,H,-1\nE,H,abc\nF,H,07"), "csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	got := []string{}
	for _, x := range rows {
		got = append(got, jsval.S(x.Val("ten"))+"="+jsval.S(x.Val("thuTu")))
	}
	if g := strings.Join(got, ","); g != "A=3,B=,F=7" || rows[1].Has("thuTu") {
		t.Errorf("thuTu: %s", g)
	}
	msgs := []string{}
	for _, x := range loi {
		msgs = append(msgs, jsval.S(x.Val("ten"))+":"+jsval.S(x.Val("msg")))
	}
	if g := strings.Join(msgs, "|"); g != "C:Thứ tự '1.5' phải là số nguyên không âm|D:Thứ tự '-1' phải là số nguyên không âm|E:Thứ tự 'abc' phải là số nguyên không âm" {
		t.Errorf("loi: %s", g)
	}
}

func TestCtImportErrors(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	if _, err := parseB(t, s, []byte("Tên,Giá\nx,1"), "csv"); errText(err) != "Không tìm thấy dòng tiêu đề có cột 'Nội dung công việc' - hãy dùng file mẫu" {
		t.Errorf("thiếu tiêu đề: %v", err)
	}
	if _, err := s.CtImportParse(context.Background(), testActor, "", "xlsx"); errText(err) != "Chưa có nội dung file" {
		t.Errorf("file rỗng: %v", err)
	}
	// lỗi zip tiếng Anh của bộ đọc không ra giao diện; lỗi file là 400
	_, err := parseB(t, s, []byte("không phải zip"), "xlsx")
	if !strings.HasPrefix(errText(err), "Không đọc được file Excel (.xlsx)") {
		t.Errorf("file hỏng: %v", err)
	}
	if st, _ := apperr.Status(err); st != 400 {
		t.Errorf("file hỏng phải là 400: %d", st)
	}
	if _, err := parseB(t, s, []byte("Nội dung công việc\n\"chưa đóng"), "csv"); !strings.HasPrefix(errText(err), "Không đọc được file CSV") {
		t.Errorf("csv hỏng: %v", err)
	}
	s2, _ := newSvc(&fakeRepo{}, fakePerms{})
	if _, err := parseB(t, s2, mauNhapCongTac, "xlsx"); errText(err) != "Tài khoản không có quyền thêm dữ liệu" {
		t.Errorf("không quyền: %v", err)
	}
}

func TestCtImportRoute(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	var gr []rpc.GoRoute
	for _, r := range reg.GoRoutes() {
		if r.Name == "ctImportParse" {
			gr = append(gr, r)
		}
	}
	if len(gr) != 1 || gr[0].Method != "POST" || gr[0].Path != "/work-items/import/parse" || gr[0].Perm != rpc.Login {
		t.Fatalf("route chỉ bản Go: %+v", gr)
	}
	e := testEngine(s)
	body, _ := json.Marshal(map[string]string{"base64": base64.StdEncoding.EncodeToString(mauNhapCongTac), "ext": "xlsx"})
	if w := do(e, "POST", "/api/v1/work-items/import/parse", string(body), false); w.Code != 401 {
		t.Errorf("chưa đăng nhập: %d %s", w.Code, w.Body)
	}
	w := do(e, "POST", "/api/v1/work-items/import/parse", string(body), true)
	if w.Code != 200 || !strings.HasPrefix(w.Body.String(), `{"ok":true,"result":{"rows":[{"ten":"Giàn tải, máy ép cọc Pmax 90T"`) || !strings.HasSuffix(w.Body.String(), `"loi":[]}}`) {
		t.Errorf("POST import/parse: %d %s", w.Code, w.Body)
	}
	if w := do(e, "POST", "/api/v1/work-items/import/parse", `{}`, true); w.Code == 200 {
		t.Errorf("thân rỗng phải lỗi: %d %s", w.Code, w.Body)
	}
}

// Đọc file -> lưu bằng ctSave trên qspro_gotest -> ctList có đủ, đúng loại / chế độ / thứ tự; dọn sạch.
func TestCtImportSaveDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "/qspro_gotest") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	bg := context.Background()
	no := database.Opt{NoScope: true}
	us, err := db.Select(bg, "users", database.SelectOpt{Filter: database.Eq("username", "admin") + "&cong_ty_id=not.is.null", Limit: 1, NoScope: true})
	if err != nil || len(us) == 0 {
		t.Fatalf("database thử không có tài khoản admin thuộc công ty: %v", err)
	}
	const who = "zz_u8_import_test"
	a := &actor.Actor{UID: us[0].Val("id"), U: who, R: "admin", CT: us[0].Val("cong_ty_id")}
	ctx := tenant.With(bg, tenant.Ctx{UID: a.UID, Role: a.R, CongTyID: a.CT})
	like := "ten=like.ZZ_U8T_*"
	cleanup := func() {
		if _, err := db.Remove(bg, "cong_tac", like, no); err != nil {
			t.Errorf("dọn cong_tac: %v", err)
		}
		if _, err := db.Remove(bg, "cong_tac_history", database.Eq("changed_by_name", who), no); err != nil {
			t.Errorf("dọn cong_tac_history: %v", err)
		}
	}
	cleanup()
	defer cleanup()

	svc := New(Deps{DB: db, Perms: fakePerms{edit: true, duyet: true}, Auditor: &fakeAudit{}})
	csv := "Nội dung công việc,Hạng mục,Loại báo giá,Cách tính,Nhà thầu,Giá bán lẻ,Đơn giá nhà thầu,Khối lượng,Thứ tự\n" +
		"ZZ_U8T_B,ZZ_U8T_HM,Dự toán · Vật tư,Chỉ tính khối lượng,ZZ_NT,\"1.200.000\",900000,3,2\n" +
		"ZZ_U8T_A,ZZ_U8T_HM,Khái toán sơ bộ,Diện tích × hệ số,ZZ_NT,500000,,,1\n"
	r, err := svc.CtImportParse(ctx, a, base64.StdEncoding.EncodeToString([]byte(csv)), "csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	if len(rows) != 2 || len(loi) != 0 {
		t.Fatalf("parse: %s", js(t, r))
	}
	if _, err := svc.CtSave(ctx, a, []any{rows[0], rows[1]}); err != nil {
		t.Fatal(err)
	}
	list, err := svc.CtList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, x := range jsval.AsArray(list) {
		m := jsval.AsMap(x)
		if strings.HasPrefix(jsval.S(m.Val("ten")), "ZZ_U8T_") {
			got = append(got, jsval.S(m.Val("ten"))+"|"+jsval.S(m.Val("loai"))+"|"+jsval.S(m.Val("mode"))+"|"+jsval.S(m.Val("ncc"))+"|"+jsval.S(m.Val("dg"))+"|"+jsval.S(m.Val("dgnt"))+"|"+jsval.S(m.Val("kl"))+"|"+jsval.S(m.Val("thuTu")))
		}
	}
	// ctList sắp loai, thu_tu: dt_vattu đứng sau kt_sobo theo thứ tự chữ
	want := "ZZ_U8T_B|dt_vattu|area0|ZZ_NT|1200000|900000|3|2\nZZ_U8T_A|kt_sobo|area|ZZ_NT|500000|0||1"
	if strings.Join(got, "\n") != want {
		t.Errorf("ctList:\n%s\nmong:\n%s", strings.Join(got, "\n"), want)
	}
}

type xlsxRow struct {
	n     int
	cells []string
}

// xlsxOf: file xlsx tối thiểu (1 sheet, ô chuỗi inlineStr, số dòng <row r> tuỳ ý) để thử dòng trống xen giữa.
func xlsxOf(t *testing.T, rows []xlsxRow) []byte {
	t.Helper()
	var sd strings.Builder
	for _, r := range rows {
		sd.WriteString(`<row r="` + strconv.Itoa(r.n) + `">`)
		for ci, v := range r.cells {
			if v == "" {
				continue
			}
			ref := string(rune('A'+ci)) + strconv.Itoa(r.n)
			sd.WriteString(`<c r="` + ref + `" t="inlineStr"><is><t>` + v + `</t></is></c>`)
		}
		sd.WriteString(`</row>`)
	}
	files := [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Công tác" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` + sd.String() + `</sheetData></worksheet>`},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// xlsxBang: xlsx có styles (ô 1 = "0%", 2 = "#,##0", 3 = "0.0%"), vùng gộp ô và ô công thức có kết quả lưu sẵn, như file
// bảng Phần thô xuất từ Excel. cells: địa chỉ -> giá trị; giá trị "=công thức|kết quả" là công thức, số dạng "n:<số>[:<style>]".
func xlsxBang(t *testing.T, rows [][]string, merges []string) []byte {
	t.Helper()
	var sd strings.Builder
	for _, r := range rows {
		n := r[0]
		sd.WriteString(`<row r="` + n + `">`)
		for i := 1; i+1 < len(r); i += 2 {
			ref, v := r[i]+n, r[i+1]
			switch {
			case strings.HasPrefix(v, "="):
				f, kq, _ := strings.Cut(v[1:], "|")
				if kq == "" {
					sd.WriteString(`<c r="` + ref + `"><f>` + f + `</f></c>`)
				} else if x, st, ok := strings.Cut(kq, ":"); ok {
					sd.WriteString(`<c r="` + ref + `" s="` + st + `"><f>` + f + `</f><v>` + x + `</v></c>`)
				} else {
					sd.WriteString(`<c r="` + ref + `" t="str"><f>` + f + `</f><v>` + kq + `</v></c>`)
				}
			case strings.HasPrefix(v, "n:"):
				x, st, _ := strings.Cut(v[2:], ":")
				if st == "" {
					st = "0"
				}
				sd.WriteString(`<c r="` + ref + `" s="` + st + `"><v>` + x + `</v></c>`)
			default:
				sd.WriteString(`<c r="` + ref + `" t="inlineStr"><is><t>` + v + `</t></is></c>`)
			}
		}
		sd.WriteString(`</row>`)
	}
	var mg strings.Builder
	for _, m := range merges {
		mg.WriteString(`<mergeCell ref="` + m + `"/>`)
	}
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	files := [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook ` + ns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="I.Prilem" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/styles.xml", `<?xml version="1.0" encoding="UTF-8"?><styleSheet ` + ns + `><numFmts count="1"><numFmt numFmtId="164" formatCode="0.0%"/></numFmts><cellXfs count="4"><xf numFmtId="0"/><xf numFmtId="9"/><xf numFmtId="3"/><xf numFmtId="164"/></cellXfs></styleSheet>`},
		{"xl/worksheets/sheet1.xml", `<?xml version="1.0" encoding="UTF-8"?><worksheet ` + ns + `><sheetData>` + sd.String() + `</sheetData><mergeCells count="` + strconv.Itoa(len(merges)) + `">` + mg.String() + `</mergeCells></worksheet>`},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// File kiểu bảng Phần thô ở Bóc tách: tiêu đề ở dòng 2, dòng nhóm "II. Ép cọc", công tác gộp ô 3 dòng với việc con ở cột
// Thông tin chính, ô phần trăm (0.1 định dạng % = 10, "5%" = 5, 15 không định dạng = 15), công thức lấy kết quả lưu sẵn,
// Giá đại lý / Đơn giá trống thì tính từ giá cost; cột tính ra (Thành tiền, markup, Trạng thái) bị bỏ qua.
func TestCtImportBangPhanTho(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	head := []string{"2", "A", "STT", "B", "MÃ SỐ BẢN VẼ", "C", "DÒNG SẢN PHẨM ", "D", "MÃ SẢN PHẨM", "E", "TÊN SẢN PHẨM ",
		"F", "NHÀ CUNG CẤP / NHÀ THẦU", "G", "Key Product Info (Thông tin chính)", "J", "HÌNH ẢNH", "K", "ĐƠN VỊ TÍNH",
		"L", "Khối lượng", "M", "GIÁ COST NHÀ THẦU", "N", "THÀNH TIỀN (GIÁ COST)", "O", "CHIẾT KHẤU CỦA NHÀ THẦU (%)",
		"P", "GIÁ ĐẠI LÝ - (GIÁ DEZON)", "Q", "LỢI NHUẬN /GIÁ VỐN MỤC TIÊU (%)", "R", "ĐƠN GIÁ (DEZON)",
		"S", "CHIẾT KHẤU CHO KHÁCH HÀNG", "T", "LỢI NHUẬN SAU CK/ GIÁ VỐN Markup", "U", "TRẠNG THÁI", "V", "GHI CHÚ"}
	rows := [][]string{
		{"1", "A", "Bảng Phần thô - không nhập dòng này"},
		head,
		{"3", "A", "II. Ép cọc"},
		{"4", "A", "2.1", "B", "EPC", "C", "Ép cọc", "D", "Ép cọc bê tông", "E", `=C4&amp;" - "&amp;D4|Ép cọc - Ép cọc bê tông`,
			"F", "H77", "G", "1.Huy động máy", "I", "=G4|1.Huy động máy", "K", "m", "L", "n:120:2", "M", "n:200000:2",
			"N", "=M4*L4|24000000:2", "O", "n:0.1:1", "P", "=M4*(1-O4)|180000:2", "Q", "n:0.2:1", "R", "=P4*(1+Q4)|216000:2",
			"S", "n:0.05:3", "T", "=(R4-P4)/P4|0.2:1", "U", "Đang làm", "V", "Gồm vận chuyển"},
		{"5", "G", "2.Ép thử 2 tim", "I", "=G5|2.Ép thử 2 tim"},
		{"6", "G", "1.5 m cọc dẫn", "I", "=G6|1.5 m cọc dẫn"},
		{"7", "A", "2.2", "C", "Ép cọc", "D", "VT-01", "E", "Cọc thử tĩnh", "K", "tim", "L", "n:2", "M", "n:1234567:2",
			"O", "5%", "Q", "n:15"},
		{"8", "A", "III.Hoàn thiện"},
		{"9", "A", "3.1", "B", "ST01", "D", "Sơn tường", "E", `=C9&amp;" - "&amp;D9`, "M", "n:100000:2", "O", "n:1.5:1"},
		{"10", "G", "Bả 2 lớp"},
	}
	merges := []string{"G2:H2"}
	for _, c := range []string{"A", "B", "C", "D", "E", "F", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V"} {
		merges = append(merges, c+"4:"+c+"6")
	}
	r, err := parseB(t, s, xlsxBang(t, rows, merges), "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	want := []string{
		`{"ten":"Ép cọc - Ép cọc bê tông","hangMuc":"Ép cọc","maNhom":"II","loai":"kt_chitiet","mode":"item","dvt":"m","kl":120,"dt":"","hs":"","ncc":"H77","dg":216000,"dgnt":180000,"gc":"Gồm vận chuyển","thongSo":"## Thông tin chính\nHuy động máy\nÉp thử 2 tim\n1.5 m cọc dẫn","phamVi":"","hinhAnh":"","maSP":"EPC","giaNCC":200000,"ckNT":10,"mkPct":20,"ckKH":5}`,
		`{"ten":"Cọc thử tĩnh","hangMuc":"Ép cọc","maNhom":"II","loai":"kt_chitiet","mode":"item","dvt":"tim","kl":2,"dt":"","hs":"","ncc":"","dg":1349000,"dgnt":1172839,"gc":"","thongSo":"","phamVi":"","hinhAnh":"","maSP":"VT-01","giaNCC":1234567,"ckNT":5,"mkPct":15,"ckKH":""}`,
	}
	if len(got) != len(want) {
		t.Fatalf("rows: %s", js(t, got))
	}
	for i, w := range want {
		if g := js(t, got[i]); g != w {
			t.Errorf("dòng %d:\n  được %s\n  mong %s", i+1, g, w)
		}
	}
	wantLoi := `[{"dong":9,"msg":"CHIẾT KHẤU CỦA NHÀ THẦU (%) '150%' phải từ 0 đến 100%","ten":"Sơn tường","row":{"ten":"Sơn tường","hangMuc":"Hoàn thiện","maNhom":"III","loai":"kt_chitiet","mode":"item","dvt":"","kl":"","dt":"","hs":"","ncc":"","dg":"","dgnt":"","gc":"","thongSo":"## Thông tin chính\nBả 2 lớp","phamVi":"","hinhAnh":"","maSP":"ST01","giaNCC":100000,"ckNT":"","mkPct":"","ckKH":""}}]`
	if g := js(t, loi); g != wantLoi {
		t.Errorf("loi:\n  được %s\n  mong %s", g, wantLoi)
	}
}

// CSV bố cục bảng (không có ô gộp): dòng việc con để trống tên; "10%" = 10, số thường giữ nguyên; CK khách > 100 và số âm báo lỗi.
func TestCtImportBangCSV(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := "STT,Tên sản phẩm,Dòng sản phẩm,Mã sản phẩm,Thông tin chính,Đơn vị tính,Giá cost nhà thầu,Chiết khấu của nhà thầu (%),Lợi nhuận/giá vốn mục tiêu (%),Chiết khấu cho khách hàng\n" +
		"I.Chuẩn bị,,,,,,,,,\n" +
		"1.1,Khảo sát,,KS,1.Đo đạc,gói,500.000,10%,10,\n" +
		",,,,2) Chụp ảnh,,,,,\n" +
		"1.2,Dọn dẹp,Mặt bằng,,,gói,-5,,,120\n"
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	if len(got) != 1 || js(t, got[0]) != `{"ten":"Khảo sát","hangMuc":"Chuẩn bị","maNhom":"I","loai":"kt_chitiet","mode":"item","dvt":"gói","kl":"","dt":"","hs":"","ncc":"","dg":495000,"dgnt":450000,"gc":"","thongSo":"## Thông tin chính\nĐo đạc\nChụp ảnh","phamVi":"","hinhAnh":"","maSP":"KS","giaNCC":500000,"ckNT":10,"mkPct":10,"ckKH":""}` {
		t.Errorf("rows: %s", js(t, got))
	}
	if len(loi) != 1 || jsval.S(loi[0].Val("msg")) != "Giá cost nhà thầu '-5' không được âm; Chiết khấu cho khách hàng '120%' phải từ 0 đến 100%" ||
		jsval.S(jsval.AsMap(loi[0].Val("row")).Val("hangMuc")) != "Mặt bằng" {
		t.Errorf("loi: %s", js(t, loi))
	}
}

// File mẫu 16 cột thêm cột STT và cột "Mô tả" tự do: đọc y như file mẫu (không bật bố cục bảng). Mã sản phẩm không giống mã
// vẫn giữ, dòng tên trống có Mã sản phẩm bị bỏ qua, STT chữ không thành dòng nhóm, "Mô tả" không gộp vào thongSo.
func TestCtImportMauCoSTT(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	mau := "Nội dung công việc,Hạng mục,Mã sản phẩm,Khối lượng,Thông số kỹ thuật\n" +
		"A,H,dd,1,TS\n" +
		"B,H,VT 01,,\n" +
		",H,Mã-01,,\n" +
		",,,,\n" +
		"C,,KS1,2,\n"
	coSTT := "STT,Nội dung công việc,Hạng mục,Mã sản phẩm,Khối lượng,Thông số kỹ thuật,Mô tả\n" +
		"1,A,H,dd,1,TS,ghi tự do\n" +
		"2,B,H,VT 01,,,\n" +
		"3,,H,Mã-01,,,x\n" +
		"I. Phần móng,,,,,,\n" +
		"a,C,,KS1,2,,\n"
	want := `{"rows":[{"ten":"A","hangMuc":"H","maNhom":"","loai":"kt_chitiet","mode":"item","dvt":"","kl":1,"dt":"","hs":"","ncc":"","dg":"","dgnt":"","gc":"","thongSo":"TS","phamVi":"","hinhAnh":"","maSP":"dd"},` +
		`{"ten":"B","hangMuc":"H","maNhom":"","loai":"kt_chitiet","mode":"item","dvt":"","kl":"","dt":"","hs":"","ncc":"","dg":"","dgnt":"","gc":"","thongSo":"","phamVi":"","hinhAnh":"","maSP":"VT 01"}],` +
		`"loi":[{"dong":6,"msg":"Thiếu Hạng mục","ten":"C","row":{"ten":"C","hangMuc":"","maNhom":"","loai":"kt_chitiet","mode":"item","dvt":"","kl":2,"dt":"","hs":"","ncc":"","dg":"","dgnt":"","gc":"","thongSo":"","phamVi":"","hinhAnh":"","maSP":"KS1"}}]}`
	for _, f := range []struct{ ten, csv string }{{"mẫu", mau}, {"có STT, Mô tả", coSTT}} {
		r, err := parseB(t, s, []byte(f.csv), "csv")
		if err != nil {
			t.Fatal(err)
		}
		if g := js(t, r); g != want {
			t.Errorf("%s:\n  được %s\n  mong %s", f.ten, g, want)
		}
	}
	// xlsx: ô gộp không bật bố cục bảng khi chỉ có cột STT
	b := xlsxBang(t, [][]string{
		{"1", "A", "STT", "B", "Nội dung công việc", "C", "Hạng mục", "D", "Mã sản phẩm"},
		{"2", "A", "1", "B", "A", "C", "H", "D", "Mã-01"},
		{"3", "A", "2", "B", "B", "D", "x"},
	}, []string{"C2:C3"})
	r, err := parseB(t, s, b, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	if len(rows) != 2 || len(loi) != 0 || rows[0].Val("maSP") != "Mã-01" || rows[1].Val("hangMuc") != "H" || rows[1].Val("maSP") != "x" {
		t.Errorf("xlsx có STT: %s", js(t, r))
	}
}

// Bố cục bảng: ô gộp ngang chỉ tính ở ô đầu vùng, "Tên sản phẩm" gộp sang cột Dòng sản phẩm không làm Hạng mục.
func TestCtImportBangGopNgang(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	b := xlsxBang(t, [][]string{
		{"1", "A", "STT", "B", "Tên sản phẩm", "C", "Dòng sản phẩm", "D", "Đơn vị tính", "E", "Giá cost nhà thầu", "F", "Chiết khấu của nhà thầu (%)"},
		{"2", "A", "I.Chuẩn bị"},
		{"3", "A", "1", "B", "Khảo sát", "D", "gói", "E", "n:100000", "F", "n:10"},
		{"4", "A", "2", "B", "Dọn dẹp", "D", "n:500", "F", "n:5"},
	}, []string{"B3:C3", "D4:E4"})
	r, err := parseB(t, s, b, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	rows, loi := rowsOf(t, r)
	if len(rows) != 2 || len(loi) != 0 {
		t.Fatalf("%s", js(t, r))
	}
	if rows[0].Val("hangMuc") != "Chuẩn bị" || rows[0].Val("dgnt") != 90000.0 {
		t.Errorf("gộp B3:C3: %s", js(t, rows[0]))
	}
	// D4 (số) gộp sang E4 (Giá cost): giá cost trống, không tính Giá đại lý từ 500
	if rows[1].Val("dvt") != "500" || rows[1].Val("giaNCC") != "" || rows[1].Val("dgnt") != "" {
		t.Errorf("gộp D4:E4: %s", js(t, rows[1]))
	}
}

// Việc con: "2) 10 cái" bỏ "2) "; "3. 5 m" bỏ "3. "; "1.Huy động" bỏ "1."; "1.5 m" giữ nguyên.
func TestCtViecSoThuTu(t *testing.T) {
	got := ctViec("1.Huy động\n2) 10 cái\n3. 5 m\n1.5 m cọc\n4)5 tim\n12.5% hao hụt\n")
	want := []string{"Huy động", "10 cái", "5 m", "1.5 m cọc", "5 tim", "12.5% hao hụt"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("được %q\nmong %q", got, want)
	}
}

// Câu lỗi phần trăm ngoài khoảng của cột giá mới viết số kiểu Việt Nam: "150,5%".
func TestCtImportPctLoiDauPhay(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := "Tên sản phẩm,Hạng mục,Chiết khấu của nhà thầu (%),Chiết khấu cho khách hàng\nA,H,\"150,5%\",100.25\n"
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	_, loi := rowsOf(t, r)
	if len(loi) != 1 || loi[0].Val("msg") != "Chiết khấu của nhà thầu (%) '150,5%' phải từ 0 đến 100%; Chiết khấu cho khách hàng '100,25%' phải từ 0 đến 100%" {
		t.Errorf("loi: %s", js(t, loi))
	}
}

// Đầu vào giá ngoài khoảng (CHECK của migration 0077): máy chủ trả 400 câu tiếng Việt, không gọi xuống database.
func TestCtGiaPTNgoaiKhoang(t *testing.T) {
	ghi := 0
	repo := &fakeRepo{
		get: func(any) (*omap.Map, error) { return omap.Of("id", "c1", "ten", "Xây"), nil },
		insert: func(rows []*omap.Map) ([]*omap.Map, error) {
			ghi++
			return rows, nil
		},
		update: func(_ any, p *omap.Map) ([]*omap.Map, error) {
			ghi++
			return []*omap.Map{p}, nil
		},
		insHist: func([]*omap.Map) error { return nil },
	}
	s, _ := newSvc(repo, fakePerms{edit: true})
	cases := []struct {
		k    string
		v    any
		want string
	}{
		{"ckNT", 150.0, "CK nhà thầu phải từ 0 đến 100%"},
		{"ckNT", "-1", "CK nhà thầu phải từ 0 đến 100%"},
		{"ckKH", "150", "CK khách hàng phải từ 0 đến 100%"},
		{"giaNCC", -1.0, "Giá cost nhà thầu không được âm"},
		{"mkPct", "-1", "Lợi nhuận mục tiêu không được âm"},
	}
	for _, c := range cases {
		_, e1 := s.CtSave(context.Background(), testActor, omap.Of("ten", "A", "hangMuc", "H", c.k, c.v))
		_, e2 := s.CtUpdate(context.Background(), testActor, "c1", omap.Of(c.k, c.v))
		for _, err := range []error{e1, e2} {
			if st, _ := apperr.Status(err); errText(err) != c.want || st != 400 {
				t.Errorf("%s=%v: %v (%d)", c.k, c.v, err, st)
			}
		}
	}
	if ghi != 0 {
		t.Errorf("đã ghi %d lần", ghi)
	}
	for _, p := range []*omap.Map{omap.Of("ckNT", 100.0, "ckKH", 0.0, "giaNCC", 0.0, "mkPct", 250.0), omap.Of("ckNT", "", "giaNCC", nil)} {
		if _, err := ctToRow(p); err != nil {
			t.Errorf("biên hợp lệ %s: %v", js(t, p), err)
		}
	}
}

// Đơn giá = MROUND(Giá đại lý × (1 + LN%), 1000) như Excel: 100000 × 1,255 = 125500 -> 126000 (số thực 125499,999... không
// được làm tròn xuống 125000).
func TestCtImportMround(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := "Tên sản phẩm,Hạng mục,Giá đại lý,Lợi nhuận/giá vốn mục tiêu (%)\nA,H,100000,\"25,5\"\nB,H,100000,\"25,4\"\n"
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	if len(got) != 2 || len(loi) != 0 || got[0].Val("dg") != 126000.0 || got[1].Val("dg") != 125000.0 {
		t.Errorf("%s / %s", js(t, got), js(t, loi))
	}
}

// File bảng có cột "Dòng sản phẩm" mà không có "Mã số bản vẽ" (như file tự xuất): Mã sản phẩm giữ nguyên, không lọc theo
// dáng mã. File có "Mã số bản vẽ" (kiểu I.Prilem, TestCtImportBangPhanTho) vẫn lọc.
func TestCtImportMaKhongMaBV(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := "STT,Tên sản phẩm,Dòng sản phẩm,Mã sản phẩm\n1,A,H,ksht\n2,B,H,Cọc-01\n"
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	if len(got) != 2 || len(loi) != 0 || got[0].Val("maSP") != "ksht" || got[1].Val("maSP") != "Cọc-01" {
		t.Errorf("%s / %s", js(t, got), js(t, loi))
	}
	csv = "STT,Mã số bản vẽ,Tên sản phẩm,Dòng sản phẩm,Mã sản phẩm\n1,BV-01,A,H,ksht\n2,,B,H,Cọc-01\n"
	if r, err = parseB(t, s, []byte(csv), "csv"); err != nil {
		t.Fatal(err)
	}
	if got, _ = rowsOf(t, r); len(got) != 2 || got[0].Val("maSP") != "BV-01" || got[1].Val("maSP") != "" {
		t.Errorf("có Mã số bản vẽ: %s", js(t, got))
	}
}

// Cột "Thông số kỹ thuật" có giá trị thì dùng nguyên văn, bỏ qua cột "Mô tả"; ô trống thì vẫn lấy việc ở "Mô tả".
func TestCtImportThongSoBoMoTa(t *testing.T) {
	s, _ := newSvc(&fakeRepo{}, fakePerms{edit: true})
	csv := "Tên sản phẩm,Dòng sản phẩm,Mô tả,Thông số kỹ thuật\n" +
		"A,H,\"1. x\n2. y\",\"## Vật liệu\nx\n## Thi công\ny\"\n" +
		"B,H,1. z,\n"
	r, err := parseB(t, s, []byte(csv), "csv")
	if err != nil {
		t.Fatal(err)
	}
	got, loi := rowsOf(t, r)
	if len(got) != 2 || len(loi) != 0 || got[0].Val("thongSo") != "## Vật liệu\nx\n## Thi công\ny" || got[1].Val("thongSo") != "## Thông tin chính\nz" {
		t.Errorf("%s / %s", js(t, got), js(t, loi))
	}
}
