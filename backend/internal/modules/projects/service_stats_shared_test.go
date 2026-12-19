package projects

import (
	"context"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/modules/takeoff"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// shStatRepo: kho dự án theo công ty của ctx; n = số lệnh đọc (chung với kho dòng, danh mục, công tác).
type shStatRepo struct {
	Repository
	n           *int
	projs, data map[string][]*omap.Map // công ty -> dòng du_an / {ma_da, khoa, gia_tri}
	ctys        []*omap.Map
	khongDataIn bool // không cài ListProjDataIn (đường dự phòng ListAllProjData)
}

func coOf(ctx context.Context) string { return jsval.Str(tenant.TenantID(ctx)) }

func (r *shStatRepo) ListProjects(ctx context.Context) ([]*omap.Map, error) {
	*r.n++
	return r.projs[coOf(ctx)], nil
}
func (r *shStatRepo) ListProjectBriefs(ctx context.Context) ([]*omap.Map, error) {
	return r.ListProjects(ctx)
}
func (r *shStatRepo) FindProject(ctx context.Context, ma any) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.projs[coOf(ctx)], func(x *omap.Map) bool { return x.Val("ma_da") == jsval.S(ma) }), nil
}
func (r *shStatRepo) ListProjDataKV(ctx context.Context, ma string) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.data[coOf(ctx)], func(x *omap.Map) bool { return x.Val("ma_da") == ma }), nil
}
func (r *shStatRepo) ListAllProjData(ctx context.Context, keys []string) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.data[coOf(ctx)], func(x *omap.Map) bool { return slices.Contains(keys, jsval.S(x.Val("khoa"))) }), nil
}
func (r *shStatRepo) ListCompanySettingKeys(_ context.Context, keys []string, _ bool) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.ctys, func(x *omap.Map) bool { return slices.Contains(keys, jsval.S(x.Val("khoa"))) }), nil
}

// shStatRepoIn: shStatRepo có ListProjDataIn (như pgRepo).
type shStatRepoIn struct{ *shStatRepo }

func (r shStatRepoIn) ListProjDataIn(ctx context.Context, codes, keys []string) ([]*omap.Map, error) {
	*r.n++
	return statPick(r.data[coOf(ctx)], func(x *omap.Map) bool {
		return slices.Contains(codes, jsval.S(x.Val("ma_da"))) && slices.Contains(keys, jsval.S(x.Val("khoa")))
	}), nil
}

// shLineRepo: kho dòng của takeoff theo công ty của ctx (rows theo id tăng dần); in = có ListLinesIn.
type shLineRepo struct {
	takeoff.Repository
	n    *int
	rows map[string][]*omap.Map
}

// ListLines: như pgRepo, theo sort_no tăng dần.
func (r *shLineRepo) ListLines(ctx context.Context, ma any) ([]*omap.Map, error) {
	*r.n++
	rows := statPick(r.rows[coOf(ctx)], func(x *omap.Map) bool { return x.Val("ma_du_an") == ma })
	slices.SortStableFunc(rows, func(x, y *omap.Map) int {
		return int(jsval.ToNumber(x.Val("sort_no")) - jsval.ToNumber(y.Val("sort_no")))
	})
	return rows, nil
}
func (r *shLineRepo) page(rows []*omap.Map, after any, limit int) []*omap.Map {
	if after != nil {
		rows = statPick(rows, func(x *omap.Map) bool { return jsval.ToNumber(x.Val("id")) > jsval.ToNumber(after) })
	}
	return rows[:min(limit, len(rows))]
}
func (r *shLineRepo) ListAllLines(ctx context.Context, after any, limit int) ([]*omap.Map, error) {
	*r.n++
	return r.page(r.rows[coOf(ctx)], after, limit), nil
}

type shLineRepoIn struct{ *shLineRepo }

func (r shLineRepoIn) ListLinesIn(ctx context.Context, codes []string, after any, limit int) ([]*omap.Map, error) {
	*r.n++
	rows := statPick(r.rows[coOf(ctx)], func(x *omap.Map) bool { return slices.Contains(codes, jsval.S(x.Val("ma_du_an"))) })
	return r.page(rows, after, limit), nil
}

// shStatSvc: công ty chính A có n dự án DZ<i> (dòng + dữ liệu rời đủ loại), E<i> (chỉ ảnh), F<i> (không có gì), dự án BB1 trùng mã với
// dự án của B; công ty B (đang xem) có BB1. in = kho có đọc theo danh sách mã (như pgRepo).
func shStatSvc(t *testing.T, sh *contracts.DezonShare, acc contracts.AccessChecker, n int, in bool) (*Service, *int) {
	t.Helper()
	cnt := new(int)
	r := &shStatRepo{n: cnt, projs: map[string][]*omap.Map{}, data: map[string][]*omap.Map{}}
	l := &shLineRepo{n: cnt, rows: map[string][]*omap.Map{}}
	id := 0
	line := func(co, ma, js string) {
		id++
		m := jsval.AsMap(mustDecode(t, js))
		l.rows[co] = append(l.rows[co], omap.Assign(omap.Of("id", float64(id), "ma_du_an", ma, "sort_no", float64(100-id%7)), m))
	}
	kv := func(co, ma, k string, v any) {
		r.data[co] = append(r.data[co], omap.Of("ma_da", ma, "khoa", k, "gia_tri", v))
	}
	const gia = `"so_luong":2,"gia_ban_le":1000,"ck_dai_ly_pct":30,"gia_dai_ly":700,"loi_nhuan_pct":10,"gia_ban":1100,"ck_khach_hang_pct":5,` +
		`"don_gia":1045,"thanh_tien":2090,"giam_gia_ncc_pct":3`
	for i := range n {
		s := strconv.Itoa(i)
		for _, p := range []string{"DZ", "E", "F"} {
			r.projs["A"] = append(r.projs["A"], omap.Of("ma_da", p+s, "nguoi_tao", "x"))
		}
		line("A", "DZ"+s, `{"nhom":"3.2.5","ma_sp":"M1","ten_sp":"Đèn","thuong_hieu":"Hãng A","nha_cung_cap":"NCC-A",`+gia+`,"extra":{"spId":"p1","dxGiam":4,"vatPct":8}}`)
		line("A", "DZ"+s, `{"nhom":"3.3.1","ten_sp":"Xây","dvt":"m2",`+gia+`,"extra":{"ctId":"wb"}}`)
		line("A", "DZ"+s, `{"nhom":"3.4","ten_sp":"Tự nhập",`+gia+`}`)
		kv("A", "DZ"+s, "phanTho", statPhanTho(t))
		kv("A", "DZ"+s, "ptVat", 8.0)
		kv("A", "DZ"+s, "cpCfg", mustDecode(t, `{"minBien":12,"bienMT":20,"khac":1}`))
		kv("A", "DZ"+s, "bgCfg", mustDecode(t, `{"ck":3}`))
		kv("A", "DZ"+s, "mhPay", mustDecode(t, `{"NCC-A":[{"pct":50}]}`))
		kv("A", "DZ"+s, "nccDezon", mustDecode(t, `[{"ten":"Dulux"}]`))
		kv("A", "E"+s, "anhDuAn", mustDecode(t, `[{"url":"https://x/1.jpg"},"https://x/2.jpg"]`))
		kv("A", "E"+s, "spDezon", mustDecode(t, `[{"thuongHieu":"Viglacera"}]`))
	}
	r.projs["A"] = append(r.projs["A"], omap.Of("ma_da", "BB1", "nguoi_tao", "x"))
	line("A", "BB1", `{"nhom":"3.4","ten_sp":"Của Dezon",`+gia+`}`)
	kv("A", "BB1", "ptVat", 99.0)
	r.projs["B"] = []*omap.Map{omap.Of("ma_da", "BB1", "nguoi_tao", "nv1")}
	line("B", "BB1", `{"nhom":"3.4","ten_sp":"Của B",`+gia+`}`)
	kv("B", "BB1", "ptVat", 10.0)
	r.ctys = []*omap.Map{omap.Of("khoa", "bgCfg", "gia_tri", omap.Of("ck", 5.0)), omap.Of("khoa", "cpCfg", "gia_tri", omap.Of("minBien", 9.0))}
	cat := statCat{cnt, jsval.AsArray(mustDecode(t, `[{"recordId":"p1","ma":"M1","ten":"Đèn","giaBanLe":2000,"nguoiTao":"b","thuongHieu":"Hãng A","ncc":"NCC-A"}]`))}
	works := cntWorks{owWorks{jsval.AsArray(mustDecode(t, owFixWorks))}, cnt}
	var tr takeoff.Repository = l
	var pr Repository = r
	if in {
		tr, pr = shLineRepoIn{l}, shStatRepoIn{r}
	}
	tk := takeoff.New(takeoff.Deps{Repo: tr, Saver: cat, Access: acc, WorkItems: works})
	s := New(Deps{Repo: pr, Lines: tk, Catalog: cat, Access: acc, WorkItems: works, Share: fakeShareReader{sh: sh}})
	tk.SetSharedOpener(s)
	return s, cnt
}

func shStatCtx() context.Context {
	return tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "staff", CongTyID: "B"})
}

// Bản gộp: mỗi dự án Dezon được chia sẻ trùng với ?maDA= của chính nó (theo phần chia sẻ, quyền của người xem), dự án của mình không
// đổi, dự án trùng mã / không được chọn / không có dữ liệu không có.
func TestProjectStatsSharedTuongDuong(t *testing.T) {
	parts := func(js string) map[string]bool {
		m := map[string]bool{}
		jsval.AsMap(mustDecode(t, js)).Each(func(k string, v any) { m[k] = v == true })
		return m
	}
	all := itemAccess{tabs: "*"}
	for _, c := range []struct {
		ten   string
		parts string
		acc   contracts.AccessChecker
		mode  string
		in    bool
	}{
		{"đủ phần", `{"gia":true,"von":true,"khach":true,"boc":true,"anh":true,"taiLieu":true}`, all, "all", true},
		{"không giá vốn", `{"gia":true,"von":false,"boc":true,"anh":true}`, all, "all", false},
		{"không giá bán, không ảnh", `{"gia":false,"von":true,"boc":true,"anh":false}`, all, "all", true},
		{"không bóc tách", `{"gia":true,"von":true,"boc":false,"anh":true}`, all, "all", true},
		{"người xem ẩn von pt", `{"gia":true,"von":true,"boc":true,"anh":true}`, itemAccess{tabs: "*", hide: "von pt"}, "all", true},
		{"hạng mục + theo người tạo", `{"gia":true,"von":false,"boc":true,"anh":true}`,
			statAccess{itemAccess: all, cat: catRulesFake{hide: "3.4"}, rules: owRules}, "all", false},
		{"chọn vài dự án", `{"gia":true,"von":true,"boc":true,"anh":true}`, all, "selected", true},
	} {
		sh := zzShare(c.mode, "DZ1", "E0", "BB1")
		sh.Parts = parts(c.parts)
		s, _ := shStatSvc(t, sh, c.acc, 2, c.in)
		ctx, a := shStatCtx(), kdStaff()
		r, err := s.ProjectStatsFor(ctx, a)
		if err != nil {
			t.Fatalf("%s: %v", c.ten, err)
		}
		ps := jsval.AsMap(r.Val("projects"))
		want := map[string]bool{"DZ0": true, "DZ1": true, "E0": true, "E1": true}
		if c.mode == "selected" {
			want = map[string]bool{"DZ1": true, "E0": true}
		}
		for _, ma := range []string{"DZ0", "DZ1", "E0", "E1", "F0", "F1"} {
			one, err := s.ProjectStatsOf(ctx, a, ma)
			if err != nil {
				t.Fatalf("%s, %s: %v", c.ten, ma, err)
			}
			if !want[ma] {
				if ps.Has(ma) {
					t.Errorf("%s: dự án không được chia sẻ / không có dữ liệu %s = %s", c.ten, ma, mustJSON(t, ps.Val(ma)))
				}
				continue
			}
			op := jsval.AsMap(one.Val("projects"))
			if g, w := mustJSON(t, ps.Val(ma)), mustJSON(t, op.Val(ma)); g != w || ps.Has(ma) != op.Has(ma) {
				t.Errorf("%s, %s:\n gộp %s\n lẻ  %s", c.ten, ma, g, w)
			}
			if g, w := mustJSON(t, r.Val("shared")), mustJSON(t, one.Val("shared")); g != w {
				t.Errorf("%s: shared gộp %s, lẻ %s", c.ten, g, w)
			}
		}
		if !ps.Has("DZ1") || !ps.Has("E0") {
			t.Errorf("%s: thiếu dự án được chia sẻ: %v", c.ten, ps.Keys())
		}
		// BB1: dự án của B thắng (không lẫn dòng / dữ liệu của Dezon)
		if g := mustJSON(t, ps.Val("BB1")); !strings.Contains(g, `"ptVat":10`) || strings.Contains(g, "99") {
			t.Errorf("%s: BB1 = %s", c.ten, g)
		}
	}
}

// Số lệnh đọc không tăng theo số dự án được chia sẻ (có và không có đọc theo danh sách mã).
func TestProjectStatsSharedSoLenhDoc(t *testing.T) {
	acc := statAccess{itemAccess: itemAccess{tabs: "*", hide: "von pt"}, cat: catRulesFake{}, rules: owRules}
	for _, in := range []bool{true, false} {
		dem := func(n int) int {
			s, cnt := shStatSvc(t, zzShare("all"), acc, n, in)
			r, err := s.ProjectStatsFor(shStatCtx(), kdStaff())
			if err != nil {
				t.Fatal(err)
			}
			if got := jsval.AsMap(r.Val("projects")).Len(); got < 2*n {
				t.Fatalf("%d bộ: chỉ có %d dự án", n, got)
			}
			return *cnt
		}
		if a, b := dem(1), dem(200); a != b || a > 12 {
			t.Errorf("in=%v: số lệnh đọc 1 bộ = %d, 200 bộ = %d", in, a, b)
		}
	}
}

// Không chia sẻ / người xem không thấy danh sách dự án: bản gộp như cũ (chỉ dự án của mình).
func TestProjectStatsSharedKhongDoi(t *testing.T) {
	for _, c := range []struct {
		ten string
		sh  *contracts.DezonShare
		acc contracts.AccessChecker
	}{
		{"không có cấu hình (công ty chính, super chưa chọn)", nil, itemAccess{tabs: "*"}},
		{"không chia sẻ", zzShare("none"), itemAccess{tabs: "*"}},
		{"chỉ tab Bóc tách", zzShare("all"), itemAccess{tabs: "boc"}},
	} {
		s, cnt := shStatSvc(t, c.sh, c.acc, 2, true)
		r, err := s.ProjectStatsFor(shStatCtx(), kdStaff())
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(jsval.AsMap(r.Val("projects")).Keys(), ","); got != "BB1" {
			t.Errorf("%s: dự án = %s (%d lệnh đọc)", c.ten, got, *cnt)
		}
	}
}

// Trên qspro_gotest: B được chia sẻ dự án của A; bản gộp của B có dự án của A (đọc theo danh sách mã), trùng với ?maDA=; dự án không
// được chọn không có, dự án của B không đổi.
func TestProjectStatsSharedDB(t *testing.T) {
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
		_, _ = pool.Exec(bg, `delete from projects where project_code like 'ZZ\_SHST\_%'`)
		_, _ = pool.Exec(bg, `delete from companies where name like 'ZZ\_SHST\_%'`)
	}
	don()
	t.Cleanup(don)
	ctxs, ids := map[string]context.Context{}, map[string]string{}
	for _, k := range []string{"A", "B"} {
		var id string
		if err := pool.QueryRow(bg, `insert into companies (name) values ($1) returning id::text`, "ZZ_SHST_"+k).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[k] = id
		ctxs[k] = tenant.With(bg, tenant.Ctx{UID: "68cb6934-c871-4681-8cfe-def02ba28b0c", Role: "admin", CongTyID: id})
	}
	add := func(k, ma string, ptVat float64) {
		ctx := ctxs[k]
		if _, err := db.InsertOne(ctx, "du_an", omap.Of("ma_da", ma, "ten_du_an", ma)); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(ctx, "db_bao_gia", []*omap.Map{
			omap.Of("ma_du_an", ma, "sort_no", 2.0, "ten_sp", "hai", "so_luong", 2.0, "gia_ban_le", 100.0, "gia_dai_ly", 80.0, "extra", omap.Of("vatPct", 5.0)),
			omap.Of("ma_du_an", ma, "sort_no", 1.0, "ten_sp", "một", "so_luong", 3.0, "gia_ban_le", 50.0),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Insert(ctx, "du_an_data", []*omap.Map{omap.Of("ma_da", ma, "khoa", "ptVat", "gia_tri", ptVat),
			omap.Of("ma_da", ma, "khoa", "mhPay", "gia_tri", omap.Of("x", 1.0)),
			omap.Of("ma_da", ma, "khoa", "anhDuAn", "gia_tri", []any{"https://" + ma})}); err != nil {
			t.Fatal(err)
		}
	}
	add("A", "ZZ_SHST_1", 8)
	add("A", "ZZ_SHST_\"2,\"", 9) // mã có dấu phẩy, nháy
	add("A", "ZZ_SHST_3", 7)      // không được chọn
	add("B", "ZZ_SHST_B", 10)     // được chọn nhưng là dự án của B (mã dự án duy nhất toàn hệ thống)
	sh := &contracts.DezonShare{MainID: ids["A"], Projects: "selected", ProjectCodes: []string{"ZZ_SHST_1", "ZZ_SHST_\"2,\"", "ZZ_SHST_B"},
		Parts: map[string]bool{"gia": true, "von": false, "boc": true, "anh": true}}
	cat := statCat{new(int), nil}
	tk := takeoff.New(takeoff.Deps{DB: db, Saver: cat})
	s := New(Deps{DB: db, Lines: tk, Catalog: cat, Share: fakeShareReader{sh: sh}})
	tk.SetSharedOpener(s)
	a := &actor.Actor{UID: "u", U: "zz", R: "admin"}
	r, err := s.ProjectStatsFor(ctxs["B"], a)
	if err != nil {
		t.Fatal(err)
	}
	ps := jsval.AsMap(r.Val("projects"))
	if got := strings.Join(ps.Keys(), ","); got != `ZZ_SHST_B,ZZ_SHST_"2,",ZZ_SHST_1` {
		t.Fatalf("dự án: %s", got)
	}
	if g := mustJSON(t, ps.Val("ZZ_SHST_B")); !strings.Contains(g, `"ptVat":10`) {
		t.Errorf("dự án của B: %s", g)
	}
	for _, ma := range []string{"ZZ_SHST_1", `ZZ_SHST_"2,"`} {
		one, err := s.ProjectStatsOf(ctxs["B"], a, ma)
		if err != nil {
			t.Fatal(err)
		}
		g, w := mustJSON(t, ps.Val(ma)), mustJSON(t, jsval.AsMap(one.Val("projects")).Val(ma))
		if g != w || !strings.Contains(g, `"soLuong":3`) || !strings.Contains(g, `"donGiaVon":0`) || strings.Contains(g, "mhPay") {
			t.Errorf("%s:\n gộp %s\n lẻ  %s", ma, g, w)
		}
	}
}

// Tài khoản bị giới hạn theo thương hiệu (mức mặc định "Ẩn"): bản gộp không có dự án Dezon được chia sẻ nào, như danh sách và ?maDA=.
func TestProjectStatsSharedSupplier(t *testing.T) {
	h := statHider{fakeNcc{viewer: "nv1", open: map[string]bool{"hãng a": true}}}
	acc := statAccess{itemAccess: itemAccess{tabs: "*"}, cat: catRulesFake{}, rules: coCo{h, true}}
	s, _ := shStatSvc(t, zzShare("all"), acc, 2, true)
	r, err := s.ProjectStatsFor(shStatCtx(), kdStaff())
	if err != nil {
		t.Fatal(err)
	}
	for _, ma := range jsval.AsMap(r.Val("projects")).Keys() {
		if ma != "BB1" {
			t.Errorf("tài khoản theo thương hiệu thấy dự án %s", ma)
		}
	}
	one, err := s.ProjectStatsOf(shStatCtx(), kdStaff(), "DZ0")
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(one.Val("projects")).Has("DZ0") {
		t.Error("?maDA= trả dự án Dezon cho tài khoản theo thương hiệu")
	}
}
