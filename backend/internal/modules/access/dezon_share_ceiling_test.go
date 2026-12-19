package access

import (
	"reflect"
	"testing"
)

func shareMode(mode string, codes ...string) shareCfg {
	s := defaultShare()
	s.mode = mode
	s.codes = append([]string{}, codes...)
	return s
}

func TestCapShareProjects(t *testing.T) {
	tNone, tAll, tSel := shareMode("none"), shareMode("all"), shareMode("selected", "A", "B", "C")
	cNone, cAll, cSel := shareMode("none"), shareMode("all"), shareMode("selected", "C", "X", "A")
	cases := []struct {
		name  string
		t, c  shareCfg
		mode  string
		codes []string
	}{
		{"T none, C none", tNone, cNone, "none", []string{}},
		{"T none, C all", tNone, cAll, "none", []string{}},
		{"T none, C selected", tNone, cSel, "none", []string{}},
		{"T all, C none", tAll, cNone, "none", []string{}},
		{"T all, C all", tAll, cAll, "all", []string{}},
		{"T all, C selected", tAll, cSel, "selected", []string{"C", "X", "A"}},
		{"T selected, C none", tSel, cNone, "none", []string{}},
		{"T selected, C all", tSel, cAll, "selected", []string{"A", "B", "C"}},
		{"T selected, C selected: giao, thứ tự theo C", tSel, cSel, "selected", []string{"C", "A"}},
		{"T selected, C selected: không giao", tSel, shareMode("selected", "Y"), "selected", []string{}},
	}
	for _, tc := range cases {
		got := capShare(tc.t, tc.c)
		if got.mode != tc.mode || !reflect.DeepEqual(got.codes, tc.codes) {
			t.Errorf("%s: được %s %v, cần %s %v", tc.name, got.mode, got.codes, tc.mode, tc.codes)
		}
	}
}

func TestCapShareParts(t *testing.T) {
	tc, cc := defaultShare(), defaultShare()
	tc.parts = map[string]bool{"gia": true, "von": false, "khach": true, "boc": false, "anh": true, "taiLieu": true}
	cc.parts = map[string]bool{"gia": true, "von": true, "khach": false, "boc": false, "anh": true, "taiLieu": false}
	got := capShare(tc, cc).parts
	want := map[string]bool{"gia": true, "von": false, "khach": false, "boc": false, "anh": true, "taiLieu": false}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts: được %v, cần %v", got, want)
	}
	// Khoá chỉ có ở một bên: tính là false.
	tc.parts = map[string]bool{"gia": true}
	cc.parts = map[string]bool{"anh": true}
	got = capShare(tc, cc).parts
	if !reflect.DeepEqual(got, map[string]bool{"gia": false, "anh": false}) {
		t.Fatalf("parts thiếu khoá: %v", got)
	}
}

func TestCapShareNoi(t *testing.T) {
	cases := []struct{ ts, tb, cs, cb, ws, wb bool }{
		{true, true, true, true, true, true},
		{false, true, true, true, false, true},
		{true, false, true, true, true, false},
		{true, true, false, true, false, true},
		{true, true, true, false, true, false},
		{false, false, true, true, false, false},
	}
	for i, x := range cases {
		tc, cc := defaultShare(), defaultShare()
		tc.noi = map[string]bool{"sanpham": x.ts, "boc": x.tb}
		cc.noi = map[string]bool{"sanpham": x.cs, "boc": x.cb}
		got := capShare(tc, cc).noi
		want := map[string]bool{"sanpham": x.ws, "boc": x.wb}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ca %d: noi được %v, cần %v", i, got, want)
		}
	}
}

func brandsOf(def level, entries ...brandEntry) brandRow {
	return newBrandRow(def, brandDedup(entries))
}

func TestCapShareBrands(t *testing.T) {
	type want struct {
		def  level
		list []brandEntry
	}
	cases := []struct {
		name string
		t, c brandRow
		want want
	}{
		{"def lấy thấp hơn (T thấp)", brandsOf(lvView), brandsOf(lvPrice), want{lvView, nil}},
		{"def lấy thấp hơn (C thấp)", brandsOf(lvPrice), brandsOf(lvHidden), want{lvHidden, nil}},
		{"tên chỉ ở T, thấp hơn def C", brandsOf(lvPrice, brandEntry{"Toto", lvHidden}), brandsOf(lvPrice),
			want{lvPrice, []brandEntry{{"Toto", lvHidden}}}},
		{"tên chỉ ở T, cao hơn def C: theo def C nên bị bỏ", brandsOf(lvView, brandEntry{"Toto", lvPrice}), brandsOf(lvView),
			want{lvView, nil}},
		{"tên chỉ ở T, def C thấp hơn mức T: lấy def C, bằng def mới nên bỏ", brandsOf(lvPrice, brandEntry{"Toto", lvView}), brandsOf(lvHidden),
			want{lvHidden, nil}},
		{"tên chỉ ở C, def T thấp hơn: lấy def T, bằng def mới nên bỏ", brandsOf(lvView), brandsOf(lvPrice, brandEntry{"Inax", lvPrice}),
			want{lvView, nil}},
		{"tên chỉ ở C, thấp hơn def T", brandsOf(lvPrice), brandsOf(lvPrice, brandEntry{"Inax", lvView}),
			want{lvPrice, []brandEntry{{"Inax", lvView}}}},
		{"tên chỉ ở C cao hơn def C, T cho phép", brandsOf(lvPrice), brandsOf(lvView, brandEntry{"Inax", lvPrice}),
			want{lvView, []brandEntry{{"Inax", lvPrice}}}},
		{"tên chỉ ở C cao hơn def C, T chỉ cho view: bằng def mới nên bỏ", brandsOf(lvView), brandsOf(lvView, brandEntry{"Inax", lvPrice}),
			want{lvView, nil}},
		{"cả hai: lấy thấp hơn", brandsOf(lvPrice, brandEntry{"Toto", lvView}), brandsOf(lvHidden, brandEntry{"Toto", lvPrice}),
			want{lvHidden, []brandEntry{{"Toto", lvView}}}},
		{"cả hai, khác hoa thường / khoảng trắng: gộp một, giữ cách viết của C",
			brandsOf(lvPrice, brandEntry{"  american   STANDARD ", lvHidden}), brandsOf(lvPrice, brandEntry{"American Standard", lvView}),
			want{lvPrice, []brandEntry{{"American Standard", lvHidden}}}},
		{"nhiều tên, xếp theo nccLess",
			brandsOf(lvPrice, brandEntry{"Toto", lvView}, brandEntry{"Caesar", lvHidden}),
			brandsOf(lvPrice, brandEntry{"inax", lvHidden}, brandEntry{"TOTO", lvHidden}),
			want{lvPrice, []brandEntry{{"Caesar", lvHidden}, {"inax", lvHidden}, {"TOTO", lvHidden}}}},
	}
	for _, tc := range cases {
		tcfg, ccfg := defaultShare(), defaultShare()
		tcfg.brands, ccfg.brands = tc.t, tc.c
		got := capShare(tcfg, ccfg).brands
		if got.def != tc.want.def {
			t.Errorf("%s: def được %d, cần %d", tc.name, got.def, tc.want.def)
		}
		if len(got.list) != len(tc.want.list) || (len(got.list) > 0 && !reflect.DeepEqual(got.list, tc.want.list)) {
			t.Errorf("%s: list được %v, cần %v", tc.name, got.list, tc.want.list)
		}
		if len(got.levels) != len(got.list) {
			t.Errorf("%s: levels %v lệch list %v", tc.name, got.levels, got.list)
		}
		for _, e := range got.list {
			if got.of(e.name) != e.lv {
				t.Errorf("%s: of(%q) = %d, cần %d", tc.name, e.name, got.of(e.name), e.lv)
			}
		}
	}
}

func TestCapShareKhongSuaDauVao(t *testing.T) {
	tc := shareMode("selected", "A", "B")
	tc.brands = brandsOf(lvView, brandEntry{"Toto", lvHidden})
	tc.noi["boc"] = false
	cc := shareMode("selected", "B", "A")
	cc.parts["von"] = true
	cc.brands = brandsOf(lvPrice, brandEntry{"Inax", lvView})
	t0, c0 := snapShare(tc), snapShare(cc)
	got := capShare(tc, cc)
	got.codes = append(got.codes, "Z")
	got.parts["gia"] = false
	got.noi["sanpham"] = false
	got.brands.levels["x"] = lvHidden
	if !reflect.DeepEqual(snapShare(tc), t0) || !reflect.DeepEqual(snapShare(cc), c0) {
		t.Fatal("capShare sửa đầu vào")
	}
}

// snapShare: bản sao sâu để so trước / sau.
func snapShare(s shareCfg) shareCfg {
	out := s
	out.codes = append([]string{}, s.codes...)
	out.parts = map[string]bool{}
	for k, v := range s.parts {
		out.parts[k] = v
	}
	out.noi = map[string]bool{}
	for k, v := range s.noi {
		out.noi[k] = v
	}
	out.brands.levels = map[string]level{}
	for k, v := range s.brands.levels {
		out.brands.levels[k] = v
	}
	out.brands.list = append([]brandEntry{}, s.brands.list...)
	return out
}
