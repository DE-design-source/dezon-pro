package sales

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ownerRulesFake: người xem bị bỏ xem Giá đại lý trên sản phẩm do "b" tạo.
type ownerRulesFake struct{}

func (ownerRulesFake) Denied(tab, owner, item, _ string) bool {
	return tab == "sanpham" && owner == "b" && item == "giaDaiLy"
}
func (ownerRulesFake) Has(owner string) bool { return owner == "b" }

type ownerAccess struct {
	itemAccess
	none bool
	err  error
}

func (o ownerAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if o.err != nil || o.none {
		return nil, o.err
	}
	return ownerRulesFake{}, nil
}

// visLines: bộ đọc dòng có VisibleLines như takeoff: dòng có maSP "B-1" (sản phẩm do "b" tạo) có "_an".
type visLines struct{ fakeLines }

func (visLines) VisibleLines(_ context.Context, _ *actor.Actor, lines []any) ([]any, error) {
	out := make([]any, len(lines))
	for i, x := range lines {
		l := x.(*omap.Map)
		if l.Val("maSP") == "B-1" {
			l = l.Clone().Set("thanhTienVon", 0.0).Set("_an", []any{"thanhTienVon"})
		}
		out[i] = l
	}
	return out, nil
}

// Quyền theo người tạo: dự án có dòng bị ẩn giá theo người tạo -> ban = 0, von = 0 + an (tạo, danh sách); không có luật thì như cũ.
func TestQuoteAnTheoChu(t *testing.T) {
	ctx, a := ctxAs("user", "ct-1")
	lines := fakeLines{
		"DA-1": {omap.Of("lineId", "1", "maSP", "B-1", "thanhTienBan", 1000.0, "thanhTienVon", 600.0),
			omap.Of("lineId", "2", "maSP", "A-1", "thanhTienBan", 500.0, "thanhTienVon", 300.0)},
		"DA-2": {omap.Of("lineId", "3", "maSP", "A-1", "thanhTienBan", 500.0, "thanhTienVon", 300.0)},
	}
	for _, c := range []struct {
		name  string
		acc   contracts.AccessChecker
		lines contracts.LineReader
		da    string
		want  string
	}{
		{"không có luật", ownerAccess{none: true}, visLines{lines}, "DA-1", `{"ban":1500,"von":900,"soDong":2}`},
		{"có dòng bị ẩn", ownerAccess{}, visLines{lines}, "DA-1", `{"ban":0,"von":0,"soDong":2,"an":true}`},
		{"không dòng nào bị ẩn", ownerAccess{}, visLines{lines}, "DA-2", `{"ban":500,"von":300,"soDong":1}`},
		{"bộ đọc không cắt được: đóng", ownerAccess{}, lines, "DA-2", `{"ban":0,"von":0,"soDong":1,"an":true}`},
	} {
		s := newSvc(newFake(), "")
		s.lines, s.access, s.projects = c.lines, c.acc, fakeProjects{"DA-1": true, "DA-2": true}
		l, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", c.da))
		if err != nil {
			t.Fatal(c.name, err)
		}
		if got := mustJSON(t, l.(*omap.Map).Val("quote")); got != c.want {
			t.Errorf("%s - tạo: %s", c.name, got)
		}
		r, err := s.ListLeads(ctx, a)
		if err != nil {
			t.Fatal(c.name, err)
		}
		if got := mustJSON(t, r.(*omap.Map).Val("leads").([]any)[0].(*omap.Map).Val("quote")); got != c.want {
			t.Errorf("%s - danh sách: %s", c.name, got)
		}
	}

	// lỗi đọc quyền: báo lỗi, không gửi vốn
	s := newSvc(newFake(), "")
	s.lines, s.access = visLines{lines}, ownerAccess{err: errors.New("đọc quyền lỗi")}
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", "DA-1")); err == nil || err.Error() != "đọc quyền lỗi" {
		t.Error("lỗi đọc quyền phải báo lỗi")
	}
}

// Phân tích AI (gather: phân tích, hội thoại, huấn luyện, gợi ý Live, xem thử prompt) dùng tổng bán theo quyền người xem: dự án có dòng
// bị ẩn giá theo người tạo thì tổng bán không vào nội dung gửi AI.
func TestInsightQuoteTheoChu(t *testing.T) {
	ctx, a := ctxAs("admin", "ct-1")
	lines := fakeLines{"DA-1": {omap.Of("lineId", "1", "maSP", "B-1", "thanhTienBan", 1234567.0, "thanhTienVon", 600.0)}}
	s := newSvc(newFake(), "kinhdoanh")
	s.lines, s.access, s.projects = visLines{lines}, ownerAccess{none: true}, fakeProjects{"DA-1": true}
	id := newLead(t, s, ctx, omap.Of("name", "Anh Ninh", "maDA", "DA-1"))
	prompt := func() string {
		t.Helper()
		r, err := s.PreviewAiPrompt(ctx, a, omap.Of("leadId", id))
		if err != nil {
			t.Fatal(err)
		}
		return jsval.Str(r.(*omap.Map).Val("prompt"))
	}
	if p := prompt(); !strings.Contains(p, "1.234.567") {
		t.Fatalf("không có luật: prompt phải có tổng bán: %s", p)
	}
	s.access = ownerAccess{}
	if p := prompt(); strings.Contains(p, "1.234.567") {
		t.Errorf("dòng bị ẩn theo người tạo: tổng bán không được gửi AI: %s", p)
	}
	s.access = ownerAccess{err: errors.New("đọc quyền lỗi")}
	if _, err := s.PreviewAiPrompt(ctx, a, omap.Of("leadId", id)); err == nil {
		t.Error("lỗi đọc quyền phải báo lỗi")
	}
}
