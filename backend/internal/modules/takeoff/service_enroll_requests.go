package takeoff

// Ghi danh sản phẩm của nhà cung cấp vào dự án được chia sẻ (chỉ bản Go, N67, migration 0108, bảng yeu_cau_ghi_danh =
// project_enroll_requests). Công ty loại nhà cung cấp (cong_ty.phan_loai = "ncc") không ghi thẳng được vào dự án Dezon được chia sẻ
// hay dự án chung của công ty khác (shareRO 403): mỗi lần ghi danh 1 sản phẩm vào 1 dự án như vậy là 1 phiếu chờ duyệt, chỉ super
// (Super Admin, Dev) duyệt / từ chối. Duyệt = thêm dòng (AddLine) vào bóc tách của dự án dưới ngữ cảnh công ty sở hữu dự án.
// Dự án của chính công ty nhà cung cấp vẫn ghi thẳng như cũ (POST /projects/:id/lines).

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

const (
	gdLyDoMax    = 500
	gdListMax    = 500
	kindGdCho    = "gd_cho_duyet"
	kindGdDuyet  = "gd_duyet"
	kindGdTuChoi = "gd_tu_choi"

	msgGdChiNcc    = "Chỉ tài khoản nhà cung cấp gửi được yêu cầu ghi danh vào dự án Dezon"
	msgGdKhongCan  = "Dự án này không cần duyệt, ghi danh trực tiếp"
	msgGdThieuMa   = "Thiếu mã sản phẩm"
	msgGdTrung     = "Sản phẩm này đã gửi duyệt ghi danh vào dự án, đang chờ duyệt"
	msgGdDaXuLy    = "Yêu cầu đã được xử lý"
	msgGdKhongThay = "Không tìm thấy yêu cầu ghi danh"
	msgGdChiSuper  = "Chỉ Dezon Pro được duyệt yêu cầu ghi danh sản phẩm vào dự án"
	msgGdNhapLyDo  = "Nhập lý do từ chối"
	msgGdLyDoDai   = "Lý do tối đa 500 ký tự"
	msgGdChuaNoiDB = "Chưa nối database"
	msgGdSoLuong   = "Số lượng không hợp lệ"

	gdSoLuongMax = 1e9
)

// gdProductKeys: khoá của sản phẩm mà AddLine đọc - bản chụp lưu ở phiếu chỉ giữ các khoá này.
var gdProductKeys = []string{"ma", "ten", "thuongHieu", "ncc", "moTa", "kichThuoc", "hinhAnh", "dvt", "nhom", "hangMuc", "loai",
	"donGiaVon", "chietKhau", "donGiaBan", "lnPct", "ckKhach", "extra"}

// gdExtraDrop: id nội bộ (sản phẩm / công tác / dòng của công ty nhà cung cấp) không mang sang dòng của công ty sở hữu dự án.
var gdExtraDrop = []string{"spId", "ctId", "recordId", "lineId"}

// gdCleanExtra: extra đã bỏ gdExtraDrop (bản sao); không có khoá nào -> giữ nguyên.
func gdCleanExtra(v any) any {
	m := jsval.AsMap(v)
	if m == nil {
		return v
	}
	var out *omap.Map
	for _, k := range gdExtraDrop {
		if m.Has(k) {
			if out == nil {
				out = m.Clone()
			}
			out.Delete(k)
		}
	}
	if out == nil {
		return v
	}
	return out
}

// gdSoLuong: số lượng của phiếu: không phải số hữu hạn / <= 0 -> 1 (như AddLine); quá gdSoLuongMax -> 400.
func gdSoLuong(v any) (float64, error) {
	sl := jsval.ToNumber(v)
	if math.IsNaN(sl) || math.IsInf(sl, 0) || sl <= 0 {
		return 1, nil
	}
	if sl > gdSoLuongMax {
		return 0, apperr.BadRequest(msgGdSoLuong)
	}
	return sl, nil
}

// gdApprove: chỉ giá trị boolean true là duyệt (chuỗi "false", số... = không duyệt, phải có lý do từ chối).
func gdApprove(v any) bool { return jsval.StrictEquals(v, true) }

// gdErr: chưa chạy migration 0108 / 0109 -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func gdErr(err error) error {
	if err == nil {
		return nil
	}
	m := err.Error()
	if strings.Contains(m, "does not exist") && (strings.Contains(m, tblEnroll+".loai") || strings.Contains(m, "project_enroll_requests.kind")) {
		return apperr.New("Chưa có cột loại phiếu ghi danh (migration 0109_project_enroll_requests_kind). " + apperr.HDMig)
	}
	if (strings.Contains(m, "project_enroll_requests") || strings.Contains(m, tblEnroll)) &&
		(strings.Contains(m, "does not exist") || strings.Contains(m, "không có")) {
		return apperr.New("Chưa có bảng yêu cầu ghi danh (migration 0108_project_enroll_requests). " + apperr.HDMig)
	}
	return err
}

// companyCtx: ngữ cảnh công ty congTyID (vai trò admin) cho đường duyệt của super: ghi phiếu theo công ty nhà cung cấp, thêm dòng
// theo công ty sở hữu dự án.
func companyCtx(ctx context.Context, uid, congTyID any) context.Context {
	return tenant.With(ctx, tenant.Ctx{UID: uid, Role: "admin", CongTyID: congTyID, ViewAs: congTyID})
}

// isNcc: công ty của phiên là loại nhà cung cấp; chưa nối CompanyTyper / không có công ty -> không.
func (s *Service) isNcc(ctx context.Context) (bool, error) {
	ct := tenant.TenantID(ctx)
	if s.ctypes == nil || !jsval.Truthy(ct) {
		return false, nil
	}
	loai, ok, err := s.ctypes.CompanyType(ctx, ct)
	if err != nil {
		return false, err
	}
	return ok && loai == contracts.CompanyTypeNcc, nil
}

// tenNguoiGd: họ tên người đang gọi; không đọc được thì username.
func (s *Service) tenNguoiGd(ctx context.Context, a *actor.Actor) string {
	if n, err := s.enroll.UserName(ctx, a.UID); err == nil && n != "" {
		return n
	}
	return a.U
}

// gdSnapshot: bản chụp sản phẩm gửi cho AddLine khi duyệt: chỉ khoá AddLine đọc, tầng "" (Chưa phân tầng); nhóm số bị ẩn với người
// gửi thì không lấy số client gửi mà theo sản phẩm trong danh mục (như fillAdd khi không có dòng nguồn), không thấy sản phẩm -> 0.
func (s *Service) gdSnapshot(ctx context.Context, p *omap.Map, h lineHide) (*omap.Map, error) {
	out := omap.New()
	for _, k := range gdProductKeys {
		if p.Has(k) {
			out.Set(k, p.Val(k))
		}
	}
	out.Set("tang", "")
	if out.Has("extra") {
		out.Set("extra", gdCleanExtra(out.Val("extra")))
	}
	if !h.any() {
		return out, nil
	}
	if h.von {
		out.Set("chietKhau", 0.0)
		if out.Has("extra") {
			out.Set("extra", keepDxGiam(out.Val("extra"), nil))
		}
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
	sp, err := s.findProduct(ctx, p.Val("recordId"), p.Val("ma"), p)
	if err != nil {
		return nil, err
	}
	fillFromProduct(out, sp, h)
	return out, nil
}

// EnrollRequestFor: nhà cung cấp gửi phiếu ghi danh sản phẩm product (số lượng soLuong) vào dự án được chia sẻ maDA.
func (s *Service) EnrollRequestFor(ctx context.Context, a *actor.Actor, maDA, product, soLuong any) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ncc, err := s.isNcc(ctx)
	if err != nil {
		return nil, err
	}
	if !ncc {
		return nil, apperr.Forbidden(msgGdChiNcc)
	}
	ma := jsval.Trim(jsval.S(maDA))
	ctx2, sh, shared, err := s.openShared(ctx, a, ma)
	if err != nil {
		return nil, err
	}
	if !shared || sh == nil || !jsval.Truthy(sh.MainID) {
		return nil, apperr.BadRequest(msgGdKhongCan)
	}
	p := jsval.AsMap(product)
	maSP := jsval.Trim(jsval.S(p.Val("ma")))
	if maSP == "" {
		return nil, apperr.BadRequest(msgGdThieuMa)
	}
	if s.approval != nil {
		chua, err := s.approval.ChuaDuyet(ctx, maSP)
		if err != nil {
			return nil, err
		}
		if chua {
			return nil, apperr.BadRequest(msgChuaDuyet)
		}
	}
	if s.enroll == nil {
		return nil, apperr.E(503, msgGdChuaNoiDB)
	}
	sl, err := gdSoLuong(soLuong)
	if err != nil {
		return nil, err
	}
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	// quyền theo hạng mục như AddLineFor: người gửi phải được Thêm dòng ở hạng mục nhom
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if err := catCheckRow(cr, jsval.S(jsval.Or(p.Val("nhom"), "")), "create"); err != nil {
		return nil, err
	}
	snap, err := s.gdSnapshot(ctx, p, h)
	if err != nil {
		return nil, err
	}
	snap.Set("ma", maSP)
	dup, err := s.enroll.PendingEnroll(ctx, gdKindSp, ma, maSP)
	if err != nil {
		return nil, gdErr(err)
	}
	if dup {
		return nil, apperr.E(409, msgGdTrung)
	}
	who := s.tenNguoiGd(ctx, a)
	now := jsval.NowISO()
	row := omap.Of("ma_du_an", ma, "cong_ty_du_an_id", sh.MainID, "loai", gdKindSp, "ma_sp", maSP, "ten_sp", jsval.S(snap.Val("ten")),
		"thuong_hieu", jsval.S(snap.Val("thuongHieu")), "so_luong", sl, "san_pham", snap, "nguoi_gui_id", a.UID, "nguoi_gui_ten", who,
		"trang_thai", "pending", "created_at", now, "updated_at", now)
	r, err := s.enroll.InsertEnroll(ctx, row)
	if err != nil {
		if database.CodeOf(err) == "23505" { // 2 lần gửi cùng lúc: chỉ mục duy nhất của phiếu đang chờ
			return nil, apperr.E(409, msgGdTrung)
		}
		return nil, gdErr(err)
	}
	if r == nil {
		r = row
	}
	cty := s.gdCompanyName(ctx, tenant.TenantID(ctx))
	tenDA := s.gdProjectName(ctx2, ma)
	s.gdBaoSuper(ctx, a, r.Val("id"), who, cty, jsval.S(snap.Val("ten")), maSP, ma, tenDA)
	return omap.Of("request", gdOut(r, cty, tenDA, h)), nil
}

// gdCompanyName / gdProjectName: tên để hiện; lỗi -> "".
func (s *Service) gdCompanyName(ctx context.Context, id any) string {
	m, err := s.enroll.CompanyNames(ctx, []string{jsval.Str(id)})
	if err != nil {
		return ""
	}
	return m[jsval.Str(id)]
}

func (s *Service) gdProjectName(ctx context.Context, ma string) string {
	m, err := s.enroll.ProjectNames(ctx, []string{ma})
	if err != nil {
		return ""
	}
	return m[ma]
}

// gdBaoSuper: báo mọi super đang hoạt động (trừ chính người gửi) có phiếu ghi danh chờ duyệt. Gọi sau khi ghi; lỗi chỉ ghi log.
func (s *Service) gdBaoSuper(ctx context.Context, a *actor.Actor, id any, who, cty, tenSP, maSP, maDA, tenDA string) {
	s.gdBaoSuperMsg(ctx, a, id, "Yêu cầu ghi danh sản phẩm vào dự án", gdWho(who, cty)+" gửi duyệt ghi danh sản phẩm "+
		gdTen(tenSP, maSP)+" vào dự án "+gdTen(tenDA, maDA)+", vào Cài đặt > QS PRO > Yêu cầu để duyệt.")
}

// gdWho: "Người gửi (Công ty)"; không có tên công ty -> người gửi.
func gdWho(who, cty string) string {
	if cty != "" {
		return who + " (" + cty + ")"
	}
	return who
}

// gdBaoSuperMsg: gửi title / body (kind gd_cho_duyet) cho mọi super đang hoạt động trừ chính người gửi; lỗi chỉ ghi log.
func (s *Service) gdBaoSuperMsg(ctx context.Context, a *actor.Actor, id any, title, body string) {
	if s.notifier == nil {
		return
	}
	ids, err := s.enroll.ActiveSuperIDs(ctx)
	if err != nil {
		logger.Error("bóc tách", "đọc super để báo ghi danh lỗi:", err.Error())
		return
	}
	for _, uid := range ids {
		if jsval.ToString(uid) != jsval.ToString(a.UID) {
			s.notifier.Notify(ctx, uid, kindGdCho, title, body, id)
		}
	}
}

// gdTen: "Tên (mã)"; không có tên -> mã.
func gdTen(ten, ma string) string {
	if ten == "" || ten == ma {
		return ma
	}
	return ten + " (" + ma + ")"
}

// gdOut: phiếu -> object cho client (thứ tự khoá cố định, "kind" cuối). Giá lấy từ bản chụp (không có -> 0) để super xem khi
// duyệt; nhóm số bị ẩn với người xem h đặt 0 như stripLine (bản chụp có thể mang giá danh mục mà người gửi không được thấy).
// Phiếu thêm nhà cung cấp (kind "ncc", N68): giá luôn 0.
func gdOut(r *omap.Map, cty, tenDA string, h lineHide) *omap.Map {
	sp := jsval.AsMap(r.Val("san_pham"))
	kind := gdKindOf(r)
	von, ck, ban := qscore.N(sp.Val("donGiaVon")), qscore.N(sp.Val("chietKhau")), qscore.N(sp.Val("donGiaBan"))
	if kind == gdKindNcc {
		von, ck, ban = 0, 0, 0
	}
	if h.gia {
		von = 0
	}
	if h.von {
		ck = 0
	}
	if h.ban {
		ban = 0
	}
	return omap.Of("id", r.Val("id"), "companyId", r.Val("cong_ty_id"), "companyName", cty, "projectCode", jsval.S(r.Val("ma_du_an")),
		"projectName", tenDA, "productCode", jsval.S(r.Val("ma_sp")), "productName", jsval.S(r.Val("ten_sp")),
		"brand", jsval.S(r.Val("thuong_hieu")), "quantity", qscore.N(r.Val("so_luong")), "status", jsval.S(r.Val("trang_thai")),
		"requesterName", jsval.S(r.Val("nguoi_gui_ten")), "resolverName", jsval.S(r.Val("nguoi_duyet_ten")),
		"resolutionNote", jsval.S(r.Val("ly_do")), "resolvedAt", jsval.Or(r.Val("duyet_luc"), nil),
		"createdAt", jsval.Or(r.Val("created_at"), nil), "lineId", jsval.Or(r.Val("dong_id"), nil),
		"costPrice", von, "discountPct", ck, "salePrice", ban, "kind", kind)
}

// EnrollRequests: phiếu ghi danh (status pending | approved | rejected | all, mặc định / sai = pending; kind sp | ncc | all, mặc định
// / sai = all), mới nhất trước, tối đa gdListMax. Super không chọn công ty: mọi công ty; người khác (và super đang xem 1 công ty):
// phiếu của công ty đó.
func (s *Service) EnrollRequests(ctx context.Context, a *actor.Actor, status, kind any) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if s.enroll == nil {
		return nil, apperr.E(503, msgGdChuaNoiDB)
	}
	st := jsval.Trim(jsval.S(status))
	switch st {
	case "approved", "rejected":
	case "all":
		st = ""
	default:
		st = "pending"
	}
	kd := jsval.Trim(jsval.S(kind))
	if kd != gdKindSp && kd != gdKindNcc {
		kd = ""
	}
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	// super không "xem như" công ty nào: phiếu của mọi công ty (super thuộc công ty Dezon từ migration 0086)
	all := a.IsSuper() && !jsval.Truthy(tenant.From(ctx).ViewAs)
	rows, err := s.enroll.ListEnroll(ctx, st, kd, gdListMax, all)
	if err != nil {
		return nil, gdErr(err)
	}
	ctIDs, seen := []string{}, map[string]bool{}
	byOwner := map[string][]string{}
	owners := []string{}
	for _, r := range rows {
		if id := jsval.Str(r.Val("cong_ty_id")); id != "" && !seen[id] {
			seen[id] = true
			ctIDs = append(ctIDs, id)
		}
		o := jsval.Str(r.Val("cong_ty_du_an_id"))
		if _, ok := byOwner[o]; !ok {
			owners = append(owners, o)
		}
		byOwner[o] = append(byOwner[o], jsval.S(r.Val("ma_du_an")))
	}
	ctys, err := s.enroll.CompanyNames(ctx, ctIDs)
	if err != nil {
		ctys = map[string]string{}
	}
	das := map[string]map[string]string{}
	for _, o := range owners {
		if o == "" {
			continue
		}
		m, err := s.enroll.ProjectNames(companyCtx(ctx, a.UID, o), byOwner[o])
		if err != nil {
			m = map[string]string{}
		}
		das[o] = m
	}
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = gdOut(r, ctys[jsval.Str(r.Val("cong_ty_id"))], das[jsval.Str(r.Val("cong_ty_du_an_id"))][jsval.S(r.Val("ma_du_an"))], h)
	}
	return omap.Of("requests", out), nil
}

// EnrollResolve: super duyệt (thêm dòng vào bóc tách của dự án đích) hoặc từ chối (lyDo bắt buộc) phiếu rid. Giành phiếu bằng
// update có điều kiện trang_thai = pending; thêm dòng lỗi thì phiếu vẫn chờ duyệt (Tx huỷ, hoặc bù trừ khi không có Tx). approveV
// chỉ boolean true mới là duyệt.
func (s *Service) EnrollResolve(ctx context.Context, a *actor.Actor, rid, approveV, lyDoV any) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if !a.IsSuper() {
		return nil, apperr.Forbidden(msgGdChiSuper)
	}
	approve := gdApprove(approveV)
	lyDo := strings.TrimSpace(jsval.S(lyDoV))
	if !approve && lyDo == "" {
		return nil, apperr.BadRequest(msgGdNhapLyDo)
	}
	if utf8.RuneCountInString(lyDo) > gdLyDoMax {
		return nil, apperr.BadRequest(msgGdLyDoDai)
	}
	if s.enroll == nil {
		return nil, apperr.E(503, msgGdChuaNoiDB)
	}
	id := jsval.Trim(jsval.S(rid))
	if id == "" {
		return nil, apperr.NotFound(msgGdKhongThay)
	}
	r, err := s.enroll.EnrollByID(ctx, id)
	if err != nil {
		return nil, gdErr(err)
	}
	if r == nil {
		return nil, apperr.NotFound(msgGdKhongThay)
	}
	if jsval.S(r.Val("trang_thai")) != "pending" {
		return nil, apperr.E(409, msgGdDaXuLy)
	}
	nccCtx := companyCtx(ctx, a.UID, r.Val("cong_ty_id"))
	ownCtx := companyCtx(ctx, a.UID, r.Val("cong_ty_du_an_id"))
	maDA, maSP := jsval.S(r.Val("ma_du_an")), jsval.S(r.Val("ma_sp"))
	nccReq := gdKindOf(r) == gdKindNcc
	if nccReq && approve && s.suppliers == nil {
		return nil, apperr.E(503, msgNccChuaNoi)
	}
	if !nccReq && approve && s.approval != nil {
		chua, err := s.approval.ChuaDuyet(nccCtx, maSP)
		if err != nil {
			return nil, err
		}
		if chua {
			return nil, apperr.BadRequest(msgChuaDuyet)
		}
	}
	now := jsval.NowISO()
	patch := omap.Of("trang_thai", "approved", "nguoi_duyet_id", a.UID, "nguoi_duyet_ten", s.tenNguoiGd(ctx, a),
		"duyet_luc", now, "updated_at", now)
	if !approve {
		patch.Set("trang_thai", "rejected").Set("ly_do", lyDo)
	}
	tenDA := s.gdProjectName(ownCtx, maDA)
	// Kho phiếu và kho dòng cùng 1 *database.DB: giành phiếu + thêm dòng + ghi dong_id trong 1 Tx (ngữ cảnh công ty đổi bằng ctx con
	// nên vẫn chung transaction); kho khác (test giả) thì bù trừ: thêm dòng lỗi trả phiếu về chờ duyệt.
	db := s.gdTxDB()
	step := func(tx context.Context) error {
		ncc, own := companyCtx(tx, a.UID, r.Val("cong_ty_id")), companyCtx(tx, a.UID, r.Val("cong_ty_du_an_id"))
		claim, err := s.enroll.UpdateEnroll(ncc, id, true, patch)
		if err != nil {
			return gdErr(err)
		}
		if len(claim) == 0 || claim[0] == nil {
			return apperr.E(409, msgGdDaXuLy)
		}
		cur := claim[0]
		if !approve {
			r = cur
			return nil
		}
		var line *omap.Map
		if nccReq {
			err = s.suppliers.AddProjectSupplier(own, maDA, jsval.S(cur.Val("ten_sp")))
		} else {
			line, err = s.AddLine(own, maDA, jsval.AsMap(cur.Val("san_pham")), qscore.N(cur.Val("so_luong")))
		}
		if err != nil {
			if db == nil {
				back := omap.Of("trang_thai", "pending", "nguoi_duyet_id", nil, "nguoi_duyet_ten", "", "duyet_luc", nil, "updated_at", jsval.NowISO())
				if _, e2 := s.enroll.UpdateEnroll(ncc, id, false, back); e2 != nil {
					logger.Error("bóc tách", "trả phiếu ghi danh "+id+" về chờ duyệt lỗi (phiếu kẹt ở đã duyệt, chưa có dòng):", e2.Error())
				}
			}
			if err.Error() == apperr.DAMat {
				return apperr.NotFound(apperr.DAMat)
			}
			return err
		}
		if nccReq {
			r = cur
			return nil
		}
		lid := jsval.ToNumber(line.Val("lineId"))
		got, err := s.enroll.UpdateEnroll(ncc, id, false, omap.Of("dong_id", lid))
		if err != nil {
			if db != nil {
				return gdErr(err)
			}
			logger.Error("bóc tách", "ghi dong_id "+jsval.NumberToString(lid)+" vào phiếu ghi danh "+id+" lỗi (dòng đã thêm):", err.Error())
		}
		if err == nil && len(got) > 0 && got[0] != nil {
			r = got[0]
		} else {
			r = cur.Set("dong_id", lid)
		}
		return nil
	}
	var err2 error
	if db != nil {
		err2 = db.Tx(ctx, step)
	} else {
		err2 = step(ctx)
	}
	if err2 != nil {
		return nil, err2
	}
	tenSP := jsval.S(r.Val("ten_sp"))
	if s.notifier != nil && nccReq {
		s.nccBaoNguoiGui(nccCtx, r, tenSP, gdTen(tenDA, maDA), approve, lyDo)
	} else if s.notifier != nil {
		sp, da := gdTen(tenSP, maSP), gdTen(tenDA, maDA)
		if approve {
			s.notifier.Notify(nccCtx, r.Val("nguoi_gui_id"), kindGdDuyet, "Ghi danh sản phẩm đã được duyệt",
				"Sản phẩm "+sp+" đã được ghi danh vào dự án "+da, r.Val("id"))
		} else {
			s.notifier.Notify(nccCtx, r.Val("nguoi_gui_id"), kindGdTuChoi, "Ghi danh sản phẩm bị từ chối",
				"Sản phẩm "+sp+" không được duyệt ghi danh vào dự án "+da+": "+lyDo, r.Val("id"))
		}
	}
	return omap.Of("request", gdOut(r, s.gdCompanyName(ctx, r.Val("cong_ty_id")), tenDA, lineHide{})), nil
}

// gdTxDB: *database.DB chung của kho phiếu và kho dòng (cả hai là pgRepo cùng DB); khác -> nil (không gói được 1 Tx).
func (s *Service) gdTxDB() *database.DB {
	e, ok1 := s.enroll.(*pgRepo)
	l, ok2 := s.repo.(*pgRepo)
	if !ok1 || !ok2 || e.db == nil || e.db != l.db {
		return nil
	}
	return e.db
}
