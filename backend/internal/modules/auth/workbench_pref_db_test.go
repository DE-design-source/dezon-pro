package auth

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// TestConcurrentPreferencesDB: cùng một tài khoản (cùng hàng users) ghi hai key khác nhau đồng thời,
// sau đó xoá một key và giữ key còn lại; kiểm tương thích key QS cũ.
func TestConcurrentPreferencesDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("chỉ chạy trên qspro_gotest hoặc qspro_workbench_test")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := fmt.Sprintf("zz-pref-%d", time.Now().UnixNano())
	var id string
	err = pool.QueryRow(ctx, `insert into users(username,password_hash,role,is_active) values ($1,'x','staff',true) returning id::text`, tag).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `delete from users where id=$1::uuid`, id) })
	repo := NewRepository(db).(*pgRepo)
	wb := func(i int) *omap.Map {
		return omap.Of("version", float64(1), "hidden", []any{}, "order", []any{"tasks"})
	}
	for i := 0; i < 4; i++ {
		quick := fmt.Sprintf("bộ nhanh %d", i)
		var wg sync.WaitGroup
		errs := make(chan error, 2)
		for _, v := range []struct {
			k string
			v any
		}{{"tkQuick", quick}, {"workbench", wb(i)}} {
			wg.Add(1)
			go func(k string, v any) {
				defer wg.Done()
				_, e := repo.SetPref(ctx, id, k, v)
				errs <- e
			}(v.k, v.v)
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			if e != nil {
				t.Fatal(e)
			}
		}
		prefs, err := repo.SetPref(ctx, id, "tkCols", []any{"a"})
		if err != nil {
			t.Fatal(err)
		}
		if js := prefs.Val("tkQuick"); js != quick {
			t.Fatalf("mất tkQuick: %v", prefs)
		}
		if prefs.Val("workbench") == nil || prefs.Val("tkCols") == nil {
			t.Fatalf("mất key sau ghi đồng thời: %v", prefs)
		}
	}
	prefs, err := repo.SetPref(ctx, id, "tkCols", nil)
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Has("tkCols") || !prefs.Has("workbench") || !prefs.Has("tkQuick") {
		t.Fatalf("mất key khi xoá một key: %v", prefs)
	}
	prefs, err = repo.SetPref(ctx, id, "workbench", nil)
	if err != nil || prefs.Has("workbench") || !prefs.Has("tkQuick") {
		t.Fatalf("xoá workbench giữ key QS: %v, %v", prefs, err)
	}
}
