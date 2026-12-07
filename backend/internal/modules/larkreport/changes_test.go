package larkreport

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// chgFake: ContentRepo rỗng + ChangesRepo giả theo công ty.
type chgFake struct {
	proj      map[string]map[string]*ProjectChanges // công ty -> mã dự án
	prod      map[string]map[string]*ProductChanges // công ty -> id SP
	owners    []string
	closed    bool
	ownerCall int
	gotFrom   time.Time
	gotTo     time.Time
}

func (f *chgFake) NewProjects(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}
func (f *chgFake) UpdatedProjects(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}
func (f *chgFake) NewProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}
func (f *chgFake) UpdatedProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}
func (f *chgFake) NewSuppliers(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}
func (f *chgFake) WeekQuotations(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}
func (f *chgFake) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return nil, 0, nil
}

func (f *chgFake) ProjectChanges(_ context.Context, co, ma string, from, to time.Time) (*ProjectChanges, error) {
	f.gotFrom, f.gotTo = from, to
	if p := f.proj[co][ma]; p != nil {
		c := *p
		c.Changes = append([]Change(nil), p.Changes...)
		return &c, nil
	}
	return nil, nil
}

func (f *chgFake) ProductChanges(_ context.Context, co, id string, from, to time.Time) (*ProductChanges, error) {
	f.gotFrom, f.gotTo = from, to
	if p := f.prod[co][id]; p != nil {
		c := *p
		c.Changes = append([]Change(nil), p.Changes...)
		return &c, nil
	}
	return nil, nil
}

func (f *chgFake) ProductOwners(context.Context, string, string) ([]string, bool, error) {
	f.ownerCall++
	return f.owners, f.closed, nil
}

// chgAccess: quyền giả. can = tab xem được; secure = nhóm số bị ẩn; items = mục tab sanpham bị bỏ xem; owner = luật theo người tạo.
type chgAccess struct {
	can       map[string]bool
	legacy    bool
	secure    map[string]bool
	secureErr error
	items     map[string]bool
	owner     contracts.OwnerRules
	cats      map[string]bool
}

func (f *chgAccess) Can(_ context.Context, _ *actor.Actor, module, tab, action string) (bool, error) {
	return module == "qs" && action == "view" && f.can[tab], nil
}
func (f *chgAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) {
	return f.legacy, nil
}
func (f *chgAccess) ItemDenied(_ context.Context, _ *actor.Actor, module, tab, item, _ string) bool {
	return module == "qs" && tab == "sanpham" && f.items[item]
}
func (f *chgAccess) SecureHidden(_ context.Context, _ *actor.Actor, _, secure string) bool {
	return f.secure[secure]
}
func (f *chgAccess) SecureHiddenErr(_ context.Context, _ *actor.Actor, _, secure string) (bool, error) {
	return f.secure[secure], f.secureErr
}
func (f *chgAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return f.owner, nil
}
func (f *chgAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	if f.cats == nil {
		return nil, nil
	}
	return chgCats(f.cats), nil
}

type chgCats map[string]bool

func (c chgCats) Can(string, string) bool                    { return true }
func (c chgCats) Hidden(tab, code string) bool               { return tab == "boc" && c[code] }
func (c chgCats) Denied(string, string, string, string) bool { return false }

// chgOwner: luật theo người tạo giả: "<owner>|<item>" bị bỏ xem.
type chgOwner map[string]bool

func (r chgOwner) Denied(tab, owner, item, _ string) bool {
	return tab == "sanpham" && r[owner+"|"+item]
}
func (r chgOwner) Has(owner string) bool {
	for k := range r {
		if strings.HasPrefix(k, owner+"|") {
			return true
		}
	}
	return false
}

var chgNow = time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC)

func chgSvc(f *chgFake, acc contracts.AccessChecker) *Service {
	s := New(Deps{Repo: newCoreRepo(), Content: f, Access: acc})
	s.now = func() time.Time { return chgNow }
	return s
}

func chgCtx(co string) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{CongTyID: co})
}

func chgStatus(err error) int {
	var ae *apperr.AppError
	if errors.As(err, &ae) {
		return ae.Status
	}
	return 0
}

func chgSec(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }

func chgRows(t *testing.T, r *omap.Map) []*omap.Map {
	t.Helper()
	list, _ := r.Val("changes").([]any)
	out := make([]*omap.Map, len(list))
	for i, x := range list {
		out[i] = x.(*omap.Map)
	}
	return out
}

func TestChangesArgs(t *testing.T) {
	f := &chgFake{proj: map[string]map[string]*ProjectChanges{"c1": {"DA1": {Title: "Nhà A"}}}}
	s := chgSvc(f, &chgAccess{can: map[string]bool{"duan": true, "sanpham": true}})
	ctx, a := chgCtx("c1"), &actor.Actor{U: "nv", R: "staff"}
	from := chgSec(chgNow.Add(-time.Hour))
	cases := []struct {
		name               string
		a                  *actor.Actor
		ctx                context.Context
		da, spid, from, to string
		want               int
	}{
		{"chưa đăng nhập", nil, ctx, "DA1", "", "", "", 401},
		{"thiếu đối tượng", a, ctx, "", "", "", "", 400},
		{"cả hai", a, ctx, "DA1", "5", "", "", 400},
		{"spid sai", a, ctx, "", "abc", "", "", 400},
		{"spid âm", a, ctx, "", "-3", "", "", 400},
		{"from sai", a, ctx, "DA1", "", "x", "", 400},
		{"from sau to", a, ctx, "DA1", "", chgSec(chgNow), chgSec(chgNow.Add(-time.Hour)), 400},
		{"quá 31 ngày", a, ctx, "DA1", "", chgSec(chgNow.Add(-40 * 24 * time.Hour)), chgSec(chgNow), 400},
		{"super chưa chọn công ty", a, context.Background(), "DA1", "", from, "", 400},
	}
	for _, c := range cases {
		_, err := s.Changes(c.ctx, c.a, c.da, c.spid, c.from, c.to)
		if got := chgStatus(err); got != c.want {
			t.Errorf("%s: mã lỗi %d, muốn %d (%v)", c.name, got, c.want, err)
		}
	}
	// thiếu from / to: 7 ngày gần nhất
	r, err := s.Changes(ctx, a, "DA1", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !f.gotTo.Equal(chgNow) || !f.gotFrom.Equal(chgNow.Add(-7*24*time.Hour)) {
		t.Fatalf("khoảng mặc định sai: %v - %v", f.gotFrom, f.gotTo)
	}
	if got := strings.Join(r.Keys(), ","); got != "kind,title,from,to,changes" {
		t.Fatalf("thứ tự khoá %q", got)
	}
	if r.Val("kind") != "project" || r.Val("title") != "Nhà A" {
		t.Fatalf("kết quả sai: %v %v", r.Val("kind"), r.Val("title"))
	}
	// khoảng truyền vào
	f0, t0 := chgNow.Add(-48*time.Hour), chgNow.Add(-24*time.Hour)
	if _, err := s.Changes(ctx, a, "DA1", "", chgSec(f0), chgSec(t0)); err != nil {
		t.Fatal(err)
	}
	if !f.gotFrom.Equal(f0) || !f.gotTo.Equal(t0) {
		t.Fatalf("khoảng sai: %v - %v", f.gotFrom, f.gotTo)
	}
}

func TestChangesAccessAndCompany(t *testing.T) {
	f := &chgFake{
		proj: map[string]map[string]*ProjectChanges{"c1": {"DA1": {Title: "Nhà A"}}},
		prod: map[string]map[string]*ProductChanges{"c1": {"7": {Title: "Bồn cầu", Ma: "BC1", CompanyID: "c1"}}},
	}
	a := &actor.Actor{U: "nv", R: "staff"}
	// không có quyền tab -> 403
	s := chgSvc(f, &chgAccess{can: map[string]bool{"sanpham": true}})
	if _, err := s.Changes(chgCtx("c1"), a, "DA1", "", "", ""); chgStatus(err) != 403 {
		t.Fatalf("không quyền Dự án: %v", err)
	}
	s = chgSvc(f, &chgAccess{can: map[string]bool{"duan": true}})
	if _, err := s.Changes(chgCtx("c1"), a, "", "7", "", ""); chgStatus(err) != 403 {
		t.Fatalf("không quyền Danh sách sản phẩm: %v", err)
	}
	// tài khoản chưa phân quyền (LegacyAny) vẫn xem được
	s = chgSvc(f, &chgAccess{legacy: true})
	if _, err := s.Changes(chgCtx("c1"), a, "DA1", "", "", ""); err != nil {
		t.Fatalf("legacy: %v", err)
	}
	// công ty khác / không có -> 404
	s = chgSvc(f, &chgAccess{can: map[string]bool{"duan": true, "sanpham": true}})
	for _, c := range []struct{ co, da, spid string }{{"c2", "DA1", ""}, {"c2", "", "7"}, {"c1", "DA9", ""}, {"c1", "", "8"}} {
		if _, err := s.Changes(chgCtx(c.co), a, c.da, c.spid, "", ""); chgStatus(err) != 404 {
			t.Errorf("%+v: muốn 404, được %v", c, err)
		}
	}
	r, err := s.Changes(chgCtx("c1"), a, "", "7", "", "")
	if err != nil || r.Val("kind") != "product" || r.Val("title") != "Bồn cầu" {
		t.Fatalf("sản phẩm: %v %v", r, err)
	}
	// nguồn dữ liệu không cài ChangesRepo -> 503
	s2 := New(Deps{Repo: newCoreRepo(), Content: chgOnlyContent{f}})
	if _, err := s2.Changes(chgCtx("c1"), a, "DA1", "", "", ""); chgStatus(err) != 503 {
		t.Fatalf("thiếu ChangesRepo: %v", err)
	}
}

// chgOnlyContent: chỉ có ContentRepo (không ChangesRepo).
type chgOnlyContent struct{ ContentRepo }

func TestChangesSortLimitCats(t *testing.T) {
	var list []Change
	for i := 0; i < 250; i++ {
		at := chgNow.Add(-time.Duration((i*37)%250+1) * time.Minute)
		c := Change{At: at, What: "Thông tin dự án"}
		if i%50 == 0 {
			c.What, c.Detail, c.cat = "Bóc tách", "Thêm 1 dòng ở hạng mục 3.1", "3.1"
		}
		list = append(list, c)
	}
	f := &chgFake{proj: map[string]map[string]*ProjectChanges{"c1": {"DA1": {Title: "Nhà A", Changes: list}}}}
	s := chgSvc(f, &chgAccess{can: map[string]bool{"duan": true}})
	a := &actor.Actor{U: "nv", R: "staff"}
	r, err := s.Changes(chgCtx("c1"), a, "DA1", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	rows := chgRows(t, r)
	if len(rows) != chgMax {
		t.Fatalf("số dòng %d, muốn %d", len(rows), chgMax)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Val("at").(string) < rows[i].Val("at").(string) {
			t.Fatalf("chưa sắp mới nhất trước ở dòng %d", i)
		}
	}
	if got := strings.Join(rows[0].Keys(), ","); got != "at,who,what,detail" {
		t.Fatalf("khoá dòng %q", got)
	}
	// hạng mục 3.1 bị ẩn ở Bóc tách -> bỏ dòng bóc tách của hạng mục đó
	s = chgSvc(f, &chgAccess{can: map[string]bool{"duan": true}, cats: map[string]bool{"3.1": true}})
	r, err = s.Changes(chgCtx("c1"), a, "DA1", "", chgSec(chgNow.Add(-10*24*time.Hour)), chgSec(chgNow))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range chgRows(t, r) {
		if x.Val("what") == "Bóc tách" {
			t.Fatal("dòng bóc tách thuộc hạng mục bị ẩn vẫn còn")
		}
	}
}

// chgProduct: sản phẩm mã SP1 của u2 với lịch sử đủ loại trường.
func chgProduct() *chgFake {
	at := func(m int) time.Time { return chgNow.Add(-time.Duration(m) * time.Minute) }
	ch := []Change{
		{At: at(1), What: "Giá bán lẻ", Detail: "100 → 120", field: "GIÁ BÁN LẺ"},
		{At: at(2), What: "Chiết khấu đại lý (%)", Detail: "10 → 12", field: "CHIẾT KHẤU ĐẠI LÝ (%)"},
		{At: at(3), What: "Giá đại lý", Detail: "90 → 105", field: "GIÁ ĐẠI LÝ"},
		{At: at(4), What: "Giá bán bộ nguồn", Detail: "5 → 6", field: "GIÁ BÁN BỘ NGUỒN"},
		{At: at(5), What: "Thương hiệu", Detail: "A → B", field: "THƯƠNG HIỆU"},
		{At: at(6), What: "Tên sản phẩm", Detail: "X → Y", field: "TÊN SẢN PHẨM"},
		{At: at(7), What: "Mã sản phẩm", Detail: "SP0 → SP1", field: "MÃ SẢN PHẨM"},
		{At: at(8), What: "Giá vốn nhập", Detail: "1 → 2", field: "GIÁ VỐN NHẬP"},
	}
	return &chgFake{
		prod: map[string]map[string]*ProductChanges{"c1": {"7": {Title: "SP1", Ma: "SP1", CompanyID: "c1",
			Owner: contracts.OwnerKey("u2", "NCC A"), Changes: ch}}},
		owners: []string{contracts.OwnerKey("u2", "NCC A")},
	}
}

// chgHidden: trường (what) bị ẩn -> kiểm detail rỗng.
func chgHidden(t *testing.T, r *omap.Map) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, x := range chgRows(t, r) {
		if x.Val("hidden") == true {
			if x.Val("detail") != "" {
				t.Fatalf("%v bị ẩn mà còn chi tiết %v", x.Val("what"), x.Val("detail"))
			}
			if got := strings.Join(x.Keys(), ","); got != "at,who,what,detail,hidden" {
				t.Fatalf("khoá dòng ẩn %q", got)
			}
			out[x.Val("what").(string)] = true
		}
	}
	return out
}

func TestChangesProductHidden(t *testing.T) {
	a := &actor.Actor{U: "nv", R: "staff"}
	can := map[string]bool{"sanpham": true}
	prices := []string{"Giá bán lẻ", "Chiết khấu đại lý (%)", "Giá đại lý"}
	cases := []struct {
		name   string
		acc    *chgAccess
		closed bool
		want   []string
		title  string
	}{
		{"không giới hạn", &chgAccess{can: can}, false, nil, "SP1"},
		{"ẩn giá NCC", &chgAccess{can: can, secure: map[string]bool{"giaNCC": true}}, false,
			append(append([]string{}, prices...), "Giá bán bộ nguồn", "Giá vốn nhập"), "SP1"},
		{"ẩn nhóm vốn", &chgAccess{can: can, secure: map[string]bool{"von": true}}, false,
			append(append([]string{}, prices...), "Giá vốn nhập"), "SP1"},
		{"bỏ xem mục thương hiệu", &chgAccess{can: can, items: map[string]bool{"thuong_hieu": true}}, false,
			[]string{"Thương hiệu"}, "SP1"},
		{"bỏ xem %CK -> ẩn cả ba giá", &chgAccess{can: can, items: map[string]bool{"ck_dai_ly_pct": true}}, false,
			append(append([]string{}, prices...), "Giá vốn nhập"), "SP1"},
		{"theo người tạo: giá + mã", &chgAccess{can: can, owner: chgOwner{contracts.OwnerKey("u2", "NCC A") + "|gia_ban_le": true,
			contracts.OwnerKey("u2", "NCC A") + "|ma_sp": true}}, false,
			append(append([]string{}, prices...), "Giá vốn nhập", "Mã sản phẩm"), ""},
		{"luật người khác không áp", &chgAccess{can: can, owner: chgOwner{"u9|gia_ban_le": true}}, false, nil, "SP1"},
		{"không chắc chủ -> ẩn ba giá", &chgAccess{can: can, owner: chgOwner{"u9|gia_ban_le": true}}, true,
			append(append([]string{}, prices...), "Giá vốn nhập"), "SP1"},
	}
	for _, c := range cases {
		f := chgProduct()
		f.closed = c.closed
		s := chgSvc(f, c.acc)
		r, err := s.Changes(chgCtx("c1"), a, "", "7", "", "")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := chgHidden(t, r)
		if len(got) != len(c.want) {
			t.Errorf("%s: ẩn %v, muốn %v", c.name, got, c.want)
		}
		for _, w := range c.want {
			if !got[w] {
				t.Errorf("%s: %q chưa bị ẩn (ẩn: %v)", c.name, w, got)
			}
		}
		if r.Val("title") != c.title {
			t.Errorf("%s: title %q, muốn %q", c.name, r.Val("title"), c.title)
		}
		for _, x := range chgRows(t, r) {
			if x.Val("hidden") != true && x.Val("detail") == "" {
				t.Errorf("%s: %v không ẩn mà mất chi tiết", c.name, x.Val("what"))
			}
		}
	}
	// lỗi đọc quyền -> trả lỗi, không trả số
	f := chgProduct()
	s := chgSvc(f, &chgAccess{can: can, secureErr: errors.New("db")})
	if _, err := s.Changes(chgCtx("c1"), a, "", "7", "", ""); err == nil {
		t.Fatal("lỗi đọc quyền phải trả lỗi")
	}
	// không có luật theo người tạo -> không đọc chủ
	f = chgProduct()
	s = chgSvc(f, &chgAccess{can: can})
	if _, err := s.Changes(chgCtx("c1"), a, "", "7", "", ""); err != nil || f.ownerCall != 0 {
		t.Fatalf("đọc chủ khi không có luật: %d %v", f.ownerCall, err)
	}
}

func TestChgHelpers(t *testing.T) {
	for _, c := range []struct{ field, old, new, want string }{
		{"GIÁ BÁN LẺ", "100", "120", "100 → 120"},
		{"GHI CHÚ", "", "mới", "(trống) → mới"},
		{"GHI CHÚ", "cũ", "", "cũ → (trống)"},
		{"GHI CHÚ", "", "", ""},
		{chgCreateSP, "", "Bồn cầu (bởi An)", "Bồn cầu (bởi An)"},
	} {
		if got := chgDetail(c.field, c.old, c.new); got != c.want {
			t.Errorf("chgDetail(%q,%q,%q) = %q, muốn %q", c.field, c.old, c.new, got, c.want)
		}
	}
	for _, c := range []struct{ field, col, item string }{
		{"GIÁ BÁN LẺ", "gia_ban_le", "gia_ban_le"},
		{"GIÁ ĐẠI LÝ", "gia_dai_ly", "giaDaiLy"},
		{"ẢNH SẢN PHẨM", "anh_sp", "thumb"},
		{"LINK DATASHEET", "link_datasheet", "taiLieu"},
		{"CÔNG SUẤT (W)", "cong_suat_w", "thongSo"},
		{"TÊN SẢN PHẨM", "ten_sp", ""},
		{chgCreateSP, "", ""},
	} {
		col := chgCol(c.field)
		if col != c.col || chgItem(col) != c.item {
			t.Errorf("%q -> cột %q mục %q, muốn %q %q", c.field, col, chgItem(col), c.col, c.item)
		}
	}
	vn := func(h int) string { return chgNow.Add(time.Duration(h) * time.Hour).Format(time.RFC3339) }
	lines := []*omap.Map{
		omap.Of("ma_du_an", "DA1", "nhom", "3.1", "created_at", vn(-1)),
		omap.Of("ma_du_an", "DA1", "nhom", "3.1", "created_at", vn(-2)),
		omap.Of("ma_du_an", "DA2", "nhom", "3.1", "created_at", vn(-2)),
		omap.Of("ma_du_an", "DA1", "nhom", "", "created_at", vn(-3)),
		omap.Of("ma_du_an", "DA1", "nhom", "3.1", "created_at", vn(-30)),
	}
	got := chgLineGroups(lines, func(m string) string {
		if m == "DA2" {
			return "Bản 2"
		}
		return ""
	})
	want := []string{"Thêm 2 dòng ở Phần thô", "Thêm 1 dòng ở Phần thô (Bản 2)", "Thêm 1 dòng", "Thêm 1 dòng ở Phần thô"}
	if len(got) != len(want) {
		t.Fatalf("nhóm bóc tách %+v", got)
	}
	for i, w := range want {
		if got[i].Detail != w || got[i].What != "Bóc tách" {
			t.Errorf("nhóm %d: %q, muốn %q", i, got[i].Detail, w)
		}
	}
	if !got[0].At.Equal(chgNow.Add(-time.Hour)) || got[0].cat != "3.1" {
		t.Errorf("nhóm đầu: %v %q", got[0].At, got[0].cat)
	}
}

// Chi tiết lịch sử sản phẩm dễ đọc: ảnh -> số ảnh, tài liệu -> tên file / "Đã đổi link", chữ dài cắt "…"; tên hạng mục theo mã cây.
func TestChgDetailReadable(t *testing.T) {
	long := strings.Repeat("á", 200)
	imgs := func(n int) string {
		ls := make([]string, n)
		for i := range ls {
			ls[i] = "/files/sp/17962" + strconv.Itoa(i) + "-1.jpg"
		}
		return strings.Join(ls, "\n")
	}
	for _, c := range []struct{ field, old, new, want string }{
		{"ẢNH SẢN PHẨM", imgs(5), imgs(4), "5 ảnh → 4 ảnh"},
		{"ẢNH SẢN PHẨM", "", imgs(3), "Thêm 3 ảnh"},
		{"ẢNH SẢN PHẨM", imgs(2), "", "Bỏ hết 2 ảnh"},
		{"ẢNH SẢN PHẨM", imgs(2), "/files/sp/a.jpg, /files/sp/b.jpg", "Đổi ảnh (2 ảnh)"},
		{"ẢNH SẢN PHẨM", `["/files/sp/a.jpg"]`, imgs(3), "1 ảnh → 3 ảnh"},
		{"THÔNG SỐ KỸ THUẬT", "", "/files/docs/1796268070771-norm_NR251901.pdf", "(trống) → norm_NR251901.pdf"},
		{"HƯỚNG DẪN CÀI ĐẶT", "/files/docs/1796268070771-a%20b.pdf", "/files/docs/1796268070772-c.pdf", "a b.pdf → c.pdf"},
		{"LINK DATASHEET", "https://a.vn/", "https://b.vn/x", "Đã đổi link"},
		{"LINK DATASHEET", "", "https://b.vn/x", "Thêm link"},
		{"LINK DATASHEET", "https://a.vn/", "", "Bỏ link"},
		{"LINK DATASHEET", "chưa có", "https://b.vn/x", "chưa có → https://b.vn/x"},
		{"TÍNH NĂNG", "dòng 1\n\ndòng  2", long, "dòng 1 dòng 2 → " + strings.Repeat("á", chgCut) + "…"},
		{chgCreateSP, "", long, strings.Repeat("á", chgCut) + "…"},
	} {
		if got := chgDetail(c.field, c.old, c.new); got != c.want {
			t.Errorf("chgDetail(%q) = %q, muốn %q", c.field, got, c.want)
		}
	}
	for code, want := range map[string]string{"3.1": "Phần thô", "3": "Xây dựng", "3.2.6": "Thiết bị điện",
		"3.2.6.1": "Thiết bị điện (3.2.6.1)", "Sân vườn": "Sân vườn", "9.9": "9.9"} {
		if got := chgCatName(code); got != want {
			t.Errorf("chgCatName(%q) = %q, muốn %q", code, got, want)
		}
	}
	for _, k := range []string{"area", "ptInfo", "cpCfg", "bgOrg", "vatHm", "mhExtra"} {
		if changeDataLabel(k) == "Dữ liệu khác" {
			t.Errorf("khoá %q chưa có nhãn", k)
		}
	}
}
