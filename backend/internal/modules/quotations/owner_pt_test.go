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
	"qspro-backend/internal/shared/omap"
)

// ptProj: bộ đọc dự án có dữ liệu rời như projects: Phần thô bản đủ (full) và bản cắt theo người xem (cut), mục sửa tay (tay).
type ptProj struct {
	*stubs
	full, cut any
	tay       []string
}

func (p ptProj) GetProjData(context.Context, any) (*omap.Map, error) {
	tay := omap.New()
	for _, st := range p.tay {
		tay.Set(st, 1.0)
	}
	return omap.Of("phanTho", omap.DeepClone(p.full), "bgCfg", omap.Of("tay", tay)), nil
}
func (p ptProj) GetProjDataFor(context.Context, *actor.Actor, any) (*omap.Map, error) {
	return omap.Of("phanTho", omap.DeepClone(p.cut)), nil
}

// Phần thô 20.000.000 (Đào đất 10 x 1.000.000 + Bê tông 5 x 2.000.000); Bê tông lấy từ công tác bị ẩn đơn giá -> thấy 10.000.000.
const (
	ptFull = `[{"t":"Móng","mode":"item","items":[{"n":"Đào đất","kl":10,"dg":1000000},{"n":"Bê tông","kl":5,"dg":2000000}]}]`
	ptCut  = `[{"t":"Móng","mode":"item","items":[{"n":"Đào đất","kl":10,"dg":1000000},{"n":"Bê tông","kl":5,"dg":0,"_an":["dg"]}]}]`
)

// Tờ bìa đã lưu có mục 3.1 = 50.000.000 (gồm cả Phần thô bị ẩn): người xem có luật theo người tạo thấy 3.1 = tổng Phần thô thấy
// được 10.000.000 (mục sửa tay: 0 kèm "_an"), ở đọc, ghi, sheet Tờ bìa của file; ghi giữ số đang lưu của 3.1.
func TestOwnerCoverPhanTho(t *testing.T) {
	ctx, a := context.Background(), &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	cs := loadCases(t)
	st := newStubs(cs)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	svc := newTestService(st, nil, &fakeRepo{})
	svc.lines = visStubs{st, ""}
	pp := ptProj{st, mustDecode(t, ptFull), mustDecode(t, ptCut), nil}
	svc.projects = pp
	const ma = "ZZ_quotations_P1"
	full, err := svc.GetCoverOrInit(ctx, ma)
	if err != nil {
		t.Fatal(err)
	}
	if coverOf(full, "3.1") != 0 {
		t.Fatalf("mẫu: 3.1 phải không có dòng bóc tách, = %v", coverOf(full, "3.1"))
	}
	rows := []any{}
	for _, r := range full {
		m := jsval.AsMap(r).Clone()
		if coverStt(m) == "3.1" {
			m.Set("chiPhi", 50000000.0)
		}
		rows = append(rows, m)
	}
	if _, err := svc.SaveCover(ctx, ma, rows); err != nil {
		t.Fatal(err)
	}

	// không có luật: thấy đúng số lưu
	svc.access = ownerAccess{none: true}
	if r, err := svc.GetCoverOrInitFor(ctx, a, ma); err != nil || coverOf(r, "3.1") != 50000000 {
		t.Fatalf("không có luật: 3.1 = %v %v", coverOf(r, "3.1"), err)
	}

	svc.access = ownerAccess{}
	for _, tay := range []bool{false, true} {
		muon := 10000000.0
		pp.tay = nil
		if tay {
			muon, pp.tay = 0, []string{"3.1"}
		}
		svc.projects = pp
		seen, err := svc.GetCoverOrInitFor(ctx, a, ma)
		if err != nil {
			t.Fatal(err)
		}
		if v := coverOf(seen, "3.1"); v != muon {
			t.Fatalf("tay=%v: 3.1 thấy được = %v, muốn %v (lộ tổng Phần thô bị ẩn)", tay, v, muon)
		}
		if an := coverAn(seen, "3.1"); an != tay {
			t.Errorf("tay=%v: 3.1 _an = %v", tay, an)
		}
		if v := coverOf(seen, "3"); v != jsval.Round(muon+coverOf(seen, "3.2")) {
			t.Errorf("tay=%v: mục cha 3 = %v, phải cộng từ mục con", tay, v)
		}

		// ghi: 3.1 giữ số đang lưu, kết quả như khi đọc
		in := []any{}
		for _, r := range seen {
			m := jsval.AsMap(r).Clone()
			if coverStt(m) == "3.1" {
				m.Set("chiPhi", 5.0)
			}
			in = append(in, m)
		}
		out, err := svc.SaveCoverFor(ctx, a, ma, in)
		if err != nil {
			t.Fatal(err)
		}
		if v := coverOf(out, "3.1"); v != muon {
			t.Errorf("tay=%v: kết quả ghi 3.1 = %v", tay, v)
		}
		if stored, _ := svc.GetCover(ctx, ma); coverOf(stored, "3.1") != 50000000 {
			t.Errorf("tay=%v: bản lưu 3.1 = %v, muốn 50000000", tay, coverOf(stored, "3.1"))
		}
	}

	// file: sheet Tờ bìa không có số gồm Phần thô bị ẩn
	pp.tay = nil
	svc.projects = pp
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
	x := strings.Join(sheetText(t, f, "Tờ bìa"), "\n")
	if strings.Contains(x, "50,000,000") || strings.Contains(x, "50000000") || !(strings.Contains(x, "10,000,000") || strings.Contains(x, "10000000")) {
		t.Errorf("sheet Tờ bìa: %s", x)
	}

	// thiếu bộ đọc dữ liệu rời: đóng, 3.1 về 0
	svc.projects = st
	if r, err := svc.GetCoverOrInitFor(ctx, a, ma); err != nil || coverOf(r, "3.1") != 0 {
		t.Errorf("thiếu bộ đọc: 3.1 = %v %v", coverOf(r, "3.1"), err)
	}
}

// Sheet "3.1 Phần thô": ô bị ẩn theo người tạo ("_an" của dòng, "_an":["up"] của hạng mục) để trống, không in 0.
func TestOwnerPhanThoSheet(t *testing.T) {
	ctx, a := context.Background(), &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	cs := loadCases(t)
	st := newStubs(cs)
	st.lines = jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	svc := newTestService(st, nil, &fakeRepo{})
	svc.lines = visStubs{st, ""}
	svc.projects = ptProj{st, nil, nil, nil}
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	pt := mustDecode(t, `[{"ten":"Móng","tt":10000000,"items":[`+
		`{"n":"Đào đất","dvt":"m3","kl":10,"dgnt":800000,"ttnt":8000000,"dg":1000000,"tt":10000000},`+
		`{"n":"Bê tông","dvt":"m3","kl":5,"dgnt":0,"ttnt":0,"dg":0,"tt":0,"_an":["dgnt","dg"]}]},`+
		`{"ten":"Sơn","tt":0,"_an":["up"],"items":[{"n":"Sơn tường","dvt":"m2","kl":100}]}]`)
	sheet := func() *excelize.File {
		t.Helper()
		res, err := reg.Call(ctx, "exportBaoGia", a, "ZZ_quotations_P1", nil, "xlsx", nil, pt, nil, nil, "ZZ", nil)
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
	// cột: STT, NỘI DUNG, ĐVT, KHỐI LƯỢNG, ĐƠN GIÁ (NT), THÀNH TIỀN (NT), ĐƠN GIÁ, THÀNH TIỀN, GHI CHÚ; dòng 5 = Móng
	cell := func(f *excelize.File, c string) string {
		t.Helper()
		v, err := f.GetCellValue("3.1 Phần thô", c)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	svc.access = ownerAccess{}
	f := sheet()
	for _, c := range []string{"E7", "F7", "G7", "H7", "H8"} { // Bê tông: 4 ô giá; Sơn: tổng hạng mục diện tích
		if v := cell(f, c); v != "" {
			t.Errorf("ô bị ẩn %s = %q, muốn trống", c, v)
		}
	}
	if cell(f, "B7") != "Bê tông" || cell(f, "D7") == "" || cell(f, "B8") != "Sơn" || cell(f, "G6") == "" || cell(f, "H5") == "" {
		t.Error("ô không bị ẩn phải giữ")
	}

	// không có luật: y như cũ (in 0)
	svc.access = ownerAccess{none: true}
	f = sheet()
	if cell(f, "G7") == "" || cell(f, "H8") == "" {
		t.Error("không có luật: phải in số như cũ")
	}
}
