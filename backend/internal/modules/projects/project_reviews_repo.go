package projects

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/platform/database"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// daReviewRepo: đọc / ghi dòng duyệt dự án (cài trên pgRepo; kho giả không cài -> không có bước duyệt).
type daReviewRepo interface {
	MainCompanyID(ctx context.Context) (string, error)
	CompanyName(ctx context.Context, id any) (string, error)
	ActiveSuperIDs(ctx context.Context) ([]any, error)
	// RequesterID: tài khoản đã gửi: người của công ty congTy, không có thì Mod / Super gửi hộ (không thuộc công ty đó).
	RequesterID(ctx context.Context, congTy any, username string) (any, error)
	// DaReviews: dòng loai 'da' của công ty hiện hành (tầng dữ liệu lọc; chưa chọn công ty = mọi công ty), thêm điều kiện filter.
	DaReviews(ctx context.Context, filter string, limit int) ([]*omap.Map, error)
	InsertDaReview(ctx context.Context, row *omap.Map) error
	// UpdateDaReviews: sửa dòng loai 'da' của công ty hiện hành khớp filter, trả các dòng đã sửa.
	UpdateDaReviews(ctx context.Context, filter string, patch *omap.Map) ([]*omap.Map, error)
	RemoveDaReviews(ctx context.Context, filter string) error
	// LockProject: dòng du_an ma của công ty hiện hành, khoá tới hết transaction; nil = không có.
	LockProject(ctx context.Context, ma string) (*omap.Map, error)
	// CompanyProjectCodes: mã mọi dự án của công ty congTy.
	CompanyProjectCodes(ctx context.Context, congTy any) ([]string, error)
	// LineCounts: số dòng bóc tách theo mã của các dự án codes trong công ty hiện hành.
	LineCounts(ctx context.Context, codes []string) (map[string]int, error)
}

func daRvLoc(filter string) string {
	if filter == "" {
		return "loai=eq.da"
	}
	return "loai=eq.da&" + filter
}

func (r *pgRepo) DaReviews(ctx context.Context, filter string, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblDuyetDz, database.SelectOpt{Filter: daRvLoc(filter), Order: "updated_at.desc", Limit: limit})
}

func (r *pgRepo) RequesterID(ctx context.Context, congTy any, username string) (any, error) {
	if id, err := r.UserIDByName(ctx, congTy, username); err != nil || jsval.Truthy(id) || username == "" {
		return id, err
	}
	// NoScope: Mod / Super không thuộc công ty của dự án; điều kiện tường minh: đúng tên đăng nhập và là Mod hoặc super
	rows, err := r.db.Select(ctx, "users", database.SelectOpt{Select: "id,role,mod_he_thong", Filter: database.Eq("username", username), Limit: 1, NoScope: true})
	if err != nil || len(rows) == 0 || (jsval.S(rows[0].Val("role")) != "super" && rows[0].Val("mod_he_thong") != true) {
		return nil, err
	}
	return rows[0].Val("id"), nil
}

func (r *pgRepo) InsertDaReview(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblDuyetDz, row)
	return err
}

func (r *pgRepo) UpdateDaReviews(ctx context.Context, filter string, patch *omap.Map) ([]*omap.Map, error) {
	return r.db.Update(ctx, tblDuyetDz, daRvLoc(filter), patch)
}

func (r *pgRepo) RemoveDaReviews(ctx context.Context, filter string) error {
	_, err := r.db.Remove(ctx, tblDuyetDz, daRvLoc(filter))
	return err
}

func (r *pgRepo) LockProject(ctx context.Context, ma string) (*omap.Map, error) {
	rows, err := r.db.Select(ctx, "du_an", database.SelectOpt{Select: "ma_da,ten_du_an", Filter: database.Eq("ma_da", ma), Limit: 1, Lock: true})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) CompanyProjectCodes(ctx context.Context, congTy any) ([]string, error) {
	rows, err := r.db.Select(ctx, "du_an", database.SelectOpt{Select: "ma_da", Filter: database.Eq("cong_ty_id", congTy)})
	out := make([]string, len(rows))
	for i, x := range rows {
		out[i] = jsval.S(x.Val("ma_da"))
	}
	return out, err
}

func (r *pgRepo) LineCounts(ctx context.Context, codes []string) (map[string]int, error) {
	out := map[string]int{}
	for nhom := range slices.Chunk(codes, peerInChunk) {
		rows, err := r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: "ma_du_an", Filter: "ma_du_an=in.(" + quotedIn(nhom) + ")"})
		if err != nil {
			return nil, err
		}
		for _, x := range rows {
			out[jsval.S(x.Val("ma_du_an"))]++
		}
	}
	return out, nil
}

// daRvErr: chưa chạy migration 0100 / 0103 -> báo đúng nguyên nhân; lỗi khác trả nguyên.
func daRvErr(err error) error {
	if err != nil && strings.Contains(err.Error(), "ck_dezon_reviews_kind") {
		return apperr.New("Chưa bật duyệt dự án (migration 0103_dezon_reviews_projects). " + apperr.HDMig)
	}
	return dzRvErr(err)
}
