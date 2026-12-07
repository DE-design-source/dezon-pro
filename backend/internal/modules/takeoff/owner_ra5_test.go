package takeoff

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Rà đợt 5: "sản phẩm mồi", bỏ extra.spId bằng cách gửi extra, nhân bản mang giá sang định danh khác, dời / xoá dòng bị ẩn.

// rowAfter: dòng FindLine của f sau khi áp patch UpdateLine vừa gửi (repo giả không lưu), dạng lineToObj.
func rowAfter(t *testing.T, f *fakeRepo) *omap.Map {
	t.Helper()
	row := jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]).Clone()
	omap.Assign(row, sent(t, f, "UpdateLine"))
	return lineToObj(row)
}

// addDecoy: sản phẩm cùng mã M1 do chính người xem (an) tạo, khớp hẳn tên / thông số của dòng l.
func addDecoy(s *Service, l *omap.Map) {
	sv := s.saver.(*catSaver)
	sv.products = append(sv.products, omap.Of("recordId", 9.0, "ma", "M1", "ten", l.Val("ten"), "moTa", l.Val("moTa"),
		"kichThuoc", l.Val("kichThuoc"), "thuongHieu", l.Val("thuongHieu"), "nguoiTao", "an"))
}

func lo(t *testing.T, s *Service, l *omap.Map) {
	t.Helper()
	ls, err := s.VisibleLines(context.Background(), scopeActor(), []any{l})
	if err != nil {
		t.Fatal(err)
	}
	if r := jsval.AsMap(ls[0]); r.Val("donGiaVon") != 0.0 || r.Val("chietKhau") != 0.0 || r.Val("donGiaBan") != 0.0 || !r.Has("_an") {
		t.Errorf("LỘ số của binh: %s", vals(r, "donGiaVon", "chietKhau", "donGiaBan"))
	}
}

// Đổi tên dòng bị ẩn rồi tạo sản phẩm mồi cùng mã khớp hẳn tên mới: mã nhiều chủ luôn lấy hợp mọi chủ -> dòng vẫn ẩn.
func TestOwnerDecoyProduct(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	s, f := ownerSvc(t, binh, lineRow)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("ten", "Đèn Z")); err != nil {
		t.Fatal(err)
	}
	l := rowAfter(t, f)
	addDecoy(s, l)
	lo(t, s, l)
}

// Dòng có extra.spId của binh: gửi extra không có spId (không đổi mã, không recordId) -> máy chủ giữ spId đang lưu; mồi vẫn không mở.
func TestOwnerDecoyKeepSpID(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	s, f := ownerSvc(t, binh, lineRowSp2)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("ten", "Đèn Z", "extra", omap.Of("nganh", "DL", "tienDo", "x"))); err != nil {
		t.Fatal(err)
	}
	l := rowAfter(t, f)
	if ex := jsval.AsMap(l.Val("extra")); jsval.S(ex.Val("spId")) != "2" || ex.Val("tienDo") != "x" {
		t.Errorf("bỏ được extra.spId: %s", mustJSON(t, ex))
	}
	addDecoy(s, l)
	lo(t, s, l)

	// không có luật: gửi extra thế nào ghi thế đó (như cũ)
	s, f = ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}}, lineRowSp2)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("extra", omap.Of("nganh", "DL"))); err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, sent(t, f, "UpdateLine").Val("extra")); got != `{"nganh":"DL"}` {
		t.Errorf("không có luật: %s", got)
	}
}

// extra.spId trỏ sản phẩm khác mã của dòng: hợp chủ sản phẩm đó với mọi chủ của mã dòng; cùng mã: theo đúng sản phẩm đó.
func TestOwnerSpIDOtherCode(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	for _, c := range []struct {
		name, ma string
		hidden   bool
	}{{"spId mã M9, dòng mã M1 (có binh)", "M1", true}, {"spId mã M9, dòng mã M9", "M9", false}} {
		row := strings.NewReplacer(`"ma_sp":"M1"`, `"ma_sp":"`+c.ma+`"`, `"extra":{"nganh":"DL"`, `"extra":{"spId":"9","nganh":"DL"`).Replace(lineRow)
		s, _ := ownerSvc(t, binh, row)
		sv := s.saver.(*catSaver)
		sv.products = append(sv.products, omap.Of("recordId", 9.0, "ma", "M9", "ten", "Quạt", "nguoiTao", "chi"))
		ls, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		if got := jsval.AsMap(ls[0]).Has("_an"); got != c.hidden {
			t.Errorf("%s: ẩn = %v", c.name, got)
		}
	}
}

// Người không có luật theo chủ (chỉ bị ẩn von / giaNCC) nhân bản dòng của binh với tên / spId của chi: dòng mới mang định danh
// của dòng nguồn, nên người bị bỏ xem giá của binh đọc vẫn bị ẩn.
func TestOwnerCloneOtherIdent(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	c := ownerAccess{itemAccess: itemAccess{tabs: "*", hide: "von giaNCC"}}
	s, f := ownerSvc(t, c, lineRow)
	if _, err := s.AddLineFor(ctx, a, "DA", omap.Of("maDA", "DA", "thanhTienBan", 2200.0, "ma", "M1", "ten", "Đèn khác",
		"donGiaVon", 0.0, "chietKhau", 0.0, "donGiaBan", 1100.0, "extra", omap.Of("spId", "1")), 2.0); err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "InsertLine")
	if got := vals(p, "ma_sp", "ten_sp", "gia_ban_le", "ck_dai_ly_pct"); got != "ma_sp=M1 ten_sp=Đèn gia_ban_le=1000 ck_dai_ly_pct=30" ||
		jsval.AsMap(p.Val("extra")).Has("spId") {
		t.Errorf("nhân bản: %s extra %s", got, mustJSON(t, p.Val("extra")))
	}
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	s2, _ := ownerSvc(t, binh, lineRow)
	lo(t, s2, lineToObj(p))
}

// Dòng bị ẩn theo người tạo: không dời hạng mục, không đổi nhà cung cấp / thương hiệu, không xoá (403); gửi lại giá trị đang lưu
// được. Dòng không bị ẩn / người không có luật: như cũ.
func TestOwnerHiddenMove(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	for _, k := range []string{"nhom", "ncc", "thuongHieu"} {
		s, f := ownerSvc(t, binh, lineRow)
		if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of(k, "khác")); err == nil || err.Error() != msgAnDoi || nCalls(f, "UpdateLine") != 0 {
			t.Errorf("đổi %s dòng bị ẩn phải từ chối: %v", k, err)
		}
	}
	s, f := ownerSvc(t, binh, lineRow)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("nhom", "3.2", "ncc", "", "thuongHieu", "", "ghiChu", "g")); err != nil || nCalls(f, "UpdateLine") != 1 {
		t.Errorf("gửi lại giá trị đang lưu: %v", err)
	}
	for _, c := range []struct {
		name string
		acc  ownerAccess
		row  string
	}{
		{"dòng không bị ẩn", ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"chi": "gia_ban_le:view"}}, lineRowSp2},
		{"không có luật", ownerAccess{itemAccess: itemAccess{tabs: "*"}}, lineRow},
	} {
		s, f := ownerSvc(t, c.acc, c.row)
		if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("nhom", "3.3", "ncc", "Y")); err != nil || vals(sent(t, f, "UpdateLine"), "nhom", "nha_cung_cap") != "nhom=3.3 nha_cung_cap=Y" {
			t.Errorf("%s: dời phải được: %v", c.name, err)
		}
		if _, err := s.DeleteLineFor(ctx, a, "7"); err != nil || nCalls(f, "DeleteLine") != 1 {
			t.Errorf("%s: xoá phải được: %v", c.name, err)
		}
	}
}
