package quotations

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
)

// itemAccess: được mọi thao tác ở tab, bỏ các mục denied của tab export và các nhóm số nhạy cảm secure.
type itemAccess struct{ denied, secure string } // cách nhau bằng dấu phẩy

func (itemAccess) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return true, nil
}
func (itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (f itemAccess) ItemDenied(_ context.Context, _ *actor.Actor, module, tab, item, _ string) bool {
	return module == "qs" && tab == "export" && strings.Contains(","+f.denied+",", ","+item+",")
}
func (f itemAccess) SecureHidden(_ context.Context, _ *actor.Actor, module, secure string) bool {
	return module == "qs" && strings.Contains(","+f.secure+",", ","+secure+",")
}

// exportAs: xuất qua rpc như tài khoản có quyền acc; trả file + toàn bộ chữ của các sheet.
func exportAs(t *testing.T, acc *itemAccess, cols, phanTho, opts any) (*excelize.File, string) {
	t.Helper()
	cs := loadCases(t)
	st := newStubs(cs)
	svc := newTestService(st, nil, &fakeRepo{})
	if acc != nil {
		svc.access = *acc
	}
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	res, err := reg.Call(context.Background(), "exportBaoGia", &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"},
		"ZZ_quotations_P1", cols, "xlsx", nil, phanTho, nil, nil, "ZZ Công ty", opts)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := base64.StdEncoding.DecodeString(res.(*ExportFile).Base64)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	var all []string
	for _, n := range f.GetSheetList() {
		all = append(all, n)
		all = append(all, sheetText(t, f, n)...)
	}
	return f, strings.Join(all, "\n")
}

// headRow: dòng tiêu đề cột của sheet chi tiết (dòng 5: 3 dòng đầu + 1 dòng trống).
func headRow(t *testing.T, f *excelize.File, sheet string) []string {
	t.Helper()
	rows, err := f.GetRows(sheet)
	if err != nil || len(rows) < 5 {
		t.Fatalf("sheet %s: %v", sheet, err)
	}
	return rows[4]
}

func TestExportAnMuc(t *testing.T) {
	const hm = "3.2.6.1"
	pt := `[{"ten":"Phần móng","tt":1500000,"items":[{"n":"Đào đất","dvt":"m3","kl":12.5,"dgnt":100123,"ttnt":1251234,"dg":120000,"tt":1500000}]}]`

	_, goc := exportAs(t, nil, nil, mustDecode(t, pt), nil)
	if _, x := exportAs(t, &itemAccess{}, nil, mustDecode(t, pt), nil); x != goc {
		t.Error("không bị bỏ mục nào: file phải y như cũ")
	}
	for _, x := range []string{"GIÁ ĐẠI LÝ", "NHÀ THẦU", "NHÀ CUNG CẤP"} {
		if !strings.Contains(goc, x) {
			t.Errorf("file đủ thiếu %s", x)
		}
	}

	// không gửi cols = mọi cột: nhóm von / pt bị ẩn thì không còn cột vốn, chiết khấu, lợi nhuận, giá nhà thầu
	f, x := exportAs(t, &itemAccess{secure: "von,pt"}, nil, mustDecode(t, pt), nil)
	for _, k := range []string{"GIÁ ĐẠI LÝ", "CHIẾT KHẤU CỦA ĐẠI LÝ", "LỢI NHUẬN/", "LỢI NHUẬN (VND)", "NHÀ THẦU", "100123", "100,123", "1,251,234"} {
		if strings.Contains(x, k) {
			t.Errorf("ẩn von + pt còn %q", k)
		}
	}
	if h := strings.Join(headRow(t, f, hm), "|"); !strings.Contains(h, "GIÁ BÁN LẺ") || !strings.Contains(h, "THÀNH TIỀN") {
		t.Errorf("ẩn von mất cột khác: %s", h)
	}

	// khoá thô của dòng, cột riêng từng hạng mục, khoá dạng mảng
	raw := `[{"key":"stt"},{"key":"ten"},{"key":"donGiaVon","label":"V"},{"key":"thanhTienVon","label":"TV"},{"key":["chietKhau"],"label":"CK"},{"key":"giamGiaNcc","label":"GG"},{"key":"extra","label":"EX"},{"key":"lnPct","label":"LN"},{"key":"thanhTien","label":"TT"}]`
	for _, c := range []struct{ name, cols, opts string }{
		{"cols", raw, `null`},
		{"colsHm", `[{"key":"ten"}]`, `{"colsHm":{"` + hm + `":` + raw + `}}`},
	} {
		f, _ := exportAs(t, &itemAccess{secure: "von,giaNCC"}, mustDecode(t, c.cols), nil, mustDecode(t, c.opts))
		if h := strings.Join(headRow(t, f, hm), "|"); h != "STT|TÊN SẢN PHẨM|TT" {
			t.Errorf("%s: cột còn lại %s", c.name, h)
		}
	}

	// bỏ từng mục ở tab export (không phải nhóm nhạy cảm)
	f, _ = exportAs(t, &itemAccess{denied: "donGia,donGiaCK,ncc"}, mustDecode(t, `[{"key":"ten"},{"key":"donGia"},{"key":"donGiaBan"},{"key":"donGiaCK"},{"key":"ncc"},{"key":"dvt"}]`), nil, nil)
	if h := strings.Join(headRow(t, f, hm), "|"); h != "TÊN SẢN PHẨM|ĐVT" {
		t.Errorf("bỏ đơn giá + ncc: %s", h)
	}
	if txt := strings.Join(sheetText(t, f, "3.2 Phần hoàn thiện"), "\n"); strings.Contains(txt, "NHÀ CUNG CẤP") || strings.Contains(txt, "Ades") {
		t.Error("bỏ ncc: sheet 3.2 còn cột nhà cung cấp")
	}
	f, _ = exportAs(t, &itemAccess{denied: "thuongHieu"}, nil, nil, nil)
	if txt := strings.Join(sheetText(t, f, "3.2 Phần hoàn thiện"), "\n"); !strings.Contains(txt, "Ades Lighting") || strings.Contains(txt, "Ades — ") {
		t.Error("bỏ thương hiệu: sheet 3.2 chỉ còn nhà cung cấp")
	}

	// mục "Cột nội bộ" bị bỏ: như tắt công tắc xuất cột nội bộ
	f, x = exportAs(t, &itemAccess{denied: "noibo"}, nil, mustDecode(t, pt), nil)
	if strings.Contains(x, "GIÁ BÁN LẺ") || strings.Contains(x, "LỢI NHUẬN DỰ KIẾN") || strings.Contains(x, "NHÀ THẦU") {
		t.Error("bỏ noibo: còn cột nội bộ")
	}

	// bỏ Thành tiền: không còn số ở các dòng cộng; bỏ hết cột thì còn STT + tên
	f, _ = exportAs(t, &itemAccess{denied: "thanhTien,dvt"}, mustDecode(t, `[{"key":"ten"},{"key":"dvt"},{"key":"soLuong"},{"key":"thanhTien"}]`), nil, mustDecode(t, `{"vatHm":{"`+hm+`":8}}`))
	rows, _ := f.GetRows(hm)
	if h := strings.Join(rows[4], "|"); h != "TÊN SẢN PHẨM|SỐ LƯỢNG" {
		t.Errorf("bỏ thành tiền: %s", h)
	}
	if last := strings.Join(rows[len(rows)-1], "|"); strings.Contains(last, "THÀNH TIỀN") || strings.ContainsAny(strings.TrimPrefix(last, "TỔNG "+hm), "0123456789") {
		t.Errorf("bỏ thành tiền còn dòng cộng: %s", last)
	}
	if tang := strings.Join(rows[5], "|"); tang != "I|Tầng 1" {
		t.Errorf("bỏ thành tiền, dòng tầng: %s", tang)
	}
	f, _ = exportAs(t, &itemAccess{denied: "dvt"}, mustDecode(t, `[{"key":"dvt"}]`), nil, nil)
	if h := strings.Join(headRow(t, f, hm), "|"); h != "STT|TÊN SẢN PHẨM" {
		t.Errorf("bỏ hết cột: %s", h)
	}
}
