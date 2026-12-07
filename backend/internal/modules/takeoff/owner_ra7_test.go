package takeoff

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ra7Line: dòng "Sơn tường" (m2) thêm từ công tác, giá nhà thầu của dung (500) đã chép vào dòng; extra = ex.
func ra7Line(ex string) string {
	return `[{"id":7,"ma_du_an":"DA","sort_no":3,"stt":"3","nhom":"3.2","ma_sp":"","ten_sp":"Sơn tường","dvt":"m2","so_luong":2,"gia_ban_le":500,` +
		`"ck_dai_ly_pct":0,"loi_nhuan_pct":60,"gia_dai_ly":500,"gia_ban":800,"don_gia":800,"thanh_tien":1600,"extra":` + ex + `}]`
}

// ra7Read: dòng của row sau VisibleLines với thư viện công tác list.
func ra7Read(t *testing.T, acc ownerAccess, row string, list []any) *omap.Map {
	t.Helper()
	s, f := ownerSvc(t, acc, row)
	s.works = &fakeWorks{list: list}
	ls, err := s.VisibleLines(context.Background(), scopeActor(), []any{lineToObj(jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]))})
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsMap(ls[0])
}

// RA7: dòng có extra.ctId mà công tác đã bị xoá khỏi thư viện -> không biết chủ (mơ hồ) -> người có luật bị ẩn cả nhóm giá công tác
// (trước đây: hết ẩn, donGiaVon = giá nhà thầu của dung). Người không có luật: như cũ.
func TestRA7DongMatCongTac(t *testing.T) {
	dung := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDgnt:view"}}
	khac := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"em": "gia_ban_le:view"}}
	row := ra7Line(`{"ctId":"c1"}`)
	for _, c := range []struct {
		ten  string
		acc  ownerAccess
		list []any
		an   string
	}{
		{"công tác còn", dung, ownerWorks().list, `["donGiaVon","chietKhau","lnPct","giamGiaNcc","thanhTienVon"]`},
		{"công tác đã xoá", dung, ownerWorks().list[1:], `["donGiaVon","chietKhau","lnPct","donGiaBan","donGia","giamGiaNcc","thanhTienVon","thanhTienBan"]`},
		{"công tác đã xoá, luật với chủ khác: vẫn đóng", khac, ownerWorks().list[1:], `["donGiaVon","chietKhau","lnPct","donGiaBan","donGia","giamGiaNcc","thanhTienVon","thanhTienBan"]`},
		{"công tác còn, luật với chủ khác: không ẩn", khac, ownerWorks().list, ``},
		{"không có luật: không ẩn", ownerAccess{itemAccess: itemAccess{tabs: "*"}}, ownerWorks().list[1:], ``},
	} {
		l := ra7Read(t, c.acc, row, c.list)
		got := ""
		if l.Has("_an") {
			got = mustJSON(t, l.Val("_an"))
		}
		if got != c.an {
			t.Errorf("%s: _an = %s, muốn %s (%s)", c.ten, got, c.an, vals(l, "donGiaVon", "donGiaBan"))
		}
		if c.an != "" && jsval.ToString(l.Val("donGiaVon")) != "0" {
			t.Errorf("%s: LỘ giá nhà thầu của dung: %s", c.ten, vals(l, "donGiaVon"))
		}
	}
}

// RA7: công tác c1 của dung đổi tên (giữ id). Dòng có extra.ctId vẫn tìm đúng chủ theo id -> còn ẩn. Dòng cũ không có ctId tra theo
// tên + đơn vị: còn tên thì ẩn; sau khi đổi tên dòng không còn cờ nguồn công tác nào (giống dòng tự nhập) nên không đóng được ở phía
// đọc - estimates chặn người có luật đổi tên / xoá công tác bị ẩn giá.
func TestRA7DongCongTacDoiTen(t *testing.T) {
	dung := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDgnt:view"}}
	doiTen := append([]any{omap.Of("id", "c1", "ten", "Sơn khác", "dvt", "m2", "dgnt", 500.0, "dg", 800.0, "nguoiTao", "dung")}, ownerWorks().list[1:]...)
	for _, c := range []struct {
		ten, ex string
		list    []any
	}{
		{"không ctId, công tác giữ tên", `{}`, ownerWorks().list},
		{"có ctId, công tác đổi tên", `{"ctId":"c1"}`, doiTen},
	} {
		l := ra7Read(t, dung, ra7Line(c.ex), c.list)
		if !l.Has("_an") || jsval.ToString(l.Val("donGiaVon")) != "0" {
			t.Errorf("%s: LỘ giá nhà thầu của dung: %s _an=%v", c.ten, vals(l, "donGiaVon"), l.Has("_an"))
		}
	}
}

// RA7: dòng có ctId đã mất (thư viện không còn công tác nào cùng tên) bị ẩn với người có luật -> không đổi nhà cung cấp / nguồn được
// (như dòng bị ẩn theo chủ: dòng hết ẩn thì kế hoạch / phiếu thanh toán thôi ẩn).
func TestRA7DongMatCongTacGhi(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	dung := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDgnt:view"}}
	for _, c := range []struct {
		f   *omap.Map
		msg string
	}{
		{omap.Of("ncc", "NCC khác"), msgAnDoi},
		{omap.Of("extra", omap.Of("ctId", "c2")), msgAnDoiNguon},
	} {
		s, _ := ownerSvc(t, dung, ra7Line(`{"ctId":"c1"}`))
		s.works = &fakeWorks{list: ownerWorks().list[1:]}
		if _, err := s.UpdateLineFor(ctx, a, 7.0, c.f); err == nil || err.Error() != c.msg {
			t.Errorf("sửa %s dòng mất công tác: err = %v, muốn %q", mustJSON(t, c.f), err, c.msg)
		}
	}
}
