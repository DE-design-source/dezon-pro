package companies

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Tài khoản nhà cung cấp (chỉ bản Go, trang Quản trị Dezon Pro): mỗi nhà cung cấp là một công ty loại ncc có kho sản phẩm riêng, bắt đầu
// trống. Super nhập sản phẩm ở tab Nhập dữ liệu khi "xem như" công ty đó; sản phẩm chỉ lên kho Dezon sau khi được duyệt (materials).
// Super còn chỉ định được tên nhà cung cấp ghi trên sản phẩm kho Dezon cho TỪNG TÀI KHOẢN của công ty này (contracts.SupplierAssigner, access):
// tài khoản đó xem thẳng các sản phẩm này, không sao chép, chỉ xem; tài khoản khác cùng công ty không thấy theo. Không chỉ định chỉ theo
// thương hiệu (một thương hiệu có thể do nhiều nhà cung cấp bán), nhưng mỗi nhà cung cấp được giới hạn thêm theo thương hiệu (N65,
// thuongHieuNcc): một nhà cung cấp bán nhiều thương hiệu, tài khoản chỉ thấy hàng các thương hiệu đã chọn; không giới hạn = mọi thương hiệu.

const loaiNcc = "ncc"

const (
	msgNccTen  = "Chưa nhập tên nhà cung cấp"
	msgNccUser = "Tên đăng nhập ≥3 ký tự (chữ thường, số, . _ -)" // cùng câu với users.msgUsername

	msgChiDinh      = "Danh sách nhà cung cấp chỉ định không hợp lệ"
	msgChiDinhNoi   = "Chưa nối được phần chỉ định nhà cung cấp"
	msgKhongPhaiNcc = "Không tìm thấy nhà cung cấp"
	msgChiDinhHieu  = "Thương hiệu chỉ định phải theo dạng {tên nhà cung cấp: [thương hiệu]}"
	msgHieuNgoai    = "Thương hiệu chỉ định phải thuộc nhà cung cấp được chỉ định"
	msgNccTaiKhoan  = "Không tìm thấy tài khoản" // cùng câu với access.msgNoUser
	actChiDinh      = "set_supplier_assign"
)

var reNccUser = regexp.MustCompile(`^[a-z0-9._-]{3,}$`) // như users.reUsername, kiểm trước để trả 400

// nccSuper: chỉ quản trị hệ thống, người khác 403.
func nccSuper(a *actor.Actor) error {
	if err := needActor(a); err != nil {
		return err
	}
	if roleOf(a) != "super" {
		return apperr.Forbidden(msgSuperOnly)
	}
	return nil
}

// nccSuperMod: quản trị hệ thống hoặc Mod của Dezon Pro (actor.Mod; chỉ thấy / sửa công ty được giao, nccDuocGiao), người khác 403 như nccSuper.
func nccSuperMod(a *actor.Actor) error {
	if a != nil && a.Mod && len(a.Cts) > 0 {
		return nil
	}
	return nccSuper(a)
}

// nccDuocGiao: super thấy mọi nhà cung cấp; Mod chỉ công ty có id trong a.Cts.
func nccDuocGiao(a *actor.Actor, id any) bool {
	return a.IsSuper() || (a.Mod && slices.Contains(a.Cts, jsval.ToString(id)))
}

// tinhNangNcc: tính năng của gói ncc; gói có danh sách mà thiếu sanpham / import thì thêm (không có thì không nhập được sản phẩm).
// Rỗng = đủ tính năng, giữ rỗng.
func tinhNangNcc(keys []string) string {
	tn := tinhNangPkg(keys)
	if tn == "" {
		return ""
	}
	for _, k := range []string{"sanpham", "import"} {
		if !strings.Contains(","+tn+",", ","+k+",") {
			tn += "," + k
		}
	}
	return tn
}

// dsTenNcc: v phải là mảng chuỗi (rỗng cũng được), khác thì 400. Tên có trong kho hay không do SetOwnSuppliers kiểm.
func dsTenNcc(v any) ([]string, error) {
	xs, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest(msgChiDinh)
	}
	out := make([]string, len(xs))
	for i, x := range xs {
		if out[i], ok = x.(string); !ok {
			return nil, apperr.BadRequest(msgChiDinh)
		}
	}
	return out, nil
}

// dsHieuNcc: thuongHieuNcc gửi lên -> tên nhà cung cấp -> thương hiệu; thiếu / null / {} = nil (không giới hạn). Phải là object, mỗi giá trị
// là mảng chuỗi, mỗi khoá là một tên trong names (so như khoaTenNcc), khác thì 400. Danh sách rỗng, thương hiệu lạ do SetOwnSupplierBrands kiểm.
func dsHieuNcc(v any, names []string) (map[string][]string, error) {
	if jsval.IsNullish(v) {
		return nil, nil
	}
	m, ok := v.(*omap.Map)
	if !ok {
		return nil, apperr.BadRequest(msgChiDinhHieu)
	}
	var out map[string][]string
	for _, k := range m.Keys() {
		xs, ok := m.Val(k).([]any)
		if !ok {
			return nil, apperr.BadRequest(msgChiDinhHieu)
		}
		bs := make([]string, len(xs))
		for i, x := range xs {
			if bs[i], ok = x.(string); !ok {
				return nil, apperr.BadRequest(msgChiDinhHieu)
			}
		}
		if !slices.ContainsFunc(names, func(n string) bool { return khoaTenNcc(n) == khoaTenNcc(k) }) {
			return nil, apperr.BadRequest(msgHieuNgoai)
		}
		if out == nil {
			out = map[string][]string{}
		}
		out[k] = bs
	}
	return out, nil
}

// khoaTenNcc: khoá so khớp tên nhà cung cấp / thương hiệu như contracts.DezonShare.OwnProductOf (NFC, gộp khoảng trắng, chữ thường).
func khoaTenNcc(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

// soTen: thứ tự tên theo khoaTenNcc, cùng khoá thì theo cách viết.
func soTen(x, y string) int {
	if c := strings.Compare(khoaTenNcc(x), khoaTenNcc(y)); c != 0 {
		return c
	}
	return strings.Compare(x, y)
}

// boLap: xếp theo tên, mỗi tên một lần (theo khoaTenNcc).
func boLap(xs []string) []string {
	slices.SortFunc(xs, soTen)
	return slices.CompactFunc(xs, func(x, y string) bool { return khoaTenNcc(x) == khoaTenNcc(y) })
}

// gioiHan: thương hiệu được chỉ định của nhà cung cấp ncc trong brands (khoá so như khoaTenNcc); nil = mọi thương hiệu.
func gioiHan(brands map[string][]string, ncc string) []string {
	k := khoaTenNcc(ncc)
	for name, list := range brands {
		if khoaTenNcc(name) == k && len(list) > 0 {
			return list
		}
	}
	return nil
}

// demSp: số sản phẩm theo khoá tên nhà cung cấp (tong), và theo khoá thương hiệu trong từng nhà cung cấp (hieu; sản phẩm không ghi
// thương hiệu chỉ có ở tong).
type demSp struct {
	tong map[string]int
	hieu map[string]map[string]int
}

func newDemSp() *demSp { return &demSp{tong: map[string]int{}, hieu: map[string]map[string]int{}} }

// themHieu: thêm n sản phẩm thương hiệu hieu vào nhà cung cấp có khoá k (không cộng tong).
func (d *demSp) themHieu(k, hieu string, n int) {
	h := khoaTenNcc(hieu)
	if h == "" {
		return
	}
	if d.hieu[k] == nil {
		d.hieu[k] = map[string]int{}
	}
	d.hieu[k][h] += n
}

// so: số sản phẩm của các nhà cung cấp names; nhà cung cấp có giới hạn trong brands chỉ đếm các thương hiệu đó (mỗi thương hiệu một lần).
func (d *demSp) so(names []string, brands map[string][]string) int {
	if d == nil {
		return 0
	}
	n := 0
	for _, ncc := range names {
		k := khoaTenNcc(ncc)
		lim := gioiHan(brands, ncc)
		if len(lim) == 0 {
			n += d.tong[k]
			continue
		}
		da := map[string]bool{}
		for _, b := range lim {
			if h := khoaTenNcc(b); !da[h] {
				da[h] = true
				n += d.hieu[k][h]
			}
		}
	}
	return n
}

// soSpNcc: sản phẩm kho Dezon theo nhà cung cấp và thương hiệu.
func (s *Service) soSpNcc(ctx context.Context) (*demSp, error) {
	ds, err := s.assigner.MainSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	out := newDemSp()
	for _, b := range ds {
		k := khoaTenNcc(b.Ten)
		out.tong[k] += b.SoSp
		for h, n := range b.SoSpHieu {
			out.themHieu(k, h, n)
		}
	}
	return out, nil
}

// banChep: id công ty -> sản phẩm kho Dezon là bản chép sản phẩm do chính công ty đó tạo, theo nhà cung cấp và thương hiệu. Công ty đó không
// thấy các bản chép này (materials.ghepKhoChung bỏ, đã có bản gốc) nên không tính vào soChiDinh.
func (s *Service) banChep(ctx context.Context, ids []any) (map[string]*demSp, error) {
	rows, err := s.repo.BanChepDezon(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[string]*demSp{}
	for _, r := range rows {
		ct := jsval.ToString(r.Val("cong_ty_id"))
		if out[ct] == nil {
			out[ct] = newDemSp()
		}
		k := khoaTenNcc(jsval.S(r.Val("nha_cung_cap")))
		out[ct].tong[k]++
		out[ct].themHieu(k, jsval.S(r.Val("thuong_hieu")), 1)
	}
	return out, nil
}

func mangChuoi(xs []string) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

// hieuJSON: giới hạn thương hiệu theo thứ tự names, chỉ nhà cung cấp có giới hạn -> {tên nhà cung cấp: [thương hiệu]}.
func hieuJSON(names []string, brands map[string][]string) *omap.Map {
	out := omap.New()
	for _, ncc := range names {
		if lim := gioiHan(brands, ncc); len(lim) > 0 {
			out.Set(ncc, mangChuoi(lim))
		}
	}
	return out
}

// demChiDinh: đọc một lần cho các công ty ids (rỗng = không đọc) -> hàm đếm sản phẩm kho Dezon ghi các tên names (giới hạn thương hiệu
// brands) mà tài khoản của công ty ct thấy (trừ banChep).
func (s *Service) demChiDinh(ctx context.Context, ids []any) (func(ct string, names []string, brands map[string][]string) float64, error) {
	if len(ids) == 0 {
		return func(string, []string, map[string][]string) float64 { return 0 }, nil
	}
	so, err := s.soSpNcc(ctx)
	if err != nil {
		return nil, err
	}
	chep, err := s.banChep(ctx, ids)
	if err != nil {
		return nil, err
	}
	return func(ct string, names []string, brands map[string][]string) float64 {
		return float64(so.so(names, brands) - chep[ct].so(names, brands))
	}, nil
}

// hopNcc: hợp chỉ định của mọi tài khoản trong công ty, mỗi tên một lần (theo khoaTenNcc), xếp theo tên.
func hopNcc(theoTk map[string][]string) []string {
	out := []string{}
	for _, names := range theoTk {
		out = append(out, names...)
	}
	return boLap(out)
}

// hopHieu: giới hạn thương hiệu ở cấp công ty cho các nhà cung cấp hop (hopNcc): có tài khoản chỉ định nhà cung cấp đó mà không giới hạn
// thì không giới hạn, còn lại hợp thương hiệu của các tài khoản (mỗi tên một lần, xếp theo tên). Khoá viết như trong hop.
func hopHieu(theoTk map[string][]string, hieu map[string]map[string][]string, hop []string) map[string][]string {
	out := map[string][]string{}
	for _, ncc := range hop {
		k := khoaTenNcc(ncc)
		var bs []string
		tatCa := false
		for uid, names := range theoTk {
			if !slices.ContainsFunc(names, func(n string) bool { return khoaTenNcc(n) == k }) {
				continue
			}
			lim := gioiHan(hieu[uid], ncc)
			if len(lim) == 0 {
				tatCa = true
				break
			}
			bs = append(bs, lim...)
		}
		if !tatCa && len(bs) > 0 {
			out[ncc] = boLap(bs)
		}
	}
	return out
}

// sauChiDinh: việc sau commit - bỏ danh mục đệm để tài khoản thấy (thôi thấy) sản phẩm ngay, ghi nhật ký vào công ty đó (nhà cung cấp có
// giới hạn thương hiệu ghi kèm, vd "Lyk (Lyk)").
func (s *Service) sauChiDinh(ctx context.Context, a *actor.Actor, ctID any, ten, username string, names []string, brands map[string][]string) {
	if s.catalog != nil {
		s.catalog.ClearCatalogCache()
	}
	tk := "tài khoản " + username + " (nhà cung cấp " + ten + ")"
	detail := "Bỏ chỉ định sản phẩm kho Dezon của " + tk
	if len(names) > 0 {
		ds := make([]string, len(names))
		for i, n := range names {
			ds[i] = n
			if lim := gioiHan(brands, n); len(lim) > 0 {
				ds[i] += " (" + strings.Join(lim, ", ") + ")"
			}
		}
		detail = "Chỉ định sản phẩm kho Dezon cho " + tk + ": " + strings.Join(ds, ", ")
	}
	s.auditCT(ctx, a, actChiDinh, detail, ctID)
}

// SupplierOptions: GET /supplier-accounts/supplier-options - nhà cung cấp ghi trên sản phẩm kho Dezon để chỉ định, kèm số sản phẩm theo từng
// thương hiệu (thuongHieuSp, xếp theo tên) để giới hạn theo thương hiệu.
func (s *Service) SupplierOptions(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := nccSuperMod(a); err != nil {
		return nil, err
	}
	if s.assigner == nil {
		return nil, apperr.New(msgChiDinhNoi)
	}
	ds, err := s.assigner.MainSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(ds))
	for i, b := range ds {
		ten := make([]string, 0, len(b.SoSpHieu))
		for h := range b.SoSpHieu {
			ten = append(ten, h)
		}
		slices.SortFunc(ten, soTen)
		hieu := make([]any, len(ten))
		for j, h := range ten {
			hieu[j] = omap.Of("ten", h, "soSp", float64(b.SoSpHieu[h]))
		}
		out[i] = omap.Of("ten", b.Ten, "soSp", float64(b.SoSp), "thuongHieu", mangChuoi(b.ThuongHieu), "thuongHieuSp", hieu)
	}
	return omap.Of("suppliers", out), nil
}

// SetSupplierAssign: PUT /supplier-accounts/:id/accounts/:userId/suppliers - thay cả danh sách tên trong kho Dezon (kèm giới hạn thương hiệu
// thuongHieuNcc, thiếu = không giới hạn) chỉ định cho tài khoản userID của nhà cung cấp id. Công ty chưa dùng kho Dezon thì bật dung_sp_dezon,
// mọi thứ khác của kho vẫn ẩn; bỏ hết thì giữ cờ. Mod chỉ sửa được công ty được giao, công ty khác 404 như không phải nhà cung cấp.
func (s *Service) SetSupplierAssign(ctx context.Context, a *actor.Actor, id any, userID string, data any) (*omap.Map, error) {
	if err := nccSuperMod(a); err != nil {
		return nil, err
	}
	names, err := dsTenNcc(jsval.Get(data, "nhaCungCap"))
	if err != nil {
		return nil, err
	}
	brands, err := dsHieuNcc(jsval.Get(data, "thuongHieuNcc"), names)
	if err != nil {
		return nil, err
	}
	if s.assigner == nil {
		return nil, apperr.New(msgChiDinhNoi)
	}
	var ct, tk *omap.Map
	var luu, hop []string
	var luuHieu, hopH map[string][]string
	var so, soHop float64
	var dungDezon bool
	err = s.tx(ctx, func(ctx context.Context) error {
		rows, err := s.repo.KhoaCongTy(ctx, id)
		if err != nil {
			if database.CodeOf(err) == "22P02" { // id không phải uuid
				return apperr.E(404, msgKhongPhaiNcc)
			}
			return err
		}
		if len(rows) == 0 || rows[0].Val("phan_loai") != loaiNcc || !nccDuocGiao(a, rows[0].Val("id")) {
			return apperr.E(404, msgKhongPhaiNcc)
		}
		ct = rows[0]
		ctID := ct.Val("id")
		us, err := s.repo.TaiKhoanCuaCacCongTy(ctx, []any{ctID})
		if err != nil {
			return err
		}
		i := slices.IndexFunc(us, func(u *omap.Map) bool { return jsval.ToString(u.Val("id")) == userID && u.Val("role") != "super" })
		if i < 0 {
			return apperr.E(404, msgNccTaiKhoan)
		}
		tk = us[i]
		dungDezon = ct.Val("dung_sp_dezon") == true
		bat := len(names) > 0 && !dungDezon
		k := jsval.ToString(ctID)
		cctx := tenant.With(ctx, tenant.Ctx{UID: a.UID, Role: "super", CongTyID: ctID})
		if luu, luuHieu, err = s.assigner.SetOwnSupplierBrands(cctx, a, k, userID, names, brands, bat); err != nil {
			return err
		}
		if bat {
			if _, err = s.repo.UpdateCongTy(ctx, ctID, omap.Of("dung_sp_dezon", true)); err != nil {
				return err
			}
			dungDezon = true
		}
		own, err := s.assigner.OwnSuppliers(cctx, []string{k})
		if err != nil {
			return err
		}
		if hop = hopNcc(own[k]); len(hop) == 0 {
			return nil
		}
		hieu, err := s.assigner.OwnSupplierBrands(cctx, []string{k})
		if err != nil {
			return err
		}
		hopH = hopHieu(own[k], hieu[k], hop)
		dem, err := s.demChiDinh(cctx, []any{ctID})
		if err != nil {
			return err
		}
		so, soHop = dem(k, luu, luuHieu), dem(k, hop, hopH)
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.sauChiDinh(ctx, a, ct.Val("id"), jsval.StrOr(ct.Val("ten"), ""), jsval.StrOr(tk.Val("username"), ""), luu, luuHieu)
	return omap.Of("nhaCungCap", mangChuoi(luu), "soChiDinh", so,
		"congTy", omap.Of("nhaCungCap", mangChuoi(hop), "soChiDinh", soHop, "dungSpDezon", dungDezon, "thuongHieuNcc", hieuJSON(hop, hopH)),
		"thuongHieuNcc", hieuJSON(luu, luuHieu)), nil
}

// CreateSupplierAccount: POST /supplier-accounts - tạo công ty loại ncc (hoạt động ngay) + tài khoản admin trong 1 transaction; nhaCungCap
// (kèm giới hạn thương hiệu thuongHieuNcc) chỉ định cho đúng tài khoản admin đó.
func (s *Service) CreateSupplierAccount(ctx context.Context, a *actor.Actor, data any) (*omap.Map, error) {
	if err := nccSuper(a); err != nil {
		return nil, err
	}
	get := func(k string) any {
		if !jsval.Truthy(data) {
			return jsval.Undefined
		}
		return jsval.Get(data, k)
	}
	ten, hoTen := strField(get("ten")), strField(get("hoTen"))
	email, sdt := jsLower(strField(get("email"))), strField(get("sdt"))
	if ten == "" {
		return nil, apperr.BadRequest(msgNccTen)
	}
	if jsval.Len16(ten) > 200 || jsval.Len16(hoTen) > 120 || jsval.Len16(email) > 200 || jsval.Len16(sdt) > 40 {
		return nil, apperr.BadRequest(msgDkDai)
	}
	if hoTen == "" {
		hoTen = ten
	}
	maGui := strField(get("ma"))
	ma := strings.TrimRight(slugMa(jsval.ToString(jsval.Or(maGui, ten))), "-") // cắt 32 ký tự có thể rơi đúng dấu "-"
	if ma == "" {
		return nil, apperr.BadRequest(msgDkMa)
	}
	if err := checkMaDanhRieng(ma); err != nil {
		return nil, err
	}
	if email != "" && !reDkEmail.MatchString(email) {
		return nil, apperr.BadRequest(msgDkEmailSai)
	}
	if sdt != "" && sdtSai(sdt) {
		return nil, apperr.BadRequest(msgDkSdtSai)
	}
	user := jsLower(strField(get("username")))
	// Client nối sẵn đuôi theo mã nó gửi; mã đó còn được chuẩn hoá ở trên thì đổi đuôi theo, không nối hai lần.
	if g := jsLower(maGui); g != "" && g != ma && strings.HasSuffix(user, "."+g) {
		user = strings.TrimSuffix(user, g) + ma
	}
	if user == "" || user == "."+ma {
		return nil, apperr.BadRequest(msgDkUser)
	}
	user = tenCoDuoi(user, ma)
	if !reNccUser.MatchString(user) {
		return nil, apperr.BadRequest(msgNccUser)
	}
	pw := jsval.StrOr(get("password"), "")
	if jsval.Len16(pw) < 4 {
		return nil, apperr.BadRequest(msgDkPw)
	}
	if jsval.Len16(pw) > 200 || len(user) > 200 {
		return nil, apperr.BadRequest(msgDkDai)
	}
	var names []string
	if v := get("nhaCungCap"); !jsval.IsNullish(v) {
		var err error
		if names, err = dsTenNcc(v); err != nil {
			return nil, err
		}
		if len(names) > 0 && s.assigner == nil {
			return nil, apperr.New(msgChiDinhNoi)
		}
	}
	brands, err := dsHieuNcc(get("thuongHieuNcc"), names)
	if err != nil {
		return nil, err
	}
	if err := s.checkTrungMaTen(ctx, ma, user); err != nil {
		return nil, err
	}
	// Gói theo loại ncc đặt ở "Quản trị Dezon Pro"; đọc lỗi thì dừng, không tạo công ty sai gói.
	var pkg contracts.NewCompanyPkg
	if s.newCompany != nil {
		var err error
		if pkg, err = s.newCompany.NewCompanyPkg(ctx, loaiNcc); err != nil {
			return nil, err
		}
	}
	gioiHan := 10
	if pkg.GioiHanUser > 0 {
		gioiHan = pkg.GioiHanUser
	}
	// Không ghi dung_sp_dezon (cột mặc định false) kể cả khi gói bật: kho của nhà cung cấp bắt đầu trống, không thấy sản phẩm Dezon.
	// Có chỉ định thì bật, và chỉ thấy sản phẩm được chỉ định (onlyOwn).
	row := omap.Of("ten", ten, "ma", ma, "logo_url", "", "email", email, "sdt", sdt, "tinh_nang", tinhNangNcc(s.tinhNangGoi(pkg)),
		"gioi_han_user", float64(gioiHan), "active", true, "han_dung", nil, "ghi_chu", "", "phan_loai", loaiNcc)
	if pt := jsLower(jsval.Trim(a.U)); pt != "" { // người tạo là người phụ trách, như dkCreateFields
		row.Set("nguoi_phu_trach", pt)
	}
	if len(names) > 0 {
		row.Set("dung_sp_dezon", true)
	}
	var ct, created *omap.Map
	var luu []string
	var luuHieu map[string][]string
	var soChiDinh float64
	err = s.tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.InsertCongTy(ctx, row)
		if err != nil {
			return err
		}
		if len(res) == 0 {
			return apperr.New("Cannot read properties of undefined (reading 'id')")
		}
		ct = res[0]
		ctID := ct.Val("id")
		// Ngữ cảnh công ty = công ty vừa tạo, để không rơi vào công ty super đang làm việc / đang xem.
		cctx := tenant.With(ctx, tenant.Ctx{UID: a.UID, Role: "super", CongTyID: ctID})
		if created, err = s.creator.AdminCreateUser(cctx, a, omap.Of(
			"username", user, "password", pw, "role", "admin", "congTyId", ctID, "hoTen", hoTen, "email", email)); err != nil {
			return err
		}
		if s.ceiling != nil && pkg.Quyen != nil {
			if err := s.ceiling.SetCompanyCeiling(cctx, ctID, pkg.Quyen); err != nil {
				return err
			}
		}
		if len(names) > 0 {
			k := jsval.ToString(ctID)
			if luu, luuHieu, err = s.assigner.SetOwnSupplierBrands(cctx, a, k, jsval.ToString(created.Val("id")), names, brands, true); err != nil {
				return err
			}
			dem, err := s.demChiDinh(cctx, []any{ctID})
			if err != nil {
				return err
			}
			soChiDinh = dem(k, luu, luuHieu)
		}
		return nil
	})
	if err != nil {
		return nil, loiTrungMaTen(err, ma, user)
	}
	s.auditCT(ctx, a, "create_supplier_account", "Tạo tài khoản nhà cung cấp "+ten+" ("+user+")", ct.Val("id"))
	if len(names) > 0 {
		s.sauChiDinh(ctx, a, ct.Val("id"), ten, jsval.StrOr(created.Val("username"), user), luu, luuHieu)
	}
	company, err := s.congTyDk(ctx, ct.Val("id"))
	if err != nil || company == nil {
		company = ctOutDk(ct, "") // đã ghi xong: lỗi đọc lại không biến thao tác thành lỗi
	}
	return omap.Of("company", company, "user", omap.Of("id", created.Val("id"), "username", created.Val("username"),
		"hoTen", created.Val("hoTen")), "nhaCungCap", mangChuoi(luu), "soChiDinh", soChiDinh, "thuongHieuNcc", hieuJSON(luu, luuHieu)), nil
}

// ListSupplierAccounts: GET /supplier-accounts - mọi công ty loại ncc (kể cả tự đăng ký) kèm tài khoản, số sản phẩm của chính công ty đó,
// nhà cung cấp trong kho Dezon được chỉ định (kèm giới hạn thương hiệu thuongHieuNcc) và số sản phẩm của chúng: riêng từng tài khoản, và hợp
// mọi tài khoản ở cấp công ty. Mod chỉ thấy công ty được giao.
func (s *Service) ListSupplierAccounts(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := nccSuperMod(a); err != nil {
		return nil, err
	}
	cts, err := s.repo.CongTyTheoLoai(ctx, loaiNcc)
	if err != nil {
		return nil, err
	}
	if !a.IsSuper() {
		var giao []*omap.Map
		for _, r := range cts {
			if nccDuocGiao(a, r.Val("id")) {
				giao = append(giao, r)
			}
		}
		cts = giao
	}
	ids := make([]any, len(cts))
	for i, r := range cts {
		ids[i] = r.Val("id")
	}
	us, err := s.repo.TaiKhoanCuaCacCongTy(ctx, ids)
	if err != nil {
		return nil, err
	}
	sps, err := s.repo.SanPhamCuaCacCongTy(ctx, ids)
	if err != nil {
		return nil, err
	}
	chiDinh, coChiDinh := map[string]map[string][]string{}, []any{}
	var hieu map[string]map[string]map[string][]string
	if s.assigner != nil && len(cts) > 0 {
		ctIDs := make([]string, len(ids))
		for i, id := range ids {
			ctIDs[i] = jsval.ToString(id)
		}
		if chiDinh, err = s.assigner.OwnSuppliers(ctx, ctIDs); err != nil {
			return nil, err
		}
		for i, id := range ids {
			if len(chiDinh[ctIDs[i]]) > 0 {
				coChiDinh = append(coChiDinh, id)
			}
		}
		if len(coChiDinh) > 0 {
			if hieu, err = s.assigner.OwnSupplierBrands(ctx, ctIDs); err != nil {
				return nil, err
			}
		}
	}
	dem, err := s.demChiDinh(ctx, coChiDinh)
	if err != nil {
		return nil, err
	}
	taiKhoan := map[string][]any{}
	for _, u := range us {
		if u.Val("role") == "super" {
			continue
		}
		k := jsval.ToString(u.Val("cong_ty_id"))
		uid := jsval.ToString(u.Val("id"))
		names, b := chiDinh[k][uid], hieu[k][uid]
		taiKhoan[k] = append(taiKhoan[k], omap.Of("id", u.Val("id"), "username", u.Val("username"),
			"hoTen", jsval.StrOr(u.Val("ho_ten"), ""), "role", jsval.StrOr(u.Val("role"), "staff"), "active", notFalse(u.Val("active")),
			"nhaCungCap", mangChuoi(names), "soChiDinh", dem(k, names, b), "thuongHieuNcc", hieuJSON(names, b)))
	}
	soSp, choDuyet := map[string]int{}, map[string]int{}
	for _, p := range sps {
		k := jsval.ToString(p.Val("cong_ty_id"))
		soSp[k]++
		if p.Val("da_duyet") != true {
			choDuyet[k]++
		}
	}
	out := make([]any, len(cts))
	for i, r := range cts {
		k := jsval.ToString(r.Val("id"))
		tk := taiKhoan[k]
		if tk == nil {
			tk = []any{}
		}
		hop := hopNcc(chiDinh[k])
		hh := hopHieu(chiDinh[k], hieu[k], hop)
		out[i] = omap.Of("id", r.Val("id"), "ten", jsval.StrOr(r.Val("ten"), ""), "ma", jsval.StrOr(r.Val("ma"), ""),
			"active", notFalse(r.Val("active")), "trangThaiDk", jsval.StrOr(r.Val("trang_thai_dk"), ""),
			"dungSpDezon", r.Val("dung_sp_dezon") == true, "soSp", float64(soSp[k]), "choDuyet", float64(choDuyet[k]), "taiKhoan", tk,
			"nhaCungCap", mangChuoi(hop), "soChiDinh", dem(k, hop, hh), "thuongHieuNcc", hieuJSON(hop, hh))
	}
	return omap.Of("suppliers", out), nil
}
