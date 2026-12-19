package takeoff

// Phân quyền mục nhỏ (cấp 4, chỉ bản Go) của dòng bóc tách: số nhạy cảm bị ẩn ở MỌI tab (contracts.SecureHidden) không ra khỏi
// máy chủ và không bị người không thấy ghi đè; trường bị bỏ quyền sửa (contracts.ItemDenied "edit") bị từ chối 403.
//   - von    : chietKhau, thanhTienVon, giamGiaNcc, extra.dxGiam
//   - giaNCC : donGiaVon, lnPct (giá bán + % lợi nhuận suy ra giá bán lẻ nên sửa lnPct cũng cần thấy giaNCC)
// Hàm lõi (GetLines / AddLine / UpdateLine...) giữ nguyên; các hàm ...For ở đây bọc ngoài, dùng chung cho cổng rpc và REST.
// Chưa nối Access hoặc không bị ẩn / bị bỏ gì: trả / ghi y như cũ, không đọc thêm database.

import (
	"context"
	"strings"
	"sync"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// lineHide: nhóm số nhạy cảm đang bị ẩn với người gọi. ban (chỉ quyền theo người tạo, owner_scope.go): đơn giá bán, đơn giá NET,
// thành tiền bán (suy ra giá bán lẻ của sản phẩm nguồn / đơn giá của công tác nguồn) và %LN (giá vốn + %LN suy ra giá bán).
type lineHide struct{ von, gia, ban bool }

func (h lineHide) any() bool { return h.von || h.gia || h.ban }

func (h lineHide) or(o lineHide) lineHide {
	return lineHide{h.von || o.von, h.gia || o.gia, h.ban || o.ban}
}

// hideOf: lỗi đọc quyền thì trả lỗi, không coi là bị ẩn (client nhận số 0 rồi lưu lại là mất số thật). Luôn gọi TRƯỚC khi ghi:
// lỗi quyền không làm hỏng lệnh đã ghi xong.
func (s *Service) hideOf(ctx context.Context, a *actor.Actor) (h lineHide, err error) {
	if s.access == nil || a == nil {
		return lineHide{}, nil
	}
	if h.von, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "von"); err != nil {
		return lineHide{}, err
	}
	if h.gia, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "giaNCC"); err != nil {
		return lineHide{}, err
	}
	return h, nil
}

const dxGiamKey = "dxGiam" // extra.dxGiam: % đề xuất NCC giảm

// stripLine: bản sao dòng đã bỏ số nhạy cảm (đặt 0, giữ khoá và thứ tự; extra bỏ dxGiam). nil -> nil.
func stripLine(l *omap.Map, h lineHide) *omap.Map {
	if l == nil || !h.any() {
		return l
	}
	out := l.Clone()
	zero := func(keys ...string) {
		for _, k := range keys {
			if out.Has(k) {
				out.Set(k, 0.0)
			}
		}
	}
	if h.von {
		zero("chietKhau", "thanhTienVon", "giamGiaNcc")
		if ex := jsval.AsMap(out.Val("extra")); ex.Has(dxGiamKey) {
			ex = ex.Clone()
			ex.Delete(dxGiamKey)
			out.Set("extra", ex)
		}
	}
	if h.gia {
		zero("donGiaVon", "lnPct")
	}
	if h.ban {
		zero("lnPct", "donGiaBan", "donGia", "thanhTienBan")
	}
	return out
}

// VisibleLines: dòng (dạng lineToObj) mà a được thấy. Không bị ẩn gì -> trả chính slice đưa vào; ngược lại slice mới gồm bản sao
// (quyền hạng mục: bỏ dòng không tab nào thấy, đặt rỗng trường bị bỏ xem - cat_scope.go; quyền theo chủ: owner_scope.go).
func (s *Service) VisibleLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error) {
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.ownerOf(ctx, a)
	if err != nil {
		return nil, err
	}
	if !h.any() && cr == nil && ow == nil {
		return lines, nil
	}
	out := make([]any, len(lines))
	for i, l := range lines {
		if m, ok := l.(*omap.Map); ok {
			out[i] = stripLine(m, h)
		} else {
			out[i] = l
		}
	}
	out = ow.lines(out)
	if cr != nil {
		out = newCatView(cr, lineTabs).lines(out)
	}
	return out, nil
}

// GetLinesFor: GetLines cho người xem a (dự án Dezon được chia sẻ: shared.go).
func (s *Service) GetLinesFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	if ctx2, sh, ok, err := s.openShared(ctx, a, maDA); err != nil {
		return nil, err
	} else if ok {
		return s.sharedLines(ctx, ctx2, a, sh, maDA)
	}
	r, err := s.GetLines(ctx, maDA)
	if err != nil {
		return nil, err
	}
	return s.VisibleLines(ctx, a, r)
}

// AddLineFor: AddLineGated; người không thấy giá thì máy chủ tự điền giá (fillAdd) rồi trả dòng đã bỏ số nhạy cảm.
func (s *Service) AddLineFor(ctx context.Context, a *actor.Actor, maDA, product, soLuong any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, maDA); err != nil {
		return nil, err
	}
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.ownerOf(ctx, a)
	if err != nil {
		return nil, err
	}
	if err := catCheckRow(cr, jsval.S(jsval.Or(jsval.AsMap(product).Val("nhom"), "")), "create"); err != nil {
		return nil, err
	}
	if p := jsval.AsMap(product); p != nil {
		product = ctIntoExtra(p)
		if ow != nil {
			product = ownerAddNorm(jsval.AsMap(product))
		}
	}
	// giá của nguồn bị ẩn theo chủ: máy chủ tự điền như người không thấy giá (giá trên dòng thuộc dự án)
	if p := jsval.AsMap(product); p != nil && ow.with(h, p).any() {
		hf := ow.with(h, p)
		f, srcH, err := s.fillAdd(ctx, a, ow, hf, maDA, p)
		if err != nil {
			return nil, err
		}
		// số vừa điền từ nguồn bị ẩn theo chủ: dòng sẽ lưu phải còn bị ẩn các nhóm đó
		if !ow.hideOf(addedLine(f)).covers(srcH.and(hf)) {
			return nil, apperr.Forbidden(msgSrcLech)
		}
		product = f
	}
	if p := jsval.AsMap(product); p != nil && cr != nil {
		f, sl, err := s.fillAddCat(ctx, a, cr, ow, maDA, p, soLuong)
		if err != nil {
			return nil, err
		}
		product, soLuong = f, sl
	}
	r, err := s.AddLineGated(ctx, maDA, product, soLuong)
	if err != nil {
		return nil, err
	}
	return newCatView(cr, lineTabs).line(ow.line(stripLine(r, h))), nil
}

// AddBlankLineFor: AddBlankLine cho người gọi a.
func (s *Service) AddBlankLineFor(ctx context.Context, a *actor.Actor, maDA, opts any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, maDA); err != nil {
		return nil, err
	}
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if err := catCheckRow(cr, jsval.S(jsval.Or(jsval.AsMap(opts).Val("nhom"), "")), "create"); err != nil {
		return nil, err
	}
	r, err := s.AddBlankLine(ctx, maDA, opts)
	if err != nil {
		return nil, err
	}
	return newCatView(cr, lineTabs).line(stripLine(r, h)), nil
}

// UpdateLineFor: UpdateLine cho người gọi a - bỏ khoá đang bị ẩn khỏi fields, từ chối trường bị bỏ quyền sửa (cả theo hạng mục).
func (s *Service) UpdateLineFor(ctx context.Context, a *actor.Actor, lineID, fields any) (*omap.Map, error) {
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.ownerOf(ctx, a)
	if err != nil {
		return nil, err
	}
	var next *omap.Map // người có luật theo chủ: định danh dòng sau khi sửa (nguồn điền giá)
	if f := jsval.AsMap(fields); f != nil && s.access != nil && a != nil {
		hl := h
		if ow != nil {
			if hl, next, f, err = s.ownerHideUpdate(ctx, ow, h, lineID, f); err != nil {
				return nil, err
			}
		}
		g, pf, err := s.scopeUpdate(ctx, a, hl, lineID, f, next)
		if err != nil {
			return nil, err
		}
		if err := ow.srcCheck(next, pf); err != nil {
			return nil, err
		}
		fields = g
	}
	if cr != nil {
		g, pf, err := s.catScopeUpdate(ctx, cr, lineID, jsval.AsMap(fields), next)
		if err != nil {
			return nil, err
		}
		if err := ow.srcCheck(next, pf); err != nil {
			return nil, err
		}
		if g != nil {
			fields = g
		}
	}
	if f := jsval.AsMap(fields); f != nil && ow != nil {
		g, err := s.ownerRefill(ctx, ow, lineID, f) // đổi nguồn của dòng đang bị ẩn giá theo chủ
		if err != nil {
			return nil, err
		}
		fields = g
	}
	r, err := s.UpdateLine(ctx, lineID, fields)
	if err != nil {
		return nil, err
	}
	return newCatView(cr, lineTabs).line(ow.line(stripLine(r, h))), nil
}

// DeleteLineFor: DeleteLine; người không thấy giá xoá dòng thì nhớ bản đầy đủ để hoàn tác (thêm lại dòng) không mất giá.
func (s *Service) DeleteLineFor(ctx context.Context, a *actor.Actor, lineID any) (*omap.Map, error) {
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.ownerOf(ctx, a)
	if err != nil {
		return nil, err
	}
	var old *omap.Map
	if h.any() || cr != nil || ow != nil {
		if old, err = s.catOldLine(ctx, lineID); err != nil {
			return nil, err
		}
		if old != nil {
			if err := catCheckRow(cr, jsval.S(old.Val("nhom")), "delete"); err != nil {
				return nil, err
			}
		}
		if ow.hideOf(old).any() { // dòng bị ẩn giá theo người tạo: xoá làm lộ chênh lệch ở tờ bìa / đơn mua hàng
			return nil, apperr.Forbidden(msgAnDoi)
		}
		if !h.any() && !newCatView(cr, lineTabs).blanks(old) {
			old = nil // không có gì bị che: hoàn tác gửi đủ dữ liệu
		}
	}
	r, err := s.DeleteLine(ctx, lineID)
	if err == nil && old != nil {
		s.deleted.push(delKey(a, old.Val("maDA")), old)
	}
	return r, err
}

// SaveLineAsProductFor: SaveLineAsProductGated; người không thấy giá bán lẻ không gửi được giá lên danh mục (sản phẩm có sẵn
// giữ giá đang lưu), người bị bỏ quyền sửa giá bán lẻ gửi giá thì bị từ chối.
func (s *Service) SaveLineAsProductFor(ctx context.Context, a *actor.Actor, line any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, jsval.Get(line, "maDA")); err != nil { // dòng của dự án Dezon được chia sẻ
		return nil, err
	}
	if p := jsval.AsMap(line); p != nil && s.access != nil && a != nil {
		h, err := s.hideOf(ctx, a)
		if err != nil {
			return nil, err
		}
		ow, err := s.ownerOf(ctx, a)
		if err != nil {
			return nil, err
		}
		if h = ow.with(h, p); h.gia || h.ban { // dòng có giá bị ẩn theo chủ nguồn: như không thấy giá
			p = p.Clone()
			for _, k := range []string{"gia", "donGiaVon", "donGiaBan"} {
				p.Delete(k)
			}
			line = p
		} else if qscore.N(jsval.Coalesce(p.Val("gia"), p.Val("donGiaBan"))) != 0 && s.itemLocked(ctx, a, giaSPItems) {
			return nil, deniedErr("Giá bán lẻ")
		}
	}
	return s.SaveLineAsProductGated(ctx, a, line)
}

// ───────────── trường bị bỏ quyền sửa ─────────────

// itemRef: 1 mục nhỏ ở 1 tab QS (khoá theo catalog.json của module access).
type itemRef struct{ tab, item string }

func itemAt(item string, tabs ...string) []itemRef {
	out := make([]itemRef, len(tabs))
	for i, t := range tabs {
		out[i] = itemRef{t, item}
	}
	return out
}

func joinItems(ls ...[]itemRef) []itemRef {
	var out []itemRef
	for _, l := range ls {
		out = append(out, l...)
	}
	return out
}

// lineField: khoá của updateLine <-> mục nhỏ có quyền "edit" ở các tab QS có bảng dòng.
type lineField struct {
	key, label string
	num        bool
	items      []itemRef
}

var (
	giaNCCItems = itemAt("giaNCC", "boc", "chiphi", "export", "duan")
	giaSPItems  = joinItems(giaNCCItems, itemAt("gia_ban_le", "sanpham"))
)

// lineFields: donGiaBan đi theo mọi cột đặt được giá bán (Giá bán, Markup, Margin, Lợi nhuận, % lợi nhuận).
var lineFields = []lineField{
	{"khuVuc", "Phòng", false, itemAt("khuVuc", "boc", "export", "duan")},
	{"maBanVe", "Mã số bản vẽ", false, itemAt("maBanVe", "boc", "export", "duan")},
	{"maSP", "Mã sản phẩm", false, itemAt("maSP", "boc", "export", "duan")},
	{"thuongHieu", "Thương hiệu", false, itemAt("thuongHieu", "boc", "export", "duan")},
	{"ncc", "Nhà cung cấp", false, itemAt("ncc", "boc", "export", "duan")},
	{"moTa", "Thông tin chính", false, itemAt("moTa", "boc", "export", "duan")},
	{"kichThuoc", "Thông số thiết kế", false, itemAt("kichThuoc", "boc", "export", "duan")},
	{"dvt", "Đơn vị tính", false, itemAt("dvt", "boc", "chiphi", "export", "duan")},
	{"soLuong", "Số lượng", true, itemAt("soLuong", "boc", "chiphi", "export", "duan")},
	{"donGiaVon", "Giá bán lẻ", true, giaNCCItems},
	{"chietKhau", "Chiết khấu của đại lý (%)", true, itemAt("chietKhau", "boc", "chiphi", "export", "duan")},
	{"lnPct", "Lợi nhuận dự kiến (%)", true, itemAt("lnPct", "boc", "chiphi", "export", "duan")},
	{"donGiaBan", "Giá bán", true, joinItems(itemAt("donGia", "boc", "chiphi", "export", "duan"), itemAt("lnPct", "boc", "chiphi", "export", "duan"),
		itemAt("markup", "boc", "chiphi", "export"), itemAt("margin", "boc", "chiphi", "export"), itemAt("lnVnd", "boc", "chiphi", "export"))},
	{"ckKhach", "Chiết khấu cho khách hàng (%)", true, itemAt("ckKhach", "boc", "chiphi", "export")},
	{"trangThai", "Trạng thái", false, itemAt("trangThai", "boc", "export")},
	{"ghiChu", "Ghi chú", false, itemAt("ghiChu", "boc", "export")},
	{"giamGiaNcc", "Giảm giá NCC (%)", true, itemAt("giamGiaNcc", "muahang")},
}

// extraFields: khoá trong extra có mục nhỏ riêng.
var extraFields = []lineField{
	{dxGiamKey, "Đề xuất giảm (%)", true, itemAt(dxGiamKey, "muahang")},
	{"ngayCanDat", "Ngày cần đặt", false, itemAt("ngayCanDat", "muahang")},
	{"tienDo", "Tiến độ hàng", false, itemAt("tienDo", "muahang")},
}

func deniedErr(label string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền sửa " + label + " ở QS")
}

// itemLocked: bị bỏ quyền sửa - có ít nhất 1 chỗ a được sửa tab mà mục bị bỏ, và không còn chỗ nào sửa được mục.
func (s *Service) itemLocked(ctx context.Context, a *actor.Actor, items []itemRef) bool {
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

func sameVal(a, b any, num bool) bool {
	if num {
		return qscore.N(a) == qscore.N(b)
	}
	return jsval.S(a) == jsval.S(b)
}

// scopeUpdate: fields sau khi áp quyền mục nhỏ. Không vướng gì -> chính f (không đọc database). src khác nil (người có luật
// theo chủ): chọn sản phẩm thì giá điền theo định danh dòng sau khi sửa (extra.spId, mã, tên của src), không theo f riêng.
// Trả kèm sản phẩm + nhóm số máy chủ vừa điền.
func (s *Service) scopeUpdate(ctx context.Context, a *actor.Actor, h lineHide, lineID any, f, src *omap.Map) (*omap.Map, priceFill, error) {
	locked := map[string]bool{}
	for _, fd := range lineFields {
		if f.Has(fd.key) && s.itemLocked(ctx, a, fd.items) {
			locked[fd.key] = true
		}
	}
	if f.Has("extra") {
		for _, fd := range extraFields {
			if s.itemLocked(ctx, a, fd.items) {
				locked["extra."+fd.key] = true
			}
		}
	}
	// chọn sản phẩm khác cho dòng (pickProduct): gửi mã kèm giá mà người không thấy giá không thể biết
	pick := f.Has("maSP") && (f.Has("donGiaVon") || f.Has("chietKhau") || f.Has("donGiaBan"))
	drop := (h.von && (f.Has("chietKhau") || f.Has("giamGiaNcc") || f.Has("extra"))) || (h.gia && (f.Has("donGiaVon") || f.Has("lnPct"))) ||
		(h.ban && (f.Has("donGiaBan") || f.Has("lnPct") || f.Has("donGiaVon"))) || (h.any() && pick)
	var pf priceFill
	if !drop && len(locked) == 0 {
		return f, pf, nil
	}
	rows, err := s.repo.FindLine(ctx, lineID)
	if err != nil {
		return nil, pf, err
	}
	if len(rows) == 0 || rows[0] == nil {
		return f, pf, nil // dòng đã mất: hàm lõi trả null
	}
	cur := lineToObj(rows[0])
	out := f.Clone()
	var sp *omap.Map
	if pick {
		rid, ma, like := f.Val("recordId"), f.Val("maSP"), f
		if src != nil { // giá theo đúng nguồn được lưu (srcFix đã chuyển recordId vào extra.spId)
			rid, ma, like = jsval.AsMap(src.Val("extra")).Val("spId"), src.Val("maSP"), src
		}
		if sp, err = s.findProduct(ctx, rid, ma, like); err != nil {
			return nil, pf, err
		}
	}
	if h.von {
		out.Delete("chietKhau")
		out.Delete("giamGiaNcc")
		if out.Has("extra") {
			out.Set("extra", keepDxGiam(out.Val("extra"), cur.Val("extra")))
		}
	}
	if h.gia {
		out.Delete("donGiaVon")
		out.Delete("lnPct")
	}
	if h.ban { // giữ giá bán đang lưu; chọn sản phẩm thì điền theo sản phẩm ngay dưới
		out.Delete("donGiaBan")
		out.Delete("lnPct")
	}
	if pick && h.any() {
		fillFromProduct(out, sp, h)
		if sp != nil {
			if von, _, _ := linePrice(sp); von != 0 {
				pf = priceFill{sp, h}
			}
		}
		// không có giá để điền: giữ giá bán đang lưu, không ghi 0
		if h.gia && out.Has("donGiaBan") && qscore.N(out.Val("donGiaBan")) == 0 {
			out.Delete("donGiaBan")
		}
	}
	// giá bán bị ẩn mà giá vốn đổi: ghim giá bán đang lưu (không tính lại từ %LN)
	if h.ban && out.Has("donGiaVon") && !out.Has("donGiaBan") {
		out.Set("donGiaBan", cur.Val("donGiaBan"))
	}
	for _, fd := range lineFields {
		v, ok := out.Get(fd.key)
		if !ok || !locked[fd.key] {
			continue
		}
		if sameVal(v, cur.Val(fd.key), fd.num) || (fd.key != "maSP" && sp != nil && sameVal(v, productVal(sp, fd.key), fd.num)) {
			continue // gửi lại giá trị đang lưu, hoặc giá trị đi kèm sản phẩm vừa chọn
		}
		return nil, pf, deniedErr(fd.label)
	}
	if out.Has("extra") {
		ne, ce := jsval.AsMap(out.Val("extra")), jsval.AsMap(cur.Val("extra"))
		for _, fd := range extraFields {
			if locked["extra."+fd.key] && !sameVal(ne.Val(fd.key), ce.Val(fd.key), fd.num) {
				return nil, pf, deniedErr(fd.label)
			}
		}
	}
	return out, pf, nil
}

// keepDxGiam: extra gửi lên với dxGiam lấy theo bản đang lưu. Không có gì phải giữ / bỏ -> chính extra gửi lên.
func keepDxGiam(in, cur any) any {
	im := jsval.AsMap(in)
	v, ok := jsval.AsMap(cur).Get(dxGiamKey)
	if !ok && !im.Has(dxGiamKey) {
		return in
	}
	out := im.Clone()
	if ok {
		out.Set(dxGiamKey, v)
	} else {
		out.Delete(dxGiamKey)
	}
	return out
}

// ───────────── điền giá cho người không thấy giá ─────────────

// linePrice = giaDongTuSP_ (frontend lib/calc.js): giá sản phẩm -> giá trên dòng.
func linePrice(sp *omap.Map) (von, ck, ban float64) {
	n := qscore.N
	if le := n(sp.Val("giaBanLe")); le > 0 {
		return le, jsval.Num0(sp.Val("ckDaiLy")), le
	}
	v := n(sp.Val("donGiaVon"))
	if ban = n(sp.Val("donGiaBan")); ban == 0 {
		ban = v
	}
	return v, 0, ban
}

// productVal: giá trị mà việc chọn sản phẩm sp đặt vào khoá k của dòng (pickProduct).
func productVal(sp *omap.Map, k string) any {
	von, ck, ban := linePrice(sp)
	switch k {
	case "donGiaVon":
		return von
	case "chietKhau":
		return ck
	case "donGiaBan":
		return ban
	case "dvt":
		return jsval.Or(sp.Val("dvt"), "Cái")
	case "thuongHieu", "ncc", "moTa", "kichThuoc":
		return sp.Val(k)
	}
	return jsval.Undefined
}

// fillFromProduct: đặt các khoá giá đang bị ẩn của p theo sản phẩm sp (sửa tại chỗ). Không có sản phẩm / sản phẩm chưa có giá
// -> không đổi gì. Giá bán chỉ thay khi người gửi không biết: 0, hoặc bằng giá đại lý (giaDongTuSP_ của giao diện lùi về giá
// đại lý khi không thấy giá bán lẻ), hoặc đang bị ẩn giá bán (h.ban: luôn theo sản phẩm).
func fillFromProduct(p, sp *omap.Map, h lineHide) {
	if sp == nil {
		return
	}
	von, ck, ban := linePrice(sp)
	if von == 0 {
		return
	}
	if h.von {
		p.Set("chietKhau", ck)
	}
	if h.gia {
		p.Set("donGiaVon", von)
		if cur := qscore.N(p.Val("donGiaBan")); h.ban || cur == 0 || cur == qscore.N(sp.Val("donGiaVon")) {
			p.Set("donGiaBan", ban)
		}
	} else if h.ban {
		p.Set("donGiaBan", ban)
	}
}

// findProduct: sản phẩm trong danh mục theo recordId, không có thì theo mã (trùng mã thì ưu tiên cùng tên, thông số). Không thấy -> nil.
func (s *Service) findProduct(ctx context.Context, recordID, ma any, like *omap.Map) (*omap.Map, error) {
	code, rid := normCode(ma), jsval.S(recordID)
	if code == "" && rid == "" {
		return nil, nil
	}
	cr, ok := s.saver.(contracts.CatalogReader)
	if !ok {
		return nil, nil
	}
	list, err := cr.GetProductsCached(ctx)
	if err != nil {
		return nil, err
	}
	var best *omap.Map
	top := -1
	for _, x := range list {
		m, _ := x.(*omap.Map)
		if m == nil {
			continue
		}
		if rid != "" && jsval.S(m.Val("recordId")) == rid {
			return m, nil
		}
		if code == "" || normCode(m.Val("ma")) != code {
			continue
		}
		n := 0
		for i, k := range []string{"moTa", "kichThuoc", "thuongHieu", "ten"} { // tên nặng nhất
			if jsval.S(m.Val(k)) == jsval.S(like.Val(k)) {
				n += 1 << i
			}
		}
		if n > top {
			best, top = m, n
		}
	}
	return best, nil
}

func normCode(v any) string { return strings.ToLower(jsval.Trim(jsval.S(v))) }

// fillAdd: bản sao payload thêm dòng với các khoá giá đang bị ẩn do máy chủ điền: nhân bản / hoàn tác xoá (payload là 1 dòng)
// lấy theo dòng nguồn (dòng vừa xoá hoặc đang có của dự án), còn lại theo sản phẩm trong danh mục, không có sản phẩm thì theo công
// tác nguồn (ow, quyền theo người tạo); không tìm thấy -> 0. Người có luật theo chủ (ow khác nil): ghi extra.spId / extra.ctId
// theo nguồn đã dùng; trả kèm nhóm bị ẩn theo chủ của nguồn đó (để kiểm dòng sẽ lưu còn bị ẩn).
func (s *Service) fillAdd(ctx context.Context, a *actor.Actor, ow *ownerView, h lineHide, maDA any, p *omap.Map) (*omap.Map, lineHide, error) {
	out := p.Clone()
	if h.von {
		out.Set("chietKhau", 0.0)
	}
	if h.gia {
		out.Set("donGiaVon", 0.0)
		if out.Has("lnPct") {
			out.Set("lnPct", 0.0)
		}
	}
	if h.ban {
		out.Delete("donGiaBan")
		if out.Has("lnPct") {
			out.Set("lnPct", 0.0)
		}
	}
	rid := p.Val("recordId")
	if !jsval.Truthy(rid) && (p.Has("maDA") || p.Has("thanhTienBan")) {
		lines, err := s.GetLines(ctx, maDA)
		if err != nil {
			return nil, lineHide{}, err
		}
		if src := bestLine(append(s.deleted.list(delKey(a, maDA)), lines...), p); src != nil {
			if h.von {
				out.Set("chietKhau", src.Val("chietKhau"))
				out.Set("extra", keepDxGiam(out.Val("extra"), src.Val("extra")))
			}
			if h.gia {
				out.Set("donGiaVon", src.Val("donGiaVon")).Set("lnPct", src.Val("lnPct"))
			}
			if h.ban {
				out.Set("donGiaBan", src.Val("donGiaBan"))
			}
			copyIdent(out, src) // giá của dòng nguồn chỉ đi cùng định danh của chính dòng đó
			return out, ow.hideOf(src), nil
		}
	}
	if h.von && out.Has("extra") {
		out.Set("extra", keepDxGiam(out.Val("extra"), nil))
	}
	if ow != nil && !jsval.Truthy(rid) {
		rid = jsval.AsMap(p.Val("extra")).Val("spId") // nguồn như hideOf: recordId, không có thì extra.spId
	}
	sp, err := s.findProduct(ctx, rid, jsval.Or(p.Val("ma"), p.Val("maSP")), p)
	if err != nil {
		return nil, lineHide{}, err
	}
	if sp == nil {
		ct := ow.ctSource(p)
		fillFromCt(out, ct, h)
		if ct == nil || ow == nil {
			return out, lineHide{}, nil
		}
		setExtra(out, "ctId", jsval.S(ct.Val("id")))
		return out, ow.ctHide(jsval.S(ct.Val("nguoiTao"))), nil
	}
	fillFromProduct(out, sp, h)
	if ow == nil {
		return out, lineHide{}, nil
	}
	setExtra(out, "spId", jsval.S(sp.Val("recordId")))
	return out, ow.prodHide(prodKey(sp)), nil
}

// copyIdent: đặt định danh nguồn của payload thêm dòng out (sửa tại chỗ) theo dòng nguồn src (dạng lineToObj): mã, tên, thông số,
// thương hiệu, đơn vị, extra.spId / ctId (không có thì bỏ) - giá chép từ dòng nguồn không mang sang định danh khác do client đặt.
func copyIdent(out, src *omap.Map) {
	out.Set("ma", src.Val("maSP"))
	if out.Has("maSP") {
		out.Set("maSP", src.Val("maSP"))
	}
	for _, k := range []string{"ten", "moTa", "kichThuoc", "thuongHieu", "dvt"} {
		out.Set(k, src.Val(k))
	}
	out.Delete("ctId")
	ex := jsval.AsMap(src.Val("extra"))
	for _, k := range []string{"spId", "ctId"} {
		setExtra(out, k, jsval.S(ex.Val(k)))
	}
}

// bestLine: dòng nguồn giống p nhất (cùng mã, hoặc cùng tên khi không có mã). Không có -> nil.
func bestLine(lines []any, p *omap.Map) *omap.Map {
	code, ten := normCode(jsval.Or(p.Val("maSP"), p.Val("ma"))), jsval.S(p.Val("ten"))
	var best *omap.Map
	top := -1
	for _, x := range lines {
		l, _ := x.(*omap.Map)
		if l == nil || normCode(l.Val("maSP")) != code || (code == "" && jsval.S(l.Val("ten")) != ten) {
			continue
		}
		n := 0
		for _, k := range []string{"ten", "moTa", "kichThuoc", "thuongHieu", "ncc", "nhom", "tang", "khuVuc", "maBanVe", "soLuong", "ckKhach", "ghiChu"} {
			if jsval.S(l.Val(k)) == jsval.S(p.Val(k)) {
				n++
			}
		}
		for _, k := range []string{"stt", "donGiaBan"} { // thứ tự + giá bán: gần như chắc là đúng dòng nguồn
			if qscore.N(l.Val(k)) == qscore.N(p.Val(k)) {
				n += 3
			}
		}
		if n > top {
			best, top = l, n
		}
	}
	return best
}

// delMemory: các dòng vừa xoá bởi người không thấy giá (chỉ trong bộ nhớ tiến trình, giữ delMax dòng gần nhất).
type delMemory struct {
	mu   sync.Mutex
	rows []delRow
}

type delRow struct {
	key  string
	line *omap.Map
}

const delMax = 500

func delKey(a *actor.Actor, maDA any) string { return jsval.S(a.CT) + "|" + jsval.S(maDA) }

func (d *delMemory) push(key string, line *omap.Map) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.rows = append(d.rows, delRow{key, line})
	if n := len(d.rows) - delMax; n > 0 {
		d.rows = append([]delRow(nil), d.rows[n:]...)
	}
}

// list: các dòng đã xoá của key, mới nhất trước.
func (d *delMemory) list(key string) []any {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []any
	for i := len(d.rows) - 1; i >= 0; i-- {
		if d.rows[i].key == key {
			out = append(out, d.rows[i].line)
		}
	}
	return out
}
