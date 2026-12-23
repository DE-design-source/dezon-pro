package takeoff

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (migration 0109): phiếu thêm nhà cung cấp lưu kind = 'ncc', khoá trùng theo loại (phiếu sản phẩm cùng mã vẫn
// gửi được), lọc kind, duyệt gọi kho nhà cung cấp dưới công ty sở hữu dự án.
func TestSupplierRequestDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_(gotest|tmp_[a-z0-9_]+)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest / qspro_tmp_*")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	don := func() {
		_, _ = pool.Exec(bg, `delete from projects where project_code = 'ZZ_GN_1'`)
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_gn\_%'`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_GN\_%'`)
	}
	don()
	t.Cleanup(don)
	id := func(q string, args ...any) string {
		var v string
		if err := pool.QueryRow(bg, q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	ctA := id(`insert into companies (name) values ('ZZ_GN_A') returning id::text`)
	ctB := id(`insert into companies (name, company_type) values ('ZZ_GN_B', 'ncc') returning id::text`)
	uB := id(`insert into users (username, full_name, password_hash, role, company_id) values ('zz_gn_n1', 'ZZ NCC', 'x', 'staff', $1) returning id::text`, ctB)
	uS := id(`insert into users (username, password_hash, role) values ('zz_gn_s1', 'x', 'super') returning id::text`)
	if _, err := db.InsertOne(companyCtx(bg, nil, ctA), "du_an", omap.Of("ma_da", "ZZ_GN_1", "ten_du_an", "ZZ Dự án A")); err != nil {
		t.Fatal(err)
	}
	sup := &fakeSup{names: map[string][]string{}}
	s := New(Deps{DB: db, CompanyTypes: access.New(access.Deps{DB: db})})
	s.SetSharedOpener(dbOpener{ma: "ZZ_GN_1", main: ctA})
	s.SetProjectSuppliers(sup)

	bctx := tenant.With(bg, tenant.Ctx{UID: uB, Role: "staff", CongTyID: ctB})
	ba := &actor.Actor{UID: uB, U: "zz_gn_n1", R: "staff", CT: ctB}
	r, err := s.SupplierRequestFor(bctx, ba, "ZZ_GN_1", " ZZ Hùng  Phát ")
	if err != nil {
		t.Fatal(err)
	}
	rid := jsval.Str(jsval.AsMap(r.Val("request")).Val("id"))
	var kind, code, name string
	if err := pool.QueryRow(bg, `select kind, product_code, product_name from project_enroll_requests where id = $1`, rid).Scan(&kind, &code, &name); err != nil {
		t.Fatal(err)
	}
	if kind != "ncc" || code != "zz hùng phát" || name != "ZZ Hùng  Phát" {
		t.Fatalf("phiếu lưu: %s %q %q", kind, code, name)
	}
	if _, err := s.SupplierRequestFor(bctx, ba, "ZZ_GN_1", "zz hùng phát"); err == nil || err.Error() != msgNccTrung {
		t.Fatalf("gửi trùng: %v", err)
	}
	if _, err := s.EnrollRequestFor(bctx, ba, "ZZ_GN_1", omap.Of("ma", "zz hùng phát"), 1.0); err != nil {
		t.Fatalf("phiếu sản phẩm cùng mã: %v", err)
	}
	sctx := tenant.With(bg, tenant.Ctx{UID: uS, Role: "super"})
	sa := &actor.Actor{UID: uS, U: "zz_gn_s1", R: "super"}
	for _, c := range []struct{ kind, want string }{{"ncc", "ncc"}, {"sp", "sp"}} {
		for _, x := range jsval.AsArray(must2(s.EnrollRequests(sctx, sa, "pending", c.kind)).Val("requests")) {
			if k := jsval.AsMap(x).Val("kind"); k != c.want {
				t.Fatalf("kind=%s trả phiếu %v", c.kind, k)
			}
		}
	}
	r, err = s.EnrollResolve(sctx, sa, rid, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := jsval.AsMap(r.Val("request")); got.Val("status") != "approved" || got.Val("lineId") != nil {
		t.Fatalf("duyệt: %v", got)
	}
	if len(sup.addCts) != 1 || sup.addCts[0] != ctA || len(sup.added) != 1 || sup.added[0] != "ZZ_GN_1/ZZ Hùng  Phát" {
		t.Fatalf("thêm nhà cung cấp: %v %v", sup.addCts, sup.added)
	}
}
