package workbench

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const todoCols = "id,cong_ty_id,tai_khoan_id,tieu_de,ghi_chu,ngay_den_han,uu_tien,da_xong,xong_luc,phien_ban,phong_ban_id,ngay_tao,cap_nhat"

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func todoBaseFilter(companyID, userID any) string {
	return database.Eq("cong_ty_id", companyID) + "&" + database.Eq("tai_khoan_id", userID)
}

func (r *pgRepo) Tx(ctx context.Context, fn func(context.Context) error) error {
	return r.db.Tx(ctx, fn)
}

func (r *pgRepo) ListTodos(ctx context.Context, companyID, userID any, status string, limit int, after *cursorPos) ([]*omap.Map, error) {
	filter := todoBaseFilter(companyID, userID)
	switch status {
	case "open":
		filter += "&da_xong=is.false"
	case "done":
		filter += "&da_xong=is.true"
	}
	if after != nil {
		ts := jsval.EncodeURIComponent(after.CreatedAt)
		filter += "&or=(ngay_tao.lt." + ts + ",and(ngay_tao.eq." + ts + ",id.lt." + after.ID + "))"
	}
	return r.db.Select(ctx, tblTodo, database.SelectOpt{
		Select:   todoCols,
		Filter:   filter,
		Order:    "ngay_tao.desc,id.desc",
		Limit:    limit,
		TextCols: []string{"id", "phong_ban_id"},
	})
}

func (r *pgRepo) FindTodo(ctx context.Context, companyID, userID any, id string, lock bool) (*omap.Map, error) {
	rows, err := r.db.Select(ctx, tblTodo, database.SelectOpt{
		Select:   todoCols,
		Filter:   todoBaseFilter(companyID, userID) + "&" + database.Eq("id", id),
		Limit:    1,
		Lock:     lock,
		TextCols: []string{"id", "phong_ban_id"},
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) InsertTodo(ctx context.Context, companyID, userID any, row *omap.Map) (*omap.Map, error) {
	rows, err := r.db.InsertOne(ctx, tblTodo, row, database.Opt{TextCols: []string{"id", "phong_ban_id"}})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) UpdateTodo(ctx context.Context, companyID, userID any, id string, version int64, patch *omap.Map) (*omap.Map, error) {
	rows, err := r.db.Update(ctx, tblTodo,
		todoBaseFilter(companyID, userID)+"&"+database.Eq("id", id)+"&"+database.Eq("phien_ban", version),
		patch, database.Opt{TextCols: []string{"id", "phong_ban_id"}})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) DeleteTodo(ctx context.Context, companyID, userID any, id string, version int64) (bool, error) {
	rows, err := r.db.Remove(ctx, tblTodo,
		todoBaseFilter(companyID, userID)+"&"+database.Eq("id", id)+"&"+database.Eq("phien_ban", version))
	return len(rows) > 0, err
}
