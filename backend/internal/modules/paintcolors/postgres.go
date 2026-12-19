package paintcolors

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Repository: truy cập dữ liệu. mau_son nằm trong TenantTables nên mọi lệnh tự lọc theo công ty của phiên
// (chèn dòng mới tự gắn cong_ty_id).
type Repository interface {
	List(ctx context.Context, brand string) ([]*omap.Map, error) // brand "" = mọi hãng
	Brands(ctx context.Context) ([]string, error)                // tên hãng không trùng, xếp theo chữ cái
	// SharedID: id công ty chính (chủ Kho SP Dezon) khi công ty đang đăng nhập bật dung_sp_dezon; không thì nil.
	SharedID(ctx context.Context) (any, error)
	// ListOf / BrandsOf: như List / Brands nhưng đọc bảng màu của công ty ct (kho chung Dezon, chỉ đọc).
	ListOf(ctx context.Context, ct any, brand string) ([]*omap.Map, error)
	BrandsOf(ctx context.Context, ct any) ([]string, error)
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
	return r.list(ctx, nil, brand)
}

func (r *pgRepo) Brands(ctx context.Context) ([]string, error) { return r.brands(ctx, nil) }

func (r *pgRepo) ListOf(ctx context.Context, ct any, brand string) ([]*omap.Map, error) {
	return r.list(ctx, ct, brand)
}

func (r *pgRepo) BrandsOf(ctx context.Context, ct any) ([]string, error) { return r.brands(ctx, ct) }

// opt: ct nil = công ty của phiên (tự lọc); ct khác nil = NoScope + lọc tường minh cong_ty_id (bảng màu chung của công ty
// chính, đọc xuyên công ty có chủ đích, chỉ khi SharedID cho phép).
func opt(ct any, filter string) database.SelectOpt {
	if ct == nil {
		return database.SelectOpt{Filter: filter}
	}
	f := database.Eq("cong_ty_id", ct)
	if filter != "" {
		f += "&" + filter
	}
	return database.SelectOpt{Filter: f, NoScope: true}
}

func (r *pgRepo) list(ctx context.Context, ct any, brand string) ([]*omap.Map, error) {
	o := opt(ct, "")
	o.Order = "thuong_hieu.asc,ma_mau.asc,id.asc"
	if brand != "" {
		o = opt(ct, database.Eq("thuong_hieu", brand))
		o.Order = "ma_mau.asc,id.asc"
	}
	o.Select = listCols
	return r.db.Select(ctx, "mau_son", o)
}

func (r *pgRepo) brands(ctx context.Context, ct any) ([]string, error) {
	o := opt(ct, "")
	o.Select, o.Order = "thuong_hieu", "thuong_hieu.asc"
	rows, err := r.db.Select(ctx, "mau_son", o)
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

// SharedID: cùng luật materials.spChungID (Kho SP Dezon): công ty bật dung_sp_dezon và không phải công ty chính.
func (r *pgRepo) SharedID(ctx context.Context) (any, error) {
	t := tenant.TenantID(ctx)
	if !jsval.Truthy(t) {
		return nil, nil
	}
	// NoScope: cong_ty không thuộc TenantTables theo nghĩa lọc phiên; đọc đúng 1 dòng theo id công ty của phiên
	me, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "dung_sp_dezon", Filter: database.Eq("id", t), Limit: 1, NoScope: true})
	if err != nil || len(me) == 0 || me[0].Val("dung_sp_dezon") != true {
		return nil, err
	}
	// NoScope: công ty chính là công ty khác công ty đang đăng nhập (kho chung xuyên công ty), lọc tường minh theo cờ
	dz, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(dz) == 0 || jsval.ToString(dz[0].Val("id")) == jsval.ToString(t) {
		return nil, err
	}
	return dz[0].Val("id"), nil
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
