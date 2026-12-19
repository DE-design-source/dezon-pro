package takeoff

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Phân quyền 3 cấp (N21): hàm ghi dòng bóc tách cần thao tác ở 1 tab QS có bảng dòng (Bóc tách, Chi phí, Dự án, Mua hàng,
// Xuất báo giá). Chưa có dòng phân quyền = quyền cũ: nhân viên theo tab trong users.perms (không còn "tab QS nào cũng đủ"); dòng riêng chỉ cho xem -> sửa bị chặn ở cả cổng rpc lẫn REST; super luôn được; chưa nối Access = không kiểm.
func TestAccessGate(t *testing.T) {
	ctx := context.Background()
	s := New(Deps{Repo: &fakeRepo{}, Perms: stubPerms{}, Saver: &stubSaver{}})
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	if err := s.accGate(ctx, a, "edit", "QS", accLines); err != nil {
		t.Errorf("chưa nối Access phải không kiểm: %v", err)
	}
	for _, c := range []struct {
		perms string
		grant *omap.Map
		ok    bool
	}{
		{"boc", nil, true},
		{"sanpham", nil, false}, // chưa phân quyền: perms chỉ có tab không có bảng dòng -> không ghi dòng
		{"kinhdoanh", nil, false},
		{"boc", omap.Of("qs", omap.Of("boc", []any{"view"})), false},
		{"", omap.Of("qs", omap.Of("chiphi", []any{"view", "edit"})), true},
		{"dash", nil, false}, // chưa phân quyền: xem được 1 tab QS không còn mở ghi mọi tab
		{"", omap.Of("qs", omap.Of("sanpham", []any{"view", "edit"})), false}, // dòng chỉ có tab không có bảng dòng
		{"", omap.Of("qs", omap.Of("export", []any{"view", "edit"})), true},
	} {
		s.access = legacyAccess{perms: c.perms, grant: c.grant}
		if err := s.accGate(ctx, a, "edit", "QS", accLines); (err == nil) != c.ok {
			t.Errorf("perms %q grant %v: %v, mong được = %v", c.perms, c.grant, err, c.ok)
		}
	}
	if err := s.accGate(ctx, &actor.Actor{UID: "s", R: "super"}, "delete", "QS", accLines); err != nil {
		t.Errorf("super: %v", err)
	}

	s.access = legacyAccess{perms: "boc", grant: omap.Of("qs", omap.Of("boc", []any{"view"}))}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	if _, err := reg.Call(ctx, "updateLine", a, "l1", omap.Of("soLuong", 2.0)); err == nil || err.Error() != "Tài khoản không có quyền sửa ở QS" {
		t.Errorf("rpc updateLine: %v", err)
	}
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(func(c *gin.Context) { actor.Set(c, a) })
	s.RegisterRoutes(e.Group("/api/v1"))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("DELETE", "/api/v1/lines/l1", nil))
	if w.Code != 403 || !strings.Contains(w.Body.String(), "Tài khoản không có quyền xoá ở QS") {
		t.Errorf("REST xoá dòng: %d %s", w.Code, w.Body.String())
	}
}

// Tài khoản chưa phân quyền N21 (không dòng riêng, công ty không dòng trần): nhân viên chỉ ghi ở tab users.perms cho (xem được
// 1 tab QS không còn mở ghi mọi tab QS); admin / subadmin cũ giữ cách cũ; tài khoản có dòng riêng không đổi.
func TestAccessGateLegacyStaff(t *testing.T) {
	ctx := context.Background()
	s := New(Deps{Repo: &fakeRepo{}, Perms: stubPerms{}, Saver: &stubSaver{}})
	quote := []accScope{{"qs", "export"}}
	for _, c := range []struct {
		name, role, perms, tinhNang string
		grant                       *omap.Map
		action                      string
		where                       []accScope
		ok                          bool
	}{
		{"nhân viên perms dash xoá dòng", "staff", "dash", "", nil, "delete", accLines, false},
		{"nhân viên perms sanpham xoá dòng", "staff", "sanpham", "", nil, "delete", accLines, false},
		{"nhân viên perms import sửa dòng", "staff", "import", "", nil, "edit", accLines, false},
		{"nhân viên perms duan sửa tờ bìa Xuất báo giá", "staff", "duan", "", nil, "edit", quote, false},
		{"nhân viên perms boc xoá dòng", "staff", "boc", "", nil, "delete", accLines, true},
		{"nhân viên perms boc thêm dòng", "staff", "boc", "", nil, "create", accLines, true},
		{"nhân viên perms export sửa tờ bìa", "staff", "export", "", nil, "edit", quote, true},
		{"admin cũ xoá dòng", "admin", "", "", nil, "delete", accLines, true},
		{"admin cũ, công ty chỉ có tab dash: như cũ", "admin", "", "dash", nil, "delete", accLines, true},
		{"subadmin cũ perms dash: như cũ", "subadmin", "dash", "", nil, "delete", accLines, true},
		{"nhân viên N21 Bóc tách chỉ xem", "staff", "boc", "", omap.Of("qs", omap.Of("boc", []any{"view"})), "delete", accLines, false},
		{"nhân viên N21 Bóc tách được xoá", "staff", "", "", omap.Of("qs", omap.Of("boc", []any{"view", "delete"})), "delete", accLines, true},
		{"subadmin N21 Bóc tách chỉ xem", "subadmin", "boc", "", omap.Of("qs", omap.Of("boc", []any{"view"})), "delete", accLines, false},
	} {
		s.access = legacyAccess{perms: c.perms, tinhNang: c.tinhNang, grant: c.grant}
		a := &actor.Actor{UID: "u", U: "an", R: c.role, CT: "ct"}
		if err := s.accGate(ctx, a, c.action, "QS", c.where); (err == nil) != c.ok {
			t.Errorf("%s: %v, mong được = %v", c.name, err, c.ok)
		}
	}
}
