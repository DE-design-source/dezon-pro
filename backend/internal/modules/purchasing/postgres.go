package purchasing

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

type pgRepo struct {
	db    *database.DB
	trang int // số dòng mỗi trang của docHet; 0 = qscore.LIM (test đặt nhỏ)
}

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) InsertOrder(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblDon, row)
	return err
}

func (r *pgRepo) InsertOrderItems(ctx context.Context, rows []*omap.Map) error {
	_, err := r.db.Insert(ctx, tblDonCT, rows)
	return err
}

func (r *pgRepo) DeleteOrder(ctx context.Context, maDon any) error {
	if _, err := r.db.Remove(ctx, tblDonCT, database.Eq("ma_don", maDon)); err != nil {
		return err
	}
	_, err := r.db.Remove(ctx, tblDon, database.Eq("ma_don", maDon))
	return err
}

func (r *pgRepo) OrdersOfProject(ctx context.Context, maDA any) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblDon, database.SelectOpt{Filter: database.Eq("ma_du_an", maDA), Order: "ngay_gui.desc"})
}

func (r *pgRepo) OrderItems(ctx context.Context, maDon any) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblDonCT, database.SelectOpt{Filter: database.Eq("ma_don", maDon), Order: "sort_no.asc"})
}

func (r *pgRepo) ListOrders(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblDon, database.SelectOpt{Order: "ngay_gui.desc", Limit: 200})
}

func (r *pgRepo) OrderByCode(ctx context.Context, maDon any) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblDon, database.SelectOpt{Filter: database.Eq("ma_don", maDon), Limit: 1}))
}

func (r *pgRepo) UpdateOrderStatus(ctx context.Context, maDon any, from string, status any) (int, error) {
	upd, err := r.db.Update(ctx, tblDon, database.Eq("ma_don", maDon)+"&trang_thai=eq."+jsval.EncodeURIComponent(from),
		omap.Of("trang_thai", status))
	return len(upd), err
}

func (r *pgRepo) PatchOrder(ctx context.Context, maDon any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblDon, database.Eq("ma_don", maDon), patch)
	return err
}

func (r *pgRepo) InsertProposal(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblDeXuat, row)
	return err
}

func (r *pgRepo) InsertProposalItems(ctx context.Context, table string, rows []*omap.Map) error {
	_, err := r.db.Insert(ctx, table, rows)
	return err
}

func (r *pgRepo) ProposalsOfProject(ctx context.Context, maDA any) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblDeXuat, database.SelectOpt{Filter: database.Eq("ma_du_an", maDA), Order: "ngay_gui.desc", Limit: 300})
}

func (r *pgRepo) ProposalItems(ctx context.Context, table string, ma any) ([]*omap.Map, error) {
	return r.db.Select(ctx, table, database.SelectOpt{Filter: database.Eq("ma_de_xuat", ma), Order: "sort_no.asc"})
}

func (r *pgRepo) ListProposals(ctx context.Context, loai any) ([]*omap.Map, error) {
	filter := ""
	if jsval.Truthy(loai) {
		filter = database.Eq("loai", loai)
	}
	return r.db.Select(ctx, tblDeXuat, database.SelectOpt{Filter: filter, Order: "ngay_gui.desc", Limit: 200})
}

func (r *pgRepo) ProposalByCode(ctx context.Context, ma any) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblDeXuat, database.SelectOpt{Filter: database.Eq("ma_de_xuat", ma), Limit: 1}))
}

func (r *pgRepo) ResolveProposal(ctx context.Context, ma any, patch *omap.Map) (int, error) {
	upd, err := r.db.Update(ctx, tblDeXuat, database.Eq("ma_de_xuat", ma)+"&trang_thai=eq."+jsval.EncodeURIComponent(ttChoDuyet), patch)
	return len(upd), err
}

func (r *pgRepo) ProjectExists(ctx context.Context, maDA any) (bool, error) {
	rows, err := r.db.Select(ctx, "du_an", database.SelectOpt{Select: "ma_da", Filter: database.Eq("ma_da", maDA), Limit: 1})
	return len(rows) > 0, err
}

// docHet: mọi dòng của bảng (phạm vi công ty) theo id tăng dần, đọc từng trang tới hết.
func (r *pgRepo) docHet(ctx context.Context, table, cols, filter string) ([]*omap.Map, error) {
	n := r.trang
	if n <= 0 {
		n = qscore.LIM
	}
	out, f := []*omap.Map{}, filter
	for {
		rows, err := r.db.Select(ctx, table, database.SelectOpt{Select: cols, Filter: f, Order: "id.asc", Limit: n})
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
		if len(rows) < n {
			return out, nil
		}
		f = "id=gt." + jsval.EncodeURIComponent(rows[len(rows)-1].Val("id"))
		if filter != "" {
			f = filter + "&" + f
		}
	}
}

// docPhieu: docHet rồi sắp ngay_gui.desc, id.asc (không có ngày đứng đầu, như PostgreSQL).
func (r *pgRepo) docPhieu(ctx context.Context, table string) ([]*omap.Map, error) {
	rows, err := r.docHet(ctx, table, "*", "")
	if err != nil {
		return nil, err
	}
	type dong struct {
		m    *omap.Map
		luc  time.Time
		rong bool
	}
	ds := make([]dong, len(rows))
	for i, m := range rows {
		t, e := time.Parse(time.RFC3339Nano, jsval.S(m.Val("ngay_gui")))
		ds[i] = dong{m, t, e != nil}
	}
	slices.SortStableFunc(ds, func(a, b dong) int {
		if a.rong != b.rong {
			if a.rong {
				return -1
			}
			return 1
		}
		return b.luc.Compare(a.luc)
	})
	for i, d := range ds {
		rows[i] = d.m
	}
	return rows, nil
}

// docDong: docHet rồi sắp sort_no.asc, id.asc (không có số thứ tự đứng cuối, như PostgreSQL).
func (r *pgRepo) docDong(ctx context.Context, table string) ([]*omap.Map, error) {
	rows, err := r.docHet(ctx, table, "*", "")
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b *omap.Map) int {
		x, y := a.Val("sort_no"), b.Val("sort_no")
		if nx, ny := jsval.IsNullish(x), jsval.IsNullish(y); nx || ny {
			switch {
			case nx && ny:
				return 0
			case nx:
				return 1
			}
			return -1
		}
		return cmp.Compare(jsval.ToNumber(x), jsval.ToNumber(y))
	})
	return rows, nil
}

func (r *pgRepo) AllOrders(ctx context.Context) ([]*omap.Map, error) { return r.docPhieu(ctx, tblDon) }

func (r *pgRepo) AllProposals(ctx context.Context) ([]*omap.Map, error) {
	return r.docPhieu(ctx, tblDeXuat)
}

func (r *pgRepo) AllOrderItems(ctx context.Context) ([]*omap.Map, error) {
	return r.docDong(ctx, tblDonCT)
}

func (r *pgRepo) AllProposalItems(ctx context.Context, table string) ([]*omap.Map, error) {
	return r.docDong(ctx, table)
}

func (r *pgRepo) LinesOfProjects(ctx context.Context, maDAs []string) ([]*omap.Map, error) {
	if len(maDAs) == 0 {
		return nil, nil
	}
	parts := make([]string, len(maDAs))
	for i, v := range maDAs {
		v = strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `"`, `\"`)
		parts[i] = jsval.EncodeURIComponent(`"` + v + `"`)
	}
	return r.docHet(ctx, "db_bao_gia", "id,ma_du_an,ma_sp,ten_sp,dvt,nha_cung_cap,thuong_hieu,extra",
		"ma_du_an=in.("+strings.Join(parts, ",")+")")
}

// wbQuotedIn: danh sách giá trị chữ cho bộ lọc in.(...) (cùng cách LinesOfProjects).
func wbQuotedIn(vals []string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		v = strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `"`, `\"`)
		parts[i] = jsval.EncodeURIComponent(`"` + v + `"`)
	}
	return strings.Join(parts, ",")
}

// WorkbenchPendingOrders: đơn đang Chờ duyệt, chỉ cột tối thiểu cho hàng chờ Workbench (không giá/chứng từ/ghi chú).
// projects nil = mọi dự án của công ty; projects khác nil = chỉ các mã dự án đó.
func (r *pgRepo) WorkbenchPendingOrders(ctx context.Context, projects []string, limit int) ([]*omap.Map, error) {
	if projects != nil && len(projects) == 0 {
		return []*omap.Map{}, nil
	}
	filter := database.Eq("trang_thai", ttChoDuyet)
	if projects != nil {
		filter += "&ma_du_an=in.(" + wbQuotedIn(projects) + ")"
	}
	return r.db.Select(ctx, tblDon, database.SelectOpt{
		Select: "id,ma_don,ma_du_an,trang_thai,ngay_gui", TextCols: []string{"id"}, Filter: filter,
		Order: "ngay_gui.asc.nullslast,id.asc", Limit: limit,
	})
}

// WorkbenchPendingProposals: phiếu đề xuất đang Chờ duyệt, chỉ cột tối thiểu cho hàng chờ Workbench.
func (r *pgRepo) WorkbenchPendingProposals(ctx context.Context, projects []string, limit int) ([]*omap.Map, error) {
	if projects != nil && len(projects) == 0 {
		return []*omap.Map{}, nil
	}
	filter := database.Eq("trang_thai", ttChoDuyet)
	if projects != nil {
		filter += "&ma_du_an=in.(" + wbQuotedIn(projects) + ")"
	}
	return r.db.Select(ctx, tblDeXuat, database.SelectOpt{
		Select: "id,ma_de_xuat,loai,ma_du_an,trang_thai,ngay_gui", TextCols: []string{"id"}, Filter: filter,
		Order: "ngay_gui.asc.nullslast,id.asc", Limit: limit,
	})
}
