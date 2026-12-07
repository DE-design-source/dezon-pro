package estimates

// Quyền theo người tạo (chủ dữ liệu, module access - bảng access_owner_grants), chỉ bản Go: quản trị viên bỏ quyền Xem / Sửa từng
// mục (tab sanpham của catalog.json) của người xem trên công tác do một tài khoản khác tạo (nguoi_tao = username).
//   - đọc (CtListFor, kết quả ghi, xuất /work-items/export): khoá bị bỏ xem giữ chỗ, số -> 0, chuỗi -> "", thêm khoá cuối
//     "_an" = các khoá đã ẩn; lịch sử bỏ dòng của các cột đó. Lỗi đọc quyền trả lỗi (không gửi 0).
//   - ghi (CtUpdateGated): khoá bị bỏ xem bị bỏ khỏi bản vá (giữ giá trị đang lưu); chỉ bị bỏ sửa mà đổi giá trị -> 403.
//     Thêm công tác: người tạo là chính người gửi, không có luật (chủ khác người xem).
//   - bị bỏ xem ít nhất 1 mục với chủ công tác: không xoá (CtDeleteGated), không đổi định danh (dinhDanhCT: bóc tách / Phần thô /
//     mua hàng tra công tác nguồn theo các cột này; mất nguồn thì dòng hết bị ẩn) -> 403. Đường đọc thêm khoá cuối "_khoa"
//     (sau "_an") = khoá không sửa được (định danh + mục bị bỏ sửa, trừ khoá đã ẩn) để giao diện khoá ô.
// Chỉ các mục có cột thật ở công tác; hang_muc (Dòng sản phẩm) xếp công tác vào đề mục nên không đặt rỗng.
// Không có luật nào (contracts.OwnerRulesOf = nil): y như cũ, không đọc thêm database.

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// chuTab: tab của danh mục quyền chứa mục theo chủ.
const chuTab = "sanpham"

// chuFields: mục (tab sanpham) <-> khoá ctToObj, cột, nhãn; xem = mục bỏ xem khác cũng ẩn khoá (mkPct cùng Đơn giá suy ra Giá đại lý
// và ngược lại). Thứ tự theo ctToObj (thứ tự của "_an").
var chuFields = []struct {
	item, key, col, nhan, xem string
	num                       bool
}{
	{"dvt", "dvt", "dvt", "Đơn vị tính", "", false},
	{"nha_cung_cap", "ncc", "nha_cung_cap", "Nhà cung cấp / nhà thầu", "", false},
	{"ptDgnt", "dgnt", "don_gia_nha_thau", "Đơn giá (nhà thầu)", "", true},
	{"ptDg", "dg", "don_gia", "Đơn giá", "", true},
	{"ghi_chu", "gc", "ghi_chu", "Ghi chú", "", false},
	{"thumb", "hinhAnh", "hinh_anh", "Hình ảnh", "", false},
	{"thongSo", "thongSo", "thong_so", "Thông số kỹ thuật", "", false},
	{"taiLieu", "linkTaiLieu", "link_tai_lieu", "Tài liệu", "", false},
	{"ma_sp", "maSP", "ma_sp", "Mã sản phẩm", "", false},
	{"ptDgnt", "giaNCC", "gia_cost", "Giá cost nhà thầu", "", true},
	{"ptDgnt", "ckNT", "ck_nha_thau_pct", "Chiết khấu nhà thầu", "", true},
	{"ptDgnt", "mkPct", "ln_muc_tieu_pct", "Lợi nhuận / giá vốn mục tiêu", "ptDg", true},
	{"ptDg", "ckKH", "ck_khach_pct", "Chiết khấu khách hàng", "", true},
}

// chuRules: luật theo chủ của a ở QS; nil = không giới hạn. Lỗi đọc quyền trả nguyên.
func (s *Service) chuRules(ctx context.Context, a *actor.Actor) (contracts.OwnerRules, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	return contracts.OwnerRulesOf(s.access, ctx, a, "qs")
}

// chuAn: chỉ số (trong chuFields) của khoá bị bỏ xem trên công tác do owner tạo; nil = không ẩn gì.
func chuAn(r contracts.OwnerRules, owner string) []int {
	if r == nil || owner == "" || !r.Has(owner) {
		return nil
	}
	var out []int
	for i, f := range chuFields {
		if r.Denied(chuTab, owner, f.item, "view") || f.xem != "" && r.Denied(chuTab, owner, f.xem, "view") {
			out = append(out, i)
		}
	}
	return out
}

// chuCat: đặt rỗng khoá bị ẩn theo chủ của các object ctToObj vừa dựng (sửa tại chỗ như boDgnt) + "_an".
func chuCat(r contracts.OwnerRules, rows []any) {
	if r == nil {
		return
	}
	for _, x := range rows {
		m := jsval.AsMap(x)
		if m == nil {
			continue
		}
		owner := jsval.S(m.Val("nguoiTao"))
		an := chuAn(r, owner)
		khoa := chuKhoa(r, owner, an)
		if an == nil {
			if khoa != nil {
				m.Set("_khoa", khoa)
			}
			continue
		}
		keys := make([]any, len(an))
		for j, i := range an {
			f := chuFields[i]
			keys[j] = f.key
			if !m.Has(f.key) {
				continue
			}
			if f.num {
				m.Set(f.key, 0.0)
			} else {
				m.Set(f.key, "")
			}
		}
		m.Set("_an", keys)
		if khoa != nil {
			m.Set("_khoa", khoa)
		}
	}
}

// dinhDanhCT: khoá ctToObj <-> cột mà takeoff / projects / purchasing dùng để tìm công tác nguồn của dòng (tên + đơn vị, mã sản
// phẩm, loại + hạng mục của đề mục Phần thô). Thứ tự theo ctToObj.
var dinhDanhCT = []struct{ key, col string }{{"loai", "loai"}, {"hangMuc", "hang_muc"}, {"ten", "ten"}, {"dvt", "dvt"}, {"maSP", "ma_sp"}}

// chuKhoa: khoá "_khoa" của công tác do owner tạo: định danh (khi bị bỏ xem ít nhất 1 mục) rồi mục bị bỏ sửa (thứ tự chuFields),
// bỏ khoá đã ẩn (an = chuAn). nil = không khoá gì.
func chuKhoa(r contracts.OwnerRules, owner string, an []int) []any {
	if r == nil || owner == "" || !r.Has(owner) {
		return nil
	}
	co := map[string]bool{}
	for _, i := range an {
		co[chuFields[i].key] = true
	}
	var out []any
	them := func(k string) {
		if !co[k] {
			co[k] = true
			out = append(out, k)
		}
	}
	if an != nil {
		for _, d := range dinhDanhCT {
			them(d.key)
		}
	}
	for _, f := range chuFields {
		if r.Denied(chuTab, owner, f.item, "edit") {
			them(f.key)
		}
	}
	return out
}

func khongXoaDoiTen(owner string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền xem đủ công tác do " + owner + " tạo nên không xoá / đổi tên được")
}

// ddNorm: so định danh như các module tra nguồn (chữ thường, bỏ khoảng trắng hai đầu).
func ddNorm(v any) string { return strings.ToLower(jsval.Trim(jsval.S(v))) }

// doiDinhDanh: bản vá pm đổi định danh (dinhDanhCT, trừ khoá đã ẩn - bị bỏ khỏi bản vá) của công tác cur. So giá trị sẽ ghi
// (ctToRow) với giá trị đang lưu; tên so cả nguyên chuỗi lẫn dòng đầu (takeoff / purchasing chỉ lấy dòng đầu).
func doiDinhDanh(pm, cur *omap.Map, an map[string]bool) (bool, error) {
	full, err := ctToRow(pm)
	if err != nil {
		return false, err
	}
	for _, d := range dinhDanhCT {
		if !pm.Has(d.key) || an[d.key] {
			continue
		}
		a, b := full.Val(d.col), cur.Val(d.col)
		if d.col == "loai" {
			a, b = sOr(a, "kt_chitiet"), sOr(b, "kt_chitiet")
		}
		if ddNorm(a) != ddNorm(b) {
			return true, nil
		}
		if d.col == "ten" && ddNorm(strings.SplitN(jsval.S(a), "\n", 2)[0]) != ddNorm(strings.SplitN(jsval.S(b), "\n", 2)[0]) {
			return true, nil
		}
	}
	return false, nil
}

// chanXoaCT: 403 khi người có luật bị bỏ xem ít nhất 1 mục trên chủ của một công tác trong ids (kiểm hết trước khi xoá công tác
// nào). Lỗi đọc công tác trả nguyên; công tác không có để hàm lõi báo.
func (s *Service) chanXoaCT(ctx context.Context, rules contracts.OwnerRules, ids any) error {
	if rules == nil {
		return nil
	}
	for _, id := range idList(ids) {
		cur, err := s.repo.GetCongTac(ctx, id)
		if err != nil {
			return err
		}
		if cur == nil {
			continue
		}
		if owner := jsval.S(cur.Val("nguoi_tao")); chuAn(rules, owner) != nil {
			return khongXoaDoiTen(owner)
		}
	}
	return nil
}

// chuLichSu: bỏ dòng lịch sử (field = nhãn hoặc tên cột) của cột bị ẩn theo chủ của công tác id; công tác không còn -> bỏ mọi cột
// theo chủ. Không có luật -> r nguyên vẹn.
func (s *Service) chuLichSu(ctx context.Context, rules contracts.OwnerRules, id any, r []any) ([]any, error) {
	if rules == nil || len(r) == 0 {
		return r, nil
	}
	cur, err := s.repo.GetCongTac(ctx, id)
	if err != nil {
		return r, err
	}
	var an []int
	if cur == nil { // công tác đã xoá (lịch sử không có FK): không biết chủ -> bỏ mọi cột theo chủ
		for i := range chuFields {
			an = append(an, i)
		}
	} else if an = chuAn(rules, jsval.S(cur.Val("nguoi_tao"))); an == nil {
		return r, nil
	}
	bo := map[any]bool{}
	for _, i := range an {
		c := chuFields[i].col
		bo[c], bo[ctFieldLbl[c]] = true, true
	}
	out := []any{}
	for _, h := range r {
		if !bo[jsval.AsMap(h).Val("field")] {
			out = append(out, h)
		}
	}
	return out, nil
}

func chuKhongSua(nhan, owner string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền sửa " + nhan + " của sản phẩm do " + owner + " tạo")
}

// chuPatch: bản vá của CtUpdateGated sau quyền theo chủ của công tác id. Bỏ xem -> bỏ khoá; chỉ bỏ sửa: đổi giá trị -> 403, gửi lại
// giá trị đang lưu (form gửi đủ ô) -> bỏ khoá. Không vướng gì -> chính patch.
func (s *Service) chuPatch(ctx context.Context, rules contracts.OwnerRules, id, patch any) (any, error) {
	pm := jsval.AsMap(patch)
	if rules == nil || pm == nil {
		return patch, nil
	}
	co := false
	for _, f := range chuFields {
		co = co || pm.Has(f.key)
	}
	for _, d := range dinhDanhCT {
		co = co || pm.Has(d.key)
	}
	if !co {
		return patch, nil
	}
	cur, err := s.repo.GetCongTac(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur == nil { // không có công tác: để hàm lõi báo lỗi
		return patch, nil
	}
	owner := jsval.S(cur.Val("nguoi_tao"))
	an, anKey := map[int]bool{}, map[string]bool{}
	for _, i := range chuAn(rules, owner) {
		an[i], anKey[chuFields[i].key] = true, true
	}
	if len(an) > 0 {
		doi, err := doiDinhDanh(pm, cur, anKey)
		if err != nil {
			return nil, err
		}
		if doi {
			return nil, khongXoaDoiTen(owner)
		}
	}
	var out *omap.Map
	for i, f := range chuFields {
		if !pm.Has(f.key) {
			continue
		}
		if !an[i] && !rules.Denied(chuTab, owner, f.item, "edit") {
			continue
		}
		if !an[i] && !chuGiong(pm.Val(f.key), cur.Val(f.col), f.num) {
			return nil, chuKhongSua(f.nhan, owner)
		}
		if out == nil {
			out = pm.Clone()
		}
		out.Delete(f.key)
	}
	if out == nil {
		return patch, nil
	}
	return out, nil
}

func chuGiong(a, b any, num bool) bool {
	if num {
		return qscore.N(a) == qscore.N(b)
	}
	return jsval.Trim(jsval.S(a)) == jsval.Trim(jsval.S(b))
}
