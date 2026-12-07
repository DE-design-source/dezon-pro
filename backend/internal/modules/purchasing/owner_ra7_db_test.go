package purchasing

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/tenant"
)

// ProjectExists trên database thử (chỉ đọc): dự án có sẵn của công ty -> true; mã không có -> false; dự án của công ty khác -> false
// (phạm vi công ty của du_an).
func TestProjectExistsDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	bg := context.Background()
	ps, err := db.Select(bg, "du_an", database.SelectOpt{Select: "ma_da,cong_ty_id", Filter: "cong_ty_id=not.is.null", Limit: 1, NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) == 0 {
		t.Fatal("database thử không có dự án nào thuộc công ty")
	}
	ma, ct := ps[0].Val("ma_da"), ps[0].Val("cong_ty_id")
	repo := newPgRepo(db)
	ctx := tenant.With(bg, tenant.Ctx{UID: 0, Role: "admin", CongTyID: ct})
	if ok, err := repo.ProjectExists(ctx, ma); err != nil || !ok {
		t.Errorf("dự án %v có sẵn: ok=%v err=%v", ma, ok, err)
	}
	if ok, err := repo.ProjectExists(ctx, "ZZ_RA7_khong_co"); err != nil || ok {
		t.Errorf("mã không có: ok=%v err=%v", ok, err)
	}
	khac, err := db.Select(bg, "du_an", database.SelectOpt{Select: "cong_ty_id",
		Filter: "cong_ty_id=not.is.null&cong_ty_id=neq." + jsval.EncodeURIComponent(ct), Limit: 1, NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(khac) == 0 {
		return
	}
	ctx2 := tenant.With(bg, tenant.Ctx{UID: 0, Role: "admin", CongTyID: khac[0].Val("cong_ty_id")})
	if ok, err := repo.ProjectExists(ctx2, ma); err != nil || ok {
		t.Errorf("dự án của công ty khác phải không thấy: ok=%v err=%v", ok, err)
	}
}
