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

// Quyền theo người tạo: dòng lấy từ sản phẩm do "b" tạo bị ẩn giá với người xem -> ô giá của dòng trống, dòng cộng không cộng dòng đó.

// ownerRulesFake: người xem bị bỏ xem Giá bán lẻ trên sản phẩm do "b" tạo.
type ownerRulesFake struct{}

func (ownerRulesFake) Denied(tab, owner, item, _ string) bool {
	return tab == "sanpham" && owner == "b" && item == "gia_ban_le"
}
func (ownerRulesFake) Has(owner string) bool { return owner == "b" }

type ownerAccess struct {
	itemAccess
	none bool
	err  error
}

func (o ownerAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if o.err != nil || o.none {
		return nil, o.err
	}
	return ownerRulesFake{}, nil
}

// visStubs: bộ đọc dòng có VisibleLines như takeoff: dòng mã D-01 (sản phẩm do "b" tạo) có "_an", có thể bỏ thêm dòng mã drop.
type visStubs struct {
	*stubs
	drop string
}

func (v visStubs) VisibleLines(_ context.Context, _ *actor.Actor, lines []any) ([]any, error) {
	out := []any{}
	for _, x := range lines {
		l := x.(*omap.Map)
		ma := l.Val("maSP")
		if v.drop != "" && ma == v.drop {
			continue
		}
		if ma == "D-01" {
			l = l.Clone().Set("donGiaVon", 0.0).Set("_an", []any{"donGiaVon"})
		}
		out = append(out, l)
	}
	return out, nil
}

const ownerCols = `[{"key":"stt"},{"key":"ten"},{"key":"maSP"},{"key":"giaNCC"},{"key":"chietKhau"},{"key":"giaDaiLy"},{"key":"donGia"},` +
	`{"key":"donGiaBan"},{"key":"donGiaCK"},{"key":"markup"},{"key":"margin"},{"key":"lnVnd"},{"key":["donGiaVon"],"label":"V"},` +
	`{"key":"thanhTienVon"},{"key":"lnPct"},{"key":"thanhTien"}]`

// exportOwner: xuất qua rpc với Access acc, bộ đọc dòng lines(st); trả chữ của sheet 3.2.6.1.
func exportOwner(t *testing.T, acc contracts.AccessChecker, lines func(st *stubs) contracts.LineReader) (string, error) {
	t.Helper()
	cs := loadCases(t)
	st := newStubs(cs)
	svc := newTestService(st, nil, &fakeRepo{})
	svc.access = acc
	if lines != nil {
		svc.lines = lines(st)
	}
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	src := jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.lines = make([]any, len(src))
	for i, l := range src {
		st.lines[i] = l.(*omap.Map).Clone().Set("lineId", jsval.ToString(float64(i+1)))
	}
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	res, err := reg.Call(context.Background(), "exportBaoGia", &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"},
		"ZZ_quotations_P1", mustDecode(t, ownerCols), "xlsx", nil, nil, nil, nil, "ZZ Công ty", nil)
	if err != nil {
		return "", err
	}
	buf, _ := base64.StdEncoding.DecodeString(res.(*ExportFile).Base64)
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return strings.Join(sheetText(t, f, "3.2.6.1"), "\n"), nil
}

func TestOwnerExport(t *testing.T) {
	vis := func(drop string) func(st *stubs) contracts.LineReader {
		return func(st *stubs) contracts.LineReader { return visStubs{st, drop} }
	}
	goc, err := exportOwner(t, ownerAccess{none: true}, vis(""))
	if err != nil {
		t.Fatal(err)
	}
	// D-01: giá bán lẻ 200000, đơn giá 168000, NET 159600, lợi nhuận 196000, thành tiền 1596000, vốn 1400000; Tầng 1 = 2325166,
	// tổng 3.2.6.1 = 2645166
	an := []string{"200,000", "=200000", "168,000", "159,600", "196,000", "1,596,000", "1400000", "2,325,166", "2,645,166"}
	for _, k := range append(an, "333,333") {
		if !strings.Contains(goc, k) {
			t.Fatalf("không có luật: file phải có %q\n%s", k, goc)
		}
	}

	x, err := exportOwner(t, ownerAccess{}, vis(""))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range an {
		if strings.Contains(x, k) {
			t.Errorf("dòng bị ẩn theo người tạo còn %q", k)
		}
	}
	for _, k := range []string{"Đèn LED âm trần", "D-01", "333,333", "291,666", "1,049,166"} {
		if !strings.Contains(x, k) {
			t.Errorf("mất %q (dòng vẫn có, dòng khác giữ giá, tổng không cộng dòng ẩn)\n%s", k, x)
		}
	}

	// dòng không còn trong kết quả VisibleLines (khớp theo lineId) và bộ đọc không cắt được: đóng
	if x, err = exportOwner(t, ownerAccess{}, vis("D-02")); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(x, "333,333") || strings.Contains(x, "200,000") || !strings.Contains(x, "Đèn rọi ray") {
		t.Error("dòng không khớp được phải bị ẩn giá")
	}
	if x, err = exportOwner(t, ownerAccess{}, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(x, "333,333") || strings.Contains(x, "200,000") {
		t.Error("bộ đọc dòng không có VisibleLines: mọi dòng bị ẩn giá")
	}

	// lỗi đọc quyền: báo lỗi, không xuất
	if _, err := exportOwner(t, ownerAccess{err: errors.New("đọc quyền lỗi")}, vis("")); err == nil || err.Error() != "đọc quyền lỗi" {
		t.Errorf("lỗi đọc quyền phải báo lỗi: %v", err)
	}
}

// Tờ bìa (GET cover / cover/template, rpc getCoverOrInit / buildCoverFromTemplate, saveCover, sheet Tờ bìa + 3.2 của file xuất):
// mục lá 3.2.6 có dòng D-01 bị ẩn giá theo người tạo -> chi phí trừ thành tiền 1.596.000 của dòng đó; ghi giữ chi phí đang lưu.
func TestOwnerCover(t *testing.T) {
	ctx, a := context.Background(), &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	cs := loadCases(t)
	st := newStubs(cs)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	repo := &fakeRepo{}
	svc := newTestService(st, nil, repo)
	svc.lines = visStubs{st, ""}
	const ma = "ZZ_quotations_P1"
	full, err := svc.GetCoverOrInit(ctx, ma)
	if err != nil {
		t.Fatal(err)
	}
	goc := coverOf(full, "3.2.6")
	muon := jsval.Round(goc - 1596000)

	// chưa lưu tờ bìa: dựng từ mẫu không cộng dòng bị ẩn
	svc.access = ownerAccess{}
	for name, f := range map[string]func(context.Context, *actor.Actor, any) ([]any, error){
		"GetCoverOrInitFor": svc.GetCoverOrInitFor, "BuildCoverFromTemplateFor": svc.BuildCoverFromTemplateFor,
	} {
		seen, err := f(ctx, a, ma)
		if err != nil {
			t.Fatal(err)
		}
		if v := coverOf(seen, "3.2.6"); v != muon {
			t.Errorf("%s: 3.2.6 = %v, muốn %v", name, v, muon)
		}
		if v := coverOf(seen, "3.2.7"); v != coverOf(full, "3.2.7") || coverStts(seen) != coverStts(full) {
			t.Errorf("%s: mục không vướng bị đổi: %v", name, v)
		}
	}

	// không có luật: y như hàm lõi
	svc.access = ownerAccess{none: true}
	if r, err := svc.GetCoverOrInitFor(ctx, a, ma); err != nil || coverOf(r, "3.2.6") != goc {
		t.Errorf("không có luật: %v %v", coverOf(r, "3.2.6"), err)
	}

	// đã lưu, 3.2.6 sửa tay 3.000.000 (bộ đọc dự án không có dữ liệu rời: mọi mục coi như sửa tay): mục có dòng bị ẩn -> 0 kèm "_an";
	// ghi lại (kể cả gửi số khác) giữ số đang lưu, mục khác ghi bình thường
	rows := []any{}
	for _, r := range full {
		m := jsval.AsMap(r).Clone()
		if coverStt(m) == "3.2.6" {
			m.Set("chiPhi", 3000000.0)
		}
		rows = append(rows, m)
	}
	if _, err := svc.SaveCover(ctx, ma, rows); err != nil {
		t.Fatal(err)
	}
	svc.access = ownerAccess{}
	seen, err := svc.GetCoverOrInitFor(ctx, a, ma)
	if err != nil {
		t.Fatal(err)
	}
	if v := coverOf(seen, "3.2.6"); v != 0 || !coverAn(seen, "3.2.6") {
		t.Fatalf("3.2.6 thấy được = %v, muốn 0 kèm _an", v)
	}
	in := []any{}
	for _, r := range seen {
		m := jsval.AsMap(r).Clone()
		switch coverStt(m) {
		case "3.2.6":
			m.Set("chiPhi", 5.0)
		case "3.2.7":
			m.Set("chiPhi", 7.0)
		}
		in = append(in, m)
	}
	out, err := svc.SaveCoverFor(ctx, a, ma, in)
	if err != nil {
		t.Fatal(err)
	}
	if v := coverOf(out, "3.2.6"); v != 0 {
		t.Errorf("kết quả ghi 3.2.6 = %v", v)
	}
	if coverOf(in, "3.2.6") != 5 {
		t.Error("không được sửa mảng client gửi")
	}
	stored, _ := svc.GetCover(ctx, ma)
	if v := coverOf(stored, "3.2.6"); v != 3000000 {
		t.Errorf("bản lưu 3.2.6 = %v, muốn 3000000", v)
	}
	if v := coverOf(stored, "3.2.7"); v != 7 {
		t.Errorf("bản lưu 3.2.7 = %v, muốn 7", v)
	}

	// file: Tờ bìa + 3.2 không có số gồm thành tiền của dòng bị ẩn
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
		if strings.Contains(x, "3,000,000") || strings.Contains(x, "3000000") || strings.Contains(x, "1,404,000") || strings.Contains(x, "1404000") {
			t.Errorf("sheet %s: %s", n, x)
		}
	}

	// bộ đọc dòng không có VisibleLines: mọi dòng coi như bị ẩn (đóng): 3.2.6 về 0
	svc.lines = st
	if r, err := svc.GetCoverOrInitFor(ctx, a, ma); err != nil || coverOf(r, "3.2.6") != 0 {
		t.Errorf("thiếu VisibleLines: 3.2.6 = %v %v", coverOf(r, "3.2.6"), err)
	}

	// lỗi đọc quyền: đọc báo lỗi, ghi từ chối (bản lưu không đổi)
	svc.lines = visStubs{st, ""}
	svc.access = ownerAccess{err: errors.New("đọc quyền lỗi")}
	if _, err := svc.GetCoverOrInitFor(ctx, a, ma); err == nil {
		t.Error("đọc tờ bìa phải báo lỗi")
	}
	if _, err := svc.BuildCoverFromTemplateFor(ctx, a, ma); err == nil {
		t.Error("dựng tờ bìa phải báo lỗi")
	}
	if _, err := svc.SaveCoverFor(ctx, a, ma, in); err == nil {
		t.Error("ghi tờ bìa phải bị từ chối")
	}
	if s2, _ := svc.GetCover(ctx, ma); catJSON(t, s2) != catJSON(t, stored) {
		t.Error("lỗi đọc quyền mà bản lưu bị đổi")
	}
}
