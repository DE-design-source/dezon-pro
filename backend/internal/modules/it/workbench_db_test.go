package it

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func wbITUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(id) {
		t.Fatal("uuid thử không hợp lệ")
	}
	return id
}

func TestWorkbenchITDBTenantCreatorAssigned(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	tag := strings.ReplaceAll(wbITUUID(t), "-", "")[:10]
	ctA, ctB := wbITUUID(t), wbITUUID(t)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(bg, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`insert into companies(id,name,code) values ($1::uuid,$2,$3)`, ctA, "ZZ WB IT A "+tag, "zz-wbit-"+tag+"-a")
	mustExec(`insert into companies(id,name,code) values ($1::uuid,$2,$3)`, ctB, "ZZ WB IT B "+tag, "zz-wbit-"+tag+"-b")
	uEmp, uMgr, uB := wbITUUID(t), wbITUUID(t), wbITUUID(t)
	mustExec(`insert into users(id,username,password_hash,role,company_id,permissions) values ($1::uuid,$2,'x','staff',$3::uuid,'banlamviec')`, uEmp, "zz_wbit_"+tag+"_emp", ctA)
	mustExec(`insert into users(id,username,password_hash,role,company_id,permissions) values ($1::uuid,$2,'x','admin',$3::uuid,'')`, uMgr, "zz_wbit_"+tag+"_mgr", ctA)
	mustExec(`insert into users(id,username,password_hash,role,company_id,permissions) values ($1::uuid,$2,'x','admin',$3::uuid,'')`, uB, "zz_wbit_"+tag+"_b", ctB)
	t.Cleanup(func() {
		for _, ct := range []string{ctA, ctB} {
			_, _ = pool.Exec(bg, `delete from it_ticket_comments where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from it_tickets where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from users where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from companies where id=$1::uuid`, ct)
		}
	})
	empName := "zz_wbit_" + tag + "_emp"
	mustExec(`insert into it_tickets(company_id,title,status,requester_name,requester_username,roles,images,source,created_by,deadline_date)
		values ($1::uuid,$2,'moi',$3,$3,'[]'::jsonb,'[]'::jsonb,'report',$4::uuid,NULL)`, ctA, "IT tự gửi "+tag, empName, uEmp)
	mustExec(`insert into it_tickets(company_id,title,status,requester_name,requester_username,roles,images,source,created_by,deadline_date)
		values ($1::uuid,$2,'dangxuly','Quản lý','mgr',$3::jsonb,'[]'::jsonb,'manual',$4::uuid,NULL)`, ctA, "IT được giao "+tag,
		`[{"label":"Người sửa","people":[{"name":"Emp","username":"`+empName+`"}]}]`, uMgr)
	mustExec(`insert into it_tickets(company_id,title,status,requester_name,requester_username,roles,images,source,created_by,deadline_date)
		values ($1::uuid,$2,'moi','Quản lý','mgr','[]'::jsonb,'[]'::jsonb,'manual',$3::uuid,NULL)`, ctA, "IT người khác "+tag, uMgr)
	mustExec(`insert into it_tickets(company_id,title,status,requester_name,requester_username,roles,images,source,created_by,deadline_date)
		values ($1::uuid,$2,'moi',$3,$3,'[]'::jsonb,'[]'::jsonb,'manual',$4::uuid,NULL)`, ctB, "IT công ty B "+tag, "zz_wbit_"+tag+"_b", uB)

	ctxA := tenant.With(bg, tenant.Ctx{UID: uEmp, Role: "staff", CongTyID: ctA})
	aEmp := &actor.Actor{UID: uEmp, U: empName, R: "staff", CT: ctA}
	q := contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 50}

	// Không có tab IT: thấy ticket tự gửi (created) + được giao (assigned), không đọc công ty khác/người khác.
	noIT := New(Deps{DB: db, Access: legacyAccess{perms: "banlamviec"}})
	res, err := noIT.WorkbenchTasks(ctxA, aEmp, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 || res.Destination != nil {
		t.Fatalf("rows=%d dest=%v", len(res.Rows), res.Destination)
	}
	byRelation := map[string]map[string]any{}
	for _, r := range res.Rows {
		rel := r.Val("relation").(string)
		byRelation[rel] = map[string]any{"title": r.Val("title"), "dest": r.Val("destination"), "id": r.Val("sourceId")}
		raw, _ := jsonString(r)
		if strings.Contains(raw, "công ty B") || strings.Contains(raw, "người khác") {
			t.Errorf("lọt ticket ngoài phạm vi: %s", raw)
		}
	}
	if byRelation["created"] == nil || byRelation["created"]["dest"] != nil || byRelation["created"]["title"] != "IT tự gửi "+tag {
		t.Errorf("created: %v", byRelation["created"])
	}
	if byRelation["assigned"] == nil || byRelation["assigned"]["dest"] == nil || byRelation["assigned"]["title"] != "IT được giao "+tag {
		t.Errorf("assigned: %v", byRelation["assigned"])
	}
	d, _ := byRelation["assigned"]["dest"].(interface{ Val(string) any })
	if d == nil || !strings.Contains(fmt.Sprint(d.Val("path")), "&from=workbench") || !strings.HasPrefix(fmt.Sprint(d.Val("path")), "/it?ticket=") {
		t.Errorf("đích assigned thiếu marker from=workbench: %v", byRelation["assigned"]["dest"])
	}

	// Có tab IT (perms it): vẫn chỉ ticket cá nhân, có đích trang IT + record cho cả creator.
	withIT := New(Deps{DB: db, Access: legacyAccess{perms: "it"}})
	res2, err := withIT.WorkbenchTasks(ctxA, aEmp, q)
	if err != nil || len(res2.Rows) != 2 || res2.Destination == nil || res2.Destination.Val("path") != "/it" {
		t.Fatalf("có quyền IT: %+v %v", res2, err)
	}
	for _, r := range res2.Rows {
		if r.Val("destination") == nil || !strings.Contains(fmt.Sprint(jsMap(r.Val("destination")).Val("path")), "&from=workbench") {
			t.Errorf("có quyền IT phải có record + marker: %v", r.Val("destination"))
		}
	}
}

func jsonString(v any) (string, error) {
	b, err := omap.MarshalString(v)
	return b, err
}

func jsMap(v any) *omap.Map { return jsval.AsMap(v) }
