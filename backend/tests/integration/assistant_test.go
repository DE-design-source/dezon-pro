package integration

import (
	"context"
	"os"
	"regexp"
	"strings"
	"sync"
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
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// asstAI: Gemini giả cho test: trả lần lượt các Reply, ghi lại kết quả công cụ (JSON) mà model nhận.
type asstAI struct {
	mu      sync.Mutex
	script  []*gemini.Reply
	n       int
	results map[string][]string // tên công cụ -> các kết quả theo thứ tự gọi
}

func (f *asstAI) Model() string { return "gemini-thu" }

func (f *asstAI) Chat(_ context.Context, _, _ string, history []gemini.Message, _ []gemini.Tool, _ gemini.ChatOptions) (*gemini.Reply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.results == nil {
		f.results = map[string][]string{}
	}
	if len(history) > 0 {
		for _, r := range history[len(history)-1].Results {
			s, _ := omap.MarshalString(r.Response)
			f.results[r.Name] = append(f.results[r.Name], s)
		}
	}
	i := min(f.n, len(f.script)-1)
	f.n++
	return f.script[i], nil
}

// Dezbot QS trên database thử: người công ty A không đọc được dự án / bóc tách của công ty B (lọc công ty của TenantTables).
func TestAssistantTenantIsolation(t *testing.T) {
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
			`delete from quotation_lines where project_code like 'ZZ\_asst%'`,
			`delete from project_histories where project_code like 'ZZ\_asst%'`,
			`delete from projects where project_code like 'ZZ\_asst%'`,
			`delete from users where username like 'zz\_asst%'`,
			`delete from companies where code like 'zz-asst-%'`,
		} {
			_, _ = pool.Exec(bg, q)
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	ids := map[string]any{}
	for _, k := range []string{"a", "b"} {
		ct, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_asst công ty "+k, "ma", "zz-asst-"+k, "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		ids[k] = ct[0].Val("id")
	}
	u, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asst_ad", "ho_ten", "ZZ asst", "password_hash", "x", "role", "admin",
		"perms", "", "active", true, "cong_ty_id", ids["a"]), no)
	if err != nil {
		t.Fatal(err)
	}
	me := &actor.Actor{UID: u[0].Val("id"), U: "zz_asst_ad", R: "admin", CT: ids["a"]}
	ctxA := tenant.With(bg, tenant.Ctx{UID: me.UID, Role: "admin", CongTyID: ids["a"]})
	ctxB := tenant.With(bg, tenant.Ctx{UID: "zz", Role: "admin", CongTyID: ids["b"]})
	for _, p := range []struct {
		ctx       context.Context
		code, ten string
		tien      float64
	}{{ctxA, "ZZ_asst_A1", "ZZ_asst dự án A", 1500000}, {ctxB, "ZZ_asst_B1", "ZZ_asst dự án B", 9900000}} {
		if _, err := db.InsertOne(p.ctx, "du_an", omap.Of("ma_da", p.code, "ten_du_an", p.ten, "trang_thai", "Đang thực hiện")); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(p.ctx, "db_bao_gia", []*omap.Map{omap.Of("ma_du_an", p.code, "sort_no", 1.0, "stt", "1", "nhom", "3.2.1",
			"ten_sp", "ZZ_asst tấm", "nha_cung_cap", "ZZ NCC", "so_luong", 1.0, "gia_ban", p.tien, "don_gia", p.tien, "thanh_tien", p.tien)}); err != nil {
			t.Fatal(err)
		}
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
	calls := []gemini.FunctionCall{call("listProjects", map[string]any{"q": "ZZ_asst"}),
		call("getProject", map[string]any{"projectCode": "ZZ_asst_B1"}),
		call("lineSummary", map[string]any{"projectCode": "ZZ_asst_B1"}),
		call("lineSummary", map[string]any{"projectCode": "ZZ_asst_A1"})}
	ai := &asstAI{script: []*gemini.Reply{{Calls: calls, Turn: gemini.ModelTurn("", calls...)}, {Text: "xong", Turn: gemini.ModelTurn("xong")}}}
	svc := assistant.New(assistant.Deps{Access: accessSvc, Projects: projSvc, ProjectList: projSvc, Lines: takeoffSvc, Products: matSvc,
		WorkItems: estSvc, AI: ai})

	// hỏi thẳng dự án của B: 404, không gọi Gemini
	_, err = svc.Chat(ctxA, me, omap.Of("projectCode", "ZZ_asst_B1", "messages", []any{omap.Of("role", "user", "text", "tổng?")}))
	if st, _ := apperr.Status(err); st != 404 || err.Error() != "Không tìm thấy dự án" {
		t.Fatalf("dự án công ty khác phải 404: %v", err)
	}
	if ai.n != 0 {
		t.Fatal("404 mà vẫn gọi Gemini")
	}

	time.Sleep(2100 * time.Millisecond) // qua giới hạn 2 giây giữa 2 câu
	r, err := svc.Chat(ctxA, me, omap.Of("projectCode", "ZZ_asst_A1", "messages", []any{omap.Of("role", "user", "text", "tổng?")}))
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("reply") != "xong" {
		t.Errorf("reply: %v", r.Val("reply"))
	}
	lp := strings.Join(ai.results["listProjects"], "")
	if !strings.Contains(lp, `"maDA":"ZZ_asst_A1"`) || strings.Contains(lp, "ZZ_asst_B1") {
		t.Errorf("listProjects phải chỉ có dự án công ty A: %s", lp)
	}
	if gp := ai.results["getProject"]; len(gp) != 1 || gp[0] != `{"error":"Không tìm thấy dự án ZZ_asst_B1"}` {
		t.Errorf("getProject(B): %v", gp)
	}
	ls := ai.results["lineSummary"]
	if len(ls) != 2 || ls[0] != `{"error":"Không tìm thấy dự án ZZ_asst_B1"}` {
		t.Fatalf("lineSummary(B): %v", ls)
	}
	if !strings.Contains(ls[1], `"maDA":"ZZ_asst_A1","soDong":1,"tongTienBan":1500000`) || strings.Contains(ls[1], "9900000") {
		t.Errorf("lineSummary(A): %s", ls[1])
	}
}

// productStats trên database thử: công ty A chỉ đếm sản phẩm của A (lọc công ty qua GetProductsFor), đúng số đã / chưa duyệt,
// hạng mục suy từ ngành / hạng mục như tab Danh sách sản phẩm (ngành trống, hạng mục lạ -> 3.2.6.1 Thiết bị đèn).
func TestAssistantProductStatsTenant(t *testing.T) {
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
			`delete from products where product_code like 'ZZ\_asstsp%'`,
			`delete from users where username like 'zz\_asstsp%'`,
			`delete from companies where code like 'zz-asstsp-%'`,
		} {
			_, _ = pool.Exec(bg, q)
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	ids := map[string]any{}
	for _, k := range []string{"a", "b"} {
		ct, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_asstsp công ty "+k, "ma", "zz-asstsp-"+k, "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		ids[k] = ct[0].Val("id")
	}
	u, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstsp_ad", "ho_ten", "ZZ asstsp", "password_hash", "x", "role", "admin",
		"perms", "", "active", true, "cong_ty_id", ids["a"]), no)
	if err != nil {
		t.Fatal(err)
	}
	me := &actor.Actor{UID: u[0].Val("id"), U: "zz_asstsp_ad", R: "admin", CT: ids["a"]}
	ctxA := tenant.With(bg, tenant.Ctx{UID: me.UID, Role: "admin", CongTyID: ids["a"]})
	ctxB := tenant.With(bg, tenant.Ctx{UID: "zz", Role: "admin", CongTyID: ids["b"]})
	ins := func(ctx context.Context, ma, nganh, hm, th string, da bool) {
		t.Helper()
		if _, err := db.InsertOne(ctx, "db_san_pham", omap.Of("ma_sp", ma, "ten_sp", "ZZ_asstsp "+ma, "nganh", nganh, "hang_muc", hm,
			"thuong_hieu", th, "nha_cung_cap", "ZZ NCC", "da_duyet", da)); err != nil {
			t.Fatal(err)
		}
	}
	ins(ctxA, "ZZ_asstsp_A1", "den", "", "ZZHangA", true)
	ins(ctxA, "ZZ_asstsp_A2", "", "Hạng mục lạ", "ZZHangA", false) // ngành trống, hạng mục lạ -> den
	ins(ctxA, "ZZ_asstsp_A3", "vs", "Bồn cầu", "ZZHangA", true)
	for i, da := range []bool{true, true, false, false, false} {
		ins(ctxB, "ZZ_asstsp_B"+string(rune('1'+i)), "den", "", "ZZHangB", da)
	}

	cfg := &config.Config{}
	accessSvc := access.New(access.Deps{DB: db, Cfg: cfg})
	matSvc := materials.New(materials.Deps{DuyetDelay: time.Minute, DB: db, Cfg: cfg, Access: accessSvc,
		Users: users.New(users.Deps{DB: db, Cfg: cfg, Access: accessSvc})}) // như routes.go: quyền duyệt SP đọc người dùng
	call := func(name string, args map[string]any) gemini.FunctionCall {
		return gemini.FunctionCall{Name: name, Args: args}
	}
	calls := []gemini.FunctionCall{call("productStats", nil), call("productStats", map[string]any{"hangMuc": "3.2.6.1"}),
		call("searchProducts", map[string]any{"q": "ZZ_asstsp", "trangThaiDuyet": "chua_duyet"})}
	ai := &asstAI{script: []*gemini.Reply{{Calls: calls, Turn: gemini.ModelTurn("", calls...)}, {Text: "xong", Turn: gemini.ModelTurn("xong")}}}
	svc := assistant.New(assistant.Deps{Access: accessSvc, Products: matSvc, AI: ai})
	if _, err := svc.Chat(ctxA, me, omap.Of("messages", []any{omap.Of("role", "user", "text", "có bao nhiêu sản phẩm đã duyệt?")})); err != nil {
		t.Fatal(err)
	}
	ps := ai.results["productStats"]
	if len(ps) != 2 {
		t.Fatalf("productStats: %v", ps)
	}
	if !strings.Contains(ps[0], `"tong":3,"daDuyet":2,"chuaDuyet":1,`) || strings.Contains(ps[0], "ZZHangB") ||
		!strings.Contains(ps[0], `{"ma":"3.2.5","ten":"Thiết bị vệ sinh","nganh":"vs","tong":1,"daDuyet":1,"chuaDuyet":0}`) ||
		!strings.Contains(ps[0], `{"ma":"3.2.6.1","ten":"Thiết bị đèn","nganh":"den","tong":2,"daDuyet":1,"chuaDuyet":1}`) {
		t.Errorf("productStats(A) toàn danh mục: %s", ps[0])
	}
	if !strings.Contains(ps[1], `"tong":2,"daDuyet":1,"chuaDuyet":1,`) {
		t.Errorf("productStats(A) 3.2.6.1: %s", ps[1])
	}
	sp := strings.Join(ai.results["searchProducts"], "")
	if !strings.HasPrefix(sp, `{"total":1,"products":[{"ma":"ZZ_asstsp_A2",`) || strings.Contains(sp, "ZZ_asstsp_B") {
		t.Errorf("searchProducts(A) chưa duyệt: %s", sp)
	}
}
