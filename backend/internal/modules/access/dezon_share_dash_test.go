package access

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// projectDash: mặc định false (chưa có dòng, dòng cũ không có cột), khoá không gửi = giữ, null = false, sai dạng -> 400.
func TestDezonShareDash(t *testing.T) {
	f := newShareFake()
	s := shareSvc(f)
	bg := context.Background()
	if shareFromRow(nil).dash || shareFromRow(omap.Of("che_do_du_an", "all")).dash {
		t.Fatal("mặc định phải là không hiện ở Bảng điều khiển")
	}
	out, err := s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "all", "projectDash", true))
	if err != nil || out.Val("projectDash") != true || out.Keys()[len(out.Keys())-1] != "projectDash" ||
		f.rows["c1"].Val("hien_bang_dk") != true {
		t.Fatalf("PUT: %v %v", out, err)
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("projects", "all")); out.Val("projectDash") != true {
		t.Fatalf("khoá không gửi phải giữ: %s", js(t, out))
	}
	if sh, err := s.ShareOf(ceilCtx("c1")); err != nil || !sh.ProjectDash {
		t.Fatalf("ShareOf: %+v %v", sh, err)
	}
	if out, _ = s.SetDezonShare(bg, superA, "c1", omap.Of("projectDash", nil)); out.Val("projectDash") != false {
		t.Fatalf("null = mặc định: %s", js(t, out))
	}
	for _, bad := range []any{"true", 1.0, omap.New()} {
		if _, err := s.SetDezonShare(bg, superA, "c1", omap.Of("projectDash", bad)); status(err) != 400 || err.Error() != msgShareDash {
			t.Errorf("%v phải 400: %v", bad, err)
		}
	}
}

// Trần theo loại: trần tắt thì công ty bật cũng không hiện; trần bật thì theo công ty, chưa có dòng = đúng trần.
func TestShareCeilingDash(t *testing.T) {
	for _, c := range []struct{ tran, congTy, want bool }{{false, true, false}, {true, true, true}, {true, false, false}} {
		f := newShareFake()
		f.companies["c1"].Set("phan_loai", "ncc")
		s := shareSvc(f)
		s.SetNewCompanyDefaulter(&ncFake{chiaSe: map[string]any{"ncc": omap.Of("projects", "all", "projectDash", c.tran)}})
		if sh, err := s.ShareOf(ceilCtx("c1")); err != nil || sh.ProjectDash != c.tran {
			t.Fatalf("chưa có dòng = trần %v: %+v %v", c.tran, sh, err)
		}
		if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("projects", "all", "projectDash", c.congTy)); err != nil {
			t.Fatal(err)
		}
		if sh, err := s.ShareOf(ceilCtx("c1")); err != nil || sh.ProjectDash != c.want {
			t.Fatalf("trần %v, công ty %v: %+v %v", c.tran, c.congTy, sh, err)
		}
	}
}

func TestThieuCotBangDK(t *testing.T) {
	for msg, want := range map[string]bool{"column chia_se_dezon.hien_bang_dk does not exist": true,
		`column "is_on_dashboard" does not exist`: true, "column chia_se_dezon.muc_noi does not exist": false, "mất kết nối": false} {
		if got := thieuCotBangDK(errors.New(msg)); got != want {
			t.Errorf("%q = %v", msg, got)
		}
	}
	if thieuCotBangDK(nil) {
		t.Error("nil")
	}
}

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0101): lưu / đọc cột is_on_dashboard; repo nhớ "chưa có cột" thì tắt vẫn lưu được,
// bật thì báo lỗi migration. Dữ liệu thử tiền tố ZZ_, dọn bằng t.Cleanup.
func TestDezonShareDash_DB(t *testing.T) {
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
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var has bool
	if err := pool.QueryRow(bg, `select exists (select 1 from information_schema.columns where table_schema = 'public'
		and table_name = 'dezon_shares' and column_name = 'is_on_dashboard')`).Scan(&has); err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Skip("database thử chưa migrate 0101_dezon_share_dashboard (TEST_DATABASE_URL)")
	}
	s := New(Deps{DB: db})
	main, err := s.shares.MainCompanyID(bg)
	if err != nil {
		t.Fatal(err)
	}
	if main == "" {
		t.Skip("database thử chưa có công ty chính (TEST_DATABASE_URL)")
	}
	clean := func() { _, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_DSDB%'`) }
	clean()
	t.Cleanup(clean)
	var ct string
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_DSDB nhận') returning id::text`).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if out, err := s.SetDezonShare(bg, superA, ct, omap.Of("projectDash", true)); err != nil || out.Val("projectDash") != true {
		t.Fatalf("PUT: %v %v", out, err)
	}
	g, err := s.DezonShare(bg, ct)
	if err != nil || g.Val("share").(*omap.Map).Val("projectDash") != true {
		t.Fatalf("GET đọc lại: %v %v", g, err)
	}
	r := s.shares.(*pgRepo)
	r.noShareDash.Store(true)
	if row, err := r.ShareRow(bg, ct); err != nil || row == nil || row.Has("hien_bang_dk") || !row.Has("muc_noi") {
		t.Fatalf("ShareRow không cột: %v %v", row, err)
	}
	if _, err := s.SetDezonShare(bg, superA, ct, omap.Of("projectDash", true)); err == nil || !strings.HasPrefix(err.Error(), msgShareDashMig) {
		t.Fatalf("bật khi thiếu cột phải lỗi migration: %v", err)
	}
	if _, err := s.SetDezonShare(bg, superA, ct, omap.Of("projects", "all")); err != nil {
		t.Fatalf("lưu khi thiếu cột: %v", err)
	}
}
