package materials

import (
	"context"
	"strings"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// Mục nhỏ của phân quyền (cấp 4, chỉ bản Go): tài khoản bị ẩn cả nhóm số nhạy cảm (contracts.SecureHidden: von = giá đại lý /
// chiết khấu đại lý, giaNCC = giá bán lẻ) thì máy chủ không gửi số (số -> 0, chuỗi của raw -> "", giữ nguyên khoá và thứ tự);
// lệnh ghi bỏ qua nhãn bị ẩn để giá đang lưu không bị đè, sửa cột chỉ bị bỏ quyền sửa (contracts.ItemDenied) thì báo 403.
// Chưa nối Access / không bị bỏ mục nào = không chép, không đọc thêm database. Lọc ở cổng rpc / REST (...For), hàm đọc lõi
// giữ nguyên.

// spAn: mặt nạ nhóm số bị ẩn.
type spAn uint8

const (
	anVon spAn = 1 << iota
	anGia
)

// cotNhayCam: cột -> nhóm số nhạy cảm (raw của prodToObj và dòng thô). gia_dai_ly là cột tự tính.
var cotNhayCam = map[string]spAn{"ck_dai_ly_pct": anVon, "gia_dai_ly": anVon, "gia_ban_le": anGia, "gia_ban_bo_nguon": anGia}

// khoaNhayCam: khoá của prodToObj; donGiaVon và donGiaBan của sản phẩm đều là giá đại lý.
var khoaNhayCam = map[string]spAn{"ckDaiLy": anVon, "donGiaVon": anVon, "donGiaBan": anVon, "giaBanLe": anGia}

// spItemCot: cột có mục riêng ở tab Danh sách sản phẩm -> nhãn mục (access/catalog.json).
var spItemCot = map[string]string{
	"ma_sp": "Mã sản phẩm", "thuong_hieu": "Thương hiệu", "nha_cung_cap": "Nhà cung cấp", "hang_muc": "Hạng mục",
	"dong_sp": "Dòng sản phẩm", "nhom_sp": "Nhóm sản phẩm", "gia_ban_le": "Giá bán lẻ", "ck_dai_ly_pct": "%Chiết khấu",
	"gia_ban_bo_nguon": "Giá bán bộ nguồn", "dvt": "Đơn vị tính", "trang_thai": "Trạng thái KD", "ghi_chu": "Ghi chú",
	"tinh_nang": "Tính năng",
}

// nhapItemCot: cột có mục riêng ở tab Nhập dữ liệu (chỉ có quyền xem = thấy ô nhập).
var nhapItemCot = map[string]string{"gia_ban_le": "giaBanLe", "ck_dai_ly_pct": "ckDaiLy"}

// spItem: cột -> (khoá mục, nhãn) của tab sanpham; "" = không có mục (tên, ngành).
func spItem(col string) (item, nhan string) {
	if n, ok := spItemCot[col]; ok {
		return col, n
	}
	switch col {
	case "", "ten_sp", "nganh":
		return "", ""
	case "anh_sp": // mục chỉ có quyền xem
		return "thumb", "Ảnh"
	case "link_datasheet", "thong_so_file", "huong_dan_lap_dat", "file_ban_ve":
		return "taiLieu", "Tài liệu"
	}
	return "thongSo", "Thông số kỹ thuật"
}

func khongDuocSua(nhan string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền sửa " + nhan + " ở QS")
}

// anCua: nhóm số bị ẩn với a (0 = không ẩn gì). Lỗi đọc quyền trả ra cho nơi gọi báo lỗi, không coi là bị ẩn: gửi số 0 (đọc) hay
// bỏ nhãn giá (ghi) lúc đó làm tài khoản không bị ẩn gì mất giá.
func (s *Service) anCua(ctx context.Context, a *actor.Actor) (m spAn, err error) {
	if s.access == nil || a == nil {
		return 0, nil
	}
	for _, g := range []struct {
		secure string
		an     spAn
	}{{"von", anVon}, {"giaNCC", anGia}} {
		hid, err := contracts.SecureHiddenErr(s.access, ctx, a, "qs", g.secure)
		if err != nil {
			return 0, err
		}
		if hid {
			m |= g.an
		}
	}
	return m, nil
}

func (s *Service) itemDenied(ctx context.Context, a *actor.Actor, tab, item, action string) bool {
	return item != "" && contracts.ItemDenied(s.access, ctx, a, "qs", tab, item, action)
}

// chepShape: bản sao của m dùng chung bộ khoá (sh nhớ theo lượt) để cả danh mục không phải lập lại khoá cho từng sản phẩm.
func chepShape(m *omap.Map, sh map[string]*omap.Shape) *omap.Map {
	keys := m.Keys()
	id := strings.Join(keys, "\x00")
	p := sh[id]
	if p == nil {
		p = omap.NewShape(keys...)
		sh[id] = p
	}
	vals := make([]any, 0, len(keys))
	m.Each(func(_ string, v any) { vals = append(vals, v) })
	return p.Map(vals)
}

// anSP: bản sao của sản phẩm (kể cả raw) đã bỏ số bị ẩn; không sửa p (có thể là bản trong cache).
func anSP(p *omap.Map, an spAn, sh map[string]*omap.Shape) *omap.Map {
	if p == nil {
		return nil
	}
	out := chepShape(p, sh)
	for k, g := range khoaNhayCam {
		if an&g != 0 && out.Has(k) {
			out.Set(k, 0.0)
		}
	}
	if raw := jsval.AsMap(p.Val("raw")); raw != nil {
		r := chepShape(raw, sh)
		for c, g := range cotNhayCam {
			if an&g != 0 && r.Has(c) {
				r.Set(c, "")
			}
		}
		out.Set("raw", r)
	}
	return out
}

type visKey struct {
	ct string
	an spAn
}

// visClear: bỏ bản đã ẩn số (kể cả bản ẩn giá theo mức thương hiệu Dezon) của 1 công ty; gọi khi đang giữ s.mu.
func (s *Service) visClear(ct string) {
	for _, an := range []spAn{anVon, anGia, anVon | anGia} {
		delete(s.vis, visKey{ct, an})
	}
	delete(s.shareVis, ct)
}

// anDS: danh mục đã ẩn số. Nhớ bản đã ẩn theo (công ty, mặt nạ) và con trỏ sản phẩm gốc; GetProducts / cacheClear xoá.
func (s *Service) anDS(ctx context.Context, an spAn, list []*omap.Map) []*omap.Map {
	k := visKey{ckey(ctx), an}
	s.mu.Lock()
	cu := s.vis[k]
	s.mu.Unlock()
	out := make([]*omap.Map, len(list))
	moi := false
	sh := map[string]*omap.Shape{}
	for i, p := range list {
		if c, ok := cu[p]; ok {
			out[i] = c
			continue
		}
		out[i], moi = anSP(p, an, sh), true
	}
	if moi { // có sản phẩm mới -> thay bản nhớ; map đã đưa vào s.vis chỉ đọc
		m := make(map[*omap.Map]*omap.Map, len(list))
		for i, p := range list {
			m[p] = out[i]
		}
		s.mu.Lock()
		if s.vis == nil {
			s.vis = map[visKey]map[*omap.Map]*omap.Map{}
		}
		s.vis[k] = m
		s.mu.Unlock()
	}
	return out
}

// VisibleProductsErr: danh mục sản phẩm a được thấy. Không bị ẩn gì -> trả CHÍNH list; có ẩn -> slice mới, sản phẩm là bản sao
// đã bỏ số (list không bị sửa). Sản phẩm trả về dùng chung giữa các lần gọi: chỉ đọc. Lỗi đọc quyền -> nil + lỗi.
// Sau đó cắt theo người tạo (owner_scope.go): dòng bị cắt là bản sao riêng, không vào bản nhớ.
func (s *Service) VisibleProductsErr(ctx context.Context, a *actor.Actor, list []*omap.Map) ([]*omap.Map, error) {
	pv, err := s.phamViCua(ctx, a) // phạm vi danh mục theo tài khoản (N60, product_scope.go)
	if err != nil {
		return nil, err
	}
	list = locPhamVi(pv, list, func(p *omap.Map) bool { return pv.thaySP(p) })
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return nil, err
	}
	list = locDong(chu, list, chuSP)
	if an != 0 {
		list = s.anDS(ctx, an, list)
	}
	return chuDS(list, moiBoChu(chu)), nil
}

// VisibleProducts như VisibleProductsErr, lỗi đọc quyền -> ẩn hết số và mọi mục của sản phẩm người khác tạo (đóng).
func (s *Service) VisibleProducts(ctx context.Context, a *actor.Actor, list []*omap.Map) []*omap.Map {
	out, err := s.VisibleProductsErr(ctx, a, list)
	if err != nil {
		logger.Error("danh mục", "đọc quyền số nhạy cảm lỗi:", err.Error())
		pv, perr := s.phamViCua(ctx, a)
		if perr != nil { // không đọc được phạm vi danh mục: đóng hết
			return []*omap.Map{}
		}
		list = locPhamVi(pv, list, func(p *omap.Map) bool { return pv.thaySP(p) })
		return chuDS(s.anDS(ctx, anVon|anGia, list), moiBoChu(dongHet{a.U}))
	}
	return out
}

// visibleAny như VisibleProductsErr cho []any (GetProducts, combo, biến thể). nho = dùng bản nhớ của danh mục.
func (s *Service) visibleAny(ctx context.Context, a *actor.Actor, list []any, nho bool) ([]any, error) {
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return nil, err
	}
	if an == 0 && chu == nil {
		return list, nil
	}
	list = locDong(chu, list, chuAny)
	ms := make([]*omap.Map, len(list))
	for i, p := range list {
		ms[i] = jsval.AsMap(p)
	}
	switch {
	case an == 0:
	case nho:
		ms = s.anDS(ctx, an, ms)
	default:
		sh := map[string]*omap.Shape{}
		for i, p := range ms {
			ms[i] = anSP(p, an, sh)
		}
	}
	b := moiBoChu(chu)
	ms = khoaDS(chuDS(ms, b), ms, b)
	out := make([]any, len(ms))
	for i, p := range ms {
		out[i] = p
	}
	return out, nil
}

// ───────────── Đọc (cổng rpc / REST) ─────────────

// GetProductsFor: GetProducts theo quyền mục nhỏ của a.
func (s *Service) GetProductsFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	r, err := s.GetProducts(ctx)
	if err != nil {
		return nil, err
	}
	return s.catQuyen(ctx, a, r)
}

// catQuyen: danh mục r cắt theo phạm vi tài khoản và quyền mục nhỏ của a (r và phần tử không bị sửa).
func (s *Service) catQuyen(ctx context.Context, a *actor.Actor, r []any) ([]any, error) {
	pv, err := s.phamViCua(ctx, a) // phạm vi danh mục theo tài khoản (N60)
	if err != nil {
		return nil, err
	}
	return s.visibleAny(ctx, a, locPhamVi(pv, r, pv.thaySP), true)
}

// cachedViewer: contracts.ProductViewer đọc danh mục qua cache 5 phút (assistant hỏi nhiều lần mỗi phút), cắt quyền như GetProductsFor.
// Nhúng *Service: assistant còn hỏi SpPerms / SpApprovalRights qua chính nguồn này, thiếu thì mất mọi đề xuất sửa / duyệt sản phẩm.
type cachedViewer struct{ *Service }

// CachedViewer: nguồn danh mục cho Dezbot; cache tự xoá khi sản phẩm đổi qua server (cacheClear).
func (s *Service) CachedViewer() contracts.ProductViewer { return cachedViewer{s} }

func (v cachedViewer) GetProductsFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	r, err := v.GetProductsCached(ctx)
	if err != nil {
		return nil, err
	}
	return v.catQuyen(ctx, a, r)
}

// GetDbProductFor: dòng thô đã bỏ số bị ẩn.
func (s *Service) GetDbProductFor(ctx context.Context, a *actor.Actor, key any) (*omap.Map, error) {
	r, err := s.GetDbProduct(ctx, key)
	if err != nil || r == nil {
		return r, err
	}
	pv, err := s.phamViCua(ctx, a)
	if err != nil {
		return nil, err
	}
	if !pv.thayDong(r) { // ngoài phạm vi danh mục (N60): như không có sản phẩm
		return nil, nil
	}
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return nil, err
	}
	if anDong(chu, chuDong(r)) { // thương hiệu mức "Ẩn": như không có sản phẩm
		return nil, nil
	}
	out := r
	if an != 0 {
		out = r.Clone()
		for c, g := range cotNhayCam {
			if an&g != 0 && out.Has(c) {
				out.Set(c, 0.0)
			}
		}
	}
	b, owner := moiBoChu(chu), chuDong(r)
	if bo := b.an(owner); bo != nil {
		out = catCot(out, bo)
	}
	if k := b.khoaCotDS(r, owner); len(k) > 0 {
		if out == r {
			out = r.Clone()
		}
		out.Set("_khoa", k)
	}
	return out, nil
}

// spAnVoi: sản phẩm theo khoá key thuộc thương hiệu mức "Ẩn" với a, hoặc ngoài phạm vi danh mục pv (GetDbProductFor trả null).
// Luật không có HidesRow và không giới hạn phạm vi -> không đọc thêm database.
func (s *Service) spAnVoi(ctx context.Context, a *actor.Actor, pv *phamVi, key any) (bool, error) {
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return false, err
	}
	if _, ok := chu.(rowHider); !ok && pv == nil {
		return false, nil
	}
	cur, err := s.GetDbProduct(ctx, key)
	if err != nil || cur == nil {
		return false, err
	}
	return anDong(chu, chuDong(cur)) || !pv.thayDong(cur), nil
}

// GetComboFor: GetCombo theo quyền mục nhỏ của a. Sản phẩm chính bị Ẩn -> [] (như không có sản phẩm).
func (s *Service) GetComboFor(ctx context.Context, a *actor.Actor, key any) ([]any, error) {
	pv, err := s.phamViCua(ctx, a) // phạm vi danh mục theo tài khoản (N60)
	if err != nil {
		return nil, err
	}
	if an, err := s.spAnVoi(ctx, a, pv, key); err != nil || an {
		return []any{}, err
	}
	r, err := s.GetCombo(ctx, key)
	if err != nil {
		return nil, err
	}
	if r, err = s.locIDPhamVi(ctx, pv, r); err != nil {
		return nil, err
	}
	return s.visibleAny(ctx, a, r, false)
}

// GetBienTheFor: GetBienThe theo quyền mục nhỏ của a. Sản phẩm chính bị Ẩn -> [].
func (s *Service) GetBienTheFor(ctx context.Context, a *actor.Actor, key any) ([]any, error) {
	pv, err := s.phamViCua(ctx, a) // phạm vi danh mục theo tài khoản (N60)
	if err != nil {
		return nil, err
	}
	if an, err := s.spAnVoi(ctx, a, pv, key); err != nil || an {
		return []any{}, err
	}
	r, err := s.GetBienThe(ctx, key)
	if err != nil {
		return nil, err
	}
	if r, err = s.locIDPhamVi(ctx, pv, r); err != nil {
		return nil, err
	}
	return s.visibleAny(ctx, a, r, false)
}

// maCoDongAn: có sản phẩm đang mang mã ma thuộc thương hiệu mức "Ẩn" với người xem (lịch sử gộp theo mã, không tách được theo
// sản phẩm -> nơi gọi đóng cả lịch sử).
func (s *Service) maCoDongAn(ctx context.Context, chu contracts.OwnerRules, ma any) (bool, error) {
	m := jsval.Trim(jsval.S(ma))
	if _, ok := chu.(rowHider); !ok || m == "" {
		return false, nil
	}
	cot := "nguoi_tao,thuong_hieu"
	if s.whoColMissing.Load() {
		cot = "thuong_hieu"
	}
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: cot, Filter: database.Eq("ma_sp", m)})
	if err != nil {
		return false, err
	}
	for _, r := range rows {
		if anDong(chu, chuDong(r)) {
			return true, nil
		}
	}
	return false, nil
}

// lsNhayCam: trường của dòng lịch sử (nhãn, hoặc tên cột khi cột không có nhãn) thuộc nhóm số nào.
func lsNhayCam(field string) spAn {
	if g, ok := cotNhayCam[field]; ok {
		return g
	}
	if field == "GIÁ ĐẠI LÝ" {
		return anVon
	}
	return cotNhayCam[categories.ColOf(field)]
}

// GetProductHistoryFor: lịch sử không còn dòng đổi giá bị ẩn, không còn dòng của cột bị ẩn theo người tạo; mã có sản phẩm thuộc
// thương hiệu mức "Ẩn" -> [].
func (s *Service) GetProductHistoryFor(ctx context.Context, a *actor.Actor, ma any) ([]any, error) {
	r, err := s.GetProductHistory(ctx, ma)
	if err != nil {
		return nil, err
	}
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	chu, err := s.luatChu(ctx, a)
	if err != nil {
		return nil, err
	}
	if an, err := s.maCoDongAn(ctx, chu, ma); err != nil || an {
		return []any{}, err
	}
	pv, err := s.phamViCua(ctx, a) // phạm vi danh mục theo tài khoản (N60)
	if err != nil {
		return nil, err
	}
	if thay, err := s.lichSuThay(ctx, pv, ma); err != nil || !thay {
		return []any{}, err
	}
	bo, err := s.anLichSu(ctx, moiBoChu(chu), ma)
	if err != nil {
		return nil, err
	}
	if an == 0 && bo == nil {
		return r, nil
	}
	out := []any{}
	for _, h := range r {
		f := jsval.AsString(jsval.AsMap(h).Val("field"))
		if an&lsNhayCam(f) == 0 && !bo[mucCot(lsCot(f))] {
			out = append(out, h)
		}
	}
	return out, nil
}

// exportBo: cột không có trong file xuất của a - nhóm số bị ẩn và cột bị bỏ quyền xem ở tab Danh sách sản phẩm. nil = đủ cột.
func (s *Service) exportBo(ctx context.Context, a *actor.Actor) (map[string]bool, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	var bo map[string]bool
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	for _, lc := range categories.DBLabel2Col {
		item, _ := spItem(lc.Col)
		if an&cotNhayCam[lc.Col] != 0 || s.itemDenied(ctx, a, "sanpham", item, "view") {
			if bo == nil {
				bo = map[string]bool{}
			}
			bo[lc.Col] = true
		}
	}
	return bo, nil
}

// ───────────── Ghi ─────────────

// suaData: lọc thân sửa sản phẩm của UpdateProductGated. Nhãn bị ẩn (cả nhóm số, hoặc cột không được xem ở tab Danh sách sản
// phẩm) bị bỏ khỏi thân; nhãn được xem mà không được sửa: đổi giá trị -> 403, gửi lại giá trị cũ (form gửi đủ ô) thì cho qua.
func (s *Service) suaData(ctx context.Context, a *actor.Actor, key, data any) (any, error) {
	d := jsval.AsMap(data)
	if s.access == nil || a == nil || d == nil {
		return data, nil
	}
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	out := d
	var cam []string // nhãn chỉ bị bỏ quyền sửa
	for _, lb := range d.Keys() {
		col := categories.ColOf(lb)
		if col == "" || col == "anh_sp" {
			continue
		}
		item, _ := spItem(col)
		switch {
		case an&cotNhayCam[col] != 0 || s.itemDenied(ctx, a, "sanpham", item, "view"):
			if out == d {
				out = d.Clone()
			}
			out.Delete(lb)
		case s.itemDenied(ctx, a, "sanpham", item, "edit"):
			cam = append(cam, lb)
		}
	}
	if len(cam) > 0 {
		cur, err := s.GetDbProduct(ctx, key)
		if err != nil {
			return nil, err
		}
		if cur != nil { // không có sản phẩm: để hàm lõi báo lỗi
			for _, lb := range cam {
				col := categories.ColOf(lb)
				if moi := dataToRow(omap.Of(lb, d.Val(lb))).Val(col); jsval.S(moi) != jsval.S(cur.Val(col)) {
					_, nhan := spItem(col)
					return nil, khongDuocSua(nhan)
				}
			}
		}
	}
	if out != d {
		data = out
	}
	return s.suaChu(ctx, a, key, data) // quyền theo người tạo (owner_scope.go)
}

// luuO: 1 nhãn của thân SaveDbProduct có mục bị bỏ.
type luuO struct {
	lb, col, nhan string
	mat           bool // cả nhóm số bị ẩn
	spXem, spSua  bool // bị bỏ quyền xem / sửa ở Danh sách sản phẩm
	nhXem         bool // bị bỏ ô này ở Nhập dữ liệu
}

// luuData: lọc thân của SaveDbProduct (form Nhập dữ liệu, nhập hàng loạt, sao chép / biến thể, lưu dòng thành sản phẩm).
//   - Trúng sản phẩm đang có (cùng mã + trục biến thể): cột bị ẩn giữ giá trị đang lưu; cột không được sửa ở tab Danh sách sản
//     phẩm mà đổi giá trị -> 403.
//   - Tạo mới: giá bị ẩn thì bỏ; giá chỉ bị bỏ quyền sửa -> 403, trừ khi tab Nhập dữ liệu của tài khoản có ô giá đó. Cột khác
//     theo quyền thêm của tab (bản sao / biến thể mang nguyên giá trị của sản phẩm gốc).
//
// Sau đó lọc theo người tạo của dòng sẽ được cập nhật (luuChu). Không bị bỏ mục nào -> trả chính data, không đọc database.
func (s *Service) luuData(ctx context.Context, a *actor.Actor, data *omap.Map) (*omap.Map, error) {
	if err := s.chanLuuPhamVi(ctx, a, data); err != nil { // phạm vi danh mục theo tài khoản (N60, product_scope.go)
		return nil, err
	}
	if s.access == nil {
		return data, nil
	}
	if a == nil { // saveLineAsProduct có thể không kèm actor
		if a = actor.From(ctx); a == nil {
			return data, nil
		}
	}
	data, err := s.luuMuc(ctx, a, data)
	if err != nil {
		return nil, err
	}
	return s.luuChu(ctx, a, data)
}

// luuMuc: phần quyền mục nhỏ của luuData.
func (s *Service) luuMuc(ctx context.Context, a *actor.Actor, data *omap.Map) (*omap.Map, error) {
	an, err := s.anCua(ctx, a)
	if err != nil {
		return nil, err
	}
	var ds []luuO
	for _, lb := range data.Keys() {
		col := categories.ColOf(lb)
		if col == "" || col == "anh_sp" || rong(data.Val(lb)) {
			continue
		}
		item, nhan := spItem(col)
		x := luuO{lb: lb, col: col, nhan: nhan, mat: an&cotNhayCam[col] != 0,
			spXem: s.itemDenied(ctx, a, "sanpham", item, "view"), spSua: s.itemDenied(ctx, a, "sanpham", item, "edit"),
			nhXem: s.itemDenied(ctx, a, "import", nhapItemCot[col], "view")}
		if x.mat || x.spXem || x.spSua || x.nhXem {
			ds = append(ds, x)
		}
	}
	if len(ds) == 0 {
		return data, nil
	}
	sp, err := s.access.Can(ctx, a, "qs", "sanpham", "create")
	if err == nil && !sp {
		sp, err = s.access.Can(ctx, a, "qs", "sanpham", "edit")
	}
	if err != nil {
		return nil, err
	}
	nhap, err := s.access.Can(ctx, a, "qs", "import", "create")
	if err != nil {
		return nil, err
	}
	cur, err := s.dongTrung(ctx, data)
	if err != nil {
		return nil, err
	}
	out := data.Clone()
	for _, x := range ds {
		// ẩn ở mọi tab mà tài khoản lưu được sản phẩm
		biAn := x.mat || (sp || nhap) && (!sp || x.spXem) && (!nhap || x.nhXem)
		if cur == nil {
			_, gia := cotNhayCam[x.col]
			switch {
			case !gia:
			case biAn:
				out.Delete(x.lb)
			case sp && x.spSua && !(nhap && nhapItemCot[x.col] != "" && !x.nhXem):
				return nil, khongDuocSua(x.nhan)
			}
			continue
		}
		if (!biAn && !x.spSua) || bangCot(x.lb, x.col, data.Val(x.lb), cur.Val(x.col)) {
			continue
		}
		if !biAn {
			return nil, khongDuocSua(x.nhan)
		}
		out.Set(x.lb, cur.Val(x.col)) // không xoá: mã / hạng mục / trục biến thể còn dùng để nhận ra đúng sản phẩm
	}
	return out, nil
}

// bangCot: giá trị gửi lên (ép kiểu như SaveDbProduct) bằng giá trị đang lưu; mã so sau khi cắt khoảng trắng như khoá trùng.
func bangCot(lb, col string, v, cu any) bool {
	switch {
	case lb == nhanLapRoi:
		v = laCo(jsval.ToString(v))
	case dbNum[lb]:
		v = qscore.N(v)
	case col == "ma_sp":
		v = jsval.Trim(jsval.S(v))
	}
	return jsval.S(v) == jsval.S(cu)
}

// dongTrung: sản phẩm đang có mà SaveDbProduct sẽ cập nhật (cùng mã + trục biến thể, rồi cùng thương hiệu / NCC theo
// locTheoHang, phiếu IT #19); nil = sẽ tạo mới. Chọn dòng đúng như SaveDbProduct để quyền mục nhỏ so với đúng dòng bị ghi.
func (s *Service) dongTrung(ctx context.Context, data *omap.Map) (*omap.Map, error) {
	ma := jsval.Trim(jsval.S(data.Val(nhanMa)))
	if ma == "" {
		return nil, nil
	}
	row := omap.New()
	data.Each(func(lb string, v any) {
		if col := categories.ColOf(lb); col != "" && !rong(v) {
			row.Set(col, v)
		}
	})
	if ng := nganhLuu(row); ng != nil {
		row.Set("nganh", ng) // như SaveDbProduct: locTheoHang chọn dòng cùng ngành
	}
	filter := locTrung(ma, row)
	ex, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: filter, Limit: 1})
	if err != nil || len(ex) == 0 {
		return nil, err
	}
	hang, err := s.locTheoHang(ctx, filter, row, ex)
	if err != nil || len(hang) == 0 {
		return nil, err
	}
	if id := hang[0].Val("id"); jsval.S(id) != jsval.S(ex[0].Val("id")) {
		// locTheoHang chỉ đọc vài cột: lấy đủ cột của đúng dòng sẽ được cập nhật
		if ex, err = s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("id", id), Limit: 1}); err != nil || len(ex) == 0 {
			return nil, err
		}
	}
	return ex[0], nil
}

// suaMuc: 403 khi mục (không gắn cột) của tab Danh sách sản phẩm bị bỏ quyền sửa, kể cả theo người tạo của sản phẩm key.
func (s *Service) suaMuc(ctx context.Context, a *actor.Actor, key any, item, nhan string) error {
	if s.access != nil && a != nil && s.itemDenied(ctx, a, "sanpham", item, "edit") {
		return khongDuocSua(nhan)
	}
	return s.suaMucChu(ctx, a, key, item, nhan)
}
