package purchasing

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/modules/projects"
	"qspro-backend/internal/modules/takeoff"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// PurchaseOverview trên database thử: giống đọc từng dự án (dòng bóc tách đọc bằng takeoff thật) kể cả khi phải đọc nhiều trang,
// ngày gửi trùng nhau, số thứ tự lộn xộn / trống, mã dự án có ký tự lạ; hai công ty không thấy đơn của nhau.
func TestPurchaseOverviewDB(t *testing.T) {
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
	const pre = "ZZ_PO_OV_"
	no := database.Opt{NoScope: true}
	clean := func() {
		for _, x := range [][2]string{{tblDonCT, "ma_don"}, {tblDxCK, "ma_de_xuat"}, {tblDxTT, "ma_de_xuat"}, {tblDon, "ma_don"},
			{tblDeXuat, "ma_de_xuat"}, {"db_bao_gia", "ma_du_an"}, {"du_an", "ma_da"}, {"cong_ty", "ma"}} {
			if _, err := db.Remove(bg, x[0], x[1]+"=like."+pre+"*", no); err != nil {
				t.Errorf("dọn %s: %v", x[0], err)
			}
		}
	}
	clean()
	t.Cleanup(clean)

	them := func(ctx context.Context, table string, rows ...*omap.Map) {
		t.Helper()
		for _, r := range rows { // từng dòng: các dòng không cùng bộ khoá
			if _, err := db.InsertOne(ctx, table, r); err != nil {
				t.Fatalf("%s: %v", table, err)
			}
		}
	}
	// taoCT: công ty có 4 dự án, mã cuối chứa ký tự đặc biệt của bộ lọc
	taoCT := func(ten string) (context.Context, []string) {
		t.Helper()
		rows, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", pre+ten, "ma", pre+ten), no)
		if err != nil || len(rows) != 1 {
			t.Fatalf("tạo công ty: %v", err)
		}
		ctx := tenant.With(bg, tenant.Ctx{UID: 0, Role: "admin", CongTyID: rows[0].Val("id")})
		das := []string{pre + ten + "_1", pre + ten + "_2", pre + ten + "_3", pre + ten + `_4 "a\b", (c)&d+e`}
		for i, da := range das {
			them(ctx, "du_an", omap.Of("ma_da", da, "ten_du_an", da))
			for j := range 5 {
				ma := fmt.Sprintf("%s%s_MH_%d_%d", pre, ten, i, j)
				// ngày trùng theo cặp, có phần lẻ giây
				ngay := fmt.Sprintf("2026-01-0%dT08:00:00.%d+07:00", i%2+1, j/2*5)
				them(ctx, tblDon, omap.Of("ma_don", ma, "ma_du_an", da, "nha_cung_cap", "NCC X", "tong_truoc_vat", 100.0, "vat", 8.0,
					"tong_cong", 108.0, "trang_thai", ttChoDuyet, "ngay_gui", ngay))
				for n, sp := range []string{"A-1", "B-1", "A-1"} {
					them(ctx, tblDonCT, omap.Of("ma_don", ma, "ma_sp", sp, "ten_sp", fmt.Sprintf("Đèn %d", n), "so_luong", 1.0, "don_gia", 50.0,
						"thanh_tien", 50.0, "sort_no", float64((7-n)%3)))
				}
				them(ctx, tblDonCT, omap.Of("ma_don", ma, "ten_sp", "Không số thứ tự", "sort_no", nil))
			}
			for j, loai := range []string{"ck", "tt", "tt"} {
				ma := fmt.Sprintf("%s%s_DX_%d_%d", pre, ten, i, j)
				them(ctx, tblDeXuat, omap.Of("ma_de_xuat", ma, "loai", loai, "ma_du_an", da, "nha_cung_cap", []string{"NCC Y", "NCC X", "NCC Z"}[j],
					"tong_goc", 432.0, "tong_de_xuat", 432.0, "tong_cong", 432.0, "trang_thai", ttChoDuyet, "ngay_gui", "2026-01-01T00:00:00Z"))
				for n := range 2 {
					if loai == "ck" {
						them(ctx, tblDxCK, omap.Of("ma_de_xuat", ma, "ma_sp", "A-1", "ten_sp", "Đèn", "so_luong", 1.0, "don_gia_goc", 60.0,
							"don_gia", 50.0, "thanh_tien", 50.0, "sort_no", float64(1-n)))
					} else {
						them(ctx, tblDxTT, omap.Of("ma_de_xuat", ma, "ten_sp", fmt.Sprintf("Đợt %d", n+1), "ty_le_pct", 50.0, "thanh_tien", 216.0,
							"sort_no", float64(1-n)))
					}
				}
			}
			if i > 0 { // dự án 1 không có dòng bóc tách
				them(ctx, "db_bao_gia", omap.Of("ma_du_an", da, "ma_sp", "A-1", "ten_sp", "Đèn", "nha_cung_cap", "NCC Y", "sort_no", 1.0, "extra", omap.New()))
			}
			if i == 3 {
				them(ctx, "db_bao_gia", omap.Of("ma_du_an", da, "ten_sp", "Đèn 1", "thuong_hieu", "NCC Z", "sort_no", 2.0, "extra", omap.Of("ctId", "ct-c")))
			}
		}
		return ctx, das
	}
	ctxA, dasA := taoCT("A")
	ctxB, dasB := taoCT("B")
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	tk, pj := takeoff.New(takeoff.Deps{DB: db}), projects.New(projects.Deps{DB: db})
	svc := func(acc contracts.AccessChecker, trang int) *Service {
		s, _, _, _ := unitSvc(&fakeRepo{}, "")
		s.repo, s.access, s.catalog, s.works, s.lines = &pgRepo{db: db, trang: trang}, acc, ownerCatalog, ownerWorks, tk
		s.projs = pj
		return s
	}
	for ten, acc := range map[string]contracts.AccessChecker{"đủ quyền": itemAccess{}, "ẩn von": itemAccess{hidden: "von"},
		"luật người tạo": ownerAccess{}, "luật nhà cung cấp": nccAccess{r: nccOnlyRules{}}} {
		for _, trang := range []int{0, 3, 20} { // 20 = đúng số đơn của công ty (trang cuối đầy)
			raw := soVoiTungDuAn(t, ctxA, svc(acc, trang), a, dasA)
			if strings.Contains(raw, pre+"B_") {
				t.Errorf("%s: công ty A thấy đơn / phiếu của công ty B", ten)
			}
			if n := strings.Count(raw, `"tenBanNhap":`); n != 4 || !strings.HasSuffix(raw, `"soDuAn":4}`) {
				t.Errorf("%s: %d dự án, mong 4: %s", ten, n, raw[max(0, len(raw)-200):])
			}
			if n := strings.Count(raw, `"maDon"`); n != 20 {
				t.Errorf("%s, trang %d: %d đơn, mong 20", ten, trang, n)
			}
			if ten == "luật người tạo" && (!strings.Contains(raw, `"_an"`) || !strings.Contains(raw, `"total":432`)) {
				t.Errorf("dữ liệu mẫu phải có cả phần ẩn lẫn phần thấy: %s", raw)
			}
		}
	}
	if raw := soVoiTungDuAn(t, ctxB, svc(itemAccess{}, 0), a, dasB); strings.Contains(raw, pre+"A_") {
		t.Error("công ty B thấy đơn / phiếu của công ty A")
	}
	// dòng bóc tách: hỏi mã dự án của công ty khác -> không trả dòng nào
	if ls, err := (&pgRepo{db: db}).LinesOfProjects(ctxB, append([]string{dasB[3]}, dasA...)); err != nil || len(ls) != 2 {
		t.Errorf("dòng bóc tách qua công ty: %d dòng, %v", len(ls), err)
	}
	// tài khoản chưa có công ty -> lỗi, không rơi về mọi công ty
	if _, err := svc(itemAccess{}, 0).PurchaseOverview(tenant.With(bg, tenant.Ctx{UID: 0, Role: "staff"}), a); err == nil {
		t.Error("tài khoản không công ty phải bị từ chối")
	}

	// dữ liệu có sẵn của các công ty thật trong database thử
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Filter: "ma=not.like." + pre + "*", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, ct := range cts {
		ctx := tenant.With(bg, tenant.Ctx{UID: 0, Role: "admin", CongTyID: ct.Val("id")})
		co, das := map[string]bool{"": true}, []string{}
		for _, tb := range []string{tblDon, tblDeXuat} {
			rows, err := db.Select(ctx, tb, database.SelectOpt{Select: "ma_du_an"})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rows {
				if da := jsval.S(r.Val("ma_du_an")); !co[da] {
					co[da] = true
					das = append(das, da)
				}
			}
		}
		soVoiTungDuAn(t, ctx, svc(ownerAccess{}, 7), a, das)
		soVoiTungDuAn(t, ctx, svc(itemAccess{}, 0), a, das)
	}
}
