package estimates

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

// ctUserCols: cột công tác lưu tên đăng nhập (whoOf). nguoi_tao là khoá của luật ẩn theo người tạo (owner_items.go):
// không đổi theo thì luật "ẩn giá công tác do X tạo" hết khớp -> lộ giá, người tạo mất quyền với công tác của mình.
// nguoi_sua / nguoi_duyet chỉ hiển thị nhưng đổi cùng cho nhất quán. cong_tac_history.changed_by_name giữ nguyên:
// đó là bản ghi lịch sử (ai làm lúc đó), không phải khoá; lịch sử tra công tác theo id.
var ctUserCols = []string{"nguoi_tao", "nguoi_sua", "nguoi_duyet"}

// usernameRepo: tuỳ chọn của Repository (pgRepo cài): đổi giá trị cột col của mọi công tác (công ty của ctx) đang bằng
// oldName (không phân biệt hoa thường) thành newName, trả số dòng đã đổi. Repository giả không cài -> RenameUsername
// không làm gì.
type usernameRepo interface {
	RenameCongTacUser(ctx context.Context, col, oldName, newName string) (int, error)
}

func (r *pgRepo) RenameCongTacUser(ctx context.Context, col, oldName, newName string) (int, error) {
	rows, err := r.db.Update(ctx, "cong_tac", userMatch(col, oldName), omap.Of(col, newName))
	return len(rows), err
}

// userMatch: điều kiện lọc "cột col bằng tên đăng nhập name, không phân biệt hoa thường" - đúng cách bên đọc luật ẩn
// giá so tên (access: ownerKey ToLower, postgres.go ilike + likeExact). Tên có * (filter đổi * thành % của ilike, không
// thoát được) -> so đúng từng chữ để không khớp lan sang tên khác.
func userMatch(col, name string) string {
	if strings.Contains(name, "*") {
		return database.Eq(col, name)
	}
	return col + "=ilike." + jsval.EncodeURIComponent(likeExact(name))
}

// likeExact: mẫu ilike khớp đúng chuỗi s (thoát \ % _), bản sao của access/postgres.go (hàm đó không xuất ra).
func likeExact(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// RenameUsername (contracts.UsernameRenamer, gọi qua users.CascadeUsername trong transaction đổi tên đăng nhập): trong
// ĐÚNG công ty companyID đổi nguoi_tao / nguoi_sua / nguoi_duyet của công tác từ oldName sang newName. Tên cũ so KHÔNG
// phân biệt hoa thường như bên đọc luật theo người tạo (dòng lưu "Dung.Cu" vẫn đổi, không thì luật hết khớp -> lộ giá).
// Không ghi lịch sử, không đổi ngày cập nhật. Lỗi trả nguyên để nơi gọi huỷ cả transaction.
func (s *Service) RenameUsername(ctx context.Context, companyID any, oldName, newName string) error {
	oldName, newName = strings.TrimSpace(oldName), strings.TrimSpace(newName)
	if !jsval.Truthy(companyID) || oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	r, ok := s.repo.(usernameRepo)
	if !ok {
		return nil
	}
	// ngữ cảnh của công ty tài khoản (không phải của người sửa): cong_tac thuộc TenantTables nên chỉ ghi công ty đó
	ctx = tenant.With(ctx, tenant.Ctx{UID: tenant.UID(ctx), Role: "super", CongTyID: companyID, ViewAs: companyID})
	for _, col := range ctUserCols {
		if _, err := r.RenameCongTacUser(ctx, col, oldName, newName); err != nil {
			return err
		}
	}
	return nil
}
