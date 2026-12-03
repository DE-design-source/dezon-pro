package quotations

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo hạng mục ở tab Xuất báo giá: dòng / mục tờ bìa của hạng mục bị ẩn không có trong file và tờ bìa; cột bị bỏ theo hạng mục.

// catRulesFake: hạng mục hide (mặc định 3.2.5) và con bị ẩn; ở 3.2.6.1 bỏ xem cột Đơn vị tính và các cột trong deny.
type catRulesFake struct{ hide, deny string }

func (catRulesFake) Can(string, string) bool { return true }
func (r catRulesFake) Hidden(_, code string) bool {
	h := r.hide
	if h == "" {
		h = "3.2.5"
	}
	return strings.HasPrefix(code, h)
}
func (r catRulesFake) Denied(tab, code, item, _ string) bool {
	return r.Hidden(tab, code) || (code == "3.2.6.1" && (item == "dvt" || strings.Contains(" "+r.deny+" ", " "+item+" ")))
}

type catAccess struct {
	itemAccess
	err        error
	hide, deny string
}

func (c catAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	if c.err != nil {
		return nil, c.err
	}
	return catRulesFake{hide: c.hide, deny: c.deny}, nil
}

func catActor() *actor.Actor { return &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"} }

func TestCatExport(t *testing.T) {
	cs := loadCases(t)
	st := newStubs(cs)
	svc := newTestService(st, nil, &fakeRepo{})
	svc.access = catAccess{}
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	res, err := reg.Call(context.Background(), "exportBaoGia", catActor(), "ZZ_quotations_P1", nil, "xlsx", nil, nil, nil, nil, "ZZ", nil)
	if err != nil {
		t.Fatal(err)
	}
	buf, _ := base64.StdEncoding.DecodeString(res.(*ExportFile).Base64)
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var all []string
	for _, n := range f.GetSheetList() {
		if strings.HasPrefix(n, "3.2.5") {
			t.Errorf("còn sheet hạng mục ẩn %s", n)
		}
		all = append(all, n)
		all = append(all, sheetText(t, f, n)...)
	}
	x := strings.Join(all, "\n")
	for _, k := range []string{"Bồn cầu", "Lavabo", "Sen tắm", "TOTO", "Kohler", "Bravat"} {
		if strings.Contains(x, k) {
			t.Errorf("file còn %q của hạng mục ẩn", k)
		}
	}
	if !strings.Contains(x, "Đèn LED âm trần") {
		t.Error("mất dòng của hạng mục thấy được")
	}
	if h := strings.Join(headRow(t, f, "3.2.6.1"), "|"); strings.Contains(h, "ĐVT") || !strings.Contains(h, "SỐ LƯỢNG") {
		t.Errorf("cột của 3.2.6.1: %s", h)
	}

	// lỗi đọc quyền: báo lỗi, không xuất
	svc.access = catAccess{err: errors.New("đọc quyền lỗi")}
	if _, err := reg.Call(context.Background(), "exportBaoGia", catActor(), "ZZ_quotations_P1", nil, "xlsx"); err == nil || err.Error() != "đọc quyền lỗi" {
		t.Error("lỗi đọc quyền phải báo lỗi")
	}
}

func catJSON(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func coverStts(rows []any) string {
	var s []string
	for _, r := range rows {
		s = append(s, coverStt(r))
	}
	return strings.Join(s, ",")
}

func TestCatCover(t *testing.T) {
	ctx, a := context.Background(), catActor()
	cs := loadCases(t)
	st := newStubs(cs)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	repo := &fakeRepo{}
	svc := newTestService(st, nil, repo)
	svc.access = catAccess{}

	full, err := svc.GetCoverOrInit(ctx, "DA")
	if err != nil {
		t.Fatal(err)
	}
	seen, err := svc.GetCoverOrInitFor(ctx, a, "DA")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(","+coverStts(seen)+",", ",3.2.5,") || len(seen) != len(full)-1 {
		t.Fatalf("tờ bìa thấy được: %s", coverStts(seen))
	}

	// ghi: mục ẩn client gửi lên bị bỏ, mục ẩn giữ theo bản đang lưu (chưa lưu = mẫu), xếp đúng thứ tự cây
	in := append([]any{}, seen...)
	in = append(in, omap.Of("stt", "3.2.5", "hangMuc", "HACK", "moTa", "", "chiPhi", 1.0))
	out, err := svc.SaveCoverFor(ctx, a, "DA", in)
	if err != nil {
		t.Fatal(err)
	}
	if coverStts(out) != coverStts(seen) {
		t.Errorf("kết quả ghi còn mục ẩn: %s", coverStts(out))
	}
	stored, _ := svc.GetCover(ctx, "DA")
	if coverStts(stored) != coverStts(full) {
		t.Fatalf("bản lưu: %s", coverStts(stored))
	}
	for i, r := range stored {
		if coverStt(r) == "3.2.5" && catJSON(t, r) != catJSON(t, full[i]) {
			t.Errorf("mục ẩn bị đổi: %s / %s", catJSON(t, r), catJSON(t, full[i]))
		}
	}

	// không giới hạn hạng mục: y như hàm lõi
	svc.access = itemAccess{}
	if r, err := svc.GetCoverOrInitFor(ctx, a, "DA"); err != nil || coverStts(r) != coverStts(full) {
		t.Errorf("không giới hạn: %s %v", coverStts(r), err)
	}
}

func hasSheet(f *excelize.File, name string) bool {
	for _, n := range f.GetSheetList() {
		if n == name {
			return true
		}
	}
	return false
}

// coverOf: chi phí mục stt trong rows (-1 = không có).
func coverOf(rows []any, stt string) float64 {
	for _, r := range rows {
		if coverStt(r) == stt {
			return jsval.ToNumber(prop(r, "chiPhi"))
		}
	}
	return -1
}

// Mục lá (3.2.6) gồm dòng của hạng mục con bị ẩn (3.2.6.1): tờ bìa trả ra / file xuất trừ phần đó; ghi lại giữ số đang lưu.
func TestCatCoverCost(t *testing.T) {
	ctx, a := context.Background(), catActor()
	cs := loadCases(t)
	st := newStubs(cs)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	repo := &fakeRepo{}
	svc := newTestService(st, nil, repo)
	const ma = "ZZ_quotations_P1"
	full, err := svc.GetCoverOrInit(ctx, ma)
	if err != nil {
		t.Fatal(err)
	}
	rows := []any{}
	for _, r := range full {
		m := jsval.AsMap(r).Clone()
		if coverStt(m) == "3.2.6" {
			m.Set("chiPhi", 3000000.0) // số sửa tay, gồm 2.645.165,5 của 3.2.6.1
		}
		rows = append(rows, m)
	}
	if _, err := svc.SaveCover(ctx, ma, rows); err != nil {
		t.Fatal(err)
	}
	svc.access = catAccess{hide: "3.2.6.1"}
	seen, err := svc.GetCoverOrInitFor(ctx, a, ma)
	if err != nil {
		t.Fatal(err)
	}
	if v := coverOf(seen, "3.2.6"); v != 354835 {
		t.Errorf("3.2.6 thấy được = %v, muốn 354835", v)
	}
	if v := coverOf(seen, "3.2.7"); v != coverOf(full, "3.2.7") {
		t.Errorf("mục không vướng bị đổi: %v", v)
	}
	// ghi lại (kể cả gửi số khác): chi phí mục vướng giữ theo bản đang lưu
	in := []any{}
	for _, r := range seen {
		m := jsval.AsMap(r).Clone()
		if coverStt(m) == "3.2.6" {
			m.Set("chiPhi", 5.0)
		}
		in = append(in, m)
	}
	out, err := svc.SaveCoverFor(ctx, a, ma, in)
	if err != nil {
		t.Fatal(err)
	}
	if v := coverOf(out, "3.2.6"); v != 354835 {
		t.Errorf("kết quả ghi 3.2.6 = %v", v)
	}
	stored, _ := svc.GetCover(ctx, ma)
	if v := coverOf(stored, "3.2.6"); v != 3000000 {
		t.Errorf("bản lưu 3.2.6 = %v, muốn 3000000", v)
	}

	// file: tờ bìa + sheet 3.2 không có số gồm hạng mục ẩn
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	res, err := reg.Call(ctx, "exportBaoGia", a, ma, nil, "xlsx", nil, nil, nil, nil, "ZZ", nil)
	if err != nil {
		t.Fatal(err)
	}
	buf, _ := base64.StdEncoding.DecodeString(res.(*ExportFile).Base64)
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, n := range []string{"Tờ bìa", "3.2 Phần hoàn thiện"} {
		x := strings.Join(sheetText(t, f, n), "\n")
		if strings.Contains(x, "3,000,000") || strings.Contains(x, "3000000") || !(strings.Contains(x, "354,835") || strings.Contains(x, "354835")) {
			t.Errorf("sheet %s: %s", n, x)
		}
	}
}

// Sheet hạng mục bỏ cột Thành tiền theo hạng mục thì không in dòng tổng; sheet 3.2 bỏ thương hiệu / NCC bị bỏ xem theo hạng mục;
// 3.1 bị ẩn thì không có sheet Phần thô.
func TestCatExportCols(t *testing.T) {
	cs := loadCases(t)
	st := newStubs(cs)
	svc := newTestService(st, nil, &fakeRepo{})
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	pt := mustDecode(t, `[{"ten":"Phần móng","tt":1500000,"items":[{"n":"Đào đất","dvt":"m3","kl":12.5,"dg":120000,"tt":1500000}]}]`)
	open := func(acc contracts.AccessChecker) *excelize.File {
		t.Helper()
		svc.access = acc
		res, err := reg.Call(context.Background(), "exportBaoGia", catActor(), "ZZ_quotations_P1", nil, "xlsx", nil, pt, nil, nil, "ZZ", nil)
		if err != nil {
			t.Fatal(err)
		}
		buf, _ := base64.StdEncoding.DecodeString(res.(*ExportFile).Base64)
		f, err := excelize.OpenReader(bytes.NewReader(buf))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	has := func(f *excelize.File, sheet, s string) bool {
		return strings.Contains(strings.Join(sheetText(t, f, sheet), "\n"), s)
	}

	// số ô có chữ / số ở dòng TỔNG của sheet 3.2.6.1 (chỉ nhãn = 1)
	totalCells := func(f *excelize.File) int {
		rows, err := f.GetRows("3.2.6.1")
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			n, lbl := 0, false
			for _, v := range row {
				if v != "" {
					n++
				}
				lbl = lbl || v == "TỔNG 3.2.6.1"
			}
			if lbl {
				return n
			}
		}
		return 0
	}

	f := open(catAccess{})
	if totalCells(f) < 2 || !has(f, "3.2 Phần hoàn thiện", "Ades") || !hasSheet(f, "3.1 Phần thô") {
		t.Fatal("bản đủ: thiếu dòng tổng / thương hiệu / sheet Phần thô")
	}
	f = open(catAccess{deny: "thanhTien thuongHieu ncc"})
	if totalCells(f) != 1 || has(f, "3.2.6.1", "THÀNH TIỀN") {
		t.Errorf("bỏ xem Thành tiền ở 3.2.6.1: còn dòng tổng: %v", sheetText(t, f, "3.2.6.1"))
	}
	if x := strings.Join(sheetText(t, f, "3.2 Phần hoàn thiện"), "\n"); strings.Contains(x, "Ades") || strings.Contains(x, "Etron") {
		t.Errorf("sheet 3.2 còn thương hiệu / NCC bị bỏ xem: %s", x)
	}
	if f = open(catAccess{hide: "3.1"}); hasSheet(f, "3.1 Phần thô") {
		t.Error("3.1 bị ẩn: còn sheet Phần thô")
	}
}
