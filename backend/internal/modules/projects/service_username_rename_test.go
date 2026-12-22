package projects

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
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// renRepo: repository giả có cài usernameRepo; ghi lại bảng, cột, tên và công ty của ngữ cảnh mỗi lần gọi.
type renRepo struct {
	*fakeRepo
	calls []string
	err   error
	docs  []*omap.Map // dòng cai_dat_cong_ty trả cho UserDocs
	saved []string    // "id:json" mỗi lần SaveUserDoc
}

func (r *renRepo) RenameUserCol(ctx context.Context, tbl, col, oldName, newName string) (int, error) {
	r.calls = append(r.calls, fmt.Sprintf("%s.%s:%s->%s@%v", tbl, col, oldName, newName, tenant.From(ctx).CongTyID))
	return 0, r.err
}

func (r *renRepo) UserDocs(ctx context.Context, keys []string) ([]*omap.Map, error) {
	r.calls = append(r.calls, fmt.Sprintf("docs:%s@%v", strings.Join(keys, ","), tenant.From(ctx).CongTyID))
	return r.docs, nil
}

func (r *renRepo) SaveUserDoc(_ context.Context, id, giaTri any) error {
	s, err := omap.MarshalString(giaTri)
	if err != nil {
		return err
	}
	r.saved = append(r.saved, fmt.Sprintf("%v:%s", id, s))
	return nil
}

func renDoc(t *testing.T, s string) any {
	t.Helper()
	v, err := omap.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestRenameUsernameProjects(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "s-1", Role: "super"})
	r := &renRepo{fakeRepo: &fakeRepo{}}
	s := New(Deps{Repo: r})
	if err := s.RenameUsername(ctx, "ct-A", "dung.old", "dung.new"); err != nil {
		t.Fatal(err)
	}
	want := "du_an.nguoi_tao:dung.old->dung.new@ct-A|du_an.nguoi_sua:dung.old->dung.new@ct-A|du_an_data.nguoi_sua:dung.old->dung.new@ct-A|" +
		"cai_dat_cong_ty.nguoi_sua:dung.old->dung.new@ct-A|duyet_dezon.nguoi_gui:dung.old->dung.new@ct-A|docs:mkAds,daPhuTrach@ct-A"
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
	if err := New(Deps{Repo: &fakeRepo{}}).RenameUsername(ctx, "ct-A", "a.x", "b.x"); err != nil {
		t.Fatal(err)
	}
}

// Tài liệu mkAds / daPhuTrach: đổi đúng tên (không phân biệt hoa thường), giữ cấu trúc, thứ tự khoá và phần tử khác;
// tài liệu không có tên cũ thì không ghi.
func TestRenameUsernameProjectDocs(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "s-1", Role: "super"})
	r := &renRepo{fakeRepo: &fakeRepo{}, docs: []*omap.Map{
		omap.Of("id", 1, "khoa", "mkAds", "gia_tri", renDoc(t,
			`{"kenh":["Facebook","Google","Zalo"],"ngay":[{"d":"2026-12-01","v":[1,null,2]}],`+
				`"phuTrach":{"Facebook":["Dung.Old","lan.x"],"Google":"dung.old","Zalo":["lan.x"]},`+
				`"xemTong":["DUNG.OLD"],"xemHq":"dung.old","biDanh":{"Facebook":["dung.old"]}}`)),
		omap.Of("id", 2, "khoa", "daPhuTrach", "gia_tri", renDoc(t,
			`{"BN-1":{"ql":["dung.old","lan.x"],"dp":[],"th":["Dung.old"]},"BN-2":["lan.x","dung.OLD"],"BN-3":{"ql":["lan.x"]}}`)),
		omap.Of("id", 3, "khoa", "mkAds", "gia_tri", renDoc(t, `{"kenh":["A"],"phuTrach":{"A":["dung.olden"]},"xemTong":[]}`)),
		omap.Of("id", 4, "khoa", "daPhuTrach", "gia_tri", nil),
	}}
	if err := New(Deps{Repo: r}).RenameUsername(ctx, "ct-A", "dung.old", "dung.new"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`1:{"kenh":["Facebook","Google","Zalo"],"ngay":[{"d":"2026-12-01","v":[1,null,2]}],` +
			`"phuTrach":{"Facebook":["dung.new","lan.x"],"Google":"dung.new","Zalo":["lan.x"]},` +
			`"xemTong":["dung.new"],"xemHq":"dung.new","biDanh":{"Facebook":["dung.old"]}}`,
		`2:{"BN-1":{"ql":["dung.new","lan.x"],"dp":[],"th":["dung.new"]},"BN-2":["lan.x","dung.new"],"BN-3":{"ql":["lan.x"]}}`,
	}
	if got := strings.Join(r.saved, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("ghi =\n%s\nmuốn\n%s", got, strings.Join(want, "\n"))
	}
}

// Trên qspro_gotest: đổi tên trong công ty A chỉ đụng dự án, du_an_data và cài đặt công ty (mkAds, daPhuTrach) của A, so
// khớp không phân biệt hoa thường và không coi "_" là ký tự đại diện; dữ liệu cùng tên ở công ty B giữ nguyên. Chạy trong
// transaction như users.CascadeUsername.
func TestRenameUsernameProjectsDB(t *testing.T) {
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
	no := database.Opt{NoScope: true}
	tag := fmt.Sprintf("zz_ren%d", time.Now().UnixNano()%1e9)
	oldU, newU := tag+".old", tag+".new"
	wild := strings.Replace(oldU, "_", "x", 1) // khớp nếu "_" bị coi là ký tự đại diện
	maA, maA2, maB := "ZZ_ren_"+tag+"_A", "ZZ_ren_"+tag+"_A2", "ZZ_ren_"+tag+"_B"

	us, err := db.Select(bg, "users", database.SelectOpt{Filter: database.Eq("username", "admin"), Limit: 1, NoScope: true})
	if err != nil || len(us) == 0 {
		t.Fatalf("database thử không có tài khoản admin: %v", err)
	}
	// hai công ty mới tạo: cai_dat_cong_ty mỗi công ty chỉ một dòng mỗi khoá, không đụng cài đặt của công ty có sẵn
	ct := func(ten, ma string) any {
		r, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", ten, "ma", ma), no)
		if err != nil || len(r) == 0 {
			t.Fatalf("tạo %s: %v", ten, err)
		}
		return r[0].Val("id")
	}
	ctA := ct("ZZ_ren công ty A", tag+"a")
	ctB := ct("ZZ_ren công ty B", tag+"b")
	maLike := "ma_da=like.ZZ_ren_" + tag + "*"
	ctIn := "cong_ty_id=in.(" + jsval.S(ctA) + "," + jsval.S(ctB) + ")"
	t.Cleanup(func() {
		if _, err := db.Remove(bg, "cai_dat_cong_ty", ctIn, no); err != nil {
			t.Errorf("dọn cai_dat_cong_ty: %v", err)
		}
		if _, err := db.Remove(bg, "du_an_data", maLike, no); err != nil {
			t.Errorf("dọn du_an_data: %v", err)
		}
		if _, err := db.Remove(bg, "du_an", maLike, no); err != nil {
			t.Errorf("dọn du_an: %v", err)
		}
		if _, err := db.Remove(bg, "cong_ty", "id=in.("+jsval.S(ctA)+","+jsval.S(ctB)+")", no); err != nil {
			t.Errorf("dọn cong_ty: %v", err)
		}
	})
	proj := func(ct any, ma, tao, sua string) *omap.Map {
		return omap.Of("cong_ty_id", ct, "ma_da", ma, "ten_du_an", ma, "nguoi_tao", tao, "nguoi_sua", sua)
	}
	if _, err := db.Insert(bg, "du_an", []*omap.Map{
		proj(ctA, maA, oldU, strings.ToUpper(oldU)),
		proj(ctA, maA2, wild, oldU),
		proj(ctB, maB, oldU, oldU),
	}, no); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Insert(bg, "du_an_data", []*omap.Map{
		omap.Of("ma_da", maA, "khoa", "zz_k", "gia_tri", "1", "nguoi_sua", oldU),
		omap.Of("ma_da", maB, "khoa", "zz_k", "gia_tri", "1", "nguoi_sua", oldU),
	}, no); err != nil {
		t.Fatal(err)
	}
	// thứ tự khoá theo cách jsonb lưu (khoá ngắn trước), để so chuỗi JSON đọc lại
	mk := func() any {
		return renDoc(t, `{"kenh":["Facebook"],"xemTong":"`+oldU+`","phuTrach":{"Facebook":["`+strings.ToUpper(oldU)+`","`+wild+`"]}}`)
	}
	pt := func() any { return renDoc(t, `{"BN-1":{"dp":[],"ql":["`+oldU+`"],"th":[]},"BN-2":["`+oldU+`"]}`) }
	var cd []*omap.Map
	for _, c := range []any{ctA, ctB} {
		cd = append(cd, omap.Of("cong_ty_id", c, "khoa", "mkAds", "gia_tri", mk(), "nguoi_sua", oldU),
			omap.Of("cong_ty_id", c, "khoa", "daPhuTrach", "gia_tri", pt(), "nguoi_sua", oldU))
	}
	if _, err := db.Insert(bg, "cai_dat_cong_ty", cd, no); err != nil {
		t.Fatal(err)
	}

	s := New(Deps{DB: db})
	ctx := tenant.With(bg, tenant.Ctx{UID: us[0].Val("id"), Role: "super"})
	if err := db.Tx(ctx, func(ctx context.Context) error {
		return s.RenameUsername(ctx, ctA, oldU, newU)
	}); err != nil {
		t.Fatal(err)
	}

	var b strings.Builder
	ps, err := db.Select(bg, "du_an", database.SelectOpt{Filter: maLike, Order: "ma_da.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ps {
		fmt.Fprintf(&b, "%s|%s|%s\n", jsval.S(r.Val("ma_da")), jsval.S(r.Val("nguoi_tao")), jsval.S(r.Val("nguoi_sua")))
	}
	ds, err := db.Select(bg, "du_an_data", database.SelectOpt{Filter: maLike, Order: "ma_da.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ds {
		fmt.Fprintf(&b, "data %s|%s\n", jsval.S(r.Val("ma_da")), jsval.S(r.Val("nguoi_sua")))
	}
	cs, err := db.Select(bg, "cai_dat_cong_ty", database.SelectOpt{Filter: ctIn, Order: "id.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range cs {
		cty := "B"
		if jsval.S(r.Val("cong_ty_id")) == jsval.S(ctA) {
			cty = "A"
		}
		v, err := omap.MarshalString(r.Val("gia_tri"))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "cd %s %s|%s|%s\n", cty, jsval.S(r.Val("khoa")), jsval.S(r.Val("nguoi_sua")), v)
	}
	want := maA + "|" + newU + "|" + newU + "\n" +
		maA2 + "|" + wild + "|" + newU + "\n" +
		maB + "|" + oldU + "|" + oldU + "\n" +
		"data " + maA + "|" + newU + "\n" +
		"data " + maB + "|" + oldU + "\n" +
		`cd A mkAds|` + newU + `|{"kenh":["Facebook"],"xemTong":"` + newU + `","phuTrach":{"Facebook":["` + newU + `","` + wild + `"]}}` + "\n" +
		`cd A daPhuTrach|` + newU + `|{"BN-1":{"dp":[],"ql":["` + newU + `"],"th":[]},"BN-2":["` + newU + `"]}` + "\n" +
		`cd B mkAds|` + oldU + `|{"kenh":["Facebook"],"xemTong":"` + oldU + `","phuTrach":{"Facebook":["` + strings.ToUpper(oldU) + `","` + wild + `"]}}` + "\n" +
		`cd B daPhuTrach|` + oldU + `|{"BN-1":{"dp":[],"ql":["` + oldU + `"],"th":[]},"BN-2":["` + oldU + `"]}` + "\n"
	if b.String() != want {
		t.Errorf("sau khi đổi:\n%s\nmuốn:\n%s", b.String(), want)
	}
}
