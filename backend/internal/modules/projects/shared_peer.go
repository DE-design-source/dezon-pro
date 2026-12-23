package projects

// Dự án chung (N63): dự án của công ty KHÁC (không phải công ty chính) đã được Dezon Pro duyệt lên Danh sách dự án (duyet_dezon loai 'da',
// 'approved'; project_reviews.go). Mọi công ty CHỈ XEM, đọc thẳng dự án gốc dưới ngữ cảnh công ty sở hữu qua SharedProject, cùng đường
// với dự án Dezon được chia sẻ (shared_project.go), với cấu hình hẹp nhất (peerView.share, contracts.DezonShare.Peer):
//   - chỉ có tên, khu vực, ảnh, sản phẩm, nhà cung cấp (peerKeep). KHÔNG có khách hàng, SĐT, địa chỉ đầy đủ, ghi
//     chú, ngân sách, giá, tài liệu, Phần thô, mua hàng, cấu hình báo giá. Mọi phần là danh sách ĐƯỢC PHÉP, khoá mới thêm sau này mặc
//     định bị bỏ.
//   - thứ tự khi trùng mã: dự án của mình > dự án Dezon được chia sẻ > dự án chung.
//   - công ty chính cũng thấy; công ty bị đặt chế độ chia sẻ dự án "none" không thấy dự án chung nào (chưa cấu hình thì vẫn thấy); canSeeShared áp như dự án Dezon.
//   - dòng duyệt mồ côi (dự án đã xoá, đổi công ty) không mở được gì: PeerProjects chỉ nhận dự án còn thật, đúng công ty của dòng duyệt.
// Chưa có bảng duyet_dezon (chưa migrate 0100) / chưa có công ty chính: không có dự án chung, như trước N63.

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// peerKeep: khoá dự án (projMap) được trả cho công ty khác; khoá còn lại về "" / 0. diaChi chỉ còn khu vực (khuVucOf).
var peerKeep = map[string]bool{"ten": true, "diaChi": true}

// peerCols: cột du_an đọc cho dự án chung: chỉ cột của peerKeep, cột không được phép không ra khỏi database.
var peerCols = func() string {
	cols := []string{"ma_da", "cong_ty_id", "ngay_tao", "cap_nhat"}
	for _, p := range projMap {
		if peerKeep[p[0]] {
			cols = append(cols, p[1])
		}
	}
	return strings.Join(cols, ",")
}()

// peerDataKeys: khoá dữ liệu rời được trả của dự án chung (giá trị cắt tiếp ở peerVal).
var peerDataKeys = map[string]bool{"anhDuAn": true, "nccDezon": true, "spDezon": true, "nccThem": true}

const (
	peerCacheKey = "projects.peers:"
	peerInChunk  = 500
	khuVucMax    = 40
)

// peerRepo: đọc dự án chung (cài trên pgRepo; kho giả không cài -> không có dự án chung).
type peerRepo interface {
	MainCompanyID(ctx context.Context) (string, error)
	// ApprovedProjectRefs: {cong_ty_id, khoa} mọi dòng duyệt dự án đã duyệt của mọi công ty.
	ApprovedProjectRefs(ctx context.Context) ([]*omap.Map, error)
	// PeerProjects: dòng du_an (cột peerCols) còn thật của các mã codes, mới nhất trước.
	PeerProjects(ctx context.Context, codes []string) ([]*omap.Map, error)
}

func (r *pgRepo) ApprovedProjectRefs(ctx context.Context) ([]*omap.Map, error) {
	// NoScope: dự án đã duyệt hiện cho MỌI công ty nên phải đọc dòng duyệt của công ty khác; điều kiện tường minh: chỉ loại dự án,
	// chỉ trạng thái đã duyệt, chỉ 2 cột mã công ty + mã dự án
	return r.db.Select(ctx, tblDuyetDz, database.SelectOpt{Select: "cong_ty_id,khoa", Filter: "loai=eq.da&trang_thai=eq.approved",
		Order: "id.asc", NoScope: true})
}

func (r *pgRepo) PeerProjects(ctx context.Context, codes []string) ([]*omap.Map, error) {
	// NoScope: dự án của công ty khác; điều kiện tường minh: chỉ các mã đã duyệt (người gọi đối chiếu công ty sở hữu), chỉ cột peerCols
	return r.db.Select(ctx, "du_an", database.SelectOpt{Select: peerCols, Filter: "ma_da=in.(" + quotedIn(codes) + ")",
		Order: "ngay_tao.desc", NoScope: true})
}

// quotedIn: danh sách giá trị chữ cho bộ lọc in.(...).
func quotedIn(codes []string) string {
	parts := make([]string, len(codes))
	for i, v := range codes {
		v = strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `"`, `\"`)
		parts[i] = jsval.EncodeURIComponent(`"` + v + `"`)
	}
	return strings.Join(parts, ",")
}

// peerView: dự án chung công ty của phiên được xem.
type peerView struct {
	view  *contracts.DezonShare // cấu hình Dezon của người xem (mức thương hiệu); nil = công ty chính
	codes []string              // mã theo thứ tự hiện (mới nhất trước)
	rows  map[string]*omap.Map  // mã -> dòng du_an (peerCols)
}

// owner: công ty sở hữu dự án ma ("" = không phải dự án chung).
func (v *peerView) owner(ma string) string {
	if v == nil || v.rows[ma] == nil {
		return ""
	}
	return jsval.S(v.rows[ma].Val("cong_ty_id"))
}

// share: cấu hình hẹp nhất để đọc các dự án codes của công ty owner; mức thương hiệu theo cấu hình của người xem.
func (v *peerView) share(owner string, codes ...string) *contracts.DezonShare {
	sh := &contracts.DezonShare{MainID: owner, Projects: "selected", ProjectCodes: codes, Peer: true,
		Parts: map[string]bool{"gia": false, "von": false, "khach": false, "boc": true, "anh": true, "taiLieu": false}}
	if w := v.view; w != nil {
		sh.BrandDefault, sh.BrandLevels, sh.BrandNoi, sh.SpNoi = w.BrandDefault, w.BrandLevels, w.BrandNoi, w.SpNoi
		sh.OwnNcc, sh.OwnNccBrands, sh.OwnBrands = w.OwnNcc, w.OwnNccBrands, w.OwnBrands
	}
	return sh
}

// peersOf: dự án chung công ty của phiên được xem, đọc 1 lần mỗi request (2 lệnh, không tăng theo số dự án); nil = không xem được
// (chưa chọn công ty, chưa có công ty chính, chế độ chia sẻ dự án "none", chưa migrate). Người gọi còn phải kiểm canSeeShared.
func (s *Service) peersOf(ctx context.Context) (*peerView, error) {
	repo, ok := s.repo.(peerRepo)
	ct := jsval.Str(tenant.TenantID(ctx))
	if !ok || ct == "" {
		return nil, nil
	}
	if v, hit := reqcache.Get(ctx, peerCacheKey+ct); hit {
		return v.(*peerView), nil
	}
	v, err := s.loadPeers(ctx, repo, ct)
	if err != nil {
		return nil, err
	}
	reqcache.Set(ctx, peerCacheKey+ct, v)
	return v, nil
}

func (s *Service) loadPeers(ctx context.Context, repo peerRepo, ct string) (*peerView, error) {
	main, err := repo.MainCompanyID(ctx)
	if err != nil || main == "" {
		return nil, err
	}
	v := &peerView{rows: map[string]*omap.Map{}}
	if !strings.EqualFold(main, ct) { // công ty chính không có cấu hình nhận chia sẻ nhưng vẫn thấy dự án chung
		if s.share == nil {
			return nil, nil
		}
		if v.view, err = s.share.ShareOf(ctx); err != nil || v.view == nil {
			return nil, err
		}
		// chỉ công ty bị đặt "Không hiện" mới không thấy; chưa ai cấu hình (Unset) thì vẫn thấy như mọi công ty
		if (v.view.Projects == "" || v.view.Projects == "none") && !v.view.Unset {
			return nil, nil
		}
	}
	refs, err := repo.ApprovedProjectRefs(ctx)
	if err != nil {
		if dzRvThieuBang(err) {
			return nil, nil
		}
		return nil, err
	}
	own, codes := map[string]string{}, []string{} // mã -> công ty của dòng duyệt
	for _, r := range refs {
		ma, co := jsval.S(r.Val("khoa")), jsval.S(r.Val("cong_ty_id"))
		// của chính mình: đã có trong danh sách của mình; của công ty chính (cờ công ty chính vừa đổi): theo cấu hình chia sẻ Dezon
		if ma == "" || co == "" || own[ma] != "" || strings.EqualFold(co, ct) || strings.EqualFold(co, main) {
			continue
		}
		own[ma] = co
		codes = append(codes, ma)
	}
	rows := []*omap.Map{}
	for nhom := range slices.Chunk(codes, peerInChunk) {
		rs, err := repo.PeerProjects(ctx, nhom)
		if err != nil {
			return nil, err
		}
		rows = append(rows, rs...)
	}
	for _, r := range rows {
		ma := jsval.S(r.Val("ma_da"))
		if v.rows[ma] != nil || own[ma] == "" || !strings.EqualFold(own[ma], jsval.S(r.Val("cong_ty_id"))) {
			continue
		}
		v.rows[ma] = r
		v.codes = append(v.codes, ma)
	}
	return v, nil
}

// peerProjects: dự án chung cho danh sách (người gọi đã kiểm canSeeShared), bỏ mã có trong mine.
func (v *peerView) projects(mine map[string]bool) []any {
	out := []any{}
	if v == nil {
		return out
	}
	for _, ma := range v.codes {
		if !mine[ma] {
			out = append(out, peerObj(v.rows[ma], v.share(v.owner(ma), ma)))
		}
	}
	return out
}

// peerObj: dự án chung cho client: đủ khoá như dự án thường (projToObj), khoá ngoài peerKeep rỗng, rồi các khoá của dự án chia sẻ và
// "duAnChung": true ở cuối.
func peerObj(r *omap.Map, sh *contracts.DezonShare) *omap.Map {
	o := shareObj(r, sh)
	for _, p := range projMap {
		switch {
		case p[0] == "diaChi":
			o.Set("diaChi", khuVucOf(r.Val("dia_chi")))
		case peerKeep[p[0]]:
		case p[0] == "vat" || p[0] == "tienDo":
			o.Set(p[0], 0.0)
		default:
			o.Set(p[0], "")
		}
	}
	return o.Set("duAnChung", true)
}

// khuVucSo: đoạn có chữ số mà vẫn là khu vực: tên đơn vị hành chính đánh số ("Quận 9", "P. 12").
var khuVucSo = regexp.MustCompile(`(?i)^(quận|q\.?|phường|p\.?|tổ|khu vực)\s*\d{1,2}$`)

// khuVucOf: khu vực của dự án = đoạn sau dấu phẩy cuối của địa chỉ (như bộ lọc Khu vực của giao diện). Không trả địa chỉ thật: đoạn
// cuối có chữ số ("Số 12 ngõ 5", số điện thoại) mà không phải quận / phường đánh số, hoặc dài bất thường (khuVucMax) -> "".
func khuVucOf(diaChi any) string {
	segs := []string{}
	for _, x := range strings.Split(jsval.S(diaChi), ",") {
		if x = strings.TrimSpace(x); x != "" {
			segs = append(segs, x)
		}
	}
	if len(segs) == 0 {
		return ""
	}
	last := segs[len(segs)-1]
	if utf8.RuneCountInString(last) > khuVucMax || (strings.ContainsAny(last, "0123456789") && !khuVucSo.MatchString(last)) {
		return ""
	}
	return last
}

// peerVal: giá trị khoá dữ liệu rời k (peerDataKeys) của dự án chung, dựng lại từ các khoá con được phép (người dùng công ty sở hữu ghi
// được cả tài liệu nên không tin cấu trúc đang lưu): không giá, liên hệ, ghi chú; link chỉ tới *.dezon.vn.
func peerVal(k string, v any) any {
	out := []any{}
	for _, x := range jsval.AsArray(v) {
		m := jsval.AsMap(x)
		if k == "anhDuAn" {
			if u, ok := x.(string); ok && u != "" {
				out = append(out, u)
			} else if u := jsval.S(m.Val("url")); m != nil && u != "" {
				out = append(out, peerPick(omap.Of("url", u), m, "phong"))
			}
			continue
		}
		ten := jsval.S(m.Val("ten"))
		if m == nil || ten == "" {
			continue
		}
		o := omap.Of("ten", ten)
		if k == "nccDezon" || k == "spDezon" {
			if l := dzSiteLink(jsval.S(m.Val("link"))); l != "" {
				o.Set("link", l)
			}
		}
		if k == "spDezon" {
			peerPick(o, m, "anh", "thuongHieu", "nhom")
		}
		out = append(out, o)
	}
	return out
}

// peerPick: chép các khoá chữ keys khác rỗng của m sang o.
func peerPick(o, m *omap.Map, keys ...string) *omap.Map {
	for _, k := range keys {
		if s, ok := m.Val(k).(string); ok && s != "" {
			o.Set(k, s)
		}
	}
	return o
}
