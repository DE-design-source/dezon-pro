package materials

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// renRepo: repo giả ghi lại từng lệnh Update / Select của RenameUsername cùng công ty trong ngữ cảnh.
type renRepo struct {
	tableRepo
	calls   []string
	ctIDs   []any
	coNhap  bool        // nhap_cho đã có dòng của tên mới
	nhapCu  []*omap.Map // dòng nhap_cho khớp tên cũ (lệnh select ilike)
	loiBang string      // Update vào bảng này trả lỗi
}

func (r *renRepo) Select(ctx context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	f := ""
	if len(opt) > 0 {
		f = opt[0].Filter
	}
	r.calls = append(r.calls, "select "+table+" "+f)
	r.ctIDs = append(r.ctIDs, tenant.TenantID(ctx))
	if table == "nhap_cho" && strings.Contains(f, "=ilike.") {
		return r.nhapCu, nil
	}
	if table == "nhap_cho" && r.coNhap {
		return []*omap.Map{omap.Of("id", 1)}, nil
	}
	return nil, nil
}

func (r *renRepo) Update(ctx context.Context, table, filter string, patch *omap.Map, _ ...database.Opt) ([]*omap.Map, error) {
	r.calls = append(r.calls, "update "+table+" "+filter+" "+js(patch))
	r.ctIDs = append(r.ctIDs, tenant.TenantID(ctx))
	if table == r.loiBang {
		return nil, errors.New("ZZ lỗi tiêm")
	}
	return nil, nil
}

func TestRenameUsernameRepoGia(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	r := &renRepo{nhapCu: []*omap.Map{omap.Of("id", 5, "nguoi_dung", "Dung.Cu")}}
	s := New(Deps{Repo: r})
	if err := s.RenameUsername(ctx, 7, " dung.cu ", "dung.moi"); err != nil {
		t.Fatal(err)
	}
	// so tên cũ không phân biệt hoa thường (ilike) như bên đọc luật ẩn giá; dòng nhap_cho đổi theo id
	want := []string{
		`update db_san_pham nguoi_tao=ilike.dung.cu {"nguoi_tao":"dung.moi"}`,
		`update db_san_pham nguoi_sua=ilike.dung.cu {"nguoi_sua":"dung.moi"}`,
		`update db_san_pham nguoi_duyet=ilike.dung.cu {"nguoi_duyet":"dung.moi"}`,
		`update sp_yeu_thich nguoi_tao=ilike.dung.cu {"nguoi_tao":"dung.moi"}`,
		`select nhap_cho nguoi_dung=eq.dung.moi`,
		`select nhap_cho nguoi_dung=ilike.dung.cu`,
		`update nhap_cho id=eq.5 {"nguoi_dung":"dung.moi"}`,
	}
	if got := strings.Join(r.calls, "\n"); got != strings.Join(want, "\n") {
		t.Fatalf("lệnh:\n%s\nmuốn:\n%s", got, strings.Join(want, "\n"))
	}
	for i, id := range r.ctIDs {
		if jsval.ToString(id) != "7" {
			t.Fatalf("lệnh %d chạy ở công ty %v, muốn 7 (công ty của tài khoản)", i, id)
		}
	}
}

func TestRenameUsernameKhongLamGi(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		ct       any
		cu, moi  string
		lyDoTest string
	}{
		{nil, "a", "b", "không có công ty"},
		{"", "a", "b", "công ty rỗng"},
		{7, "a", "a", "tên không đổi"},
		{7, " a", "a ", "tên không đổi sau trim"},
		{7, "", "b", "tên cũ rỗng"},
		{7, "a", "", "tên mới rỗng"},
	} {
		r := &renRepo{}
		if err := New(Deps{Repo: r}).RenameUsername(ctx, c.ct, c.cu, c.moi); err != nil || len(r.calls) > 0 {
			t.Fatalf("%s: err=%v, lệnh=%v", c.lyDoTest, err, r.calls)
		}
	}
}

func TestRenameUsernameNhapChoTrungTen(t *testing.T) {
	r := &renRepo{coNhap: true}
	if err := New(Deps{Repo: r}).RenameUsername(context.Background(), 7, "a.x", "b.x"); err != nil {
		t.Fatal(err)
	}
	if last := r.calls[len(r.calls)-1]; last != "select nhap_cho nguoi_dung=eq.b.x" {
		t.Fatalf("tên mới đã có danh sách chờ: không được ghi nhap_cho, lệnh cuối %q", last)
	}
}

// TestUserMatch: thoát ký tự đại diện của ilike (\ % _) để chỉ khớp đúng tên (bỏ qua hoa thường); tên có * so đúng
// từng chữ vì filter đổi * thành % không thoát được.
func TestUserMatch(t *testing.T) {
	for _, c := range [][3]string{
		{"nguoi_tao", "dung.cu", "nguoi_tao=ilike.dung.cu"},
		{"nguoi_tao", "zz_ren.cu", `nguoi_tao=ilike.zz%5C_ren.cu`},
		{"nguoi_tao", `a%b\c`, `nguoi_tao=ilike.a%5C%25b%5C%5Cc`},
		{"nguoi_dung", "a*b", "nguoi_dung=eq.a*b"},
	} {
		if got := userMatch(c[0], c[1]); got != c[2] {
			t.Errorf("userMatch(%q, %q) = %q, muốn %q", c[0], c[1], got, c[2])
		}
	}
}

// TestRenameUsernameNhapChoNhieuDong: nhiều dòng nhap_cho khớp tên cũ (khác hoa thường) -> chỉ đổi dòng đúng từng chữ,
// theo id (ràng buộc duy nhất company_id + username phân biệt hoa thường); không có dòng nào -> không ghi.
func TestRenameUsernameNhapChoNhieuDong(t *testing.T) {
	r := &renRepo{nhapCu: []*omap.Map{omap.Of("id", 3, "nguoi_dung", "A.x"), omap.Of("id", 9, "nguoi_dung", "a.x")}}
	if err := New(Deps{Repo: r}).RenameUsername(context.Background(), 7, "a.x", "b.x"); err != nil {
		t.Fatal(err)
	}
	if last := r.calls[len(r.calls)-1]; last != `update nhap_cho id=eq.9 {"nguoi_dung":"b.x"}` {
		t.Fatalf("muốn đổi dòng đúng từng chữ (id 9), lệnh cuối %q", last)
	}
	r = &renRepo{}
	if err := New(Deps{Repo: r}).RenameUsername(context.Background(), 7, "a.x", "b.x"); err != nil {
		t.Fatal(err)
	}
	if last := r.calls[len(r.calls)-1]; last != "select nhap_cho nguoi_dung=ilike.a.x" {
		t.Fatalf("không có danh sách chờ của tên cũ: không được ghi nhap_cho, lệnh cuối %q", last)
	}
}

func TestRenameUsernameLoiDungLai(t *testing.T) {
	for _, bang := range []string{"db_san_pham", "sp_yeu_thich", "nhap_cho"} {
		r := &renRepo{loiBang: bang, nhapCu: []*omap.Map{omap.Of("id", 1, "nguoi_dung", "a.x")}}
		err := New(Deps{Repo: r}).RenameUsername(context.Background(), 7, "a.x", "b.x")
		if err == nil || err.Error() != "ZZ lỗi tiêm" {
			t.Fatalf("%s: muốn trả lỗi để huỷ transaction, được %v", bang, err)
		}
		if last := r.calls[len(r.calls)-1]; !strings.HasPrefix(last, "update "+bang+" ") {
			t.Fatalf("%s: phải dừng ngay ở lệnh lỗi, lệnh cuối %q", bang, last)
		}
	}
}

func TestRenameUsernameThieuCotNguoiTao(t *testing.T) {
	r := &renRepo{}
	s := New(Deps{Repo: r})
	s.whoColMissing.Store(true)
	if err := s.RenameUsername(context.Background(), 7, "a.x", "b.x"); err != nil {
		t.Fatal(err)
	}
	for _, c := range r.calls {
		if strings.Contains(c, "db_san_pham nguoi_tao") || strings.Contains(c, "nguoi_sua") {
			t.Fatalf("database thiếu cột nguoi_tao / nguoi_sua: không được ghi, có lệnh %q", c)
		}
	}
}

// TestRenameUsernameDB: trên qspro_gotest, hai công ty ZZ cùng có tài khoản tên zz_ren.cu; đổi ở công ty A trong
// transaction -> chỉ dữ liệu A đổi, B giữ nguyên; transaction lỗi -> A cũng giữ nguyên.
func TestRenameUsernameDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	root := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	ns := database.Opt{NoScope: true}
	maCT := []string{"zz-ren-a", "zz-ren-b"}
	maSP := []string{"ZZ_REN_A", "ZZ_REN_B"}
	maPhu := []string{"ZZ_REN_A_HOA", "ZZ_REN_A_KHAC"} // sản phẩm phụ của A: tên khác hoa thường / tên chỉ khớp nếu _ là ký tự đại diện
	don := func() {
		_, _ = db.Remove(root, "db_san_pham", "ma_sp=in.("+strings.Join(append(append([]string{}, maSP...), maPhu...), ",")+")", ns)
		for _, m := range maCT {
			ct, _ := db.Select(root, "cong_ty", database.SelectOpt{Select: "id", Filter: database.Eq("ma", m), NoScope: true})
			for _, c := range ct {
				_, _ = db.Remove(root, "sp_yeu_thich", database.Eq("cong_ty_id", c.Val("id")), ns)
				_, _ = db.Remove(root, "nhap_cho", database.Eq("cong_ty_id", c.Val("id")), ns)
				_, _ = db.Remove(root, "cong_ty", database.Eq("id", c.Val("id")), ns)
			}
		}
	}
	don()
	t.Cleanup(func() { don(); db.Close() })

	ctIDs, spIDs := []any{}, []any{}
	for i, m := range maCT {
		ct, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_REN "+m, "ma", m), ns)
		if err != nil {
			t.Fatal(err)
		}
		id := ct[0].Val("id")
		ctIDs = append(ctIDs, id)
		sp, err := db.InsertOne(root, "db_san_pham", omap.Of("ma_sp", maSP[i], "ten_sp", "ZZ sp đổi tên", "cong_ty_id", id,
			"nganh", "den", "gia_ban_le", float64(1000), "nguoi_tao", "zz_ren.cu", "nguoi_sua", "zz_ren.cu",
			"nguoi_duyet", "zz_ren.cu"), ns)
		if err != nil {
			t.Fatal(err)
		}
		spIDs = append(spIDs, sp[0].Val("id"))
		if _, err := db.InsertOne(root, "sp_yeu_thich", omap.Of("cong_ty_id", id, "sp_id", sp[0].Val("id"),
			"ma_sp", maSP[i], "nguoi_tao", "zz_ren.cu"), ns); err != nil {
			t.Fatal(err)
		}
		if _, err := db.InsertOne(root, "nhap_cho", omap.Of("cong_ty_id", id, "nguoi_dung", "zz_ren.cu",
			"du_lieu", []any{}, "so_dong", float64(0)), ns); err != nil {
			t.Fatal(err)
		}
	}
	phuIDs := []any{}
	for i, tao := range []string{"ZZ_Ren.Cu", "zzxren.cu"} {
		sp, err := db.InsertOne(root, "db_san_pham", omap.Of("ma_sp", maPhu[i], "ten_sp", "ZZ sp đổi tên", "cong_ty_id", ctIDs[0],
			"nganh", "den", "gia_ban_le", float64(1000), "nguoi_tao", tao), ns)
		if err != nil {
			t.Fatal(err)
		}
		phuIDs = append(phuIDs, sp[0].Val("id"))
	}
	s := New(Deps{DB: db})
	doc := func(i int) string {
		t.Helper()
		sp, err := db.Select(root, "db_san_pham", database.SelectOpt{Select: "nguoi_tao,nguoi_sua,nguoi_duyet",
			Filter: database.Eq("id", spIDs[i]), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		yt, err := db.Select(root, "sp_yeu_thich", database.SelectOpt{Select: "nguoi_tao", Filter: database.Eq("cong_ty_id", ctIDs[i]), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		nc, err := db.Select(root, "nhap_cho", database.SelectOpt{Select: "nguoi_dung", Filter: database.Eq("cong_ty_id", ctIDs[i]), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		return js(omap.Of("sp", sp, "yt", yt, "nc", nc))
	}
	cu := `{"sp":[{"nguoi_tao":"zz_ren.cu","nguoi_sua":"zz_ren.cu","nguoi_duyet":"zz_ren.cu"}],"yt":[{"nguoi_tao":"zz_ren.cu"}],"nc":[{"nguoi_dung":"zz_ren.cu"}]}`
	moi := strings.ReplaceAll(cu, "zz_ren.cu", "zz_ren.moi")

	// transaction lỗi sau khi đổi -> huỷ hết
	loi := errors.New("ZZ huỷ")
	if err := db.Tx(root, func(ctx context.Context) error {
		if err := s.RenameUsername(ctx, ctIDs[0], "zz_ren.cu", "zz_ren.moi"); err != nil {
			return err
		}
		return loi
	}); !errors.Is(err, loi) {
		t.Fatalf("muốn lỗi tiêm, được %v", err)
	}
	if got := doc(0); got != cu {
		t.Fatalf("transaction huỷ mà dữ liệu đã đổi: %s", got)
	}

	if err := db.Tx(root, func(ctx context.Context) error {
		return s.RenameUsername(ctx, ctIDs[0], "zz_ren.cu", "zz_ren.moi")
	}); err != nil {
		t.Fatal(err)
	}
	if got := doc(0); got != moi {
		t.Fatalf("công ty A sau đổi tên:\n%s\nmuốn:\n%s", got, moi)
	}
	if got := doc(1); got != cu {
		t.Fatalf("công ty B không được đổi:\n%s", got)
	}
	// so không phân biệt hoa thường như bên đọc luật ẩn giá; _ là chữ thường, không phải ký tự đại diện
	for i, want := range []string{"zz_ren.moi", "zzxren.cu"} {
		sp, err := db.Select(root, "db_san_pham", database.SelectOpt{Select: "nguoi_tao", Filter: database.Eq("id", phuIDs[i]), NoScope: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(sp) != 1 || jsval.S(sp[0].Val("nguoi_tao")) != want {
			t.Fatalf("sản phẩm %s: nguoi_tao %v, muốn %s", maPhu[i], sp, want)
		}
	}
}
