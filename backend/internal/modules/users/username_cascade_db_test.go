package users

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// dbShownSpy: listener ghi lời gọi; lúc được gọi kiểm dòng users đã mang tên mới (đọc trong cùng transaction).
type dbShownSpy struct {
	s     *Service
	calls []string
	seen  []bool
	err   error
}

func (d *dbShownSpy) UserRenamed(ctx context.Context, ct any, username, oldName, newName string) error {
	rows, err := d.s.repo.UsersByUsername(ctx, username)
	d.seen = append(d.seen, err == nil && len(rows) == 1)
	d.calls = append(d.calls, fmt.Sprintf("%v|%s|%s|%s", ct, username, oldName, newName))
	return d.err
}

// TestCascadeUsernameShownNameDB: đường companies đổi mã (đổi tên dòng users rồi CascadeUsername, cùng transaction) - tài
// khoản chưa có họ tên thì listener được gọi (thấy dòng users tên mới), có họ tên thì không; listener lỗi -> huỷ cả tên đã đổi.
func TestCascadeUsernameShownNameDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close) // đăng ký trước nên đóng SAU bước dọn dữ liệu (Cleanup chạy ngược thứ tự)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tag := fmt.Sprintf("zz_shown_%d", time.Now().UnixNano())
	code := strings.ReplaceAll(tag, "_", "-")
	t.Cleanup(func() {
		for _, q := range []string{
			"delete from users where username like $1 || '%'",
			"delete from companies where code like replace($1, '_', '-') || '%'",
		} {
			if _, err := pool.Exec(ctx, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	})
	var ct string
	if err := pool.QueryRow(ctx, "insert into companies(name, code) values ($1, $2) returning id::text", "ZZ_SHOWN", code).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	mk := func(name, hoTen string) string {
		var id string
		if err := pool.QueryRow(ctx, "insert into users(username, password_hash, company_id, role, is_active, full_name) values ($1, 'x', $2, 'staff', true, $3) returning id::text",
			name, ct, hoTen).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	stored := func(id string) string {
		var n string
		if err := pool.QueryRow(ctx, "select username from users where id = $1", id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	s := New(Deps{DB: db})
	spy := &dbShownSpy{s: s}
	s.SetRenameListener(spy)
	doi := func(id, oldName, newName string) error {
		return db.Tx(ctx, func(ctx context.Context) error {
			if _, err := s.repo.UpdateUser(ctx, id, omap.Of("username", newName)); err != nil {
				return err
			}
			return s.CascadeUsername(ctx, ct, oldName, newName)
		})
	}

	a := mk(tag+"_a.x", "")
	if err := doi(a, tag+"_a.x", tag+"_a.y"); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%s|%s_a.y|%s_a.x|%s_a.y", ct, tag, tag, tag)
	if fmt.Sprint(spy.calls) != "["+want+"]" || fmt.Sprint(spy.seen) != "[true]" {
		t.Errorf("chưa có họ tên: gọi %v (thấy tên mới %v), muốn [%s]", spy.calls, spy.seen, want)
	}

	spy.calls, spy.seen = nil, nil
	b := mk(tag+"_b.x", "Bình")
	if err := doi(b, tag+"_b.x", tag+"_b.y"); err != nil || len(spy.calls) != 0 {
		t.Errorf("có họ tên: lỗi %v, gọi %v", err, spy.calls)
	}

	spy.err = errors.New("boom")
	c := mk(tag+"_c.x", " ")
	if err := doi(c, tag+"_c.x", tag+"_c.y"); !errors.Is(err, spy.err) {
		t.Errorf("listener lỗi: %v, muốn boom", err)
	}
	if got := stored(c); got != tag+"_c.x" {
		t.Errorf("listener lỗi mà tên vẫn đổi: %q", got)
	}
}
