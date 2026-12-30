package notifications

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/omap"
)

type pgRepo struct{ db *database.DB }

func newPgRepo(db *database.DB) Repository { return &pgRepo{db: db} }

func (r *pgRepo) AdminUsers(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "users", database.SelectOpt{Filter: database.Eq("role", "admin")})
}

func (r *pgRepo) Insert(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, "notifications", row)
	return err
}

// Các hàm dưới đọc / sửa thông báo CỦA CHÍNH người nhận nên không lọc theo công ty hiện hành: dòng thông báo mang
// cong_ty_id của người gửi (vd chờ duyệt sản phẩm gửi cho super từ công ty khác), lọc theo công ty thì chuông của người
// nhận bỏ sót. Điều kiện user_id = người đang đăng nhập (uuid duy nhất toàn hệ thống) luôn có trong bộ lọc, nên không
// đọc / sửa được thông báo của người khác.

func (r *pgRepo) UnreadIDs(ctx context.Context, uid any) ([]*omap.Map, error) {
	return r.db.Select(ctx, "notifications", database.SelectOpt{
		Select: "id", Filter: database.Eq("user_id", uid) + "&" + database.Eq("is_read", false), Limit: 500,
		NoScope: true}) // thông báo của riêng người nhận, xuyên công ty; điều kiện user_id tường minh
}

func (r *pgRepo) ListByUser(ctx context.Context, uid any, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, "notifications", database.SelectOpt{
		Filter: database.Eq("user_id", uid), Order: "created_at.desc", Limit: limit,
		NoScope: true}) // thông báo của riêng người nhận, xuyên công ty; điều kiện user_id tường minh
}

func (r *pgRepo) MarkRead(ctx context.Context, id, uid any) error {
	_, err := r.db.Update(ctx, "notifications", database.Eq("id", id)+"&"+database.Eq("user_id", uid), omap.Of("is_read", true),
		database.Opt{NoScope: true}) // chỉ dòng của chính người nhận (điều kiện user_id tường minh), xuyên công ty
	return err
}

func (r *pgRepo) MarkAllRead(ctx context.Context, uid any) error {
	_, err := r.db.Update(ctx, "notifications", database.Eq("user_id", uid)+"&"+database.Eq("is_read", false), omap.Of("is_read", true),
		database.Opt{NoScope: true}) // chỉ dòng của chính người nhận (điều kiện user_id tường minh), xuyên công ty
	return err
}

func (r *pgRepo) UnreadOfKind(ctx context.Context, uid any, kind string) ([]*omap.Map, error) {
	return r.db.Select(ctx, "notifications", database.SelectOpt{Select: "ref_id",
		Filter: database.Eq("user_id", uid) + "&" + database.Eq("is_read", false) + "&" + database.Eq("kind", kind), Limit: 500,
		NoScope: true}) // thông báo của riêng người nhận, xuyên công ty; điều kiện user_id tường minh
}

func (r *pgRepo) MarkRefRead(ctx context.Context, uid any, kind, ref string) error {
	_, err := r.db.Update(ctx, "notifications", database.Eq("user_id", uid)+"&"+database.Eq("is_read", false)+"&"+database.Eq("kind", kind)+
		"&"+database.Eq("ref_id", ref), omap.Of("is_read", true),
		database.Opt{NoScope: true}) // chỉ dòng của chính người nhận (điều kiện user_id tường minh), xuyên công ty
	return err
}
