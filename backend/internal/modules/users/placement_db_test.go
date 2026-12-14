package users

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/modules/users/userstest"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestPlacementDB: xếp tài khoản trên database thật - công ty -> "Chưa thuộc công ty" (bỏ đuôi, company_id null, hiện trong
// danh sách chưa thuộc công ty) -> công ty khác (nối đuôi mới) theo vai trò tự tạo; tạo tài khoản chưa thuộc công ty.
func TestPlacementDB(t *testing.T) {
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
	ctx := context.Background()
	var ready bool
	if err := pool.QueryRow(ctx, `select exists(select 1 from information_schema.columns where table_name = 'users' and column_name = 'custom_role_id')
		and exists(select 1 from information_schema.columns where table_name = 'users' and column_name = 'company_id' and is_nullable = 'YES')`).Scan(&ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Skip("database thử ở TEST_DATABASE_URL chưa chạy migration vai trò tự tạo (users.custom_role_id, company_id cho null)")
	}
	tag := fmt.Sprintf("zz_pl_%d", time.Now().UnixNano())
	code := strings.ReplaceAll(tag, "_", "-")
	t.Cleanup(func() {
		for _, q := range []string{
			"delete from audit_logs where username = 'zz_pl_super' or detail like '%' || $1 || '%'",
			"delete from users where username like $1 || '%'",
			"delete from access_roles where name like $1 || '%'",
			"delete from companies where code like replace($1, '_', '-') || '%'",
		} {
			if _, err := pool.Exec(ctx, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	})
	mkCt := func(suffix string) string {
		var id string
		if err := pool.QueryRow(ctx, "insert into companies(name, code) values ($1, $2) returning id::text", "ZZ_PL", code+suffix).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	c1, c2 := mkCt("a"), mkCt("b")
	var roleID string
	if err := pool.QueryRow(ctx, "insert into access_roles(name, base_role) values ($1, 'subadmin') returning id::text", tag+"_vt").Scan(&roleID); err != nil {
		t.Fatal(err)
	}
	var uid string
	if err := pool.QueryRow(ctx, "insert into users(username, password_hash, company_id, role, is_active) values ($1, 'x', $2, 'staff', true) returning id::text",
		tag+"_nv."+code+"a", c1).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	stored := func() (name string, ct, rl *string) {
		if err := pool.QueryRow(ctx, "select username, company_id::text, custom_role_id::text from users where id = $1", uid).Scan(&name, &ct, &rl); err != nil {
			t.Fatal(err)
		}
		return
	}
	rights := func() (perms string, duyet bool) {
		if err := pool.QueryRow(ctx, "select coalesce(permissions, ''), has_product_approval from users where id = $1", uid).Scan(&perms, &duyet); err != nil {
			t.Fatal(err)
		}
		return
	}
	setRights := func(perms string, duyet bool) {
		if _, err := pool.Exec(ctx, "update users set permissions = $2, has_product_approval = $3 where id = $1", uid, perms, duyet); err != nil {
			t.Fatal(err)
		}
	}
	s := New(Deps{DB: db})
	s.SetCompanyReader(userstest.Companies{DB: db})
	s.SetCustomRoleReader(dbRoles{db})
	drop := &dbDropper{}
	s.SetUserAccessDropper(drop)
	sup := &actor.Actor{UID: nil, U: "zz_pl_super", R: "super"}
	sctx := tenant.With(ctx, tenant.Ctx{Role: "super"})

	// công ty a -> chưa thuộc công ty: quyền riêng + cờ duyệt sản phẩm ở công ty a không theo sang
	setRights("sp_duyet", true)
	if _, err := s.Placement(sctx, sup, uid, omap.Of("congTyId", nil, "role", "staff")); err != nil {
		t.Fatal(err)
	}
	if name, ct, _ := stored(); name != tag+"_nv" || ct != nil {
		t.Errorf("sang chưa thuộc công ty: %q %v", name, ct)
	}
	if perms, duyet := rights(); perms != "" || duyet {
		t.Errorf("sang chưa thuộc công ty: còn quyền riêng %q / duyệt %v", perms, duyet)
	}
	if strings.Join(drop.calls, ",") != c1+"|"+uid {
		t.Errorf("rời công ty a: xoá quyền %v", drop.calls)
	}
	out, err := s.UnassignedUsers(sctx, sup)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, u := range out.Val("users").([]any) {
		found = found || jsval.ToString(jsval.AsMap(u).Val("id")) == uid
	}
	if !found {
		t.Error("tài khoản chưa thuộc công ty không có trong danh sách")
	}
	// -> công ty b theo vai trò tự tạo (cấp subadmin)
	if _, err := s.Placement(sctx, sup, uid, omap.Of("congTyId", c2, "role", "staff", "roleId", roleID)); err != nil {
		t.Fatal(err)
	}
	var role string
	if err := pool.QueryRow(ctx, "select role from users where id = $1", uid).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if name, ct, rl := stored(); name != tag+"_nv."+code+"b" || ct == nil || *ct != c2 || rl == nil || *rl != roleID || role != "subadmin" {
		t.Errorf("sang công ty b theo vai trò: %q %v %v %q", name, ct, rl, role)
	}
	// ở công ty b: bỏ vai trò tự tạo, có lại quyền riêng + cờ duyệt; gắn lại vai trò mà xoá quyền riêng lỗi -> huỷ cả lệnh
	if _, err := s.Placement(sctx, sup, uid, omap.Of("congTyId", c2, "role", "subadmin", "roleId", nil)); err != nil {
		t.Fatal(err)
	}
	setRights("da_sua", true)
	drop.calls, drop.err = nil, fmt.Errorf("xoá quyền lỗi")
	if _, err := s.Placement(sctx, sup, uid, omap.Of("congTyId", c2, "roleId", roleID)); err == nil {
		t.Error("xoá quyền lỗi mà vẫn xếp được")
	}
	if _, _, rl := stored(); rl != nil {
		t.Errorf("xoá quyền lỗi: vẫn gắn vai trò %v", *rl)
	}
	if perms, _ := rights(); perms != "da_sua" {
		t.Errorf("xoá quyền lỗi: quyền riêng thành %q, muốn giữ nguyên", perms)
	}
	// gắn vai trò cùng công ty: bỏ perms, xoá quyền riêng ở công ty b, giữ cờ duyệt
	drop.calls, drop.err = nil, nil
	if _, err := s.Placement(sctx, sup, uid, omap.Of("congTyId", c2, "roleId", roleID)); err != nil {
		t.Fatal(err)
	}
	if _, _, rl := stored(); rl == nil || *rl != roleID {
		t.Errorf("gắn vai trò cùng công ty: %v", rl)
	}
	if perms, duyet := rights(); perms != "" || !duyet {
		t.Errorf("gắn vai trò cùng công ty: quyền riêng %q, duyệt %v (muốn rỗng, giữ duyệt)", perms, duyet)
	}
	if strings.Join(drop.calls, ",") != c2+"|"+uid {
		t.Errorf("gắn vai trò cùng công ty: xoá quyền %v", drop.calls)
	}
	// tạo tài khoản chưa thuộc công ty
	res, err := s.CreatePlaced(sctx, sup, omap.Of("username", tag+"_moi", "password", "1234", "role", "staff", "congTyId", nil))
	if err != nil {
		t.Fatal(err)
	}
	if u := jsval.AsMap(res.Val("user")); u.Val("username") != tag+"_moi" || u.Val("congTyId") != nil {
		t.Errorf("tạo chưa thuộc công ty: %v", res)
	}
}

// dbDropper: UserAccessDropper ghi lời gọi; err khác nil -> trả lỗi (kiểm huỷ transaction).
type dbDropper struct {
	calls []string
	err   error
}

func (d *dbDropper) DropUserAccess(_ context.Context, ct, uid any) error {
	d.calls = append(d.calls, jsval.ToString(ct)+"|"+jsval.ToString(uid))
	return d.err
}

// dbRoles: CustomRoleReader đọc thẳng access_roles (bản thế của module access, chỉ dùng trong test).
type dbRoles struct{ db *database.DB }

func (r dbRoles) CustomRoleBase(ctx context.Context, id string) (string, bool, error) {
	pool, err := r.db.Pool()
	if err != nil {
		return "", false, err
	}
	var base string
	err = pool.QueryRow(ctx, "select base_role from access_roles where id::text = $1", id).Scan(&base)
	if err != nil {
		return "", false, nil
	}
	return base, true, nil
}
