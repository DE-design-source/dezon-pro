package projects

// Dự án của công ty chính (Dezon) chia sẻ cho công ty của phiên (contracts.DezonShare, cấu hình ở access): CHỈ XEM.
//   - danh sách (GetProjectsFor, BootstrapFor): nối dự án được chia sẻ vào cuối, mỗi dự án thêm 3 khoá ở cuối "dungChung": true,
//     "phanChiaSe": {gia, von, khach, boc, anh, taiLieu}, "hienBangDK": bool (hiện cả ở Bảng điều khiển; giao diện lọc); không có phần "khach" thì khachHang / sdt / diaChi = "".
//   - mở 1 dự án (SharedProject, contracts.SharedProjectOpener): đọc dưới ngữ cảnh công ty chính (ctx2), dự án của chính công ty
//     của phiên luôn thắng (cùng mã thì là dự án của mình).
//   - dữ liệu rời (GetProjDataFor, ?maDA= của project-stats): chỉ khoá theo phần được chia sẻ (shareRaw), cài đặt công ty vẫn là của
//     công ty của phiên; quyền mục nhỏ của chính người xem áp tiếp (hideBlobs).
//   - ghi (sửa, xoá, nhân bản, dữ liệu rời, yêu cầu sửa): 403 contracts.MsgDezonShareRO. Không bao giờ ghi dưới ctx2.
// Đọc dưới ctx2 = lọc theo công ty chính ở tầng dữ liệu (company_id = id công ty chính), không dùng NoScope.
// Dự án chung đã duyệt của công ty khác (N63, shared_peer.go) đi cùng đường này: ctx2 = công ty sở hữu, cấu hình hẹp (DezonShare.Peer).

import (
	"context"
	"slices"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.SharedProjectOpener = (*Service)(nil)

// shareParts: thứ tự khoá của "phanChiaSe".
var shareParts = []string{"gia", "von", "khach", "boc", "anh", "taiLieu"}

// shareKhach: khoá thông tin khách của dự án (projToObj) bị đặt "" khi không chia sẻ phần "khach".
var shareKhach = []string{"khachHang", "sdt", "diaChi"}

// mainCtx: ngữ cảnh công ty chính để ĐỌC dự án được chia sẻ; vai trò không bao giờ là super (super đang "xem như" -> admin).
func mainCtx(ctx context.Context, mainID any) context.Context {
	cur := tenant.From(ctx)
	role := cur.Role
	if role == "super" {
		role = "admin"
	}
	return tenant.With(ctx, tenant.Ctx{UID: cur.UID, Role: role, CongTyID: mainID, ViewAs: mainID})
}

// shareOf: cấu hình chia sẻ của công ty của phiên; nil = không chia sẻ gì (chưa nối, công ty chính, không có công ty).
func (s *Service) shareOf(ctx context.Context) (*contracts.DezonShare, error) {
	if s.share == nil {
		return nil, nil
	}
	sh, err := s.share.ShareOf(ctx)
	if err != nil || sh == nil || sh.Projects == "" || sh.Projects == "none" {
		return nil, err
	}
	return sh, nil
}

// SharedProject (contracts.SharedProjectOpener): xem chú thích đầu file. Kết quả nhớ theo request.
func (s *Service) SharedProject(ctx context.Context, a *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	ma := jsval.Trim(jsval.S(maDA))
	if ma == "" || ma == "__cty" {
		return ctx, nil, false, nil
	}
	sh, err := s.shareOf(ctx)
	if err != nil {
		return ctx, nil, false, err
	}
	ok := false
	if sh != nil && sh.ProjectShared(ma) {
		key := "projects.shared:" + jsval.ToString(tenant.TenantID(ctx)) + "|" + ma
		if v, hit := reqcache.Get(ctx, key); hit {
			ok = v.(bool)
		} else {
			if ok, err = s.isShared(ctx, sh, ma); err != nil {
				return ctx, nil, false, err
			}
			reqcache.Set(ctx, key, ok)
		}
	}
	if !ok {
		if sh, err = s.peerShare(ctx, ma); err != nil || sh == nil {
			return ctx, nil, false, err
		}
	}
	// người xem không được thấy dự án được chia sẻ (canSeeShared: không xem được danh sách dự án, mức mặc định "Ẩn" theo thương
	// hiệu) -> như dự án không có, kể cả khi gõ thẳng mã (danh sách đã không có dự án này)
	if see, err := s.canSeeShared(ctx, a); err != nil || !see {
		return ctx, nil, false, err
	}
	return mainCtx(ctx, sh.MainID), sh, true, nil
}

// isShared: ma không phải dự án của công ty của phiên và là dự án có thật của công ty chính.
func (s *Service) isShared(ctx context.Context, sh *contracts.DezonShare, ma string) (bool, error) {
	own, err := s.repo.FindProject(ctx, ma)
	if err != nil {
		return false, err
	}
	if len(own) > 0 && own[0] != nil {
		return false, nil
	}
	main, err := s.repo.FindProject(mainCtx(ctx, sh.MainID), ma)
	if err != nil {
		return false, err
	}
	return len(main) > 0 && main[0] != nil, nil
}

// peerShare: cấu hình đọc dự án chung ma (shared_peer.go); nil = không phải dự án chung công ty của phiên xem được, hoặc là dự án của mình.
func (s *Service) peerShare(ctx context.Context, ma string) (*contracts.DezonShare, error) {
	v, err := s.peersOf(ctx)
	if err != nil || v.owner(ma) == "" {
		return nil, err
	}
	own, err := s.repo.FindProject(ctx, ma)
	if err != nil || (len(own) > 0 && own[0] != nil) {
		return nil, err
	}
	return v.share(v.owner(ma), ma), nil
}

// shareRO: maDA là dự án Dezon được chia sẻ / dự án chung của công ty khác (chỉ xem) -> 403.
func (s *Service) shareRO(ctx context.Context, a *actor.Actor, maDA any) error {
	_, sh, shared, err := s.SharedProject(ctx, a, maDA)
	if err != nil {
		return err
	}
	if shared {
		return apperr.Forbidden(sh.ROMsg())
	}
	return nil
}

// canSeeShared: a xem được danh sách dự án (tab Dự án / Danh sách dự án của QS, chưa phân quyền N21 = như cũ) và không phải tài
// khoản bị giới hạn theo thương hiệu (mức mặc định "Ẩn", supplier_scope.go). Chưa nối Access = được.
func (s *Service) canSeeShared(ctx context.Context, a *actor.Actor) (bool, error) {
	if s.access == nil {
		return true, nil
	}
	if a == nil {
		return false, nil
	}
	r, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil {
		return false, err
	}
	if sa, ok := r.(supplierAccounter); ok && sa.SupplierAccount() {
		return false, nil
	}
	for _, w := range accProjTab {
		if ok, err := s.access.Can(ctx, a, w.module, w.tab, "view"); err != nil || ok {
			return ok, err
		}
	}
	return s.access.LegacyAny(ctx, a, "qs")
}

// sharedProjects: dự án của công ty chính được chia sẻ cho a (dạng projToObj + dungChung + phanChiaSe + hienBangDK), bỏ mã trùng dự án của
// chính công ty (own: danh sách dự án của mình dạng projToObj, chưa lọc); rồi dự án chung của công ty khác (shared_peer.go).
func (s *Service) sharedProjects(ctx context.Context, a *actor.Actor, own []any) ([]any, error) {
	sh, err := s.shareOf(ctx)
	if err != nil {
		return nil, err
	}
	peers, err := s.peersOf(ctx)
	if err != nil || (sh == nil && peers == nil) {
		return nil, err
	}
	if ok, err := s.canSeeShared(ctx, a); err != nil || !ok {
		return nil, err
	}
	mine := map[string]bool{}
	for _, p := range own {
		mine[jsval.S(jsval.Get(p, "maDA"))] = true
	}
	out := []any{}
	if sh != nil {
		rows, err := s.repo.ListProjects(mainCtx(ctx, sh.MainID))
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			ma := jsval.S(r.Val("ma_da"))
			if mine[ma] || !sh.ProjectShared(ma) {
				continue
			}
			mine[ma] = true
			out = append(out, shareObj(r, sh))
		}
	}
	return append(out, peers.projects(mine)...), nil
}

// shareObj: dự án được chia sẻ cho client.
func shareObj(r *omap.Map, sh *contracts.DezonShare) *omap.Map {
	o := projToObj(r)
	if !sh.Part("khach") {
		for _, k := range shareKhach {
			o.Set(k, "")
		}
	}
	parts := omap.NewSized(len(shareParts))
	for _, p := range shareParts {
		parts.Set(p, sh.Part(p))
	}
	return o.Set("dungChung", true).Set("phanChiaSe", parts).Set("hienBangDK", sh.ProjectDash)
}

// withShared: list (dự án của mình, thêm duyetDS tại chỗ) nối dự án được chia sẻ.
func (s *Service) withShared(ctx context.Context, a *actor.Actor, own, list []any) ([]any, error) {
	if err := s.addDuyetDS(ctx, list); err != nil {
		return nil, err
	}
	sh, err := s.sharedProjects(ctx, a, own)
	if err != nil || len(sh) == 0 {
		return list, err
	}
	return append(append([]any{}, list...), sh...), nil
}

// ───────────── dữ liệu rời ─────────────

// shareKeyOK: khoá dữ liệu rời của dự án Dezon được trả theo phần chia sẻ. Khoá mua hàng (mhPay, mhExtra) và khoá lưu theo công ty
// không bao giờ trả.
func shareKeyOK(k string, sh *contracts.DezonShare) bool {
	if sh.Peer {
		return peerDataKeys[k]
	}
	switch k {
	case "anhDuAn":
		return sh.Part("anh")
	case "boqFiles":
		return sh.Part("taiLieu")
	case "nccDezon", "spDezon":
		return true
	case "bgHist": // bản chụp báo giá: toàn số giá bán
		return sh.Part("boc") && sh.Part("gia")
	case "phanTho", "area", "ptInfo", "ptVat", "cpCfg", "bgCfg", "bgOrg", "btFmt", "bgTuy", "vatHm", "nccThem":
		return sh.Part("boc")
	}
	return false
}

// shareHide: nhóm số bị ẩn do không chia sẻ giá vốn.
func shareHide(sh *contracts.DezonShare) blobHide {
	v := !sh.Part("von")
	return blobHide{von: v, gia: v, pt: v}
}

// shareGroups: nhóm thêm vào "_an" theo phần không được chia sẻ ("ban" = giá bán).
func shareGroups(sh *contracts.DezonShare) []any {
	g := shareHide(sh).groups()
	if !sh.Part("gia") {
		g = append(g, "ban")
	}
	return g
}

// ptBanF: trường giá bán của dòng Phần thô (đơn giá, CK khách, thành tiền); hạng mục diện tích: đơn giá up.
var ptBanF = []string{"dg", "ckKH", "mkPct", "lnPct", "_dgCK", "_tt"}

// stripPTBan: bảng Phần thô bỏ giá bán (đặt 0, giữ khoá) và ghi khoá bị ẩn vào "_an" của hạng mục / dòng như quyền theo người tạo,
// để giao diện hiện ô trống thay vì số 0 giả.
func stripPTBan(v any) any {
	return mapEach(v, func(sec *omap.Map) {
		zero(sec, "up")
		if jsval.Str(sec.Val("mode")) == "area" {
			addAn(sec, "up")
		}
		if sec.Has("items") {
			sec.Set("items", mapEach(sec.Val("items"), func(it *omap.Map) {
				zero(it, ptBanF...)
				addAn(it, "dg", "ckKH", "mkPct", "lnPct")
			}))
		}
	})
}

// addAn: thêm khoá vào danh sách "_an" (khoá cuối) của bản ghi, không trùng.
func addAn(m *omap.Map, keys ...string) {
	have := map[string]bool{}
	out := []any{}
	for _, x := range jsval.AsArray(m.Val("_an")) {
		if k := jsval.Str(x); !have[k] {
			have[k] = true
			out = append(out, k)
		}
	}
	for _, k := range keys {
		if !have[k] {
			have[k] = true
			out = append(out, k)
		}
	}
	m.Set("_an", out)
}

// shareRaw: dữ liệu rời (khoá -> giá trị) của dự án Dezon chỉ còn khoá và số theo phần được chia sẻ. Không sửa raw.
func shareRaw(raw *omap.Map, sh *contracts.DezonShare) *omap.Map {
	out := omap.New()
	h := shareHide(sh)
	raw.Each(func(k string, v any) {
		if !shareKeyOK(k, sh) {
			return
		}
		if sh.Peer {
			out.Set(k, peerVal(k, v))
			return
		}
		switch k {
		case "bgHist":
			if h.any() {
				v = stripHist(v, h)
			}
		case "phanTho":
			if h.pt {
				v = stripPT(v)
			}
			if !sh.Part("gia") {
				v = stripPTBan(v)
			}
		case "cpCfg":
			if h.von {
				v = cpCfgWith(v, nil, true)
			}
		}
		out.Set(k, v)
	})
	return out
}

// sharedRaw: dữ liệu rời của dự án Dezon ma (đọc dưới ctx2) đã lọc theo phần (shareRaw).
func (s *Service) sharedRaw(ctx2 context.Context, sh *contracts.DezonShare, ma string) (*omap.Map, error) {
	rows, err := s.repo.ListProjDataKV(ctx2, ma)
	if err != nil {
		if !daDataThieuBang(err) && !daDataCamQuyen(err) {
			return nil, err
		}
		rows = nil
	}
	raw := omap.New()
	for _, r := range rows {
		raw.Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	return shareRaw(raw, sh), nil
}

// addGroups: thêm nhóm g (không trùng) vào "_an" của out.
func addGroups(out *omap.Map, g []any) {
	if len(g) == 0 {
		return
	}
	cur := append([]any{}, jsval.AsArray(out.Val(anKey))...)
	for _, x := range g {
		if !claimedGroup(cur, jsval.S(x)) {
			cur = append(cur, x)
		}
	}
	out.Set(anKey, cur)
}

// ───────────── số liệu (GET /project-stats?maDA=) ─────────────

// lineStatOne (takeoff, phần tuỳ chọn của contracts.LineReader): dòng gọn của 1 dự án như StatLinesFor (dự án Dezon được chia sẻ:
// đọc dưới công ty chính, cắt theo phần).
type lineStatOne interface {
	StatLinesOf(ctx context.Context, a *actor.Actor, maDA any) ([]any, error)
}

// ProjectStatsOf: maDA là dự án Dezon được chia sẻ -> số liệu chỉ của dự án đó ({projects: {maDA: ...}, shared}); ngược lại như
// ProjectStatsFor (dự án của công ty + mọi dự án Dezon được chia sẻ, service_stats_shared.go; từng dự án chia sẻ trùng bản ?maDA=).
func (s *Service) ProjectStatsOf(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	ctx2, sh, shared, err := s.SharedProject(ctx, a, maDA)
	if err != nil {
		return nil, err
	}
	if !shared {
		return s.ProjectStatsFor(ctx, a)
	}
	ma := jsval.Trim(jsval.S(maDA))
	cty, err := s.repo.ListCompanySettingKeys(ctx, statDataKeys, !jsval.Truthy(ctyID(ctx)))
	if err != nil {
		return nil, err
	}
	cut, err := s.statCutOf(ctx, a)
	if err != nil {
		return nil, err
	}
	shared0 := omap.New()
	for _, r := range cty {
		shared0.Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	if err := cut.apply(ctx, s, shared0); err != nil {
		return nil, err
	}
	if len(cut.an) > 0 {
		shared0.Set(anKey, cut.an)
	}
	var ls []any
	if sh.Part("boc") {
		lv, ok := s.lines.(lineStatOne)
		if !ok {
			return nil, apperr.New("Chưa nối bộ đọc dòng bóc tách theo công ty")
		}
		if ls, err = lv.StatLinesOf(ctx, a, ma); err != nil {
			return nil, err
		}
	}
	raw, err := s.sharedRaw(ctx2, sh, ma)
	if err != nil {
		return nil, err
	}
	p, err := s.sharedStat(ctx, cut, sh, ls, raw)
	if err != nil {
		return nil, err
	}
	out := omap.New()
	if p.Len() > 0 {
		out.Set(ma, p)
	}
	return omap.Of("projects", out, "shared", shared0), nil
}

// SetProjDataFor: SetProjData của cổng rpc / REST; maDA là dự án Dezon được chia sẻ -> 403 (cài đặt công ty "__cty" không đổi).
func (s *Service) SetProjDataFor(ctx context.Context, a *actor.Actor, maDA, khoa, giaTri any, an ...any) (*omap.Map, error) {
	if err := s.shareRO(ctx, a, maDA); err != nil {
		return nil, err
	}
	if k := jsval.Trim(jsval.S(khoa)); jsval.Trim(jsval.S(maDA)) == "__cty" && slices.Contains(dzNccKeys, k) {
		v, err := s.boNccDezon(ctx, k, giaTri) // không lưu lại mục chép từ công ty chính (dezon_ncc.go)
		if err != nil {
			return nil, err
		}
		giaTri = v
	}
	return s.SetProjData(ctx, a, maDA, khoa, giaTri, an...)
}
