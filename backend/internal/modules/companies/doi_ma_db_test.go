package companies

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Chỉ bản Go (2026-12-10): super đổi mã công ty trên database thật; công ty chính (la_cong_ty_chinh, migration 0087) không xoá được
// và vẫn là công ty chính sau khi đổi mã. Phần đụng công ty chính chạy trong transaction rồi huỷ, không để lại thay đổi.
func TestDoiMaCongTyDB(t *testing.T) {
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
			"delete from audit_logs where username like 'zz_doima%' or company_id in (select id from companies where code like 'zz-doima%')",
			"delete from users where username like 'zz_doima%' or company_id in (select id from companies where code like 'zz-doima%')",
			"delete from companies where code like 'zz-doima%'",
		} {
			if _, err := pool.Exec(bg, q); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	doc := func(ctx context.Context, filter string) []*omap.Map {
		t.Helper()
		rows, err := db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ma,la_cong_ty_chinh", Filter: filter, NoScope: true})
		if err != nil {
			t.Fatalf("đọc cong_ty %s: %v", filter, err)
		}
		return rows
	}
	chinh := doc(bg, "la_cong_ty_chinh=is.true")
	if len(chinh) != 1 {
		t.Fatalf("database thử cần đúng 1 công ty chính (la_cong_ty_chinh), có %d", len(chinh))
	}
	chinhID, chinhMa := chinh[0].Val("id"), chinh[0].Val("ma")
	ctx := tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: chinhID})
	SA := &actor.Actor{UID: nil, U: "zz_doima_actor", R: "super", CT: chinhID}

	usersSvc := users.New(users.Deps{DB: db})
	s := New(Deps{DB: db, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc})
	usersSvc.SetCompanyReader(s)

	mot, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_doima Một", "ma", "zz-doima-mot"), no)
	if err != nil {
		t.Fatal(err)
	}
	motID := mot[0].Val("id")
	if _, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_doima Hai", "ma", "zz-doima-hai"), no); err != nil {
		t.Fatal(err)
	}

	// đổi mã thành công: chuẩn hoá như lúc tạo, nhật ký ghi mã cũ -> mới vào công ty đích
	out, err := s.UpdateCongTy(ctx, SA, motID, omap.Of("ma", " ZZ Doima Ba "))
	if err != nil {
		t.Fatal(err)
	}
	if out.Val("ma") != "zz-doima-ba" {
		t.Errorf("kết quả trả mã %v", out.Val("ma"))
	}
	if r := doc(bg, database.Eq("id", motID)); len(r) != 1 || r[0].Val("ma") != "zz-doima-ba" {
		t.Errorf("mã trong database: %s", js(t, r))
	}
	au, err := db.Select(bg, "audit_log", database.SelectOpt{Select: "detail,cong_ty_id",
		Filter: database.Eq("username", "zz_doima_actor") + "&" + database.Eq("action", "update_company"), NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(au) != 1 || !strings.Contains(js(t, au[0].Val("detail")), "đổi mã zz-doima-mot -> zz-doima-ba") || js(t, au[0].Val("cong_ty_id")) != js(t, motID) {
		t.Errorf("nhật ký đổi mã: %s", js(t, au))
	}

	// trùng công ty khác, mã trống: không ghi
	if _, err := s.UpdateCongTy(ctx, SA, motID, omap.Of("ma", "zz-doima-hai")); err == nil || err.Error() != `Mã công ty "zz-doima-hai" đã tồn tại` {
		t.Errorf("muốn lỗi trùng mã, được %v", err)
	}
	if _, err := s.UpdateCongTy(ctx, SA, motID, omap.Of("ma", " ! ")); err == nil || err.Error() != "Mã công ty không được để trống." {
		t.Errorf("muốn lỗi mã trống, được %v", err)
	}
	if r := doc(bg, database.Eq("id", motID)); len(r) != 1 || r[0].Val("ma") != "zz-doima-ba" {
		t.Errorf("bị từ chối thì mã giữ nguyên: %s", js(t, r))
	}

	// admin của công ty gửi "ma": bỏ qua
	admin := &actor.Actor{UID: nil, U: "zz_doima_admin", R: "admin", CT: motID}
	actx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: motID})
	if _, err := s.UpdateCongTy(actx, admin, motID, omap.Of("ma", "zz-doima-bon", "sdt", "0909")); err != nil {
		t.Fatal(err)
	}
	if r := doc(bg, database.Eq("id", motID)); len(r) != 1 || r[0].Val("ma") != "zz-doima-ba" {
		t.Errorf("admin không đổi được mã: %s", js(t, r))
	}

	// Công ty chính: đổi mã vẫn là công ty chính; xoá bị từ chối. Mọi thứ trong transaction này bị huỷ ở cuối.
	errHuy := errors.New("ZZ_doima huỷ transaction")
	err = db.Tx(ctx, func(ctx context.Context) error {
		if _, err := s.UpdateCongTy(ctx, SA, chinhID, omap.Of("ma", "zz-doima-chinh")); err != nil {
			return err
		}
		if r := doc(ctx, "la_cong_ty_chinh=is.true"); len(r) != 1 || js(t, r[0].Val("id")) != js(t, chinhID) || r[0].Val("ma") != "zz-doima-chinh" {
			t.Errorf("đổi mã xong vẫn phải là công ty chính: %s", js(t, r))
		}
		if _, err := s.DeleteCongTy(ctx, SA, chinhID); err == nil || err.Error() != msgCongTyChinh {
			t.Errorf("muốn %q, được %v", msgCongTyChinh, err)
		}
		if r := doc(ctx, database.Eq("id", chinhID)); len(r) != 1 {
			t.Error("bị từ chối thì công ty chính phải còn")
		}
		return errHuy
	})
	if !errors.Is(err, errHuy) {
		t.Fatalf("transaction thử: %v", err)
	}
	if r := doc(bg, "la_cong_ty_chinh=is.true"); len(r) != 1 || r[0].Val("ma") != chinhMa {
		t.Errorf("sau khi huỷ, công ty chính phải giữ mã cũ %v: %s", chinhMa, js(t, r))
	}
}
