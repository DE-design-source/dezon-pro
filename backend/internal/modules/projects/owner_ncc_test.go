package projects

// Mức theo thương hiệu - khoá chủ của dòng lấy từ SẢN PHẨM nguồn = contracts.OwnerKey(người tạo, thương hiệu của sản phẩm);
// lịch sử báo giá, mhPay, nhân bản / xoá dự án theo cùng nguyên tắc đóng của quyền theo người tạo.

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeNcc: luật giả theo thương hiệu: người xem viewer chỉ thấy giá sản phẩm do mình tạo hoặc thuộc thương hiệu trong open (chữ
// thường, "" = Chưa ghi thương hiệu). Khoá không phải của sản phẩm (username công tác) -> không áp.
type fakeNcc struct {
	viewer string
	open   map[string]bool
}

func (f fakeNcc) hidden(owner string) bool {
	th, ok := contracts.OwnerBrand(owner)
	if !ok || strings.EqualFold(contracts.OwnerUser(owner), f.viewer) {
		return false
	}
	return !f.open[strings.ToLower(strings.TrimSpace(th))]
}

func (f fakeNcc) Denied(tab, owner, item, action string) bool {
	if tab != "sanpham" || !f.hidden(owner) {
		return false
	}
	switch item {
	case "gia_ban_le", "ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon":
		return true
	case "thuong_hieu":
		return action == "edit"
	}
	return false
}
func (f fakeNcc) Has(owner string) bool { return f.hidden(owner) }

// nccAcc: người xem nv1 (kdStaff) chỉ thấy giá thương hiệu TH-A.
func nccAcc() ownAccess {
	return ownAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeNcc{viewer: "nv1", open: map[string]bool{"th-a": true}}}
}

// nccSvc: như owFixSvc, danh mục: p1 (M1, b, TH-A), p2 (M2, c, TH-B), p3 (M3, nv1 = người xem, TH-B), p5 / p6 (M5, cùng b,
// TH-A / TH-B). Nhà cung cấp của sản phẩm ngược với thương hiệu để chắc luật không xét nhà cung cấp.
func nccSvc(t *testing.T, lines string, kv ...string) (*Service, *fakeRepo) {
	t.Helper()
	s, f := owFixSvc(t, nccAcc(), lines, kv...)
	s.catalog = &stubCatalog{products: jsval.AsArray(mustDecode(t, `[{"recordId":"p1","ma":"M1","ten":"Đèn","giaBanLe":2000,"nguoiTao":"b","thuongHieu":"TH-A","ncc":"NCC-B"},`+
		`{"recordId":"p2","ma":"M2","ten":"Quạt","giaBanLe":900,"nguoiTao":"c","thuongHieu":"TH-B","ncc":"NCC-A"},`+
		`{"recordId":"p3","ma":"M3","ten":"Tủ","giaBanLe":500,"nguoiTao":"NV1","thuongHieu":"TH-B"},`+
		`{"recordId":"p5","ma":"M5","ten":"Ống","nguoiTao":"b","thuongHieu":"TH-A"},{"recordId":"p6","ma":"M5","ten":"Ống","nguoiTao":"b","thuongHieu":"TH-B"}]`))}
	return s, f
}

const (
	nccLineA = `{"lineId":"1","maSP":"M1","ncc":"NCC-B","soLuong":1,"donGiaVon":1000,"donGiaBan":1200,"extra":{"spId":"p1"}}`
	nccLineB = `{"lineId":"2","maSP":"M2","ncc":"NCC-A","soLuong":1,"donGiaVon":500,"donGiaBan":700,"extra":{"spId":"p2"}}`
)

func TestNccLineHid(t *testing.T) {
	s, _ := nccSvc(t, `[]`)
	v := owFixView(t, s)
	for _, c := range []struct {
		ten  string
		line string
		hid  bool
	}{
		{"sản phẩm thương hiệu có giá (NCC của dòng không tính)", nccLineA, false},
		{"sản phẩm thương hiệu ẩn giá (NCC của dòng không tính)", nccLineB, true},
		{"sản phẩm của chính người xem", `{"maSP":"M3","extra":{"spId":"p3"}}`, false},
		{"cùng người tạo khác thương hiệu: hợp theo khoá, không gộp theo người", `{"maSP":"M5"}`, true},
		{"công tác (không có thương hiệu): không áp", `{"ten":"Xây","dvt":"m2","extra":{"ctId":"wb"}}`, false},
	} {
		if got := v.lineHid(jsval.AsMap(mustDecode(t, c.line))); got != c.hid {
			t.Errorf("%s: ẩn = %v, muốn %v", c.ten, got, c.hid)
		}
	}
	if os, _ := v.lineOwners(omap.Of("maSP", "M5")); mustJSON(t, ownerUsers(os)) != `["b","b"]` {
		t.Errorf("hai sản phẩm cùng b khác thương hiệu phải là hai chủ: %v", ownerUsers(os))
	}
}

func TestNccProjData(t *testing.T) {
	pay := `{"NCC-A":[{"pct":100,"tien":1000}],"NCC-B":[{"pct":100,"tien":500}]}`
	// mhPay: dự án có dòng của sản phẩm NCC chưa mở -> mọi nhà cung cấp bị ẩn
	s, _ := nccSvc(t, `[`+nccLineA+`,`+nccLineB+`]`, "mhPay", pay)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if g := mustJSON(t, r.Val("mhPay")); g != `{"NCC-A":[{"pct":0,"tien":0}],"NCC-B":[{"pct":0,"tien":0}],"_an":["NCC-A","NCC-B"]}` {
		t.Errorf("mhPay: %s", g)
	}
	if strings.Contains(mustJSON(t, r), `\u001f`) {
		t.Error("khoá chủ lọt ra JSON")
	}
	// chỉ có dòng NCC đã mở: giữ nguyên
	s, _ = nccSvc(t, `[`+nccLineA+`]`, "mhPay", pay)
	if r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA"); err != nil || mustJSON(t, r.Val("mhPay")) != mustJSON(t, mustDecode(t, pay)) {
		t.Errorf("mhPay không bị ẩn phải giữ nguyên: %s %v", mustJSON(t, r.Val("mhPay")), err)
	}
	// lịch sử báo giá: dòng bản chụp của sản phẩm NCC chưa mở = 0, dòng NCC đã mở giữ số
	sn := omap.Of("lines", mustDecode(t, `[`+nccLineA+`,`+nccLineB+`]`), "cover", []any{}, "opt", omap.New(), "nodes", []any{}, "pt", []any{},
		"proj", omap.Of("vat", 8.0), "gd", nil)
	s, _ = nccSvc(t, `[]`, "bgHist", mustJSON(t, []any{owEntry(t, 1, sn).Set("tong", 1900.0)}))
	r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	e := jsval.AsMap(jsval.AsArray(r.Val("bgHist"))[0])
	ls := jsval.AsArray(jsval.AsMap(e.Val("snap")).Val("lines"))
	if a, b := jsval.AsMap(ls[0]), jsval.AsMap(ls[1]); a.Val("donGiaVon") != 1000.0 || b.Val("donGiaVon") != 0.0 || b.Val("donGiaBan") != 0.0 {
		t.Errorf("bgHist dòng: %s", mustJSON(t, ls))
	}
	if e.Val("tong") != 0.0 || strings.Contains(jsval.S(e.Val("key")), `"donGiaBan":700`) {
		t.Errorf("bgHist tổng / key lộ số: %s", mustJSON(t, e))
	}
	// xoá dự án có dòng bị ẩn: 403; nhân bản: không chép mhPay
	s, f := nccSvc(t, `[`+nccLineB+`]`)
	if _, err := s.DeleteProjectFor(kdCtx(), kdStaff(), "DA"); err == nil || err.Error() != msgXoaDuAnAn || strings.Contains(mustJSON(t, f.log), `"DeleteProject"`) {
		t.Errorf("xoá dự án có dòng NCC chưa mở phải 403: %v", err)
	}
	s, f = nccSvc(t, `[`+nccLineB+`]`)
	f.ret.Set("FindProject", []any{omap.Of("ma_da", "DA", "ten_da", "X")}).
		Set("ListProjDataRaw", []any{omap.Of("ma_da", "DA", "khoa", "mhPay", "gia_tri", mustDecode(t, pay))})
	if _, err := s.DuplicateProjectFor(kdCtx(), kdStaff(), "DA", omap.Of("boc", false)); err != nil {
		t.Fatal(err)
	}
	if owDupHasMh(owDupRows(t, f)) {
		t.Error("nhân bản dự án có dòng NCC chưa mở vẫn chép mhPay")
	}
	s, f = nccSvc(t, `[`+nccLineA+`]`)
	if _, err := s.DeleteProjectFor(kdCtx(), kdStaff(), "DA"); err != nil || !strings.Contains(mustJSON(t, f.log), `"DeleteProject"`) {
		t.Errorf("dự án chỉ có dòng NCC đã mở phải xoá được: %v", err)
	}
}

// nccOnlyRules: luật của access khi người xem chỉ có mức theo thương hiệu (không luật theo người tạo, HasUserRules = false).
type nccOnlyRules struct{ fakeNcc }

func (nccOnlyRules) HasUserRules() bool { return false }

// cntWorks: thư viện công tác giả đếm số lần đọc.
type cntWorks struct {
	owWorks
	n *int
}

func (w cntWorks) CtList(ctx context.Context) ([]any, error) {
	*w.n++
	return w.owWorks.CtList(ctx)
}

// Hồi quy N47: nhân viên chỉ có giới hạn nhà cung cấp (không luật theo người tạo) - dòng bóc tách / dòng Phần thô / hạng mục diện
// tích trỏ công tác đã xoá (ctLost) hoặc không có bộ đọc thư viện (noWorks) không bị ẩn, xoá dự án được, không đọc thư viện công tác.
// Luật không khai HasUserRules (không rõ có luật theo người tạo không) giữ đóng như N46.
func TestNccOnlyKhongAnCongTac(t *testing.T) {
	line := `{"lineId":"9","ten":"Xây cũ","dvt":"m2","soLuong":1,"donGiaVon":60,"donGiaBan":100,"extra":{"ctId":"zz"}}`
	pt := `[{"t":"Móng","loai":"kt_chitiet","items":[{"n":"Đào","dvt":"m3","ctId":"zz","kl":2,"dgnt":40,"dg":70}]},` +
		`{"t":"Sàn","loai":"kt_chitiet","mode":"area","ctId":"zz","up":120,"items":[{"n":"Lát","dvt":"m2","kl":3}]}]`
	only := nccOnlyRules{fakeNcc{viewer: "nv1", open: map[string]bool{"th-a": true}}}
	for _, c := range []struct {
		ten    string
		rules  contracts.OwnerRules
		noRead bool // không có bộ đọc thư viện công tác
		hid    bool
	}{
		{"công tác đã xoá, chỉ luật NCC", only, false, false},
		{"không có bộ đọc thư viện, chỉ luật NCC", only, true, false},
		{"công tác đã xoá, luật không khai HasUserRules: đóng", only.fakeNcc, false, true},
	} {
		n := 0
		mk := func() (*Service, *fakeRepo) {
			s, f := owFixSvc(t, ownAccess{itemAccess: itemAccess{tabs: "*"}, rules: c.rules}, `[`+line+`]`, "phanTho", pt)
			s.works = cntWorks{owWorks{jsval.AsArray(mustDecode(t, owFixWorks))}, &n}
			if c.noRead {
				s.works = nil
			}
			return s, f
		}
		s, _ := mk()
		v := owFixView(t, s)
		if got := v.lineHid(jsval.AsMap(mustDecode(t, line))); got != c.hid {
			t.Errorf("%s: dòng bóc tách ẩn = %v, muốn %v", c.ten, got, c.hid)
		}
		s, _ = mk()
		n = 0
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		dao, san := owPTItem(t, r.Val("phanTho"), "Đào"), jsval.AsMap(jsval.AsArray(r.Val("phanTho"))[1])
		if got := dao.Has("_an") || dao.Val("dgnt") != 40.0 || san.Has("_an") || san.Val("up") != 120.0; got != c.hid {
			t.Errorf("%s: Phần thô ẩn = %v, muốn %v: %s", c.ten, got, c.hid, mustJSON(t, r.Val("phanTho")))
		}
		if !c.hid && n != 0 {
			t.Errorf("%s: chỉ luật NCC mà vẫn đọc thư viện công tác %d lần", c.ten, n)
		}
		s, f := mk()
		_, err = s.DeleteProjectFor(kdCtx(), kdStaff(), "DA")
		if del := strings.Contains(mustJSON(t, f.log), `"DeleteProject"`); c.hid != (err != nil && err.Error() == msgXoaDuAnAn && !del) {
			t.Errorf("%s: xoá dự án: %v (đã xoá %v)", c.ten, err, del)
		}
	}
}

// khuatCatalog: danh mục kèm sản phẩm kho Dezon bị Ẩn với người xem (chỉ định cho đồng nghiệp).
type khuatCatalog struct {
	*stubCatalog
	an []any
}

func (k khuatCatalog) HiddenShared(context.Context) ([]any, error) { return k.an, nil }

// Dòng chỉ có mã (không spId) của sản phẩm chỉ định cho đồng nghiệp chịu mức theo thương hiệu; mã đã có trong danh mục thì theo danh mục.
func TestNccSanPhamChiDinhChoDongNghiep(t *testing.T) {
	s, _ := nccSvc(t, `[]`)
	s.catalog = khuatCatalog{s.catalog.(*stubCatalog), jsval.AsArray(mustDecode(t, `[{"recordId":"d1","ma":"DZ1","thuongHieu":"TH-B","spChung":true},`+
		`{"recordId":"d2","ma":"DZ2","thuongHieu":"TH-A","spChung":true},{"recordId":"d3","ma":"M3","thuongHieu":"TH-C","spChung":true}]`))}
	v := owFixView(t, s)
	for ma, want := range map[string]bool{"dz1": true, "DZ2": false, "M3": false, "GO-TAY": false} {
		if got := v.lineHid(omap.Of("maSP", ma, "ten", "Hàng")); got != want {
			t.Errorf("mã %s: ẩn = %v, muốn %v", ma, got, want)
		}
	}
}
