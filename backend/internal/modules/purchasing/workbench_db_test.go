package purchasing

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

func wbPurchUUID(t *testing.T) string {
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

func TestWorkbenchPurchasingDBPendingMinimalTenant(t *testing.T) {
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
	tag := strings.ReplaceAll(wbPurchUUID(t), "-", "")[:10]
	ctA, ctB := wbPurchUUID(t), wbPurchUUID(t)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(bg, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`insert into companies(id,name,code) values ($1::uuid,$2,$3)`, ctA, "ZZ WB Purch A "+tag, "zz-wbpch-"+tag+"-a")
	mustExec(`insert into companies(id,name,code) values ($1::uuid,$2,$3)`, ctB, "ZZ WB Purch B "+tag, "zz-wbpch-"+tag+"-b")
	t.Cleanup(func() {
		for _, ct := range []string{ctA, ctB} {
			_, _ = pool.Exec(bg, `delete from purchase_order_items where order_code in (select order_code from purchase_orders where company_id=$1::uuid)`, ct)
			_, _ = pool.Exec(bg, `delete from proposal_discount_items where proposal_code in (select proposal_code from purchase_proposals where company_id=$1::uuid)`, ct)
			_, _ = pool.Exec(bg, `delete from proposal_payment_installments where proposal_code in (select proposal_code from purchase_proposals where company_id=$1::uuid)`, ct)
			_, _ = pool.Exec(bg, `delete from purchase_orders where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from purchase_proposals where company_id=$1::uuid`, ct)
			_, _ = pool.Exec(bg, `delete from companies where id=$1::uuid`, ct)
		}
	})
	order := func(ct, code, project, status, sent string) {
		mustExec(`insert into purchase_orders(company_id,order_code,project_code,project_name,supplier_name,product_count,subtotal_before_vat,vat_pct,vat_amount,total_amount,status,note,sent_at)
			values ($1::uuid,$2,$3,$4,'NCC bí mật',1,100,8,8,108,$5,'ghi chú bí mật',$6::timestamptz)`,
			ct, code, project, "Dự án "+project, status, sent)
	}
	proposal := func(ct, code, loai, project, status, sent string) {
		mustExec(`insert into purchase_proposals(company_id,proposal_code,proposal_type,project_code,project_name,supplier_name,line_count,original_total,proposed_total,discount_amount,vat_pct,vat_amount,total_amount,status,note,sent_at)
			values ($1::uuid,$2,$3,$4,$5,'NCC bí mật',1,200,180,20,0,0,180,$6,'ghi chú bí mật',$7::timestamptz)`,
			ct, code, loai, project, "Dự án "+project, status, sent)
	}
	o1, o2, oDone := "MH-ZZP-"+tag+"-1", "MH-ZZP-"+tag+"-2", "MH-ZZP-"+tag+"-D"
	c1, t1, cDone := "CK-ZZP-"+tag+"-1", "TT-ZZP-"+tag+"-1", "CK-ZZP-"+tag+"-D"
	oB := "MH-ZZP-" + tag + "-B"
	project := "DA-ZZP-" + tag
	order(ctA, o1, project, ttChoDuyet, "2026-12-28T00:00:00Z")
	order(ctA, o2, project, ttChoDuyet, "2026-12-29T00:00:00Z")
	order(ctA, oDone, project, ttDaDuyet, "2026-12-27T00:00:00Z")
	proposal(ctA, c1, "ck", project, ttChoDuyet, "2026-12-28T01:00:00Z")
	proposal(ctA, t1, "tt", project, ttChoDuyet, "2026-12-29T01:00:00Z")
	proposal(ctA, cDone, "ck", project, ttDaDuyet, "2026-12-26T00:00:00Z")
	order(ctB, oB, project, ttChoDuyet, "2026-12-28T00:00:00Z")

	pr := newPgRepo(db).(*pgRepo)
	ctxA := tenant.With(bg, tenant.Ctx{UID: "u-admin-a", Role: "admin", CongTyID: ctA})
	rows, err := pr.WorkbenchPendingOrders(ctxA, nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Val("ma_don") != o1 || rows[1].Val("ma_don") != o2 {
		t.Fatalf("pending orders: %v", rows)
	}
	if keys := strings.Join(rows[0].Keys(), ","); keys != "id,ma_don,ma_du_an,trang_thai,ngay_gui" {
		t.Errorf("truy vấn không tối thiểu cột: %s", keys)
	}
	prows, err := pr.WorkbenchPendingProposals(ctxA, nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(prows) != 2 || prows[0].Val("ma_de_xuat") != c1 || prows[1].Val("ma_de_xuat") != t1 {
		t.Fatalf("pending proposals: %v", prows)
	}
	if keys := strings.Join(prows[0].Keys(), ","); keys != "id,ma_de_xuat,loai,ma_du_an,trang_thai,ngay_gui" {
		t.Errorf("truy vấn proposal không tối thiểu cột: %s", keys)
	}
	// lọc theo dự án (scope NCC) + cap limit+1 ở tầng repo.
	one, err := pr.WorkbenchPendingOrders(ctxA, []string{"DA-KHAC"}, 10)
	if err != nil || len(one) != 0 {
		t.Fatalf("lọc dự án: %v %v", one, err)
	}

	svc := New(Deps{DB: db, Repo: newPgRepo(db), Access: legacyAccess{perms: "", tinhNang: ""}, Projects: duAnGia{list: []contracts.ProjectBrief{{MaDA: project}}}})
	aAdmin := &actor.Actor{UID: "u-admin-a", U: "admin-a", R: "admin", CT: ctA}
	res, err := svc.WorkbenchApprovals(ctxA, aAdmin, contracts.WorkbenchQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if res.Coverage != "complete" || len(res.Rows) != 4 {
		t.Fatalf("overview purchasing rows=%d coverage=%q", len(res.Rows), res.Coverage)
	}
	if res.Rows[0].Val("sourceId") != o1 || res.Rows[1].Val("sourceId") != c1 || res.Rows[2].Val("sourceId") != o2 || res.Rows[3].Val("sourceId") != t1 {
		t.Errorf("thứ tự cũ trước: %v %v %v %v", res.Rows[0].Val("sourceId"), res.Rows[1].Val("sourceId"), res.Rows[2].Val("sourceId"), res.Rows[3].Val("sourceId"))
	}
	raw, _ := omap.MarshalString(res)
	for _, bad := range []string{"NCC bí mật", "ghi chú bí mật", "123456", "108", oDone, cDone, oB} {
		if strings.Contains(raw, bad) {
			t.Errorf("lộ dữ liệu/trạng thái ngoài hàng chờ (%s): %s", bad, raw)
		}
	}
	two, err := svc.WorkbenchApprovals(ctxA, aAdmin, contracts.WorkbenchQuery{Limit: 2})
	if err != nil || len(two.Rows) != 2 || two.Coverage != "truncated" || two.Rows[0].Val("sourceId") != o1 {
		t.Fatalf("limit 2: %+v %v", two, err)
	}
	if _, ok := jsval.AsMap(two.Rows[0].Val("destination")).Get("path"); !ok {
		t.Errorf("thiếu đích record: %v", two.Rows[0])
	}
}
