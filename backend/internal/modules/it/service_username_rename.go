package it

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// RenameUsername (contracts.UsernameRenamer): đổi mọi chỗ trang IT lưu tên đăng nhập oldName -> newName trong dữ liệu của
// công ty companyID: người tạo snapshot (it_yeu_cau.tk_nguoi_tao), người yêu cầu (it_yeu_cau.nguoi_yeu_cau_tk), người liên quan
// (it_yeu_cau.vai_tro[].people[].username), người viết bình luận (it_binh_luan.tk_nguoi_viet). Chạy trong transaction của ctx
// (nếu có); lỗi trả lên để nơi gọi huỷ cả transaction. Không đổi cap_nhat (đổi tên tài khoản không phải là sửa yêu cầu).
// Cột nguoi_tao lưu id tài khoản, không đổi.
func (s *Service) RenameUsername(ctx context.Context, companyID any, oldName, newName string) error {
	oldName, newName = jsval.Trim(oldName), jsval.Trim(newName)
	if !jsval.Truthy(companyID) || oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	// ngữ cảnh của công ty tài khoản (không phải của người sửa): it_yeu_cau / it_binh_luan thuộc TenantTables nên chỉ đọc / ghi công ty đó
	ctx = tenant.With(ctx, tenant.Ctx{UID: tenant.UID(ctx), Role: "super", CongTyID: companyID, ViewAs: companyID})
	if err := s.repo.RenameRequester(ctx, oldName, newName); err != nil {
		return err
	}
	if err := s.repo.RenameCreator(ctx, oldName, newName); err != nil {
		return err
	}
	if err := s.repo.RenameCommentAuthor(ctx, oldName, newName); err != nil {
		return err
	}
	rows, err := s.repo.ScanTicketUsers(ctx)
	if err != nil {
		return err
	}
	for _, r := range rows {
		roles, changed := renameRoleUsers(r.Val("vai_tro"), oldName, newName)
		if !changed {
			continue
		}
		if _, err := s.repo.UpdateTicket(ctx, jsval.ToNumber(r.Val("id")), omap.Of("vai_tro", roles)); err != nil {
			return err
		}
	}
	return nil
}

// renameRoleUsers: bản sao của vai_tro ([{label, people: [{name, username}]}]) với username oldName đổi thành newName;
// changed = có ít nhất một chỗ đổi. Phần tử không đúng dạng giữ nguyên.
func renameRoleUsers(v any, oldName, newName string) ([]any, bool) {
	roles, _ := v.([]any)
	out := make([]any, 0, len(roles))
	changed := false
	for _, x := range roles {
		m := cloneMap(x)
		if m == nil {
			out = append(out, x)
			continue
		}
		ps, _ := m.Val("people").([]any)
		people := make([]any, 0, len(ps))
		hit := false
		for _, p := range ps {
			pm := cloneMap(p)
			if pm != nil && jsval.Trim(jsval.Str(pm.Val("username"))) == oldName {
				pm.Set("username", newName)
				people = append(people, pm)
				hit = true
				continue
			}
			people = append(people, p)
		}
		if hit {
			m.Set("people", people)
			changed = true
		}
		out = append(out, m)
	}
	return out, changed
}

// cloneMap: bản sao nông của 1 object jsonb (*omap.Map hoặc map[string]any) để sửa không đụng dữ liệu đã đọc.
func cloneMap(v any) *omap.Map {
	if m, ok := v.(*omap.Map); ok {
		return m.Clone()
	}
	return asMap(v)
}

func (r *pgRepo) ScanTicketUsers(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "it_yeu_cau", database.SelectOpt{Select: "id,vai_tro", Order: "id.asc"})
}

func (r *pgRepo) RenameRequester(ctx context.Context, oldName, newName string) error {
	_, err := r.db.Update(ctx, "it_yeu_cau", database.Eq("nguoi_yeu_cau_tk", oldName), omap.Of("nguoi_yeu_cau_tk", newName))
	return err
}

func (r *pgRepo) RenameCreator(ctx context.Context, oldName, newName string) error {
	_, err := r.db.Update(ctx, "it_yeu_cau", database.Eq("tk_nguoi_tao", oldName), omap.Of("tk_nguoi_tao", newName))
	return err
}

func (r *pgRepo) RenameCommentAuthor(ctx context.Context, oldName, newName string) error {
	_, err := r.db.Update(ctx, "it_binh_luan", database.Eq("tk_nguoi_viet", oldName), omap.Of("tk_nguoi_viet", newName))
	return err
}
