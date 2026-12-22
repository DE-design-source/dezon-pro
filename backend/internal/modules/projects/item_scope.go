package projects

// Phân quyền mục nhỏ (cấp 4, chỉ bản Go): số nhạy cảm bị ẩn ở MỌI tab (contracts.SecureHidden) trong bootstrap và dữ liệu rời của
// dự án (du_an_data / cài đặt công ty). Theo mẫu kdoptions_scope.go:
//   - đọc: bỏ số bị ẩn khỏi bản sao trả ra (BootstrapFor, GetProjDataFor);
//   - ghi: số bị ẩn giữ theo bản đang lưu, ghép theo định danh ổn định (SetProjData -> scopeBlob); không ghép được thì 403.
//     Client gửi kèm nhóm bị ẩn LÚC ĐỌC (khoá anKey của GetProjDataFor, tham số an): quyền được trả lại giữa chừng thì bản đã
//     bỏ số của client vẫn được ghép, không ghi số 0 đè lên bản đang lưu.
// Nhóm von: bgHist (CK đại lý, dxGiam của bản chụp), cpCfg (biên tối thiểu / mục tiêu), mhExtra (đơn giá hàng thêm tay), mhPay (cả khoá);
// giaNCC: bgHist (giá bán lẻ, % lợi nhuận của bản chụp); pt: phanTho + bản chụp phần thô (ptVonF: dgnt, lnPct, _ttnt, giaNCC, ckNT,
// mkPct; _ttCost).
// Quyền hạng mục: hạng mục Phần thô (3.1) bị ẩn ở mọi tab có dòng thì không trả bảng phanTho, ghi giữ bảng đang lưu (ptCatHidden).
// Quyền theo người tạo (bgHist, phanTho, danh mục + dòng của bootstrap): owner_scope.go.
// Không bị ẩn gì hoặc chưa nối Access: giữ nguyên hành vi cũ, không đọc thêm database.

import (
	"context"
	"math"
	"sort"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// blobHide: nhóm số nhạy cảm đang bị ẩn với người gọi.
type blobHide struct{ von, gia, pt bool }

func (h blobHide) any() bool { return h.von || h.gia || h.pt }

// hideOf: lỗi đọc quyền thì trả lỗi (request hỏng), không coi là bị ẩn - client nhận số 0 rồi lưu lại là mất số thật.
func (s *Service) hideOf(ctx context.Context, a *actor.Actor) (h blobHide, err error) {
	if s.access == nil || a == nil {
		return blobHide{}, nil
	}
	for _, g := range []struct {
		key string
		on  *bool
	}{{"von", &h.von}, {"giaNCC", &h.gia}, {"pt", &h.pt}} {
		if *g.on, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", g.key); err != nil {
			return blobHide{}, err
		}
	}
	return h, nil
}

// anKey: khoá GetProjDataFor thêm ở CUỐI khi có nhóm bị ẩn: danh sách nhóm. Không thuộc projDataKeys nên không lưu được.
const anKey = "_an"

func (h blobHide) groups() []any {
	out := []any{}
	for _, g := range []struct {
		key string
		on  bool
	}{{"von", h.von}, {"giaNCC", h.gia}, {"pt", h.pt}} {
		if g.on {
			out = append(out, g.key)
		}
	}
	return out
}

// claimedHide: nhóm bị ẩn lúc đọc do client gửi kèm (mảng); sai kiểu / nhóm lạ -> bỏ qua.
func claimedHide(an any) (h blobHide) {
	for _, g := range jsval.AsArray(an) {
		switch g {
		case "von":
			h.von = true
		case "giaNCC":
			h.gia = true
		case "pt":
			h.pt = true
		}
	}
	return h
}

func (h blobHide) or(o blobHide) blobHide {
	return blobHide{von: h.von || o.von, gia: h.gia || o.gia, pt: h.pt || o.pt}
}

// ───────────── bootstrap ─────────────

// lineViewer (takeoff) / productViewer (materials): phần tuỳ chọn của contracts.LineReader / CatalogReader - danh sách a được thấy;
// không bị ẩn gì thì trả chính slice đưa vào.
type lineViewer interface {
	VisibleLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error)
}

type productViewer interface {
	VisibleProducts(ctx context.Context, a *actor.Actor, list []*omap.Map) []*omap.Map
}

// productViewerErr: như productViewer, lỗi đọc quyền trả lỗi (bootstrap báo lỗi, không trả danh mục đóng).
type productViewerErr interface {
	VisibleProductsErr(ctx context.Context, a *actor.Actor, list []*omap.Map) ([]*omap.Map, error)
}

// lineCatter (takeoff, phần tuỳ chọn của contracts.LineReader): dòng thấy được theo quyền hạng mục ở các tab tabs - bỏ dòng bị ẩn,
// đặt rỗng trường bị bỏ xem (giữ khoá). r nil -> lines.
type lineCatter interface {
	CatLines(r contracts.CatRules, tabs []string, lines []any) []any
}

// histTabs: các tab QS có bảng dòng (như VisibleLines của takeoff): bản chụp của lịch sử báo giá theo cùng luật với dòng mà giao
// diện dùng để chụp (store lines), nên key dựng lại khớp key giao diện tự tính; tab Xuất báo giá tự lọc tiếp khi hiện.
var histTabs = []string{"boc", "chiphi", "export", "duan", "muahang"}

// catAn: nhóm của anKey báo client đã nhận lịch sử báo giá theo quyền hạng mục (ghi lại luôn qua mergeHist, kể cả khi luật
// hạng mục đã bị gỡ giữa chừng).
const catAn = "cat"

// claimedCat: client khai đã nhận bản theo quyền hạng mục.
func claimedCat(an any) bool { return claimedGroup(an, catAn) }

// claimedGroup: an (mảng client gửi kèm) có nhóm g.
func claimedGroup(an any, g string) bool {
	for _, x := range jsval.AsArray(an) {
		if x == g {
			return true
		}
	}
	return false
}

// ptCode: mã hạng mục của bảng Phần thô (cây TREE). catPtAn: nhóm của anKey báo client đã nhận dữ liệu dự án không có bảng
// Phần thô (hạng mục bị ẩn): lần ghi sau giữ bảng đang lưu, kể cả khi luật đã bị gỡ giữa chừng.
const (
	ptCode  = "3.1"
	catPtAn = "catPt"
)

// ptCatHidden: bảng Phần thô bị ẩn theo quyền hạng mục: hạng mục 3.1 bị ẩn ở mọi tab có dòng (histTabs, như VisibleLines của
// takeoff bỏ dòng). cr nil -> false.
func ptCatHidden(cr contracts.CatRules) bool {
	if cr == nil {
		return false
	}
	for _, t := range histTabs {
		if !cr.Hidden(t, ptCode) {
			return false
		}
	}
	return true
}

// catGroups: nhóm của anKey theo quyền hạng mục (cr nil -> không có).
func catGroups(cr contracts.CatRules, ptHid bool) []any {
	if cr == nil {
		return nil
	}
	if ptHid {
		return []any{catAn, catPtAn}
	}
	return []any{catAn}
}

// catRules: luật hạng mục của a ở QS; nil = không giới hạn. Lỗi đọc quyền trả nguyên.
func (s *Service) catRules(ctx context.Context, a *actor.Actor) (contracts.CatRules, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	return contracts.CatRulesOf(s.access, ctx, a, "qs")
}

// BootstrapFor: Bootstrap cho người xem a; dự án Dezon được chia sẻ nối cuối danh sách, maDA là dự án được chia sẻ thì lines là
// dòng của dự án đó đã cắt theo phần chia sẻ + quyền của a (shared_project.go). Không xem được tab QS cần dữ liệu thì phần đó
// rỗng (item_scope_boot.go).
func (s *Service) BootstrapFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	proj, prod, err := s.bootSee(ctx, a)
	if err != nil {
		return nil, err
	}
	if !proj && !prod {
		return emptyBoot(), nil
	}
	if !proj {
		maDA = nil // không đọc dòng
	}
	out, err := s.bootstrapOwn(ctx, a, maDA)
	if err != nil {
		return nil, err
	}
	if !proj {
		return bootCut(out, proj, prod), nil
	}
	// tài khoản bị lọc theo thương hiệu không thấy dự án được chia sẻ (canSeeShared): còn lại projects là đủ dự án của mình
	cur := jsval.AsArray(out.Val("projects"))
	list, err := s.withShared(ctx, a, cur, cur)
	if err != nil {
		return nil, err
	}
	if len(list) != len(cur) {
		out.Set("projects", list)
	}
	if _, _, shared, err := s.SharedProject(ctx, a, maDA); err != nil {
		return nil, err
	} else if shared {
		lv, ok := s.lines.(contracts.LineViewer)
		ls := []any{}
		if ok {
			if ls, err = lv.GetLinesFor(ctx, a, maDA); err != nil {
				return nil, err
			}
		}
		out.Set("lines", ls)
	}
	return bootCut(out, proj, prod), nil
}

// bootstrapOwn: Bootstrap cho người xem a, chỉ dữ liệu của công ty của phiên.
func (s *Service) bootstrapOwn(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	out, err := s.Bootstrap(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if mo, limited, err := s.duAnThay(ctx, a); err != nil {
		return nil, err
	} else if limited { // mức mặc định "Ẩn" theo thương hiệu (supplier_scope.go)
		out.Set("projects", locDuAn(jsval.AsArray(out.Val("projects")), mo))
		if jsval.Truthy(maDA) && !mo[jsval.S(maDA)] { // dự án không được thấy: như dự án không có (Bootstrap trả lines rỗng)
			out.Set("lines", []any{})
		}
	}
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.chuOf(ctx, a, nil)
	if err != nil {
		return nil, err
	}
	lim, err := s.catLimited(ctx, a) // phạm vi danh mục sản phẩm theo tài khoản (N60, product_scope.go)
	if err != nil {
		return nil, err
	}
	if !h.any() && cr == nil && ow == nil {
		if lim {
			return s.cutCatalog(ctx, a, out)
		}
		return out, nil
	}
	// bộ đọc không cài phần lọc: trả rỗng (đóng), không để lọt số
	if v, ok := s.lines.(lineViewer); ok {
		ls, err := v.VisibleLines(ctx, a, jsval.AsArray(out.Val("lines")))
		if err != nil {
			return nil, err
		}
		out.Set("lines", ls)
	} else {
		out.Set("lines", []any{})
	}
	if !h.any() && ow == nil { // chỉ giới hạn theo hạng mục: danh mục sản phẩm chỉ cắt theo phạm vi
		if lim {
			return s.cutCatalog(ctx, a, out)
		}
		return out, nil
	}
	src := jsval.AsArray(out.Val("products"))
	list := make([]*omap.Map, len(src))
	for i, p := range src {
		list[i] = jsval.AsMap(p)
	}
	switch v := s.catalog.(type) {
	case productViewerErr:
		if list, err = v.VisibleProductsErr(ctx, a, list); err != nil {
			return nil, err
		}
	case productViewer:
		list = v.VisibleProducts(ctx, a, list)
	default:
		list = nil
	}
	res := make([]any, len(list))
	for i, p := range list {
		res[i] = p
	}
	// nhóm sản phẩm có thể bị ẩn theo người tạo: danh sách nhóm dựng lại từ danh mục đã cắt
	out.Set("products", res).Set("catSheets", getCatalogSheetsFrom(res))
	return out, nil
}

// ───────────── đọc dữ liệu rời ─────────────

// hideBlobs: thay các khoá có số bị ẩn trong out (kết quả GetProjData) bằng bản sao đã bỏ số, thêm anKey ở cuối.
// Quyền hạng mục: bản chụp của lịch sử báo giá bỏ dòng bị ẩn ở mọi tab có dòng, mục tờ bìa bị ẩn ở tab Xuất báo giá, đặt rỗng
// trường bị bỏ xem; anKey thêm catAn để lần ghi sau luôn ghép (mergeHist) dù luật đã đổi. Hạng mục Phần thô (3.1) bị ẩn ở mọi
// tab có dòng: bỏ hẳn khoá phanTho, bản chụp Phần thô của lịch sử = [] (như giao diện không có bảng), anKey thêm catPtAn.
func (s *Service) hideBlobs(ctx context.Context, a *actor.Actor, maDA any, out *omap.Map) error {
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return err
	}
	ow, err := s.chuOf(ctx, a, nil)
	if err != nil {
		return err
	}
	if ow != nil { // theo người tạo trước quyền hạng mục: tìm chủ cần đủ mã / tên của dòng
		// mh xét cả khi chưa lưu kế hoạch thanh toán: "_an" vẫn phải liệt kê nhà cung cấp bị ẩn để giao diện khoá kế hoạch
		hist, pt, mh := out.Has("bgHist"), out.Has("phanTho"), !h.von && jsval.Trim(jsval.S(maDA)) != ""
		if err := ow.load(ctx, s, hist || mh, hist || pt || mh); err != nil {
			return err
		}
		if v, ok := out.Get("bgHist"); ok {
			out.Set("bgHist", ow.hist(v))
		}
		if v, ok := out.Get("phanTho"); ok {
			out.Set("phanTho", ow.pt(v))
		}
		if mh { // tổng tiền theo nhà cung cấp có dòng bị ẩn giá
			hid, all, err := ow.mhHidden(ctx, s, maDA)
			if err != nil {
				return err
			}
			if v, ok := out.Get("mhPay"); ok {
				out.Set("mhPay", mhPayCut(v, hid, all))
			} else if c := mhPayCut(nil, hid, all); c != nil {
				out.Set("mhPay", c)
			}
		}
	}
	ptHid := ptCatHidden(cr)
	if cr != nil {
		if v, ok := out.Get("bgHist"); ok {
			out.Set("bgHist", s.catHist(v, cr, ptHid))
		}
	}
	if ptHid {
		out.Delete("phanTho")
	}
	g := catGroups(cr, ptHid)
	if h.any() {
		set := func(k string, on bool, fn func(v any) any) {
			if v, ok := out.Get(k); ok && on {
				out.Set(k, fn(v))
			}
		}
		set("bgHist", true, func(v any) any { return stripHist(v, h) })
		set("phanTho", h.pt, stripPT)
		set("cpCfg", h.von, func(v any) any { return cpCfgWith(v, nil, true) })
		set("mhExtra", h.von, func(v any) any { return mhExtraWith(v, nil, true) })
		if h.von {
			out.Delete("mhPay")
		}
		g = append(h.groups(), g...)
	}
	if ow != nil {
		g = append(g, chuAnG)
	}
	if len(g) > 0 {
		out.Set(anKey, g)
	}
	return nil
}

// zero: đặt 0 các khoá đang là số / chữ của m (khoá vắng, null giữ nguyên).
func zero(m *omap.Map, keys ...string) {
	for _, k := range keys {
		if v, ok := m.Get(k); ok && !jsval.IsNullish(v) {
			m.Set(k, 0.0)
		}
	}
}

// mapEach: bản sao mảng v với phần tử là object được thay bằng fn(bản sao nông). Không phải mảng -> chính v.
func mapEach(v any, fn func(m *omap.Map)) any {
	arr, ok := v.([]any)
	if !ok {
		return v
	}
	out := make([]any, len(arr))
	for i, x := range arr {
		if m, ok := x.(*omap.Map); ok && m != nil {
			m = m.Clone()
			fn(m)
			x = m
		}
		out[i] = x
	}
	return out
}

// ptVonF: trường của dòng Phần thô lộ giá nhà thầu. lnPct (lợi nhuận / giá bán) + dg suy ra dgnt; giá cost (giaNCC), CK nhà thầu
// (ckNT), % lợi nhuận / giá vốn mục tiêu (mkPct, cùng dg suy ra dgnt) chép từ thư viện công tác (migration 0077).
var ptVonF = []string{"dgnt", "lnPct", "_ttnt", "giaNCC", "ckNT", "mkPct"}

// stripPT: bảng Phần thô bỏ giá nhà thầu (ptVonF = 0, bỏ _ttCost = thành tiền giá cost; giao diện tự tính lại = null).
func stripPT(v any) any {
	return mapEach(v, func(sec *omap.Map) {
		if sec.Has("items") {
			sec.Set("items", mapEach(sec.Val("items"), func(it *omap.Map) {
				zero(it, ptVonF...)
				it.Delete("_ttCost")
			}))
		}
	})
}

// stripSnapLines: dòng của bản chụp báo giá (BG_SNAP_F của giao diện) bỏ số bị ẩn.
func stripSnapLines(v any, h blobHide) any {
	return mapEach(v, func(l *omap.Map) {
		if h.von {
			zero(l, "chietKhau", "giamGiaNcc", "thanhTienVon")
			if ex := jsval.AsMap(l.Val("extra")); ex.Has("dxGiam") {
				ex = ex.Clone()
				ex.Delete("dxGiam")
				l.Set("extra", ex)
			}
		}
		if h.gia {
			zero(l, "donGiaVon", "lnPct")
		}
	})
}

// stripHist: lịch sử báo giá bỏ số bị ẩn: snap.lines, snap.pt và key (chuỗi JSON [lines, cover, opt, nodes, proj, pt, gd] của
// bgSnapKey_). key dựng lại từ chính phần đã bỏ số nên vẫn khớp khoá mà giao diện của người đó tự tính.
func stripHist(v any, h blobHide) any {
	return mapEach(v, func(e *omap.Map) {
		if sn := jsval.AsMap(e.Val("snap")); sn != nil {
			sn = sn.Clone()
			if sn.Has("lines") {
				sn.Set("lines", stripSnapLines(sn.Val("lines"), h))
			}
			if h.pt && sn.Has("pt") {
				sn.Set("pt", stripPT(sn.Val("pt")))
			}
			e.Set("snap", sn)
		}
		if k, ok := e.Get("key"); ok {
			e.Set("key", stripKey(jsval.AsString(k), h))
		}
	})
}

// stripKey: khoá đọc không ra -> "" (không để lọt số).
func stripKey(key string, h blobHide) string {
	v, err := omap.DecodeString(key)
	arr, ok := v.([]any)
	if err != nil || !ok || len(arr) < 6 {
		return ""
	}
	out := append([]any(nil), arr...)
	out[0] = stripSnapLines(arr[0], h)
	if h.pt {
		out[5] = stripPT(arr[5])
	}
	s, err := omap.MarshalString(out)
	if err != nil {
		return ""
	}
	return s
}

// cpCfgWith: cpCfg với biên tối thiểu / biên mục tiêu lấy theo cur (cur không có -> bỏ khi drop). Biên + giá bán suy ra giá vốn.
func cpCfgWith(v any, cur *omap.Map, drop bool) any {
	m, ok := v.(*omap.Map)
	if !ok && cur == nil {
		return v
	}
	out := m.Clone()
	for _, k := range []string{"minBien", "bienMT"} {
		if x, ok := cur.Get(k); ok {
			out.Set(k, x)
		} else if drop {
			out.Delete(k)
		}
	}
	return out
}

// mhExtraWith: mhExtra {ncc: {rows: [{id, donGia...}]}} với đơn giá của hàng thêm tay lấy theo cur (cùng NCC + id hàng); không có
// -> 0 khi drop.
func mhExtraWith(v any, cur *omap.Map, drop bool) any {
	m, ok := v.(*omap.Map)
	if !ok {
		return v
	}
	out := m.Clone()
	m.Each(func(ncc string, x any) {
		e, ok := x.(*omap.Map)
		if !ok || !e.Has("rows") {
			return
		}
		old := map[string]any{}
		for _, r := range jsval.AsArray(jsval.AsMap(cur.Val(ncc)).Val("rows")) {
			if rm := jsval.AsMap(r); rm != nil && rm.Has("donGia") {
				old[jsval.S(rm.Val("id"))] = rm.Val("donGia")
			}
		}
		out.Set(ncc, e.Clone().Set("rows", mapEach(e.Val("rows"), func(r *omap.Map) {
			if p, ok := old[jsval.S(r.Val("id"))]; ok {
				r.Set("donGia", p)
			} else if drop {
				zero(r, "donGia")
			}
		})))
	})
	return out
}

// ───────────── ghi dữ liệu rời ─────────────

const (
	msgBlob  = "Tài khoản không xem được giá nên không ghi đè được dữ liệu này — tải lại trang rồi thử lại"
	msgStale = "Quyền xem giá vừa thay đổi, dữ liệu đang mở là bản thiếu giá — tải lại trang rồi thử lại"
)

func deniedErr(label string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền sửa " + label + " ở QS")
}

// itemRef: 1 mục nhỏ ở 1 tab QS (khoá theo catalog.json của module access).
type itemRef struct{ tab, item string }

var (
	vatItems    = []itemRef{{"boc", "kpiVat"}, {"chiphi", "kpiVat"}, {"duan", "statVat"}}
	ptDgntItems = []itemRef{{"boc", "ptDgnt"}}
)

// itemLocked: bị bỏ quyền sửa - có ít nhất 1 chỗ a được sửa tab mà mục bị bỏ, và không còn chỗ nào sửa được mục.
func (s *Service) itemLocked(ctx context.Context, a *actor.Actor, items []itemRef) bool {
	if s.access == nil || a == nil {
		return false
	}
	denied := make([]bool, len(items))
	n := 0
	for i, it := range items {
		if contracts.ItemDenied(s.access, ctx, a, "qs", it.tab, it.item, "edit") {
			denied[i] = true
			n++
		}
	}
	if n == 0 {
		return false
	}
	for i, it := range items {
		if denied[i] {
			continue
		}
		if ok, err := s.access.Can(ctx, a, "qs", it.tab, "edit"); err == nil && ok {
			return false
		}
	}
	return true
}

// UpdateProjectFor: UpdateProject; người bị bỏ quyền sửa VAT không đổi được vat (gửi lại giá trị đang lưu thì được).
func (s *Service) UpdateProjectFor(ctx context.Context, a *actor.Actor, maDA, fields any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, maDA); err != nil { // dự án Dezon được chia sẻ: chỉ xem
		return nil, err
	}
	if f := jsval.AsMap(fields); f.Has("vat") && s.itemLocked(ctx, a, vatItems) {
		cur, err := s.GetProject(ctx, maDA)
		if err != nil {
			return nil, err
		}
		if cur != nil && qscore.N(cur.Val("vat")) != qscore.N(f.Val("vat")) {
			return nil, deniedErr("VAT")
		}
	}
	return s.UpdateProject(ctx, maDA, fields)
}

// storedVal: giá trị đang lưu của khoá k ở ma (cài đặt công ty hoặc dữ liệu dự án); chưa có -> nil.
func (s *Service) storedVal(ctx context.Context, ma, k string) (any, error) {
	var rows []*omap.Map
	var err error
	if ma == ctyKey(ctx) {
		rows, err = s.repo.ListCompanySettings(ctx, !jsval.Truthy(ctyID(ctx)))
	} else {
		rows, err = s.repo.ListProjDataKV(ctx, ma)
		if daDataThieuBang(err) || daDataCamQuyen(err) { // lần ghi ngay sau báo lỗi đúng như cũ
			rows, err = nil, nil
		}
	}
	if err != nil {
		return nil, err
	}
	var cur any
	for _, r := range rows {
		if jsval.S(r.Val("khoa")) == k {
			cur = r.Val("gia_tri")
		}
	}
	return cur, nil
}

// scopeBlob: giá trị sẽ lưu khi a ghi khoá k. skip = không ghi gì (coi như đã xong). Không vướng quyền -> giaTri nguyên vẹn.
// an: nhóm client bị ẩn lúc đọc (claimedHide) - ghép theo HỢP với nhóm đang bị ẩn; nhóm chỉ do client khai không xoá số gửi lên
// mà bản đang lưu chưa có.
func (s *Service) scopeBlob(ctx context.Context, a *actor.Actor, ma, k string, giaTri, an any) (v any, skip bool, err error) {
	if s.access == nil || a == nil {
		return giaTri, false, nil
	}
	var cur any
	switch k {
	case "ptVat", "vatHm":
		if !s.itemLocked(ctx, a, vatItems) {
			return giaTri, false, nil
		}
		if cur, err = s.storedVal(ctx, ma, k); err != nil {
			return nil, false, err
		}
		// ptVat đi kèm mỗi lần lưu bảng Phần thô: chưa lưu riêng (theo VAT dự án) hoặc không đổi thì bỏ qua
		if (k == "ptVat" && (jsval.IsNullish(cur) || qscore.N(cur) == qscore.N(giaTri))) || sameJSON(cur, giaTri) {
			return giaTri, true, nil
		}
		return nil, false, deniedErr("VAT")
	case "bgHist", "phanTho", "cpCfg", "mhExtra", "mhPay":
	default:
		return giaTri, false, nil
	}
	if k == "phanTho" { // hạng mục Phần thô bị ẩn (lúc đọc hoặc bây giờ): giữ bảng đang lưu, bỏ qua bản gửi lên
		cr, err := s.catRules(ctx, a)
		if err != nil {
			return nil, false, err
		}
		if ptCatHidden(cr) || claimedGroup(an, catPtAn) {
			return giaTri, true, nil
		}
	}
	now, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, false, err
	}
	var cr contracts.CatRules
	if k == "bgHist" {
		if cr, err = s.catRules(ctx, a); err != nil {
			return nil, false, err
		}
	}
	var ow *chuView // theo người tạo: luật hiện tại hoặc client khai đã nhận bản cắt
	if k == "bgHist" || k == "phanTho" || k == "mhPay" {
		if ow, err = s.chuOf(ctx, a, an); err != nil {
			return nil, false, err
		}
	}
	h := now.or(claimedHide(an))
	lockPT := k == "phanTho" && !h.pt && s.itemLocked(ctx, a, ptDgntItems)
	switch {
	case k == "bgHist" && (h.any() || cr != nil || claimedCat(an) || ow != nil), k == "phanTho" && (h.pt || lockPT || ow != nil),
		(k == "cpCfg" || k == "mhExtra") && h.von:
	case k == "mhPay" && now.von:
		return nil, false, deniedErr("Đề xuất thanh toán")
	case k == "mhPay" && h.von: // client không nhận được mhPay lúc đọc
	case k == "mhPay" && ow != nil: // theo người tạo: nhà cung cấp có dòng bị ẩn giữ bản đang lưu
	default:
		return giaTri, false, nil
	}
	if cur, err = s.storedVal(ctx, ma, k); err != nil {
		return nil, false, err
	}
	switch k {
	case "mhPay":
		if !h.von {
			if err := ow.load(ctx, s, true, true); err != nil {
				return nil, false, err
			}
			hid, all, err := ow.mhHidden(ctx, s, ma)
			if err != nil {
				return nil, false, err
			}
			v, err = mhPayMerge(cur, giaTri, hid, all)
			return v, false, err
		}
		if hasVal(cur) && !sameJSON(cur, giaTri) {
			return nil, false, apperr.Forbidden(msgStale)
		}
		return giaTri, false, nil
	case "cpCfg":
		return cpCfgWith(giaTri, jsval.AsMap(cur), now.von), false, nil
	case "mhExtra":
		if jsval.AsMap(giaTri) == nil && jsval.AsMap(cur) != nil {
			return nil, false, apperr.Forbidden(msgBlob)
		}
		return mhExtraWith(giaTri, jsval.AsMap(cur), now.von), false, nil
	case "phanTho":
		in, ok := giaTri.([]any)
		if !ok {
			if len(jsval.AsArray(cur)) > 0 {
				return nil, false, apperr.Forbidden(msgBlob)
			}
			return giaTri, false, nil
		}
		v = in
		if h.pt || lockPT {
			v = mergePT(jsval.AsArray(cur), in, h.pt, now.pt)
		}
		if ow != nil {
			if err := ow.load(ctx, s, false, true); err != nil {
				return nil, false, err
			}
			v, _ = ow.ptMerge(jsval.AsArray(cur), v.([]any))
		}
		return v, false, nil
	}
	in, ok := giaTri.([]any)
	if !ok {
		if len(jsval.AsArray(cur)) > 0 {
			return nil, false, apperr.Forbidden(msgBlob)
		}
		return giaTri, false, nil
	}
	v, err = s.mergeHistCat(ctx, ma, jsval.AsArray(cur), in, h, now, cr, ow)
	return v, false, err
}

// hasVal: bản đang lưu có nội dung (không phải null, {} hay []).
func hasVal(v any) bool {
	switch x := v.(type) {
	case []any:
		return len(x) > 0
	case *omap.Map:
		return x != nil && len(x.Keys()) > 0
	}
	return !jsval.IsNullish(v)
}

func sameJSON(a, b any) bool {
	x, e1 := omap.MarshalString(a)
	y, e2 := omap.MarshalString(b)
	return e1 == nil && e2 == nil && x == y
}

// ptRow: 1 dòng của bảng Phần thô kèm chỗ đứng. sec = tên hạng mục + loại; vis = các trường ai cũng thấy; bare = vis trừ tên.
type ptRow struct {
	it             *omap.Map
	sec, n, mode   string
	vis, bare, dvt string
	ii, secLen     int
	used           bool
}

func ptRows(list []any) []*ptRow {
	var out []*ptRow
	for _, x := range list {
		sec := jsval.AsMap(x)
		items := jsval.AsArray(sec.Val("items"))
		k := jsval.S(sec.Val("t")) + "\x00" + jsval.S(jsval.Or(sec.Val("loai"), "kt_chitiet"))
		mode := jsval.S(sec.Val("mode"))
		for i, y := range items {
			it := jsval.AsMap(y)
			if it == nil {
				continue
			}
			bare := ""
			for _, f := range []string{"dvt", "kl", "dt", "hs", "dg", "gc"} {
				bare += "\x00" + jsval.S(it.Val(f))
			}
			n := jsval.S(it.Val("n"))
			out = append(out, &ptRow{it: it, sec: k, n: n, mode: mode, vis: n + bare, bare: bare, dvt: jsval.S(it.Val("dvt")), ii: i,
				secLen: len(items)})
		}
	}
	return out
}

// mergePT: bảng Phần thô gửi lên (in) với giá nhà thầu lấy theo bản đang lưu (cur). Dòng không có mã nên ghép lần lượt từ chặt
// tới lỏng: giống hệt, cùng hạng mục + tên, chuyển hạng mục, đổi tên, sửa tại chỗ; dòng nhân bản lấy theo dòng cùng tên.
// hidden: người gửi không thấy giá nhà thầu (ptVonF theo bản lưu); không hidden = chỉ bị bỏ quyền sửa dgnt (dgnt, giaNCC, ckNT,
// mkPct theo bản lưu).
// drop (chỉ khi hidden): số bản lưu không có thì bỏ (dòng mới = 0); không drop = giữ số gửi lên.
// in không bị sửa.
func mergePT(cur, in []any, hidden, drop bool) any {
	res := mapEach(in, func(sec *omap.Map) {
		if sec.Has("items") {
			sec.Set("items", mapEach(sec.Val("items"), func(*omap.Map) {}))
		}
	})
	old, rows := ptRows(cur), ptRows(res.([]any))
	src := matchPT(old, rows, hidden)
	for i, r := range rows {
		o := src[i]
		if o == nil {
			if drop {
				zero(r.it, ptVonF...)
				r.it.Delete("_ttCost")
			}
			continue
		}
		dgnt, has := o.it.Get("dgnt")
		if has {
			r.it.Set("dgnt", dgnt)
		} else if drop {
			zero(r.it, "dgnt")
		}
		// giá cost, CK nhà thầu: đúng bản lưu (vắng = bỏ); % LN / giá vốn mục tiêu: đổi đơn giá thì tính lại từ giá nhà thầu thật
		// (ptMkTuDg_), không thì theo bản lưu
		for _, k := range []string{"giaNCC", "ckNT"} {
			if x, ok := o.it.Get(k); ok {
				r.it.Set(k, x)
			} else {
				r.it.Delete(k)
			}
		}
		v, dg := qscore.N(dgnt), qscore.N(r.it.Val("dg"))
		doiDg := v != 0 && dg != qscore.N(o.it.Val("dg"))
		mk, hasMk := o.it.Get("mkPct")
		switch {
		case doiDg && (hasMk || r.it.Has("mkPct")):
			r.it.Set("mkPct", jsval.Round((dg-v)/v*100*100)/100)
		case hasMk:
			r.it.Set("mkPct", mk)
		default:
			r.it.Delete("mkPct")
		}
		if !hidden {
			continue
		}
		if x, ok := o.it.Get("_ttCost"); ok {
			r.it.Set("_ttCost", x)
		} else {
			r.it.Delete("_ttCost")
		}
		ln, hasLn := o.it.Get("lnPct")
		switch {
		case doiDg: // đổi đơn giá: % lợi nhuận tính lại từ giá nhà thầu thật (ptLnTuDg_)
			p := 0.0
			if dg != 0 {
				p = jsval.Round((dg-v)/dg*100*100) / 100
			}
			r.it.Set("lnPct", p)
		case hasLn:
			r.it.Set("lnPct", ln)
		case drop:
			r.it.Delete("lnPct")
		}
		if tt, ok := o.it.Get("_ttnt"); ok { // giao diện tự tính lại khi mở
			r.it.Set("_ttnt", tt)
		} else {
			r.it.Delete("_ttnt")
		}
	}
	return res
}

// matchPT: dòng đang lưu (old) ứng với từng dòng gửi lên (rows), nil = dòng mới. Dòng không có mã nên ghép lần lượt từ chặt tới
// lỏng: giống hệt, cùng hạng mục + tên, chuyển hạng mục, đổi tên, sửa tại chỗ; loose: dòng nhân bản lấy theo dòng cùng tên.
func matchPT(old, rows []*ptRow, loose bool) []*ptRow {
	src := make([]*ptRow, len(rows))
	pass := func(ok func(o, r *ptRow) bool, reuse bool) {
		for i, r := range rows {
			if src[i] != nil {
				continue
			}
			for _, o := range old {
				if (reuse || !o.used) && ok(o, r) {
					o.used, src[i] = true, o
					break
				}
			}
		}
	}
	pass(func(o, r *ptRow) bool { return o.sec == r.sec && o.vis == r.vis }, false)
	pass(func(o, r *ptRow) bool { return o.sec == r.sec && r.n != "" && o.n == r.n && o.dvt == r.dvt }, false)
	pass(func(o, r *ptRow) bool { return o.sec == r.sec && r.n != "" && o.n == r.n }, false)
	pass(func(o, r *ptRow) bool { return r.n != "" && o.vis == r.vis }, false)
	pass(func(o, r *ptRow) bool { return r.n != "" && o.n == r.n }, false)
	pass(func(o, r *ptRow) bool { return o.sec == r.sec && o.bare == r.bare }, false)
	pass(func(o, r *ptRow) bool { return o.sec == r.sec && o.ii == r.ii && o.secLen == r.secLen }, false)
	if loose {
		pass(func(o, r *ptRow) bool { return r.n != "" && o.n == r.n && o.sec == r.sec }, true)
		pass(func(o, r *ptRow) bool { return r.n != "" && o.n == r.n }, true)
	}
	return src
}

// mergeHist: lịch sử báo giá khi người không thấy giá ghi: bản đã lưu giữ nguyên (không sửa, không mất), bản mới được điền số
// bị ẩn từ dòng / bảng Phần thô đang lưu rồi tính lại key; giữ 20 bản, 10 bản mới nhất còn bản chụp (như bgChot_).
// h = nhóm phải ghép, now = nhóm đang bị ẩn thật (xem scopeBlob).
func (s *Service) mergeHist(ctx context.Context, ma string, cur, in []any, h, now blobHide) (any, error) {
	return s.mergeHistCat(ctx, ma, cur, in, h, now, nil, nil)
}

// mergeHistCat: mergeHist; cr != nil (quyền hạng mục): trường của dòng bản chụp mới bị đặt rỗng lúc đọc lấy lại theo dòng đang
// lưu (dòng bị ẩn không có trong bản chụp của người đó). ow != nil (theo người tạo, owner_scope.go): giá của dòng bị ẩn theo chủ
// lấy lại theo dòng đang lưu (tờ bìa cộng lại phần chênh), Phần thô của bản chụp lấy lại theo bảng đang lưu.
func (s *Service) mergeHistCat(ctx context.Context, ma string, cur, in []any, h, now blobHide, cr contracts.CatRules,
	ow *chuView) (any, error) {
	id := func(m *omap.Map) string { return jsval.S(m.Val("ver")) + "|" + jsval.S(m.Val("at")) }
	have := map[string]bool{}
	for _, x := range cur {
		if m := jsval.AsMap(x); m != nil {
			have[id(m)] = true
		}
	}
	out := append([]any(nil), cur...)
	var byID map[string]*omap.Map
	for _, x := range in {
		m := jsval.AsMap(x)
		if m == nil || have[id(m)] {
			continue
		}
		m = m.Clone()
		if ow != nil { // "_an" của phiên bản (tong / sub bị ẩn, chuView.hist) là dấu lúc đọc, không lưu
			m.Delete(anKey)
		}
		if sn := jsval.AsMap(m.Val("snap")); sn != nil {
			sn = sn.Clone()
			if (h.von || h.gia || cr != nil || ow != nil) && sn.Has("lines") {
				if byID == nil {
					byID = map[string]*omap.Map{}
					if s.lines != nil {
						ls, err := s.lines.GetLines(ctx, ma)
						if err != nil {
							return nil, err
						}
						for _, l := range ls {
							byID[jsval.S(jsval.Get(l, "lineId"))] = jsval.AsMap(l)
						}
					}
				}
				sn.Set("lines", mapEach(sn.Val("lines"), func(l *omap.Map) {
					src := byID[jsval.S(l.Val("lineId"))]
					fillSnapLine(l, src, h)
					s.fillCatLine(l, src, cr)
				}))
				if ow != nil {
					if err := ow.load(ctx, s, true, true); err != nil { // dòng từ công tác: cần cả thư viện công tác
						return nil, err
					}
					before := sn.Val("lines")
					after := mapEach(before, func(l *omap.Map) { ow.fillSnap(l, byID[jsval.S(l.Val("lineId"))]) })
					sn.Set("lines", after)
					if cv, ok := sn.Get("cover"); ok {
						sn.Set("cover", coverShift(cv, jsval.AsArray(before), jsval.AsArray(after)))
					}
				}
			}
			if pt, ok := sn.Val("pt").([]any); ok && (h.pt || ow != nil) {
				cv, err := s.storedVal(ctx, ma, "phanTho")
				if err != nil {
					return nil, err
				}
				var v any = pt
				if h.pt {
					v = mergePT(jsval.AsArray(cv), pt, true, now.pt)
					for _, r := range ptRows(v.([]any)) { // bản chụp giữ _ttnt / _ttCost đã tính: tính lại từ giá thật (ptSecTotals)
						if t, ok := r.it.Get("_kl"); ok && !jsval.IsNullish(r.it.Val("_tt")) {
							r.it.Set("_ttnt", qscore.Round0(qscore.N(t)*qscore.N(r.it.Val("dgnt"))))
							if c := qscore.N(r.it.Val("giaNCC")); c != 0 {
								r.it.Set("_ttCost", qscore.Round0(qscore.N(t)*c))
							}
						}
					}
				}
				if ow != nil {
					if err := ow.load(ctx, s, false, true); err != nil {
						return nil, err
					}
					var rows []*ptRow
					before := v
					v, rows = ow.ptMerge(jsval.AsArray(cv), v.([]any))
					for _, r := range rows {
						if r.mode == "item" && r.it.Has("_kl") {
							ptTotals(r.it)
						}
					}
					// tờ bìa (mục 3.1 / 3) chụp từ bảng đã cắt: cộng lại phần tổng Phần thô bị ẩn
					if c, ok := sn.Get("cover"); ok {
						sn.Set("cover", ptCoverShift(c, before, v))
					}
				}
				sn.Set("pt", v)
			}
			m.Set("snap", sn)
			if key, err := snapKey(sn); err == nil {
				m.Set("key", key)
			}
		}
		out = append(out, m)
	}
	if n := len(out) - 20; n > 0 {
		out = out[n:]
	}
	for i := range out {
		if m := jsval.AsMap(out[i]); i < len(out)-10 && m != nil && jsval.Truthy(m.Val("snap")) {
			out[i] = m.Clone().Set("snap", nil)
		}
	}
	return out, nil
}

// fillSnapLine: điền số bị ẩn của dòng bản chụp từ dòng đang lưu (src nil = dòng đã mất, giữ như gửi lên).
func fillSnapLine(l, src *omap.Map, h blobHide) {
	if src == nil {
		return
	}
	if h.von {
		l.Set("chietKhau", src.Val("chietKhau"))
		if dx, ok := jsval.AsMap(src.Val("extra")).Get("dxGiam"); ok {
			l.Set("extra", jsval.AsMap(l.Val("extra")).Clone().Set("dxGiam", dx))
		}
	}
	if h.gia {
		l.Set("donGiaVon", src.Val("donGiaVon")).Set("lnPct", src.Val("lnPct"))
	}
}

// ───────────── quyền hạng mục của lịch sử báo giá ─────────────

// catSnapLines: dòng bản chụp theo quyền hạng mục (histTabs, như dòng của giao diện): bỏ dòng bị ẩn, số bị bỏ xem = 0, chữ bị bỏ
// xem bỏ hẳn khoá (bgSnap_ không chụp chữ rỗng) để key khớp. Bộ đọc dòng không cài CatLines -> [] (đóng).
func (s *Service) catSnapLines(v any, cr contracts.CatRules) any {
	arr, ok := v.([]any)
	if !ok {
		return v
	}
	lc, ok := s.lines.(lineCatter)
	if !ok {
		return []any{}
	}
	out := lc.CatLines(cr, histTabs, arr)
	if out == nil {
		out = []any{}
	}
	for i, x := range out {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			continue
		}
		var drop []string
		m.Each(func(k string, v any) {
			if v == "" {
				drop = append(drop, k)
			}
		})
		if len(drop) > 0 {
			m = m.Clone()
			for _, k := range drop {
				m.Delete(k)
			}
			out[i] = m
		}
	}
	return out
}

// snapTT = ttBan_ (frontend lib/calc.js) trên dòng bản chụp.
func snapTT(l any) float64 {
	n := func(k string) float64 { return jsval.Num0(jsval.Get(l, k)) }
	return jsval.Round(n("soLuong") * jsval.Round(n("donGiaBan")*(1-n("ckKhach")/100)))
}

// snapSum: số dòng + tổng thành tiền bán của các dòng bản chụp thuộc mục stt.
func snapSum(lines []any, stt string) (cnt int, sum float64) {
	for _, l := range lines {
		if qscore.InCode(jsval.Get(l, "nhom"), stt) {
			cnt++
			sum += snapTT(l)
		}
	}
	return cnt, sum
}

// catCover: mục tờ bìa của bản chụp: bỏ mục có stt bị ẩn ở tab Xuất báo giá; mục LÁ có dòng bị bỏ / bị che giá (so lines với
// seen = catSnapLines(lines)) trừ phần thành tiền người này không thấy, như số giao diện tự cộng từ dòng thấy được.
func catCover(v any, lines, seen []any, cr contracts.CatRules) any {
	arr, ok := v.([]any)
	if !ok {
		return v
	}
	out := []any{}
	for _, x := range arr {
		if m, ok := x.(*omap.Map); ok && m != nil && cr.Hidden("export", jsval.S(m.Val("stt"))) {
			continue
		}
		out = append(out, x)
	}
	return coverShift(out, lines, seen)
}

// coverShift: bản sao tờ bìa v với mục LÁ có dòng thuộc mục khác nhau giữa from và to (số dòng hoặc tổng thành tiền bán): chiPhi
// cộng phần chênh (to - from), không âm. Không phải mảng -> chính v.
func coverShift(v any, from, to []any) any {
	arr, ok := v.([]any)
	if !ok {
		return v
	}
	out := make([]any, len(arr))
	copy(out, arr)
	for i, x := range out {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			continue
		}
		st := jsval.S(m.Val("stt"))
		leaf := true
		for _, y := range out {
			if s := jsval.S(jsval.Get(y, "stt")); s != st && strings.HasPrefix(s, st+".") {
				leaf = false
				break
			}
		}
		if !leaf {
			continue
		}
		n0, t0 := snapSum(from, st)
		n1, t1 := snapSum(to, st)
		if n0 != n1 || t0 != t1 {
			out[i] = m.Clone().Set("chiPhi", jsval.Round(math.Max(0, qscore.N(m.Val("chiPhi"))-(t0-t1))))
		}
	}
	return out
}

// catSnap: lines + cover của 1 bản chụp (hoặc của key) theo quyền hạng mục.
func (s *Service) catSnap(lines, cover any, cr contracts.CatRules) (any, any) {
	seen := s.catSnapLines(lines, cr)
	return seen, catCover(cover, jsval.AsArray(lines), jsval.AsArray(seen), cr)
}

// catHist: lịch sử báo giá theo quyền hạng mục: snap.lines, snap.cover, snap.pt (ptHid: [] như bgSnap_ khi không có bảng Phần
// thô) và key (dựng lại từ phần đã lọc).
func (s *Service) catHist(v any, cr contracts.CatRules, ptHid bool) any {
	return mapEach(v, func(e *omap.Map) {
		if sn := jsval.AsMap(e.Val("snap")); sn != nil {
			sn = sn.Clone()
			ls, cv := s.catSnap(sn.Val("lines"), sn.Val("cover"), cr)
			if sn.Has("lines") {
				sn.Set("lines", ls)
			}
			if sn.Has("cover") {
				sn.Set("cover", cv)
			}
			if ptHid && sn.Has("pt") {
				sn.Set("pt", []any{})
			}
			e.Set("snap", sn)
		}
		if k, ok := e.Get("key"); ok {
			e.Set("key", s.catKey(jsval.AsString(k), cr, ptHid))
		}
	})
}

// catKey: key của bản chụp (xem stripKey) theo quyền hạng mục; đọc không ra -> "".
func (s *Service) catKey(key string, cr contracts.CatRules, ptHid bool) string {
	v, err := omap.DecodeString(key)
	arr, ok := v.([]any)
	if err != nil || !ok || len(arr) < 6 {
		return ""
	}
	out := append([]any(nil), arr...)
	out[0], out[1] = s.catSnap(arr[0], arr[1], cr)
	if ptHid {
		out[5] = []any{}
	}
	k, err := omap.MarshalString(out)
	if err != nil {
		return ""
	}
	return k
}

// fillCatLine: trường của dòng bản chụp mới mà người ghi không thấy (CatLines đặt rỗng ở histTabs, cùng luật lúc đọc) lấy theo
// dòng đang lưu src.
func (s *Service) fillCatLine(l, src *omap.Map, cr contracts.CatRules) {
	lc, ok := s.lines.(lineCatter)
	if cr == nil || src == nil || !ok {
		return
	}
	seen := lc.CatLines(cr, histTabs, []any{src})
	if len(seen) == 0 {
		return // dòng bị ẩn: người ghi không có dòng này trong bản chụp
	}
	m := jsval.AsMap(seen[0])
	for _, k := range snapFields {
		v := src.Val(k)
		if !jsval.IsNullish(v) && v != "" && !sameJSON(m.Val(k), v) {
			l.Set(k, v)
		}
	}
}

// snapFields = BG_SNAP_F (frontend lib/quote.js): trường của dòng bản chụp (trừ lineId, extra).
var snapFields = []string{"nhom", "tang", "khuVuc", "maBanVe", "maSP", "ten", "thuongHieu", "ncc", "moTa", "kichThuoc", "hinhAnh", "dvt",
	"soLuong", "donGiaVon", "chietKhau", "lnPct", "donGiaBan", "ckKhach", "trangThai", "ghiChu"}

// snapKey = bgSnapKey_ (frontend lib/quote.js): JSON của [lines, cover, opt, nodes, proj, pt, gd] với khoá xếp theo tên, bỏ null.
func snapKey(sn *omap.Map) (string, error) {
	parts := []any{}
	for _, k := range []string{"lines", "cover", "opt", "nodes", "proj", "pt"} {
		parts = append(parts, sorted(sn.Val(k)))
	}
	return omap.MarshalString(append(parts, sorted(jsval.Or(sn.Val("gd"), nil))))
}

// sorted = bgXep_.
func sorted(v any) any {
	switch x := v.(type) {
	case []any:
		out := make([]any, len(x))
		for i, y := range x {
			out[i] = sorted(y)
		}
		return out
	case *omap.Map:
		if x == nil {
			return nil
		}
		ks := x.Keys()
		sort.Slice(ks, func(i, j int) bool { return strings.Compare(ks[i], ks[j]) < 0 })
		out := omap.NewSized(len(ks))
		for _, k := range ks {
			if y := x.Val(k); !jsval.IsNullish(y) {
				out.Set(k, sorted(y))
			}
		}
		return out
	}
	return v
}
