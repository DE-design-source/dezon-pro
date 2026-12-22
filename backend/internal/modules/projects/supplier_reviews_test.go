package projects

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func ojs(t *testing.T, s string) *omap.Map {
	t.Helper()
	v, err := omap.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsMap(v)
}

// nccDoi: thẻ tạo tay mới / đổi nội dung và mục đã theo dõi -> chờ duyệt; thương hiệu lấy từ sản phẩm không theo dõi; xoá nccInfo -> xoa.
func TestNccDoi(t *testing.T) {
	cu := ojs(t, `{"Toto":{"taoTay":true,"dc":"A"},"Inax":{"dc":"x"},"Cu":{"dc":"y"},"Bo":{"taoTay":true}}`)
	moi := ojs(t, `{"toto ":{"taoTay":true,"dc":"B"},"Inax":{"dc":"z"},"Cu":{"dc":"y2"},"Moi":{"taoTay":true},"SP":{"dc":"q"}}`)
	doi, xoa := nccDoi("nccInfo", cu, moi, moi, map[string]bool{"cu": true})
	want := map[string]string{"toto": "toto ", "cu": "Cu", "moi": "Moi"}
	if len(doi) != len(want) {
		t.Fatalf("doi = %v, cần %v", doi, want)
	}
	for k, v := range want {
		if doi[k] != v {
			t.Errorf("doi[%s] = %q, cần %q", k, doi[k], v)
		}
	}
	if _, co := doi["inax"]; co {
		t.Error("thương hiệu lấy từ sản phẩm (không taoTay, chưa theo dõi) không được chờ duyệt")
	}
	if !slices.Equal(xoa, []string{"bo"}) {
		t.Errorf("xoa = %v, cần [bo]", xoa)
	}
	// không đổi gì -> không có gì
	if d, x := nccDoi("nccInfo", cu, cu, cu, nil); len(d) != 0 || len(x) != 0 {
		t.Errorf("không đổi mà doi=%v xoa=%v", d, x)
	}
	// logo: đổi / gỡ logo của thẻ tạo tay -> chờ duyệt (tên theo nccInfo); logo thương hiệu thường -> bỏ qua; không có xoa
	info := ojs(t, `{"TOTO":{"taoTay":true},"Inax":{}}`)
	d, x := nccDoi("nccLogo", ojs(t, `{"toto":"a.png","Inax":"i.png"}`), ojs(t, `{"Inax":"i2.png"}`), info, nil)
	if len(d) != 1 || d["toto"] != "TOTO" || len(x) != 0 {
		t.Errorf("logo: doi=%v xoa=%v", d, x)
	}
}

func TestNccGopKhoaChinh(t *testing.T) {
	g := jsval.AsMap(nccGop(ojs(t, `{"dc":"cũ","web":"w"}`), ojs(t, `{"dc":"mới","taoTay":true}`), "c2"))
	if njs(g) != `{"dc":"mới","web":"w","taoTay":true,"nguonCongTy":"c2"}` {
		t.Errorf("nccGop = %s", njs(g))
	}
	chinh := ojs(t, `{"TOTO ":{},"Khac":{}}`)
	if k := nccKhoaChinh("toto", "", "Toto", chinh); k != "TOTO " {
		t.Errorf("cùng tên chuẩn -> %q", k)
	}
	if k := nccKhoaChinh("toto", "khac", "Toto", chinh); k != "Khac" {
		t.Errorf("ma_dezon còn trong bản chính -> %q", k)
	}
	if k := nccKhoaChinh("moi", "", "Mới", chinh, nil); k != "Mới" {
		t.Errorf("chưa có -> %q", k)
	}
}

// ───────────── kho giả trong bộ nhớ: cài đặt theo công ty + duyet_dezon ─────────────

type rvNote struct {
	uid, kind, body string
}

type rvNotifier struct{ got []rvNote }

func (n *rvNotifier) Notify(_ context.Context, uid any, kind, _, body string, _ any) {
	n.got = append(n.got, rvNote{jsval.ToString(uid), kind, body})
}

type rvRepo struct {
	*fakeRepo
	main  string
	set   map[string]map[string]any // công ty -> khoa -> gia_tri
	rv    map[string][]*omap.Map    // công ty -> dòng duyet_dezon
	users map[string]string         // username|công ty -> id
	seq   int
}

func newRvRepo() *rvRepo {
	return &rvRepo{fakeRepo: &fakeRepo{}, main: "dz", set: map[string]map[string]any{}, rv: map[string][]*omap.Map{},
		users: map[string]string{"lan|c2": "u-lan"}}
}

func dec(s string) string {
	v, _ := jsval.DecodeURIComponent(s)
	return v
}

func ctOf(ctx context.Context) string { return jsval.ToString(tenant.TenantID(ctx)) }

func (r *rvRepo) ListCompanySettingKeys(ctx context.Context, keys []string, _ bool) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, k := range keys {
		if v, ok := r.set[ctOf(ctx)][k]; ok {
			out = append(out, omap.Of("khoa", k, "gia_tri", omap.DeepClone(v)))
		}
	}
	return out, nil
}

func khoaOf(loc string) string {
	v, _ := strings.CutPrefix(strings.Split(loc, "&")[0], "khoa=eq.")
	return dec(v)
}

func (r *rvRepo) FindCompanySetting(ctx context.Context, loc string, _ bool) ([]*omap.Map, error) {
	if _, ok := r.set[ctOf(ctx)][khoaOf(loc)]; ok {
		return []*omap.Map{omap.Of("khoa", khoaOf(loc))}, nil
	}
	return nil, nil
}

func (r *rvRepo) put(ct, k string, v any) {
	if r.set[ct] == nil {
		r.set[ct] = map[string]any{}
	}
	r.set[ct][k] = omap.DeepClone(v)
}

func (r *rvRepo) UpdateCompanySetting(ctx context.Context, loc string, row *omap.Map, _ bool) error {
	r.put(ctOf(ctx), khoaOf(loc), row.Val("gia_tri"))
	return nil
}

func (r *rvRepo) InsertCompanySetting(ctx context.Context, row *omap.Map, _ bool) error {
	r.put(ctOf(ctx), jsval.S(row.Val("khoa")), row.Val("gia_tri"))
	return nil
}

func (r *rvRepo) MainCompanyID(context.Context) (string, error) { return r.main, nil }

func (r *rvRepo) CompanyName(_ context.Context, id any) (string, error) {
	return "Cty " + jsval.ToString(id), nil
}

// khop: lọc PostgREST đơn giản (cot=eq.x, cot=in.(a,b)) trên 1 dòng.
func khop(row *omap.Map, filter string) bool {
	for _, f := range strings.Split(filter, "&") {
		if f == "" {
			continue
		}
		col, rest, _ := strings.Cut(f, "=")
		v := jsval.S(row.Val(col))
		if x, ok := strings.CutPrefix(rest, "eq."); ok && v != dec(x) {
			return false
		}
		if x, ok := strings.CutPrefix(rest, "neq."); ok && v == dec(x) {
			return false
		}
		if x, ok := strings.CutPrefix(rest, "in.("); ok && !slices.Contains(strings.Split(strings.TrimSuffix(x, ")"), ","), v) {
			return false
		}
	}
	return true
}

func (r *rvRepo) NccReviews(ctx context.Context, filter string, limit int) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, x := range r.rv[ctOf(ctx)] {
		if khop(x, nccRvLoc(filter)) {
			out = append(out, x.Clone())
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *rvRepo) InsertNccReview(ctx context.Context, row *omap.Map) error {
	r.seq++
	r.rv[ctOf(ctx)] = append(r.rv[ctOf(ctx)], row.Clone().Set("id", float64(r.seq)))
	return nil
}

func (r *rvRepo) UpdateNccReviews(ctx context.Context, filter string, patch *omap.Map) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, x := range r.rv[ctOf(ctx)] {
		if khop(x, nccRvLoc(filter)) {
			for _, k := range patch.Keys() {
				x.Set(k, patch.Val(k))
			}
			out = append(out, x.Clone())
		}
	}
	return out, nil
}

func (r *rvRepo) RemoveNccReviews(ctx context.Context, filter string) error {
	r.rv[ctOf(ctx)] = slices.DeleteFunc(r.rv[ctOf(ctx)], func(x *omap.Map) bool { return khop(x, nccRvLoc(filter)) })
	return nil
}

func (r *rvRepo) LockMainSettings(_ context.Context, mainID any, keys []string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, k := range keys {
		if v, ok := r.set[jsval.ToString(mainID)][k]; ok {
			out = append(out, omap.Of("khoa", k, "gia_tri", omap.DeepClone(v)))
		}
	}
	return out, nil
}

func (r *rvRepo) SaveMainSetting(_ context.Context, mainID any, khoa string, giaTri any, _, _ string, _ bool) error {
	r.put(jsval.ToString(mainID), khoa, giaTri)
	return nil
}

func (r *rvRepo) ActiveSuperIDs(context.Context) ([]any, error) { return []any{"s1", "s2"}, nil }

func (r *rvRepo) UserIDByName(_ context.Context, congTy any, username string) (any, error) {
	if id, ok := r.users[username+"|"+jsval.ToString(congTy)]; ok {
		return id, nil
	}
	return nil, nil
}

func rvCtx(ct, role, uid string) (context.Context, *actor.Actor) {
	a := &actor.Actor{UID: uid, U: map[string]string{"u-lan": "lan", "s1": "dezon"}[uid], R: role, CT: ct}
	return actor.With(tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: role, CongTyID: ct}), a), a
}

func appStatus(err error) int {
	var ae *apperr.AppError
	if apperr.As(err, &ae) {
		return ae.Status
	}
	return 0
}

// Luồng đủ: công ty con tạo NCC -> chờ duyệt + báo super; admin không duyệt được; super từ chối (thiếu lý do 400) / duyệt -> chép
// sang công ty chính; sửa lại -> chờ duyệt, duyệt lần 2 cập nhật đúng mục cũ (không tạo trùng); xoá NCC chờ duyệt -> bỏ dòng.
func TestSupplierReviewFlow(t *testing.T) {
	repo := newRvRepo()
	nt := &rvNotifier{}
	s := New(Deps{Repo: repo, Notifier: nt})
	s.now = func() string { return "2026-12-18T00:00:00.000Z" }
	cctx, admin := rvCtx("c2", "admin", "u-lan")

	save := func(k, js string) {
		t.Helper()
		if _, err := s.SetProjData(cctx, admin, "__cty", k, ojs(t, js)); err != nil {
			t.Fatal(err)
		}
	}
	save("nccInfo", `{"Toto":{"taoTay":true,"dc":"A"},"Inax":{"dc":"sp"}}`)
	save("nccLogo", `{"Toto":"toto.png"}`) // vẫn đang chờ: không báo thêm
	l, err := s.ListSupplierReviews(cctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	items := jsval.AsArray(l.Val("items"))
	if len(items) != 1 || l.Val("duyet") != false {
		t.Fatalf("danh sách = %s", njs(l))
	}
	if it := jsval.AsMap(items[0]); it.Val("ten") != "Toto" || it.Val("trangThai") != "cho" || it.Val("nguoiGui") != "lan" || it.Val("daLenDezon") != false {
		t.Errorf("mục = %s", njs(it))
	}
	if len(nt.got) != 2 || nt.got[0].kind != kindNccChoDuyet || nt.got[1].uid != "s2" || !strings.Contains(nt.got[0].body, "Toto") {
		t.Fatalf("thông báo super = %+v", nt.got)
	}

	// admin công ty con không duyệt được
	if _, err := s.ResolveSupplierReview(cctx, admin, "Toto", true, ""); appStatus(err) != http.StatusForbidden {
		t.Fatalf("admin resolve: %v", err)
	}
	sctx, sup := rvCtx("c2", "super", "s1") // super xem công ty c2 (x-view-company)
	if _, err := s.ResolveSupplierReview(sctx, sup, "Toto", false, " "); appStatus(err) != http.StatusBadRequest {
		t.Fatalf("từ chối thiếu lý do: %v", err)
	}
	if _, err := s.ResolveSupplierReview(sctx, sup, "Không có", true, ""); appStatus(err) != http.StatusNotFound {
		t.Fatalf("không có yêu cầu: %v", err)
	}
	if _, err := s.ResolveSupplierReview(sctx, sup, "toto", false, "Thiếu địa chỉ"); err != nil {
		t.Fatal(err)
	}
	if r := repo.rv["c2"][0]; r.Val("trang_thai") != "rejected" || r.Val("ly_do") != "Thiếu địa chỉ" {
		t.Fatalf("sau từ chối = %s", njs(r))
	}
	if last := nt.got[len(nt.got)-1]; last.uid != "u-lan" || last.kind != kindNccTuChoi {
		t.Errorf("báo người gửi = %+v", last)
	}
	if repo.set["dz"] != nil {
		t.Fatal("từ chối không được ghi vào công ty chính")
	}

	// công ty chính đã có mục cùng tên chuẩn khác cách viết -> duyệt cập nhật mục đó
	repo.put("dz", "nccInfo", ojs(t, `{"TOTO":{"web":"w"},"Khac":{}}`))
	save("nccInfo", `{"Toto":{"taoTay":true,"dc":"B"},"Inax":{"dc":"sp"}}`) // sửa lại -> chờ duyệt, báo lại
	if r := repo.rv["c2"][0]; r.Val("trang_thai") != "pending" || r.Val("ly_do") != nil {
		t.Fatalf("sửa lại sau từ chối = %s", njs(r))
	}
	r, err := s.ResolveSupplierReview(sctx, sup, "Toto", true, "")
	if err != nil {
		t.Fatal(err)
	}
	if njs(r) != `{"ten":"Toto","trangThai":"daDuyet","daLenDezon":true}` {
		t.Errorf("kết quả duyệt = %s", njs(r))
	}
	if got := njs(repo.set["dz"]["nccInfo"]); got != `{"TOTO":{"web":"w","taoTay":true,"dc":"B","nguonCongTy":"c2"},"Khac":{}}` {
		t.Errorf("nccInfo công ty chính = %s", got)
	}
	if got := njs(repo.set["dz"]["nccLogo"]); got != `{"TOTO":"toto.png"}` {
		t.Errorf("nccLogo công ty chính = %s", got)
	}
	if rv := repo.rv["c2"][0]; rv.Val("ma_dezon") != "TOTO" || rv.Val("trang_thai") != "approved" {
		t.Errorf("dòng duyệt = %s", njs(rv))
	}
	if _, err := s.ResolveSupplierReview(sctx, sup, "Toto", true, ""); appStatus(err) != http.StatusConflict {
		t.Errorf("duyệt lại mục đã duyệt: %v", err)
	}

	// sửa lại sau khi duyệt -> chờ duyệt (giữ ma_dezon); duyệt lần 2 cập nhật đúng mục, không tạo trùng
	save("nccInfo", `{"Toto":{"taoTay":true,"dc":"C"},"Inax":{"dc":"sp"}}`)
	if rv := repo.rv["c2"][0]; rv.Val("trang_thai") != "pending" || rv.Val("ma_dezon") != "TOTO" {
		t.Fatalf("sửa sau duyệt = %s", njs(rv))
	}
	if _, err := s.ResolveSupplierReview(sctx, sup, "Toto", true, ""); err != nil {
		t.Fatal(err)
	}
	if got := njs(repo.set["dz"]["nccInfo"]); got != `{"TOTO":{"web":"w","taoTay":true,"dc":"C","nguonCongTy":"c2"},"Khac":{}}` {
		t.Errorf("duyệt lần 2 = %s", got)
	}

	// NCC mới chờ duyệt rồi xoá -> bỏ dòng; dòng đã duyệt giữ lịch sử khi xoá
	save("nccInfo", `{"Toto":{"taoTay":true,"dc":"C"},"Moi":{"taoTay":true}}`)
	if len(repo.rv["c2"]) != 2 {
		t.Fatalf("thêm Moi: %d dòng", len(repo.rv["c2"]))
	}
	save("nccInfo", `{}`)
	if len(repo.rv["c2"]) != 1 || repo.rv["c2"][0].Val("khoa") != "toto" {
		t.Errorf("sau xoá còn %s", njs(repo.rv["c2"]))
	}
}

// Công ty chính lưu NCC: không cần duyệt (không có dòng, không báo); super duyệt ở công ty chính -> 400.
func TestSupplierReviewMainCompany(t *testing.T) {
	repo := newRvRepo()
	nt := &rvNotifier{}
	s := New(Deps{Repo: repo, Notifier: nt})
	ctx, sup := rvCtx("dz", "super", "s1")
	if _, err := s.SetProjData(ctx, sup, "__cty", "nccInfo", ojs(t, `{"Toto":{"taoTay":true}}`)); err != nil {
		t.Fatal(err)
	}
	if len(repo.rv) != 0 || len(nt.got) != 0 {
		t.Fatalf("công ty chính: dòng=%v báo=%v", repo.rv, nt.got)
	}
	if _, err := s.ResolveSupplierReview(ctx, sup, "Toto", true, ""); appStatus(err) != http.StatusBadRequest {
		t.Errorf("duyệt ở công ty chính: %v", err)
	}
	// super lưu NCC ở công ty con: vẫn chờ duyệt, không tự báo chính mình
	cctx, _ := rvCtx("c2", "super", "s1")
	if _, err := s.SetProjData(cctx, sup, "__cty", "nccInfo", ojs(t, `{"Toto":{"taoTay":true}}`)); err != nil {
		t.Fatal(err)
	}
	if len(repo.rv["c2"]) != 1 || len(nt.got) != 1 || nt.got[0].uid != "s2" {
		t.Errorf("super lưu ở công ty con: dòng=%d báo=%+v", len(repo.rv["c2"]), nt.got)
	}
}
