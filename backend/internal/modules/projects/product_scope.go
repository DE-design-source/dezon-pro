package projects

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// catalogLimiter (materials, tuỳ chọn): danh mục sản phẩm của a bị giới hạn theo phạm vi tài khoản (N60).
type catalogLimiter interface {
	CatalogLimited(ctx context.Context, a *actor.Actor) (bool, error)
}

// catLimited: a bị giới hạn phạm vi danh mục sản phẩm; bộ đọc không cài phần này -> false. Lỗi đọc phạm vi trả nguyên.
func (s *Service) catLimited(ctx context.Context, a *actor.Actor) (bool, error) {
	if v, ok := s.catalog.(catalogLimiter); ok && a != nil {
		return v.CatalogLimited(ctx, a)
	}
	return false, nil
}

// cutCatalog: chỉ cắt khoá products (và dựng lại catSheets) của bootstrap theo phạm vi; dòng bóc tách giữ nguyên.
func (s *Service) cutCatalog(ctx context.Context, a *actor.Actor, out *omap.Map) (*omap.Map, error) {
	v, ok := s.catalog.(productViewerErr)
	if !ok {
		return out.Set("products", []any{}).Set("catSheets", getCatalogSheetsFrom([]any{})), nil
	}
	src := jsval.AsArray(out.Val("products"))
	list := make([]*omap.Map, len(src))
	for i, p := range src {
		list[i] = jsval.AsMap(p)
	}
	list, err := v.VisibleProductsErr(ctx, a, list)
	if err != nil {
		return nil, err
	}
	res := make([]any, len(list))
	for i, p := range list {
		res[i] = p
	}
	return out.Set("products", res).Set("catSheets", getCatalogSheetsFrom(res)), nil
}
