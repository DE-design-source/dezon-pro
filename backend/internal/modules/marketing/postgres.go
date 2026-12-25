package marketing

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	taskCols   = "id,tieu_de,trang,loai,trang_thai,han,ngay_dang,gio_dang,mo_ta,nguoi_tao,ten_nguoi_tao,ngay_tao,cap_nhat"
	peopleCols = "id,cong_viec_id,tai_khoan_id,ten,vai_tro"
)

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func (r *pgRepo) Tasks(ctx context.Context, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblTask, database.SelectOpt{Select: taskCols, Order: "han.desc,id.desc", Limit: limit})
}

func (r *pgRepo) People(ctx context.Context, taskIDs []any) ([]*omap.Map, error) {
	if len(taskIDs) == 0 {
		return []*omap.Map{}, nil
	}
	ids := make([]string, len(taskIDs))
	for i, x := range taskIDs {
		ids[i] = jsval.Str(x)
	}
	return r.db.Select(ctx, tblMember, database.SelectOpt{Select: peopleCols,
		Filter: "cong_viec_id=in.(" + strings.Join(ids, ",") + ")", Order: "id.asc"})
}

func (r *pgRepo) InsertTask(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	rows, err := r.db.InsertOne(ctx, tblTask, row)
	if err != nil {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) InsertPeople(ctx context.Context, rows []*omap.Map) error {
	_, err := r.db.Insert(ctx, tblMember, rows)
	return err
}

// Users: users thuộc TenantTables nên tự lọc theo công ty đang làm việc.
func (r *pgRepo) Users(ctx context.Context, activeOnly bool) ([]*omap.Map, error) {
	filter := ""
	if activeOnly {
		filter = database.Eq("active", true)
	}
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten,phong_ban,role", Filter: filter,
		Order: "ho_ten.asc,username.asc", Limit: 5000})
}
