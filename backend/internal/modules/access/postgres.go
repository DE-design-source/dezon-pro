package access

import (
	"context"
	"strings"
	"sync/atomic"

	"qspro-backend/internal/platform/database"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	tblGrants = "phan_quyen"
	tblOwner  = "phan_quyen_chu"
	tblNcc    = "quyen_ncc"
	tblRoles  = "phan_quyen_vai_tro"
	tblShare  = "chia_se_dezon"
	tblAssign = "chi_dinh_ncc"

	msgCmodsMax = "Quá nhiều công ty để đếm phân hệ trong một lần"
)

type pgRepo struct {
	db *database.DB
	// noRoleCol: database chưa migrate 0088 (users chưa có cột vai_tro_id) - nhớ để không thử lại mỗi lần đọc tài khoản
	// (chạy migration xong phải khởi động lại server như mọi cột mới).
	noRoleCol atomic.Bool
	// noRoleTypes: database chưa migrate 0094 (access_roles chưa có cột company_types): đọc vai trò không kèm loai_cong_ty.
	noRoleTypes atomic.Bool
	// noShareNoi: database chưa migrate 0098 (dezon_shares chưa có cột catalog_places): đọc / ghi chia sẻ không kèm noi_sp.
	noShareNoi atomic.Bool
	// noShareMucNoi: database chưa migrate 0099 (dezon_shares chưa có cột place_brand_levels): đọc / ghi chia sẻ không kèm muc_noi.
	noShareMucNoi atomic.Bool
	// noShareDash: database chưa migrate 0101 (dezon_shares chưa có cột is_on_dashboard): đọc / ghi chia sẻ không kèm hien_bang_dk.
	noShareDash atomic.Bool
	// noAssignBrands: database chưa migrate 0105 (user_dezon_suppliers chưa có cột supplier_brands): đọc / ghi chỉ định không kèm
	// thuong_hieu_ncc (mọi nhà cung cấp không giới hạn thương hiệu, như trước).
	noAssignBrands atomic.Bool
}

// NewRepository: Repository trên tầng dữ liệu chung.
// NoScope ở mọi lệnh: super đọc / ghi quyền của công ty bất kỳ (không theo công ty đang "xem như"), và AccessChecker
// được gọi cả khi ngữ cảnh chưa có công ty; điều kiện công ty luôn ghi rõ trong filter.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if database.CodeOf(err) == "22P02" { // id không phải uuid = không có
		return nil, nil
	}
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

const userCols = "id,username,role,perms,cong_ty_id"

func (r *pgRepo) UserByID(ctx context.Context, id string) (*omap.Map, error) {
	if !r.noRoleCol.Load() {
		row, err := first(r.db.Select(ctx, "users", database.SelectOpt{Select: userCols + ",vai_tro_id",
			Filter: database.Eq("id", id), Limit: 1, NoScope: true}))
		if database.CodeOf(err) != "42703" {
			return row, err
		}
		r.noRoleCol.Store(true) // chưa migrate 0088: tài khoản chưa gắn vai trò nào
	}
	return first(r.db.Select(ctx, "users", database.SelectOpt{Select: userCols,
		Filter: database.Eq("id", id), Limit: 1, NoScope: true}))
}

func (r *pgRepo) CompanyByID(ctx context.Context, id string) (*omap.Map, error) {
	return first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,tinh_nang,phan_loai", Filter: database.Eq("id", id), Limit: 1,
		NoScope: true}))
}

func grantFilter(congTyID, uid string) string {
	f := database.Eq("cong_ty_id", congTyID)
	if uid == "" {
		return f + "&tai_khoan_id=is.null"
	}
	return f + "&" + database.Eq("tai_khoan_id", uid)
}

func (r *pgRepo) GrantRow(ctx context.Context, congTyID, uid string) (*omap.Map, error) {
	row, err := first(r.db.Select(ctx, tblGrants, database.SelectOpt{Select: "quyen,nguoi_cap,nguoi_sua,cap_nhat",
		Filter: grantFilter(congTyID, uid), Limit: 1, NoScope: true}))
	if err != nil && thieuBang(err) {
		return nil, nil // chưa migrate 0052: mọi tài khoản theo cách cũ
	}
	return row, err
}

func (r *pgRepo) SaveGrant(ctx context.Context, congTyID, uid string, row *omap.Map) error {
	f := grantFilter(congTyID, uid)
	up, err := r.db.Update(ctx, tblGrants, f, row, database.Opt{NoScope: true})
	if err != nil || len(up) > 0 {
		return err
	}
	ins := row.Clone().Set("cong_ty_id", congTyID)
	if uid != "" {
		ins.Set("tai_khoan_id", uid)
	}
	_, err = r.db.InsertOne(ctx, tblGrants, ins, database.Opt{NoScope: true})
	if database.CodeOf(err) == "23505" { // 2 lần lưu cùng lúc: lần sau ghi đè
		_, err = r.db.Update(ctx, tblGrants, f, row, database.Opt{NoScope: true})
	}
	return err
}

func (r *pgRepo) GrantsBy(ctx context.Context, congTyID, by string) ([]*omap.Map, error) {
	rows, err := r.db.Select(ctx, tblGrants, database.SelectOpt{Select: "tai_khoan_id,quyen",
		Filter: database.Eq("cong_ty_id", congTyID) + "&" + database.Eq("nguoi_cap", by) + "&tai_khoan_id=not.is.null",
		Order:  "id.asc", NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil, nil
	}
	if err != nil && thieuBang(err) {
		return nil, nil
	}
	return rows, err
}

func (r *pgRepo) DeleteGrant(ctx context.Context, congTyID, uid string) error {
	_, err := r.db.Remove(ctx, tblGrants, grantFilter(congTyID, uid), database.Opt{NoScope: true})
	return err
}

// thieuBang: database chưa chạy migration 0052 (bảng access_grants chưa có).
func thieuBang(err error) bool {
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	m := err.Error()
	return strings.Contains(m, "access_grants") && strings.Contains(m, "does not exist")
}

// ---------- quyền theo người tạo (OwnerRepository) ----------

func ownerFilter(congTyID, viewerID string) string {
	return database.Eq("cong_ty_id", congTyID) + "&" + database.Eq("nguoi_xem_id", viewerID)
}

func (r *pgRepo) OwnerGrants(ctx context.Context, congTyID, viewerID string) ([]*omap.Map, error) {
	// NoScope: AccessChecker được gọi cả khi ngữ cảnh chưa có công ty / super xem công ty khác; công ty ghi rõ trong filter
	rows, err := r.db.Select(ctx, tblOwner, database.SelectOpt{Select: "chu_id,muc_bo", Filter: ownerFilter(congTyID, viewerID),
		Order: "id.asc", NoScope: true})
	if database.CodeOf(err) == "22P02" || (err != nil && thieuBangChu(err)) {
		return nil, nil // id không phải uuid / chưa migrate 0078: không có luật
	}
	return rows, err
}

func (r *pgRepo) UsersByIDs(ctx context.Context, ids []string) ([]*omap.Map, error) {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" {
			parts = append(parts, jsval.EncodeURIComponent(id))
		}
	}
	if len(parts) == 0 {
		return nil, nil
	}
	// NoScope: chủ dữ liệu luôn cùng công ty với người xem (kiểm lúc lưu); super đọc luật của công ty bất kỳ
	rows, err := r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten",
		Filter: "id=in.(" + strings.Join(parts, ",") + ")", NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil, nil
	}
	return rows, err
}

func (r *pgRepo) ReplaceOwnerGrants(ctx context.Context, congTyID, viewerID string, rows []*omap.Map, by, at string) error {
	return r.db.Tx(ctx, func(ctx context.Context) error {
		// NoScope: super lưu cho công ty bất kỳ; công ty ghi rõ trong filter / từng dòng
		if _, err := r.db.Remove(ctx, tblOwner, ownerFilter(congTyID, viewerID), database.Opt{NoScope: true}); err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ins := make([]*omap.Map, len(rows))
		for i, x := range rows {
			ins[i] = omap.Of("cong_ty_id", congTyID, "nguoi_xem_id", viewerID, "chu_id", x.Val("chu_id"), "muc_bo", x.Val("muc_bo"),
				"nguoi_sua", by, "cap_nhat", at)
		}
		_, err := r.db.Insert(ctx, tblOwner, ins, database.Opt{NoScope: true})
		return err
	})
}

func (r *pgRepo) OwnerGrantsByOwner(ctx context.Context, ownerID string) ([]*omap.Map, error) {
	// NoScope: gọi trước khi xoá tài khoản chủ (admin / super xoá ở công ty bất kỳ); điều kiện là chính tài khoản chủ
	rows, err := r.db.Select(ctx, tblOwner, database.SelectOpt{Select: "nguoi_xem_id,muc_bo", Filter: database.Eq("chu_id", ownerID),
		Order: "id.asc", NoScope: true})
	if database.CodeOf(err) == "22P02" || (err != nil && thieuBangChu(err)) {
		return nil, nil // id không phải uuid / chưa migrate 0078: không có luật
	}
	return rows, err
}

// thieuBangChu: database chưa chạy migration 0078 (bảng access_owner_grants chưa có).
func thieuBangChu(err error) bool {
	if err == nil {
		return false
	}
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	m := err.Error()
	return strings.Contains(m, "access_owner_grants") && strings.Contains(m, "does not exist")
}

// ---------- mức xem theo thương hiệu (BrandRepository) ----------

func nccFilter(congTyID, uid string) string {
	return database.Eq("cong_ty_id", congTyID) + "&" + database.Eq("tai_khoan_id", uid)
}

func (r *pgRepo) BrandScope(ctx context.Context, congTyID, uid string) (*omap.Map, error) {
	// NoScope: AccessChecker được gọi cả khi ngữ cảnh chưa có công ty / super xem công ty khác; công ty ghi rõ trong filter
	return first(r.db.Select(ctx, tblNcc, database.SelectOpt{Select: "muc_mac_dinh,muc_thuong_hieu", Filter: nccFilter(congTyID, uid),
		Limit: 1, NoScope: true}))
}

func (r *pgRepo) SaveBrandScope(ctx context.Context, congTyID, uid, def string, levels *omap.Map, by, at string) error {
	if levels == nil {
		levels = omap.New()
	}
	row := omap.Of("muc_mac_dinh", def, "muc_thuong_hieu", levels, "nguoi_sua", by, "cap_nhat", at)
	f := nccFilter(congTyID, uid)
	// NoScope: super lưu cho công ty bất kỳ; công ty ghi rõ trong filter / dòng thêm
	up, err := r.db.Update(ctx, tblNcc, f, row, database.Opt{NoScope: true})
	if err != nil || len(up) > 0 {
		return err
	}
	_, err = r.db.InsertOne(ctx, tblNcc, row.Clone().Set("cong_ty_id", congTyID).Set("tai_khoan_id", uid), database.Opt{NoScope: true})
	if database.CodeOf(err) == "23505" { // 2 lần lưu cùng lúc: lần sau ghi đè
		_, err = r.db.Update(ctx, tblNcc, f, row, database.Opt{NoScope: true})
	}
	return err
}

func (r *pgRepo) BrandNames(ctx context.Context, congTyID string) ([]string, error) {
	// NoScope: super xem tài khoản của công ty bất kỳ; công ty ghi rõ trong filter
	rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "thuong_hieu", Filter: database.Eq("cong_ty_id", congTyID),
		NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, x := range rows {
		out[i] = jsval.Str(x.Val("thuong_hieu"))
	}
	return out, nil
}

func (r *pgRepo) SharedCatalogCompany(ctx context.Context, congTyID string) (string, error) {
	// NoScope: bảng công ty (không thuộc công ty); điều kiện là chính công ty congTyID
	me, err := first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,dung_sp_dezon", Filter: database.Eq("id", congTyID),
		Limit: 1, NoScope: true}))
	if err != nil || me == nil || me.Val("dung_sp_dezon") != true {
		return "", err
	}
	// NoScope: kho chung là sản phẩm của công ty chính (cờ la_cong_ty_chinh, như materials.spChungID); không có công ty chính thì không có kho chung
	dz, err := first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1,
		NoScope: true}))
	if err != nil || dz == nil || jsval.Str(dz.Val("id")) == congTyID {
		return "", err
	}
	return jsval.Str(dz.Val("id")), nil
}

// likeExact: mẫu ilike khớp đúng chuỗi s (thoát \ % _; filter đổi * thành %, username không có *).
func likeExact(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (r *pgRepo) CreatorBrands(ctx context.Context, congTyIDs []string, username string) ([]string, error) {
	parts := make([]string, 0, len(congTyIDs))
	for _, id := range congTyIDs {
		if id != "" {
			parts = append(parts, jsval.EncodeURIComponent(id))
		}
	}
	if username == "" || len(parts) == 0 {
		return nil, nil
	}
	// NoScope: kiểm tài khoản đích của Admin phụ (super gọi cho công ty bất kỳ); công ty ghi rõ trong filter (công ty của đích + kho chung)
	rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "thuong_hieu",
		Filter:  "cong_ty_id=in.(" + strings.Join(parts, ",") + ")&nguoi_tao=ilike." + jsval.EncodeURIComponent(likeExact(username)),
		NoScope: true})
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, x := range rows {
		out[i] = jsval.Str(x.Val("thuong_hieu"))
	}
	return out, nil
}

func (r *pgRepo) CreatorNameInUse(ctx context.Context, username string) (bool, error) {
	if username == "" {
		return false, nil
	}
	// NoScope: username là duy nhất toàn hệ thống và sản phẩm kho chung được công ty khác đọc: phải xét mọi công ty
	rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "id",
		Filter: "nguoi_tao=ilike." + jsval.EncodeURIComponent(likeExact(username)), Limit: 1, NoScope: true})
	return len(rows) > 0, err
}

// thieuCotThuongHieu: database chưa chạy migration 0079 (bảng access_supplier_scopes chưa có) hoặc 0093 (cột default_brand_level /
// brand_levels chưa có).
func thieuCotThuongHieu(err error) bool {
	if err == nil {
		return false
	}
	switch database.CodeOf(err) {
	case "PGRST205", "42P01", "PGRST204", "42703":
		return true
	}
	m := err.Error()
	return (strings.Contains(m, "access_supplier_scopes") || strings.Contains(m, "brand_level")) && strings.Contains(m, "does not exist")
}

// ---------- vai trò tự tạo (RoleRepository) ----------

const roleCols = "id,ten,cap,quyen,thu_tu"

// selectRoles: đọc vai trò kèm loai_cong_ty; database chưa migrate 0094 thì nhớ lại và đọc không kèm cột đó.
func (r *pgRepo) selectRoles(ctx context.Context, opt database.SelectOpt) ([]*omap.Map, error) {
	// NoScope: bảng vai trò dùng chung mọi công ty (không có cong_ty_id), chỉ super ghi
	opt.NoScope = true
	if !r.noRoleTypes.Load() {
		o := opt
		o.Select = roleCols + ",loai_cong_ty"
		rows, err := r.db.Select(ctx, tblRoles, o)
		if !thieuCotLoaiCongTy(err) {
			return rows, err
		}
		r.noRoleTypes.Store(true)
	}
	opt.Select = roleCols
	return r.db.Select(ctx, tblRoles, opt)
}

func (r *pgRepo) Roles(ctx context.Context) ([]*omap.Map, error) {
	return r.selectRoles(ctx, database.SelectOpt{Order: "thu_tu.asc,ngay_tao.asc,id.asc"})
}

func (r *pgRepo) RoleByID(ctx context.Context, id string) (*omap.Map, error) {
	if id == "" {
		return nil, nil
	}
	return first(r.selectRoles(ctx, database.SelectOpt{Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) CompanyType(ctx context.Context, congTyID string) (string, bool, error) {
	if congTyID == "" {
		return "", false, nil
	}
	// NoScope: super / quản trị công ty kiểm vai trò cho công ty ghi rõ trong filter (công ty đích có thể khác công ty đang xem)
	row, err := first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,phan_loai", Filter: database.Eq("id", congTyID),
		Limit: 1, NoScope: true}))
	if err != nil || row == nil {
		return "", false, err
	}
	return jsval.Trim(jsval.Str(row.Val("phan_loai"))), true, nil
}

func (r *pgRepo) InsertRole(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	// NoScope: bảng vai trò dùng chung mọi công ty (không có cong_ty_id)
	return first(r.db.InsertOne(ctx, tblRoles, row, database.Opt{NoScope: true}))
}

func (r *pgRepo) UpdateRole(ctx context.Context, id string, patch *omap.Map) (*omap.Map, error) {
	// NoScope: bảng vai trò dùng chung mọi công ty (không có cong_ty_id)
	return first(r.db.Update(ctx, tblRoles, database.Eq("id", id), patch, database.Opt{NoScope: true}))
}

func (r *pgRepo) DeleteRole(ctx context.Context, id string) (bool, error) {
	// NoScope: bảng vai trò dùng chung mọi công ty (không có cong_ty_id)
	rows, err := r.db.Remove(ctx, tblRoles, database.Eq("id", id), database.Opt{NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return false, nil
	}
	return len(rows) > 0, err
}

func (r *pgRepo) RoleUsers(ctx context.Context, roleID string) ([]*omap.Map, error) {
	f := "vai_tro_id=not.is.null"
	if roleID != "" {
		f = database.Eq("vai_tro_id", roleID)
	}
	// NoScope: vai trò dùng chung mọi công ty - đếm / liệt kê tài khoản của mọi công ty (chỉ super gọi)
	rows, err := r.db.Select(ctx, "users", database.SelectOpt{Select: "id,vai_tro_id", Filter: f, Order: "id.asc", NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil, nil
	}
	return rows, err
}

func (r *pgRepo) DropUserAccess(ctx context.Context, congTyID, uid string) error {
	if congTyID == "" || uid == "" { // uid rỗng = dòng trần công ty: không bao giờ xoá ở đây
		return nil
	}
	return r.db.Tx(ctx, func(ctx context.Context) error {
		// NoScope: super chuyển tài khoản giữa các công ty; công ty cũ ghi rõ trong filter
		if _, err := r.db.Remove(ctx, tblGrants, grantFilter(congTyID, uid), database.Opt{NoScope: true}); err != nil {
			return err
		}
		if _, err := r.db.Remove(ctx, tblOwner, ownerFilter(congTyID, uid), database.Opt{NoScope: true}); err != nil {
			return err
		}
		_, err := r.db.Remove(ctx, tblNcc, nccFilter(congTyID, uid), database.Opt{NoScope: true})
		return err
	})
}

// thieuCotLoaiCongTy: database chưa chạy migration 0094 (cột access_roles.company_types chưa có).
func thieuCotLoaiCongTy(err error) bool {
	if err == nil {
		return false
	}
	switch database.CodeOf(err) {
	case "PGRST204", "42703":
		return true
	}
	m := err.Error()
	return (strings.Contains(m, "company_types") || strings.Contains(m, "loai_cong_ty")) && strings.Contains(m, "does not exist")
}

// thieuBangVaiTro: database chưa chạy migration 0088 (bảng access_roles / cột users.custom_role_id chưa có).
func thieuBangVaiTro(err error) bool {
	if err == nil {
		return false
	}
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	m := err.Error()
	return (strings.Contains(m, "access_roles") || strings.Contains(m, "vai_tro")) && strings.Contains(m, "does not exist")
}

// ---------- chia sẻ dữ liệu của công ty chính (ShareRepository) ----------

func (r *pgRepo) MainCompanyID(ctx context.Context) (string, error) {
	// NoScope: bảng công ty (không thuộc công ty); công ty chính là dòng la_cong_ty_chinh (tối đa 1, uq_companies_is_main)
	row, err := first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1,
		NoScope: true}))
	if err != nil || row == nil {
		return "", err
	}
	return jsval.Str(row.Val("id")), nil
}

const shareCols = "che_do_du_an,ma_du_an,phan_du_an,muc_mac_dinh,muc_thuong_hieu"

// shareSelect: cột đọc chia sẻ theo các cột database đang có (noi_sp từ 0098, muc_noi từ 0099, hien_bang_dk từ 0101).
func (r *pgRepo) shareSelect() string {
	cols := shareCols
	if !r.noShareNoi.Load() {
		cols += ",noi_sp"
	}
	if !r.noShareMucNoi.Load() {
		cols += ",muc_noi"
	}
	if !r.noShareDash.Load() {
		cols += ",hien_bang_dk"
	}
	return cols
}

// shareColMissing: lỗi do thiếu cột noi_sp / muc_noi / hien_bang_dk -> nhớ lại (không thử lại cột đó) và báo true để đọc / ghi lại không kèm cột.
func (r *pgRepo) shareColMissing(err error) bool {
	switch {
	case thieuCotNoiSp(err) && !r.noShareNoi.Load():
		r.noShareNoi.Store(true) // chưa migrate 0098: noi_sp coi như mặc định (mọi nơi hiện)
	case thieuCotMucNoi(err) && !r.noShareMucNoi.Load():
		r.noShareMucNoi.Store(true) // chưa migrate 0099: muc_noi coi như chưa đặt (mọi nơi theo mức chung)
	case thieuCotBangDK(err) && !r.noShareDash.Load():
		r.noShareDash.Store(true) // chưa migrate 0101: dự án Dezon không hiện ở Bảng điều khiển
	default:
		return false
	}
	return true
}

func (r *pgRepo) ShareRow(ctx context.Context, congTyID string) (*omap.Map, error) {
	for {
		// NoScope: super đọc cho công ty bất kỳ; công ty nhận ghi rõ trong filter
		row, err := first(r.db.Select(ctx, tblShare, database.SelectOpt{Select: r.shareSelect(), Filter: database.Eq("cong_ty_id", congTyID),
			Limit: 1, NoScope: true}))
		if r.shareColMissing(err) {
			continue
		}
		if thieuBangChiaSe(err) {
			return nil, nil // chưa migrate 0095: không chia sẻ gì (như trước)
		}
		return row, err
	}
}

func (r *pgRepo) SaveShare(ctx context.Context, congTyID string, row *omap.Map) error {
	for {
		if r.noShareNoi.Load() && row.Has("noi_sp") {
			if noi, ok := row.Val("noi_sp").(*omap.Map); ok && (noi.Val("sanpham") == false || noi.Val("boc") == false) {
				return apperr.New(msgShareNoiMig + apperr.HDMig) // không lưu im lặng mất lựa chọn tắt
			}
			row = row.Clone()
			row.Delete("noi_sp")
		}
		if r.noShareMucNoi.Load() && row.Has("muc_noi") {
			if m, ok := row.Val("muc_noi").(*omap.Map); ok && len(m.Keys()) > 0 {
				return apperr.New(msgShareMucNoiMig + apperr.HDMig) // không lưu im lặng mất mức theo nơi
			}
			row = row.Clone()
			row.Delete("muc_noi")
		}
		if r.noShareDash.Load() && row.Has("hien_bang_dk") {
			if row.Val("hien_bang_dk") == true {
				return apperr.New(msgShareDashMig + apperr.HDMig) // không lưu im lặng mất lựa chọn bật
			}
			row = row.Clone()
			row.Delete("hien_bang_dk")
		}
		err := r.saveShare(ctx, congTyID, row)
		if r.shareColMissing(err) {
			continue
		}
		return err
	}
}

func (r *pgRepo) saveShare(ctx context.Context, congTyID string, row *omap.Map) error {
	f := database.Eq("cong_ty_id", congTyID)
	// NoScope: super lưu cho công ty bất kỳ; công ty nhận ghi rõ trong filter / dòng thêm
	up, err := r.db.Update(ctx, tblShare, f, row, database.Opt{NoScope: true})
	if err != nil || len(up) > 0 {
		return err
	}
	_, err = r.db.InsertOne(ctx, tblShare, row.Clone().Set("cong_ty_id", congTyID), database.Opt{NoScope: true})
	if database.CodeOf(err) == "23505" { // 2 lần lưu cùng lúc: lần sau ghi đè
		_, err = r.db.Update(ctx, tblShare, f, row, database.Opt{NoScope: true})
	}
	return err
}

func (r *pgRepo) ProductSuppliers(ctx context.Context, congTyID string) ([]*omap.Map, error) {
	// NoScope: super đọc kho của công ty chính (khác công ty đang xem); công ty ghi rõ trong filter
	return r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "nha_cung_cap,thuong_hieu",
		Filter: database.Eq("cong_ty_id", congTyID), NoScope: true})
}

func (r *pgRepo) CompanyProjects(ctx context.Context, congTyID string) ([]*omap.Map, error) {
	// NoScope: super đọc dự án của công ty chính (khác công ty đang xem); công ty ghi rõ trong filter
	rows, err := r.db.Select(ctx, "du_an", database.SelectOpt{Select: "ma_da,ten_du_an", Filter: database.Eq("cong_ty_id", congTyID),
		Order: "ten_du_an.asc,ma_da.asc", NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil, nil
	}
	return rows, err
}

// thieuBangChiaSe: database chưa chạy migration 0095 (bảng dezon_shares chưa có).
func thieuBangChiaSe(err error) bool {
	if err == nil {
		return false
	}
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	m := err.Error()
	return (strings.Contains(m, "dezon_shares") || strings.Contains(m, tblShare)) && strings.Contains(m, "does not exist")
}

// thieuCotNoiSp: database chưa chạy migration 0098 (cột dezon_shares.catalog_places chưa có).
func thieuCotNoiSp(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	switch database.CodeOf(err) {
	case "PGRST204", "42703":
		return strings.Contains(m, "catalog_places") || strings.Contains(m, "noi_sp")
	}
	return (strings.Contains(m, "catalog_places") || strings.Contains(m, "noi_sp")) && strings.Contains(m, "does not exist")
}

// thieuCotMucNoi: database chưa chạy migration 0099 (cột dezon_shares.place_brand_levels chưa có).
func thieuCotMucNoi(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	switch database.CodeOf(err) {
	case "PGRST204", "42703":
		return strings.Contains(m, "place_brand_levels") || strings.Contains(m, "muc_noi")
	}
	return (strings.Contains(m, "place_brand_levels") || strings.Contains(m, "muc_noi")) && strings.Contains(m, "does not exist")
}

// thieuCotBangDK: database chưa chạy migration 0101 (cột dezon_shares.is_on_dashboard chưa có).
func thieuCotBangDK(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	switch database.CodeOf(err) {
	case "PGRST204", "42703":
		return strings.Contains(m, "is_on_dashboard") || strings.Contains(m, "hien_bang_dk")
	}
	return (strings.Contains(m, "is_on_dashboard") || strings.Contains(m, "hien_bang_dk")) && strings.Contains(m, "does not exist")
}

// ---------- nhà cung cấp được chỉ định cho tài khoản (SupplierAssignRepository, dezon_share_own.go) ----------

func inFilter(col string, ids []string) string {
	enc := make([]string, len(ids))
	for i, id := range ids {
		enc[i] = jsval.EncodeURIComponent(id)
	}
	return col + "=in.(" + strings.Join(enc, ",") + ")"
}

func (r *pgRepo) AssignRows(ctx context.Context, congTyIDs []string, uid string) ([]*omap.Map, error) {
	if len(congTyIDs) == 0 {
		return nil, nil
	}
	f := inFilter("cong_ty_id", congTyIDs)
	if uid != "" {
		f += "&" + database.Eq("nguoi_dung_id", uid)
	}
	for {
		cols := "cong_ty_id,nguoi_dung_id,nha_cung_cap"
		if !r.noAssignBrands.Load() {
			cols += ",thuong_hieu_ncc"
		}
		// NoScope: super đọc cho nhiều công ty, job đọc theo công ty; công ty ghi rõ trong filter
		rows, err := r.db.Select(ctx, tblAssign, database.SelectOpt{Select: cols, Filter: f, NoScope: true})
		if r.assignColMissing(err) {
			continue
		}
		if uid != "" && database.CodeOf(err) == "22P02" { // id không phải uuid = không có
			return nil, nil
		}
		return rows, err
	}
}

// assignColMissing: lỗi do thiếu cột thuong_hieu_ncc (chưa migrate 0105) -> nhớ lại và báo true để đọc / ghi lại không kèm cột.
func (r *pgRepo) assignColMissing(err error) bool {
	if !thieuCotThuongHieuNcc(err) || r.noAssignBrands.Load() {
		return false
	}
	r.noAssignBrands.Store(true)
	return true
}

func (r *pgRepo) AssignUsers(ctx context.Context, uids []string) ([]*omap.Map, error) {
	if len(uids) == 0 {
		return nil, nil
	}
	// NoScope: đối chiếu công ty HIỆN TẠI của tài khoản với công ty ghi ở dòng chỉ định; chỉ các id đã đọc từ chi_dinh_ncc
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,cong_ty_id,role", Filter: inFilter("id", uids), NoScope: true})
}

func (r *pgRepo) SaveAssign(ctx context.Context, congTyID, uid string, names []string, brands map[string][]string, by, at string) error {
	row := omap.Of("cong_ty_id", congTyID, "nha_cung_cap", strsOut(names), "cap_nhat_boi", by, "cap_nhat_luc", at,
		"thuong_hieu_ncc", brandsOut(names, brands))
	for {
		if r.noAssignBrands.Load() {
			if len(brands) > 0 {
				return apperr.New(msgAssignBrandMig + apperr.HDMig) // không lưu im lặng mất giới hạn thương hiệu
			}
			row = row.Clone()
			row.Delete("thuong_hieu_ncc")
		}
		err := r.saveAssign(ctx, uid, row)
		if r.assignColMissing(err) {
			continue
		}
		return err
	}
}

func (r *pgRepo) saveAssign(ctx context.Context, uid string, row *omap.Map) error {
	f := database.Eq("nguoi_dung_id", uid)
	// NoScope: super lưu cho công ty bất kỳ; mỗi tài khoản 1 dòng (unique user_id), công ty ghi rõ trong dòng
	up, err := r.db.Update(ctx, tblAssign, f, row, database.Opt{NoScope: true})
	if err != nil || len(up) > 0 {
		return err
	}
	_, err = r.db.InsertOne(ctx, tblAssign, row.Clone().Set("nguoi_dung_id", uid), database.Opt{NoScope: true})
	if database.CodeOf(err) == "23505" { // 2 lần lưu cùng lúc: lần sau ghi đè
		_, err = r.db.Update(ctx, tblAssign, f, row, database.Opt{NoScope: true})
	}
	return err
}

func (r *pgRepo) DeleteAssign(ctx context.Context, uid string) error {
	// NoScope: super xoá cho công ty bất kỳ; tài khoản đích đã được kiểm thuộc công ty ở service
	_, err := r.db.Remove(ctx, tblAssign, database.Eq("nguoi_dung_id", uid), database.Opt{NoScope: true})
	return err
}

// thieuCotThuongHieuNcc: database chưa chạy migration 0105 (cột user_dezon_suppliers.supplier_brands chưa có).
func thieuCotThuongHieuNcc(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	switch database.CodeOf(err) {
	case "PGRST204", "42703":
		return strings.Contains(m, "supplier_brands") || strings.Contains(m, "thuong_hieu_ncc")
	}
	return (strings.Contains(m, "supplier_brands") || strings.Contains(m, "thuong_hieu_ncc")) && strings.Contains(m, "does not exist")
}

// thieuBangChiDinh: database chưa chạy migration 0104 (bảng user_dezon_suppliers chưa có).
func thieuBangChiDinh(err error) bool {
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	return false
}

// ---------- phạm vi sản phẩm N60 (ProductScopeRepository, product_scope.go) ----------

func (r *pgRepo) ProductScope(ctx context.Context, congTyID, uid string) (*omap.Map, error) {
	// NoScope: đọc cả khi ngữ cảnh chưa có công ty / super xem công ty khác; công ty ghi rõ trong filter
	return first(r.db.Select(ctx, tblPScope, database.SelectOpt{Select: "che_do,thay_dezon",
		Filter: database.Eq("cong_ty_id", congTyID) + "&" + database.Eq("nguoi_dung_id", uid), Limit: 1, NoScope: true}))
}

func (r *pgRepo) SaveProductScope(ctx context.Context, congTyID, uid, mode string, dezon bool, by, at string) error {
	row := omap.Of("cong_ty_id", congTyID, "che_do", mode, "thay_dezon", dezon, "cap_nhat_boi", by, "cap_nhat_luc", at)
	f := database.Eq("nguoi_dung_id", uid)
	// NoScope: super lưu cho công ty bất kỳ; mỗi tài khoản 1 dòng (unique user_id), công ty ghi rõ trong dòng
	up, err := r.db.Update(ctx, tblPScope, f, row, database.Opt{NoScope: true})
	if err != nil || len(up) > 0 {
		return err
	}
	_, err = r.db.InsertOne(ctx, tblPScope, row.Clone().Set("nguoi_dung_id", uid), database.Opt{NoScope: true})
	if database.CodeOf(err) == "23505" { // 2 lần lưu cùng lúc: lần sau ghi đè
		_, err = r.db.Update(ctx, tblPScope, f, row, database.Opt{NoScope: true})
	}
	return err
}

func (r *pgRepo) DeleteProductScope(ctx context.Context, uid string) error {
	// NoScope: super xoá cho công ty bất kỳ; tài khoản đích đã được kiểm cùng công ty ở service
	_, err := r.db.Remove(ctx, tblPScope, database.Eq("nguoi_dung_id", uid), database.Opt{NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil
	}
	return err
}

func (r *pgRepo) AllCompanies(ctx context.Context) ([]*omap.Map, error) {
	// NoScope: super xem mọi công ty (bảng công ty không thuộc công ty)
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,tinh_nang", Order: "ngay_tao.desc", Limit: cmodsMax, NoScope: true})
	return cmodsFull(rows, err)
}

// cmodsMax: trần số dòng đọc lô cho GET /access/company-modules; chạm trần thì báo lỗi thay vì cắt im lặng (đếm sai phân hệ).
const cmodsMax = 5000

func cmodsFull(rows []*omap.Map, err error) ([]*omap.Map, error) {
	if err == nil && len(rows) >= cmodsMax {
		return nil, apperr.New(msgCmodsMax)
	}
	return rows, err
}

func (r *pgRepo) CompanyCeilingRows(ctx context.Context) ([]*omap.Map, error) {
	// NoScope: trần quyền của mọi công ty (chỉ super gọi); chỉ dòng trần công ty (tai_khoan_id null)
	rows, err := r.db.Select(ctx, tblGrants, database.SelectOpt{Select: "cong_ty_id,quyen", Filter: "tai_khoan_id=is.null",
		Order: "id.asc", Limit: cmodsMax, NoScope: true})
	if err != nil && thieuBang(err) {
		return nil, nil // chưa migrate 0052: mọi công ty theo cách cũ
	}
	return cmodsFull(rows, err)
}
