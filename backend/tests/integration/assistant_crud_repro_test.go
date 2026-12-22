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
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// TestAssistantCRUD_ProposeVsExecute_Repro: kiểm chứng tầng đề xuất Dezbot và API ghi thật khớp nhau trên database thử (0 token).
// Chạy tự động khi đặt TEST_DATABASE_URL (tên database phải chứa test / tmp), ví dụ: TEST_DATABASE_URL=... go test -v -race -count=1 -p 1 -run TestAssistantCRUD_ProposeVsExecute_Repro ./tests/integration/...
func TestAssistantCRUD_ProposeVsExecute_Repro(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		// skip để giữ luồng CI xanh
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
			`delete from quotation_lines where project_code like 'ZZ\_asstcrud%'`,
			`delete from project_histories where project_code like 'ZZ\_asstcrud%'`,
			`delete from projects where project_code like 'ZZ\_asstcrud%'`,
			`delete from products where product_code like 'ZZ\_asstcrud%'`,
			`delete from access_owner_grants where updated_by = 'zz_asstcrud'`,
			`delete from access_supplier_scopes where updated_by = 'zz_asstcrud'`,
			`delete from access_grants where updated_by = 'zz_asstcrud'`,
			`delete from delete_requests where reason like 'ZZ\_asstcrud%'`,
			`delete from users where username like 'zz\_asstcrud%'`,
			`delete from companies where code like 'zz-asstcrud-%'`,
		} {
			_, _ = pool.Exec(bg, q)
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	cfg := &config.Config{}
	accessSvc := access.New(access.Deps{DB: db, Cfg: cfg})
	matSvc := materials.New(materials.Deps{DuyetDelay: time.Minute, DB: db, Cfg: cfg, Access: accessSvc,
		Users: users.New(users.Deps{DB: db, Cfg: cfg, Access: accessSvc})})
	estSvc := estimates.New(estimates.Deps{DB: db, Cfg: cfg, Perms: matSvc, Access: accessSvc})
	takeoffSvc := takeoff.New(takeoff.Deps{DB: db, Cfg: cfg, Perms: matSvc, Saver: matSvc, Approval: matSvc, Access: accessSvc,
		Share: accessSvc, WorkItems: estSvc})
	projSvc := projects.New(projects.Deps{DB: db, Cfg: cfg, Catalog: matSvc, Lines: takeoffSvc, Access: accessSvc,
		Share: accessSvc, WorkItems: estSvc})
	takeoffSvc.SetSharedOpener(projSvc)

	t.Run("BUG_GEN_01_SharedProjectChat404", func(t *testing.T) {
		var hasShare bool
		if err := pool.QueryRow(bg, `select to_regclass('public.dezon_shares') is not null`).Scan(&hasShare); err != nil || !hasShare {
			// Bỏ qua khi database thử chưa chạy migration 0095_dezon_shares (không có bảng dezon_shares để dựng dự án chia sẻ)
			t.Skip("database thử chưa migrate 0095_dezon_shares (TEST_DATABASE_URL)")
		}
		var mainID string
		_ = pool.QueryRow(bg, `select id::text from companies where is_main limit 1`).Scan(&mainID)
		if mainID == "" {
			// Bỏ qua khi database thử chưa seed công ty chính (is_main = true), bắt buộc cho luồng chia sẻ Dezon
			t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
		}
		ctB, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_asstcrud nhận", "ma", "zz-asstcrud-recv", "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		idB := ctB[0].Val("id")
		uB, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstcrud_b", "ho_ten", "ZZ B", "password_hash", "x", "role", "admin",
			"perms", "", "active", true, "cong_ty_id", idB), no)
		if err != nil {
			t.Fatal(err)
		}
		meB := &actor.Actor{UID: uB[0].Val("id"), U: "zz_asstcrud_b", R: "admin", CT: idB}
		ctxMain := reqcache.With(tenant.With(bg, tenant.Ctx{UID: "zz", Role: "admin", CongTyID: mainID}))
		if _, err := db.InsertOne(ctxMain, "du_an", omap.Of("ma_da", "ZZ_asstcrud_DZ1", "ten_du_an", "ZZ dự án chia sẻ", "trang_thai", "Đang thực hiện")); err != nil {
			t.Fatal(err)
		}
		super := &actor.Actor{UID: "zz-super", U: "zz_super", R: "super"}
		if _, err := accessSvc.SetDezonShare(bg, super, jsval.Str(idB), omap.Of("projects", "selected", "projectCodes", []any{"ZZ_asstcrud_DZ1"})); err != nil {
			t.Fatal(err)
		}
		ai := &asstAI{script: []*gemini.Reply{{Text: "Đã đọc dự án chia sẻ.", Turn: gemini.ModelTurn("Đã đọc dự án chia sẻ.")}}}
		asstSvc := assistant.New(assistant.Deps{Access: accessSvc, Projects: projSvc, ProjectList: projSvc, ProjectData: projSvc,
			EditRequests: projSvc, Lines: takeoffSvc, Products: matSvc, ProductInfo: matSvc, WorkItems: estSvc, AI: ai})
		ctxB := reqcache.With(tenant.With(bg, tenant.Ctx{UID: meB.UID, Role: "admin", CongTyID: idB}))
		_, err = asstSvc.Chat(ctxB, meB, omap.Of("projectCode", "ZZ_asstcrud_DZ1", "tab", "boc",
			"messages", []any{omap.Of("role", "user", "text", "tổng quan dự án")}))
		if st, _ := apperr.Status(err); st == 404 {
			t.Fatalf("BUG-GEN-01: Chat trả 404 khi mở dự án Dezon chia sẻ ZZ_asstcrud_DZ1: %v", err)
		}
		if err != nil {
			t.Fatalf("Chat lỗi không mong đợi: %v", err)
		}
	})

	t.Run("BUG_DEL_01_ProposeDeleteOwnerHiddenVsRealDelete", func(t *testing.T) {
		var hasOwner bool
		if err := pool.QueryRow(bg, `select to_regclass('public.access_owner_grants') is not null`).Scan(&hasOwner); err != nil || !hasOwner {
			// Bỏ qua khi database thử chưa chạy migration 0078_access_owner_grants (không có bảng phan_quyen_chu để gắn luật ẩn theo người tạo)
			t.Skip("database thử chưa migrate 0078_access_owner_grants (TEST_DATABASE_URL)")
		}
		ctA, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_asstcrud A", "ma", "zz-asstcrud-a", "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		idA := ctA[0].Val("id")
		uViewer, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstcrud_v", "ho_ten", "ZZ Viewer", "password_hash", "x", "role", "staff",
			"perms", "", "active", true, "cong_ty_id", idA), no)
		if err != nil {
			t.Fatal(err)
		}
		uOwner, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstcrud_o", "ho_ten", "ZZ Owner", "password_hash", "x", "role", "staff",
			"perms", "", "active", true, "cong_ty_id", idA), no)
		if err != nil {
			t.Fatal(err)
		}
		vid, oid := uViewer[0].Val("id"), uOwner[0].Val("id")
		// cấp quyền xem/xoá tab sản phẩm cho nhân viên viewer trong công ty A, đồng thời ẩn gia_ban_le của sản phẩm do owner tạo
		if _, err := db.InsertOne(bg, "phan_quyen", omap.Of(
			"cong_ty_id", idA,
			"tai_khoan_id", vid,
			"quyen", omap.Of("qs", omap.Of("sanpham", []any{"view", "delete"})),
			"nguoi_sua", "zz_asstcrud",
			"cap_nhat", jsval.NowISO(),
		), no); err != nil {
			t.Fatal(err)
		}
		if _, err := db.InsertOne(bg, "phan_quyen_chu", omap.Of(
			"cong_ty_id", idA,
			"nguoi_xem_id", vid,
			"chu_id", oid,
			"muc_bo", omap.Of("qs", omap.Of("sanpham", omap.Of("gia_ban_le", []any{"view"}))),
			"nguoi_sua", "zz_asstcrud",
			"cap_nhat", jsval.NowISO(),
		), no); err != nil {
			t.Fatal(err)
		}
		ctxOwner := reqcache.With(tenant.With(bg, tenant.Ctx{UID: oid, Role: "staff", CongTyID: idA}))
		spRow, err := db.InsertOne(ctxOwner, "db_san_pham", omap.Of("ma_sp", "ZZ_asstcrud_SPB", "ten_sp", "ZZ SP Owner", "nganh", "den",
			"gia_ban_le", 500000.0, "da_duyet", true, "nguoi_tao", "zz_asstcrud_o"))
		if err != nil {
			t.Fatal(err)
		}
		meV := &actor.Actor{UID: vid, U: "zz_asstcrud_v", R: "staff", CT: idA}
		ctxV := reqcache.With(tenant.With(bg, tenant.Ctx{UID: vid, Role: "staff", CongTyID: idA}))
		r1 := []gemini.FunctionCall{{Name: "proposeProductDelete", Args: map[string]any{"maSP": []any{"ZZ_asstcrud_SPB"}, "lyDo": "ZZ_asstcrud test"}}}
		ai := &asstAI{script: []*gemini.Reply{{Calls: r1, Turn: gemini.ModelTurn("", r1...)}, {Text: "Xong", Turn: gemini.ModelTurn("Xong")}}}
		asstSvc := assistant.New(assistant.Deps{Access: accessSvc, Projects: projSvc, ProjectList: projSvc, ProjectData: projSvc,
			EditRequests: projSvc, Lines: takeoffSvc, Products: matSvc, ProductInfo: matSvc, WorkItems: estSvc, AI: ai})
		res, err := asstSvc.Chat(ctxV, meV, omap.Of("tab", "sanpham", "messages", []any{omap.Of("role", "user", "text", "xoá sản phẩm ZZ_asstcrud_SPB")}))
		if err != nil {
			t.Fatal(err)
		}
		if len(ai.results["proposeProductDelete"]) == 0 {
			t.Fatalf("tiền đề sai: proposeProductDelete chưa được gọi trong phiên chat")
		}
		ps := jsval.AsArray(res.Val("proposals"))
		if len(ps) > 0 {
			// kiểm chứng thực thi thật bị 403
			card := jsval.AsMap(ps[0])
			items := jsval.AsArray(jsval.AsMap(card.Val("thucThi")).Val("items"))
			var reqList []any
			for _, it := range items {
				m := jsval.AsMap(it)
				reqList = append(reqList, omap.Of("maSP", m.Val("ma"), "id", m.Val("key"), "ten", m.Val("ten")))
			}
			_, execErr := matSvc.RequestDeleteProducts(ctxV, meV, reqList, "ZZ_asstcrud test")
			st, _ := apperr.Status(execErr)
			t.Fatalf("BUG-DEL-01: proposeProductDelete vẫn dựng %d thẻ dù RequestDeleteProducts trả HTTP %d (%v)", len(ps), st, execErr)
		}
		_, execErr := matSvc.RequestDeleteProducts(ctxV, meV, []any{
			omap.Of("maSP", "ZZ_asstcrud_SPB", "id", spRow[0].Val("id"), "ten", "ZZ SP Owner"),
		}, "ZZ_asstcrud test")
		if st, _ := apperr.Status(execErr); st != 403 {
			t.Fatalf("tiền đề sai: RequestDeleteProducts phải trả HTTP 403 với trường ẩn theo người tạo, nhưng nhận HTTP %d (%v); tool=%s",
				st, execErr, strings.Join(ai.results["proposeProductDelete"], " | "))
		}
	})

	t.Run("BUG_GEN_05_SupplierAccountSeesHiddenProjects", func(t *testing.T) {
		var hasSup bool
		if err := pool.QueryRow(bg, `select to_regclass('public.access_supplier_scopes') is not null`).Scan(&hasSup); err != nil || !hasSup {
			// Bỏ qua khi database thử chưa chạy migration 0093_access_supplier_scopes (không có bảng phạm vi nhà cung cấp để dựng tài khoản NCC)
			t.Skip("database thử chưa migrate 0093_access_supplier_scopes (TEST_DATABASE_URL)")
		}
		ctS, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_asstcrud Sup", "ma", "zz-asstcrud-sup", "active", true), no)
		if err != nil {
			t.Fatal(err)
		}
		idS := ctS[0].Val("id")
		uSup, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstcrud_sup", "ho_ten", "ZZ Sup", "password_hash", "x", "role", "staff",
			"perms", "", "active", true, "cong_ty_id", idS), no)
		if err != nil {
			t.Fatal(err)
		}
		uOther, err := db.InsertOne(bg, "users", omap.Of("username", "zz_asstcrud_other", "ho_ten", "ZZ Other", "password_hash", "x", "role", "staff",
			"perms", "", "active", true, "cong_ty_id", idS), no)
		if err != nil {
			t.Fatal(err)
		}
		supID := uSup[0].Val("id")
		if _, err := db.InsertOne(bg, "phan_quyen", omap.Of(
			"cong_ty_id", idS,
			"tai_khoan_id", supID,
			"quyen", omap.Of("qs", omap.Of("dash", []any{"view"}, "dsduan", []any{"view"}, "duan", []any{"view"}, "boc", []any{"view"})),
			"nguoi_sua", "zz_asstcrud",
			"cap_nhat", jsval.NowISO(),
		), no); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(bg, `insert into access_supplier_scopes (company_id, user_id, default_brand_level, brand_levels, updated_by, updated_at)
			values ($1, $2, 'hidden', '{"ZZ_AllowBrand":"view"}'::jsonb, 'zz_asstcrud', $3)`, idS, supID, jsval.NowISO()); err != nil {
			t.Fatal(err)
		}
		ctxOther := reqcache.With(tenant.With(bg, tenant.Ctx{UID: uOther[0].Val("id"), Role: "staff", CongTyID: idS}))
		for _, p := range []struct {
			code, brand string
		}{
			{"ZZ_asstcrud_P_ALLOW", "ZZ_AllowBrand"},
			{"ZZ_asstcrud_P_HIDE", "ZZ_OtherBrand"},
		} {
			if _, err := db.InsertOne(ctxOther, "du_an", omap.Of("ma_da", p.code, "ten_du_an", "ZZ "+p.code,
				"trang_thai", "Đang thực hiện", "nguoi_tao", "zz_asstcrud_other")); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Insert(ctxOther, "db_bao_gia", []*omap.Map{omap.Of("ma_du_an", p.code, "sort_no", 1.0, "stt", "1", "nhom", "3.2.6.1",
				"ten_sp", "ZZ đèn "+p.brand, "thuong_hieu", p.brand, "so_luong", 1.0, "gia_ban", 100000.0, "don_gia", 100000.0, "thanh_tien", 100000.0)}); err != nil {
				t.Fatal(err)
			}
		}
		meSup := &actor.Actor{UID: supID, U: "zz_asstcrud_sup", R: "staff", CT: idS}
		ctxSup := reqcache.With(tenant.With(bg, tenant.Ctx{UID: supID, Role: "staff", CongTyID: idS}))
		coreList, err := projSvc.GetProjectsFor(ctxSup, meSup)
		if err != nil {
			t.Fatal(err)
		}
		coreJSON, _ := omap.MarshalString(coreList)
		if !strings.Contains(coreJSON, "ZZ_asstcrud_P_ALLOW") || strings.Contains(coreJSON, "ZZ_asstcrud_P_HIDE") {
			t.Fatalf("tiền đề sai: GetProjectsFor phải chỉ thấy P_ALLOW: %s", coreJSON)
		}
		r1 := []gemini.FunctionCall{
			{Name: "listProjects", Args: map[string]any{}},
			{Name: "getProject", Args: map[string]any{"projectCode": "ZZ_asstcrud_P_HIDE"}},
		}
		ai := &asstAI{script: []*gemini.Reply{{Calls: r1, Turn: gemini.ModelTurn("", r1...)}, {Text: "Xong", Turn: gemini.ModelTurn("Xong")}}}
		asstSvc := assistant.New(assistant.Deps{Access: accessSvc, Projects: projSvc, ProjectList: projSvc, ProjectData: projSvc,
			EditRequests: projSvc, Lines: takeoffSvc, Products: matSvc, ProductInfo: matSvc, WorkItems: estSvc, AI: ai})
		if _, err := asstSvc.Chat(ctxSup, meSup, omap.Of("tab", "dash", "messages", []any{omap.Of("role", "user", "text", "liệt kê dự án")})); err != nil {
			t.Fatal(err)
		}
		listRes := strings.Join(ai.results["listProjects"], " | ")
		getRes := strings.Join(ai.results["getProject"], " | ")
		if !strings.Contains(listRes, "ZZ_asstcrud_P_ALLOW") || strings.Contains(listRes, "ZZ_asstcrud_P_HIDE") ||
			!strings.Contains(getRes, `"error":"Không tìm thấy dự án ZZ_asstcrud_P_HIDE"`) {
			t.Fatalf("BUG-GEN-05: SupplierAccount lộ dự án ZZ_asstcrud_P_HIDE qua Dezbot:\nlistProjects=%s\ngetProject=%s", listRes, getRes)
		}
	})
}
