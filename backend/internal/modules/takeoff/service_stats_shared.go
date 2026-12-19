package takeoff

// Dòng gọn của mọi dự án Dezon được chia sẻ cho công ty của phiên trong 1 lần đọc (GET /project-stats không ?maDA= của projects):
// từng dự án như StatLinesOf của chính dự án đó, số lệnh đọc không tăng theo số dự án.

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// statInRepo: đọc 1 trang dòng (cột statCols) chỉ của các mã dự án codes (cài trên pgRepo; kho giả không cài thì đọc cả công ty
// bằng ListAllLines rồi lọc).
type statInRepo interface {
	ListLinesIn(ctx context.Context, codes []string, afterID any, limit int) ([]*omap.Map, error)
}

// ListLinesIn: như ListAllLines, chỉ dòng có ma_du_an thuộc codes.
func (r *pgRepo) ListLinesIn(ctx context.Context, codes []string, afterID any, limit int) ([]*omap.Map, error) {
	parts := make([]string, len(codes))
	for i, v := range codes {
		v = strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `"`, `\"`)
		parts[i] = jsval.EncodeURIComponent(`"` + v + `"`)
	}
	loc := "ma_du_an=in.(" + strings.Join(parts, ",") + ")"
	if afterID != nil {
		loc += "&id=gt." + jsval.EncodeURIComponent(afterID)
	}
	return r.db.Select(ctx, "db_bao_gia", database.SelectOpt{Select: statCols, Filter: loc, Order: "id.asc", Limit: limit})
}

// StatLinesShared: dòng gọn theo mã dự án của các dự án Dezon codes (projects đã kiểm: được chia sẻ, có thật ở công ty chính, không
// trùng mã dự án của công ty của phiên, người xem được thấy). Đọc dưới ctx2 (công ty chính); quyền mục nhỏ của người xem theo ctx (công
// ty của phiên), rồi cắt theo phần như sharedLines. Không chia sẻ "boc" -> rỗng.
func (s *Service) StatLinesShared(ctx, ctx2 context.Context, a *actor.Actor, sh *contracts.DezonShare, codes []string) (map[string][]any, error) {
	if len(codes) == 0 || !sh.Part("boc") {
		return map[string][]any{}, nil
	}
	keep := make(map[string]bool, len(codes))
	for _, c := range codes {
		keep[c] = true
	}
	page := qscore.LIM
	read := func(after any) ([]*omap.Map, error) { return s.repo.ListAllLines(ctx2, after, page) }
	if in, ok := s.repo.(statInRepo); ok {
		read = func(after any) ([]*omap.Map, error) { return in.ListLinesIn(ctx2, codes, after, page) }
	}
	lines, err := statRead(read, page, keep)
	if err != nil {
		return nil, err
	}
	if lines, err = s.VisibleLines(ctx, a, lines); err != nil {
		return nil, err
	}
	return statGroup(shareStrip(lines, sh)), nil
}
