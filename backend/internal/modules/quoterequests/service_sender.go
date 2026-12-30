package quoterequests

import (
	"context"
	"fmt"
	"slices"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// noPrice: a không được xem giá nhà cung cấp báo = bị bỏ mục giaNcc của tab (access tự bỏ mục này khi Bóc tách đã bỏ giaNCC). SecureHiddenErr
// cố ý không tính mục này nên hỏi thẳng ItemDenied; gọi Can trước vì ItemDenied nuốt lỗi đọc quyền, mà lỗi thì phải báo chứ không trả giá trống.
func (s *Service) noPrice(ctx context.Context, a *actor.Actor) (bool, error) {
	if a.IsSuper() {
		return false, nil
	}
	if _, err := s.access.Can(ctx, a, module, tab, "view"); err != nil {
		return false, err
	}
	return contracts.ItemDenied(s.access, ctx, a, module, tab, priceItem, "view"), nil
}

// viewItems: dòng hàng a được thấy theo luật của Bóc tách (hạng mục, thương hiệu, người tạo) + mã các yêu cầu có dòng bị ẩn hoặc bị ẩn giá
// (thẻ của chúng không được có tổng: tổng trừ các dòng còn thấy là ra giá đang ẩn). Dòng bị ẩn giá: don_gia trống trên bản sao; ô Bóc tách
// để rỗng ở hạng mục của dòng cũng trống (blankItem).
func (s *Service) viewItems(ctx context.Context, a *actor.Actor, items []*omap.Map, k *priceKind) ([]*omap.Map, map[string]bool, error) {
	rules, err := s.itemRules(ctx, a, items)
	if err != nil || rules == nil {
		return items, nil, err
	}
	out, cut := []*omap.Map{}, map[string]bool{}
	addedRules(items, rules)
	for i, it := range items {
		if rules[i].Hidden || rules[i].NoCost || slices.Contains(rules[i].Blank, "soLuong") {
			cut[jsval.Str(it.Val("yeu_cau_id"))] = true
		}
		if rules[i].Hidden {
			continue
		}
		if rules[i].NoCost {
			it = it.Clone().Set("don_gia", nil)
		}
		if k != nil && k.ruleHides(rules[i]) {
			it = it.Clone().Set("gia_gui", nil)
		}
		out = append(out, blankItem(it, rules[i].Blank))
	}
	return out, cut, nil
}

// itemRules: luật của Bóc tách với a trên từng dòng của bản chụp items; nil = không bị giới hạn.
func (s *Service) itemRules(ctx context.Context, a *actor.Actor, items []*omap.Map) ([]contracts.SnapshotRule, error) {
	if s.scope == nil || a.IsSuper() || len(items) == 0 {
		return nil, nil
	}
	lines := make([]*omap.Map, len(items))
	for i, it := range items {
		lines[i] = omap.Of("lineId", jsval.Str(it.Val("dong_id")), "nhom", jsval.Str(it.Val("hang_muc")), "maSP", jsval.Str(it.Val("ma_sp")),
			"ten", jsval.Str(it.Val("ten_sp")), "dvt", jsval.Str(it.Val("dvt")), "thuongHieu", jsval.Str(it.Val("thuong_hieu")))
	}
	return s.scope.SnapshotRules(ctx, a, lines)
}

// addedRules: dòng nhà cung cấp thêm không có hạng mục nên luật theo hạng mục không chạm tới: theo các dòng khác của cùng yêu cầu: có dòng bị ẩn
// hoặc bị ẩn giá thì dòng thêm cũng không có giá, ô nào bị để trống ở dòng khác thì dòng thêm cũng trống. Luật riêng của dòng (thương hiệu, người tạo) vẫn giữ.
func addedRules(items []*omap.Map, rules []contracts.SnapshotRule) {
	by := map[string]contracts.SnapshotRule{}
	for i, it := range items {
		if isAdded(it) {
			continue
		}
		k := jsval.Str(it.Val("yeu_cau_id"))
		sum := by[k]
		sum.NoCost = sum.NoCost || rules[i].NoCost || rules[i].Hidden
		sum.Blank = append(sum.Blank, rules[i].Blank...)
		by[k] = sum
	}
	for i, it := range items {
		if isAdded(it) {
			sum := by[jsval.Str(it.Val("yeu_cau_id"))]
			rules[i].NoCost = rules[i].NoCost || sum.NoCost
			rules[i].Blank = slices.Concat(rules[i].Blank, sum.Blank)
		}
	}
}

// requestFilter: tài khoản chỉ thấy một số dự án -> hàm lọc yêu cầu theo dự án; yêu cầu do chính họ gửi luôn thấy (dự án có thể đã xoá).
// nil = thấy mọi yêu cầu của công ty.
func (s *Service) requestFilter(ctx context.Context, a *actor.Actor) (func(r *omap.Map) bool, error) {
	if s.visible == nil || a.IsSuper() {
		return nil, nil
	}
	list, limited, err := s.visible.VisibleProjects(ctx, a)
	if err != nil || !limited {
		return nil, err
	}
	seen := map[string]bool{}
	for _, p := range list {
		seen[p.MaDA] = true
	}
	me := jsval.Str(a.UID)
	return func(r *omap.Map) bool {
		return seen[jsval.Str(r.Val("ma_du_an"))] || (me != "" && jsval.Str(r.Val("nguoi_tao")) == me)
	}, nil
}

// cardsOut: thẻ của các yêu cầu rows theo quyền của a. all = rows của nhiều công ty (List của super).
func (s *Service) cardsOut(ctx context.Context, a *actor.Actor, rows []*omap.Map, all bool) ([]any, error) {
	noPrice, err := s.noPrice(ctx, a)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.Items(ctx, rowIDs(rows), false, all)
	if err != nil {
		return nil, err
	}
	items, cut, err := s.viewItems(ctx, a, hideDraft(rows, items), nil)
	if err != nil {
		return nil, err
	}
	n, out := countItems(items), make([]any, len(rows))
	for i, r := range rows {
		id := jsval.Str(r.Val("id"))
		out[i] = s.cardOut(r, n[id], noPrice || cut[id])
	}
	return out, nil
}

// List: {requests} của công ty đang làm việc, mới trước (super không "xem như" công ty nào: mọi công ty).
func (s *Service) List(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "view"); err != nil {
		return nil, err
	}
	see, err := s.requestFilter(ctx, a)
	if err != nil {
		return nil, err
	}
	all := allCompanies(ctx, a)
	list, err := s.repo.Requests(ctx, all)
	if err != nil {
		return nil, err
	}
	rows := list
	if see != nil {
		rows = []*omap.Map{}
		for _, r := range list {
			if see(r) {
				rows = append(rows, r)
			}
		}
	}
	out, err := s.cardsOut(ctx, a, rows, all)
	if err != nil {
		return nil, err
	}
	return omap.Of("requests", out), nil
}

// openSuppliers: công ty nhà cung cấp có người đăng nhập được (cùng điều kiện với đăng nhập): đang bật, không chờ duyệt / bị từ chối đăng ký,
// chưa hết hạn dùng, có ít nhất 1 tài khoản đang hoạt động. accounts = số tài khoản đó theo mã công ty.
func (s *Service) openSuppliers(ctx context.Context) (rows []*omap.Map, accounts map[string]float64, err error) {
	all, err := s.repo.Suppliers(ctx)
	if err != nil {
		return nil, nil, err
	}
	us, err := s.repo.ActiveUsers(ctx, strs(rowIDs(all)))
	if err != nil {
		return nil, nil, err
	}
	accounts, today := map[string]float64{}, vnDay(s.now())
	for _, u := range us {
		accounts[jsval.Str(u.Val("cong_ty_id"))]++
	}
	for _, r := range all {
		dk, han := jsval.Str(r.Val("trang_thai_dk")), jsval.Slice(jsval.Str(r.Val("han_dung")), 0, 10)
		if dk == "pending" || dk == "rejected" || (han != "" && han < today) || accounts[jsval.Str(r.Val("id"))] == 0 {
			continue
		}
		rows = append(rows, r)
	}
	return rows, accounts, nil
}

// Suppliers: {suppliers: [{id, name, accounts}]} công ty nhà cung cấp nhận được yêu cầu, accounts = số tài khoản đăng nhập được.
func (s *Service) Suppliers(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "view"); err != nil {
		return nil, err
	}
	rows, n, err := s.openSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = omap.Of("id", r.Val("id"), "name", jsval.Str(r.Val("ten")), "accounts", n[jsval.Str(r.Val("id"))])
	}
	return omap.Of("suppliers", out), nil
}

// projectOf: tên dự án code của chính công ty phiên mà a được thấy. Own chứng minh dự án thuộc công ty; Projects cắt theo quyền của a
// (riêng Projects và Lines còn nhận cả dự án được chia sẻ nên không đủ). Dự án được chia sẻ từ công ty khác -> 403; không thấy -> 404.
func (s *Service) projectOf(ctx context.Context, a *actor.Actor, code string) (string, error) {
	missing := apperr.NotFound("Không tìm thấy dự án")
	own, err := s.own.GetProject(ctx, code)
	if err != nil {
		return "", err
	}
	if own == nil {
		if s.shared != nil {
			_, sh, ok, err := s.shared.SharedProject(ctx, a, code)
			if err != nil {
				return "", err
			}
			if ok {
				return "", apperr.Forbidden(sh.ROMsg())
			}
		}
		return "", missing
	}
	p, err := s.projects.GetProjectFor(ctx, a, code)
	if err != nil {
		return "", err
	}
	if p == nil {
		return "", missing
	}
	return jsval.StrOr(jsval.Trim(jsval.Str(p.Val("ten"))), "Dự án chưa đặt tên"), nil
}

// snapshot: bản chụp các dòng bóc tách đã chọn, theo thứ tự trong dự án. CHỈ các cột liệt kê ở đây (và giá gửi kèm, fillPrices) được gửi cho nhà cung cấp: không giá,
// chiết khấu, lợi nhuận, tên nhà cung cấp, ghi chú nội bộ, extra. Luôn lưu đủ, kể cả cột bên gửi không chọn (onlySent cắt khi trả ra),
// trừ cột người gửi bị bỏ xem (Create): luật ẩn dòng, ẩn giá của bên gửi (viewItems) cần mã sản phẩm. Dòng không có / bị ẩn với người gửi, hoặc chưa có số lượng -> 400.
func snapshot(lines []any, ids []string) ([]*omap.Map, error) {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := []*omap.Map{}
	for _, x := range lines {
		l := jsval.AsMap(x)
		if l == nil || !want[jsval.Str(l.Val("lineId"))] {
			continue
		}
		delete(want, jsval.Str(l.Val("lineId")))
		t := func(k string) string { return jsval.Str(l.Val(k)) }
		qty := jsval.Num0(l.Val("soLuong"))
		if !(qty > 0) { // gồm cả cột Số lượng bị ẩn với người gửi: không gửi số 0 giả
			return nil, apperr.BadRequest("Dòng \"" + jsval.StrOr(t("ten"), jsval.StrOr(t("maSP"), jsval.Str(l.Val("lineId")))) + "\" chưa có số lượng, nhập số lượng hoặc bỏ chọn dòng này rồi gửi lại")
		}
		out = append(out, omap.Of("thu_tu", float64(len(out)+1), "dong_id", l.Val("lineId"), "hang_muc", t("nhom"), "ma_sp", t("maSP"), "ten_sp", t("ten"),
			"thuong_hieu", t("thuongHieu"), "mo_ta", t("moTa"), "kich_thuoc", t("kichThuoc"), "hinh_anh", t("hinhAnh"), "dvt", t("dvt"),
			"so_luong", qty, "loai", t("loai"), "tang", t("tang"), "phong", t("khuVuc"), "ma_so_ban_ve", t("maBanVe")))
	}
	if len(want) > 0 {
		return nil, apperr.BadRequest(fmt.Sprintf("Có %d dòng bóc tách không còn trong dự án hoặc không được xem, tải lại rồi chọn lại", len(want)))
	}
	return out, nil
}

// pickSuppliers: các nhà cung cấp nhận được yêu cầu (openSuppliers) theo ids; có mã lạ -> 400.
func (s *Service) pickSuppliers(ctx context.Context, ids []string) ([]*omap.Map, error) {
	all, _, err := s.openSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	by := map[string]*omap.Map{}
	for _, r := range all {
		by[jsval.Str(r.Val("id"))] = r
	}
	out := make([]*omap.Map, len(ids))
	for i, id := range ids {
		if out[i] = by[id]; out[i] == nil {
			return nil, apperr.BadRequest("Nhà cung cấp đã chọn không còn hoạt động, tải lại rồi chọn lại")
		}
	}
	return out, nil
}

// Create: gửi dòng bóc tách của dự án projectCode cho các nhà cung cấp (groupsIn: ai nhận dòng nào) -> {requests}. Mỗi nhà cung cấp 1 yêu cầu, chung
// lô gửi, hạn và các cột columns được thấy; lời nhắn riêng của nhà cung cấp thay lời nhắn chung. Tất cả cùng ghi hoặc không gì.
func (s *Service) Create(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "create"); err != nil {
		return nil, err
	}
	code, err := textIn(body, "projectCode", "Mã dự án", 200)
	if err != nil {
		return nil, err
	}
	if code == "" {
		return nil, apperr.BadRequest("Chưa chọn dự án")
	}
	groups, lineIDs, err := groupsIn(body)
	if err != nil {
		return nil, err
	}
	supIDs := make([]string, len(groups))
	for i, g := range groups {
		supIDs[i] = g.supplierID
	}
	message, err := textIn(body, "message", "Lời nhắn", maxMessage)
	if err != nil {
		return nil, err
	}
	deadline, err := s.deadlineIn(body)
	if err != nil {
		return nil, err
	}
	columns, err := columnsIn(body)
	if err != nil {
		return nil, err
	}
	hidden := s.hiddenCols(ctx, a)
	if columns, err = allowedColumns(columns, hidden, jsval.IsNullish(body.Val("columns"))); err != nil {
		return nil, err
	}
	price, err := priceKindIn(body)
	if err != nil {
		return nil, err
	}
	projectName, err := s.projectOf(ctx, a, code)
	if err != nil {
		return nil, err
	}
	sups, err := s.pickSuppliers(ctx, supIDs)
	if err != nil {
		return nil, err
	}
	lines, err := s.lines.GetLinesFor(ctx, a, code)
	if err != nil {
		return nil, err
	}
	items, err := snapshot(lines, lineIDs)
	if err != nil {
		return nil, err
	}
	if err := s.fillSpecs(ctx, a, lines, items, columns, hidden); err != nil {
		return nil, err
	}
	if err := s.fillPrices(ctx, a, lines, items, price); err != nil {
		return nil, err
	}
	items = blankCols(items, hidden) // sau fillSpecs: tìm sản phẩm cần mã
	parts := make([][]*omap.Map, len(groups))
	for i, g := range groups {
		parts[i] = itemsOf(items, g.lineIDs)
	}
	name, err := s.myName(ctx, a)
	if err != nil {
		return nil, err
	}
	batch, err := newBatchID()
	if err != nil {
		return nil, err
	}
	now, kind := s.nowISO(), ""
	if price != nil {
		kind = price.key
	}
	var rows []*omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		rows = nil
		for i, sup := range sups {
			msg := message
			if groups[i].message != nil {
				msg = *groups[i].message
			}
			r, err := s.repo.InsertRequest(ctx, omap.Of("lo_gui", batch, "ma_du_an", code, "ten_du_an", projectName, "ncc_id", sup.Val("id"),
				"ten_ncc", jsval.Str(sup.Val("ten")), "loi_nhan", msg, "han", deadline, "cot_gui", columns, "loai_gia_gui", kind, "trang_thai", stSent, "nguoi_tao", jsval.Or(a.UID, nil),
				"ten_nguoi_tao", name, "ngay_tao", now, "cap_nhat", now))
			if err != nil {
				return err
			}
			for _, it := range parts[i] {
				it.Set("yeu_cau_id", r.Val("id"))
			}
			if err := s.repo.InsertItems(ctx, parts[i]); err != nil {
				return err
			}
			rows = append(rows, r)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		s.audit(ctx, a, "Gửi yêu cầu báo giá", fmt.Sprintf("%s: %d dòng cho %s", projectName, len(parts[i]), jsval.Str(r.Val("ten_ncc"))), r.Val("cong_ty_id"))
		s.toSupplier(ctx, a, r, kindNew, "Yêu cầu báo giá mới", "gửi yêu cầu báo giá")
	}
	// đã gửi xong: dựng thẻ từ dữ liệu có sẵn, không đọc thêm (đọc lỗi sẽ báo hỏng và người dùng gửi lại lần nữa)
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = s.cardOut(r, counts{items: float64(len(parts[i]))}, true)
	}
	return omap.Of("requests", out), nil
}

// senderRow: yêu cầu id mà a được thấy (công ty của phiên, hoặc mọi công ty với super không "xem như"; dự án được thấy hoặc chính a gửi); còn lại 404.
// Nơi gọi làm việc tiếp trong ownerCtx của dòng.
func (s *Service) senderRow(ctx context.Context, a *actor.Actor, id string, lock bool) (*omap.Map, error) {
	r, err := s.repo.Request(ctx, id, lock, allCompanies(ctx, a))
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errNotFound
	}
	see, err := s.requestFilter(ctx, a)
	if err != nil {
		return nil, err
	}
	if see != nil && !see(r) {
		return nil, errNotFound
	}
	return r, nil
}

// Get: chi tiết 1 yêu cầu của công ty kèm dòng hàng và giá đã báo.
func (s *Service) Get(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "view"); err != nil {
		return nil, err
	}
	id, err := parseID(rawID)
	if err != nil {
		return nil, err
	}
	r, err := s.senderRow(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	noPrice, err := s.noPrice(ctx, a)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.Items(ownerCtx(ctx, a, r), []any{r.Val("id")}, true, false)
	if err != nil {
		return nil, err
	}
	k := kindOf(jsval.Str(r.Val("loai_gia_gui")))
	items, cut, err := s.viewItems(ctx, a, hideDraft([]*omap.Map{r}, items), k)
	if err != nil {
		return nil, err
	}
	if k != nil {
		deny, err := s.priceDenied(ctx, a, k)
		if err != nil {
			return nil, err
		}
		if deny {
			k = nil
		}
	}
	items = blankCols(items, s.hiddenCols(ctx, a))
	return s.detailOut(r, items, noPrice, cut[jsval.Str(r.Val("id"))], k), nil
}

// senderMove: đổi trạng thái của bên gửi -> các cột đổi theo. Bước không được phép -> 409.
func senderMove(r *omap.Map, to, reason string) (*omap.Map, error) {
	from := jsval.Str(r.Val("trang_thai"))
	reopened := stSent
	if !draftHidden(r) {
		reopened = stQuoted
	}
	switch {
	case from == stQuoted && to == stChosen, from == stChosen && to == stQuoted:
		return omap.Of("trang_thai", to), nil
	case (from == stSent || from == stQuoted) && to == stRejected:
		return omap.Of("trang_thai", to, "dong_boi", bySender, "ly_do", reason), nil
	case from == stRejected && jsval.Str(r.Val("dong_boi")) == bySupplier:
		return nil, apperr.E(409, "Nhà cung cấp đã từ chối báo giá, gửi yêu cầu mới nếu cần")
	case from == stRejected && to == reopened:
		return omap.Of("trang_thai", to, "dong_boi", nil, "ly_do", ""), nil
	}
	return nil, apperr.E(409, "Không chuyển được yêu cầu từ \""+statusVN[from]+"\" sang \""+statusVN[to]+"\"")
}

var statusVN = map[string]string{stSent: "Đã gửi", stQuoted: "Đã báo giá", stChosen: "Đã chọn", stRejected: "Từ chối"}

// Update: bên gửi đổi {status, reason, deadline, message}; version bắt buộc, cũ -> 409. Chỉ đụng khoá được gửi -> thẻ.
func (s *Service) Update(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "edit"); err != nil {
		return nil, err
	}
	id, err := parseID(rawID)
	if err != nil {
		return nil, err
	}
	version, err := versionIn(body.Val("version"))
	if err != nil {
		return nil, err
	}
	info := omap.New()
	if body.Has("deadline") {
		d, err := s.deadlineIn(body)
		if err != nil {
			return nil, err
		}
		info.Set("han", d)
	}
	if body.Has("message") {
		m, err := textIn(body, "message", "Lời nhắn", maxMessage)
		if err != nil {
			return nil, err
		}
		info.Set("loi_nhan", m)
	}
	to := ""
	if body.Has("status") {
		to = jsval.AsString(body.Val("status"))
		if statusVN[to] == "" {
			return nil, apperr.BadRequest("Trạng thái không hợp lệ")
		}
	}
	reason, err := textIn(body, "reason", "Lý do", maxReason)
	if err != nil {
		return nil, err
	}
	if to == "" && len(info.Keys()) == 0 {
		return nil, apperr.BadRequest("Không có gì để sửa")
	}
	var r *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.senderRow(ctx, a, id, true)
		if err != nil {
			return err
		}
		if jsval.ToNumber(cur.Val("phien_ban")) != version {
			return errStale
		}
		patch, after := omap.New(), jsval.Str(cur.Val("trang_thai"))
		if to != "" {
			if patch, err = senderMove(cur, to, reason); err != nil {
				return err
			}
			after = to
		}
		if len(info.Keys()) > 0 && after != stSent && after != stQuoted {
			return apperr.E(409, "Yêu cầu đã đóng, không sửa được hạn và lời nhắn")
		}
		for _, k := range info.Keys() {
			patch.Set(k, info.Val(k))
		}
		r, err = s.repo.UpdateRequest(ownerCtx(ctx, a, cur), id, patch.Set("phien_ban", version+1).Set("cap_nhat", s.nowISO()))
		if err == nil && r == nil {
			err = errNotFound
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if to != "" {
		s.audit(ctx, a, "Yêu cầu báo giá: "+statusVN[to], jsval.Str(r.Val("ten_du_an"))+" - "+jsval.Str(r.Val("ten_ncc")), r.Val("cong_ty_id"))
	}
	switch to {
	case stChosen:
		s.toSupplier(ctx, a, r, kindChosen, "Báo giá được chọn", "đã chọn báo giá của bạn")
	case stRejected:
		s.toSupplier(ctx, a, r, kindClosed, "Yêu cầu báo giá đã đóng", "đã đóng yêu cầu báo giá")
	}
	out, err := s.cardsOut(ownerCtx(ctx, a, r), a, []*omap.Map{r}, false)
	if err != nil {
		return nil, err
	}
	return out[0].(*omap.Map), nil
}

// Delete: xoá yêu cầu (chỉ Đã gửi hoặc Từ chối), dòng hàng xoá theo -> {id}.
func (s *Service) Delete(ctx context.Context, a *actor.Actor, rawID, rawVersion string) (*omap.Map, error) {
	if err := s.allowSender(ctx, a, "delete"); err != nil {
		return nil, err
	}
	id, err := parseID(rawID)
	if err != nil {
		return nil, err
	}
	var v any
	if reID.MatchString(rawVersion) {
		v = jsval.ToNumber(rawVersion)
	}
	version, err := versionIn(v)
	if err != nil {
		return nil, err
	}
	var r *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		var err error
		if r, err = s.senderRow(ctx, a, id, true); err != nil {
			return err
		}
		if jsval.ToNumber(r.Val("phien_ban")) != version {
			return errStale
		}
		if st := jsval.Str(r.Val("trang_thai")); st != stSent && st != stRejected {
			return apperr.E(409, "Chỉ xoá được yêu cầu Đã gửi hoặc Từ chối")
		}
		return s.repo.RemoveRequest(ownerCtx(ctx, a, r), id)
	})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, a, "Xoá yêu cầu báo giá", jsval.Str(r.Val("ten_du_an"))+" - "+jsval.Str(r.Val("ten_ncc")), r.Val("cong_ty_id"))
	return omap.Of("id", r.Val("id")), nil
}
