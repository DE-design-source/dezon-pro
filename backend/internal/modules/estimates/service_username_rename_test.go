package estimates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// renRepo: repository giả có cài usernameRepo; ghi lại cột, tên và công ty của ngữ cảnh mỗi lần gọi.
type renRepo struct {
	*fakeRepo
	calls []string
	err   error
}

func (r *renRepo) RenameCongTacUser(ctx context.Context, col, oldName, newName string) (int, error) {
	r.calls = append(r.calls, fmt.Sprintf("%s:%s->%s@%v", col, oldName, newName, tenant.From(ctx).CongTyID))
	return 0, r.err
}

func TestRenameUsernameCongTac(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "s-1", Role: "super"})
	r := &renRepo{fakeRepo: &fakeRepo{}}
	s, _ := newSvc(r, fakePerms{})
	if err := s.RenameUsername(ctx, "ct-A", "dung.old", "dung.new"); err != nil {
		t.Fatal(err)
	}
	want := "nguoi_tao:dung.old->dung.new@ct-A|nguoi_sua:dung.old->dung.new@ct-A|nguoi_duyet:dung.old->dung.new@ct-A"
	if got := strings.Join(r.calls, "|"); got != want {
		t.Errorf("gọi = %s\nmuốn %s", got, want)
	}

	// không làm gì: công ty rỗng, tên như nhau, tên rỗng
	r.calls = nil
	for _, c := range [][3]any{{nil, "a.x", "b.x"}, {"", "a.x", "b.x"}, {"ct-A", "a.x", "a.x"}, {"ct-A", "", "b.x"}, {"ct-A", "a.x", " "}} {
		if err := s.RenameUsername(ctx, c[0], c[1].(string), c[2].(string)); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.calls) != 0 {
		t.Errorf("không được gọi kho: %v", r.calls)
	}

	// lỗi kho trả nguyên, dừng ngay
	r.err = errors.New("hỏng")
	if err := s.RenameUsername(ctx, "ct-A", "a.x", "b.x"); err == nil || err.Error() != "hỏng" || len(r.calls) != 1 {
		t.Errorf("lỗi = %v, gọi %v", err, r.calls)
	}

	// kho không cài usernameRepo: không làm gì, không lỗi
	s2, _ := newSvc(&fakeRepo{}, fakePerms{})
	if err := s2.RenameUsername(ctx, "ct-A", "a.x", "b.x"); err != nil {
		t.Fatal(err)
	}
}

// TestUserMatch: chuỗi lọc của pgRepo.RenameCongTacUser - ilike (bỏ qua hoa thường), thoát \ % _ để chỉ khớp đúng tên;
// tên có * so đúng từng chữ vì filter đổi * thành % không thoát được.
func TestUserMatch(t *testing.T) {
	for _, c := range [][3]string{
		{"nguoi_tao", "dung.old", "nguoi_tao=ilike.dung.old"},
		{"nguoi_sua", "zz_ren.old", `nguoi_sua=ilike.zz%5C_ren.old`},
		{"nguoi_duyet", `a%b\c`, `nguoi_duyet=ilike.a%5C%25b%5C%5Cc`},
		{"nguoi_tao", "a*b", "nguoi_tao=eq.a*b"},
	} {
		if got := userMatch(c[0], c[1]); got != c[2] {
			t.Errorf("userMatch(%q, %q) = %q, muốn %q", c[0], c[1], got, c[2])
		}
	}
}

// Trên qspro_gotest: đổi tên trong công ty A chỉ đụng công tác của A (cùng tên đăng nhập ở công ty B giữ nguyên), chạy
// trong transaction như users.CascadeUsername.
func TestRenameUsernameCongTacDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "/qspro_gotest") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	no := database.Opt{NoScope: true}
	tag := fmt.Sprintf("zz_ren%d", time.Now().UnixNano()%1e9)
	oldU, newU := tag+".old", tag+".new"

	us, err := db.Select(bg, "users", database.SelectOpt{Filter: database.Eq("username", "admin") + "&cong_ty_id=not.is.null", Limit: 1, NoScope: true})
	if err != nil || len(us) == 0 {
		t.Fatalf("database thử không có tài khoản admin thuộc công ty: %v", err)
	}
	ctA := us[0].Val("cong_ty_id")
	cb, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_ren công ty B", "ma", tag), no)
	if err != nil || len(cb) == 0 {
		t.Fatalf("tạo công ty B: %v", err)
	}
	ctB := cb[0].Val("id")
	t.Cleanup(func() {
		if _, err := db.Remove(bg, "cong_tac", "ten=like.ZZ_ren*", no); err != nil {
			t.Errorf("dọn cong_tac: %v", err)
		}
		if _, err := db.Remove(bg, "cong_ty", database.Eq("id", ctB), no); err != nil {
			t.Errorf("dọn cong_ty: %v", err)
		}
	})
	row := func(ct any, ten, tao, sua, duyet string) *omap.Map {
		return omap.Of("cong_ty_id", ct, "ten", ten, "nguoi_tao", tao, "nguoi_sua", sua, "nguoi_duyet", duyet)
	}
	if _, err := db.Insert(bg, "cong_tac", []*omap.Map{
		row(ctA, "ZZ_ren A1", oldU, oldU, oldU),
		row(ctA, "ZZ_ren A2", "khac."+tag, oldU, "khac."+tag),
		// A3: khác hoa thường vẫn đổi (luật ẩn giá so không phân biệt hoa thường); A4: chỉ khớp nếu _ là ký tự đại diện
		row(ctA, "ZZ_ren A3", strings.ToUpper(oldU), oldU, oldU),
		row(ctA, "ZZ_ren A4", strings.Replace(oldU, "_", "x", 1), oldU, oldU),
		row(ctB, "ZZ_ren B1", oldU, oldU, oldU),
	}, no); err != nil {
		t.Fatal(err)
	}

	s := New(Deps{DB: db})
	ctx := tenant.With(bg, tenant.Ctx{UID: us[0].Val("id"), Role: "super"})
	if err := db.Tx(ctx, func(ctx context.Context) error {
		return s.RenameUsername(ctx, ctA, oldU, newU)
	}); err != nil {
		t.Fatal(err)
	}
	got, err := db.Select(bg, "cong_tac", database.SelectOpt{Filter: "ten=like.ZZ_ren*", Order: "ten.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, r := range got {
		fmt.Fprintf(&b, "%s|%s|%s|%s\n", jsval.S(r.Val("ten")), jsval.S(r.Val("nguoi_tao")), jsval.S(r.Val("nguoi_sua")), jsval.S(r.Val("nguoi_duyet")))
	}
	want := "ZZ_ren A1|" + newU + "|" + newU + "|" + newU + "\n" +
		"ZZ_ren A2|khac." + tag + "|" + newU + "|khac." + tag + "\n" +
		"ZZ_ren A3|" + newU + "|" + newU + "|" + newU + "\n" +
		"ZZ_ren A4|" + strings.Replace(oldU, "_", "x", 1) + "|" + newU + "|" + newU + "\n" +
		"ZZ_ren B1|" + oldU + "|" + oldU + "|" + oldU + "\n"
	if b.String() != want {
		t.Errorf("sau khi đổi:\n%s\nmuốn:\n%s", b.String(), want)
	}
}
