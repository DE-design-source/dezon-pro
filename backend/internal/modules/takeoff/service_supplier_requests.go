package takeoff

// Nhà cung cấp xin thêm nhà cung cấp vào dự án được chia sẻ (chỉ bản Go, N68, migration 0109: cột loai = kind của
// yeu_cau_ghi_danh). Công ty loại nhà cung cấp đang xem dự án Dezon được chia sẻ / dự án chung của công ty khác không ghi thẳng
// được nccThem của dự án: mỗi tên là 1 phiếu loại "ncc" chờ super duyệt (cùng bảng, cùng đường duyệt với phiếu ghi danh sản phẩm
// N67). Duyệt = AddProjectSupplier (projects) dưới ngữ cảnh công ty sở hữu dự án. Phiếu "ncc": ma_sp = tên viết thường, gọn khoảng
// trắng (khoá trùng); ten_sp = tên như gõ; thuong_hieu = ""; so_luong = 1; san_pham = {ten}.
// Chỉ xin thêm được nhà cung cấp CỦA CHÍNH MÌNH (ownSupplierNames, BR-17): các thẻ ở tab Nhà cung cấp của người gọi (OwnSuppliers,
// materials: thương hiệu sản phẩm thuộc công ty + thương hiệu của dòng kho Dezon được chỉ định cho tài khoản). Tên lưu = tên hiển
// thị trong danh sách đó.

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const (
	gdKindSp  = "sp"
	gdKindNcc = "ncc"
	nccTenMax = 200

	msgNccChiNcc   = "Chỉ tài khoản nhà cung cấp gửi được yêu cầu thêm nhà cung cấp vào dự án Dezon"
	msgNccKhongCan = "Dự án này không cần duyệt, thêm trực tiếp"
	msgNccNhapTen  = "Nhập tên nhà cung cấp"
	msgNccTenDai   = "Tên nhà cung cấp tối đa 200 ký tự"
	msgNccDaCo     = "Nhà cung cấp đã có trong dự án"
	msgNccTrung    = "Nhà cung cấp này đã gửi duyệt, đang chờ duyệt"
	msgNccChuaNoi  = "Chưa sẵn sàng thêm nhà cung cấp"
	msgNccNgoai    = "Chỉ thêm được nhà cung cấp của công ty bạn"
)

// SetProjectSuppliers: nối kho nhà cung cấp của dự án (projects dựng sau takeoff trong routes.go).
func (s *Service) SetProjectSuppliers(w contracts.ProjectSupplierWriter) { s.suppliers = w }

// gdKindOf: loại phiếu; trống (phiếu trước migration 0109) = "sp".
func gdKindOf(r *omap.Map) string {
	if k := jsval.S(r.Val("loai")); k != "" {
		return k
	}
	return gdKindSp
}

// nccThemVisible: người xem có được trả nccThem của dự án không (như shareKeyOK của projects: dự án chung luôn trả, dự án Dezon cần phần "boc").
func nccThemVisible(sh *contracts.DezonShare) bool { return sh != nil && (sh.Peer || sh.Part("boc")) }

// nccKey: khoá trùng của tên nhà cung cấp: viết thường, gọn khoảng trắng.
func nccKey(ten string) string { return strings.ToLower(strings.Join(strings.Fields(ten), " ")) }

// ownKey: khoá so tên nhà cung cấp của mình: NFC, gọn khoảng trắng, viết thường.
func ownKey(ten string) string { return nccKey(norm.NFC.String(ten)) }

// ownSupplierNames: nhà cung cấp của chính người gọi = các thẻ ở tab Nhà cung cấp (OwnSuppliers, materials; nil = không có). Lỗi
// đọc trả lên. Bỏ trùng theo ownKey, giữ tên gặp đầu tiên (đã gọn khoảng trắng), xếp A-Z tiếng Việt. ctx là ngữ cảnh công ty của
// phiên (trước khi đổi sang công ty sở hữu dự án).
func (s *Service) ownSupplierNames(ctx context.Context, _ *actor.Actor) ([]string, error) {
	var list []string
	if s.ownSup != nil {
		l, err := s.ownSup.OwnSupplierNames(ctx)
		if err != nil {
			return nil, err
		}
		list = l
	}
	seen := map[string]bool{}
	out := []string{}
	for _, n := range list {
		n = strings.Join(strings.Fields(n), " ")
		k := ownKey(n)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, n)
	}
	collate.New(language.Vietnamese).SortStrings(out)
	return out, nil
}

// SupplierOptions: tên nhà cung cấp người gọi được xin thêm vào dự án được chia sẻ -> {names}; công ty không phải nhà cung cấp -> [].
func (s *Service) SupplierOptions(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	names := []any{}
	ncc, err := s.isNcc(ctx)
	if err != nil {
		return nil, err
	}
	if ncc {
		l, err := s.ownSupplierNames(ctx, a)
		if err != nil {
			return nil, err
		}
		for _, n := range l {
			names = append(names, n)
		}
	}
	return omap.Of("names", names), nil
}

// SupplierRequestFor: nhà cung cấp gửi phiếu thêm nhà cung cấp tenV vào dự án được chia sẻ maDA.
func (s *Service) SupplierRequestFor(ctx context.Context, a *actor.Actor, maDA, tenV any) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ncc, err := s.isNcc(ctx)
	if err != nil {
		return nil, err
	}
	if !ncc {
		return nil, apperr.Forbidden(msgNccChiNcc)
	}
	ma := jsval.Trim(jsval.S(maDA))
	if s.opener == nil {
		return nil, apperr.E(503, msgNccChuaNoi)
	}
	ctx2, sh, shared, err := s.openShared(ctx, a, ma)
	if err != nil {
		return nil, err
	}
	if !shared || sh == nil || !jsval.Truthy(sh.MainID) {
		return nil, apperr.BadRequest(msgNccKhongCan)
	}
	ten := strings.TrimSpace(jsval.S(tenV))
	if ten == "" {
		return nil, apperr.BadRequest(msgNccNhapTen)
	}
	if utf8.RuneCountInString(ten) > nccTenMax {
		return nil, apperr.BadRequest(msgNccTenDai)
	}
	own, err := s.ownSupplierNames(ctx, a)
	if err != nil {
		return nil, err
	}
	k0, hit := ownKey(ten), false
	for _, n := range own {
		if ownKey(n) == k0 {
			ten, hit = n, true
			break
		}
	}
	if !hit {
		return nil, apperr.Forbidden(msgNccNgoai)
	}
	if s.enroll == nil {
		return nil, apperr.E(503, msgGdChuaNoiDB)
	}
	if s.suppliers == nil {
		return nil, apperr.E(503, msgNccChuaNoi)
	}
	key := nccKey(ten)
	// người xem không thấy nccThem (shareKeyOK) thì không kiểm trùng tên, để không dò được tên; khi duyệt projects vẫn chống trùng
	if nccThemVisible(sh) {
		names, err := s.suppliers.ProjectSupplierNames(ctx2, ma)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			if nccKey(n) == key {
				return nil, apperr.E(409, msgNccDaCo)
			}
		}
	}
	dup, err := s.enroll.PendingEnroll(ctx, gdKindNcc, ma, key)
	if err != nil {
		return nil, gdErr(err)
	}
	if dup {
		return nil, apperr.E(409, msgNccTrung)
	}
	who := s.tenNguoiGd(ctx, a)
	now := jsval.NowISO()
	row := omap.Of("ma_du_an", ma, "cong_ty_du_an_id", sh.MainID, "loai", gdKindNcc, "ma_sp", key, "ten_sp", ten, "thuong_hieu", "",
		"so_luong", 1.0, "san_pham", omap.Of("ten", ten), "nguoi_gui_id", a.UID, "nguoi_gui_ten", who, "trang_thai", "pending",
		"created_at", now, "updated_at", now)
	r, err := s.enroll.InsertEnroll(ctx, row)
	if err != nil {
		if database.CodeOf(err) == "23505" { // 2 lần gửi cùng lúc: chỉ mục duy nhất của phiếu đang chờ
			return nil, apperr.E(409, msgNccTrung)
		}
		return nil, gdErr(err)
	}
	if r == nil {
		r = row
	}
	cty := s.gdCompanyName(ctx, tenant.TenantID(ctx))
	tenDA := s.gdProjectName(ctx2, ma)
	s.gdBaoSuperMsg(ctx, a, r.Val("id"), "Yêu cầu thêm nhà cung cấp vào dự án", gdWho(who, cty)+" gửi duyệt thêm nhà cung cấp "+
		ten+" vào dự án "+gdTen(tenDA, ma)+", vào Cài đặt > QS PRO > Yêu cầu để duyệt.")
	return omap.Of("request", gdOut(r, cty, tenDA, lineHide{})), nil
}

// nccBaoNguoiGui: báo người gửi phiếu thêm nhà cung cấp kết quả duyệt (da = "Tên dự án (mã)").
func (s *Service) nccBaoNguoiGui(ctx context.Context, r *omap.Map, ten, da string, approve bool, lyDo string) {
	if approve {
		s.notifier.Notify(ctx, r.Val("nguoi_gui_id"), kindGdDuyet, "Thêm nhà cung cấp đã được duyệt",
			"Nhà cung cấp "+ten+" đã được thêm vào dự án "+da, r.Val("id"))
		return
	}
	s.notifier.Notify(ctx, r.Val("nguoi_gui_id"), kindGdTuChoi, "Thêm nhà cung cấp bị từ chối",
		"Nhà cung cấp "+ten+" không được duyệt thêm vào dự án "+da+": "+lyDo, r.Val("id"))
}
