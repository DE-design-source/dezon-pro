package projects

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Lịch sử sửa thông tin dự án trên database thật (qspro_gotest, migration 0080): ghi đúng trường đổi, công ty lấy theo dự án
// (super chưa chọn công ty vẫn ghi được), công ty khác không đọc được.
func TestProjectHistoryDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	const ma = "ZZ_projects_hist_A"
	const coA = "90c41ced-2477-4342-97da-e226344354f1"
	const uid = "68cb6934-c871-4681-8cfe-def02ba28b0c"
	don := func() {
		pool, err := db.Pool()
		if err != nil {
			return
		}
		_, _ = pool.Exec(context.Background(), `delete from project_histories where project_code = $1`, ma)
		_, _ = pool.Exec(context.Background(), `delete from projects where project_code = $1`, ma)
	}
	don()
	t.Cleanup(don)

	ctx := actor.With(tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: "super", CongTyID: coA}),
		&actor.Actor{UID: uid, U: "zz_hist", R: "super"})
	svc := New(Deps{DB: db})
	if _, err := svc.CreateProject(ctx, omap.Of("maDA", ma, "ten", "ZZ hist", "vat", 8.0, "khachHang", "Ông B")); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateProject(ctx, ma, omap.Of("ten", "ZZ hist 2", "vat", 8.0, "khachHang", "Ông B", "trangThai", "Hoàn thành")); err != nil {
		t.Fatal(err)
	}
	// super chưa chọn công ty: công ty của dòng lịch sử = công ty của dự án
	sup := actor.With(tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: "super"}), &actor.Actor{UID: uid, U: "zz_hist", R: "super"})
	if _, err := svc.UpdateProject(sup, ma, omap.Of("diaChi", "Hà Nội")); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var got string
	err = pool.QueryRow(context.Background(), `select coalesce(json_agg(json_build_array(company_id, field, old_value, new_value,
	  changed_by_id, changed_by_name) order by id), '[]')::text from project_histories where project_code = $1`, ma).Scan(&got)
	if err != nil {
		t.Fatal(err)
	}
	want := `[["` + coA + `", "Tên dự án", "ZZ hist", "ZZ hist 2", "` + uid + `", "zz_hist"], ` +
		`["` + coA + `", "Trạng thái", "Bản nháp", "Hoàn thành", "` + uid + `", "zz_hist"], ` +
		`["` + coA + `", "Địa điểm", "", "Hà Nội", "` + uid + `", "zz_hist"]]`
	if got != want {
		t.Errorf("lịch sử:\n  %s\n  cần %s", got, want)
	}
	// công ty khác (B) không đọc được lịch sử của A (TenantTables)
	ctxB := tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: "admin", CongTyID: "00000000-0000-0000-0000-0000000000bb"})
	rows, err := db.Select(ctxB, "du_an_history", database.SelectOpt{Filter: database.Eq("ma_da", ma)})
	if err != nil || len(rows) != 0 {
		t.Errorf("công ty B đọc được %d dòng (%v)", len(rows), err)
	}
	rows, err = db.Select(ctx, "du_an_history", database.SelectOpt{Filter: database.Eq("ma_da", ma)})
	if err != nil || len(rows) != 3 {
		t.Errorf("công ty A đọc %d dòng (%v)", len(rows), err)
	}
	// xoá dự án -> lịch sử của mã đó mất theo (cùng transaction)
	if _, err := svc.DeleteProject(ctx, ma); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(context.Background(), `select count(*) from project_histories where project_code = $1`, ma).Scan(&n); err != nil || n != 0 {
		t.Errorf("xoá dự án còn %d dòng lịch sử (%v)", n, err)
	}

	// super chưa chọn công ty xoá dự án của A: chỉ xoá lịch sử của A, dòng cùng mã của công ty B (mồ côi) còn nguyên
	var coB string
	if err := pool.QueryRow(context.Background(), `select id::text from companies where id <> $1 order by created_at limit 1`, coA).Scan(&coB); err != nil {
		t.Fatal("database thử cần ít nhất 2 công ty:", err)
	}
	if _, err := svc.CreateProject(ctx, omap.Of("maDA", ma, "ten", "ZZ hist", "vat", 8.0)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateProject(ctx, ma, omap.Of("ten", "ZZ hist 3")); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `insert into project_histories (company_id, project_code, field, old_value, new_value)
	  values ($1, $2, 'Tên dự án', 'b', 'c')`, coB, ma); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteProject(sup, ma); err != nil {
		t.Fatal(err)
	}
	err = pool.QueryRow(context.Background(), `select coalesce(json_agg(company_id::text order by id), '[]')::text from project_histories
	  where project_code = $1`, ma).Scan(&got)
	if err != nil || got != `["`+coB+`"]` {
		t.Errorf("super xoá dự án A: lịch sử còn %s (%v), cần chỉ dòng của B", got, err)
	}
}
