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
