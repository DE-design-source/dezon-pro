package takeoff

// Quyền theo người tạo (chủ dữ liệu, module access - bảng access_owner_grants) trên dòng bóc tách, chỉ bản Go. Dòng không có người
// tạo: chủ = người tạo của nguồn dòng trong danh mục đệm / thư viện công tác:
//   - extra.ctId (dòng thêm từ công tác): người tạo công tác đó. Bỏ xem Giá nhà thầu (ptDgnt) -> ẩn nhóm giá vốn (donGiaVon,
//     chietKhau, lnPct, giamGiaNcc, thanhTienVon); bỏ xem Đơn giá (ptDg) -> ẩn nhóm bán (donGiaBan, donGia, thanhTienBan, cùng lnPct
//     vì giá vốn + %LN suy ra giá bán).
//   - sản phẩm nguồn (extra.spId / recordId, không có / không thấy thì theo mã): bỏ xem Giá bán lẻ, %Chiết khấu hoặc Giá đại lý
//     (tab sanpham) -> ẩn cả nhóm giá vốn lẫn nhóm bán (thường = giá bán lẻ / giá đại lý của sản phẩm).
//   - mã không thấy trong danh mục -> công tác cùng mã; không có mã -> công tác cùng tên + đơn vị tính.
//
// Trường bị ẩn đặt 0 (giữ khoá), extra bỏ dxGiam khi ẩn nhóm vốn, thêm khoá cuối "_an" = các khoá đã ẩn. Ghi: trường bị ẩn không
// đè bản đang lưu; thêm dòng / chọn sản phẩm thì máy chủ tự điền giá theo nguồn (fillAdd, fillFromProduct, fillFromCt).
// Đóng khi không chắc: nhiều chủ (cùng mã / cùng tên + đơn vị) -> ẩn nếu bất kỳ chủ nào bị ẩn; thiếu bộ đọc danh mục / công tác
// mà người xem có luật -> dòng cần tra nguồn đó bị ẩn hết (kể cả danh mục / thư viện đọc về chạm giới hạn qscore.LIM dòng: có thể
// thiếu nguồn); extra.ctId trỏ công tác đã xoá -> ẩn nhóm giá công tác (ctLost); recordId / extra.spId trỏ sản phẩm không còn
// trong danh mục -> ẩn hết (spLost).
// Người xem chỉ có mức theo thương hiệu (không luật theo người tạo, hasUserRules = false): luật không chạm công tác -> không nạp thư viện
// công tác, ctLost / noCt không đóng (không có luật theo người tạo nào để ẩn giá công tác của chủ cũ).
// Không tìm được nguồn (không ctId, không mã, tên không khớp công tác nào) -> không ẩn (dòng tự nhập: không có cờ nguồn công tác).
// Không có luật nào (contracts.OwnerRulesOf = nil): y như cũ, không đọc thêm gì.

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// ownerTab: tab của danh mục quyền chứa mục giá sản phẩm / công tác (khoá mục theo access/catalog.json).
const ownerTab = "sanpham"

// ownerGiaItems: bỏ xem 1 trong 3 mục -> ẩn cả nhóm (giá đại lý + %CK suy ra giá bán lẻ).
var ownerGiaItems = []string{"gia_ban_le", "ck_dai_ly_pct", "giaDaiLy"}

// ownerGiaKeys: khoá giá của dòng (thứ tự lineToObj) có thể bị đặt 0 khi ẩn theo chủ.
var ownerGiaKeys = []string{"donGiaVon", "chietKhau", "lnPct", "donGiaBan", "donGia", "giamGiaNcc", "thanhTienVon", "thanhTienBan"}

// ownerAll: nhóm số bị ẩn của dòng có giá sản phẩm nguồn bị ẩn theo chủ (hoặc không tra được nguồn vì thiếu bộ đọc).
var ownerAll = lineHide{von: true, gia: true, ban: true}

// ctVon: nhóm giá vốn của dòng từ công tác (bỏ xem ptDgnt).
var ctVon = lineHide{von: true, gia: true}

// ctLost: nhóm bị ẩn của dòng có extra.ctId mà công tác không còn trong thư viện (giá nhà thầu + đơn giá, như chủ bị bỏ cả hai).
var ctLost = lineHide{von: true, gia: true, ban: true}

// ownerView: luật theo chủ của 1 người xem + chỉ mục danh mục sản phẩm / thư viện công tác (đọc 1 lần mỗi request). nil = không giới hạn.
type ownerView struct {
	r       contracts.OwnerRules
	noCat   bool                   // thiếu bộ đọc danh mục sản phẩm: dòng cần tra sản phẩm bị ẩn hết (đóng)
	noCt    bool                   // thiếu bộ đọc thư viện công tác: dòng cần tra công tác bị ẩn hết (đóng)
	nccOnly bool                   // chỉ có mức theo thương hiệu (không luật theo người tạo): công tác không bao giờ bị ẩn
	byID    map[string]string      // recordId -> khoá chủ sản phẩm (contracts.OwnerKey: người tạo + thương hiệu)
	idCode  map[string]string      // recordId -> mã (chữ thường)
	byCode  map[string][]*omap.Map // mã (chữ thường) -> sản phẩm
	ctByID  map[string]*omap.Map   // id công tác -> công tác
	ctByMa  map[string][]*omap.Map // mã sản phẩm của công tác (chữ thường) -> công tác
	ctByTen map[string][]*omap.Map // tên (dòng đầu) + đơn vị (chữ thường) -> công tác
	memo    map[string]lineHide    // "p|" / "c|" + người tạo -> nhóm bị ẩn
}

// ownerOf: luật theo chủ của a ở QS + danh mục sản phẩm, thư viện công tác của công ty. Lỗi đọc quyền / danh mục / công tác trả
// nguyên (đọc: báo lỗi, ghi: từ chối).
func (s *Service) ownerOf(ctx context.Context, a *actor.Actor) (*ownerView, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	r, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil || r == nil {
		return nil, err
	}
	v := &ownerView{r: r, byID: map[string]string{}, idCode: map[string]string{}, byCode: map[string][]*omap.Map{}, ctByID: map[string]*omap.Map{},
		ctByMa: map[string][]*omap.Map{}, ctByTen: map[string][]*omap.Map{}, memo: map[string]lineHide{}}
	if cr, ok := s.saver.(contracts.CatalogReader); ok {
		list, err := cr.GetProductsCached(ctx)
		if err != nil {
			return nil, err
		}
		v.noCat = catTrunc(list)
		for _, x := range list {
			m, _ := x.(*omap.Map)
			if m == nil {
				continue
			}
			if id := jsval.S(m.Val("recordId")); id != "" {
				v.byID[id] = prodKey(m)
				v.idCode[id] = normCode(m.Val("ma"))
			}
			if c := normCode(m.Val("ma")); c != "" {
				v.byCode[c] = append(v.byCode[c], m)
			}
		}
		// sản phẩm kho Dezon bị Ẩn với người xem (chỉ định cho đồng nghiệp): dòng có mã, không có spId vẫn chịu mức theo thương hiệu
		if h, ok := s.saver.(contracts.HiddenSharedReader); ok {
			an, err := h.HiddenShared(ctx)
			if err != nil {
				return nil, err
			}
			khuat := map[string][]*omap.Map{}
			for _, x := range an {
				if m := jsval.AsMap(x); m != nil {
					if c := normCode(m.Val("ma")); c != "" && len(v.byCode[c]) == 0 {
						khuat[c] = append(khuat[c], m)
					}
				}
			}
			for c, ms := range khuat {
				v.byCode[c] = ms
			}
		}
	} else {
		v.noCat = true
	}
	if v.nccOnly = !hasUserRules(r); v.nccOnly {
		return v, nil // mức theo thương hiệu không chạm công tác: không đọc thư viện công tác
	}
	if s.works == nil {
		v.noCt = true
		return v, nil
	}
	list, err := s.works.CtList(ctx)
	if err != nil {
		return nil, err
	}
	v.noCt = len(list) >= qscore.LIM // chạm giới hạn đọc: có thể thiếu công tác nguồn -> như thiếu bộ đọc (đóng)
	for _, x := range list {
		m, _ := x.(*omap.Map)
		if m == nil {
			continue
		}
		if id := jsval.S(m.Val("id")); id != "" {
			v.ctByID[id] = m
		}
		if c := normCode(m.Val("maSP")); c != "" {
			v.ctByMa[c] = append(v.ctByMa[c], m)
		}
		ten, dvt := ctTen(m.Val("ten")), normCode(m.Val("dvt"))
		v.ctByTen[ten+"\x00"+dvt] = append(v.ctByTen[ten+"\x00"+dvt], m)
		if dvt == "" { // công tác không có đơn vị: dòng thêm vào bảng lưu đơn vị mặc định "Cái"
			v.ctByTen[ten+"\x00cái"] = append(v.ctByTen[ten+"\x00cái"], m)
		}
	}
	return v, nil
}

// userRuler: tuỳ chọn của contracts.OwnerRules (access): HasUserRules = có luật theo người tạo (N46, bảng access_owner_grants);
// false = chỉ có mức theo thương hiệu (chỉ áp cho sản phẩm).
type userRuler interface{ HasUserRules() bool }

// hasUserRules: r có luật theo người tạo; r không cài userRuler -> coi như có (không chắc thì đóng).
func hasUserRules(r contracts.OwnerRules) bool {
	if u, ok := r.(userRuler); ok {
		return u.HasUserRules()
	}
	return true
}

// catTrunc: danh mục sản phẩm (GetProductsCached) có thể bị cắt ở giới hạn đọc qscore.LIM - phần của công ty hoặc phần kho chung
// (spChung) đủ LIM dòng. Người có luật theo chủ coi như thiếu bộ đọc (đóng): sản phẩm nguồn rơi khỏi danh sách thì dòng hết bị ẩn.
func catTrunc(list []any) bool {
	rieng, chung := 0, 0
	for _, x := range list {
		if m, _ := x.(*omap.Map); m != nil && jsval.Truthy(m.Val("spChung")) {
			chung++
		} else {
			rieng++
		}
	}
	return rieng >= qscore.LIM || chung >= qscore.LIM
}

// ctTen: tên công tác / dòng để so (dòng đầu, chữ thường, bỏ khoảng trắng hai đầu) - dòng thêm từ công tác chỉ lấy dòng đầu của tên.
func ctTen(v any) string {
	return normCode(strings.SplitN(jsval.S(v), "\n", 2)[0])
}

// ctIDOf: id công tác nguồn của dòng / payload p (extra.ctId, không có thì khoá ctId).
func ctIDOf(p *omap.Map) string {
	if id := jsval.S(jsval.AsMap(p.Val("extra")).Val("ctId")); id != "" {
		return id
	}
	return jsval.S(p.Val("ctId"))
}

// prodKey: khoá chủ của sản phẩm m (dạng danh mục): người tạo + thương hiệu của chính sản phẩm đó (mức theo thương hiệu); không
// bao giờ rỗng - sản phẩm không rõ người tạo vẫn chịu mức theo thương hiệu.
func prodKey(m *omap.Map) string {
	return contracts.OwnerKey(jsval.S(m.Val("nguoiTao")), jsval.S(m.Val("thuongHieu")))
}

// creators: khoá chủ (prodKey) của sản phẩm nguồn của dòng / payload p; found = tìm thấy sản phẩm nguồn (theo id hoặc mã).
// recordId hoặc extra.spId thấy trong danh mục -> chủ của sản phẩm đó (sản phẩm khác mã của dòng -> hợp thêm mọi chủ của mã);
// không thì theo mã: hợp mọi chủ của mã (nhiều chủ: không chọn biến thể theo tên / thông số vì người xem tự sửa được tên dòng và
// danh mục -> đóng). Không lặp theo cả khoá (cùng người tạo, khác thương hiệu là hai chủ).
func (v *ownerView) creators(p *omap.Map) (owners []string, found bool) {
	code := normCode(jsval.Or(p.Val("maSP"), p.Val("ma")))
	seen := map[string]bool{}
	add := func(who string) {
		if who != "" && !seen[strings.ToLower(who)] {
			seen[strings.ToLower(who)] = true
			owners = append(owners, who)
		}
	}
	id := jsval.S(p.Val("recordId"))
	if id == "" {
		id = jsval.S(jsval.AsMap(p.Val("extra")).Val("spId"))
	}
	if id != "" {
		if who, ok := v.byID[id]; ok {
			add(who)
			if v.idCode[id] == code {
				return owners, true
			}
			found = true
		}
	}
	cands := v.byCode[code]
	for _, m := range cands {
		add(prodKey(m))
	}
	return owners, found || len(cands) > 0
}

// spLost: recordId / extra.spId của p khác rỗng mà không còn trong danh mục (sản phẩm nguồn đã xoá, hoặc bản kho chung đã bị bản
// riêng đè): chủ không rõ (mơ hồ) -> người có luật bị ẩn cả nhóm, như ctLost (dòng tự nhập không có spId: không ẩn).
func (v *ownerView) spLost(p *omap.Map) bool {
	id := jsval.S(p.Val("recordId"))
	if id == "" {
		id = jsval.S(jsval.AsMap(p.Val("extra")).Val("spId"))
	}
	if id == "" {
		return false
	}
	_, ok := v.byID[id]
	return !ok
}

// ctCands: công tác nguồn của dòng / payload p (không có ctId hoặc ctId không còn): theo mã, không có mã thì tên + đơn vị.
func (v *ownerView) ctCands(p *omap.Map) []*omap.Map {
	if code := normCode(jsval.Or(p.Val("maSP"), p.Val("ma"))); code != "" {
		return v.ctByMa[code]
	}
	return v.ctByTen[ctTen(p.Val("ten"))+"\x00"+normCode(p.Val("dvt"))]
}

// hideOf: nhóm số bị ẩn theo chủ của dòng / payload p. v nil -> không ẩn gì. Có cả công tác (ctId) lẫn sản phẩm nguồn (id / mã
// thấy trong danh mục): hợp hai nhóm (nguồn mơ hồ -> đóng).
func (v *ownerView) hideOf(p *omap.Map) lineHide {
	if v == nil || p == nil {
		return lineHide{}
	}
	h, byCt := lineHide{}, false
	if id := ctIDOf(p); id != "" {
		if v.nccOnly {
			byCt = true // mức theo thương hiệu không ẩn giá công tác (thư viện không nạp)
		} else if v.noCt {
			return ownerAll
		} else if ct := v.ctByID[id]; ct != nil {
			h, byCt = v.ctHide(jsval.S(ct.Val("nguoiTao"))), true
		} else {
			// công tác nguồn đã xoá khỏi thư viện: không biết chủ (mơ hồ) -> đóng, ẩn cả nhóm giá công tác. Luật theo chủ không liệt
			// kê được chủ nên không biết người xem có bị bỏ ptDgnt / ptDg với chủ cũ không: có luật là ẩn (ẩn thừa chấp nhận được).
			h, byCt = ctLost, true
		}
	}
	hasID := jsval.S(p.Val("recordId")) != "" || jsval.S(jsval.AsMap(p.Val("extra")).Val("spId")) != ""
	hasCode := normCode(jsval.Or(p.Val("maSP"), p.Val("ma"))) != ""
	if hasID || hasCode {
		if v.noCat || v.spLost(p) {
			return ownerAll
		}
		if os, found := v.creators(p); found {
			for _, who := range os {
				h = h.or(v.prodHide(who))
			}
			return h
		}
	}
	if byCt {
		return h
	}
	if v.noCt {
		return ownerAll
	}
	seen := map[string]bool{}
	for _, ct := range v.ctCands(p) { // nhiều chủ (mơ hồ): hợp các nhóm bị ẩn của mọi chủ (đóng)
		if who := jsval.S(ct.Val("nguoiTao")); !seen[strings.ToLower(who)] {
			seen[strings.ToLower(who)] = true
			h = h.or(v.ctHide(who))
		}
	}
	return h
}

// prodHide: người xem bị bỏ xem 1 trong các mục giá trên sản phẩm có khoá chủ who (prodKey: người tạo + nhà cung cấp) -> ẩn hết
// (nhớ theo khoá).
func (v *ownerView) prodHide(who string) lineHide {
	if who == "" {
		return lineHide{}
	}
	k := "p|" + strings.ToLower(who)
	if h, ok := v.memo[k]; ok {
		return h
	}
	h := lineHide{}
	if v.r.Has(who) {
		for _, it := range ownerGiaItems {
			if v.r.Denied(ownerTab, who, it, "view") {
				h = ownerAll
				break
			}
		}
	}
	v.memo[k] = h
	return h
}

// ctHide: nhóm bị ẩn của dòng từ công tác do who tạo: bỏ xem ptDgnt -> nhóm giá vốn, bỏ xem ptDg -> nhóm bán (nhớ theo chủ).
func (v *ownerView) ctHide(who string) lineHide {
	if who == "" {
		return lineHide{}
	}
	k := "c|" + strings.ToLower(who)
	if h, ok := v.memo[k]; ok {
		return h
	}
	h := lineHide{}
	if v.r.Has(who) {
		if v.r.Denied(ownerTab, who, "ptDgnt", "view") {
			h = h.or(ctVon)
		}
		h.ban = v.r.Denied(ownerTab, who, "ptDg", "view")
	}
	v.memo[k] = h
	return h
}

// ctSource: công tác nguồn chắc chắn của payload p (theo ctId, không có thì đúng 1 công tác cùng mã / cùng tên + đơn vị). Không -> nil.
func (v *ownerView) ctSource(p *omap.Map) *omap.Map {
	if v == nil || p == nil {
		return nil
	}
	if ct := v.ctByID[ctIDOf(p)]; ct != nil {
		return ct
	}
	if c := v.ctCands(p); len(c) == 1 {
		return c[0]
	}
	return nil
}

// fillFromCt: đặt các khoá giá đang bị ẩn của p theo công tác ct (sửa tại chỗ, như ctProdOf_ của giao diện: giá vốn = giá nhà thầu,
// không có thì đơn giá; giá bán = đơn giá). Số 0 -> không đặt.
func fillFromCt(p, ct *omap.Map, h lineHide) {
	if ct == nil {
		return
	}
	dg := qscore.N(ct.Val("dg"))
	nt := qscore.N(ct.Val("dgnt"))
	if nt == 0 {
		nt = dg
	}
	if h.gia && nt != 0 {
		p.Set("donGiaVon", nt)
	}
	if h.ban && dg != 0 {
		p.Set("donGiaBan", dg)
	}
}

// anKeys: khoá giá (thứ tự lineToObj) mà h đặt 0 trên dòng out.
func anKeys(out *omap.Map, h lineHide) []any {
	an := []any{}
	for _, k := range ownerGiaKeys {
		hid := false
		switch k {
		case "chietKhau", "giamGiaNcc", "thanhTienVon":
			hid = h.von
		case "donGiaVon":
			hid = h.gia
		case "lnPct":
			hid = h.gia || h.ban
		case "donGiaBan", "donGia", "thanhTienBan":
			hid = h.ban
		}
		if hid && out.Has(k) {
			an = append(an, k)
		}
	}
	return an
}

// line: bản sao dòng đã ẩn giá theo chủ (giữ khoá, thêm "_an"); không bị ẩn -> chính l.
func (v *ownerView) line(l *omap.Map) *omap.Map {
	h := v.hideOf(l)
	if !h.any() {
		return l
	}
	out := stripLine(l, h)
	return out.Set("_an", anKeys(out, h))
}

// lines: áp line cho từng phần tử; v nil -> chính in.
func (v *ownerView) lines(in []any) []any {
	if v == nil {
		return in
	}
	out := make([]any, len(in))
	for i, x := range in {
		if m, ok := x.(*omap.Map); ok {
			out[i] = v.line(m)
		} else {
			out[i] = x
		}
	}
	return out
}

// ownerHideUpdate: nhóm số bị ẩn khi sửa dòng lineID = h cộng ẩn theo chủ của dòng đang lưu và (pickProduct: f mang mã kèm giá)
// của dòng sau khi sửa; trả kèm định danh dòng sau khi sửa next = lineToObj(patchIdent(cur, srcFix(f, cur))) - định danh được lưu,
// cũng là nguồn để điền giá (giữ extra.spId / ctId, tên, thông số đang lưu) - và fields đã giữ nguồn đang lưu (ownerKeepSrc).
// Dòng đang bị ẩn theo chủ: đổi hạng mục / nhà cung cấp / thương hiệu -> 403 (msgAnDoi); đổi nguồn (mã, recordId / extra.spId,
// ctId / extra.ctId) hoặc sửa làm dòng bớt bị ẩn -> 403 (msgAnDoiNguon). Dòng đã mất -> next nil, f nguyên.
func (s *Service) ownerHideUpdate(ctx context.Context, ow *ownerView, h lineHide, lineID any, f *omap.Map) (lineHide, *omap.Map, *omap.Map, error) {
	rows, err := s.repo.FindLine(ctx, lineID)
	if err != nil {
		return h, nil, f, err
	}
	if len(rows) == 0 || rows[0] == nil {
		return h, nil, f, nil
	}
	cur := rows[0]
	co := lineToObj(cur)
	ch := ow.hideOf(co)
	if ch.any() {
		for _, k := range []string{"nhom", "ncc", "thuongHieu"} {
			if f.Has(k) && jsval.S(f.Val(k)) != jsval.S(co.Val(k)) {
				return h, nil, f, apperr.Forbidden(msgAnDoi)
			}
		}
	}
	f = ownerKeepSrc(f, cur)
	next := lineToObj(patchIdent(cur, srcFix(f, cur)))
	if ch.any() && (srcChanged(co, next) || !ow.hideOf(next).covers(ch)) {
		return h, nil, f, apperr.Forbidden(msgAnDoiNguon)
	}
	h = ow.with(h, co)
	if f.Has("maSP") && (f.Has("donGiaVon") || f.Has("chietKhau") || f.Has("donGiaBan")) {
		h = ow.with(h, next)
	}
	return h, next, f, nil
}

// msgAnDoi: người có luật theo chủ dời (đổi hạng mục), xoá hoặc đổi nhà cung cấp / thương hiệu của dòng đang bị ẩn giá theo người
// tạo - số đã lưu ở tờ bìa / đơn mua hàng tính theo dòng hiện tại, dời đi là lộ phần bị ẩn qua chênh lệch.
const msgAnDoi = "Bạn chưa được cấp quyền xem giá của dòng này nên không dời / xoá / đổi nhà cung cấp được"

// msgAnDoiNguon: người có luật theo chủ đổi nguồn (mã, sản phẩm, công tác) của dòng đang bị ẩn giá theo người tạo - dòng hết bị ẩn
// thì kế hoạch / phiếu thanh toán, dòng đơn mua hàng thôi ẩn (như xoá dòng).
const msgAnDoiNguon = "Bạn chưa được cấp quyền xem giá của dòng này nên không đổi sản phẩm / công tác được"

// srcChanged: định danh nguồn (mã, extra.spId, extra.ctId) của dòng sau khi sửa next khác dòng đang lưu co (cả hai dạng lineToObj).
func srcChanged(co, next *omap.Map) bool {
	ce, ne := jsval.AsMap(co.Val("extra")), jsval.AsMap(next.Val("extra"))
	return normCode(co.Val("maSP")) != normCode(next.Val("maSP")) ||
		jsval.S(ce.Val("spId")) != jsval.S(ne.Val("spId")) || ctIDOf(co) != ctIDOf(next)
}

// ownerKeepSrc: fields của người có luật theo chủ gửi extra không có spId / ctId mà không đổi mã, không chọn sản phẩm (recordId)
// -> giữ spId / ctId đang lưu của cur (hàng db_bao_gia), không cho bỏ nguồn bằng cách gửi lại extra. Không có gì phải giữ -> chính f.
func ownerKeepSrc(f, cur *omap.Map) *omap.Map {
	if f == nil || cur == nil || !f.Has("extra") || jsval.S(f.Val("recordId")) != "" {
		return f
	}
	if f.Has("maSP") && normCode(f.Val("maSP")) != normCode(cur.Val("ma_sp")) {
		return f
	}
	ne, ce := jsval.AsMap(f.Val("extra")), jsval.AsMap(cur.Val("extra"))
	var ex *omap.Map
	for _, k := range []string{"spId", "ctId"} {
		if v := jsval.S(ce.Val(k)); v != "" && jsval.S(ne.Val(k)) == "" {
			if ex == nil {
				ex = omap.New()
				if ne != nil {
					ex = ne.Clone()
				}
			}
			ex.Set(k, v)
		}
	}
	if ex == nil {
		return f
	}
	return f.Clone().Set("extra", ex)
}

// priceFill: sản phẩm mà máy chủ vừa lấy giá điền vào lần sửa dòng + các nhóm số đã điền. sp nil = không điền gì.
type priceFill struct {
	sp *omap.Map
	h  lineHide
}

// keyHide: nhóm số mà khoá giá k của dòng thuộc về (chép / điền k là lộ nhóm đó). Khoá không phải giá -> rỗng.
func keyHide(k string) lineHide {
	switch k {
	case "chietKhau", "giamGiaNcc", "thanhTienVon":
		return lineHide{von: true}
	case "donGiaVon":
		return lineHide{gia: true}
	case "lnPct":
		return lineHide{gia: true, ban: true}
	case "donGiaBan", "donGia", "thanhTienBan":
		return lineHide{ban: true}
	}
	return lineHide{}
}

// msgSrcLechSua: sửa dòng mà giá máy chủ vừa điền (sản phẩm bị ẩn theo người tạo) không còn bị ẩn trên dòng sau khi sửa.
const msgSrcLechSua = "Không sửa được dòng: mã / nguồn của dòng khác với nguồn lấy giá. Hãy chọn lại sản phẩm hoặc công tác"

// srcCheck: số vừa điền theo pf mà sản phẩm nguồn bị ẩn theo chủ thì dòng sau khi sửa next phải còn bị ẩn các nhóm đó, không -> 403.
// v / next nil hoặc không điền gì -> nil.
func (v *ownerView) srcCheck(next *omap.Map, pf priceFill) error {
	if v == nil || next == nil || pf.sp == nil {
		return nil
	}
	if !v.hideOf(next).covers(v.prodHide(prodKey(pf.sp)).and(pf.h)) {
		return apperr.Forbidden(msgSrcLechSua)
	}
	return nil
}

// with: nhóm số bị ẩn của dòng / payload p = h cộng ẩn theo chủ.
func (v *ownerView) with(h lineHide, p *omap.Map) lineHide { return h.or(v.hideOf(p)) }

// OwnerLines: dòng (dạng lineToObj, kể cả dòng trong bản chụp báo giá có maSP / ten / dvt / moTa / kichThuoc / thuongHieu /
// extra.spId / extra.ctId) sau khi ẩn giá theo người tạo nguồn - CHỈ luật theo người tạo (nhóm số nhạy cảm và quyền hạng mục:
// VisibleLines). Không có luật -> chính slice đưa vào; lỗi đọc quyền / danh mục / công tác -> lỗi (đọc: báo lỗi, ghi: từ chối).
func (s *Service) OwnerLines(ctx context.Context, a *actor.Actor, lines []any) ([]any, error) {
	ow, err := s.ownerOf(ctx, a)
	if err != nil {
		return nil, err
	}
	return ow.lines(lines), nil
}

// srcFix: fields của updateLine với nguồn dòng (extra.spId / extra.ctId) đúng theo lần sửa, so với dòng đang lưu cur (hàng
// db_bao_gia): đổi mã mà không gửi nguồn mới -> bỏ spId / ctId cũ (nguồn cũ không còn đúng, tra lại theo mã); gửi recordId / ctId
// (khoá ngoài, hoặc trong extra khác bản đang lưu) -> đặt theo đó. Không có gì phải đổi -> chính f.
func srcFix(f, cur *omap.Map) *omap.Map {
	if f == nil || cur == nil || !(f.Has("maSP") || f.Has("recordId") || f.Has("ctId")) {
		return f
	}
	changed := f.Has("maSP") && normCode(f.Val("maSP")) != normCode(cur.Val("ma_sp"))
	if !changed && !f.Has("recordId") && !f.Has("ctId") {
		return f
	}
	ce := jsval.AsMap(cur.Val("extra"))
	ne := ce
	if f.Has("extra") {
		ne = jsval.AsMap(f.Val("extra"))
	}
	// nguồn trong extra gửi lên chỉ tính khi khác bản đang lưu (client gửi lại extra cũ kèm mã mới thì nguồn cũ đã hết đúng)
	pick := func(top, key string) string {
		if v := jsval.S(f.Val(top)); v != "" {
			return v
		}
		v := jsval.S(ne.Val(key))
		if v == "" || (changed && v == jsval.S(ce.Val(key))) {
			return ""
		}
		return v
	}
	spID, ctID := pick("recordId", "spId"), pick("ctId", "ctId")
	if jsval.S(f.Val("recordId")) != "" || (spID != "" && jsval.S(f.Val("ctId")) == "") {
		ctID = "" // chọn sản phẩm (có recordId thì thắng ctId): dòng thôi lấy nguồn công tác
	}
	if spID == jsval.S(ne.Val("spId")) && ctID == jsval.S(ne.Val("ctId")) {
		return f
	}
	ex := omap.New()
	if ne != nil {
		ex = ne.Clone()
	}
	if spID != "" {
		ex.Set("spId", spID)
	} else {
		ex.Delete("spId")
	}
	if ctID != "" {
		ex.Set("ctId", ctID)
	} else {
		ex.Delete("ctId")
	}
	return f.Clone().Set("extra", ex)
}

// ctIntoExtra: payload thêm dòng gửi id công tác ở khoá ngoài ctId -> chuyển vào extra.ctId (để lưu cùng dòng). Không có -> chính p.
func ctIntoExtra(p *omap.Map) *omap.Map {
	id := jsval.S(p.Val("ctId"))
	if id == "" {
		return p
	}
	out := p.Clone()
	out.Delete("ctId")
	ex := omap.New()
	if m := jsval.AsMap(p.Val("extra")); m != nil {
		ex = m.Clone()
	}
	if jsval.S(ex.Val("ctId")) == "" {
		ex.Set("ctId", id)
	}
	return out.Set("extra", ex)
}

// and: nhóm bị ẩn ở cả h lẫn o.
func (h lineHide) and(o lineHide) lineHide {
	return lineHide{h.von && o.von, h.gia && o.gia, h.ban && o.ban}
}

// covers: h ẩn ít nhất mọi nhóm o ẩn.
func (h lineHide) covers(o lineHide) bool {
	return (h.von || !o.von) && (h.gia || !o.gia) && (h.ban || !o.ban)
}

// msgSrcLech: thêm dòng mà giá máy chủ vừa điền (nguồn bị ẩn theo người tạo) không còn bị ẩn trên dòng sẽ lưu.
const msgSrcLech = "Không thêm được dòng: mã / nguồn của dòng khác với nguồn lấy giá. Hãy chọn lại sản phẩm hoặc công tác"

// setExtra: đặt (val khác rỗng) hoặc bỏ khoá key trong extra của p (sửa tại chỗ, extra là bản sao).
func setExtra(p *omap.Map, key, val string) {
	m := jsval.AsMap(p.Val("extra"))
	if val == "" && !m.Has(key) {
		return
	}
	ex := omap.New()
	if m != nil {
		ex = m.Clone()
	}
	if val != "" {
		ex.Set(key, val)
	} else {
		ex.Delete(key)
	}
	p.Set("extra", ex)
}

// ownerAddNorm: payload thêm dòng của người có luật theo chủ - định danh dùng để quyết định ẩn trùng định danh được lưu:
// ma = maSP = ma || maSP; có recordId thì ghi vào extra.spId và bỏ ctId (recordId thắng ctId).
func ownerAddNorm(p *omap.Map) *omap.Map {
	out := p.Clone()
	ma := jsval.Or(p.Val("ma"), p.Val("maSP"), "")
	out.Set("ma", ma)
	if out.Has("maSP") {
		out.Set("maSP", ma)
	}
	if rid := jsval.S(p.Val("recordId")); rid != "" {
		out.Delete("ctId")
		setExtra(out, "ctId", "")
		setExtra(out, "spId", rid)
	}
	return out
}

// addedLine: phần định danh nguồn (dạng lineToObj) của dòng AddLine sẽ lưu từ payload p.
func addedLine(p *omap.Map) *omap.Map {
	or := jsval.Or
	return lineToObj(omap.Of("ma_sp", or(p.Val("ma"), ""), "ten_sp", or(p.Val("ten"), ""), "thuong_hieu", or(p.Val("thuongHieu"), ""),
		"mo_ta", or(p.Val("moTa"), ""), "kich_thuoc", or(p.Val("kichThuoc"), ""), "dvt", or(p.Val("dvt"), "Cái"), "extra", or(p.Val("extra"), nil)))
}

// patchIdent: hàng db_bao_gia cur sau khi áp các khoá chữ + extra của fields f (như UpdateLine).
func patchIdent(cur, f *omap.Map) *omap.Map {
	out := cur.Clone()
	for _, m := range lineMap {
		if f.Has(m[0]) {
			v := f.Val(m[0])
			if jsval.IsNullish(v) {
				v = ""
			}
			out.Set(m[1], v)
		}
	}
	if f.Has("extra") {
		out.Set("extra", jsval.Or(f.Val("extra"), nil))
	}
	return out
}

// ctPrice: giá vốn (giá nhà thầu, không có thì đơn giá) và giá bán (đơn giá) của công tác ct trên dòng.
func ctPrice(ct *omap.Map) (von, ban float64) {
	ban = qscore.N(ct.Val("dg"))
	if von = qscore.N(ct.Val("dgnt")); von == 0 {
		von = ban
	}
	return von, ban
}

// ownerRefill: fields của updateLine khi dòng đang lưu bị ẩn giá theo người tạo nguồn mà lần sửa đổi nguồn (maSP, extra.spId /
// ctId, tên, đơn vị...) làm nhóm đó hết bị ẩn: điền lại nhóm đó theo nguồn mới, không thấy nguồn -> 0 (số thật của nguồn cũ không
// ra khỏi máy chủ). Không có gì phải điền -> chính f.
func (s *Service) ownerRefill(ctx context.Context, ow *ownerView, lineID any, f *omap.Map) (*omap.Map, error) {
	if ow == nil || f == nil {
		return f, nil
	}
	rows, err := s.repo.FindLine(ctx, lineID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || rows[0] == nil {
		return f, nil
	}
	cur := rows[0]
	old := ow.hideOf(lineToObj(cur))
	if !old.any() {
		return f, nil
	}
	g := srcFix(f, cur)
	next := lineToObj(patchIdent(cur, g))
	nh := ow.hideOf(next)
	lost := lineHide{old.von && !nh.von, old.gia && !nh.gia, old.ban && !nh.ban}
	if !lost.any() {
		return f, nil
	}
	var von, ck, ban float64
	if ct := ow.ctByID[ctIDOf(next)]; ct != nil {
		von, ban = ctPrice(ct)
	} else if sp, err := s.findProduct(ctx, jsval.Or(f.Val("recordId"), jsval.AsMap(next.Val("extra")).Val("spId")), next.Val("maSP"), next); err != nil {
		return nil, err
	} else if sp != nil {
		von, ck, ban = linePrice(sp)
	} else if ct := ow.ctSource(next); ct != nil {
		von, ban = ctPrice(ct)
	}
	out := g.Clone()
	if lost.von {
		out.Set("chietKhau", ck).Set("giamGiaNcc", 0.0)
		ex := out.Val("extra")
		if !out.Has("extra") {
			ex = cur.Val("extra")
		}
		if jsval.AsMap(ex).Has(dxGiamKey) {
			out.Set("extra", keepDxGiam(ex, nil))
		}
	}
	if lost.gia {
		out.Set("donGiaVon", von)
		out.Delete("lnPct")
	}
	if lost.ban {
		out.Set("donGiaBan", ban)
		out.Delete("lnPct")
	} else if out.Has("donGiaVon") && !out.Has("donGiaBan") {
		out.Set("donGiaBan", qscore.N(cur.Val("gia_ban"))) // giá bán không đổi nguồn: ghim giá đang lưu
	}
	return out, nil
}
