package access

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// spNoi: khoá của share đứng trước brandNoi, projectDash; khoá không gửi = giữ, khoá con thiếu = giữ, null = mặc định; dòng lưu có noi_sp cuối (trước người sửa).
func TestDezonShareSpNoi(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	bg := context.Background()
	out, err := s.SetDezonShare(bg, superA, "c1", omap.Of("spNoi", omap.Of("boc", false)))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out.Val("spNoi")); got != `{"sanpham":true,"boc":false}` || out.Keys()[len(out.Keys())-3] != "spNoi" {
		t.Fatalf("PUT spNoi: %s", js(t, out))
	}
	if keys := strings.Join(f.rows["c1"].Keys(), ","); keys != "che_do_du_an,ma_du_an,phan_du_an,muc_mac_dinh,muc_thuong_hieu,noi_sp,muc_noi,hien_bang_dk,nguoi_sua,cap_nhat" {
		t.Fatalf("dòng lưu: %s", keys)
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "all")); js(t, out.Val("spNoi")) != `{"sanpham":true,"boc":false}` {
		t.Fatalf("khoá không gửi phải giữ: %s", js(t, out))
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("spNoi", omap.Of("sanpham", false))); js(t, out.Val("spNoi")) != `{"sanpham":false,"boc":false}` {
		t.Fatalf("khoá con thiếu phải giữ: %s", js(t, out))
	}
	g, err := s.DezonShare(bg, "c1")
	if err != nil || js(t, g.Val("share").(*omap.Map).Val("spNoi")) != `{"sanpham":false,"boc":false}` {
		t.Fatalf("GET: %v %v", g, err)
	}
	sh, err := s.ShareOf(reqcache.With(tenant.With(bg, tenant.Ctx{UID: "x", Role: "admin", CongTyID: "c1"})))
	if err != nil || sh.SpAt("sanpham") || sh.SpAt("boc") || !sh.SpOff() {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("spNoi", nil)); js(t, out.Val("spNoi")) != `{"sanpham":true,"boc":true}` {
		t.Fatalf("null = mặc định: %s", js(t, out))
	}
	for _, bad := range []any{"x", true, []any{}, omap.Of("la", true), omap.Of("boc", "false"), omap.Of("sanpham", nil)} {
		if _, err := s.SetDezonShare(bg, superA, "c1", omap.Of("spNoi", bad)); status(err) != 400 || err.Error() != msgShareSpNoi {
			t.Errorf("%v phải 400 msgShareSpNoi: %v", bad, err)
		}
		if err := s.CheckDezonShare(omap.Of("spNoi", bad)); status(err) != 400 || err.Error() != msgShareSpNoi {
			t.Errorf("Check %v phải 400 msgShareSpNoi: %v", bad, err)
		}
	}
	if err := s.CheckDezonShare(omap.Of("spNoi", omap.Of("sanpham", false, "boc", true))); err != nil {
		t.Errorf("Check hợp lệ: %v", err)
	}
	if msgShareSpNoi != `Nơi hiện sản phẩm Dezon phải có dạng {"spNoi": {"sanpham": true | false, "boc": true | false}}` {
		t.Error("câu lỗi spNoi bị đổi")
	}
}

// Dòng cũ (chưa có noi_sp, database chưa migrate 0098) hoặc noi_sp thiếu khoá: coi như mọi nơi hiện.
func TestDezonShareSpNoiRowCu(t *testing.T) {
	c := shareFromRow(omap.Of("che_do_du_an", "all"))
	if js(t, c.noiOut()) != `{"sanpham":true,"boc":true}` || c.contract("dz").SpOff() {
		t.Fatalf("dòng không có noi_sp: %s", js(t, c.noiOut()))
	}
	c = shareFromRow(omap.Of("noi_sp", omap.Of("boc", false, "la", false)))
	if js(t, c.noiOut()) != `{"sanpham":true,"boc":false}` || c.contract("dz").SpAt("boc") {
		t.Fatalf("noi_sp thiếu khoá: %s", js(t, c.noiOut()))
	}
}

// GET /dezon-share/mine: mọi người đăng nhập; công ty của phiên, không có chia sẻ = cả hai true.
func TestDezonShareMineHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newShareFake()
	s := shareSvc(f)
	if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("spNoi", omap.Of("sanpham", false))); err != nil {
		t.Fatal(err)
	}
	call := func(a *actor.Actor, ct string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) {
			if a != nil {
				actor.Set(c, a)
			}
			if ct != "" {
				c.Request = c.Request.WithContext(tenant.With(c.Request.Context(), tenant.Ctx{UID: "x", Role: "staff", CongTyID: ct}))
			}
		})
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/dezon-share/mine", nil))
		return w.Code, w.Body.String()
	}
	if code, out := call(staffA, "c1"); code != 200 || out != `{"ok":true,"result":{"spNoi":{"sanpham":false,"boc":true},`+
		`"brandNoi":{"sanpham":{"default":"hidden","levels":{}},"boc":{"default":"price","levels":{}},"ncc":{"default":"price","levels":{}}},"ownNcc":[],"ownNccBrands":{}}}` {
		t.Fatalf("c1 = %d %s", code, out)
	}
	for _, ct := range []string{"c2", "dz", ""} {
		if code, out := call(staffA, ct); code != 200 || out != `{"ok":true,"result":{"spNoi":{"sanpham":true,"boc":true},`+
			`"brandNoi":{"sanpham":{"default":"price","levels":{}},"boc":{"default":"price","levels":{}},"ncc":{"default":"price","levels":{}}},"ownNcc":[],"ownNccBrands":{}}}` {
			t.Errorf("%q = %d %s", ct, code, out)
		}
	}
	if code, _ := call(nil, "c1"); code != 401 {
		t.Errorf("chưa đăng nhập = %d", code)
	}
}

func TestThieuCotNoiSp(t *testing.T) {
	for _, c := range []struct {
		msg  string
		want bool
	}{
		{"column chia_se_dezon.noi_sp does not exist", true},
		{`column "catalog_places" does not exist`, true},
		{"column chia_se_dezon.khac does not exist", false},
		{"mất kết nối", false},
	} {
		if got := thieuCotNoiSp(errors.New(c.msg)); got != c.want {
			t.Errorf("%q = %v", c.msg, got)
		}
	}
	if thieuCotNoiSp(nil) {
		t.Error("nil")
	}
}
