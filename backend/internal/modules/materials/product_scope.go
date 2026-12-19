package materials

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Phạm vi Danh sách sản phẩm theo tài khoản (N60, contracts.ProductScope): nhân viên đặt "own" chỉ thấy sản phẩm của công ty do
// chính mình nhập (nguoi_tao = username), "none" không thấy sản phẩm nào; Dezon = false thì bỏ dòng Kho SP Dezon (spChung).
// Chỉ cắt danh mục (đọc, và ghi lên sản phẩm có sẵn: ngoài phạm vi = như không có, 404); dòng bóc tách trong dự án không đổi,
// tạo sản phẩm mới vẫn theo quyền tab. Không giới hạn (super, admin, Mod, chưa nối, không có dòng) = không chép, không đọc
// database. Đọc phạm vi lỗi -> trả lỗi, không trả danh mục đầy đủ.

// phamVi: phạm vi đang giới hạn của một người xem; nil = không giới hạn.
type phamVi struct {
	mode  string
	dezon bool
	u     string
	ct    string // công ty của phiên: dòng thô của công ty khác = kho chung
}

// phamViCua: phạm vi của a; nil = không giới hạn. Chỉ gọi contract, không đọc database.
func (s *Service) phamViCua(ctx context.Context, a *actor.Actor) (*phamVi, error) {
	if s.scope == nil || a == nil {
		return nil, nil
	}
	p, err := s.scope.ProductScopeOf(ctx, a)
	if err != nil {
		return nil, err
	}
	if !p.Limited() {
		return nil, nil
	}
	return &phamVi{mode: p.Mode, dezon: p.Dezon, u: strings.TrimSpace(a.U), ct: jsval.ToString(jsval.Or(tenant.TenantID(ctx), ""))}, nil
}

// CatalogLimited: danh mục của a bị cắt theo phạm vi (N60). Bootstrap (projects) dùng để biết phải lọc danh mục qua
// VisibleProductsErr cả khi a không bị ẩn số / theo người tạo. Không đọc database.
func (s *Service) CatalogLimited(ctx context.Context, a *actor.Actor) (bool, error) {
	p, err := s.phamViCua(ctx, a)
	return p != nil, err
}

// thay: sản phẩm do nguoiTao tạo (chung = thuộc kho chung Dezon) nằm trong phạm vi.
func (p *phamVi) thay(nguoiTao any, chung bool) bool {
	switch {
	case p == nil:
		return true
	case p.mode == "none":
		return false
	case chung:
		return p.dezon
	case p.mode == "own":
		return p.u != "" && strings.EqualFold(strings.TrimSpace(jsval.S(nguoiTao)), p.u)
	}
	return true
}

// thaySP: sản phẩm dạng prodToObj (danh mục, có cờ spChung).
func (p *phamVi) thaySP(x any) bool {
	if p == nil {
		return true
	}
	m := jsval.AsMap(x)
	return m != nil && p.thay(m.Val("nguoiTao"), m.Val("spChung") == true)
}

// thayDong: dòng thô db_san_pham; dòng không có cong_ty_id coi là của công ty mình.
func (p *phamVi) thayDong(r *omap.Map) bool {
	if p == nil || r == nil {
		return true
	}
	c := jsval.ToString(jsval.Or(r.Val("cong_ty_id"), ""))
	return p.thay(r.Val("nguoi_tao"), c != "" && p.ct != "" && c != p.ct)
}

// locPhamVi: bỏ phần tử ngoài phạm vi. p nil -> trả chính list; có giới hạn -> slice mới (list không bị sửa).
func locPhamVi[T any](p *phamVi, list []T, thay func(T) bool) []T {
	if p == nil {
		return list
	}
	out := make([]T, 0, len(list))
	for _, x := range list {
		if thay(x) {
			out = append(out, x)
		}
	}
	return out
}

// idThay: id các sản phẩm trong danh mục (kèm kho chung) a được thấy theo phạm vi p (p khác nil). Dùng cho combo / biến thể,
// nơi phần tử không mang cờ spChung.
func (s *Service) idThay(ctx context.Context, p *phamVi) (map[string]bool, error) {
	list, err := s.GetProductsCached(ctx)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, x := range list {
		if p.thaySP(x) {
			set[jsval.ToString(jsval.AsMap(x).Val("recordId"))] = true
		}
	}
	return set, nil
}

// locIDPhamVi: bỏ sản phẩm (prodToObj) không có trong idThay. p nil -> trả chính list.
func (s *Service) locIDPhamVi(ctx context.Context, p *phamVi, list []any) ([]any, error) {
	if p == nil || len(list) == 0 {
		return list, nil
	}
	set, err := s.idThay(ctx, p)
	if err != nil {
		return nil, err
	}
	return locPhamVi(p, list, func(x any) bool {
		m := jsval.AsMap(x)
		return m != nil && set[jsval.ToString(m.Val("recordId"))]
	}), nil
}

// ngoaiPhamVi: sản phẩm key (dòng thô của công ty) nằm ngoài phạm vi của a. Không giới hạn -> false, không đọc database;
// không có sản phẩm -> false (để hàm lõi báo lỗi như cũ).
func (s *Service) ngoaiPhamVi(ctx context.Context, a *actor.Actor, key any) (bool, error) {
	p, err := s.phamViCua(ctx, a)
	if err != nil || p == nil {
		return false, err
	}
	cur, err := s.GetDbProduct(ctx, key)
	if err != nil || cur == nil {
		return false, err
	}
	return !p.thayDong(cur), nil
}

// chanSuaPhamVi: ghi lên sản phẩm key ngoài phạm vi -> 404 như không có sản phẩm.
func (s *Service) chanSuaPhamVi(ctx context.Context, a *actor.Actor, key any) error {
	ngoai, err := s.ngoaiPhamVi(ctx, a, key)
	if err != nil {
		return err
	}
	if ngoai {
		return apperr.NotFound(loiKhongThaySP)
	}
	return nil
}

// chanLuuPhamVi: lưu (form Nhập dữ liệu, nhập hàng loạt, lưu dòng thành sản phẩm) trúng sản phẩm đang có ngoài phạm vi -> không
// cập nhật. Tạo mới không bị chặn.
func (s *Service) chanLuuPhamVi(ctx context.Context, a *actor.Actor, data *omap.Map) error {
	if a == nil {
		a = actor.From(ctx)
	}
	p, err := s.phamViCua(ctx, a)
	if err != nil || p == nil || data == nil {
		return err
	}
	cur, err := s.dongTrung(ctx, data)
	if err != nil {
		return err
	}
	if cur != nil && !p.thayDong(cur) {
		return apperr.Forbidden(loiTrungDongAn)
	}
	return nil
}

// chanYeuCauXoaPhamVi: yêu cầu xoá có sản phẩm ngoài phạm vi -> 404 (cùng câu của chanYeuCauXoa).
func (s *Service) chanYeuCauXoaPhamVi(ctx context.Context, a *actor.Actor, list []any) error {
	p, err := s.phamViCua(ctx, a)
	if err != nil || p == nil {
		return err
	}
	for _, x := range list {
		it := jsval.AsMap(x)
		cur, err := s.GetDbProduct(ctx, jsval.Or(it.Val("id"), it.Val("maSP")))
		if err != nil {
			return err
		}
		if cur == nil || !p.thayDong(cur) {
			return apperr.NotFound("Không tìm thấy sản phẩm " + jsval.S(it.Val("maSP")) + " để yêu cầu xoá. Tải lại trang rồi thử lại.")
		}
		it.Set("id", jsval.ToString(cur.Val("id"))) // duyệt xoá đúng dòng vừa kiểm, không xoá theo mã
	}
	return nil
}

// chanComboPhamVi: đặt combo khi bị giới hạn - sản phẩm đi kèm gửi lên phải trong phạm vi (404 như id lạ); combo đang có sản
// phẩm ngoài phạm vi (giao diện không thấy nên ghi đè sẽ xoá mất) -> 403.
func (s *Service) chanComboPhamVi(ctx context.Context, a *actor.Actor, key, items any) error {
	p, err := s.phamViCua(ctx, a)
	if err != nil || p == nil {
		return err
	}
	set, err := s.idThay(ctx, p)
	if err != nil {
		return err
	}
	for _, it := range jsval.AsArray(items) {
		if id := jsval.AsMap(it).Val("id"); jsval.Truthy(id) && !set[jsval.ToString(id)] {
			return apperr.NotFound(loiComboLa)
		}
	}
	cu, err := s.GetCombo(ctx, key)
	if err != nil {
		return err
	}
	for _, x := range cu {
		if !set[jsval.ToString(jsval.AsMap(x).Val("recordId"))] {
			return apperr.Forbidden("Combo có sản phẩm bạn không được xem nên không sửa được")
		}
	}
	return nil
}

// chanBienThePhamVi: gom / bỏ biến thể khi bị giới hạn - sản phẩm ids gửi lên ngoài phạm vi -> 404; nhóm đang có sản phẩm ngoài
// phạm vi -> 403 (như thương hiệu mức "Ẩn").
func (s *Service) chanBienThePhamVi(ctx context.Context, a *actor.Actor, cur *omap.Map, cu string, list []any) error {
	p, err := s.phamViCua(ctx, a)
	if err != nil || p == nil || cur == nil {
		return err
	}
	if !p.thayDong(cur) {
		return apperr.NotFound(loiKhongThaySP)
	}
	if len(list) > 0 {
		rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: "id=in.(" + joinIDs(list) + ")"})
		if err != nil {
			return err
		}
		thay := map[string]bool{}
		for _, r := range rows {
			if p.thayDong(r) {
				thay[jsval.ToString(r.Val("id"))] = true
			}
		}
		for _, id := range list {
			if !thay[jsval.ToString(id)] {
				return apperr.NotFound(loiKhongThaySP)
			}
		}
	}
	if cu != "" {
		rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("nhom_bt", cu)})
		if err != nil {
			return err
		}
		for _, r := range rows {
			if !p.thayDong(r) {
				return apperr.Forbidden("Nhóm biến thể có sản phẩm bạn không được xem nên không gom / bỏ biến thể được")
			}
		}
	}
	return nil
}

// lichSuThay: lịch sử theo mã ma được xem khi bị giới hạn: mọi sản phẩm của công ty mang mã này đều trong phạm vi và có ít nhất
// một sản phẩm (lịch sử gộp theo mã, không tách được theo sản phẩm).
func (s *Service) lichSuThay(ctx context.Context, p *phamVi, ma any) (bool, error) {
	m := jsval.Trim(jsval.S(ma))
	if p == nil {
		return true, nil
	}
	if m == "" || p.mode == "none" || s.whoColMissing.Load() { // thiếu cột người tạo: không biết ai nhập -> đóng
		return false, nil
	}
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "nguoi_tao", Filter: database.Eq("ma_sp", m)})
	if err != nil {
		return false, err
	}
	for _, r := range rows {
		if !p.thayDong(r) {
			return false, nil
		}
	}
	return len(rows) > 0, nil
}
