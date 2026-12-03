package floorplan

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// Repository: truy cập dữ liệu. mb_thu_vien / mb_mau nằm trong TenantTables nên mọi lệnh tự lọc theo công ty của phiên
// (chèn dòng mới tự gắn cong_ty_id).
type Repository interface {
	ListLibraries(ctx context.Context) ([]*omap.Map, error) // không kèm cột mon
	GetLibrary(ctx context.Context, id float64) (*omap.Map, error)
	InsertLibrary(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateLibrary(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteLibrary(ctx context.Context, id float64) (int, error)
	ListSamples(ctx context.Context) ([]*omap.Map, error)
	InsertSample(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateSample(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteSample(ctx context.Context, id float64) (*omap.Map, error) // dòng vừa xoá; nil = không có
}

const libCols = "id,ten,nguon,dang_dung,so_mon,ngay_tao"

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) ListLibraries(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "mb_thu_vien", database.SelectOpt{Select: libCols, Order: "id.asc", Limit: maxLibraries + 1})
}

func (r *pgRepo) GetLibrary(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "mb_thu_vien", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) InsertLibrary(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "mb_thu_vien", row))
}

func (r *pgRepo) UpdateLibrary(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "mb_thu_vien", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteLibrary(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "mb_thu_vien", database.Eq("id", id))
	return len(rows), err
}

func (r *pgRepo) ListSamples(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "mb_mau", database.SelectOpt{Order: "id.desc", Limit: maxSamples + 1})
}

func (r *pgRepo) InsertSample(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "mb_mau", row))
}

func (r *pgRepo) UpdateSample(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "mb_mau", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteSample(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Remove(ctx, "mb_mau", database.Eq("id", id)))
}
