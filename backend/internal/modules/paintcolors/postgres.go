package paintcolors

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Repository: truy cập dữ liệu. mau_son nằm trong TenantTables nên mọi lệnh tự lọc theo công ty của phiên
// (chèn dòng mới tự gắn cong_ty_id).
type Repository interface {
	List(ctx context.Context, brand string) ([]*omap.Map, error) // brand "" = mọi hãng
	Brands(ctx context.Context) ([]string, error)                // tên hãng không trùng, xếp theo chữ cái
	// Replace: xoá mọi màu của hãng rồi chèn rows, trong một transaction; trả số dòng đã chèn.
	Replace(ctx context.Context, brand string, rows []*omap.Map) (int, error)
}

const (
	listCols  = "thuong_hieu,ma_mau,hieu_ung,ten_mau,hex,r,g,b,c,m,y,k,tinh_trang"
	insertMax = 5000 // dòng / lệnh insert
)

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func (r *pgRepo) List(ctx context.Context, brand string) ([]*omap.Map, error) {
	if brand == "" {
		return r.db.Select(ctx, "mau_son", database.SelectOpt{Select: listCols, Order: "thuong_hieu.asc,ma_mau.asc,id.asc"})
	}
	return r.db.Select(ctx, "mau_son", database.SelectOpt{Select: listCols, Filter: database.Eq("thuong_hieu", brand),
		Order: "ma_mau.asc,id.asc"})
}

func (r *pgRepo) Brands(ctx context.Context) ([]string, error) {
	rows, err := r.db.Select(ctx, "mau_son", database.SelectOpt{Select: "thuong_hieu", Order: "thuong_hieu.asc"})
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, x := range rows {
		if b := jsval.Str(x.Val("thuong_hieu")); len(out) == 0 || out[len(out)-1] != b {
			out = append(out, b)
		}
	}
	return out, nil
}

func (r *pgRepo) Replace(ctx context.Context, brand string, rows []*omap.Map) (int, error) {
	n := 0
	err := r.db.Tx(ctx, func(ctx context.Context) error {
		if _, err := r.db.Remove(ctx, "mau_son", database.Eq("thuong_hieu", brand)); err != nil {
			return err
		}
		for i := 0; i < len(rows); i += insertMax {
			got, err := r.db.Insert(ctx, "mau_son", rows[i:min(i+insertMax, len(rows))])
			if err != nil {
				return err
			}
			n += len(got)
		}
		return nil
	})
	return n, err
}
