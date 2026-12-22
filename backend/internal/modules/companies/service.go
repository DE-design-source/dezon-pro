// Package companies: CÔNG TY (multi-tenant) - bản chuyển 1:1 của server/auth.js dòng 41-42 và 92-211.
package companies

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Deps: do internal/server/routes.go truyền vào. Ba interface đầu do module users cài; Admins do module notifications cài,
// chỉ dùng cho nhắc gia hạn trong ứng dụng (M17.3, expiry.go) - thiếu thì không có admin nào để gửi.
type Deps struct {
	DB            *database.DB
	Cfg           *config.Config
	UserCreator   contracts.UserCreator
	UserFormatter contracts.UserFormatter
	Auditor       contracts.Auditor
	Admins        contracts.AdminLister
	// Ceiling (module access): đặt trần quyền theo gói hạng mục khi đăng ký tự phục vụ; nil -> không đặt.
	Ceiling contracts.CompanyCeilingSetter
	// NewCompany (module settings): gói công ty mới theo hạng mục; nil -> đăng ký dùng gói cũ (đủ tính năng, 10 tài khoản).
	// settings dựng sau companies nên thường nối bằng SetNewCompanyDefaulter.
	NewCompany contracts.NewCompanyDefaulter
	// DezonShare (module access): đặt chia sẻ dữ liệu Dezon theo gói hạng mục khi đăng ký tự phục vụ; nil -> không đặt.
	DezonShare contracts.DezonShareSetter
	// SupplierAssigner (module access): nhà cung cấp trong kho Dezon chỉ định cho từng tài khoản của công ty nhà cung cấp (service_supplier.go).
	SupplierAssigner contracts.SupplierAssigner
}

// Service: nghiệp vụ công ty.
type Service struct {
	repo    Repository
	db      *database.DB // D-13: transaction cho thao tác nhiều bước; nil (repo giả trong test unit) -> chạy thẳng
	cfg     *config.Config
	creator contracts.UserCreator
	fmtUser contracts.UserFormatter
	auditor contracts.Auditor
	now     func() time.Time

	// nhắc gia hạn (M17.3)
	admins contracts.AdminLister
	nhacMu sync.Mutex

	// cascade (chỉ bản Go): đổi tên đăng nhập ở mọi bảng lưu username khi đổi mã công ty; nil (test cũ) -> bỏ qua.
	cascade contracts.UsernameCascader

	// gói công ty mới theo hạng mục + trần quyền khi đăng ký tự phục vụ (service_register.go); nil -> hành vi cũ.
	newCompany contracts.NewCompanyDefaulter
	ceiling    contracts.CompanyCeilingSetter
	dezonShare contracts.DezonShareSetter
	assigner   contracts.SupplierAssigner
	// catalog (materials): bỏ danh mục đệm khi đổi dung_sp_dezon; nil -> không làm gì (danh mục tự làm mới sau 5 phút)
	catalog contracts.CatalogCacheClearer

	// _shareCol (A:93): nil = chưa dò; dò 1 lần rồi giữ suốt đời tiến trình, kể cả khi lần dò lỗi.
	shareMu  sync.Mutex
	shareCol *bool
}

var _ contracts.CompanyReader = (*Service)(nil)

// New tạo service.
func New(d Deps) *Service {
	return &Service{repo: newPgRepo(d.DB), db: d.DB, cfg: d.Cfg, creator: d.UserCreator, fmtUser: d.UserFormatter,
		auditor: d.Auditor, now: time.Now, admins: d.Admins, newCompany: d.NewCompany, ceiling: d.Ceiling,
		dezonShare: d.DezonShare, assigner: d.SupplierAssigner}
}

// SetNewCompanyDefaulter: nối trong MODULE WIRING (module settings dựng sau companies) - gói theo hạng mục cho đăng ký tự phục vụ.
func (s *Service) SetNewCompanyDefaulter(d contracts.NewCompanyDefaulter) { s.newCompany = d }

// SetUsernameCascader (chỉ bản Go): nối trong MODULE WIRING (module users cài) - đổi mã công ty thì đổi theo tên đăng nhập
// ở dữ liệu các module (người tạo sản phẩm, dự án, phiếu IT...), cùng transaction với việc đổi tên tài khoản.
func (s *Service) SetUsernameCascader(c contracts.UsernameCascader) { s.cascade = c }

// SetCatalogCacheClearer: nối trong MODULE WIRING (module materials dựng sau companies).
func (s *Service) SetCatalogCacheClearer(c contracts.CatalogCacheClearer) { s.catalog = c }

// tx: chạy fn trong 1 transaction (D-13). Repo giả trong test unit không có DB -> chạy thẳng.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.db == nil {
		return fn(ctx)
	}
	return s.db.Tx(ctx, fn)
}

func roleOf(a *actor.Actor) string {
	if a == nil {
		return ""
	}
	return a.R
}

// needActor: actor.r khi actor là null -> TypeError như V8 (cổng rpc luôn truyền actor nên không tới được từ ngoài).
func needActor(a *actor.Actor) error {
	if a == nil {
		return apperr.New("Cannot read properties of null (reading 'r')")
	}
	return nil
}

func (s *Service) audit(ctx context.Context, a *actor.Actor, action, detail string) {
	s.auditCT(ctx, a, action, detail, nil)
}

// auditCT (chỉ bản Go, 2026-12-10): ghi nhật ký vào công ty đích ct thay vì công ty đang làm việc của super, để admin
// công ty của super không đọc được nhật ký về công ty khác. ct falsy -> như audit.
func (s *Service) auditCT(ctx context.Context, a *actor.Actor, action, detail string, ct any) {
	if s.auditor != nil {
		s.auditor.Audit(ctx, a, action, detail, ct)
	}
}

// todayVN: hôm nay theo giờ Việt Nam "YYYY-MM-DD" (A:41).
func (s *Service) todayVN() string {
	return jsval.ToISOString(s.now().Add(7 * time.Hour))[:10]
}

// less16: a < b của JS (so theo đơn vị UTF-16).
func less16(a, b string) bool {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

// HetHan: gói của công ty đã hết hạn chưa (A:42) - so CHUỖI ngày.
func (s *Service) HetHan(ct *omap.Map) bool {
	if ct == nil {
		return false
	}
	hd := ct.Val("hanDung")
	if !jsval.Truthy(hd) {
		return false
	}
	return less16(jsval.Slice(jsval.ToString(hd), 0, 10), s.todayVN())
}

// hasShareCol: cột dung_sp_dezon có tồn tại chưa (A:94-99).
func (s *Service) hasShareCol(ctx context.Context) bool {
	s.shareMu.Lock()
	if s.shareCol != nil {
		v := *s.shareCol
		s.shareMu.Unlock()
		return v
	}
	s.shareMu.Unlock()
	ok := s.repo.ProbeShareCol(ctx) == nil // mọi lỗi -> false (Node cũng nuốt)
	s.shareMu.Lock()
	s.shareCol = &ok
	s.shareMu.Unlock()
	return ok
}

// splitTrim: String(v || "").split(",") -> trim -> bỏ phần tử rỗng.
func splitTrim(v any) []any {
	out := []any{}
	for _, x := range strings.Split(jsval.StrOr(v, ""), ",") {
		if x = jsval.Trim(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func notFalse(v any) bool {
	b, ok := v.(bool)
	return !ok || b
}

// ctOut: dòng cong_ty -> object cho client (A:100-106).
func ctOut(r *omap.Map) *omap.Map {
	return omap.Of(
		"id", r.Val("id"), "ten", jsval.Or(r.Val("ten"), ""), "ma", jsval.Or(r.Val("ma"), ""),
		"logoUrl", jsval.Or(r.Val("logo_url"), ""), "mauChinh", jsval.Or(r.Val("mau_chinh"), ""),
		"tinhNang", splitTrim(r.Val("tinh_nang")),
		"gioiHanUser", jsval.Num0(r.Val("gioi_han_user")), "active", notFalse(r.Val("active")),
		"hanDung", jsval.Or(r.Val("han_dung"), ""), "ghiChu", jsval.Or(r.Val("ghi_chu"), ""),
		"ngayTao", jsval.Or(r.Val("ngay_tao"), ""),
		"email", jsval.Or(r.Val("email"), ""), "sdt", jsval.Or(r.Val("sdt"), ""),
		"dungSpDezon", r.Val("dung_sp_dezon") == true)
}

// GetCongTy: công ty theo id (noScope) hoặc nil (A:107-111).
func (s *Service) GetCongTy(ctx context.Context, id any) (*omap.Map, error) {
	if !jsval.Truthy(id) {
		return nil, nil
	}
	rows, err := s.repo.CongTyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return ctOut(rows[0]), nil
}

// ListCongTy: mọi công ty kèm số tài khoản - chỉ super (A:113-122).
func (s *Service) ListCongTy(ctx context.Context, a *actor.Actor) ([]any, error) {
	return s.listCongTy(ctx, a, false)
}

// listCongTy: dk = thêm khoá đăng ký (ctOutDk, chỉ bản Go) sau soUser.
func (s *Service) listCongTy(ctx context.Context, a *actor.Actor, dk bool) ([]any, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	if roleOf(a) != "super" {
		return nil, apperr.New(msgListSuper)
	}
	rows, err := s.repo.ListCongTy(ctx)
	if err != nil {
		return nil, err
	}
	users, err := s.repo.UserRefs(ctx)
	if err != nil {
		return nil, err
	}
	var tenPT map[string]string
	if dk {
		if tenPT, err = s.tenNguoiPT(ctx, rows); err != nil {
			return nil, err
		}
	}
	out := make([]any, len(rows))
	for i, r := range rows {
		o := ctOut(r)
		id := jsval.ToString(r.Val("id"))
		n := 0
		for _, u := range users {
			// chỉ bản Go (2026-12-10): tài khoản super thuộc một công ty nhưng không tính vào số người dùng của công ty đó
			if jsval.ToString(u.Val("cong_ty_id")) == id && u.Val("role") != "super" {
				n++
			}
		}
		o.Set("soUser", float64(n))
		if dk {
			o = omap.Assign(o, ctOutDk(r, tenPTOf(tenPT, r)))
		}
		out[i] = o
	}
	return out, nil
}

var (
	reNonSlug   = regexp.MustCompile(`[^a-z0-9]+`)
	reDashEdges = regexp.MustCompile(`^-+|-+$`)
	lowerMu     sync.Mutex
	lowerCaser  = cases.Lower(language.Und)
)

// jsLower: s.toLowerCase() - ánh xạ đầy đủ của Unicode, không theo ngôn ngữ (strings.ToLower chỉ ánh xạ 1-1).
func jsLower(s string) string {
	lowerMu.Lock() // cases.Caser giữ trạng thái, không dùng song song được
	defer lowerMu.Unlock()
	return lowerCaser.String(lowerU16.Replace(s))
}

// lowerU16: 27 chữ hoa có từ Unicode 16 (Node 22 đã biết) mà bảng của golang.org/x/text chưa có - đổi trước khi qua cases.Lower.
var lowerU16 = func() *strings.Replacer {
	p := []string{"\u1C89", "\u1C8A", "\uA7CB", "\u0264", "\uA7CC", "\uA7CD", "\uA7DA", "\uA7DB", "\uA7DC", "\u019B"}
	for r := rune(0x10D50); r <= 0x10D65; r++ { // Garay
		p = append(p, string(r), string(r+0x20))
	}
	return strings.NewReplacer(p...)
}()

// adminUserOf: String(data.adminUser || "").trim().toLowerCase() (A:141).
func adminUserOf(v any) string { return jsLower(jsval.Trim(jsval.StrOr(v, ""))) }

// slugMa: mã công ty từ chuỗi (A:128-129).
func slugMa(s string) string {
	s = norm.NFD.String(jsLower(s))
	var sb strings.Builder
	for _, r := range s {
		if r >= 0x0300 && r <= 0x036f {
			continue
		}
		sb.WriteRune(r)
	}
	s = strings.ReplaceAll(sb.String(), "đ", "d")
	s = reNonSlug.ReplaceAllString(s, "-")
	s = reDashEdges.ReplaceAllString(s, "")
	return jsval.Slice(s, 0, 32)
}

// checkMaDanhRieng (chỉ bản Go, 2026-12-10): mã công ty là tiền tố đường dẫn (/<mã>/qs) nên không được trùng route của app /
// đường dẫn máy chủ (maDanhRieng) -> 400. Mã "mau-nhap" hoặc bắt đầu bằng "mau-nhap-" cũng chặn: Caddy chuyển /mau-nhap-* sang máy chủ
// (file mẫu nhập /mau-nhap-<ngành>.xlsx).
func checkMaDanhRieng(ma string) error {
	if maDanhRieng[ma] || ma == "mau-nhap" || strings.HasPrefix(ma, "mau-nhap-") {
		return apperr.BadRequest(msgMaDanhRiengA + ma + msgMaDanhRiengB)
	}
	return nil
}

// tenCoDuoi (chỉ bản Go, 2026-12-10): tài khoản không phải super có tên đăng nhập dạng <tên>.<mã công ty>; tên chưa có đuôi
// ".<mã>" thì nối thêm (cùng quy tắc module users áp khi tạo / đổi tên). Mã rỗng (dữ liệu cũ): giữ nguyên.
func tenCoDuoi(ten, ma string) string {
	if ma == "" || strings.HasSuffix(ten, "."+ma) {
		return ten
	}
	return ten + "." + ma
}

// tinhNangStr: Array.isArray(v) ? v.join(",") : String(v) - nơi gọi tự lo giá trị falsy.
func tinhNangStr(v any) string {
	return jsval.ToString(v) // String(mảng) = join(",") với null / undefined thành rỗng
}

// CreateCongTy: tạo công ty (+ tài khoản chủ công ty nếu có adminUser / adminPass) - chỉ super (A:123-155).
func (s *Service) CreateCongTy(ctx context.Context, a *actor.Actor, data any) (*omap.Map, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	if roleOf(a) != "super" {
		return nil, apperr.New(msgCreateSuper)
	}
	get := func(k string) any {
		if !jsval.Truthy(data) { // data = data || {}
			return jsval.Undefined
		}
		return jsval.Get(data, k)
	}
	ten := jsval.Trim(jsval.StrOr(get("ten"), ""))
	if ten == "" {
		return nil, apperr.New(msgNoTen)
	}
	// M17.2: chỉ kiểm dạng. Node không lưu mauChinh khi tạo (golden s04 trả ""), nên giao diện lưu màu bằng updateCongTy.
	if err := checkMauChinh(get("mauChinh")); err != nil {
		return nil, err
	}
	ma := slugMa(jsval.ToString(jsval.Or(get("ma"), ten)))
	// chỉ bản Go: mã tự sinh từ tên trùng mã dành riêng cũng báo (không tự đổi), để super chọn mã khác
	if err := checkMaDanhRieng(ma); err != nil {
		return nil, err
	}
	dup, err := s.repo.CongTyByMa(ctx, ma)
	if err != nil {
		return nil, err
	}
	if len(dup) > 0 {
		return nil, apperr.New(`Mã công ty "` + ma + `" đã tồn tại`)
	}
	var tinhNang string
	if tn := get("tinhNang"); jsval.IsArray(tn) {
		tinhNang = tinhNangStr(tn)
	} else {
		tinhNang = jsval.StrOr(tn, "")
	}
	row := omap.Of("ten", ten, "ma", ma, "logo_url", jsval.StrOr(get("logoUrl"), ""),
		"email", jsval.StrOr(get("email"), ""), "sdt", jsval.StrOr(get("sdt"), ""),
		"tinh_nang", tinhNang,
		"gioi_han_user", jsval.NumOr(get("gioiHanUser"), 10), "active", !jsval.StrictEquals(get("active"), false),
		"han_dung", jsval.Or(get("hanDung"), nil), "ghi_chu", jsval.StrOr(get("ghiChu"), ""))
	if get("dungSpDezon") == true {
		if !s.hasShareCol(ctx) {
			return nil, apperr.New(msgNoShareCol)
		}
		row.Set("dung_sp_dezon", true)
	}
	// chỉ bản Go (migration 0092): phân loại, khách hàng, người phụ trách (mặc định = người tạo)
	if err := s.dkCreateFields(ctx, a, get, row); err != nil {
		return nil, err
	}
	adminUser := adminUserOf(get("adminUser"))
	coChu := adminUser != "" && jsval.Truthy(get("adminPass"))
	if coChu { // kiểm tra trước để không tạo công ty mồ côi
		// chỉ bản Go (2026-12-10): tên cuối có đuôi ".<mã>"; kiểm trùng và gửi module users đúng tên cuối (users thấy đã có đuôi nên không nối lần hai)
		adminUser = tenCoDuoi(adminUser, ma)
		du, err := s.repo.UserIDsByName(ctx, adminUser)
		if err != nil {
			return nil, err
		}
		if len(du) > 0 {
			return nil, apperr.New(`Tên đăng nhập "` + adminUser + `" đã có người dùng — chọn tên khác`)
		}
	}
	// D-13: chèn công ty + tạo tài khoản chủ trong 1 transaction. AdminCreateUser (module users) dùng CÙNG *DB nên tự
	// vào transaction; audit create_user nó ghi bên trong cũng rollback theo. Khác Node (A:146-152) CHỈ khi lỗi (kể cả request bị huỷ): Node để
	// lại công ty mồ côi khi tạo tài khoản chủ lỗi, bản Go nay không còn công ty đó. Audit create_company ghi SAU commit.
	var ct *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.InsertCongTy(ctx, row)
		if err != nil {
			return err
		}
		if len(res) == 0 {
			return apperr.New("Cannot read properties of undefined (reading 'id')")
		}
		ct = ctOut(res[0])
		if coChu {
			if _, err := s.creator.AdminCreateUser(ctx, a, omap.Of(
				"username", adminUser, "password", get("adminPass"), "role", "admin", "congTyId", ct.Val("id"),
				"hoTen", jsval.Or(get("adminHoTen"), "Quản trị "+ten),
				"email", jsval.Or(get("adminEmail"), get("email"), ""))); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.auditCT(ctx, a, "create_company", "Tạo công ty "+ten, ct.Val("id"))
	return ct, nil
}

// ListCongTyUsers: tài khoản của 1 công ty - chỉ super (A:157-162).
func (s *Service) ListCongTyUsers(ctx context.Context, a *actor.Actor, congTyID any) ([]any, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	if roleOf(a) != "super" {
		return nil, apperr.New(msgSuperOnly)
	}
	rows, err := s.repo.UsersOfCongTy(ctx, congTyID)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = s.fmtUser.UserOut(r)
	}
	return out, nil
}

// CreateCongTyUser: super tạo tài khoản cho 1 công ty bất kỳ (A:164-168).
func (s *Service) CreateCongTyUser(ctx context.Context, a *actor.Actor, congTyID, data any) (*omap.Map, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	if roleOf(a) != "super" {
		return nil, apperr.New(msgSuperOnly)
	}
	// Object.assign({}, data || {}, {congTyId}): chuỗi / mảng góp khoá chỉ số, số / boolean không góp gì.
	d := omap.New()
	if m := jsval.AsMap(data); m != nil {
		d = m.Clone()
	} else if str, ok := data.(string); ok {
		for i, n := 0, len(utf16.Encode([]rune(str))); i < n; i++ {
			d.Set(strconv.Itoa(i), jsval.Slice(str, i, i+1))
		}
	} else if jsval.IsArray(data) {
		for i, v := range jsval.AsArray(data) {
			d.Set(strconv.Itoa(i), v)
		}
	}
	// Chỉ bản Go: mọi tài khoản phải thuộc một công ty, không để rơi về công ty khác (migration 0086).
	if !jsval.Truthy(congTyID) || strings.TrimSpace(jsval.ToString(congTyID)) == "" {
		return nil, apperr.New(msgCtRequired)
	}
	d.Set("congTyId", congTyID)
	return s.creator.AdminCreateUser(ctx, a, d)
}

// reMauChinh: #RGB hoặc #RRGGBB (M17.2) - dữ liệu cũ có dạng 3 chữ số ("#fff", "#123").
var reMauChinh = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// checkMauChinh (M17.2, chỉ bản Go): null / undefined / "" cho qua; còn lại String(v) phải là #RGB hoặc #RRGGBB.
// Không đổi chữ: giá trị hợp lệ lưu nguyên văn như Node.
func checkMauChinh(v any) error {
	if jsval.IsNullish(v) {
		return nil
	}
	if s := jsval.ToString(v); s != "" && !reMauChinh.MatchString(s) {
		return apperr.New(msgMauChinh)
	}
	return nil
}

// UpdateCongTy: super sửa mọi công ty; chủ công ty chỉ sửa công ty mình và vài trường (A:169-198).
func (s *Service) UpdateCongTy(ctx context.Context, a *actor.Actor, id, data any) (*omap.Map, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	isSuper := roleOf(a) == "super"
	if !isSuper {
		if roleOf(a) != "admin" {
			return nil, apperr.New(msgNoPerm)
		}
		if jsval.StrOr(a.CT, "") != jsval.ToString(id) {
			return nil, apperr.New(msgOwnOnly)
		}
	}
	get := func(k string) any {
		if !jsval.Truthy(data) {
			return jsval.Undefined
		}
		return jsval.Get(data, k)
	}
	has := func(k string) bool { return !jsval.IsNullish(get(k)) } // data.k != null
	patch := omap.New()
	if has("ten") {
		patch.Set("ten", jsval.ToString(get("ten")))
	}
	// Chỉ bản Go (2026-12-10): super đổi được mã công ty, kể cả công ty chính (nhận ra bằng cờ la_cong_ty_chinh, không theo mã).
	// Người khác gửi "ma" thì bỏ qua như trước.
	var maCu, maMoi string
	if isSuper && has("ma") {
		ma := slugMa(jsval.ToString(get("ma"))) // cùng cách làm mã như lúc tạo (tối đa 32 ký tự)
		rows, err := s.repo.CongTyByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, apperr.E(404, msgNotFound)
		}
		maCu = jsval.ToString(jsval.Or(rows[0].Val("ma"), ""))
		if ma != maCu {
			if ma == "" {
				return nil, apperr.BadRequest("Mã công ty không được để trống.")
			}
			if err := checkMaDanhRieng(ma); err != nil {
				return nil, err
			}
			dup, err := s.repo.CongTyByMa(ctx, ma)
			if err != nil {
				return nil, err
			}
			for _, r := range dup {
				if jsval.ToString(r.Val("id")) != jsval.ToString(id) {
					return nil, apperr.E(409, `Mã công ty "`+ma+`" đã tồn tại`) // cùng câu với lúc tạo
				}
			}
			patch.Set("ma", ma)
			maMoi = ma
		}
	}
	if has("logoUrl") {
		patch.Set("logo_url", jsval.ToString(get("logoUrl")))
	}
	if has("mauChinh") {
		if err := checkMauChinh(get("mauChinh")); err != nil {
			return nil, err
		}
		patch.Set("mau_chinh", jsval.ToString(get("mauChinh")))
	}
	if has("email") {
		patch.Set("email", jsval.ToString(get("email")))
	}
	if has("sdt") {
		patch.Set("sdt", jsval.ToString(get("sdt")))
	}
	if isSuper { // chỉ super được đổi gói dịch vụ
		if has("tinhNang") {
			patch.Set("tinh_nang", tinhNangStr(get("tinhNang")))
		}
		if has("gioiHanUser") {
			patch.Set("gioi_han_user", jsval.Num0(get("gioiHanUser")))
		}
		if has("active") {
			patch.Set("active", jsval.Truthy(get("active")))
		}
		if has("dungSpDezon") {
			if !s.hasShareCol(ctx) {
				if jsval.Truthy(get("dungSpDezon")) {
					return nil, apperr.New(msgNoShareCol)
				}
			} else {
				patch.Set("dung_sp_dezon", jsval.Truthy(get("dungSpDezon")))
			}
		}
		if has("hanDung") {
			patch.Set("han_dung", jsval.Or(get("hanDung"), nil))
		}
		if has("ghiChu") {
			patch.Set("ghi_chu", jsval.ToString(get("ghiChu")))
		}
	}
	// chỉ bản Go (migration 0092): phân loại, khách hàng, người phụ trách - chỉ super
	if err := s.dkUpdateFields(ctx, isSuper, get, has, patch); err != nil {
		return nil, err
	}
	if patch.Len() == 0 {
		return s.GetCongTy(ctx, id)
	}
	// M17.3 (chỉ bản Go): đọc mốc nhắc gia hạn trước khi đổi hạn dùng; lỗi đọc thì bỏ qua (không đổi hành vi của Node)
	var truoc *omap.Map
	if patch.Has("han_dung") {
		if rows, err := s.repo.CongTyByID(ctx, id); err == nil && len(rows) > 0 {
			truoc = rows[0]
		}
	}
	var res []*omap.Map
	var doiIDs []any // tài khoản đã đổi đuôi tên đăng nhập theo mã mới
	ghi := func(ctx context.Context) error {
		var err error
		if res, err = s.repo.UpdateCongTy(ctx, id, patch); err != nil {
			if maMoi != "" && database.CodeOf(err) == "23505" { // hai người cùng đổi sang một mã: uq_companies_code chặn, báo như kiểm trùng
				return apperr.E(409, `Mã công ty "`+maMoi+`" đã tồn tại`)
			}
			return err
		}
		if maMoi != "" {
			ctID := id // id đúng kiểu của database (client có thể gửi chuỗi)
			if len(res) > 0 && !jsval.IsNullish(res[0].Val("id")) {
				ctID = res[0].Val("id")
			}
			doiIDs, err = s.doiDuoiTen(ctx, ctID, maCu, maMoi)
		}
		return err
	}
	var err error
	if maMoi != "" { // chỉ bản Go: đổi mã + đổi tên tài khoản trong CÙNG một transaction; audit ghi sau commit
		err = s.tx(ctx, ghi)
	} else {
		err = ghi(ctx)
	}
	if err != nil {
		return nil, err
	}
	if s.cascade != nil { // sau commit: bỏ đệm phiên để tên mới có hiệu lực ngay
		for _, uid := range doiIDs {
			s.cascade.ForgetUserSession(uid)
		}
	}
	if s.catalog != nil && patch.Has("dung_sp_dezon") { // sau commit: công ty thấy / thôi thấy kho chung ngay
		s.catalog.ClearCatalogCache()
	}
	doiTen := len(doiIDs)
	if len(res) > 0 {
		s.xoaMocNeuDoiHan(ctx, id, truoc, res[0])
	}
	var auditCt any // chỉ bản Go: super ghi nhật ký vào công ty đích; admin sửa công ty của mình như cũ
	if isSuper {
		auditCt = id
		if len(res) > 0 {
			auditCt = res[0].Val("id")
		}
	}
	detail := "Cập nhật công ty " + jsval.ToString(jsval.Or(patch.Val("ten"), id))
	if maMoi != "" {
		detail += " (đổi mã " + maCu + " -> " + maMoi
		if doiTen > 0 {
			detail += ", đổi tên " + jsval.NumberToString(float64(doiTen)) + " tài khoản"
		}
		detail += ")"
	}
	s.auditCT(ctx, a, "update_company", detail, auditCt)
	if len(res) > 0 {
		return ctOut(res[0]), nil
	}
	return s.GetCongTy(ctx, id)
}

// doiDuoiTen (chỉ bản Go, 2026-12-10): super đổi mã công ty maCu -> maMoi thì mọi tài khoản của công ty có tên đuôi ".<maCu>"
// đổi thành ".<maMoi>" (tài khoản không theo quy tắc và tài khoản super - miễn quy tắc đuôi - giữ nguyên). Chạy trong transaction
// của UpdateCongTy. Tên mới trùng tài khoản khác (mọi công ty) hoặc còn nằm trong dữ liệu các module (s.cascade.UsernameFree báo 409)
// -> 409 liệt kê các tên, transaction huỷ nên mã cũng không đổi.
// Phiên đăng nhập (user_sessions) chỉ lưu user_id; tên trong phiên đọc lại từ database (auth.SessionActor, đệm 30 giây) nên phiên cũ vẫn chạy;
// nơi gọi bỏ đệm phiên của các tài khoản trả về sau commit.
// Mỗi tài khoản đổi tên thì đổi theo tên ở dữ liệu các module (s.cascade: người tạo sản phẩm / dự án, phiếu IT...) trong cùng transaction;
// lỗi -> trả lỗi, transaction huỷ. Trả id các tài khoản đã đổi tên.
func (s *Service) doiDuoiTen(ctx context.Context, id any, maCu, maMoi string) ([]any, error) {
	if maCu == "" {
		return nil, nil
	}
	rows, err := s.repo.TenUsersOfCongTy(ctx, id)
	if err != nil {
		return nil, err
	}
	duoi := "." + maCu
	var ids []any
	var cu, moi []string
	for _, r := range rows {
		if jsval.StrOr(r.Val("role"), "") == "super" { // super miễn quy tắc đuôi tên: giữ nguyên tên
			continue
		}
		un := jsval.StrOr(r.Val("username"), "")
		if len(un) > len(duoi) && strings.HasSuffix(un, duoi) {
			ids = append(ids, r.Val("id"))
			cu = append(cu, un)
			moi = append(moi, un[:len(un)-len(maCu)]+maMoi)
		}
	}
	if len(moi) == 0 {
		return nil, nil
	}
	trung, err := s.repo.UsersByNames(ctx, moi)
	if err != nil {
		return nil, err
	}
	ten := make([]string, 0, len(trung))
	for _, r := range trung {
		ten = append(ten, jsval.StrOr(r.Val("username"), ""))
	}
	if s.cascade != nil { // tên mới còn nằm trong dữ liệu các module (người tạo sản phẩm / dự án... của tài khoản đã xoá): cũng là trùng
		daCo := map[string]bool{}
		for _, t := range ten {
			daCo[strings.ToLower(t)] = true
		}
		for _, tm := range moi {
			if daCo[strings.ToLower(tm)] {
				continue
			}
			if err := s.cascade.UsernameFree(ctx, tm); err != nil {
				if st, _ := apperr.Status(err); st != 409 {
					return nil, err
				}
				daCo[strings.ToLower(tm)] = true
				ten = append(ten, tm)
			}
		}
	}
	if len(ten) > 0 {
		return nil, apperr.E(409, msgDoiMaTrung(ten))
	}
	for i, uid := range ids {
		if err := s.repo.DoiTenUser(ctx, uid, moi[i]); err != nil {
			if database.CodeOf(err) == "23505" { // tài khoản trùng tên vừa được tạo song song: uq_users_lower_username chặn
				return nil, apperr.E(409, msgDoiMaTrung([]string{moi[i]}))
			}
			return nil, err
		}
		if s.cascade != nil {
			if err := s.cascade.CascadeUsername(ctx, id, cu[i], moi[i]); err != nil {
				return nil, err
			}
		}
	}
	return ids, nil
}

// msgDoiMaTrung: câu lỗi trùng tên khi đổi mã, liệt kê tên theo thứ tự chữ cái: "a.x", "b.x".
func msgDoiMaTrung(ten []string) string {
	sort.Strings(ten)
	q := make([]string, len(ten))
	for i, t := range ten {
		q[i] = `"` + t + `"`
	}
	return msgDoiMaTrungTenA + strings.Join(q, ", ") + msgDoiMaTrungTenB
}

// DeleteCongTy: xoá toàn bộ dữ liệu của công ty rồi xoá công ty - chỉ super (A:199-211).
func (s *Service) DeleteCongTy(ctx context.Context, a *actor.Actor, id any) (*omap.Map, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	if roleOf(a) != "super" {
		return nil, apperr.New(msgDeleteSuper)
	}
	ct, err := s.GetCongTy(ctx, id)
	if err != nil {
		return nil, err
	}
	if ct == nil {
		return nil, apperr.New(msgNotFound)
	}
	f := "cong_ty_id=eq." + jsval.EncodeURIComponent(id)
	// D-13: xoá dữ liệu các bảng + xoá công ty trong 1 transaction. Lỗi từng bảng vẫn bị nuốt như Node (mỗi lệnh có
	// savepoint riêng nên lệnh hỏng không làm hỏng transaction). Khác Node CHỈ khi xoá công ty lỗi (kể cả request bị
	// huỷ giữa chừng): Node đã xoá mất dữ liệu các bảng, bản Go nay rollback hết. Audit ghi SAU commit.
	if err := s.tx(ctx, func(ctx context.Context) error {
		// Chỉ bản Go: công ty chính (kho sản phẩm chung, mời thầu công khai...) không xoá được. Kiểm trong cùng
		// transaction, trước lệnh xoá đầu tiên (như kiểm super bên dưới).
		chinh, err := s.repo.LaCongTyChinh(ctx, id)
		if err != nil {
			return err
		}
		if chinh {
			return apperr.New(msgCongTyChinh)
		}
		// Chỉ bản Go: xoá công ty xoá luôn bảng users của nó, nên chặn khi còn tài khoản super (không xoá mất quản trị
		// hệ thống).
		sup, err := s.repo.SuperUsersOfCongTy(ctx, id)
		if err != nil {
			return err
		}
		if len(sup) > 0 {
			return apperr.New(msgCoSuper)
		}
		for _, t := range tenantTablesOrder {
			_ = s.repo.RemoveTenantRows(ctx, t, f) // bỏ qua bảng chưa có cột
		}
		return s.repo.RemoveCongTy(ctx, id)
	}); err != nil {
		return nil, err
	}
	ten := jsval.ToString(ct.Val("ten"))
	// chỉ bản Go: nhật ký ghi vào công ty vừa xoá (audit_logs.company_id không có FK) để admin công ty của super không đọc được
	s.auditCT(ctx, a, "delete_company", "Xoá công ty "+ten+" và toàn bộ dữ liệu", ct.Val("id"))
	return omap.Of("ok", true, "ten", ct.Val("ten")), nil
}
