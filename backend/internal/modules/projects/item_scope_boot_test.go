package projects

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// errAccess: đọc quyền lỗi.
type errAccess struct{ itemAccess }

func (errAccess) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return false, errors.New("đọc quyền hỏng")
}

// Bootstrap theo quyền xem (item_scope_boot.go): không xem được tab QS nào -> mảng rỗng, đủ khoá đúng thứ tự, không đọc danh mục /
// dòng; xem được 1 tab cần dữ liệu -> có; tab chỉ cần dự án (Danh sách dự án) -> không có danh mục; admin, super -> có; lỗi quyền -> lỗi.
func TestBootstrapViewGate(t *testing.T) {
	const empty = `{"projects":[],"products":[],"lines":[],"catSheets":[],"sheetCols":[]}`
	g := func(tab string, acts ...any) *omap.Map { return omap.Of("qs", omap.Of(tab, acts)) }
	staff := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	admin := &actor.Actor{UID: "u", U: "ad", R: "admin", CT: "ct"}
	super := &actor.Actor{UID: "u", U: "sp", R: "super"}
	mk := func(acc contracts.AccessChecker) (*Service, *stubCatalog, *stubLines) {
		cat := &stubCatalog{products: []any{omap.Of("ma", "M", "nhom", "A")}}
		ln := &stubLines{lines: []any{omap.Of("lineId", "1")}}
		f := &fakeRepo{ret: omap.Of("ListProjects", []any{omap.Of("ma_da", "DA", "ten", "Dự án A")})}
		return New(Deps{Repo: f, Catalog: cat, Lines: ln, Access: acc}), cat, ln
	}
	for _, c := range []struct {
		name       string
		acc        contracts.AccessChecker
		a          *actor.Actor
		proj, prod bool
	}{
		{"nhân viên cũ chỉ Kinh doanh", legacyAccess{perms: "kinhdoanh"}, staff, false, false},
		{"nhân viên cũ không quyền", legacyAccess{}, staff, false, false},
		{"dòng: chỉ Kinh doanh", legacyAccess{grant: omap.Of("kinhdoanh", omap.Of("pipeline", []any{"view"}))}, staff, false, false},
		{"nhân viên cũ tab Bóc tách", legacyAccess{perms: "boc"}, staff, true, true},
		{"dòng: chỉ Danh sách sản phẩm", legacyAccess{grant: g("sanpham", "view")}, staff, true, true},
		{"dòng: chỉ Danh sách dự án", legacyAccess{grant: g("dsduan", "view")}, staff, true, false},
		{"dòng: chỉ Gửi yêu cầu báo giá", legacyAccess{grant: g("guibaogia", "view")}, staff, true, true},
		{"dòng: chỉ Nhà cung cấp", legacyAccess{grant: g("dsncc", "view")}, staff, false, false},
		{"admin", legacyAccess{}, admin, true, true},
		{"super", legacyAccess{}, super, true, true},
		{"chưa nối Access", nil, staff, true, true},
	} {
		s, cat, ln := mk(c.acc)
		r, err := s.BootstrapFor(context.Background(), c.a, "DA")
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		got := mustJSON(t, r)
		if !c.proj && !c.prod {
			if got != empty || cat.calls.Load() != 0 || len(ln.got) != 0 {
				t.Errorf("%s: %s (đọc danh mục %d, dòng %v)", c.name, got, cat.calls.Load(), ln.got)
			}
			continue
		}
		if hasProj := strings.Contains(got, `"projects":[{`) && strings.Contains(got, `"lines":[{"lineId":"1"}]`); hasProj != c.proj {
			t.Errorf("%s: dự án + dòng = %v, muốn %v: %s", c.name, hasProj, c.proj, got)
		}
		if hasProd := strings.Contains(got, `"products":[{"ma":"M","nhom":"A"}]`) && strings.Contains(got, `"catSheets":["A"]`); hasProd != c.prod {
			t.Errorf("%s: danh mục = %v, muốn %v: %s", c.name, hasProd, c.prod, got)
		}
		if !strings.HasPrefix(got, `{"projects":`) || !strings.HasSuffix(got, `"sheetCols":[]}`) {
			t.Errorf("%s: sai khoá: %s", c.name, got)
		}
	}

	// cổng REST + rpc: cùng cắt
	s, _, _ := mk(legacyAccess{perms: "kinhdoanh"})
	if got := getBoot(t, s, staff, "?maDA=DA"); got != `{"ok":true,"result":`+empty+`}` {
		t.Errorf("REST: %s", got)
	}

	// lỗi đọc quyền: báo lỗi, không trả rỗng giả
	s, _, _ = mk(errAccess{})
	if r, err := s.BootstrapFor(context.Background(), staff, "DA"); err == nil || err.Error() != "đọc quyền hỏng" || r != nil {
		t.Errorf("lỗi quyền: %v %v", r, err)
	}
}
