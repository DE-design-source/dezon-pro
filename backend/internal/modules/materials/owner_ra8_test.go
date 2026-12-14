package materials

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func la404Combo(err error) bool {
	st, _ := apperr.Status(err)
	return err != nil && st == 404 && err.Error() == loiComboLa
}

func maCombo(r []any) []string {
	out := []string{}
	for _, x := range r {
		out = append(out, jsval.S(jsval.AsMap(x).Val("ma")))
	}
	return out
}

// comboRepo: SP 1 (c1) có combo trỏ SP 7 (c1), 8 (công ty c2), 9 (kho chung Dezon "dz"); dungKho = công ty c1 dùng kho chung.
func comboRepo(dungKho bool) *pcRepo {
	sp := map[string]*omap.Map{
		"1": omap.Of("id", 1.0, "ma_sp", "M1", "ten_sp", "SP 1", "cong_ty_id", "c1"),
		"7": omap.Of("id", 7.0, "ma_sp", "M7", "ten_sp", "SP 7", "cong_ty_id", "c1"),
		"8": omap.Of("id", 8.0, "ma_sp", "M8", "ten_sp", "SP 8", "cong_ty_id", "c2", "gia_ban_le", 777777.0, "nha_cung_cap", "NCC bí mật"),
		"9": omap.Of("id", 9.0, "ma_sp", "M9", "ten_sp", "SP 9", "cong_ty_id", "dz"),
		"5": omap.Of("id", 5.0, "ma_sp", "M5", "ten_sp", "SP 5", "cong_ty_id", nil),
	}
	return &pcRepo{sel: func(table, filter string, _ bool) []*omap.Map {
		switch table {
		case "db_san_pham":
			out := []*omap.Map{}
			if k, ok := strings.CutPrefix(filter, "id=eq."); ok && sp[k] != nil {
				out = append(out, sp[k].Clone())
			}
			if k, ok := strings.CutPrefix(filter, "id=in.("); ok {
				for _, id := range strings.Split(strings.TrimSuffix(k, ")"), ",") {
					if sp[id] != nil {
						out = append(out, sp[id].Clone())
					}
				}
			}
			return out
		case "sp_combo":
			if filter == "sp_id=eq.1" {
				return []*omap.Map{omap.Of("id", 1.0, "sp_id", 1.0, "sp_kem_id", 7.0), omap.Of("id", 2.0, "sp_id", 1.0, "sp_kem_id", 8.0),
					omap.Of("id", 3.0, "sp_id", 1.0, "sp_kem_id", 9.0), omap.Of("id", 4.0, "sp_id", 1.0, "sp_kem_id", 5.0)}
			}
		case "cong_ty":
			if filter == "id=eq.c1" {
				return []*omap.Map{omap.Of("id", "c1", "dung_sp_dezon", dungKho)}
			}
			if filter == "la_cong_ty_chinh=is.true" {
				return []*omap.Map{omap.Of("id", "dz", "ma", "dezon")}
			}
		}
		return nil
	}}
}

// RA8 (lộ sang công ty khác, có từ trước): GetCombo đọc sản phẩm đi kèm theo id với NoScope, SetCombo nhận id bất kỳ -> công ty c1
// gắn id SP của c2 rồi đọc đủ dòng (giá, NCC). Sau sửa: combo chỉ còn SP của c1 và kho chung khi c1 được dùng; ghi id lạ -> 404.
func TestRA8ComboKhacCongTy(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
	for _, c := range []struct {
		dungKho bool
		muon    string
	}{{true, "M7,M9"}, {false, "M7"}} {
		s, _ := newSvc(comboRepo(c.dungKho), nil)
		s.access = itemAccess{}
		r, err := s.GetComboFor(ctx, itemActor, "1")
		if err != nil || strings.Join(maCombo(r), ",") != c.muon {
			t.Errorf("dùng kho %v: GetCombo %v %v, muốn %s", c.dungKho, maCombo(r), err, c.muon)
		}
	}
	// super (không có công ty): thấy hết như cũ
	s, _ := newSvc(comboRepo(false), nil)
	s.access = itemAccess{}
	sup := &actor.Actor{UID: "S", U: "super", R: "super"}
	if r, err := s.GetComboFor(context.Background(), sup, "1"); err != nil || strings.Join(maCombo(r), ",") != "M7,M8,M9,M5" {
		t.Errorf("super: %v %v", maCombo(r), err)
	}

	ghi := func(dungKho bool, items ...any) (*pcRepo, error) {
		repo := comboRepo(dungKho)
		s, _ := newSvc(repo, nil)
		s.access = itemAccess{}
		_, err := s.SetComboGated(ctx, itemActor, "1", items)
		return repo, err
	}
	for _, it := range [][]any{
		{omap.Of("id", 8.0)},                     // SP công ty khác
		{omap.Of("id", 7.0), omap.Of("id", "8")}, // lẫn trong danh sách hợp lệ
		{omap.Of("id", 9.0)},                     // kho chung khi công ty KHÔNG dùng
		{omap.Of("id", 5.0)},                     // không rõ công ty: đóng
		{omap.Of("id", 404.0)},                   // không tồn tại
		{omap.Of("id", "abc")},                   // không phải id
		{omap.Of("id", 7.0), omap.Of("id", 8.5)}, // không phải id
	} {
		if repo, err := ghi(false, it...); !la404Combo(err) || len(repo.ghi()) != 0 {
			t.Errorf("%s: %v %v", js(it), err, repo.ghi())
		}
	}
	if repo, err := ghi(true, omap.Of("id", 7.0), omap.Of("id", "9")); err != nil || !strings.Contains(strings.Join(repo.ghi(), "|"), "2 sản phẩm") {
		t.Errorf("SP mình + kho chung: %v %v", err, repo.ghi())
	}
	// chưa nối Access (golden đối chiếu Node): không kiểm
	repo := comboRepo(false)
	s, _ = newSvc(repo, nil)
	if _, err := s.SetComboGated(ctx, itemActor, "1", []any{omap.Of("id", 8.0)}); err != nil {
		t.Errorf("không Access: %v", err)
	}
}

// RA8 (DB): như TestRA8ComboKhacCongTy trên database thử - công ty A không gắn / không đọc được SP của công ty B qua combo,
// kể cả liên kết đã lọt vào từ trước.
func TestRA8ComboKhacCongTyDB(t *testing.T) {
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
	const loc = "ma_sp=in.(ZZ_RA8CB_A,ZZ_RA8CB_A2,ZZ_RA8CB_B)"
	don := func() {
		sp, _ := db.Select(root, "db_san_pham", database.SelectOpt{Select: "id", Filter: loc, NoScope: true})
		ids := []any{}
		for _, r := range sp {
			ids = append(ids, r.Val("id"))
		}
		if len(ids) > 0 {
			_, _ = db.Remove(root, "sp_combo", "sp_id=in.("+joinIDs(ids)+")", ns)
			_, _ = db.Remove(root, "sp_combo", "sp_kem_id=in.("+joinIDs(ids)+")", ns)
		}
		_, _ = db.Remove(root, "db_san_pham", loc, ns)
		_, _ = db.Remove(root, "db_san_pham_history", loc, ns)
		ct, _ := db.Select(root, "cong_ty", database.SelectOpt{Select: "id", Filter: "ma=in.(zz-ra8cb-a,zz-ra8cb-b)", NoScope: true})
		for _, c := range ct {
			_, _ = db.Remove(root, "audit_log", database.Eq("cong_ty_id", c.Val("id")), ns)
			_, _ = db.Remove(root, "cong_ty", database.Eq("id", c.Val("id")), ns)
		}
	}
	don()
	t.Cleanup(func() { don(); db.Close() })
	ctID := map[string]any{}
	spID := map[string]any{}
	for _, k := range []string{"a", "b"} {
		ct, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_RA8CB_"+k, "ma", "zz-ra8cb-"+k), ns)
		if err != nil {
			t.Fatal(err)
		}
		ctID[k] = ct[0].Val("id")
	}
	for _, x := range [][2]string{{"a", "ZZ_RA8CB_A"}, {"a", "ZZ_RA8CB_A2"}, {"b", "ZZ_RA8CB_B"}} {
		r, err := db.InsertOne(root, "db_san_pham", omap.Of("ma_sp", x[1], "ten_sp", "ZZ sp "+x[1], "cong_ty_id", ctID[x[0]], "nganh", "den",
			"gia_ban_le", 777777.0, "nha_cung_cap", "NCC bí mật "+x[0]), ns)
		if err != nil {
			t.Fatal(err)
		}
		spID[x[1]] = r[0].Val("id")
	}
	deps := stubDeps{repo: db}
	s := New(Deps{DB: db, Repo: db, Auditor: deps, Users: deps, UserFmt: deps, Notifier: deps, Admins: deps, Uploader: &fakeUploader{},
		Access: itemAccess{}})
	ctxA := tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ctID["a"]})
	a := &actor.Actor{U: "zz_ra8cb_admin", R: "admin", CT: jsval.S(ctID["a"])}
	// đối chứng: công ty A không đọc thẳng được SP của B
	if r, err := s.GetDbProductFor(ctxA, a, spID["ZZ_RA8CB_B"]); err != nil || r != nil {
		t.Fatalf("đọc thẳng SP của B: %v %s", err, js(r))
	}
	if _, err := s.SetComboGated(ctxA, a, spID["ZZ_RA8CB_A"], []any{omap.Of("id", spID["ZZ_RA8CB_B"], "soLuong", 1.0)}); !la404Combo(err) {
		t.Errorf("gắn SP công ty B: %v", err)
	}
	if n, _ := db.Select(root, "sp_combo", database.SelectOpt{Filter: database.Eq("sp_id", spID["ZZ_RA8CB_A"]), NoScope: true}); len(n) != 0 {
		t.Errorf("đã ghi liên kết sang công ty B: %s", js(n))
	}
	if _, err := s.SetComboGated(ctxA, a, spID["ZZ_RA8CB_A"], []any{omap.Of("id", spID["ZZ_RA8CB_A2"], "soLuong", 1.0)}); err != nil {
		t.Fatalf("gắn SP cùng công ty: %v", err)
	}
	// liên kết sang công ty B lọt vào từ trước (bản cũ không kiểm)
	if _, err := db.InsertOne(root, "sp_combo", omap.Of("sp_id", spID["ZZ_RA8CB_A"], "sp_kem_id", spID["ZZ_RA8CB_B"], "so_luong", 1.0, "sort_no", 1.0), ns); err != nil {
		t.Fatal(err)
	}
	r, err := s.GetComboFor(ctxA, a, spID["ZZ_RA8CB_A"])
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(maCombo(r), ","); got != "ZZ_RA8CB_A2" {
		t.Errorf("combo của A: %s (muốn chỉ ZZ_RA8CB_A2, không có SP của công ty B)", got)
	}
}

// ra8Repo: kho giả có trạng thái - sản phẩm lọc theo id / mã (sắp theo id), yêu cầu xoá lưu lại, ghi nhận lệnh xoá.
type ra8Repo struct {
	*pcRepo
	sp  []*omap.Map
	req *omap.Map
	xoa []string
}

func (r *ra8Repo) InsertOne(ctx context.Context, table string, row *omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	if table == "delete_requests" {
		r.req = row.Clone().Set("id", 31.0)
		return []*omap.Map{r.req}, nil
	}
	return r.pcRepo.InsertOne(ctx, table, row, opt...)
}

func (r *ra8Repo) Update(ctx context.Context, table, filter string, patch *omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	r.calls = append(r.calls, "update "+table+" "+filter)
	if table == "delete_requests" && r.req != nil {
		return []*omap.Map{r.req}, nil
	}
	return nil, nil
}

func (r *ra8Repo) Remove(ctx context.Context, table, filter string, opt ...database.Opt) ([]*omap.Map, error) {
	r.xoa = append(r.xoa, table+" "+filter)
	return nil, nil
}

func newRa8Repo(rows ...*omap.Map) *ra8Repo {
	r := &ra8Repo{sp: rows}
	r.pcRepo = &pcRepo{sel: func(table, filter string, _ bool) []*omap.Map {
		switch table {
		case "db_san_pham":
			out := []*omap.Map{}
			for _, x := range r.sp {
				if strings.HasPrefix(filter, "id=eq.") && jsval.ToString(x.Val("id")) == strings.TrimPrefix(filter, "id=eq.") ||
					strings.HasPrefix(filter, "ma_sp=eq.") && jsval.S(x.Val("ma_sp")) == strings.TrimPrefix(filter, "ma_sp=eq.") {
					out = append(out, x.Clone())
				}
			}
			return out
		case "delete_requests":
			if r.req != nil {
				return []*omap.Map{r.req.Clone()}
			}
		}
		return nil
	}}
	return r
}

// RA8: yêu cầu xoá chỉ có mã (không id) được kiểm lúc GỬI theo dòng id nhỏ nhất của mã (sản phẩm của chính A), còn lúc admin
// DUYỆT thì xoá lại theo mã -> trúng dòng id nhỏ nhất LÚC ĐÓ. A gửi yêu cầu xoá "X-1" (đang trỏ SP id 5 của A), rồi đổi mã SP
// của mình -> trước khi sửa, admin duyệt thì SP id 7 của B bị xoá. Sau sửa: yêu cầu ghi id 5 của dòng đã kiểm, duyệt chỉ xoá id 5.
func TestRA8YeuCauXoaDoiDong(t *testing.T) {
	_, _, _, ctx := itemSvc(itemAccess{})
	spA5 := spMau.Clone().Set("id", 5.0).Set("ma_sp", "X-1").Set("ten_sp", "Đèn của an").Set("nguoi_tao", "an").Set("nhom_bt", nil)
	spB7 := spMau.Clone().Set("id", 7.0).Set("ma_sp", "X-1").Set("ten_sp", "Đèn của B").Set("nguoi_tao", "B").Set("nhom_bt", nil)
	r := newRa8Repo(spA5, spB7)
	s, _ := newSvc(r, nil)
	s.access = chuAccess{luat: luatGiaB}
	// đối chứng: gửi kèm id 7 (SP của B) -> 403
	if _, err := s.RequestDeleteProducts(ctx, itemActor, []any{omap.Of("maSP", "X-1", "id", "7")}, nil); !la403(err, loiDoiMaB) {
		t.Fatalf("gửi id 7: %v", err)
	}
	// mã không còn sản phẩm nào: từ chối (không để lúc duyệt xoá theo mã trúng sản phẩm tạo sau)
	if _, err := s.RequestDeleteProducts(ctx, itemActor, []any{omap.Of("maSP", "X-404")}, nil); err == nil || r.req != nil {
		t.Errorf("gửi mã không có: %v %v", err, r.req)
	}
	r.req = nil
	// 1) A gửi yêu cầu xoá theo mã: kiểm trúng SP id 5 của chính A -> được, yêu cầu ghi id 5
	if _, err := s.RequestDeleteProducts(ctx, itemActor, []any{omap.Of("maSP", "X-1", "ten", "Đèn của an")}, nil); err != nil {
		t.Fatalf("gửi theo mã: %v", err)
	}
	if got := jsval.S(r.req.Val("items")); got != `[{"maSP":"X-1","id":"5","ten":"Đèn của an"}]` {
		t.Errorf("items đã lưu: %s", got)
	}
	// 2) A đổi mã SP của mình (được: SP do chính A tạo)
	if _, err := s.UpdateProductGated(ctx, itemActor, "5", omap.Of("MÃ SẢN PHẨM", "X-9")); err != nil {
		t.Fatalf("đổi mã SP của A: %v", err)
	}
	r.sp = []*omap.Map{spA5.Clone().Set("ma_sp", "X-9"), spB7}
	// 3) admin (không có luật) duyệt yêu cầu
	s2, _ := newSvc(r, nil)
	s2.access = chuAccess{}
	ad := &actor.Actor{UID: "AD", U: "quan_tri", R: "admin", CT: "c1"}
	out, err := s2.ResolveDeleteRequest(ctx, ad, 31.0, true, nil)
	if err != nil || jsval.ToNumber(out.Val("deleted")) != 1 {
		t.Errorf("duyệt: %v %s", err, js(out))
	}
	xoa5 := false
	for _, x := range r.xoa {
		if x == "db_san_pham id=eq.7" {
			t.Errorf("LỖ: yêu cầu xoá A gửi (kiểm theo SP của A) xoá SP id 7 của B")
		}
		xoa5 = xoa5 || x == "db_san_pham id=eq.5"
	}
	if !xoa5 {
		t.Errorf("không xoá SP id 5 của A: %v", r.xoa)
	}

	// người KHÔNG có luật: yêu cầu giữ như cũ (không đọc database, id rỗng)
	r2 := newRa8Repo(spA5, spB7)
	s3, _ := newSvc(r2, nil)
	s3.access = chuAccess{}
	if _, err := s3.RequestDeleteProducts(ctx, itemActor, []any{omap.Of("maSP", "X-1")}, nil); err != nil {
		t.Fatal(err)
	}
	if got := jsval.S(r2.req.Val("items")); got != `[{"maSP":"X-1","id":"","ten":""}]` {
		t.Errorf("không luật, items: %s", got)
	}
}
