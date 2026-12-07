package projects

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Rà đợt 7: nguồn công tác đã xoá khỏi thư viện (mơ hồ -> đóng), chủ sản phẩm theo spId khác mã, xoá dự án có dữ liệu bị ẩn.

// ra7Works: owFixWorks sau khi sửa công tác wb ("Xây" của b): bỏ (xoá) hoặc đổi tên (giữ id).
func ra7Works(t *testing.T, xoa bool) owWorks {
	var out []any
	for _, x := range jsval.AsArray(mustDecode(t, owFixWorks)) {
		m := jsval.AsMap(x)
		if m.Val("id") == "wb" {
			if xoa {
				continue
			}
			m.Set("ten", "Xây mới")
		}
		out = append(out, m)
	}
	return owWorks{out}
}

// TestRA7PTCongTacDoiTen: Phần thô "Xây" lấy từ công tác wb của b (ẩn giá nhà thầu). Công tác bị đổi tên (giữ id) hoặc xoá khỏi
// thư viện -> mục Phần thô vẫn bị ẩn (ctId không còn: mơ hồ -> ẩn cả nhóm giá nhà thầu lẫn đơn giá). Mục cũ không có ctId chỉ tra
// được theo tên + đơn vị (không có cờ nguồn công tác nào khác): còn tên thì ẩn.
func TestRA7PTCongTacDoiTen(t *testing.T) {
	for _, c := range []struct {
		ten, pt string
		works   func() owWorks
		dg      bool // đơn giá cũng bị ẩn
	}{
		{"còn công tác", `"ctId":"wb",`, nil, false},
		{"đổi tên công tác", `"ctId":"wb",`, func() owWorks { return ra7Works(t, false) }, false},
		{"xoá công tác", `"ctId":"wb",`, func() owWorks { return ra7Works(t, true) }, true},
		{"mục cũ không ctId, còn tên", ``, nil, false},
	} {
		pt := `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2",` + c.pt + `"kl":2,"dg":100,"dgnt":60,"giaNCC":70,"ckNT":10,"mkPct":66.67}]}]`
		s, _ := owFixSvc(t, owAcc(), `[]`, "phanTho", pt)
		if c.works != nil {
			s.works = c.works()
		}
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		it := owPTItem(t, r.Val("phanTho"), "Xây")
		if jsval.ToString(it.Val("dgnt")) != "0" || jsval.ToString(it.Val("giaNCC")) != "0" || !it.Has("_an") {
			t.Errorf("%s: LỘ giá nhà thầu của b: %s", c.ten, mustJSON(t, it))
		}
		if c.dg && jsval.ToString(it.Val("dg")) != "0" {
			t.Errorf("%s: công tác đã xoá phải ẩn cả đơn giá: %s", c.ten, mustJSON(t, it))
		}
	}
}

// TestRA7CtLost: dòng bóc tách / bản chụp có extra.ctId và hạng mục diện tích có ctId trỏ công tác đã xoá -> bị ẩn với người có luật.
func TestRA7CtLost(t *testing.T) {
	s, _ := owFixSvc(t, owAcc(), `[]`)
	s.works = ra7Works(t, true)
	v := owFixView(t, s)
	if !v.lineHid(omap.Of("ten", "Xây tường", "dvt", "m2", "extra", omap.Of("ctId", "wb"))) {
		t.Error("dòng có ctId đã xoá phải bị ẩn")
	}
	if v.lineHid(omap.Of("ten", "Trát", "dvt", "m2", "extra", omap.Of("ctId", "wc"))) {
		t.Error("dòng của công tác c (không bị ẩn) không được ẩn")
	}
	area := func(ctID, itemCt string) *omap.Map {
		return omap.Of("t", "Sơn", "mode", "area", "up", 50.0, "ctId", ctID, "items", []any{omap.Of("n", "Sơn tường", "dvt", "m2", "ctId", itemCt)})
	}
	if !v.secHid(area("wb", "wc"), false) || !v.secHid(area("wc", "wb"), false) {
		t.Error("hạng mục diện tích có công tác nguồn đã xoá phải ẩn up")
	}
	if v.secHid(area("wc", "wc"), false) {
		t.Error("hạng mục diện tích của c không được ẩn up")
	}
}

// TestRA7LineOwnersSpIDKhacMa: spId trỏ sản phẩm còn tồn tại nhưng khác mã của dòng -> hợp thêm chủ của mã (như takeoff).
func TestRA7LineOwnersSpIDKhacMa(t *testing.T) {
	s, _ := owFixSvc(t, owAcc(), `[]`)
	v := owFixView(t, s)
	l := omap.Of("maSP", "MX", "ten", "X2", "extra", omap.Of("spId", "p2"))
	if os, found := v.lineOwners(l); !found || mustJSON(t, ownerUsers(os)) != `["c","b"]` {
		t.Errorf("chủ = %v (found %v), muốn [c b]", os, found)
	}
	if !v.lineHid(l) {
		t.Error("dòng mã MX (có b) phải bị ẩn dù spId trỏ sản phẩm của c")
	}
	if os, _ := v.lineOwners(omap.Of("maSP", "M2", "extra", omap.Of("spId", "p2"))); mustJSON(t, ownerUsers(os)) != `["c"]` {
		t.Errorf("spId đúng mã phải chắc chủ c: %v", os)
	}
}

// TestRA7XoaDuAn: người có luật xoá dự án có dòng bóc tách / Phần thô bị ẩn giá -> 403, không xoá gì (đơn mua hàng, phiếu đề xuất
// không xoá theo dự án: hết dòng thì phiếu thanh toán thôi ẩn). Không có dữ liệu bị ẩn, hoặc người không có luật: xoá như cũ.
func TestRA7XoaDuAn(t *testing.T) {
	const lineB = `[{"lineId":"1","maSP":"M1","ncc":"X","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}}]`
	const lineC = `[{"lineId":"2","maSP":"M2","ncc":"X","soLuong":1,"donGiaVon":500}]`
	const ptB = `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","ctId":"wb","kl":1,"dg":100,"dgnt":60}]}]`
	noRule := ownAccess{itemAccess: itemAccess{tabs: "*"}}
	for _, c := range []struct {
		ten   string
		acc   ownAccess
		lines string
		kv    []string
		cam   bool
	}{
		{"dòng bị ẩn", owAcc(), lineB, nil, true},
		{"Phần thô bị ẩn", owAcc(), lineC, []string{"phanTho", ptB}, true},
		{"không có gì bị ẩn", owAcc(), lineC, nil, false},
		{"không có luật", noRule, lineB, []string{"phanTho", ptB}, false},
	} {
		s, f := owFixSvc(t, c.acc, c.lines, c.kv...)
		_, err := s.DeleteProjectFor(kdCtx(), kdStaff(), "DA")
		xoa := strings.Contains(mustJSON(t, f.log), `"DeleteProject"`)
		if c.cam {
			if err == nil || err.Error() != msgXoaDuAnAn || xoa {
				t.Errorf("%s: err = %v, đã xoá = %v; muốn 403 %q, không xoá", c.ten, err, xoa, msgXoaDuAnAn)
			}
		} else if err != nil || !xoa {
			t.Errorf("%s: err = %v, đã xoá = %v; muốn xoá như cũ", c.ten, err, xoa)
		}
	}
}
