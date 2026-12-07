package purchasing

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/modules/projects"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// RA8: dự án đã xoá -> phiếu TT ẩn (bt.mat, đợt 8). Nhưng CreateProject nhận maDA do client gửi, mã dự án đã xoá dùng lại được:
// A (staff có luật với b, quyền tạo dự án) tạo lại dự án cùng mã -> dự án còn, không dòng. Đã đóng: dự án không có dòng bóc tách nào
// luôn coi như mất (btOf không hỏi dự án còn không), phiếu TT cũ vẫn ẩn tổng.
func TestRA8TaoLaiDuAnLoTT(t *testing.T) {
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
	const ma, maTT = "ZZ_RA8_DA", "ZZ_RA8_TT"
	us, err := db.Select(bg, "users", database.SelectOpt{Filter: database.Eq("username", "admin") + "&cong_ty_id=not.is.null", Limit: 1, NoScope: true})
	if err != nil || len(us) == 0 {
		t.Fatalf("database thử không có tài khoản admin thuộc công ty: %v", err)
	}
	ctx := tenant.With(bg, tenant.Ctx{UID: us[0].Val("id"), Role: "admin", CongTyID: us[0].Val("cong_ty_id")})
	clean := func() {
		_, _ = db.Remove(ctx, tblDxTT, database.Eq("ma_de_xuat", maTT))
		_, _ = db.Remove(ctx, tblDeXuat, database.Eq("ma_de_xuat", maTT))
		_, _ = db.Remove(ctx, "du_an", database.Eq("ma_da", ma))
	}
	clean()
	t.Cleanup(clean)
	prj := projects.New(projects.Deps{DB: db})
	repo := newPgRepo(db)

	// dự án có dòng B-1 của b (A bị bỏ xem %CK của b), phiếu TT NCC X = 432 (gồm giá B-1)
	if _, err := prj.CreateProject(ctx, omap.Of("maDA", ma, "ten", "ZZ_RA8 gốc")); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertProposal(ctx, omap.Of("ma_de_xuat", maTT, "loai", "tt", "ma_du_an", ma, "nha_cung_cap", "NCC X",
		"so_dong", 1.0, "tong_goc", 432.0, "tong_de_xuat", 432.0, "tong_cong", 432.0, "trang_thai", ttChoDuyet)); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertProposalItems(ctx, tblDxTT, []*omap.Map{omap.Of("ma_de_xuat", maTT, "sort_no", 0.0, "ten_sp", "Đợt 1",
		"ty_le_pct", 100.0, "thanh_tien", 432.0)}); err != nil {
		t.Fatal(err)
	}
	lines := fakeLines{ma: {btLine("B-1", "Bồn cầu", "Cái", "NCC X", nil)}}
	s, _ := btSvc(repo, lines)
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	doc := func(buoc string) {
		t.Helper()
		r, err := reg.Call(ctx, "getDeXuatList", a, ma)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range r.([]any) {
			if m := x.(*omap.Map); m.Val("ma") == maTT && (!m.Has("an") || m.Val("total") != 0.0) {
				t.Errorf("%s: LỘ tổng phiếu TT (gồm giá B-1 của b): total=%v", buoc, m.Val("total"))
			}
		}
	}
	doc("1. dự án còn, có dòng của b")

	// 2. admin (không luật) xoá dự án: dòng bóc tách mất, phiếu TT còn -> bt.mat
	if _, err := prj.DeleteProject(ctx, ma); err != nil {
		t.Fatal(err)
	}
	delete(lines, ma)
	s.lines = lines
	doc("2. dự án đã xoá")

	// 3. A tạo lại dự án cùng mã (POST /projects {maDA}) -> ProjectExists = true, không dòng
	if _, err := prj.CreateProject(ctx, omap.Of("maDA", ma, "ten", "ZZ_RA8 tạo lại")); err != nil {
		t.Fatalf("tạo lại dự án cùng mã: %v", err)
	}
	s2, _ := btSvc(repo, fakeLines{})
	reg = rpc.NewRegistry()
	s2.RegisterRPC(reg)
	doc("3. A tạo lại dự án cùng mã")
}
