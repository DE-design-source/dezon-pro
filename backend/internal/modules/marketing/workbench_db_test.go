package marketing

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchSourcesDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("chỉ chạy trên qspro_gotest hoặc qspro_workbench_test")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := fmt.Sprintf("zz-wb-mkt-%d", time.Now().UnixNano())
	company, companyB := "", ""
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values($1,$1) returning id::text`, tag).Scan(&company); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values($1,$2) returning id::text`, tag+" B", tag+"-b").Scan(&companyB); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		bg := context.Background()
		_, _ = pool.Exec(bg, `delete from marketing_task_members where task_id in (select id from marketing_tasks where company_id in ($1::uuid,$2::uuid))`, company, companyB)
		_, _ = pool.Exec(bg, `delete from marketing_tasks where company_id in ($1::uuid,$2::uuid)`, company, companyB)
		_, _ = pool.Exec(bg, `delete from users where company_id in ($1::uuid,$2::uuid)`, company, companyB)
		_, _ = pool.Exec(bg, `delete from companies where id in ($1::uuid,$2::uuid)`, company, companyB)
	})
	mkUser := func(name, role string) string {
		var id string
		u := fmt.Sprintf("%s-%s", tag, name)
		if err := pool.QueryRow(ctx, `insert into users(username,password_hash,role,is_active,company_id) values($1,'x',$2,true,$3::uuid) returning id::text`, u, role, company).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	uidHead, uidDoer, uidOther, uidNo := mkUser("head", "admin"), mkUser("doer", "staff"), mkUser("other", "staff"), mkUser("no", "staff")
	mkTask := func(companyID, title, status, deadline string) string {
		var id string
		var completed any
		if status == "approved" || status == "posted" {
			completed = "2026-12-01T00:00:00Z"
		}
		if err := pool.QueryRow(ctx, `insert into marketing_tasks(company_id,title,page_key,type_key,status,deadline,completed_at,created_by) values($1::uuid,$2,'page','post',$3,$4,$5,$6::uuid) returning id::text`,
			companyID, title, status, deadline, completed, uidHead).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	tIn := mkTask(company, "Trong hạn todo", "todo", "2026-12-31")
	tReview := mkTask(company, "Chờ duyệt chưa nộp", "review", "2026-12-28")
	tContent := mkTask(company, "Content làm", "doing", "2026-12-30")
	tAfter := mkTask(company, "Sau khoảng", "todo", "2027-01-10")
	tDone := mkTask(company, "Đã duyệt", "approved", "2026-12-30")
	tOverdue := mkTask(company, "Quá hạn mở", "todo", "2026-12-20")
	tCompanyB := mkTask(companyB, "Công ty B", "todo", "2026-12-30")
	tOther := mkTask(company, "Người khác", "todo", "2026-12-30")
	mkMember := func(taskID, userID, role string) {
		if _, err := pool.Exec(ctx, `insert into marketing_task_members(task_id,user_id,user_name,member_role) values($1::bigint,$2::uuid,'Tester',$3)`, taskID, userID, role); err != nil {
			t.Fatal(err)
		}
	}
	mkMember(tIn, uidDoer, "doer")
	mkMember(tContent, uidDoer, "content")
	mkMember(tOverdue, uidDoer, "doer")
	mkMember(tAfter, uidDoer, "doer")
	mkMember(tDone, uidDoer, "doer")
	mkMember(tOther, uidOther, "doer")

	s := New(Deps{DB: db, Access: fakeAccess{
		uidHead:  {"view", "create"},
		uidDoer:  {"view"},
		uidOther: {"view"},
	}})
	ctxOf := func(uid, role, companyID string) (context.Context, *actor.Actor) {
		a := &actor.Actor{UID: uid, U: "u", R: role, CT: companyID}
		return tenant.With(ctx, tenant.Ctx{UID: uid, Role: role, CongTyID: companyID}), a
	}
	doerCtx, doer := ctxOf(uidDoer, "staff", company)
	headCtx, head := ctxOf(uidHead, "admin", company)
	q := contracts.WorkbenchQuery{From: "2026-12-29", To: "2026-12-31", Today: "2026-12-29", Limit: 20}

	tasks, err := s.WorkbenchTasks(doerCtx, doer, q)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, row := range tasks.Rows {
		got = append(got, row.Val("title").(string))
		if row.Val("source") != "marketing" || row.Val("relation") != "assigned" || row.Val("done") != false || row.Val("canComplete") != false {
			t.Fatalf("row Marketing sai chuẩn: %v", row)
		}
		dest, _ := row.Val("destination").(*omap.Map)
		if dest == nil || dest.Val("kind") != "record" || dest.Val("path") != "/marketing?task="+row.Val("sourceId").(string) {
			t.Fatalf("đích Marketing sai: %v", row.Val("destination"))
		}
	}
	want := []string{"Quá hạn mở", "Content làm", "Trong hạn todo"}
	if len(got) != len(want) {
		t.Fatalf("tasks=%v, muốn %v (ids %v)", got, want, []string{tIn, tReview, tContent, tAfter, tDone, tOverdue, tCompanyB, tOther})
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("thứ tự/tập tasks=%v, muốn %v", got, want)
		}
	}
	if tasks.Coverage != "complete" || tasks.Destination == nil || tasks.Destination.Val("path") != "/marketing" {
		t.Fatalf("coverage/page đích: %+v", tasks)
	}
	q1 := q
	q1.Limit = 1
	one, err := s.WorkbenchTasks(doerCtx, doer, q1)
	if err != nil || len(one.Rows) != 1 || one.Coverage != "truncated" || one.Rows[0].Val("title") != "Quá hạn mở" {
		t.Fatalf("limit tasks: %+v %v", one, err)
	}
	if _, err := s.WorkbenchReview(doerCtx, doer, q); status(err) != 403 {
		t.Fatalf("nhân viên không phải Head review phải 403: %v", err)
	}
	noCtx, no := ctxOf(uidNo, "staff", company)
	if _, err := s.WorkbenchTasks(noCtx, no, q); status(err) != 403 {
		t.Fatal("thiếu quyền view phải 403")
	}
	headTasks, err := s.WorkbenchTasks(headCtx, head, q)
	if err != nil || len(headTasks.Rows) != 0 || headTasks.Coverage != "complete" {
		t.Fatalf("Head không phải người của việc tasks: %+v %v", headTasks, err)
	}
	reviews, err := s.WorkbenchReview(headCtx, head, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviews.Rows) != 1 || reviews.Rows[0].Val("title") != "Chờ duyệt chưa nộp" || reviews.Rows[0].Val("source") != "marketingReview" || reviews.Rows[0].Val("kind") != "marketingTask" {
		t.Fatalf("Head review chưa nộp: %v", reviews.Rows)
	}
	if dest, _ := reviews.Rows[0].Val("destination").(*omap.Map); dest == nil || dest.Val("path") != "/marketing?task="+tReview {
		t.Fatalf("đích review sai: %v", reviews.Rows[0].Val("destination"))
	}
	ctxB, headB := ctxOf(uidHead, "admin", companyB)
	if cross, err := s.WorkbenchTasks(ctxB, headB, q); err != nil || len(cross.Rows) != 0 {
		t.Fatalf("cách ly công ty B: %+v %v", cross, err)
	}
	bad := q
	bad.To = "2026-02-30"
	if _, err := s.WorkbenchTasks(doerCtx, doer, bad); status(err) != 400 {
		t.Fatalf("khoảng ngày sai phải 400: %v", err)
	}
}
