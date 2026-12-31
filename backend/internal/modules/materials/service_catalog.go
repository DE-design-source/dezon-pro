package materials

import (
	"context"
	"sort"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

// spChungID = spChungId_ (S:169-176): id công ty chính (cờ la_cong_ty_chinh, chủ kho sản phẩm chung) nếu công ty hiện hành
// được dùng kho chung; không thì nil. Không có công ty chính = không có kho chung.
func (s *Service) spChungID(ctx context.Context) (any, error) {
	t := tenant.TenantID(ctx)
	if !jsval.Truthy(t) { // super admin xem toàn hệ thống
		return nil, nil
	}
	me, err := s.repo.Select(ctx, "cong_ty", database.SelectOpt{Filter: database.Eq("id", t), Limit: 1, NoScope: true})
	if err != nil {
		return nil, err
	}
	if len(me) == 0 || me[0].Val("dung_sp_dezon") != true {
		return nil, nil
	}
	// NoScope: công ty chính là công ty khác công ty đang đăng nhập (kho chung xuyên công ty), lọc tường minh theo cờ
	dz, err := s.repo.Select(ctx, "cong_ty", database.SelectOpt{Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil {
		return nil, err
	}
	if len(dz) == 0 || jsval.ToString(dz[0].Val("id")) == jsval.ToString(t) { // chính công ty chính thì thôi
		return nil, nil
	}
	return dz[0].Val("id"), nil
}

func khoaBienThe(p *omap.Map) string {
	return jsval.ToString(p.Val("ma")) + "|" + jsval.ToString(p.Val("congSuat")) + "|" + jsval.ToString(p.Val("nhietDo")) + "|" +
		jsval.ToString(p.Val("gocChieu")) + "|" + jsval.ToString(p.Val("mauSac"))
}

// coTrucKichThuoc: kích thước là trục biến thể khi ngành vs / sơn hoặc dòng có kích thước - cùng điều kiện của
// SaveDbProduct (service_write.go); ngành trống thì suy từ hạng mục như SaveDbProduct.
func coTrucKichThuoc(r *omap.Map) bool {
	ng := r.Val("nganh")
	if !jsval.Truthy(ng) {
		ng = categories.NganhCua("", r.Val("hang_muc"))
	}
	return ng == "vs" || ng == "son" || ng == "son2" || jsval.Truthy(r.Val("kich_thuoc"))
}

// biDe: dòng kho chung r (dạng cột) bị sản phẩm riêng che - kichThuocs là kích thước của các sản phẩm riêng cùng
// khoaBienThe. Không có trục kích thước thì cùng khoaBienThe là đủ; có thì kích thước phải bằng nhau (rỗng = null).
func biDe(kichThuocs []string, r *omap.Map) bool {
	if len(kichThuocs) == 0 {
		return false
	}
	if !coTrucKichThuoc(r) {
		return true
	}
	kt := jsval.S(r.Val("kich_thuoc"))
	for _, x := range kichThuocs {
		if x == kt {
			return true
		}
	}
	return false
}

// ghepKhoChung: phần try của getProducts (S:181-194) - kèm kho chung của Dezon (chỉ đọc) nếu công ty được bật quyền.
func (s *Service) ghepKhoChung(ctx context.Context, out []any) ([]any, error) {
	dzID, err := s.spChungID(ctx)
	if err != nil || !jsval.Truthy(dzID) {
		return out, err
	}
	shared, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("cong_ty_id", dzID),
		Order: "ten_sp.asc", Limit: qscore.LIM, NoScope: true})
	if err != nil {
		return out, err
	}
	// bản chép ở kho Dezon của SP do chính công ty này tạo (duyệt lên kho Dezon, service_dezon_publish.go): còn bản gốc thì bỏ.
	// Không nối chia sẻ Dezon (share nil, test golden đối chiếu Node) thì không có việc duyệt lên kho Dezon: bỏ qua.
	var cuaMinh map[string]bool
	if s.share != nil {
		if cuaMinh, err = s.banChepCuaMinh(ctx, out); err != nil {
			return out, err
		}
	}
	// sản phẩm riêng đè kho chung khi trùng ĐỦ khoá kiểm trùng của bản sao riêng (trungBienThe): mã + 4 trục,
	// thêm kích thước khi dòng kho chung có trục này. Chỉ so mã + 4 trục (như Node) thì sao chép biến thể 15L
	// làm ẩn luôn biến thể 1L / 5L cùng mã (M10.1).
	has := map[string][]string{}
	for _, p := range out {
		m := p.(*omap.Map)
		k := khoaBienThe(m)
		has[k] = append(has[k], jsval.S(m.Val("kichThuocVS")))
	}
	for _, r := range shared {
		if cuaMinh[jsval.ToString(r.Val("id"))] {
			continue
		}
		o := prodToObj(r)
		if biDe(has[khoaBienThe(o)], r) {
			continue
		}
		o.Set("spChung", true) // của kho chung: KHÔNG cho sửa / xoá
		out = append(out, o)
	}
	col := collate.New(language.Vietnamese) // localeCompare(..., 'vi'); Collator không dùng chung giữa các goroutine
	sort.SliceStable(out, func(i, j int) bool {
		return col.CompareString(jsval.ToString(out[i].(*omap.Map).Val("ten")), jsval.ToString(out[j].(*omap.Map).Val("ten"))) < 0
	})
	return out, nil
}

// GetProducts = getProducts (S:177-200): danh mục + kho chung + dấu yêu thích / combo; luôn đọc lại và ghi đè cache.
// Dòng kho chung theo mức thương hiệu Dezon của công ty (capChiaSe, dezon_share.go); cache giữ bản đủ giá.
func (s *Service) GetProducts(ctx context.Context) ([]any, error) {
	sh, err := s.shareOf(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.getProducts(ctx)
	if err != nil {
		return nil, err
	}
	return s.capChiaSe(ctx, sh, out), nil
}

// getProducts: phần đọc database của GetProducts (chưa áp mức thương hiệu Dezon), ghi đè cache.
func (s *Service) getProducts(ctx context.Context) ([]any, error) {
	ctx = context.WithoutCancel(ctx) // người hỏi ngắt giữa chừng thì cache chung của công ty vẫn đủ dấu yêu thích / combo
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Order: "ten_sp.asc", Limit: qscore.LIM})
	if err != nil {
		return nil, err
	}
	rows = qscore.ChamTran(rows, qscore.LIM, "Danh mục sản phẩm")
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = prodToObj(r)
	}
	out, err = s.ghepKhoChung(ctx, out)
	if err != nil && !strings.Contains(err.Error(), "dung_sp_dezon") { // chỉ bỏ qua khi chưa có cột dung_sp_dezon
		return nil, err
	}
	s.stampYeuThich(ctx, out)
	s.stampCombo(ctx, out)
	k := ckey(ctx)
	s.mu.Lock()
	s.cache[k], s.cacheAt[k] = out, jsval.NowMs()
	s.visClear(k)
	s.mu.Unlock()
	return out, nil
}

// GetProductsCached = getProductsCached (S:209-213): bản cache 5 phút; trả CHÍNH slice trong cache (chỉ đọc). Công ty có thương
// hiệu kho chung dưới mức price: slice mới đã áp mức (capChiaSe), phần tử vẫn chỉ đọc.
func (s *Service) GetProductsCached(ctx context.Context) ([]any, error) {
	sh, err := s.shareOf(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.productsNho(ctx)
	if err != nil {
		return nil, err
	}
	return s.capChiaSe(ctx, sh, c), nil
}

// productsNho: danh mục đủ giá trong cache 5 phút (chưa áp mức thương hiệu Dezon).
func (s *Service) productsNho(ctx context.Context) ([]any, error) {
	k := ckey(ctx)
	s.mu.Lock()
	c, ok := s.cache[k]
	at := s.cacheAt[k]
	s.mu.Unlock()
	if !ok || jsval.NowMs()-at >= 300000 {
		return s.getProducts(ctx)
	}
	return c, nil
}

// HiddenShared (contracts.HiddenSharedReader): dòng kho chung Dezon mức Ẩn với người gọi, tức phần capChiaSe đã bỏ.
func (s *Service) HiddenShared(ctx context.Context) ([]any, error) {
	sh, err := s.shareOf(ctx)
	if err != nil || !coGioiHanTH(sh) {
		return nil, err
	}
	c, err := s.productsNho(ctx)
	if err != nil {
		return nil, err
	}
	var out []any
	for _, p := range c {
		if m := jsval.AsMap(p); m != nil && m.Val("spChung") == true &&
			sh.ProductLevelOf(jsval.S(m.Val("thuongHieu")), jsval.S(m.Val("ncc"))) == "hidden" {
			out = append(out, p)
		}
	}
	return out, nil
}

// GetCatalogSheets = getCatalogSheets (S:214-219): danh sách nhom không trùng, theo thứ tự xuất hiện.
func (s *Service) GetCatalogSheets(ctx context.Context) ([]any, error) {
	prods, err := s.GetProductsCached(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := []any{}
	for _, p := range prods {
		g := p.(*omap.Map).Val("nhom")
		if k := jsval.ToString(g); jsval.Truthy(g) && !seen[k] {
			seen[k] = true
			out = append(out, g)
		}
	}
	return out, nil
}

// BuildCatalog = buildCatalog (S:220).
func (s *Service) BuildCatalog(ctx context.Context) (*omap.Map, error) {
	s.cacheClear()
	p, err := s.GetProducts(ctx)
	if err != nil {
		return nil, err
	}
	return omap.Of("count", float64(len(p))), nil
}

// ytIDs = ytIds_ (S:723-729): tập id sản phẩm yêu thích của công ty; lỗi (bảng chưa tạo) -> ok = false.
func (s *Service) ytIDs(ctx context.Context) (map[string]bool, bool) {
	rows, err := s.repo.Select(ctx, "sp_yeu_thich", database.SelectOpt{Select: "sp_id", Limit: qscore.LIM})
	if err != nil {
		return nil, false
	}
	set := map[string]bool{}
	for _, r := range rows {
		set[jsval.ToString(r.Val("sp_id"))] = true
	}
	return set, true
}

// stampCombo = stampCombo_ (S:732-746): comboN = số đối tác combo khác nhau, đếm cả hai chiều.
func (s *Service) stampCombo(ctx context.Context, list []any) {
	rows, err := s.repo.Select(ctx, "sp_combo", database.SelectOpt{Select: "sp_id,sp_kem_id", Limit: qscore.LIM, NoScope: true})
	if err != nil { // chưa có bảng sp_combo -> bỏ qua
		return
	}
	cnt := map[string]map[string]bool{}
	add := func(a, b string) {
		if cnt[a] == nil {
			cnt[a] = map[string]bool{}
		}
		cnt[a][b] = true
	}
	for _, r := range rows {
		a, b := jsval.ToString(r.Val("sp_id")), jsval.ToString(r.Val("sp_kem_id"))
		if a == b {
			continue
		}
		add(a, b)
		add(b, a)
	}
	for _, p := range list {
		m := p.(*omap.Map)
		m.Set("comboN", float64(len(cnt[jsval.ToString(m.Val("recordId"))])))
	}
}

// stampYeuThich = stampYeuThich_ (S:747-751).
func (s *Service) stampYeuThich(ctx context.Context, list []any) {
	set, ok := s.ytIDs(ctx)
	if !ok {
		return
	}
	for _, p := range list {
		m := p.(*omap.Map)
		m.Set("yeuThich", set[jsval.ToString(m.Val("recordId"))])
	}
}
