package takeoff

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// itemAccess: AccessChecker + ItemChecker giả: tabs = tab được sửa; hide = nhóm số bị ẩn; deny = "tab.mục" bị bỏ quyền sửa.
type itemAccess struct {
	tabs, hide, deny string
	err              error // lỗi đọc quyền của SecureHiddenErr
}

func inList(list, k string) bool { return strings.Contains(" "+list+" ", " "+k+" ") }

func (f itemAccess) Can(_ context.Context, _ *actor.Actor, _, tab, _ string) (bool, error) {
	return f.tabs == "*" || inList(f.tabs, tab), nil
}
func (f itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (f itemAccess) ItemDenied(_ context.Context, _ *actor.Actor, _, tab, item, _ string) bool {
	return (f.tabs == "*" || inList(f.tabs, tab)) && inList(f.deny, tab+"."+item)
}
func (f itemAccess) SecureHidden(_ context.Context, _ *actor.Actor, _, secure string) bool {
	return f.err != nil || inList(f.hide, secure)
}
func (f itemAccess) SecureHiddenErr(_ context.Context, _ *actor.Actor, _, secure string) (bool, error) {
	return f.err == nil && inList(f.hide, secure), f.err
}

// catSaver: ProductSaver kèm danh mục (như materials.Service).
type catSaver struct {
	stubSaver
	products []any
	calls    int
}

func (c *catSaver) GetProductsCached(context.Context) ([]any, error) {
	c.calls++
	return c.products, nil
}

const lineRow = `[{"id":7,"ma_du_an":"DA","sort_no":3,"stt":"3","nhom":"3.2","ma_sp":"M1","ten_sp":"Đèn","so_luong":2,"gia_ban_le":1000,` +
	`"ck_dai_ly_pct":30,"loi_nhuan_pct":10,"gia_dai_ly":700,"gia_ban":1100,"don_gia":1100,"thanh_tien":2200,"giam_gia_ncc_pct":5,` +
	`"extra":{"nganh":"DL","dxGiam":4,"tienDo":"x"}}]`

func scopeSvc(t *testing.T, acc itemAccess) (*Service, *fakeRepo, *catSaver) {
	t.Helper()
	v, err := omap.DecodeString(lineRow)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRepo{ret: omap.Of("FindLine", v, "ListLines", v)}
	sv := &catSaver{products: []any{
		omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn khác", "giaBanLe", 900.0, "ckDaiLy", 20.0, "donGiaVon", 720.0, "donGiaBan", 720.0),
		omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "giaBanLe", 2000.0, "ckDaiLy", 40.0, "donGiaVon", 1200.0, "donGiaBan", 1200.0, "ncc", "N2"),
		omap.Of("recordId", 3.0, "ma", "M0", "ten", "Chưa giá", "giaBanLe", 0.0, "ckDaiLy", 0.0, "donGiaVon", 0.0, "donGiaBan", 0.0),
	}}
	return New(Deps{Repo: f, Perms: stubPerms{}, Saver: sv, Access: acc}), f, sv
}

func scopeActor() *actor.Actor { return &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"} }

// sent: tham số object của lệnh repo m gần nhất (InsertLine / UpdateLine).
func sent(t *testing.T, f *fakeRepo, m string) *omap.Map {
	t.Helper()
	for i := len(f.log) - 1; i >= 0; i-- {
		if e := jsval.AsMap(f.log[i]); e.Val("m") == m {
			a := jsval.AsArray(e.Val("a"))
			return jsval.AsMap(a[len(a)-1])
		}
	}
	t.Fatalf("không có lệnh %s", m)
	return nil
}

func nCalls(f *fakeRepo, m string) (n int) {
	for _, x := range f.log {
		if jsval.AsMap(x).Val("m") == m {
			n++
		}
	}
	return n
}

func vals(m *omap.Map, keys ...string) string {
	out := []string{}
	for _, k := range keys {
		out = append(out, k+"="+jsval.ToString(m.Val(k)))
	}
	return strings.Join(out, " ")
}

func TestItemScopeRead(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	plain, _, _ := scopeSvc(t, itemAccess{tabs: "*"})
	base, _ := plain.GetLines(ctx, "DA")
	full, err := plain.GetLinesFor(ctx, a, "DA")
	if err != nil || mustJSON(t, full) != mustJSON(t, base) {
		t.Errorf("không bị ẩn phải giữ nguyên: %v", err)
	}
	if same, err := plain.VisibleLines(ctx, a, base); err != nil || &same[0] != &base[0] {
		t.Errorf("không bị ẩn phải trả chính slice: %v", err)
	}
	for _, c := range []struct{ hide, want string }{
		{"von", "donGiaVon=1000 chietKhau=0 lnPct=10 donGiaBan=1100 giamGiaNcc=0 thanhTienVon=0 thanhTienBan=2200"},
		{"giaNCC", "donGiaVon=0 chietKhau=30 lnPct=0 donGiaBan=1100 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=2200"},
		{"von giaNCC", "donGiaVon=0 chietKhau=0 lnPct=0 donGiaBan=1100 giamGiaNcc=0 thanhTienVon=0 thanhTienBan=2200"},
		{"pt", "donGiaVon=1000 chietKhau=30 lnPct=10 donGiaBan=1100 giamGiaNcc=5 thanhTienVon=1400 thanhTienBan=2200"},
	} {
		s, _, _ := scopeSvc(t, itemAccess{tabs: "*", hide: c.hide})
		r, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		l := r[0].(*omap.Map)
		if got := vals(l, "donGiaVon", "chietKhau", "lnPct", "donGiaBan", "giamGiaNcc", "thanhTienVon", "thanhTienBan"); got != c.want {
			t.Errorf("%s:\n %s\n %s", c.hide, got, c.want)
		}
		if has := jsval.AsMap(l.Val("extra")).Has("dxGiam"); has == inList(c.hide, "von") {
			t.Errorf("%s: extra.dxGiam = %v", c.hide, has)
		}
		if strings.Join(l.Keys(), ",") != strings.Join(base[0].(*omap.Map).Keys(), ",") {
			t.Errorf("%s: đổi bộ khoá", c.hide)
		}
	}
}

// Cổng rpc và REST đều đi qua bản lọc.
func TestItemScopeBothGates(t *testing.T) {
	a := scopeActor()
	s, _, _ := scopeSvc(t, itemAccess{tabs: "*", hide: "von giaNCC"})
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(func(c *gin.Context) { actor.Set(c, a) })
	s.RegisterRoutes(e.Group("/api/v1"))
	r, err := reg.Call(context.Background(), "getLines", a, "DA")
	if err != nil || jsval.AsMap(r.([]any)[0]).Val("donGiaVon") != 0.0 {
		t.Errorf("rpc getLines: %v %v", r, err)
	}
	r, err = reg.Call(context.Background(), "updateLine", a, "7", omap.Of("ghiChu", "x"))
	if err != nil || jsval.AsMap(r).Val("chietKhau") != 0.0 {
		t.Errorf("rpc updateLine: %v %v", r, err)
	}
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/projects/DA/lines", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), `"donGiaVon":1000`) || strings.Contains(w.Body.String(), `"dxGiam"`) {
		t.Errorf("REST lines: %d %s", w.Code, w.Body.String())
	}
}

func TestItemScopeUpdate(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	all := itemAccess{tabs: "*", hide: "von giaNCC"}
	s, f, _ := scopeSvc(t, all)
	r, err := s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 0.0, "chietKhau", 0.0, "lnPct", 50.0, "giamGiaNcc", 0.0, "ghiChu", "g",
		"extra", omap.Of("nganh", "DL", "dxGiam", 99.0)))
	if err != nil {
		t.Fatal(err)
	}
	p := sent(t, f, "UpdateLine")
	if got := vals(p, "gia_ban_le", "ck_dai_ly_pct", "loi_nhuan_pct", "gia_ban", "ghi_chu"); got != "gia_ban_le=1000 ck_dai_ly_pct=30 loi_nhuan_pct=10 gia_ban=1100 ghi_chu=g" {
		t.Errorf("số đang lưu bị đổi: %s", got)
	}
	if p.Has("giam_gia_ncc_pct") || mustJSON(t, p.Val("extra")) != `{"nganh":"DL","dxGiam":4}` {
		t.Errorf("giamGiaNcc / extra: %s", mustJSON(t, p))
	}
	if r.Val("donGiaVon") != 0.0 || r.Val("chietKhau") != 0.0 || r.Val("lnPct") != 0.0 {
		t.Errorf("trả lại số bị ẩn: %s", mustJSON(t, r))
	}

	// chọn sản phẩm (gửi giá 0 vì không thấy): giá lấy theo danh mục, trùng mã thì theo tên
	s, f, _ = scopeSvc(t, all)
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("chọn sản phẩm: %s", got)
	}
	// sản phẩm chưa có giá / không có trong danh mục: giữ giá đang lưu
	for _, ma := range []string{"M0", "LA"} {
		s, f, _ = scopeSvc(t, all)
		if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", ma, "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0)); err != nil {
			t.Fatal(err)
		}
		if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=1000 ck_dai_ly_pct=30 gia_ban=1100" {
			t.Errorf("chọn %s: %s", ma, got)
		}
	}
	// chỉ ẩn von: giá bán lẻ người dùng gửi vẫn nhận, chiết khấu theo danh mục
	s, f, _ = scopeSvc(t, itemAccess{tabs: "*", hide: "von"})
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "ten", "Đèn", "donGiaVon", 2000.0, "donGiaBan", 2000.0, "chietKhau", 0.0)); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("chỉ ẩn von: %s", got)
	}
	// không bị ẩn: đúng 1 lần đọc của hàm lõi, không đụng danh mục
	s, f, sv := scopeSvc(t, itemAccess{tabs: "*"})
	if _, err = s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "donGiaVon", 5.0, "chietKhau", 1.0)); err != nil {
		t.Fatal(err)
	}
	if nCalls(f, "FindLine") != 1 || sv.calls != 0 || sent(t, f, "UpdateLine").Val("gia_ban_le") != 5.0 {
		t.Errorf("không bị ẩn mà đọc thêm: %d %d", nCalls(f, "FindLine"), sv.calls)
	}
}

func TestItemScopeEditDenied(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	for _, c := range []struct {
		name, tabs, deny string
		f                *omap.Map
		err              string
	}{
		{"bị bỏ ở mọi tab sửa được", "boc duan", "boc.giaNCC duan.giaNCC", omap.Of("donGiaVon", 5.0), "Bạn chưa được cấp quyền sửa Giá bán lẻ ở QS"},
		{"còn 1 tab sửa được", "boc chiphi", "boc.giaNCC", omap.Of("donGiaVon", 5.0), ""},
		{"tab không chứa mục không tính", "boc muahang", "boc.ghiChu", omap.Of("ghiChu", "x"), "Bạn chưa được cấp quyền sửa Ghi chú ở QS"},
		{"gửi lại giá trị đang lưu", "boc", "boc.giaNCC", omap.Of("donGiaVon", 1000.0), ""},
		{"trường khác", "boc", "boc.giaNCC", omap.Of("ghiChu", "x"), ""},
		{"giá bán còn sửa qua markup", "boc", "boc.donGia boc.margin boc.lnVnd boc.lnPct", omap.Of("donGiaBan", 5.0), ""},
		{"giá bán bị bỏ hết", "boc", "boc.donGia boc.margin boc.lnVnd boc.lnPct boc.markup", omap.Of("donGiaBan", 5.0), "Bạn chưa được cấp quyền sửa Giá bán ở QS"},
		{"dxGiam", "muahang", "muahang.dxGiam", omap.Of("extra", omap.Of("dxGiam", 9.0)), "Bạn chưa được cấp quyền sửa Đề xuất giảm (%) ở QS"},
		{"extra khác", "muahang", "muahang.dxGiam", omap.Of("extra", omap.Of("dxGiam", 4.0, "tienDo", "y")), ""},
		{"chọn sản phẩm kéo theo NCC", "boc", "boc.ncc", omap.Of("maSP", "M1", "ten", "Đèn", "ncc", "N2", "donGiaVon", 2000.0), ""},
		{"NCC tự gõ khi chọn sản phẩm", "boc", "boc.ncc", omap.Of("maSP", "M1", "ten", "Đèn", "ncc", "HACK", "donGiaVon", 2000.0), "Bạn chưa được cấp quyền sửa Nhà cung cấp ở QS"},
		{"mã sản phẩm bị bỏ", "boc", "boc.maSP", omap.Of("maSP", "M0", "donGiaVon", 0.0), "Bạn chưa được cấp quyền sửa Mã sản phẩm ở QS"},
	} {
		s, f, _ := scopeSvc(t, itemAccess{tabs: c.tabs, deny: c.deny})
		_, err := s.UpdateLineFor(ctx, a, "7", c.f)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.err || (nCalls(f, "UpdateLine") == 1) != (c.err == "") {
			t.Errorf("%s: %q, muốn %q", c.name, got, c.err)
		}
	}
}

func TestItemScopeAdd(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	all := itemAccess{tabs: "*", hide: "von giaNCC"}
	add := func(acc itemAccess, p *omap.Map) string {
		s, f, _ := scopeSvc(t, acc)
		r, err := s.AddLineFor(ctx, a, "DA", p, 1.0)
		if err != nil {
			t.Fatal(err)
		}
		if acc.hide == all.hide && (r.Val("donGiaVon") != 0.0 || r.Val("chietKhau") != 0.0 || r.Val("thanhTienVon") != 0.0) {
			t.Errorf("trả lại số bị ẩn: %s", mustJSON(t, r))
		}
		return vals(sent(t, f, "InsertLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban", "loi_nhuan_pct")
	}
	for _, c := range []struct {
		name string
		acc  itemAccess
		p    *omap.Map
		want string
	}{
		{"từ danh mục theo recordId", all, omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0),
			"gia_ban_le=900 ck_dai_ly_pct=20 gia_ban=900 loi_nhuan_pct=0"},
		{"chỉ ẩn giá bán lẻ: giá bán lùi về giá đại lý -> máy chủ sửa", itemAccess{tabs: "*", hide: "giaNCC"},
			omap.Of("recordId", 2.0, "ma", "M1", "donGiaVon", 1200.0, "donGiaBan", 1200.0, "chietKhau", 0.0),
			"gia_ban_le=2000 ck_dai_ly_pct=0 gia_ban=2000 loi_nhuan_pct=0"},
		{"chỉ ẩn von", itemAccess{tabs: "*", hide: "von"}, omap.Of("recordId", 2.0, "ma", "M1", "donGiaVon", 2000.0, "donGiaBan", 2000.0, "chietKhau", 0.0),
			"gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000 loi_nhuan_pct=0"},
		{"nhân bản dòng", all, omap.Of("ma", "M1", "maSP", "M1", "maDA", "DA", "stt", 3.0, "ten", "Đèn", "nhom", "3.2", "donGiaVon", 0.0,
			"chietKhau", 0.0, "lnPct", 0.0, "donGiaBan", 1100.0, "thanhTienBan", 2200.0), "gia_ban_le=1000 ck_dai_ly_pct=30 gia_ban=1100 loi_nhuan_pct=10"},
		{"dòng tự nhập", all, omap.Of("ten", "Mới", "donGiaVon", 0.0, "donGiaBan", 5.0), "gia_ban_le=0 ck_dai_ly_pct=0 gia_ban=5 loi_nhuan_pct=0"},
		{"không bị ẩn: nhận như gửi", itemAccess{tabs: "*"}, omap.Of("recordId", 2.0, "ma", "M1", "donGiaVon", 10.0, "donGiaBan", 10.0, "chietKhau", 5.0),
			"gia_ban_le=10 ck_dai_ly_pct=5 gia_ban=10 loi_nhuan_pct=0"},
	} {
		if got := add(c.acc, c.p); got != c.want {
			t.Errorf("%s:\n %s\n %s", c.name, got, c.want)
		}
	}
}

// Xoá rồi hoàn tác: dòng thêm lại lấy giá của dòng vừa xoá dù dự án không còn dòng đó.
func TestItemScopeUndoDelete(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	s, f, _ := scopeSvc(t, itemAccess{tabs: "*", hide: "von giaNCC"})
	ls, _ := s.GetLinesFor(ctx, a, "DA")
	if _, err := s.DeleteLineFor(ctx, a, "7"); err != nil {
		t.Fatal(err)
	}
	f.ret = omap.Of("ListLines", []any{})
	p := ls[0].(*omap.Map).Clone()
	p.Set("ma", p.Val("maSP")).Delete("lineId")
	if _, err := s.AddLineFor(ctx, a, "DA", p, 2.0); err != nil {
		t.Fatal(err)
	}
	row := sent(t, f, "InsertLine")
	if got := vals(row, "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=1000 ck_dai_ly_pct=30 gia_ban=1100" ||
		jsval.AsMap(row.Val("extra")).Val("dxGiam") != 4.0 {
		t.Errorf("hoàn tác xoá: %s", mustJSON(t, row))
	}
}

func TestItemScopeSaveAsProduct(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	line := omap.Of("ten", "A", "gia", 500.0, "donGiaBan", 500.0)
	s, _, sv := scopeSvc(t, itemAccess{tabs: "*", hide: "giaNCC"})
	if _, err := s.SaveLineAsProductFor(ctx, a, line); err != nil {
		t.Fatal(err)
	}
	if v := sv.data.Val("GIÁ BÁN LẺ"); !jsval.IsNullish(v) {
		t.Errorf("không thấy giá mà vẫn ghi giá: %v", v)
	}
	s, _, sv = scopeSvc(t, itemAccess{tabs: "boc sanpham", deny: "boc.giaNCC sanpham.gia_ban_le"})
	if _, err := s.SaveLineAsProductFor(ctx, a, line); err == nil || sv.stubSaver.calls != 0 {
		t.Errorf("bị bỏ quyền sửa giá phải từ chối: %v", err)
	}
	s, _, sv = scopeSvc(t, itemAccess{tabs: "*"})
	if _, err := s.SaveLineAsProductFor(ctx, a, line); err != nil || sv.data.Val("GIÁ BÁN LẺ") != 500.0 {
		t.Errorf("không bị ẩn: %v", err)
	}
}

// Lỗi đọc quyền: đọc phải hỏng (không trả số 0), lệnh ghi dừng trước khi ghi.
func TestItemScopeReadErr(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	s, f, sv := scopeSvc(t, itemAccess{tabs: "*", err: errors.New("db hỏng")})
	for name, run := range map[string]func() error{
		"getLines":     func() error { _, err := s.GetLinesFor(ctx, a, "DA"); return err },
		"visibleLines": func() error { _, err := s.VisibleLines(ctx, a, []any{}); return err },
		"addLine":      func() error { _, err := s.AddLineFor(ctx, a, "DA", omap.Of("ten", "A"), 1.0); return err },
		"addBlankLine": func() error { _, err := s.AddBlankLineFor(ctx, a, "DA", omap.New()); return err },
		"updateLine":   func() error { _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("ghiChu", "x")); return err },
		"deleteLine":   func() error { _, err := s.DeleteLineFor(ctx, a, "7"); return err },
		"saveProduct":  func() error { _, err := s.SaveLineAsProductFor(ctx, a, omap.Of("ten", "A", "gia", 1.0)); return err },
	} {
		if err := run(); err == nil || err.Error() != "db hỏng" {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, m := range []string{"InsertLine", "UpdateLine", "DeleteLine"} {
		if n := nCalls(f, m); n != 0 {
			t.Errorf("%s: %d lần dù lỗi đọc quyền", m, n)
		}
	}
	if sv.stubSaver.calls != 0 {
		t.Errorf("vẫn lưu sản phẩm")
	}
}
