package assistant

// Test an toàn của đề xuất ghi (N54), phần quyền + "máy chủ không ghi":
//   - mọi công cụ propose*: thiếu quyền thao tác (Act) / quyền riêng (Allow) / quyền xem tab thì không gửi cho model và gọi thẳng
//     cũng không ra thẻ;
//   - chạy mọi công cụ với nhiều bộ tham số trên nguồn giả CÓ hàm ghi (đếm số lần gọi): số lần ghi = 0, dữ liệu nguồn không đổi;
//   - tĩnh: Deps chỉ gồm hàm đọc, gói không import module / tầng database, mọi ép kiểu sang interface chỉ ra hàm đọc.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// readOnlyMethods: hàm của nguồn dữ liệu Dezbot được phép gọi (đều chỉ đọc). Thêm hàm mới phải xem lại hàm đó không ghi.
var readOnlyMethods = map[string]bool{
	"Can": true, "LegacyAny": true, "GetProject": true, "GetProjectFor": true, "GetProjects": true, "GetProjectsFor": true, "GetProjDataFor": true, "ListProjectEditRequests": true,
	"GetLinesFor": true, "GetCoverOrInitFor": true, "PurchaseOrdersFor": true, "ProposalsFor": true, "GetProductsFor": true,
	"GetDbProductFor": true, "GetComboFor": true, "GetBienTheFor": true, "GetProductHistoryFor": true, "GetImportDraft": true,
	"CtListFor": true, "CtGetHistoryFor": true, "GetCongTy": true, "HetHan": true, "Model": true, "Chat": true,
	"SpPerms": true, "SpApprovalRights": true, "ShareOf": true,
}

func proposeNames() []string {
	var out []string
	for n := range registry {
		if strings.HasPrefix(n, "propose") {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// Thiếu quyền: công cụ không có trong bộ gửi Gemini (ở mọi tab) và gọi thẳng chỉ nhận {"error"}, không ra thẻ.
func TestProposeToolsDeniedNoCard(t *testing.T) {
	names := proposeNames()
	if len(names) < 9 {
		t.Fatalf("thiếu công cụ đề xuất: %v", names)
	}
	type tc struct {
		why         string
		acc         *fakeAccess
		edit, duyet bool
	}
	for _, n := range names {
		sp := registry[n]
		var cs []tc
		if sp.Act != "" {
			cs = append(cs, tc{"không có quyền " + sp.Act, &fakeAccess{noAct: map[string]bool{"*/" + sp.Act: true}}, true, true})
		}
		if sp.Allow != nil {
			cs = append(cs, tc{"không có quyền riêng (Allow)", &fakeAccess{}, false, false})
		}
		noTab := map[string]bool{}
		for _, tab := range append(append([]string{}, sp.Tabs...), sp.actTabs()...) {
			noTab[tab] = true
			if al := tabAlias[tab]; al != "" {
				noTab[al] = true
			}
		}
		cs = append(cs, tc{"không xem được tab", &fakeAccess{noTab: noTab}, true, true})
		for _, c := range cs {
			for _, tab := range append([]string{""}, sp.Show...) {
				s := newSvcView(nil, c.acc, newData(), &fakeView{})
				s.products = &spRightsData{fakeData: newData(), edit: c.edit, duyet: c.duyet}
				ts, err := s.toolsFor(ctxCo(), &turn{a: staff, tab: tab, maDA: "DA-1"}, tab)
				if err != nil {
					t.Fatal(err)
				}
				if contains(strings.Split(toolNamesOf(ts), ","), n) {
					t.Errorf("%s (%s, tab %q): vẫn gửi công cụ cho model", n, c.why, tab)
				}
				for _, args := range propArgSets(sp.Params) {
					tn := &turn{s: s, a: staff, tab: tab, maDA: "DA-1"}
					res, err := s.runTool(ctxCo(), tn, call(n, args))
					if err != nil {
						t.Fatalf("%s: %v", n, err)
					}
					if out := mustJSON(res); !strings.HasPrefix(out, `{"error":`) || len(tn.props) > 0 {
						t.Errorf("%s (%s, tab %q, %v): phải bị chặn, được %s / %d thẻ", n, c.why, tab, args, out, len(tn.props))
					}
				}
			}
		}
	}
}

// writeSpy: các hàm ghi của module chủ (tên như service thật); Dezbot gọi tới là lỗi.
type writeSpy struct {
	mu  sync.Mutex
	hit []string
}

func (w *writeSpy) write(name string) {
	w.mu.Lock()
	w.hit = append(w.hit, name)
	w.mu.Unlock()
}

func (w *writeSpy) AddLine(args ...any) (any, error)       { w.write("AddLine"); return nil, nil }
func (w *writeSpy) AddLineFor(args ...any) (any, error)    { w.write("AddLineFor"); return nil, nil }
func (w *writeSpy) UpdateLine(args ...any) (any, error)    { w.write("UpdateLine"); return nil, nil }
func (w *writeSpy) UpdateLineFor(args ...any) (any, error) { w.write("UpdateLineFor"); return nil, nil }
func (w *writeSpy) DeleteLines(args ...any) (any, error)   { w.write("DeleteLines"); return nil, nil }
func (w *writeSpy) UpdateDbProduct(args ...any) (any, error) {
	w.write("UpdateDbProduct")
	return nil, nil
}
func (w *writeSpy) DeleteDbProduct(args ...any) (any, error) {
	w.write("DeleteDbProduct")
	return nil, nil
}
func (w *writeSpy) SetSpDuyet(args ...any) (any, error) { w.write("SetSpDuyet"); return nil, nil }
func (w *writeSpy) RequestDeleteProducts(args ...any) (any, error) {
	w.write("RequestDeleteProducts")
	return nil, nil
}
func (w *writeSpy) UpdateProject(args ...any) (any, error) { w.write("UpdateProject"); return nil, nil }
func (w *writeSpy) RequestProjectEdit(args ...any) (any, error) {
	w.write("RequestProjectEdit")
	return nil, nil
}
func (w *writeSpy) SetPurchaseStatus(args ...any) (any, error) {
	w.write("SetPurchaseStatus")
	return nil, nil
}
func (w *writeSpy) SendDeXuat(args ...any) (any, error) { w.write("SendDeXuat"); return nil, nil }
func (w *writeSpy) SaveCover(args ...any) (any, error)  { w.write("SaveCover"); return nil, nil }

type spyData struct {
	*spRightsData
	*writeSpy
}

type spyView struct {
	*fakeView
	*writeSpy
}

// Chạy mọi công cụ đề xuất (mọi tab thao tác, nhiều bộ tham số, admin + nhân viên) trên nguồn giả có hàm ghi: không hàm ghi nào
// bị gọi, dữ liệu nguồn giữ nguyên, nhưng vẫn ra thẻ (để chắc phép thử có chạy tới cuối).
func TestProposeNoServerWrite(t *testing.T) {
	w := &writeSpy{}
	d := newData()
	v := &fakeView{orders: map[string][]any{"DA-1": {omap.Of("maDon", "1", "ncc", "NCC A", "trangThai", "Đã duyệt")}},
		editReqs: omap.Of("canApprove", true, "items", []any{})}
	src := &spyData{spRightsData: &spRightsData{fakeData: d, edit: true, duyet: true}, writeSpy: w}
	sv := &spyView{fakeView: v, writeSpy: w}
	before := mustJSON(d.projects) + mustJSON(d.lines) + mustJSON(d.products) + mustJSON(v.orders)
	cards := 0
	for _, n := range proposeNames() {
		sp := registry[n]
		for _, a := range []*actor.Actor{staff, spAdmin} {
			for _, tab := range append([]string{""}, sp.actTabs()...) {
				for _, args := range propArgSets(sp.Params) {
					s := newSvcView(nil, &fakeAccess{}, d, v)
					s.projects, s.projList, s.lines, s.products, s.workItems = src, src, src, src, src
					s.projData, s.editReqs, s.cover, s.purchases = sv, sv, sv, sv
					tn := &turn{s: s, a: a, tab: tab, maDA: "DA-1"}
					if _, err := s.runTool(ctxCo(), tn, call(n, args)); err != nil {
						t.Fatalf("%s: %v", n, err)
					}
					cards += len(tn.props)
				}
			}
		}
	}
	if len(w.hit) > 0 {
		t.Fatalf("máy chủ đã gọi hàm ghi khi chỉ đề xuất: %v", w.hit)
	}
	if after := mustJSON(d.projects) + mustJSON(d.lines) + mustJSON(d.products) + mustJSON(v.orders); after != before {
		t.Fatal("máy chủ đã đổi dữ liệu nguồn khi chỉ đề xuất")
	}
	if cards == 0 {
		t.Fatal("không ra thẻ nào: phép thử không chạy tới cuối")
	}
}

// Tĩnh: Deps chỉ có hàm đọc; gói không import module khác / tầng database; ép kiểu (x.(T), switch kiểu) sang interface chỉ được
// sang interface khai trong gói có toàn hàm đọc - không lén lấy hàm ghi của service thật (routes.go truyền service thật vào Deps).
func TestAssistantReadOnlyStatic(t *testing.T) {
	dt := reflect.TypeOf(Deps{})
	for i := 0; i < dt.NumField(); i++ {
		f := dt.Field(i)
		if f.Type.Kind() != reflect.Interface {
			continue
		}
		for j := 0; j < f.Type.NumMethod(); j++ {
			if m := f.Type.Method(j).Name; !readOnlyMethods[m] {
				t.Errorf("Deps.%s có hàm %s chưa xác nhận là chỉ đọc", f.Name, m)
			}
		}
	}
	fset := token.NewFileSet()
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
		for _, im := range f.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			if strings.Contains(p, "/internal/modules/") || strings.HasSuffix(p, "/platform/database") || p == "github.com/jackc/pgx/v5" {
				t.Errorf("%s import %s: Dezbot chỉ đọc qua contracts", n, p)
			}
		}
	}
	ifaces := map[string][]string{} // interface khai trong gói -> tên hàm
	for _, f := range files {
		ast.Inspect(f, func(x ast.Node) bool {
			if ts, ok := x.(*ast.TypeSpec); ok {
				if it, ok := ts.Type.(*ast.InterfaceType); ok {
					for _, m := range it.Methods.List {
						for _, nm := range m.Names {
							ifaces[ts.Name.Name] = append(ifaces[ts.Name.Name], nm.Name)
						}
					}
				}
			}
			return true
		})
	}
	check := func(pos token.Pos, typ ast.Expr) {
		switch e := typ.(type) {
		case *ast.Ident:
			for _, m := range ifaces[e.Name] {
				if !readOnlyMethods[m] {
					t.Errorf("%s: ép kiểu sang %s có hàm %s chưa xác nhận là chỉ đọc", fset.Position(pos), e.Name, m)
				}
			}
		case *ast.InterfaceType:
			t.Errorf("%s: ép kiểu sang interface vô danh: khai interface có tên để kiểm hàm", fset.Position(pos))
		case *ast.SelectorExpr:
			if id, ok := e.X.(*ast.Ident); ok && id.Name == "contracts" {
				t.Errorf("%s: ép kiểu sang contracts.%s: khai trong Deps thay vì ép kiểu", fset.Position(pos), e.Sel.Name)
			}
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(x ast.Node) bool {
			switch e := x.(type) {
			case *ast.TypeAssertExpr:
				if e.Type != nil {
					check(e.Pos(), e.Type)
				}
			case *ast.TypeSwitchStmt:
				for _, c := range e.Body.List {
					for _, typ := range c.(*ast.CaseClause).List {
						check(typ.Pos(), typ)
					}
				}
			}
			return true
		})
	}
}
