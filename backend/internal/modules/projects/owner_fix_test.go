package projects

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Lỗ rà đợt 3: dòng bản chụp từ công tác, định danh nguồn bị client đổi khi ghi, up theo sec.ctId, mhPay theo nhà cung cấp.

// wb, wbt: công tác b (ẩn giá nhà thầu); wd: công tác d theo mã CT9 (ẩn đơn giá); wc, wc2: công tác c (không ẩn); w8: công tác d nhóm MEP.
const owFixWorks = `[{"id":"wb","ten":"Xây","dvt":"m2","nguoiTao":"b","dg":100,"dgnt":60},` +
	`{"id":"wbt","ten":"Đổ bê tông\nmác 250","dvt":"m3","nguoiTao":"b","dg":900,"dgnt":700},` +
	`{"id":"wd","maSP":"CT9","ten":"Ốp lát","dvt":"m2","nguoiTao":"d","dg":90,"dgnt":45},` +
	`{"id":"wc","ten":"Trát","dvt":"m2","nguoiTao":"c","dg":50,"dgnt":30},` +
	`{"id":"wc2","loai":"kt_sobo","hangMuc":"Khác","ten":"Gas","dvt":"m2","nguoiTao":"c","dg":500},` +
	`{"id":"w8","loai":"kt_sobo","hangMuc":"MEP","ten":"Khí","dvt":"m2","nguoiTao":"d","dg":999}]`

// owFixSvc: dự án DA với các khoá dữ liệu rời kv (khoá, giá trị JSON), dòng bóc tách lines.
func owFixSvc(t *testing.T, acc contracts.AccessChecker, lines string, kv ...string) (*Service, *fakeRepo) {
	t.Helper()
	var rows []any
	for i := 0; i+1 < len(kv); i += 2 {
		rows = append(rows, omap.Of("khoa", kv[i], "gia_tri", mustDecode(t, kv[i+1])))
	}
	f := &fakeRepo{ret: omap.Of("ListProjDataKV", rows, "FindProjData", []any{omap.Of("ma_da", "DA")})}
	return New(Deps{Repo: f, Lines: &stubLines{lines: jsval.AsArray(mustDecode(t, lines))},
		Catalog: &stubCatalog{products: owProducts(t)}, WorkItems: owWorks{jsval.AsArray(mustDecode(t, owFixWorks))}, Access: acc}), f
}

// owFixView: chuView của người xem bị giới hạn (owRules) trên s, đã nạp đủ bộ đọc.
func owFixView(t *testing.T, s *Service) *chuView {
	t.Helper()
	ow, err := s.chuOf(kdCtx(), kdStaff(), nil)
	if err != nil || ow == nil {
		t.Fatalf("chuOf: %v", err)
	}
	if err := ow.load(kdCtx(), s, true, true); err != nil {
		t.Fatal(err)
	}
	return ow
}

func owFixLine(t *testing.T, lines any, id string) *omap.Map {
	t.Helper()
	for _, x := range jsval.AsArray(lines) {
		if m := jsval.AsMap(x); m != nil && jsval.S(m.Val("lineId")) == id {
			return m
		}
	}
	t.Fatalf("không thấy dòng %s", id)
	return nil
}

// CAO 3: dòng bản chụp lấy từ công tác (extra.ctId, tên + đơn vị, mã không có trong danh mục sản phẩm) phải bị ẩn như dòng bóc tách.
func TestOwnerSnapCtLines(t *testing.T) {
	lines := `[{"lineId":"5","nhom":"3.2","ten":"Xây tường","dvt":"m2","soLuong":1,"donGiaVon":60,"donGiaBan":100,"extra":{"ctId":"wb"}},` +
		`{"lineId":"6","nhom":"3.2","ten":"Đổ bê tông","dvt":"m3","soLuong":1,"donGiaVon":700,"donGiaBan":900},` +
		`{"lineId":"7","nhom":"3.3","maSP":"CT9","ten":"Ốp","dvt":"m2","soLuong":1,"donGiaVon":45,"donGiaBan":90},` +
		`{"lineId":"8","nhom":"3.3","ten":"Trát","dvt":"m2","soLuong":1,"donGiaVon":30,"donGiaBan":50}]`
	sn := omap.Of("lines", mustDecode(t, lines), "cover", mustDecode(t, `[{"stt":"3.2","chiPhi":1000},{"stt":"3.3","chiPhi":140}]`),
		"opt", omap.New(), "nodes", []any{}, "pt", []any{}, "proj", omap.Of("vat", 8.0), "gd", nil)
	s, _ := owFixSvc(t, owAcc(), lines, "bgHist", mustJSON(t, []any{owEntry(t, 1, sn)}))
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	cut := jsval.AsMap(e.Val("snap"))
	for _, id := range []string{"5", "6", "7"} {
		if l := owFixLine(t, cut.Val("lines"), id); l.Val("donGiaVon") != 0.0 || l.Val("donGiaBan") != 0.0 {
			t.Errorf("dòng %s (công tác bị ẩn) lộ giá: %s", id, mustJSON(t, l))
		}
	}
	if l := owFixLine(t, cut.Val("lines"), "8"); l.Val("donGiaVon") != 30.0 || l.Val("donGiaBan") != 50.0 {
		t.Errorf("dòng 8 (công tác c) không bị ẩn: %s", mustJSON(t, l))
	}
	if g := mustJSON(t, cut.Val("cover")); g != `[{"stt":"3.2","chiPhi":0},{"stt":"3.3","chiPhi":50}]` {
		t.Errorf("tờ bìa: %s", g)
	}
	if k, _ := snapKey(cut); k != e.Val("key") {
		t.Errorf("key lệch bản chụp:\n%s\n%s", k, e.Val("key"))
	}
}

// CAO 4 (bản chụp): giá thật chép theo dòng đang lưu bị ẩn thì định danh nguồn cũng theo dòng đang lưu; đổi tên để mở chủ khác -> 0.
func TestOwnerSnapIdentity(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(l1, l3 *omap.Map)
	}{
		{"đổi spId + mã", func(l1, _ *omap.Map) {
			l1.Set("maSP", "M2").Set("extra", omap.Of("spId", "p2"))
		}},
		{"thêm recordId", func(l1, _ *omap.Map) { l1.Set("recordId", "p2") }},
		{"đổi sang ctId công tác c", func(l1, _ *omap.Map) { l1.Set("extra", omap.Of("ctId", "wc")).Delete("maSP") }},
		{"đổi tên để khớp biến thể của c", func(_, l3 *omap.Map) { l3.Set("ten", "X2") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, f := owSvc(t, owAcc())
			ow := owFixView(t, s)
			cut := jsval.AsMap(jsval.AsArray(ow.hist([]any{owEntry(t, 2, owSnap(t))}))[0])
			sn := jsval.AsMap(cut.Val("snap")).Clone()
			ls := jsval.AsArray(mapEach(sn.Val("lines"), func(*omap.Map) {}))
			l1, l3 := owFixLine(t, ls, "1"), owFixLine(t, ls, "3")
			c.edit(l1, l3)
			sn.Set("lines", ls)
			k, _ := snapKey(sn)
			in := omap.Of("ver", 2.0, "at", "t2", "key", k, "snap", sn)
			got, err := isSet(t, s, f, "bgHist", []any{owEntry(t, 1, owSnap(t)), in}, []any{chuAnG})
			if err != nil {
				t.Fatal(err)
			}
			read := jsval.AsArray(owFixView(t, s).hist(mustDecode(t, got)))
			rs := jsval.AsMap(jsval.AsMap(read[1]).Val("snap"))
			for _, id := range []string{"1", "3"} {
				if l := owFixLine(t, rs.Val("lines"), id); l.Val("donGiaVon") != 0.0 || l.Val("donGiaBan") != 0.0 {
					t.Errorf("dòng %s lộ giá sau khi đổi định danh: %s", id, mustJSON(t, l))
				}
			}
		})
	}
}

// CAO 4 (Phần thô): dòng ghép với dòng đang lưu bị ẩn mà client đổi ctId / tên sang nguồn không bị ẩn: không lưu số thật dưới
// định danh mới.
func TestOwnerPTIdentity(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(it *omap.Map)
		n    string
	}{
		{"đổi ctId sang công tác c", func(it *omap.Map) { it.Set("ctId", "wc") }, "Xây"},
		{"đổi tên", func(it *omap.Map) { it.Set("n", "Xây mới") }, "Xây mới"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, f := owFixSvc(t, owAcc(), `[]`, "phanTho", owPT)
			in := jsval.AsArray(owFixView(t, s).pt(mustDecode(t, owPT)))
			c.edit(owPTItem(t, in, "Xây"))
			got, err := isSet(t, s, f, "phanTho", in, []any{chuAnG})
			if err != nil {
				t.Fatal(err)
			}
			read := owFixView(t, s).pt(mustDecode(t, got))
			it := owPTItem(t, read, c.n)
			for _, k := range []string{"dgnt", "giaNCC", "ckNT"} {
				if v := it.Val(k); v != nil && v != 0.0 {
					t.Errorf("%s lộ %s = %v: %s", c.n, k, v, mustJSON(t, it))
				}
			}
		})
	}
}

// Mục khớp #4: up của hạng mục diện tích theo sec.ctId (công tác nguồn của up) khi có; ghi đổi sec.ctId không mở được up đang lưu.
func TestOwnerSecCtID(t *testing.T) {
	pt := `[{"t":"MEP","loai":"kt_sobo","mode":"area","up":750,"ctId":"wc2","items":[{"n":"Sân","dvt":"m2","dt":10}]},` +
		`{"t":"Mẫu","mode":"area","up":999,"ctId":"w8","items":[{"n":"Sân","dvt":"m2","dt":10}]}]`
	s, f := owFixSvc(t, owAcc(), `[]`, "phanTho", pt)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	secs := jsval.AsArray(r.Val("phanTho"))
	if g := jsval.AsMap(secs[0]); g.Val("up") != 750.0 || g.Has("_an") {
		t.Errorf("up theo công tác c (sec.ctId) không ẩn: %s", mustJSON(t, g))
	}
	if g := jsval.AsMap(secs[1]); g.Val("up") != 0.0 || mustJSON(t, g.Val("_an")) != `["up"]` {
		t.Errorf("up theo công tác d (sec.ctId) phải ẩn: %s", mustJSON(t, g))
	}
	in := jsval.AsArray(mapEach(secs, func(*omap.Map) {}))
	jsval.AsMap(in[1]).Set("ctId", "wc2")
	got, err := isSet(t, s, f, "phanTho", in, []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	read := jsval.AsArray(owFixView(t, s).pt(mustDecode(t, got)))
	if g := jsval.AsMap(read[1]); g.Val("up") != 0.0 {
		t.Errorf("đổi sec.ctId mở up đang lưu: %s", mustJSON(t, g))
	}
	if g := jsval.AsMap(jsval.AsArray(mustDecode(t, got))[1]); g.Val("up") != 999.0 {
		t.Errorf("up đang lưu phải giữ: %s", mustJSON(t, g))
	}
}

// TRUNG BÌNH 6 (+ rà đợt 5): mhPay - dự án có dòng bị ẩn theo người tạo thì tiền / % của MỌI nhà cung cấp = 0, "_an" liệt kê hết
// (ncc của dòng người xem tự đổi được); ghi giữ số đang lưu.
func TestOwnerMhPay(t *testing.T) {
	lines := `[{"lineId":"1","maSP":"M1","ncc":"NCC1","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}},` +
		`{"lineId":"2","maSP":"M2","ncc":"NCC2","soLuong":1,"donGiaVon":500},` +
		`{"lineId":"3","ten":"Xây","dvt":"m2","thuongHieu":"TH3","soLuong":1,"donGiaVon":60}]`
	pay := `{"NCC1":[{"pct":50,"tien":900,"ngay":"","gc":"","tay":1},{"pct":50,"tien":900}],"NCC2":[{"pct":100,"tien":500}],` +
		`"TH3":[{"pct":100,"tien":60}]}`
	s, f := owFixSvc(t, owAcc(), lines, "mhPay", pay)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	want := `{"NCC1":[{"pct":0,"tien":0,"ngay":"","gc":"","tay":1},{"pct":0,"tien":0}],"NCC2":[{"pct":0,"tien":0}],` +
		`"TH3":[{"pct":0,"tien":0}],"_an":["NCC1","NCC2","TH3"]}`
	if g := mustJSON(t, r.Val("mhPay")); g != want {
		t.Errorf("mhPay đọc:\n%s\nmuốn %s", g, want)
	}
	// ghi: nhà cung cấp đã lưu giữ bản đang lưu (kể cả khi client bỏ / gửi số khác), nhà cung cấp mới theo bản gửi lên; không lưu "_an"
	in := mustDecode(t, `{"NCC1":[{"pct":0,"tien":0,"ngay":"x"}],"NCC2":[{"pct":60,"tien":300},{"pct":40,"tien":200}],`+
		`"NCC9":[{"pct":100,"tien":7}],"_an":["NCC1","TH3"]}`)
	got, err := isSet(t, s, f, "mhPay", in, []any{chuAnG})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"NCC1":[{"pct":50,"tien":900,"ngay":"","gc":"","tay":1},{"pct":50,"tien":900}],` +
		`"NCC2":[{"pct":100,"tien":500}],"NCC9":[{"pct":100,"tien":7}],"TH3":[{"pct":100,"tien":60}]}`; got != want {
		t.Errorf("mhPay ghi:\n%s\nmuốn %s", got, want)
	}
	// thiếu bộ đọc dòng mà có luật: đóng (mọi nhà cung cấp)
	s, _ = owFixSvc(t, owAcc(), lines, "mhPay", pay)
	s.lines = nil
	r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil || strings.Contains(mustJSON(t, r.Val("mhPay")), `"tien":500`) {
		t.Errorf("thiếu bộ đọc dòng phải ẩn hết: %s %v", mustJSON(t, r.Val("mhPay")), err)
	}
	// không có luật: giữ nguyên, không đọc dòng
	s, _ = owFixSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}}, lines, "mhPay", pay)
	if r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err != nil || mustJSON(t, r.Val("mhPay")) != mustJSON(t, mustDecode(t, pay)) {
		t.Errorf("không có luật phải giữ nguyên: %v", err)
	}
}
