package users

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var _ contracts.DirectoryReader = (*Service)(nil)

// DirectoryPeople: allowlist tối thiểu của tài khoản đang hoạt động trong công ty (id, tên, username, phòng ban text).
// Không trả email, số điện thoại, quyền, mật khẩu hay trạng thái khác.
func (s *Service) DirectoryPeople(ctx context.Context, companyID string) ([]contracts.DirectoryPerson, error) {
	if s.db == nil || companyID == "" {
		return []contracts.DirectoryPerson{}, nil
	}
	rows, err := s.db.Select(ctx, "users", database.SelectOpt{
		Select: "id,username,ho_ten,phong_ban",
		Filter: database.Eq("cong_ty_id", companyID) + "&active=eq.true",
		Order:  "ho_ten.asc,username.asc", Limit: 500,
	})
	if err != nil {
		return nil, err
	}
	out := make([]contracts.DirectoryPerson, 0, len(rows))
	for _, r := range rows {
		out = append(out, directoryPersonOf(r))
	}
	return out, nil
}

func (s *Service) DirectoryUser(ctx context.Context, companyID, userID string) (*contracts.DirectoryPerson, error) {
	if s.db == nil || companyID == "" || userID == "" {
		return nil, nil
	}
	rows, err := s.db.Select(ctx, "users", database.SelectOpt{
		Select: "id,username,ho_ten,phong_ban",
		Filter: database.Eq("id", userID) + "&" + database.Eq("cong_ty_id", companyID) + "&active=eq.true", Limit: 1,
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	p := directoryPersonOf(rows[0])
	return &p, nil
}

func directoryPersonOf(r *omap.Map) contracts.DirectoryPerson {
	name := jsval.Trim(jsval.Str(r.Val("ho_ten")))
	username := jsval.Str(r.Val("username"))
	if name == "" {
		name = username
	}
	return contracts.DirectoryPerson{
		ID:         jsval.Str(r.Val("id")),
		Name:       name,
		Username:   username,
		Department: jsval.Trim(jsval.Str(r.Val("phong_ban"))),
	}
}
