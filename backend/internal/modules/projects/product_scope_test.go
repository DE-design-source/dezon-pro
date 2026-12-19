package projects

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// scopeCatalog: danh mục giả bị giới hạn phạm vi (N60): chỉ giữ sản phẩm do c tạo.
type scopeCatalog struct {
	stubCatalog
	lim    bool
	limErr error
}

func (c *scopeCatalog) CatalogLimited(context.Context, *actor.Actor) (bool, error) {
	return c.lim, c.limErr
}

func (c *scopeCatalog) VisibleProductsErr(_ context.Context, _ *actor.Actor, list []*omap.Map) ([]*omap.Map, error) {
	if !c.lim {
		return list, nil
	}
	out := []*omap.Map{}
	for _, p := range list {
		if p.Val("nguoiTao") == "c" {
			out = append(out, p)
		}
	}
	return out, nil
}

// TestProductScopeBootstrap: nhân viên chỉ bị giới hạn phạm vi danh mục (không ẩn số, không luật hạng mục / người tạo):
// bootstrap vẫn cắt khoá products + catSheets, dòng bóc tách giữ nguyên.
func TestProductScopeBootstrap(t *testing.T) {
	lines := []any{omap.Of("lineId", "1", "maSP", "M1", "donGiaVon", 7.0)}
	run := func(cat *scopeCatalog) (*omap.Map, error) {
		cat.products = owProducts(t)
		s := New(Deps{Repo: &fakeRepo{}, Catalog: cat, Lines: &stubLines{lines: lines}, Access: ownAccess{itemAccess: itemAccess{tabs: "*"}}})
		return s.BootstrapFor(context.Background(), kdStaff(), "DA")
	}
	r, err := run(&scopeCatalog{lim: true})
	if err != nil {
		t.Fatal(err)
	}
	j := mustJSON(t, r)
	if strings.Contains(j, `"recordId":"p1"`) || strings.Contains(j, `"recordId":"p3"`) || !strings.Contains(j, `"recordId":"p2"`) {
		t.Errorf("danh mục chưa cắt theo phạm vi:\n%s", j)
	}
	for _, want := range []string{`"catSheets":["B"]`, `"lines":[{"lineId":"1","maSP":"M1","donGiaVon":7}]`} {
		if !strings.Contains(j, want) {
			t.Errorf("thiếu %s\n%s", want, j)
		}
	}
	// không giới hạn: y như cũ
	if r, err := run(&scopeCatalog{}); err != nil || !strings.Contains(mustJSON(t, r), `"recordId":"p1"`) {
		t.Errorf("không giới hạn phải giữ đủ danh mục: %v", err)
	}
	// đọc phạm vi lỗi: báo lỗi, không trả danh mục đầy đủ
	if _, err := run(&scopeCatalog{limErr: errors.New("hỏng")}); err == nil {
		t.Error("lỗi đọc phạm vi phải báo lỗi")
	}
}
