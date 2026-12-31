package requests

import (
	"context"
	"encoding/json"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	policyCols = "id,loai,bat,cac_buoc,phien_ban,nguoi_cap_nhat,ngay_tao,cap_nhat"
	subCols    = "id,loai,nguoi_gui,ten_nguoi_gui,tieu_de,ly_do,trang_thai,phien_ban,phien_ban_chinh_sach,ngay_tao,cap_nhat,xu_ly_luc"
	idemCols   = "id,nguoi_gui,khoa,dau_van_tay,don_id,ngay_tao"
	stepCols   = "id,don_id,buoc_so,nhan,trang_thai,nguoi_duyet,nguoi_gui,ngay_tao_don,nguoi_quyet_dinh,ten_nguoi_quyet_dinh,quyet_dinh_luc,ghi_chu"
	eventCols  = "id,don_id,su_kien,buoc_so,nguoi_thuc_hien,ten_nguoi_thuc_hien,ghi_chu,thoi_diem"
)

type pgRepo struct{ db *database.DB }

func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func inIDs(col string, ids []string) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = id
	}
	return col + "=in.(" + strings.Join(parts, ",") + ")"
}

func (r *pgRepo) Tx(ctx context.Context, fn func(context.Context) error) error {
	return r.db.Tx(ctx, fn)
}

func (r *pgRepo) GetPolicy(ctx context.Context, requestType string, lock bool) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblPolicy, database.SelectOpt{
		Select: policyCols, Filter: database.Eq("loai", requestType), Limit: 1, Lock: lock, TextCols: []string{"id"},
	}))
}

func (r *pgRepo) ListPolicies(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblPolicy, database.SelectOpt{
		Select: policyCols, Order: "loai.asc", TextCols: []string{"id"},
	})
}

func (r *pgRepo) InsertPolicy(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	rows, err := r.db.InsertOne(ctx, tblPolicy, row, database.Opt{TextCols: []string{"id"}})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) UpdatePolicy(ctx context.Context, id string, version int64, patch *omap.Map) (*omap.Map, error) {
	rows, err := r.db.Update(ctx, tblPolicy,
		database.Eq("id", id)+"&"+database.Eq("phien_ban", version),
		patch, database.Opt{TextCols: []string{"id"}})
	return first(rows, err)
}

const accountCols = "id,username,ho_ten,active,phong_ban,role,perms,cong_ty_id,vai_tro_id"

func (r *pgRepo) ListActiveAccounts(ctx context.Context, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{
		Select: accountCols, Filter: "active=is.true", Order: "username.asc", Limit: limit,
	})
}

func (r *pgRepo) ActiveUsersByIDs(ctx context.Context, ids []string) ([]*omap.Map, error) {
	if len(ids) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, "users", database.SelectOpt{
		Select: accountCols,
		Filter: inIDs("id", ids) + "&active=is.true",
		Limit:  len(ids),
	})
}

func (r *pgRepo) UserInTenant(ctx context.Context, id string) (*omap.Map, error) {
	return first(r.db.Select(ctx, "users", database.SelectOpt{
		Select: accountCols,
		Filter: database.Eq("id", id) + "&active=is.true",
		Limit:  1,
	}))
}

// UserByIDForActor: tra tài khoản của chính actor đang đăng nhập (kể cả super đang xem công ty khác)
// để lấy tên hiển thị; khóa id lấy từ phiên, không lấy từ body. NoScope cần điều kiện id tường minh.
func (r *pgRepo) UserByIDForActor(ctx context.Context, id string) (*omap.Map, error) {
	return first(r.db.Select(ctx, "users", database.SelectOpt{
		Select:  "id,username,ho_ten,active",
		Filter:  database.Eq("id", id),
		Limit:   1,
		NoScope: true, // chỉ đọc đúng dòng của tài khoản đang đăng nhập; id lấy từ phiên
	}))
}

func (r *pgRepo) FindIdempotency(ctx context.Context, actorID, key string) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblIdempotency, database.SelectOpt{
		Select: idemCols,
		Filter: database.Eq("nguoi_gui", actorID) + "&" + database.Eq("khoa", key),
		Limit:  1, TextCols: []string{"id", "don_id"},
	}))
}

func (r *pgRepo) InsertIdempotency(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblIdempotency, row, database.Opt{TextCols: []string{"id", "don_id"}})
	return err
}

func (r *pgRepo) InsertSubmission(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	rows, err := r.db.InsertOne(ctx, tblSubmission, row, database.Opt{TextCols: []string{"id"}})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) FindSubmission(ctx context.Context, id string, lock bool) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblSubmission, database.SelectOpt{
		Select: subCols, Filter: database.Eq("id", id), Limit: 1, Lock: lock, TextCols: []string{"id"},
	}))
}

func (r *pgRepo) FindAdvanceForRequester(ctx context.Context, requesterID, advanceID string) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblSubmission, database.SelectOpt{
		Select: "id",
		Filter: database.Eq("id", advanceID) + "&" + database.Eq("nguoi_gui", requesterID) + "&" + database.Eq("loai", TypeAdvance),
		Limit:  1, TextCols: []string{"id"},
	}))
}

func cursorFilter(createdCol, idCol string, after *requestCursorPos) string {
	if after == nil {
		return ""
	}
	ts := jsval.EncodeURIComponent(after.CreatedAt)
	id := jsval.EncodeURIComponent(after.ID)
	return "&or=(" + createdCol + ".lt." + ts + ",and(" + createdCol + ".eq." + ts + "," + idCol + ".lt." + id + "))"
}

func (r *pgRepo) ListMine(ctx context.Context, company, user, status string, limit int, after *requestCursorPos) ([]*omap.Map, error) {
	filter := database.Eq("cong_ty_id", company) + "&" + database.Eq("nguoi_gui", user)
	if status != "" && status != "all" {
		filter += "&" + database.Eq("trang_thai", status)
	}
	filter += cursorFilter("ngay_tao", "id", after)
	return r.db.Select(ctx, tblSubmission, database.SelectOpt{
		Select: subCols, Filter: filter, Order: "ngay_tao.desc,id.desc", Limit: limit, TextCols: []string{"id"},
	})
}

func (r *pgRepo) UpdateSubmission(ctx context.Context, id string, version int64, patch *omap.Map) (*omap.Map, error) {
	rows, err := r.db.Update(ctx, tblSubmission,
		database.Eq("id", id)+"&"+database.Eq("phien_ban", version),
		patch, database.Opt{TextCols: []string{"id"}})
	return first(rows, err)
}

func (r *pgRepo) InsertDetail(ctx context.Context, requestType string, row *omap.Map) error {
	d, ok := detailByType[requestType]
	if !ok {
		return badInput("Loại đơn không hợp lệ")
	}
	_, err := r.db.InsertOne(ctx, d.table, row)
	return err
}

func (r *pgRepo) FindDetail(ctx context.Context, requestType, requestID string) (*omap.Map, error) {
	d, ok := detailByType[requestType]
	if !ok {
		return nil, badInput("Loại đơn không hợp lệ")
	}
	textCols := append([]string{}, d.amount...)
	if requestType == TypeReimbursement {
		textCols = append(textCols, "don_tam_ung_id")
	}
	return first(r.db.Select(ctx, d.table, database.SelectOpt{
		Select: d.cols, Filter: database.Eq("don_id", requestID), Limit: 1, TextCols: textCols,
	}))
}

func (r *pgRepo) InsertSteps(ctx context.Context, rows []*omap.Map) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := r.db.Insert(ctx, tblStep, rows, database.Opt{TextCols: []string{"id", "don_id"}})
	return err
}

func (r *pgRepo) ListSteps(ctx context.Context, requestID string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblStep, database.SelectOpt{
		Select: stepCols, Filter: database.Eq("don_id", requestID), Order: "buoc_so.asc", TextCols: []string{"id", "don_id"},
	})
}

func (r *pgRepo) UpdateStep(ctx context.Context, id string, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblStep, database.Eq("id", id), patch, database.Opt{TextCols: []string{"id", "don_id"}})
	return err
}

func (r *pgRepo) FindInboxSteps(ctx context.Context, actorID string, limit int, after *requestCursorPos) ([]*omap.Map, error) {
	who, err := json.Marshal([]map[string]string{{"id": actorID}})
	if err != nil {
		return nil, err
	}
	filter := "trang_thai=eq.active&nguoi_gui=neq." + jsval.EncodeURIComponent(actorID)
	filter += "&nguoi_duyet=cs." + jsval.EncodeURIComponent(string(who))
	filter += cursorFilter("ngay_tao_don", "don_id", after)
	return r.db.Select(ctx, tblStep, database.SelectOpt{
		Select: stepCols, Filter: filter, Order: "ngay_tao_don.desc,don_id.desc,id.asc",
		Limit: limit, TextCols: []string{"id", "don_id"},
	})
}

func (r *pgRepo) FindSubmissionsByIDs(ctx context.Context, ids []string) ([]*omap.Map, error) {
	if len(ids) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblSubmission, database.SelectOpt{
		Select: subCols, Filter: inIDs("id", ids), Order: "ngay_tao.desc,id.desc",
		TextCols: []string{"id"},
	})
}

func (r *pgRepo) InsertEvent(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblEvent, row, database.Opt{TextCols: []string{"id", "don_id"}})
	return err
}

func (r *pgRepo) ListEvents(ctx context.Context, requestID string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblEvent, database.SelectOpt{
		Select: eventCols, Filter: database.Eq("don_id", requestID), Order: "thoi_diem.asc,id.asc", TextCols: []string{"id", "don_id"},
	})
}
