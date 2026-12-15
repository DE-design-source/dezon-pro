package delivery

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// Repository: truy cập dữ liệu. Mọi bảng tk_* nằm trong TenantTables nên tự lọc theo công ty (bảng con xét qua tk_du_an).
// Hàm theo bảng con (Children / Get / Insert / Update / Remove) luôn lọc thêm du_an_id: dòng phải thuộc đúng dự án.
type Repository interface {
	ListProjects(ctx context.Context, kind string) ([]*omap.Map, error)
	GetProject(ctx context.Context, id float64) (*omap.Map, error)
	ProjectOfLead(ctx context.Context, leadID any, kind string) (*omap.Map, error)
	ProjectsOfLead(ctx context.Context, leadID any) ([]*omap.Map, error)
	InsertProject(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateProject(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	TaskProgress(ctx context.Context, projectIDs []any) ([]*omap.Map, error)
	MembersOf(ctx context.Context, projectIDs []any) ([]*omap.Map, error)
	Children(ctx context.Context, table string, project float64, order string) ([]*omap.Map, error)
	Get(ctx context.Context, table string, project, item float64) (*omap.Map, error)
	Insert(ctx context.Context, table string, row *omap.Map) (*omap.Map, error)
	Update(ctx context.Context, table string, project, item float64, patch *omap.Map) (*omap.Map, error)
	// Remove: table "tk_du_an" xoá chính dự án (item bỏ qua); bảng con xoá dòng item của dự án.
	Remove(ctx context.Context, table string, project, item float64) (int, error)
	// CalendarTasks: công việc của các dự án ids hạn trong [from, to] hoặc hạn trước from mà chưa xong (tab Nhiệm vụ của Lịch).
	CalendarTasks(ctx context.Context, ids []any, from, to string) ([]*omap.Map, error)
	// TaskByID: công việc theo id (lọc công ty qua dự án cha), không thấy = nil.
	TaskByID(ctx context.Context, id float64) (*omap.Map, error)
	// PurchaseTasks: công việc có đơn mua hàng của các dự án (chỉ cột cần), đọc hết, theo id.
	PurchaseTasks(ctx context.Context, projectIDs []any) ([]*omap.Map, error)
	// PhaseOrders: id + thứ tự giai đoạn của các dự án, đọc hết, theo id.
	PhaseOrders(ctx context.Context, projectIDs []any) ([]*omap.Map, error)
	// UserNames: họ tên + tên đăng nhập của tài khoản uid (để so với danh sách phụ trách), không thấy = nil.
	UserNames(ctx context.Context, uid any) (*omap.Map, error)
}

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func of(project, item float64) string {
	return database.Eq("du_an_id", project) + "&" + database.Eq("id", item)
}

func (r *pgRepo) ListProjects(ctx context.Context, kind string) ([]*omap.Map, error) {
	// dự án đang ẩn (khách Kinh doanh rời giai đoạn bàn giao) không hiện ở danh sách
	return r.db.Select(ctx, "tk_du_an", database.SelectOpt{Filter: database.Eq("loai", kind) + "&tach_khach_hang=is.false", Order: "ngay_tao.desc", Limit: 5000})
}

func (r *pgRepo) GetProject(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "tk_du_an", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) ProjectOfLead(ctx context.Context, leadID any, kind string) (*omap.Map, error) {
	return first(r.db.Select(ctx, "tk_du_an", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID) + "&" + database.Eq("loai", kind), Limit: 1}))
}

func (r *pgRepo) ProjectsOfLead(ctx context.Context, leadID any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "tk_du_an", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Limit: 10})
}

func (r *pgRepo) InsertProject(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "tk_du_an", row))
}

func (r *pgRepo) UpdateProject(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "tk_du_an", database.Eq("id", id), patch))
}

func inIDs(ids []any) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = jsval.Str(id)
	}
	return "du_an_id=in.(" + strings.Join(s, ",") + ")"
}

func (r *pgRepo) TaskProgress(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "tk_cong_viec", database.SelectOpt{Select: "du_an_id,tien_do,cot_moc,loai_tien", Filter: inIDs(ids), Limit: 100000})
}

func (r *pgRepo) MembersOf(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "tk_thanh_vien", database.SelectOpt{Filter: inIDs(ids), Order: "id.asc", Limit: 100000})
}

func (r *pgRepo) Children(ctx context.Context, table string, project float64, order string) ([]*omap.Map, error) {
	return r.db.Select(ctx, table, database.SelectOpt{Filter: database.Eq("du_an_id", project), Order: order, Limit: 20000})
}

func (r *pgRepo) Get(ctx context.Context, table string, project, item float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, table, database.SelectOpt{Filter: of(project, item), Limit: 1}))
}

func (r *pgRepo) Insert(ctx context.Context, table string, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, table, row))
}

func (r *pgRepo) Update(ctx context.Context, table string, project, item float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, table, of(project, item), patch))
}

func (r *pgRepo) Remove(ctx context.Context, table string, project, item float64) (int, error) {
	f := of(project, item)
	if table == "tk_du_an" {
		f = database.Eq("id", project)
	}
	rows, err := r.db.Remove(ctx, table, f)
	return len(rows), err
}

func (r *pgRepo) CalendarTasks(ctx context.Context, ids []any, from, to string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "tk_cong_viec", database.SelectOpt{Select: "id,du_an_id,ten,ket_thuc,tien_do,phu_trach,mo_ta",
		Filter: inIDs(ids) + "&ket_thuc=lte." + to + "&or=(ket_thuc.gte." + from + ",tien_do.lt.100,tien_do.is.null)",
		Order:  "ket_thuc.asc,id.asc", Limit: 20000})
}

func (r *pgRepo) TaskByID(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "tk_cong_viec", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

// readAll: đọc hết bảng theo trang size dòng, nối bằng id (không cắt khi vượt trần một lần đọc).
func readAll(size int, read func(after string, limit int) ([]*omap.Map, error)) ([]*omap.Map, error) {
	out, after := []*omap.Map{}, ""
	for {
		rows, err := read(after, size)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
		if len(rows) < size {
			return out, nil
		}
		after = "&id=gt." + jsval.Str(rows[len(rows)-1].Val("id"))
	}
}

func (r *pgRepo) PurchaseTasks(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return readAll(qscore.LIM, func(after string, limit int) ([]*omap.Map, error) {
		return r.db.Select(ctx, "tk_cong_viec", database.SelectOpt{Select: "id,du_an_id,giai_doan_id,ten,thu_tu,don_mua,quy_trinh_mua",
			Filter: inIDs(ids) + "&don_mua=neq.[]" + after, Order: "id.asc", Limit: limit})
	})
}

func (r *pgRepo) PhaseOrders(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return readAll(qscore.LIM, func(after string, limit int) ([]*omap.Map, error) {
		return r.db.Select(ctx, "tk_giai_doan", database.SelectOpt{Select: "id,thu_tu", Filter: inIDs(ids) + after, Order: "id.asc", Limit: limit})
	})
}

func (r *pgRepo) UserNames(ctx context.Context, uid any) (*omap.Map, error) {
	return first(r.db.Select(ctx, "users", database.SelectOpt{Select: "ho_ten,username", Filter: database.Eq("id", uid), Limit: 1}))
}
