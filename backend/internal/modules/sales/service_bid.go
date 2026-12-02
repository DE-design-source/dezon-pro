package sales

// Đăng mời thầu (Vua Thầu, migration 0062): sale bật "Đăng mời thầu" ở trang khách hàng -> dự án hiện ở bid.vuathau.com.vn,
// trang đó đọc GET /api/v1/public/bids (không đăng nhập). Hợp đồng API: SPEC.md của repo DE-design-source/moi-thau.

import (
	"context"
	"strings"
	"time"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
)

var (
	// khoá chữ của giao diện -> cột trong code
	bidTextKeys = [][2]string{{"bidTitle", "moi_thau_tieu_de"}, {"bidProvince", "moi_thau_tinh"}, {"bidWard", "moi_thau_phuong"},
		{"bidDescription", "moi_thau_mo_ta"}, {"bidResult", "moi_thau_ket_qua"}}
	// khoá ngày yyyy-mm-dd ("" = bỏ ngày)
	bidDateKeys = [][2]string{{"bidOpenDate", "moi_thau_ngay_mo"}, {"bidDeadline", "moi_thau_han"}, {"bidStartDate", "moi_thau_khoi_cong"},
		{"bidFinishDate", "moi_thau_hoan_cong"}}
	// bật đăng phải có đủ các cột này
	bidRequired = [][2]string{{"moi_thau_tieu_de", "Tiêu đề dự án"}, {"moi_thau_tinh", "Tỉnh / Thành phố"}, {"moi_thau_han", "Hạn đóng thầu"}}
)

// bidFields: khoá bid* trong body -> p (cột moi_thau*). Dòng sau khi ghi (old + p) đang bật đăng thì phải đủ bidRequired;
// vừa bật (trước đó tắt / tạo mới) -> ghi thời điểm đăng.
func bidFields(b, p, old *omap.Map, now time.Time) error {
	if b.Has("bidPublished") {
		p.Set("moi_thau", jsval.Truthy(b.Val("bidPublished")))
	}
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
	was := old != nil && jsval.Truthy(old.Val("moi_thau"))
	on := was
	if v, ok := p.Get("moi_thau"); ok {
		on = jsval.Truthy(v)
	}
	if !on {
		return nil
	}
	miss := []string{}
	for _, k := range bidRequired {
		v, ok := p.Get(k[0])
		if !ok && old != nil {
			v = old.Val(k[0])
		}
		if jsval.IsNullish(v) || jsval.Trim(jsval.Str(v)) == "" {
			miss = append(miss, k[1])
		}
	}
	if len(miss) > 0 {
		return apperr.BadRequest("Đăng mời thầu cần nhập: " + strings.Join(miss, ", "))
	}
	if !was {
		p.Set("moi_thau_ngay_dang", now.UTC().Format(time.RFC3339Nano))
	}
	return nil
}

// PublicBids: GET /api/v1/public/bids (công khai) - dự án mời thầu đang đăng của công ty Dezon, mới đăng trước.
func (s *Service) PublicBids(ctx context.Context) (any, error) {
	rows, err := s.repo.PublicBids(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		if jsval.Truthy(r.Val("moi_thau")) { // repo đã lọc; lọc lại để repo sai cũng không lộ khách chưa đăng
			out = append(out, bidOut(r))
		}
	}
	return out, nil
}

// bidOut: đúng các khoá của hợp đồng API, theo thứ tự. KHÔNG BAO GIỜ thêm SĐT, email, địa chỉ, ghi chú, concept, người phụ trách,
// quản lý / người tạo, phiếu bàn giao, file BOQ, công ty.
func bidOut(r *omap.Map) *omap.Map {
	id := jsval.Str(r.Val("id"))
	title := str(r, "moi_thau_tieu_de")
	at := ""
	if t, err := time.Parse(time.RFC3339Nano, str(r, "moi_thau_ngay_dang")); err == nil {
		at = t.In(vn).Format(time.RFC3339)
	}
	return omap.Of(
		"id", r.Val("id"), "code", "VT-"+strings.Repeat("0", max(0, 6-len(id)))+id, "slug", bidSlug(title), "title", title,
		"customer", str(r, "ten_khach"), "province", str(r, "moi_thau_tinh"), "ward", str(r, "moi_thau_phuong"),
		"projectType", str(r, "loai_cong_trinh"), "stage", stageLabel[str(r, "giai_doan")], "categories", orArr(r.Val("hang_muc")),
		"scale", str(r, "quy_mo"), "valueVnd", jsval.ToNumber(r.Val("gia_tri_vnd")), "publishedAt", at,
		"openDate", str(r, "moi_thau_ngay_mo"), "deadline", str(r, "moi_thau_han"), "startDate", str(r, "moi_thau_khoi_cong"),
		"finishDate", str(r, "moi_thau_hoan_cong"), "description", str(r, "moi_thau_mo_ta"), "result", str(r, "moi_thau_ket_qua"),
		"photos", []any{}, "files", []any{},
	)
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
