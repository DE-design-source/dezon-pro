package purchasing

// Quyền theo người tạo (module access, bảng access_owner_grants) trên đơn mua hàng / phiếu đề xuất, chỉ bản Go: người xem bị bỏ
// xem Giá bán lẻ, %Chiết khấu hoặc Giá đại lý (tab sanpham) trên sản phẩm của một người tạo thì dòng hàng có mã của sản phẩm đó
// trả giá = 0 kèm khoá cuối "_an", tổng tiền của phiếu = 0 kèm "an"; không gửi được đơn / phiếu chứa sản phẩm đó (giá gửi nhà
// cung cấp do máy khách tính từ giá đại lý). Người tạo tìm theo mã sản phẩm trong danh mục (Catalog); cùng mã nhiều sản phẩm thì
// lấy hợp mọi người tạo của mã (không chọn theo tên / thông số), ẩn khi bất kỳ ai bị ẩn; có spId thì hợp thêm người tạo của spId.
// Dòng lấy từ công tác (WorkItems, như takeoff): theo ctId nếu có; mã không có trong danh mục -> công tác cùng mã; không mã -> công
// tác cùng tên + đơn vị; có cả công tác lẫn sản phẩm nguồn -> hợp. Bỏ xem Giá nhà thầu (ptDgnt) -> ẩn giá dòng; bỏ xem Đơn giá
// (ptDg) -> ẩn khi công tác không có giá nhà thầu (giá mua lùi về đơn giá). Dòng đã lưu không giữ ctId / spId: hợp thêm với các
// dòng bóc tách cùng dự án (Lines) cùng mã, không mã thì cùng tên dòng đầu (dòng đổi tên vẫn ra công tác nguồn; nhiều dòng khớp ->
// ẩn khi bất kỳ dòng nào bị ẩn). Không tra được nguồn trong danh mục / thư viện công tác (người xem tự sửa được dòng bóc tách: đổi
// tên, đổi mã, xoá) mà dự án có dòng bóc tách bị ẩn -> mơ hồ, ẩn (đóng); dự án không có dòng nào bị ẩn -> không ẩn. Thiếu bộ đọc
// cần dùng -> ẩn (đóng). Dòng mang ctId của công tác không còn trong thư viện / spId của sản phẩm không còn trong danh mục (đã
// xoá) -> không tra được người tạo, ẩn (đóng).
// Dự án không còn dòng bóc tách nào (đã xoá, hoặc xoá rồi tạo lại cùng mã; đơn / phiếu không FK tới dự án nên vẫn còn) -> coi
// như dự án có dòng bị ẩn (mơ hồ, đóng). Danh mục / thư viện công tác / dòng bóc tách đọc về đủ qscore.LIM dòng (có thể bị cắt:
// người xem tự đẩy nguồn của người khác ra ngoài lần đọc) -> coi như thiếu bộ đọc đó (đóng).
// Phiếu thanh toán (tt, dòng "Đợt n" không mã): ẩn % / tiền / tổng khi dự án có BẤT KỲ dòng bóc tách bị ẩn (bỏ xem ptDgnt hoặc ptDg,
// không xét nhà cung cấp của dòng vì người xem tự đổi được) hoặc đơn / phiếu chiết khấu cùng dự án + nhà cung cấp có dòng bị ẩn;
// gửi phiếu đó bị từ chối.
// Người xem CHỈ có mức theo thương hiệu (không luật theo người tạo - nccOnly): dòng đang bị ẩn không đổi được nhà cung cấp /
// thương hiệu, không xoá được (takeoff, msgAnDoi) nên phiếu thanh toán chỉ ẩn khi dòng bị ẩn thuộc đúng nhà cung cấp của phiếu
// (mhNcc của dòng); dòng hàng gõ tay (không nguồn) chỉ ẩn khi dự án có dòng bị ẩn không mã (đổi tên được nên khớp tên mơ hồ);
// dự án chưa có dòng bóc tách không làm ẩn dòng gõ tay. Luật không khai HasUserRules -> coi như có luật theo người tạo (đóng).
// Mã của sản phẩm kho Dezon bị Ẩn với người xem nhưng đồng nghiệp được chỉ định thì thấy (HiddenSharedReader): xét luật như sản phẩm
// có trong danh mục, không coi là dòng gõ tay.
// Không có luật nào: y như cũ, không đọc thêm gì.

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// ownerTab: tab của danh mục quyền chứa mục giá sản phẩm (khoá mục theo access/catalog.json).
const ownerTab = "sanpham"

// ownerGiaItems: bỏ xem 1 trong 3 mục -> ẩn cả nhóm (giá đại lý + %CK suy ra giá bán lẻ).
var ownerGiaItems = []string{"gia_ban_le", "ck_dai_ly_pct", "giaDaiLy"}

// giaItemChu: khoá tiền của dòng hàng bị đặt 0 khi ẩn giá theo người tạo.
var giaItemChu = []string{"donGiaGoc", "donGia", "thanhTien"}

// errAnGiaChu: câu 403 khi gửi đơn / phiếu có dòng hàng (mã ma, tên ten) bị ẩn giá theo người tạo; dòng không mã gọi theo tên dòng đầu.
func errAnGiaChu(ma, ten string) error {
	if ma == "" {
		if ten = jsval.Trim(strings.SplitN(ten, "\n", 2)[0]); ten != "" {
			ten = " \"" + ten + "\""
		}
		return apperr.Forbidden("Bạn chưa được cấp quyền xem giá dòng hàng" + ten + " nên không gửi được đơn mua hàng / phiếu đề xuất có dòng này")
	}
	return apperr.Forbidden("Bạn chưa được cấp quyền xem giá sản phẩm " + ma + " nên không gửi được đơn mua hàng / phiếu đề xuất có sản phẩm này")
}

// ttItemChu: khoá của dòng "Đợt n" (phiếu thanh toán) bị đặt 0 khi ẩn theo người tạo.
var ttItemChu = []string{"pct", "thanhTien"}

// chuGia: luật theo người tạo của 1 người xem + chỉ mục danh mục / công tác (đọc 1 lần mỗi request). nil = không giới hạn.
type chuGia struct {
	r       contracts.OwnerRules
	nccOnly bool                   // chỉ có mức theo thương hiệu (không luật theo người tạo): phiếu thanh toán ẩn theo nhà cung cấp của dòng
	byCode  map[string][]*omap.Map // mã (chữ thường) -> sản phẩm; nil = chưa nối danh mục
	khuat   map[string][]*omap.Map // mã (chữ thường) -> sản phẩm kho Dezon bị Ẩn với người xem (không có trong byCode)
	byID    map[string]string      // recordId sản phẩm -> khoá chủ (spChu)
	noCt    bool                   // chưa nối thư viện công tác: dòng cần tra công tác bị ẩn (đóng)
	ctByID  map[string]*omap.Map   // id công tác -> công tác
	ctByMa  map[string][]*omap.Map // mã sản phẩm của công tác (chữ thường) -> công tác
	ctByTen map[string][]*omap.Map // tên (dòng đầu) + đơn vị (chữ thường) -> công tác
	memo    map[string]bool        // khoá chủ sản phẩm -> bị ẩn giá
	ctMemo  map[string][2]bool     // người tạo (chữ thường) -> {bỏ xem ptDgnt, bỏ xem ptDg}
	ttMemo  map[[2]string]bool     // dự án + nhà cung cấp -> phiếu thanh toán bị ẩn
	btMemo  map[string]*btIdx      // dự án -> dòng bóc tách
}

// btIdx: dòng bóc tách của 1 dự án, chỉ mục theo mã / tên dòng đầu (chữ thường).
type btIdx struct {
	all   []*omap.Map
	byMa  map[string][]*omap.Map
	byTen map[string][]*omap.Map
	coAn  [2]int8 // nhớ btCoAn: [giá dòng, tổng nhà cung cấp]; 0 chưa xét, 1 không, 2 có
	mat   bool    // dự án không có dòng bóc tách nào (đã xoá / tạo lại cùng mã): nguồn mơ hồ -> btCoAn = true
}

// chuGiaOf: luật theo người tạo của a ở QS + danh mục sản phẩm. Lỗi đọc quyền / danh mục trả nguyên (đọc: báo lỗi, ghi: từ chối).
func (s *Service) chuGiaOf(ctx context.Context, a *actor.Actor) (*chuGia, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	r, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil || r == nil {
		return nil, err
	}
	v := &chuGia{r: r, nccOnly: !hasUserRules(r), memo: map[string]bool{}, ctByID: map[string]*omap.Map{}, ctByMa: map[string][]*omap.Map{},
		ctByTen: map[string][]*omap.Map{}, ctMemo: map[string][2]bool{}, ttMemo: map[[2]string]bool{}, btMemo: map[string]*btIdx{}}
	if s.catalog != nil {
		list, err := s.catalog.GetProductsCached(ctx)
		if err != nil {
			return nil, err
		}
		if catTrunc(list) { // có thể bị cắt: coi như chưa nối danh mục (đóng)
			return v.ctDoc(ctx, s)
		}
		if h, ok := s.catalog.(contracts.HiddenSharedReader); ok {
			an, err := h.HiddenShared(ctx)
			if err != nil {
				return nil, err
			}
			v.khuat = map[string][]*omap.Map{}
			for _, x := range an {
				if m := jsval.AsMap(x); m != nil {
					if c := normMa(m.Val("ma")); c != "" {
						v.khuat[c] = append(v.khuat[c], m)
					}
				}
			}
		}
		v.byCode, v.byID = map[string][]*omap.Map{}, map[string]string{}
		for _, x := range list {
			if m, _ := x.(*omap.Map); m != nil {
				if id := jsval.S(m.Val("recordId")); id != "" {
					v.byID[id] = spChu(m)
				}
				if c := normMa(m.Val("ma")); c != "" {
					v.byCode[c] = append(v.byCode[c], m)
				}
			}
		}
	}
	return v.ctDoc(ctx, s)
}

// userRuler: tuỳ chọn của contracts.OwnerRules (access): HasUserRules = có luật theo người tạo (N46, bảng access_owner_grants);
// false = chỉ có mức theo thương hiệu (chỉ áp cho sản phẩm).
type userRuler interface{ HasUserRules() bool }

// hasUserRules: r có luật theo người tạo; r không cài userRuler -> coi như có (không chắc thì đóng).
func hasUserRules(r contracts.OwnerRules) bool {
	if u, ok := r.(userRuler); ok {
		return u.HasUserRules()
	}
	return true
}

// catTrunc: danh mục sản phẩm (GetProductsCached) có thể bị cắt ở giới hạn đọc qscore.LIM - phần của công ty hoặc phần kho chung
// (spChung) đủ LIM dòng (GetProducts đọc mỗi phần tối đa LIM rồi ghép), như catTrunc của takeoff / projects.
func catTrunc(list []any) bool {
	rieng, chung := 0, 0
	for _, x := range list {
		if m := jsval.AsMap(x); m != nil && jsval.Truthy(m.Val("spChung")) {
			chung++
		} else {
			rieng++
		}
	}
	return rieng >= qscore.LIM || chung >= qscore.LIM
}

// ctDoc: nạp thư viện công tác vào v; thiếu bộ đọc hoặc đọc về đủ qscore.LIM dòng (có thể bị cắt) -> noCt (đóng).
func (v *chuGia) ctDoc(ctx context.Context, s *Service) (*chuGia, error) {
	if s.works == nil {
		v.noCt = true
		return v, nil
	}
	list, err := s.works.CtList(ctx)
	if err != nil {
		return nil, err
	}
	if len(list) >= qscore.LIM {
		v.noCt = true
		return v, nil
	}
	for _, x := range list {
		m, _ := x.(*omap.Map)
		if m == nil {
			continue
		}
		if id := jsval.S(m.Val("id")); id != "" {
			v.ctByID[id] = m
		}
		if c := normMa(m.Val("maSP")); c != "" {
			v.ctByMa[c] = append(v.ctByMa[c], m)
		}
		k := ctTen(m.Val("ten")) + "\x00" + normMa(m.Val("dvt"))
		v.ctByTen[k] = append(v.ctByTen[k], m)
		if normMa(m.Val("dvt")) == "" { // công tác không có đơn vị: dòng bóc tách / đơn lưu đơn vị mặc định "Cái"
			k = ctTen(m.Val("ten")) + "\x00cái"
			v.ctByTen[k] = append(v.ctByTen[k], m)
		}
	}
	return v, nil
}

// spChu: khoá chủ của sản phẩm p trong danh mục (người tạo + thương hiệu, contracts.OwnerKey) để áp cả mức theo thương hiệu;
// công tác giữ username thường (ctLuat).
func spChu(p *omap.Map) string {
	return contracts.OwnerKey(jsval.S(p.Val("nguoiTao")), jsval.S(p.Val("thuongHieu")))
}

func normMa(v any) string { return strings.ToLower(jsval.Trim(jsval.S(v))) }

// ctTen: tên để so với công tác (dòng đầu, chữ thường, bỏ khoảng trắng hai đầu) như takeoff.
func ctTen(v any) string { return normMa(strings.SplitN(jsval.S(v), "\n", 2)[0]) }

// ctIDOf / spIDOf: công tác / sản phẩm nguồn của dòng hàng client gửi (extra.ctId / extra.spId, không có thì ctId / recordId);
// dòng đã lưu không có -> "".
func ctIDOf(it any) string {
	if id := jsval.S(jsval.Get(jsval.Get(it, "extra"), "ctId")); id != "" {
		return id
	}
	return jsval.S(jsval.Get(it, "ctId"))
}

func spIDOf(it any) string {
	if id := jsval.S(jsval.Get(jsval.Get(it, "extra"), "spId")); id != "" {
		return id
	}
	return jsval.S(jsval.Get(it, "recordId"))
}

// anItem: dòng hàng dạng client (ma, ten, dvt, ctId, spId) của phiếu thuộc dự án maDA bị ẩn giá với người xem.
func (s *Service) anItem(ctx context.Context, v *chuGia, maDA, it any) (bool, error) {
	return s.anNguon(ctx, v, maDA, jsval.Get(it, "ma"), jsval.Get(it, "ten"), jsval.Get(it, "dvt"), ctIDOf(it), spIDOf(it))
}

// anRow: dòng hàng thô của database (ma_sp, ten_sp, dvt) của phiếu thuộc dự án maDA bị ẩn giá với người xem.
func (s *Service) anRow(ctx context.Context, v *chuGia, maDA any, r *omap.Map) (bool, error) {
	return s.anNguon(ctx, v, maDA, r.Val("ma_sp"), r.Val("ten_sp"), r.Val("dvt"), "", "")
}

// anNguon: v.an, hợp với các dòng bóc tách của dự án maDA cùng mã (không mã: cùng tên dòng đầu) - dòng đã lưu mất ctId / spId nên
// nguồn tra qua dòng bóc tách; nhiều dòng khớp -> ẩn khi bất kỳ dòng nào bị ẩn. Không tra được nguồn trong danh mục / thư viện
// công tác (coNguon) mà dự án có dòng bóc tách bị ẩn -> ẩn (mơ hồ: dòng bóc tách người xem tự sửa được, nên khớp dòng bóc tách không
// tính là nguồn). Thiếu bộ đọc dòng -> ẩn (đóng). Không dự án -> v.an.
func (s *Service) anNguon(ctx context.Context, v *chuGia, maDA, ma, ten, dvt any, ctID, spID string) (bool, error) {
	if v == nil {
		return false, nil
	}
	if v.an(ma, ten, dvt, ctID, spID) {
		return true, nil
	}
	code, t := normMa(ma), ctTen(ten)
	if code == "" && t == "" {
		return false, nil
	}
	bt, ok, err := s.btOf(ctx, v, maDA)
	if err != nil || !ok {
		return false, err
	}
	if bt == nil {
		return true, nil
	}
	ls := bt.byTen[t]
	if code != "" {
		ls = bt.byMa[code]
	}
	for _, l := range ls {
		if v.dongAn(l, v.ctAn) {
			return true, nil
		}
	}
	if v.coNguon(ma, ten, dvt) {
		return false, nil
	}
	if v.nccOnly {
		return v.btAnKhongMa(bt), nil
	}
	return v.btCoAn(bt, false), nil
}

// btAnKhongMa (nccOnly): dự án có dòng bóc tách không mã bị ẩn giá - dòng đổi tên được nên dòng hàng gõ tay có thể xuất phát từ
// nó; dòng có mã không đổi được mã khi bị ẩn (takeoff, msgAnDoiNguon) nên đã khớp theo mã. Dự án chưa có dòng nào: không.
func (v *chuGia) btAnKhongMa(bt *btIdx) bool {
	for _, l := range bt.all {
		if normMa(l.Val("maSP")) == "" && v.dongAn(l, v.ctAn) {
			return true
		}
	}
	return false
}

// coNguon: dòng hàng tra được nguồn ngoài dòng bóc tách: mã có trong danh mục hoặc thư viện công tác, không mã thì công tác cùng
// tên dòng đầu + đơn vị. Không tính ctId / spId client gửi (trỏ được tới công tác / sản phẩm mồi của chính người xem).
func (v *chuGia) coNguon(ma, ten, dvt any) bool {
	if c := normMa(ma); c != "" {
		return len(v.byCode[c]) > 0 || len(v.ctByMa[c]) > 0
	}
	return len(v.ctByTen[ctTen(ten)+"\x00"+normMa(dvt)]) > 0
}

// btCoAn: dự án có dòng bóc tách bị ẩn: giá dòng (ctAn) hoặc tổng nhà cung cấp (tong: ctAnTong); dự án đã xoá -> có. Nhớ trong bt.
func (v *chuGia) btCoAn(bt *btIdx, tong bool) bool {
	if bt.mat {
		return true
	}
	k, ca := 0, v.ctAn
	if tong {
		k, ca = 1, v.ctAnTong
	}
	if bt.coAn[k] == 0 {
		bt.coAn[k] = 1
		for _, l := range bt.all {
			if v.dongAn(l, ca) {
				bt.coAn[k] = 2
				break
			}
		}
	}
	return bt.coAn[k] == 2
}

// btOf: dòng bóc tách của dự án maDA (nhớ theo dự án). ok = false: không có dự án; bt = nil: thiếu bộ đọc dòng, hoặc đọc về đủ
// qscore.LIM dòng (có thể bị cắt) -> có luật thì đóng. Không có dòng nào -> bt.mat (không hỏi dự án còn không: mã dự án đã xoá
// tạo lại được).
func (s *Service) btOf(ctx context.Context, v *chuGia, maDA any) (bt *btIdx, ok bool, err error) {
	da := jsval.Trim(jsval.S(maDA))
	if da == "" {
		return nil, false, nil
	}
	if bt, hit := v.btMemo[da]; hit {
		return bt, true, nil
	}
	if s.lines != nil {
		ls, err := s.lines.GetLines(ctx, da)
		if err != nil {
			return nil, false, err
		}
		if len(ls) >= qscore.LIM {
			v.btMemo[da] = nil
			return nil, true, nil
		}
		bt = &btIdx{byMa: map[string][]*omap.Map{}, byTen: map[string][]*omap.Map{}}
		for _, x := range ls {
			l := jsval.AsMap(x)
			if l == nil {
				continue
			}
			bt.all = append(bt.all, l)
			if c := normMa(l.Val("maSP")); c != "" {
				bt.byMa[c] = append(bt.byMa[c], l)
			}
			if t := ctTen(l.Val("ten")); t != "" {
				bt.byTen[t] = append(bt.byTen[t], l)
			}
		}
		bt.mat = len(bt.all) == 0
	}
	v.btMemo[da] = bt
	return bt, true, nil
}

// an: dòng hàng có mã ma, tên ten, đơn vị dvt, công tác nguồn ctID, sản phẩm nguồn spID bị ẩn giá với người xem (dòng trống: không).
func (v *chuGia) an(ma, ten, dvt any, ctID, spID string) bool {
	if v == nil {
		return false
	}
	if ctID == "" && spID == "" && normMa(ma) == "" && jsval.Trim(jsval.S(ten)) == "" {
		return false
	}
	return v.dongAn(omap.Of("ma", ma, "ten", ten, "dvt", dvt, "ctId", ctID, "recordId", spID), v.ctAn)
}

// dongAn: dòng l (dòng bóc tách dạng lineToObj hoặc dòng hàng: maSP / ma, ten, dvt, extra.ctId / ctId, extra.spId / recordId) bị
// ẩn giá, như lineHid của projects: công tác nguồn (xét bằng ca) hợp với sản phẩm nguồn (người tạo của id hợp mọi người tạo của
// mã trong danh mục); mã không có trong danh mục và chưa thấy công tác theo id: có mã -> công tác cùng mã, không mã -> công tác
// cùng tên dòng đầu + đơn vị. Thiếu bộ đọc cần dùng, ctId không còn trong thư viện công tác hoặc spId không còn trong danh mục
// (đã xoá: mơ hồ) -> ẩn.
func (v *chuGia) dongAn(l *omap.Map, ca func(*omap.Map) bool) bool {
	ex := jsval.AsMap(l.Val("extra"))
	ctFound := false
	if id := jsval.S(jsval.Or(ex.Val("ctId"), l.Val("ctId"))); id != "" {
		if v.noCt {
			return true
		}
		ct := v.ctByID[id]
		if ct == nil || ca(ct) {
			return true
		}
		ctFound = true
	}
	code := normMa(jsval.Or(l.Val("maSP"), l.Val("ma")))
	spID := jsval.S(jsval.Or(ex.Val("spId"), l.Val("recordId")))
	if code != "" || spID != "" {
		if v.byCode == nil {
			return true
		}
		who, spFound := v.byID[spID]
		if spID != "" && (!spFound || v.chuAn(who)) { // spId không còn trong danh mục (đã xoá): không tra được người tạo -> ẩn
			return true
		}
		if v.spAn(v.khuat[code]) {
			return true
		}
		if ps := v.byCode[code]; len(ps) > 0 {
			return v.spAn(ps)
		}
	}
	if ctFound {
		return false
	}
	if v.noCt {
		return true
	}
	if code != "" {
		return v.ctsAn(v.ctByMa[code], ca)
	}
	return v.ctsAn(v.ctByTen[ctTen(l.Val("ten"))+"\x00"+normMa(l.Val("dvt"))], ca)
}

// spAn: có sản phẩm nào cùng mã ps có người tạo bị ẩn giá. Không chọn theo tên / thông số (người xem tự tạo được sản phẩm mồi
// cùng mã, trùng tên dòng): lấy hợp mọi người tạo của mã.
func (v *chuGia) spAn(ps []*omap.Map) bool {
	for _, p := range ps {
		if v.chuAn(spChu(p)) {
			return true
		}
	}
	return false
}

// ctsAn: có công tác nào trong cts bị ẩn giá theo ca (nhiều công tác = mơ hồ -> đóng).
func (v *chuGia) ctsAn(cts []*omap.Map, ca func(*omap.Map) bool) bool {
	for _, ct := range cts {
		if ca(ct) {
			return true
		}
	}
	return false
}

// ctLuat: {bỏ xem ptDgnt, bỏ xem ptDg} trên công tác ct theo người tạo.
func (v *chuGia) ctLuat(ct *omap.Map) [2]bool {
	who := strings.ToLower(jsval.S(ct.Val("nguoiTao")))
	if who == "" {
		return [2]bool{}
	}
	h, ok := v.ctMemo[who]
	if !ok {
		if v.r.Has(who) {
			h = [2]bool{v.r.Denied(ownerTab, who, "ptDgnt", "view"), v.r.Denied(ownerTab, who, "ptDg", "view")}
		}
		v.ctMemo[who] = h
	}
	return h
}

// ctAn: giá mua của dòng từ công tác ct bị ẩn: bỏ xem ptDgnt, hoặc bỏ xem ptDg khi công tác không có giá nhà thầu.
func (v *chuGia) ctAn(ct *omap.Map) bool {
	h := v.ctLuat(ct)
	return h[0] || (h[1] && qscore.N(ct.Val("dgnt")) == 0)
}

// ctAnTong: tổng theo nhà cung cấp (kế hoạch thanh toán) bị ẩn khi bỏ xem ptDgnt hoặc ptDg, như mhHidden của projects.
func (v *chuGia) ctAnTong(ct *omap.Map) bool {
	h := v.ctLuat(ct)
	return h[0] || h[1]
}

func (v *chuGia) chuAn(who string) bool {
	if who == "" {
		return false
	}
	if h, ok := v.memo[who]; ok {
		return h
	}
	h := false
	if v.r.Has(who) {
		for _, it := range ownerGiaItems {
			if v.r.Denied(ownerTab, who, it, "view") {
				h = true
				break
			}
		}
	}
	v.memo[who] = h
	return h
}

// boGiaChu: ẩn giá theo người tạo trên 1 phiếu (sửa tại chỗ). Phiếu không kèm dòng (danh sách của Admin) đọc dòng để biết.
// Phiếu thanh toán xét dòng bóc tách, đơn / phiếu chiết khấu cùng dự án + nhà cung cấp (ttAn).
func (s *Service) boGiaChu(ctx context.Context, v *chuGia, m *omap.Map) error {
	if jsval.StrictEquals(m.Val("loai"), "tt") {
		hid, err := s.ttAn(ctx, v, m.Val("maDA"), m.Val("supplier"))
		if err != nil || !hid {
			return err
		}
		for _, it := range jsval.AsArray(m.Val("items")) {
			if im, ok := it.(*omap.Map); ok {
				anDong(im, ttItemChu)
			}
		}
		anDauPhieu(m)
		return nil
	}
	maDA, err := s.maDAOf(ctx, m)
	if err != nil {
		return err
	}
	if !m.Has("items") {
		rows, err := s.dongCuaPhieu(ctx, m)
		if err != nil {
			return err
		}
		for _, r := range rows {
			hid, err := s.anRow(ctx, v, maDA, r)
			if err != nil {
				return err
			}
			if hid {
				anDauPhieu(m)
				return nil
			}
		}
		return nil
	}
	hid := false
	for _, it := range jsval.AsArray(m.Val("items")) {
		im, ok := it.(*omap.Map)
		if !ok {
			continue
		}
		h, err := s.anItem(ctx, v, maDA, im)
		if err != nil {
			return err
		}
		if h {
			hid = true
			anDong(im, giaItemChu)
		}
	}
	if hid {
		anDauPhieu(m)
	}
	return nil
}

// maDAOf: dự án của phiếu m (maDA; đơn mua hàng không kèm maDA -> đọc đầu đơn theo maDon). Không có -> "".
func (s *Service) maDAOf(ctx context.Context, m *omap.Map) (any, error) {
	if m.Has("maDA") || !m.Has("maDon") {
		return m.Val("maDA"), nil
	}
	h, err := s.repo.OrderByCode(ctx, m.Val("maDon"))
	if err != nil || h == nil {
		return "", err
	}
	return h.Val("ma_du_an"), nil
}

// anDong: các khoá keys của dòng -> 0, khoá cuối "_an" liệt kê khoá đã ẩn (khoá dòng không có thì bỏ qua).
func anDong(im *omap.Map, keys []string) {
	zero(im, keys)
	an := []any{}
	for _, k := range keys {
		if im.Has(k) {
			an = append(an, k)
		}
	}
	im.Set("_an", an)
}

// ttAn: phiếu thanh toán của dự án maDA, nhà cung cấp ncc bị ẩn (dòng "Đợt n" không mã, tiền theo % tổng của nhà cung cấp): dự án
// có bất kỳ dòng bóc tách bị ẩn (bỏ xem ptDgnt hoặc ptDg, như mhHidden của projects; không xét nhà cung cấp của dòng vì người xem
// tự đổi được -> đóng; thiếu bộ đọc dòng -> ẩn), hoặc đơn mua hàng / phiếu chiết khấu cùng dự án + nhà cung cấp (không phân biệt
// hoa thường) chứa dòng bị ẩn giá. Nhớ theo dự án + nhà cung cấp.
func (s *Service) ttAn(ctx context.Context, v *chuGia, maDA, ncc any) (bool, error) {
	key := [2]string{jsval.S(maDA), jsval.Trim(jsval.S(ncc))}
	if h, ok := v.ttMemo[key]; ok {
		return h, nil
	}
	h, err := s.ttAnDoc(ctx, v, maDA, jsval.Trim(jsval.S(ncc)))
	if err != nil {
		return false, err
	}
	v.ttMemo[key] = h
	return h, nil
}

func (s *Service) ttAnDoc(ctx context.Context, v *chuGia, maDA any, ncc string) (bool, error) {
	bt, ok, err := s.btOf(ctx, v, maDA)
	if err != nil {
		return false, err
	}
	if ok && bt == nil {
		return true, nil
	}
	if bt != nil && v.btNccAn(bt, ncc) {
		return true, nil
	}
	orders, err := s.repo.OrdersOfProject(ctx, maDA)
	if err != nil {
		return false, err
	}
	for _, o := range orders {
		if !strings.EqualFold(jsval.Trim(jsval.S(o.Val("nha_cung_cap"))), ncc) {
			continue
		}
		rows, err := s.repo.OrderItems(ctx, o.Val("ma_don"))
		if err != nil {
			return false, err
		}
		for _, r := range rows {
			if hid, err := s.anRow(ctx, v, maDA, r); err != nil || hid {
				return hid, err
			}
		}
	}
	dxs, err := s.repo.ProposalsOfProject(ctx, maDA)
	if err != nil {
		if dxThieuBang(err) {
			return false, nil
		}
		return false, err
	}
	for _, d := range dxs {
		if jsval.StrictEquals(d.Val("loai"), "tt") || !strings.EqualFold(jsval.Trim(jsval.S(d.Val("nha_cung_cap"))), ncc) {
			continue
		}
		rows, err := s.repo.ProposalItems(ctx, dxBang("ck"), d.Val("ma_de_xuat"))
		if err != nil {
			return false, err
		}
		for _, r := range rows {
			if hid, err := s.anRow(ctx, v, maDA, r); err != nil || hid {
				return hid, err
			}
		}
	}
	return false, nil
}

// btNccAn: dòng bóc tách làm ẩn phiếu thanh toán của nhà cung cấp ncc. Có luật theo người tạo: bất kỳ dòng bị ẩn (btCoAn, như
// cũ). Chỉ có mức theo thương hiệu: dòng bị ẩn có nhà cung cấp (mhNcc, như kế hoạch thanh toán gom) trùng ncc (không phân biệt
// hoa thường); phiếu không ghi nhà cung cấp hoặc dự án không còn dòng nào (mơ hồ) -> như btCoAn (đóng).
func (v *chuGia) btNccAn(bt *btIdx, ncc string) bool {
	if !v.nccOnly || ncc == "" || bt.mat {
		return v.btCoAn(bt, true)
	}
	for _, l := range bt.all {
		if strings.EqualFold(mhNcc(l), ncc) && v.dongAn(l, v.ctAnTong) {
			return true
		}
	}
	return false
}

// mhNcc: khoá nhà cung cấp của dòng bóc tách như mhNcc_ của giao diện (ncc, không có thì thương hiệu, không có thì "Khác").
func mhNcc(l *omap.Map) string {
	if k := jsval.Trim(jsval.S(jsval.Or(l.Val("ncc"), l.Val("thuongHieu"), "Khác"))); k != "" {
		return k
	}
	return "Khác"
}

// anDauPhieu: tổng tiền của phiếu -> 0, khoá an ở cuối (giữ "von" nếu đã có).
func anDauPhieu(m *omap.Map) {
	zero(m, giaHead)
	if !m.Has("an") {
		m.Set("an", []any{"chu"})
	}
}

// dongCuaPhieu: dòng của 1 phiếu trong danh sách Admin: đơn mua hàng có maDon, phiếu đề xuất có ma + loai; khác -> không có.
func (s *Service) dongCuaPhieu(ctx context.Context, m *omap.Map) ([]*omap.Map, error) {
	if m.Has("maDon") {
		return s.repo.OrderItems(ctx, m.Val("maDon"))
	}
	if m.Has("ma") && m.Has("loai") {
		return s.repo.ProposalItems(ctx, dxBang(m.Val("loai")), m.Val("ma"))
	}
	return nil, nil
}

// chanChu: từ chối gửi khi có dòng hàng (của dự án maDA) bị ẩn giá theo người tạo với a (lỗi đọc quyền / danh mục cũng từ chối).
func (s *Service) chanChu(ctx context.Context, a *actor.Actor, maDA any, items []any) error {
	v, err := s.chuGiaOf(ctx, a)
	if err != nil || v == nil {
		return err
	}
	for _, it := range items {
		hid, err := s.anItem(ctx, v, maDA, it)
		if err != nil {
			return err
		}
		if hid {
			return errAnGiaChu(jsval.Trim(jsval.S(jsval.Get(it, "ma"))), jsval.S(jsval.Get(it, "ten")))
		}
	}
	return nil
}

// chanTT: từ chối gửi phiếu thanh toán dx khi phiếu đó bị ẩn theo người tạo với a (ttAn; lỗi đọc cũng từ chối).
func (s *Service) chanTT(ctx context.Context, a *actor.Actor, dx any) error {
	if !jsval.StrictEquals(jsval.Get(dx, "loai"), "tt") {
		return nil
	}
	v, err := s.chuGiaOf(ctx, a)
	if err != nil || v == nil {
		return err
	}
	ncc := jsval.Trim(jsval.S(jsval.Get(dx, "supplier")))
	hid, err := s.ttAn(ctx, v, jsval.Get(dx, "maDA"), ncc)
	if err != nil {
		return err
	}
	if hid {
		return apperr.Forbidden("Bạn chưa được cấp quyền xem giá hàng của nhà cung cấp " + ncc + " nên không gửi được phiếu thanh toán này")
	}
	return nil
}
