package access

// Giới hạn xem giá theo nhà cung cấp (N47, bảng access_supplier_scopes - migration 0079): quản trị viên chọn mỗi tài khoản nhân
// viên / Admin phụ được xem GIÁ của sản phẩm thuộc nhà cung cấp nào (trường nha_cung_cap; "" = "Chưa ghi NCC"), hoặc "Tất cả".
// Không có dòng = chưa mở nhà cung cấp nào: chỉ thấy giá sản phẩm do chính mình tạo. Admin công ty và super không bị giới hạn.
// Áp qua contracts.OwnerRules (owner.go): khoá chủ của sản phẩm là contracts.OwnerKey(người tạo, nhà cung cấp); nhà cung cấp
// chưa mở + người tạo khác người xem -> bỏ Xem nhóm giá của tab sanpham, bỏ Sửa nha_cung_cap (không tự đổi NCC để mở giá).
// Dòng lưu: {cong_ty_id, tai_khoan_id, tat_ca_ncc, ds_ncc, tai_khoan_ncc}; route GET / PUT /api/v1/users/:id/supplier-access.
// tai_khoan_ncc (migration 0084, phiếu IT #103-#106, #108): tài khoản nhà cung cấp chỉ THẤY sản phẩm của nhà cung cấp đã mở
// (hoặc do mình tạo) và dự án do mình tạo / có dòng của các nhà cung cấp đó (ownerRules.HidesRow, materials + projects).

import (
	"context"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// Thông báo lỗi của giá theo nhà cung cấp.
const (
	msgNccShape     = `Giá theo nhà cung cấp phải có dạng {"all": true | false, "suppliers": ["tên nhà cung cấp", ...], "supplierAccount": true | false}`
	msgNccAdmin     = "Giới hạn giá theo nhà cung cấp chỉ áp cho nhân viên và Admin phụ"
	msgNccMig       = "Chưa có bảng giá theo nhà cung cấp (migration 0079_access_supplier_scopes). "
	msgNccTooMany   = "Quá nhiều nhà cung cấp (tối đa 2000)"
	msgNccExceed    = "Bạn chỉ mở được giá của nhà cung cấp trong phạm vi của mình: "
	msgNccAllExceed = "Bạn chưa được xem giá của mọi nhà cung cấp nên không mở được Tất cả nhà cung cấp"
	nccEmptyLabel   = "Chưa ghi NCC"        // tên hiển thị của mục "" (sản phẩm chưa ghi nhà cung cấp)
	nccAllLabel     = "Tất cả nhà cung cấp" // cho câu báo lỗi vượt quyền
	nccMax          = 2000
)

const (
	nccModule   = "qs"
	nccTab      = "sanpham"
	nccCacheKey = "access.ncc:"
)

// nccGia: mục nhóm giá của tab sanpham bị ẩn khi nhà cung cấp chưa mở; nccItem: mục nhà cung cấp (bị bỏ Sửa).
var nccGia = map[string]bool{"gia_ban_le": true, "ck_dai_ly_pct": true, "giaDaiLy": true, "gia_ban_bo_nguon": true}

const nccItem = "nha_cung_cap"

// nccNorm: dạng so sánh tên nhà cung cấp: NFC (dấu tiếng Việt dựng sẵn / tổ hợp như nhau), gộp khoảng trắng, chữ thường.
func nccNorm(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

func nccLabel(s string) string {
	if s == "" {
		return nccEmptyLabel
	}
	return s
}

// nccScope: giới hạn của 1 người xem: viewer = username chữ thường, open = nhà cung cấp đã mở (nccNorm).
type nccScope struct {
	viewer string
	open   map[string]bool
	seller bool // tài khoản nhà cung cấp: bỏ hẳn dòng sản phẩm bị ẩn giá (ownerRules.HidesRow)
	selfOK bool // tài khoản nhà cung cấp được tự duyệt sản phẩm của nhà cung cấp đã mở (tu_duyet_sp, migration 0093, phiếu IT #114)
}

// owns: nhà cung cấp ncc (khác rỗng) nằm trong danh sách đã mở của người xem.
func (n *nccScope) owns(ncc string) bool {
	return n != nil && strings.TrimSpace(ncc) != "" && n.open[nccNorm(ncc)]
}

// hides: khoá chủ key là của sản phẩm (contracts.OwnerNcc), người tạo khác người xem, nhà cung cấp chưa mở.
func (n *nccScope) hides(key string) bool {
	if n == nil {
		return false
	}
	ncc, ok := contracts.OwnerNcc(key)
	if !ok {
		return false
	}
	if n.viewer != "" && ownerKey(contracts.OwnerUser(key)) == n.viewer {
		return false
	}
	return !n.open[nccNorm(ncc)]
}

// denied: luật nhà cung cấp của Denied (action đã chuẩn hoá, "" -> "view").
func (n *nccScope) denied(tab, key, item, action string) bool {
	if tab != nccTab || (!nccGia[item] && (item != nccItem || action != "edit")) {
		return false
	}
	return n.hides(key)
}

// nccRow: phạm vi đã lưu của 1 tài khoản; has = có dòng.
type nccRow struct {
	has, all bool
	seller   bool // tai_khoan_ncc
	selfOK   bool // tu_duyet_sp (migration 0093; thiếu khoá = bật)
	list     []string
	open     map[string]bool
}

// nccState: phạm vi của tài khoản uid ở công ty ct (bộ đệm theo request). Không có kho -> không giới hạn (all).
// Chưa migrate 0079 -> lỗi msgNccMig; lỗi khác trả nguyên.
func (s *Service) nccState(ctx context.Context, uid, ct string) (nccRow, error) {
	if s.ncc == nil {
		return nccRow{all: true}, nil
	}
	key := nccCacheKey + uid + "|" + ct
	if v, ok := reqcache.Get(ctx, key); ok {
		return v.(nccRow), nil
	}
	r, err := s.ncc.SupplierScope(ctx, ct, uid)
	if err != nil {
		return nccRow{}, nccMigErr(err)
	}
	out := nccRow{open: map[string]bool{}}
	if r != nil {
		out.has, out.all, out.seller = true, r.Val("tat_ca_ncc") == true, r.Val("tai_khoan_ncc") == true
		out.selfOK = r.Val("tu_duyet_sp") != false
		arr, _ := r.Val("ds_ncc").([]any)
		raw := make([]string, 0, len(arr))
		for _, x := range arr {
			if str, ok := x.(string); ok {
				raw = append(raw, str)
			}
		}
		out.list = nccClean(raw)
		for _, x := range out.list {
			out.open[nccNorm(x)] = true
		}
	}
	reqcache.Set(ctx, key, out)
	return out, nil
}

// nccOfActor: phạm vi của người đang đăng nhập. Mod của Dezon Pro: không giới hạn theo nhà cung cấp (không có màn hình cấp riêng cho
// Mod ở từng công ty) - giá vốn / giá NCC vẫn theo mục nhỏ của vai trò.
func (s *Service) nccOfActor(ctx context.Context, a *actor.Actor) (nccRow, error) {
	if a.Mod {
		return nccRow{all: true}, nil
	}
	return s.nccState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
}

// SupplierAccountOf (contracts.SupplierAccountReader): phạm vi tài khoản nhà cung cấp của người đang đăng nhập.
func (s *Service) SupplierAccountOf(ctx context.Context, a *actor.Actor) (bool, bool, []string, error) {
	if a == nil || a.IsAdmin() || a.Mod {
		return false, true, nil, nil
	}
	st, err := s.nccOfActor(ctx, a)
	if err != nil {
		return false, false, nil, err
	}
	return st.seller, st.all, st.list, nil
}

// nccClean: bỏ khoảng trắng đầu cuối, bỏ lặp (không phân biệt hoa thường, giữ cách viết gặp trước), "" đứng đầu, còn lại theo chữ thường.
func nccClean(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range in {
		x = strings.TrimSpace(x)
		k := nccNorm(x)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, x)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := nccNorm(out[i]), nccNorm(out[j])
		if a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}

func strsOut(in []string) []any {
	out := make([]any, len(in))
	for i, x := range in {
		out[i] = x
	}
	return out
}

// SupplierAccess: giá theo nhà cung cấp của tài khoản id -> {all, suppliers, options} (options: nhà cung cấp đang có trên sản
// phẩm của công ty, "" đứng đầu). Tài khoản admin công ty / super: all = true (không giới hạn). Ai xem được: như GET /users/:id/access.
func (s *Service) SupplierAccess(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	return s.supplierOut(ctx, u)
}

func (s *Service) supplierOut(ctx context.Context, u *omap.Map) (*omap.Map, error) {
	ct, uid := jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id"))
	all, seller, selfOK, list := true, false, false, []string{}
	if r := roleOf(u); r != "admin" && r != "super" {
		st, err := s.nccState(ctx, uid, ct)
		if err != nil {
			return nil, err
		}
		all, seller, selfOK, list = st.all, st.seller, st.selfOK, st.list
	}
	opts := []string{""}
	if s.ncc != nil && ct != "" {
		cts, err := s.nccCompanies(ctx, ct)
		if err != nil {
			return nil, err
		}
		for _, c := range cts {
			names, err := s.ncc.SupplierNames(ctx, c)
			if err != nil {
				return nil, err
			}
			opts = append(opts, names...)
		}
		opts = nccClean(opts)
	}
	out := omap.Of("all", all, "suppliers", strsOut(list), "options", strsOut(opts), "supplierAccount", seller)
	if seller { // phiếu IT #114: chỉ tài khoản nhà cung cấp mới có cờ tự duyệt sản phẩm
		out.Set("selfApprove", selfOK)
	}
	return out, nil
}

// selfApproveSaver: tuỳ chọn của SupplierRepository (pgRepo cài): ghi cờ tự duyệt sản phẩm (tu_duyet_sp, migration 0093) lên dòng đã có.
type selfApproveSaver interface {
	SaveSupplierSelfApprove(ctx context.Context, congTyID, uid string, on bool) error
}

// SetSupplierAccessFull: SetSupplierAccess + cờ tự duyệt sản phẩm của tài khoản nhà cung cấp (phiếu IT #114). selfApprove không phải
// bool (thiếu / null) = giữ cờ đang lưu; kho không cài selfApproveSaver thì bỏ qua cờ.
func (s *Service) SetSupplierAccessFull(ctx context.Context, a *actor.Actor, id string, all, suppliers, seller, selfApprove any) (*omap.Map, error) {
	out, err := s.SetSupplierAccess(ctx, a, id, all, suppliers, seller)
	if err != nil {
		return nil, err
	}
	on, ok := selfApprove.(bool)
	sv, can := s.ncc.(selfApproveSaver)
	if !ok || !can {
		return out, nil
	}
	u, err := s.targetUser(ctx, a, id, true)
	if err != nil {
		return nil, err
	}
	if err := sv.SaveSupplierSelfApprove(ctx, jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id")), on); err != nil {
		return nil, nccMigErr(err)
	}
	reqcache.Forget(ctx, nccCacheKey)
	return s.supplierOut(ctx, u)
}

// SetSupplierAccess: đặt giá theo nhà cung cấp của tài khoản id (nhân viên / Admin phụ; admin công ty / super -> 400). all: bool;
// suppliers: mảng tên (null / thiếu = []), lưu đã bỏ khoảng trắng đầu cuối, bỏ lặp. Ai sửa được: như PUT /users/:id/access.
// Người gọi là subadmin chưa được xem mọi nhà cung cấp: chỉ mở được nhà cung cấp trong phạm vi của mình (cái tài khoản đích đang
// có thì giữ được), không bật được "Tất cả" nếu đích chưa có -> 403.
func (s *Service) SetSupplierAccess(ctx context.Context, a *actor.Actor, id string, all, suppliers, seller any) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, true)
	if err != nil {
		return nil, err
	}
	switch roleOf(u) {
	case "super", "admin":
		return nil, apperr.BadRequest(msgNccAdmin)
	}
	ct, vid := jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id"))
	if ct == "" {
		return nil, apperr.BadRequest(msgUserNoCt)
	}
	allB, ok := all.(bool)
	if !ok {
		return nil, apperr.BadRequest(msgNccShape)
	}
	arr, ok := suppliers.([]any)
	if !ok && !jsval.IsNullish(suppliers) {
		return nil, apperr.BadRequest(msgNccShape)
	}
	raw := make([]string, 0, len(arr))
	for _, x := range arr {
		str, ok := x.(string)
		if !ok {
			return nil, apperr.BadRequest(msgNccShape)
		}
		raw = append(raw, str)
	}
	list := nccClean(raw)
	if len(list) > nccMax {
		return nil, apperr.BadRequest(msgNccTooMany)
	}
	sellerB, ok := seller.(bool)
	if !ok && !jsval.IsNullish(seller) {
		return nil, apperr.BadRequest(msgNccShape)
	}
	if !ok { // không gửi supplierAccount: giữ cờ đang lưu
		cur, err := s.nccState(ctx, vid, ct)
		if err != nil {
			return nil, err
		}
		sellerB = cur.seller
	}
	if a.IsSubAdmin() {
		mine, err := s.nccState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
		if err != nil {
			return nil, err
		}
		if !mine.all {
			cur, err := s.nccState(ctx, vid, ct)
			if err != nil {
				return nil, err
			}
			if allB && !cur.all {
				return nil, apperr.Forbidden(msgNccAllExceed)
			}
			for _, x := range list {
				if k := nccNorm(x); !mine.open[k] && !cur.open[k] {
					return nil, apperr.Forbidden(msgNccExceed + nccLabel(x))
				}
			}
		}
	}
	if s.ncc == nil {
		return nil, apperr.New(msgNccMig + apperr.HDMig)
	}
	if err := s.ncc.SaveSupplierScope(ctx, ct, vid, allB, sellerB, list, a.U, s.now()); err != nil {
		return nil, nccMigErr(err)
	}
	reqcache.Forget(ctx, nccCacheKey)
	return s.supplierOut(ctx, u)
}

// nccWithin: a (subadmin) chưa được xem giá mọi nhà cung cấp thì tài khoản đích u không được xem giá nhà cung cấp nào ngoài
// phạm vi của a (kể cả "Tất cả"), không thì 403 msgTargetExceed.
func (s *Service) nccWithin(ctx context.Context, a *actor.Actor, u *omap.Map) error {
	mine, err := s.nccState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
	if err != nil || mine.all {
		return err
	}
	pre := msgTargetExceed + "Giá theo nhà cung cấp > "
	if r := roleOf(u); r == "admin" || r == "super" {
		return apperr.Forbidden(pre + nccAllLabel)
	}
	theirs, err := s.nccState(ctx, jsval.Str(u.Val("id")), jsval.Str(u.Val("cong_ty_id")))
	if err != nil {
		return err
	}
	if theirs.all {
		return apperr.Forbidden(pre + nccAllLabel)
	}
	for _, x := range theirs.list {
		if !mine.open[nccNorm(x)] {
			return apperr.Forbidden(pre + nccLabel(x))
		}
	}
	// u luôn thấy giá sản phẩm do chính u tạo: đăng nhập thay u sẽ thấy giá các nhà cung cấp đó
	name := jsval.Str(u.Val("username"))
	if name == "" || s.ncc == nil {
		return nil
	}
	cts, err := s.nccCompanies(ctx, jsval.Str(u.Val("cong_ty_id")))
	if err != nil {
		return err
	}
	own, err := s.ncc.CreatorSuppliers(ctx, cts, name)
	if err != nil {
		return err
	}
	for _, x := range nccClean(own) {
		if !mine.open[nccNorm(x)] {
			return apperr.Forbidden(pre + nccLabel(x) + " (sản phẩm do " + name + " tạo)")
		}
	}
	return nil
}

// nccCompanies: công ty ct + công ty chính (la_cong_ty_chinh) nếu ct được dùng kho sản phẩm chung (nơi tài khoản của ct đọc được sản phẩm).
func (s *Service) nccCompanies(ctx context.Context, ct string) ([]string, error) {
	if ct == "" {
		return nil, nil
	}
	dz, err := s.ncc.SharedCatalogCompany(ctx, ct)
	if err != nil {
		return nil, err
	}
	if dz == "" {
		return []string{ct}, nil
	}
	return []string{ct, dz}, nil
}

// CreatorNameInUse (contracts.CreatorNameChecker): username đang là người tạo của sản phẩm nào đó (mọi công ty). Tài khoản mới
// mang username này sẽ được coi là người tạo các sản phẩm đó và thấy giá bất kể phạm vi nhà cung cấp.
func (s *Service) CreatorNameInUse(ctx context.Context, username string) (bool, error) {
	if s.ncc == nil {
		return false, nil
	}
	return s.ncc.CreatorNameInUse(ctx, strings.TrimSpace(username))
}

// nccMigErr: chưa chạy migration 0079 -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func nccMigErr(err error) error {
	if thieuBangNcc(err) {
		return apperr.New(msgNccMig + apperr.HDMig)
	}
	return err
}
