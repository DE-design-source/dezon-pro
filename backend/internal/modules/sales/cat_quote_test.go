package sales

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// catRulesFake: hạng mục 3.2 (và con) bị ẩn ở mọi tab; qs = xem được tab có dòng của QS.
type catRulesFake struct{ qs bool }

func (r catRulesFake) Can(string, string) bool { return r.qs }
func (r catRulesFake) Hidden(_, code string) bool {
	return !r.qs || code == "3.2" || strings.HasPrefix(code, "3.2.")
}
func (r catRulesFake) Denied(tab, code, _, _ string) bool { return r.Hidden(tab, code) }

type catAccess struct {
	itemAccess
	qs bool
}

func (c catAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	return catRulesFake{qs: c.qs}, nil
}

// Quyền hạng mục QS: giá trị dự án của khách chỉ cộng dòng thấy được; người không vào tab có dòng nào của QS thì như cũ.
func TestQuoteCat(t *testing.T) {
	ctx, a := ctxAs("user", "ct-1")
	for _, c := range []struct {
		qs   bool
		want string
	}{
		{true, `{"ban":500,"von":300,"soDong":1}`},
		{false, `{"ban":1500,"von":900,"soDong":2}`},
	} {
		s := newSvc(newFake(), "")
		s.lines = fakeLines{"DA-1": {omap.Of("nhom", "3.2.6.1", "thanhTienBan", 1000.0, "thanhTienVon", 600.0),
			omap.Of("nhom", "3.1", "thanhTienBan", 500.0, "thanhTienVon", 300.0)}}
		s.access = catAccess{qs: c.qs}
		l, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", "DA-1"))
		if err != nil {
			t.Fatal(err)
		}
		if got := mustJSON(t, l.(*omap.Map).Val("quote")); got != c.want {
			t.Errorf("tạo (qs %v): %s", c.qs, got)
		}
		r, err := s.ListLeads(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		if got := mustJSON(t, r.(*omap.Map).Val("leads").([]any)[0].(*omap.Map).Val("quote")); got != c.want {
			t.Errorf("danh sách (qs %v): %s", c.qs, got)
		}
	}
}

// catLines: bộ đọc dòng có CatLines như takeoff: bỏ dòng bị ẩn ở mọi tab, thành tiền bị bỏ xem (3.1) = 0.
type catLines struct{ fakeLines }

func (catLines) CatLines(r contracts.CatRules, tabs []string, lines []any) []any {
	out := []any{}
	for _, x := range lines {
		l := x.(*omap.Map)
		if r.Hidden(tabs[0], l.Val("nhom").(string)) {
			continue
		}
		if l.Val("nhom") == "3.1" {
			l = l.Clone().Set("thanhTienBan", 0.0)
		}
		out = append(out, l)
	}
	return out
}

// Bộ đọc dòng có CatLines: tổng cộng theo dòng đã che (thành tiền bị bỏ xem không vào tổng).
func TestQuoteCatBlank(t *testing.T) {
	ctx, a := ctxAs("user", "ct-1")
	s := newSvc(newFake(), "")
	s.lines = catLines{fakeLines{"DA-1": {omap.Of("nhom", "3.2.6.1", "thanhTienBan", 1000.0, "thanhTienVon", 600.0),
		omap.Of("nhom", "3.1", "thanhTienBan", 500.0, "thanhTienVon", 300.0)}}}
	s.access = catAccess{qs: true}
	l, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", "DA-1"))
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, l.(*omap.Map).Val("quote")); got != `{"ban":0,"von":300,"soDong":1}` {
		t.Errorf("tạo: %s", got)
	}
}
