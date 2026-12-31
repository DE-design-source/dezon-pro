package projects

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

type wbProjUsers struct{ perms string }

func (u wbProjUsers) GetByID(context.Context, any) (*omap.Map, error) {
	return omap.Of("perms", u.perms), nil
}
func (u wbProjUsers) UserOut(row *omap.Map) *omap.Map { return row }
func (u wbProjUsers) PermsArr(v any) []any {
	out := []any{}
	for _, x := range strings.Split(jsval.Str(v), ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

type wbProjAccess struct {
	duan, dsduan, supplier bool
}

func (a wbProjAccess) Can(_ context.Context, _ *actor.Actor, module, tab, action string) (bool, error) {
	if module == "qs" && action == "view" {
		switch tab {
		case "duan":
			return a.duan, nil
		case "dsduan":
			return a.dsduan, nil
		}
	}
	return true, nil
}
func (wbProjAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (a wbProjAccess) OwnerRules(_ context.Context, _ *actor.Actor, module string) (contracts.OwnerRules, error) {
	if module == "qs" && a.supplier {
		return wbSupplierRules{}, nil
	}
	return nil, nil
}

type wbSupplierRules struct{}

func (wbSupplierRules) Denied(string, string, string, string) bool { return true }
func (wbSupplierRules) Has(string) bool                            { return false }
func (wbSupplierRules) HidesRow(string) bool                       { return true }
func (wbSupplierRules) SupplierAccount() bool                      { return true }

func wbProjUUID(t *testing.T) string {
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

func wbProjDB(t *testing.T) (*database.DB, *pgxpool.Pool) {
	t.Helper()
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
	return db, pool
}

func TestWorkbenchProjectEditDBScopePermissionsAndRecord(t *testing.T) {
	db, pool := wbProjDB(t)
	bg := context.Background()
	tag := strings.ReplaceAll(wbProjUUID(t), "-", "")[:10]
	ctA, ctB := wbProjUUID(t), wbProjUUID(t)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(bg, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`insert into companies(id,name,code) values ($1::uuid,$2,$3)`, ctA, "ZZ WB Proj A "+tag, "zz-wbp-"+tag+"-a")
	mustExec(`insert into companies(id,name,code) values ($1::uuid,$2,$3)`, ctB, "ZZ WB Proj B "+tag, "zz-wbp-"+tag+"-b")
	t.Cleanup(func() {
		for _, ct := range []string{ctA, ctB} {
			_, _ = pool.Exec(bg, `delete from project_edit_requests where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from projects where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from companies where id=$1::uuid`, ct)
		}
	})
	p1 := "DA-ZZWP-" + tag + "-1"
	p2 := "DA-ZZWP-" + tag + "-2"
	pB := "DA-ZZWP-" + tag + "-B"
	project := func(ct, code, name, createdBy string) {
		mustExec(`insert into projects(company_id,project_code,project_name,status,created_by) values ($1::uuid,$2,$3,'Đang thực hiện',$4)`,
			ct, code, name, createdBy)
	}
	project(ctA, p1, "Dự án Một "+tag, "wb-own")
	project(ctA, p2, "Dự án Hai "+tag, "nguoi-khac")
	project(ctB, pB, "Dự án B "+tag, "nguoi-khac")
	req := func(ct, code, name, status, createdAt string, secret string) string {
		var id string
		if err := pool.QueryRow(bg,
			`insert into project_edit_requests(company_id,project_code,project_name,requester_name,changes,old_values,status,created_at)
			 values ($1::uuid,$2,$3,'Người gửi YC',$4::jsonb,$5::jsonb,$6,$7::timestamptz) returning id::text`,
			ct, code, name, `{"ten":"`+secret+`"}`, `{"ten":"`+name+`"}`, status, createdAt).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	secret := "Bí mật đổi tên " + tag
	rA1 := req(ctA, p1, "Dự án Một "+tag, "pending", "2026-12-28T01:00:00Z", secret)
	rA2 := req(ctA, p2, "Dự án Hai "+tag, "pending", "2026-12-29T01:00:00Z", secret)
	_ = req(ctA, p1, "Dự án Một "+tag, "approved", "2026-12-27T01:00:00Z", secret)
	rB := req(ctB, pB, "Dự án B "+tag, "pending", "2026-12-28T01:00:00Z", secret)

	ctxA := tenant.With(bg, tenant.Ctx{UID: "u-admin-a", Role: "admin", CongTyID: ctA})
	aAdmin := &actor.Actor{UID: "u-admin-a", U: "admin-a", R: "admin", CT: ctA}
	ctxB := tenant.With(bg, tenant.Ctx{UID: "u-admin-b", Role: "admin", CongTyID: ctB})
	aAdminB := &actor.Actor{UID: "u-admin-b", U: "admin-b", R: "admin", CT: ctB}
	svc := New(Deps{DB: db, Repo: NewRepository(db), Access: legacyAccess{perms: "", tinhNang: ""}, Users: wbProjUsers{}})

	res, err := svc.WorkbenchApprovals(ctxA, aAdmin, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if res.Coverage != "complete" || len(res.Rows) != 2 || res.Destination == nil ||
		res.Destination.Val("path") != "/qs" || res.Destination.Val("label") != "Mở QS" {
		t.Fatalf("rows=%d coverage=%q dest=%v", len(res.Rows), res.Coverage, res.Destination)
	}
	if res.Rows[0].Val("sourceId") != rA1 || res.Rows[1].Val("sourceId") != rA2 {
		t.Errorf("thứ tự cũ trước: %v %v", res.Rows[0].Val("sourceId"), res.Rows[1].Val("sourceId"))
	}
	for _, r := range res.Rows {
		keys := strings.Join(r.Keys(), ",")
		if keys != "source,sourceId,kind,title,status,statusLabel,destination" {
			t.Errorf("khoá row: %s", keys)
		}
		if r.Val("source") != "qs" || r.Val("kind") != "projectEdit" || r.Val("status") != "pending" || r.Val("statusLabel") != "Chờ duyệt" {
			t.Errorf("row: %v", r)
		}
		raw := mustJSON(t, r)
		if strings.Contains(raw, "Bí mật") || strings.Contains(raw, "changes") || strings.Contains(raw, "oldValues") || strings.Contains(raw, "Người gửi") {
			t.Errorf("lộ trường ngoài hợp đồng: %s", raw)
		}
	}
	d1 := jsval.AsMap(res.Rows[0].Val("destination"))
	if d1 == nil || d1.Val("kind") != "record" ||
		d1.Val("path") != "/qs?da="+p1+"&tab=dsduan&yc="+rA1 || d1.Val("label") != "Mở yêu cầu sửa dự án" {
		t.Errorf("đích record: %v", res.Rows[0].Val("destination"))
	}

	// Limit 1: cắt sau lọc, báo truncated.
	one, err := svc.WorkbenchApprovals(ctxA, aAdmin, contracts.WorkbenchQuery{Limit: 1})
	if err != nil || len(one.Rows) != 1 || one.Rows[0].Val("sourceId") != rA1 || one.Coverage != "truncated" {
		t.Fatalf("giới hạn: %+v %v", one, err)
	}

	// Công ty B chỉ thấy yêu cầu B.
	resB, err := svc.WorkbenchApprovals(ctxB, aAdminB, contracts.WorkbenchQuery{Limit: 20})
	if err != nil || len(resB.Rows) != 1 || resB.Rows[0].Val("sourceId") != rB {
		t.Fatalf("tenant B: %+v %v", resB, err)
	}

	// Có da_duyet + xem dsduan: được duyệt; thiếu quyền xem dsduan hoặc thiếu duyệt: 403.
	ctxStaff := tenant.With(bg, tenant.Ctx{UID: "u-dd", Role: "staff", CongTyID: ctA})
	aStaff := &actor.Actor{UID: "u-dd", U: "dd", R: "staff", CT: ctA}
	dd := New(Deps{DB: db, Repo: NewRepository(db), Access: legacyAccess{perms: "duan"}, Users: wbProjUsers{perms: "da_duyet"}, UserFmt: wbProjUsers{perms: "da_duyet"}})
	if r, err := dd.WorkbenchApprovals(ctxStaff, aStaff, contracts.WorkbenchQuery{Limit: 20}); err != nil || len(r.Rows) != 2 {
		t.Fatalf("da_duyet + duan: %v %v", r, err)
	}
	noApprove := New(Deps{DB: db, Repo: NewRepository(db), Access: legacyAccess{perms: "duan"}, Users: wbProjUsers{perms: ""}})
	if _, err := noApprove.WorkbenchApprovals(ctxStaff, aStaff, contracts.WorkbenchQuery{Limit: 20}); wbStatus(err) != 403 {
		t.Fatalf("thiếu quyền duyệt phải 403: %v", err)
	}
	noDsduan := New(Deps{DB: db, Repo: NewRepository(db), Access: wbProjAccess{duan: true, dsduan: false}, Users: wbProjUsers{perms: "da_duyet"}})
	if _, err := noDsduan.WorkbenchApprovals(ctxStaff, aStaff, contracts.WorkbenchQuery{Limit: 20}); wbStatus(err) != 403 {
		t.Fatalf("thiếu quyền xem dsduan phải 403: %v", err)
	}

	// Tài khoản NCC (giới hạn dự án): chỉ thấy YC của dự án tự tạo, không trả tên/đích dự án ngoài phạm vi; coverage unknown.
	supplier := New(Deps{DB: db, Repo: NewRepository(db), Access: wbProjAccess{duan: true, dsduan: true, supplier: true}, Users: wbProjUsers{}})
	ctxSup := tenant.With(bg, tenant.Ctx{UID: "u-sup", Role: "admin", CongTyID: ctA})
	aSup := &actor.Actor{UID: "u-sup", U: "wb-own", R: "admin", CT: ctA}
	resSup, err := supplier.WorkbenchApprovals(ctxSup, aSup, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(resSup.Rows) != 1 || resSup.Rows[0].Val("sourceId") != rA1 || resSup.Coverage != "unknown" {
		t.Fatalf("phạm vi NCC: %+v", resSup)
	}
	rawSup := mustJSON(t, resSup)
	if strings.Contains(rawSup, "Dự án Hai") || strings.Contains(rawSup, rA2) || strings.Contains(rawSup, p2) {
		t.Errorf("lộ dự án ngoài phạm vi: %s", rawSup)
	}

	// Thiếu tenant / repo: lỗi.
	if _, err := svc.WorkbenchApprovals(bg, aAdmin, contracts.WorkbenchQuery{Limit: 20}); err == nil {
		t.Error("thiếu tenant phải lỗi")
	}
}

func wbStatus(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}
