package takeoff

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func (r *pgRepo) ListLines(ctx context.Context, maDA any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Filter: database.Eq("ma_du_an", maDA), Order: "sort_no.asc", Limit: qscore.LIM})
}

// ListAllLines: 1 trang dòng (cột statCols) của mọi dự án trong công ty, theo id tăng dần, sau id afterID (nil = từ đầu).
func (r *pgRepo) ListAllLines(ctx context.Context, afterID any, limit int) ([]*omap.Map, error) {
	loc := ""
	if afterID != nil {
		loc = "id=gt." + jsval.EncodeURIComponent(afterID)
	}
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: statCols, Filter: loc, Order: "id.asc", Limit: limit})
}

// Lấy sort_no LỚN NHẤT đang có (không đếm số dòng: xoá dòng giữa rồi thêm mới sẽ trùng STT).
func (r *pgRepo) MaxSortNo(ctx context.Context, maDA any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: "sort_no", Filter: database.Eq("ma_du_an", maDA), Order: "sort_no.desc", Limit: 1})
}

func (r *pgRepo) InsertLine(ctx context.Context, row *omap.Map) ([]*omap.Map, error) {
	return r.db.InsertOne(ctx, "db_bao_gia", row)
}

func (r *pgRepo) FindLine(ctx context.Context, lineID any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Filter: database.Eq("id", lineID), Limit: 1})
}

func (r *pgRepo) FindLines(ctx context.Context, ids []string) ([]*omap.Map, error) {
	enc := make([]string, len(ids))
	for i, id := range ids {
		enc[i] = jsval.EncodeURIComponent(id)
	}
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: snapCols, Filter: "id=in.(" + strings.Join(enc, ",") + ")"})
}

func (r *pgRepo) UpdateLine(ctx context.Context, lineID any, patch *omap.Map) ([]*omap.Map, error) {
	return r.db.Update(ctx, "db_bao_gia", database.Eq("id", lineID), patch)
}

func (r *pgRepo) DeleteLine(ctx context.Context, lineID any) error {
	_, err := r.db.Remove(ctx, "db_bao_gia", database.Eq("id", lineID))
	return err
}

// ───────────── phiếu ghi danh (EnrollRepository, N67) ─────────────

const tblEnroll = "yeu_cau_ghi_danh"

var _ EnrollRepository = (*pgRepo)(nil)

func inFilterOf(col string, vals []string) string {
	enc := make([]string, 0, len(vals))
	for _, v := range vals {
		if v != "" {
			enc = append(enc, jsval.EncodeURIComponent(v))
		}
	}
	if len(enc) == 0 {
		return ""
	}
	return col + "=in.(" + strings.Join(enc, ",") + ")"
}

func firstRow(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) InsertEnroll(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblEnroll, row))
}

func (r *pgRepo) PendingEnroll(ctx context.Context, kind, maDA, maSP string) (bool, error) {
	rows, err := r.db.Select(ctx, tblEnroll, database.SelectOpt{Select: "id", Filter: database.Eq("loai", kind) + "&" +
		database.Eq("ma_du_an", maDA) + "&" + database.Eq("ma_sp", maSP) + "&trang_thai=eq.pending", Limit: 1})
	return len(rows) > 0, err
}

func (r *pgRepo) ListEnroll(ctx context.Context, status, kind string, limit int, all bool) ([]*omap.Map, error) {
	fs := []string{}
	if status != "" {
		fs = append(fs, database.Eq("trang_thai", status))
	}
	if kind != "" {
		fs = append(fs, database.Eq("loai", kind))
	}
	f := strings.Join(fs, "&")
	// NoScope khi all: chỉ super không "xem như" công ty nào (service kiểm); phiếu của mọi công ty để duyệt ở Cài đặt > Yêu cầu
	return r.db.Select(ctx, tblEnroll, database.SelectOpt{Filter: f, Order: "created_at.desc,id.desc", Limit: limit, NoScope: all})
}

func (r *pgRepo) EnrollByID(ctx context.Context, id string) (*omap.Map, error) {
	// NoScope: chỉ super duyệt phiếu của mọi công ty (service kiểm IsSuper trước); điều kiện theo id, công ty đọc từ phiếu
	rows, err := r.db.Select(ctx, tblEnroll, database.SelectOpt{Filter: database.Eq("id", id), Limit: 1, NoScope: true})
	if database.CodeOf(err) == "22P02" { // id không phải số
		return nil, nil
	}
	return firstRow(rows, err)
}

func (r *pgRepo) UpdateEnroll(ctx context.Context, id string, pendingOnly bool, patch *omap.Map) ([]*omap.Map, error) {
	f := database.Eq("id", id)
	if pendingOnly {
		f += "&trang_thai=eq.pending"
	}
	return r.db.Update(ctx, tblEnroll, f, patch)
}

func (r *pgRepo) ActiveSuperIDs(ctx context.Context) ([]any, error) {
	// NoScope: super duyệt cho mọi công ty nhưng không thuộc công ty của người gửi (như projects/supplier_reviews.go)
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

func (r *pgRepo) UserName(ctx context.Context, uid any) (string, error) {
	if !jsval.Truthy(uid) {
		return "", nil
	}
	// NoScope: tên của chính người đang gọi (super đang xem công ty khác không thuộc công ty đó); điều kiện theo id
	u, err := firstRow(r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten",
		Filter: database.Eq("id", jsval.Str(uid)), Limit: 1, NoScope: true}))
	if err != nil || u == nil {
		return "", err
	}
	return jsval.Str(jsval.Or(u.Val("ho_ten"), u.Val("username"))), nil
}

func (r *pgRepo) CompanyNames(ctx context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	f := inFilterOf("id", ids)
	if f == "" {
		return out, nil
	}
	// NoScope: tên công ty nhà cung cấp của phiếu (super xem phiếu mọi công ty); điều kiện theo id
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ten", Filter: f, NoScope: true})
	for _, x := range rows {
		out[jsval.Str(x.Val("id"))] = jsval.Str(x.Val("ten"))
	}
	return out, err
}

func (r *pgRepo) ProjectNames(ctx context.Context, codes []string) (map[string]string, error) {
	out := map[string]string{}
	f := inFilterOf("ma_da", codes)
	if f == "" {
		return out, nil
	}
	rows, err := r.db.Select(ctx, "du_an", database.SelectOpt{Select: "ma_da,ten_du_an", Filter: f})
	for _, x := range rows {
		out[jsval.Str(x.Val("ma_da"))] = jsval.Str(x.Val("ten_du_an"))
	}
	return out, err
}
