package companies

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func (r *pgRepo) ProbeShareCol(ctx context.Context) error {
	_, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "dung_sp_dezon", Limit: 1, NoScope: true})
	return err
}

func (r *pgRepo) CongTyByID(ctx context.Context, id any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1, NoScope: true})
}

// KhoaCongTy: NoScope vì super sửa công ty bất kỳ; lọc theo id.
func (r *pgRepo) KhoaCongTy(ctx context.Context, id any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{Filter: database.Eq("id", id), Limit: 1, NoScope: true, Lock: true})
}

func (r *pgRepo) CongTyByMa(ctx context.Context, ma string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{Filter: database.Eq("ma", ma), Limit: 1, NoScope: true})
}

func (r *pgRepo) ListCongTy(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{Order: "ngay_tao.desc", Limit: 500, NoScope: true})
}

func (r *pgRepo) UserRefs(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,cong_ty_id,active,role", Limit: 5000, NoScope: true})
}

func (r *pgRepo) UserIDsByName(ctx context.Context, username string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id", Filter: database.Eq("username", username), Limit: 1, NoScope: true})
}

func (r *pgRepo) UsersOfCongTy(ctx context.Context, congTyID any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{
		Filter: database.Eq("cong_ty_id", congTyID), Order: "created_at.asc", Limit: 500, NoScope: true})
}

// SuperUsersOfCongTy: NoScope vì super thao tác trên công ty bất kỳ (không phải công ty đang làm việc của mình);
// điều kiện công ty ghi tường minh ở bộ lọc.
func (r *pgRepo) SuperUsersOfCongTy(ctx context.Context, congTyID any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id",
		Filter: database.Eq("cong_ty_id", congTyID) + "&" + database.Eq("role", "super"), Limit: 1, NoScope: true})
}

// TenUsersOfCongTy: NoScope vì super đổi mã của công ty bất kỳ (không phải công ty đang làm việc của mình);
// điều kiện công ty ghi tường minh ở bộ lọc.
func (r *pgRepo) TenUsersOfCongTy(ctx context.Context, congTyID any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,role",
		Filter: database.Eq("cong_ty_id", congTyID), Order: "created_at.asc", NoScope: true})
}

// reSoID: mã sản phẩm hợp lệ (bigint); duyet_dezon.ma_dezon là chữ.
var reSoID = regexp.MustCompile(`^[0-9]{1,18}$`)

// tenInChunk: số tên tối đa trong 1 bộ lọc in.(...).
const tenInChunk = 200

// UsersByNames: NoScope vì tên đăng nhập là duy nhất toàn hệ thống (uq_users_lower_username), phải xét mọi công ty.
// Mỗi tên bọc "..." (thoát \ và ") rồi mã hoá URL để dấu phẩy, ngoặc trong tên không làm vỡ bộ lọc.
func (r *pgRepo) UsersByNames(ctx context.Context, names []string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for i := 0; i < len(names); i += tenInChunk {
		end := i + tenInChunk
		if end > len(names) {
			end = len(names)
		}
		parts := make([]string, 0, end-i)
		for _, n := range names[i:end] {
			n = strings.ReplaceAll(strings.ReplaceAll(n, `\`, `\\`), `"`, `\"`)
			parts = append(parts, jsval.EncodeURIComponent(`"`+n+`"`))
		}
		rows, err := r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten",
			Filter: "username=in.(" + strings.Join(parts, ",") + ")", NoScope: true})
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// DoiTenUser: NoScope vì tài khoản thuộc công ty đang được super sửa, không phải công ty đang làm việc; lọc theo id.
func (r *pgRepo) DoiTenUser(ctx context.Context, id any, username string) error {
	_, err := r.db.Update(ctx, "users", database.Eq("id", id), omap.Of("username", username), database.Opt{NoScope: true})
	return err
}

// LaCongTyChinh: NoScope vì super thao tác trên công ty bất kỳ; điều kiện công ty ghi tường minh ở bộ lọc.
func (r *pgRepo) LaCongTyChinh(ctx context.Context, id any) (bool, error) {
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id",
		Filter: database.Eq("id", id) + "&la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	return len(rows) > 0, err
}

// CongTyTheoLoai: NoScope vì super xem mọi nhà cung cấp, không phải công ty đang làm việc; không đặt Limit (0 = không giới hạn).
func (r *pgRepo) CongTyTheoLoai(ctx context.Context, loai string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ten,ma,active,trang_thai_dk,dung_sp_dezon",
		Filter: database.Eq("phan_loai", loai), Order: "ngay_tao.desc", NoScope: true})
}

// theoCongTy: đọc bảng tbl của các công ty ids, mỗi lượt tối đa tenInChunk công ty, không giới hạn số dòng.
// NoScope vì super xem nhiều công ty một lúc; điều kiện công ty ghi tường minh ở bộ lọc cong_ty_id=in.(...).
func (r *pgRepo) theoCongTy(ctx context.Context, tbl, sel, order string, ids []any) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for i := 0; i < len(ids); i += tenInChunk {
		end := min(i+tenInChunk, len(ids))
		parts := make([]string, 0, end-i)
		for _, id := range ids[i:end] {
			parts = append(parts, jsval.EncodeURIComponent(id))
		}
		rows, err := r.db.Select(ctx, tbl, database.SelectOpt{Select: sel, Order: order,
			Filter: "cong_ty_id=in.(" + strings.Join(parts, ",") + ")", NoScope: true})
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

func (r *pgRepo) TaiKhoanCuaCacCongTy(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return r.theoCongTy(ctx, "users", "id,cong_ty_id,username,ho_ten,role,active", "created_at.asc", ids)
}

func (r *pgRepo) SanPhamCuaCacCongTy(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return r.theoCongTy(ctx, "db_san_pham", "cong_ty_id,da_duyet", "", ids)
}

func (r *pgRepo) BanChepDezon(ctx context.Context, ids []any) ([]*omap.Map, error) {
	rvs, err := r.theoCongTy(ctx, "duyet_dezon", "cong_ty_id,loai,ma_dezon", "", ids)
	if err != nil {
		return nil, err
	}
	cua, sps := map[string][]any{}, []string{} // id bản chép -> công ty có bản gốc
	for _, v := range rvs {
		id, ct := jsval.Trim(jsval.S(v.Val("ma_dezon"))), v.Val("cong_ty_id")
		if v.Val("loai") != "sp" || !reSoID.MatchString(id) || slices.Contains(cua[id], ct) {
			continue
		}
		if cua[id] == nil {
			sps = append(sps, id)
		}
		cua[id] = append(cua[id], ct)
	}
	out := []*omap.Map{}
	if len(sps) == 0 {
		return out, nil
	}
	// NoScope vì super đọc kho công ty chính, không phải công ty đang làm việc; công ty ghi tường minh ở bộ lọc cong_ty_id
	main, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(main) == 0 {
		return out, err
	}
	for nhom := range slices.Chunk(sps, tenInChunk) {
		rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "id,nha_cung_cap,thuong_hieu",
			Filter: database.Eq("cong_ty_id", main[0].Val("id")) + "&id=in.(" + strings.Join(nhom, ",") + ")", NoScope: true})
		if err != nil {
			return nil, err
		}
		for _, p := range rows {
			for _, ct := range cua[jsval.ToString(p.Val("id"))] {
				out = append(out, omap.Of("cong_ty_id", ct, "nha_cung_cap", p.Val("nha_cung_cap"), "thuong_hieu", p.Val("thuong_hieu")))
			}
		}
	}
	return out, nil
}

func (r *pgRepo) InsertCongTy(ctx context.Context, row *omap.Map) ([]*omap.Map, error) {
	return r.db.InsertOne(ctx, "cong_ty", row, database.Opt{NoScope: true})
}

func (r *pgRepo) UpdateCongTy(ctx context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	return r.db.Update(ctx, "cong_ty", database.Eq("id", id), patch, database.Opt{NoScope: true})
}

// UpdateCongTyCho: NoScope vì super duyệt công ty bất kỳ; điều kiện công ty (id) và trạng thái ghi tường minh ở bộ lọc,
// nên hai người bấm duyệt / từ chối cùng lúc chỉ một người ghi được.
func (r *pgRepo) UpdateCongTyCho(ctx context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	return r.db.Update(ctx, "cong_ty", database.Eq("id", id)+"&"+database.Eq("trang_thai_dk", "pending"), patch, database.Opt{NoScope: true})
}

func (r *pgRepo) RemoveTenantRows(ctx context.Context, table, filter string) error {
	_, err := r.db.Remove(ctx, table, filter, database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) RemoveCongTy(ctx context.Context, id any) error {
	_, err := r.db.Remove(ctx, "cong_ty", database.Eq("id", id), database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) CongTyCanNhac(ctx context.Context, tu, den string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{
		Filter: "active=not.is.false&han_dung=gte." + tu + "&han_dung=lte." + den, Order: "han_dung.asc", NoScope: true})
}

// locMocChuaNhac: nhac_moc null, ngoài tập mốc (dữ liệu cũ -1, 5...) hoặc lớn hơn moc.
func locMocChuaNhac(moc int) string {
	ds := ""
	for i, m := range mocNhac {
		if i > 0 {
			ds += ","
		}
		ds += strconv.Itoa(m)
	}
	return "or=(nhac_moc.is.null,nhac_moc.not.in.(" + ds + "),nhac_moc.gt." + strconv.Itoa(moc) + ")"
}

func (r *pgRepo) NhanMocNhac(ctx context.Context, id any, moc int, ngay string) (bool, error) {
	rows, err := r.db.Update(ctx, "cong_ty", database.Eq("id", id)+"&"+locMocChuaNhac(moc),
		omap.Of("nhac_moc", float64(moc), "nhac_lan_cuoi", ngay), database.Opt{NoScope: true})
	return len(rows) > 0, err
}

func (r *pgRepo) TraMocNhac(ctx context.Context, id any, moc int, ngay string, mocCu, ngayCu any) error {
	_, err := r.db.Update(ctx, "cong_ty", database.Eq("id", id)+"&"+database.Eq("nhac_moc", float64(moc))+"&"+database.Eq("nhac_lan_cuoi", ngay),
		omap.Of("nhac_moc", mocCu, "nhac_lan_cuoi", ngayCu), database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) ChenThongBao(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, "notifications", row)
	return err
}
