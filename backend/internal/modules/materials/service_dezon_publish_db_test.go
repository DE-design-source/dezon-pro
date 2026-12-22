package materials

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Duyệt lên kho Dezon trên Postgres thật (qspro_gotest, migration 0100): chép SP của công ty con (kèm cột bảng thông số ngành) sang
// công ty chính, duyệt lại cập nhật đúng bản chép, công ty con không thấy bản chép của mình, công ty khác thấy, bỏ duyệt gỡ bản chép.
// Dùng công ty chính có sẵn của database thử (chỉ mục uq_companies_is_main: chỉ một), chưa có thì tạo tạm ZZ_ rồi xoá.
func TestDezonPublishDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	root := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	ns := database.Opt{NoScope: true}
	const maSP = "ZZ_DZPUB_1"
	don := func() {
		_, _ = db.Remove(root, "db_san_pham", "ma_sp=like.ZZ_DZPUB*", ns)
		_, _ = db.Remove(root, "db_san_pham_history", "ma_sp=like.ZZ_DZPUB*", ns)
		cts, _ := db.Select(root, "cong_ty", database.SelectOpt{Select: "id", Filter: "ma=like.zz-dzpub*", NoScope: true})
		for _, c := range cts {
			_, _ = db.Remove(root, "duyet_dezon", database.Eq("cong_ty_id", c.Val("id")), ns)
			_, _ = db.Remove(root, "audit_log", database.Eq("cong_ty_id", c.Val("id")), ns)
		}
		_, _ = db.Remove(root, "cong_ty", "ma=like.zz-dzpub*", ns)
	}
	don()
	t.Cleanup(func() { don(); db.Close() })

	mainRows, err := db.Select(root, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	var mainID any
	if len(mainRows) > 0 {
		mainID = mainRows[0].Val("id")
	} else {
		r, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_DZPUB chính", "ma", "zz-dzpub-main", "la_cong_ty_chinh", true), ns)
		if err != nil {
			t.Fatal(err)
		}
		mainID = r[0].Val("id")
	}
	taoCT := func(ma string) any {
		r, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_DZPUB "+ma, "ma", ma, "dung_sp_dezon", true), ns)
		if err != nil {
			t.Fatal(err)
		}
		return r[0].Val("id")
	}
	c1, c2 := taoCT("zz-dzpub-c1"), taoCT("zz-dzpub-c2")
	src, err := db.InsertOne(root, "db_san_pham", omap.Of("ma_sp", maSP, "ten_sp", "ZZ đèn con", "cong_ty_id", c1, "nganh", "den",
		"nhiet_do_mau_k", "3000K", "cri", "90", "gia_ban_le", 120000.0, "anh_sp", "/files/zz.png", "nguoi_tao", "zz_u1",
		"da_duyet", true, "nguoi_duyet", "zz_sa", "ngay_duyet", jsval.NowISO()), ns)
	if err != nil {
		t.Fatal(err)
	}
	srcID := src[0].Val("id")
	s := New(Deps{DB: db, Share: &fakeShare{}})
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "super", CongTyID: mainID, ViewAs: c1})
	doc := func() *omap.Map {
		r, err := db.Select(root, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("id", srcID), NoScope: true})
		if err != nil || len(r) != 1 {
			t.Fatal("đọc SP gốc:", err)
		}
		return r[0]
	}
	banChep := func() []*omap.Map {
		r, err := db.Select(root, "db_san_pham", database.SelectOpt{Select: "*",
			Filter: "ma_sp=like.ZZ_DZPUB*&" + database.Eq("cong_ty_id", mainID), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	duyet := func() *omap.Map {
		r, err := db.Select(root, "duyet_dezon", database.SelectOpt{Select: "*", Filter: database.Eq("cong_ty_id", c1), NoScope: true})
		if err != nil || len(r) != 1 {
			t.Fatalf("duyet_dezon: %v %d dòng", err, len(r))
		}
		return r[0]
	}

	// duyệt -> có bản chép ở công ty chính, đủ cột (kể cả bảng thông số đèn), bản gốc giữ nguyên
	if err := s.dezonPublishRows(ctx, []*omap.Map{doc()}, true); err != nil {
		t.Fatal(err)
	}
	bc := banChep()
	if len(bc) != 1 {
		t.Fatalf("phải có 1 bản chép, có %d", len(bc))
	}
	if bc[0].Val("ten_sp") != "ZZ đèn con" || bc[0].Val("cri") != "90" || bc[0].Val("da_duyet") != true || bc[0].Val("nguoi_duyet") != "zz_sa" ||
		bc[0].Val("anh_sp") != "/files/zz.png" {
		t.Fatalf("bản chép sai: ten=%v cri=%v duyet=%v nguoi=%v anh=%v", bc[0].Val("ten_sp"), bc[0].Val("cri"), bc[0].Val("da_duyet"),
			bc[0].Val("nguoi_duyet"), bc[0].Val("anh_sp"))
	}
	copyID := jsval.ToString(bc[0].Val("id"))
	if rv := duyet(); rv.Val("trang_thai") != "approved" || rv.Val("ma_dezon") != copyID || rv.Val("khoa") != jsval.ToString(srcID) {
		t.Fatalf("duyet_dezon sai: %v %v %v", rv.Val("trang_thai"), rv.Val("ma_dezon"), rv.Val("khoa"))
	}
	if g := doc(); jsval.ToString(g.Val("cong_ty_id")) != jsval.ToString(c1) {
		t.Fatal("bản gốc đổi công ty")
	}

	// công ty con sửa (đổi mã + tên): danh mục công ty con không có bản chép cũ, công ty khác có
	if _, err := db.Update(root, "db_san_pham", database.Eq("id", srcID), omap.Of("ma_sp", maSP+"B", "ten_sp", "ZZ đèn con sửa"), ns); err != nil {
		t.Fatal(err)
	}
	coBanChep := func(ct any) bool {
		list, err := s.GetProducts(tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ct}))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list {
			if m := jsval.AsMap(p); m.Val("spChung") == true && jsval.ToString(m.Val("recordId")) == copyID {
				return true
			}
		}
		return false
	}
	if coBanChep(c1) {
		t.Fatal("công ty con thấy bản chép SP của chính mình trong kho Dezon")
	}
	if !coBanChep(c2) {
		t.Fatal("công ty khác phải thấy bản chép trong kho Dezon")
	}

	// duyệt lại -> cập nhật đúng bản chép, không tạo bản thứ hai
	if err := s.dezonPublishRows(ctx, []*omap.Map{doc()}, true); err != nil {
		t.Fatal(err)
	}
	if bc = banChep(); len(bc) != 1 || jsval.ToString(bc[0].Val("id")) != copyID || bc[0].Val("ma_sp") != maSP+"B" ||
		bc[0].Val("ten_sp") != "ZZ đèn con sửa" {
		t.Fatalf("duyệt lại phải cập nhật bản chép #%s: %d bản", copyID, len(bc))
	}

	// cách ly: ctx công ty c2 duyệt SP của c1 -> không chép, không ghi duyet_dezon của c2
	ctx2 := tenant.With(context.Background(), tenant.Ctx{Role: "super", CongTyID: mainID, ViewAs: c2})
	if err := s.dezonPublishRows(ctx2, []*omap.Map{doc()}, false); err != nil {
		t.Fatal(err)
	}
	if r, _ := db.Select(root, "duyet_dezon", database.SelectOpt{Select: "id", Filter: database.Eq("cong_ty_id", c2), NoScope: true}); len(r) != 0 {
		t.Fatal("công ty khác không được ghi duyet_dezon")
	}
	if len(banChep()) != 1 {
		t.Fatal("công ty khác không được gỡ bản chép")
	}

	// bỏ duyệt -> gỡ bản chép, bản gốc giữ, duyet_dezon về pending
	if err := s.dezonPublishRows(ctx, []*omap.Map{doc()}, false); err != nil {
		t.Fatal(err)
	}
	if len(banChep()) != 0 {
		t.Fatal("bỏ duyệt phải gỡ bản chép")
	}
	doc()
	if rv := duyet(); rv.Val("trang_thai") != "pending" || rv.Val("ma_dezon") != nil {
		t.Fatalf("duyet_dezon sau bỏ duyệt: %v %v", rv.Val("trang_thai"), rv.Val("ma_dezon"))
	}

	// SP không giá trùng khoá với SP có sẵn của kho Dezon: duyệt lần đầu và duyệt lại đều giữ giá của Dezon
	them := func(ct any, ten string, gia, ck any) any {
		m := omap.Of("ma_sp", "ZZ_DZPUB_2", "ten_sp", ten, "cong_ty_id", ct, "nganh", "den", "da_duyet", true, "nguoi_duyet", "zz_sa")
		if gia != nil {
			m.Set("gia_ban_le", gia).Set("ck_dai_ly_pct", ck)
		}
		r, err := db.InsertOne(root, "db_san_pham", m, ns)
		if err != nil {
			t.Fatal(err)
		}
		return r[0].Val("id")
	}
	dzID := them(mainID, "ZZ có sẵn", 500000.0, 30.0)
	srcID = them(c1, "ZZ không giá", nil, nil)
	for i := 0; i < 2; i++ {
		if err := s.dezonPublishRows(ctx, []*omap.Map{doc()}, true); err != nil {
			t.Fatal(err)
		}
		bc = banChep()
		if len(bc) != 1 || jsval.ToString(bc[0].Val("id")) != jsval.ToString(dzID) || bc[0].Val("ten_sp") != "ZZ không giá" ||
			jsval.ToNumber(bc[0].Val("gia_ban_le")) != 500000 || jsval.ToNumber(bc[0].Val("ck_dai_ly_pct")) != 30 {
			t.Fatalf("lần %d: giá SP có sẵn bị đè: %d dòng, giá %v, ck %v", i+1, len(bc), bc[0].Val("gia_ban_le"), bc[0].Val("ck_dai_ly_pct"))
		}
	}

	// xoá SP gốc -> công ty con thấy lại dòng kho Dezon
	copyID = jsval.ToString(dzID)
	if coBanChep(c1) {
		t.Fatal("còn SP gốc: không hiện dòng kho Dezon đã gắn")
	}
	if _, err := db.Remove(root, "db_san_pham", database.Eq("id", srcID), ns); err != nil {
		t.Fatal(err)
	}
	if !coBanChep(c1) {
		t.Fatal("đã xoá SP gốc: dòng kho Dezon phải hiện lại")
	}
}
