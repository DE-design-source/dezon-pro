package projects

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/modules/takeoff"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func (f *fakeRepo) ListAllProjData(_ context.Context, keys []string) ([]*omap.Map, error) {
	return f.call("ListAllProjData", []any{strings.Join(keys, ",")}, nil)
}
func (f *fakeRepo) ListCompanySettingKeys(_ context.Context, keys []string, khongCongTy bool) ([]*omap.Map, error) {
	return f.call("ListCompanySettingKeys", []any{strings.Join(keys, ","), khongCongTy}, nil)
}

// ───────────── kho giả trong bộ nhớ: module projects + takeoff thật ─────────────

// statRepo: kho dự án; n = số lệnh đọc (chung cho mọi bộ đọc giả).
type statRepo struct {
	Repository
	n                    *int
	projects, data, ctys []*omap.Map
	dataErr              error
}

func statPick(rows []*omap.Map, ok func(r *omap.Map) bool) []*omap.Map {
	out := []*omap.Map{}
	for _, r := range rows {
		if ok(r) {
			out = append(out, r)
		}
	}
	return out
}

func (r *statRepo) ListProjects(context.Context) ([]*omap.Map, error) { *r.n++; return r.projects, nil }
func (r *statRepo) ListProjectBriefs(ctx context.Context) ([]*omap.Map, error) {
	return r.ListProjects(ctx)
}
func (r *statRepo) ListProjDataKV(_ context.Context, ma string) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.data, func(x *omap.Map) bool { return x.Val("ma_da") == ma }), r.dataErr
}
func (r *statRepo) ListCompanySettings(context.Context, bool) ([]*omap.Map, error) {
	*r.n++
	return r.ctys, nil
}
func (r *statRepo) ListAllProjData(_ context.Context, keys []string) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.data, func(x *omap.Map) bool { return slices.Contains(keys, jsval.S(x.Val("khoa"))) }), r.dataErr
}
func (r *statRepo) ListCompanySettingKeys(_ context.Context, keys []string, _ bool) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.ctys, func(x *omap.Map) bool { return slices.Contains(keys, jsval.S(x.Val("khoa"))) }), nil
}

// statLineRepo: kho dòng của takeoff (rows theo id tăng dần, sort_no tăng theo id trong từng dự án).
type statLineRepo struct {
	takeoff.Repository
	n    *int
	rows []*omap.Map
}

func (r *statLineRepo) ListLines(_ context.Context, ma any) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.rows, func(x *omap.Map) bool { return x.Val("ma_du_an") == ma }), nil
}
func (r *statLineRepo) ListAllLines(_ context.Context, after any, limit int) ([]*omap.Map, error) {
	*r.n++
	rows := r.rows
	if after != nil {
		rows = statPick(rows, func(x *omap.Map) bool { return jsval.ToNumber(x.Val("id")) > jsval.ToNumber(after) })
	}
	return rows[:min(limit, len(rows))], nil
}

// statCat: danh mục sản phẩm (cả CatalogReader của projects lẫn ProductSaver + CatalogReader của takeoff).
type statCat struct {
	n    *int
	list []any
}

func (c statCat) GetProductsCached(context.Context) ([]any, error) { *c.n++; return c.list, nil }
func (statCat) SaveDbProduct(context.Context, *actor.Actor, *omap.Map, *omap.Map) (*omap.Map, error) {
	return nil, errors.New("không dùng")
}

// statAccess: gộp đủ loại quyền giả; cat / rules nil = không giới hạn loại đó.
type statAccess struct {
	itemAccess
	cat   contracts.CatRules
	rules contracts.OwnerRules
}

func (s statAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	return s.cat, nil
}
func (s statAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return s.rules, nil
}

// statHider: luật có HidesRow (supplier_scope.go): chỉ thấy dòng của thương hiệu Hãng A.
type statHider struct{ fakeNcc }

func (h statHider) HidesRow(owner string) bool { return h.hidden(owner) }

// statSuppliers: statRepo + cặp dự án / nhà cung cấp của dòng.
type statSuppliers struct {
	*statRepo
	lines *statLineRepo
}

func (r statSuppliers) LineSuppliers(context.Context) ([]*omap.Map, error) { return r.lines.rows, nil }
func (r statSuppliers) FindProject(_ context.Context, maDA any) ([]*omap.Map, error) {
	for _, p := range r.projects {
		if jsval.S(p.Val("ma_da")) == jsval.S(maDA) {
			return []*omap.Map{p}, nil
		}
	}
	return nil, nil
}

func statPhanTho(t *testing.T) any {
	return mustDecode(t, `[{"t":"Móng","mode":"item","items":[{"n":"Xây","dvt":"m2","ctId":"wb","kl":2,"dg":100,"dgnt":60,"lnPct":40,"giaNCC":70,`+
		`"ckNT":10,"mkPct":66.67,"_ttCost":140},{"n":"Trát","dvt":"m2","ctId":"wc","kl":1,"dg":50,"dgnt":30},{"n":"Ốp","maSP":"CT9","kl":1,"dg":90,"dgnt":45}]},`+
		`{"t":"MEP","loai":"kt_sobo","mode":"area","ctId":"w8","up":999,"items":[{"n":"Khí","dvt":"m2","kl":3}]}]`)
}

// statSvc: n bộ dự án, mỗi bộ 4 dự án: A<i> đủ dữ liệu, B<i> chỉ có dòng, C<i> chỉ có ảnh + NCC (dezon.vn), D<i> không có gì; thêm 1 dự án
// chỉ có bảng Phần thô (P) và 1 dự án chỉ có khoá không thuộc số liệu (H).
func statSvc(t *testing.T, acc contracts.AccessChecker, n int) (*Service, *int, *statRepo, *statLineRepo) {
	t.Helper()
	cnt := new(int)
	r, l := &statRepo{n: cnt}, &statLineRepo{n: cnt}
	kv := func(ma, k string, v any) { r.data = append(r.data, omap.Of("ma_da", ma, "khoa", k, "gia_tri", v)) }
	line := func(ma string, js string) {
		m := jsval.AsMap(mustDecode(t, js))
		id := float64(len(l.rows) + 1)
		l.rows = append(l.rows, omap.Assign(omap.Of("id", id, "ma_du_an", ma, "sort_no", id), m))
	}
	for i := range n {
		s := strconv.Itoa(i)
		for _, p := range []string{"A", "B", "C", "D"} {
			r.projects = append(r.projects, omap.Of("ma_da", p+s, "nguoi_tao", "x"))
		}
		const gia = `"so_luong":2,"gia_ban_le":1000,"ck_dai_ly_pct":30,"gia_dai_ly":700,"loi_nhuan_pct":10,"gia_ban":1100,"ck_khach_hang_pct":5,` +
			`"don_gia":1045,"thanh_tien":2090,"giam_gia_ncc_pct":3,"mo_ta":"mô tả dài","hinh_anh":"u.png","ghi_chu":"g"`
		line("A"+s, `{"nhom":"3.2.5","ma_sp":"M1","ten_sp":"Đèn","thuong_hieu":"Hãng A","nha_cung_cap":"NCC-A",`+gia+`,"extra":{"spId":"p1","dxGiam":4,"vatPct":8,"mau":{"hex":"fff"}}}`)
		line("B"+s, `{"nhom":"3.2","ma_sp":"M2","ten_sp":"Quạt","nha_cung_cap":"NCC-B",`+gia+`,"extra":null}`)
		line("A"+s, `{"nhom":"3.3.1","ten_sp":"Xây","dvt":"m2",`+gia+`,"extra":{"ctId":"wb"}}`)
		line("A"+s, `{"nhom":"3.1","ma_sp":"CT9","ten_sp":"Ốp lát","dvt":"m2",`+gia+`}`)
		line("A"+s, `{"nhom":"3.4","ten_sp":"Tự nhập",`+gia+`}`)
		kv("A"+s, "phanTho", statPhanTho(t))
		kv("A"+s, "ptVat", 8.0)
		kv("A"+s, "cpCfg", mustDecode(t, `{"minBien":12,"bienMT":20,"khac":1}`))
		kv("A"+s, "bgHist", []any{})
		kv("A"+s, "mhPay", mustDecode(t, `{"NCC-A":[{"pct":50,"tien":100}]}`))
		kv("C"+s, "anhDuAn", mustDecode(t, `[{"url":"https://x/1.jpg","phong":"P1"},"https://x/2.jpg"]`))
		kv("C"+s, "nccDezon", mustDecode(t, `[{"ten":" Dulux "},{"ten":""},null,{"ten":"dulux"}]`))
		kv("C"+s, "spDezon", mustDecode(t, `[{"ten":"Sơn","thuongHieu":"DULUX"},{"ten":"Gạch","thuongHieu":"Viglacera"},{"ten":"Không hãng"}]`))
	}
	kv("P", "phanTho", statPhanTho(t))
	kv("H", "btFmt", 1.0)
	for _, p := range []string{"P", "H"} {
		r.projects = append(r.projects, omap.Of("ma_da", p))
	}
	r.ctys = []*omap.Map{omap.Of("khoa", "kdOptions", "gia_tri", omap.Of("source", []any{"x"})),
		omap.Of("khoa", "bgCfg", "gia_tri", omap.Of("ck", 5.0)), omap.Of("khoa", "cpCfg", "gia_tri", omap.Of("minBien", 9.0, "a", 1.0))}
	cat := statCat{cnt, jsval.AsArray(mustDecode(t, `[{"recordId":"p1","ma":"M1","ten":"Đèn","giaBanLe":2000,"nguoiTao":"b","thuongHieu":"Hãng A","ncc":"NCC-A"},`+
		`{"recordId":"p2","ma":"M2","ten":"Quạt","giaBanLe":900,"nguoiTao":"c","thuongHieu":"Hãng B","ncc":"NCC-B"}]`))}
	works := cntWorks{owWorks{jsval.AsArray(mustDecode(t, owFixWorks))}, cnt}
	tk := takeoff.New(takeoff.Deps{Repo: l, Saver: cat, Access: acc, WorkItems: works})
	return New(Deps{Repo: statSuppliers{r, l}, Lines: tk, Catalog: cat, Access: acc, WorkItems: works}), cnt, r, l
}

// statWant: kết quả tính theo cách cũ - GetLinesFor + GetProjDataFor từng dự án rồi rút gọn.
func statWant(t *testing.T, s *Service, ctx context.Context, a *actor.Actor) (want map[string]string) {
	t.Helper()
	want = map[string]string{}
	ps, err := s.GetProjectsFor(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		ma := jsval.S(jsval.Get(p, "maDA"))
		ls, err := s.lines.(contracts.LineViewer).GetLinesFor(ctx, a, ma)
		if err != nil {
			t.Fatal(err)
		}
		gon := []any{}
		for _, x := range ls {
			l := omap.New()
			jsval.AsMap(x).Each(func(k string, v any) {
				switch k {
				case "maDA", "stt", "tang", "maSP", "ten", "moTa", "kichThuoc", "hinhAnh", "dvt", "khuVuc", "maBanVe", "trangThai", "ghiChu", "tuNhap", "daLuuDM":
					return
				case "extra":
					ex := omap.New()
					if vp, ok := jsval.AsMap(v).Get("vatPct"); ok {
						ex.Set("vatPct", vp)
					}
					v = ex
				}
				l.Set(k, v)
			})
			gon = append(gon, l)
		}
		pd, err := s.GetProjDataFor(ctx, a, ma)
		if err != nil {
			t.Fatal(err)
		}
		d := omap.New()
		for _, k := range []string{"phanTho", "ptVat", "bgCfg", "cpCfg", "_an"} {
			if v, ok := pd.Get(k); ok {
				d.Set(k, v)
			}
		}
		want[ma] = mustJSON(t, gon) + mustJSON(t, d)
	}
	return want
}

// statGot: kết quả gộp, ghép {...shared, ...data} như giao diện.
func statGot(t *testing.T, r *omap.Map, ma string) string {
	t.Helper()
	p := jsval.AsMap(jsval.AsMap(r.Val("projects")).Val(ma))
	m := omap.Assign(omap.New(), jsval.AsMap(r.Val("shared")))
	if d := jsval.AsMap(p.Val("data")); d != nil {
		m = omap.Assign(m, d)
	}
	d := omap.New()
	for _, k := range []string{"phanTho", "ptVat", "bgCfg", "cpCfg", "_an"} {
		if v, ok := m.Get(k); ok {
			d.Set(k, v)
			m.Delete(k)
		}
	}
	if m.Len() > 0 {
		t.Errorf("%s: khoá lạ %s", ma, mustJSON(t, m))
	}
	ls := jsval.AsArray(p.Val("lines"))
	if ls == nil {
		ls = []any{}
	}
	return mustJSON(t, ls) + mustJSON(t, d)
}

func TestProjectStatsTuongDuong(t *testing.T) {
	all := itemAccess{tabs: "*"}
	ncc := fakeNcc{viewer: "nv1", open: map[string]bool{"hãng a": true}}
	catGrant := jsval.AsMap(mustDecode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2":{"*":["view"]},"3.3":{"giaNCC":["view"],"giaDaiLy":["view"],`+
		`"markup":["view"],"margin":["view"],"lnVnd":["view"]}}}}}`))
	staff, sup := kdStaff(), &actor.Actor{UID: "s", U: "sup", R: "super"}
	full := ""
	for _, c := range []struct {
		ten string
		acc contracts.AccessChecker
		a   *actor.Actor
		an  string // "_an" của dữ liệu
		hid string // khác "": kết quả của A0 phải khác bản đủ quyền
	}{
		{"không nối quyền", nil, staff, "", ""},
		{"đủ quyền", all, staff, "", ""},
		{"super, quyền thật", legacyAccess{grant: catGrant}, sup, "", ""},
		{"ẩn von", itemAccess{tabs: "*", hide: "von"}, staff, `["von"]`, "x"},
		{"ẩn giaNCC", itemAccess{tabs: "*", hide: "giaNCC"}, staff, `["giaNCC"]`, "x"},
		{"ẩn pt", itemAccess{tabs: "*", hide: "pt"}, staff, `["pt"]`, "x"},
		{"ẩn cả ba", itemAccess{tabs: "*", hide: "von giaNCC pt"}, staff, `["von","giaNCC","pt"]`, "x"},
		{"hạng mục 3.2", statAccess{itemAccess: all, cat: catRulesFake{}}, staff, `["cat"]`, "x"},
		{"hạng mục Phần thô", statAccess{itemAccess: all, cat: catRulesFake{hide: "3.1"}}, staff, `["cat","catPt"]`, "x"},
		{"hạng mục, quyền thật", legacyAccess{grant: catGrant}, &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}, "*", "x"},
		{"theo người tạo", statAccess{itemAccess: all, rules: owRules}, staff, `["chu"]`, "x"},
		{"theo thương hiệu", statAccess{itemAccess: all, rules: nccOnlyRules{fakeNcc{viewer: "nv1", open: map[string]bool{}}}}, staff, `["chu"]`, "x"},
		{"mặc định Ẩn", statAccess{itemAccess: all, rules: coCo{statHider{ncc}, true}}, staff, `["chu"]`, "x"},
		{"HidesRow, không khai mặc định", statAccess{itemAccess: all, rules: statHider{ncc}}, staff, `["chu"]`, "x"},
		{"gộp mọi loại", statAccess{itemAccess: itemAccess{tabs: "*", hide: "von pt"}, cat: catRulesFake{hide: "3.4"}, rules: owRules}, staff,
			`["von","pt","cat","chu"]`, "x"},
	} {
		s, _, _, _ := statSvc(t, c.acc, 2)
		ctx := kdCtx()
		r, err := s.ProjectStatsFor(ctx, c.a)
		if err != nil {
			t.Fatalf("%s: %v", c.ten, err)
		}
		want := statWant(t, s, ctx, c.a)
		for ma, w := range want {
			if g := statGot(t, r, ma); g != w {
				t.Errorf("%s, %s:\n gộp %s\n lẻ  %s", c.ten, ma, g, w)
			}
		}
		ps := jsval.AsMap(r.Val("projects"))
		for _, ma := range ps.Keys() {
			if _, ok := want[ma]; !ok {
				t.Errorf("%s: trả dự án %s mà người xem không thấy", c.ten, ma)
			}
		}
		for _, ma := range []string{"D0", "D1", "H"} {
			if ps.Has(ma) {
				t.Errorf("%s: dự án không có dữ liệu %s = %s", c.ten, ma, mustJSON(t, ps.Val(ma)))
			}
		}
		if c.an != "*" {
			got := ""
			if v, ok := jsval.AsMap(r.Val("shared")).Get("_an"); ok {
				got = mustJSON(t, v)
			}
			if got != c.an {
				t.Errorf("%s: _an = %s, muốn %s", c.ten, got, c.an)
			}
		}
		a0 := statGot(t, r, "A0") + statGot(t, r, "B0")
		if full == "" {
			full = a0
		}
		if (a0 != full) != (c.hid != "") {
			t.Errorf("%s: phép thử không chạm quyền (khác bản đủ = %v)", c.ten, a0 != full)
		}
	}
}

func TestProjectStatsHinhDang(t *testing.T) {
	s, _, r, _ := statSvc(t, itemAccess{tabs: "*"}, 1)
	out, err := s.ProjectStatsFor(kdCtx(), kdStaff())
	if err != nil {
		t.Fatal(err)
	}
	ps := jsval.AsMap(out.Val("projects"))
	if got := strings.Join(ps.Keys(), ","); got != "A0,B0,C0,P" {
		t.Errorf("dự án: %s", got)
	}
	if got := mustJSON(t, ps.Val("C0")); got != `{"anh":"https://x/1.jpg","nAnh":2,"ncc":["Dulux","Viglacera"]}` {
		t.Errorf("C0: %s", got)
	}
	if got := mustJSON(t, jsval.AsArray(jsval.Get(ps.Val("A0"), "lines"))[0]); got != `{"lineId":"1","nhom":"3.2.5","loai":"","thuongHieu":"Hãng A",`+
		`"ncc":"NCC-A","soLuong":2,"donGiaVon":1000,"chietKhau":30,"lnPct":10,"donGiaBan":1100,"ckKhach":5,"donGia":1045,"giamGiaNcc":3,`+
		`"thanhTienVon":1400,"thanhTienBan":2090,"extra":{"vatPct":8}}` {
		t.Errorf("dòng gọn: %s", got)
	}
	if got := mustJSON(t, out.Val("shared")); got != `{"bgCfg":{"ck":5},"cpCfg":{"minBien":9,"a":1}}` {
		t.Errorf("shared: %s", got)
	}
	// chưa có bảng du_an_data: như GetProjData, coi như chưa có dữ liệu; lỗi khác thì báo lỗi
	r.dataErr = errors.New(`relation "du_an_data" does not exist`)
	if out, err := s.ProjectStatsFor(kdCtx(), kdStaff()); err != nil || strings.Join(jsval.AsMap(out.Val("projects")).Keys(), ",") != "A0,B0" {
		t.Errorf("thiếu bảng: %v %v", out, err)
	}
	r.dataErr = errors.New("mất kết nối")
	if _, err := s.ProjectStatsFor(kdCtx(), kdStaff()); err == nil {
		t.Error("lỗi đọc database phải báo lỗi")
	}
	// lỗi đọc quyền: báo lỗi, không trả số 0
	s, _, _, _ = statSvc(t, itemAccess{tabs: "*", err: errors.New("lỗi quyền")}, 1)
	if _, err := s.ProjectStatsFor(kdCtx(), kdStaff()); err == nil {
		t.Error("lỗi đọc quyền phải báo lỗi")
	}
}

// Số lệnh đọc (kho dự án, dòng, danh mục, công tác) không phụ thuộc số dự án.
func TestProjectStatsSoLenhDoc(t *testing.T) {
	acc := statAccess{itemAccess: itemAccess{tabs: "*", hide: "von pt"}, cat: catRulesFake{}, rules: owRules}
	dem := func(n int) int {
		s, cnt, _, _ := statSvc(t, acc, n)
		if _, err := s.ProjectStatsFor(kdCtx(), kdStaff()); err != nil {
			t.Fatal(err)
		}
		return *cnt
	}
	if a, b := dem(1), dem(300); a != b || a > 7 {
		t.Errorf("số lệnh đọc: 1 bộ dự án = %d, 300 bộ = %d", a, b)
	}
}

func TestProjectStatsHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, _, _, _ := statSvc(t, itemAccess{tabs: "*"}, 1)
	get := func(a *actor.Actor) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) {
			if a != nil {
				actor.Set(c, a)
			}
		})
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/project-stats", nil))
		return w.Code, w.Body.String()
	}
	if code, body := get(nil); code != 401 || !strings.Contains(body, "NOAUTH") {
		t.Errorf("chưa đăng nhập: %d %s", code, body)
	}
	if code, body := get(kdStaff()); code != 200 || !strings.HasPrefix(body, `{"ok":true,"result":{"projects":{"A0":{"lines":[{"lineId":"1"`) {
		t.Errorf("đã đăng nhập: %d %.200s", code, body)
	}
}

// Trên qspro_gotest: kết quả gộp = đọc từng dự án; công ty A không thấy dự án / cài đặt của công ty B và ngược lại.
func TestProjectStatsDB(t *testing.T) {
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
	don := func() {
		_, _ = pool.Exec(bg, `delete from projects where project_code like 'ZZ\_STAT\_%'`) // dòng con xoá theo khoá ngoại
		_, _ = pool.Exec(bg, `delete from company_settings where company_id in (select id from companies where name like 'ZZ\_STAT\_%')`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_STAT\_%'`)
	}
	don()
	t.Cleanup(don)
	cnt := new(int)
	cat := statCat{cnt, nil}
	s := New(Deps{DB: db, Lines: takeoff.New(takeoff.Deps{DB: db, Saver: cat}), Catalog: cat})
	ctxs := map[string]context.Context{}
	for _, k := range []string{"A", "B"} {
		var id string
		if err := pool.QueryRow(bg, `insert into companies (name) values ($1) returning id::text`, "ZZ_STAT_"+k).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ctx := tenant.With(bg, tenant.Ctx{UID: "68cb6934-c871-4681-8cfe-def02ba28b0c", Role: "admin", CongTyID: id})
		ctxs[k] = ctx
		ma := "ZZ_STAT_" + k
		if _, err := db.InsertOne(ctx, "du_an", omap.Of("ma_da", ma, "ten_du_an", ma)); err != nil {
			t.Fatal(err)
		}
		// sort_no ngược với id: thứ tự trong dự án phải như GetLines
		if _, err := db.Insert(ctx, "db_bao_gia", []*omap.Map{
			omap.Of("ma_du_an", ma, "sort_no", 2.0, "ten_sp", "hai "+k, "thuong_hieu", "TH"+k, "so_luong", 2.0, "extra", omap.Of("vatPct", 5.0)),
			omap.Of("ma_du_an", ma, "sort_no", 1.0, "ten_sp", "một "+k, "so_luong", 3.0),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(ctx, "du_an_data", []*omap.Map{omap.Of("ma_da", ma, "khoa", "ptVat", "gia_tri", 10.0),
			omap.Of("ma_da", ma, "khoa", "anhDuAn", "gia_tri", []any{"https://" + k})}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.InsertOne(ctx, "cai_dat_cong_ty", omap.Of("khoa", "bgCfg", "gia_tri", omap.Of("cua", k))); err != nil {
			t.Fatal(err)
		}
	}
	a := &actor.Actor{UID: "u", U: "zz", R: "admin"}
	for k, ctx := range ctxs {
		r, err := s.ProjectStatsFor(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		ma := "ZZ_STAT_" + k
		if got := strings.Join(jsval.AsMap(r.Val("projects")).Keys(), ","); got != ma {
			t.Errorf("công ty %s thấy dự án: %s", k, got)
		}
		if got := mustJSON(t, r.Val("shared")); got != `{"bgCfg":{"cua":"`+k+`"}}` {
			t.Errorf("công ty %s: shared = %s", k, got)
		}
		if g, w := statGot(t, r, ma), statWant(t, s, ctx, a)[ma]; g != w || !strings.Contains(g, `"soLuong":3`) {
			t.Errorf("công ty %s:\n gộp %s\n lẻ  %s", k, g, w)
		}
	}
}
