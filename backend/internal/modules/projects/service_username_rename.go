package projects

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.UsernameRenamer = (*Service)(nil)

// projUserCols: cột lưu tên đăng nhập (actorUser) cần đổi khi tài khoản đổi tên đăng nhập.
//   - du_an.nguoi_tao: khoá "dự án do chính tài khoản tạo" của người xem mặc định "Ẩn" theo thương hiệu (supplier_scope.go); không đổi theo
//     thì tài khoản mất dự án của mình. du_an.nguoi_sua: hiển thị / báo cáo Lark, đổi cùng cho nhất quán.
//   - du_an_data.nguoi_sua, cai_dat_cong_ty.nguoi_sua: chỉ hiển thị, đổi cùng (rẻ, cùng nguồn actorUser).
//
// Giữ nguyên: du_an_history.changed_by_name (bản ghi lịch sử ai làm lúc đó), yeu_cau_sua_du_an.requester_name /
// resolver_name (họ tên hiển thị; yêu cầu tra người gửi theo requester_id).
var projUserCols = [][2]string{{"du_an", "nguoi_tao"}, {"du_an", "nguoi_sua"}, {"du_an_data", "nguoi_sua"},
	{"cai_dat_cong_ty", "nguoi_sua"}, {tblDuyetDz, "nguoi_gui"}}

// userDocKeys: khoá cài đặt dùng chung công ty (getProjData('__cty'), lưu ở cai_dat_cong_ty) có tên đăng nhập trong tài liệu:
//   - mkAds (Marketing > Chi tiêu quảng cáo, AdsSpendTab.jsx): phuTrach {kênh: [tên] hoặc "tên" (bản cũ)}, xemTong, xemHq
//     ([tên] hoặc "tên"); giao diện so khớp không phân biệt hoa thường.
//   - daPhuTrach (ptStore.js, assistant msPhuTrach): {mã bản nháp đầu: {ql, dp, th: [tên]}}, bản cũ {mã: [tên]} = Quản lý.
var userDocKeys = []string{"mkAds", "daPhuTrach"}

// usernameRepo: tuỳ chọn của Repository (pgRepo cài). Repository giả không cài -> RenameUsername không làm gì.
//   - RenameUserCol: đổi cột col của bảng tbl (công ty của ctx) đang bằng oldName (không phân biệt hoa thường) thành newName,
//     trả số dòng đã đổi.
//   - UserDocs: các dòng cai_dat_cong_ty (id, khoa, gia_tri) của công ty trong ctx có khoa thuộc keys.
//   - SaveUserDoc: ghi lại gia_tri của dòng cai_dat_cong_ty id (không đổi cap_nhat / nguoi_sua).
type usernameRepo interface {
	RenameUserCol(ctx context.Context, tbl, col, oldName, newName string) (int, error)
	UserDocs(ctx context.Context, keys []string) ([]*omap.Map, error)
	SaveUserDoc(ctx context.Context, id, giaTri any) error
}

// likeExactName: mẫu ilike khớp đúng chuỗi s (thoát \ % _), như likeExact của access/postgres.go.
func likeExactName(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// userColLoc: điều kiện "cột col bằng name, không phân biệt hoa thường" (giống tầng dữ liệu đọc ilike ở access). Tên có "*"
// (tầng filter đổi * thành % trong ilike) -> so khớp chính xác để không đụng nhầm dòng khác.
func userColLoc(col, name string) string {
	if strings.Contains(name, "*") {
		return database.Eq(col, name)
	}
	return col + "=ilike." + jsval.EncodeURIComponent(likeExactName(name))
}

func (r *pgRepo) RenameUserCol(ctx context.Context, tbl, col, oldName, newName string) (int, error) {
	rows, err := r.db.Update(ctx, tbl, userColLoc(col, oldName), omap.Of(col, newName))
	return len(rows), err
}

func (r *pgRepo) UserDocs(ctx context.Context, keys []string) ([]*omap.Map, error) {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = jsval.EncodeURIComponent(k)
	}
	return r.db.Select(ctx, "cai_dat_cong_ty", database.SelectOpt{Select: "id,khoa,gia_tri",
		Filter: "khoa=in.(" + strings.Join(parts, ",") + ")"})
}

func (r *pgRepo) SaveUserDoc(ctx context.Context, id, giaTri any) error {
	_, err := r.db.Update(ctx, "cai_dat_cong_ty", database.Eq("id", id), omap.Of("gia_tri", giaTri))
	return err
}

// RenameUsername (contracts.UsernameRenamer, gọi qua users.CascadeUsername trong transaction đổi tên đăng nhập): trong
// ĐÚNG công ty companyID đổi các cột ở projUserCols và tên trong tài liệu userDocKeys từ oldName sang newName (so khớp không
// phân biệt hoa thường). Không ghi lịch sử, không đổi cap_nhat. Lỗi trả nguyên để nơi gọi huỷ cả transaction.
func (s *Service) RenameUsername(ctx context.Context, companyID any, oldName, newName string) error {
	oldName, newName = strings.TrimSpace(oldName), strings.TrimSpace(newName)
	if !jsval.Truthy(companyID) || oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	r, ok := s.repo.(usernameRepo)
	if !ok {
		return nil
	}
	// ngữ cảnh của công ty tài khoản (không phải của người sửa): du_an, cai_dat_cong_ty thuộc TenantTables, du_an_data lọc
	// qua dự án cha
	ctx = tenant.With(ctx, tenant.Ctx{UID: tenant.UID(ctx), Role: "super", CongTyID: companyID, ViewAs: companyID})
	for _, tc := range projUserCols {
		if _, err := r.RenameUserCol(ctx, tc[0], tc[1], oldName, newName); err != nil {
			if tc[0] == tblDuyetDz && dzRvThieuBang(err) { // chưa migrate 0100: không có gì để đổi
				continue
			}
			return err
		}
	}
	docs, err := r.UserDocs(ctx, userDocKeys)
	if err != nil {
		return err
	}
	for _, d := range docs {
		v := d.Val("gia_tri")
		var doi bool
		switch jsval.S(d.Val("khoa")) {
		case "mkAds":
			doi = renameMkAds(v, oldName, newName)
		case "daPhuTrach":
			doi = renameDaPhuTrach(v, oldName, newName)
		}
		if !doi {
			continue
		}
		if err := r.SaveUserDoc(ctx, d.Val("id"), v); err != nil {
			return err
		}
	}
	return nil
}

// renameMkAds: đổi tên trong phuTrach (mỗi kênh), xemTong, xemHq của tài liệu mkAds (sửa tại chỗ). true = có đổi.
func renameMkAds(v any, oldName, newName string) bool {
	m := jsval.AsMap(v)
	if m == nil {
		return false
	}
	doi := false
	if pt := jsval.AsMap(m.Val("phuTrach")); pt != nil {
		doi = renameInMap(pt, oldName, newName)
	}
	for _, k := range []string{"xemTong", "xemHq"} {
		if x, ok := m.Get(k); ok {
			if nx, c := renameNames(x, oldName, newName); c {
				m.Set(k, nx)
				doi = true
			}
		}
	}
	return doi
}

// renameDaPhuTrach: đổi tên trong mọi dự án của daPhuTrach: {mã: {ql, dp, th}} hoặc bản cũ {mã: [tên]} (sửa tại chỗ).
// Khoá khác của {ql, dp, th} (nếu có) cũng đổi nếu là tên / danh sách tên. true = có đổi.
func renameDaPhuTrach(v any, oldName, newName string) bool {
	m := jsval.AsMap(v)
	if m == nil {
		return false
	}
	doi := false
	for _, k := range m.Keys() {
		x := m.Val(k)
		if roles := jsval.AsMap(x); roles != nil {
			if renameInMap(roles, oldName, newName) {
				doi = true
			}
			continue
		}
		if nx, c := renameNames(x, oldName, newName); c {
			m.Set(k, nx)
			doi = true
		}
	}
	return doi
}

// renameInMap: mỗi giá trị của m là tên hoặc danh sách tên -> đổi oldName thành newName (sửa tại chỗ). true = có đổi.
func renameInMap(m *omap.Map, oldName, newName string) bool {
	doi := false
	for _, k := range m.Keys() {
		if nx, c := renameNames(m.Val(k), oldName, newName); c {
			m.Set(k, nx)
			doi = true
		}
	}
	return doi
}

// renameNames: x là chuỗi tên hoặc mảng tên; phần tử khớp oldName (không phân biệt hoa thường) thay bằng newName, phần tử
// khác giữ nguyên. Trả giá trị mới và có đổi hay không (mảng sửa tại chỗ).
func renameNames(x any, oldName, newName string) (any, bool) {
	switch t := x.(type) {
	case string:
		if strings.EqualFold(strings.TrimSpace(t), oldName) {
			return newName, true
		}
	case []any:
		doi := false
		for i, e := range t {
			if s, ok := e.(string); ok && strings.EqualFold(strings.TrimSpace(s), oldName) {
				t[i] = newName
				doi = true
			}
		}
		return t, doi
	}
	return x, false
}
