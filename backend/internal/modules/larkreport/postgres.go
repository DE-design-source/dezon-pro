package larkreport

import (
	"context"
	"strconv"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	tblKenh   = "kenh_lark"
	tblCongTy = "cong_ty"
)

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung. kenh_lark thuộc TenantTables nhưng MỌI lệnh ở đây dùng NoScope:
// route chỉ super gọi (đọc / ghi kênh của công ty bất kỳ, không theo công ty đang "xem như" qua x-view-company) và job
// nền chạy xuyên công ty. Lệnh theo công ty (ListChannels, InsertChannel) ghi rõ cong_ty_id; lệnh theo id kênh (id
// duy nhất toàn hệ thống) chỉ tới được từ route super hoặc từ kênh job vừa đọc.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func chIDFilter(id int64) string { return database.Eq("id", strconv.FormatInt(id, 10)) }

func (r *pgRepo) ListChannels(ctx context.Context, companyID string) ([]*Channel, error) {
	// NoScope: super chọn công ty trên giao diện; điều kiện công ty tường minh
	rows, err := r.db.Select(ctx, tblKenh, database.SelectOpt{Filter: database.Eq("cong_ty_id", companyID), Order: "id.asc",
		NoScope: true})
	if database.CodeOf(err) == "22P02" { // id công ty không phải uuid
		return []*Channel{}, nil
	}
	return toChannels(rows, err)
}

func (r *pgRepo) GetChannel(ctx context.Context, id int64) (*Channel, error) {
	// NoScope: route chỉ super, id kênh duy nhất toàn hệ thống
	rows, err := r.db.Select(ctx, tblKenh, database.SelectOpt{Filter: chIDFilter(id), Limit: 1, NoScope: true})
	return firstChannel(rows, err)
}

func (r *pgRepo) InsertChannel(ctx context.Context, ch *Channel) (*Channel, error) {
	row := omap.Of(
		"cong_ty_id", ch.CompanyID,
		"ten", ch.Name,
		"webhook_url", ch.WebhookURL,
		"noi_dung", chAnyList(ch.Contents),
		"lich", formatSchedule(ch.Schedule),
		"active", ch.Active,
		"nguoi_tao", ch.CreatedBy,
	)
	// NoScope: super tạo kênh cho công ty chọn trên giao diện; cong_ty_id ghi tường minh
	rows, err := r.db.InsertOne(ctx, tblKenh, row, database.Opt{NoScope: true})
	return firstChannel(rows, err)
}

func (r *pgRepo) UpdateChannel(ctx context.Context, id int64, patch *omap.Map) (*Channel, error) {
	// NoScope: route chỉ super, id kênh duy nhất toàn hệ thống
	rows, err := r.db.Update(ctx, tblKenh, chIDFilter(id), patch, database.Opt{NoScope: true})
	return firstChannel(rows, err)
}

func (r *pgRepo) DeleteChannel(ctx context.Context, id int64) error {
	// NoScope: route chỉ super, id kênh duy nhất toàn hệ thống
	_, err := r.db.Remove(ctx, tblKenh, chIDFilter(id), database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) ListActiveChannels(ctx context.Context) ([]*Channel, error) {
	// NoScope: job nền đọc kênh đang bật của mọi công ty; mỗi kênh chỉ báo dữ liệu của cong_ty_id của nó
	rows, err := r.db.Select(ctx, tblKenh, database.SelectOpt{Filter: "active=is.true", Order: "id.asc", NoScope: true})
	return toChannels(rows, err)
}

func (r *pgRepo) ClaimSlot(ctx context.Context, id int64, key string) (bool, error) {
	// NoScope: job nền, kênh vừa đọc từ ListActiveChannels. Điều kiện buoi_cuoi <> key = chỉ 1 lượt / tiến trình giành được
	rows, err := r.db.Update(ctx, tblKenh, chIDFilter(id)+"&buoi_cuoi=neq."+jsval.EncodeURIComponent(key)+"&active=is.true",
		omap.Of("buoi_cuoi", key), database.Opt{NoScope: true})
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}

func (r *pgRepo) SaveSendResult(ctx context.Context, id int64, ok bool, at time.Time, errMsg string) error {
	patch := omap.New()
	if ok {
		patch.Set("gui_cuoi_luc", omap.ISOTime(at)).Set("trang_thai_cuoi", "ok").Set("loi_cuoi", "")
	} else {
		patch.Set("trang_thai_cuoi", "error").Set("loi_cuoi", errMsg)
	}
	// NoScope: gửi từ route super hoặc job nền, id kênh duy nhất toàn hệ thống
	_, err := r.db.Update(ctx, tblKenh, chIDFilter(id), patch, database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) CompanyName(ctx context.Context, companyID string) (string, error) {
	// NoScope: bảng companies không thuộc công ty nào; lọc đúng id
	rows, err := r.db.Select(ctx, tblCongTy, database.SelectOpt{Select: "id,ten", Filter: database.Eq("id", companyID), Limit: 1,
		NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return "", nil
	}
	if err != nil || len(rows) == 0 {
		return "", err
	}
	return jsval.ToString(rows[0].Val("ten")), nil
}

func firstChannel(rows []*omap.Map, err error) (*Channel, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rowToChannel(rows[0]), nil
}

func toChannels(rows []*omap.Map, err error) ([]*Channel, error) {
	if err != nil {
		return nil, err
	}
	out := make([]*Channel, 0, len(rows))
	for _, row := range rows {
		out = append(out, rowToChannel(row))
	}
	return out, nil
}

// rowToChannel: 1 dòng kenh_lark (khoá tên trong code) -> Channel. Lịch hỏng trong database -> lịch rỗng (không gửi).
func rowToChannel(m *omap.Map) *Channel {
	ch := &Channel{
		ID:         int64(jsval.ToNumber(m.Val("id"))),
		CompanyID:  chStr(m.Val("cong_ty_id")),
		Name:       chStr(m.Val("ten")),
		WebhookURL: chStr(m.Val("webhook_url")),
		Active:     m.Val("active") == true,
		LastSlot:   chStr(m.Val("buoi_cuoi")),
		LastSentAt: chTime(m.Val("gui_cuoi_luc")),
		LastStatus: chStr(m.Val("trang_thai_cuoi")),
		LastError:  chStr(m.Val("loi_cuoi")),
		CreatedBy:  chStr(m.Val("nguoi_tao")),
	}
	if arr, ok := m.Val("noi_dung").([]any); ok {
		for _, v := range arr {
			if s, ok := v.(string); ok {
				ch.Contents = append(ch.Contents, s)
			}
		}
	}
	if ch.Contents == nil {
		ch.Contents = []string{}
	}
	if sc, err := parseSchedule(m.Val("lich")); err == nil {
		ch.Schedule = sc
	} else {
		ch.Schedule = []Slot{}
	}
	if t := chTime(m.Val("ngay_tao")); t != nil {
		ch.CreatedAt = *t
	}
	if t := chTime(m.Val("cap_nhat")); t != nil {
		ch.UpdatedAt = *t
	}
	return ch
}

func chStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func chAnyList(a []string) []any {
	out := make([]any, len(a))
	for i, s := range a {
		out[i] = s
	}
	return out
}

// chTime: timestamptz Postgres trả qua JSON (vd "2026-11-29T09:00:00.123456+07:00") -> *time.Time; rỗng / sai -> nil.
func chTime(v any) *time.Time {
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return nil
	}
	return &t
}
