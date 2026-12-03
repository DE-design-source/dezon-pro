package takeoff

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo hạng mục (khoá "^" của grant, access/cats.go) trên dòng bóc tách: phân quyền thật của module access trên kho giả.

const (
	catRow7 = `{"id":7,"ma_du_an":"DA","sort_no":1,"nhom":"3.2","ma_sp":"M7","ten_sp":"Đèn","phong":"P1","so_luong":2,"gia_ban_le":1000,` +
		`"ck_dai_ly_pct":30,"loi_nhuan_pct":10,"gia_dai_ly":700,"gia_ban":1100,"don_gia":1100,"thanh_tien":2200,"ghi_chu":"g7"}`
	catRow8 = `{"id":8,"ma_du_an":"DA","sort_no":2,"nhom":"3.1.1","ma_sp":"M8","ten_sp":"Gạch","phong":"P2","so_luong":3,"gia_ban_le":500,` +
		`"ck_dai_ly_pct":10,"loi_nhuan_pct":20,"gia_dai_ly":450,"gia_ban":600,"don_gia":600,"thanh_tien":1800,"ghi_chu":"g8"}`
	// 3.2: ẩn dòng ở Bóc tách + Xuất báo giá; 3.1 (con 3.1.1 theo cha): bỏ xem giá bán lẻ + các cột tính từ giá vốn, ghi chú; bỏ sửa Phòng
	catEntry = `{"giaNCC":["view"],"giaDaiLy":["view"],"markup":["view"],"margin":["view"],"lnVnd":["view"],"ghiChu":["view"],"khuVuc":["edit"]}`
	catCats  = `"^":{"boc":{"3.2":{"*":["view"]},"3.1":` + catEntry + `},"export":{"3.2":{"*":["view"]},"3.1":` + catEntry + `}}`
)

func catGrant(t *testing.T, extra string) *omap.Map {
	t.Helper()
	v, err := omap.DecodeString(`{"qs":{"boc":["view","create","edit","delete"],"export":["view","edit"]` + extra + `}}`)
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsMap(v)
}

// catSvc: dịch vụ với 2 dòng (3.2, 3.1.1); find = dòng FindLine trả về.
func catSvc(t *testing.T, acc contracts.AccessChecker, find string) (*Service, *fakeRepo) {
	t.Helper()
	all, err := omap.DecodeString("[" + catRow7 + "," + catRow8 + "]")
	if err != nil {
		t.Fatal(err)
	}
	one, err := omap.DecodeString("[" + find + "]")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRepo{ret: omap.Of("ListLines", all, "FindLine", one)}
	return New(Deps{Repo: f, Perms: stubPerms{}, Saver: &stubSaver{}, Access: acc}), f
}

func catActor() *actor.Actor { return &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"} }

func logged(f *fakeRepo, m string) bool {
	for _, e := range f.log {
		if jsval.AsMap(e).Val("m") == m {
			return true
		}
	}
	return false
}

func lineByID(lines []any, id string) *omap.Map {
	for _, l := range lines {
		if m := jsval.AsMap(l); jsval.S(m.Val("lineId")) == id {
			return m
		}
	}
	return nil
}

func TestCatRead(t *testing.T) {
	ctx, a := context.Background(), catActor()
	s, _ := catSvc(t, legacyAccess{grant: catGrant(t, ","+catCats)}, catRow8)
	ls, err := s.GetLinesFor(ctx, a, "DA")
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != 1 || lineByID(ls, "8") == nil {
		t.Fatalf("dòng 3.2 bị ẩn ở mọi tab phải bỏ: %s", mustJSON(t, ls))
	}
	l := lineByID(ls, "8")
	// lnPct đi theo giá bán lẻ: giá bán + % lợi nhuận suy ra giá bán lẻ
	for k, want := range map[string]any{"donGiaVon": 0.0, "lnPct": 0.0, "thanhTienVon": 0.0, "ghiChu": "", "khuVuc": "P2", "chietKhau": 10.0,
		"soLuong": 3.0, "donGiaBan": 600.0, "thanhTienBan": 1800.0} {
		if got := l.Val(k); got != want {
			t.Errorf("%s = %v, muốn %v", k, got, want)
		}
	}

	// Mua hàng không đặt theo hạng mục: xem được tab là thấy mọi dòng, đủ trường
	s, _ = catSvc(t, legacyAccess{grant: catGrant(t, `,"muahang":["view"],`+catCats)}, catRow8)
	if ls, err = s.GetLinesFor(ctx, a, "DA"); err != nil || len(ls) != 2 || lineByID(ls, "8").Val("donGiaVon") != 500.0 {
		t.Errorf("có Mua hàng: %s %v", mustJSON(t, ls), err)
	}

	// Dự án: thấy dòng 3.2; ghi chú (Dự án không có cột này) chỉ rỗng ở dòng mà Bóc tách / Xuất báo giá thấy dòng và bỏ xem
	s, _ = catSvc(t, legacyAccess{grant: catGrant(t, `,"duan":["view"],`+catCats)}, catRow8)
	if ls, err = s.GetLinesFor(ctx, a, "DA"); err != nil || len(ls) != 2 {
		t.Fatalf("có Dự án: %s %v", mustJSON(t, ls), err)
	}
	if l7, l8 := lineByID(ls, "7"), lineByID(ls, "8"); l7.Val("ghiChu") != "g7" || l8.Val("ghiChu") != "" || l8.Val("donGiaVon") != 500.0 {
		t.Errorf("có Dự án: %s", mustJSON(t, ls))
	}

	// không đặt hạng mục: trả chính slice, không đổi gì
	s, _ = catSvc(t, legacyAccess{grant: catGrant(t, "")}, catRow8)
	full, _ := s.GetLines(ctx, "DA")
	if ls, err = s.GetLinesFor(ctx, a, "DA"); err != nil || mustJSON(t, ls) != mustJSON(t, full) {
		t.Errorf("không có hạng mục: %s %v", mustJSON(t, ls), err)
	}
}

// catErrAccess: đọc quyền hạng mục lỗi.
type catErrAccess struct{ legacyAccess }

var errCatRead = errors.New("đọc quyền lỗi")

func (catErrAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	return nil, errCatRead
}

func TestCatReadErr(t *testing.T) {
	ctx, a := context.Background(), catActor()
	s, f := catSvc(t, catErrAccess{legacyAccess{grant: catGrant(t, "")}}, catRow8)
	if _, err := s.GetLinesFor(ctx, a, "DA"); !errors.Is(err, errCatRead) {
		t.Errorf("đọc: %v", err)
	}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("soLuong", 1.0)); !errors.Is(err, errCatRead) || logged(f, "UpdateLine") {
		t.Errorf("sửa: %v", err)
	}
}

func TestCatWrite(t *testing.T) {
	ctx, a := context.Background(), catActor()
	acc := legacyAccess{grant: catGrant(t, ","+catCats)}
	msg := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}

	// dòng thuộc hạng mục bị ẩn ở mọi tab được sửa / xoá
	s, f := catSvc(t, acc, catRow7)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("soLuong", 1.0)); msg(err) != "Bạn chưa được cấp quyền Sửa hạng mục 3.2 ở QS" ||
		logged(f, "UpdateLine") {
		t.Errorf("sửa dòng ẩn: %v", err)
	}
	if _, err := s.DeleteLineFor(ctx, a, "7"); msg(err) != "Bạn chưa được cấp quyền Xoá hạng mục 3.2 ở QS" || logged(f, "DeleteLine") {
		t.Errorf("xoá dòng ẩn: %v", err)
	}
	if _, err := s.AddLineFor(ctx, a, "DA", omap.Of("ten", "X", "nhom", "3.2.5"), 1.0); msg(err) != "Bạn chưa được cấp quyền Thêm hạng mục 3.2.5 ở QS" {
		t.Errorf("thêm vào hạng mục ẩn: %v", err)
	}
	if _, err := s.AddBlankLineFor(ctx, a, "DA", omap.Of("nhom", "3.2")); msg(err) != "Bạn chưa được cấp quyền Thêm hạng mục 3.2 ở QS" ||
		logged(f, "InsertLine") {
		t.Errorf("thêm dòng trống vào hạng mục ẩn: %v", err)
	}
	r, err := s.AddLineFor(ctx, a, "DA", omap.Of("ten", "X", "nhom", "3.1", "donGiaVon", 100.0), 1.0)
	if err != nil || r.Val("donGiaVon") != 0.0 {
		t.Errorf("thêm vào hạng mục thấy được (trả về đã che giá): %v %v", mustJSON(t, r), err)
	}

	// dòng 3.1.1: trường bị đặt rỗng lúc đọc giữ bản đang lưu, trường bị bỏ sửa -> 403 trừ khi gửi lại giá trị cũ
	s, f = catSvc(t, acc, catRow8)
	r, err = s.UpdateLineFor(ctx, a, "8", omap.Of("donGiaVon", 5.0, "soLuong", 4.0, "ghiChu", "mới"))
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "UpdateLine")
	if p.Val("gia_ban_le") != 500.0 || p.Val("so_luong") != 4.0 || p.Has("ghi_chu") {
		t.Errorf("patch = %s", mustJSON(t, p))
	}
	if r.Val("donGiaVon") != 0.0 || r.Val("ghiChu") != "" {
		t.Errorf("trả về chưa che: %s", mustJSON(t, r))
	}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("khuVuc", "X")); msg(err) != "Bạn chưa được cấp quyền sửa Phòng ở QS" {
		t.Errorf("sửa cột bị bỏ sửa: %v", err)
	}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("khuVuc", "P2", "soLuong", 5.0)); err != nil {
		t.Errorf("gửi lại giá trị cũ: %v", err)
	}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("nhom", "3.2")); msg(err) != "Bạn chưa được cấp quyền Sửa hạng mục 3.2 ở QS" {
		t.Errorf("chuyển sang hạng mục ẩn: %v", err)
	}

	// Mua hàng sửa được (không đặt theo hạng mục): dòng 3.2 sửa được cột của Mua hàng, cột chỉ có ở Bóc tách / Xuất báo giá thì không
	s, _ = catSvc(t, legacyAccess{grant: catGrant(t, `,"muahang":["view","edit"],`+catCats)}, catRow7)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("giamGiaNcc", 3.0)); err != nil {
		t.Errorf("sửa qua Mua hàng: %v", err)
	}
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("soLuong", 1.0)); msg(err) != "Bạn chưa được cấp quyền sửa Số lượng ở QS" {
		t.Errorf("sửa cột không có ở Mua hàng: %v", err)
	}
}

// Nhân bản / hoàn tác xoá dòng có trường bị đặt rỗng: máy chủ điền lại theo dòng nguồn, không ghi 0 / "" đè số thật.
func TestCatAddCopy(t *testing.T) {
	ctx, a := context.Background(), catActor()
	s, f := catSvc(t, legacyAccess{grant: catGrant(t, ","+catCats)}, catRow8)
	if _, err := s.DeleteLineFor(ctx, a, "8"); err != nil {
		t.Fatal(err)
	}
	ls, err := s.GetLinesFor(ctx, a, "DA")
	if err != nil {
		t.Fatal(err)
	}
	cp := lineByID(ls, "8").Clone() // bản client có: giá bán lẻ, % lợi nhuận = 0, ghi chú = ""
	if _, err := s.AddLineFor(ctx, a, "DA", cp, cp.Val("soLuong")); err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "InsertLine")
	if p.Val("gia_ban_le") != 500.0 || p.Val("ghi_chu") != "g8" || p.Val("loi_nhuan_pct") != 20.0 || p.Val("so_luong") != 3.0 {
		t.Errorf("thêm lại = %s", mustJSON(t, p))
	}
	// thêm từ sản phẩm (không phải bản sao dòng): giữ nguyên payload
	if _, err := s.AddLineFor(ctx, a, "DA", omap.Of("ma", "M8", "ten", "Gạch", "nhom", "3.1.1", "donGiaVon", 0.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if p := sent(t, f, "InsertLine"); p.Val("gia_ban_le") != 0.0 {
		t.Errorf("thêm từ sản phẩm = %s", mustJSON(t, p))
	}
}

// Chọn sản phẩm khác cho dòng có giá bán lẻ bị bỏ sửa theo hạng mục: giá đi kèm sản phẩm được, tự gõ giá thì 403.
func TestCatPickProduct(t *testing.T) {
	ctx, a := context.Background(), catActor()
	cats := `"^":{"boc":{"3.1":{"giaNCC":["edit"]}},"export":{"3.1":{"giaNCC":["edit"]}}}`
	s, f := catSvc(t, legacyAccess{grant: catGrant(t, ","+cats)}, catRow8)
	s.saver = &catSaver{products: []any{omap.Of("recordId", 1.0, "ma", "P1", "ten", "Gạch", "giaBanLe", 777.0, "ckDaiLy", 0.0)}}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("maSP", "P1", "ten", "Gạch", "donGiaVon", 777.0, "donGiaBan", 777.0)); err != nil {
		t.Fatalf("chọn sản phẩm: %v", err)
	}
	if p := sent(t, f, "UpdateLine"); p.Val("gia_ban_le") != 777.0 {
		t.Errorf("patch = %s", mustJSON(t, p))
	}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("maSP", "P1", "ten", "Gạch", "donGiaVon", 778.0)); err == nil ||
		err.Error() != "Bạn chưa được cấp quyền sửa Giá bán lẻ ở QS" {
		t.Errorf("tự gõ giá: %v", err)
	}

	// giá bán lẻ bị bỏ xem (đặt rỗng): chọn sản phẩm thì máy chủ điền giá theo sản phẩm, không giữ giá cũ của dòng
	s, f = catSvc(t, legacyAccess{grant: catGrant(t, ","+catCats)}, catRow8)
	s.saver = &catSaver{products: []any{omap.Of("recordId", 1.0, "ma", "P1", "ten", "Gạch", "giaBanLe", 777.0, "ckDaiLy", 0.0)}}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("maSP", "P1", "ten", "Gạch", "donGiaVon", 0.0, "donGiaBan", 0.0)); err != nil {
		t.Fatal(err)
	}
	if p := sent(t, f, "UpdateLine"); p.Val("gia_ban_le") != 777.0 {
		t.Errorf("patch (giá bị che) = %s", mustJSON(t, p))
	}
}

// % lợi nhuận suy ra giá bán lẻ: hạng mục bỏ xem giá bán lẻ ở mọi tab sửa được % lợi nhuận thì không sửa % lợi nhuận được.
func TestCatLnPctLock(t *testing.T) {
	ctx, a := context.Background(), catActor()
	cats := `"^":{"boc":{"3.1":{"giaNCC":["view"]}},"export":{"3.1":{"giaNCC":["view"]}}}`
	s, f := catSvc(t, legacyAccess{grant: catGrant(t, ","+cats)}, catRow8)
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("lnPct", 25.0)); err == nil || err.Error() != "Bạn chưa được cấp quyền sửa Lợi nhuận dự kiến (%) ở QS" ||
		logged(f, "UpdateLine") {
		t.Errorf("sửa %% lợi nhuận: %v", err)
	}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("lnPct", 20.0, "soLuong", 4.0)); err != nil {
		t.Errorf("gửi lại %% lợi nhuận cũ: %v", err)
	}
	// hạng mục khác không bị bỏ: sửa được
	s, _ = catSvc(t, legacyAccess{grant: catGrant(t, ","+cats)}, catRow7)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("lnPct", 25.0)); err != nil {
		t.Errorf("hạng mục 3.2: %v", err)
	}
	// còn tab Chi phí sửa được và thấy giá bán lẻ: sửa được
	s, _ = catSvc(t, legacyAccess{grant: catGrant(t, `,"chiphi":["view","edit"],`+cats)}, catRow8)
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("lnPct", 25.0)); err != nil {
		t.Errorf("có Chi phí: %v", err)
	}
}
