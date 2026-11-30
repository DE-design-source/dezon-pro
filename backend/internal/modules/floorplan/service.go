// Package floorplan: module Mặt bằng ở trang Kinh doanh - thư viện nội thất nhập vào + mặt bằng mẫu, dùng chung trong công ty.
// Tính năng mới, chỉ bản Go: REST /api/v1/floorplan/... (không có hàm /api/:fn). Bảng: mb_thu_vien, mb_mau (migration 0062).
// Quyền: ai vào được Kinh doanh cũng xem / dùng được; thêm, sửa, xoá cần admin hoặc subadmin (cũng phải vào được Kinh doanh).
package floorplan

import (
	"context"
	"encoding/base64"
	"math/rand/v2"
	"net/http"
	"regexp"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/platform/storage"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Tab = khoá module Kinh doanh trong phân quyền 3 cấp (Mặt bằng mở từ trang này).
const Tab = "kinhdoanh"

const (
	maxLibraries = 50
	maxSamples   = 500
	maxItems     = 2000
	maxSym       = 2 << 20  // hình 1 món (data URI)
	maxLibBytes  = 12 << 20 // tổng hình của 1 thư viện
	maxImage     = 5 << 20  // ảnh mặt bằng mẫu sau khi giải mã
	minDim       = 0.03     // m, khớp thuVien.js
	maxDim       = 15.0
)

var (
	// khớp KINDS trong frontend/src/pages/KinhDoanh/components/matbang/thuVien.js
	kinds = set("box", "bed", "night", "ward", "desk", "sofa", "table", "tv", "shelf", "altar", "plant", "counter", "fridge", "dset",
		"chair", "wc", "lav", "shower", "washer", "car", "moto")
	facings  = set("", "Bắc", "Đông Bắc", "Đông", "Đông Nam", "Nam", "Tây Nam", "Tây", "Tây Bắc")
	reItemID = regexp.MustCompile(`^[a-z0-9]{1,40}$`)
	reSym    = regexp.MustCompile(`^data:image/(svg\+xml,[A-Za-z0-9%\-_.!~*'()]+|(png|jpeg|jpg|webp);base64,[A-Za-z0-9+/=]+)$`)
	reImg    = regexp.MustCompile(`^data:image/(png|jpeg|jpg|webp);base64,`)
)

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// FileStore: phần kho file module này dùng (*storage.Client).
type FileStore interface {
	contracts.Uploader
	Remove(p string) error
}

// Deps: do internal/server/routes.go truyền vào. Repo chỉ dùng trong test (bỏ trống = Postgres).
type Deps struct {
	DB     *database.DB
	Access contracts.AccessChecker // phân quyền 3 cấp (N21); nil = chỉ super
	Files  FileStore               // lưu ảnh mặt bằng mẫu (UPLOAD_DIR, /files/floorplan/...)
	Repo   Repository
}

// Service: nghiệp vụ Mặt bằng.
type Service struct {
	repo   Repository
	access contracts.AccessChecker
	files  FileStore
	now    func() time.Time
}

// New tạo service.
func New(d Deps) *Service {
	repo := d.Repo
	if repo == nil {
		repo = newPgRepo(d.DB)
	}
	return &Service{repo: repo, access: d.Access, files: d.Files, now: time.Now}
}

/* ---------------- Quyền ---------------- */

func (s *Service) allow(ctx context.Context, a *actor.Actor) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !jsval.Truthy(tenant.TenantID(ctx)) {
		if a.IsSuper() {
			return apperr.BadRequest("Chọn công ty (Xem như công ty) để dùng Mặt bằng")
		}
		return apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
	}
	if a.IsSuper() {
		return nil
	}
	if s.access != nil {
		ok, err := s.access.Can(ctx, a, Tab, "", "view")
		if err != nil || ok {
			return err
		}
	}
	return apperr.Forbidden("Tài khoản không có quyền vào Kinh doanh")
}

func (s *Service) allowWrite(ctx context.Context, a *actor.Actor) error {
	if err := s.allow(ctx, a); err != nil {
		return err
	}
	if !a.CanManageStaff() {
		return apperr.Forbidden("Chỉ quản trị được sửa thư viện và mặt bằng mẫu")
	}
	return nil
}

/* ---------------- Thư viện nội thất ---------------- */

// Load: thư viện (không kèm món) + mặt bằng mẫu của công ty; canEdit cho giao diện biết có được thêm / sửa / xoá.
func (s *Service) Load(ctx context.Context, a *actor.Actor) (any, error) {
	if err := s.allow(ctx, a); err != nil {
		return nil, err
	}
	libs, err := s.repo.ListLibraries(ctx)
	if err != nil {
		return nil, err
	}
	samples, err := s.repo.ListSamples(ctx)
	if err != nil {
		return nil, err
	}
	lo, so := make([]any, len(libs)), make([]any, len(samples))
	for i, r := range libs {
		lo[i] = libOut(r)
	}
	for i, r := range samples {
		so[i] = sampleOut(r)
	}
	return omap.Of("libraries", lo, "samples", so, "canEdit", a.CanManageStaff()), nil
}

// GetLibrary: một thư viện kèm các món.
func (s *Service) GetLibrary(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if err := s.allow(ctx, a); err != nil {
		return nil, err
	}
	r, err := s.repo.GetLibrary(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, apperr.NotFound("Không tìm thấy thư viện")
	}
	return libOut(r).Set("items", r.Val("mon")), nil
}

// CreateLibrary: lưu thư viện vừa nhập {name, source, items}.
func (s *Service) CreateLibrary(ctx context.Context, a *actor.Actor, body *omap.Map) (any, error) {
	if err := s.allowWrite(ctx, a); err != nil {
		return nil, err
	}
	name := cut(str(body, "name"), 60)
	if name == "" {
		return nil, apperr.BadRequest("Thiếu tên thư viện")
	}
	items, err := itemsIn(body.Val("items"))
	if err != nil {
		return nil, err
	}
	if libs, err := s.repo.ListLibraries(ctx); err != nil {
		return nil, err
	} else if len(libs) >= maxLibraries {
		return nil, apperr.BadRequest("Công ty đã có tối đa 50 thư viện, hãy xoá bớt")
	}
	now := s.stamp()
	r, err := s.repo.InsertLibrary(ctx, omap.Of("ten", name, "nguon", cut(str(body, "source"), 160), "dang_dung", true, "so_mon", float64(len(items)),
		"mon", items, "nguoi_tao", jsval.Or(a.UID, nil), "ngay_tao", now, "cap_nhat", now))
	if err != nil {
		return nil, err
	}
	return libOut(r).Set("items", r.Val("mon")), nil
}

// UpdateLibrary: bật / tắt, đổi tên, đổi nguồn (chỉ khoá gửi lên).
func (s *Service) UpdateLibrary(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (any, error) {
	if err := s.allowWrite(ctx, a); err != nil {
		return nil, err
	}
	p := omap.New()
	if body.Has("name") {
		n := cut(str(body, "name"), 60)
		if n == "" {
			return nil, apperr.BadRequest("Thiếu tên thư viện")
		}
		p.Set("ten", n)
	}
	if body.Has("source") {
		p.Set("nguon", cut(str(body, "source"), 160))
	}
	if body.Has("enabled") {
		p.Set("dang_dung", jsval.Truthy(body.Val("enabled")))
	}
	if p.Len() == 0 {
		return nil, apperr.BadRequest("Không có thông tin nào để sửa")
	}
	r, err := s.repo.UpdateLibrary(ctx, id, p.Set("cap_nhat", s.stamp()))
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, apperr.NotFound("Không tìm thấy thư viện")
	}
	return libOut(r), nil
}

// DeleteLibrary: xoá hẳn thư viện.
func (s *Service) DeleteLibrary(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if err := s.allowWrite(ctx, a); err != nil {
		return nil, err
	}
	n, err := s.repo.DeleteLibrary(ctx, id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, apperr.NotFound("Không tìm thấy thư viện")
	}
	return omap.Of("ok", true), nil
}

// itemsIn: kiểm từng món, chỉ giữ các khoá đã biết. sym (hình) phải là data URI ảnh: giao diện chỉ hiện qua <image href>.
func itemsIn(v any) ([]any, error) {
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return nil, apperr.BadRequest("Thư viện chưa có món nào")
	}
	if len(arr) > maxItems {
		return nil, apperr.BadRequest("Tối đa 2000 món mỗi thư viện")
	}
	out, ids, total := make([]any, 0, len(arr)), map[string]bool{}, 0
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok {
			return nil, apperr.BadRequest("Món trong thư viện không hợp lệ")
		}
		id, name, kind, group, sym := str(m, "id"), cut(str(m, "name"), 80), str(m, "kind"), cut(str(m, "group"), 40), str(m, "sym")
		if name == "" {
			return nil, apperr.BadRequest("Có món thiếu tên")
		}
		if !reItemID.MatchString(id) || ids[id] {
			return nil, apperr.BadRequest("Món \"" + name + "\" có mã sai hoặc trùng")
		}
		ids[id] = true
		if !kinds[kind] {
			return nil, apperr.BadRequest("Món \"" + name + "\" có loại không hợp lệ")
		}
		if group == "" {
			group = "Khác"
		}
		l, d, h := num(m, "L"), num(m, "D"), num(m, "H")
		if !between(l, minDim, maxDim) || !between(d, minDim, maxDim) || !between(h, 0, maxDim) {
			return nil, apperr.BadRequest("Món \"" + name + "\" có kích thước không hợp lệ")
		}
		total += len(sym)
		if len(sym) > maxSym || total > maxLibBytes {
			return nil, apperr.BadRequest("Hình của thư viện quá lớn (tối đa 2 MB mỗi món, 12 MB mỗi thư viện)")
		}
		if sym != "" && !reSym.MatchString(sym) {
			return nil, apperr.BadRequest("Món \"" + name + "\" có hình không hợp lệ")
		}
		out = append(out, omap.Of("id", id, "name", name, "kind", kind, "group", group, "L", l, "D", d, "H", h, "sym", sym))
	}
	return out, nil
}

func libOut(r *omap.Map) *omap.Map {
	return omap.Of("id", r.Val("id"), "name", r.Val("ten"), "source", r.Val("nguon"), "enabled", r.Val("dang_dung"),
		"count", r.Val("so_mon"), "createdAt", r.Val("ngay_tao"))
}

/* ---------------- Mặt bằng mẫu ---------------- */

// CreateSample: thêm mẫu {name, w, d, f, b, dir, image: data:image/...;base64}; ảnh lưu vào kho file.
func (s *Service) CreateSample(ctx context.Context, a *actor.Actor, body *omap.Map) (any, error) {
	if err := s.allowWrite(ctx, a); err != nil {
		return nil, err
	}
	row, err := sampleIn(body)
	if err != nil {
		return nil, err
	}
	if !row.Has("ten") {
		return nil, apperr.BadRequest("Thiếu tên mặt bằng mẫu")
	}
	if list, err := s.repo.ListSamples(ctx); err != nil {
		return nil, err
	} else if len(list) >= maxSamples {
		return nil, apperr.BadRequest("Công ty đã có tối đa 500 mặt bằng mẫu, hãy xoá bớt")
	}
	url := ""
	if data := str(body, "image"); data != "" {
		if url, err = s.saveImage(ctx, data); err != nil {
			return nil, err
		}
	}
	now := s.stamp()
	r, err := s.repo.InsertSample(ctx, row.Set("anh", url).Set("nguoi_tao", jsval.Or(a.UID, nil)).Set("ngay_tao", now).Set("cap_nhat", now))
	if err != nil {
		s.removeImage(url)
		return nil, err
	}
	return sampleOut(r), nil
}

// UpdateSample: sửa nhãn (chỉ khoá gửi lên; số 0 / rỗng = bỏ nhãn).
func (s *Service) UpdateSample(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (any, error) {
	if err := s.allowWrite(ctx, a); err != nil {
		return nil, err
	}
	p, err := sampleIn(body)
	if err != nil {
		return nil, err
	}
	if p.Len() == 0 {
		return nil, apperr.BadRequest("Không có thông tin nào để sửa")
	}
	r, err := s.repo.UpdateSample(ctx, id, p.Set("cap_nhat", s.stamp()))
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, apperr.NotFound("Không tìm thấy mặt bằng mẫu")
	}
	return sampleOut(r), nil
}

// DeleteSample: xoá mẫu và ảnh của mẫu.
func (s *Service) DeleteSample(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if err := s.allowWrite(ctx, a); err != nil {
		return nil, err
	}
	r, err := s.repo.DeleteSample(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, apperr.NotFound("Không tìm thấy mặt bằng mẫu")
	}
	s.removeImage(jsval.Str(r.Val("anh")))
	return omap.Of("ok", true), nil
}

func sampleIn(body *omap.Map) (*omap.Map, error) {
	p := omap.New()
	if body.Has("name") {
		n := cut(str(body, "name"), 120)
		if n == "" {
			return nil, apperr.BadRequest("Thiếu tên mặt bằng mẫu")
		}
		p.Set("ten", n)
	}
	for _, f := range []struct {
		key, col, label string
		max             float64
		whole           bool
	}{{"w", "rong", "Chiều rộng", 1000, false}, {"d", "sau", "Chiều sâu", 1000, false}, {"f", "so_tang", "Số tầng", 100, true}, {"b", "so_phong_ngu", "Số phòng ngủ", 100, true}} {
		if !body.Has(f.key) {
			continue
		}
		v := num(body, f.key)
		if v == 0 {
			p.Set(f.col, nil)
			continue
		}
		if !between(v, 0.01, f.max) || (f.whole && v != float64(int(v))) {
			return nil, apperr.BadRequest(f.label + " không hợp lệ")
		}
		p.Set(f.col, v)
	}
	if body.Has("dir") {
		d := str(body, "dir")
		if !facings[d] {
			return nil, apperr.BadRequest("Hướng không hợp lệ")
		}
		p.Set("huong", d)
	}
	return p, nil
}

func (s *Service) saveImage(ctx context.Context, data string) (string, error) {
	loc := reImg.FindStringSubmatchIndex(data)
	if loc == nil {
		return "", apperr.BadRequest("Ảnh mặt bằng phải là PNG, JPG hoặc WebP")
	}
	if base64.StdEncoding.DecodedLen(len(data)-loc[1]) > maxImage+3 {
		return "", apperr.BadRequest("Ảnh quá lớn (tối đa 5 MB)")
	}
	buf, err := base64.StdEncoding.DecodeString(data[loc[1]:])
	if err != nil || len(buf) == 0 {
		return "", apperr.BadRequest("Ảnh mặt bằng không hợp lệ")
	}
	if len(buf) > maxImage {
		return "", apperr.BadRequest("Ảnh quá lớn (tối đa 5 MB)")
	}
	// tin nội dung file, không tin kiểu client khai
	ct := http.DetectContentType(buf)
	ext, ok := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}[ct]
	if !ok {
		return "", apperr.BadRequest("Ảnh mặt bằng không hợp lệ")
	}
	if s.files == nil {
		return "", apperr.New("Máy chủ chưa cấu hình kho file")
	}
	// /files không cần đăng nhập nên tên ảnh phải khó đoán
	path := "floorplan/" + jsval.NumberToString(jsval.NowMs()) + "-" + jsval.NumberToString(float64(rand.Uint64N(1<<53))) + "." + ext
	return s.files.Upload(ctx, buf, path, ct)
}

func (s *Service) removeImage(url string) {
	if url == "" || s.files == nil {
		return
	}
	if p, ok := storage.PathOf(url); ok {
		if err := s.files.Remove(p); err != nil {
			logger.Error("floorplan", "xoá ảnh mặt bằng mẫu lỗi:", err.Error())
		}
	}
}

func sampleOut(r *omap.Map) *omap.Map {
	return omap.Of("id", r.Val("id"), "name", r.Val("ten"), "w", r.Val("rong"), "d", r.Val("sau"), "f", r.Val("so_tang"),
		"b", r.Val("so_phong_ngu"), "dir", r.Val("huong"), "image", r.Val("anh"), "createdAt", r.Val("ngay_tao"))
}

/* ---------------- Tiện ích ---------------- */

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339Nano) }

func str(m *omap.Map, k string) string {
	v := m.Val(k)
	if jsval.IsNullish(v) {
		return ""
	}
	return jsval.Trim(jsval.Str(v))
}

func num(m *omap.Map, k string) float64 {
	v := m.Val(k)
	if jsval.IsNullish(v) {
		return 0
	}
	return jsval.ToNumber(v)
}

// between: NaN -> false.
func between(v, lo, hi float64) bool { return v >= lo && v <= hi }

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
