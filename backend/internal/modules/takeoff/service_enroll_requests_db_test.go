package takeoff

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// dbOpener: dự án ma của công ty main là dự án được chia sẻ cho mọi công ty khác.
type dbOpener struct{ ma, main string }

func (o dbOpener) SharedProject(ctx context.Context, _ *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	if jsval.S(maDA) != o.ma || jsval.Str(tenant.TenantID(ctx)) == o.main {
		return ctx, nil, false, nil
	}
	return companyCtx(ctx, tenant.UID(ctx), o.main), &contracts.DezonShare{MainID: o.main, Projects: "all"}, true, nil
}

// Trên qspro_gotest (migration 0108): phiếu ghi danh theo công ty nhà cung cấp, cách ly công ty, duyệt thêm dòng vào dự án của công ty
// sở hữu.
func TestEnrollRequestDB(t *testing.T) {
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
		_, _ = pool.Exec(bg, `delete from quotation_lines where project_code = 'ZZ_GD_1'`)
		_, _ = pool.Exec(bg, `delete from projects where project_code = 'ZZ_GD_1'`)
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_gd\_%'`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_GD\_%'`)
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
	ctA := id(`insert into companies (name) values ('ZZ_GD_A') returning id::text`)
	ctB := id(`insert into companies (name, company_type) values ('ZZ_GD_B', 'ncc') returning id::text`)
	ctC := id(`insert into companies (name) values ('ZZ_GD_C') returning id::text`)
	uB := id(`insert into users (username, full_name, password_hash, role, company_id) values ('zz_gd_n1', 'ZZ NCC', 'x', 'staff', $1) returning id::text`, ctB)
	uS := id(`insert into users (username, password_hash, role) values ('zz_gd_s1', 'x', 'super') returning id::text`)
	actx := companyCtx(bg, nil, ctA)
	if _, err := db.InsertOne(actx, "du_an", omap.Of("ma_da", "ZZ_GD_1", "ten_du_an", "ZZ Dự án A")); err != nil {
		t.Fatal(err)
	}
	s := New(Deps{DB: db, CompanyTypes: access.New(access.Deps{DB: db})})
	s.SetSharedOpener(dbOpener{ma: "ZZ_GD_1", main: ctA})

	bctx := tenant.With(bg, tenant.Ctx{UID: uB, Role: "staff", CongTyID: ctB})
	ba := &actor.Actor{UID: uB, U: "zz_gd_n1", R: "staff", CT: ctB}
	r, err := s.EnrollRequestFor(bctx, ba, "ZZ_GD_1", omap.Of("ma", "ZZ_SP1", "ten", "ZZ Lavabo", "donGiaVon", 1000.0), 2.0)
	if err != nil {
		t.Fatal(err)
	}
	req := jsval.AsMap(r.Val("request"))
	if req.Val("companyId") != ctB || req.Val("companyName") != "ZZ_GD_B" || req.Val("projectName") != "ZZ Dự án A" ||
		req.Val("requesterName") != "ZZ NCC" || req.Val("quantity") != 2.0 {
		t.Fatalf("phiếu: %v", req)
	}
	if _, err := s.EnrollRequestFor(bctx, ba, "ZZ_GD_1", omap.Of("ma", "ZZ_SP1"), 1.0); err == nil || err.Error() != msgGdTrung {
		t.Fatalf("gửi trùng: %v", err)
	}
	cctx := tenant.With(bg, tenant.Ctx{UID: uB, Role: "admin", CongTyID: ctC})
	if _, err := s.EnrollRequestFor(cctx, &actor.Actor{UID: uB, R: "admin", CT: ctC}, "ZZ_GD_1", omap.Of("ma", "ZZ_SP1"), 1.0); err == nil ||
		err.Error() != msgGdChiNcc {
		t.Fatalf("công ty thường gửi phiếu: %v", err)
	}
	// cách ly: công ty A, C không thấy phiếu của B
	for _, ct := range []string{ctA, ctC} {
		l := jsval.AsArray(must2(s.EnrollRequests(companyCtx(bg, nil, ct), &actor.Actor{R: "admin", CT: ct}, "all", "")).Val("requests"))
		if len(l) != 0 {
			t.Fatalf("công ty %s thấy phiếu của công ty khác: %v", ct, l)
		}
	}
	sctx := tenant.With(bg, tenant.Ctx{UID: uS, Role: "super"})
	sa := &actor.Actor{UID: uS, U: "zz_gd_s1", R: "super"}
	found := false
	for _, x := range jsval.AsArray(must2(s.EnrollRequests(sctx, sa, "pending", "")).Val("requests")) {
		if jsval.AsMap(x).Val("id") == req.Val("id") {
			found = true
		}
	}
	if !found {
		t.Fatal("super không thấy phiếu chờ duyệt")
	}
	r, err = s.EnrollResolve(sctx, sa, jsval.Str(req.Val("id")), true, "")
	if err != nil {
		t.Fatal(err)
	}
	got := jsval.AsMap(r.Val("request"))
	if got.Val("status") != "approved" || !jsval.Truthy(got.Val("lineId")) || got.Val("resolverName") != "zz_gd_s1" {
		t.Fatalf("duyệt: %v", got)
	}
	var lineCt, ma string
	if err := pool.QueryRow(bg, `select p.company_id::text, l.product_code from quotation_lines l
		join projects p on p.project_code = l.project_code where l.id = $1`, got.Val("lineId")).Scan(&lineCt, &ma); err != nil {
		t.Fatal(err)
	}
	if lineCt != ctA || ma != "ZZ_SP1" {
		t.Fatalf("dòng thêm ở công ty %s, mã %s", lineCt, ma)
	}
	if _, err := s.EnrollResolve(sctx, sa, jsval.Str(req.Val("id")), false, "x"); err == nil || err.Error() != msgGdDaXuLy {
		t.Fatalf("xử lý lần 2: %v", err)
	}
	if got.Val("costPrice") != 1000.0 {
		t.Fatalf("giá của phiếu: %v", got)
	}

	// duyệt trong 1 Tx: dự án đã xoá -> thêm dòng lỗi, cả lượt huỷ, phiếu vẫn chờ duyệt (không kẹt ở đã duyệt)
	if s.gdTxDB() == nil {
		t.Fatal("kho phiếu và kho dòng phải chung DB")
	}
	r, err = s.EnrollRequestFor(bctx, ba, "ZZ_GD_1", omap.Of("ma", "ZZ_SP2", "extra", omap.Of("spId", "9", "nganh", "VS")), 1.0)
	if err != nil {
		t.Fatal(err)
	}
	id2 := jsval.Str(jsval.AsMap(r.Val("request")).Val("id"))
	var extra string
	if err := pool.QueryRow(bg, `select (product->'extra')::text from project_enroll_requests where id = $1`, id2).Scan(&extra); err != nil {
		t.Fatal(err)
	}
	if extra != `{"nganh": "VS"}` {
		t.Fatalf("extra lưu: %s", extra)
	}
	_, _ = pool.Exec(bg, `delete from quotation_lines where project_code = 'ZZ_GD_1'`)
	_, _ = pool.Exec(bg, `delete from projects where project_code = 'ZZ_GD_1'`)
	if _, err := s.EnrollResolve(sctx, sa, id2, true, ""); err == nil || err.Error() != apperr.DAMat {
		t.Fatalf("duyệt khi dự án đã xoá: %v", err)
	}
	var st string
	var lid *int64
	if err := pool.QueryRow(bg, `select status, line_id from project_enroll_requests where id = $1`, id2).Scan(&st, &lid); err != nil {
		t.Fatal(err)
	}
	if st != "pending" || lid != nil {
		t.Fatalf("phiếu sau khi huỷ: %s %v", st, lid)
	}
}
