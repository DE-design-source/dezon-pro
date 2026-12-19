package materials

import (
	"bytes"
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// memRepo: kho dữ liệu trong bộ nhớ, hiểu bộ lọc "cot=eq.x", "neq.", "in.(...)", "is.true", "not.is.true" nối bằng "&".
type memRepo struct {
	tbl   map[string][]*omap.Map
	next  float64
	calls []string
}

func newMemRepo() *memRepo { return &memRepo{tbl: map[string][]*omap.Map{}, next: 1000} }

func memKhop(r *omap.Map, filter string) bool {
	if filter == "" {
		return true
	}
	for _, p := range strings.Split(filter, "&") {
		i := strings.IndexByte(p, '=')
		if i < 0 {
			return false
		}
		col, expr := p[:i], p[i+1:]
		v := jsval.S(r.Val(col))
		switch {
		case expr == "is.true":
			if r.Val(col) != true {
				return false
			}
		case expr == "not.is.true":
			if r.Val(col) == true {
				return false
			}
		case strings.HasPrefix(expr, "eq."):
			if w, _ := url.PathUnescape(expr[3:]); v != w {
				return false
			}
		case strings.HasPrefix(expr, "neq."):
			if w, _ := url.PathUnescape(expr[4:]); v == w {
				return false
			}
		case strings.HasPrefix(expr, "in.("):
			co := false
			for _, x := range strings.Split(strings.TrimSuffix(expr[4:], ")"), ",") {
				co = co || x == v
			}
			if !co {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (m *memRepo) Select(_ context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	var o database.SelectOpt
	if len(opt) > 0 {
		o = opt[0]
	}
	m.calls = append(m.calls, "select "+table+" "+o.Filter)
	out := []*omap.Map{}
	for _, r := range m.tbl[table] {
		if memKhop(r, o.Filter) {
			out = append(out, r.Clone())
		}
		if o.Limit > 0 && len(out) == o.Limit {
			break
		}
	}
	return out, nil
}

func (m *memRepo) Insert(_ context.Context, table string, rows []*omap.Map, _ ...database.Opt) ([]*omap.Map, error) {
	m.calls = append(m.calls, "insert "+table)
	out := []*omap.Map{}
	for _, r := range rows {
		c := r.Clone()
		if !c.Has("id") {
			m.next++
			c.Set("id", m.next)
		}
		m.tbl[table] = append(m.tbl[table], c)
		out = append(out, c.Clone())
	}
	return out, nil
}

func (m *memRepo) InsertOne(ctx context.Context, table string, row *omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	return m.Insert(ctx, table, []*omap.Map{row}, opt...)
}

func (m *memRepo) Update(_ context.Context, table, filter string, patch *omap.Map, _ ...database.Opt) ([]*omap.Map, error) {
	m.calls = append(m.calls, "update "+table+" "+filter)
	out := []*omap.Map{}
	for _, r := range m.tbl[table] {
		if memKhop(r, filter) {
			patch.Each(func(k string, v any) { r.Set(k, v) })
			out = append(out, r.Clone())
		}
	}
	return out, nil
}

func (m *memRepo) Remove(_ context.Context, table, filter string, _ ...database.Opt) ([]*omap.Map, error) {
	m.calls = append(m.calls, "remove "+table+" "+filter)
	return nil, nil
}

func (m *memRepo) count(prefix string) int {
	n := 0
	for _, c := range m.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// ghiNhan: Notifier + Auditor giả.
type ghiNhan struct {
	bao   []string // "user|kind|title|body"
	audit []string
}

func (g *ghiNhan) Notify(_ context.Context, uid any, kind, title, body string, _ any) {
	g.bao = append(g.bao, jsval.ToString(uid)+"|"+kind+"|"+title+"|"+body)
}

func (g *ghiNhan) Audit(_ context.Context, _ *actor.Actor, action, detail string, _ any) {
	g.audit = append(g.audit, action+": "+detail)
}

var (
	revSuper = &actor.Actor{UID: "s1", U: "dezonpro", R: "super"}
	revAdmin = &actor.Actor{UID: "a1", U: "admin.c1", R: "admin", CT: "c1"} // admin công ty con, đã được giao duyệt
	revMain  = &actor.Actor{UID: "a9", U: "admin.dz", R: "admin", CT: "dz"} // admin công ty chính, đã được giao duyệt
)

// revSvc: công ty c1 (không phải công ty chính) có SP 1 (chờ), 2 (từ chối), 3 (đã duyệt, đã lên kho Dezon bản 900).
// laChinh = true: công ty của phiên là công ty chính (ShareOf trả nil).
func revSvc(laChinh bool) (*Service, *memRepo, *ghiNhan, context.Context) {
	m := newMemRepo()
	sp := func(id float64, ten string, duyet bool) *omap.Map {
		return omap.Of("id", id, "ma_sp", "ZZ_"+ten, "ten_sp", "SP "+ten, "thuong_hieu", "TH", "nha_cung_cap", "NCC A",
			"hang_muc", "Bồn cầu", "anh_sp", "\n/files/a.jpg\n/files/b.jpg", "nguoi_tao", "lien", "ngay_tao", "2026-12-01",
			"da_duyet", duyet, "cong_ty_id", "c1", "gia_ban_le", 1000.0)
	}
	m.tbl["db_san_pham"] = []*omap.Map{sp(1, "MOT", false), sp(2, "HAI", false),
		sp(3, "BA", true).Set("nguoi_duyet", "dezonpro").Set("ngay_duyet", "2026-12-10")}
	m.tbl["duyet_dezon"] = []*omap.Map{
		omap.Of("id", 1.0, "cong_ty_id", "c1", "loai", "sp", "khoa", "2", "trang_thai", "rejected", "ly_do", "Sai giá",
			"nguoi_duyet", "dezonpro", "ngay_duyet", "2026-12-11"),
		omap.Of("id", 2.0, "cong_ty_id", "c1", "loai", "sp", "khoa", "3", "trang_thai", "approved", "ma_dezon", "900"),
	}
	m.tbl["users"] = []*omap.Map{omap.Of("id", "u-lien", "username", "lien", "cong_ty_id", "c1", "active", true)}
	g := &ghiNhan{}
	users := userMap{
		"a1": omap.Of("id", "a1", "role", "admin", "duoc_duyet_sp", true),
		"a9": omap.Of("id", "a9", "role", "admin", "duoc_duyet_sp", true),
		"a2": omap.Of("id", "a2", "role", "admin", "duoc_duyet_sp", false),
	}
	s := New(Deps{Repo: m, Users: users, UserFmt: stubDeps{}, Notifier: g, Auditor: g})
	var sh *contracts.DezonShare
	if !laChinh {
		sh = &contracts.DezonShare{MainID: "dz"}
	}
	s.share = &fakeShare{sh: sh}
	ctx := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	return s, m, g, ctx
}

func TestListProductReviews(t *testing.T) {
	s, _, _, ctx := revSvc(false)
	r, err := s.ListProductReviews(ctx, revSuper)
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("duyet") != true {
		t.Error("super phải duyệt được")
	}
	items := jsval.AsArray(r.Val("items"))
	if len(items) != 3 {
		t.Fatalf("muốn 3 dòng, có %s", js(r))
	}
	want := map[float64]string{1: "cho", 2: "tuChoi", 3: "daDuyet"}
	for _, x := range items {
		it := jsval.AsMap(x)
		id := jsval.ToNumber(it.Val("id"))
		if it.Val("trangThai") != want[id] {
			t.Errorf("SP %v: trạng thái %v, muốn %s", id, it.Val("trangThai"), want[id])
		}
		if it.Val("anh") != "/files/a.jpg" || it.Val("ncc") != "NCC A" || it.Val("nguoiTao") != "lien" {
			t.Errorf("SP %v: sai trường %s", id, js(it))
		}
		if strings.Contains(js(it), "1000") {
			t.Errorf("không được trả giá: %s", js(it))
		}
		switch id {
		case 2:
			if it.Val("lyDo") != "Sai giá" || it.Val("nguoiDuyet") != "dezonpro" || it.Val("daLenDezon") != false {
				t.Errorf("SP từ chối sai: %s", js(it))
			}
		case 3:
			if it.Val("daLenDezon") != true || it.Val("nguoiDuyet") != "dezonpro" || it.Val("ngayDuyet") != "2026-12-10" {
				t.Errorf("SP đã duyệt sai: %s", js(it))
			}
		case 1:
			if it.Val("lyDo") != "" || it.Val("nguoiDuyet") != nil {
				t.Errorf("SP chờ sai: %s", js(it))
			}
		}
	}
	keys := strings.Join(jsval.AsMap(items[0]).Keys(), ",")
	if keys != "id,ma,ten,thuongHieu,ncc,hangMuc,anh,nguoiTao,ngayTao,trangThai,lyDo,nguoiDuyet,ngayDuyet,daLenDezon" {
		t.Errorf("thứ tự khoá: %s", keys)
	}
	if strings.Join(r.Keys(), ",") != "items,duyet" {
		t.Errorf("khoá ngoài: %v", r.Keys())
	}
	// admin công ty con dù được giao duyệt: chỉ xem
	if r, err := s.ListProductReviews(ctx, revAdmin); err != nil || r.Val("duyet") != false || len(jsval.AsArray(r.Val("items"))) != 3 {
		t.Errorf("admin công ty con: %v %v", js(r), err)
	}
	// công ty chính: giữ luật cũ (admin được giao thì duyệt)
	sc, _, _, ctxc := revSvc(true)
	if r, err := sc.ListProductReviews(ctxc, revMain); err != nil || r.Val("duyet") != true {
		t.Errorf("admin công ty chính: %v %v", js(r), err)
	}
	if r, err := sc.ListProductReviews(ctxc, &actor.Actor{UID: "a2", R: "admin"}); err != nil || r.Val("duyet") != false {
		t.Errorf("admin chưa được giao: %v %v", js(r), err)
	}
}

func TestRejectProductReviews(t *testing.T) {
	s, m, g, ctx := revSvc(false)
	if _, err := s.RejectProductReviews(ctx, revSuper, []any{"1"}, "  "); err == nil || err.Error() != msgNhapLyDo {
		t.Fatalf("thiếu lý do: %v", err)
	}
	if st, _ := apperr.Status(func() error { _, e := s.RejectProductReviews(ctx, revSuper, []any{}, "x"); return e }()); st != 400 {
		t.Errorf("không chọn SP: %d", st)
	}
	r, err := s.RejectProductReviews(ctx, revSuper, []any{"1", 3.0, "abc"}, "Thiếu ảnh")
	if err != nil || js(r) != `{"n":1}` {
		t.Fatalf("từ chối: %v %v", js(r), err)
	}
	var row *omap.Map
	for _, d := range m.tbl["duyet_dezon"] {
		if d.Val("khoa") == "1" {
			row = d
		}
	}
	if row == nil || row.Val("trang_thai") != "rejected" || row.Val("ly_do") != "Thiếu ảnh" || row.Val("nguoi_duyet") != "dezonpro" ||
		row.Val("cong_ty_id") != "c1" || row.Val("loai") != "sp" || row.Val("ten") != "SP MOT" || row.Val("nguoi_gui") != "lien" {
		t.Fatalf("dòng duyet_dezon: %s", js(row))
	}
	if m.tbl["db_san_pham"][0].Val("da_duyet") != false || m.tbl["db_san_pham"][2].Val("da_duyet") != true {
		t.Error("không được đổi da_duyet")
	}
	h := m.tbl["db_san_pham_history"]
	if len(h) != 1 || h[0].Val("new_value") != "Từ chối: Thiếu ảnh" || h[0].Val("field") != "TRẠNG THÁI DUYỆT" || h[0].Val("ma_sp") != "ZZ_MOT" {
		t.Errorf("lịch sử: %s", js(h))
	}
	if len(g.bao) != 1 || !strings.HasPrefix(g.bao[0], "u-lien|sp_tu_choi|Sản phẩm bị từ chối|dezonpro từ chối 1 sản phẩm") ||
		!strings.Contains(g.bao[0], "Thiếu ảnh") {
		t.Errorf("thông báo: %v", g.bao)
	}
	if len(g.audit) != 1 || !strings.HasPrefix(g.audit[0], "tu_choi_sp: Từ chối 1 sản phẩm: ZZ_MOT") {
		t.Errorf("audit: %v", g.audit)
	}
	// từ chối lại SP đã có dòng: cập nhật, không thêm dòng
	n0 := len(m.tbl["duyet_dezon"])
	if _, err := s.RejectProductReviews(ctx, revSuper, []any{"2"}, "Sai tên"); err != nil {
		t.Fatal(err)
	}
	if len(m.tbl["duyet_dezon"]) != n0 || m.tbl["duyet_dezon"][0].Val("ly_do") != "Sai tên" {
		t.Errorf("upsert: %s", js(m.tbl["duyet_dezon"]))
	}
	// chỉ có SP đã duyệt -> lỗi
	if _, err := s.RejectProductReviews(ctx, revSuper, []any{"3"}, "x"); err == nil {
		t.Error("SP đã duyệt không từ chối được")
	}
}

func TestRejectProductReviewsDenied(t *testing.T) {
	s, m, g, ctx := revSvc(false)
	for _, a := range []*actor.Actor{revAdmin, {UID: "a2", R: "admin"}, {UID: "n1", R: "staff"}, nil} {
		_, err := s.RejectProductReviews(ctx, a, []any{"1"}, "Thiếu ảnh")
		if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != msgKhongDuyet {
			t.Errorf("%+v: phải bị chặn 403, có %v", a, err)
		}
	}
	if m.count("update duyet_dezon")+m.count("insert") > 0 || len(g.bao) > 0 {
		t.Errorf("bị chặn mà vẫn ghi: %v", m.calls)
	}
	// công ty chính: admin được giao từ chối được
	sc, _, _, ctxc := revSvc(true)
	if _, err := sc.RejectProductReviews(ctxc, revMain, []any{"1"}, "Thiếu ảnh"); err != nil {
		t.Errorf("admin công ty chính: %v", err)
	}
}

// Sửa SP đã duyệt / bị từ chối -> dòng duyet_dezon về Chờ duyệt, xoá lý do; không nối kho Dezon thì không đụng bảng.
func TestEditResetsDezonReview(t *testing.T) {
	s, m, _, ctx := revSvc(false)
	if _, err := s.UpdateDbProductTracked(ctx, revAdmin, "2", omap.Of("TÊN SẢN PHẨM", "SP HAI mới"), nil); err != nil {
		t.Fatal(err)
	}
	d := m.tbl["duyet_dezon"][0]
	if d.Val("trang_thai") != "pending" || d.Val("ly_do") != nil || d.Val("nguoi_gui") != "admin.c1" {
		t.Errorf("SP 2 phải về chờ: %s", js(d))
	}
	if _, err := s.UpdateDbProductTracked(ctx, revAdmin, "3", omap.Of("TÊN SẢN PHẨM", "SP BA mới"), nil); err != nil {
		t.Fatal(err)
	}
	if d := m.tbl["duyet_dezon"][1]; d.Val("trang_thai") != "pending" || d.Val("ma_dezon") != "900" {
		t.Errorf("SP 3 về chờ, giữ bản chép: %s", js(d))
	}
	if m.tbl["db_san_pham"][2].Val("da_duyet") != false {
		t.Error("SP 3 phải hạ duyệt")
	}
	// giuDuyet: không đụng
	m.tbl["duyet_dezon"][1].Set("trang_thai", "approved")
	if _, err := s.UpdateDbProductTracked(ctx, revAdmin, "3", omap.Of("TÊN SẢN PHẨM", "SP BA 2"), omap.Of("giuDuyet", true)); err != nil {
		t.Fatal(err)
	}
	if m.tbl["duyet_dezon"][1].Val("trang_thai") != "approved" {
		t.Error("giuDuyet không được đổi duyet_dezon")
	}
	// không nối kho Dezon (test golden): không lệnh nào tới duyet_dezon
	s2, m2, _, ctx2 := revSvc(false)
	s2.share = nil
	if _, err := s2.UpdateDbProductTracked(ctx2, revAdmin, "2", omap.Of("TÊN SẢN PHẨM", "X"), nil); err != nil {
		t.Fatal(err)
	}
	if n := m2.count("update duyet_dezon"); n != 0 {
		t.Errorf("share nil mà vẫn ghi duyet_dezon: %v", m2.calls)
	}
}

// REST: GET /product-reviews, POST /product-reviews/reject - middleware admin + mã lỗi.
func TestProductReviewsHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	goi := func(a *actor.Actor, method, path, body string) *httptest.ResponseRecorder {
		s, _, _, ctx := revSvc(false)
		e := gin.New()
		e.Use(func(c *gin.Context) {
			if a != nil {
				actor.Set(c, a)
			}
			c.Request = c.Request.WithContext(ctx)
		}, middleware.JSONBody(middleware.JSONBodyLimit))
		s.RegisterRoutes(e.Group("/api/v1"))
		req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		e.ServeHTTP(w, req)
		return w
	}
	w := goi(revSuper, "GET", "/product-reviews", "")
	if w.Code != 200 || !strings.HasPrefix(w.Body.String(), `{"ok":true,"result":{"items":[{"id":`) || !strings.HasSuffix(w.Body.String(), `"duyet":true}}`) {
		t.Errorf("GET super: %d %s", w.Code, w.Body.String())
	}
	if w := goi(&actor.Actor{UID: "n1", R: "staff", CT: "c1"}, "GET", "/product-reviews", ""); w.Code != 403 {
		t.Errorf("nhân viên: %d %s", w.Code, w.Body.String())
	}
	if w := goi(nil, "GET", "/product-reviews", ""); w.Code != 401 {
		t.Errorf("chưa đăng nhập: %d", w.Code)
	}
	w = goi(revSuper, "POST", "/product-reviews/reject", `{"ids":[1],"note":"Thiếu ảnh"}`)
	if w.Code != 200 || w.Body.String() != `{"ok":true,"result":{"n":1}}` {
		t.Errorf("reject super: %d %s", w.Code, w.Body.String())
	}
	w = goi(revSuper, "POST", "/product-reviews/reject", `{"ids":[1]}`)
	if w.Code != 400 || w.Body.String() != `{"error":"`+msgNhapLyDo+`"}` {
		t.Errorf("reject thiếu lý do: %d %s", w.Code, w.Body.String())
	}
	w = goi(revAdmin, "POST", "/product-reviews/reject", `{"ids":[1],"note":"x"}`)
	if w.Code != 403 || w.Body.String() != `{"error":"`+msgKhongDuyet+`"}` {
		t.Errorf("reject admin công ty con: %d %s", w.Code, w.Body.String())
	}
}
