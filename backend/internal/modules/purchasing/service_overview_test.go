package purchasing

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// khoGop: kho giả có cả đường đọc từng dự án lẫn đường đọc gộp trên cùng dữ liệu; dem đếm lệnh đọc theo tên hàm.
type khoGop struct {
	*fakeRepo
	don, dx, bt []*omap.Map
	dong        map[string][]*omap.Map // bảng chi tiết -> dòng
	thieuBang   error
	dem         map[string]int
}

func (k *khoGop) loc(ten string, rows []*omap.Map, cot string, v any) []*omap.Map {
	k.dem[ten]++
	out := []*omap.Map{}
	for _, r := range rows {
		if x := r.Val(cot); x != nil && jsval.ToString(x) == jsval.ToString(v) {
			out = append(out, r)
		}
	}
	return out
}

func (k *khoGop) OrdersOfProject(_ context.Context, da any) ([]*omap.Map, error) {
	return k.loc("OrdersOfProject", k.don, "ma_du_an", da), nil
}
func (k *khoGop) OrderItems(_ context.Context, ma any) ([]*omap.Map, error) {
	return k.loc("OrderItems", k.dong[tblDonCT], "ma_don", ma), nil
}
func (k *khoGop) OrderByCode(_ context.Context, ma any) (*omap.Map, error) {
	return first(k.loc("OrderByCode", k.don, "ma_don", ma), nil)
}
func (k *khoGop) ProposalsOfProject(_ context.Context, da any) ([]*omap.Map, error) {
	return k.loc("ProposalsOfProject", k.dx, "ma_du_an", da), k.thieuBang
}
func (k *khoGop) ProposalItems(_ context.Context, table string, ma any) ([]*omap.Map, error) {
	return k.loc("ProposalItems", k.dong[table], "ma_de_xuat", ma), nil
}
func (k *khoGop) AllOrders(context.Context) ([]*omap.Map, error) {
	k.dem["AllOrders"]++
	return k.don, nil
}
func (k *khoGop) AllProposals(context.Context) ([]*omap.Map, error) {
	k.dem["AllProposals"]++
	return k.dx, k.thieuBang
}
func (k *khoGop) AllOrderItems(context.Context) ([]*omap.Map, error) {
	k.dem["AllOrderItems"]++
	return k.dong[tblDonCT], nil
}
func (k *khoGop) AllProposalItems(_ context.Context, table string) ([]*omap.Map, error) {
	k.dem["AllProposalItems"]++
	return k.dong[table], nil
}
func (k *khoGop) LinesOfProjects(_ context.Context, das []string) ([]*omap.Map, error) {
	k.dem["LinesOfProjects"]++
	out := []*omap.Map{}
	for _, r := range k.bt {
		for _, da := range das {
			if r.Val("ma_du_an") == da {
				out = append(out, r)
			}
		}
	}
	return out, nil
}

// khoDong: bộ đọc dòng bóc tách theo dự án (takeoff) trên cùng dữ liệu của khoGop.
type khoDong struct{ k *khoGop }

func (d khoDong) GetLines(_ context.Context, da any) ([]any, error) {
	out := []any{}
	for _, r := range d.k.loc("GetLines", d.k.bt, "ma_du_an", da) {
		l := btLine(jsval.S(r.Val("ma_sp")), jsval.S(r.Val("ten_sp")), strOr(r.Val("dvt"), "Cái"), jsval.S(r.Val("nha_cung_cap")), jsval.AsMap(r.Val("extra")))
		out = append(out, l.Set("thuongHieu", jsval.S(r.Val("thuong_hieu"))))
	}
	return out, nil
}

// khoMau: n lần bộ dự án mẫu (mỗi bộ 5 dự án, đủ kiểu nguồn giá) + đơn không thuộc dự án nào.
func khoMau(n int) *khoGop {
	k := &khoGop{fakeRepo: &fakeRepo{}, dong: map[string][]*omap.Map{}, dem: map[string]int{}}
	so := 0
	don := func(da any, ncc string, dong ...*omap.Map) {
		so++
		ma := fmt.Sprintf("MH-%d", so)
		k.don = append(k.don, omap.Of("ma_don", ma, "ma_du_an", da, "nha_cung_cap", ncc, "so_sp", 1.0, "tong_truoc_vat", 400.0, "vat_pct", 8.0,
			"vat", 32.0, "tong_cong", 432.0, "ngay_gui", fmt.Sprintf("2026-01-01T00:00:%02d+00:00", so%60)))
		for _, d := range dong {
			k.dong[tblDonCT] = append(k.dong[tblDonCT], d.Clone().Set("ma_don", ma))
		}
	}
	dx := func(da any, loai, ncc string, dong ...*omap.Map) {
		so++
		ma := fmt.Sprintf("DX-%d", so)
		k.dx = append(k.dx, dxTT(ma, ncc).Set("loai", loai).Set("ma_du_an", da))
		for _, d := range dong {
			k.dong[dxBang(loai)] = append(k.dong[dxBang(loai)], d.Clone().Set("ma_de_xuat", ma))
		}
	}
	bt := func(da, ma, ten, dvt, ncc string, extra *omap.Map) {
		k.bt = append(k.bt, omap.Of("ma_du_an", da, "ma_sp", ma, "ten_sp", ten, "dvt", dvt, "nha_cung_cap", ncc, "extra", extra))
	}
	dot := dotTT("1", 30, 129.6)
	for i := range n {
		da := func(j int) string { return fmt.Sprintf("DA%d-%d", i, j) }
		// 1: có dòng của b, của nhà cung cấp ẩn; đơn theo mã, theo tên, dòng gõ tay
		bt(da(1), "B-1", "Bồn cầu", "Cái", "NCC X", nil)
		bt(da(1), "N-1", "Gạch", "", "NCC Ẩn", omap.New())
		don(da(1), "NCC X", dongHang("B-1", "Bồn cầu"), dongHang("A-1", "Đèn"))
		don(da(1), "NCC Y", dongHang("", "Gõ tay"))
		dx(da(1), "ck", "NCC Z", dongHang("A-1", "Đèn"))
		dx(da(1), "tt", "NCC X", dot)
		dx(da(1), "tt", "NCC Ẩn", dot)
		// 2: không có dòng bị ẩn
		bt(da(2), "A-1", "Đèn", "Cái", "NCC Y", nil)
		don(da(2), "NCC Y", dongHang("A-1", "Đèn"), dongHang("", "Gõ tay"))
		dx(da(2), "ck", "NCC Y", dongHang("A-1", "Đèn"))
		dx(da(2), "tt", "NCC Y", dot)
		// 3: dòng bóc tách đổi tên của công tác c; đơn mất ctId
		bt(da(3), "", "Đổi tên", "m2", "", omap.Of("ctId", "ct-c"))
		don(da(3), "NCC C", dongCt("Đổi tên", "m2"), dongCt("Xây tường", "m3"))
		dx(da(3), "tt", "NCC C", dot)
		// 4: dự án không còn dòng bóc tách; phiếu TT cùng nhà cung cấp với đơn có hàng của b
		don(da(4), "NCC B", dongHang("B-1", "Bồn cầu"))
		dx(da(4), "tt", "ncc b", dot)
		// 5: không có dòng hàng
		don(da(5), "NCC E")
		dx(da(5), "ck", "NCC E")
	}
	don(nil, "NCC X", dongHang("B-1", "Bồn cầu"), dongHang("A-1", "Đèn"))
	dx(nil, "tt", "NCC X", dot)
	return k
}

func (k *khoGop) svc(acc contracts.AccessChecker) *Service {
	s, _, _, _ := unitSvc(k.fakeRepo, "")
	cat := append(append(fakeCatalog{}, ownerCatalog...), omap.Of("recordId", "9", "ma", "N-1", "ten", "Gạch", "thuongHieu", "NCC Ẩn", "nguoiTao", "a"))
	s.repo, s.access, s.catalog, s.works, s.lines = k, acc, cat, ownerWorks, khoDong{k}
	s.projs = duAnGia{list: k.duAn()}
	return s
}

// duAn: dự án của mọi đơn / phiếu, 1 dự án chưa có phiếu, 1 mã nội bộ; thứ tự ngược với thứ tự phiếu.
func (k *khoGop) duAn() []contracts.ProjectBrief {
	out, co := []contracts.ProjectBrief{{MaDA: "__cty", Ten: "nội bộ"}, {MaDA: "DA-TRONG", Ten: "Chưa có phiếu"}}, map[string]bool{"": true}
	for _, r := range append(append([]*omap.Map{}, k.don...), k.dx...) {
		if da := jsval.S(r.Val("ma_du_an")); !co[da] {
			co[da] = true
			out = append(out, contracts.ProjectBrief{MaDA: da, Ten: "Tên " + da, TenBanNhap: "Nháp"})
		}
	}
	slices.Reverse(out)
	return out
}

// soVoiDuAnThay: projects = đúng các dự án người xem thấy mà có đơn / phiếu (cùng thứ tự), soDuAn = số dự án thấy, đều bỏ mã "__".
func soVoiDuAnThay(t *testing.T, ctx context.Context, s *Service, a *actor.Actor, r *omap.Map) {
	t.Helper()
	thay, _, err := s.projs.VisibleProjects(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	co := map[string]bool{}
	for _, k := range []string{"orders", "proposals"} {
		for _, x := range r.Val(k).([]any) {
			co[jsval.S(jsval.Get(x, "maDA"))] = true
		}
	}
	want, n := []any{}, 0
	for _, p := range thay {
		if strings.HasPrefix(p.MaDA, "__") {
			continue
		}
		n++
		if co[p.MaDA] {
			want = append(want, omap.Of("maDA", p.MaDA, "ten", p.Ten, "tenBanNhap", p.TenBanNhap))
		}
	}
	if x, y := js(r.Val("projects")), js(want); x != y || r.Val("soDuAn") != n {
		t.Errorf("dự án:\n có   %s (%v)\n mong %s (%d)", x, r.Val("soDuAn"), y, n)
	}
}

// soVoiTungDuAn: kết quả gộp = ghép kết quả đọc từng dự án (cùng JSON, cùng thứ tự trong dự án); đơn có thêm khoá cuối maDA.
// Trả JSON của kết quả gộp.
func soVoiTungDuAn(t *testing.T, ctx context.Context, s *Service, a *actor.Actor, das []string) string {
	t.Helper()
	r, err := s.PurchaseOverview(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if ks := strings.Join(r.Keys(), ","); ks != "orders,proposals,projects,soDuAn" {
		t.Fatalf("khoá: %s", ks)
	}
	soVoiDuAnThay(t, ctx, s, a, r)
	raw := js(r)
	gom := func(ten string, boMaDA bool) map[string][]any {
		out := map[string][]any{}
		for _, x := range r.Val(ten).([]any) {
			m := jsval.AsMap(x)
			da := jsval.S(m.Val("maDA"))
			if boMaDA {
				if ks := m.Keys(); ks[len(ks)-1] != "maDA" {
					t.Fatalf("maDA phải là khoá cuối của đơn: %v", ks)
				}
				m.Delete("maDA")
			}
			out[da] = append(out[da], x)
		}
		return out
	}
	don, dx := gom("orders", true), gom("proposals", false)
	nDon, nDx := 0, 0
	for _, da := range das {
		o, err := s.PurchaseOrdersFor(ctx, a, da)
		if err != nil {
			t.Fatal(err)
		}
		p, err := s.ProposalsFor(ctx, a, da)
		if err != nil {
			t.Fatal(err)
		}
		if x, y := js(append([]any{}, don[da]...)), js(o); x != y {
			t.Errorf("đơn của %s:\n gộp  %s\n từng %s", da, x, y)
		}
		if x, y := js(append([]any{}, dx[da]...)), js(p); x != y {
			t.Errorf("phiếu của %s:\n gộp  %s\n từng %s", da, x, y)
		}
		nDon, nDx = nDon+len(o), nDx+len(p)
	}
	if n := len(r.Val("orders").([]any)) - len(don[""]); n != nDon {
		t.Errorf("số đơn có dự án: gộp %d, từng dự án %d", n, nDon)
	}
	if n := len(r.Val("proposals").([]any)) - len(dx[""]); n != nDx {
		t.Errorf("số phiếu có dự án: gộp %d, từng dự án %d", n, nDx)
	}
	return raw
}

func TestPurchaseOverviewNhuTungDuAn(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	full := khoMau(2)
	das := []string{}
	for i := range 2 {
		for j := range 5 {
			das = append(das, fmt.Sprintf("DA%d-%d", i, j+1))
		}
	}
	tatLines := func(s *Service) { s.lines = nil }
	for ten, c := range map[string]struct {
		acc  contracts.AccessChecker
		sua  func(*Service)
		dem  bool // có dòng bị ẩn và có phiếu không bị ẩn
		coAn string
	}{
		"không kiểm quyền":         {acc: nil},
		"đủ quyền":                 {acc: itemAccess{}},
		"ẩn von":                   {acc: itemAccess{hidden: "von"}, coAn: `"an":["von"]`},
		"luật người tạo":           {acc: ownerAccess{}, dem: true, coAn: `"_an"`},
		"luật nhà cung cấp":        {acc: nccAccess{r: nccOnlyRules{}}, dem: true, coAn: `"_an"`},
		"luật không khai":          {acc: nccAccess{r: nccRulesKhongKhai{}}, dem: true, coAn: `"_an"`},
		"luật, thiếu bộ đọc dòng":  {acc: ownerAccess{}, sua: tatLines, coAn: `"_an"`},
		"luật, thiếu danh mục":     {acc: ownerAccess{}, sua: func(s *Service) { s.catalog = nil }, coAn: `"_an"`},
		"luật, thiếu công tác":     {acc: ownerAccess{}, sua: func(s *Service) { s.works = nil }, coAn: `"_an"`},
		"luật NCC, thiếu đọc dòng": {acc: nccAccess{r: nccOnlyRules{}}, sua: tatLines, coAn: `"_an"`},
	} {
		t.Run(ten, func(t *testing.T) {
			s := full.svc(c.acc)
			if c.sua != nil {
				c.sua(s)
			}
			raw := soVoiTungDuAn(t, ctx, s, a, das)
			if c.coAn == "" && strings.Contains(raw, `an":[`) {
				t.Errorf("không được ẩn gì: %s", raw)
			}
			if !strings.Contains(raw, c.coAn) || (c.dem && !strings.Contains(raw, `"total":432`)) {
				t.Errorf("dữ liệu mẫu phải có cả phần ẩn lẫn phần thấy: %s", raw)
			}
		})
	}
	// đơn không thuộc dự án: vẫn cắt giá theo người tạo, maDA rỗng
	r, err := full.svc(ownerAccess{}).PurchaseOverview(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	list := r.Val("orders").([]any)
	if m := jsval.AsMap(list[len(list)-1]); m.Val("maDA") != "" || m.Val("tongCong") != 0.0 || !m.Has("an") {
		t.Errorf("đơn không dự án: %s", js(m))
	}
}

// Số lệnh đọc không đổi khi số dự án / đơn tăng; không có luật thì không đọc dòng bóc tách.
func TestPurchaseOverviewSoLenhDoc(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	for _, c := range []struct {
		acc  contracts.AccessChecker
		want string
	}{
		{itemAccess{}, "map[AllOrderItems:1 AllOrders:1 AllProposalItems:2 AllProposals:1]"},
		{itemAccess{hidden: "von"}, "map[AllOrderItems:1 AllOrders:1 AllProposalItems:2 AllProposals:1]"},
		{ownerAccess{}, "map[AllOrderItems:1 AllOrders:1 AllProposalItems:2 AllProposals:1 LinesOfProjects:1]"},
		{nccAccess{r: nccOnlyRules{}}, "map[AllOrderItems:1 AllOrders:1 AllProposalItems:2 AllProposals:1 LinesOfProjects:1]"},
	} {
		for _, n := range []int{1, 40} {
			k := khoMau(n)
			if _, err := k.svc(c.acc).PurchaseOverview(ctx, a); err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprint(k.dem); got != c.want {
				t.Errorf("%T, %d bộ dự án: %s, mong %s", c.acc, n, got, c.want)
			}
		}
	}
}

func TestPurchaseOverviewRongVaLoi(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	k := &khoGop{fakeRepo: &fakeRepo{}, dem: map[string]int{}}
	if r, err := k.svc(ownerAccess{}).PurchaseOverview(ctx, a); err != nil || js(r) != `{"orders":[],"proposals":[],"projects":[],"soDuAn":1}` {
		t.Errorf("công ty chưa có đơn: %s %v", js(r), err)
	}
	// chưa có bảng đề xuất -> proposals rỗng, đơn vẫn đủ
	k = khoMau(1)
	k.thieuBang, k.dx = errors.New(`DB GET de_xuat -> 404 {"code":"PGRST205"}`), nil
	r, err := k.svc(ownerAccess{}).PurchaseOverview(ctx, a)
	if err != nil || len(r.Val("orders").([]any)) != len(k.don) || js(r.Val("proposals")) != "[]" {
		t.Errorf("chưa có bảng đề xuất: %s %v", js(r), err)
	}
	// lỗi khác trả nguyên
	k.thieuBang = errors.New("DB GET de_xuat -> 403 permission denied")
	if _, err := k.svc(ownerAccess{}).PurchaseOverview(ctx, a); err != k.thieuBang {
		t.Errorf("lỗi đọc đề xuất: %v", err)
	}
	if _, err := khoMau(1).svc(errAccess{}).PurchaseOverview(ctx, a); !errors.Is(err, errDocQuyen) {
		t.Errorf("lỗi đọc quyền: %v", err)
	}
}

func TestPurchaseOverviewHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	for _, c := range []struct {
		ten  string
		a    *actor.Actor
		acc  contracts.AccessChecker
		code int
		body string
	}{
		{"chưa đăng nhập", nil, itemAccess{}, 401, `"code":"NOAUTH"`},
		{"không có quyền", a, viewAccess{}, 403, "Tài khoản không có quyền xem ở Mua hàng"},
		{"có quyền", a, itemAccess{}, 200, `{"ok":true,"result":{"orders":[{"maDon":"MH-1"`},
	} {
		s := khoMau(1).svc(c.acc)
		e := gin.New()
		e.Use(func(g *gin.Context) {
			if c.a != nil {
				actor.Set(g, c.a)
			}
		})
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/purchase-overview", nil))
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s: %d %s", c.ten, w.Code, w.Body.String())
		}
	}
}

type duAnGia struct {
	list     []contracts.ProjectBrief
	supplier bool
	err      error
}

func (d duAnGia) VisibleProjects(context.Context, *actor.Actor) ([]contracts.ProjectBrief, bool, error) {
	return d.list, d.supplier, d.err
}

// Tài khoản nhà cung cấp không nhận đơn / phiếu của dự án ngoài danh sách được thấy, kể cả loại không gắn dự án; phần còn lại giống
// hệt đọc từng dự án. Tài khoản khác nhận đủ.
func TestPurchaseOverviewTaiKhoanNcc(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	k := khoMau(1)
	s := k.svc(nccAccess{r: nccOnlyRules{}})
	s.projs = duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA0-9"}, {MaDA: "DA0-2", Ten: "Nhà A"}, {}}, supplier: true}
	raw := soVoiTungDuAn(t, ctx, s, a, []string{"DA0-2"})
	for _, x := range []string{"NCC X", "NCC Z", "NCC C", "NCC B", "ncc b", "NCC E", "DA0-1", `"maDA":""`} {
		if strings.Contains(raw, x) {
			t.Errorf("lộ %s: %s", x, raw)
		}
	}
	if !strings.Contains(raw, `"maDA":"DA0-2"`) {
		t.Errorf("mất đơn của dự án được thấy: %s", raw)
	}
	s.projs = duAnGia{supplier: true}
	if r, err := s.PurchaseOverview(ctx, a); err != nil || js(r) != `{"orders":[],"proposals":[],"projects":[],"soDuAn":0}` {
		t.Errorf("không thấy dự án nào: %s %v", js(r), err)
	}
	// nhân viên: nhận đủ phiếu, nhưng projects chỉ có dự án họ thấy ở GET /projects
	s.projs = duAnGia{list: []contracts.ProjectBrief{{MaDA: "DA0-3", Ten: "Nhà B", TenBanNhap: "V2"}}}
	if r, err := s.PurchaseOverview(ctx, a); err != nil || len(r.Val("orders").([]any)) != len(k.don) || len(r.Val("proposals").([]any)) != len(k.dx) ||
		js(r.Val("projects")) != `[{"maDA":"DA0-3","ten":"Nhà B","tenBanNhap":"V2"}]` || r.Val("soDuAn") != 1 {
		t.Errorf("tài khoản thường phải nhận đủ: %s %v", js(r), err)
	}
	s.projs = nil
	if _, err := s.PurchaseOverview(ctx, a); err == nil {
		t.Error("chưa nối bộ đọc dự án phải báo lỗi")
	}
	s.projs = duAnGia{err: errDocQuyen}
	if _, err := s.PurchaseOverview(ctx, a); !errors.Is(err, errDocQuyen) {
		t.Errorf("lỗi đọc dự án được thấy: %v", err)
	}
}
