package hr

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func TestWorkbenchRequestStatus(t *testing.T) {
	cases := []struct {
		name   string
		steps  any
		status string
		active bool
		err    bool
	}{
		{"active", []any{omap.Of("state", "active")}, "pending", true, false},
		{"waiting", []any{omap.Of("state", "done"), omap.Of("state", "waiting")}, "pending", false, false},
		{"approved", []any{omap.Of("state", "done"), omap.Of("state", "done")}, "approved", false, false},
		{"rejected sau active", []any{omap.Of("state", "active"), omap.Of("state", "rejected")}, "rejected", false, false},
		{"rỗng", []any{}, "", false, true},
		{"state lạ", []any{omap.Of("state", "active"), omap.Of("state", "bogus")}, "", false, true},
		{"phần tử hỏng", []any{"x"}, "", false, true},
	}
	for _, c := range cases {
		status, active, err := workbenchRequestStatus(omap.Of("cac_buoc", c.steps))
		if (err != nil) != c.err || status != c.status || active != c.active {
			t.Errorf("%s: status=%q active=%v err=%v", c.name, status, active, err)
		}
	}
}

var wbHRUUIDRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func wbHRNewUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	if !wbHRUUIDRe.MatchString(id) {
		t.Fatal("uuid thử không hợp lệ")
	}
	return id
}

func wbHRPool(t *testing.T) (*database.DB, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := pool.QueryRow(context.Background(), `select to_regclass('public.hr_requests') is not null`).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("database thử chưa migrate bảng HR")
	}
	return db, pool
}

func wbHRCreateUser(t *testing.T, pool *pgxpool.Pool, ct, username, role, perms string) string {
	t.Helper()
	var uid string
	if err := pool.QueryRow(context.Background(),
		`insert into users(username,password_hash,role,company_id,permissions,full_name) values ($1,'x',$2,$3::uuid,$4,$1) returning id::text`,
		username, role, ct, perms).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	return uid
}

func wbHRCreateProfile(t *testing.T, pool *pgxpool.Pool, ct, code, name, dept, uid, hrRole string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`insert into hr_employees(company_id,employee_code,full_name,dept_key,join_date,user_id,hr_role)
		 values ($1::uuid,$2,$3,$4,'2026-01-01',$5::uuid,$6) returning id::text`,
		ct, code, name, dept, uid, hrRole).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func wbHRCreateRequest(t *testing.T, pool *pgxpool.Pool, empID, title, steps, createdAt string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`insert into hr_requests(employee_id,request_kind,title,from_date,to_date,reason,approval_steps,created_by,created_at)
		 values ($1::bigint,'late',$2,'2026-12-29'::date,'2026-12-29'::date,'',$3::jsonb,null,$4::timestamptz) returning id::text`,
		empID, title, steps, createdAt).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func wbHRCtx(uid, username, ct string) (context.Context, *actor.Actor) {
	a := &actor.Actor{UID: uid, U: username, R: "staff", CT: ct}
	return tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: "staff", CongTyID: ct}), a
}

func TestWorkbenchHRDBOwnScopeQueueAndPrivacy(t *testing.T) {
	db, pool := wbHRPool(t)
	ctx := context.Background()
	tag := strings.ReplaceAll(wbHRNewUUID(t), "-", "")[:10]
	var ctA, ctB string
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`, "ZZ WB HR A "+tag, "zz-wbhr-"+tag+"-a").Scan(&ctA); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `insert into companies(name,code) values ($1,$2) returning id::text`, "ZZ WB HR B "+tag, "zz-wbhr-"+tag+"-b").Scan(&ctB); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, ct := range []string{ctA, ctB} {
			_, _ = pool.Exec(context.Background(), `delete from hr_requests where employee_id in (select id from hr_employees where company_id=$1::uuid)`, ct)
			_, _ = pool.Exec(context.Background(), `delete from hr_employees where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from hr_org_units where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from users where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(context.Background(), `delete from companies where id=$1::uuid`, ct)
		}
	})
	for _, d := range []string{"same", "other"} {
		if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,$2,$2,'dept')`, ctA, d); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `insert into hr_org_units(company_id,unit_key,label,unit_kind) values ($1::uuid,'same','same','dept')`, ctB); err != nil {
		t.Fatal(err)
	}

	username := func(s string) string { return "zz_wbhr_" + tag + "_" + s }
	uidEmp := wbHRCreateUser(t, pool, ctA, username("emp"), "staff", "hr")
	uidMgr := wbHRCreateUser(t, pool, ctA, username("mgr"), "staff", "hr")
	uidOther := wbHRCreateUser(t, pool, ctA, username("other"), "staff", "hr")
	uidAdminNoProfile := wbHRCreateUser(t, pool, ctA, username("adm0"), "admin", "")
	uidEmpB := wbHRCreateUser(t, pool, ctB, username("empb"), "staff", "hr")

	empID := wbHRCreateProfile(t, pool, ctA, "ZZ_HR_EMP_"+tag, "Emp A", "same", uidEmp, "employee")
	mgrID := wbHRCreateProfile(t, pool, ctA, "ZZ_HR_MGR_"+tag, "Mgr A", "same", uidMgr, "manager")
	otherID := wbHRCreateProfile(t, pool, ctA, "ZZ_HR_OTH_"+tag, "Other A", "other", uidOther, "employee")
	empBID := wbHRCreateProfile(t, pool, ctB, "ZZ_HR_EMPB_"+tag, "Emp B", "same", uidEmpB, "employee")

	if _, err := pool.Exec(ctx, `insert into hr_attendance_logs(employee_id,work_date,check_in,check_out,log_source,gps_zone,gps_distance_m,note)
		values ($1::bigint,'2026-12-29'::date,'07:50','17:05','machine','in',12,'Ghi chú nhạy cảm của nhân viên')`, empID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into hr_attendance_logs(employee_id,work_date,check_in,check_out,log_source,gps_zone,note)
		values ($1::bigint,'2026-12-29'::date,'08:00','16:00','manual','out','Không phải của bạn')`, otherID); err != nil {
		t.Fatal(err)
	}

	activeSteps := `[{"name":"Quản lý","role":"Quản lý","state":"active"}]`
	doneSteps := `[{"name":"Quản lý","role":"Quản lý","state":"done"}]`
	own1 := wbHRCreateRequest(t, pool, empID, "Đơn của emp cũ", activeSteps, "2026-12-28T03:00:00Z")
	own2 := wbHRCreateRequest(t, pool, empID, "Đơn của emp mới", doneSteps, "2026-12-29T03:00:00Z")
	_ = wbHRCreateRequest(t, pool, mgrID, "Đơn của chính quản lý", activeSteps, "2026-12-28T04:00:00Z")
	_ = wbHRCreateRequest(t, pool, otherID, "Đơn phòng khác", activeSteps, "2026-12-28T05:00:00Z")
	ownB := wbHRCreateRequest(t, pool, empBID, "Đơn công ty B", activeSteps, "2026-12-29T06:00:00Z")

	ctxEmp, aEmp := wbHRCtx(uidEmp, username("emp"), ctA)
	ctxMgr, aMgr := wbHRCtx(uidMgr, username("mgr"), ctA)
	ctxAdm, aAdm := wbHRCtx(uidAdminNoProfile, username("adm0"), ctA)
	aAdm.R = "admin"
	ctxEmpB, aEmpB := wbHRCtx(uidEmpB, username("empb"), ctB)
	svc := New(Deps{DB: db, Access: legacyAccess{perms: "hr"}})

	// Chấm công chỉ của chính mình trong tuần của today; không lộ GPS/note/salary.
	att, err := svc.WorkbenchAttendance(ctxEmp, aEmp, contracts.WorkbenchQuery{Today: "2026-12-29"})
	if err != nil {
		t.Fatal(err)
	}
	if len(att.Rows) != 1 || att.Coverage != "complete" || att.Destination == nil ||
		att.Destination.Val("path") != "/cham-cong#attendance" || att.Destination.Val("label") != "Mở HR" {
		t.Fatalf("chấm công: %+v", att)
	}
	if arg := att.Rows[0]; arg.Val("date") != "2026-12-29" || arg.Val("firstInAt") != "2026-12-29T00:50:00Z" ||
		arg.Val("lastOutAt") != "2026-12-29T10:05:00Z" || strings.Join(arg.Keys(), ",") != "date,firstInAt,lastOutAt" ||
		strings.Contains(fmt.Sprint(arg.Values()), "nhạy cảm") {
		t.Errorf("dòng chấm công: %v", arg)
	}

	// Đơn của tôi: keyset, chỉ hồ sơ UID+tenant, đích record mở đúng đơn.
	first, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Rows) != 1 || first.Coverage != "truncated" || first.Rows[0].Val("id") != own2 ||
		first.Rows[0].Val("status") != "approved" || first.Rows[0].Val("title") != "Đơn của emp mới" {
		t.Fatalf("trang 1 đơn HR: %+v", first)
	}
	if d := first.Rows[0].Val("destination").(*omap.Map); d.Val("kind") != "record" || d.Val("path") != "/cham-cong?request="+own2+"#attendance" || d.Val("label") != "Mở đơn HR" {
		t.Errorf("đích đơn HR: %v", d)
	}
	second, err := svc.WorkbenchRequests(ctxEmp, aEmp, contracts.WorkbenchQuery{
		Limit: 1, AfterCreatedAt: jsval.AsString(first.Rows[0].Val("createdAt")), AfterID: own2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Rows) != 1 || second.Coverage != "complete" || second.Rows[0].Val("id") != own1 || second.Rows[0].Val("status") != "pending" {
		t.Fatalf("trang 2 đơn HR: %+v", second)
	}
	// Công ty B chỉ thấy đơn B, không thấy dữ liệu A.
	gotB, err := svc.WorkbenchRequests(ctxEmpB, aEmpB, contracts.WorkbenchQuery{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(gotB.Rows) != 1 || gotB.Rows[0].Val("id") != ownB || gotB.Rows[0].Val("title") != "Đơn công ty B" {
		t.Fatalf("đơn công ty B: %+v", gotB)
	}

	// Hàng chờ HR: cần view + approve; manager phòng same thấy đơn active của nhân viên cùng phòng, trừ đơn mình, không lộ trường riêng.
	if _, err := svc.WorkbenchApprovals(ctxEmp, aEmp, contracts.WorkbenchQuery{Limit: 20}); wbHRStatus(err) != 403 {
		t.Fatalf("nhân viên không có quyền duyệt phải 403: %v", err)
	}
	appr, err := svc.WorkbenchApprovals(ctxMgr, aMgr, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(appr.Rows) != 1 || appr.Coverage != "complete" || appr.Rows[0].Val("sourceId") != own1 ||
		appr.Rows[0].Val("kind") != "hrRequest" || appr.Rows[0].Val("statusLabel") != "Trong phạm vi xử lý" {
		t.Fatalf("hàng chờ manager: %+v", appr)
	}
	if keys := strings.Join(appr.Rows[0].Keys(), ","); keys != "source,sourceId,kind,title,status,statusLabel,destination" {
		t.Errorf("hàng chờ lộ trường thừa: %s", keys)
	}
	if d := appr.Rows[0].Val("destination").(*omap.Map); d.Val("kind") != "record" || d.Val("path") != "/cham-cong?request="+own1+"#attendance" || d.Val("label") != "Mở đơn HR" {
		t.Errorf("đích hàng chờ: %v", d)
	}

	// Bước active nhưng có bước hỏng: không đoán, báo coverage unknown và bỏ dòng hỏng.
	_ = wbHRCreateRequest(t, pool, empID, "Đơn hỏng bước", `[{"name":"x","state":"active"},{"state":"bogus"}]`, "2026-12-27T03:00:00Z")
	appr2, err := svc.WorkbenchApprovals(ctxMgr, aMgr, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if appr2.Coverage != "unknown" || len(appr2.Rows) != 1 || appr2.Rows[0].Val("sourceId") != own1 {
		t.Fatalf("hàng chờ có bước hỏng: %+v", appr2)
	}

	// Hồ sơ chưa gắn: lỗi 409 HR_PROFILE_REQUIRED ở đường HR self.
	if _, err := svc.WorkbenchRequests(ctxAdm, aAdm, contracts.WorkbenchQuery{Limit: 10}); wbHRStatus(err) != 409 || wbHRCodeOf(err) != "HR_PROFILE_REQUIRED" {
		t.Fatalf("thiếu hồ sơ phải 409 HR_PROFILE_REQUIRED: %v", err)
	}
}

func wbHRStatus(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}

func wbHRCodeOf(err error) string {
	if err == nil {
		return ""
	}
	_, code := apperr.Status(err)
	return code
}
