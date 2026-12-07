package takeoff

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Chọn sản phẩm / nhân bản dòng của người có luật theo người tạo: giá máy chủ điền phải lấy theo đúng định danh được lưu.

// lineRowSp2: như lineRow nhưng extra.spId = 2 (sản phẩm của binh).
var lineRowSp2 = strings.Replace(lineRow, `"extra":{"nganh":"DL"`, `"extra":{"spId":"2","nganh":"DL"`, 1)

// Dòng có extra.spId = sản phẩm thấy giá (chi), chọn lại cùng mã M1 với tên của sản phẩm bị ẩn (binh) mà không gửi recordId:
// nguồn lưu vẫn là spId 1 nên máy chủ không được điền giá của binh (trước đây ghi 2000 rồi trả nguyên, không "_an").
func TestOwnerPickSameCode(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	s, f := ownerSvc(t, binh, lineRowSp)
	r, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0))
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "UpdateLine")
	if got := vals(p, "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=0 ck_dai_ly_pct=0 gia_ban=0" {
		t.Errorf("ghi giá của sản phẩm bị ẩn dưới nguồn thấy giá: %s", got)
	}
	if r.Val("donGiaVon") == 2000.0 || r.Val("donGiaBan") == 2000.0 || r.Val("chietKhau") == 40.0 {
		t.Errorf("lộ giá sản phẩm của binh: %s", mustJSON(t, r))
	}
}

// Thêm dòng recordId = sản phẩm thấy giá (chi) + ma M1: không điền giá, lưu ma M1 + extra.spId 1 (bước chuẩn bị của ca trên).
func TestOwnerAddKeepsSpID(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	s, f := ownerSvc(t, binh, lineRow)
	if _, err := s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn", "donGiaVon", 1.0, "donGiaBan", 1.0), 1.0); err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "InsertLine")
	if got := vals(p, "ma_sp", "gia_ban_le"); got != "ma_sp=M1 gia_ban_le=1" || jsval.S(jsval.AsMap(p.Val("extra")).Val("spId")) != "1" {
		t.Errorf("lưu: %s extra=%s", got, mustJSON(t, p.Val("extra")))
	}
}

// Dòng đang ẩn (spId 2 của binh) chọn lại cùng mã với tên của sản phẩm khác chủ (chi): định danh lưu vẫn spId 2, giá điền theo
// đúng sản phẩm đó - không ghi giá của chi dưới định danh của binh (người chỉ có luật với chi sẽ thấy).
func TestOwnerPickHiddenLine(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	s, f := ownerSvc(t, binh, lineRowSp2)
	r, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "ten", "Đèn khác", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0))
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "UpdateLine")
	if got := vals(p, "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("giá điền khác nguồn lưu: %s", got)
	}
	if !r.Has("_an") || r.Val("donGiaVon") != 0.0 {
		t.Errorf("trả về: %s", mustJSON(t, r))
	}
	// người chỉ có luật với chi đọc lại dòng: không thấy số của chi
	cur := omap.Assign(jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]).Clone(), p)
	s2, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"chi": "gia_ban_le:view"}}, lineRowSp2)
	ls, err := s2.VisibleLines(ctx, a, []any{lineToObj(cur)})
	if err != nil {
		t.Fatal(err)
	}
	if l := jsval.AsMap(ls[0]); l.Val("donGiaVon") == 900.0 || l.Val("donGiaBan") == 900.0 {
		t.Errorf("lộ giá của chi: %s", mustJSON(t, l))
	}
}

// srcCheck: giá vừa điền từ sản phẩm bị ẩn theo chủ mà dòng sau khi sửa không còn bị ẩn -> 403.
func TestOwnerSrcCheck(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	s, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}, lineRow)
	ow, err := s.ownerOf(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	sp, err := s.findProduct(ctx, "2", nil, nil)
	if err != nil || sp == nil {
		t.Fatal(sp, err)
	}
	chi := omap.Of("maSP", "M1", "ten", "Đèn khác", "extra", omap.Of("spId", "1"))
	if err := ow.srcCheck(chi, priceFill{sp, ownerAll}); err == nil || err.Error() != msgSrcLechSua {
		t.Errorf("nguồn lệch phải 403: %v", err)
	}
	binh := omap.Of("maSP", "M1", "ten", "Đèn", "extra", omap.Of("spId", "2"))
	if err := ow.srcCheck(binh, priceFill{sp, ownerAll}); err != nil {
		t.Errorf("cùng nguồn: %v", err)
	}
	if err := ow.srcCheck(chi, priceFill{}); err != nil {
		t.Errorf("không điền gì: %v", err)
	}
	var none *ownerView
	if err := none.srcCheck(chi, priceFill{sp, ownerAll}); err != nil {
		t.Errorf("không có luật: %v", err)
	}
}

// catOwnerAccess: phân quyền thật (kể cả theo hạng mục) + luật theo người tạo giả.
type catOwnerAccess struct {
	legacyAccess
	rules fakeOwner
}

func (o catOwnerAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if o.rules == nil {
		return nil, nil
	}
	return o.rules, nil
}

// catOwnRow: dòng ở 3.1.1 (catCats: bỏ xem giá bán lẻ) mã M1 "Đèn" (theo mã + tên: sản phẩm của binh); extra thêm vào sau.
const catOwnRow = `{"id":8,"ma_du_an":"DA","sort_no":2,"stt":"2","nhom":"3.1.1","ma_sp":"M1","ten_sp":"Đèn","so_luong":2,"gia_ban_le":1000,` +
	`"ck_dai_ly_pct":30,"loi_nhuan_pct":10,"gia_dai_ly":700,"gia_ban":1100,"don_gia":1100,"thanh_tien":2200,"ghi_chu":"g8"%s}`

// catOwnerSvc: dịch vụ có 1 dòng row (FindLine = ListLines), danh mục + công tác như ownerSvc, quyền hạng mục catCats.
func catOwnerSvc(t *testing.T, rules fakeOwner, row string) (*Service, *fakeRepo) {
	t.Helper()
	v, err := omap.DecodeString("[" + row + "]")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRepo{ret: omap.Of("FindLine", v, "ListLines", v)}
	sv := &catSaver{products: []any{
		omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn khác", "giaBanLe", 900.0, "ckDaiLy", 20.0, "donGiaVon", 720.0, "donGiaBan", 720.0, "nguoiTao", "chi"),
		omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "giaBanLe", 2000.0, "ckDaiLy", 40.0, "donGiaVon", 1200.0, "donGiaBan", 1200.0, "nguoiTao", "Binh"),
	}}
	acc := catOwnerAccess{legacyAccess{grant: catGrant(t, ","+catCats)}, rules}
	return New(Deps{Repo: f, Perms: stubPerms{}, Saver: sv, Access: acc, WorkItems: ownerWorks()}), f
}

// Quyền hạng mục: chọn sản phẩm có recordId thì giá bị đặt rỗng lấy theo đúng biến thể đó, không theo mã + độ giống tên.
func TestCatPickRecordID(t *testing.T) {
	ctx, a := context.Background(), catActor()
	s, f := catSvc(t, legacyAccess{grant: catGrant(t, ","+catCats)}, catRow8)
	s.saver = &catSaver{products: []any{
		omap.Of("recordId", 1.0, "ma", "P1", "ten", "Gạch", "giaBanLe", 777.0, "ckDaiLy", 0.0),
		omap.Of("recordId", 2.0, "ma", "P1", "ten", "Gạch", "giaBanLe", 888.0, "ckDaiLy", 0.0),
	}}
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("maSP", "P1", "recordId", "2", "ten", "Gạch", "donGiaVon", 0.0, "donGiaBan", 0.0)); err != nil {
		t.Fatal(err)
	}
	if p := sent(t, f, "UpdateLine"); p.Val("gia_ban_le") != 888.0 {
		t.Errorf("giá theo recordId: %s", mustJSON(t, p))
	}
}

// Quyền hạng mục + theo người tạo: chọn lại cùng mã trên dòng spId 1 (chi) với tên sản phẩm của binh - trường giá bị đặt rỗng
// theo hạng mục lấy theo nguồn được lưu (chi), không theo f (binh).
func TestCatOwnerPick(t *testing.T) {
	ctx, a := context.Background(), catActor()
	row := strings.Replace(catOwnRow, "%s", `,"extra":{"spId":"1"}`, 1)
	s, f := catOwnerSvc(t, fakeOwner{"binh": "gia_ban_le:view"}, row)
	if _, err := s.UpdateLineFor(ctx, a, "8", omap.Of("maSP", "M1", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0)); err != nil {
		t.Fatal(err)
	}
	if p := sent(t, f, "UpdateLine"); p.Val("gia_ban_le") != 900.0 {
		t.Errorf("giá bán lẻ phải theo nguồn lưu (chi 900): %s", mustJSON(t, p))
	}
}

// Quyền hạng mục + theo người tạo: nhân bản dòng (chép trường bị đặt rỗng từ dòng nguồn) mang nguồn của dòng nguồn; đổi tên sang
// biến thể thấy giá mà số chép từ nguồn bị ẩn -> 403, không ghi.
func TestCatOwnerAddCopy(t *testing.T) {
	ctx, a := context.Background(), catActor()
	binh := fakeOwner{"binh": "gia_ban_le:view"}
	clone := func(ten string) *omap.Map {
		return omap.Of("maDA", "DA", "nhom", "3.1.1", "ma", "M1", "maSP", "M1", "ten", ten, "stt", 2.0, "soLuong", 2.0,
			"donGiaVon", 0.0, "chietKhau", 30.0, "lnPct", 10.0, "donGiaBan", 1100.0, "thanhTienBan", 2200.0)
	}

	// dòng nguồn của binh (theo mã + tên "Đèn"), bản sao đổi tên "Đèn khác" (chi): định danh lấy theo dòng nguồn, dòng còn bị ẩn
	s, f := catOwnerSvc(t, binh, strings.Replace(catOwnRow, "%s", "", 1))
	r, err := s.AddLineFor(ctx, a, "DA", clone("Đèn khác"), 2.0)
	if err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "ten_sp", "gia_ban_le"); got != "ten_sp=Đèn gia_ban_le=1000" || !r.Has("_an") {
		t.Errorf("bản sao tên lệch: %s, trả %s", got, mustJSON(t, r))
	}

	// dòng nguồn spId 1 (chi): bản sao mang extra.spId 1, chép giá bán lẻ
	s, f = catOwnerSvc(t, binh, strings.Replace(catOwnRow, "%s", `,"extra":{"spId":"1"}`, 1))
	if _, err = s.AddLineFor(ctx, a, "DA", clone("Đèn khác"), 2.0); err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "InsertLine")
	if p.Val("gia_ban_le") != 1000.0 || jsval.S(jsval.AsMap(p.Val("extra")).Val("spId")) != "1" {
		t.Errorf("bản sao cùng nguồn: %s", mustJSON(t, p))
	}

	// không có luật theo người tạo: như cũ (chép giá, không đụng extra)
	s, f = catOwnerSvc(t, nil, strings.Replace(catOwnRow, "%s", "", 1))
	if _, err = s.AddLineFor(ctx, a, "DA", clone("Đèn khác"), 2.0); err != nil {
		t.Fatal(err)
	}
	if p = sent(t, f, "InsertLine"); p.Val("gia_ban_le") != 1000.0 || jsval.Truthy(p.Val("extra")) {
		t.Errorf("không có luật: %s", mustJSON(t, p))
	}
}
