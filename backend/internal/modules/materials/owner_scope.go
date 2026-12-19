package materials

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo người tạo (access_owner_grants, contracts.OwnerRules): quản trị viên bỏ quyền Xem / Sửa từng mục của tab
// Danh sách sản phẩm (qs/sanpham) của một tài khoản trên các sản phẩm do tài khoản khác tạo (cột nguoi_tao = username).
// Đọc: dòng bị cắt giữ nguyên khoá và thứ tự, số -> 0, chuỗi -> "", thêm khoá cuối "_an" (khoá đã ẩn; raw / dòng thô: tên cột).
// Ghi: mục bị bỏ xem -> bỏ khỏi thân (giữ giá trị đang lưu); chỉ bị bỏ sửa mà đổi giá trị -> 403.
// Không có luật (nil) = không chép, không đọc thêm database. Cắt sau bản nhớ danh mục (anDS), không ghi vào bản nhớ.
// Mức theo thương hiệu (ẩn / thấy không giá / thấy có giá): chủ của một sản phẩm truyền cho luật là contracts.OwnerKey(người tạo,
// thương hiệu của chính sản phẩm đó) (chuSP / chuDong); access quyết định bỏ dòng / ẩn giá / khoá thương hiệu theo mức. Câu báo lỗi
// chỉ ghi người tạo (OwnerUser).

const tabChu = "sanpham"

// chuSP: khoá chủ (người tạo + thương hiệu) của sản phẩm dạng prodToObj.
func chuSP(p *omap.Map) string {
	return contracts.OwnerKey(jsval.S(p.Val("nguoiTao")), jsval.S(p.Val("thuongHieu")))
}

// chuDong: khoá chủ của dòng thô db_san_pham.
func chuDong(r *omap.Map) string {
	return contracts.OwnerKey(jsval.S(r.Val("nguoi_tao")), jsval.S(r.Val("thuong_hieu")))
}

// loiKhongThaySP: câu của hàm lõi khi không có sản phẩm (diffDbProduct, SetCombo, SetBienThe); sản phẩm thuộc thương hiệu mức
// "Ẩn" với người ghi trả đúng câu này để không phân biệt được với sản phẩm không có.
const loiKhongThaySP = "Không tìm thấy sản phẩm."

// loiTrungDongAn: lưu (nhập liệu) trúng mã + thương hiệu của sản phẩm thuộc thương hiệu mức "Ẩn" với người lưu.
const loiTrungDongAn = "Đã có sản phẩm cùng mã và thương hiệu mà bạn không được xem nên không lưu được"

// lsXoaSP: trường của dòng lịch sử khi xoá sản phẩm (DeleteDbProduct, service_write.go).
const lsXoaSP = "XOÁ SẢN PHẨM"

// mucChu: mục của tab sanpham dùng được cho quyền theo người tạo (phần thuộc sản phẩm; ptDgnt / ptDg là của công tác).
var mucChu = []string{"thumb", "ma_sp", "thuong_hieu", "nha_cung_cap", "hang_muc", "dong_sp", "nhom_sp", "gia_ban_le",
	"ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon", "thongSo", "dvt", "trang_thai", "ghi_chu", "taiLieu", "tinh_nang"}

// giaSP: ba giá suy ra được lẫn nhau (giá đại lý = giá bán lẻ x (1 - %CK)): ẩn một là ẩn cả ba.
var giaSP = []string{"gia_ban_le", "ck_dai_ly_pct", "giaDaiLy"}

// moTaChu: mục mà cột gộp "Thông tin chính" / "Thông số thiết kế" (moTa, kichThuoc) chép lại nội dung.
var moTaChu = []string{"thongSo", "dong_sp", "hang_muc", "ghi_chu", "tinh_nang"}

var tsChu = []string{"thongSo"}

// khoaChu: khoá của prodToObj -> các mục; khoá bị ẩn khi một trong các mục bị bỏ xem. Khoá không có ở đây (tên, ngành,
// người tạo / duyệt, recordId...) không thuộc mục nào.
var khoaChu = map[string][]string{
	"ma": {"ma_sp"}, "dongSanPham": {"dong_sp"}, "hangMuc": {"hang_muc"}, "nhom": {"nhom_sp", "dong_sp"},
	"tinhNang": {"tinh_nang"}, "thuongHieu": {"thuong_hieu"}, "ncc": {"nha_cung_cap"},
	"kichThuocVS": tsChu, "heThongXa": tsChu, "luongNuocXa": tsChu, "thietKe": tsChu, "tamXa": tsChu, "apLucNuoc": tsChu,
	"luuY": tsChu, "congSuat": tsChu, "nhietDo": tsChu, "gocChieu": tsChu, "mauSac": tsChu, "chatLieu": tsChu,
	"chieuCao": tsChu, "duongKinh": tsChu, "gocNghieng": tsChu, "loKhoet": tsChu, "capBaoVe": tsChu, "cri": tsChu,
	"hieuSuat": tsChu, "ugr": tsChu, "sdcm": tsChu, "coi": tsChu, "tuoiTho": tsChu, "chipLed": tsChu, "tenChip": tsChu,
	"quangThong": tsChu, "baoHanh": tsChu, "tenBoNguon": tsChu, "maBoNguon": tsChu, "hangBoNguon": tsChu,
	"viTriNguon": tsChu, "tuongThich": tsChu, "dongRa": tsChu, "lapNguonRoi": tsChu, "capBaoVeDien": tsChu, "size": tsChu,
	"linkDatasheet": {"taiLieu"}, "thongSoFile": {"taiLieu"}, "huongDanLapDat": {"taiLieu"}, "fileBanVe": {"taiLieu"},
	"kichThuoc": moTaChu, "moTa": moTaChu,
	"dvt": {"dvt"}, "hinhAnh": {"thumb"}, "anhTatCa": {"thumb"},
	"giaBanLe": {"gia_ban_le"}, "ckDaiLy": {"ck_dai_ly_pct"}, "donGiaVon": {"giaDaiLy"}, "donGiaBan": {"giaDaiLy"},
}

// cotDuLieu: cột dữ liệu sản phẩm (nhãn của form Nhập + giá đại lý tự tính); cột khác của dòng thô (id, công ty, người tạo...)
// không thuộc mục nào.
var cotDuLieu = func() map[string]bool {
	m := map[string]bool{"gia_dai_ly": true}
	for _, lc := range categories.DBLabel2Col {
		m[lc.Col] = true
	}
	return m
}()

// mucCot: cột (raw, dòng thô, nhãn form đã đổi ra cột) -> mục; "" = không thuộc mục nào.
func mucCot(col string) string {
	if col == "gia_dai_ly" {
		return "giaDaiLy"
	}
	if !cotDuLieu[col] {
		return ""
	}
	item, _ := spItem(col)
	return item
}

// nhanMucChu: nhãn của mục trong câu báo lỗi.
func nhanMucChu(col string) string {
	if col == "gia_dai_ly" {
		return "Giá đại lý"
	}
	_, nhan := spItem(col)
	return nhan
}

func khongDuocSuaCua(nhan, chu string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền sửa " + nhan + " của " + spCua(chu))
}

// spCua: "sản phẩm do <người tạo> tạo" trong câu báo lỗi (khoá chủ chỉ lấy người tạo); sản phẩm không rõ người tạo (bị giới
// hạn theo mức thương hiệu) -> "sản phẩm này".
func spCua(chu string) string {
	if u := contracts.OwnerUser(chu); u != "" {
		return "sản phẩm do " + u + " tạo"
	}
	return "sản phẩm này"
}

// luatChu: luật theo người tạo của a ở module qs; nil = không giới hạn. Lỗi đọc quyền trả ra (đọc báo lỗi, ghi từ chối).
func (s *Service) luatChu(ctx context.Context, a *actor.Actor) (contracts.OwnerRules, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	return contracts.OwnerRulesOf(s.access, ctx, a, "qs")
}

// rowHider: tuỳ chọn của contracts.OwnerRules (access): người xem có mức "Ẩn" với thương hiệu không thấy cả dòng sản phẩm của
// thương hiệu đó, không do mình tạo.
type rowHider interface{ HidesRow(owner string) bool }

func anDong(r contracts.OwnerRules, owner string) bool {
	h, ok := r.(rowHider)
	return ok && h.HidesRow(owner)
}

// chuAny: khoá chủ của sản phẩm dạng prodToObj trong []any.
func chuAny(p any) string {
	if m := jsval.AsMap(p); m != nil {
		return chuSP(m)
	}
	return ""
}

// locDong: bỏ sản phẩm người xem không được thấy (thương hiệu mức "Ẩn"; chu: khoá chủ của phần tử). Không bỏ gì -> trả chính list.
func locDong[T any](r contracts.OwnerRules, list []T, chu func(T) string) []T {
	if _, ok := r.(rowHider); !ok {
		return list
	}
	var out []T
	bo := false
	for i, p := range list {
		if anDong(r, chu(p)) {
			if !bo {
				out, bo = append([]T(nil), list[:i]...), true
			}
			continue
		}
		if bo {
			out = append(out, p)
		}
	}
	if !bo {
		return list
	}
	return out
}

// dongHet: luật "đóng" khi đọc quyền lỗi ở đường không trả được lỗi (VisibleProducts): ẩn mọi mục của sản phẩm người khác tạo,
// kể cả sản phẩm không rõ người tạo (mức theo thương hiệu vẫn có thể áp).
type dongHet struct{ u string }

func (d dongHet) Has(owner string) bool {
	u := contracts.OwnerUser(owner)
	if u == "" {
		_, sp := contracts.OwnerBrand(owner)
		return sp
	}
	return !strings.EqualFold(u, d.u)
}
func (d dongHet) Denied(_, owner, _, _ string) bool {
	return d.Has(owner)
}

// boChu: mục bị bỏ xem theo từng người tạo, tính 1 lần mỗi lượt.
type boChu struct {
	r   contracts.OwnerRules
	nho map[string]map[string]bool
}

func moiBoChu(r contracts.OwnerRules) *boChu {
	if r == nil {
		return nil
	}
	return &boChu{r: r, nho: map[string]map[string]bool{}}
}

// an: mục bị bỏ xem trên dòng do owner tạo (nil = không bị ẩn gì). Một giá bị ẩn -> ẩn cả ba giá.
func (b *boChu) an(owner string) map[string]bool {
	if b == nil || owner == "" {
		return nil
	}
	k := strings.ToLower(owner)
	if m, ok := b.nho[k]; ok {
		return m
	}
	var m map[string]bool
	if b.r.Has(owner) {
		for _, it := range mucChu {
			if b.r.Denied(tabChu, owner, it, "view") {
				if m == nil {
					m = map[string]bool{}
				}
				m[it] = true
			}
		}
		for _, g := range giaSP {
			if m[g] {
				for _, x := range giaSP {
					m[x] = true
				}
				break
			}
		}
	}
	b.nho[k] = m
	return m
}

// camSua: mục bị bỏ quyền sửa (không bị bỏ xem) trên dòng do owner tạo. Không được sửa giá đại lý thì cũng không được sửa
// giá bán lẻ / %CK (hai cột sinh ra nó).
func (b *boChu) camSua(owner, item string) bool {
	if b == nil || owner == "" || item == "" || !b.r.Has(owner) {
		return false
	}
	if b.r.Denied(tabChu, owner, item, "edit") {
		return true
	}
	return (item == "gia_ban_le" || item == "ck_dai_ly_pct") && b.r.Denied(tabChu, owner, "giaDaiLy", "edit")
}

// khoaMuc: mục bị bỏ quyền sửa (không bị bỏ xem) trên dòng do owner tạo, để giao diện khoá ô (nil = không có).
func (b *boChu) khoaMuc(owner string) map[string]bool {
	if b == nil || owner == "" || !b.r.Has(owner) {
		return nil
	}
	an := b.an(owner)
	var m map[string]bool
	for _, it := range mucChu {
		if !an[it] && b.camSua(owner, it) {
			if m == nil {
				m = map[string]bool{}
			}
			m[it] = true
		}
	}
	return m
}

// khoaSP: khoá của prodToObj không sửa được (khoá cuối "_khoa"): thuộc mục bị bỏ sửa, hoặc là mã / tên / thương hiệu khi bị bỏ xem
// ít nhất một mục (chanDinhDanh). Khoá đã ẩn (coMuc an) không lặp lại.
var dinhDanhSP = map[string]bool{"ma": true, "ten": true, "thuongHieu": true}

func (b *boChu) khoaSP(p *omap.Map, owner string) []any {
	return b.khoaKhoa(p, owner, func(k string, an map[string]bool) bool { return coMuc(khoaChu[k], an) },
		func(k string, km map[string]bool) bool { return coMuc(khoaChu[k], km) }, dinhDanhSP)
}

// khoaCotDS: như khoaSP cho dòng thô / raw (khoá là tên cột).
func (b *boChu) khoaCotDS(m *omap.Map, owner string) []any {
	return b.khoaKhoa(m, owner, func(c string, an map[string]bool) bool { it := mucCot(c); return it != "" && an[it] },
		func(c string, km map[string]bool) bool { return km[mucCot(c)] }, cotDinhDanh)
}

func (b *boChu) khoaKhoa(m *omap.Map, owner string, daAn, biKhoa func(string, map[string]bool) bool, dinhDanh map[string]bool) []any {
	if b == nil || m == nil {
		return nil
	}
	an, km := b.an(owner), b.khoaMuc(owner)
	if an == nil && km == nil {
		return nil
	}
	out := []any{}
	for _, k := range m.Keys() {
		if daAn(k, an) {
			continue
		}
		if biKhoa(k, km) || (an != nil && dinhDanh[k]) {
			out = append(out, k)
		}
	}
	return out
}

// khoaDS: thêm khoá cuối "_khoa" (sau "_an") vào sản phẩm (prodToObj, kể cả raw) có trường bị khoá sửa theo người tạo. Chỉ cho
// đường đọc trả thẳng giao diện (visibleAny); bản sao riêng, list không bị sửa. goc: danh sách trước khi cắt (chuDS), cùng thứ
// tự với list, để đọc khoá chủ (NCC của dòng đã cắt có thể đã bị xoá trắng).
func khoaDS(list, goc []*omap.Map, b *boChu) []*omap.Map {
	if b == nil {
		return list
	}
	out, chep := list, false
	for i, p := range list {
		if p == nil || goc[i] == nil {
			continue
		}
		owner := chuSP(goc[i])
		k := b.khoaSP(p, owner)
		raw := jsval.AsMap(p.Val("raw"))
		kr := b.khoaCotDS(raw, owner)
		if len(k) == 0 && len(kr) == 0 {
			continue
		}
		if !chep {
			out, chep = append([]*omap.Map(nil), list...), true
		}
		q := p.Clone()
		if len(kr) > 0 {
			q.Set("raw", raw.Clone().Set("_khoa", kr))
		}
		if len(k) > 0 {
			q.Set("_khoa", k)
		}
		out[i] = q
	}
	return out
}

// giaTriRong: số -> 0, chuỗi (và kiểu khác) -> "", bool -> false; null giữ null.
func giaTriRong(v any) any {
	switch v.(type) {
	case nil:
		return nil
	case float64, float32, int, int64, int32:
		return 0.0
	case bool:
		return false
	}
	return ""
}

func coMuc(items []string, an map[string]bool) bool {
	for _, it := range items {
		if an[it] {
			return true
		}
	}
	return false
}

// catCot: bản sao của m (raw / dòng thô, khoá là tên cột) đã bỏ cột bị ẩn, thêm "_an" khi có cột bị ẩn.
func catCot(m *omap.Map, an map[string]bool) *omap.Map {
	out := m.Clone()
	hid := anCu(m)
	for _, c := range m.Keys() {
		if it := mucCot(c); it != "" && an[it] {
			out.Set(c, giaTriRong(m.Val(c)))
			hid = themAn(hid, c)
		}
	}
	if len(hid) > 0 {
		out.Set("_an", hid)
	}
	return out
}

// anCu: bản chép "_an" đang có của m (dòng kho chung đã ẩn giá theo mức thương hiệu Dezon, dezon_share.go): cắt thêm theo người
// tạo thì giữ cả khoá đã ẩn trước đó.
func anCu(m *omap.Map) []any {
	if a, ok := m.Val("_an").([]any); ok {
		return append([]any{}, a...)
	}
	return []any{}
}

// themAn: thêm khoá k vào hid nếu chưa có.
func themAn(hid []any, k string) []any {
	for _, x := range hid {
		if x == k {
			return hid
		}
	}
	return append(hid, k)
}

// catSP: bản sao của sản phẩm (prodToObj, kể cả raw) đã bỏ mục bị ẩn, thêm "_an" cuối; không sửa p (có thể là bản nhớ).
func catSP(p *omap.Map, an map[string]bool) *omap.Map {
	out := p.Clone()
	hid := anCu(p)
	for _, k := range p.Keys() {
		if coMuc(khoaChu[k], an) {
			out.Set(k, giaTriRong(p.Val(k)))
			hid = themAn(hid, k)
		}
	}
	if raw := jsval.AsMap(p.Val("raw")); raw != nil {
		out.Set("raw", catCot(raw, an))
	}
	out.Set("_an", hid)
	return out
}

// chuDS: danh mục đã cắt theo người tạo. Không dòng nào bị cắt -> trả chính list; có -> slice mới (list không bị sửa).
func chuDS(list []*omap.Map, b *boChu) []*omap.Map {
	if b == nil {
		return list
	}
	out, chep := list, false
	for i, p := range list {
		if p == nil {
			continue
		}
		if an := b.an(chuSP(p)); an != nil {
			if !chep {
				out, chep = append([]*omap.Map(nil), list...), true
			}
			out[i] = catSP(p, an)
		}
	}
	return out
}

// lsCot: cột của một dòng lịch sử (nhãn, hoặc tên cột khi cột không có nhãn).
func lsCot(field string) string {
	if cotDuLieu[field] {
		return field
	}
	if field == "GIÁ ĐẠI LÝ" {
		return "gia_dai_ly"
	}
	return categories.ColOf(field)
}

// anLichSu: mục bị ẩn với lịch sử của mã ma (gộp mọi biến thể cùng mã, mỗi biến thể có thể do người khác tạo).
// Không còn sản phẩm nào mang mã, hoặc lịch sử của mã có dòng xoá sản phẩm / đổi mã (một phần lịch sử là của sản phẩm đã rời mã,
// chủ có thể khác người tạo các sản phẩm đang mang mã) -> không biết chủ, đóng: ẩn ba giá và mọi mục bị bỏ xem với bất kỳ
// người tạo sản phẩm nào của công ty.
func (s *Service) anLichSu(ctx context.Context, b *boChu, ma any) (map[string]bool, error) {
	m := jsval.Trim(jsval.S(ma))
	if b == nil || m == "" || s.whoColMissing.Load() {
		return nil, nil
	}
	rows, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "nguoi_tao,thuong_hieu", Filter: database.Eq("ma_sp", m)})
	if err != nil {
		return nil, err
	}
	roi := false
	var thCu []string
	if len(rows) > 0 {
		if roi, err = s.lsRoiMa(ctx, m); err != nil {
			return nil, err
		}
		if !roi {
			// quá nhiều dòng đổi thương hiệu, không chắc đọc đủ: đóng như mã có sản phẩm đã rời
			if thCu, roi, err = s.lsThCu(ctx, m); err != nil {
				return nil, err
			}
		}
	}
	var an map[string]bool
	if len(rows) == 0 || roi {
		an = map[string]bool{}
		for _, g := range giaSP {
			an[g] = true
		}
		if rows, err = s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "nguoi_tao,thuong_hieu"}); err != nil {
			return nil, err
		}
	}
	gop := func(key string) {
		for it := range b.an(key) {
			if an == nil {
				an = map[string]bool{}
			}
			an[it] = true
		}
	}
	for _, r := range rows {
		gop(chuDong(r))
		// lịch sử còn dòng của thời sản phẩm mang thương hiệu cũ: xét cả khoá chủ theo thương hiệu cũ
		for _, th := range thCu {
			gop(contracts.OwnerKey(jsval.S(r.Val("nguoi_tao")), th))
		}
	}
	return an, nil
}

// lsThToiDa: số dòng đổi thương hiệu đọc tối đa; chạm mức này = không chắc đọc đủ.
const lsThToiDa = 500

// lsThCu: giá trị thương hiệu cũ / mới trong các dòng đổi thương hiệu của lịch sử mã ma (mức theo thương hiệu: giá ghi lúc sản
// phẩm thuộc thương hiệu cũ). thieu = có thể còn dòng chưa đọc (chạm lsThToiDa).
func (s *Service) lsThCu(ctx context.Context, ma string) (out []string, thieu bool, err error) {
	nhan := categories.LabelOf("thuong_hieu")
	rows, err := s.repo.Select(ctx, "db_san_pham_history", database.SelectOpt{Select: "field,old_value,new_value",
		Filter: database.Eq("ma_sp", ma) + "&" + database.Eq("field", nhan), Limit: lsThToiDa})
	if err != nil {
		return nil, false, err
	}
	if len(rows) >= lsThToiDa {
		return nil, true, nil
	}
	for _, r := range rows {
		if jsval.S(r.Val("field")) != nhan {
			continue
		}
		out = append(out, jsval.S(r.Val("old_value")), jsval.S(r.Val("new_value")))
	}
	return out, false, nil
}

// lsRoiMa: lịch sử của mã ma có dòng xoá sản phẩm hoặc đổi mã (ghi theo mã cũ): có sản phẩm đã rời mã này.
func (s *Service) lsRoiMa(ctx context.Context, ma string) (bool, error) {
	in := "field=in.(" + jsval.EncodeURIComponent(lsXoaSP) + "," + jsval.EncodeURIComponent(categories.LabelOf("ma_sp")) + ")"
	rows, err := s.repo.Select(ctx, "db_san_pham_history", database.SelectOpt{Select: "field", Filter: database.Eq("ma_sp", ma) + "&" + in, Limit: 1})
	return len(rows) > 0, err
}

// ───────────── Ghi ─────────────

// locChu: lọc thân (nhãn -> giá trị) theo luật người tạo của dòng cur. giu = thân của SaveDbProduct (cột bị ẩn mang giá trị
// đang lưu để vẫn nhận ra đúng sản phẩm); không giu = thân PATCH (bỏ nhãn bị ẩn). Trả chính d khi không đổi gì.
func locChu(b *boChu, d, cur *omap.Map, giu bool) (*omap.Map, error) {
	if b == nil || cur == nil {
		return d, nil
	}
	owner := chuDong(cur)
	an := b.an(owner)
	out := d
	for _, lb := range d.Keys() {
		col := categories.ColOf(lb)
		it := mucCot(col)
		if it == "" {
			continue
		}
		if an[it] {
			if out == d {
				out = d.Clone()
			}
			if giu {
				out.Set(lb, cur.Val(col))
			} else {
				out.Delete(lb)
			}
			continue
		}
		cam := b.camSua(owner, it)
		if !cam && col != "thuong_hieu" {
			continue
		}
		v := d.Val(lb)
		var bang bool
		var moi string
		if giu {
			bang = rong(v) || bangCot(lb, col, v, cur.Val(col)) // SaveDbProduct bỏ qua ô rỗng
			moi = jsval.S(v)
		} else {
			moi = jsval.S(dataToRow(omap.Of(lb, v)).Val(col))
			bang = moi == jsval.S(cur.Val(col))
		}
		if bang {
			continue
		}
		// mức theo thương hiệu: không chuyển sản phẩm người khác tạo sang thương hiệu chưa có mức "Thấy, có giá" với người này.
		if cam || b.camSua(contracts.OwnerKey(contracts.OwnerUser(owner), moi), it) {
			return nil, khongDuocSuaCua(nhanMucChu(col), owner)
		}
	}
	return out, nil
}

// suaChu: bước theo người tạo của suaData (UpdateProductGated): đọc người tạo hiện tại của sản phẩm key.
func (s *Service) suaChu(ctx context.Context, a *actor.Actor, key, data any) (any, error) {
	d := jsval.AsMap(data)
	if d == nil {
		return data, nil
	}
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return data, err
	}
	cur, err := s.GetDbProduct(ctx, key)
	if err != nil {
		return nil, err
	}
	if cur != nil && anDong(r, chuDong(cur)) { // thương hiệu mức "Ẩn": như không có sản phẩm (không ghi, không trả tên / mã)
		return nil, apperr.New(loiKhongThaySP)
	}
	b := moiBoChu(r)
	out, err := locChu(b, d, cur, false)
	if err == nil {
		err = chanDinhDanh(b, out, cur, false)
	}
	if err != nil {
		return nil, err
	}
	if out == d {
		return data, nil
	}
	return out, nil
}

// luuChu: bước theo người tạo của luuData (SaveDbProduct): so với đúng dòng sẽ được cập nhật (dongTrung); tạo mới thì
// người tạo là chính a, không giới hạn.
func (s *Service) luuChu(ctx context.Context, a *actor.Actor, data *omap.Map) (*omap.Map, error) {
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return data, err
	}
	cur, err := s.dongTrung(ctx, data)
	if err != nil {
		return nil, err
	}
	if cur != nil && anDong(r, chuDong(cur)) { // trúng dòng thương hiệu mức "Ẩn": không cập nhật, không trả id
		return nil, apperr.Forbidden(loiTrungDongAn)
	}
	b := moiBoChu(r)
	out, err := locChu(b, data, cur, true)
	if err == nil {
		err = chanDinhDanh(b, out, cur, true)
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Dòng bóc tách, bản chụp báo giá nhận ra sản phẩm (và người tạo) qua mã / thương hiệu / tên: người bị bỏ xem một mục của
// sản phẩm do B tạo mà xoá hoặc đổi mấy trường này thì dòng mất chủ B, hết bị ẩn. Người có luật (r != nil) bị bỏ xem ít nhất
// một mục với chủ của sản phẩm -> không xoá, không đổi mã / thương hiệu / tên. Tạo sản phẩm mới trùng mã vẫn cho (mã nhiều chủ
// thì bóc tách / báo giá lấy hợp các chủ).

// cotDinhDanh: cột nhận ra sản phẩm ở bóc tách / báo giá.
var cotDinhDanh = map[string]bool{"ma_sp": true, "thuong_hieu": true, "ten_sp": true}

func khongXoaDoiMa(chu string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền xem đủ " + spCua(chu) + " nên không xoá / đổi mã được")
}

// chanDinhDanh: 403 khi thân d (nhãn -> giá trị, đã lọc theo locChu) đổi mã / thương hiệu / tên của sản phẩm cur do người
// a bị bỏ xem ít nhất một mục. giu = thân SaveDbProduct (ô rỗng bỏ qua, mã so sau khi cắt khoảng trắng); không giu = thân
// PATCH (ép kiểu như dataToRow / diffDbProduct).
func chanDinhDanh(b *boChu, d, cur *omap.Map, giu bool) error {
	if b == nil || cur == nil || d == nil {
		return nil
	}
	owner := chuDong(cur)
	if b.an(owner) == nil {
		return nil
	}
	for _, lb := range d.Keys() {
		col := categories.ColOf(lb)
		if !cotDinhDanh[col] {
			continue
		}
		v := d.Val(lb)
		doi := false
		if giu {
			doi = !rong(v) && !bangCot(lb, col, v, cur.Val(col))
		} else {
			doi = jsval.S(dataToRow(omap.Of(lb, v)).Val(col)) != jsval.S(cur.Val(col))
		}
		if doi {
			return khongXoaDoiMa(owner)
		}
	}
	return nil
}

// chanXoaChu: 403 khi a có luật và bị bỏ xem ít nhất một mục trên sản phẩm cur (xoá: DeleteDbProduct, gửi yêu cầu xoá).
func (s *Service) chanXoaChu(ctx context.Context, a *actor.Actor, cur *omap.Map) error {
	if cur == nil {
		return nil
	}
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return err
	}
	if anDong(r, chuDong(cur)) { // thương hiệu mức "Ẩn": như không có sản phẩm
		return apperr.New("Không tìm thấy sản phẩm để xoá.")
	}
	if owner := chuDong(cur); moiBoChu(r).an(owner) != nil {
		return khongXoaDoiMa(owner)
	}
	return nil
}

// chanYeuCauXoa: như chanXoaChu cho từng sản phẩm của yêu cầu xoá (list: {maSP, id, ten}); khoá như ResolveDeleteRequest
// (id, không có thì mã). Có luật: ghi id của ĐÚNG dòng vừa kiểm vào phần tử (it.id) để lúc duyệt chỉ xoá dòng đó - xoá theo mã
// thì trúng dòng id nhỏ nhất của mã LÚC DUYỆT, có thể là sản phẩm của người khác; không thấy sản phẩm thì từ chối (nguồn mơ
// hồ thì đóng). Không có luật: không đọc database, yêu cầu giữ như cũ.
func (s *Service) chanYeuCauXoa(ctx context.Context, a *actor.Actor, list []any) error {
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return err
	}
	b := moiBoChu(r)
	for _, x := range list {
		it := jsval.AsMap(x)
		cur, err := s.GetDbProduct(ctx, jsval.Or(it.Val("id"), it.Val("maSP")))
		if err != nil {
			return err
		}
		if cur == nil || anDong(r, chuDong(cur)) {
			return apperr.NotFound("Không tìm thấy sản phẩm " + jsval.S(it.Val("maSP")) + " để yêu cầu xoá. Tải lại trang rồi thử lại.")
		}
		if owner := chuDong(cur); b.an(owner) != nil {
			return khongXoaDoiMa(owner)
		}
		it.Set("id", jsval.ToString(cur.Val("id")))
	}
	return nil
}

// chanBienTheChu: SetBienThe ghi nhom_bt lên chính sản phẩm cur, các sản phẩm ids gửi lên và mọi sản phẩm đang trong nhóm cu
// (bị trả về không nhóm hoặc gán lại). 403 khi a có luật và bị bỏ xem ít nhất một mục, hoặc bỏ sửa Biến thể, với người tạo của
// một sản phẩm đó, kể cả cur. Nhóm cu đọc hết, không giới hạn số dòng. Không có luật: không đọc database.
func (s *Service) chanBienTheChu(ctx context.Context, a *actor.Actor, cur *omap.Map, cu string, list []any) error {
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return err
	}
	rows := []*omap.Map{cur}
	if len(list) > 0 {
		x, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: "id=in.(" + joinIDs(list) + ")"})
		if err != nil {
			return err
		}
		rows = append(rows, x...)
	}
	if cu != "" {
		x, err := s.repo.Select(ctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("nhom_bt", cu)})
		if err != nil {
			return err
		}
		rows = append(rows, x...)
	}
	b := moiBoChu(r)
	for i, x := range rows {
		owner := chuDong(x)
		if anDong(r, owner) { // thương hiệu mức "Ẩn": chính sản phẩm / id gửi lên -> như không có; sản phẩm khác trong nhóm cũ -> 403
			if i == 0 || slices.ContainsFunc(list, func(id any) bool { return jsval.ToString(id) == jsval.ToString(x.Val("id")) }) {
				return apperr.New(loiKhongThaySP)
			}
			return apperr.Forbidden("Nhóm biến thể có sản phẩm bạn không được xem nên không gom / bỏ biến thể được")
		}
		if b.an(owner) != nil {
			return apperr.Forbidden("Bạn chưa được cấp quyền xem đủ " + spCua(owner) + " nên không gom / bỏ biến thể được")
		}
		if r.Has(owner) && r.Denied(tabChu, owner, "variants", "edit") {
			return khongDuocSuaCua("Biến thể", owner)
		}
	}
	return nil
}

// suaMucChu: 403 khi mục (không gắn cột, vd combo / biến thể) bị bỏ quyền sửa trên sản phẩm key do người khác tạo.
func (s *Service) suaMucChu(ctx context.Context, a *actor.Actor, key any, item, nhan string) error {
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return err
	}
	cur, err := s.GetDbProduct(ctx, key)
	if err != nil || cur == nil {
		return err
	}
	owner := chuDong(cur)
	if anDong(r, owner) { // thương hiệu mức "Ẩn": như không có sản phẩm
		return apperr.New(loiKhongThaySP)
	}
	if r.Has(owner) && r.Denied(tabChu, owner, item, "edit") {
		return khongDuocSuaCua(nhan, owner)
	}
	return nil
}

// boCotSaoChep: cột của src (sản phẩm nguồn khi sao chép) bị ẩn với a theo người tạo của src; mã giữ lại để kiểm trùng.
func (s *Service) boCotSaoChep(ctx context.Context, a *actor.Actor, src *omap.Map) (map[string]bool, error) {
	r, err := s.luatChu(ctx, a)
	if err != nil || r == nil {
		return nil, err
	}
	an := moiBoChu(r).an(chuDong(src))
	if an == nil {
		return nil, nil
	}
	bo := map[string]bool{}
	for _, c := range src.Keys() {
		if it := mucCot(c); it != "" && it != "ma_sp" && an[it] {
			bo[c] = true
		}
	}
	return bo, nil
}
