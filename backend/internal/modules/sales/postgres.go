package sales

import (
	"context"
	"errors"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Repository: truy cập dữ liệu. kd_khach_hang / kd_cham_soc (+ 4 bảng con của 0053) nằm trong TenantTables nên mọi lệnh tự lọc theo công ty
// (bảng con kd_cham_soc xét qua dòng cha).
type Repository interface {
	ListLeads(ctx context.Context) ([]*omap.Map, error)
	GetLead(ctx context.Context, id float64) (*omap.Map, error)
	InsertLead(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateLead(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteLead(ctx context.Context, id float64) (int, error)
	ListActivities(ctx context.Context, leadID float64) ([]*omap.Map, error)
	InsertActivity(ctx context.Context, row *omap.Map) (*omap.Map, error)
	GetActivity(ctx context.Context, id float64) (*omap.Map, error)
	DeleteActivity(ctx context.Context, id float64) (int, error)
	ListStaff(ctx context.Context) ([]*omap.Map, error)
	// LeadsCreated: {nguon, ngay_tao, giai_doan} của mọi khách tạo trong [from, to), không giới hạn số dòng.
	LeadsCreated(ctx context.Context, from, to string) ([]*omap.Map, error)

	// trang khách hàng dạng dashboard (migration 0053): kd_cham_diem, kd_lich_hen, kd_nhiem_vu_kh, kd_goi_y - bảng con,
	// công ty xét qua dòng cha kd_khach_hang nên đọc / sửa theo id cũng không ra khỏi công ty
	GetScore(ctx context.Context, leadID float64) (*omap.Map, error)
	InsertScore(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateScore(ctx context.Context, leadID float64, patch *omap.Map) (*omap.Map, error)
	ListAppointments(ctx context.Context, leadID float64) ([]*omap.Map, error)
	GetAppointment(ctx context.Context, id float64) (*omap.Map, error)
	InsertAppointment(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateAppointment(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteAppointment(ctx context.Context, id float64) (int, error)
	ListTasks(ctx context.Context, leadID float64) ([]*omap.Map, error)
	GetTask(ctx context.Context, id float64) (*omap.Map, error)
	InsertTask(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateTask(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	DeleteTask(ctx context.Context, id float64) (int, error)
	LatestInsight(ctx context.Context, leadID float64) (*omap.Map, error)
	InsertInsight(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateInsight(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	PruneInsights(ctx context.Context, leadID float64, keep int) error

	// hội thoại ghi lại (migration 0055): kd_ghi_am - bảng con, công ty xét qua dòng cha kd_khach_hang. UpdateActivity: sửa
	// 1 lần chăm sóc theo id (nội dung lấy từ lời thoại). UpdateRecordingIf: chỉ sửa khi dòng còn processing với đúng mốc
	// cap_nhat = stamp (lượt AI chạy nền không ghi đè sửa tay / lượt mới hơn); không khớp -> nil.
	ListRecordings(ctx context.Context, leadID float64) ([]*omap.Map, error)
	GetRecording(ctx context.Context, id float64) (*omap.Map, error)
	InsertRecording(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateRecording(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)
	UpdateRecordingIf(ctx context.Context, id float64, stamp string, patch *omap.Map) (*omap.Map, error)
	DeleteRecording(ctx context.Context, id float64) (int, error)
	RecordingAudio(ctx context.Context, leadID float64) ([]string, error) // đường dẫn file ghi âm của mọi hội thoại của khách
	UpdateActivity(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)

	// gợi ý của AI khi Live (migration 0061): kd_goi_y_live - bảng con, mỗi lượt 1 dòng
	ListLiveSuggestions(ctx context.Context, leadID float64, limit int) ([]*omap.Map, error)
	InsertLiveSuggestion(ctx context.Context, row *omap.Map) (*omap.Map, error)

	// đổi tên người phụ trách theo họ tên mới của tài khoản (service_rename.go): mọi dòng của công ty đang làm việc,
	// chỉ các cột chứa tên người; ids rỗng = mọi dòng (không khoá), có ids = chỉ các dòng đó và KHOÁ chúng (FOR UPDATE, gọi trong Tx).
	// Accounts gồm cả tài khoản đã khoá (để nhận ra tên trùng)
	LeadPeople(ctx context.Context, ids []float64) ([]*omap.Map, error)
	TaskPeople(ctx context.Context, ids []float64) ([]*omap.Map, error)
	AppointmentPeople(ctx context.Context, ids []float64) ([]*omap.Map, error)
	Accounts(ctx context.Context) ([]*omap.Map, error)

	// cài đặt công ty (cai_dat_cong_ty, thuộc TenantTables: tự lọc / tự gắn công ty đang làm việc), vd khoá kdAiConfig
	GetSetting(ctx context.Context, key string) (*omap.Map, error)
	SaveSetting(ctx context.Context, key string, row *omap.Map) error

	// phạm vi khách hàng được thấy (N25, migration 0058, service_lead_scope.go): kd_pham_vi_khach thuộc TenantTables (tự lọc /
	// tự gắn công ty đang làm việc), 1 dòng / tài khoản. GetLeadScope: dòng của tài khoản uid, không có -> nil (chưa chạy 0058
	// cũng -> nil = không giới hạn). SaveLeadScope: có dòng -> sửa, chưa có -> thêm. DeleteLeadScope: bỏ giới hạn.
	// AppendLeadScope: nối 1 id khách vào dòng ĐANG CÓ (khoá dòng trong Tx; không có dòng -> không làm gì).
	GetLeadScope(ctx context.Context, uid string) (*omap.Map, error)
	SaveLeadScope(ctx context.Context, uid string, row *omap.Map) (*omap.Map, error)
	DeleteLeadScope(ctx context.Context, uid string) error
	AppendLeadScope(ctx context.Context, uid string, leadID int64, by, at string) error

	// Vua Thầu (migration 0062, service_bid.go). MainCompanyID: id công ty chính (cờ la_cong_ty_chinh, migration 0087; NoScope),
	// chưa đánh dấu -> nil.
	// PublicBidLeads: khách theo id trong công ty đang làm việc, CHỈ các cột công khai (bidCols). kd_dang_ky_thau: bảng con,
	// công ty xét qua dòng cha kd_khach_hang (chèn với khách công ty khác -> lỗi, không chèn).
	MainCompanyID(ctx context.Context) (any, error)
	PublicBidLeads(ctx context.Context, ids []float64) ([]*omap.Map, error)
	ListBidRegistrations(ctx context.Context, leadID float64) ([]*omap.Map, error)
	InsertBidRegistration(ctx context.Context, row *omap.Map) (*omap.Map, error)

	// trang Lịch (service_calendar.go). AppointmentsInRange: lịch hẹn (kd_lich_hen, công ty qua dòng cha) có ngày trong [from, to]
	// (YYYY-MM-DD), bỏ lịch đã huỷ, theo ngày / giờ / id. LeadNames: id + tên khách của các khách theo id (công ty đang làm việc).
	AppointmentsInRange(ctx context.Context, from, to string) ([]*omap.Map, error)
	LeadNames(ctx context.Context, ids []float64) ([]*omap.Map, error)
	// TasksForCalendar: task của khách (kd_nhiem_vu_kh, công ty qua dòng cha) có hạn trong [from, to], cộng task chưa xong có hạn
	// trước from hoặc không hạn (tab Nhiệm vụ của trang Lịch, service_calendar_tasks.go); theo hạn (không hạn cuối) / id.
	TasksForCalendar(ctx context.Context, from, to string) ([]*omap.Map, error)
}

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) ListLeads(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_khach_hang", database.SelectOpt{Order: "id.asc", Limit: 5000}) // thứ tự thêm vào, như mảng leads cũ (thẻ mới nối cuối)
}

func (r *pgRepo) GetLead(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_khach_hang", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) InsertLead(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_khach_hang", row))
}

func (r *pgRepo) UpdateLead(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_khach_hang", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteLead(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "kd_khach_hang", database.Eq("id", id))
	return len(rows), err
}

func (r *pgRepo) ListActivities(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_cham_soc", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "ngay.desc,id.desc", Limit: 2000})
}

func (r *pgRepo) InsertActivity(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_cham_soc", row))
}

// GetActivity / DeleteActivity: 1 lần chăm sóc theo id (bảng con: công ty xét qua dòng cha kd_khach_hang).
func (r *pgRepo) GetActivity(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_cham_soc", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) DeleteActivity(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "kd_cham_soc", database.Eq("id", id))
	return len(rows), err
}

// ListStaff: tài khoản đang hoạt động của công ty (users thuộc TenantTables nên tự lọc theo công ty; từ migration 0086 super
// thuộc công ty của mình nên có trong danh sách của công ty đó, không lẫn vào công ty khác).
func (r *pgRepo) ListStaff(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten,phong_ban,role,perms", Filter: database.Eq("active", true), Order: "username.asc", Limit: 1000})
}

func (r *pgRepo) GetScore(ctx context.Context, leadID float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_cham_diem", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Limit: 1}))
}

func (r *pgRepo) InsertScore(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_cham_diem", row))
}

func (r *pgRepo) UpdateScore(ctx context.Context, leadID float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_cham_diem", database.Eq("khach_hang_id", leadID), patch))
}

func (r *pgRepo) ListAppointments(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_lich_hen", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "ngay.asc,gio_bat_dau.asc,id.asc", Limit: 500})
}

func (r *pgRepo) GetAppointment(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_lich_hen", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) InsertAppointment(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_lich_hen", row))
}

func (r *pgRepo) UpdateAppointment(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_lich_hen", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteAppointment(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "kd_lich_hen", database.Eq("id", id))
	return len(rows), err
}

func (r *pgRepo) ListTasks(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_nhiem_vu_kh", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "xong.asc,han.asc.nullslast,id.asc", Limit: 500})
}

func (r *pgRepo) GetTask(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_nhiem_vu_kh", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) InsertTask(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_nhiem_vu_kh", row))
}

func (r *pgRepo) UpdateTask(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_nhiem_vu_kh", database.Eq("id", id), patch))
}

func (r *pgRepo) DeleteTask(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "kd_nhiem_vu_kh", database.Eq("id", id))
	return len(rows), err
}

// LatestInsight: bản phân tích mới nhất (các bản cũ giữ lại làm lịch sử, không trả ra).
func (r *pgRepo) LatestInsight(ctx context.Context, leadID float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_goi_y", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "ngay_tao.desc,id.desc", Limit: 1}))
}

func (r *pgRepo) InsertInsight(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_goi_y", row))
}

// UpdateInsight: sửa 1 bản phân tích theo id (bảng con: công ty xét qua dòng cha kd_khach_hang).
func (r *pgRepo) UpdateInsight(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_goi_y", database.Eq("id", id), patch))
}

// PruneInsights: chỉ giữ keep bản phân tích mới nhất của khách (thứ tự như LatestInsight).
func (r *pgRepo) PruneInsights(ctx context.Context, leadID float64, keep int) error {
	rows, err := r.db.Select(ctx, "kd_goi_y", database.SelectOpt{Select: "id", Filter: database.Eq("khach_hang_id", leadID), Order: "ngay_tao.desc,id.desc", Limit: keep + 200})
	if err != nil || len(rows) <= keep {
		return err
	}
	ids := make([]string, 0, len(rows)-keep)
	for _, x := range rows[keep:] {
		ids = append(ids, jsval.Str(x.Val("id")))
	}
	_, err = r.db.Remove(ctx, "kd_goi_y", database.Eq("khach_hang_id", leadID)+"&id=in.("+strings.Join(ids, ",")+")")
	return err
}

func (r *pgRepo) ListRecordings(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_ghi_am", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "ngay_tao.desc,id.desc", Limit: recListLimit})
}

func (r *pgRepo) ListLiveSuggestions(ctx context.Context, leadID float64, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_goi_y_live", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "ngay_tao.desc,id.desc", Limit: limit})
}

func (r *pgRepo) InsertLiveSuggestion(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_goi_y_live", row))
}

func (r *pgRepo) GetRecording(ctx context.Context, id float64) (*omap.Map, error) {
	return first(r.db.Select(ctx, "kd_ghi_am", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) InsertRecording(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_ghi_am", row))
}

func (r *pgRepo) UpdateRecording(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_ghi_am", database.Eq("id", id), patch))
}

func (r *pgRepo) UpdateRecordingIf(ctx context.Context, id float64, stamp string, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_ghi_am", database.Eq("id", id)+"&"+database.Eq("trang_thai", "processing")+"&"+database.Eq("cap_nhat", stamp), patch))
}

func (r *pgRepo) DeleteRecording(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, "kd_ghi_am", database.Eq("id", id))
	return len(rows), err
}

func (r *pgRepo) RecordingAudio(ctx context.Context, leadID float64) ([]string, error) {
	rows, err := r.db.Select(ctx, "kd_ghi_am", database.SelectOpt{Select: "am_thanh", Filter: database.Eq("khach_hang_id", leadID)})
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, x := range rows {
		if p := jsval.Str(x.Val("am_thanh")); p != "" {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *pgRepo) UpdateActivity(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, "kd_cham_soc", database.Eq("id", id), patch))
}

func (r *pgRepo) LeadPeople(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_khach_hang", peopleOpt("id,phu_trach,quan_ly,nguoi_tao_ten", ids))
}

func (r *pgRepo) TaskPeople(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_nhiem_vu_kh", peopleOpt("id,phu_trach", ids))
}

func (r *pgRepo) AppointmentPeople(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_lich_hen", peopleOpt("id,thanh_vien", ids))
}

// peopleOpt: có ids -> chỉ các dòng đó, khoá theo thứ tự id (2 lần đổi tên cùng lúc không khoá chéo nhau)
func peopleOpt(cols string, ids []float64) database.SelectOpt {
	o := database.SelectOpt{Select: cols, Order: "id.asc"}
	if len(ids) > 0 {
		s := make([]string, len(ids))
		for i, id := range ids {
			s[i] = jsval.Str(id)
		}
		o.Filter, o.Lock = "id=in.("+strings.Join(s, ",")+")", true
	}
	return o
}

func (r *pgRepo) LeadsCreated(ctx context.Context, from, to string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_khach_hang", database.SelectOpt{Select: "nguon,ngay_tao,giai_doan",
		Filter: "ngay_tao=gte." + from + "&ngay_tao=lt." + to})
}

func (r *pgRepo) Accounts(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten", Order: "id.asc"})
}

func (r *pgRepo) GetSetting(ctx context.Context, key string) (*omap.Map, error) {
	return first(r.db.Select(ctx, "cai_dat_cong_ty", database.SelectOpt{Select: "khoa,gia_tri,cap_nhat,nguoi_sua", Filter: database.Eq("khoa", key), Limit: 1}))
}

// SaveSetting: có dòng -> sửa, chưa có -> thêm; 2 lần lưu cùng lúc cùng thêm (trùng khoá 23505) -> sửa.
func (r *pgRepo) SaveSetting(ctx context.Context, key string, row *omap.Map) error {
	loc := database.Eq("khoa", key)
	cur, err := r.GetSetting(ctx, key)
	if err != nil {
		return err
	}
	if cur == nil {
		_, err = r.db.InsertOne(ctx, "cai_dat_cong_ty", row.Clone().Set("khoa", key))
		var de *database.Error
		if !errors.As(err, &de) || de.Code != "23505" {
			return err
		}
	}
	_, err = r.db.Update(ctx, "cai_dat_cong_ty", loc, row)
	return err
}

const tblLeadScope = "kd_pham_vi_khach"

// noScopeTable: bảng chưa có (chưa chạy migration 0058) - lỗi của danh mục cột hoặc của Postgres.
func noScopeTable(err error) bool {
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	return err != nil && strings.Contains(err.Error(), "sales_lead_scopes") && strings.Contains(err.Error(), "does not exist")
}

func (r *pgRepo) GetLeadScope(ctx context.Context, uid string) (*omap.Map, error) {
	var row *omap.Map
	read := func(ctx context.Context) error {
		var err error
		row, err = first(r.db.Select(ctx, tblLeadScope, database.SelectOpt{Select: "tai_khoan_id,khach_hang_ids,nguoi_sua,cap_nhat",
			Filter: database.Eq("tai_khoan_id", uid), Limit: 1}))
		return err
	}
	var err error
	if r.db.InTx(ctx) { // trong transaction của lệnh ghi: lỗi thiếu bảng không được làm hỏng transaction ngoài (savepoint)
		err = r.db.Tx(ctx, read)
	} else {
		err = read(ctx)
	}
	if noScopeTable(err) || database.CodeOf(err) == "22P02" { // uid không phải uuid: không có dòng
		return nil, nil
	}
	return row, err
}

func (r *pgRepo) SaveLeadScope(ctx context.Context, uid string, row *omap.Map) (*omap.Map, error) {
	loc := database.Eq("tai_khoan_id", uid)
	out, err := first(r.db.Update(ctx, tblLeadScope, loc, row))
	if err != nil || out != nil {
		return out, err
	}
	out, err = first(r.db.InsertOne(ctx, tblLeadScope, row.Clone().Set("tai_khoan_id", uid)))
	if database.CodeOf(err) == "23505" { // 2 lần lưu cùng lúc: lần sau ghi đè
		return first(r.db.Update(ctx, tblLeadScope, loc, row))
	}
	return out, err
}

func (r *pgRepo) DeleteLeadScope(ctx context.Context, uid string) error {
	_, err := r.db.Remove(ctx, tblLeadScope, database.Eq("tai_khoan_id", uid))
	return err
}

func (r *pgRepo) AppendLeadScope(ctx context.Context, uid string, leadID int64, by, at string) error {
	return r.db.Tx(ctx, func(ctx context.Context) error {
		cur, err := first(r.db.Select(ctx, tblLeadScope, database.SelectOpt{Select: "khach_hang_ids", Filter: database.Eq("tai_khoan_id", uid), Limit: 1, Lock: true}))
		if err != nil || cur == nil {
			return err
		}
		ids, _ := cur.Val("khach_hang_ids").([]any)
		for _, x := range ids {
			if jsval.ToNumber(x) == float64(leadID) {
				return nil
			}
		}
		next := append(append([]any{}, ids...), float64(leadID))
		_, err = r.db.Update(ctx, tblLeadScope, database.Eq("tai_khoan_id", uid), omap.Of("khach_hang_ids", next, "nguoi_sua", by, "cap_nhat", at))
		return err
	})
}

// bidCols: cột công khai của dự án mời thầu (bidOut) - không đọc SĐT, email, địa chỉ ngay từ database; ghi_chu chỉ để làm mô tả qua bidScrub.
const bidCols = "id,ten_khach,loai_cong_trinh,giai_doan,hang_muc,quy_mo,gia_tri_vnd,moi_thau_tieu_de,moi_thau_tinh,moi_thau_phuong," +
	"moi_thau_mo_ta,moi_thau_ket_qua,moi_thau_ngay_mo,moi_thau_han,moi_thau_khoi_cong,moi_thau_hoan_cong,ghi_chu"

func (r *pgRepo) MainCompanyID(ctx context.Context) (any, error) {
	// NoScope: API công khai không có phiên; tìm công ty chính theo cờ (unique index một phần: tối đa 1), bảng cong_ty không thuộc TenantTables
	c, err := first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true}))
	if err != nil || c == nil {
		return nil, err
	}
	return c.Val("id"), nil
}

func (r *pgRepo) PublicBidLeads(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	if len(ids) == 0 {
		return []*omap.Map{}, nil
	}
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = jsval.Str(id)
	}
	return r.db.Select(ctx, "kd_khach_hang", database.SelectOpt{Select: bidCols, Filter: "id=in.(" + strings.Join(s, ",") + ")", Limit: len(ids)})
}

func (r *pgRepo) ListBidRegistrations(ctx context.Context, leadID float64) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_dang_ky_thau", database.SelectOpt{Filter: database.Eq("khach_hang_id", leadID), Order: "ngay_tao.desc,id.desc", Limit: 500})
}

func (r *pgRepo) InsertBidRegistration(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, "kd_dang_ky_thau", row))
}

func (r *pgRepo) AppointmentsInRange(ctx context.Context, from, to string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "kd_lich_hen", database.SelectOpt{
		Filter: "ngay=gte." + jsval.EncodeURIComponent(from) + "&ngay=lte." + jsval.EncodeURIComponent(to) + "&trang_thai=neq.cancelled",
		Order:  "ngay.asc,gio_bat_dau.asc,id.asc", Limit: 5000})
}

func (r *pgRepo) LeadNames(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	if len(ids) == 0 {
		return []*omap.Map{}, nil
	}
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = jsval.Str(id)
	}
	return r.db.Select(ctx, "kd_khach_hang", database.SelectOpt{Select: "id,ten_khach", Filter: "id=in.(" + strings.Join(s, ",") + ")", Limit: len(ids)})
}

func (r *pgRepo) TasksForCalendar(ctx context.Context, from, to string) ([]*omap.Map, error) {
	f, t := jsval.EncodeURIComponent(from), jsval.EncodeURIComponent(to)
	return r.db.Select(ctx, "kd_nhiem_vu_kh", database.SelectOpt{
		Filter: "or=(and(han.gte." + f + ",han.lte." + t + "),and(xong.not.is.true,or(han.lt." + f + ",han.is.null)))",
		Order:  "han.asc.nullslast,id.asc", Limit: 5000})
}
