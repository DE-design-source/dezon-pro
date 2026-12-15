package projects

// Lấy ảnh đại diện từ website (POST /api/v1/projects/dezonvn-logos), chạy đồng bộ, tối đa dzLogoTimeout:
//   - suppliers: logo thương hiệu sản phẩm của công ty (trang Nhà cung cấp) từ shop.dezon.vn (NCC, rồi thương hiệu WooCommerce)
//     -> dữ liệu công ty 'nccLogo' {thương hiệu: URL}; chỉ điền thương hiệu chưa có logo.
//   - designers: ảnh KTS / studio (hồ sơ 'ntkInfo' + tên ở ô Kiến trúc sư / Studio của dự án) từ dezon.vn (studio, KTS, nhà sáng tạo)
//     -> hồ sơ chưa có ảnh được điền ảnh, tên chưa có hồ sơ được thêm hồ sơ mới; hồ sơ đã có ảnh giữ nguyên.
// Ảnh tải về kho file của QS (dezonvn/logos/), dữ liệu chỉ ghi đường dẫn /files/... của mình.

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// dzLogoRepo: tên cần ảnh của công ty đang xem.
type dzLogoRepo interface {
	ListBrandNames(ctx context.Context) ([]string, error)
	ListDesignerNames(ctx context.Context) ([]*omap.Map, error)
}

// ListBrandNames: thương hiệu sản phẩm (khác rỗng, không trùng), xếp theo chữ.
func (r *pgRepo) ListBrandNames(ctx context.Context) ([]string, error) {
	rows, err := r.db.Select(ctx, "db_san_pham", database.SelectOpt{Select: "thuong_hieu", Filter: "thuong_hieu=not.is.null"})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, row := range rows {
		if v := jsval.Trim(jsval.S(row.Val("thuong_hieu"))); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out, nil
}

// ListDesignerNames: ô Kiến trúc sư / Studio của mọi dự án (bản nháp) trong công ty.
func (r *pgRepo) ListDesignerNames(ctx context.Context) ([]*omap.Map, error) {
	return r.db.Select(ctx, "du_an", database.SelectOpt{Select: "kien_truc_su,studio", Order: "ngay_tao.asc"})
}

// ImportDezonvnLogos: target = "suppliers" | "designers". Mỗi công ty + loại 1 lượt cùng lúc (đang chạy -> 409).
func (s *Service) ImportDezonvnLogos(ctx context.Context, a *actor.Actor, target any) (*omap.Map, error) {
	t := jsval.Trim(jsval.S(target))
	if t != "suppliers" && t != "designers" {
		return nil, apperr.BadRequest("Thiếu hoặc sai loại cần lấy ảnh")
	}
	key, err := dzCompany(ctx)
	if err != nil {
		return nil, err
	}
	repo, ok := s.repo.(dzLogoRepo)
	if !s.dzOK || !ok || s.dzLogo == nil {
		return nil, apperr.New("Máy chủ chưa nối database")
	}
	if s.dzLogo.files == nil {
		return nil, apperr.E(503, "Máy chủ chưa có kho file để lưu ảnh")
	}
	bk := key + ":" + t
	s.dzLogo.mu.Lock()
	if s.dzLogo.busy[bk] {
		s.dzLogo.mu.Unlock()
		return nil, apperr.E(409, "Đang lấy ảnh từ dezon.vn cho công ty này, chờ lượt hiện tại xong rồi chạy lại")
	}
	s.dzLogo.busy[bk] = true
	s.dzLogo.mu.Unlock()
	defer func() {
		s.dzLogo.mu.Lock()
		delete(s.dzLogo.busy, bk)
		s.dzLogo.mu.Unlock()
	}()
	res := &dzLogoRes{target: t}
	if t == "suppliers" {
		err = s.dzLogoSuppliers(ctx, a, repo, res)
	} else {
		err = s.dzLogoDesigners(ctx, a, repo, res)
	}
	if err != nil {
		return nil, err
	}
	return res.out(), nil
}

// ctySetting: giá trị mới nhất của 1 khoá dữ liệu công ty (chưa có -> nil).
func (s *Service) ctySetting(ctx context.Context, k string) (any, error) {
	rows, err := s.repo.ListCompanySettingKeys(ctx, []string{k}, false)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0].Val("gia_tri"), nil
}

// dzLogoFetch: tải song song các nguồn -> danh sách theo đúng thứ tự lists. Nguồn lỗi ghi vào errors; mọi nguồn lỗi -> 502.
func (s *Service) dzLogoFetch(ctx context.Context, res *dzLogoRes, lists ...dzLogoList) ([][]dzLogoSrc, error) {
	out := make([][]dzLogoSrc, len(lists))
	errs := make([]error, len(lists))
	var wg sync.WaitGroup
	for i, l := range lists {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i], errs[i] = s.dzLogo.fetchLogoList(ctx, l, func(p int, err error) {
				res.addErr("", "Không đọc được trang "+strconv.Itoa(p)+" danh sách "+l.label+": "+err.Error())
			})
		}()
	}
	wg.Wait()
	nOK := 0
	for i, err := range errs {
		if err != nil {
			res.addErr("", "Không đọc được danh sách "+lists[i].label+": "+err.Error())
		} else {
			nOK++
		}
	}
	if nOK == 0 {
		return nil, apperr.E(502, "Không đọc được dữ liệu từ dezon.vn, thử lại sau")
	}
	return out, nil
}

// dzLogoDownload: tải ảnh của các mục khớp; lỗi -> failed + errors. Trả URL trong kho theo it.img.
func (s *Service) dzLogoDownload(ctx context.Context, res *dzLogoRes, names []string, hits []*dzLogoSrc) map[string]string {
	ok, bad := s.dzLogo.saveLogos(ctx, hits)
	for i, it := range hits {
		if err := bad[it.img]; err != nil {
			res.failed++
			res.addErr(names[i], "Không tải được ảnh: "+err.Error())
		}
	}
	return ok
}

// dzWriteCtx: ngữ cảnh ghi kết quả - không theo hạn 3 phút / người gọi ngắt (ảnh đã tải xong thì vẫn lưu).
func dzWriteCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
}

func dzHasStr(v any) bool { return jsval.Trim(jsval.S(v)) != "" }

// dzLogoHas: thương hiệu ten đã có logo trong m. So đúng tên như trang Nhà cung cấp (logos[tên thương hiệu]):
// logo ghi dưới tên khác dấu / hoa thường không hiện cho thương hiệu này nên không tính là đã có.
// Logo do các bản trước của tính năng này lưu (dzLogoOldNcc: .jpg nén mờ, -g.<đuôi> chưa vừa khung) không tính là đã có.
func dzLogoHas(m *omap.Map, ten string) bool {
	return m != nil && dzHasStr(m.Val(ten)) && !dzLogoOldNcc(m.Val(ten))
}

// dzAnhHas: hồ sơ KTS / studio đã có ảnh (ảnh cũ đã nén mờ của tính năng này không tính).
func dzAnhHas(h *omap.Map) bool {
	return h != nil && dzHasStr(h.Val("anh")) && !dzLogoOld(h.Val("anh"))
}

func (s *Service) dzLogoSuppliers(ctx context.Context, a *actor.Actor, repo dzLogoRepo, res *dzLogoRes) error {
	brands, err := repo.ListBrandNames(ctx)
	if err != nil {
		return err
	}
	cur, err := s.ctySetting(ctx, "nccLogo")
	if err != nil {
		return err
	}
	res.total = len(brands)
	var todo []string
	for _, b := range brands {
		if dzLogoHas(jsval.AsMap(cur), b) {
			res.skipped++
		} else {
			todo = append(todo, b)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	fctx, cancel := context.WithTimeout(ctx, dzLogoTimeout)
	defer cancel()
	src, err := s.dzLogoFetch(fctx, res, dzListSuppliers, dzListBrands)
	if err != nil {
		return err
	}
	idxSup, idxBrand := newDzLogoIndex(src[0]), newDzLogoIndex(src[1])
	var names []string
	var hits []*dzLogoSrc
	for _, b := range todo {
		if it := dzLookup(b, idxSup, idxBrand); it != nil {
			names, hits = append(names, b), append(hits, it)
		}
	}
	res.matched = len(hits)
	ok := s.dzLogoDownload(fctx, res, names, hits)
	if len(ok) == 0 {
		return nil
	}
	wctx, wcancel := dzWriteCtx(ctx)
	defer wcancel()
	latest, err := s.ctySetting(wctx, "nccLogo") // đọc lại ngay trước khi ghi: giữ logo / khoá người dùng vừa sửa
	if err != nil {
		return err
	}
	m := omap.New()
	if lm := jsval.AsMap(latest); lm != nil {
		m = lm.Clone()
	}
	n := 0
	for i, b := range names {
		u := ok[hits[i].img]
		if u == "" {
			continue
		}
		if dzLogoHas(m, b) {
			res.skipped++
			continue
		}
		m.Set(b, u)
		n++
	}
	if n == 0 {
		return nil
	}
	if _, err := s.SetProjData(wctx, a, "__cty", "nccLogo", m); err != nil {
		return err
	}
	res.saved = n
	return nil
}

// dzNtkCand: 1 tên KTS / studio trong QS; hs = hồ sơ ntkInfo đã có (nil = chỉ có trong dự án).
type dzNtkCand struct {
	loai, ten string
	hs        *omap.Map
}

// dzNtkKey: khoá hồ sơ theo loại + tên, gom như trang Nhà thiết kế (qbNorm_ của tên đã bỏ khoảng trắng hai đầu).
func dzNtkKey(loai, ten string) string { return loai + "|" + dzQbNorm(strings.TrimSpace(ten)) }

// dzQbNorm: bản Go của qbNorm_ (frontend/src/pages/QS/lib/format.js) - bỏ dấu, đ -> d, chữ thường; giữ khoảng trắng, ký tự.
func dzQbNorm(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		switch {
		case r >= 0x300 && r <= 0x36f:
		case r == 'đ':
			b.WriteByte('d')
		case r == 'Đ':
			b.WriteByte('D')
		default:
			b.WriteRune(r)
		}
	}
	return cases.Lower(language.Und).String(b.String())
}

func (s *Service) dzLogoDesigners(ctx context.Context, a *actor.Actor, repo dzLogoRepo, res *dzLogoRes) error {
	rows, err := repo.ListDesignerNames(ctx)
	if err != nil {
		return err
	}
	cur, err := s.ctySetting(ctx, "ntkInfo")
	if err != nil {
		return err
	}
	var cands []*dzNtkCand
	idx := map[string]*dzNtkCand{}
	add := func(loai, ten string, hs *omap.Map) {
		k := dzNtkKey(loai, ten)
		if ten == "" || dzNameKey(ten) == "" || idx[k] != nil {
			return
		}
		c := &dzNtkCand{loai: loai, ten: ten, hs: hs}
		idx[k] = c
		cands = append(cands, c)
	}
	for _, x := range jsval.AsArray(cur) {
		if h := jsval.AsMap(x); h != nil {
			if l := jsval.S(h.Val("loai")); l == "kts" || l == "studio" {
				add(l, jsval.Trim(jsval.S(h.Val("ten"))), h)
			}
		}
	}
	for _, r := range rows {
		add("kts", jsval.Trim(jsval.S(r.Val("kien_truc_su"))), nil)
		add("studio", jsval.Trim(jsval.S(r.Val("studio"))), nil)
	}
	res.total = len(cands)
	var todo []*dzNtkCand
	for _, c := range cands {
		if dzAnhHas(c.hs) {
			res.skipped++
		} else {
			todo = append(todo, c)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	fctx, cancel := context.WithTimeout(ctx, dzLogoTimeout)
	defer cancel()
	src, err := s.dzLogoFetch(fctx, res, dzListPartners, dzListArchitects, dzListCreators)
	if err != nil {
		return err
	}
	iP, iA, iC := newDzLogoIndex(src[0]), newDzLogoIndex(src[1]), newDzLogoIndex(src[2])
	var names []string
	var hits []*dzLogoSrc
	var hc []*dzNtkCand
	for _, c := range todo {
		var it *dzLogoSrc
		if c.loai == "studio" {
			it = dzLookup(c.ten, iP, iA, iC)
		} else {
			it = dzLookup(c.ten, iA, iC, iP)
		}
		if it != nil {
			names, hits, hc = append(names, c.ten), append(hits, it), append(hc, c)
		}
	}
	res.matched = len(hits)
	ok := s.dzLogoDownload(fctx, res, names, hits)
	if len(ok) == 0 {
		return nil
	}
	wctx, wcancel := dzWriteCtx(ctx)
	defer wcancel()
	n, list, err := s.dzNtkMerge(wctx, res, hc, hits, ok)
	if err != nil || n == 0 {
		return err
	}
	if _, err := s.SetProjData(wctx, a, "__cty", "ntkInfo", list); err != nil {
		return err
	}
	res.saved = n
	return nil
}

// dzNtkMerge: trộn ảnh đã tải vào ntkInfo mới nhất (đọc lại ngay trước khi ghi) -> số hồ sơ đổi, mảng hồ sơ để ghi.
func (s *Service) dzNtkMerge(ctx context.Context, res *dzLogoRes, hc []*dzNtkCand, hits []*dzLogoSrc, ok map[string]string) (int, []any, error) {
	latest, err := s.ctySetting(ctx, "ntkInfo")
	if err != nil {
		return 0, nil, err
	}
	list := []any{}
	byKey := map[string]*omap.Map{}
	for _, x := range jsval.AsArray(latest) {
		h := jsval.AsMap(x)
		if h != nil {
			h = h.Clone()
			if k := dzNtkKey(jsval.S(h.Val("loai")), jsval.Trim(jsval.S(h.Val("ten")))); byKey[k] == nil {
				byKey[k] = h
			}
			list = append(list, h)
			continue
		}
		list = append(list, x)
	}
	base := strconv.FormatInt(time.Now().UnixMilli(), 36)
	n := 0
	for i, c := range hc {
		u := ok[hits[i].img]
		if u == "" {
			continue
		}
		loai := c.loai
		if c.hs == nil && loai != "studio" && hits[i].kind == "partner" {
			loai = "studio"
		}
		if h := byKey[dzNtkKey(loai, c.ten)]; h != nil {
			if dzAnhHas(h) {
				res.skipped++
				continue
			}
			h.Set("anh", u)
			n++
			continue
		}
		if c.hs != nil { // hồ sơ vừa bị xoá trong lúc tải: không tạo lại
			continue
		}
		h := omap.Of("id", "ntk"+base+strconv.Itoa(i), "loai", loai, "ten", c.ten, "website", hits[i].link, "anh", u,
			"gioiThieu", "", "danhGia", 0, "at", s.now())
		byKey[dzNtkKey(loai, c.ten)] = h
		list = append(list, h)
		n++
	}
	return n, list, nil
}
