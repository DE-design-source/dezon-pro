package marketing

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	taskCols = "id,tieu_de,trang,loai,trang_thai,han,ngay_dang,gio_dang,mo_ta,nguoi_tao,ten_nguoi_tao,ngay_tao,cap_nhat," +
		"link_bai,nguoi_dang,ten_nguoi_dang,dang_luc,hoan_thanh_luc,gio_quay,dia_diem_quay,thiet_bi_quay,ly_do_huy,nguoi_huy,ten_nguoi_huy,huy_luc"
	peopleCols  = "id,cong_viec_id,tai_khoan_id,nhan_su_id,ten,vai_tro"
	sessionCols = "id,cong_viec_id,tai_khoan_id,ten,bat_dau,ket_thuc"
	submitCols  = "id,cong_viec_id,ban,noi_dung,ghi_chu,tep,nguoi_nop,ten_nguoi_nop,ngay_nop," +
		"ket_qua,sao,ly_do_tra,nguoi_duyet,ten_nguoi_duyet,ngay_duyet"
	commentCols = "id,cong_viec_id,nguoi_gui,ten_nguoi_gui,noi_dung,goi_ten,ngay_gui"
	costCols    = "id,cong_viec_id,khoan,so_tien,nguoi_tao,ten_nguoi_tao,ngay_tao"
	eventCols   = "id,cong_viec_id,nguoi,ten_nguoi,noi_dung,ngay"
	staffCols   = "id,tai_khoan_id,ten,vi_tri,nhom,trang_thai,het_thu_viec,ngay_nghi,cap_nhat"
	salaryCols  = "id,nhan_su_id,thang,loai,so_tien"
	targetCols  = "id,loai,doi_tuong,loai_viec,thang,gia_tri"
	openOnly    = "ket_thuc=is.null"
	liveOnly    = "xoa_luc=is.null"
)

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func (r *pgRepo) Tasks(ctx context.Context, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblTask, database.SelectOpt{Select: taskCols, Filter: liveOnly, Order: "han.desc,id.desc", Limit: limit})
}

func (r *pgRepo) SourceRefs(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblTask, database.SelectOpt{Select: "ma_nguon", Filter: "ma_nguon=not.is.null"})
}

func inIDs(col string, ids []any) string {
	out := make([]string, len(ids))
	for i, x := range ids {
		out[i] = jsval.Str(x)
	}
	return col + "=in.(" + strings.Join(out, ",") + ")"
}

// between: cột thời điểm col trong [from, to).
func between(col, from, to string) string { return col + "=gte." + from + "&" + col + "=lt." + to }

func (r *pgRepo) People(ctx context.Context, taskIDs []any) ([]*omap.Map, error) {
	if len(taskIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblMember, database.SelectOpt{Select: peopleCols,
		Filter: inIDs("cong_viec_id", taskIDs), Order: "id.asc"})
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

func (r *pgRepo) RemovePeople(ctx context.Context, ids []any) error {
	_, err := r.db.Remove(ctx, tblMember, inIDs("id", ids))
	return err
}

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) GetTask(ctx context.Context, id float64, lock bool) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblTask, database.SelectOpt{Select: taskCols, Filter: database.Eq("id", id) + "&" + liveOnly, Limit: 1, Lock: lock}))
}

func (r *pgRepo) DeletedTask(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblTask, database.SelectOpt{Select: taskCols + ",xoa_luc", Filter: database.Eq("id", id) + "&xoa_luc=not.is.null",
		Limit: 1, Lock: true}))
}

func (r *pgRepo) UpdateTask(ctx context.Context, id float64, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblTask, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) Sessions(ctx context.Context, taskID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblSession, database.SelectOpt{Select: sessionCols, Filter: database.Eq("cong_viec_id", taskID),
		Order: "bat_dau.asc,id.asc"})
}

func (r *pgRepo) SessionsOf(ctx context.Context, taskIDs []any) ([]*omap.Map, error) {
	if len(taskIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblSession, database.SelectOpt{Select: sessionCols, Filter: inIDs("cong_viec_id", taskIDs), Order: "id.asc"})
}

// InsertSession: tài khoản đã có lượt đang chạy (bấm cùng lúc ở hai nơi) -> errStale, do uq_marketing_task_sessions_running.
func (r *pgRepo) InsertSession(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblSession, row)
	if database.CodeOf(err) == "23505" {
		return errStale
	}
	return err
}

func (r *pgRepo) MyRunning(ctx context.Context, userID string) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblSession, database.SelectOpt{Select: sessionCols,
		Filter: database.Eq("tai_khoan_id", userID) + "&" + openOnly, Limit: 1}))
}

func (r *pgRepo) RunningOf(ctx context.Context, userID string) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblSession, database.SelectOpt{Select: sessionCols,
		Filter: database.Eq("tai_khoan_id", userID) + "&" + openOnly, Limit: 1, Lock: true,
		NoScope: true})) // chỉ dòng của chính tài khoản: mỗi người 1 lượt đang chạy, tính cả lượt còn mở ở công ty cũ
}

func (r *pgRepo) EndRunningOf(ctx context.Context, userID, at string) error {
	_, err := r.db.Update(ctx, tblSession, database.Eq("tai_khoan_id", userID)+"&"+openOnly, omap.Of("ket_thuc", at),
		database.Opt{NoScope: true}) // chỉ dòng của chính tài khoản, như RunningOf
	return err
}

func (r *pgRepo) LockRunningIn(ctx context.Context, taskID float64) error {
	_, err := r.db.Select(ctx, tblSession, database.SelectOpt{Select: "id", Filter: database.Eq("cong_viec_id", taskID) + "&" + openOnly,
		Order: "id.asc", Lock: true})
	return err
}

func (r *pgRepo) EndRunningIn(ctx context.Context, taskID float64, userID, at string) error {
	filter := database.Eq("cong_viec_id", taskID) + "&" + openOnly
	if userID != "" {
		filter += "&" + database.Eq("tai_khoan_id", userID)
	}
	_, err := r.db.Update(ctx, tblSession, filter, omap.Of("ket_thuc", at))
	return err
}

func (r *pgRepo) allLive(ctx context.Context, filter string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblTask, database.SelectOpt{Select: taskCols, Filter: liveOnly + "&" + filter, Order: "id.asc"})
}

// postLive: việc chưa xoá cho số bài đăng (đã đăng, quá lịch, chờ đăng); buổi quay không đăng bài nên bỏ ra (Đã quay xong cũng là approved).
func (r *pgRepo) postLive(ctx context.Context, filter string) ([]*omap.Map, error) {
	return r.allLive(ctx, "loai=neq."+typeShoot+"&"+filter)
}

func (r *pgRepo) CompletedTasks(ctx context.Context, from, to string) ([]*omap.Map, error) {
	return r.allLive(ctx, between("hoan_thanh_luc", from, to))
}

func (r *pgRepo) PostedTasks(ctx context.Context, from, to string) ([]*omap.Map, error) {
	return r.postLive(ctx, between("dang_luc", from, to))
}

func (r *pgRepo) OverdueTasks(ctx context.Context, from, to string) ([]*omap.Map, error) {
	return r.postLive(ctx, "trang_thai=neq.posted&ngay_dang=gte."+from+"&ngay_dang=lte."+to)
}

func (r *pgRepo) WaitingTasks(ctx context.Context) ([]*omap.Map, error) {
	return r.postLive(ctx, "trang_thai=eq.approved")
}

func (r *pgRepo) ShootsDue(ctx context.Context, from, to string) ([]*omap.Map, error) {
	return r.allLive(ctx, "loai=eq."+typeShoot+"&han=gte."+from+"&han=lte."+to)
}

func (r *pgRepo) ClosedSessions(ctx context.Context, from, to string) ([]*omap.Map, error) {
	rows, err := r.db.Select(ctx, tblSession, database.SelectOpt{Select: sessionCols, Filter: between("bat_dau", from, to) + "&ket_thuc=not.is.null",
		Order: "id.asc"})
	if err != nil || len(rows) == 0 {
		return rows, err
	}
	ids := make([]any, len(rows))
	for i, x := range rows {
		ids[i] = x.Val("cong_viec_id")
	}
	tasks, err := r.allLive(ctx, inIDs("id", ids))
	if err != nil {
		return nil, err
	}
	ok := map[string]bool{}
	for _, t := range tasks {
		ok[jsval.Str(t.Val("id"))] = true
	}
	return slices.DeleteFunc(rows, func(x *omap.Map) bool { return !ok[jsval.Str(x.Val("cong_viec_id"))] }), nil
}

func (r *pgRepo) SubmissionsOf(ctx context.Context, taskIDs []any) ([]*omap.Map, error) {
	if len(taskIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblSubmission, database.SelectOpt{Select: "id,cong_viec_id,ban,ket_qua,sao,ngay_nop", Filter: inIDs("cong_viec_id", taskIDs),
		Order: "cong_viec_id.asc,ban.asc"})
}

func (r *pgRepo) Submissions(ctx context.Context, taskID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblSubmission, database.SelectOpt{Select: submitCols, Filter: database.Eq("cong_viec_id", taskID),
		Order: "ban.asc"})
}

func (r *pgRepo) InsertSubmission(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblSubmission, row)
	return err
}

func (r *pgRepo) ReviewSubmission(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblSubmission, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) Comments(ctx context.Context, taskID float64, limit int) ([]*omap.Map, error) {
	rows, err := r.db.Select(ctx, tblComment, database.SelectOpt{Select: commentCols, Filter: database.Eq("cong_viec_id", taskID),
		Order: "id.desc", Limit: limit})
	slices.Reverse(rows)
	return rows, err
}

func (r *pgRepo) InsertComment(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblComment, row)
	return err
}

func (r *pgRepo) Costs(ctx context.Context, taskID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblCost, database.SelectOpt{Select: costCols, Filter: database.Eq("cong_viec_id", taskID), Order: "id.asc"})
}

func (r *pgRepo) AllCosts(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblCost, database.SelectOpt{Select: costCols, Order: "id.asc"})
}

func (r *pgRepo) TasksByID(ctx context.Context, ids []any) ([]*omap.Map, error) {
	if len(ids) == 0 {
		return []*omap.Map{}, nil
	}
	return r.allLive(ctx, inIDs("id", ids))
}

func (r *pgRepo) InsertCost(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblCost, row)
	return err
}

func (r *pgRepo) RemoveCost(ctx context.Context, id any) error {
	_, err := r.db.Remove(ctx, tblCost, database.Eq("id", id))
	return err
}

func (r *pgRepo) Events(ctx context.Context, taskID float64, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblEvent, database.SelectOpt{Select: eventCols, Filter: database.Eq("cong_viec_id", taskID),
		Order: "id.desc", Limit: limit})
}

func (r *pgRepo) InsertEvents(ctx context.Context, rows []*omap.Map) error {
	_, err := r.db.Insert(ctx, tblEvent, rows)
	return err
}

func (r *pgRepo) Pages(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblPage, database.SelectOpt{Select: "id,khoa,ten,nhom,ma", Order: "id.asc"})
}

func (r *pgRepo) Types(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblType, database.SelectOpt{Select: "id,khoa,ten,diem", Order: "id.asc"})
}

func (r *pgRepo) InsertPage(ctx context.Context, row *omap.Map) error {
	return r.insertNew(ctx, tblPage, row)
}

func (r *pgRepo) InsertType(ctx context.Context, row *omap.Map) error {
	return r.insertNew(ctx, tblType, row)
}

func (r *pgRepo) insertNew(ctx context.Context, table string, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, table, row)
	if database.CodeOf(err) == "23505" {
		return errTaken
	}
	return err
}

func (r *pgRepo) Staff(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblStaff, database.SelectOpt{Select: staffCols, Order: "id.asc"})
}

func (r *pgRepo) LockStaff(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblStaff, database.SelectOpt{Select: staffCols, Filter: database.Eq("id", id), Limit: 1, Lock: true}))
}

func (r *pgRepo) InsertStaff(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	rows, err := r.db.InsertOne(ctx, tblStaff, row)
	if database.CodeOf(err) == "23505" {
		return nil, errTaken
	}
	return first(rows, err)
}

func (r *pgRepo) UpdateStaff(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	rows, err := r.db.Update(ctx, tblStaff, database.Eq("id", id), patch)
	if database.CodeOf(err) == "23505" {
		return nil, errTaken
	}
	return first(rows, err)
}

func (r *pgRepo) Salaries(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblSalary, database.SelectOpt{Select: salaryCols, Order: "id.asc"})
}

func (r *pgRepo) SalariesOf(ctx context.Context, staffID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblSalary, database.SelectOpt{Select: salaryCols, Filter: database.Eq("nhan_su_id", staffID), Order: "id.asc"})
}

func (r *pgRepo) InsertSalary(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblSalary, row)
	return err
}

func (r *pgRepo) UpdateSalary(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblSalary, database.Eq("id", id), patch)
	return err
}

const adsKPICols = "id,nhan_su_id,thang,lead_toi_thieu,lead_moc,thuong_moc,luy_tien_tu,he_so_1,he_so_2,trang"

func (r *pgRepo) AdsKPIs(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblAdsKPI, database.SelectOpt{Select: adsKPICols, Order: "id.asc"})
}

func (r *pgRepo) AdsKPIsOf(ctx context.Context, staffID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblAdsKPI, database.SelectOpt{Select: adsKPICols, Filter: database.Eq("nhan_su_id", staffID), Order: "id.asc"})
}

func (r *pgRepo) InsertAdsKPI(ctx context.Context, row *omap.Map) error {
	return r.insertNew(ctx, tblAdsKPI, row)
}

func (r *pgRepo) UpdateAdsKPI(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblAdsKPI, database.Eq("id", id), patch)
	return err
}

const noAccount = "tai_khoan_id=is.null"

func (r *pgRepo) UnlinkedPeople(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblMember, database.SelectOpt{Select: peopleCols, Filter: noAccount, Order: "id.asc"})
}

func (r *pgRepo) UnlinkedSessions(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblSession, database.SelectOpt{Select: sessionCols, Filter: noAccount, Order: "id.asc"})
}

func (r *pgRepo) UpdatePerson(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblMember, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) UpdateSession(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblSession, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) RemoveStaff(ctx context.Context, id float64) error {
	_, err := r.db.Remove(ctx, tblStaff, database.Eq("id", id))
	return err
}

func (r *pgRepo) Targets(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblTarget, database.SelectOpt{Select: targetCols, Order: "thang.asc,id.asc"})
}

func (r *pgRepo) LockTargets(ctx context.Context, kind, subject, typ string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblTarget, database.SelectOpt{Select: targetCols, Order: "thang.asc,id.asc", Lock: true,
		Filter: database.Eq("loai", kind) + "&" + database.Eq("doi_tuong", subject) + "&" + database.Eq("loai_viec", typ)})
}

func (r *pgRepo) InsertTarget(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, tblTarget, row)
	if database.CodeOf(err) == "23505" {
		return errTaken
	}
	return err
}

func (r *pgRepo) UpdateTarget(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblTarget, database.Eq("id", id), patch)
	return err
}

const writerCols = "id,nhom,tai_khoan_id"

func (r *pgRepo) Writers(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblWriter, database.SelectOpt{Select: writerCols, Order: "id.asc"})
}

func (r *pgRepo) LockWriter(ctx context.Context, team string) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblWriter, database.SelectOpt{Select: writerCols, Filter: database.Eq("nhom", team), Limit: 1, Lock: true}))
}

func (r *pgRepo) InsertWriter(ctx context.Context, row *omap.Map) error {
	return r.insertNew(ctx, tblWriter, row)
}

func (r *pgRepo) UpdateWriter(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblWriter, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) RemoveWriter(ctx context.Context, id any) error {
	_, err := r.db.Remove(ctx, tblWriter, database.Eq("id", id))
	return err
}

const (
	itemCols    = "id,loai,bo_tu_thang,cap_nhat"
	itemVerCols = "id,vat_dung_id,thang,ten,gia,so_luong,so_nam,dung_quay,chu_ky"
	hourCols    = "id,loai_viec,so_gio"
)

func (r *pgRepo) Items(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblItem, database.SelectOpt{Select: itemCols, Order: "id.asc"})
}

func (r *pgRepo) LockItem(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblItem, database.SelectOpt{Select: itemCols, Filter: database.Eq("id", id), Limit: 1, Lock: true}))
}

func (r *pgRepo) InsertItem(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, tblItem, row))
}

func (r *pgRepo) UpdateItem(ctx context.Context, id float64, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblItem, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) ItemVersions(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblItemVer, database.SelectOpt{Select: itemVerCols, Order: "id.asc"})
}

func (r *pgRepo) ItemVersionsOf(ctx context.Context, itemID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblItemVer, database.SelectOpt{Select: itemVerCols, Filter: database.Eq("vat_dung_id", itemID), Order: "id.asc"})
}

func (r *pgRepo) InsertItemVersion(ctx context.Context, row *omap.Map) error {
	return r.insertNew(ctx, tblItemVer, row)
}

func (r *pgRepo) UpdateItemVersion(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblItemVer, database.Eq("id", id), patch)
	return err
}

func (r *pgRepo) Hours(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblHour, database.SelectOpt{Select: hourCols, Order: "id.asc"})
}

func (r *pgRepo) LockHour(ctx context.Context, typ string) (*omap.Map, error) {
	return first(r.db.Select(ctx, tblHour, database.SelectOpt{Select: hourCols, Filter: database.Eq("loai_viec", typ), Limit: 1, Lock: true}))
}

func (r *pgRepo) InsertHour(ctx context.Context, row *omap.Map) error {
	return r.insertNew(ctx, tblHour, row)
}

func (r *pgRepo) UpdateHour(ctx context.Context, id any, patch *omap.Map) error {
	_, err := r.db.Update(ctx, tblHour, database.Eq("id", id), patch)
	return err
}

// Users: users thuộc TenantTables nên tự lọc theo công ty đang làm việc.
func (r *pgRepo) Users(ctx context.Context, activeOnly bool) ([]*omap.Map, error) {
	filter := ""
	if activeOnly {
		filter = database.Eq("active", true)
	}
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten,phong_ban,role,active", Filter: filter,
		Order: "ho_ten.asc,username.asc", Limit: 5000})
}
