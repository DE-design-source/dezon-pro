package calendar

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	eventCols = "id,tieu_de,mo_ta,ngay,gio_bat_dau,gio_ket_thuc,ca_ngay,mau,lich,lap_lai,hop_video,link_hop,phong,quyen_khach," +
		"nguoi_tao,ten_nguoi_tao,ngay_tao,cap_nhat,tep_dinh_kem"
	guestCols = "id,su_kien_id,tai_khoan_id,ten,email,ben_ngoai,tra_loi"
)

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

// inList: "(a,b,c)" cho bộ lọc in.; mỗi giá trị bọc "..." để dấu phẩy / ngoặc trong giá trị không phá bộ lọc.
func inList(vals []string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`
	}
	return jsval.EncodeURIComponent("(" + strings.Join(parts, ",") + ")")
}

func anyStrings(xs []any) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = jsval.Str(x)
	}
	return out
}

func (r *pgRepo) GuestRowsOfUsers(ctx context.Context, userIDs []string) ([]*omap.Map, error) {
	if len(userIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblGuest, database.SelectOpt{Select: "su_kien_id,tai_khoan_id,tra_loi",
		Filter: "tai_khoan_id=in." + inList(userIDs)})
}

func (r *pgRepo) EventsInRange(ctx context.Context, from, to string, creators []string, ids []any) ([]*omap.Map, error) {
	who := []string{}
	if len(creators) > 0 {
		who = append(who, "nguoi_tao.in."+inList(creators))
	}
	if len(ids) > 0 {
		who = append(who, "id.in."+inList(anyStrings(ids)))
	}
	if len(who) == 0 {
		return []*omap.Map{}, nil
	}
	f, t := jsval.EncodeURIComponent(from), jsval.EncodeURIComponent(to)
	filter := "or=(" + strings.Join(who, ",") + ")" +
		"&or=(and(lap_lai.eq.none,ngay.gte." + f + ",ngay.lte." + t + "),and(lap_lai.neq.none,ngay.lte." + t + "))"
	return r.db.Select(ctx, tblEvent, database.SelectOpt{Select: eventCols, Filter: filter, Order: "ngay.asc,gio_bat_dau.asc", Limit: 5000})
}

func (r *pgRepo) GuestsOf(ctx context.Context, eventIDs []any) ([]*omap.Map, error) {
	if len(eventIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblGuest, database.SelectOpt{Select: guestCols, Filter: "su_kien_id=in." + inList(anyStrings(eventIDs)),
		Order: "id.asc"})
}

func (r *pgRepo) GetEvent(ctx context.Context, id float64, lock bool) (*omap.Map, error) {
	rows, err := r.db.Select(ctx, tblEvent, database.SelectOpt{Select: eventCols, Filter: database.Eq("id", id), Limit: 1, Lock: lock})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) InsertEvent(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	rows, err := r.db.InsertOne(ctx, tblEvent, row)
	if err != nil {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) UpdateEvent(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	rows, err := r.db.Update(ctx, tblEvent, database.Eq("id", id), patch)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *pgRepo) DeleteEvent(ctx context.Context, id float64) (int, error) {
	rows, err := r.db.Remove(ctx, tblEvent, database.Eq("id", id))
	return len(rows), err
}

func (r *pgRepo) ReplaceGuests(ctx context.Context, eventID any, rows []*omap.Map) error {
	if _, err := r.db.Remove(ctx, tblGuest, database.Eq("su_kien_id", eventID)); err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	_, err := r.db.Insert(ctx, tblGuest, rows)
	return err
}

func (r *pgRepo) SetResponse(ctx context.Context, eventID float64, userID, response string) (int, error) {
	rows, err := r.db.Update(ctx, tblGuest, database.Eq("su_kien_id", eventID)+"&"+database.Eq("tai_khoan_id", userID),
		omap.Of("tra_loi", response))
	return len(rows), err
}

// ActiveUsers: users thuộc TenantTables nên tự lọc theo công ty đang làm việc.
func (r *pgRepo) ActiveUsers(ctx context.Context, ids []string) ([]*omap.Map, error) {
	filter := database.Eq("active", true)
	if ids != nil {
		if len(ids) == 0 {
			return []*omap.Map{}, nil
		}
		filter += "&id=in." + inList(ids)
	}
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten,email", Filter: filter,
		Order: "ho_ten.asc,username.asc", Limit: 2000})
}
