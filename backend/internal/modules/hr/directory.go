package hr

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
)

var _ contracts.HRProfileReader = (*Service)(nil)

// DirectoryProfile: chỉ chức danh + tên đơn vị (allowlist hiển thị hồ sơ Newsfeed), không đọc lương/PII/chi tiết.
// Thiếu liên kết hồ sơ hoặc đơn vị -> chuỗi rỗng; không kiểm quyền trang HR.
func (s *Service) DirectoryProfile(ctx context.Context, companyID, userID string) (string, string, error) {
	if s.db == nil || companyID == "" || userID == "" {
		return "", "", nil
	}
	rows, err := s.db.Select(ctx, "hr_nhan_vien", database.SelectOpt{
		Select: "chuc_danh,phong_ban",
		Filter: database.Eq("tai_khoan_id", userID) + "&" + database.Eq("cong_ty_id", companyID) + "&trang_thai=neq.left",
		Limit:  1,
	})
	if err != nil || len(rows) == 0 {
		return "", "", err
	}
	jobTitle := jsval.Trim(jsval.Str(rows[0].Val("chuc_danh")))
	deptKey := jsval.Trim(jsval.Str(rows[0].Val("phong_ban")))
	orgUnit := ""
	if deptKey != "" {
		units, err := s.db.Select(ctx, "hr_don_vi", database.SelectOpt{
			Select: "nhan,ten",
			Filter: database.Eq("ma", deptKey) + "&" + database.Eq("cong_ty_id", companyID),
			Limit:  1,
		})
		if err != nil {
			return jobTitle, "", err
		}
		if len(units) > 0 {
			orgUnit = jsval.Trim(jsval.Str(units[0].Val("ten")))
			if orgUnit == "" {
				orgUnit = jsval.Trim(jsval.Str(units[0].Val("nhan")))
			}
		}
	}
	return jobTitle, orgUnit, nil
}
