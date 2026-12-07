package materials

import (
	"context"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// RA7: SetBienThe gọi trên CHÍNH sản phẩm của B (key = B). Trước đây chanBienTheChu bỏ qua cur nên người bị bỏ xem mục của B
// vẫn gom / giải tán nhóm, ghi nhom_bt lên sản phẩm của B.
func TestRA7BienTheKeyCuaB(t *testing.T) {
	_, _, _, ctx := itemSvc(itemAccess{})
	xem := map[string]map[string]bool{"b": tap("dvt/view")}
	loiXem := "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không gom / bỏ biến thể được"
	ngoai := spB.Clone().Set("nhom_bt", nil)
	for _, c := range []struct {
		ten  string
		rows []*omap.Map
		ids  []any
	}{
		{"key=B (chưa nhóm), gom sản phẩm của A", []*omap.Map{ngoai, spA.Clone().Set("nhom_bt", nil)}, []any{"8"}},
		{"key=B (nhóm với A), giải tán nhóm", []*omap.Map{spB, spA}, []any{}},
	} {
		s, r := btSvc(xem, c.rows...)
		_, err := s.SetBienTheGated(ctx, itemActor, "7", c.ids)
		if err == nil || err.Error() != loiXem || len(r.va) > 0 {
			t.Errorf("%s: err=%v ghi=%d, muốn 403 %q và không ghi", c.ten, err, len(r.va), loiXem)
		}
	}
	// Không có luật / luật không bỏ mục nào của B: vẫn gom được trên sản phẩm của B.
	for _, luat := range []map[string]map[string]bool{nil, {"b": tap("combo/edit")}} {
		s, r := btSvc(luat, ngoai, spA.Clone().Set("nhom_bt", nil))
		if _, err := s.SetBienTheGated(ctx, itemActor, "7", []any{"8"}); err != nil || len(r.va) == 0 {
			t.Errorf("luật %v: err=%v ghi=%d, muốn ghi được", luat, err, len(r.va))
		}
	}
}

// limRepo: như suaRepo nhưng áp Limit như database thật (0 = không giới hạn).
type limRepo struct{ *suaRepo }

func (r limRepo) Select(ctx context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	out, err := r.suaRepo.Select(ctx, table, opt...)
	if err == nil && len(opt) > 0 && opt[0].Limit > 0 && len(out) > opt[0].Limit {
		out = out[:opt[0].Limit]
	}
	return out, err
}

// RA7: nhóm biến thể hơn 200 sản phẩm, sản phẩm của B nằm sau dòng thứ 200 -> vẫn phải bị kiểm (trước đây Limit 200 bỏ sót).
func TestRA7BienTheNhomLon(t *testing.T) {
	_, _, _, ctx := itemSvc(itemAccess{})
	rows := []*omap.Map{spA.Clone().Set("nhom_bt", "BT")}
	for i := 0; i < 250; i++ {
		rows = append(rows, spA.Clone().Set("id", float64(100+i)).Set("ma_sp", "A-x"))
	}
	rows = append(rows, spB.Clone().Set("id", 999.0))
	s, r := btSvc(map[string]map[string]bool{"b": tap("dvt/view")}, rows...)
	s.repo = limRepo{r}
	_, err := s.SetBienTheGated(ctx, itemActor, "8", []any{})
	loi := "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không gom / bỏ biến thể được"
	if err == nil || err.Error() != loi || len(r.va) > 0 {
		t.Errorf("err=%v ghi=%d, muốn 403 %q và không ghi", err, len(r.va), loi)
	}
}
