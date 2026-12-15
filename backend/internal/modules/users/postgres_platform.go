package users

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

// NoScope ở cả file: tài khoản cấp hệ thống (super, Mod) không nằm trong phạm vi công ty nào; route gắn RequireSuper.

func (r *pgRepo) PlatformUsers(ctx context.Context) ([]*omap.Map, error) {
	opt := database.SelectOpt{Filter: "role=eq.super", Order: "created_at.asc", Limit: 500, NoScope: true}
	out, err := r.db.Select(ctx, "users", opt)
	if err != nil {
		return nil, err
	}
	opt.Filter = "mod_he_thong=eq.true"
	mods, err := r.db.Select(ctx, "users", opt)
	if err != nil {
		return nil, err
	}
	return append(out, mods...), nil
}

func (r *pgRepo) ModCompanies(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "mod_cong_ty", database.SelectOpt{Select: "tai_khoan_id,cong_ty_id", Order: "id.asc", NoScope: true})
}

func (r *pgRepo) ReplaceModCompanies(ctx context.Context, uid any, companyIDs []string, by string) error {
	if _, err := r.db.Remove(ctx, "mod_cong_ty", database.Eq("tai_khoan_id", uid), database.Opt{NoScope: true}); err != nil {
		return err
	}
	for _, id := range companyIDs {
		if _, err := r.db.InsertOne(ctx, "mod_cong_ty", omap.Of("tai_khoan_id", uid, "cong_ty_id", id, "nguoi_tao", by),
			database.Opt{NoScope: true}); err != nil {
			return err
		}
	}
	return nil
}
