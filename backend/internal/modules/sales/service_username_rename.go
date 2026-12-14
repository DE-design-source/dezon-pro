package sales

import (
	"context"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.UsernameRenamer = (*Service)(nil)

// renameUsernameIn: mảng người [{name, username?, role?...}] - mục có username (trim) = oldName đổi sang newName;
// giữ thứ tự, các khoá khác và mục khác. Mục chỉ có tên / chuỗi tên không đụng (đổi họ tên là việc của UserRenamed).
func renameUsernameIn(v any, oldName, newName string) ([]any, bool) {
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out, changed := make([]any, len(arr)), false
	for i, x := range arr {
		out[i] = x
		if m, ok := x.(*omap.Map); ok && jsval.Trim(str(m, "username")) == oldName {
			out[i], changed = m.Clone().Set("username", newName), true
		}
	}
	return out, changed
}

// RenameUsername (contracts.UsernameRenamer, gọi qua users khi tên đăng nhập đổi): trong ĐÚNG công ty companyID đổi
// username trong người phụ trách khách (kd_khach_hang.phu_trach) và người làm task (kd_nhiem_vu_kh.phu_trach) - các mục này
// là khoá để báo người được giao, thêm khách vào phạm vi, lọc "việc của tôi". Chạy trong transaction của ctx (không mở mới):
// lượt 1 tìm dòng chứa tên cũ, lượt 2 khoá đúng các dòng đó, đọc lại rồi ghi. Cột chỉ để hiện / ghi vết (nguoi_tao_ten,
// nguoi_viet, nguoi_sua) không phải khoá nên giữ nguyên.
func (s *Service) RenameUsername(ctx context.Context, companyID any, oldName, newName string) error {
	oldName, newName = jsval.Trim(oldName), jsval.Trim(newName)
	if !jsval.Truthy(companyID) || oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	// ngữ cảnh của công ty tài khoản (không phải của người sửa): 2 bảng đều thuộc TenantTables nên chỉ đọc / ghi công ty đó
	ctx = tenant.With(ctx, tenant.Ctx{UID: tenant.UID(ctx), Role: "super", CongTyID: companyID, ViewAs: companyID})
	patch := func(row *omap.Map) *omap.Map {
		p := omap.New()
		if v, ok := renameUsernameIn(row.Val("phu_trach"), oldName, newName); ok {
			p.Set("phu_trach", v)
		}
		return p
	}
	kinds := []renameKind{
		{s.repo.LeadPeople, patch, s.repo.UpdateLead},
		{s.repo.TaskPeople, patch, s.repo.UpdateTask},
	}
	n := make([]int, len(kinds))
	for i, k := range kinds {
		rows, err := k.read(ctx, nil)
		if err != nil {
			return err
		}
		ids := []float64{}
		for _, row := range rows {
			if patch(row).Len() > 0 {
				ids = append(ids, jsval.ToNumber(row.Val("id")))
			}
		}
		if len(ids) == 0 {
			continue
		}
		rows, err = k.read(ctx, ids)
		if err != nil {
			return err
		}
		for _, row := range rows {
			p := patch(row)
			if p.Len() == 0 {
				continue
			}
			if _, err := k.write(ctx, jsval.ToNumber(row.Val("id")), p); err != nil {
				return err
			}
			n[i]++
		}
	}
	if n[0]+n[1] > 0 {
		logger.Info("sales", "đổi tên đăng nhập", oldName, "->", newName, ": khách", n[0], "task", n[1])
	}
	return nil
}
