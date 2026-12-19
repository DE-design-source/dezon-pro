package companies

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/auth"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// TestRegisterDB (migration 0092): đăng ký tạo công ty chờ duyệt + tài khoản admin trong 1 transaction; tạo tài khoản lỗi thì không còn
// công ty mồ côi; tài khoản chưa đăng nhập được tới khi super duyệt; người duyệt thành người phụ trách.
func TestRegisterDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	var ready bool
	if err := pool.QueryRow(bg, `select exists (select 1 from information_schema.columns
		where table_name = 'companies' and column_name = 'registration_status')`).Scan(&ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Skip("database thử ở TEST_DATABASE_URL chưa migrate 0092_company_registration")
	}
	tag := fmt.Sprintf("zz-dk-%d", time.Now().UnixNano()%1e9)
	sweep := func() {
		for _, q := range []string{
			"delete from audit_logs where company_id in (select id from companies where code like $1 || '%')",
			"delete from user_sessions where user_id in (select u.id from users u join companies c on c.id = u.company_id where c.code like $1 || '%')",
			"delete from users where company_id in (select id from companies where code like $1 || '%')",
			"delete from companies where code like $1 || '%'",
		} {
			if _, err := pool.Exec(bg, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	}
	t.Cleanup(sweep)

	usersSvc := users.New(users.Deps{DB: db})
	s := New(Deps{DB: db, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc})
	usersSvc.SetCompanyReader(s)
	authSvc := auth.New(auth.Deps{DB: db, Cfg: &config.Config{AuthSecret: "zz-test-secret"}, Users: usersSvc, UserFormatter: usersSvc,
		Auditor: usersSvc, Companies: s})

	body := func(ma, user string) *omap.Map {
		return omap.Of("phanLoai", "thiet-ke", "ten", "ZZ Đăng ký "+ma, "ma", ma, "email", "zz@dk.vn", "sdt", "0909123456",
			"hoTen", "ZZ Khách", "username", user, "password", "matkhau1")
	}
	dem := func(q string) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(bg, q, tag).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// tạo tài khoản lỗi (tên có dấu) -> huỷ cả công ty
	if _, err := s.Register(bg, body(tag+"-loi", "chủ")); err == nil {
		t.Fatal("tên đăng nhập sai mà đăng ký vẫn được")
	}
	if n := dem("select count(*)::int from companies where code like $1 || '%'"); n != 0 {
		t.Fatalf("tạo tài khoản lỗi mà còn %d công ty", n)
	}

	out, err := s.Register(bg, body(tag, "chu"))
	if err != nil {
		t.Fatal(err)
	}
	user := "chu." + tag
	if js(t, out) != `{"username":"`+user+`","choDuyet":true}` {
		t.Errorf("kết quả %s", js(t, out))
	}
	var active bool
	var status, kh, loai, role, hash string
	if err := pool.QueryRow(bg, `select c.is_active, c.registration_status, c.registrant_name, c.company_type, u.role, u.password_hash
		from companies c join users u on u.company_id = c.id where c.code = $1 and u.username = $2`, tag, user).
		Scan(&active, &status, &kh, &loai, &role, &hash); err != nil {
		t.Fatal(err)
	}
	if active || status != "pending" || kh != "ZZ Khách" || loai != "thiet-ke" || role != "admin" || !strings.HasPrefix(hash, "$2") {
		t.Errorf("dòng ghi: active=%v status=%s kh=%s loai=%s role=%s hash=%.4s", active, status, kh, loai, role, hash)
	}
	if _, err := s.Register(bg, body(tag, "khac")); err == nil || statusOf(err) != 409 {
		t.Errorf("trùng mã: %v", err)
	}

	// chờ duyệt: không đăng nhập được, không mở phiên
	if _, err := authSvc.Login(bg, user, "matkhau1"); err == nil || err.Error() != "Đăng ký đang chờ Dezon duyệt" {
		t.Errorf("đăng nhập khi chờ duyệt: %v", err)
	}
	if n := dem("select count(*)::int from user_sessions s join users u on u.id = s.user_id join companies c on c.id = u.company_id where c.code = $1"); n != 0 {
		t.Errorf("chờ duyệt mà có %d phiên", n)
	}

	var ctID string
	if err := pool.QueryRow(bg, "select id::text from companies where code = $1", tag).Scan(&ctID); err != nil {
		t.Fatal(err)
	}
	sa := &actor.Actor{U: "admin", R: "super"}
	if _, err := s.ApproveCongTy(bg, &actor.Actor{U: user, R: "admin", CT: ctID}, ctID); err == nil || statusOf(err) != 403 {
		t.Errorf("admin tự duyệt: %v", err)
	}
	ct, err := s.ApproveCongTy(bg, sa, ctID)
	if err != nil {
		t.Fatal(err)
	}
	if ct.Val("active") != true || ct.Val("trangThaiDk") != "approved" || ct.Val("nguoiPhuTrach") != "admin" ||
		!jsval.Truthy(ct.Val("duyetLuc")) || ct.Val("khachHang") != "ZZ Khách" {
		t.Errorf("sau duyệt: %s", js(t, ct))
	}
	if _, err := s.RejectCongTy(bg, sa, ctID); err == nil || statusOf(err) != 409 {
		t.Errorf("từ chối công ty đã duyệt: %v", err)
	}
	if r, err := authSvc.Login(bg, user, "matkhau1"); err != nil || !jsval.Truthy(r.Val("token")) {
		t.Errorf("đăng nhập sau duyệt: %v", err)
	}
	ds, err := s.ListCongTyDk(bg, sa)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range ds {
		if m := jsval.AsMap(x); m.Val("id") == ctID {
			found = m.Val("trangThaiDk") == "approved" && m.Val("soUser") == float64(1) && m.Val("khachHang") == "ZZ Khách"
		}
	}
	if !found {
		t.Error("danh sách REST thiếu công ty vừa duyệt hoặc thiếu khoá đăng ký")
	}
}
