package integration

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

func TestWorkbenchRequestsPolicyCASAndIdempotencyPerActor(t *testing.T) {
	srv, _ := rqTestDB(t)
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := strings.ToLower(wbUUID(t)[:8])
	ct := rqCompany(t, pool, "conc", tag)
	uAdmin := rqUser(t, pool, ct, "admin", "admin", "", "Quản trị", true)
	uA := rqUser(t, pool, ct, "usera", "staff", "banlamviec", "Người A", true)
	uB := rqUser(t, pool, ct, "userb", "staff", "banlamviec", "Người B", true)
	uAppr := rqUser(t, pool, ct, "appr", "staff", "banlamviec", "Người duyệt", true)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id = any($1::uuid[])`, []string{uAdmin, uA, uB, uAppr})
		_, _ = pool.Exec(ctx, `delete from users where company_id=$1::uuid`, ct)
		_, _ = pool.Exec(ctx, `delete from companies where id=$1::uuid`, ct)
	})
	d.Sessions.Set(wbSessions{
		"admin": {UID: uAdmin, U: "zz_rq_cadmin_" + tag, R: "admin", CT: ct},
		"a":     {UID: uA, U: "zz_rq_ca_" + tag, R: "staff", CT: ct},
		"b":     {UID: uB, U: "zz_rq_cb_" + tag, R: "staff", CT: ct},
		"appr":  {UID: uAppr, U: "zz_rq_cappr_" + tag, R: "staff", CT: ct},
	})
	st, _, raw := rqDoH(t, srv, "PUT", "/api/v1/workbench/requests/policies/advance", "admin", rqPolicyBody(true, 0, rqStep("A", uAppr)), nil)
	if st != 200 {
		t.Fatalf("policy: %d %s", st, raw)
	}
	// Hai PUT cùng version 1: chỉ một thắng, một VERSION_CONFLICT.
	bodyA := rqPolicyBody(true, 1, rqStep("A2", uAppr))
	bodyB := rqPolicyBody(true, 1, rqStep("A3", uAppr))
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	raws := make([]string, 2)
	bodies := []string{bodyA, bodyB}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			statuses[i], raws[i] = rqDo(srv, "PUT", "/api/v1/workbench/requests/policies/advance", "admin", bodies[i])
		}(i)
	}
	wg.Wait()
	okN, conflictN := 0, 0
	for i, st := range statuses {
		if st == 200 {
			okN++
		} else if st == 409 && strings.Contains(raws[i], `"VERSION_CONFLICT"`) {
			conflictN++
		} else {
			t.Fatalf("policy CAS lạ: %d %s", st, raws[i])
		}
	}
	if okN != 1 || conflictN != 1 {
		t.Fatalf("policy CAS muốn 1 thắng 1 conflict: %v %v", statuses, raws)
	}
	var ver int
	if err := pool.QueryRow(ctx, `select version from request_policies where company_id=$1::uuid and request_type='advance'`, ct).Scan(&ver); err != nil || ver != 2 {
		t.Fatalf("policy version = %d, muốn 2 (%v)", ver, err)
	}
	// Cùng idempotencyKey + payload nhưng 2 actor khác nhau -> 2 phiếu riêng.
	key := wbUUID(t)
	body := rqBody(map[string]any{"type": "advance", "fields": map[string]any{"from": "2026-12-31", "amount": "1000"}, "reason": "Chung key", "idempotencyKey": key})
	var ids [2]string
	for i, tok := range []string{"a", "b"} {
		st, raw := rqDo(srv, "POST", "/api/v1/workbench/requests", tok, body)
		if st != 200 {
			t.Fatalf("tạo %s: %d %s", tok, st, raw)
		}
		var o map[string]any
		_ = json.Unmarshal([]byte(raw), &o)
		ids[i] = o["result"].(map[string]any)["id"].(string)
	}
	if ids[0] == "" || ids[1] == "" || ids[0] == ids[1] {
		t.Fatalf("cùng key khác actor phải tạo phiếu khác: %v", ids)
	}
	var n int
	if err := pool.QueryRow(ctx, `select count(*) from request_idempotency where company_id=$1::uuid and idempotency_key=$2::uuid`, ct, key).Scan(&n); err != nil || n != 2 {
		t.Fatalf("idempotency rows = %d, muốn 2 (%v)", n, err)
	}
	// Concurrent khác payload cùng key: chỉ 1 thắng, các request khác conflict; rollback sạch submission/detail/steps/events.
	raceKey := wbUUID(t)
	before := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ct)
	const workers = 4
	var rwg sync.WaitGroup
	rstatus := make([]int, workers)
	rraw := make([]string, workers)
	for i := 0; i < workers; i++ {
		rwg.Add(1)
		go func(i int) {
			defer rwg.Done()
			b := rqBody(map[string]any{
				"type":   "advance",
				"fields": map[string]any{"from": "2026-12-31", "amount": string(rune('1'+i)) + "000"},
				"reason": "Đua", "idempotencyKey": raceKey,
			})
			rstatus[i], rraw[i] = rqDo(srv, "POST", "/api/v1/workbench/requests", "a", b)
		}(i)
	}
	rwg.Wait()
	win, conflict := 0, 0
	for i, st := range rstatus {
		if st == 200 {
			win++
		} else if st == 409 && strings.Contains(rraw[i], `"IDEMPOTENCY_CONFLICT"`) {
			conflict++
		} else {
			t.Fatalf("race idempotency lạ: %d %s", st, rraw[i])
		}
	}
	if win != 1 || conflict != workers-1 {
		t.Fatalf("race muốn 1 thắng %d conflict, được thắng=%d conflict=%d (%v)", workers-1, win, conflict, rstatus)
	}
	if got := rqCount(t, pool, "select count(*) from request_submissions where company_id=$1::uuid", ct); got != before+1 {
		t.Fatalf("race tạo %d phiếu, muốn 1", got-before)
	}
	if got := rqCount(t, pool, "select count(*) from request_idempotency where company_id=$1::uuid and idempotency_key=$2::uuid", ct, raceKey); got != 1 {
		t.Fatalf("race idempotency rows = %d, muốn 1", got)
	}
	var orphan int
	if err := pool.QueryRow(ctx, `select
		(select count(*) from request_advances d left join request_submissions s on s.id=d.request_id where s.id is null) +
		(select count(*) from request_approval_steps st left join request_submissions s on s.id=st.request_id where s.id is null) +
		(select count(*) from request_events e left join request_submissions s on s.id=e.request_id where s.id is null)`).Scan(&orphan); err != nil || orphan != 0 {
		t.Fatalf("rollback để lại dòng mồ côi: %d (%v)", orphan, err)
	}
}
