package materials

import (
	"context"
	"strconv"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Duyệt sản phẩm lên kho Dezon (chỉ bản Go, migration 0100): Cài đặt > QS PRO > Yêu cầu > "Sản phẩm chờ duyệt".
// Trạng thái từng SP: da_duyet của db_san_pham + dòng duyet_dezon (loai 'sp', khoa = id SP dạng chữ) giữ lý do từ chối và
// bản chép ở công ty chính (ma_dezon). SP của công ty KHÔNG phải công ty chính chỉ quản trị hệ thống (super) duyệt / từ chối.

const (
	reviewMaxCho   = 300 // tối đa số SP trả về
	reviewMaxDuyet = 50  // SP đã duyệt gần nhất kèm theo
	kindSpTuChoi   = "sp_tu_choi"
	msgNhapLyDo    = "Nhập lý do từ chối."
	reviewCols     = "id,ma_sp,ten_sp,thuong_hieu,nha_cung_cap,hang_muc,anh_sp,nguoi_tao,ngay_tao,nguoi_sua,da_duyet,nguoi_duyet,ngay_duyet,cong_ty_id"
)

// quyenDuyetDezon: được duyệt / từ chối SP ở công ty hiện hành. Công ty không phải công ty chính (ShareOf != nil) thì chỉ super;
// công ty chính giữ luật của SpApprovalRights.
func (s *Service) quyenDuyetDezon(ctx context.Context, a *actor.Actor) (bool, error) {
	duyet, _, err := s.SpApprovalRights(ctx, a)
	if err != nil || !duyet || a.IsSuper() || s.share == nil {
		return duyet, err
	}
	sh, err := s.share.ShareOf(ctx)
	if err != nil {
		return false, err
	}
	return sh == nil, nil
}

// reviewMap: dòng duyet_dezon loai 'sp' theo khoa (id SP) của các SP trong rows.
func (s *Service) reviewMap(ctx context.Context, rows []*omap.Map) (map[string]*omap.Map, error) {
	out := map[string]*omap.Map{}
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, jsval.ToString(r.Val("id")))
	}
	dz, err := s.repo.Select(ctx, "duyet_dezon", database.SelectOpt{Filter: "loai=eq.sp&khoa=in.(" + strings.Join(ids, ",") + ")"})
	if err != nil {
		return nil, tblErr(err, "duyet_dezon")
	}
	for _, r := range dz {
		out[jsval.ToString(r.Val("khoa"))] = r
	}
	return out, nil
}

// ListProductReviews: GET /product-reviews -> {items, duyet}. SP chưa duyệt của công ty hiện hành (Chờ duyệt / Từ chối theo
// duyet_dezon) + tối đa 50 SP duyệt gần nhất; tối đa 300 dòng. Không trả giá.
func (s *Service) ListProductReviews(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	duyet, err := s.quyenDuyetDezon(ctx, a)
	if err != nil {
		return nil, err
	}
	cho, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: reviewCols, Filter: "da_duyet=not.is.true",
		Order: "id.desc", Limit: reviewMaxCho})
	if err != nil {
		return nil, apperr.ColErr(err)
	}
	daDuyet, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: reviewCols, Filter: "da_duyet=is.true",
		Order: "ngay_duyet.desc.nullslast,id.desc", Limit: reviewMaxDuyet})
	if err != nil {
		return nil, apperr.ColErr(err)
	}
	rows := append(cho, daDuyet...)
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return nil, err
	}
	pv, err := s.phamViCua(ctx, a)
	if err != nil {
		return nil, err
	}
	thay := rows[:0:0]
	for _, r := range rows {
		if anDong(chu, chuDong(r)) || !pv.thayDong(r) {
			continue
		}
		thay = append(thay, r)
		if len(thay) == reviewMaxCho {
			break
		}
	}
	rv, err := s.reviewMap(ctx, thay)
	if err != nil {
		return nil, err
	}
	items := make([]any, 0, len(thay))
	for _, r := range thay {
		d := rv[jsval.ToString(r.Val("id"))]
		tt, lyDo, nguoi, ngay := "cho", any(""), r.Val("nguoi_duyet"), r.Val("ngay_duyet")
		switch {
		case r.Val("da_duyet") == true:
			tt = "daDuyet"
		case d != nil && d.Val("trang_thai") == "rejected":
			tt, lyDo, nguoi, ngay = "tuChoi", jsval.S(d.Val("ly_do")), d.Val("nguoi_duyet"), d.Val("ngay_duyet")
		default:
			nguoi, ngay = nil, nil
		}
		lenDz := d != nil && jsval.Trim(jsval.S(d.Val("ma_dezon"))) != ""
		items = append(items, omap.Of("id", r.Val("id"), "ma", jsval.S(r.Val("ma_sp")), "ten", jsval.S(r.Val("ten_sp")),
			"thuongHieu", jsval.S(r.Val("thuong_hieu")), "ncc", jsval.S(r.Val("nha_cung_cap")), "hangMuc", jsval.S(r.Val("hang_muc")),
			"anh", firstImg(r.Val("anh_sp")), "nguoiTao", jsval.S(r.Val("nguoi_tao")), "ngayTao", r.Val("ngay_tao"),
			"trangThai", tt, "lyDo", lyDo, "nguoiDuyet", nguoi, "ngayDuyet", ngay, "daLenDezon", lenDz))
	}
	return omap.Of("items", items, "duyet", duyet), nil
}

// idsOf: danh sách id SP (chữ số, không trùng) từ thân {ids}.
func idsOf(v any) []string {
	out := []string{}
	co := map[string]bool{}
	for _, x := range jsval.AsArray(v) {
		k := jsval.Trim(jsval.ToString(x))
		if isDigits(k) && !co[k] {
			co[k] = true
			out = append(out, k)
		}
	}
	return out
}

// ghiReview: upsert dòng duyet_dezon (cong_ty_id, loai, khoa) bằng patch; chưa có thì chèn (trùng do bấm song song -> cập nhật lại).
func (s *Service) ghiReview(ctx context.Context, ct any, loai, khoa string, patch, them *omap.Map) error {
	loc := "loai=eq." + loai + "&" + database.Eq("khoa", khoa)
	if jsval.Truthy(ct) {
		loc += "&" + database.Eq("cong_ty_id", ct)
	}
	got, err := s.repo.Update(ctx, "duyet_dezon", loc, patch)
	if err != nil || len(got) > 0 {
		return err
	}
	row := omap.Of("cong_ty_id", ct, "loai", loai, "khoa", khoa)
	them.Each(func(k string, v any) { row.Set(k, v) })
	patch.Each(func(k string, v any) { row.Set(k, v) })
	if _, err = s.repo.InsertOne(ctx, "duyet_dezon", row); err != nil && reDup.MatchString(err.Error()) {
		_, err = s.repo.Update(ctx, "duyet_dezon", loc, patch)
	}
	return err
}

// RejectProductReviews: POST /product-reviews/reject {ids, note} -> {n}. Cùng quyền với duyệt (quyenDuyetDezon), lý do bắt buộc;
// SP giữ Chưa duyệt, duyet_dezon = rejected + lý do, ghi lịch sử + audit, báo người tạo (kind sp_tu_choi).
func (s *Service) RejectProductReviews(ctx context.Context, a *actor.Actor, idsV any, noteV any) (*omap.Map, error) {
	duyet, err := s.quyenDuyetDezon(ctx, a)
	if err != nil {
		return nil, err
	}
	if !duyet {
		return nil, apperr.Forbidden(msgKhongDuyet)
	}
	lyDo, err := lyDoOf(noteV)
	if err != nil {
		return nil, apperr.BadRequest(err.Error())
	}
	if lyDo == "" {
		return nil, apperr.BadRequest(msgNhapLyDo)
	}
	ids := idsOf(idsV)
	if len(ids) == 0 {
		return nil, apperr.BadRequest("Chưa chọn sản phẩm.")
	}
	if len(ids) > reviewMaxCho {
		return nil, apperr.BadRequest("Tối đa " + strconv.Itoa(reviewMaxCho) + " sản phẩm mỗi lần.")
	}
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: reviewCols, Filter: "id=in.(" + strings.Join(ids, ",") + ")",
		Order: "id.asc"})
	if err != nil {
		return nil, apperr.ColErr(err)
	}
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return nil, err
	}
	pv, err := s.phamViCua(ctx, a)
	if err != nil {
		return nil, err
	}
	who := actorName(a, anDanh)
	now := jsval.NowISO()
	type nhan struct {
		ct, user any
		n        int
		vd       string
		ref      any
	}
	var thuTu []string
	bao := map[string]*nhan{}
	ten := []string{}
	n := 0
	for _, r := range rows {
		if anDong(chu, chuDong(r)) || !pv.thayDong(r) || r.Val("da_duyet") == true {
			continue
		}
		id := jsval.ToString(r.Val("id"))
		if err := s.guardSpChung(ctx, id); err != nil {
			return nil, err
		}
		patch := omap.Of("trang_thai", "rejected", "ly_do", lyDo, "nguoi_duyet", who, "ngay_duyet", now, "updated_at", now)
		gui := jsval.S(jsval.Or(r.Val("nguoi_sua"), r.Val("nguoi_tao")))
		if err := s.ghiReview(ctx, r.Val("cong_ty_id"), "sp", id, patch, omap.Of("ten", jsval.S(r.Val("ten_sp")), "nguoi_gui", gui)); err != nil {
			return nil, tblErr(apperr.ColErr(err), "duyet_dezon")
		}
		ma := jsval.S(r.Val("ma_sp"))
		if ma == "" {
			ma = jsval.S(r.Val("ten_sp"))
		}
		s.spHistory(ctx, a, ma, []change{{"TRẠNG THÁI DUYỆT", "Chưa duyệt", "Từ chối: " + lyDo}})
		if len(ten) < 8 {
			ten = append(ten, ma)
		}
		n++
		if u := jsval.Trim(jsval.S(r.Val("nguoi_tao"))); u != "" && u != a.U {
			k := jsval.ToString(r.Val("cong_ty_id")) + "|" + u
			if bao[k] == nil {
				bao[k] = &nhan{ct: r.Val("cong_ty_id"), user: u, vd: jsval.S(r.Val("ten_sp")), ref: r.Val("id")}
				thuTu = append(thuTu, k)
			}
			bao[k].n++
		}
	}
	if n == 0 {
		return nil, apperr.BadRequest("Không có sản phẩm chờ duyệt nào trong danh sách đã chọn.")
	}
	duoi := ""
	if n > len(ten) {
		duoi = "…"
	}
	s.logAudit(ctx, a, "tu_choi_sp", "Từ chối "+strconv.Itoa(n)+" sản phẩm: "+strings.Join(ten, ", ")+duoi+" - lý do: "+lyDo)
	if s.notifier != nil {
		for _, k := range thuTu {
			b := bao[k]
			uid, err := s.userIDTheoTen(ctx, b.ct, jsval.S(b.user))
			if err != nil || uid == nil {
				continue
			}
			msg := who + " từ chối " + strconv.Itoa(b.n) + " sản phẩm bạn nhập"
			if b.vd != "" {
				msg += " (vd: " + b.vd + ")"
			}
			s.notifier.Notify(ctx, uid, kindSpTuChoi, "Sản phẩm bị từ chối", noiLyDo(msg, lyDo)+". Sửa lại sản phẩm để gửi duyệt lại.", b.ref)
		}
	}
	s.cacheClear()
	return omap.Of("n", float64(n)), nil
}

// userIDTheoTen: id tài khoản đang hoạt động có username = ten trong công ty ct (nil = không thấy).
func (s *Service) userIDTheoTen(ctx context.Context, ct any, ten string) (any, error) {
	loc := database.Eq("username", ten)
	if jsval.Truthy(ct) {
		loc += "&" + database.Eq("cong_ty_id", ct)
	}
	// NoScope: super duyệt khi chưa chọn công ty thì không có ngữ cảnh công ty; điều kiện công ty ghi tường minh ở trên
	us, err := s.repo.Select(ctx, "users", database.SelectOpt{Select: "id,active", Filter: loc, Limit: 1, NoScope: true})
	if err != nil || len(us) == 0 || jsval.StrictEquals(us[0].Val("active"), false) {
		return nil, err
	}
	return us[0].Val("id"), nil
}

// choDuyetLai: SP vừa được sửa -> dòng duyet_dezon của nó (đã duyệt / bị từ chối) về Chờ duyệt, xoá lý do. Bản chép ở kho Dezon
// (ma_dezon) giữ nguyên tới lần duyệt sau. Không nối kho Dezon (share nil, test golden đối chiếu Node) thì không làm gì.
// Lỗi chỉ ghi log.
func (s *Service) choDuyetLai(ctx context.Context, a *actor.Actor, cur *omap.Map) {
	if s.share == nil || cur == nil || !jsval.Truthy(cur.Val("id")) {
		return
	}
	loc := "loai=eq.sp&" + database.Eq("khoa", jsval.ToString(cur.Val("id"))) + "&trang_thai=neq.pending"
	if ct := cur.Val("cong_ty_id"); jsval.Truthy(ct) {
		loc += "&" + database.Eq("cong_ty_id", ct)
	}
	patch := omap.Of("trang_thai", "pending", "ly_do", nil, "updated_at", jsval.NowISO())
	if a != nil && a.U != "" {
		patch.Set("nguoi_gui", a.U)
	}
	if _, err := s.repo.Update(ctx, "duyet_dezon", loc, patch); err != nil {
		logger.Error("duyệt Dezon", "về chờ duyệt lỗi:", err.Error())
	}
}
