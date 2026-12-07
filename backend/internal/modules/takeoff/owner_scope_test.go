package takeoff

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeOwner: OwnerRules giả - deny["chủ"] = "mục:thao tác ..." bị bỏ (bỏ view = bỏ mọi thao tác). owner là khoá chủ (username
// hoặc contracts.OwnerKey của sản phẩm): luật theo người tạo chỉ xét phần username.
type fakeOwner map[string]string

func (f fakeOwner) Denied(_, owner, item, action string) bool {
	if action == "" {
		action = "view"
	}
	u := contracts.OwnerUser(owner)
	d := f[strings.ToLower(u)]
	return u != "" && (inList(d, item+":view") || inList(d, item+":"+action))
}
func (f fakeOwner) Has(owner string) bool {
	u := contracts.OwnerUser(owner)
	return u != "" && f[strings.ToLower(u)] != ""
}

// ownerAccess: itemAccess + OwnerChecker giả.
type ownerAccess struct {
	itemAccess
	rules fakeOwner
	err   error
}

func (o ownerAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if o.err != nil {
		return nil, o.err
	}
	if o.rules == nil {
		return nil, nil
	}
	return o.rules, nil
}

// fakeWorks: thư viện công tác giả (contracts.WorkItemLister).
type fakeWorks struct {
	list []any
	err  error
}

func (w *fakeWorks) CtList(context.Context) ([]any, error) { return w.list, w.err }

// ownerWorks: công tác c1 "Sơn tường" (m2) của dung; c2 / c3 "Trát" (m2) của dung / em (cùng tên + đơn vị: mơ hồ); c4 mã CT9 của em.
func ownerWorks() *fakeWorks {
	return &fakeWorks{list: []any{
		omap.Of("id", "c1", "ten", "Sơn tường\nchi tiết", "dvt", "m2", "dgnt", 500.0, "dg", 800.0, "nguoiTao", "dung"),
		omap.Of("id", "c2", "ten", "Trát", "dvt", "m2", "dgnt", 0.0, "dg", 300.0, "nguoiTao", "dung"),
		omap.Of("id", "c3", "ten", "Trát", "dvt", "m2", "dgnt", 0.0, "dg", 310.0, "nguoiTao", "em"),
		omap.Of("id", "c4", "ten", "Ốp", "dvt", "m2", "maSP", "CT9", "dgnt", 0.0, "dg", 90.0, "nguoiTao", "em"),
	}}
}

// ownerSvc: như scopeSvc, sản phẩm M1 "Đèn khác" (id 1) do chi tạo, M1 "Đèn" (id 2) do binh tạo; công tác: ownerWorks.
func ownerSvc(t *testing.T, acc ownerAccess, row string) (*Service, *fakeRepo) {
	t.Helper()
	v, err := omap.DecodeString(row)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRepo{ret: omap.Of("FindLine", v, "ListLines", v)}
	sv := &catSaver{products: []any{
		omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn khác", "giaBanLe", 900.0, "ckDaiLy", 20.0, "donGiaVon", 720.0, "donGiaBan", 720.0, "nguoiTao", "chi"),
		omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "giaBanLe", 2000.0, "ckDaiLy", 40.0, "donGiaVon", 1200.0, "donGiaBan", 1200.0, "nguoiTao", "Binh"),
	}}
	return New(Deps{Repo: f, Perms: stubPerms{}, Saver: sv, Access: acc, WorkItems: ownerWorks()}), f
}

// lineRowSp: như lineRow nhưng extra.spId = 1 (sản phẩm của chi).
var lineRowSp = strings.Replace(lineRow, `"extra":{"nganh":"DL"`, `"extra":{"spId":"1","nganh":"DL"`, 1)

func TestOwnerScopeRead(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	base, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}}, lineRow)
	plain, _ := base.GetLines(ctx, "DA")
	if r, err := base.VisibleLines(ctx, a, plain); err != nil || &r[0] != &plain[0] {
		t.Errorf("không có luật theo chủ phải trả chính slice: %v", err)
	}
	keys := strings.Join(plain[0].(*omap.Map).Keys(), ",")
	const an = `["donGiaVon","chietKhau","lnPct","donGiaBan","donGia","giamGiaNcc","thanhTienVon","thanhTienBan"]`
	// lineRowX: tên khác cả 2 biến thể M1 (chi, binh) - không chắc biến thể; lineRowZ: mã không có trong danh mục
	lineRowX := strings.Replace(lineRow, `"ten_sp":"Đèn"`, `"ten_sp":"Đèn X"`, 1)
	lineRowZ := strings.Replace(lineRow, `"ma_sp":"M1"`, `"ma_sp":"ZZ"`, 1)
	for _, c := range []struct {
		name, row string
		rules     fakeOwner
		hidden    bool
	}{
		{"theo mã, trùng mã nhiều chủ: hợp mọi chủ (binh)", lineRow, fakeOwner{"binh": "gia_ban_le:view"}, true},
		{"bỏ xem %CK cũng ẩn cả nhóm", lineRow, fakeOwner{"binh": "ck_dai_ly_pct:view"}, true},
		{"bỏ xem giá đại lý cũng ẩn cả nhóm", lineRow, fakeOwner{"binh": "giaDaiLy:view"}, true},
		{"chỉ bỏ sửa: vẫn thấy", lineRow, fakeOwner{"binh": "gia_ban_le:edit"}, false},
		{"mục khác: vẫn thấy giá", lineRow, fakeOwner{"binh": "ghi_chu:view"}, false},
		{"trùng mã nhiều chủ, tên khớp biến thể binh: vẫn hợp mọi chủ (chi)", lineRow, fakeOwner{"chi": "gia_ban_le:view"}, true},
		{"luật của chủ khác", lineRowSp2, fakeOwner{"chi": "gia_ban_le:view"}, false},
		{"extra.spId thắng mã", lineRowSp, fakeOwner{"chi": "gia_ban_le:view"}, true},
		{"extra.spId của chủ khác", lineRowSp, fakeOwner{"binh": "gia_ban_le:view"}, false},
		{"trùng mã nhiều chủ, không chắc biến thể: ẩn theo chi", lineRowX, fakeOwner{"chi": "gia_ban_le:view"}, true},
		{"trùng mã nhiều chủ, không chắc biến thể: ẩn theo binh", lineRowX, fakeOwner{"binh": "giaDaiLy:view"}, true},
		{"trùng mã nhiều chủ, không chắc biến thể: không ai bị ẩn", lineRowX, fakeOwner{"binh": "ghi_chu:view"}, false},
		{"không rõ chủ: không ẩn", lineRowZ, fakeOwner{"binh": "gia_ban_le:view", "chi": "gia_ban_le:view"}, false},
	} {
		s, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: c.rules}, c.row)
		r, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		l := r[0].(*omap.Map)
		got := vals(l, "donGiaVon", "chietKhau", "lnPct", "donGiaBan", "giamGiaNcc", "thanhTienVon", "thanhTienBan", "donGia")
		want := "donGiaVon=1000 chietKhau=30 lnPct=10 donGiaBan=1100 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=2200 donGia=1100"
		if c.hidden {
			want = "donGiaVon=0 chietKhau=0 lnPct=0 donGiaBan=0 giamGiaNcc=0 thanhTienVon=0 thanhTienBan=0 donGia=0"
		}
		if got != want {
			t.Errorf("%s:\n %s\n %s", c.name, got, want)
		}
		ks := strings.Join(l.Keys(), ",")
		if c.hidden {
			if ks != keys+",_an" || mustJSON(t, l.Val("_an")) != an || jsval.AsMap(l.Val("extra")).Has("dxGiam") {
				t.Errorf("%s: khoá %s, _an %s, extra %s", c.name, ks, mustJSON(t, l.Val("_an")), mustJSON(t, l.Val("extra")))
			}
		} else if ks != keys {
			t.Errorf("%s: đổi bộ khoá %s", c.name, ks)
		}
	}
	// OwnerLines (bản chụp báo giá của module khác): không có luật -> chính slice; có luật -> chỉ ẩn theo chủ
	if r, err := base.OwnerLines(ctx, a, plain); err != nil || &r[0] != &plain[0] {
		t.Errorf("OwnerLines không có luật phải trả chính slice: %v", err)
	}
	snap := []any{omap.Of("maSP", "M1", "ten", "Đèn", "donGiaVon", 1000.0, "donGiaBan", 1100.0, "thanhTienBan", 2200.0),
		omap.Of("maSP", "M1", "ten", "Đèn", "donGiaVon", 1000.0, "donGiaBan", 1100.0, "extra", omap.Of("spId", "1"))}
	ow, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}, lineRow)
	r, err := ow.OwnerLines(ctx, a, snap)
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, r); got != `[{"maSP":"M1","ten":"Đèn","donGiaVon":0,"donGiaBan":0,"thanhTienBan":0,"_an":["donGiaVon","donGiaBan","thanhTienBan"]},`+
		`{"maSP":"M1","ten":"Đèn","donGiaVon":1000,"donGiaBan":1100,"extra":{"spId":"1"}}]` {
		t.Errorf("OwnerLines: %s", got)
	}
	if snap[0].(*omap.Map).Val("donGiaBan") != 1100.0 {
		t.Errorf("OwnerLines sửa dòng gốc")
	}
	// lỗi đọc quyền: báo lỗi, không gửi số 0
	s, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, err: errors.New("db")}, lineRow)
	if r, err := s.GetLinesFor(ctx, a, "DA"); err == nil {
		t.Errorf("lỗi đọc quyền phải trả lỗi: %v", r)
	}
	if r, err := s.OwnerLines(ctx, a, plain); err == nil {
		t.Errorf("OwnerLines lỗi đọc quyền phải trả lỗi: %v", r)
	}
}

func TestOwnerScopeWrite(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	acc := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}

	// sửa dòng bị ẩn giá: số giá vốn gửi lên (0) không đè bản đang lưu, trả về đã ẩn
	s, f := ownerSvc(t, acc, lineRow)
	r, err := s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 0.0, "chietKhau", 0.0, "lnPct", 0.0, "giamGiaNcc", 0.0, "ghiChu", "g"))
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "UpdateLine")
	if got := vals(p, "gia_ban_le", "ck_dai_ly_pct", "loi_nhuan_pct", "gia_ban", "ghi_chu"); got != "gia_ban_le=1000 ck_dai_ly_pct=30 loi_nhuan_pct=10 gia_ban=1100 ghi_chu=g" {
		t.Errorf("số đang lưu bị đổi: %s", got)
	}
	if p.Has("giam_gia_ncc_pct") || r.Val("donGiaVon") != 0.0 || r.Val("donGiaBan") != 0.0 || !r.Has("_an") {
		t.Errorf("giamGiaNcc / kết quả: %s / %s", mustJSON(t, p), mustJSON(t, r))
	}
	// đơn giá bán bị ẩn: số gửi lên không đè giá bán đang lưu; sửa số lượng vẫn được
	s, f = ownerSvc(t, acc, lineRow)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaBan", 0.0, "soLuong", 3.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "so_luong", "gia_ban_le", "gia_ban", "don_gia", "thanh_tien"); got != "so_luong=3 gia_ban_le=1000 gia_ban=1100 don_gia=1100 thanh_tien=3300" {
		t.Errorf("giá bán bị đè: %s", got)
	}
	// người xem thấy giá (luật của chủ khác, dòng có extra.spId của binh): ghi như cũ
	s, f = ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"chi": "gia_ban_le:view"}}, lineRowSp2)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 500.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le"); got != "gia_ban_le=500" {
		t.Errorf("không bị ẩn phải ghi: %s", got)
	}
	// chọn sản phẩm bị ẩn giá (dòng đang của chi, chọn M1 "Đèn" của binh như giao diện: kèm recordId, gửi giá 0): máy chủ điền giá
	// theo danh mục. Không gửi recordId thì nguồn lưu vẫn là extra.spId cũ: xem TestOwnerPickSameCode.
	s, f = ownerSvc(t, acc, lineRowSp)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "recordId", "2", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("chọn sản phẩm: %s", got)
	}

	// thêm sản phẩm bị ẩn giá: giá trên dòng do máy chủ điền theo danh mục, trả về đã ẩn
	s, f = ownerSvc(t, acc, lineRow)
	r, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0), 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("thêm dòng: %s", got)
	}
	if r.Val("donGiaVon") != 0.0 || r.Val("donGiaBan") != 0.0 || r.Val("thanhTienBan") != 0.0 || !r.Has("_an") {
		t.Errorf("thêm dòng trả về: %s", mustJSON(t, r))
	}
	// client gửi giá bán đoán (giá đại lý) cho sản phẩm bị ẩn giá: máy chủ vẫn lấy giá bán theo danh mục
	s, f = ownerSvc(t, acc, lineRow)
	if _, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "donGiaBan", 777.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "gia_ban"); got != "gia_ban_le=2000 gia_ban=2000" {
		t.Errorf("thêm dòng, giá bán: %s", got)
	}
	// nhân bản dòng bị ẩn giá (payload là 1 dòng đã ẩn): giá lấy theo dòng nguồn, kể cả giá bán
	s, f = ownerSvc(t, acc, lineRow)
	if _, err = s.AddLineFor(ctx, a, "DA", omap.Of("maDA", "DA", "ma", "M1", "maSP", "M1", "ten", "Đèn", "stt", 3.0,
		"donGiaVon", 0.0, "chietKhau", 0.0, "lnPct", 0.0, "donGiaBan", 0.0, "thanhTienBan", 0.0), 2.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban", "thanh_tien"); got != "gia_ban_le=1000 ck_dai_ly_pct=30 gia_ban=1100 thanh_tien=2200" {
		t.Errorf("nhân bản dòng: %s", got)
	}
	// sản phẩm của chủ không bị giới hạn: giữ giá client gửi
	s, f = ownerSvc(t, acc, lineRow)
	if _, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn khác", "donGiaVon", 900.0, "donGiaBan", 950.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "gia_ban"); got != "gia_ban_le=900 gia_ban=950" {
		t.Errorf("thêm dòng không bị ẩn: %s", got)
	}

	// xoá dòng bị ẩn giá theo người tạo: từ chối (xoá làm lộ chênh lệch tờ bìa / đơn mua hàng), không xoá
	s, f = ownerSvc(t, acc, lineRow)
	if _, err = s.DeleteLineFor(ctx, a, "7"); err == nil || err.Error() != msgAnDoi || nCalls(f, "DeleteLine") != 0 {
		t.Errorf("xoá dòng bị ẩn phải từ chối: %v, xoá %d lần", err, nCalls(f, "DeleteLine"))
	}

	// lưu dòng bị ẩn giá thành sản phẩm: không gửi giá lên danh mục
	s, _ = ownerSvc(t, acc, lineRow)
	sv := s.saver.(*catSaver)
	if _, err = s.SaveLineAsProductFor(ctx, a, omap.Of("ten", "Đèn", "ma", "M1", "gia", 0.0, "donGiaBan", 0.0)); err != nil {
		t.Fatal(err)
	}
	if sv.data == nil || !jsval.IsNullish(sv.data.Val("GIÁ BÁN LẺ")) {
		t.Errorf("gửi giá lên danh mục: %s", mustJSON(t, sv.data))
	}

	// lỗi đọc quyền: từ chối ghi
	s, f = ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, err: errors.New("db")}, lineRow)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("ghiChu", "g")); err == nil || nCalls(f, "UpdateLine") != 0 {
		t.Errorf("lỗi đọc quyền phải từ chối: %v", err)
	}
}

// lineRowCt: dòng thêm từ công tác c1 (không mã, extra.ctId).
var lineRowCt = strings.NewReplacer(`"ma_sp":"M1","ten_sp":"Đèn"`, `"ma_sp":"","ten_sp":"Sơn tường","dvt":"m2"`,
	`"extra":{"nganh":"DL"`, `"extra":{"ctId":"c1","nganh":"DL"`).Replace(lineRow)

func TestOwnerScopeWorkItems(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	const all = "donGiaVon=0 chietKhau=0 lnPct=0 donGiaBan=0 giamGiaNcc=0 thanhTienVon=0 thanhTienBan=0 donGia=0"
	const none = "donGiaVon=1000 chietKhau=30 lnPct=10 donGiaBan=1100 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=2200 donGia=1100"
	noCt := strings.Replace(lineRowCt, `"ctId":"c1",`, ``, 1)
	tra := strings.Replace(noCt, `"ten_sp":"Sơn tường"`, `"ten_sp":"Trát"`, 1)
	ct9 := strings.Replace(noCt, `"ma_sp":""`, `"ma_sp":"CT9"`, 1)
	ctM1 := strings.Replace(lineRowCt, `"ma_sp":""`, `"ma_sp":"M1"`, 1)
	for _, c := range []struct {
		name, row string
		rules     fakeOwner
		want, an  string
	}{
		{"ctId, bỏ xem giá nhà thầu: ẩn nhóm vốn", lineRowCt, fakeOwner{"dung": "ptDgnt:view"},
			"donGiaVon=0 chietKhau=0 lnPct=0 donGiaBan=1100 giamGiaNcc=0 thanhTienVon=0 thanhTienBan=2200 donGia=1100",
			`["donGiaVon","chietKhau","lnPct","giamGiaNcc","thanhTienVon"]`},
		{"ctId, bỏ xem đơn giá: ẩn nhóm bán + %LN", lineRowCt, fakeOwner{"dung": "ptDg:view"},
			"donGiaVon=1000 chietKhau=30 lnPct=0 donGiaBan=0 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=0 donGia=0",
			`["lnPct","donGiaBan","donGia","thanhTienBan"]`},
		{"ctId, bỏ xem cả hai", lineRowCt, fakeOwner{"dung": "ptDgnt:view ptDg:view"}, all, ""},
		{"ctId, chỉ bỏ sửa: vẫn thấy", lineRowCt, fakeOwner{"dung": "ptDg:edit"}, none, ""},
		{"ctId, luật của chủ khác", lineRowCt, fakeOwner{"em": "ptDg:view"}, none, ""},
		{"ctId kèm mã sản phẩm: hợp hai nguồn (đóng)", ctM1, fakeOwner{"binh": "gia_ban_le:view"}, all, ""},
		{"ctId kèm mã sản phẩm, chỉ công tác bị ẩn đơn giá", ctM1, fakeOwner{"dung": "ptDg:view"},
			"donGiaVon=1000 chietKhau=30 lnPct=0 donGiaBan=0 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=0 donGia=0", ""},
		{"không ctId, không mã: theo tên + đơn vị", noCt, fakeOwner{"dung": "ptDg:view"},
			"donGiaVon=1000 chietKhau=30 lnPct=0 donGiaBan=0 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=0 donGia=0", ""},
		{"tên + đơn vị nhiều chủ (mơ hồ): đóng theo em", tra, fakeOwner{"em": "ptDgnt:view ptDg:view"}, all, ""},
		{"tên + đơn vị nhiều chủ, không ai bị ẩn", tra, fakeOwner{"em": "ghi_chu:view"}, none, ""},
		{"mã không có trong danh mục: công tác cùng mã", ct9, fakeOwner{"em": "ptDg:view"},
			"donGiaVon=1000 chietKhau=30 lnPct=0 donGiaBan=0 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=0 donGia=0", ""},
		{"tên khác đơn vị: không rõ nguồn", strings.Replace(noCt, `"dvt":"m2"`, `"dvt":"m3"`, 1), fakeOwner{"dung": "ptDgnt:view ptDg:view"}, none, ""},
	} {
		s, _ := ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: c.rules}, c.row)
		r, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		l := r[0].(*omap.Map)
		if got := vals(l, "donGiaVon", "chietKhau", "lnPct", "donGiaBan", "giamGiaNcc", "thanhTienVon", "thanhTienBan", "donGia"); got != c.want {
			t.Errorf("%s:\n %s\n %s", c.name, got, c.want)
		}
		if c.an != "" && mustJSON(t, l.Val("_an")) != c.an {
			t.Errorf("%s: _an %s", c.name, mustJSON(t, l.Val("_an")))
		}
		if (c.want == none) == l.Has("_an") {
			t.Errorf("%s: khoá _an sai: %s", c.name, mustJSON(t, l.Val("_an")))
		}
	}

	// thiếu bộ đọc mà có luật: dòng cần tra nguồn đó bị ẩn hết (đóng)
	acc := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"zz": "ptDg:view"}}
	for _, c := range []struct {
		name, row string
		works     bool
		saver     bool
	}{
		{"thiếu thư viện công tác, dòng có ctId", lineRowCt, false, true},
		{"thiếu thư viện công tác, dòng không mã", noCt, false, true},
		{"thiếu danh mục sản phẩm, dòng có mã", lineRow, true, false},
	} {
		v, _ := omap.DecodeString(c.row)
		d := Deps{Repo: &fakeRepo{ret: omap.Of("ListLines", v)}, Perms: stubPerms{}, Saver: &stubSaver{}, Access: acc}
		if c.works {
			d.WorkItems = ownerWorks()
		}
		if c.saver {
			d.Saver = &catSaver{}
		}
		r, err := New(d).GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		if got := vals(r[0].(*omap.Map), "donGiaVon", "chietKhau", "lnPct", "donGiaBan", "giamGiaNcc", "thanhTienVon", "thanhTienBan", "donGia"); got != all {
			t.Errorf("%s: %s", c.name, got)
		}
	}
	// không có luật: không đọc thư viện công tác, không ẩn
	w := &fakeWorks{err: errors.New("db")}
	v, _ := omap.DecodeString(lineRowCt)
	plain := New(Deps{Repo: &fakeRepo{ret: omap.Of("ListLines", v)}, Perms: stubPerms{}, Saver: &catSaver{}, WorkItems: w,
		Access: ownerAccess{itemAccess: itemAccess{tabs: "*"}}})
	if _, err := plain.GetLinesFor(ctx, a, "DA"); err != nil {
		t.Errorf("không có luật mà đọc công tác: %v", err)
	}
	// lỗi đọc thư viện công tác: đọc báo lỗi
	bad := New(Deps{Repo: &fakeRepo{ret: omap.Of("ListLines", v)}, Perms: stubPerms{}, Saver: &catSaver{}, WorkItems: w,
		Access: ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDg:view"}}})
	if r, err := bad.GetLinesFor(ctx, a, "DA"); err == nil {
		t.Errorf("lỗi đọc công tác phải trả lỗi: %v", r)
	}
	if _, err := bad.UpdateLineFor(ctx, a, "7", omap.Of("ghiChu", "g")); err == nil {
		t.Errorf("lỗi đọc công tác phải từ chối ghi")
	}
}

func TestOwnerScopeWorkItemsWrite(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	both := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDgnt:view ptDg:view"}}
	ban := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDg:view"}}

	// thêm dòng từ công tác bị ẩn giá (ctId ở khoá ngoài): máy chủ điền giá theo công tác, lưu extra.ctId, trả về đã ẩn
	s, f := ownerSvc(t, both, lineRowCt)
	r, err := s.AddLineFor(ctx, a, "DA", omap.Of("ten", "Sơn tường", "ma", "", "dvt", "m2", "ctId", "c1", "donGiaVon", 0.0, "donGiaBan", 0.0,
		"extra", omap.Of("nganh", "PT")), 2.0)
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "InsertLine")
	if got := vals(p, "gia_ban_le", "gia_ban", "thanh_tien"); got != "gia_ban_le=500 gia_ban=800 thanh_tien=1600" {
		t.Errorf("thêm dòng công tác: %s", got)
	}
	if mustJSON(t, p.Val("extra")) != `{"nganh":"PT","ctId":"c1"}` || r.Val("donGiaBan") != 0.0 || r.Val("donGiaVon") != 0.0 {
		t.Errorf("thêm dòng công tác: extra %s, trả về %s", mustJSON(t, p.Val("extra")), mustJSON(t, r))
	}
	// chỉ đơn giá bị ẩn: giá vốn client gửi giữ nguyên, giá bán theo công tác (không lấy số client đoán)
	s, f = ownerSvc(t, ban, lineRowCt)
	if _, err = s.AddLineFor(ctx, a, "DA", omap.Of("ten", "Sơn tường", "dvt", "m2", "donGiaVon", 450.0, "donGiaBan", 999.0, "lnPct", 20.0,
		"extra", omap.Of("ctId", "c1")), 1.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "gia_ban"); got != "gia_ban_le=450 gia_ban=800" {
		t.Errorf("thêm dòng, chỉ ẩn đơn giá: %s", got)
	}
	// sửa dòng công tác bị ẩn đơn giá: %LN / giá bán gửi lên bỏ, đổi giá vốn thì giữ giá bán đang lưu
	s, f = ownerSvc(t, ban, lineRowCt)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 600.0, "lnPct", 50.0, "donGiaBan", 0.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "gia_ban", "thanh_tien"); got != "gia_ban_le=600 gia_ban=1100 thanh_tien=2200" {
		t.Errorf("sửa dòng, ẩn đơn giá: %s", got)
	}
	// ẩn cả hai: giá gửi lên không đè bản đang lưu
	s, f = ownerSvc(t, both, lineRowCt)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 0.0, "donGiaBan", 0.0, "soLuong", 3.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "gia_ban", "thanh_tien"); got != "gia_ban_le=1000 gia_ban=1100 thanh_tien=3300" {
		t.Errorf("sửa dòng, ẩn cả hai: %s", got)
	}
	// lưu dòng công tác bị ẩn đơn giá thành sản phẩm: không gửi giá
	s, _ = ownerSvc(t, ban, lineRowCt)
	if _, err = s.SaveLineAsProductFor(ctx, a, omap.Of("ten", "Sơn tường", "dvt", "m2", "extra", omap.Of("ctId", "c1"), "donGiaBan", 0.0)); err != nil {
		t.Fatal(err)
	}
	if d := s.saver.(*catSaver).data; d == nil || !jsval.IsNullish(d.Val("GIÁ BÁN LẺ")) {
		t.Errorf("gửi giá công tác lên danh mục: %s", mustJSON(t, d))
	}
}

func TestUpdateLineSource(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name, row string
		fields    *omap.Map
		want      string // extra ghi xuống; "" = không ghi extra
	}{
		{"đổi mã, không gửi nguồn: bỏ spId cũ", lineRowSp, omap.Of("maSP", "M2"), `{"nganh":"DL","dxGiam":4,"tienDo":"x"}`},
		{"đổi mã, gửi lại extra cũ: bỏ spId cũ", lineRowSp, omap.Of("maSP", "M2", "extra", omap.Of("spId", "1", "nganh", "DL")), `{"nganh":"DL"}`},
		{"đổi mã kèm recordId mới", lineRowSp, omap.Of("maSP", "M2", "recordId", 5.0), `{"spId":"5","nganh":"DL","dxGiam":4,"tienDo":"x"}`},
		{"đổi mã kèm extra.spId mới", lineRowSp, omap.Of("maSP", "M2", "extra", omap.Of("spId", "6")), `{"spId":"6"}`},
		{"dòng công tác chọn sản phẩm: bỏ ctId", lineRowCt, omap.Of("maSP", "M1", "recordId", 2.0), `{"ctId":null}`},
		{"không đổi mã: giữ nguyên", lineRowSp, omap.Of("maSP", "m1 ", "ghiChu", "g"), ""},
		{"đổi biến thể cùng mã (recordId)", lineRowSp, omap.Of("maSP", "M1", "recordId", 2.0), `{"spId":"2","nganh":"DL","dxGiam":4,"tienDo":"x"}`},
	} {
		v, _ := omap.DecodeString(c.row)
		f := &fakeRepo{ret: omap.Of("FindLine", v)}
		if _, err := New(Deps{Repo: f}).UpdateLine(ctx, "7", c.fields); err != nil {
			t.Fatal(err)
		}
		p := sent(t, f, "UpdateLine")
		got := ""
		if p.Has("extra") {
			got = mustJSON(t, p.Val("extra"))
		}
		if c.want == `{"ctId":null}` { // dòng công tác: chỉ cần ctId bị bỏ, spId mới đặt
			ex := jsval.AsMap(p.Val("extra"))
			if ex.Has("ctId") || jsval.S(ex.Val("spId")) != "2" {
				t.Errorf("%s: %s", c.name, got)
			}
			continue
		}
		if got != c.want {
			t.Errorf("%s:\n %s\n %s", c.name, got, c.want)
		}
	}
}

// Đổi nguồn (maSP / extra.spId / ctId / tên) của dòng đang bị ẩn giá theo chủ: 403 msgAnDoiNguon, không ghi (đổi xong dòng hết
// bị ẩn -> kế hoạch / phiếu thanh toán, dòng đơn mua hàng thôi ẩn). Trước RA6 các ca này được ghi kèm giá điền lại theo nguồn mới.
// Gửi lại đúng nguồn đang lưu, dòng không bị ẩn, người không có luật: như cũ.
func TestOwnerSrcChangeUpdate(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	dung := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"dung": "ptDgnt:view ptDg:view"}}
	noCt := strings.Replace(lineRowCt, `"ctId":"c1",`, ``, 1)
	const giu = "gia_ban_le=1000 ck_dai_ly_pct=30 gia_ban=1100 thanh_tien=2200 giam_gia_ncc_pct=5"
	for _, c := range []struct {
		name, row string
		acc       ownerAccess
		fields    *omap.Map
		want      string // số ghi xuống; "" = 403 msgAnDoiNguon, không ghi
		hidden    bool   // dòng trả về còn bị ẩn
	}{
		{"đổi mã sang mã lạ", lineRow, binh, omap.Of("maSP", "zzz"), "", false},
		{"đổi extra.spId sang sản phẩm thấy giá", lineRow, binh, omap.Of("extra", omap.Of("spId", "1", "nganh", "DL")), "", false},
		{"đổi sang công tác, bỏ mã", lineRow, binh, omap.Of("ctId", "c1", "maSP", ""), "", false},
		{"thêm ctId, giữ mã", lineRow, binh, omap.Of("ctId", "c1"), "", false},
		{"dòng công tác (theo tên) đổi tên", noCt, dung, omap.Of("ten", "Khác"), "", false},
		{"dòng công tác đổi ctId", lineRowCt, dung, omap.Of("extra", omap.Of("ctId", "c4", "nganh", "DL")), "", false},
		{"sửa ghi chú, cùng nguồn: giữ số", lineRow, binh, omap.Of("ghiChu", "g"), giu, true},
		{"gửi lại đúng mã: được", lineRow, binh, omap.Of("maSP", "m1 ", "ghiChu", "g"), giu, true},
		{"gửi lại đúng spId: được", lineRowSp2, binh, omap.Of("maSP", "M1", "recordId", 2.0, "extra", omap.Of("spId", "2", "nganh", "DL")), giu, true},
		{"gửi lại đúng ctId: được", lineRowCt, dung, omap.Of("ctId", "c1", "ghiChu", "g"), giu, true},
		{"dòng không bị ẩn đổi mã: như cũ", lineRowSp, binh, omap.Of("maSP", "zzz"), giu, false},
		{"không có luật: như cũ", lineRow, ownerAccess{itemAccess: itemAccess{tabs: "*"}}, omap.Of("maSP", "zzz"), giu, false},
	} {
		s, f := ownerSvc(t, c.acc, c.row)
		r, err := s.UpdateLineFor(ctx, a, "7", c.fields)
		if c.want == "" {
			if err == nil || err.Error() != msgAnDoiNguon || nCalls(f, "UpdateLine") != 0 {
				t.Errorf("%s: phải 403 msgAnDoiNguon, không ghi: %v (UpdateLine %d)", c.name, err, nCalls(f, "UpdateLine"))
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		p := sent(t, f, "UpdateLine")
		cur := omap.Assign(jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]).Clone(), p)
		if got := vals(cur, "gia_ban_le", "ck_dai_ly_pct", "gia_ban", "thanh_tien", "giam_gia_ncc_pct"); got != c.want {
			t.Errorf("%s:\n %s\n %s", c.name, got, c.want)
		}
		if r.Has("_an") != c.hidden {
			t.Errorf("%s: trả về %s", c.name, mustJSON(t, r))
		}
	}

	// chọn sản phẩm (pickProduct) gửi recordId: giá điền theo đúng biến thể đã chọn, không theo mã + độ giống tên
	s, f := ownerSvc(t, binh, lineRowSp)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "recordId", 2.0, "ten", "Đèn khác", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("chọn sản phẩm theo recordId: %s", got)
	}
}

// Thêm dòng: định danh dùng để quyết định ẩn / điền giá phải là định danh được lưu.
func TestOwnerSrcAdd(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}

	// recordId của sản phẩm bị ẩn giá, mã lệch: dòng lưu extra.spId nên đọc lại vẫn ẩn
	s, f := ownerSvc(t, binh, lineRow)
	r, err := s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 2.0, "ma", "zzz", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0), 1.0)
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "InsertLine")
	if got := vals(p, "ma_sp", "gia_ban_le", "gia_ban"); got != "ma_sp=zzz gia_ban_le=2000 gia_ban=2000" || jsval.S(jsval.AsMap(p.Val("extra")).Val("spId")) != "2" {
		t.Errorf("recordId + mã lệch: %s, extra %s", got, mustJSON(t, p.Val("extra")))
	}
	if r.Val("donGiaVon") != 0.0 || r.Val("donGiaBan") != 0.0 || !r.Has("_an") {
		t.Errorf("recordId + mã lệch, trả về lộ số: %s", mustJSON(t, r))
	}

	// nhân bản với maSP của dòng bị ẩn nhưng ma lạ: mã lưu = mã dùng để chọn dòng nguồn, không chép giá thật
	s, f = ownerSvc(t, binh, lineRow)
	if _, err = s.AddLineFor(ctx, a, "DA", omap.Of("maDA", "DA", "maSP", "M1", "ma", "zzz", "ten", "Đèn", "stt", 3.0,
		"donGiaVon", 0.0, "chietKhau", 0.0, "lnPct", 0.0, "donGiaBan", 0.0, "thanhTienBan", 0.0), 2.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "ma_sp", "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "ma_sp=zzz gia_ban_le=0 ck_dai_ly_pct=0 gia_ban=0" {
		t.Errorf("nhân bản, mã lệch: %s", got)
	}

	// recordId (sản phẩm bị ẩn hết) kèm ctId (công tác chỉ ẩn nhóm vốn): recordId thắng, đọc lại ẩn cả giá bán
	both := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view", "em": "ptDgnt:view"}}
	s, f = ownerSvc(t, both, lineRow)
	if r, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "ctId", "c4", "donGiaVon", 0.0, "donGiaBan", 0.0), 1.0); err != nil {
		t.Fatal(err)
	}
	ex := jsval.AsMap(sent(t, f, "InsertLine").Val("extra"))
	if r.Val("donGiaBan") != 0.0 || r.Val("thanhTienBan") != 0.0 || ex.Has("ctId") || jsval.S(ex.Val("spId")) != "2" {
		t.Errorf("recordId + ctId: trả về %s, extra %s", mustJSON(t, r), mustJSON(t, ex))
	}

	// nhân bản chép giá thật của dòng nguồn bị ẩn với tên biến thể khác: định danh lấy theo dòng nguồn (tên "Đèn"), dòng còn bị ẩn
	s, f = ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*", hide: "giaNCC"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}, lineRow)
	if r, err = s.AddLineFor(ctx, a, "DA", omap.Of("maDA", "DA", "ma", "M1", "ten", "Đèn khác", "stt", 3.0, "donGiaVon", 0.0, "donGiaBan", 500.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "ma_sp", "ten_sp", "gia_ban_le"); got != "ma_sp=M1 ten_sp=Đèn gia_ban_le=1000" || !r.Has("_an") {
		t.Errorf("nhân bản, tên lệch: %s, trả %s", got, mustJSON(t, r))
	}

	// không có luật: như cũ (không ghi extra.spId, không đổi mã)
	s, f = ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}}, lineRow)
	if _, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 2.0, "ma", "zzz", "maSP", "M9", "ten", "Đèn", "donGiaVon", 5.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if p = sent(t, f, "InsertLine"); vals(p, "ma_sp", "gia_ban_le") != "ma_sp=zzz gia_ban_le=5" || jsval.Truthy(p.Val("extra")) {
		t.Errorf("không có luật: %s", mustJSON(t, p))
	}
}
