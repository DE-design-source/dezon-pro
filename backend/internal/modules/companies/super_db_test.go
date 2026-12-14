package companies

import (
	"context"
	"os"
	"strings"
	"testing"

	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Chỉ bản Go (2026-12-10): công ty còn tài khoản super thì không xoá được (kiểm trong transaction, không xoá gì);
// đổi tài khoản đó sang admin thì xoá được, và nhật ký delete_company ghi vào công ty vừa xoá.
func TestDeleteCongTyCoSuperDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "/qspro_gotest") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close) // đăng ký trước sweep: Cleanup chạy ngược thứ tự nên dọn xong mới đóng
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	sweep := func() {
		for _, q := range []string{
			"delete from audit_logs where username like 'zz_cosup%' or company_id in (select id from companies where code like 'zz-cosup%')",
			"delete from users where username like 'zz_cosup%' or company_id in (select id from companies where code like 'zz-cosup%')",
			"delete from companies where code like 'zz-cosup%'",
		} {
			if _, err := pool.Exec(bg, q); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	dem := func(table, filter string) int {
		t.Helper()
		rows, err := db.Select(bg, table, database.SelectOpt{Select: "id", Filter: filter, NoScope: true})
		if err != nil {
			t.Fatalf("đọc %s %s: %v", table, filter, err)
		}
		return len(rows)
	}
	dz, err := db.Select(bg, "cong_ty", database.SelectOpt{Filter: database.Eq("ma", "dezon"), Limit: 1, NoScope: true})
	if err != nil || len(dz) == 0 {
		t.Fatalf("không đọc được công ty dezon: %v", err)
	}
	ctx := tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: dz[0].Val("id")})
	SA := &actor.Actor{UID: nil, U: "zz_cosup_actor", R: "super", CT: dz[0].Val("id")}

	c, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_cosup Một", "ma", "zz-cosup-mot"), no)
	if err != nil {
		t.Fatal(err)
	}
	ctID := c[0].Val("id")
	u, err := db.InsertOne(bg, "users", omap.Of("username", "zz_cosup_sa", "password_hash", "x", "role", "super", "cong_ty_id", ctID), no)
	if err != nil {
		t.Fatal(err)
	}
	uid := u[0].Val("id")

	usersSvc := users.New(users.Deps{DB: db})
	s := New(Deps{DB: db, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc})
	usersSvc.SetCompanyReader(s)

	if _, err := s.DeleteCongTy(ctx, SA, ctID); err == nil || err.Error() != msgCoSuper {
		t.Fatalf("muốn %q, được %v", msgCoSuper, err)
	}
	if dem("cong_ty", database.Eq("id", ctID)) != 1 || dem("users", database.Eq("id", uid)) != 1 {
		t.Fatal("bị chặn thì công ty và tài khoản phải còn nguyên")
	}
	if dem("audit_log", database.Eq("username", "zz_cosup_actor")) != 0 {
		t.Error("bị chặn thì không ghi nhật ký")
	}

	if _, err := db.Update(bg, "users", database.Eq("id", uid), omap.Of("role", "admin"), no); err != nil {
		t.Fatal(err)
	}
	r, err := s.DeleteCongTy(ctx, SA, ctID)
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, r); got != `{"ok":true,"ten":"ZZ_cosup Một"}` {
		t.Errorf("kết quả %s", got)
	}
	if dem("cong_ty", database.Eq("id", ctID)) != 0 || dem("users", database.Eq("id", uid)) != 0 {
		t.Error("không còn super thì phải xoá được công ty và tài khoản")
	}
	// nhật ký ghi vào công ty vừa xoá, không vào công ty đang làm việc của super (dezon)
	f := database.Eq("username", "zz_cosup_actor") + "&" + database.Eq("action", "delete_company")
	if dem("audit_log", f+"&"+database.Eq("cong_ty_id", ctID)) != 1 || dem("audit_log", f) != 1 {
		t.Error("nhật ký delete_company phải có 1 dòng, cong_ty_id = công ty vừa xoá")
	}
}
