package integration

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/modules/companies"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchRequestsMigration0130(t *testing.T) {
	srv, _ := rqTestDB(t)
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var ok bool
	if err := pool.QueryRow(ctx, `select exists(select 1 from schema_migrations where version='0130')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("schema_migrations thiếu 0130: %v", err)
	}
	for _, tbl := range []string{
		"request_policies", "request_submissions", "request_idempotency", "request_approval_steps", "request_events",
		"request_attendance_corrections", "request_trips", "request_advances", "request_reimbursements",
		"request_payments", "request_purchase_details", "request_asset_details", "request_resignations",
	} {
		if err := pool.QueryRow(ctx, `select to_regclass('public.`+tbl+`') is not null`).Scan(&ok); err != nil || !ok {
			t.Fatalf("thiếu bảng %s: %v", tbl, err)
		}
	}
	for _, c := range []struct {
		table, name string
	}{
		{"request_submissions", "ck_request_submissions_resolved"},
		{"request_submissions", "ck_request_submissions_type"},
		{"request_policies", "uq_request_policies_company_type"},
		{"request_approval_steps", "uq_request_approval_steps_request_step"},
		{"request_approval_steps", "ck_request_approval_steps_state"},
		{"request_approval_steps", "ck_request_approval_steps_decision"},
		{"request_idempotency", "uq_request_idempotency_company_actor_key"},
		{"request_advances", "ck_request_advances_amount"},
		{"request_reimbursements", "ck_request_reimbursements_advance"},
		{"request_asset_details", "ck_request_asset_details_kind"},
	} {
		if err := pool.QueryRow(ctx, `select exists(select 1 from pg_constraint where conrelid=$1::regclass and conname=$2)`, "public."+c.table, c.name).Scan(&ok); err != nil || !ok {
			t.Fatalf("thiếu constraint %s.%s: %v", c.table, c.name, err)
		}
	}
	for _, idx := range []string{
		"idx_request_submissions_company_requester_created_id",
		"idx_request_submissions_company_requester_status_created_id",
		"idx_request_approval_steps_inbox",
		"idx_request_approval_steps_approvers_gin",
		"idx_request_events_request_created_id",
		"idx_request_idempotency_request_id",
	} {
		if err := pool.QueryRow(ctx, `select to_regclass('public.`+idx+`') is not null`).Scan(&ok); err != nil || !ok {
			t.Fatalf("thiếu index %s: %v", idx, err)
		}
	}
	// FK con trỏ về request_submissions ON DELETE CASCADE.
	var cascade int
	if err := pool.QueryRow(ctx, `select count(*) from pg_constraint where contype='f' and confrelid='public.request_submissions'::regclass and confdeltype='c'`).Scan(&cascade); err != nil || cascade < 11 {
		t.Fatalf("FK cascade về request_submissions = %d, muốn >= 11 (%v)", cascade, err)
	}
}

func TestWorkbenchRequestsCompanyDeleteCleanup(t *testing.T) {
	srv, _ := rqTestDB(t)
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := strings.ToLower(wbUUID(t)[:8])
	ctDel, ctKeep := rqCompany(t, pool, "del", tag), rqCompany(t, pool, "keep", tag)
	uDel := rqUser(t, pool, ctDel, "staffdel", "staff", "banlamviec", "Nhân viên xoá", true)
	uAdminDel := rqUser(t, pool, ctDel, "admindel", "admin", "", "Quản trị xoá", true)
	uApprDel := rqUser(t, pool, ctDel, "apprdel", "staff", "banlamviec", "Duyệt xoá", true)
	uKeep := rqUser(t, pool, ctKeep, "staffkeep", "staff", "banlamviec", "Nhân viên giữ", true)
	uAdminKeep := rqUser(t, pool, ctKeep, "adminkeep", "admin", "", "Quản trị giữ", true)
	uApprKeep := rqUser(t, pool, ctKeep, "apprkeep", "staff", "banlamviec", "Duyệt giữ", true)
	uSuper := rqUser(t, pool, ctKeep, "superclean", "super", "", "Super", true)
	allCos := []string{ctDel, ctKeep}
	allUsers := []string{uDel, uAdminDel, uApprDel, uKeep, uAdminKeep, uApprKeep, uSuper}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id = any($1::uuid[]) or username like $2`, allCos, "zz_rq_%"+tag+"%")
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id = any($1::uuid[])`, allUsers)
		_, _ = pool.Exec(ctx, `delete from notifications where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from users where company_id = any($1::uuid[])`, allCos)
		_, _ = pool.Exec(ctx, `delete from companies where id = any($1::uuid[])`, allCos)
	})
	d.Sessions.Set(wbSessions{
		"staffDel":  {UID: uDel, U: "zz_rq_staffdel_" + tag, R: "staff", CT: ctDel},
		"adminDel":  {UID: uAdminDel, U: "zz_rq_admindel_" + tag, R: "admin", CT: ctDel},
		"staffKeep": {UID: uKeep, U: "zz_rq_staffkeep_" + tag, R: "staff", CT: ctKeep},
		"adminKeep": {UID: uAdminKeep, U: "zz_rq_adminkeep_" + tag, R: "admin", CT: ctKeep},
		"apprKeep":  {UID: uApprKeep, U: "zz_rq_apprkeep_" + tag, R: "staff", CT: ctKeep},
		"superKeep": {UID: uSuper, U: "zz_rq_superclean_" + tag, R: "super", CT: ctKeep},
	})
	for _, c := range []struct{ admin, staff, appr, typ string }{
		{"adminDel", "staffDel", uApprDel, "advance"}, {"adminKeep", "staffKeep", uApprKeep, "advance"},
	} {
		st, out, raw := rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/"+c.typ, c.admin, rqPolicyBody(true, 0, rqStep("A", c.appr)), nil)
		if st != 200 {
			t.Fatalf("policy %s: %d %s", c.admin, st, raw)
		}
		_ = out
	}
	var delReqID, keepReqID, delKey, keepKey string
	for _, c := range []struct {
		staff, typ string
		id, key    *string
	}{
		{"staffDel", "advance", &delReqID, &delKey}, {"staffKeep", "advance", &keepReqID, &keepKey},
	} {
		key := wbUUID(t)
		*c.key = key
		st, out, raw := rqDoH(t, srv, "POST", "/api/v1/workbench/requests", c.staff,
			rqBody(map[string]any{"type": c.typ, "fields": map[string]any{"from": "2026-12-31", "amount": "1000"}, "reason": "x", "idempotencyKey": key}), nil)
		if st != 200 {
			t.Fatalf("tạo %s: %d %s", c.staff, st, raw)
		}
		*c.id = rqResult(t, out, raw)["id"].(string)
	}
	comp := companies.New(companies.Deps{DB: d.DB})
	supActor := &actor.Actor{UID: uSuper, U: "zz_rq_superclean_" + tag, R: "super", CT: ctKeep}
	supCtx := tenant.With(ctx, tenant.Ctx{Role: "super", CongTyID: ctKeep})
	if _, err := comp.DeleteCongTy(supCtx, supActor, ctDel); err != nil {
		t.Fatalf("xoá công ty: %v", err)
	}
	countFor := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatalf("count %q: %v", q, err)
		}
		return n
	}
	if n := countFor(`select count(*) from request_submissions where company_id=$1::uuid`, ctDel); n != 0 {
		t.Fatalf("submissions xoá còn %d", n)
	}
	if n := countFor(`select count(*) from request_policies where company_id=$1::uuid`, ctDel); n != 0 {
		t.Fatalf("policies xoá còn %d", n)
	}
	if n := countFor(`select count(*) from request_idempotency where company_id=$1::uuid`, ctDel); n != 0 {
		t.Fatalf("idempotency xoá còn %d", n)
	}
	if n := countFor(`select count(*) from request_approval_steps where request_id=$1::bigint`, delReqID); n != 0 {
		t.Fatalf("steps xoá còn %d", n)
	}
	if n := countFor(`select count(*) from request_events where request_id=$1::bigint`, delReqID); n != 0 {
		t.Fatalf("events xoá còn %d", n)
	}
	if n := countFor(`select count(*) from request_advances where request_id=$1::bigint`, delReqID); n != 0 {
		t.Fatalf("detail xoá còn %d", n)
	}
	if n := countFor(`select count(*) from request_idempotency where company_id=$1::uuid and idempotency_key=$2::uuid`, ctKeep, keepKey); n != 1 {
		t.Fatalf("idempotency công ty giữ bị ảnh hưởng: %d", n)
	}
	if n := countFor(`select count(*) from request_submissions where id=$1::bigint and company_id=$2::uuid`, keepReqID, ctKeep); n != 1 {
		t.Fatalf("submission công ty giữ bị ảnh hưởng: %d", n)
	}
	if n := countFor(`select count(*) from request_approval_steps where request_id=$1::bigint`, keepReqID); n < 1 {
		t.Fatalf("steps công ty giữ bị ảnh hưởng: %d", n)
	}
}
