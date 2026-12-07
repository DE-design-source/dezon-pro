package larkreport

import (
	"context"
	"strings"
	"time"

	"qspro-backend/internal/platform/database"
)

// projInfoLimit: số dòng lịch sử thông tin dự án đọc tối đa trong 1 khoảng (cả công ty, thẻ UpdatedProjects); quá thì giữ
// dòng mới nhất.
const projInfoLimit = 5000

// projectInfoChanges: các trường thông tin dự án đã sửa (lịch sử dự án du_an_history, migration 0080; ghi ở module projects)
// của các mã dự án trong [from, to), cũ trước. Mỗi dòng: What = tên trường, Detail = "cũ → mới", Who = họ tên, ma = mã bản nháp.
// Không mã -> nil. Chưa có bảng lịch sử (database chưa chạy 0080) -> nil.
func (r *pgContent) projectInfoChanges(ctx context.Context, companyID string, codes []string, from, to time.Time) ([]Change, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	out, err := r.projectInfoRows(ctx, companyID, codes, from, to, chgHistLimit)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	name := r.userNames(ctx, companyID)
	for i := range out {
		if out[i].Who != "" {
			out[i].Who = name(out[i].Who)
		}
	}
	return out, nil
}

// projectInfoRows: như projectInfoChanges nhưng Who = tên đăng nhập (chưa đổi họ tên); codes nil = mọi dự án của công ty
// (thẻ: dự án chỉ sửa thông tin mà cap_nhat đã ra ngoài khoảng vẫn có). Quá limit dòng -> giữ dòng mới nhất.
func (r *pgContent) projectInfoRows(ctx context.Context, companyID string, codes []string, from, to time.Time, limit int) ([]Change, error) {
	f := contentCo(companyID) + "&" + contentIn("changed_at", from, to)
	if codes != nil {
		f += "&" + contentInList("ma_da", codes)
	}
	// NoScope (selLimit) + lọc cong_ty_id tường minh như mọi truy vấn của pgContent (job / người xem đọc theo công ty của kênh)
	rows, err := r.selLimit(ctx, "du_an_history", "ma_da,field,old_value,new_value,changed_by_name,changed_at", f, "changed_at.desc,id.desc", limit)
	if err != nil {
		if projInfoNoTable(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]Change, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- { // đọc mới trước (cắt theo limit), trả cũ trước
		h := rows[i]
		f := contentStr(h.Val("field"))
		if f == "" {
			continue
		}
		out = append(out, Change{At: contentTime(h.Val("changed_at")), Who: contentStr(h.Val("changed_by_name")), What: f,
			Detail: projInfoDetail(f, contentStr(h.Val("old_value")), contentStr(h.Val("new_value"))), ma: contentStr(h.Val("ma_da"))})
	}
	return out, nil
}

// projInfoNoTable: lỗi do database chưa có bảng project_histories.
func projInfoNoTable(err error) bool {
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	return false
}

// projInfoDetail: "<cũ> → <mới>", ô trống ghi "(trống)", mỗi giá trị cắt còn chgCut ký tự. Hạng mục / tầng tự tạo lưu nối "|"
// -> hiện cách nhau dấu phẩy.
func projInfoDetail(field, old, new string) string {
	if field == "Hạng mục tự tạo" || field == "Tầng tự tạo" {
		old, new = projInfoList(old), projInfoList(new)
	}
	old, new = chgShort(old), chgShort(new)
	if old == "" {
		old = "(trống)"
	}
	if new == "" {
		new = "(trống)"
	}
	return old + " → " + new
}

func projInfoList(v string) string {
	parts := strings.Split(v, "|")
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}
