package projects

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo người tạo trên số tổng của phiên bản báo giá (bgHist[].tong / sub) và mục sửa tay của tờ bìa bản chụp.

// owHistSvc: dịch vụ với bgHist = entries, bảng Phần thô owPT, dòng owLines.
func owHistSvc(t *testing.T, acc contracts.AccessChecker, entries ...any) (*Service, *fakeRepo) {
	t.Helper()
	kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{kv("bgHist", entries), kv("phanTho", mustDecode(t, owPT))},
		"FindProjData", []any{omap.Of("ma_da", "DA")})}
	return New(Deps{Repo: f, Lines: &stubLines{lines: jsval.AsArray(mustDecode(t, owLines))}, Catalog: &stubCatalog{products: owProducts(t)},
		WorkItems: owWorkItems(t), Access: acc}), f
}

// owTong: phiên bản ver từ bản chụp sn với tong / sub (tính trên đủ dữ liệu); noSnap: bản cũ đã bỏ snap, chỉ còn key.
func owTong(t *testing.T, ver float64, sn *omap.Map, noSnap bool) *omap.Map {
	e := owEntry(t, ver, sn).Set("tong", 4300.0).Set("sub", 4000.0).Set("n", 4.0)
	if noSnap {
		e.Set("snap", nil)
	}
	return e
}

// owSnapOnly: bản chụp chỉ gồm các dòng idx của owLines và bảng Phần thô pt.
func owSnapOnly(t *testing.T, pt string, idx ...int) *omap.Map {
	sn := owSnap(t)
	all := jsval.AsArray(sn.Val("lines"))
	ls := []any{}
	for _, i := range idx {
		ls = append(ls, all[i])
	}
	return sn.Set("lines", ls).Set("pt", mustDecode(t, pt))
}

func histRead(t *testing.T, s *Service) []any {
	t.Helper()
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsArray(r.Val("bgHist"))
}

func TestOwnerHistTong(t *testing.T) {
	trat := `[{"t":"A","mode":"item","items":[{"n":"Trát","dvt":"m2","kl":1,"dg":50,"dgnt":30}]}]`
	xay := `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","kl":2,"dg":100,"dgnt":60}]}]` // chỉ ẩn giá nhà thầu
	op := `[{"t":"A","mode":"item","items":[{"n":"Ốp","dvt":"m2","maSP":"CT9","kl":1,"dg":90,"dgnt":45}]}]`
	cases := []struct {
		ten string
		e   *omap.Map
		an  bool
	}{
		{"dòng + Phần thô bị ẩn", owTong(t, 1, owSnap(t), false), true},
		{"chỉ còn key", owTong(t, 1, owSnap(t), true), true},
		{"dòng sản phẩm bị ẩn", owTong(t, 1, owSnapOnly(t, `[]`, 0), false), true},
		{"dòng bị ẩn, chỉ còn key", owTong(t, 1, owSnapOnly(t, `[]`, 0), true), true},
		{"Phần thô ẩn đơn giá", owTong(t, 1, owSnapOnly(t, op, 1), false), true},
		{"Phần thô ẩn đơn giá, chỉ còn key", owTong(t, 1, owSnapOnly(t, op, 1), true), true},
		{"không có gì bị ẩn", owTong(t, 1, owSnapOnly(t, trat, 1), false), false},
		{"chỉ ẩn giá nhà thầu (không thuộc tổng bán)", owTong(t, 1, owSnapOnly(t, xay, 1), true), false},
	}
	for _, c := range cases {
		s, _ := owHistSvc(t, owAcc(), c.e)
		got := jsval.AsMap(histRead(t, s)[0])
		keys := got.Keys()
		if c.an {
			if got.Val("tong") != 0.0 || got.Val("sub") != 0.0 || got.Val("n") != 4.0 {
				t.Errorf("%s: tong / sub phải = 0, giữ n: %s", c.ten, mustJSON(t, got))
			}
			if keys[len(keys)-1] != anKey || mustJSON(t, got.Val(anKey)) != `["tong","sub"]` {
				t.Errorf("%s: thiếu _an cuối: %v", c.ten, keys)
			}
		} else if got.Val("tong") != 4300.0 || got.Val("sub") != 4000.0 || got.Has(anKey) {
			t.Errorf("%s: phải giữ nguyên: %s", c.ten, mustJSON(t, got))
		}
	}
	// không có luật theo người tạo: y như cũ
	e := owTong(t, 1, owSnap(t), false)
	s, _ := owHistSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}}, e)
	if got := histRead(t, s)[0]; mustJSON(t, got) != mustJSON(t, e) {
		t.Errorf("không có luật phải giữ nguyên: %s", mustJSON(t, got))
	}
}

func TestOwnerHistTongArea(t *testing.T) {
	works := owWorks{jsval.AsArray(mustDecode(t, owAreaWorks))}
	for _, noSnap := range []bool{false, true} {
		e := owEntry(t, 1, owAreaSnap(t)).Set("tong", 9.0).Set("sub", 8.0)
		if noSnap {
			e.Set("snap", nil)
		}
		kv := func(k string, v any) any { return omap.Of("khoa", k, "gia_tri", v) }
		f := &fakeRepo{ret: omap.Of("ListProjDataKV", []any{kv("bgHist", []any{e}), kv("phanTho", mustDecode(t, owAreaPT))},
			"FindProjData", []any{omap.Of("ma_da", "DA")})}
		s := New(Deps{Repo: f, Lines: &stubLines{}, Catalog: &stubCatalog{}, WorkItems: works, Access: owAcc()})
		got := jsval.AsMap(histRead(t, s)[0])
		if got.Val("tong") != 0.0 || got.Val("sub") != 0.0 || mustJSON(t, got.Val(anKey)) != `["tong","sub"]` {
			t.Errorf("noSnap=%v: hạng mục diện tích ẩn up: tong / sub phải = 0: %s", noSnap, mustJSON(t, got))
		}
	}
}

// Ghi: client gửi lại phiên bản đã cắt (tong / sub = 0, "_an") -> giữ số đang lưu, không lưu "_an".
func TestOwnerHistTongWrite(t *testing.T) {
	v1 := owTong(t, 1, owSnap(t), false)
	v0 := owTong(t, 0, owSnap(t), true)
	s, f := owHistSvc(t, owAcc(), v0, v1)
	cut := histRead(t, s)
	if jsval.AsMap(cut[1]).Val("tong") != 0.0 || jsval.AsMap(cut[0]).Val("tong") != 0.0 {
		t.Fatalf("bản đọc phải đã cắt: %s", mustJSON(t, cut))
	}
	nw := jsval.AsMap(cut[1]).Clone().Set("ver", 2.0).Set("at", "t2")
	got, err := isSet(t, s, f, "bgHist", append(append([]any(nil), cut...), nw), []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	saved := jsval.AsArray(mustDecode(t, got))
	if len(saved) != 3 {
		t.Fatalf("phải lưu 3 bản: %s", got)
	}
	for i, want := range []*omap.Map{v0, v1} {
		if mustJSON(t, saved[i]) != mustJSON(t, want) {
			t.Errorf("bản %d phải giữ nguyên số đang lưu:\n%s\n%s", i, mustJSON(t, saved[i]), mustJSON(t, want))
		}
	}
	if strings.Contains(got, `"_an"`) {
		t.Errorf("không lưu _an: %s", got)
	}
}

// Tờ bìa bản chụp: mục 3.1 bật sửa tay cũng trừ phần Phần thô bị ẩn (đọc), ghi cộng lại (bản lưu giữ số thật).
func TestOwnerHistCoverTay(t *testing.T) {
	cover := `[{"stt":"3","chiPhi":0},{"stt":"3.1","chiPhi":330}]`
	for _, tay := range []bool{false, true} {
		sn := owSnap(t).Set("cover", mustDecode(t, cover))
		if tay {
			sn.Set("opt", omap.Of("tay", omap.Of("3.1", 1.0)))
		}
		full := owEntry(t, 1, sn)
		s, f := owHistSvc(t, owAcc(), full)
		e := jsval.AsMap(histRead(t, s)[0])
		want := `[{"stt":"3","chiPhi":0},{"stt":"3.1","chiPhi":240}]` // Ốp (90) bị ẩn đơn giá
		if g := mustJSON(t, jsval.AsMap(e.Val("snap")).Val("cover")); g != want {
			t.Errorf("tay=%v: snap.cover = %s", tay, g)
		}
		k, err := omap.DecodeString(jsval.AsString(e.Val("key")))
		if err != nil {
			t.Fatal(err)
		}
		if g := mustJSON(t, jsval.AsArray(k)[1]); g != `[{"chiPhi":0,"stt":"3"},{"chiPhi":240,"stt":"3.1"}]` { // key xếp khoá (bgXep_)
			t.Errorf("tay=%v: key cover = %s", tay, g)
		}
		// ghi phiên bản mới chụp từ bản đã cắt: lưu đủ (tờ bìa 330), key = key bản đủ
		nw := e.Clone().Set("ver", 2.0).Set("at", "t2")
		got, err := isSet(t, s, f, "bgHist", []any{full, nw}, []any{chuAnG})
		if err != nil {
			t.Fatal(err)
		}
		saved := jsval.AsMap(jsval.AsArray(mustDecode(t, got))[1])
		if g := mustJSON(t, jsval.AsMap(saved.Val("snap")).Val("cover")); g != cover {
			t.Errorf("tay=%v: tờ bìa lưu = %s", tay, g)
		}
		if saved.Val("key") != full.Val("key") {
			t.Errorf("tay=%v: key lưu phải là key bản đủ", tay)
		}
	}
}
