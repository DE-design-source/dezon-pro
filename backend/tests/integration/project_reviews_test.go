package integration

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/modules/projects"
	"qspro-backend/internal/modules/purchasing"
	"qspro-backend/internal/modules/quotations"
	"qspro-backend/internal/modules/takeoff"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// khoRong: kho sản phẩm rỗng cho bootstrap.
type khoRong struct{}

func (khoRong) GetProductsCached(context.Context) ([]any, error) { return []any{}, nil }

// Duyệt dự án lên Danh sách dự án (N63, migration 0103) trên database thử: B gửi duyệt, super duyệt, C (nhận chia sẻ) và công ty chính A xem
// được mà JSON không có khách, địa chỉ, ghi chú, giá, tài liệu; D (chế độ none) không thấy; ghi -> 403; gỡ / xoá dự án -> hết thấy.
func TestProjectReviewsIsolation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/[^/?]*(test|tmp)[^/?]*(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử (tên có test / tmp)")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var has bool
	if err := pool.QueryRow(bg, `select to_regclass('public.idx_dezon_reviews_ref_key') is not null`).Scan(&has); err != nil || !has {
		t.Skip("database thử chưa migrate 0103_dezon_reviews_projects (TEST_DATABASE_URL)")
	}
	var mainID string
	_ = pool.QueryRow(bg, `select id::text from companies where is_main limit 1`).Scan(&mainID)
	if mainID == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	sweep := func() {
		for _, q := range []string{
			`delete from dezon_reviews where ref_key like 'ZZ\_PEER%'`,
			`delete from quotation_lines where project_code like 'ZZ\_PEER%'`,
			`delete from cost_estimate_lines where project_code like 'ZZ\_PEER%'`,
			`delete from project_data_entries where project_code like 'ZZ\_PEER%'`,
			`delete from projects where project_code like 'ZZ\_PEER%'`,
			`delete from users where username like 'zz\_peer%'`,
			`delete from companies where code like 'zz-peer-%'`,
		} {
			_, _ = pool.Exec(bg, q)
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	ids, ai := map[string]any{"a": mainID}, map[string]*actor.Actor{"a": {UID: "zz", U: "zz_peer_a", R: "super", CT: mainID}}
	for _, k := range []string{"b", "c", "d"} {
		ct, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_PEER công ty "+k, "ma", "zz-peer-"+k, "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		ids[k] = ct[0].Val("id")
		u, err := db.InsertOne(bg, "users", omap.Of("username", "zz_peer_"+k, "ho_ten", "ZZ peer", "password_hash", "x", "role", "admin",
			"perms", "", "active", true, "cong_ty_id", ids[k]), no)
		if err != nil {
			t.Fatal(err)
		}
		ai[k] = &actor.Actor{UID: u[0].Val("id"), U: "zz_peer_" + k, R: "admin", CT: ids[k]}
	}
	req := func(k string) (context.Context, *actor.Actor) { // mỗi lần gọi = 1 request
		return reqcache.With(tenant.With(bg, tenant.Ctx{UID: ai[k].UID, Role: ai[k].R, CongTyID: ids[k]})), ai[k]
	}

	const b1, b2 = "ZZ_PEER_B1", "ZZ_PEER_B2"
	ctxB, _ := req("b")
	for _, ma := range []string{b1, b2} {
		if _, err := db.InsertOne(ctxB, "du_an", omap.Of("ma_da", ma, "ten_du_an", "ZZ nhà "+ma, "khach_hang", "KHACHKIN", "sdt", "0912345678",
			"dia_chi", "Số 9 NGOKIN, ZZ Hà Nội", "trang_thai", "Đang thực hiện", "ghi_chu", "GHICHUDA",
			"gioi_thieu", "GIOITHIEUKIN", "kien_truc_su", "KTSKIN", "nha_thau_thi_cong", "NHATHAUKIN", "quy_mo", "QUYMOKIN", "nguoi_tao", "zz_peer_b")); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(ctxB, "db_bao_gia", []*omap.Map{omap.Of("ma_du_an", ma, "sort_no", 1.0, "stt", "1", "nhom", "3.2.1",
			"ten_sp", "ZZ đèn", "thuong_hieu", "ZZ hãng", "nha_cung_cap", "ZZ NCC", "so_luong", 2.0, "gia_ban_le", 76543.0, "ck_dai_ly_pct", 30.0,
			"gia_dai_ly", 53580.0, "loi_nhuan_pct", 20.0, "gia_ban", 87654.0, "don_gia", 87654.0, "thanh_tien", 175308.0, "ghi_chu", "GHICHUDONG",
			"extra", omap.Of("link", "https://noibo.vn/LINKKIN"))}); err != nil {
			t.Fatal(err)
		}
		for _, kv := range [][2]any{
			{"anhDuAn", []any{"https://x/zz.jpg"}},
			{"nccThem", []any{omap.Of("ten", "ZZ NCC tay", "sdt", "0987654321")}},
			{"phanTho", []any{omap.Of("ten", "PHANTHOKIN", "gia", 5555.0)}},
			{"bgHist", []any{omap.Of("ten", "BGHISTKIN")}},
			{"mhPay", omap.Of("MHPAYKIN", 1.0)},
			{"boqFiles", []any{omap.Of("url", "BOQKIN")}},
		} {
			if _, err := db.InsertOne(ctxB, "du_an_data", omap.Of("ma_da", ma, "khoa", kv[0], "gia_tri", kv[1])); err != nil {
				t.Fatal(err)
			}
		}
	}

	cfg := &config.Config{}
	accessSvc := access.New(access.Deps{DB: db, Cfg: cfg})
	takeoffSvc := takeoff.New(takeoff.Deps{DB: db, Cfg: cfg, Access: accessSvc, Share: accessSvc})
	projSvc := projects.New(projects.Deps{DB: db, Cfg: cfg, Catalog: khoRong{}, Lines: takeoffSvc, Access: accessSvc, Share: accessSvc})
	takeoffSvc.SetSharedOpener(projSvc)
	quoteSvc := quotations.New(quotations.Deps{DB: db, Cfg: cfg, Lines: takeoffSvc, Projects: projSvc, Access: accessSvc, Share: accessSvc,
		Shared: projSvc})
	purchSvc := purchasing.New(purchasing.Deps{DB: db, Cfg: cfg, Access: accessSvc, Shared: projSvc})
	super := &actor.Actor{UID: "zz-super", U: "zz_super", R: "super"}
	for k, body := range map[string]*omap.Map{"c": omap.Of("projects", "selected", "projectCodes", []any{}), "d": omap.Of("projects", "none")} {
		if _, err := accessSvc.SetDezonShare(bg, super, jsval.Str(ids[k]), body); err != nil {
			t.Fatal(err)
		}
	}

	thay := func(k, ma string) *omap.Map { // dự án ma trong danh sách của công ty k
		t.Helper()
		ctx, a := req(k)
		list, err := projSvc.GetProjectsFor(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range list {
			if m := jsval.AsMap(x); m.Val("maDA") == ma {
				return m
			}
		}
		return nil
	}
	js := func(v any, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		s, err := omap.MarshalString(v)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	resolve := func(ma string, ok bool, note string) error {
		ctx := reqcache.With(tenant.With(bg, tenant.Ctx{UID: "zz-super", Role: "super", CongTyID: ids["b"], ViewAs: jsval.Str(ids["b"])}))
		_, err := projSvc.ResolveProjectReview(ctx, super, ma, ok, note)
		return err
	}
	muon := func(what string, err error, code int) {
		t.Helper()
		if st, _ := apperr.Status(err); err == nil || st != code {
			t.Fatalf("%s: %v, cần %d", what, err, code)
		}
	}

	// 1. chưa gửi / đang chờ: không công ty nào thấy
	ctx, a := req("c")
	_, err = projSvc.RequestListProject(ctx, a, b1)
	muon("C gửi dự án của B", err, 404)
	if d := jsval.AsMap(thay("b", b1).Val("duyetDS")); d.Val("trangThai") != "" {
		t.Fatalf("duyetDS chưa gửi: %v", d)
	}
	for _, ma := range []string{b1, b2} {
		ctx, a = req("b")
		if _, err := projSvc.RequestListProject(ctx, a, ma); err != nil {
			t.Fatal(err)
		}
	}
	ctx, a = req("b")
	_, err = projSvc.RequestListProject(ctx, a, b1)
	muon("gửi lần 2", err, 409)
	if d := jsval.AsMap(thay("b", b1).Val("duyetDS")); d.Val("trangThai") != "cho" {
		t.Fatalf("duyetDS: %v", d)
	}
	if thay("a", b1) != nil || thay("c", b1) != nil {
		t.Fatal("chưa duyệt mà công ty khác thấy")
	}

	// 2. duyệt B1: A và C thấy, D (none) không; B2 còn chờ thì không lộ
	if err := resolve(b1, true, ""); err != nil {
		t.Fatal(err)
	}
	muon("duyệt lần 2", resolve(b1, true, ""), 409)
	if thay("d", b1) != nil || thay("c", b2) != nil {
		t.Fatal("none / chưa duyệt mà thấy")
	}
	if p := thay("b", b1); p.Val("khachHang") != "KHACHKIN" || p.Has("duAnChung") {
		t.Fatalf("dự án của chính B bị đổi: %v", p)
	}
	kin := []string{"GIOITHIEUKIN", "KTSKIN", "NHATHAUKIN", "QUYMOKIN", "KHACHKIN", "0912345678", "NGOKIN", "GHICHUDA", "GHICHUDONG", "LINKKIN", "76543", "53580", "87654", "175308", "0987654321",
		"PHANTHOKIN", "5555", "BGHISTKIN", "MHPAYKIN", "BOQKIN", "zz_peer_b"}
	for _, k := range []string{"a", "c"} {
		p := thay(k, b1)
		if p == nil || p.Val("duAnChung") != true || p.Val("dungChung") != true || p.Val("diaChi") != "ZZ Hà Nội" {
			t.Fatalf("%s không thấy dự án chung đúng dạng: %v", k, p)
		}
		out := map[string]string{"danh sách": js(p, nil)}
		ctx, a := req(k)
		boot, err := projSvc.BootstrapFor(ctx, a, b1)
		if err != nil {
			t.Fatal(err)
		}
		// công ty chính A có dữ liệu thật của mình trong bootstrap: chỉ soi phần của dự án chung
		out["bootstrap dòng"] = js(boot.Val("lines"), nil)
		if !strings.Contains(out["bootstrap dòng"], "ZZ đèn") {
			t.Fatalf("%s: bootstrap thiếu dòng: %s", k, out["bootstrap dòng"])
		}
		ctx, a = req(k)
		ls, err := takeoffSvc.GetLinesFor(ctx, a, b1)
		out["dòng"] = js(ls, err)
		if len(ls) != 1 || jsval.Get(ls[0], "ten") != "ZZ đèn" || jsval.Get(ls[0], "ncc") != "ZZ NCC" {
			t.Fatalf("%s: dòng dự án chung: %v", k, ls)
		}
		ctx, a = req(k)
		d, err := projSvc.GetProjDataFor(ctx, a, b1)
		out["dữ liệu rời"] = js(d, err)
		if !strings.Contains(out["dữ liệu rời"], "https://x/zz.jpg") || !strings.Contains(out["dữ liệu rời"], "ZZ NCC tay") {
			t.Fatalf("%s: thiếu ảnh / NCC: %s", k, out["dữ liệu rời"])
		}
		ctx, a = req(k)
		all, err := projSvc.ProjectStatsFor(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		ctx, a = req(k)
		one, err := projSvc.ProjectStatsOf(ctx, a, b1)
		out["số liệu ?maDA="] = js(one, err)
		out["số liệu"] = js(statCuaDA(all, b1), nil)
		if x := js(statCuaDA(one, b1), nil); x != out["số liệu"] || x == "null" {
			t.Fatalf("%s: số liệu hàng loạt khác ?maDA=:\n%s\n%s", k, out["số liệu"], x)
		}
		ctx, a = req(k)
		cv, err := quoteSvc.GetCoverOrInitFor(ctx, a, b1)
		out["tờ bìa"] = js(cv, err)
		ctx, a = req(k)
		cv, err = quoteSvc.BuildCoverFromTemplateFor(ctx, a, b1)
		out["tờ bìa mẫu"] = js(cv, err)
		for noi, s := range out {
			for _, x := range kin {
				if strings.Contains(s, x) {
					t.Errorf("%s: %s lộ %q: %s", k, noi, x, s)
				}
			}
		}
	}

	// 3. D: không mở được bằng mã; C: ghi / xuất -> 403
	ctx, a = req("d")
	if ls, err := takeoffSvc.GetLinesFor(ctx, a, b1); err != nil || len(ls) != 0 {
		t.Fatalf("D đọc dòng: %v %v", ls, err)
	}
	ctx, a = req("d")
	if d, err := projSvc.GetProjDataFor(ctx, a, b1); err == nil && d.Len() != 0 {
		t.Fatalf("D đọc dữ liệu: %v", d)
	}
	for name, f := range map[string]func(ctx context.Context, a *actor.Actor) error{
		"sửa dự án": func(c context.Context, a *actor.Actor) error {
			_, err := projSvc.UpdateProjectFor(c, a, b1, omap.Of("ten", "x"))
			return err
		},
		"xoá dự án": func(c context.Context, a *actor.Actor) error {
			_, err := projSvc.DeleteProjectFor(c, a, b1)
			return err
		},
		"ghi dữ liệu": func(c context.Context, a *actor.Actor) error {
			_, err := projSvc.SetProjDataFor(c, a, b1, "anhDuAn", []any{})
			return err
		},
		"thêm dòng": func(c context.Context, a *actor.Actor) error {
			_, err := takeoffSvc.AddBlankLineFor(c, a, b1, nil)
			return err
		},
		"lưu tờ bìa": func(c context.Context, a *actor.Actor) error {
			_, err := quoteSvc.SaveCoverFor(c, a, b1, []any{})
			return err
		},
		"đơn mua hàng": func(c context.Context, a *actor.Actor) error {
			_, err := purchSvc.SendPurchaseRequestGated(c, a, omap.Of("maDA", b1, "orders", []any{}))
			return err
		},
	} {
		for _, k := range []string{"a", "c"} {
			ctx, a := req(k)
			err := f(ctx, a)
			muon(k+" "+name, err, 403)
			if err.Error() != contracts.MsgPeerShareRO {
				t.Fatalf("%s %s: %v", k, name, err)
			}
		}
	}
	ctx, a = req("c")
	_, err = quoteSvc.ExportBaoGiaFor(ctx, a, b1, []any{}, nil, nil, nil, nil, nil, nil, nil)
	muon("xuất báo giá", err, 403)

	// 4. đổi tên thấy ngay; super gỡ -> hết; gửi lại + duyệt -> lại thấy; xoá dự án -> dòng duyệt đi theo
	if _, err := pool.Exec(bg, `update projects set project_name = 'ZZ tên mới' where project_code = $1`, b1); err != nil {
		t.Fatal(err)
	}
	if p := thay("c", b1); p == nil || p.Val("ten") != "ZZ tên mới" {
		t.Fatalf("đổi tên: %v", p)
	}
	if err := resolve(b1, false, "Ảnh mờ"); err != nil {
		t.Fatal(err)
	}
	if thay("c", b1) != nil || jsval.AsMap(thay("b", b1).Val("duyetDS")).Val("lyDo") != "Ảnh mờ" {
		t.Fatal("gỡ rồi mà còn thấy / thiếu lý do")
	}
	ctx, a = req("b")
	if _, err := projSvc.RequestListProject(ctx, a, b1); err != nil {
		t.Fatal(err)
	}
	if err := resolve(b1, true, ""); err != nil || thay("c", b1) == nil {
		t.Fatalf("duyệt lại: %v", err)
	}
	ctx, a = req("b")
	if _, err := projSvc.DeleteProjectFor(ctx, a, b1); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(bg, `select count(*) from dezon_reviews where ref_key like 'ZZ\_PEER%'`).Scan(&n); err != nil || n != 1 || thay("c", b1) != nil {
		t.Fatalf("xoá dự án: còn %d dòng duyệt (cần 1 của B2), %v", n, err)
	}
}

// statCuaDA: phần số liệu của dự án ma trong {projects: [...]} hoặc {projects: {ma: ...}}.
func statCuaDA(r *omap.Map, ma string) any {
	var out any
	r.Each(func(_ string, v any) {
		if m := jsval.AsMap(v); m != nil && m.Has(ma) {
			out = m.Val(ma)
		}
		for _, x := range jsval.AsArray(v) {
			if m := jsval.AsMap(x); m != nil && m.Val("maDA") == ma {
				out = m
			}
		}
	})
	return out
}
