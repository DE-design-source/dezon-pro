package projects

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Duyệt dự án lên Danh sách dự án (N63, chỉ bản Go, migration 0103, bảng duyet_dezon loai 'da', khoa = mã dự án). Không tự gửi: công ty
// KHÔNG phải công ty chính bấm Gửi duyệt -> 'pending' (báo mọi super); chỉ super duyệt / từ chối / gỡ. Đã duyệt -> mọi công ty xem được
// dự án (shared_peer.go). Trạng thái cho client: cho | tuChoi | daDuyet | "" (chưa gửi = không có dòng). Dự án của công ty chính được miễn.
//   gửi: "" / tuChoi -> cho; rút (công ty): cho / tuChoi / daDuyet -> ""; super: cho -> daDuyet | tuChoi, daDuyet -> tuChoi (gỡ).
// Dòng duyệt chỉ có nghĩa khi dự án còn thật trong đúng công ty; xoá dự án xoá dòng cùng transaction (xoaDaReview).

const (
	kindDaChoDuyet = "da_cho_duyet"
	kindDaDuyet    = "da_duyet"
	kindDaTuChoi   = "da_tu_choi"
	daRvListMax    = 500
)

// ───────────── duyetDS trong danh sách dự án ─────────────

// addDuyetDS: thêm khoá cuối "duyetDS": {trangThai, lyDo} vào dự án của mình (list, sửa tại chỗ). Công ty chính, chưa có công ty chính,
// chưa migrate: không thêm gì (giao diện hiện như trước N63). Super chưa chọn công ty: mọi dự án trừ dự án của công ty chính.
func (s *Service) addDuyetDS(ctx context.Context, list []any) error {
	repo, ok := s.repo.(daReviewRepo)
	if !ok || len(list) == 0 {
		return nil
	}
	main, err := repo.MainCompanyID(ctx)
	if err != nil || main == "" {
		return err
	}
	mien := map[string]bool{}
	if ct := tenant.TenantID(ctx); jsval.Truthy(ct) {
		if strings.EqualFold(main, jsval.ToString(ct)) {
			return nil
		}
	} else {
		codes, err := repo.CompanyProjectCodes(ctx, main)
		if err != nil {
			return err
		}
		for _, c := range codes {
			mien[c] = true
		}
	}
	rows, err := repo.DaReviews(ctx, "", 0)
	if err != nil {
		if dzRvThieuBang(err) {
			return nil
		}
		return err
	}
	byMa := make(map[string]*omap.Map, len(rows))
	for _, r := range rows {
		byMa[jsval.S(r.Val("khoa"))] = r
	}
	for _, x := range list {
		p := jsval.AsMap(x)
		if p == nil || mien[jsval.S(p.Val("maDA"))] {
			continue
		}
		st, lyDo := "", ""
		if r := byMa[jsval.S(p.Val("maDA"))]; r != nil {
			st, lyDo = nccRvTrangThai[jsval.S(r.Val("trang_thai"))], jsval.S(r.Val("ly_do"))
		}
		p.Set("duyetDS", omap.Of("trangThai", st, "lyDo", lyDo))
	}
	return nil
}

// xoaDaReview: bỏ dòng duyệt của dự án vừa xoá (DeleteProject, chung transaction). Chưa có bảng -> bỏ qua.
func (s *Service) xoaDaReview(ctx context.Context, maDA any) error {
	repo, ok := s.repo.(daReviewRepo)
	if !ok {
		return nil
	}
	if err := repo.RemoveDaReviews(ctx, database.Eq("khoa", maDA)); err != nil && !dzRvThieuBang(err) {
		return err
	}
	return nil
}

// ───────────── API ─────────────

// daRvOpen: kiểm chung của gửi / rút / duyệt: có công ty, công ty đó không phải công ty chính, có mã dự án.
func (s *Service) daRvOpen(ctx context.Context, maDA any) (daReviewRepo, any, string, error) {
	repo, ok := s.repo.(daReviewRepo)
	if !ok {
		return nil, nil, "", apperr.New("Chưa nối database")
	}
	ct := tenant.TenantID(ctx)
	if !jsval.Truthy(ct) {
		return nil, nil, "", apperr.BadRequest("Chọn công ty của dự án")
	}
	ma := jsval.Trim(jsval.S(maDA))
	if ma == "" {
		return nil, nil, "", apperr.BadRequest("Thiếu mã dự án")
	}
	main, err := repo.MainCompanyID(ctx)
	if err != nil {
		return nil, nil, "", err
	}
	if main == "" {
		return nil, nil, "", apperr.New("Chưa có công ty chính (kho Dezon)")
	}
	if strings.EqualFold(main, jsval.ToString(ct)) {
		return nil, nil, "", apperr.BadRequest("Dự án của công ty chính không cần duyệt")
	}
	return repo, ct, ma, nil
}

const msgKhongCoDA = "Không tìm thấy dự án"

// daCuaMinh: người gọi thấy dự án ma trong công ty của phiên (mức mặc định "Ẩn" theo thương hiệu: chỉ dự án được thấy); không -> 404.
func (s *Service) daCuaMinh(ctx context.Context, a *actor.Actor, ma string) error {
	rows, err := s.repo.FindProject(ctx, ma)
	if err != nil {
		return err
	}
	if len(rows) == 0 || rows[0] == nil {
		return apperr.NotFound(msgKhongCoDA)
	}
	if mo, limited, err := s.duAnThay(ctx, a); err != nil {
		return err
	} else if limited && !mo[ma] {
		return apperr.NotFound(msgKhongCoDA)
	}
	return nil
}

func daTen(p *omap.Map, ma string) string {
	if t := strings.TrimSpace(jsval.S(p.Val("ten_du_an"))); t != "" {
		return t
	}
	return ma
}

func (s *Service) daAudit(ctx context.Context, a *actor.Actor, action, detail string, ct any) {
	// users (UserReader) cũng là Auditor trong MODULE WIRING; kho giả của test không có thì không ghi nhật ký
	if au, ok := s.users.(contracts.Auditor); ok {
		au.Audit(ctx, a, action, detail, ct)
	}
}

// RequestListProject: công ty gửi duyệt dự án maDA lên Danh sách dự án (chưa gửi / bị từ chối -> chờ duyệt), báo mọi super.
func (s *Service) RequestListProject(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	repo, ct, ma, err := s.daRvOpen(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if err := s.daCuaMinh(ctx, a, ma); err != nil {
		return nil, err
	}
	nguoi := ""
	if a != nil {
		nguoi = a.U
	}
	var ten string
	err = s.tx(ctx, func(ctx context.Context) error {
		// khoá dòng dự án: không chen với xoá dự án (không để lại dòng mồ côi) và với lần gửi khác của cùng dự án
		p, err := repo.LockProject(ctx, ma)
		if err != nil {
			return err
		}
		if p == nil {
			return apperr.NotFound(msgKhongCoDA)
		}
		ten = daTen(p, ma)
		rows, err := repo.DaReviews(ctx, database.Eq("khoa", ma), 1)
		if err != nil {
			return daRvErr(err)
		}
		now := s.now()
		if len(rows) == 0 {
			return daRvErr(repo.InsertDaReview(ctx, omap.Of("loai", "da", "khoa", ma, "ten", ten, "trang_thai", "pending", "nguoi_gui", nguoi,
				"created_at", now, "updated_at", now)))
		}
		switch jsval.S(rows[0].Val("trang_thai")) {
		case "pending":
			return apperr.E(409, "Dự án đang chờ duyệt")
		case "approved":
			return apperr.E(409, "Dự án đã được duyệt")
		}
		// created_at = lúc gửi lần này (updated_at đổi cả khi duyệt)
		got, err := repo.UpdateDaReviews(ctx, database.Eq("id", rows[0].Val("id"))+"&trang_thai=eq.rejected",
			omap.Of("ten", ten, "trang_thai", "pending", "ly_do", nil, "nguoi_gui", nguoi, "nguoi_duyet", nil, "ngay_duyet", nil,
				"created_at", now, "updated_at", now))
		if err != nil {
			return daRvErr(err)
		}
		if len(got) == 0 {
			return apperr.E(409, "Dự án đang chờ duyệt")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.daBaoSuper(ctx, repo, a, ct, ma, ten)
	s.daAudit(ctx, a, "da_gui_duyet", "Gửi duyệt dự án "+ten+" ("+ma+") lên Danh sách dự án", ct)
	return omap.Of("trangThai", "cho"), nil
}

// daBaoSuper: báo mọi super (trừ chính người gửi) có dự án chờ duyệt; lỗi chỉ bỏ qua.
func (s *Service) daBaoSuper(ctx context.Context, repo daReviewRepo, a *actor.Actor, ct any, ma, ten string) {
	if s.notifier == nil {
		return
	}
	ids, err := repo.ActiveSuperIDs(ctx)
	if err != nil {
		return
	}
	who := "Người dùng"
	if a != nil {
		who = s.tenNguoi(ctx, a)
	}
	if cty, _ := repo.CompanyName(ctx, ct); cty != "" {
		who += " (" + cty + ")"
	}
	for _, id := range ids {
		if a == nil || jsval.ToString(id) != jsval.ToString(a.UID) {
			s.notifier.Notify(ctx, id, kindDaChoDuyet, "Dự án chờ duyệt", who+" đã gửi duyệt dự án "+ten+
				" lên Danh sách dự án, vào Cài đặt > QS PRO > Yêu cầu để duyệt.", ma)
		}
	}
}

// CancelListProject: công ty rút yêu cầu / bỏ kết quả từ chối / gỡ dự án của mình khỏi Danh sách dự án (dự án vẫn còn nguyên ở Bảng
// điều khiển). Chưa gửi -> không làm gì.
// dangLa = trạng thái người bấm đang thấy ("" = không kiểm): đã đổi thì 409, để "rút yêu cầu" không gỡ nhầm dự án vừa được duyệt.
func (s *Service) CancelListProject(ctx context.Context, a *actor.Actor, maDA any, dangLa string) (*omap.Map, error) {
	repo, ct, ma, err := s.daRvOpen(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if err := s.daCuaMinh(ctx, a, ma); err != nil {
		return nil, err
	}
	rows, err := repo.DaReviews(ctx, database.Eq("khoa", ma), 1)
	if err != nil {
		return nil, daRvErr(err)
	}
	if len(rows) > 0 {
		st := jsval.S(rows[0].Val("trang_thai"))
		if dangLa != "" && dangLa != nccRvTrangThai[st] {
			return nil, apperr.E(409, "Trạng thái duyệt của dự án vừa thay đổi, xem lại trước khi thao tác")
		}
		if err := repo.RemoveDaReviews(ctx, database.Eq("khoa", ma)+"&"+database.Eq("trang_thai", st)); err != nil {
			return nil, daRvErr(err)
		}
		s.daAudit(ctx, a, "da_rut_duyet", "Rút dự án "+ma+" khỏi Danh sách dự án (đang "+jsval.S(rows[0].Val("trang_thai"))+")", ct)
	}
	return omap.Of("trangThai", ""), nil
}

// ListProjectReviews: dự án đã gửi duyệt của công ty của phiên (super xem công ty khác bằng x-view-company), chờ duyệt trước. Tên, khu vực
// đọc từ dự án đang có; dòng không còn dự án thì bỏ. duyet = người gọi duyệt được (super).
func (s *Service) ListProjectReviews(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	items := []any{}
	res := func() *omap.Map { return omap.Of("items", items, "duyet", a.IsSuper()) }
	repo, ok := s.repo.(daReviewRepo)
	if !ok || !jsval.Truthy(tenant.TenantID(ctx)) {
		return res(), nil
	}
	// đọc riêng dòng chờ duyệt: dòng vừa xử lý luôn mới hơn, chung một giới hạn thì đẩy dòng chờ cũ ra ngoài
	rows, err := repo.DaReviews(ctx, "trang_thai=eq.pending", daRvListMax)
	if err != nil {
		return nil, daRvErr(err)
	}
	xong, err := repo.DaReviews(ctx, "trang_thai=neq.pending", daRvListMax)
	if err != nil {
		return nil, daRvErr(err)
	}
	rows = append(rows, xong...)
	if len(rows) == 0 {
		return res(), nil
	}
	ps, err := s.repo.ListProjects(ctx)
	if err != nil {
		return nil, err
	}
	mo, limited, err := s.duAnThayTu(ctx, a, func(context.Context) ([]*omap.Map, error) { return ps, nil })
	if err != nil {
		return nil, err
	}
	byMa := make(map[string]*omap.Map, len(ps))
	for _, p := range ps {
		byMa[jsval.S(p.Val("ma_da"))] = p
	}
	rows = slices.DeleteFunc(rows, func(r *omap.Map) bool {
		ma := jsval.S(r.Val("khoa"))
		return byMa[ma] == nil || (limited && !mo[ma])
	})
	codes := make([]string, len(rows))
	for i, r := range rows {
		codes[i] = jsval.S(r.Val("khoa"))
	}
	dem, err := repo.LineCounts(ctx, codes)
	if err != nil {
		return nil, err
	}
	for _, cho := range []bool{true, false} {
		for i, r := range rows {
			st := jsval.S(r.Val("trang_thai"))
			if (st == "pending") != cho {
				continue
			}
			p := byMa[codes[i]]
			items = append(items, omap.Of("maDA", codes[i], "ten", daTen(p, codes[i]), "khuVuc", khuVucOf(p.Val("dia_chi")),
				"nSP", float64(dem[codes[i]]), "trangThai", nccRvTrangThai[st], "lyDo", jsval.S(r.Val("ly_do")),
				"nguoiGui", jsval.S(r.Val("nguoi_gui")), "ngayGui", jsval.S(r.Val("created_at")),
				"nguoiDuyet", jsval.S(r.Val("nguoi_duyet")), "ngayDuyet", jsval.S(r.Val("ngay_duyet"))))
		}
	}
	return res(), nil
}

// ResolveProjectReview: super duyệt (chỉ từ chờ duyệt) / từ chối hoặc gỡ dự án đã duyệt (note bắt buộc) của công ty của phiên.
func (s *Service) ResolveProjectReview(ctx context.Context, a *actor.Actor, maDA, approveV, noteV any) (*omap.Map, error) {
	if !a.IsSuper() {
		return nil, apperr.Forbidden("Chỉ Dezon Pro được duyệt dự án lên Danh sách dự án")
	}
	repo, ct, ma, err := s.daRvOpen(ctx, maDA)
	if err != nil {
		return nil, err
	}
	approve, note := jsval.Truthy(approveV), strings.TrimSpace(jsval.S(noteV))
	if !approve && note == "" {
		return nil, apperr.BadRequest("Nhập lý do từ chối")
	}
	if utf8.RuneCountInString(note) > nccRvLyDoMax {
		return nil, apperr.BadRequest("Lý do tối đa 500 ký tự")
	}
	nguoi := s.tenNguoi(ctx, a)
	var r *omap.Map
	var ten, cu string
	err = s.tx(ctx, func(ctx context.Context) error {
		p, err := repo.LockProject(ctx, ma)
		if err != nil {
			return err
		}
		if p == nil {
			return apperr.NotFound(msgKhongCoDA)
		}
		ten = daTen(p, ma)
		rows, err := repo.DaReviews(ctx, database.Eq("khoa", ma), 1)
		if err != nil {
			return daRvErr(err)
		}
		if len(rows) == 0 {
			return apperr.NotFound("Không tìm thấy yêu cầu duyệt dự án")
		}
		r = rows[0]
		cu = jsval.S(r.Val("trang_thai"))
		if cu == "rejected" || (approve && cu != "pending") {
			return apperr.E(409, "Yêu cầu đã được xử lý")
		}
		patch := omap.Of("trang_thai", "approved", "ly_do", nil, "ten", ten, "nguoi_duyet", nguoi, "ngay_duyet", s.now(), "updated_at", s.now())
		if !approve {
			patch.Set("trang_thai", "rejected").Set("ly_do", note)
		}
		claim, err := repo.UpdateDaReviews(ctx, database.Eq("id", r.Val("id"))+"&"+database.Eq("trang_thai", cu), patch)
		if err != nil {
			return daRvErr(err)
		}
		if len(claim) == 0 {
			return apperr.E(409, "Yêu cầu đã được xử lý")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	reqcache.Forget(ctx, peerCacheKey)
	kind, tieuDe, body, hanh := kindDaDuyet, "Dự án đã được duyệt", "Dự án "+ten+" đã được Dezon Pro duyệt, hiện ở Danh sách dự án", "Duyệt dự án "
	st := "daDuyet"
	switch {
	case !approve && cu == "approved":
		kind, tieuDe, body, hanh = kindDaTuChoi, "Dự án bị gỡ khỏi Danh sách dự án", "Dự án "+ten+" bị gỡ khỏi Danh sách dự án: "+note, "Gỡ dự án "
		st = "tuChoi"
	case !approve:
		kind, tieuDe, body, hanh = kindDaTuChoi, "Dự án bị từ chối", "Dự án "+ten+" không được duyệt: "+note, "Từ chối dự án "
		st = "tuChoi"
	}
	if s.notifier != nil {
		if uid, err := repo.RequesterID(ctx, ct, jsval.S(r.Val("nguoi_gui"))); err == nil && jsval.Truthy(uid) {
			s.notifier.Notify(ctx, uid, kind, tieuDe, body, ma)
		}
	}
	if note != "" {
		note = ": " + note
	}
	s.daAudit(ctx, a, kind+"_dezon", hanh+ten+" ("+ma+")"+note, ct)
	return omap.Of("maDA", ma, "ten", ten, "trangThai", st), nil
}
