package integration

import (
	"context"
	"os"
	"regexp"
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

// Dự án Dezon chia sẻ cho công ty B (service thật, qspro_gotest đã migrate 0095): công ty chính có sẵn trong database thử (A), công ty
// nhận B và công ty thường C tạo mới tiền tố ZZ_. B không có dòng chia sẻ -> không thấy; "selected" -> chỉ dự án được chọn; dự án của
// C không bao giờ lộ; ghi -> 403 và dữ liệu của A không đổi; cắt theo phần (gia / von / khach / boc).
func TestDezonSharedProjects(t *testing.T) {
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
	if err := pool.QueryRow(bg, `select to_regclass('public.dezon_shares') is not null`).Scan(&has); err != nil || !has {
		t.Skip("database thử chưa migrate 0095_dezon_shares (TEST_DATABASE_URL)")
	}
	var mainID string
	_ = pool.QueryRow(bg, `select id::text from companies where is_main limit 1`).Scan(&mainID)
	if mainID == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	sweep := func() {
		for _, q := range []string{
			`delete from quotation_lines where project_code like 'ZZ\_SPDZ%'`,
			`delete from cost_estimate_lines where project_code like 'ZZ\_SPDZ%'`,
			`delete from project_data_entries where project_code like 'ZZ\_SPDZ%'`,
			`delete from purchase_orders where project_code like 'ZZ\_SPDZ%'`,
			`delete from projects where project_code like 'ZZ\_SPDZ%'`,
			`delete from users where username like 'zz\_spdz%'`,
			`delete from companies where code like 'zz-spdz-%'`,
		} {
			_, _ = pool.Exec(bg, q)
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	ids := map[string]any{"a": mainID}
	for _, k := range []string{"b", "c"} {
		ct, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_SPDZ công ty "+k, "ma", "zz-spdz-"+k, "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		ids[k] = ct[0].Val("id")
	}
	u, err := db.InsertOne(bg, "users", omap.Of("username", "zz_spdz_b", "ho_ten", "ZZ spdz", "password_hash", "x", "role", "admin",
		"perms", "", "active", true, "cong_ty_id", ids["b"]), no)
	if err != nil {
		t.Fatal(err)
	}
	me := &actor.Actor{UID: u[0].Val("id"), U: "zz_spdz_b", R: "admin", CT: ids["b"]}
	ctxOf := func(k string, uid any) context.Context { // mỗi lần gọi = 1 request (bộ đệm mới)
		return reqcache.With(tenant.With(bg, tenant.Ctx{UID: uid, Role: "admin", CongTyID: ids[k]}))
	}
	ctxA, ctxC := ctxOf("a", "zz"), ctxOf("c", "zz")
	for _, p := range []struct {
		ctx  context.Context
		code string
	}{{ctxA, "ZZ_SPDZ_A1"}, {ctxA, "ZZ_SPDZ_A2"}, {ctxC, "ZZ_SPDZ_C1"}} {
		if _, err := db.InsertOne(p.ctx, "du_an", omap.Of("ma_da", p.code, "ten_du_an", "ZZ dự án "+p.code, "khach_hang", "ZZ Ông Khách",
			"sdt", "0900000000", "dia_chi", "ZZ Hà Nội", "trang_thai", "Đang thực hiện")); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(p.ctx, "db_bao_gia", []*omap.Map{omap.Of("ma_du_an", p.code, "sort_no", 1.0, "stt", "1", "nhom", "3.2.1",
			"ten_sp", "ZZ đèn", "so_luong", 2.0, "gia_ban_le", 1000.0, "ck_dai_ly_pct", 30.0, "gia_dai_ly", 700.0, "loi_nhuan_pct", 20.0,
			"gia_ban", 1200.0, "don_gia", 1200.0, "thanh_tien", 2400.0)}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.InsertOne(p.ctx, "du_an_data", omap.Of("ma_da", p.code, "khoa", "anhDuAn", "gia_tri", []any{"https://x/zz.jpg"})); err != nil {
			t.Fatal(err)
		}
	}

	cfg := &config.Config{}
	accessSvc := access.New(access.Deps{DB: db, Cfg: cfg})
	takeoffSvc := takeoff.New(takeoff.Deps{DB: db, Cfg: cfg, Access: accessSvc, Share: accessSvc})
	projSvc := projects.New(projects.Deps{DB: db, Cfg: cfg, Lines: takeoffSvc, Access: accessSvc, Share: accessSvc})
	takeoffSvc.SetSharedOpener(projSvc)
	quoteSvc := quotations.New(quotations.Deps{DB: db, Cfg: cfg, Lines: takeoffSvc, Projects: projSvc, Access: accessSvc, Share: accessSvc,
		Shared: projSvc})
	purchSvc := purchasing.New(purchasing.Deps{DB: db, Cfg: cfg, Access: accessSvc, Shared: projSvc})

	super := &actor.Actor{UID: "zz-super", U: "zz_super", R: "super"}
	share := func(body *omap.Map) {
		t.Helper()
		if _, err := accessSvc.SetDezonShare(bg, super, jsval.Str(ids["b"]), body); err != nil {
			t.Fatal(err)
		}
	}
	listB := func() map[string]*omap.Map {
		t.Helper()
		list, err := projSvc.GetProjectsFor(ctxOf("b", me.UID), me)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]*omap.Map{}
		for _, p := range list {
			m := jsval.AsMap(p)
			out[jsval.S(m.Val("maDA"))] = m
		}
		return out
	}
	linesB := func(code string) []any {
		t.Helper()
		ls, err := takeoffSvc.GetLinesFor(ctxOf("b", me.UID), me, code)
		if err != nil {
			t.Fatal(err)
		}
		return ls
	}

	// 1. chưa có dòng chia sẻ: không thấy gì của A
	if l := listB(); l["ZZ_SPDZ_A1"] != nil || l["ZZ_SPDZ_C1"] != nil {
		t.Fatalf("chưa chia sẻ mà thấy dự án công ty khác: %v", l)
	}
	if ls := linesB("ZZ_SPDZ_A1"); len(ls) != 0 {
		t.Fatalf("chưa chia sẻ mà đọc được dòng: %v", ls)
	}

	// 2. chọn A1, phần mặc định (gia, boc, anh, taiLieu; không von, khach)
	share(omap.Of("projects", "selected", "projectCodes", []any{"ZZ_SPDZ_A1"}))
	l := listB()
	p := l["ZZ_SPDZ_A1"]
	if p == nil || l["ZZ_SPDZ_A2"] != nil || l["ZZ_SPDZ_C1"] != nil {
		t.Fatalf("selected: %v", l)
	}
	keys := p.Keys()
	if keys[len(keys)-3] != "dungChung" || keys[len(keys)-2] != "phanChiaSe" || keys[len(keys)-1] != "hienBangDK" || p.Val("khachHang") != "" || p.Val("sdt") != "" ||
		p.Val("diaChi") != "" {
		t.Fatalf("dự án chia sẻ: %v", p)
	}
	t.Logf("khoá cuối dự án chia sẻ: dungChung=%v phanChiaSe=%v", p.Val("dungChung"), p.Val("phanChiaSe"))
	ls := linesB("ZZ_SPDZ_A1")
	if len(ls) != 1 {
		t.Fatalf("dòng A1: %v", ls)
	}
	ln := jsval.AsMap(ls[0])
	if ln.Val("donGiaVon") != 0.0 || ln.Val("chietKhau") != 0.0 || ln.Val("thanhTienVon") != 0.0 || ln.Val("thanhTienBan") != 2400.0 {
		t.Fatalf("dòng A1 không chia sẻ giá vốn: %v", ln)
	}
	if ls := linesB("ZZ_SPDZ_A2"); len(ls) != 0 {
		t.Fatalf("A2 không được chọn mà đọc được: %v", ls)
	}
	d, err := projSvc.GetProjDataFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1")
	if err != nil || !d.Has("anhDuAn") {
		t.Fatalf("dữ liệu A1: %v %v", d, err)
	}
	cv, err := quoteSvc.GetCoverOrInitFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1")
	if err != nil {
		t.Fatal(err)
	}
	sum := 0.0
	for _, r := range cv {
		sum += jsval.Num0(jsval.Get(r, "chiPhi"))
	}
	if sum == 0 {
		t.Fatalf("tờ bìa A1 (dựng từ mẫu) không có chi phí: %v", cv)
	}

	// 3. ghi -> 403, dữ liệu A giữ nguyên
	var nBefore int
	_ = pool.QueryRow(bg, `select count(*) from quotation_lines where project_code like 'ZZ\_SPDZ\_A%'`).Scan(&nBefore)
	forbid := func(name string, err error) {
		t.Helper()
		if st, _ := apperr.Status(err); st != 403 || err.Error() != contracts.MsgDezonShareRO {
			t.Fatalf("%s: %v", name, err)
		}
	}
	_, err = projSvc.UpdateProjectFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1", omap.Of("ten", "ZZ đổi"))
	forbid("sửa dự án", err)
	_, err = projSvc.DeleteProjectFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1")
	forbid("xoá dự án", err)
	_, err = projSvc.SetProjDataFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1", "anhDuAn", []any{})
	forbid("ghi dữ liệu", err)
	_, err = takeoffSvc.AddBlankLineFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1", nil)
	forbid("thêm dòng", err)
	_, err = quoteSvc.SaveCoverFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1", []any{})
	forbid("lưu tờ bìa", err)
	_, err = purchSvc.SendPurchaseRequestGated(ctxOf("b", me.UID), me, omap.Of("maDA", "ZZ_SPDZ_A1", "orders", []any{}))
	forbid("đơn mua hàng", err)
	var nAfter int
	var ten string
	_ = pool.QueryRow(bg, `select count(*) from quotation_lines where project_code like 'ZZ\_SPDZ\_A%'`).Scan(&nAfter)
	_ = pool.QueryRow(bg, `select project_name from projects where project_code = 'ZZ_SPDZ_A1'`).Scan(&ten)
	if nAfter != nBefore || ten != "ZZ dự án ZZ_SPDZ_A1" {
		t.Fatalf("dữ liệu A bị đổi: dòng %d -> %d, tên %q", nBefore, nAfter, ten)
	}

	// 4. không chia sẻ giá bán, có khách
	share(omap.Of("parts", omap.Of("gia", false, "von", true, "khach", true)))
	if p := listB()["ZZ_SPDZ_A1"]; p == nil || p.Val("khachHang") != "ZZ Ông Khách" {
		t.Fatalf("chia sẻ khách: %v", p)
	}
	ln = jsval.AsMap(linesB("ZZ_SPDZ_A1")[0])
	if ln.Val("thanhTienBan") != 0.0 || ln.Val("donGiaBan") != 0.0 || ln.Val("donGiaVon") != 1000.0 {
		t.Fatalf("không chia sẻ giá bán: %v", ln)
	}
	cv, _ = quoteSvc.GetCoverOrInitFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1")
	for _, r := range cv {
		if jsval.Num0(jsval.Get(r, "chiPhi")) != 0 {
			t.Fatalf("tờ bìa còn giá bán: %v", r)
		}
	}

	// 5. không chia sẻ bảng bóc tách
	share(omap.Of("parts", omap.Of("gia", true, "boc", false)))
	if ls := linesB("ZZ_SPDZ_A1"); len(ls) != 0 {
		t.Fatalf("không chia sẻ bóc tách mà có dòng: %v", ls)
	}
	if cv, _ := quoteSvc.GetCoverOrInitFor(ctxOf("b", me.UID), me, "ZZ_SPDZ_A1"); len(cv) != 0 {
		t.Fatalf("không chia sẻ bóc tách mà có tờ bìa: %v", cv)
	}

	// 6. tất cả: dự án của C (không phải công ty chính) vẫn không lộ
	share(omap.Of("projects", "all", "projectCodes", nil))
	l = listB()
	if l["ZZ_SPDZ_A1"] == nil || l["ZZ_SPDZ_A2"] == nil || l["ZZ_SPDZ_C1"] != nil {
		t.Fatalf("all: A1 %v A2 %v C1 %v", l["ZZ_SPDZ_A1"] != nil, l["ZZ_SPDZ_A2"] != nil, l["ZZ_SPDZ_C1"] != nil)
	}
	if _, _, ok, err := projSvc.SharedProject(ctxOf("b", me.UID), me, "ZZ_SPDZ_C1"); ok || err != nil {
		t.Fatalf("dự án của C mở được: %v %v", ok, err)
	}
	if ls := linesB("ZZ_SPDZ_C1"); len(ls) != 0 {
		t.Fatalf("đọc được dòng của C: %v", ls)
	}
	// công ty chính tự đọc dự án của mình: như cũ (không đánh dấu chia sẻ)
	la, err := projSvc.GetProjectsFor(ctxA, &actor.Actor{UID: "zz", U: "zz", R: "super", CT: mainID})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range la {
		if jsval.AsMap(x).Has("dungChung") {
			t.Fatalf("công ty chính thấy dự án của mình là chia sẻ: %v", x)
		}
	}
}
