package it

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Repository: truy cập dữ liệu. it_yeu_cau / it_thiet_bi / users nằm trong TenantTables nên mọi lệnh tự lọc theo công ty
// của phiên (chèn dòng mới tự gắn cong_ty_id).
type Repository interface {
	ListTickets(ctx context.Context, createdBy any) ([]*omap.Map, error)              // createdBy nil = mọi yêu cầu của công ty
	ListAssignedTickets(ctx context.Context, username string) ([]*omap.Map, error)    // tên đăng nhập có trong vai trò
	ListTicketsByRequester(ctx context.Context, username string) ([]*omap.Map, error) // yêu cầu cũ có nguoi_yeu_cau_tk = username
	GetTicket(ctx context.Context, id float64) (*omap.Map, error)
	InsertTicket(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateTicket(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteTicket(ctx context.Context, id float64) (int, error)
	ListAssets(ctx context.Context) ([]*omap.Map, error)
	InsertAsset(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateAsset(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteAsset(ctx context.Context, id float64) (int, error)
	ListStaff(ctx context.Context) ([]*omap.Map, error)
	ListComments(ctx context.Context, ticketID float64) ([]*omap.Map, error) // cũ trước
	InsertComment(ctx context.Context, row *omap.Map) (*omap.Map, error)
	// đổi tên đăng nhập (service_username_rename.go)
	ScanTicketUsers(ctx context.Context) ([]*omap.Map, error)               // id, vai_tro của mọi yêu cầu trong công ty
	RenameRequester(ctx context.Context, oldName, newName string) error     // it_yeu_cau.nguoi_yeu_cau_tk
	RenameCreator(ctx context.Context, oldName, newName string) error       // it_yeu_cau.tk_nguoi_tao (snapshot)
	RenameCommentAuthor(ctx context.Context, oldName, newName string) error // it_binh_luan.tk_nguoi_viet
}

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) ListTickets(ctx context.Context, createdBy any) ([]*omap.Map, error) {
	o := database.SelectOpt{Order: "id.desc", Limit: 2000}
	if createdBy != nil {
		o.Filter = database.Eq("nguoi_tao", createdBy)
	}
	return r.db.Select(ctx, "it_yeu_cau", o)
}

// ListAssignedTickets: tầng database chưa có toán tử chứa jsonb (cs.) và like không chạy trên cột jsonb, nên quét nhẹ
// id + vai_tro của mọi yêu cầu trong công ty (không giới hạn số dòng), chọn id có username, rồi mới đọc đủ cột các yêu cầu đó.
func (r *pgRepo) ListAssignedTickets(ctx context.Context, username string) ([]*omap.Map, error) {
	if username == "" {
		return nil, nil
	}
	scan, err := r.db.Select(ctx, "it_yeu_cau", database.SelectOpt{Select: "id,vai_tro", Order: "id.desc"})
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, row := range scan {
		for _, u := range roleUsers(row) {
			if u == username {
				ids = append(ids, jsval.Str(row.Val("id")))
				break
			}
		}
		if len(ids) == 2000 {
			break
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	return r.db.Select(ctx, "it_yeu_cau", database.SelectOpt{Filter: "id=in.(" + strings.Join(ids, ",") + ")", Order: "id.desc"})
}

// ListTicketsByRequester: yêu cầu cũ chọn người yêu cầu là tài khoản này (requester_username), không cần nằm trong vai trò.
func (r *pgRepo) ListTicketsByRequester(ctx context.Context, username string) ([]*omap.Map, error) {
	if username == "" {
		return nil, nil
	}
	return r.db.Select(ctx, "it_yeu_cau", database.SelectOpt{Filter: database.Eq("nguoi_yeu_cau_tk", username), Order: "id.desc", Limit: 2000})
}

func (r *pgRepo) GetTicket(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "it_yeu_cau", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) InsertTicket(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "it_yeu_cau", row))
}

func (r *pgRepo) UpdateTicket(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "it_yeu_cau", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteTicket(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "it_yeu_cau", database.Eq("id", id))
	return len(rows), err
}

func (r *pgRepo) ListAssets(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "it_thiet_bi", database.SelectOpt{Order: "id.asc", Limit: 5000})
}

func (r *pgRepo) InsertAsset(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "it_thiet_bi", row))
}

func (r *pgRepo) UpdateAsset(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "it_thiet_bi", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteAsset(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "it_thiet_bi", database.Eq("id", id))
	return len(rows), err
}

// ListStaff: tài khoản đang hoạt động của công ty (chọn người yêu cầu / người liên quan, gửi thông báo).
func (r *pgRepo) ListStaff(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten,phong_ban,role,perms", Filter: database.Eq("active", true), Order: "username.asc", Limit: 1000})
}

func (r *pgRepo) ListComments(ctx context.Context, ticketID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "it_binh_luan", database.SelectOpt{Filter: database.Eq("yeu_cau_id", ticketID), Order: "id.asc"})
}

func (r *pgRepo) InsertComment(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "it_binh_luan", row))
}
