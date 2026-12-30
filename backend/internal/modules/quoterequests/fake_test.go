package quoterequests

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Công ty giả: A, B là bên gửi; X, Y là nhà cung cấp.
const coA, coB, coX, coY = "co-a", "co-b", "co-x", "co-y"

// fakeAccess: quyền ở qs/guibaogia theo tài khoản. legacy = LegacyAny trả true; hide = tài khoản bị bỏ mục giaNcc; deny = mục "tab#mục" bị bỏ xem; readErr = lỗi đọc quyền.
type fakeAccess struct {
	can     map[string][]string
	legacy  map[string]bool
	hide    map[string]bool
	deny    map[string][]string
	readErr error
}

func (f *fakeAccess) Can(_ context.Context, a *actor.Actor, mod, tb, action string) (bool, error) {
	if f.readErr != nil {
		return false, f.readErr
	}
	return a != nil && mod == "qs" && tb == "guibaogia" && slices.Contains(f.can[jsval.Str(a.UID)], action), nil
}
func (f *fakeAccess) LegacyAny(_ context.Context, a *actor.Actor, _ string) (bool, error) {
	return f.legacy[jsval.Str(a.UID)], nil
}
func (f *fakeAccess) ItemDenied(_ context.Context, a *actor.Actor, _, tb, item, _ string) bool {
	return tb == "guibaogia" && item == "giaNcc" && f.hide[jsval.Str(a.UID)] || slices.Contains(f.deny[jsval.Str(a.UID)], tb+"#"+item)
}
func (f *fakeAccess) SecureHidden(context.Context, *actor.Actor, string, string) bool { return false }
func (f *fakeAccess) SecureHiddenErr(context.Context, *actor.Actor, string, string) (bool, error) {
	return false, nil
}

type fakeTypes struct{}

func (fakeTypes) CompanyType(_ context.Context, id any) (string, bool, error) {
	if s := jsval.Str(id); s == coX || s == coY {
		return contracts.CompanyTypeNcc, true, nil
	}
	return "", true, nil
}

type note struct{ company, to, kind, body, ref string }

type fakeNotifier struct{ sent []note }

func (f *fakeNotifier) Notify(ctx context.Context, uid any, kind, _, body string, ref any) {
	f.sent = append(f.sent, note{jsval.Str(tenant.TenantID(ctx)), jsval.Str(uid), kind, body, jsval.Str(ref)})
}

// fakeLines: dòng bóc tách giả với số tiền và thông tin nội bộ mồi, không được lọt sang nhà cung cấp.
type fakeLines struct{}

const bait = 777777.0

func (fakeLines) GetLinesFor(_ context.Context, _ *actor.Actor, maDA any) ([]any, error) {
	line := func(id, ten string, sl float64) any {
		return omap.Of("lineId", id, "maDA", maDA, "nhom", "3.2.6.1", "maSP", "SP-"+id, "ten", ten, "thuongHieu", "TOTO", "ncc", "BAIT-ncc",
			"moTa", "Mô tả", "kichThuoc", "60x40", "hinhAnh", "/files/a.jpg", "dvt", "Cái", "soLuong", sl, "donGiaVon", bait, "chietKhau", bait,
			"lnPct", bait, "donGiaBan", bait, "ckKhach", bait, "donGia", bait, "thanhTienVon", bait, "thanhTienBan", bait, "ghiChu", "BAIT-ghi chú",
			"loai", "Loại 1 khối", "tang", "Tầng 2", "khuVuc", "Phòng tắm", "maBanVe", "BV-07", "extra", omap.Of("x", "BAIT-extra"))
	}
	return []any{line("11", "Bồn cầu", 2), line("12", "Lavabo", 1.5), line("13", "Vòi", 3), line("14", "Gương", 0), line("15", "Kệ", -1)}, nil
}

type fakeProjects struct{}

// GetProject: chỉ dự án của công ty trong ctx, như tầng dữ liệu thật.
func (fakeProjects) GetProject(ctx context.Context, maDA any) (*omap.Map, error) {
	if owner := map[string]string{"DA-1": coA, "DA-AN": coA, "DA-B": coB}[jsval.Str(maDA)]; owner == "" || owner != jsval.Str(tenant.TenantID(ctx)) {
		return nil, nil
	}
	return omap.Of("maDA", maDA, "ten", "Nhà phố Q7"), nil
}

// GetProjectFor: trả cả dự án được chia sẻ (như bản thật); DA-AN bị ẩn với mọi người.
func (fakeProjects) GetProjectFor(ctx context.Context, _ *actor.Actor, maDA any) (*omap.Map, error) {
	if maDA == "DA-AN" {
		return nil, nil
	}
	return omap.Of("maDA", maDA, "ten", "Nhà phố Q7", "khachHang", "BAIT-khách", "sdt", "BAIT-sdt", "diaChi", "BAIT-địa chỉ"), nil
}

type fakeShared struct{}

func (fakeShared) SharedProject(ctx context.Context, _ *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	return ctx, &contracts.DezonShare{}, maDA == "DA-CHIA-SE", nil
}

// fakeRepo: kho trong bộ nhớ, tự lọc theo công ty như tầng dữ liệu thật.
type fakeRepo struct {
	reqs, items []*omap.Map
	users       map[string]*omap.Map // ghi đè cột của tài khoản (role, cong_ty_id, active)
	unscoped    int                  // số lần bên gửi đọc / ghi khi ctx không có công ty
	last        float64
	itemsErr    error // lỗi trả về khi đọc dòng hàng
}

func pick(rows []*omap.Map, ok func(*omap.Map) bool) []*omap.Map {
	out := []*omap.Map{}
	for _, x := range rows {
		if ok(x) {
			out = append(out, x)
		}
	}
	return out
}

func clone(rows []*omap.Map) []*omap.Map {
	for i, r := range rows {
		rows[i] = r.Clone()
	}
	return rows
}

// fakeScope: luật của Bóc tách theo mã sản phẩm: tài khoản -> mã -> luật. Tài khoản không có trong map: không bị giới hạn.
type fakeScope struct {
	by  map[string]map[string]contracts.SnapshotRule
	err error
}

func (f *fakeScope) SnapshotRules(_ context.Context, a *actor.Actor, lines []*omap.Map) ([]contracts.SnapshotRule, error) {
	by, ok := f.by[jsval.Str(a.UID)]
	if f.err != nil || !ok {
		return nil, f.err
	}
	out := make([]contracts.SnapshotRule, len(lines))
	for i, l := range lines {
		// dòng nhà cung cấp thêm (mã thử "NCC...") không có dòng gốc và hạng mục
		if added := strings.HasPrefix(jsval.Str(l.Val("maSP")), "NCC"); added != (l.Val("lineId") == "") || (!added && l.Val("nhom") != "3.2.6.1") {
			return nil, errors.New("bản chụp thiếu mã dòng hoặc hạng mục")
		}
		out[i] = by[jsval.Str(l.Val("maSP"))]
	}
	return out, nil
}

// fakeVisible: tài khoản có trong map chỉ thấy các dự án liệt kê.
type fakeVisible map[string][]string

func (f fakeVisible) VisibleProjects(_ context.Context, a *actor.Actor) (out []contracts.ProjectBrief, limited bool, err error) {
	codes, limited := f[jsval.Str(a.UID)]
	for _, c := range codes {
		out = append(out, contracts.ProjectBrief{MaDA: c})
	}
	return out, limited, nil
}

func apply(rows []*omap.Map, patch *omap.Map) (*omap.Map, error) {
	for _, r := range rows {
		for _, k := range patch.Keys() {
			r.Set(k, patch.Val(k))
		}
		return r.Clone(), nil
	}
	return nil, nil
}

func (f *fakeRepo) mine(ctx context.Context, id string, all bool) []*omap.Map {
	ct := jsval.Str(tenant.TenantID(ctx))
	if ct == "" {
		f.unscoped++
	}
	return pick(f.reqs, func(r *omap.Map) bool {
		return (all || r.Val("cong_ty_id") == ct) && (id == "" || jsval.Str(r.Val("id")) == id)
	})
}
func (f *fakeRepo) ofNcc(ncc, id string) []*omap.Map {
	return pick(f.reqs, func(r *omap.Map) bool {
		return ncc != "" && r.Val("ncc_id") == ncc && (id == "" || jsval.Str(r.Val("id")) == id)
	})
}
func (f *fakeRepo) Requests(ctx context.Context, all bool) ([]*omap.Map, error) {
	return clone(f.mine(ctx, "", all)), nil
}
func (f *fakeRepo) Request(ctx context.Context, id string, _, all bool) (*omap.Map, error) {
	return first(clone(f.mine(ctx, id, all)), nil)
}
func (f *fakeRepo) Items(ctx context.Context, ids []any, _, all bool) ([]*omap.Map, error) {
	if f.itemsErr != nil {
		return nil, f.itemsErr
	}
	own := rowIDs(f.mine(ctx, "", all))
	return clone(pick(f.items, func(x *omap.Map) bool {
		return slices.Contains(ids, x.Val("yeu_cau_id")) && slices.Contains(own, x.Val("yeu_cau_id"))
	})), nil
}
func (f *fakeRepo) InsertRequest(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	f.last++
	r := row.Clone().Set("id", f.last).Set("cong_ty_id", tenant.TenantID(ctx)).Set("phien_ban", 1.0)
	f.reqs = append(f.reqs, r)
	return r.Clone(), nil
}
func (f *fakeRepo) InsertItems(_ context.Context, rows []*omap.Map) error {
	for _, r := range rows {
		f.last++
		f.items = append(f.items, r.Clone().Set("id", f.last))
	}
	return nil
}
func (f *fakeRepo) UpdateRequest(ctx context.Context, id string, p *omap.Map) (*omap.Map, error) {
	return apply(f.mine(ctx, id, false), p)
}
func (f *fakeRepo) RemoveRequest(ctx context.Context, id string) error {
	gone := f.mine(ctx, id, false)
	f.reqs = pick(f.reqs, func(r *omap.Map) bool { return !slices.Contains(gone, r) })
	return nil
}
func (f *fakeRepo) SupplierRequests(_ context.Context, ncc string) ([]*omap.Map, error) {
	return clone(f.ofNcc(ncc, "")), nil
}
func (f *fakeRepo) SupplierRequest(_ context.Context, ncc, id string, _ bool) (*omap.Map, error) {
	return first(clone(f.ofNcc(ncc, id)), nil)
}
func (f *fakeRepo) SupplierItems(ctx context.Context, _ string, ids []any, full bool) ([]*omap.Map, error) {
	return f.Items(ctx, ids, full, true)
}
func (f *fakeRepo) SupplierUpdate(_ context.Context, ncc, id string, p *omap.Map) (*omap.Map, error) {
	return apply(f.ofNcc(ncc, id), p)
}
func (f *fakeRepo) SupplierUpdateItem(_ context.Context, _, req string, item any, p *omap.Map) error {
	_, err := apply(pick(f.items, func(x *omap.Map) bool { return x.Val("id") == item && jsval.Str(x.Val("yeu_cau_id")) == req }), p)
	return err
}
func (f *fakeRepo) SupplierInsertItems(ctx context.Context, ncc, req string, rows []*omap.Map) error {
	own := f.ofNcc(ncc, req)
	if len(own) != 1 {
		return errNotFound
	}
	for _, r := range rows {
		r.Set("yeu_cau_id", own[0].Val("id"))
	}
	return f.InsertItems(ctx, rows)
}
func (f *fakeRepo) SupplierRemoveItems(_ context.Context, _, req string, ids []any) error {
	f.items = pick(f.items, func(x *omap.Map) bool {
		return !(slices.Contains(ids, x.Val("id")) && jsval.Str(x.Val("yeu_cau_id")) == req && isAdded(x))
	})
	return nil
}
func (f *fakeRepo) MarkViewed(_ context.Context, ncc, id, at string) error {
	_, err := apply(pick(f.ofNcc(ncc, id), func(r *omap.Map) bool { return jsval.IsNullish(r.Val("xem_luc")) }), omap.Of("xem_luc", at))
	return err
}
func (f *fakeRepo) Suppliers(context.Context) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", coX, "ten", "NCC X", "han_dung", "2026-12-28"), omap.Of("id", coY, "ten", "NCC Y", "trang_thai_dk", "approved"),
		omap.Of("id", "co-het-han", "ten", "NCC hết hạn", "han_dung", "2026-12-27"), omap.Of("id", "co-cho", "ten", "NCC chờ duyệt", "trang_thai_dk", "pending"),
		omap.Of("id", "co-tu-choi", "ten", "NCC bị từ chối", "trang_thai_dk", "rejected"), omap.Of("id", "co-trong", "ten", "NCC chưa có tài khoản")}, nil
}
func (f *fakeRepo) ActiveUsers(_ context.Context, cos []string) ([]*omap.Map, error) {
	return pick([]*omap.Map{omap.Of("id", "x1", "cong_ty_id", coX), omap.Of("id", "x2", "cong_ty_id", coX), omap.Of("id", "y1", "cong_ty_id", coY),
		omap.Of("id", "h1", "cong_ty_id", "co-het-han"), omap.Of("id", "c1", "cong_ty_id", "co-cho"), omap.Of("id", "t1", "cong_ty_id", "co-tu-choi")},
		func(u *omap.Map) bool { return slices.Contains(cos, jsval.Str(u.Val("cong_ty_id"))) }), nil
}
func (f *fakeRepo) User(_ context.Context, id string) (*omap.Map, error) {
	return apply([]*omap.Map{omap.Of("id", id, "username", id, "ho_ten", "Tên "+id, "role", "staff", "active", true, "cong_ty_id", co[id])}, f.users[id])
}
func (f *fakeRepo) CompanyNames(_ context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		out[id] = "Công ty " + strings.ToUpper(strings.TrimPrefix(id, "co-"))
	}
	return out, nil
}

// co: công ty của từng tài khoản thử.
var co = map[string]string{"a1": coA, "xem": coA, "khong": coA, "an": coA, "cu": coA, "b1": coB, "x1": coX, "x2": coX, "xem_x": coX, "khong_x": coX, "y1": coY}

type env struct {
	t   *testing.T
	s   *Service
	r   *fakeRepo
	acc *fakeAccess
	n   *fakeNotifier
	now time.Time
}

func newEnv(t *testing.T) *env {
	all := []string{"view", "create", "edit", "delete"}
	e := &env{t: t, r: &fakeRepo{}, n: &fakeNotifier{}, now: time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)}
	e.acc = &fakeAccess{can: map[string][]string{"a1": all, "an": all, "b1": all, "x1": all, "y1": all, "xem": {"view"}, "xem_x": {"view"}},
		legacy: map[string]bool{"cu": true}, hide: map[string]bool{"an": true}}
	e.s = New(Deps{Repo: e.r, Access: e.acc, CompanyTypes: fakeTypes{}, Lines: fakeLines{}, Own: fakeProjects{}, Projects: fakeProjects{}, Shared: fakeShared{},
		Notifier: e.n, Now: func() time.Time { return e.now }})
	return e
}

func as(uid string) (context.Context, *actor.Actor) {
	role := "staff"
	if uid == "cu" {
		role = "admin"
	}
	return tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: role, CongTyID: co[uid]}), &actor.Actor{UID: uid, U: uid, R: role, CT: co[uid]}
}

// asSuper: super thuộc công ty A (từ migration 0086 super nào cũng có công ty), không "xem như" ("") hoặc đang xem như công ty ct.
func asSuper(ct string) (context.Context, *actor.Actor) {
	return tenant.With(context.Background(), tenant.Ctx{UID: "sp", Role: "super", CongTyID: coA, ViewAs: ct}), &actor.Actor{UID: "sp", U: "sp", R: "super", CT: coA}
}

func obj(t *testing.T, js string) *omap.Map {
	t.Helper()
	v, err := omap.Decode([]byte(js))
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsMap(v)
}

func (e *env) code(err error, want int) {
	e.t.Helper()
	got := 200
	if err != nil {
		got, _ = apperr.Status(err)
	}
	if got != want {
		e.t.Errorf("mã %d (%v), muốn %d", got, err, want)
	}
}

func (e *env) ok(m *omap.Map, err error) *omap.Map {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
	return m
}

func (e *env) create(uid, body string) (*omap.Map, error) {
	ctx, a := as(uid)
	return e.s.Create(ctx, a, obj(e.t, body))
}

const sendX = `{"projectCode":"DA-1","lineIds":["12","11"],"supplierIds":["co-x"],"message":"Báo sớm","deadline":"2026-12-30"}`

// send: a1 gửi cho X -> mã yêu cầu.
func (e *env) send() string {
	e.t.Helper()
	r := e.ok(e.create("a1", sendX))
	return jsval.Str(jsval.Get(jsval.AsArray(r.Val("requests"))[0], "id"))
}

func (e *env) patch(uid, id, body string) (*omap.Map, error) {
	ctx, a := as(uid)
	return e.s.Update(ctx, a, id, obj(e.t, body))
}
func (e *env) get(uid, id string) *omap.Map {
	e.t.Helper()
	ctx, a := as(uid)
	return e.ok(e.s.Get(ctx, a, id))
}
func (e *env) save(uid, id, body string) (*omap.Map, error) {
	ctx, a := as(uid)
	return e.s.SupplierSave(ctx, a, id, obj(e.t, body))
}
func (e *env) decline(uid, id, body string) (*omap.Map, error) {
	ctx, a := as(uid)
	return e.s.SupplierDecline(ctx, a, id, obj(e.t, body))
}
func (e *env) supplierGet(uid, id string) *omap.Map {
	e.t.Helper()
	ctx, a := as(uid)
	return e.ok(e.s.SupplierGet(ctx, a, id))
}
func item(m *omap.Map, i int) *omap.Map { return jsval.AsMap(jsval.AsArray(m.Val("items"))[i]) }
