package materials

import (
	"context"
	"sort"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.OwnSupplierNamer = (*Service)(nil)

// OwnSupplierNames (N68): nhà cung cấp của chính người gọi, gom như tab Nhà cung cấp (SupplierPage): (a) thương hiệu của sản phẩm
// thuộc công ty của ctx (sản phẩm không có thương hiệu bị bỏ, tab cũng bỏ; không lấy cột nha_cung_cap = nơi mua hàng) + (b) dòng kho
// chung của công ty chính được chỉ định cho tài khoản (DezonShare.OwnProductOf): thương hiệu, trống thì nhà cung cấp (như isOwnRow
// của tab). (a) đọc db_san_pham có lọc công ty tự động (không NoScope); vẫn bỏ dòng có cong_ty_id khác để chắc. Không có công ty ->
// rỗng.
func (s *Service) OwnSupplierNames(ctx context.Context) ([]string, error) {
	ct := tenant.TenantID(ctx)
	if !jsval.Truthy(ct) {
		return []string{}, nil
	}
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "thuong_hieu,cong_ty_id", Order: "id.asc"})
	if err != nil {
		return nil, err
	}
	extra, err := s.ownDezonSupplierNames(ctx)
	if err != nil {
		return nil, err
	}
	return ownSupplierNamesOf(ctx, rows, extra), nil
}

// ownDezonSupplierNames: tên thẻ (thương hiệu, trống thì nhà cung cấp) của dòng kho chung được chỉ định cho tài khoản của ctx.
func (s *Service) ownDezonSupplierNames(ctx context.Context) ([]string, error) {
	if s.share == nil {
		return nil, nil
	}
	sh, err := s.share.ShareOf(ctx)
	if err != nil || sh == nil || len(sh.OwnNcc) == 0 {
		return nil, err
	}
	// như GET /products: chỉ công ty được dùng kho chung (dung_sp_dezon) và không phải chính công ty chính mới có dòng kho Dezon
	main, err := s.spChungID(ctx)
	if err != nil || !jsval.Truthy(main) {
		return nil, err
	}
	// NoScope: kho chung là của công ty chính (khác công ty đang đăng nhập), lọc tường minh theo cong_ty_id; chỉ giữ dòng được chỉ
	// định cho tài khoản (OwnProductOf)
	dz, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "thuong_hieu,nha_cung_cap",
		Filter: database.Eq("cong_ty_id", main), Order: "id.asc", NoScope: true})
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, r := range dz {
		th, ncc := jsval.S(r.Val("thuong_hieu")), jsval.S(r.Val("nha_cung_cap"))
		if !sh.OwnProductOf(th, ncc) {
			continue
		}
		if strings.TrimSpace(th) == "" {
			th = ncc
		}
		out = append(out, th)
	}
	return out, nil
}

// ownSupplierNamesOf: thương hiệu của các dòng sản phẩm của công ty + tên extra (đã chọn sẵn), bỏ trùng (gọn khoảng trắng, không
// phân biệt hoa thường, giữ cách viết gặp trước), xếp A-Z tiếng Việt.
func ownSupplierNamesOf(ctx context.Context, rows []*omap.Map, extra []string) []string {
	ten := []string{}
	for _, r := range rows {
		if !dongChung(ctx, r) {
			ten = append(ten, jsval.S(r.Val("thuong_hieu")))
		}
	}
	ten = append(ten, extra...)
	seen := map[string]bool{}
	out := []string{}
	for _, t := range ten {
		t = strings.Join(strings.Fields(t), " ")
		k := strings.ToLower(t)
		if t == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, t)
	}
	col := collate.New(language.Vietnamese)
	sort.SliceStable(out, func(i, j int) bool { return col.CompareString(out[i], out[j]) < 0 })
	return out
}
