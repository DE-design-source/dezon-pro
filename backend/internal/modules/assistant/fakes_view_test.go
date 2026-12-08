package assistant

import (
	"context"
	"sync"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// fakeView: nguồn đọc giả cho mọi interface mới của Deps (dùng chung cho test các file tools_*.go; KHÔNG khai lại đồ giả trùng tên).
// Khoá theo mã dự án / mã sản phẩm / id; thiếu khoá = rỗng (nil). err != nil: mọi hàm trả lỗi đó. deny != "": hàm của
// PurchaseViewer trả 403 với câu này (như accGate của purchasing). calls: tên hàm đã gọi theo thứ tự (kiểm "không đọc khi không có quyền").
type fakeView struct {
	mu        sync.Mutex
	projData  map[string]*omap.Map // GetProjDataFor: mã dự án ("__cty" = công ty) -> dữ liệu
	editReqs  *omap.Map            // ListProjectEditRequests -> {canApprove, items}
	cover     map[string][]any     // GetCoverOrInitFor
	orders    map[string][]any     // PurchaseOrdersFor
	proposals map[string][]any     // ProposalsFor
	deny      string               // != "": PurchaseOrdersFor / ProposalsFor trả 403 câu này
	products  map[string]*omap.Map // GetDbProductFor
	combo     map[string][]any     // GetComboFor
	bienThe   map[string][]any     // GetBienTheFor
	prodHist  map[string][]any     // GetProductHistoryFor
	draft     *omap.Map            // GetImportDraft -> {items, updatedAt}
	workHist  map[string][]any     // CtGetHistoryFor (id dạng chuỗi)
	company   map[string]*omap.Map // GetCongTy (id dạng chuỗi)
	err       error
	calls     []string
}

func (f *fakeView) hit(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, name)
	return f.err
}

func keyOf(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return omap.FormatNumber(x)
	}
	return ""
}

func (f *fakeView) GetProjDataFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	if err := f.hit("GetProjDataFor"); err != nil {
		return nil, err
	}
	if m := f.projData[keyOf(maDA)]; m != nil {
		return m, nil
	}
	return omap.New(), nil
}

func (f *fakeView) ListProjectEditRequests(ctx context.Context, a *actor.Actor, maDA any, status any) (*omap.Map, error) {
	if err := f.hit("ListProjectEditRequests"); err != nil {
		return nil, err
	}
	if f.editReqs != nil {
		return f.editReqs, nil
	}
	return omap.Of("canApprove", false, "items", []any{}), nil
}

func (f *fakeView) GetCoverOrInitFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if err := f.hit("GetCoverOrInitFor"); err != nil {
		return nil, err
	}
	return f.cover[keyOf(maDA)], nil
}

func (f *fakeView) PurchaseOrdersFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if err := f.hit("PurchaseOrdersFor"); err != nil {
		return nil, err
	}
	if f.deny != "" {
		return nil, apperr.Forbidden(f.deny)
	}
	return f.orders[keyOf(maDA)], nil
}

func (f *fakeView) ProposalsFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if err := f.hit("ProposalsFor"); err != nil {
		return nil, err
	}
	if f.deny != "" {
		return nil, apperr.Forbidden(f.deny)
	}
	return f.proposals[keyOf(maDA)], nil
}

func (f *fakeView) GetDbProductFor(ctx context.Context, a *actor.Actor, key any) (*omap.Map, error) {
	if err := f.hit("GetDbProductFor"); err != nil {
		return nil, err
	}
	return f.products[keyOf(key)], nil
}

func (f *fakeView) GetComboFor(ctx context.Context, a *actor.Actor, key any) ([]any, error) {
	if err := f.hit("GetComboFor"); err != nil {
		return nil, err
	}
	return f.combo[keyOf(key)], nil
}

func (f *fakeView) GetBienTheFor(ctx context.Context, a *actor.Actor, key any) ([]any, error) {
	if err := f.hit("GetBienTheFor"); err != nil {
		return nil, err
	}
	return f.bienThe[keyOf(key)], nil
}

func (f *fakeView) GetProductHistoryFor(ctx context.Context, a *actor.Actor, ma any) ([]any, error) {
	if err := f.hit("GetProductHistoryFor"); err != nil {
		return nil, err
	}
	return f.prodHist[keyOf(ma)], nil
}

func (f *fakeView) GetImportDraft(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := f.hit("GetImportDraft"); err != nil {
		return nil, err
	}
	if f.draft != nil {
		return f.draft, nil
	}
	return omap.Of("items", []any{}, "updatedAt", nil), nil
}

func (f *fakeView) CtGetHistoryFor(ctx context.Context, a *actor.Actor, id any) ([]any, error) {
	if err := f.hit("CtGetHistoryFor"); err != nil {
		return nil, err
	}
	return f.workHist[keyOf(id)], nil
}

func (f *fakeView) GetCongTy(ctx context.Context, id any) (*omap.Map, error) {
	if err := f.hit("GetCongTy"); err != nil {
		return nil, err
	}
	return f.company[keyOf(id)], nil
}

func (f *fakeView) HetHan(ct *omap.Map) bool { return false }

// newSvcView: như newSvc + mọi nguồn đọc mới từ v (v nil = &fakeView{}).
func newSvcView(ai *fakeAI, acc *fakeAccess, d *fakeData, v *fakeView) *Service {
	if v == nil {
		v = &fakeView{}
	}
	s := newSvc(ai, acc, d)
	s.projData, s.editReqs, s.cover, s.purchases = v, v, v, v
	s.productInfo, s.importDrafts, s.workHistory, s.company = v, v, v, v
	return s
}

// runView: chạy 1 công cụ với người hỏi staff (turn có dự án đang mở maDA, tab đang mở tab) rồi trả JSON kết quả; lỗi hệ thống
// -> trả "ERR:" + câu lỗi.
func runView(s *Service, a *actor.Actor, tab, maDA, name string, args map[string]any) string {
	if a == nil {
		a = staff
	}
	t := &turn{s: s, a: a, tab: tab, maDA: maDA}
	if fa, ok := s.access.(*fakeAccess); ok {
		t.hid = hideSet{von: fa.hidden["von"], gia: fa.hidden["giaNCC"], pt: fa.hidden["pt"]}
	}
	v, err := s.runTool(ctxCo(), t, call(name, args))
	if err != nil {
		return "ERR:" + err.Error()
	}
	out, _ := omap.MarshalString(v)
	return out
}
