package estimates

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// itemAccess: AccessChecker giả có mục nhỏ. khong = "tab/thao tác" không có; bo = "tab/mục/thao tác" bị bỏ (bỏ view = bỏ edit);
// pt = giá nhà thầu bị ẩn.
type itemAccess struct {
	khong, bo map[string]bool
	pt        bool
}

func (f itemAccess) Can(_ context.Context, a *actor.Actor, _, tab, action string) (bool, error) {
	return a != nil && !f.khong[tab+"/"+action], nil
}
func (itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (f itemAccess) ItemDenied(_ context.Context, a *actor.Actor, _, tab, item, action string) bool {
	if a == nil || f.khong[tab+"/"+action] {
		return false
	}
	return f.bo[tab+"/"+item+"/"+action] || f.bo[tab+"/"+item+"/view"]
}
func (f itemAccess) SecureHidden(_ context.Context, a *actor.Actor, _, secure string) bool {
	return a != nil && f.pt && secure == "pt"
}

func tap(ks ...string) map[string]bool {
	m := map[string]bool{}
	for _, k := range ks {
		m[k] = true
	}
	return m
}

func itemSvc(acc itemAccess) (*Service, *fakeRepo, *omap.Map) {
	row := func() *omap.Map {
		return omap.Of("id", "c1", "ten", "Xây tường", "don_gia_nha_thau", 123456.0, "don_gia", 200000.0)
	}
	ghi := omap.New()
	r := &fakeRepo{
		list: func() ([]*omap.Map, error) { return []*omap.Map{row()}, nil },
		get:  func(any) (*omap.Map, error) { return row(), nil },
		hist: func(any) ([]*omap.Map, error) {
			return []*omap.Map{omap.Of("field", "ĐƠN GIÁ NHÀ THẦU", "old_value", "123456"), omap.Of("field", "ĐƠN GIÁ")}, nil
		},
		update: func(_ any, p *omap.Map) ([]*omap.Map, error) {
			out := omap.Assign(row(), p)
			omap.Assign(ghi, p)
			return []*omap.Map{out}, nil
		},
		insert: func(rows []*omap.Map) ([]*omap.Map, error) {
			omap.Assign(ghi, rows[0])
			return []*omap.Map{rows[0].Clone().Set("id", "c9").Set("don_gia_nha_thau", 123456.0)}, nil
		},
	}
	s, _ := newSvc(r, fakePerms{edit: true})
	s.access = acc
	return s, r, ghi
}

func TestItemPtReads(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	for _, an := range []bool{false, true} {
		s, _, _ := itemSvc(itemAccess{pt: an})
		reg := rpc.NewRegistry()
		s.RegisterRPC(reg)
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, testActor) })
		s.RegisterRoutes(e.Group("/api/v1"))
		for _, g := range []struct{ fn, url string }{{"ctList", "/work-items"}, {"ctHistory", "/work-items/c1/history"}} {
			r, err := reg.Call(ctx, g.fn, testActor, "c1")
			if err != nil {
				t.Fatal(err)
			}
			b, _ := omap.MarshalString(r)
			w := httptest.NewRecorder()
			e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1"+g.url, nil))
			if w.Code != 200 || !strings.Contains(w.Body.String(), b) {
				t.Errorf("%s: REST khác rpc %s / %s", g.fn, w.Body.String(), b)
			}
			if strings.Contains(b, "123456") == an || strings.Contains(b, "NHÀ THẦU\"") && an {
				t.Errorf("%s ẩn %v: %s", g.fn, an, b)
			}
			if g.fn == "ctList" && !strings.Contains(b, `"dgnt":`) {
				t.Errorf("mất khoá dgnt: %s", b)
			}
		}
	}
}

func TestItemPtUpdate(t *testing.T) {
	ctx := context.Background()
	// bị ẩn (cả nhóm, hoặc cột ở Danh sách sản phẩm): bỏ dgnt
	for _, acc := range []itemAccess{{pt: true}, {bo: tap("sanpham/ptDgnt/view")}} {
		s, _, ghi := itemSvc(acc)
		p := omap.Of("ten", "Mới", "dgnt", 0.0, "dg", 5.0)
		r, err := s.CtUpdateGated(ctx, testActor, "c1", p)
		if err != nil || ghi.Has("don_gia_nha_thau") || ghi.Val("don_gia") != 5.0 || p.Len() != 3 {
			t.Errorf("%v %v", err, ghi.Keys())
		}
		if acc.pt && r.Val("dgnt") != 0.0 {
			t.Errorf("kết quả lộ dgnt %v", r.Val("dgnt"))
		}
	}
	// chỉ bị bỏ quyền sửa
	s, rp, ghi := itemSvc(itemAccess{bo: tap("sanpham/ptDgnt/edit", "sanpham/ptDg/edit")})
	_, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("dg", 1.0))
	if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != "Bạn chưa được cấp quyền sửa Đơn giá ở QS" {
		t.Errorf("%v", err)
	}
	if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("dgnt", 1.0)); err == nil || err.Error() != "Bạn chưa được cấp quyền sửa Đơn giá (nhà thầu) ở QS" {
		t.Errorf("%v", err)
	}
	if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "X", "dgnt", "123.456", "dg", 200000.0)); err != nil || ghi.Has("don_gia") || ghi.Val("ten") != "X" {
		t.Errorf("gửi lại giá cũ: %v %v", err, ghi.Keys())
	}
	// không bị bỏ gì: không đọc thêm database
	s, rp, ghi = itemSvc(itemAccess{})
	if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("dgnt", 1.0)); err != nil || ghi.Val("don_gia_nha_thau") != 1.0 {
		t.Errorf("%v", err)
	}
	if strings.Join(rp.calls, ",") != "get,update,insHist" {
		t.Errorf("lệnh database: %v", rp.calls)
	}
}

func TestItemPtSave(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		acc itemAccess
		bo  bool
		loi bool
	}{
		{itemAccess{}, false, false},
		{itemAccess{pt: true}, true, false},
		{itemAccess{bo: tap("sanpham/ptDgnt/view")}, false, false}, // còn ô ở Nhập dữ liệu
		{itemAccess{bo: tap("sanpham/ptDgnt/view", "import/ptGia/view")}, true, false},
		{itemAccess{bo: tap("import/ptGia/view"), khong: tap("sanpham/create", "sanpham/edit", "sanpham/view")}, true, false},
		{itemAccess{bo: tap("sanpham/ptDgnt/edit"), khong: tap("import/create", "import/view")}, false, true},
	} {
		s, _, ghi := itemSvc(c.acc)
		d := omap.Of("ten", "Xây", "dgnt", 9.0, "dg", 5.0)
		r, err := s.CtSaveGated(ctx, testActor, []any{d})
		if (err != nil) != c.loi {
			t.Errorf("%+v: %v", c.acc, err)
			continue
		}
		if c.loi {
			continue
		}
		if (ghi.Val("don_gia_nha_thau") == nil) != c.bo || ghi.Val("don_gia") != 5.0 || d.Len() != 3 {
			t.Errorf("%+v: ghi %v", c.acc, ghi.Val("don_gia_nha_thau"))
		}
		b, _ := omap.MarshalString(r)
		if strings.Contains(b, "123456") == c.acc.pt {
			t.Errorf("%+v: kết quả %s", c.acc, b)
		}
	}
}

// errAccess: đọc quyền số nhạy cảm bị lỗi (contracts.SecureReader), như lúc database chớp.
type errAccess struct{ itemAccess }

func (errAccess) SecureHidden(context.Context, *actor.Actor, string, string) bool { return true }
func (errAccess) SecureHiddenErr(context.Context, *actor.Actor, string, string) (bool, error) {
	return false, errDocQuyen
}

var errDocQuyen = errors.New("mất kết nối")

// Lỗi đọc quyền: đường đọc báo lỗi thay vì gửi dgnt = 0; thêm / sửa báo lỗi trước khi ghi.
func TestItemPtLoiDocQuyen(t *testing.T) {
	ctx := context.Background()
	s, _, ghi := itemSvc(itemAccess{})
	s.access = errAccess{}
	for ten, f := range map[string]func() (any, error){
		"list":    func() (any, error) { return s.CtListFor(ctx, testActor) },
		"history": func() (any, error) { return s.CtGetHistoryFor(ctx, testActor, "c1") },
		"update":  func() (any, error) { return s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "X")) },
		"save":    func() (any, error) { return s.CtSaveGated(ctx, testActor, omap.Of("ten", "X", "dgnt", 9.0)) },
	} {
		if _, err := f(); !errors.Is(err, errDocQuyen) {
			t.Errorf("%s: %v", ten, err)
		}
	}
	if ghi.Len() > 0 {
		t.Errorf("không được ghi: %v", ghi.Keys())
	}
}

// giaNCC / ckNT / mkPct (migration 0077) lộ giá nhà thầu: theo dgnt. Bị ẩn "pt": đọc không có khoá, lịch sử bỏ dòng, ghi bỏ khoá;
// chỉ bị bỏ quyền sửa ptDgnt: đổi giá trị -> 403, gửi lại giá trị cũ -> bỏ khoá. ckKH không nhạy cảm.
func TestItemPtGiaNCC(t *testing.T) {
	ctx := context.Background()
	gia := func(r *fakeRepo) {
		row := func() *omap.Map {
			return omap.Of("id", "c1", "ten", "Xây tường", "don_gia_nha_thau", 123456.0, "don_gia", 200000.0,
				"gia_cost", 137173.0, "ck_nha_thau_pct", 10.0, "ln_muc_tieu_pct", 62.0, "ck_khach_pct", 5.0)
		}
		r.list = func() ([]*omap.Map, error) { return []*omap.Map{row()}, nil }
		r.get = func(any) (*omap.Map, error) { return row(), nil }
		up := r.update
		r.update = func(id any, p *omap.Map) ([]*omap.Map, error) {
			out, err := up(id, p)
			return []*omap.Map{omap.Assign(row(), out[0])}, err
		}
		r.hist = func(any) ([]*omap.Map, error) {
			return []*omap.Map{omap.Of("field", "GIÁ COST NHÀ THẦU"), omap.Of("field", "CK NHÀ THẦU (%)"),
				omap.Of("field", "LN / GIÁ VỐN MỤC TIÊU (%)"), omap.Of("field", "ln_muc_tieu_pct"), omap.Of("field", "CK KHÁCH HÀNG (%)")}, nil
		}
	}
	for _, an := range []bool{false, true} {
		s, r, _ := itemSvc(itemAccess{pt: an})
		gia(r)
		l, err := s.CtListFor(ctx, testActor)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := omap.MarshalString(l)
		for _, k := range []string{`"giaNCC":137173`, `"ckNT":10`, `"mkPct":62`} {
			if strings.Contains(b, k) == an {
				t.Errorf("ẩn %v, %s: %s", an, k, b)
			}
		}
		if !strings.Contains(b, `"ckKH":5`) {
			t.Errorf("mất ckKH: %s", b)
		}
		h, err := s.CtGetHistoryFor(ctx, testActor, "c1")
		if err != nil {
			t.Fatal(err)
		}
		if want := map[bool]int{false: 5, true: 1}[an]; len(h) != want {
			t.Errorf("ẩn %v: lịch sử %d dòng, cần %d", an, len(h), want)
		}
	}

	// bị ẩn: sửa / thêm bỏ khoá nhạy cảm, giữ ckKH
	for _, acc := range []itemAccess{{pt: true}, {bo: tap("sanpham/ptDgnt/view", "import/ptGia/view")}} {
		s, r, ghi := itemSvc(acc)
		gia(r)
		p := omap.Of("giaNCC", 1.0, "ckNT", 2.0, "mkPct", 3.0, "ckKH", 4.0)
		res, err := s.CtUpdateGated(ctx, testActor, "c1", p)
		if err != nil || ghi.Has("gia_cost") || ghi.Has("ck_nha_thau_pct") || ghi.Has("ln_muc_tieu_pct") || ghi.Val("ck_khach_pct") != 4.0 || p.Len() != 4 {
			t.Errorf("%+v sửa: %v %v", acc, err, ghi.Keys())
		}
		if acc.pt && (res.Has("giaNCC") || res.Has("ckNT") || res.Has("mkPct") || res.Val("ckKH") != 4.0) {
			t.Errorf("kết quả sửa lộ giá: %v", res.Keys())
		}
		s, _, ghi = itemSvc(acc)
		d := omap.Of("ten", "Xây", "giaNCC", 1.0, "ckNT", 2.0, "mkPct", 3.0, "ckKH", 4.0)
		if _, err := s.CtSaveGated(ctx, testActor, d); err != nil || ghi.Has("gia_cost") || ghi.Has("ck_nha_thau_pct") ||
			ghi.Has("ln_muc_tieu_pct") || ghi.Val("ck_khach_pct") != 4.0 || d.Len() != 5 {
			t.Errorf("%+v thêm: %v %v", acc, err, ghi.Keys())
		}
	}

	// chỉ bị bỏ quyền sửa Đơn giá (nhà thầu)
	s, r, ghi := itemSvc(itemAccess{bo: tap("sanpham/ptDgnt/edit")})
	gia(r)
	for k, nhan := range map[string]string{"giaNCC": "Giá cost nhà thầu", "ckNT": "Chiết khấu nhà thầu", "mkPct": "Lợi nhuận / giá vốn mục tiêu"} {
		_, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of(k, 1.0))
		if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != "Bạn chưa được cấp quyền sửa "+nhan+" ở QS" {
			t.Errorf("%s: %v", k, err)
		}
	}
	if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "X", "giaNCC", "137173", "ckNT", 10.0, "mkPct", 62.0, "ckKH", 7.0)); err != nil ||
		ghi.Has("gia_cost") || ghi.Has("ck_nha_thau_pct") || ghi.Has("ln_muc_tieu_pct") || ghi.Val("ck_khach_pct") != 7.0 {
		t.Errorf("gửi lại giá cũ: %v %v", err, ghi.Keys())
	}
	s, _, _ = itemSvc(itemAccess{bo: tap("sanpham/ptDgnt/edit"), khong: tap("import/create", "import/view")})
	if _, err := s.CtSaveGated(ctx, testActor, omap.Of("ten", "X", "mkPct", 30.0)); err == nil || err.Error() != "Bạn chưa được cấp quyền sửa Lợi nhuận / giá vốn mục tiêu ở QS" {
		t.Errorf("thêm: %v", err)
	}
	s, _, ghi = itemSvc(itemAccess{bo: tap("sanpham/ptDgnt/edit"), khong: tap("import/create", "import/view")})
	if _, err := s.CtSaveGated(ctx, testActor, omap.Of("ten", "X", "giaNCC", "", "ckKH", 3.0)); err != nil || !ghi.Has("gia_cost") || ghi.Val("ck_khach_pct") != 3.0 {
		t.Errorf("thêm giá trống: %v %v", err, ghi.Keys())
	}
}

// Sửa Đơn giá mà bản vá không có %LN mục tiêu (client không gửi, hoặc máy chủ bỏ khoá vì bị ẩn / bỏ quyền sửa Giá đại lý):
// máy chủ tính lại mkPct = round2((dg - dgnt) / dgnt × 100) theo Giá đại lý đang lưu, âm -> NULL; %LN đang NULL, Đơn giá không
// đổi hoặc bản vá có mkPct thì không đụng.
func TestCtUpdateMkTuDg(t *testing.T) {
	ctx := context.Background()
	svc := func(acc itemAccess, ln any) (*Service, *omap.Map) {
		s, r, ghi := itemSvc(acc)
		row := func() *omap.Map {
			return omap.Of("id", "c1", "ten", "Xây", "don_gia_nha_thau", 100000.0, "don_gia", 120000.0, "ln_muc_tieu_pct", ln)
		}
		r.get = func(any) (*omap.Map, error) { return row(), nil }
		r.update = func(_ any, p *omap.Map) ([]*omap.Map, error) {
			omap.Assign(ghi, p)
			return []*omap.Map{omap.Assign(row(), p)}, nil
		}
		return s, ghi
	}
	for _, c := range []struct {
		ten   string
		acc   itemAccess
		ln    any
		patch *omap.Map
		mk    any // nil + co=false: không ghi khoá
		co    bool
	}{
		{"bình thường", itemAccess{}, 20.0, omap.Of("dg", 130000.0), 30.0, true},
		{"bị ẩn nhóm pt", itemAccess{pt: true}, 20.0, omap.Of("dg", 130000.0, "dgnt", 0.0, "mkPct", 20.0), 30.0, true},
		{"bỏ xem ptDgnt", itemAccess{bo: tap("sanpham/ptDgnt/view")}, 20.0, omap.Of("dg", 112345.0, "mkPct", 20.0), 12.35, true},
		{"bỏ sửa ptDgnt, gửi lại %LN cũ", itemAccess{bo: tap("sanpham/ptDgnt/edit")}, 20.0, omap.Of("dg", 130000.0, "mkPct", 20.0), 30.0, true},
		{"đơn giá thấp hơn giá đại lý", itemAccess{}, 20.0, omap.Of("dg", 90000.0), nil, true},
		{"%LN đang NULL", itemAccess{}, nil, omap.Of("dg", 130000.0), nil, false},
		{"có mkPct", itemAccess{}, 20.0, omap.Of("dg", 125000.0, "mkPct", 25.0), 25.0, true},
		{"đơn giá không đổi", itemAccess{}, 20.0, omap.Of("ten", "X", "dg", 120000.0), nil, false},
		{"đổi cả giá đại lý", itemAccess{}, 20.0, omap.Of("dgnt", 80000.0, "dg", 100000.0), 25.0, true},
	} {
		s, ghi := svc(c.acc, c.ln)
		r, err := s.CtUpdateGated(ctx, testActor, "c1", c.patch)
		if err != nil {
			t.Errorf("%s: %v", c.ten, err)
			continue
		}
		if ghi.Has("ln_muc_tieu_pct") != c.co || c.co && ghi.Val("ln_muc_tieu_pct") != c.mk {
			t.Errorf("%s: ghi %s", c.ten, js(t, ghi))
		}
		if c.acc.pt && r.Has("mkPct") {
			t.Errorf("%s: kết quả lộ mkPct %s", c.ten, js(t, r))
		}
	}
}

// ckKH đi theo mục ptDg (như Đơn giá): bỏ quyền sửa mà đổi -> 403, gửi lại giá trị cũ -> bỏ khoá; bỏ quyền xem -> bỏ khoá.
func TestItemCkKH(t *testing.T) {
	ctx := context.Background()
	svc := func(acc itemAccess) (*Service, *omap.Map) {
		s, r, ghi := itemSvc(acc)
		r.get = func(any) (*omap.Map, error) {
			return omap.Of("id", "c1", "ten", "Xây", "don_gia", 200000.0, "ck_khach_pct", 5.0), nil
		}
		return s, ghi
	}
	s, ghi := svc(itemAccess{bo: tap("sanpham/ptDg/edit")})
	_, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ckKH", 7.0))
	if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != "Bạn chưa được cấp quyền sửa Chiết khấu khách hàng ở QS" {
		t.Errorf("đổi ckKH: %v", err)
	}
	if ghi.Len() > 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", ghi.Keys())
	}
	if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "X", "ckKH", "5")); err != nil || ghi.Has("ck_khach_pct") || ghi.Val("ten") != "X" {
		t.Errorf("gửi lại ckKH cũ: %v %v", err, ghi.Keys())
	}
	s, ghi = svc(itemAccess{bo: tap("sanpham/ptDg/view")})
	if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "X", "ckKH", 9.0)); err != nil || ghi.Has("ck_khach_pct") {
		t.Errorf("bị ẩn ckKH: %v %v", err, ghi.Keys())
	}
}
