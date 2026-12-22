// Package paintcolors: bảng màu sơn theo hãng (vd Dulux) cho bộ chọn màu ở Bóc tách, mỗi công ty một bảng riêng.
// Tính năng mới, chỉ bản Go: GET /api/v1/paint-colors, POST /api/v1/paint-colors/import (không có hàm /api/:fn).
// Bảng: mau_son (paint_colors, migration 0075, thuộc công ty). Xem: mọi tài khoản đăng nhập của công ty; nhập: admin / super.
package paintcolors

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const (
	maxRows  = 20000 // số màu tối đa 1 lần nhập (1 hãng)
	maxCode  = 100   // ký tự
	maxBrand = 100
	maxText  = 300 // tên, tên gốc, hiệu ứng, tình trạng
)

var reHex = regexp.MustCompile(`^[0-9A-F]{6}$`)

// Deps: do internal/server/routes.go truyền vào. Repo chỉ dùng trong test (bỏ trống = Postgres).
type Deps struct {
	DB   *database.DB
	Repo Repository
	// Share: phần kho Dezon được chỉ định cho tài khoản nhà cung cấp (access, contracts.DezonShareReader); nil = không lọc hãng.
	Share contracts.DezonShareReader
}

// Service: nghiệp vụ bảng màu sơn.
type Service struct {
	repo  Repository
	share contracts.DezonShareReader
}

// New tạo service.
func New(d Deps) *Service {
	repo := d.Repo
	if repo == nil {
		repo = newPgRepo(d.DB)
	}
	return &Service{repo: repo, share: d.Share}
}

// scope: phải đăng nhập và đang ở 1 công ty (super phải chọn "Xem như công ty"; không thì database trả màu của mọi công ty).
func scope(ctx context.Context, a *actor.Actor) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !jsval.Truthy(tenant.TenantID(ctx)) {
		if a.IsSuper() {
			return apperr.BadRequest("Chọn công ty (Xem như công ty) để dùng bảng màu sơn")
		}
		return apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
	}
	return nil
}

// List: màu của 1 hãng (brand rỗng = mọi hãng) của công ty đang đăng nhập, xếp theo mã màu, kèm danh sách hãng đã có.
// Công ty bật "Dùng danh sách sản phẩm của Dezon" thấy thêm bảng màu của công ty chính (chỉ xem); hãng nào công ty tự nạp
// thì dùng bản riêng. Khoá "shared" (cuối) = các hãng đang lấy từ bảng màu chung. Tài khoản của công ty nhà
// cung cấp, hoặc công ty bị ẩn hết mọi hãng, không thấy hãng mức "Ẩn" ngoài phần được chỉ định của mình (hangAn).
func (s *Service) List(ctx context.Context, a *actor.Actor, brand string) (any, error) {
	if err := scope(ctx, a); err != nil {
		return nil, err
	}
	brand = jsval.Trim(brand)
	own, err := s.repo.Brands(ctx)
	if err != nil {
		return nil, err
	}
	dz, err := s.repo.SharedID(ctx)
	if err != nil {
		return nil, err
	}
	co := map[string]bool{}
	for _, b := range own {
		co[b] = true
	}
	shared := []string{}
	if dz != nil {
		sb, err := s.repo.BrandsOf(ctx, dz)
		if err != nil {
			return nil, err
		}
		an, err := s.hangAn(ctx)
		if err != nil {
			return nil, err
		}
		for _, b := range sb {
			if !co[b] && !an(b) {
				shared = append(shared, b)
			}
		}
	}
	var rows []*omap.Map
	if brand == "" || co[brand] || !slices.Contains(shared, brand) {
		if rows, err = s.repo.List(ctx, brand); err != nil {
			return nil, err
		}
	}
	if len(shared) > 0 && (brand == "" || slices.Contains(shared, brand)) {
		sr, err := s.repo.ListOf(ctx, dz, brand)
		if err != nil {
			return nil, err
		}
		for _, r := range sr {
			if slices.Contains(shared, jsval.Str(r.Val("thuong_hieu"))) {
				rows = append(rows, r)
			}
		}
		if brand == "" {
			slices.SortStableFunc(rows, func(x, y *omap.Map) int {
				return strings.Compare(jsval.Str(x.Val("thuong_hieu")), jsval.Str(y.Val("thuong_hieu")))
			})
		}
	}
	colors := make([]any, 0, len(rows))
	for _, r := range rows {
		colors = append(colors, colorOut(r))
	}
	all := append(append([]string{}, own...), shared...)
	slices.Sort(all)
	bs := make([]any, 0, len(all))
	for _, b := range all {
		bs = append(bs, b)
	}
	sh := make([]any, 0, len(shared))
	for _, b := range shared {
		sh = append(sh, b)
	}
	return omap.Of("colors", colors, "brands", bs, "shared", sh), nil
}

// hangAn: hãng nào của bảng màu chung phải ẩn với người gọi. Chỉ áp cho mọi tài khoản của công ty nhà cung cấp (Ncc, kể cả
// người chưa được chỉ định) hoặc khi chia sẻ ẩn hết mọi hãng (anHet): hãng mức "Ẩn" ở mọi nơi hiện sản phẩm và không thuộc phần được
// chỉ định cho người gọi. Còn lại: không ẩn hãng nào.
func (s *Service) hangAn(ctx context.Context) (func(brand string) bool, error) {
	khong := func(string) bool { return false }
	if s.share == nil {
		return khong, nil
	}
	sh, err := s.share.ShareOf(ctx)
	if err != nil {
		return nil, err
	}
	if sh == nil || (!sh.Ncc && !anHet(sh)) {
		return khong, nil
	}
	return func(b string) bool { return sh.ProductLevel(b) == "hidden" && !sh.OwnBrand(b) }, nil
}

// anHet: chia sẻ ẩn mọi thương hiệu: mức chung Ẩn, không thương hiệu nào có mức cao hơn, mọi nơi đặt riêng cũng vậy.
func anHet(sh *contracts.DezonShare) bool {
	an := func(def string, levels map[string]string) bool {
		if def != "hidden" {
			return false
		}
		for _, lv := range levels {
			if lv != "hidden" {
				return false
			}
		}
		return true
	}
	if !an(sh.BrandDefault, sh.BrandLevels) {
		return false
	}
	for _, p := range sh.BrandNoi {
		if !an(p.Default, p.Levels) {
			return false
		}
	}
	return true
}

// colorOut: dòng database -> màu trả client. Chữ thiếu = "", số thiếu = null.
func colorOut(r *omap.Map) *omap.Map {
	num := func(k string) any {
		if v := r.Val(k); !jsval.IsNullish(v) {
			return jsval.ToNumber(v)
		}
		return nil
	}
	return omap.Of("code", jsval.Str(r.Val("ma_mau")), "effect", jsval.Str(r.Val("hieu_ung")), "name", jsval.Str(r.Val("ten_mau")),
		"hex", jsval.Str(r.Val("hex")), "r", num("r"), "g", num("g"), "b", num("b"),
		"c", num("c"), "m", num("m"), "y", num("y"), "k", num("k"), "status", jsval.Str(r.Val("tinh_trang")))
}

// Import: thay TOÀN BỘ màu của 1 hãng trong công ty bằng danh sách gửi lên (một transaction).
// Dòng trùng hẳn (cùng mã + hiệu ứng + tên không phân biệt hoa / thường + HEX) chỉ giữ dòng đầu, đếm vào duplicates.
func (s *Service) Import(ctx context.Context, a *actor.Actor, body *omap.Map) (any, error) {
	if err := scope(ctx, a); err != nil {
		return nil, err
	}
	if !a.IsAdmin() {
		return nil, apperr.Forbidden("Chỉ quản trị được nhập bảng màu sơn")
	}
	brand, rows, dup, err := parseImport(body)
	if err != nil {
		return nil, err
	}
	n, err := s.repo.Replace(ctx, brand, rows)
	if err != nil {
		return nil, err
	}
	return omap.Of("brand", brand, "count", float64(n), "duplicates", float64(dup)), nil
}

func lineErr(i int, msg string) error {
	return apperr.BadRequest("Dòng " + jsval.NumberToString(float64(i+1)) + ": " + msg)
}

// text: chuỗi tuỳ chọn (số cũng nhận, vd mã màu 72180), cắt khoảng trắng; rỗng -> nil.
func text(v any) (any, bool) {
	if jsval.IsNullish(v) {
		return nil, true
	}
	if !jsval.IsString(v) && !jsval.IsNumber(v) {
		return nil, false
	}
	s := jsval.Trim(jsval.ToString(v))
	if s == "" {
		return nil, true
	}
	return s, true
}

// number: số tuỳ chọn trong [lo, hi]; nil / "" -> nil. whole = phải là số nguyên.
func number(v any, lo, hi float64, whole bool) (any, bool) {
	if jsval.IsNullish(v) || v == "" {
		return nil, true
	}
	if !jsval.IsNumber(v) && !jsval.IsString(v) {
		return nil, false
	}
	f := jsval.ToNumber(v)
	if math.IsNaN(f) || f < lo || f > hi || (whole && f != math.Trunc(f)) {
		return nil, false
	}
	return f, true
}

func parseImport(body *omap.Map) (string, []*omap.Map, int, error) {
	if body == nil {
		body = omap.New()
	}
	b, ok := text(body.Val("brand"))
	if !ok || b == nil {
		return "", nil, 0, apperr.BadRequest("Thiếu thương hiệu (brand)")
	}
	brand := b.(string)
	if jsval.Len16(brand) > maxBrand {
		return "", nil, 0, apperr.BadRequest("Tên thương hiệu quá dài (tối đa 100 ký tự)")
	}
	list, isArr := body.Val("colors").([]any)
	if !isArr || len(list) == 0 {
		return "", nil, 0, apperr.BadRequest("Danh sách màu (colors) trống")
	}
	if len(list) > maxRows {
		return "", nil, 0, apperr.BadRequest("Tối đa 20000 màu mỗi lần nhập")
	}
	out := make([]*omap.Map, 0, len(list))
	seen := map[string]bool{}
	dup := 0
	for i, x := range list {
		m, isMap := x.(*omap.Map)
		if !isMap || m == nil {
			return "", nil, 0, lineErr(i, "không phải một màu")
		}
		code, ok := text(m.Val("code"))
		if !ok || code == nil {
			return "", nil, 0, lineErr(i, "thiếu mã màu")
		}
		if jsval.Len16(code.(string)) > maxCode {
			return "", nil, 0, lineErr(i, "mã màu quá dài (tối đa 100 ký tự)")
		}
		row := omap.Of("thuong_hieu", brand, "ma_mau", code)
		for _, f := range [][2]string{{"effect", "hieu_ung"}, {"name", "ten_mau"}, {"originalName", "ten_goc"}, {"status", "tinh_trang"}} {
			v, ok := text(m.Val(f[0]))
			if !ok || (v != nil && jsval.Len16(v.(string)) > maxText) {
				return "", nil, 0, lineErr(i, f[0]+" phải là chữ, tối đa 300 ký tự")
			}
			row.Set(f[1], v)
		}
		hex, err := rgbHex(i, m, row)
		if err != nil {
			return "", nil, 0, err
		}
		for _, k := range []string{"c", "m", "y", "k"} {
			v, ok := number(m.Val(k), 0, 1, false)
			if !ok {
				return "", nil, 0, lineErr(i, "C, M, Y, K phải là số từ 0 đến 1")
			}
			row.Set(k, v)
		}
		key := code.(string) + "\x00" + jsval.Str(row.Val("hieu_ung")) + "\x00" + strings.ToLower(jsval.Str(row.Val("ten_mau"))) + "\x00" + hex
		if seen[key] {
			dup++
			continue
		}
		seen[key] = true
		out = append(out, row)
	}
	return brand, out, dup, nil
}

// rgbHex: kiểm và ghi r, g, b, hex vào row. HEX bỏ "#", viết hoa; chỉ có HEX -> tự tính R, G, B; chỉ có R, G, B -> tự tính HEX;
// có cả hai thì phải khớp. Không có gì = mã thiếu RGB (để trống cả 4). Trả HEX ("" nếu không có).
func rgbHex(i int, m, row *omap.Map) (string, error) {
	var hex string
	if v := m.Val("hex"); !jsval.IsNullish(v) {
		s, isStr := v.(string)
		if !isStr {
			return "", lineErr(i, "mã HEX phải gồm 6 ký tự 0-9, A-F")
		}
		hex = strings.ToUpper(strings.TrimPrefix(jsval.Trim(s), "#"))
		if hex != "" && !reHex.MatchString(hex) {
			return "", lineErr(i, "mã HEX phải gồm 6 ký tự 0-9, A-F")
		}
	}
	rgb := [3]any{}
	given := 0
	for j, k := range []string{"r", "g", "b"} {
		v, ok := number(m.Val(k), 0, 255, true)
		if !ok {
			return "", lineErr(i, "R, G, B phải là số nguyên từ 0 đến 255")
		}
		if v != nil {
			given++
		}
		rgb[j] = v
	}
	if given != 0 && given != 3 {
		return "", lineErr(i, "phải có đủ cả R, G, B")
	}
	switch {
	case hex == "" && given == 0:
		row.Set("r", nil).Set("g", nil).Set("b", nil).Set("hex", nil)
		return "", nil
	case hex == "":
		hex = toHex(rgb[0].(float64), rgb[1].(float64), rgb[2].(float64))
	case given == 0:
		for j := range rgb {
			rgb[j] = float64(hexByte(hex[j*2 : j*2+2]))
		}
	case toHex(rgb[0].(float64), rgb[1].(float64), rgb[2].(float64)) != hex:
		return "", lineErr(i, "R, G, B không khớp mã HEX "+hex)
	}
	row.Set("r", rgb[0]).Set("g", rgb[1]).Set("b", rgb[2]).Set("hex", hex)
	return hex, nil
}

const hexDigits = "0123456789ABCDEF"

func toHex(r, g, b float64) string {
	var sb strings.Builder
	for _, f := range []float64{r, g, b} {
		n := int(f)
		sb.WriteByte(hexDigits[n>>4])
		sb.WriteByte(hexDigits[n&15])
	}
	return sb.String()
}

func hexByte(s string) int {
	return strings.IndexByte(hexDigits, s[0])<<4 | strings.IndexByte(hexDigits, s[1])
}
