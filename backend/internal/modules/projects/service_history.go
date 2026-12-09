package projects

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

// Lịch sử sửa thông tin dự án (du_an_history, migration 0080): mỗi trường thông tin đổi giá trị = 1 dòng (nhãn, cũ, mới, người sửa).
// Báo cáo Lark đọc để nói "đã cập nhật lại cái gì" (larkreport/changes_projinfo.go). Sửa dự án không chạy trong transaction nên
// lịch sử ghi ngay sau khi sửa thành công; lỗi đọc / ghi lịch sử chỉ ghi log, không làm hỏng việc sửa.

// HistoryStore: đọc dòng du_an trước khi sửa + ghi dòng lịch sử + xoá lịch sử khi xoá dự án. Tách khỏi Repository để log lệnh
// của repo giả (golden Node) không đổi; Deps.History trống mà có DB thì dùng bản PostgreSQL, không có cả hai = không ghi lịch sử.
type HistoryStore interface {
	ProjectRow(ctx context.Context, maDA any) (*omap.Map, error) // dòng du_an hiện tại; không có -> nil
	InsertHistory(ctx context.Context, rows []*omap.Map) error
	// DeleteHistory: xoá dòng lịch sử của dự án maDA; congTyID khác nil -> thêm điều kiện cong_ty_id tường minh (super chưa chọn
	// công ty: database không tự lọc), nil -> chỉ bộ lọc công ty tự động của ctx.
	DeleteHistory(ctx context.Context, maDA, congTyID any) error
}

type pgHistory struct{ db *database.DB }

func (h *pgHistory) ProjectRow(ctx context.Context, maDA any) (*omap.Map, error) {
	rows, err := h.db.Select(ctx, "du_an", database.SelectOpt{Select: "*", Filter: database.Eq("ma_da", maDA), Limit: 1})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (h *pgHistory) InsertHistory(ctx context.Context, rows []*omap.Map) error {
	_, err := h.db.Insert(ctx, "du_an_history", rows)
	return err
}

func (h *pgHistory) DeleteHistory(ctx context.Context, maDA, congTyID any) error {
	f := database.Eq("ma_da", maDA)
	if congTyID != nil {
		f += "&" + database.Eq("cong_ty_id", congTyID)
	}
	_, err := h.db.Remove(ctx, "du_an_history", f)
	return err
}

// histScope: công ty dùng để xoá lịch sử của maDA, gọi TRƯỚC khi xoá dòng du_an. Có công ty hiện hành (tenant.Scoped) -> co = nil,
// database tự lọc theo công ty. Super chưa chọn công ty (database không lọc): mã chỉ lọc theo ma_da sẽ xoá cả dòng lịch sử cùng mã
// của công ty khác -> lấy công ty của dòng du_an maDA (mã dự án duy nhất toàn hệ thống, uq_projects_project_code). Không thấy dự án
// hoặc dòng không có công ty -> ok = false: không xoá dòng lịch sử nào (không có dự án nào của công ty xác định bị xoá).
func (s *Service) histScope(ctx context.Context, maDA any) (co any, ok bool, err error) {
	if s.hist == nil || tenant.Scoped(ctx) {
		return nil, true, nil
	}
	r, err := s.hist.ProjectRow(ctx, maDA)
	if err != nil || r == nil {
		return nil, false, err
	}
	if co = r.Val("cong_ty_id"); !jsval.Truthy(co) {
		return nil, false, nil
	}
	return co, true, nil
}

// histDelete: xoá lịch sử của dự án maDA trong công ty co (histScope; DeleteProject, chung transaction nếu có). Database cũ chưa
// chạy 0080 (thiếu bảng) -> bỏ qua, việc xoá dự án vẫn chạy; lỗi khác trả lên (transaction rollback, dự án còn nguyên).
func (s *Service) histDelete(ctx context.Context, maDA, co any) error {
	if s.hist == nil {
		return nil
	}
	err := s.hist.DeleteHistory(ctx, maDA, co)
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return nil
	}
	return err
}

// projHistLabels: cột du_an -> nhãn trường như giao diện (ProjectDetail.jsx, ProjectInfoModal.jsx). Cột không có ở đây
// (cap_nhat, nguoi_sua, ngay_tao...) không ghi lịch sử.
var projHistLabels = map[string]string{
	"ten_du_an": "Tên dự án", "khach_hang": "Khách hàng", "dia_chi": "Địa điểm", "sdt": "Điện thoại", "trang_thai": "Trạng thái",
	"vat_pct": "VAT", "tien_do_pct": "Tiến độ", "ghi_chu": "Ghi chú", "quy_mo": "Quy mô", "tong_dt": "Tổng diện tích",
	"dt_bao_gia": "Diện tích báo giá", "nhu_cau": "Nhu cầu", "phan_khuc": "Phân khúc", "ma_bao_gia": "Mã báo giá",
	"nhom_tu_tao": "Hạng mục tự tạo", "tang_tu_tao": "Tầng tự tạo", "ten_ban_nhap": "Tên bản nháp", "link_dezon": "Link Dezon",
	"hien_trang": "Hiện trạng", "kien_truc_su": "Kiến trúc sư", "studio": "Công ty", "nhom_thiet_ke": "Nhóm thiết kế",
	"nhiep_anh_gia": "Nhiếp ảnh gia", "nha_thau_thi_cong": "Nhà thầu thi công", "nam_hoan_thien": "Năm hoàn thiện",
	"nen_tang": "Nền tảng", "loai_hinh": "Loại hình dự án", "gioi_thieu": "Giới thiệu dự án",
}

// histVal: giá trị cột -> chữ để so và lưu (trống / null -> ""; % đọc như số để "10" và 10 là một).
func histVal(col string, v any) string {
	if jsval.IsNullish(v) {
		return ""
	}
	if col == "vat_pct" || col == "tien_do_pct" {
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			return ""
		}
		return jsval.ToString(qscore.N(v))
	}
	return strings.TrimSpace(jsval.ToString(v))
}

// projHistDiff: các trường của patch có giá trị khác nhau giữa before và after (dòng du_an trước / sau khi sửa, đã chuẩn hoá
// qua database), theo thứ tự projMap -> [nhãn, cũ, mới].
func projHistDiff(before, after, patch *omap.Map) [][3]string {
	var out [][3]string
	for _, p := range projMap {
		col := p[1]
		label, ok := projHistLabels[col]
		if !ok || !patch.Has(col) {
			continue
		}
		o, n := histVal(col, before.Val(col)), histVal(col, after.Val(col))
		if o != n {
			out = append(out, [3]string{label, o, n})
		}
	}
	return out
}

// histBefore: dòng du_an trước khi sửa (nil = không ghi lịch sử lần này).
func (s *Service) histBefore(ctx context.Context, maDA any) *omap.Map {
	if s.hist == nil {
		return nil
	}
	r, err := s.hist.ProjectRow(ctx, maDA)
	if err != nil {
		logger.Error("projects", "đọc dự án trước khi ghi lịch sử lỗi:", err.Error())
		return nil
	}
	return r
}

// histWrite: ghi 1 dòng du_an_history / trường đổi giữa before và after (chỉ xét cột có trong patch). Công ty = công ty của
// dự án (super chưa chọn công ty vẫn ghi đúng). Lỗi chỉ ghi log.
func (s *Service) histWrite(ctx context.Context, before, after, patch *omap.Map) {
	if s.hist == nil || before == nil || after == nil {
		return
	}
	diff := projHistDiff(before, after, patch)
	if len(diff) == 0 {
		return
	}
	cty := before.Val("cong_ty_id")
	if !jsval.Truthy(cty) {
		cty = after.Val("cong_ty_id")
	}
	if !jsval.Truthy(cty) {
		return
	}
	var uid any
	user := ""
	if a := actor.From(ctx); a != nil {
		if jsval.Truthy(a.UID) {
			uid = a.UID
		}
		user = strings.TrimSpace(a.U)
	}
	ma := jsval.S(after.Val("ma_da"))
	rows := make([]*omap.Map, len(diff))
	for i, d := range diff {
		rows[i] = omap.Of("cong_ty_id", cty, "ma_da", ma, "field", d[0], "old_value", d[1], "new_value", d[2],
			"changed_by", uid, "changed_by_name", user)
	}
	if err := s.hist.InsertHistory(ctx, rows); err != nil {
		logger.Error("projects", "ghi lịch sử dự án "+ma+" lỗi:", err.Error())
	}
}
