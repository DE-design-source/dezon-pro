package integration

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
)

func TestWorkbenchHRRequestStatusMigration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-hist-mig"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var ok bool
	if err := pool.QueryRow(ctx, `select exists(select 1 from schema_migrations where version='0129')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("schema_migrations thiếu 0129: %v", err)
	}
	if err := pool.QueryRow(ctx, `select exists(select 1 from pg_proc p join pg_namespace n on n.oid=p.pronamespace
		where n.nspname='public' and p.proname='hr_request_workbench_status' and pg_get_function_identity_arguments(p.oid)='steps jsonb')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("thiếu function hr_request_workbench_status(jsonb): %v", err)
	}
	if err := pool.QueryRow(ctx, `select exists(select 1 from pg_attribute
		where attrelid='public.hr_requests'::regclass and attname='workbench_status' and attgenerated='s' and not attisdropped)`).Scan(&ok); err != nil || !ok {
		t.Fatalf("workbench_status phải là generated stored: %v", err)
	}
	if err := pool.QueryRow(ctx, `select exists(select 1 from pg_constraint where conrelid='public.hr_requests'::regclass
		and conname='ck_hr_requests_workbench_status' and contype='c')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("thiếu CHECK workbench_status: %v", err)
	}
	for _, idx := range []string{"idx_hr_requests_employee_workbench_status_created_id", "idx_hr_requests_employee_created_id"} {
		if err := pool.QueryRow(ctx, `select to_regclass($1) is not null`, "public."+idx).Scan(&ok); err != nil || !ok {
			t.Fatalf("thiếu index %s: %v", idx, err)
		}
	}
	cases := []struct {
		steps string
		want  string
	}{
		{`[{"state":"done"},{"state":"done"}]`, "approved"},
		{`[{"state":"active"}]`, "pending"},
		{`[{"state":"waiting"}]`, "pending"},
		{`[{"state":"active"},{"state":"rejected"}]`, "rejected"},
		{`[{"state":"rejected"},{"state":"bogus"}]`, "unknown"},
		{`[{"state":"bogus"}]`, "unknown"},
		{`[{"name":"missing state"}]`, "unknown"},
		{`["x"]`, "unknown"},
		{`[{"state":1}]`, "unknown"},
		{`[]`, "unknown"},
		{`{}`, "unknown"},
	}
	for _, c := range cases {
		var got string
		if err := pool.QueryRow(ctx, `select public.hr_request_workbench_status($1::jsonb)`, c.steps).Scan(&got); err != nil {
			t.Fatalf("gọi function với %s: %v", c.steps, err)
		}
		if got != c.want {
			t.Errorf("steps %s => %q, muốn %q", c.steps, got, c.want)
		}
	}
	var mismatch int
	if err := pool.QueryRow(ctx, `select count(*) from hr_requests where workbench_status is distinct from public.hr_request_workbench_status(approval_steps)`).Scan(&mismatch); err != nil || mismatch != 0 {
		t.Fatalf("generated workbench_status lệch hàm: count=%d err=%v", mismatch, err)
	}
}
