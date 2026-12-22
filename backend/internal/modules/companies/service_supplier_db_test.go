package companies

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestSupplierAccountsDB: tạo nhà cung cấp ghi công ty + tài khoản admin + trần quyền trong 1 transaction; lỗi ở bước nào cũng không còn
// dòng nào; danh sách đếm đúng sản phẩm của từng công ty.
func TestSupplierAccountsDB(t *testing.T) {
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
	tag := fmt.Sprintf("zz-ncc-%d", time.Now().UnixNano()%1e9)
	sweep := func() {
		for _, q := range []string{
			"delete from audit_logs where company_id in (select id from companies where code like $1 || '%')",
			"delete from access_grants where company_id in (select id from companies where code like $1 || '%')",
			"delete from products where company_id in (select id from companies where code like $1 || '%')",
			"delete from users where company_id in (select id from companies where code like $1 || '%')",
			"delete from companies where code like $1 || '%'",
		} {
			if _, err := pool.Exec(bg, q, tag); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	}
	t.Cleanup(sweep)
	dem := func(q string) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(bg, q, tag).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	bat := true
	pkg := &pkgStub{pkg: contracts.NewCompanyPkg{TinhNang: []string{"boc"}, GioiHanUser: 1, DungSpDezon: &bat,
		Quyen: omap.Of("qs", omap.Of("import", []any{"view"}))}}
	usersSvc := users.New(users.Deps{DB: db})
	s := New(Deps{DB: db, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc, NewCompany: pkg,
		Ceiling: access.New(access.Deps{DB: db})})
	usersSvc.SetCompanyReader(s)

	// super đang làm việc ở công ty chính: không dòng nào được rơi vào đó
	dz, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Order: "ngay_tao.asc", Limit: 1, NoScope: true})
	if err != nil || len(dz) == 0 {
		t.Fatalf("không đọc được công ty của super: %v", err)
	}
	ctx := tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: dz[0].Val("id")})
	sa := &actor.Actor{U: "zz_ncc_super", R: "super", CT: dz[0].Val("id")}
	body := func(ma string) *omap.Map {
		return omap.Of("ten", "ZZ_NCC "+ma, "ma", ma, "username", "chu", "password", "matkhau1")
	}

	// lỗi ở tài khoản hoặc trần quyền -> huỷ cả công ty lẫn tài khoản
	const demCt, demUser = "select count(*)::int from companies where code like $1 || '%'", "select count(*)::int from users where username like 'chu.' || $1 || '%'"
	ceiling := s.ceiling
	s.ceiling = &ceilStub{err: apperr.New("ghi trần quyền lỗi")}
	if _, err := s.CreateSupplierAccount(ctx, sa, body(tag+"-a")); err == nil {
		t.Fatal("trần quyền lỗi mà vẫn tạo được")
	}
	s.ceiling, s.creator = ceiling, &creatorStub{err: apperr.New("tạo tài khoản lỗi")}
	if _, err := s.CreateSupplierAccount(ctx, sa, body(tag+"-a")); err == nil {
		t.Fatal("tạo tài khoản lỗi mà vẫn tạo được")
	}
	s.creator = usersSvc
	if c, u := dem(demCt), dem(demUser); c != 0 || u != 0 {
		t.Fatalf("lỗi mà còn %d công ty, %d tài khoản", c, u)
	}

	ids := map[string]string{}
	for _, k := range []string{"a", "b"} {
		out, err := s.CreateSupplierAccount(ctx, sa, body(tag+"-"+k))
		if err != nil {
			t.Fatal(err)
		}
		ids[k] = jsval.ToString(jsval.AsMap(out.Val("company")).Val("id"))
		if jsval.AsMap(out.Val("user")).Val("username") != "chu."+tag+"-"+k || strings.Contains(js(t, out), "$2") {
			t.Errorf("kết quả %s", js(t, out))
		}
	}
	var active, share bool
	var loai, tn, role, hash, pt string
	var status *string
	var limit, grants, audits int
	if err := pool.QueryRow(bg, `select c.is_active, c.has_dezon_catalog_access, c.company_type, c.features, c.registration_status, c.user_limit::int, c.manager_username,
		u.role, u.password_hash,
		(select count(*)::int from access_grants g where g.company_id = c.id and g.user_id is null),
		(select count(*)::int from audit_logs l where l.company_id = c.id and l.username = 'zz_ncc_super')
		from companies c join users u on u.company_id = c.id where c.id::text = $1`, ids["a"]).
		Scan(&active, &share, &loai, &tn, &status, &limit, &pt, &role, &hash, &grants, &audits); err != nil {
		t.Fatal(err)
	}
	if !active || share || loai != "ncc" || tn != "import,sanpham" || (status != nil && *status != "") || limit != 1 || pt != "zz_ncc_super" ||
		role != "admin" || !strings.HasPrefix(hash, "$2") || grants != 1 || audits != 2 {
		t.Errorf("dòng ghi: active=%v share=%v loai=%s tn=%s limit=%d pt=%s role=%s grants=%d audits=%d", active, share, loai, tn, limit, pt, role, grants, audits)
	}
	if _, err := s.CreateSupplierAccount(ctx, sa, body(tag+"-a")); statusOf(err) != 409 {
		t.Errorf("trùng mã: %v", err)
	}

	// sản phẩm của A không tính cho B; đang xem như công ty nào cũng thấy đủ
	for i, sp := range []struct {
		ct   string
		duyt bool
	}{{"a", true}, {"a", false}, {"b", false}} {
		if _, err := db.InsertOne(bg, "db_san_pham", omap.Of("ma_sp", fmt.Sprintf("ZZ-%s-%d", tag, i), "ten_sp", "ZZ_SP", "nganh", "TB Vệ sinh",
			"da_duyet", sp.duyt, "cong_ty_id", ids[sp.ct]), database.Opt{NoScope: true}); err != nil {
			t.Fatal(err)
		}
	}
	out, err := s.ListSupplierAccounts(tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: dz[0].Val("id"), ViewAs: ids["b"]}), sa)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, x := range jsval.AsArray(out.Val("suppliers")) {
		if m := jsval.AsMap(x); strings.HasPrefix(jsval.ToString(m.Val("ma")), tag) {
			got = append(got, fmt.Sprintf("%v:%v/%v:%d:%v", strings.TrimPrefix(jsval.ToString(m.Val("ma")), tag+"-"), m.Val("soSp"), m.Val("choDuyet"),
				len(jsval.AsArray(m.Val("taiKhoan"))), m.Val("dungSpDezon")))
		}
	}
	if s := strings.Join(got, " "); s != "b:1/1:1:false a:2/1:1:false" { // mới nhất trước
		t.Errorf("danh sách: %s", s)
	}
	if strings.Contains(js(t, out), "$2") {
		t.Error("danh sách lộ mật khẩu băm")
	}
}
