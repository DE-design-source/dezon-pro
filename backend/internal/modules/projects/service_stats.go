package projects

// GET /project-stats (chỉ bản Go): số liệu của mọi dự án trong 1 lần gọi cho Bảng điều khiển / danh sách dự án, thay cho GetLinesFor +
// GetProjDataFor từng dự án. Số lệnh đọc database không tăng theo số dự án; quyền + danh mục đọc 1 lần cho cả lô.

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// statDataKeys: khoá dữ liệu rời mà công thức tổng của giao diện đọc, trả nguyên (sau khi cắt quyền). statBriefKeys: chỉ lấy ảnh bìa,
// số ảnh, tên nhà cung cấp.
var (
	statDataKeys  = []string{"phanTho", "ptVat", "bgCfg", "cpCfg"}
	statBriefKeys = []string{"anhDuAn", "nccDezon", "spDezon"}
)

// ProjectStatsFor: {projects: {mã dự án: {lines, data, anh, nAnh, ncc}}, shared}. Chỉ có dự án có dữ liệu, khoá rỗng bỏ. shared = khoá
// công thức từ cài đặt công ty; {...shared, ...data} = phần tương ứng của GetProjDataFor. "_an" (nhóm bị ẩn, như hideBlobs) chỉ theo người
// xem: luôn có ở shared, có ở data khi data có khoá khác. Mức mặc định "Ẩn" theo thương hiệu: chỉ dự án được thấy (duAnThay). Dự án
// Dezon được chia sẻ cho công ty nối sau dự án của công ty (statShared, service_stats_shared.go).
func (s *Service) ProjectStatsFor(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	lv, ok := s.lines.(contracts.LineStatViewer)
	if !ok {
		return nil, apperr.New("Chưa nối bộ đọc dòng bóc tách theo công ty")
	}
	mo, limited, err := s.duAnThay(ctx, a)
	if err != nil {
		return nil, err
	}
	lines, err := lv.StatLinesFor(ctx, a)
	if err != nil {
		return nil, err
	}
	cty, err := s.repo.ListCompanySettingKeys(ctx, statDataKeys, !jsval.Truthy(ctyID(ctx)))
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListAllProjData(ctx, append(slices.Clone(statDataKeys), statBriefKeys...))
	if err != nil {
		if !daDataThieuBang(err) && !daDataCamQuyen(err) { // như GetProjData: chưa cài xong bảng = chưa có dữ liệu
			return nil, err
		}
		rows = nil
	}
	cut, err := s.statCutOf(ctx, a)
	if err != nil {
		return nil, err
	}
	shared := omap.New()
	for _, r := range cty {
		shared.Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	if err := cut.apply(ctx, s, shared); err != nil {
		return nil, err
	}
	if len(cut.an) > 0 {
		shared.Set(anKey, cut.an)
	}
	raw := map[string]*omap.Map{}
	for _, r := range rows {
		ma := jsval.S(r.Val("ma_da"))
		if raw[ma] == nil {
			raw[ma] = omap.New()
		}
		raw[ma].Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	codes := make([]string, 0, len(raw)+len(lines))
	for ma := range raw {
		codes = append(codes, ma)
	}
	for ma := range lines {
		if raw[ma] == nil {
			codes = append(codes, ma)
		}
	}
	slices.Sort(codes)
	out := omap.NewSized(len(codes))
	for _, ma := range codes {
		if limited && !mo[ma] {
			continue
		}
		p := omap.New()
		if ls := lines[ma]; len(ls) > 0 {
			p.Set("lines", ls)
		}
		d := omap.New()
		for _, k := range statDataKeys {
			if v, ok := raw[ma].Get(k); ok {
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
			p.Set("data", d)
		}
		statBrief(p, raw[ma])
		if p.Len() > 0 {
			out.Set(ma, p)
		}
	}
	if err := s.statShared(ctx, a, cut, out); err != nil {
		return nil, err
	}
	return omap.Of("projects", out, "shared", shared), nil
}

// statBrief: thêm vào p ảnh bìa (phần tử đầu của anhDuAn: chuỗi hoặc {url}, như anhUrl_ của giao diện), số ảnh, tên nhà cung cấp trên
// dezon.vn (nccDezon[].ten rồi spDezon[].thuongHieu, không trùng hoa thường).
func statBrief(p, raw *omap.Map) {
	if anh := jsval.AsArray(raw.Val("anhDuAn")); len(anh) > 0 {
		u := anh[0]
		if m := jsval.AsMap(u); m != nil {
			u = m.Val("url")
		}
		if url := jsval.S(u); url != "" {
			p.Set("anh", url)
		}
		p.Set("nAnh", len(anh))
	}
	ncc := []any{}
	seen := map[string]bool{}
	for _, g := range [][2]string{{"nccDezon", "ten"}, {"spDezon", "thuongHieu"}} {
		for _, x := range jsval.AsArray(raw.Val(g[0])) {
			ten := jsval.Trim(jsval.S(jsval.Get(x, g[1])))
			if k := strings.ToLower(ten); ten != "" && !seen[k] {
				seen[k] = true
				ncc = append(ncc, ten)
			}
		}
	}
	if len(ncc) > 0 {
		p.Set("ncc", ncc)
	}
}

// statCut: phần của hideBlobs trong phạm vi statDataKeys, luật đọc 1 lần cho mọi dự án. an = giá trị anKey (không phụ thuộc dự án).
type statCut struct {
	h     blobHide
	ow    *chuView
	ptHid bool
	an    []any
}

func (s *Service) statCutOf(ctx context.Context, a *actor.Actor) (*statCut, error) {
	h, err := s.hideOf(ctx, a)
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	ow, err := s.chuOf(ctx, a, nil)
	if err != nil {
		return nil, err
	}
	c := &statCut{h: h, ow: ow, ptHid: ptCatHidden(cr)}
	c.an = append(h.groups(), catGroups(cr, c.ptHid)...)
	if ow != nil {
		c.an = append(c.an, chuAnG)
	}
	return c, nil
}

// apply: cắt các khoá statDataKeys của d (sửa tại chỗ), cùng thứ tự với hideBlobs. Thư viện công tác chỉ nạp khi có bảng Phần thô.
func (c *statCut) apply(ctx context.Context, s *Service, d *omap.Map) error {
	if c.ptHid {
		d.Delete("phanTho")
	}
	if v, ok := d.Get("phanTho"); ok {
		if c.ow != nil {
			if err := c.ow.load(ctx, s, false, true); err != nil {
				return err
			}
			v = c.ow.pt(v)
		}
		if c.h.pt {
			v = stripPT(v)
		}
		d.Set("phanTho", v)
	}
	if v, ok := d.Get("cpCfg"); ok && c.h.von {
		d.Set("cpCfg", cpCfgWith(v, nil, true))
	}
	return nil
}
