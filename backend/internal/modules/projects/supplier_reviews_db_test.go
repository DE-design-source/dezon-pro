package projects

import (
	"context"
	"net/http"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// rvMainRepo: pgRepo thật, công ty chính là công ty ZZ do test tạo (không đụng công ty chính có sẵn của database thử).
type rvMainRepo struct {
	*pgRepo
	main string
}

func (r *rvMainRepo) MainCompanyID(context.Context) (string, error) { return r.main, nil }

// Trên qspro_gotest: công ty A tạo NCC -> dòng chờ duyệt của A (B không thấy); admin A duyệt -> 403; super duyệt -> chép sang
// cài đặt công ty chính, sửa lại -> chờ duyệt, duyệt lần 2 cập nhật đúng mục; người gửi nhận thông báo.
func TestSupplierReviewDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	ids := map[string]string{}
	for _, k := range []string{"main", "a", "b"} {
		rows, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_rv_"+k), database.Opt{NoScope: true})
		if err != nil || len(rows) == 0 {
			t.Fatalf("thêm công ty: %v", err)
		}
		ids[k] = jsval.ToString(rows[0].Val("id"))
	}
	t.Cleanup(func() {
		for _, id := range ids { // xoá công ty kéo theo cài đặt, dòng duyệt, tài khoản, thông báo (fk on delete cascade)
			for _, tb := range []string{"notifications", "users", "cai_dat_cong_ty", "duyet_dezon"} {
				_, _ = db.Remove(bg, tb, database.Eq("cong_ty_id", id), database.Opt{NoScope: true})
			}
			_, _ = db.Remove(bg, "cong_ty", database.Eq("id", id), database.Opt{NoScope: true})
		}
	})
	us, err := db.InsertOne(bg, "users", omap.Of("username", "zz_rv_lan", "password_hash", "x", "role", "admin", "cong_ty_id", ids["a"]),
		database.Opt{NoScope: true})
	if err != nil || len(us) == 0 {
		t.Fatalf("thêm tài khoản: %v", err)
	}
	uid := us[0].Val("id")
	nt := &rvNotifier{}
	repo := &rvMainRepo{pgRepo: &pgRepo{db: db}, main: ids["main"]}
	s := New(Deps{DB: db, Repo: repo, Notifier: nt})
	ctxOfCo := func(ct, role string, u any, name string) (context.Context, *actor.Actor) {
		a := &actor.Actor{UID: u, U: name, R: role, CT: ct}
		return actor.With(tenant.With(bg, tenant.Ctx{UID: u, Role: role, CongTyID: ct}), a), a
	}
	actx, admin := ctxOfCo(ids["a"], "admin", uid, "zz_rv_lan")
	bctx, adminB := ctxOfCo(ids["b"], "admin", "zz-b", "zz_b")
	sctx, sup := ctxOfCo(ids["a"], "super", "zz-super", "zz_super")

	if _, err := s.SetProjData(actx, admin, "__cty", "nccInfo", omap.Of("ZZ Toto", omap.Of("taoTay", true, "dc", "A"))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetProjData(actx, admin, "__cty", "nccLogo", omap.Of("ZZ Toto", "/files/zz.png")); err != nil {
		t.Fatal(err)
	}
	la, err := s.ListSupplierReviews(actx, admin)
	if err != nil {
		t.Fatal(err)
	}
	if it := jsval.AsArray(la.Val("items")); len(it) != 1 || jsval.AsMap(it[0]).Val("trangThai") != "cho" || jsval.AsMap(it[0]).Val("ten") != "ZZ Toto" {
		t.Fatalf("A: %s", njs(la))
	}
	if lb, err := s.ListSupplierReviews(bctx, adminB); err != nil || len(jsval.AsArray(lb.Val("items"))) != 0 {
		t.Fatalf("B thấy dòng của A: %s %v", njs(lb), err)
	}
	if _, err := s.ResolveSupplierReview(actx, admin, "ZZ Toto", true, ""); appStatus(err) != http.StatusForbidden {
		t.Fatalf("admin công ty con duyệt: %v", err)
	}
	if _, err := s.ResolveSupplierReview(sctx, sup, "zz  toto", true, ""); err != nil {
		t.Fatal(err)
	}
	main := func() string {
		rows, err := db.Select(bg, "cai_dat_cong_ty", database.SelectOpt{Select: "khoa,gia_tri",
			Filter: database.Eq("cong_ty_id", ids["main"]) + "&khoa=in.(nccInfo,nccLogo)", Order: "khoa.asc", NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		arr := make([]any, len(rows))
		for i, r := range rows {
			arr[i] = r
		}
		return nccJSON(arr)
	}
	want := nccJSON(ojs(t, `{"a":[{"khoa":"nccInfo","gia_tri":{"ZZ Toto":{"taoTay":true,"dc":"A","nguonCongTy":"`+ids["a"]+`"}}},`+
		`{"khoa":"nccLogo","gia_tri":{"ZZ Toto":"/files/zz.png"}}]}`).Val("a"))
	if got := main(); got != want {
		t.Fatalf("công ty chính:\n got  %s\n want %s", got, want)
	}
	if len(nt.got) == 0 || nt.got[len(nt.got)-1].uid != jsval.ToString(uid) || nt.got[len(nt.got)-1].kind != kindNccDuyet {
		t.Errorf("báo người gửi: %+v", nt.got)
	}
	// lưu lại đúng nội dung (thứ tự khoá khác bản jsonb đang lưu) -> không về chờ duyệt
	if _, err := s.SetProjData(actx, admin, "__cty", "nccInfo", omap.Of("ZZ Toto", omap.Of("dc", "A", "taoTay", true))); err != nil {
		t.Fatal(err)
	}
	if la, _ = s.ListSupplierReviews(actx, admin); jsval.AsMap(jsval.AsArray(la.Val("items"))[0]).Val("trangThai") != "daDuyet" {
		t.Fatalf("lưu lại không đổi: %s", njs(la))
	}
	// B không sửa được dòng của A (tầng dữ liệu lọc theo công ty)
	if n, err := repo.UpdateNccReviews(bctx, "", omap.Of("trang_thai", "pending")); err != nil || len(n) != 0 {
		t.Fatalf("B sửa dòng của A: %v %v", n, err)
	}

	if _, err := s.SetProjData(actx, admin, "__cty", "nccInfo", omap.Of("ZZ Toto", omap.Of("taoTay", true, "dc", "B"))); err != nil {
		t.Fatal(err)
	}
	if la, _ = s.ListSupplierReviews(actx, admin); jsval.AsMap(jsval.AsArray(la.Val("items"))[0]).Val("trangThai") != "cho" ||
		jsval.AsMap(jsval.AsArray(la.Val("items"))[0]).Val("daLenDezon") != true {
		t.Fatalf("sửa sau duyệt: %s", njs(la))
	}
	if _, err := s.ResolveSupplierReview(sctx, sup, "ZZ Toto", true, ""); err != nil {
		t.Fatal(err)
	}
	want = nccJSON(ojs(t, `{"a":[{"khoa":"nccInfo","gia_tri":{"ZZ Toto":{"taoTay":true,"dc":"B","nguonCongTy":"`+ids["a"]+`"}}},`+
		`{"khoa":"nccLogo","gia_tri":{"ZZ Toto":"/files/zz.png"}}]}`).Val("a"))
	if got := main(); got != want {
		t.Fatalf("duyệt lần 2:\n got  %s\n want %s", got, want)
	}
}
