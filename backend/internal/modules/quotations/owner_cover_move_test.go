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

// coverAn: mục stt của tờ bìa có "_an" (số bị ẩn).
func coverAn(rows []any, stt string) bool {
	for _, r := range rows {
		if coverStt(r) == stt {
			return dongAn(r, "chiPhi")
		}
	}
	return false
}

// linesDoi: bản sao lines với dòng mã ma dời sang hạng mục nhom (nhom rỗng = xoá dòng).
func linesDoi(lines []any, ma, nhom string) []any {
	out := []any{}
	for _, x := range lines {
		l := x.(*omap.Map)
		if l.Val("maSP") == ma {
			if nhom == "" {
				continue
			}
			l = l.Clone().Set("nhom", nhom)
		}
		out = append(out, l)
	}
	return out
}

// Tờ bìa đã lưu: 3.2.6 = 2.645.166 gồm dòng D-01 (1.596.000) bị ẩn giá theo người tạo. Người xem dời D-01 sang 3.2.7 hoặc xoá nó:
// 3.2.6 không được trả số đang lưu (trừ ra đúng thành tiền D-01), mà là tổng các dòng thấy được hiện tại; mục sửa tay lệch -> 0.
func TestOwnerCoverDoiNhom(t *testing.T) {
	ctx, a := context.Background(), &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	cs := loadCases(t)
	st := newStubs(cs)
	goc0 := jsval.AsArray(jsval.GetPath(cs.spec.Val("lines"), "A"))
	st.lines = goc0
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	svc := newTestService(st, nil, &fakeRepo{})
	svc.lines = visStubs{st, ""}
	pp := ptProj{st, nil, nil, nil}
	svc.projects = pp
	const ma = "ZZ_quotations_P1"
	full, err := svc.GetCoverOrInit(ctx, ma)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveCover(ctx, ma, full); err != nil {
		t.Fatal(err)
	}
	goc, g7 := coverOf(full, "3.2.6"), coverOf(full, "3.2.7")
	muon := jsval.Round(goc - 1596000)

	svc.access = ownerAccess{}
	doc := func(tag string) []any {
		t.Helper()
		r, err := svc.GetCoverOrInitFor(ctx, a, ma)
		if err != nil {
			t.Fatalf("%s: %v", tag, err)
		}
		return r
	}
	for _, c := range []struct{ ten, nhom string }{{"giữ nguyên", "3.2.6.1"}, {"dời sang 3.2.7", "3.2.7"}, {"xoá", ""}} {
		st.lines = goc0
		if c.nhom != "3.2.6.1" {
			st.lines = linesDoi(goc0, "D-01", c.nhom)
		}
		seen := doc(c.ten)
		if v := coverOf(seen, "3.2.6"); v != muon {
			t.Errorf("%s: 3.2.6 = %v, muốn %v (đang lưu %v)", c.ten, v, muon, goc)
		}
		if v := coverOf(seen, "3.2.7"); v != g7 {
			t.Errorf("%s: 3.2.7 = %v, muốn %v (không cộng dòng bị ẩn)", c.ten, v, g7)
		}
		sum := 0.0
		for _, r := range seen {
			if s := coverStt(r); strings.HasPrefix(s, "3.2.") && coverLeaf(seen, s) {
				sum += coverOf(seen, s)
			}
		}
		if v := coverOf(seen, "3.2"); v != jsval.Round(sum) {
			t.Errorf("%s: mục cha 3.2 = %v, muốn %v", c.ten, v, jsval.Round(sum))
		}
	}

	// mục sửa tay: đang có dòng bị ẩn, hoặc số đang lưu lệch tổng dòng hiện tại -> 0 kèm _an; không vướng -> số đang lưu
	pp.tay = []string{"3.2.6", "3.2.7"}
	svc.projects = pp
	st.lines = goc0
	if seen := doc("tay"); coverOf(seen, "3.2.6") != 0 || !coverAn(seen, "3.2.6") || coverOf(seen, "3.2.7") != g7 || coverAn(seen, "3.2.7") {
		t.Errorf("tay: 3.2.6 = %v, 3.2.7 = %v", coverOf(seen, "3.2.6"), coverOf(seen, "3.2.7"))
	}
	st.lines = linesDoi(goc0, "D-01", "3.2.8")
	seen := doc("tay, dời")
	if coverOf(seen, "3.2.6") != 0 || !coverAn(seen, "3.2.6") {
		t.Errorf("tay, dời D-01 đi: 3.2.6 = %v, muốn 0 kèm _an", coverOf(seen, "3.2.6"))
	}
	// ghi lại: mục bị để 0 giữ số đang lưu
	in := []any{}
	for _, r := range seen {
		m := jsval.AsMap(r).Clone()
		if coverStt(m) == "3.2.6" {
			m.Set("chiPhi", 5.0)
		}
		in = append(in, m)
	}
	if _, err := svc.SaveCoverFor(ctx, a, ma, in); err != nil {
		t.Fatal(err)
	}
	if stored, _ := svc.GetCover(ctx, ma); coverOf(stored, "3.2.6") != goc {
		t.Errorf("bản lưu 3.2.6 = %v, muốn %v", coverOf(stored, "3.2.6"), goc)
	}

	// không có luật: y như cũ (số đang lưu)
	svc.access = ownerAccess{none: true}
	if r := doc("không luật"); coverOf(r, "3.2.6") != goc {
		t.Errorf("không có luật: 3.2.6 = %v, muốn %v", coverOf(r, "3.2.6"), goc)
	}

	// file: dời D-01 đi, Tờ bìa + 3.2 không có số đang lưu 2.645.166
	svc.access = ownerAccess{}
	pp.tay = nil
	svc.projects = pp
	st.lines = linesDoi(goc0, "D-01", "3.2.7")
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
		if strings.Contains(x, "2,645,166") || strings.Contains(x, "2645166") || !(strings.Contains(x, "1,049,166") || strings.Contains(x, "1049166")) {
			t.Errorf("sheet %s: %s", n, x)
		}
	}
}
