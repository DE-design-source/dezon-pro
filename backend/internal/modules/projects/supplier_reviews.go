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
	"qspro-backend/internal/shared/tenant"
)

// Duyệt nhà cung cấp của công ty con lên kho Dezon (chỉ bản Go, migration 0100, bảng duyet_dezon = dezon_reviews, loai 'ncc').
// Công ty KHÔNG phải công ty chính lưu nccInfo / nccLogo ('__cty'): thẻ tạo tay (taoTay) mới hoặc đổi nội dung, hay mục đã có dòng
// duyệt mà đổi nội dung -> dòng 'pending' (báo mọi super). Mục bị xoá -> xoá dòng pending / rejected (approved giữ lịch sử).
// Chỉ super (Dezon Pro) duyệt: chép nccInfo[ten] + nccLogo[ten] sang cài đặt của công ty chính (kho Dezon, công ty khác thấy theo
// Chia sẻ Dezon), ghi ma_dezon = tên ở công ty chính để lần duyệt sau cập nhật đúng mục đó. Công ty chính không cần duyệt.

const (
	tblDuyetDz      = "duyet_dezon"
	kindNccChoDuyet = "ncc_cho_duyet"
	kindNccDuyet    = "ncc_duyet"
	kindNccTuChoi   = "ncc_tu_choi"
	nccRvLyDoMax    = 500
	nccRvListMax    = 500
)

// nccReviewRepo: đọc / ghi cho phần duyệt (cài trên pgRepo; kho giả của test cũ không cài -> không có bước duyệt).
type nccReviewRepo interface {
	// MainCompanyID: id công ty chính (la_cong_ty_chinh); "" = chưa có.
	MainCompanyID(ctx context.Context) (string, error)
	// CompanyName: tên công ty id ("" = không thấy).
	CompanyName(ctx context.Context, id any) (string, error)
	// NccReviews: dòng duyet_dezon loai 'ncc' của công ty hiện hành (tầng dữ liệu lọc), thêm điều kiện filter (có thể rỗng).
	NccReviews(ctx context.Context, filter string, limit int) ([]*omap.Map, error)
	InsertNccReview(ctx context.Context, row *omap.Map) error
	// UpdateNccReviews: sửa dòng loai 'ncc' của công ty hiện hành khớp filter, trả các dòng đã sửa.
	UpdateNccReviews(ctx context.Context, filter string, patch *omap.Map) ([]*omap.Map, error)
	RemoveNccReviews(ctx context.Context, filter string) error
	// LockMainSettings: dòng cai_dat_cong_ty (khoa, gia_tri) các khoá keys của công ty chính, khoá dòng tới hết transaction.
	LockMainSettings(ctx context.Context, mainID any, keys []string) ([]*omap.Map, error)
	// SaveMainSetting: ghi 1 khoá cài đặt của công ty chính (sửa khi exists, không thì thêm).
	SaveMainSetting(ctx context.Context, mainID any, khoa string, giaTri any, nguoiSua, now string, exists bool) error
	// ActiveSuperIDs: id các tài khoản super đang hoạt động (mọi công ty).
	ActiveSuperIDs(ctx context.Context) ([]any, error)
	// UserIDByName: id tài khoản username thuộc công ty congTy (nil = không thấy).
	UserIDByName(ctx context.Context, congTy any, username string) (any, error)
}

func (r *pgRepo) MainCompanyID(ctx context.Context) (string, error) {
	// NoScope: bảng công ty không thuộc công ty; công ty chính là dòng la_cong_ty_chinh (tối đa 1)
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(rows) == 0 {
		return "", err
	}
	return jsval.ToString(rows[0].Val("id")), nil
}

func (r *pgRepo) CompanyName(ctx context.Context, id any) (string, error) {
	// NoScope: bảng công ty không thuộc công ty; điều kiện id tường minh
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ten", Filter: database.Eq("id", id), Limit: 1, NoScope: true})
	if err != nil || len(rows) == 0 {
		return "", err
	}
	return jsval.S(rows[0].Val("ten")), nil
}

func nccRvLoc(filter string) string {
	if filter == "" {
		return "loai=eq.ncc"
	}
	return "loai=eq.ncc&" + filter
}

func (r *pgRepo) NccReviews(ctx context.Context, filter string, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblDuyetDz, database.SelectOpt{Filter: nccRvLoc(filter), Order: "updated_at.desc", Limit: limit})
}

func (r *pgRepo) InsertNccReview(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblDuyetDz, row)
	return err
}

func (r *pgRepo) UpdateNccReviews(ctx context.Context, filter string, patch *omap.Map) ([]*omap.Map, error) {
	return r.db.Update(ctx, tblDuyetDz, nccRvLoc(filter), patch)
}

func (r *pgRepo) RemoveNccReviews(ctx context.Context, filter string) error {
	_, err := r.db.Remove(ctx, tblDuyetDz, nccRvLoc(filter))
	return err
}

func (r *pgRepo) LockMainSettings(ctx context.Context, mainID any, keys []string) ([]*omap.Map, error) {
	// NoScope: ghi vào cài đặt của công ty chính (khác công ty đang xem) khi super duyệt; lọc tường minh theo cong_ty_id
	loc := database.Eq("cong_ty_id", mainID) + "&khoa=in.(" + strings.Join(keys, ",") + ")"
	return r.db.Select(ctx, "cai_dat_cong_ty", database.SelectOpt{Select: "khoa,gia_tri", Filter: loc, Limit: len(keys), NoScope: true, Lock: true})
}

func (r *pgRepo) SaveMainSetting(ctx context.Context, mainID any, khoa string, giaTri any, nguoiSua, now string, exists bool) error {
	row := omap.Of("khoa", khoa, "gia_tri", giaTri, "cap_nhat", now, "nguoi_sua", nguoiSua)
	// NoScope: cài đặt của công ty chính (kho Dezon); điều kiện / giá trị cong_ty_id tường minh
	if exists {
		_, err := r.db.Update(ctx, "cai_dat_cong_ty", database.Eq("cong_ty_id", mainID)+"&"+database.Eq("khoa", khoa), row, database.Opt{NoScope: true})
		return err
	}
	_, err := r.db.InsertOne(ctx, "cai_dat_cong_ty", row.Set("cong_ty_id", mainID), database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) ActiveSuperIDs(ctx context.Context) ([]any, error) {
	// NoScope: super duyệt cho mọi công ty nhưng thuộc công ty riêng (như materials/notify_duyet.go)
	rows, err := r.db.Select(ctx, "users", database.SelectOpt{Select: "id,active", Filter: "role=eq.super", NoScope: true})
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, u := range rows {
		if !jsval.StrictEquals(u.Val("active"), false) {
			out = append(out, u.Val("id"))
		}
	}
	return out, nil
}

func (r *pgRepo) UserIDByName(ctx context.Context, congTy any, username string) (any, error) {
	// NoScope: super đang xem công ty con; điều kiện công ty tường minh
	rows, err := r.db.Select(ctx, "users", database.SelectOpt{Select: "id",
		Filter: database.Eq("username", username) + "&" + database.Eq("cong_ty_id", congTy), Limit: 1, NoScope: true})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0].Val("id"), nil
}

// dzRvErr: chưa chạy migration 0100 -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func dzRvErr(err error) error {
	if dzRvThieuBang(err) {
		return apperr.New("Chưa có bảng duyệt kho Dezon (migration 0100_dezon_reviews). " + apperr.HDMig)
	}
	return err
}

// dzRvThieuBang: lỗi do chưa có bảng duyet_dezon (chưa chạy migration 0100).
func dzRvThieuBang(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	return (strings.Contains(m, "dezon_reviews") || strings.Contains(m, tblDuyetDz)) &&
		(strings.Contains(m, "does not exist") || strings.Contains(m, "không có bảng") || strings.Contains(m, "Không có bảng"))
}

// ───────────── so bản cũ / mới (hàm thuần) ─────────────

// nccByTen: mục của m theo tên chuẩn (nccTen) -> (tên gốc, giá trị); m nil -> rỗng.
func nccByTen(m *omap.Map) map[string][2]any {
	out := map[string][2]any{}
	if m == nil {
		return out
	}
	for _, b := range m.Keys() {
		if n := nccTen(b); n != "" {
			if _, co := out[n]; !co {
				out[n] = [2]any{b, m.Val(b)}
			}
		}
	}
	return out
}

// nccJSON: JSON không kể thứ tự khoá (jsonb của PostgreSQL tự sắp khoá, client gửi theo thứ tự của mình).
func nccJSON(v any) string {
	s, err := omap.MarshalString(nccSapKhoa(v))
	if err != nil {
		return ""
	}
	return s
}

func nccSapKhoa(v any) any {
	if m := jsval.AsMap(v); m != nil {
		ks := slices.Clone(m.Keys())
		slices.Sort(ks)
		out := omap.NewSized(len(ks))
		for _, k := range ks {
			out.Set(k, nccSapKhoa(m.Val(k)))
		}
		return out
	}
	if a, ok := v.([]any); ok {
		out := make([]any, len(a))
		for i, x := range a {
			out[i] = nccSapKhoa(x)
		}
		return out
	}
	return v
}

func nccTaoTay(v any) bool {
	m := jsval.AsMap(v)
	return m != nil && jsval.Truthy(m.Val("taoTay"))
}

// nccDoi: so giá trị cũ / mới của khoá k ("nccInfo" | "nccLogo"). info = nccInfo đang có hiệu lực (k = nccInfo: bản mới).
// tracked = tên chuẩn đã có dòng duyệt. Trả doi: tên chuẩn -> tên hiển thị cần về chờ duyệt (thẻ tạo tay hoặc đã có dòng duyệt,
// nội dung đổi / mới), xoa: tên chuẩn bị xoá khỏi nccInfo (sắp xếp).
func nccDoi(k string, cu, moi, info *omap.Map, tracked map[string]bool) (map[string]string, []string) {
	ccu, cmoi, cinfo := nccByTen(cu), nccByTen(moi), nccByTen(info)
	doi := map[string]string{}
	ten := func(n string, b any) string {
		if x, ok := cinfo[n]; ok {
			return jsval.S(x[0])
		}
		return jsval.S(b)
	}
	dung := func(n string) bool { return tracked[n] || nccTaoTay(cinfo[n][1]) }
	for n, x := range cmoi {
		if c, ok := ccu[n]; ok && nccJSON(c[1]) == nccJSON(x[1]) {
			continue
		}
		if dung(n) {
			doi[n] = ten(n, x[0])
		}
	}
	var xoa []string
	for n, c := range ccu {
		if _, ok := cmoi[n]; ok {
			continue
		}
		if k == "nccInfo" {
			xoa = append(xoa, n)
		} else if dung(n) { // gỡ logo của mục đang theo dõi cũng là sửa
			doi[n] = ten(n, c[0])
		}
	}
	slices.Sort(xoa)
	return doi, xoa
}

// nccGop: mục chép lên công ty chính = mục cũ ở công ty chính (nếu là object) đè bằng mục của công ty con, ghi công ty nguồn.
func nccGop(cu, con any, nguon string) any {
	mc := jsval.AsMap(con)
	if mc == nil {
		return omap.DeepClone(con)
	}
	out := omap.New()
	if m := jsval.AsMap(cu); m != nil {
		out = jsval.AsMap(omap.DeepClone(m))
	}
	for _, x := range mc.Keys() {
		out.Set(x, omap.DeepClone(mc.Val(x)))
	}
	out.Set("nguonCongTy", nguon)
	return out
}

// nccKhoaChinh: tên mục ở công ty chính cho thương hiệu n: ma_dezon còn trong bản chính > mục cùng tên chuẩn > tên của công ty con.
func nccKhoaChinh(n, maDezon, tenCon string, chinh ...*omap.Map) string {
	for _, want := range []string{nccTen(maDezon), n} {
		if want == "" {
			continue
		}
		for _, m := range chinh {
			if x, ok := nccByTen(m)[want]; ok {
				return jsval.S(x[0])
			}
		}
	}
	return tenCon
}

// ───────────── móc vào lưu '__cty' (service_data.go) ─────────────

// nccRvHook: bước duyệt của 1 lần lưu nccInfo / nccLogo ở công ty con.
type nccRvHook struct {
	s     *Service
	repo  nccReviewRepo
	a     *actor.Actor
	k     string
	ct    any
	moiCo []string // tên vừa chuyển sang chờ duyệt (để báo super sau transaction)
}

// nccReviewHook: nil = không cần duyệt (không phải nccInfo / nccLogo, kho giả không có bước duyệt, chưa có công ty, chưa có công ty
// chính, hoặc công ty hiện hành là công ty chính).
func (s *Service) nccReviewHook(ctx context.Context, a *actor.Actor, k string) (*nccRvHook, error) {
	if !slices.Contains(dzNccKeys, k) {
		return nil, nil
	}
	repo, ok := s.repo.(nccReviewRepo)
	ct := tenant.TenantID(ctx)
	if !ok || !jsval.Truthy(ct) {
		return nil, nil
	}
	main, err := repo.MainCompanyID(ctx)
	if err != nil || main == "" || main == jsval.ToString(ct) {
		return nil, err
	}
	return &nccRvHook{s: s, repo: repo, a: a, k: k, ct: ct}, nil
}

// run: trong transaction - đọc bản đang lưu, ghi (ghi = phần lưu sẵn có của SetProjData), rồi cập nhật dòng duyệt.
func (h *nccRvHook) run(ctx context.Context, giaTri any, ghi func(context.Context) error) error {
	cur, err := h.s.repo.ListCompanySettingKeys(ctx, dzNccKeys, false)
	if err != nil {
		return err
	}
	var cu, info *omap.Map
	for _, r := range cur {
		switch jsval.S(r.Val("khoa")) {
		case h.k:
			cu = jsval.AsMap(r.Val("gia_tri"))
		case "nccInfo":
			info = jsval.AsMap(r.Val("gia_tri"))
		}
	}
	if err := ghi(ctx); err != nil {
		return err
	}
	moi := jsval.AsMap(giaTri)
	if h.k == "nccInfo" {
		info = moi
	}
	rows, err := h.repo.NccReviews(ctx, "", 0)
	if err != nil {
		return dzRvErr(err)
	}
	byKhoa := map[string]*omap.Map{}
	tracked := map[string]bool{}
	for _, r := range rows {
		n := jsval.S(r.Val("khoa"))
		byKhoa[n], tracked[n] = r, true
	}
	doi, xoa := nccDoi(h.k, cu, moi, info, tracked)
	now := h.s.now()
	nguoi := ""
	if h.a != nil {
		nguoi = h.a.U
	}
	ns := make([]string, 0, len(doi))
	for n := range doi {
		ns = append(ns, n)
	}
	slices.Sort(ns)
	for _, n := range ns {
		if r := byKhoa[n]; r != nil {
			patch := omap.Of("ten", doi[n], "trang_thai", "pending", "ly_do", nil, "nguoi_gui", nguoi,
				"nguoi_duyet", nil, "ngay_duyet", nil, "updated_at", now)
			if _, err := h.repo.UpdateNccReviews(ctx, database.Eq("id", r.Val("id")), patch); err != nil {
				return dzRvErr(err)
			}
			if jsval.S(r.Val("trang_thai")) != "pending" {
				h.moiCo = append(h.moiCo, doi[n])
			}
			continue
		}
		row := omap.Of("loai", "ncc", "khoa", n, "ten", doi[n], "trang_thai", "pending", "nguoi_gui", nguoi,
			"created_at", now, "updated_at", now)
		if err := h.repo.InsertNccReview(ctx, row); err != nil {
			return dzRvErr(err)
		}
		h.moiCo = append(h.moiCo, doi[n])
	}
	for _, n := range xoa {
		if !tracked[n] {
			continue
		}
		if err := h.repo.RemoveNccReviews(ctx, database.Eq("khoa", n)+"&trang_thai=in.(pending,rejected)"); err != nil {
			return dzRvErr(err)
		}
	}
	return nil
}

// notify: báo mọi super (trừ chính người lưu) có nhà cung cấp mới chờ duyệt. Gọi sau transaction; lỗi chỉ bỏ qua.
func (h *nccRvHook) notify(ctx context.Context) {
	if len(h.moiCo) == 0 || h.s.notifier == nil {
		return
	}
	ids, err := h.repo.ActiveSuperIDs(ctx)
	if err != nil {
		return
	}
	who := "Người dùng"
	if h.a != nil {
		who = h.s.tenNguoi(ctx, h.a)
	}
	cty, _ := h.repo.CompanyName(ctx, h.ct)
	if cty != "" {
		who += " (" + cty + ")"
	}
	msg := who + " đã gửi nhà cung cấp " + strings.Join(h.moiCo, ", ") +
		" — chờ Dezon Pro duyệt, vào Cài đặt > QS PRO > Yêu cầu để duyệt."
	for _, id := range ids {
		if h.a != nil && jsval.ToString(id) == jsval.ToString(h.a.UID) {
			continue
		}
		h.s.notifier.Notify(ctx, id, kindNccChoDuyet, "Nhà cung cấp chờ duyệt", msg, nil)
	}
}

// ───────────── API ─────────────

var nccRvTrangThai = map[string]string{"pending": "cho", "rejected": "tuChoi", "approved": "daDuyet"}

func nccRvObj(r *omap.Map) *omap.Map {
	return omap.Of("ten", jsval.S(r.Val("ten")), "trangThai", nccRvTrangThai[jsval.S(r.Val("trang_thai"))],
		"lyDo", jsval.S(r.Val("ly_do")), "nguoiGui", jsval.S(r.Val("nguoi_gui")), "ngayGui", jsval.S(r.Val("updated_at")),
		"nguoiDuyet", jsval.S(r.Val("nguoi_duyet")), "ngayDuyet", jsval.S(r.Val("ngay_duyet")),
		"daLenDezon", jsval.S(r.Val("ma_dezon")) != "")
}

// ListSupplierReviews: trạng thái duyệt nhà cung cấp của công ty hiện hành (super xem công ty khác bằng x-view-company).
// duyet = người gọi duyệt được (super).
func (s *Service) ListSupplierReviews(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	items := []any{}
	repo, ok := s.repo.(nccReviewRepo)
	if ok && jsval.Truthy(tenant.TenantID(ctx)) {
		rows, err := repo.NccReviews(ctx, "", nccRvListMax)
		if err != nil {
			return nil, dzRvErr(err)
		}
		for _, r := range rows {
			items = append(items, nccRvObj(r))
		}
	}
	return omap.Of("items", items, "duyet", a.IsSuper()), nil
}

// ResolveSupplierReview: super duyệt (chép lên kho Dezon) / từ chối (note bắt buộc) nhà cung cấp ten của công ty hiện hành.
func (s *Service) ResolveSupplierReview(ctx context.Context, a *actor.Actor, tenV, approveV, noteV any) (*omap.Map, error) {
	if !a.IsSuper() {
		return nil, apperr.Forbidden("Chỉ Dezon Pro được duyệt nhà cung cấp lên kho Dezon")
	}
	repo, ok := s.repo.(nccReviewRepo)
	if !ok {
		return nil, apperr.New("Chưa nối database")
	}
	ct := tenant.TenantID(ctx)
	if !jsval.Truthy(ct) {
		return nil, apperr.BadRequest("Chọn công ty cần duyệt")
	}
	n := nccTen(jsval.S(tenV))
	if n == "" {
		return nil, apperr.BadRequest("Thiếu tên nhà cung cấp")
	}
	approve := jsval.Truthy(approveV)
	note := strings.TrimSpace(jsval.S(noteV))
	if !approve && note == "" {
		return nil, apperr.BadRequest("Nhập lý do từ chối")
	}
	if utf8.RuneCountInString(note) > nccRvLyDoMax {
		return nil, apperr.BadRequest("Lý do tối đa 500 ký tự")
	}
	main, err := repo.MainCompanyID(ctx)
	if err != nil {
		return nil, err
	}
	if main == "" {
		return nil, apperr.New("Chưa có công ty chính (kho Dezon)")
	}
	if main == jsval.ToString(ct) {
		return nil, apperr.BadRequest("Nhà cung cấp của công ty chính không cần duyệt")
	}
	nguoi := s.tenNguoi(ctx, a)
	var r *omap.Map
	var khoaChinh string
	err = s.tx(ctx, func(ctx context.Context) error {
		rows, err := repo.NccReviews(ctx, database.Eq("khoa", n), 1)
		if err != nil {
			return dzRvErr(err)
		}
		if len(rows) == 0 {
			return apperr.NotFound("Không tìm thấy yêu cầu duyệt nhà cung cấp")
		}
		r = rows[0]
		st := jsval.S(r.Val("trang_thai"))
		if st == "approved" || (!approve && st != "pending") {
			return apperr.E(409, "Yêu cầu đã được xử lý")
		}
		patch := omap.Of("trang_thai", "rejected", "ly_do", note, "nguoi_duyet", nguoi, "ngay_duyet", s.now(), "updated_at", s.now())
		if approve {
			k, err := s.nccChepLenDezon(ctx, repo, main, ct, n, jsval.S(r.Val("ma_dezon")), a.U)
			if err != nil {
				return err
			}
			khoaChinh = k
			patch = omap.Of("trang_thai", "approved", "ly_do", nil, "nguoi_duyet", nguoi, "ngay_duyet", s.now(),
				"ma_dezon", k, "updated_at", s.now())
		}
		claim, err := repo.UpdateNccReviews(ctx, database.Eq("id", r.Val("id"))+"&"+database.Eq("trang_thai", st), patch)
		if err != nil {
			return dzRvErr(err)
		}
		if len(claim) == 0 {
			return apperr.E(409, "Yêu cầu đã được xử lý")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	ten := jsval.S(r.Val("ten"))
	if s.notifier != nil {
		if uid, err := repo.UserIDByName(ctx, ct, jsval.S(r.Val("nguoi_gui"))); err == nil && jsval.Truthy(uid) {
			if approve {
				s.notifier.Notify(ctx, uid, kindNccDuyet, "Nhà cung cấp đã được duyệt",
					"Nhà cung cấp "+ten+" đã được Dezon Pro duyệt và đưa vào kho Dezon", r.Val("id"))
			} else {
				s.notifier.Notify(ctx, uid, kindNccTuChoi, "Nhà cung cấp bị từ chối",
					"Nhà cung cấp "+ten+" không được duyệt: "+note, r.Val("id"))
			}
		}
	}
	// users (UserReader) cũng là Auditor trong MODULE WIRING; kho giả của test không có thì không ghi nhật ký
	if au, ok := s.users.(contracts.Auditor); ok {
		if approve {
			au.Audit(ctx, a, "ncc_duyet_dezon", "Duyệt nhà cung cấp "+ten+" lên kho Dezon (mục "+khoaChinh+")", ct)
		} else {
			au.Audit(ctx, a, "ncc_tu_choi_dezon", "Từ chối nhà cung cấp "+ten+": "+note, ct)
		}
	}
	st := "tuChoi"
	if approve {
		st = "daDuyet"
	}
	return omap.Of("ten", ten, "trangThai", st, "daLenDezon", approve || jsval.S(r.Val("ma_dezon")) != ""), nil
}

// nccChepLenDezon: chép nccInfo / nccLogo của thương hiệu n (công ty ct) sang cài đặt công ty chính; trả tên mục ở công ty chính.
func (s *Service) nccChepLenDezon(ctx context.Context, repo nccReviewRepo, main string, ct any, n, maDezon, nguoiSua string) (string, error) {
	con, err := s.repo.ListCompanySettingKeys(ctx, dzNccKeys, false) // công ty ct: tầng dữ liệu lọc
	if err != nil {
		return "", err
	}
	conMap := map[string]*omap.Map{}
	for _, r := range con {
		conMap[jsval.S(r.Val("khoa"))] = jsval.AsMap(r.Val("gia_tri"))
	}
	info, coInfo := nccByTen(conMap["nccInfo"])[n]
	logo, coLogo := nccByTen(conMap["nccLogo"])[n]
	if !coInfo && !coLogo {
		return "", apperr.BadRequest("Nhà cung cấp không còn trong công ty, không duyệt được")
	}
	tenCon := jsval.S(info[0])
	if !coInfo {
		tenCon = jsval.S(logo[0])
	}
	cur, err := repo.LockMainSettings(ctx, main, dzNccKeys)
	if err != nil {
		return "", err
	}
	chinh := map[string]*omap.Map{}
	co := map[string]bool{}
	for _, r := range cur {
		k := jsval.S(r.Val("khoa"))
		co[k] = true
		if m := jsval.AsMap(r.Val("gia_tri")); m != nil {
			chinh[k] = jsval.AsMap(omap.DeepClone(m))
		}
	}
	khoa := nccKhoaChinh(n, maDezon, tenCon, chinh["nccInfo"], chinh["nccLogo"])
	nguon := jsval.ToString(ct)
	for _, k := range dzNccKeys {
		x := info
		if k == "nccLogo" {
			if !coLogo {
				continue
			}
			x = logo
		} else if !coInfo {
			continue
		}
		m := chinh[k]
		if m == nil {
			m = omap.New()
		}
		var v any
		if k == "nccInfo" {
			v = nccGop(m.Val(khoa), x[1], nguon)
		} else {
			v = omap.DeepClone(x[1])
		}
		for _, b := range m.Keys() { // mục cùng tên chuẩn khác cách viết: gộp về 1 mục
			if b != khoa && nccTen(b) == n {
				m.Delete(b)
			}
		}
		m.Set(khoa, v)
		if err := repo.SaveMainSetting(ctx, main, k, m, nguoiSua, s.now(), co[k]); err != nil {
			return "", err
		}
	}
	return khoa, nil
}
