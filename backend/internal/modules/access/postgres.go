package access

import (
	"context"
	"strings"
	"sync/atomic"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	tblGrants = "phan_quyen"
	tblOwner  = "phan_quyen_chu"
	tblNcc    = "quyen_ncc"
	tblRoles  = "phan_quyen_vai_tro"
)

type pgRepo struct {
	db *database.DB
	// noRoleCol: database chưa migrate 0088 (users chưa có cột vai_tro_id) - nhớ để không thử lại mỗi lần đọc tài khoản
	// (chạy migration xong phải khởi động lại server như mọi cột mới).
	noRoleCol atomic.Bool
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
	return first(r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,tinh_nang", Filter: database.Eq("id", id), Limit: 1,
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

// ---------- giá theo nhà cung cấp (SupplierRepository) ----------

func nccFilter(congTyID, uid string) string {
	return database.Eq("cong_ty_id", congTyID) + "&" + database.Eq("tai_khoan_id", uid)
}

func (r *pgRepo) SupplierScope(ctx context.Context, congTyID, uid string) (*omap.Map, error) {
	// NoScope: AccessChecker được gọi cả khi ngữ cảnh chưa có công ty / super xem công ty khác; công ty ghi rõ trong filter
	return first(r.db.Select(ctx, tblNcc, database.SelectOpt{Select: "tat_ca_ncc,ds_ncc,tai_khoan_ncc,tu_duyet_sp", Filter: nccFilter(congTyID, uid),
		Limit: 1, NoScope: true}))
}

func (r *pgRepo) SaveSupplierScope(ctx context.Context, congTyID, uid string, all, seller bool, suppliers []string, by, at string) error {
	list := make([]any, len(suppliers))
	for i, x := range suppliers {
		list[i] = x
	}
	row := omap.Of("tat_ca_ncc", all, "ds_ncc", list, "tai_khoan_ncc", seller, "nguoi_sua", by, "cap_nhat", at)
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

// SaveSupplierSelfApprove (selfApproveSaver): cờ tự duyệt sản phẩm của tài khoản nhà cung cấp (migration 0093).
func (r *pgRepo) SaveSupplierSelfApprove(ctx context.Context, congTyID, uid string, on bool) error {
	// NoScope: như SaveSupplierScope, công ty ghi rõ trong filter
	_, err := r.db.Update(ctx, tblNcc, nccFilter(congTyID, uid), omap.Of("tu_duyet_sp", on), database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) SupplierNames(ctx context.Context, congTyID string) ([]string, error) {
	// NoScope: super xem tài khoản của công ty bất kỳ; công ty ghi rõ trong filter
	rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "nha_cung_cap", Filter: database.Eq("cong_ty_id", congTyID),
		NoScope: true})
	if database.CodeOf(err) == "22P02" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, x := range rows {
		out[i] = jsval.Str(x.Val("nha_cung_cap"))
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

func (r *pgRepo) CreatorSuppliers(ctx context.Context, congTyIDs []string, username string) ([]string, error) {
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
	rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "nha_cung_cap",
		Filter:  "cong_ty_id=in.(" + strings.Join(parts, ",") + ")&nguoi_tao=ilike." + jsval.EncodeURIComponent(likeExact(username)),
		NoScope: true})
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, x := range rows {
		out[i] = jsval.Str(x.Val("nha_cung_cap"))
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

// thieuBangNcc: database chưa chạy migration 0079 (bảng access_supplier_scopes chưa có).
func thieuBangNcc(err error) bool {
	if err == nil {
		return false
	}
	switch database.CodeOf(err) {
	case "PGRST205", "42P01":
		return true
	}
	m := err.Error()
	return strings.Contains(m, "access_supplier_scopes") && strings.Contains(m, "does not exist")
}

// ---------- vai trò tự tạo (RoleRepository) ----------

const roleCols = "id,ten,cap,quyen,thu_tu"

func (r *pgRepo) Roles(ctx context.Context) ([]*omap.Map, error) {
	// NoScope: bảng vai trò dùng chung mọi công ty (không có cong_ty_id), chỉ super đọc / ghi
	return r.db.Select(ctx, tblRoles, database.SelectOpt{Select: roleCols, Order: "thu_tu.asc,ngay_tao.asc,id.asc", NoScope: true})
}

func (r *pgRepo) RoleByID(ctx context.Context, id string) (*omap.Map, error) {
	if id == "" {
		return nil, nil
	}
	// NoScope: bảng vai trò dùng chung mọi công ty (không có cong_ty_id)
	return first(r.db.Select(ctx, tblRoles, database.SelectOpt{Select: roleCols, Filter: database.Eq("id", id), Limit: 1,
		NoScope: true}))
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
