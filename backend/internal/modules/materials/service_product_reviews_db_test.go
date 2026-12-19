package materials

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest: công ty ZZ (không phải công ty chính) có 1 SP chưa duyệt; super từ chối -> dezon_reviews rejected + lý do,
// danh sách Yêu cầu báo "tuChoi"; từ chối lần 2 không thêm dòng; công ty con sửa SP -> về pending, xoá lý do. Dọn sạch ở cuối.
func TestProductReviewsDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	root := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	ns := database.Opt{NoScope: true}
	const ma, maCT = "ZZ_GOTEST_REVIEW", "zz-gotest-review"
	var ctID any
	don := func() {
		_, _ = db.Remove(root, "db_san_pham", database.Eq("ma_sp", ma), ns)
		_, _ = db.Remove(root, "db_san_pham_history", database.Eq("ma_sp", ma), ns)
		if ctID != nil {
			_, _ = db.Remove(root, "duyet_dezon", database.Eq("cong_ty_id", ctID), ns)
			_, _ = db.Remove(root, "audit_log", database.Eq("cong_ty_id", ctID), ns)
		}
		_, _ = db.Remove(root, "cong_ty", database.Eq("ma", maCT), ns)
	}
	don()
	t.Cleanup(don)
	ct, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_GOTEST_REVIEW", "ma", maCT), ns)
	if err != nil {
		t.Fatal(err)
	}
	ctID = ct[0].Val("id")
	sp, err := db.InsertOne(root, "db_san_pham", omap.Of("ma_sp", ma, "ten_sp", "ZZ bồn cầu chờ duyệt", "cong_ty_id", ctID, "nganh", "vs",
		"hang_muc", "Bồn cầu", "thuong_hieu", "ZZ TH", "nha_cung_cap", "ZZ NCC", "da_duyet", false, "nguoi_tao", "zz_rev_lien"), ns)
	if err != nil {
		t.Fatal(err)
	}
	spID := jsval.ToString(sp[0].Val("id"))

	deps := stubDeps{repo: db}
	s := New(Deps{DB: db, Auditor: deps, Users: deps, UserFmt: deps, Notifier: deps, Admins: deps, Uploader: &fakeUploader{}})
	s.share = &fakeShare{sh: &contracts.DezonShare{MainID: "dz"}}
	sup := &actor.Actor{UID: nil, U: "zz_rev_super", R: "super"}
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "super", CongTyID: ctID})
	reviews := func() []*omap.Map {
		rows, err := db.Select(root, "duyet_dezon", database.SelectOpt{Select: "*", Filter: database.Eq("cong_ty_id", ctID), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}

	if _, err := s.RejectProductReviews(ctx, sup, []any{spID}, "Thiếu ảnh"); err != nil {
		t.Fatal(err)
	}
	rv := reviews()
	if len(rv) != 1 || rv[0].Val("trang_thai") != "rejected" || rv[0].Val("ly_do") != "Thiếu ảnh" || rv[0].Val("khoa") != spID ||
		rv[0].Val("loai") != "sp" || rv[0].Val("nguoi_duyet") != "zz_rev_super" || rv[0].Val("nguoi_gui") != "zz_rev_lien" {
		t.Fatalf("dezon_reviews sau từ chối: %s", js(rv))
	}
	if _, err := s.RejectProductReviews(ctx, sup, []any{spID}, "Sai giá"); err != nil {
		t.Fatal(err)
	}
	if rv = reviews(); len(rv) != 1 || rv[0].Val("ly_do") != "Sai giá" {
		t.Fatalf("từ chối lần 2 phải cập nhật: %s", js(rv))
	}
	out, err := s.ListProductReviews(ctx, sup)
	if err != nil {
		t.Fatal(err)
	}
	var it *omap.Map
	for _, x := range jsval.AsArray(out.Val("items")) {
		if m := jsval.AsMap(x); jsval.ToString(m.Val("id")) == spID {
			it = m
		}
	}
	if it == nil || it.Val("trangThai") != "tuChoi" || it.Val("lyDo") != "Sai giá" || it.Val("ten") != "ZZ bồn cầu chờ duyệt" || out.Val("duyet") != true {
		t.Fatalf("danh sách: %s", js(out))
	}
	// admin công ty con: chỉ xem
	adm := &actor.Actor{UID: "00000000-0000-0000-0000-000000000000", U: "zz_rev_admin", R: "admin", CT: ctID}
	actx := tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ctID})
	if _, err := s.RejectProductReviews(actx, adm, []any{spID}, "x"); err == nil {
		t.Error("admin công ty con không được từ chối")
	}
	// công ty con sửa SP -> về chờ duyệt
	if _, err := s.UpdateDbProductTracked(actx, adm, spID, omap.Of("TÊN SẢN PHẨM", "ZZ bồn cầu đã sửa"), nil); err != nil {
		t.Fatal(err)
	}
	if rv = reviews(); len(rv) != 1 || rv[0].Val("trang_thai") != "pending" || rv[0].Val("ly_do") != nil || rv[0].Val("nguoi_gui") != "zz_rev_admin" {
		t.Fatalf("sau khi sửa: %s", js(rv))
	}
	out, err = s.ListProductReviews(actx, adm)
	if err != nil || out.Val("duyet") != false {
		t.Fatalf("admin xem: %v %s", err, js(out))
	}
	for _, x := range jsval.AsArray(out.Val("items")) {
		if m := jsval.AsMap(x); jsval.ToString(m.Val("id")) == spID && m.Val("trangThai") != "cho" {
			t.Errorf("sau khi sửa phải Chờ duyệt: %s", js(m))
		}
	}
}
