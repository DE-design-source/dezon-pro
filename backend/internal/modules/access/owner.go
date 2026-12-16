package access

// Quyền theo người tạo (phân quyền theo chủ dữ liệu, bảng access_owner_grants - migration 0078): quản trị viên chọn tài khoản
// người xem A, chủ dữ liệu B (cùng công ty) rồi bỏ quyền Xem / Sửa từng mục (khoá mục của catalog.json) của A trên các dòng do
// B tạo (cột created_by = username). Hai chiều độc lập; không có dòng = không giới hạn thêm. Chỉ áp cho người xem là nhân viên
// (staff) và Admin phụ (subadmin): super và admin công ty không bao giờ bị giới hạn, không đặt luật cho admin công ty.
// Subadmin đặt luật cho nhân viên / tạo nhân viên: máy chủ tự gộp các hạn chế subadmin đang chịu vào luật của nhân viên.
// Dòng lưu: {cong_ty_id, nguoi_xem_id, chu_id, muc_bo: {"<module>": {"<tab>": {"<mục>": ["view"] | ["edit"]}}}}.
// Module khác hỏi qua contracts.OwnerRulesOf (OwnerRules dưới đây); route GET / PUT /api/v1/users/:id/owner-access.

import (
	"context"
	"sort"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// Thông báo lỗi của quyền theo người tạo.
const (
	msgOwnerShape   = `Quyền theo người tạo phải có dạng {"rules": [{"ownerId": "...", "denied": {"phân hệ": {"tab": {"mục": ["view" | "edit"]}}}}]}`
	msgOwnerNoRules = "Thiếu rules (gửi [] để bỏ hết quyền theo người tạo)"
	msgOwnerNoID    = "Thiếu ownerId (tài khoản chủ dữ liệu)"
	msgOwnerNoUser  = "Không tìm thấy tài khoản chủ dữ liệu: "
	msgOwnerSelf    = "Chủ dữ liệu phải khác tài khoản người xem"
	msgOwnerSuper   = "Không đặt quyền theo người tạo với chủ dữ liệu là tài khoản quản trị hệ thống"
	msgOwnerOtherCt = "Chủ dữ liệu phải là tài khoản cùng công ty với người xem: "
	msgOwnerDup     = "Chủ dữ liệu bị lặp: "
	msgOwnerModule  = "Phân hệ không dùng được cho quyền theo người tạo: "
	msgOwnerItem    = "Mục không dùng được cho quyền theo người tạo: "
	msgOwnerAction  = "Quyền theo người tạo chỉ bỏ được Xem (view) hoặc Sửa (edit): "
	msgOwnerNoEdit  = "Mục này chỉ bỏ được Xem: "
	msgOwnerMig     = "Chưa có bảng quyền theo người tạo (migration 0078_access_owner_grants). "
	msgOwnerBusy    = "Quyền theo người tạo của tài khoản này vừa được lưu ở nơi khác, hãy tải lại rồi thử lại"
	msgOwnerAdmin   = "Quyền theo người tạo chỉ áp cho nhân viên và Admin phụ"
	tenChuDaXoa     = "(tài khoản đã xoá)" // tên hiển thị của chủ không còn tài khoản
)

var (
	_ contracts.OwnerRulesInheritor = (*Service)(nil)
	_ contracts.OwnerRuleCounter    = (*Service)(nil)
)

// ownerItemKeys: các mục dùng được cho quyền theo người tạo (đúng thứ tự danh mục). Kiểm với catalog.json lúc khởi động.
var ownerItemKeys = []struct {
	module, tab string
	items       []string
}{
	{"qs", "sanpham", []string{"thumb", "ma_sp", "thuong_hieu", "nha_cung_cap", "hang_muc", "dong_sp", "nhom_sp", "gia_ban_le",
		"ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon", "thongSo", "dvt", "trang_thai", "ghi_chu", "taiLieu", "tinh_nang", "ptDgnt", "ptDg"}},
}

// ownerLinked: nhóm mục suy ra được lẫn nhau (giá đại lý + %CK suy ra giá bán lẻ): bỏ Xem 1 mục -> bỏ Xem cả nhóm
// (chỉ áp lúc tính luật; dòng lưu giữ đúng cái quản trị viên chọn).
var ownerLinked = map[string][][]string{
	"qs": {{"sanpham#gia_ban_le", "sanpham#ck_dai_ly_pct", "sanpham#giaDaiLy"}},
}

var (
	ownerMask     = map[string]map[string]mask{} // module -> "tab#mục" -> thao tác bỏ được (view, edit nếu mục có)
	ownerItemsOut []any                          // [{module, tab, key}] trả ở GET
)

// initOwnerItems: dựng ownerMask từ danh mục (gọi trong init của catalog.go); mục không có trong catalog.json -> panic.
func initOwnerItems() {
	view := actionBit["view"]
	for _, o := range ownerItemKeys {
		if ownerMask[o.module] == nil {
			ownerMask[o.module] = map[string]mask{}
		}
		for _, k := range o.items {
			id := itemID(o.tab, k)
			b := itemMask[o.module][id] & (view | actionBit["edit"])
			if b&view == 0 {
				panic("access: mục quyền theo người tạo không có trong catalog.json: " + o.module + "/" + id)
			}
			ownerMask[o.module][id] = b
			ownerItemsOut = append(ownerItemsOut, omap.Of("module", o.module, "tab", o.tab, "key", k))
		}
	}
	for m, groups := range ownerLinked {
		for _, g := range groups {
			for _, id := range g {
				if ownerMask[m][id] == 0 {
					panic("access: nhóm mục liên quan có mục lạ: " + m + "/" + id)
				}
			}
		}
	}
}

// ownerDeny: mục bị bỏ của 1 cặp người xem / chủ: module -> "tab#mục" -> thao tác bị bỏ (bỏ view = mọi thao tác mục có).
type ownerDeny map[string]map[string]mask

func (d ownerDeny) add(m, id string, b mask) {
	full := ownerMask[m][id]
	if b&actionBit["view"] != 0 {
		b = full
	}
	if b &= full; b == 0 {
		return
	}
	if d[m] == nil {
		d[m] = map[string]mask{}
	}
	d[m][id] |= b
}

// linked: bỏ Xem 1 mục của nhóm ownerLinked -> bỏ Xem cả nhóm.
func (d ownerDeny) linked() ownerDeny {
	view := actionBit["view"]
	for m, groups := range ownerLinked {
		for _, g := range groups {
			hit := false
			for _, id := range g {
				hit = hit || d[m][id]&view != 0
			}
			if hit {
				for _, id := range g {
					d.add(m, id, view)
				}
			}
		}
	}
	return d
}

// out: dạng lưu / trả client {"<module>": {"<tab>": {"<mục>": ["view"] | ["edit"]}}} đúng thứ tự danh mục.
func (d ownerDeny) out() *omap.Map {
	out := omap.New()
	for _, o := range ownerItemKeys {
		to := omap.New()
		for _, k := range o.items {
			b := d[o.module][itemID(o.tab, k)]
			switch {
			case b&actionBit["view"] != 0:
				to.Set(k, []any{"view"})
			case b != 0:
				to.Set(k, []any{"edit"})
			}
		}
		if to.Len() == 0 {
			continue
		}
		mo, _ := out.Val(o.module).(*omap.Map)
		if mo == nil {
			mo = omap.New()
			out.Set(o.module, mo)
		}
		mo.Set(o.tab, to)
	}
	return out
}

// ownerLabel: "Phân hệ > Tab > Mục" cho câu báo lỗi.
func ownerLabel(mk, tk, ik string) string {
	if m := modIdx[mk]; m != nil {
		return m.Label + " > " + tabLabel(m, itemID(tk, ik))
	}
	return mk + " > " + tk + " > " + ik
}

// parseOwnerDenied: denied client gửi (strict: khoá / thao tác lạ -> 400) hoặc muc_bo đã lưu (khoá lạ bỏ qua).
func parseOwnerDenied(v any, strict bool) (ownerDeny, error) {
	out := ownerDeny{}
	g, ok := v.(*omap.Map)
	if !ok {
		if strict && !jsval.IsNullish(v) {
			return nil, apperr.BadRequest(msgOwnerShape)
		}
		return out, nil
	}
	view := actionBit["view"]
	for _, mk := range g.Keys() {
		tabs, ok := g.Val(mk).(*omap.Map)
		switch {
		case ownerMask[mk] == nil && strict:
			return nil, apperr.BadRequest(msgOwnerModule + mk)
		case !ok && strict:
			return nil, apperr.BadRequest(msgOwnerShape)
		case ownerMask[mk] == nil || !ok:
			continue
		}
		for _, tk := range tabs.Keys() {
			items, ok := tabs.Val(tk).(*omap.Map)
			if !ok {
				if strict {
					return nil, apperr.BadRequest(msgOwnerShape)
				}
				continue
			}
			for _, ik := range items.Keys() {
				id := itemID(tk, ik)
				full := ownerMask[mk][id]
				if full == 0 {
					if strict {
						return nil, apperr.BadRequest(msgOwnerItem + ownerLabel(mk, tk, ik))
					}
					continue
				}
				arr, ok := items.Val(ik).([]any)
				if !ok && strict {
					return nil, apperr.BadRequest(msgOwnerShape)
				}
				var b mask
				for _, x := range arr {
					s, _ := x.(string)
					if s != "view" && s != "edit" {
						if strict {
							return nil, apperr.BadRequest(msgOwnerAction + jsval.ToString(x))
						}
						continue
					}
					b |= actionBit[s]
				}
				if strict && b != 0 && b&view == 0 && b&full == 0 {
					return nil, apperr.BadRequest(msgOwnerNoEdit + ownerLabel(mk, tk, ik))
				}
				out.add(mk, id, b)
			}
		}
	}
	return out, nil
}

func ownerKey(username string) string { return strings.ToLower(strings.TrimSpace(username)) }

// ownerRules: luật của 1 người xem ở 1 module (contracts.OwnerRules): chủ (username chữ thường) -> "tab#mục" -> thao tác bị bỏ,
// cộng giới hạn giá theo nhà cung cấp (ncc, supplier.go; nil = không giới hạn).
type ownerRules struct {
	by  map[string]map[string]mask
	ncc *nccScope
}

var _ contracts.OwnerRules = ownerRules{}

// Denied: mục item của tab bị bỏ action ("" = view; bỏ view = bỏ mọi thao tác) trên dòng có khoá chủ owner (username, hoặc
// contracts.OwnerKey của sản phẩm): luật theo người tạo của username HOẶC luật nhà cung cấp (nccDenied).
func (r ownerRules) Denied(tab, owner, item, action string) bool {
	if action == "" {
		action = "view"
	}
	if r.ncc.denied(tab, owner, item, action) {
		return true
	}
	d := r.by[ownerKey(contracts.OwnerUser(owner))][itemID(tab, item)]
	if d == 0 {
		return false
	}
	return d&(actionBit[action]|actionBit["view"]) != 0
}

// Has: có ít nhất 1 mục bị bỏ với khoá chủ owner (luật theo người tạo hoặc nhà cung cấp đang ẩn giá của sản phẩm).
func (r ownerRules) Has(owner string) bool {
	return len(r.by[ownerKey(contracts.OwnerUser(owner))]) > 0 || r.ncc.hides(owner)
}

// HasUserRules: người xem có luật theo người tạo (N46, access_owner_grants) ở module này. false = chỉ bị giới hạn giá theo nhà
// cung cấp: module bỏ các khoá "không chắc thì đóng" của công tác (luật nhà cung cấp không chạm công tác), xem takeoff / projects /
// purchasing (userRuler).
func (r ownerRules) HasUserRules() bool { return len(r.by) > 0 }

// HidesRow: người xem là tài khoản nhà cung cấp (migration 0084) và dòng có khoá chủ owner (contracts.OwnerKey của sản phẩm,
// hoặc OwnerKey("", nhà cung cấp) của dòng bóc tách) thuộc nhà cung cấp chưa mở, không do người xem tạo -> bỏ cả dòng.
// Tuỳ chọn của contracts.OwnerRules: module tự khai interface rowHider như userRuler.
func (r ownerRules) HidesRow(owner string) bool {
	return r.SupplierAccount() && r.ncc.hides(owner)
}

// SupplierAccount: người xem có bật cờ tài khoản nhà cung cấp (migration 0084). Tuỳ chọn của contracts.OwnerRules như HidesRow.
func (r ownerRules) SupplierAccount() bool { return r.ncc != nil && r.ncc.seller }

// SupplierSelfApprove (phiếu IT #114, migration 0093): tài khoản nhà cung cấp được tự duyệt sản phẩm của nhà cung cấp đã mở.
func (r ownerRules) SupplierSelfApprove() bool { return r.SupplierAccount() && r.ncc.selfOK }

// SupplierOwns: nhà cung cấp ncc (khác rỗng) là của tài khoản nhà cung cấp này (đã mở); dùng cho tự duyệt sản phẩm.
func (r ownerRules) SupplierOwns(ncc string) bool { return r.SupplierAccount() && r.ncc.owns(ncc) }

// ownerCacheKey: khoá bộ đệm theo request của luật theo người tạo (đọc mọi dòng của người xem 1 lần).
const ownerCacheKey = "access.owner:"

// ownerState: mọi luật của người xem uid trong công ty ct: chủ (username chữ thường) -> mục bị bỏ (đã áp nhóm liên quan).
func (s *Service) ownerState(ctx context.Context, uid, ct string) (map[string]ownerDeny, error) {
	key := ownerCacheKey + uid + "|" + ct
	if v, ok := reqcache.Get(ctx, key); ok {
		return v.(map[string]ownerDeny), nil
	}
	rows, names, err := s.ownerRows(ctx, ct, uid)
	if err != nil {
		return nil, err
	}
	out := map[string]ownerDeny{}
	for _, r := range rows {
		name := ownerKey(jsval.Str(names[jsval.Str(r.Val("chu_id"))].Val("username")))
		if name == "" { // chủ không còn tài khoản (xoá giữa hai lần đọc; dòng luật tự xoá theo khoá ngoại 0078): không có username để khớp dòng
			continue
		}
		d, _ := parseOwnerDenied(r.Val("muc_bo"), false)
		if len(d) == 0 {
			continue
		}
		if cur := out[name]; cur != nil { // không xảy ra (unique), gộp cho chắc
			for m, ids := range d {
				for id, b := range ids {
					cur.add(m, id, b)
				}
			}
			continue
		}
		out[name] = d
	}
	for _, d := range out {
		d.linked()
	}
	reqcache.Set(ctx, key, out)
	return out, nil
}

// OwnerRuleCount (contracts.OwnerRuleCounter): số người xem (không lặp) có luật bỏ ít nhất 1 mục với chủ ownerUID.
// Không có kho luật / id rỗng -> 0.
func (s *Service) OwnerRuleCount(ctx context.Context, ownerUID string) (int, error) {
	if s.owners == nil || ownerUID == "" {
		return 0, nil
	}
	rows, err := s.owners.OwnerGrantsByOwner(ctx, ownerUID)
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if d, _ := parseOwnerDenied(r.Val("muc_bo"), false); len(d) > 0 {
			seen[jsval.Str(r.Val("nguoi_xem_id"))] = true
		}
	}
	return len(seen), nil
}

// ownerRows: dòng luật {chu_id, muc_bo} của người xem uid ở công ty ct + tài khoản chủ theo id {id, username, ho_ten}.
func (s *Service) ownerRows(ctx context.Context, ct, uid string) ([]*omap.Map, map[string]*omap.Map, error) {
	if s.owners == nil || ct == "" || uid == "" {
		return nil, nil, nil
	}
	rows, err := s.owners.OwnerGrants(ctx, ct, uid)
	if err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, jsval.Str(r.Val("chu_id")))
	}
	us, err := s.owners.UsersByIDs(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	names := make(map[string]*omap.Map, len(us))
	for _, u := range us {
		names[jsval.Str(u.Val("id"))] = u
	}
	return rows, names, nil
}

// OwnerRules (contracts.OwnerChecker): luật theo người tạo + giới hạn giá theo nhà cung cấp (supplier.go) của a ở module;
// nil = không giới hạn (super, admin công ty, chưa có luật nào ở module và được xem giá mọi nhà cung cấp, chưa gắn công ty).
// Lỗi đọc quyền trả nguyên (đường đọc báo lỗi, đường ghi từ chối).
func (s *Service) OwnerRules(ctx context.Context, a *actor.Actor, module string) (contracts.OwnerRules, error) {
	if a == nil || a.IsAdmin() || ownerMask[module] == nil { // IsAdmin: admin công ty hoặc super
		return nil, nil
	}
	uid, ct := jsval.Str(a.UID), jsval.Str(a.CT)
	if uid == "" || ct == "" {
		return nil, nil
	}
	by := map[string]map[string]mask{}
	if s.owners != nil {
		all, err := s.ownerState(ctx, uid, ct)
		if err != nil {
			return nil, err
		}
		for o, d := range all {
			if len(d[module]) > 0 {
				by[o] = d[module]
			}
		}
	}
	var ncc *nccScope
	if module == nccModule {
		st, err := s.nccOfActor(ctx, a)
		if err != nil {
			return nil, err
		}
		if !st.all {
			ncc = &nccScope{viewer: ownerKey(a.U), open: st.open, seller: st.seller, selfOK: st.selfOK}
		}
	}
	if len(by) == 0 && ncc == nil {
		return nil, nil
	}
	return ownerRules{by: by, ncc: ncc}, nil
}

// OwnerAccess: luật theo người tạo của tài khoản id (người xem) -> {rules: [{ownerId, ownerName, fullName, denied}],
// items: [{module, tab, key}]}. Ai xem được: như GET /users/:id/access (targetUser).
func (s *Service) OwnerAccess(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	rows, names, err := s.ownerRows(ctx, jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id")))
	if err != nil {
		return nil, err
	}
	rules := []any{}
	for _, r := range rows {
		d, _ := parseOwnerDenied(r.Val("muc_bo"), false)
		if len(d) == 0 {
			continue
		}
		oid := jsval.Str(r.Val("chu_id"))
		o := names[oid]
		ten := jsval.Str(o.Val("ho_ten"))
		if o == nil { // chủ không còn tài khoản: vẫn liệt kê để quản trị viên thấy và bỏ được
			ten = tenChuDaXoa
		}
		rules = append(rules, omap.Of("ownerId", oid, "ownerName", jsval.Str(o.Val("username")), "fullName", ten,
			"denied", d.out()))
	}
	return omap.Of("rules", rules, "items", ownerItemsOut), nil
}

// SetOwnerAccess: thay toàn bộ luật theo người tạo của tài khoản id (người xem); rules rỗng / null = xoá hết.
// Ai sửa được: như PUT /users/:id/access (targetUser); người xem chỉ là nhân viên / Admin phụ (super, admin công ty -> 400).
// Chủ: tài khoản cùng công ty với người xem, khác người xem, không phải super; mục thuộc ownerItemKeys, thao tác view / edit.
// Người gọi là subadmin: luật lưu tự gộp thêm mọi hạn chế subadmin đang chịu (ownerMerge), không báo lỗi.
func (s *Service) SetOwnerAccess(ctx context.Context, a *actor.Actor, id string, rules any) (*omap.Map, error) {
	u, err := s.targetUser(ctx, a, id, true)
	if err != nil {
		return nil, err
	}
	switch roleOf(u) {
	case "super":
		return nil, apperr.BadRequest(msgSuperTarget)
	case "admin":
		return nil, apperr.BadRequest(msgOwnerAdmin)
	}
	ct, vid := jsval.Str(u.Val("cong_ty_id")), jsval.Str(u.Val("id"))
	if ct == "" {
		return nil, apperr.BadRequest(msgUserNoCt)
	}
	arr, ok := rules.([]any)
	if !ok && !jsval.IsNullish(rules) {
		return nil, apperr.BadRequest(msgOwnerShape)
	}
	deny := map[string]ownerDeny{} // chủ (id) -> mục bị bỏ
	var order []string             // chủ theo thứ tự gửi
	seen := map[string]bool{}
	for _, x := range arr {
		r, ok := x.(*omap.Map)
		if !ok {
			return nil, apperr.BadRequest(msgOwnerShape)
		}
		raw := jsval.Str(r.Val("ownerId"))
		if raw == "" {
			return nil, apperr.BadRequest(msgOwnerNoID)
		}
		o, err := s.repo.UserByID(ctx, raw)
		if err != nil && database.CodeOf(err) != "22P02" { // id không phải uuid = không có tài khoản
			return nil, err
		}
		if o == nil || err != nil {
			return nil, apperr.BadRequest(msgOwnerNoUser + raw)
		}
		oid, oname := jsval.Str(o.Val("id")), jsval.Str(o.Val("username"))
		switch {
		case oid == vid:
			return nil, apperr.BadRequest(msgOwnerSelf)
		case roleOf(o) == "super":
			return nil, apperr.BadRequest(msgOwnerSuper)
		case jsval.Str(o.Val("cong_ty_id")) != ct:
			return nil, apperr.BadRequest(msgOwnerOtherCt + oname)
		case seen[oid]:
			return nil, apperr.BadRequest(msgOwnerDup + oname)
		}
		seen[oid] = true
		d, err := parseOwnerDenied(r.Val("denied"), true)
		if err != nil {
			return nil, err
		}
		if len(d) == 0 { // không bỏ mục nào = không có dòng
			continue
		}
		deny[oid] = d
		order = append(order, oid)
	}
	// subadmin: tự gộp các hạn chế chính mình đang chịu (không thì đặt lại mật khẩu rồi đăng nhập thay để xem); lỗi đọc -> từ chối.
	if a.IsSubAdmin() {
		mine, _, err := s.ownerRows(ctx, jsval.Str(a.CT), jsval.Str(a.UID))
		if err != nil {
			return nil, err
		}
		order = ownerMerge(deny, order, mine, vid)
	}
	if s.owners == nil {
		return nil, apperr.New(msgOwnerMig + apperr.HDMig)
	}
	if err := s.owners.ReplaceOwnerGrants(ctx, ct, vid, ownerRowsOut(deny, order), a.U, s.now()); err != nil {
		return nil, ownerMigErr(err)
	}
	reqcache.Forget(ctx, ownerCacheKey)
	return s.OwnerAccess(ctx, a, id)
}

// ownerMerge: gộp dòng luật đã lưu mine {chu_id, muc_bo} (luật subadmin đang chịu) vào deny (chủ id -> mục bị bỏ); chủ mới nối
// cuối order. Chủ là chính người xem skip thì bỏ qua: không đặt được luật đó (CheckUserWithin chặn đăng nhập thay).
func ownerMerge(deny map[string]ownerDeny, order []string, mine []*omap.Map, skip string) []string {
	for _, r := range mine {
		oid := jsval.Str(r.Val("chu_id"))
		if oid == "" || oid == skip {
			continue
		}
		d, _ := parseOwnerDenied(r.Val("muc_bo"), false)
		if len(d) == 0 {
			continue
		}
		cur := deny[oid]
		if cur == nil {
			cur = ownerDeny{}
			deny[oid] = cur
			order = append(order, oid)
		}
		for m, ids := range d {
			for id, b := range ids {
				cur.add(m, id, b)
			}
		}
	}
	return order
}

// ownerRowsOut: dòng lưu {chu_id, muc_bo} theo thứ tự order.
func ownerRowsOut(deny map[string]ownerDeny, order []string) []*omap.Map {
	rows := make([]*omap.Map, 0, len(order))
	for _, oid := range order {
		rows = append(rows, omap.Of("chu_id", oid, "muc_bo", deny[oid].out()))
	}
	return rows
}

// InheritOwnerRules (contracts.OwnerRulesInheritor): subadmin creator vừa tạo tài khoản newUID cùng công ty - tài khoản mới
// nhận đúng luật theo người tạo creator đang chịu (không thì đặt mật khẩu rồi đăng nhập bằng tài khoản mới để xem).
// Cùng lúc nhận đúng phạm vi giá theo nhà cung cấp của creator (dòng quyen_ncc; creator chưa có dòng = tài khoản mới cũng chưa
// mở nhà cung cấp nào, không ghi gì).
// creator không phải subadmin / không có luật -> nil. Lỗi trả nguyên (users huỷ / khoá tài khoản vừa tạo).
func (s *Service) InheritOwnerRules(ctx context.Context, creator *actor.Actor, newUID string) error {
	if creator == nil || !creator.IsSubAdmin() {
		return nil
	}
	ct := jsval.Str(creator.CT)
	mine, _, err := s.ownerRows(ctx, ct, jsval.Str(creator.UID))
	if err != nil {
		return err
	}
	var ncc nccRow
	if s.ncc != nil {
		if ncc, err = s.nccState(ctx, jsval.Str(creator.UID), ct); err != nil {
			return err
		}
	}
	if len(mine) == 0 && !ncc.has {
		return nil
	}
	if newUID == "" {
		return apperr.NotFound(msgNoUser)
	}
	u, err := s.repo.UserByID(ctx, newUID)
	if err != nil {
		return err
	}
	if u == nil {
		return apperr.NotFound(msgNoUser)
	}
	vid := jsval.Str(u.Val("id"))
	if jsval.Str(u.Val("cong_ty_id")) != ct {
		return apperr.Forbidden(msgOtherCompany)
	}
	deny := map[string]ownerDeny{}
	if order := ownerMerge(deny, nil, mine, vid); len(order) > 0 {
		if err := s.owners.ReplaceOwnerGrants(ctx, ct, vid, ownerRowsOut(deny, order), creator.U, s.now()); err != nil {
			return ownerMigErr(err)
		}
		reqcache.Forget(ctx, ownerCacheKey)
	}
	if ncc.has {
		if err := s.ncc.SaveSupplierScope(ctx, ct, vid, ncc.all, ncc.seller, ncc.list, creator.U, s.now()); err != nil {
			return nccMigErr(err)
		}
		reqcache.Forget(ctx, nccCacheKey)
	}
	return nil
}

// ownerMissing: hạn chế đầu tiên của want (luật của subadmin) mà have (luật của tài khoản đích) không giữ đủ: chủ, tab, mục,
// thao tác ("view" / "edit"). Hai bên đều đã áp nhóm liên quan.
func ownerMissing(want, have map[string]ownerDeny) (owner, tab, item, act string, bad bool) {
	owners := make([]string, 0, len(want))
	for o := range want {
		owners = append(owners, o)
	}
	sort.Strings(owners)
	view := actionBit["view"]
	for _, o := range owners {
		for _, k := range ownerItemKeys {
			for _, ik := range k.items {
				id := itemID(k.tab, ik)
				b, h := want[o][k.module][id], have[o][k.module][id]
				if b == 0 || h&b == b {
					continue
				}
				act = "edit"
				if b&view != 0 && h&view == 0 {
					act = "view"
				}
				return o, k.tab, ik, act, true
			}
		}
	}
	return "", "", "", "", false
}

// ownerMissingLabel: "Phân hệ > Tab > Mục > Thao tác (dữ liệu do <chủ> tạo)" cho câu báo lỗi.
func ownerMissingLabel(owner, tab, item, act string) string {
	mk := ""
	for _, k := range ownerItemKeys {
		if k.tab == tab {
			mk = k.module
			break
		}
	}
	return ownerLabel(mk, tab, item) + " > " + actionLabel(act) + " (dữ liệu do " + owner + " tạo)"
}

// ownerWithin: a (subadmin) đang bị bỏ mục nào theo người tạo thì tài khoản đích u cũng phải bị bỏ đúng mục đó với cùng chủ
// (kể cả khi chủ là chính u: đăng nhập thay u sẽ thấy dữ liệu của u), không thì 403 msgTargetExceed.
func (s *Service) ownerWithin(ctx context.Context, a *actor.Actor, u *omap.Map) error {
	mine, err := s.ownerState(ctx, jsval.Str(a.UID), jsval.Str(a.CT))
	if err != nil || len(mine) == 0 {
		return err
	}
	theirs, err := s.ownerState(ctx, jsval.Str(u.Val("id")), jsval.Str(u.Val("cong_ty_id")))
	if err != nil {
		return err
	}
	if o, tk, ik, act, bad := ownerMissing(mine, theirs); bad {
		return apperr.Forbidden(msgTargetExceed + ownerMissingLabel(o, tk, ik, act))
	}
	return nil
}

// ownerMigErr: chưa chạy migration 0078 -> báo đúng nguyên nhân; 2 lần lưu cùng lúc (trùng khoá) -> 409; lỗi khác trả nguyên.
func ownerMigErr(err error) error {
	switch {
	case thieuBangChu(err):
		return apperr.New(msgOwnerMig + apperr.HDMig)
	case database.CodeOf(err) == "23505":
		return apperr.E(409, msgOwnerBusy)
	}
	return err
}
