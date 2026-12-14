package materials

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.UsernameRenamer = (*Service)(nil)

// RenameUsername (contracts.UsernameRenamer, chỉ bản Go): tài khoản đổi tên đăng nhập oldName -> newName (admin sửa,
// super chuyển công ty, super đổi mã công ty) thì đổi theo mọi chỗ module này lưu tên đăng nhập làm khoá, trong công ty
// companyID:
//   - db_san_pham.nguoi_tao: khoá luật "ẩn giá sản phẩm do X tạo" (owner_scope.go) - không đổi thì giá bị lộ và người tạo
//     mất quyền thấy giá của mình;
//   - db_san_pham.nguoi_sua / nguoi_duyet: cho nhất quán;
//   - sp_yeu_thich.nguoi_tao, nhap_cho.nguoi_dung (danh sách chờ lưu của màn Nhập dữ liệu).
//
// Tên cũ so KHÔNG phân biệt hoa thường (userMatch), như bên đọc luật ẩn giá: dòng lưu "Dung.Cu" vẫn được đổi khi tài
// khoản dung.cu đổi tên, không thì luật hết khớp -> lộ giá.
//
// Lịch sử (db_san_pham_history) và yêu cầu xoá là nhật ký, giữ nguyên. Chạy trong transaction của ctx (nơi gọi mở);
// lỗi -> trả lỗi để nơi gọi huỷ cả transaction. companyID falsy hoặc tên không đổi -> không làm gì.
func (s *Service) RenameUsername(ctx context.Context, companyID any, oldName, newName string) error {
	oldName, newName = jsval.Trim(oldName), jsval.Trim(newName)
	if !jsval.Truthy(companyID) || oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	// ngữ cảnh của công ty tài khoản (không phải của người sửa): ba bảng đều thuộc TenantTables nên chỉ ghi công ty đó
	ctx = tenant.With(ctx, tenant.Ctx{UID: tenant.UID(ctx), Role: "super", CongTyID: companyID, ViewAs: companyID})
	cols := []string{"nguoi_duyet"}
	if !s.whoColMissing.Load() { // database cũ thiếu cột nguoi_tao / nguoi_sua (S:488)
		cols = []string{"nguoi_tao", "nguoi_sua", "nguoi_duyet"}
	}
	for _, c := range cols {
		if _, err := s.repo.Update(ctx, "db_san_pham", userMatch(c, oldName), omap.Of(c, newName)); err != nil {
			return err
		}
	}
	if _, err := s.repo.Update(ctx, "sp_yeu_thich", userMatch("nguoi_tao", oldName), omap.Of("nguoi_tao", newName)); err != nil {
		return err
	}
	if err := s.renameDraft(ctx, oldName, newName); err != nil {
		return err
	}
	// danh mục trong bộ đệm còn nguoi_tao cũ: xoá ngay và xoá lại sau commit (request khác có thể nạp lại bản cũ
	// trong lúc transaction chưa xong)
	s.cacheClear()
	if s.db != nil {
		s.db.AfterCommit(ctx, func(context.Context) { s.cacheClear() })
	}
	return nil
}

// renameDraft: nhap_cho mỗi tài khoản 1 dòng, ràng buộc duy nhất (company_id, username) PHÂN BIỆT hoa thường và màn
// Nhập dữ liệu đọc theo đúng tên phiên (service_drafts.go). Vì vậy:
//   - tên mới đã có dòng đúng từng chữ (tài khoản cũ đã xoá trùng tên) -> giữ dòng đó, không ghi đè, chỉ ghi log;
//   - tìm dòng của tên cũ không phân biệt hoa thường; nhiều dòng (vd "a.x" và "A.x") thì chỉ đổi MỘT dòng (ưu tiên dòng
//     đúng từng chữ, không có thì dòng id nhỏ nhất) theo id, để không vi phạm ràng buộc duy nhất làm hỏng cả transaction.
func (s *Service) renameDraft(ctx context.Context, oldName, newName string) error {
	moi, err := s.repo.Select(ctx, "nhap_cho", database.SelectOpt{Select: "id", Filter: database.Eq("nguoi_dung", newName), Limit: 1})
	if err != nil {
		return err
	}
	if len(moi) > 0 {
		logger.Info("materials", "đổi tên đăng nhập", oldName, "->", newName, ": tên mới đã có danh sách chờ lưu, giữ nguyên")
		return nil
	}
	cu, err := s.repo.Select(ctx, "nhap_cho", database.SelectOpt{Select: "id,nguoi_dung", Filter: userMatch("nguoi_dung", oldName), Order: "id.asc"})
	if err != nil || len(cu) == 0 {
		return err
	}
	chon := cu[0]
	for _, r := range cu {
		if jsval.S(r.Val("nguoi_dung")) == oldName {
			chon = r
			break
		}
	}
	_, err = s.repo.Update(ctx, "nhap_cho", database.Eq("id", chon.Val("id")), omap.Of("nguoi_dung", newName))
	return err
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
