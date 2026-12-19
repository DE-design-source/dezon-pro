package access

import (
	"context"
	"errors"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Trên qspro_gotest (TEST_DATABASE_URL): SetCompanyCeiling không cần ngữ cảnh công ty trong ctx; chạy trong Tx của ctx
// (công ty vừa thêm trong cùng Tx thấy được, Tx huỷ thì dòng trần cũng mất); ngoài Tx thì ghi thật và CompanyAccess đọc lại đúng.
func TestSetCompanyCeiling_DB(t *testing.T) {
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
	clean := func() {
		_, _ = pool.Exec(bg, `delete from access_grants where company_id in (select id from companies where name like 'ZZ_ceiling_%')`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ_ceiling_%'`)
	}
	clean()
	t.Cleanup(clean)
	s := New(Deps{DB: db})

	// trong Tx: công ty vừa thêm, đặt trần, đọc lại trong Tx; huỷ Tx -> không còn gì
	errRollback := errors.New("huỷ")
	var txID string
	err = db.Tx(bg, func(ctx context.Context) error {
		ct, err := first(db.InsertOne(ctx, "cong_ty", omap.Of("ten", "ZZ_ceiling_tx"), database.Opt{NoScope: true}))
		if err != nil || ct == nil {
			return errors.Join(errors.New("thêm công ty"), err)
		}
		txID = jsval.Str(ct.Val("id"))
		if err := s.SetCompanyCeiling(ctx, txID, g("qs.boc:view,edit")); err != nil {
			return err
		}
		out, err := s.CompanyAccess(ctx, txID)
		if err != nil {
			return err
		}
		if got, _ := omap.MarshalString(out.Val("grants")); got != `{"qs":{"boc":["view","edit"]}}` {
			t.Errorf("trong Tx: grants = %s", got)
		}
		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("Tx: %v", err)
	}
	var n int
	if err := pool.QueryRow(bg, `select count(*) from access_grants where company_id::text = $1`, txID).Scan(&n); err != nil || n != 0 {
		t.Errorf("huỷ Tx phải mất dòng trần: %d %v", n, err)
	}

	// ngoài Tx
	ct, err := first(db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_ceiling_ct"), database.Opt{NoScope: true}))
	if err != nil || ct == nil {
		t.Fatalf("thêm công ty: %v", err)
	}
	id := jsval.Str(ct.Val("id"))
	if err := s.SetCompanyCeiling(bg, id, nil); err != nil {
		t.Fatal(err)
	}
	if out, err := s.CompanyAccess(bg, id); err != nil || out.Val("grants") != nil {
		t.Fatalf("nil không ghi: %v %v", out, err)
	}
	if err := s.SetCompanyCeiling(bg, id, g("qs.boc:view;chat.main:view")); err != nil {
		t.Fatal(err)
	}
	out, err := s.CompanyAccess(bg, id)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := omap.MarshalString(out.Val("grants")); got != `{"qs":{"boc":["view"]},"chat":{"main":["view"]}}` {
		t.Errorf("grants = %s", got)
	}
	row, err := s.repo.GrantRow(bg, id, "")
	if err != nil || row == nil || row.Val("nguoi_cap") != nil || row.Val("nguoi_sua") != "he-thong" {
		t.Errorf("dòng trần: %v %v", row, err)
	}
	if err := s.SetCompanyCeiling(bg, id, g("khong-co.x:view")); err == nil {
		t.Error("grants sai phải lỗi")
	}
	if got, _ := omap.MarshalString(mustAccess(t, s, id).Val("grants")); got != `{"qs":{"boc":["view"]},"chat":{"main":["view"]}}` {
		t.Errorf("grants sai không được ghi đè: %s", got)
	}
}

func mustAccess(t *testing.T, s *Service, id string) *omap.Map {
	t.Helper()
	out, err := s.CompanyAccess(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
