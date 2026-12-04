package sales

// Vua Thầu (migration 0062): bid.vuathau.com.vn liệt kê khách của công ty Dezon đang ở tab "Mời thầu" (công tắc Mời thầu ở trang
// khách hàng = cài đặt công ty kdOptions khoá moiThau {mã khách: {by, at, stage, stageBy, stageAt}}), đọc GET /api/v1/public/bids
// (không đăng nhập). Nhà thầu đăng ký trên trang đó được ghi về qua POST /api/v1/public/bids/:id/registrations (header X-Bid-Key
// = BID_SYNC_KEY) và hiện ở thẻ Mời thầu (GET /sales/leads/:id/bid-registrations). Hợp đồng API: SPEC.md của repo DE-design-source/moi-thau.

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
	"qspro-backend/internal/shared/tenant"
)

const (
	bidCompany = "dezon" // mã công ty (companies.code) có dự án mời thầu công khai
	bidDays    = 30      // hạn đóng thầu mặc định: 30 ngày sau ngày gạt Mời thầu
)

var (
	// khoá chữ của giao diện -> cột trong code
	bidTextKeys = [][2]string{{"bidTitle", "moi_thau_tieu_de"}, {"bidProvince", "moi_thau_tinh"}, {"bidWard", "moi_thau_phuong"},
		{"bidDescription", "moi_thau_mo_ta"}, {"bidResult", "moi_thau_ket_qua"}}
	// khoá ngày yyyy-mm-dd ("" = bỏ ngày)
	bidDateKeys = [][2]string{{"bidOpenDate", "moi_thau_ngay_mo"}, {"bidDeadline", "moi_thau_han"}, {"bidStartDate", "moi_thau_khoi_cong"},
		{"bidFinishDate", "moi_thau_hoan_cong"}}
	// giai đoạn ở tab Mời thầu = BID_STAGES / BID_LABEL của giao diện (data/kinhDoanhData.js); không có / lạ = da-moi
	bidStageLabel = map[string]string{"da-moi": "Đã mời thầu", "khao-sat": "Khảo sát công trình", "nha-thau-bao-gia": "Nhà thầu báo giá",
		"thuong-luong": "Thương lượng", "chon-thau": "Chọn thầu", "khong-chon": "Không chọn"}
	bidPhone = regexp.MustCompile(`^[0-9]{9,12}$`)
)

// bidFields: khoá bid* trong body -> p (cột moi_thau_*). Mọi khoá tuỳ chọn; ngày yyyy-mm-dd, "" = bỏ ngày.
func bidFields(b, p *omap.Map) error {
	for _, k := range bidTextKeys {
		if b.Has(k[0]) {
			p.Set(k[1], str(b, k[0]))
		}
	}
	for _, k := range bidDateKeys {
		if !b.Has(k[0]) {
			continue
		}
		switch d := str(b, k[0]); {
		case d == "":
			p.Set(k[1], nil)
		case isDay(d):
			p.Set(k[1], d)
		default:
			return apperr.BadRequest("Ngày không hợp lệ: " + k[0])
		}
	}
	return nil
}

// dezonCtx: route công khai không có phiên -> ctx gắn công ty mã 'dezon', mọi lệnh sau đó tự lọc theo đúng công ty này
// (TenantTables). Chưa có công ty Dezon -> ok false.
func (s *Service) dezonCtx(ctx context.Context) (context.Context, bool, error) {
	id, err := s.repo.CompanyIDByCode(ctx, bidCompany)
	if err != nil || !jsval.Truthy(id) {
		return ctx, false, err
	}
	return tenant.With(ctx, tenant.Ctx{CongTyID: id}), true, nil
}

// bidMaps: kdOptions.moiThau (khách ở tab Mời thầu), kdOptions.geo ({mã khách: {tinh, kv, map, ...}}, "Tỉnh thành" ở Hồ sơ
// khách hàng) và kdOptions.attach ({mã khách: {img, file, so}}, hình / tệp / ảnh sổ đỏ ở Hồ sơ khách hàng); chưa có -> nil
// (Val / Has / Each của nil an toàn).
// API công khai: từ geo chỉ lấy tinh (map là vị trí khách, chỉ ghi vào Lark Sheet nội bộ); từ attach chỉ lấy img và tên tệp của
// file, KHÔNG BAO GIỜ lấy so (ảnh sổ đỏ).
func (s *Service) bidMaps(ctx context.Context) (moiThau, geo, attach *omap.Map, err error) {
	row, err := s.repo.GetSetting(ctx, "kdOptions")
	if err != nil || row == nil {
		return nil, nil, nil, err
	}
	o, _ := row.Val("gia_tri").(*omap.Map)
	moiThau, _ = o.Val("moiThau").(*omap.Map)
	geo, _ = o.Val("geo").(*omap.Map)
	attach, _ = o.Val("attach").(*omap.Map)
	return moiThau, geo, attach, nil
}

// PublicBids: GET /api/v1/public/bids (công khai) - khách của công ty Dezon đang ở tab Mời thầu, mới gạt trước.
func (s *Service) PublicBids(ctx context.Context) (any, error) {
	out := []any{}
	ctx, ok, err := s.dezonCtx(ctx)
	if err != nil || !ok {
		return out, err
	}
	mt, geo, attach, err := s.bidMaps(ctx)
	if err != nil {
		return nil, err
	}
	ids := []float64{}
	mt.Each(func(k string, _ any) {
		if n := jsval.ToNumber(k); n >= 1 && n == math.Trunc(n) && jsval.Str(n) == k {
			ids = append(ids, n)
		}
	})
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.repo.PublicBidLeads(ctx, ids)
	if err != nil {
		return nil, err
	}
	type bid struct {
		at  time.Time
		id  float64
		out *omap.Map
	}
	list := []bid{}
	for _, r := range rows {
		v, ok := mt.Val(jsval.Str(r.Val("id"))).(*omap.Map)
		if !ok { // repo đã lọc theo moiThau; lọc lại để repo sai cũng không lộ khách ngoài tab Mời thầu
			continue
		}
		at, _ := bidAt(v)
		g, _ := geo.Val(jsval.Str(r.Val("id"))).(*omap.Map)
		att, _ := attach.Val(jsval.Str(r.Val("id"))).(*omap.Map)
		list = append(list, bid{at, jsval.ToNumber(r.Val("id")), bidOut(r, v, g, att)})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if !list[i].at.Equal(list[j].at) {
			return list[i].at.After(list[j].at)
		}
		return list[i].id > list[j].id
	})
	for _, b := range list {
		out = append(out, b.out)
	}
	return out, nil
}

// bidAt: thời điểm gạt Mời thầu (moiThau[id].at, ISO của giao diện).
func bidAt(v *omap.Map) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339Nano, jsval.Str(v.Val("at")))
	return t, err == nil
}

// bidTitle: tiêu đề công khai; trống = "<loại công trình> – <tên khách>" (không có loại: tên khách).
func bidTitle(r *omap.Map) string {
	if t := str(r, "moi_thau_tieu_de"); t != "" {
		return t
	}
	if t := str(r, "loai_cong_trinh"); t != "" {
		return t + " – " + str(r, "ten_khach")
	}
	return str(r, "ten_khach")
}

// bidOut: r = dòng kd_khach_hang (chỉ cột bidCols), v = moiThau[id]. Đúng các khoá của hợp đồng API, theo thứ tự.
// KHÔNG BAO GIỜ thêm SĐT, email, địa chỉ, ghi chú thô (chỉ qua bidScrub), concept, người phụ trách, quản lý / người tạo, phiếu bàn giao, file BOQ, ảnh sổ đỏ, công ty.
// bidOut: g = kdOptions.geo của khách (có thể nil), chỉ dùng g.tinh khi sale chưa nhập tỉnh riêng cho trang mời thầu.
// a = kdOptions.attach của khách (có thể nil): img -> photos, file -> files (chỉ tên), so (sổ đỏ) không bao giờ ra.
// Mô tả: sale nhập riêng (moi_thau_mo_ta), trống thì Ghi chú (ghi_chu) đã qua bidScrub (bỏ SĐT, email, link, dòng Lark / liên hệ / địa chỉ).
func bidOut(r, v, g, a *omap.Map) *omap.Map {
	id := jsval.Str(r.Val("id"))
	title := bidTitle(r)
	province := str(r, "moi_thau_tinh")
	if province == "" {
		province = jsval.Trim(jsval.Str(g.Val("tinh")))
	}
	cats := orArr(r.Val("hang_muc"))
	pub, open, deadline := "", str(r, "moi_thau_ngay_mo"), str(r, "moi_thau_han")
	if t, ok := bidAt(v); ok {
		t = t.In(vn)
		pub = t.Format(time.RFC3339)
		if open == "" {
			open = t.Format("2006-01-02")
		}
		if deadline == "" {
			deadline = t.AddDate(0, 0, bidDays).Format("2006-01-02")
		}
	}
	desc := str(r, "moi_thau_mo_ta")
	if desc == "" {
		desc = bidScrub(str(r, "ghi_chu"))
	}
	st := jsval.Str(v.Val("stage"))
	label, ok := bidStageLabel[st]
	if !ok {
		st, label = "da-moi", bidStageLabel["da-moi"]
	}
	return omap.Of(
		"id", r.Val("id"), "code", bidCode(id, cats), "slug", bidSlug(title), "title", title,
		"customer", str(r, "ten_khach"), "province", province, "ward", str(r, "moi_thau_phuong"),
		"projectType", str(r, "loai_cong_trinh"), "stage", stageLabel[str(r, "giai_doan")], "bidStage", label,
		"closed", st == "chon-thau" || st == "khong-chon", "categories", cats,
		"scale", str(r, "quy_mo"), "valueVnd", jsval.ToNumber(r.Val("gia_tri_vnd")), "publishedAt", pub,
		"openDate", open, "deadline", deadline, "startDate", str(r, "moi_thau_khoi_cong"),
		"finishDate", str(r, "moi_thau_hoan_cong"), "description", desc, "result", str(r, "moi_thau_ket_qua"),
		"photos", bidAttach(a, "img", true), "files", bidAttach(a, "file", false),
	)
}

// bidAttach: danh sách hình (img, kèm url trong kho /files/ của Pro, công khai) hoặc tệp (file, không url: tệp như báo giá chỉ gửi
// sau khi sale kết nối). Tên gốc không bao giờ ra (thường có tên khách, địa chỉ): hình "Ảnh N", tệp "Tệp N (PDF)" theo đuôi.
// Phần tử không phải {url, name}, hoặc url ngoài kho /files/ (mã ảnh Lark cần đăng nhập...) bị bỏ.
func bidAttach(a *omap.Map, key string, withURL bool) []any {
	items, _ := a.Val(key).([]any)
	out := []any{}
	for _, x := range items {
		it, _ := x.(*omap.Map)
		url := jsval.Trim(jsval.Str(it.Val("url")))
		if !strings.HasPrefix(url, "/files/") || strings.Contains(url, "..") {
			continue
		}
		n := jsval.Str(len(out) + 1)
		if withURL {
			out = append(out, omap.Of("url", url, "caption", "Ảnh "+n))
		} else {
			out = append(out, omap.Of("name", "Tệp "+n+" ("+bidFileKind(url)+")"))
		}
	}
	return out
}

// bidFileKind: loại tệp theo đuôi url, để hiện "Tệp 1 (PDF)" thay cho tên gốc.
func bidFileKind(url string) string {
	ext := strings.ToLower(url[strings.LastIndex(url, ".")+1:])
	switch ext {
	case "xls", "xlsx", "csv":
		return "Excel"
	case "doc", "docx":
		return "Word"
	case "ppt", "pptx":
		return "PowerPoint"
	case "dwg", "dxf":
		return "CAD"
	case "skp":
		return "SketchUp"
	case "zip", "rar", "7z":
		return "Nén"
	case "jpg", "jpeg", "png", "webp", "gif", "heic":
		return "Ảnh"
	case "pdf":
		return "PDF"
	}
	return "Tệp"
}

var (
	// dòng bỏ hẳn: nhập từ Lark, và dòng mở đầu bằng nhãn liên hệ / địa chỉ (giá trị đi sau nhãn là thông tin riêng của khách)
	bidNoteDrop  = regexp.MustCompile(`(?i)^\s*(?:[-*+>•]\s*)?(?:\[từ lark\]|id lark|sđt|số điện thoại|điện thoại|đt|zalo|e-?mail|facebook|fb|địa chỉ|vị trí|google maps?|link)(?:[\s:：.,-]|$)`)
	bidNoteURL   = regexp.MustCompile(`(?i)(?:https?://|www\.)\S+`)
	bidNoteMail  = regexp.MustCompile(`[\p{L}0-9._%+-]+@[\p{L}0-9.-]+\.\p{L}{2,}`)
	bidNotePhone = regexp.MustCompile(`(?:\+?84|\b0)(?:[ .-]?\d){8,10}\b`)
)

// bidScrub: Ghi chú của sale -> mô tả công khai. Bỏ dòng có "lark" và dòng nhãn liên hệ / địa chỉ (bidNoteDrop), xoá link, email,
// số điện thoại, dấu ** __ ` của định dạng; gộp dòng trống. Lời nhận xét viết bằng chữ thường vẫn còn: sale muốn khác thì nhập mô tả riêng.
func bidScrub(t string) string {
	out := []string{}
	blank := true
	for _, ln := range strings.Split(strings.ReplaceAll(t, "\r\n", "\n"), "\n") {
		if bidNoteDrop.MatchString(ln) || strings.Contains(strings.ToLower(ln), "lark") {
			continue
		}
		ln = bidNoteURL.ReplaceAllString(ln, "")
		ln = bidNoteMail.ReplaceAllString(ln, "")
		ln = bidNotePhone.ReplaceAllString(ln, "")
		ln = strings.NewReplacer("**", "", "__", "", "`", "").Replace(ln)
		ln = strings.TrimRight(ln, " \t:,;-|")
		if strings.TrimSpace(ln) == "" {
			if !blank {
				out = append(out, "")
			}
			blank = true
			continue
		}
		out = append(out, ln)
		blank = false
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// bidCode: "VT-" + loại theo hạng mục đầu tiên (TK thiết kế, TC thi công, TB cung cấp thiết bị, DA còn lại) + "-" + mã khách 6 số,
// vd VT-TK-000097.
func bidCode(id string, cats any) string {
	kind := "DA"
	if a, _ := cats.([]any); len(a) > 0 {
		switch c := specs.BoDau(a[0]); {
		case strings.HasPrefix(c, "thiet ke"):
			kind = "TK"
		case strings.HasPrefix(c, "thi cong"):
			kind = "TC"
		case strings.Contains(c, "thiet bi"):
			kind = "TB"
		}
	}
	return "VT-" + kind + "-" + strings.Repeat("0", max(0, 6-len(id))) + id
}

// bidSlug: tiêu đề -> đoạn đường dẫn ASCII (bỏ dấu, đ -> d, chữ thường, chuỗi ký tự khác chữ / số -> "-"), tối đa 80 ký tự.
// Giao diện có bản JS cùng cách làm (CdBidPublish.jsx: bidSlug).
func bidSlug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range specs.BoDau(title) {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			dash = true
			continue
		}
		if dash && b.Len() > 0 {
			b.WriteByte('-')
		}
		dash = false
		b.WriteRune(r)
	}
	s := b.String()
	if len(s) > 80 {
		s = strings.TrimRight(s[:80], "-")
	}
	return s
}

// bidRegistration: thân {name, phone, ref, source} -> dòng kd_dang_ky_thau (chưa có khach_hang_id). SĐT bỏ dấu cách, ".", "+".
func bidRegistration(b *omap.Map) (*omap.Map, error) {
	name := str(b, "name")
	if n := utf8.RuneCountInString(name); n < 2 || n > 200 {
		return nil, apperr.BadRequest("Tên nhà thầu phải từ 2 đến 200 ký tự")
	}
	phone := strings.NewReplacer(" ", "", ".", "", "+", "").Replace(str(b, "phone"))
	if !bidPhone.MatchString(phone) {
		return nil, apperr.BadRequest("Số điện thoại phải gồm 9 đến 12 chữ số")
	}
	ref, src := str(b, "ref"), str(b, "source")
	if utf8.RuneCountInString(ref) > 100 || utf8.RuneCountInString(src) > 100 {
		return nil, apperr.BadRequest("Mã tham chiếu (ref) và nguồn (source) tối đa 100 ký tự")
	}
	return omap.Of("ten_nha_thau", name, "sdt", phone, "ma_tham_chieu", ref, "nguon", src), nil
}

// RegisterBid: POST /api/v1/public/bids/:id/registrations (không đăng nhập) - bid.vuathau.com.vn ghi 1 nhà thầu đăng ký.
// Kiểm thân trước (không đụng database), rồi khoá: BID_SYNC_KEY chưa đặt / key sai -> 403. Khách phải thuộc công ty Dezon và
// đang ở tab Mời thầu, không thì 404. Trả {id}. Có BID_SHEET thì ghi thêm 1 dòng vào Lark Sheet chăm sóc (service_bid_sheet.go).
func (s *Service) RegisterBid(ctx context.Context, key string, id float64, body *omap.Map) (any, error) {
	row, err := bidRegistration(body)
	if err != nil {
		return nil, err
	}
	if s.bidKey == "" {
		return nil, apperr.Forbidden("Chưa bật ghi nhà thầu đăng ký từ Vua Thầu (BID_SYNC_KEY)")
	}
	// so thời gian hằng; băm trước để không lộ độ dài khoá
	if a, b := sha256.Sum256([]byte(key)), sha256.Sum256([]byte(s.bidKey)); subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
		return nil, apperr.Forbidden("Sai khoá đồng bộ Vua Thầu (X-Bid-Key)")
	}
	notFound := apperr.NotFound("Không tìm thấy dự án mời thầu")
	ctx, ok, err := s.dezonCtx(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, notFound
	}
	mt, geo, _, err := s.bidMaps(ctx)
	if err != nil {
		return nil, err
	}
	if !mt.Has(jsval.Str(id)) {
		return nil, notFound
	}
	l, err := s.repo.GetLead(ctx, id) // ctx của Dezon: khách công ty khác -> nil
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, notFound
	}
	out, err := s.repo.InsertBidRegistration(ctx, row.Set("khach_hang_id", id))
	if err != nil {
		return nil, err
	}
	if c := s.bidCfg; c != nil && c.BidSheet != "" { // Lark Sheet chăm sóc (service_bid_sheet.go): chạy nền, lỗi chỉ ghi log
		g, _ := geo.Val(jsval.Str(id)).(*omap.Map)
		r := bidSheetRow(s.now(), id, row, l, g)
		s.goAI(func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			if err := writeBidSheet(ctx, c, r); err != nil {
				logger.Error("sales", "ghi Lark Sheet đăng ký thầu lỗi:", err.Error())
			}
		})
	}
	return omap.Of("id", out.Val("id")), nil
}

// ListBidRegistrations: GET /sales/leads/:id/bid-registrations - nhà thầu đã đăng ký của 1 khách, mới nhất trước.
func (s *Service) ListBidRegistrations(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if err := s.leadVisible(ctx, a, id); err != nil {
		return nil, err
	}
	if _, err := s.leadOr404(ctx, id); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListBidRegistrations(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, omap.Of("id", r.Val("id"), "name", str(r, "ten_nha_thau"), "phone", str(r, "sdt"),
			"ref", str(r, "ma_tham_chieu"), "source", str(r, "nguon"), "createdAt", r.Val("ngay_tao")))
	}
	return out, nil
}
