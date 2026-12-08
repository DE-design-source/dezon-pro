package integration

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/modules/assistant"
	"qspro-backend/internal/modules/estimates"
	"qspro-backend/internal/modules/materials"
	"qspro-backend/internal/modules/projects"
	"qspro-backend/internal/modules/takeoff"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Dezbot ĐỀ XUẤT ghi trên database thử (service thật): người công ty A chỉ ra được thẻ cho dữ liệu của A (dự án / sản phẩm của B
// = không tìm thấy, kể cả đoán đúng mã), và máy chủ KHÔNG ghi gì khi chỉ đề xuất (mọi bảng liên quan giữ nguyên từng dòng).
func TestAssistantProposeTenantNoWrite(t *testing.T) {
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
	sweep := func() {
		for _, q := range []string{
			`delete from quotation_lines where project_code like 'ZZ\_asstdx%'`,
			`delete from project_histories where project_code like 'ZZ\_asstdx%'`,
			`delete from projects where project_code like 'ZZ\_asstdx%'`,
			`delete from products where product_code like 'ZZ\_asstdx%'`,
			`delete from users where username like 'zz\_asstdx%'`,
			`delete from companies where code like 'zz-asstdx-%'`,
		} {
			_, _ = pool.Exec(bg, q)
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	ids := map[string]any{}
	for _, k := range []string{"a", "b"} {
		ct, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_asstdx công ty "+k, "ma", "zz-asstdx-"+k, "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		ids[k] = ct[0].Val("id")
	}
	u, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstdx_ad", "ho_ten", "ZZ asstdx", "password_hash", "x", "role", "admin",
		"perms", "", "active", true, "cong_ty_id", ids["a"]), no)
	if err != nil {
		t.Fatal(err)
	}
	me := &actor.Actor{UID: u[0].Val("id"), U: "zz_asstdx_ad", R: "admin", CT: ids["a"]}
	ctxA := tenant.With(bg, tenant.Ctx{UID: me.UID, Role: "admin", CongTyID: ids["a"]})
	ctxB := tenant.With(bg, tenant.Ctx{UID: "zz", Role: "admin", CongTyID: ids["b"]})
	for _, p := range []struct {
		ctx       context.Context
		k, code   string
		ten       string
		tien, sl  float64
		maSP, ncc string
	}{{ctxA, "A", "ZZ_asstdx_A1", "ZZ_asstdx dự án A", 1500000, 2, "ZZ_asstdx_SPA", "ZZ NCC A"},
		{ctxB, "B", "ZZ_asstdx_B1", "ZZ_asstdx dự án B", 9900000, 7, "ZZ_asstdx_SPB", "ZZ NCC B"}} {
		if _, err := db.InsertOne(p.ctx, "du_an", omap.Of("ma_da", p.code, "ten_du_an", p.ten, "trang_thai", "Đang thực hiện")); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(p.ctx, "db_bao_gia", []*omap.Map{omap.Of("ma_du_an", p.code, "sort_no", 1.0, "stt", "1", "nhom", "3.2.1",
			"ten_sp", "ZZ_asstdx tấm "+p.k, "nha_cung_cap", p.ncc, "so_luong", p.sl, "gia_ban", p.tien, "don_gia", p.tien,
			"thanh_tien", p.tien*p.sl)}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.InsertOne(p.ctx, "db_san_pham", omap.Of("ma_sp", p.maSP, "ten_sp", "ZZ_asstdx đèn "+p.k, "nganh", "den",
			"thuong_hieu", "ZZHang"+p.k, "nha_cung_cap", p.ncc, "da_duyet", true)); err != nil {
			t.Fatal(err)
		}
	}

	// ảnh chụp toàn bộ dòng các bảng mà một lệnh ghi QS có thể chạm (dữ liệu + lịch sử + audit + thông báo + yêu cầu)
	snap := func() string {
		t.Helper()
		var b strings.Builder
		for _, tb := range []string{"quotation_lines", "products", "projects", "project_edit_requests", "project_histories",
			"product_histories", "audit_logs", "notifications", "delete_requests", "purchase_orders", "purchase_proposals",
			"project_data_entries", "companies", "users"} {
			var s string
			if err := pool.QueryRow(bg, `select count(*)::text || '/' || coalesce(md5(string_agg(x::text, '|' order by x::text)), '') from `+
				tb+` x`).Scan(&s); err != nil {
				t.Fatal(tb, err)
			}
			b.WriteString(tb + "=" + s + ";")
		}
		return b.String()
	}

	cfg := &config.Config{}
	accessSvc := access.New(access.Deps{DB: db, Cfg: cfg})
	matSvc := materials.New(materials.Deps{DuyetDelay: time.Minute, DB: db, Cfg: cfg, Access: accessSvc,
		Users: users.New(users.Deps{DB: db, Cfg: cfg, Access: accessSvc})}) // như routes.go: quyền duyệt SP đọc người dùng
	estSvc := estimates.New(estimates.Deps{DB: db, Cfg: cfg, Perms: matSvc, Access: accessSvc})
	takeoffSvc := takeoff.New(takeoff.Deps{DB: db, Cfg: cfg, Perms: matSvc, Saver: matSvc, Approval: matSvc, Access: accessSvc,
		WorkItems: estSvc})
	projSvc := projects.New(projects.Deps{DB: db, Cfg: cfg, Catalog: matSvc, Lines: takeoffSvc, Access: accessSvc, WorkItems: estSvc})
	call := func(name string, args map[string]any) gemini.FunctionCall {
		return gemini.FunctionCall{Name: name, Args: args}
	}
	r1 := []gemini.FunctionCall{
		call("proposeLineUpdate", map[string]any{"stt": []any{1.0}, "soLuong": 9.0}),
		call("proposeLineDelete", map[string]any{"stt": []any{1.0}}),
		call("proposeAddProduct", map[string]any{"ma": "ZZ_asstdx_SPB"}),
		call("proposeAddProduct", map[string]any{"ma": "ZZ_asstdx_SPA", "soLuong": 2.0})}
	r2 := []gemini.FunctionCall{
		call("proposeProductUpdate", map[string]any{"maSP": []any{"ZZ_asstdx_SPB"}, "ghiChu": "x"}),
		call("proposeProductDelete", map[string]any{"maSP": []any{"ZZ_asstdx_SPA", "ZZ_asstdx_SPB"}}),
		call("proposeProjectUpdate", map[string]any{"projectCode": "ZZ_asstdx_B1", "trangThai": "Hoàn thành"}),
		call("proposeLineUpdate", map[string]any{"projectCode": "ZZ_asstdx_B1", "stt": []any{1.0}, "soLuong": 1.0})}
	r3 := []gemini.FunctionCall{call("proposeProjectUpdate", map[string]any{"trangThai": "Hoàn thành"})}
	ai := &asstAI{script: []*gemini.Reply{{Calls: r1, Turn: gemini.ModelTurn("", r1...)}, {Calls: r2, Turn: gemini.ModelTurn("", r2...)},
		{Calls: r3, Turn: gemini.ModelTurn("", r3...)}, {Text: "Đã hiện thẻ", Turn: gemini.ModelTurn("Đã hiện thẻ")}}}
	svc := assistant.New(assistant.Deps{Access: accessSvc, Projects: projSvc, ProjectList: projSvc, ProjectData: projSvc,
		EditRequests: projSvc, Lines: takeoffSvc, Products: matSvc, ProductInfo: matSvc, WorkItems: estSvc, AI: ai})

	var spB string // id sản phẩm của B: không được có trong thucThi
	if err := pool.QueryRow(bg, `select id::text from products where product_code = 'ZZ_asstdx_SPB'`).Scan(&spB); err != nil {
		t.Fatal(err)
	}
	before := snap()
	// dự án đang mở là của B: 404 trước khi gọi Gemini
	_, err = svc.Chat(ctxA, me, omap.Of("projectCode", "ZZ_asstdx_B1", "tab", "boc",
		"messages", []any{omap.Of("role", "user", "text", "xoá dòng 1")}))
	if st, _ := apperr.Status(err); st != 404 || ai.n != 0 {
		t.Fatalf("dự án công ty khác phải 404 trước khi gọi Gemini: %v (gọi %d)", err, ai.n)
	}
	time.Sleep(2100 * time.Millisecond) // qua giới hạn 2 giây giữa 2 câu
	r, err := svc.Chat(ctxA, me, omap.Of("projectCode", "ZZ_asstdx_A1", "tab", "boc",
		"messages", []any{omap.Of("role", "user", "text", "sửa số lượng dòng 1 thành 9, xoá dòng 1, thêm đèn")}))
	if err != nil {
		t.Fatal(err)
	}
	if after := snap(); after != before {
		t.Fatalf("máy chủ đã ghi database khi chỉ đề xuất:\ntrước %s\nsau   %s", before, after)
	}

	ps := jsval.AsArray(r.Val("proposals"))
	all, _ := omap.MarshalString(r)
	if len(ps) != 5 {
		t.Fatalf("phải có 5 thẻ (sửa, xoá, thêm SP A, xoá SP A, sửa dự án A): %s", all)
	}
	for _, bad := range []string{"ZZ_asstdx_B1", "\"key\":\"" + spB + "\"", "tấm B", "đèn B", "9900000", "ZZ NCC B"} {
		for _, p := range ps {
			if s, _ := omap.MarshalString(p); strings.Contains(s, bad) {
				t.Errorf("thẻ lộ dữ liệu công ty B (%s): %s", bad, s)
			}
		}
	}
	want := []struct{ nhom, op, ma string }{{"boc", "sua", "ZZ_asstdx_A1"}, {"boc", "xoa", "ZZ_asstdx_A1"}, {"boc", "them", "ZZ_asstdx_A1"},
		{"sp", "xoa", ""}, {"da", "sua", "ZZ_asstdx_A1"}}
	for i, w := range want {
		c := jsval.AsMap(ps[i])
		ex := jsval.AsMap(c.Val("thucThi"))
		if c.Val("nhom") != w.nhom || c.Val("thaoTac") != w.op || (w.ma != "" && ex.Val("maDA") != w.ma) {
			s, _ := omap.MarshalString(c)
			t.Errorf("thẻ %d: muốn %s.%s (%s), được %s", i, w.nhom, w.op, w.ma, s)
		}
	}
	if s, _ := omap.MarshalString(ps[3]); !strings.Contains(s, "ZZ_asstdx_SPA") || !strings.Contains(s, "Không tìm thấy sản phẩm ZZ_asstdx_SPB") {
		t.Errorf("xoá SP: chỉ có SP của A, SP của B báo không tìm thấy: %s", s)
	}
	for name, wantErr := range map[string]string{
		"proposeAddProduct":    `{"error":"Không tìm thấy sản phẩm ZZ_asstdx_SPB"}`,
		"proposeProductUpdate": "Không tìm thấy sản phẩm ZZ_asstdx_SPB",
		"proposeProjectUpdate": "Chỉ đề xuất sửa dự án đang mở",
		"proposeLineUpdate":    "Chỉ đề xuất sửa được dự án đang mở",
	} {
		if got := strings.Join(ai.results[name], " | "); !strings.Contains(got, wantErr) {
			t.Errorf("%s: model phải nhận lỗi %q, được %s", name, wantErr, got)
		}
	}
	for name, rs := range ai.results {
		for _, s := range rs {
			if strings.Contains(s, "thucThi") || strings.Contains(s, "9900000") || strings.Contains(s, "đèn B") {
				t.Errorf("model thấy thucThi / dữ liệu B qua %s: %s", name, s)
			}
		}
	}
}
