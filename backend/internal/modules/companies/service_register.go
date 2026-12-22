package companies

import (
	"context"
	"regexp"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Đăng ký tự phục vụ + Khách hàng / Người phụ trách của công ty (chỉ bản Go, migration 0092_company_registration).
// ctOut giữ nguyên khoá (golden Node, đăng nhập, rpc); các khoá mới chỉ có ở ctOutDk: REST /companies (danh sách, tạo, sửa),
// duyệt / từ chối đăng ký.

// Trạng thái đăng ký (cong_ty.trang_thai_dk); rỗng = công ty do quản trị hệ thống tạo tay.
const (
	dkPending  = "pending"
	dkApproved = "approved"
	dkRejected = "rejected"
)

// loaiHopLe: k là hạng mục có sẵn (contracts.BuiltinCompanyTypes) hoặc do super tự thêm (settings, contracts.CompanyTypeChecker).
func (s *Service) loaiHopLe(ctx context.Context, k string) (bool, error) {
	if contracts.IsBuiltinCompanyType(k) {
		return true, nil
	}
	if c, ok := s.newCompany.(contracts.CompanyTypeChecker); ok && k != "" {
		return c.CustomCompanyType(ctx, k)
	}
	return false, nil
}

const (
	msgPhanLoai     = "Phân loại người dùng không hợp lệ"
	msgDkKhach      = "Khách mua hàng chưa đăng ký được ở trang này. Vui lòng liên hệ Dezon."
	msgDkTen        = "Chưa nhập tên tổ chức"
	msgDkMa         = "Mã phải có chữ hoặc số"
	msgDkHoTen      = "Chưa nhập họ tên"
	msgDkEmail      = "Chưa nhập email"
	msgDkEmailSai   = "Email không hợp lệ"
	msgDkSdt        = "Chưa nhập số điện thoại"
	msgDkSdtSai     = "Số điện thoại không hợp lệ"
	msgDkUser       = "Chưa nhập tên đăng nhập"
	msgDkPw         = "Mật khẩu tối thiểu 4 ký tự"
	msgDkDai        = "Thông tin đăng ký quá dài"
	msgDkKhongCho   = "Công ty này không ở trạng thái chờ duyệt"
	msgNguoiPTSuper = "Chỉ quản trị hệ thống mới giao được người phụ trách"
)

var (
	reDkEmail = regexp.MustCompile(`^[^\s@]+@[^\s@]+$`)
	reDkSdt   = regexp.MustCompile(`^[0-9+().\s-]+$`)
)

// tinhNangGoi: khoá tính năng của gói. Loại có trần quyền riêng thì suy từ trần (như form Tạo công ty), để phân hệ của công ty luôn khớp
// quyền thật; trần không mở phân hệ nào thì giữ danh sách của gói (rỗng = đủ tính năng, trần quyền vẫn chặn).
func (s *Service) tinhNangGoi(pkg contracts.NewCompanyPkg) []string {
	if s.ceiling != nil && pkg.Quyen != nil {
		if tn := s.ceiling.CeilingFeatures(pkg.Quyen); len(tn) > 0 {
			return tn
		}
	}
	return pkg.TinhNang
}

// tinhNangPkg: khoá tính năng của gói -> chuỗi cột tinh_nang ("a,b", bỏ trắng / rỗng); rỗng = đủ tính năng.
func tinhNangPkg(keys []string) string {
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if k = jsval.Trim(k); k != "" {
			out = append(out, k)
		}
	}
	return strings.Join(out, ",")
}

// strField: String(v || "").trim().
func strField(v any) string { return jsval.Trim(jsval.StrOr(v, "")) }

// sdtSai: có ký tự lạ hoặc ít hơn 9 chữ số.
func sdtSai(sdt string) bool {
	return !reDkSdt.MatchString(sdt) || len(strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, sdt)) < 9
}

// checkTrungMaTen: mã công ty / tên đăng nhập (tên cuối, đã có đuôi) đã có người dùng -> 409.
func (s *Service) checkTrungMaTen(ctx context.Context, ma, user string) error {
	dup, err := s.repo.CongTyByMa(ctx, ma)
	if err != nil {
		return err
	}
	if len(dup) > 0 {
		return apperr.E(409, `Mã công ty "`+ma+`" đã tồn tại`)
	}
	du, err := s.repo.UserIDsByName(ctx, user)
	if err != nil {
		return err
	}
	if len(du) > 0 {
		return apperr.E(409, `Tên đăng nhập "`+user+`" đã có người dùng — chọn tên khác`)
	}
	return nil
}

// loiTrungMaTen: hai người cùng tạo một mã / tên (chỉ mục duy nhất chặn, 23505) -> 409; lỗi khác giữ nguyên.
func loiTrungMaTen(err error, ma, user string) error {
	if database.CodeOf(err) == "23505" {
		return apperr.E(409, `Mã công ty "`+ma+`" hoặc tên đăng nhập "`+user+`" đã có người dùng — chọn tên khác`)
	}
	return err
}

// checkPhanLoai: "" cho qua (chưa phân loại); còn lại phải là hạng mục đã biết.
func (s *Service) checkPhanLoai(ctx context.Context, k string) error {
	if k == "" {
		return nil
	}
	ok, err := s.loaiHopLe(ctx, k)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.BadRequest(msgPhanLoai)
	}
	return nil
}

// nguoiPTOf: tên đăng nhập người phụ trách (viết thường, bỏ trắng); "" = bỏ giao. Khác rỗng thì phải là tài khoản có thật.
func (s *Service) nguoiPTOf(ctx context.Context, v any) (string, error) {
	un := jsLower(strField(v))
	if un == "" {
		return "", nil
	}
	rows, err := s.repo.UserIDsByName(ctx, un)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", apperr.BadRequest(`Không có tài khoản "` + un + `" để giao phụ trách`)
	}
	return un, nil
}

// dkCreateFields: khoá đăng ký khi super tạo tay: phanLoai, khachHang (bỏ trống thì không ghi), nguoiPhuTrach (thiếu = người tạo).
func (s *Service) dkCreateFields(ctx context.Context, a *actor.Actor, get func(string) any, row *omap.Map) error {
	loai := strField(get("phanLoai"))
	if err := s.checkPhanLoai(ctx, loai); err != nil {
		return err
	}
	if loai != "" {
		row.Set("phan_loai", loai)
	}
	if kh := strField(get("khachHang")); kh != "" {
		row.Set("khach_hang", kh)
	}
	pt := jsLower(jsval.Trim(a.U))
	if !jsval.IsNullish(get("nguoiPhuTrach")) {
		var err error
		if pt, err = s.nguoiPTOf(ctx, get("nguoiPhuTrach")); err != nil {
			return err
		}
	}
	if pt != "" {
		row.Set("nguoi_phu_trach", pt)
	}
	return nil
}

// dkUpdateFields: PATCH chỉ đụng khoá gửi lên. phanLoai / khachHang của người không phải super bị bỏ qua như các trường gói dịch vụ;
// nguoiPhuTrach từ người không phải super -> 403.
func (s *Service) dkUpdateFields(ctx context.Context, isSuper bool, get func(string) any, has func(string) bool, patch *omap.Map) error {
	if has("nguoiPhuTrach") && !isSuper {
		return apperr.Forbidden(msgNguoiPTSuper)
	}
	if !isSuper {
		return nil
	}
	if has("phanLoai") {
		loai := strField(get("phanLoai"))
		if err := s.checkPhanLoai(ctx, loai); err != nil {
			return err
		}
		patch.Set("phan_loai", loai)
	}
	if has("khachHang") {
		patch.Set("khach_hang", strField(get("khachHang")))
	}
	if has("nguoiPhuTrach") {
		pt, err := s.nguoiPTOf(ctx, get("nguoiPhuTrach"))
		if err != nil {
			return err
		}
		patch.Set("nguoi_phu_trach", pt)
	}
	return nil
}

// ctOutDk: ctOut + khoá đăng ký ở cuối. tenPT = họ tên người phụ trách ("" nếu không tra được).
func ctOutDk(r *omap.Map, tenPT string) *omap.Map {
	return ctOut(r).
		Set("phanLoai", jsval.StrOr(r.Val("phan_loai"), "")).
		Set("khachHang", jsval.StrOr(r.Val("khach_hang"), "")).
		Set("nguoiPhuTrach", jsval.StrOr(r.Val("nguoi_phu_trach"), "")).
		Set("nguoiPhuTrachTen", tenPT).
		Set("trangThaiDk", jsval.StrOr(r.Val("trang_thai_dk"), "")).
		Set("duyetLuc", jsval.Or(r.Val("duyet_luc"), ""))
}

// tenNguoiPT: họ tên theo tên đăng nhập (khoá viết thường) của người phụ trách các dòng công ty.
func (s *Service) tenNguoiPT(ctx context.Context, rows []*omap.Map) (map[string]string, error) {
	seen := map[string]bool{}
	var names []string
	for _, r := range rows {
		if un := jsval.StrOr(r.Val("nguoi_phu_trach"), ""); un != "" && !seen[strings.ToLower(un)] {
			seen[strings.ToLower(un)] = true
			names = append(names, un)
		}
	}
	out := map[string]string{}
	if len(names) == 0 {
		return out, nil
	}
	us, err := s.repo.UsersByNames(ctx, names)
	if err != nil {
		return nil, err
	}
	for _, u := range us {
		out[strings.ToLower(jsval.StrOr(u.Val("username"), ""))] = jsval.Trim(jsval.StrOr(u.Val("ho_ten"), ""))
	}
	return out, nil
}

func tenPTOf(m map[string]string, r *omap.Map) string {
	return m[strings.ToLower(jsval.StrOr(r.Val("nguoi_phu_trach"), ""))]
}

// ListCongTyDk: như ListCongTy (cùng thứ tự, cùng soUser) + khoá đăng ký ở cuối mỗi công ty. REST GET /companies.
func (s *Service) ListCongTyDk(ctx context.Context, a *actor.Actor) ([]any, error) {
	return s.listCongTy(ctx, a, true)
}

// congTyDk: công ty id dạng ctOutDk (đọc lại sau khi ghi); nil khi không có.
func (s *Service) congTyDk(ctx context.Context, id any) (*omap.Map, error) {
	rows, err := s.repo.CongTyByID(ctx, id)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ten, err := s.tenNguoiPT(ctx, rows[:1])
	if err != nil {
		return nil, err
	}
	return ctOutDk(rows[0], tenPTOf(ten, rows[0])), nil
}

// withDk: kết quả công ty (ctOut) của REST tạo / sửa -> đọc lại thành ctOutDk; lỗi / nil giữ nguyên.
func (s *Service) withDk(ctx context.Context) func(*omap.Map, error) (*omap.Map, error) {
	return func(ct *omap.Map, err error) (*omap.Map, error) {
		if err != nil || ct == nil {
			return ct, err
		}
		return s.readDk(ctx, ct), nil
	}
}

func (s *Service) readDk(ctx context.Context, ct *omap.Map) *omap.Map {
	dk, err := s.congTyDk(ctx, ct.Val("id"))
	if err != nil || dk == nil {
		return ct // đã ghi xong: lỗi đọc lại không biến thao tác thành lỗi
	}
	return dk
}

// Register: POST /auth/register (công khai). Tạo công ty chờ duyệt (active = false) + tài khoản admin của công ty trong 1 transaction.
// Tài khoản chưa đăng nhập được cho tới khi quản trị hệ thống duyệt (auth chặn công ty active = false, câu riêng cho chờ duyệt).
func (s *Service) Register(ctx context.Context, data any) (*omap.Map, error) {
	get := func(k string) any {
		if !jsval.Truthy(data) {
			return jsval.Undefined
		}
		return jsval.Get(data, k)
	}
	loai := strField(get("phanLoai"))
	if loai == "" {
		return nil, apperr.BadRequest(msgPhanLoai)
	}
	if ok, err := s.loaiHopLe(ctx, loai); err != nil {
		return nil, err
	} else if !ok {
		return nil, apperr.BadRequest(msgPhanLoai)
	}
	if loai == "khach" {
		return nil, apperr.BadRequest(msgDkKhach)
	}
	ten, hoTen := strField(get("ten")), strField(get("hoTen"))
	email, sdt := jsLower(strField(get("email"))), strField(get("sdt"))
	if ten == "" {
		return nil, apperr.BadRequest(msgDkTen)
	}
	if hoTen == "" {
		return nil, apperr.BadRequest(msgDkHoTen)
	}
	if jsval.Len16(ten) > 200 || jsval.Len16(hoTen) > 120 || jsval.Len16(email) > 200 || jsval.Len16(sdt) > 40 {
		return nil, apperr.BadRequest(msgDkDai)
	}
	ma := slugMa(jsval.ToString(jsval.Or(get("ma"), ten)))
	if ma == "" {
		return nil, apperr.BadRequest(msgDkMa)
	}
	if err := checkMaDanhRieng(ma); err != nil {
		return nil, err
	}
	switch {
	case email == "":
		return nil, apperr.BadRequest(msgDkEmail)
	case !reDkEmail.MatchString(email):
		return nil, apperr.BadRequest(msgDkEmailSai)
	case sdt == "":
		return nil, apperr.BadRequest(msgDkSdt)
	case sdtSai(sdt):
		return nil, apperr.BadRequest(msgDkSdtSai)
	}
	pw := jsval.StrOr(get("password"), "")
	if jsval.Len16(pw) < 4 {
		return nil, apperr.BadRequest(msgDkPw)
	}
	if jsval.Len16(pw) > 200 {
		return nil, apperr.BadRequest(msgDkDai)
	}
	user := jsLower(strField(get("username")))
	if user == "" || user == "."+ma {
		return nil, apperr.BadRequest(msgDkUser)
	}
	user = tenCoDuoi(user, ma)
	if err := s.checkTrungMaTen(ctx, ma, user); err != nil {
		return nil, err
	}
	// Gói theo hạng mục đặt ở "Quản trị Dezon Pro"; đọc lỗi thì dừng, không tạo công ty sai gói.
	var pkg contracts.NewCompanyPkg
	var err error
	if s.newCompany != nil {
		if pkg, err = s.newCompany.NewCompanyPkg(ctx, loai); err != nil {
			return nil, err
		}
	}
	gioiHan := 10
	if pkg.GioiHanUser > 0 {
		gioiHan = pkg.GioiHanUser
	}
	row := omap.Of("ten", ten, "ma", ma, "logo_url", "", "email", email, "sdt", sdt, "tinh_nang", tinhNangPkg(s.tinhNangGoi(pkg)),
		"gioi_han_user", float64(gioiHan), "active", false, "han_dung", nil, "ghi_chu", "",
		"phan_loai", loai, "khach_hang", hoTen, "trang_thai_dk", dkPending)
	// kho SP Dezon theo hạng mục: chỉ ghi khi bật (cột mặc định false)
	dungSp := pkg.DungSpDezon != nil && *pkg.DungSpDezon
	if dungSp {
		if !s.hasShareCol(ctx) {
			return nil, apperr.New(msgNoShareCol)
		}
		row.Set("dung_sp_dezon", true)
	}
	var ctID any
	var created *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.InsertCongTy(ctx, row)
		if err != nil {
			return err
		}
		if len(res) == 0 {
			return apperr.New("Cannot read properties of undefined (reading 'id')")
		}
		ctID = res[0].Val("id")
		// Người tạo là chính chủ tài khoản, làm admin của công ty mới (không có phiên): ngữ cảnh công ty = công ty vừa tạo.
		a := &actor.Actor{U: user, R: "admin", CT: ctID}
		cctx := tenant.With(ctx, tenant.Ctx{Role: "admin", CongTyID: ctID})
		created, err = s.creator.AdminCreateUser(cctx, a, omap.Of(
			"username", user, "password", pw, "role", "admin", "congTyId", ctID, "hoTen", hoTen, "email", email))
		if err != nil {
			return err
		}
		// Trần quyền + chia sẻ dữ liệu Dezon theo hạng mục: cùng transaction, lỗi thì huỷ cả công ty lẫn tài khoản.
		if s.ceiling != nil && pkg.Quyen != nil {
			if err := s.ceiling.SetCompanyCeiling(cctx, ctID, pkg.Quyen); err != nil {
				return err
			}
		}
		// Chia sẻ dữ liệu Dezon theo loại (pkg.ChiaSe) KHÔNG chép thành dòng riêng: access áp nó làm trần ngay khi đọc
		// (chưa có dòng = theo trần), nên quản trị nới / thu trần sau này công ty mới vẫn đổi theo.
		return nil
	})
	if err != nil {
		return nil, loiTrungMaTen(err, ma, user)
	}
	if dungSp && s.catalog != nil { // sau commit: danh mục đệm thấy công ty mới dùng kho chung
		s.catalog.ClearCatalogCache()
	}
	if created != nil {
		user = jsval.StrOr(created.Val("username"), user)
	}
	s.auditCT(ctx, &actor.Actor{U: user, R: "admin", CT: ctID}, "register_company",
		"Đăng ký công ty "+ten+" ("+loai+"), chờ duyệt", ctID)
	return omap.Of("username", user, "choDuyet", true), nil
}

// duyetDangKy: chuyển công ty đang chờ duyệt sang trạng thái mới (chỉ super). Không có -> 404; không chờ duyệt -> 409.
func (s *Service) duyetDangKy(ctx context.Context, a *actor.Actor, id any, patch *omap.Map, action, viec string) (*omap.Map, error) {
	if err := needActor(a); err != nil {
		return nil, err
	}
	if roleOf(a) != "super" {
		return nil, apperr.Forbidden(msgSuperOnly)
	}
	res, err := s.repo.UpdateCongTyCho(ctx, id, patch)
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		rows, err := s.repo.CongTyByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, apperr.E(404, msgNotFound)
		}
		return nil, apperr.E(409, msgDkKhongCho)
	}
	r := res[0]
	s.auditCT(ctx, a, action, viec+" đăng ký công ty "+jsval.ToString(r.Val("ten")), r.Val("id"))
	ten, err := s.tenNguoiPT(ctx, res[:1])
	if err != nil {
		ten = map[string]string{} // đã ghi xong: thiếu họ tên người phụ trách thì để trống
	}
	return ctOutDk(r, tenPTOf(ten, r)), nil
}

// ApproveCongTy: POST /companies/:id/approve - mở công ty, người bấm thành người phụ trách.
func (s *Service) ApproveCongTy(ctx context.Context, a *actor.Actor, id any) (*omap.Map, error) {
	var un string
	if a != nil {
		un = a.U
	}
	return s.duyetDangKy(ctx, a, id, omap.Of("active", true, "trang_thai_dk", dkApproved, "nguoi_phu_trach", un,
		"duyet_luc", jsval.ToISOString(s.now())), "approve_company", "Duyệt")
}

// RejectCongTy: POST /companies/:id/reject - giữ công ty khoá (active = false).
func (s *Service) RejectCongTy(ctx context.Context, a *actor.Actor, id any) (*omap.Map, error) {
	return s.duyetDangKy(ctx, a, id, omap.Of("trang_thai_dk", dkRejected), "reject_company", "Từ chối")
}
