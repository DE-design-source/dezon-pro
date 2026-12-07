package projects

import (
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Lỗ rà đợt 6 (TB): duplicateProject chép mọi dữ liệu rời trừ bgHist, kể cả mhPay (tien = pct x tổng đơn của nhà cung cấp lúc lưu,
// gồm dòng bị ẩn giá). Bản sao không chép dòng (boc:false) thì lúc đọc không còn dòng bị ẩn -> mhPay hiện nguyên, trừ các dòng đơn
// thấy được là ra thành tiền dòng bị ẩn. Người sao chép có luật theo người tạo + nguồn có dòng / Phần thô bị ẩn: không chép mhPay.

const owDupPay = `{"NCC1":[{"pct":50,"tien":900},{"pct":50,"tien":900}]}`

// owDupRows: dữ liệu rời DuplicateProject đã chèn cho bản sao (nil = không chèn gì).
func owDupRows(t *testing.T, f *fakeRepo) []*omap.Map {
	t.Helper()
	for _, x := range f.log {
		if m := x.(*omap.Map); m.Val("m") == "InsertProjDataRows" {
			a := jsval.AsArray(m.Val("a"))
			if len(a) == 0 {
				return nil
			}
			if rows, ok := a[0].([]*omap.Map); ok {
				return rows
			}
			var rows []*omap.Map
			for _, y := range jsval.AsArray(a[0]) {
				if r := jsval.AsMap(y); r != nil {
					rows = append(rows, r)
				}
			}
			return rows
		}
	}
	return nil
}

func owDupHasMh(rows []*omap.Map) bool {
	for _, r := range rows {
		if r.Val("khoa") == "mhPay" {
			return true
		}
	}
	return false
}

// owDup: sao chép dự án DA (dòng bóc tách lines, dữ liệu rời kv) bởi nhân viên có quyền acc, opts sao chép.
func owDup(t *testing.T, acc contracts.AccessChecker, lines string, opts *omap.Map, kv ...string) []*omap.Map {
	t.Helper()
	s, f := owFixSvc(t, acc, lines)
	var raw []any
	for i := 0; i+1 < len(kv); i += 2 {
		raw = append(raw, omap.Of("ma_da", "DA", "khoa", kv[i], "gia_tri", mustDecode(t, kv[i+1])))
	}
	f.ret.Set("FindProject", []any{omap.Of("ma_da", "DA", "ten_da", "X")}).Set("ListProjDataRaw", raw)
	if _, err := s.DuplicateProjectFor(kdCtx(), kdStaff(), "DA", opts); err != nil {
		t.Fatal(err)
	}
	return owDupRows(t, f)
}

func TestOwnerDupMhPay(t *testing.T) {
	anDong := `[{"lineId":"1","maSP":"M1","ncc":"NCC1","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}}]`
	thayDong := `[{"lineId":"2","maSP":"M2","ncc":"NCC1","soLuong":1,"donGiaVon":500,"extra":{"spId":"p2"}}]`
	ptAn := `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","ctId":"wb","kl":1,"dg":100,"dgnt":60}]}]`
	ptThay := `[{"t":"A","mode":"item","items":[{"n":"Trát","dvt":"m2","ctId":"wc","kl":1,"dg":50,"dgnt":30}]}]`
	khongLuat := ownAccess{itemAccess: itemAccess{tabs: "*"}}
	for _, c := range []struct {
		ten   string
		acc   contracts.AccessChecker
		lines string
		opts  *omap.Map
		kv    []string
		chep  bool
	}{
		{"có luật, dòng bị ẩn, không chép dòng", owAcc(), anDong, omap.Of("boc", false), []string{"mhPay", owDupPay}, false},
		{"có luật, dòng bị ẩn, chép dòng", owAcc(), anDong, nil, []string{"mhPay", owDupPay}, false},
		{"có luật, Phần thô bị ẩn", owAcc(), thayDong, omap.Of("boc", false), []string{"phanTho", ptAn, "mhPay", owDupPay}, false},
		{"có luật, không có gì bị ẩn", owAcc(), thayDong, omap.Of("boc", false), []string{"phanTho", ptThay, "mhPay", owDupPay}, true},
		{"không có luật", khongLuat, anDong, omap.Of("boc", false), []string{"phanTho", ptAn, "mhPay", owDupPay}, true},
	} {
		rows := owDup(t, c.acc, c.lines, c.opts, c.kv...)
		if got := owDupHasMh(rows); got != c.chep {
			t.Errorf("%s: chép mhPay = %v, muốn %v", c.ten, got, c.chep)
		}
		if len(c.kv) > 2 && len(rows) == 0 {
			t.Errorf("%s: phải vẫn chép các dữ liệu rời khác", c.ten)
		}
	}
}

// Ca "bản sao dự án không chép dòng" của TestRA6MhPaySauDoiMa: đọc bản sao (không có dòng bóc tách) không được ra mhPay gốc.
func TestOwnerDupMhPayDocBanSao(t *testing.T) {
	anDong := `[{"lineId":"1","maSP":"M1","ncc":"NCC1","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}}]`
	rows := owDup(t, owAcc(), anDong, omap.Of("boc", false), "mhPay", owDupPay, "ptVat", `8`)
	var kv []string
	for _, r := range rows {
		kv = append(kv, jsval.S(r.Val("khoa")), mustJSON(t, r.Val("gia_tri")))
	}
	s, _ := owFixSvc(t, owAcc(), `[]`, kv...)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA2")
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := r.Get("mhPay"); ok && mustJSON(t, v) == owDupPay {
		t.Errorf("bản sao lộ mhPay gốc: %s", mustJSON(t, v))
	}
}

// DuplicateProject (cổng cũ, không truyền actor): người sao chép lấy từ ctx.
func TestOwnerDupMhPayActorCtx(t *testing.T) {
	anDong := `[{"lineId":"1","maSP":"M1","ncc":"NCC1","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}}]`
	s, f := owFixSvc(t, owAcc(), anDong)
	f.ret.Set("FindProject", []any{omap.Of("ma_da", "DA", "ten_da", "X")}).
		Set("ListProjDataRaw", []any{omap.Of("ma_da", "DA", "khoa", "mhPay", "gia_tri", mustDecode(t, owDupPay))})
	if _, err := s.DuplicateProject(actor.With(kdCtx(), kdStaff()), "DA", omap.Of("boc", false)); err != nil {
		t.Fatal(err)
	}
	if owDupHasMh(owDupRows(t, f)) {
		t.Errorf("DuplicateProject (actor trong ctx) vẫn chép mhPay")
	}
}
