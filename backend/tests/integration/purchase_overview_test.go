package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// GET /purchase-overview trên server thật (database THỬ qspro_gotest): tài khoản mặc định Ẩn theo thương hiệu chỉ nhận đơn / phiếu của dự án
// có dòng của thương hiệu không bị ẩn; nhân viên thường (có / không có giới hạn giá) vẫn nhận mọi đơn của công ty; không ai nhận đơn của công ty khác.
// projects = đúng phần có đơn / phiếu của GET /projects cùng tài khoản, cùng thứ tự; soDuAn = số dự án ở đó.
func TestPurchaseOverviewNhaCungCap_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "it"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	bg := context.Background()
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	sfx := strconv.FormatInt(time.Now().UnixNano(), 36)
	ses := tokSessions{}
	nguoi := func(ct, key string, seller, luat bool) {
		var id string
		user := strings.ToLower("zz_po_" + key + "_" + sfx)
		if err := pool.QueryRow(bg, `insert into users (username, full_name, password_hash, role, company_id, permissions)
			values ($1, $1, 'x', 'staff', $2, 'muahang') returning id::text`, user, ct).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from users where id = $1`, id) })
		ses[key] = &actor.Actor{UID: id, U: user, R: "staff", CT: ct}
		if !luat {
			return
		}
		muc := "view"
		if seller {
			muc = "hidden"
		}
		if _, err := pool.Exec(bg, `insert into access_supplier_scopes (company_id, user_id, default_brand_level, brand_levels, updated_by, updated_at)
			values ($1, $2, $3, '{"TH Y": "price"}', 'zz', now())`, ct, id, muc); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []string{"A", "B"} {
		var ct string
		if err := pool.QueryRow(bg, `insert into companies (name, code, features) values ($1, $2, 'muahang') returning id::text`,
			"ZZ_PO_"+k, "zz_po_"+strings.ToLower(k)+sfx).Scan(&ct); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from companies where id = $1`, ct) })
		nguoi(ct, k+"ncc", true, true)
		nguoi(ct, k+"nv", false, true)
		nguoi(ct, k+"td", false, false)
		ctx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct})
		for i, p := range []string{"X", "Y", "Ytrong", "Ymat"} { // Ytrong: không có đơn; Ymat: đơn còn, dự án đã xoá
			ncc, ma := p[:1], "ZZ_PO_"+k+p+sfx
			t.Cleanup(func() {
				for _, q := range []string{`delete from purchase_proposals where project_code = $1`, `delete from purchase_orders where project_code = $1`,
					`delete from quotation_lines where project_code = $1`, `delete from projects where project_code = $1`} {
					if _, err := pool.Exec(bg, q, ma); err != nil {
						t.Error(err)
					}
				}
			})
			for _, x := range []struct {
				tbl string
				row *omap.Map
			}{
				{"du_an", omap.Of("ma_da", ma, "ten_du_an", "Nhà "+p, "ten_ban_nhap", "V"+p, "nguoi_tao", "zz",
					"ngay_tao", fmt.Sprintf("2026-12-0%dT00:00:00Z", i+1))},
				{"db_bao_gia", omap.Of("ma_du_an", ma, "sort_no", 1.0, "ten_sp", "Đèn", "nha_cung_cap", "NCC "+ncc, "thuong_hieu", "TH "+ncc, "so_luong", 1.0)},
				{"don_mua_hang", omap.Of("ma_don", "MH-"+ma, "ma_du_an", ma, "nha_cung_cap", "NCC "+ncc, "ngay_gui", "2026-12-01T00:00:00Z")},
				{"de_xuat", omap.Of("ma_de_xuat", "CK-"+ma, "loai", "ck", "ma_du_an", ma, "nha_cung_cap", "NCC "+ncc, "ngay_gui", "2026-12-01T00:00:00Z")},
			} {
				if p == "Ytrong" && (x.tbl == "don_mua_hang" || x.tbl == "de_xuat") || p == "Ymat" && x.tbl != "don_mua_hang" {
					continue
				}
				if _, err := d.DB.InsertOne(ctx, x.tbl, x.row); err != nil {
					t.Fatalf("%s: %v", x.tbl, err)
				}
			}
		}
	}
	d.Sessions.Set(ses)
	goi := func(tok, path string, out any) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/v1"+path, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		srv.Engine().ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s %s: %d %s", tok, path, w.Code, w.Body.String())
		}
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
		return w
	}
	type duAn struct{ MaDA, Ten, TenBanNhap string }
	for _, c := range []struct {
		tok, want string
		mat       bool // nhận đơn của dự án đã xoá (giao diện bỏ vì không có trong projects)
		soDuAn    int
	}{{"Ancc", "AY", false, 2}, {"Anv", "AX AY", true, 3}, {"Atd", "AX AY", true, 3}, {"Bncc", "BY", false, 2}, {"Bnv", "BX BY", true, 3}, {"Btd", "BX BY", true, 3}} {
		var ds struct{ Result []duAn }
		var ov struct {
			Result struct {
				Projects []duAn
				SoDuAn   int
			}
		}
		goi(c.tok, "/projects", &ds)
		w := goi(c.tok, "/purchase-overview", &ov)
		mong := slices.DeleteFunc(slices.Clone(ds.Result), func(p duAn) bool { return strings.Contains(p.MaDA, "Ytrong") })
		if !slices.Equal(ov.Result.Projects, mong) || len(mong) != c.soDuAn-1 || ov.Result.SoDuAn != c.soDuAn || len(ds.Result) != c.soDuAn {
			t.Errorf("%s: projects %v (%d), GET /projects %v", c.tok, ov.Result.Projects, ov.Result.SoDuAn, ds.Result)
		}
		if co := strings.Contains(w.Body.String(), `"MH-ZZ_PO_`+c.tok[:1]+"Ymat"+sfx+`"`); co != c.mat {
			t.Errorf("%s: đơn của dự án đã xoá = %v, muốn %v", c.tok, co, c.mat)
		}
		for _, loai := range []string{"MH-", "CK-"} {
			got := []string{}
			for _, k := range []string{"AX", "AY", "BX", "BY"} {
				if strings.Contains(w.Body.String(), `"`+loai+"ZZ_PO_"+k+sfx+`"`) {
					got = append(got, k)
				}
			}
			if strings.Join(got, " ") != c.want {
				t.Errorf("%s nhận %s của %v, muốn %s", c.tok, loai, got, c.want)
			}
		}
	}
}
