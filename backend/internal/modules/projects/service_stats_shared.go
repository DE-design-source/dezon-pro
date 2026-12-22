package projects

// GET /project-stats không ?maDA=: thêm số liệu của mọi dự án Dezon được chia sẻ cho công ty của phiên (shared_project.go) vào
// "projects", mỗi dự án trùng với ?maDA= của chính nó (ProjectStatsOf). Đọc gộp: danh sách dự án 2 lệnh (của mình, của công ty chính),
// dòng 1 lượt đọc (takeoff StatLinesShared), dữ liệu rời 1 lệnh; không tăng theo số dự án.

import (
	"context"
	"maps"
	"slices"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// lineStatShared (takeoff, phần tuỳ chọn của contracts.LineReader): dòng gọn của nhiều dự án Dezon được chia sẻ, đọc dưới ctx2.
type lineStatShared interface {
	StatLinesShared(ctx, ctx2 context.Context, a *actor.Actor, sh *contracts.DezonShare, codes []string) (map[string][]any, error)
}

// statDataInRepo: dữ liệu rời (khoá keys) chỉ của các dự án codes (cài trên pgRepo; kho giả không cài thì đọc ListAllProjData rồi lọc).
type statDataInRepo interface {
	ListProjDataIn(ctx context.Context, codes, keys []string) ([]*omap.Map, error)
}

func (r *pgRepo) ListProjDataIn(ctx context.Context, codes, keys []string) ([]*omap.Map, error) {
	loc := "ma_da=in.(" + quotedIn(codes) + ")&khoa=in.(" + strings.Join(keys, ",") + ")"
	return r.db.Select(ctx, "du_an_data", database.SelectOpt{Select: "ma_da,khoa,gia_tri", Filter: loc})
}

// statShared: thêm vào out dự án Dezon được chia sẻ (cùng điều kiện với SharedProject: được chia sẻ, có thật ở công ty chính, không trùng
// mã dự án của mình, người xem thấy được danh sách). Không chia sẻ / công ty chính / chưa chọn công ty: không đổi gì.
func (s *Service) statShared(ctx context.Context, a *actor.Actor, cut *statCut, out *omap.Map) error {
	sh, err := s.shareOf(ctx)
	if err != nil {
		return err
	}
	peers, err := s.peersOf(ctx)
	if err != nil || (sh == nil && peers == nil) {
		return err
	}
	if ok, err := s.canSeeShared(ctx, a); err != nil || !ok {
		return err
	}
	own, err := s.repo.ListProjectBriefs(ctx)
	if err != nil {
		return err
	}
	mine := map[string]bool{}
	for _, r := range own {
		mine[jsval.S(r.Val("ma_da"))] = true
	}
	if sh != nil {
		main, err := s.repo.ListProjectBriefs(mainCtx(ctx, sh.MainID))
		if err != nil {
			return err
		}
		codes := []string{}
		for _, r := range main {
			ma := jsval.S(r.Val("ma_da"))
			if ma != "" && !mine[ma] && sh.ProjectShared(ma) {
				mine[ma] = true // không lặp mã
				codes = append(codes, ma)
			}
		}
		if err := s.statSharedOf(ctx, a, cut, sh, codes, out); err != nil {
			return err
		}
	}
	if peers == nil {
		return nil
	}
	// dự án chung: gộp theo công ty sở hữu, mỗi công ty 1 lượt đọc dòng + 1 lượt đọc dữ liệu rời
	byCo := map[string][]string{}
	for _, ma := range peers.codes {
		if co := peers.owner(ma); !mine[ma] {
			byCo[co] = append(byCo[co], ma)
		}
	}
	for _, co := range slices.Sorted(maps.Keys(byCo)) {
		if err := s.statSharedOf(ctx, a, cut, peers.share(co, byCo[co]...), byCo[co], out); err != nil {
			return err
		}
	}
	return nil
}

// statSharedOf: thêm vào out số liệu các dự án codes của công ty sh.MainID, cắt theo phần của sh.
func (s *Service) statSharedOf(ctx context.Context, a *actor.Actor, cut *statCut, sh *contracts.DezonShare, codes []string, out *omap.Map) error {
	if len(codes) == 0 {
		return nil
	}
	ctx2 := mainCtx(ctx, sh.MainID)
	slices.Sort(codes)
	var lines map[string][]any
	var err error
	if sh.Part("boc") {
		lv, ok := s.lines.(lineStatShared)
		if !ok {
			return apperr.New("Chưa nối bộ đọc dòng bóc tách theo công ty")
		}
		if lines, err = lv.StatLinesShared(ctx, ctx2, a, sh, codes); err != nil {
			return err
		}
	}
	raws, err := s.sharedRaws(ctx2, sh, codes)
	if err != nil {
		return err
	}
	for _, ma := range codes {
		p, err := s.sharedStat(ctx, cut, sh, lines[ma], raws[ma])
		if err != nil {
			return err
		}
		if p.Len() > 0 {
			out.Set(ma, p)
		}
	}
	return nil
}

// sharedRaws: như sharedRaw cho nhiều dự án trong 1 lệnh đọc, chỉ các khoá số liệu (statDataKeys + statBriefKeys).
func (s *Service) sharedRaws(ctx2 context.Context, sh *contracts.DezonShare, codes []string) (map[string]*omap.Map, error) {
	keys := append(slices.Clone(statDataKeys), statBriefKeys...)
	var rows []*omap.Map
	var err error
	if in, ok := s.repo.(statDataInRepo); ok {
		rows, err = in.ListProjDataIn(ctx2, codes, keys)
	} else {
		rows, err = s.repo.ListAllProjData(ctx2, keys)
	}
	if err != nil {
		if !daDataThieuBang(err) && !daDataCamQuyen(err) {
			return nil, err
		}
		rows = nil
	}
	keep := make(map[string]bool, len(codes))
	for _, c := range codes {
		keep[c] = true
	}
	raw := map[string]*omap.Map{}
	for _, r := range rows {
		ma := jsval.S(r.Val("ma_da"))
		if !keep[ma] {
			continue
		}
		if raw[ma] == nil {
			raw[ma] = omap.New()
		}
		raw[ma].Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	out := make(map[string]*omap.Map, len(raw))
	for ma, m := range raw {
		out[ma] = shareRaw(m, sh)
	}
	return out, nil
}

// sharedStat: {lines, data, anh, nAnh, ncc} của 1 dự án Dezon được chia sẻ từ dòng gọn ls và dữ liệu rời đã lọc theo phần raw. Chung cho
// bản gộp và ?maDA= để hai đường luôn ra cùng kết quả.
func (s *Service) sharedStat(ctx context.Context, cut *statCut, sh *contracts.DezonShare, ls []any, raw *omap.Map) (*omap.Map, error) {
	if raw == nil {
		raw = omap.New()
	}
	p := omap.New()
	if len(ls) > 0 {
		p.Set("lines", ls)
	}
	d := omap.New()
	for _, k := range statDataKeys {
		if v, ok := raw.Get(k); ok {
			d.Set(k, v)
		}
	}
	if err := cut.apply(ctx, s, d); err != nil {
		return nil, err
	}
	if d.Len() > 0 {
		if len(cut.an) > 0 {
			d.Set(anKey, cut.an)
		}
		addGroups(d, shareGroups(sh))
		p.Set("data", d)
	}
	statBrief(p, raw)
	return p, nil
}
