package projects

// Quyền theo người tạo (chủ dữ liệu, module access - bảng access_owner_grants) trên dữ liệu rời của dự án, chỉ bản Go:
//   - lịch sử báo giá (bgHist): dòng bản chụp có sản phẩm nguồn (recordId / extra.spId, không có thì theo mã trong danh mục) mà người
//     xem bị bỏ xem Giá bán lẻ / %Chiết khấu / Giá đại lý (tab sanpham) của chủ: khoá giá (chuLineKeys, gồm cả đơn giá bán như dòng
//     bóc tách của takeoff) = 0, extra bỏ dxGiam; mục lá của tờ bìa trừ phần thành tiền bị ẩn; key dựng lại. Dòng bản chụp không có
//     "_an" (bgSnap_ của giao diện không chụp khoá này, key phải khớp).
//   - bảng Phần thô (phanTho, cả bản chụp): dòng có công tác nguồn (theo id công tác "ctId", không có thì maSP, rồi tên + đơn vị
//     trong thư viện công tác) mà người xem bị bỏ xem Đơn giá nhà thầu (ptDgnt) / Đơn giá (ptDg) của chủ: nhóm giá đó = 0, thêm khoá
//     cuối "_an". Hạng mục kiểu diện tích (mode area / area0): đơn giá chung "up" lấy từ công tác của nhóm (ctSyncTemplate_) -> bỏ
//     xem ptDg thì up = 0, khoá cuối "_an" của hạng mục = ["up"]. Mục 3.1 / 3 (lá) của tờ bìa bản chụp trừ phần tổng Phần thô bị ẩn
//     (= ptComputeAll trên bảng đã cắt, như coverAutoOf_ của giao diện).
//   - chủ mơ hồ (cùng mã / tên nhiều chủ, không chọn chắc được): ẩn nếu bất kỳ chủ nào bị ẩn (đóng). ctId trỏ công tác đã xoá:
//     người có luật bị ẩn cả nhóm giá công tác (ctLost). Không tìm được chủ (không ctId, tên không khớp - không có cờ nguồn): không ẩn.
//     Thiếu bộ đọc (danh mục / thư viện công tác / dòng bóc tách, kể cả đọc về chạm giới hạn qscore.LIM dòng) mà người xem có luật:
//     đóng (coi như bị ẩn). recordId / extra.spId trỏ sản phẩm không còn trong danh mục: ẩn cả nhóm giá (spLost).
//   - ghi: ô bị ẩn của dòng đã có giữ số đang lưu; dòng Phần thô MỚI có ô giá bị ẩn gửi trống / 0 -> điền theo công tác nguồn
//     (ptMakeItem_ của giao diện bỏ giá ẩn, chờ máy chủ điền); up của hạng mục diện tích bị ẩn: hạng mục đã có giữ số đang lưu,
//     hạng mục mới điền theo công tác nguồn.
// Người xem chỉ có mức theo thương hiệu (không luật theo người tạo, hasUserRules = false): luật không chạm công tác -> giá công tác / Phần thô
// không bao giờ bị ẩn (ctLost, noWorks không đóng), không nạp thư viện công tác khi client không khai nhóm chuAnG.
// Chỉ ẩn khi bị bỏ XEM (giá trong dự án là bản chép của dự án; bỏ sửa không chặn ghi), như dòng bóc tách của takeoff.
// Không có luật (contracts.OwnerRulesOf = nil) và client không khai nhóm chuAnG lúc đọc: y như cũ, không đọc thêm gì.

import (
	"context"
	"math"
	"sort"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const (
	chuTab = "sanpham" // tab của danh mục quyền chứa mục theo chủ (access/catalog.json)
	chuAnG = "chu"     // nhóm của anKey: client đã nhận bản cắt theo người tạo (lần ghi sau luôn ghép, kể cả khi luật đã gỡ)
)

// chuGiaItems: bỏ xem 1 trong 3 mục -> ẩn cả nhóm giá của dòng (giá đại lý + %CK suy ra giá bán lẻ).
var chuGiaItems = []string{"gia_ban_le", "ck_dai_ly_pct", "giaDaiLy"}

// chuLineKeys: khoá giá của dòng bản chụp bị đặt 0 (cùng takeoff: nhóm giá vốn + đơn giá bán, thành tiền bán).
var chuLineKeys = []string{"donGiaVon", "chietKhau", "lnPct", "giamGiaNcc", "thanhTienVon", "donGiaBan", "donGia", "thanhTienBan"}

// chuSnapKeys: khoá giá của dòng bản chụp (snapFields) lấy lại theo dòng đang lưu khi ghi.
var chuSnapKeys = []string{"donGiaVon", "chietKhau", "lnPct", "donGiaBan"}

// Phần thô: khoá theo mục; mkPct / lnPct (cùng một giá suy ra giá kia) thuộc cả hai; khoá "_" là số giao diện tự tính (ptSecTotals).
var (
	chuPtNT = []string{"dgnt", "giaNCC", "ckNT", "mkPct", "lnPct", "_ttnt", "_ttCost"} // ptDgnt
	chuPtDG = []string{"dg", "ckKH", "mkPct", "lnPct", "_dgCK", "_tt"}                 // ptDg
	chuPtAn = []string{"dgnt", "dg", "giaNCC", "ckNT", "mkPct", "ckKH", "lnPct"}       // thứ tự của "_an"
)

// chuView: luật theo chủ của 1 người xem + chỉ mục danh mục sản phẩm / thư viện công tác (nạp khi cần, 1 lần mỗi request).
type chuView struct {
	r        contracts.OwnerRules // nil: chỉ ghép theo dữ liệu client khai (luật đã gỡ giữa chừng)
	claim    bool                 // client khai chuAnG lúc đọc
	byID     map[string]string    // recordId -> khoá chủ sản phẩm (prodKey: người tạo + thương hiệu)
	idCode   map[string]string    // recordId -> mã (chữ thường)
	byCode   map[string][]*omap.Map
	ctByID   map[string]*omap.Map
	ctByMa   map[string][]*omap.Map
	ctByTen  map[string][]*omap.Map
	ctByDong map[string][]*omap.Map // tên (dòng đầu) + đơn vị, như ctByTen của takeoff: tìm công tác của dòng bóc tách / bản chụp
	ctByGrp  map[string][]*omap.Map // loại + hạng mục (nhóm của thư viện, ctSyncTemplate_), theo thứ tự thuTu
	noProds  bool                   // thiếu bộ đọc danh mục sản phẩm
	noWorks  bool                   // thiếu bộ đọc thư viện công tác
	nccOnly  bool                   // chỉ có mức theo thương hiệu (không luật theo người tạo): công tác không bị ẩn
	giaMemo  map[string]bool
	ptMemo   map[string][2]bool
}

// chuOf: luật theo chủ của a ở QS; an = nhóm client khai (ghi). nil = không có luật và không khai. Lỗi đọc quyền trả nguyên
// (đọc: báo lỗi, ghi: từ chối).
func (s *Service) chuOf(ctx context.Context, a *actor.Actor, an any) (*chuView, error) {
	var r contracts.OwnerRules
	if s.access != nil && a != nil {
		var err error
		if r, err = contracts.OwnerRulesOf(s.access, ctx, a, "qs"); err != nil {
			return nil, err
		}
	}
	claim := claimedGroup(an, chuAnG)
	if r == nil && !claim {
		return nil, nil
	}
	return &chuView{r: r, claim: claim, nccOnly: r != nil && !hasUserRules(r), giaMemo: map[string]bool{}, ptMemo: map[string][2]bool{}}, nil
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

func chuNorm(v any) string { return strings.ToLower(jsval.Trim(jsval.S(v))) }

// load: nạp chỉ mục danh mục sản phẩm (prods) / thư viện công tác (works) nếu chưa nạp. Thiếu bộ đọc -> chỉ mục rỗng + cờ
// noProds / noWorks (có luật thì đóng).
func (v *chuView) load(ctx context.Context, s *Service, prods, works bool) error {
	if prods && v.byID == nil {
		v.byID, v.idCode, v.byCode = map[string]string{}, map[string]string{}, map[string][]*omap.Map{}
		v.noProds = s.catalog == nil
		if s.catalog != nil {
			list, err := s.catalog.GetProductsCached(ctx)
			if err != nil {
				v.byID = nil
				return err
			}
			v.noProds = catTrunc(list)
			for _, x := range list {
				m := jsval.AsMap(x)
				if m == nil {
					continue
				}
				if id := jsval.S(m.Val("recordId")); id != "" {
					v.byID[id] = prodKey(m)
					v.idCode[id] = chuNorm(m.Val("ma"))
				}
				if c := chuNorm(m.Val("ma")); c != "" {
					v.byCode[c] = append(v.byCode[c], m)
				}
			}
			// sản phẩm kho Dezon bị Ẩn với người xem (chỉ định cho đồng nghiệp): dòng có mã, không có spId vẫn chịu mức theo thương hiệu
			if h, ok := s.catalog.(contracts.HiddenSharedReader); ok {
				an, err := h.HiddenShared(ctx)
				if err != nil {
					v.byID = nil
					return err
				}
				khuat := map[string][]*omap.Map{}
				for _, x := range an {
					if m := jsval.AsMap(x); m != nil {
						if c := chuNorm(m.Val("ma")); c != "" && len(v.byCode[c]) == 0 {
							khuat[c] = append(khuat[c], m)
						}
					}
				}
				for c, ms := range khuat {
					v.byCode[c] = ms
				}
			}
		}
	}
	if works && v.ctByMa == nil {
		v.ctByMa, v.ctByTen, v.ctByDong = map[string][]*omap.Map{}, map[string][]*omap.Map{}, map[string][]*omap.Map{}
		v.ctByID, v.ctByGrp = map[string]*omap.Map{}, map[string][]*omap.Map{}
		v.noWorks = s.works == nil && !v.nccOnly
		if s.works != nil && (!v.nccOnly || v.claim) { // mức theo thương hiệu không ẩn công tác: chỉ nạp để điền theo "_an" client khai
			list, err := s.works.CtList(ctx)
			if err != nil {
				v.ctByMa = nil
				return err
			}
			v.noWorks = len(list) >= qscore.LIM // chạm giới hạn đọc: có thể thiếu công tác nguồn -> như thiếu bộ đọc (đóng)
			for _, x := range list {
				m := jsval.AsMap(x)
				if m == nil {
					continue
				}
				if id := jsval.S(m.Val("id")); id != "" {
					v.ctByID[id] = m
				}
				if c := chuNorm(m.Val("maSP")); c != "" {
					v.ctByMa[c] = append(v.ctByMa[c], m)
				}
				k := chuNorm(m.Val("ten")) + "\x00" + chuNorm(m.Val("dvt"))
				v.ctByTen[k] = append(v.ctByTen[k], m)
				ten, dvt := ctTen(m.Val("ten")), chuNorm(m.Val("dvt"))
				v.ctByDong[ten+"\x00"+dvt] = append(v.ctByDong[ten+"\x00"+dvt], m)
				if dvt == "" { // công tác không có đơn vị: dòng thêm vào bảng lưu đơn vị mặc định "Cái"
					v.ctByDong[ten+"\x00cái"] = append(v.ctByDong[ten+"\x00cái"], m)
				}
				t := jsval.S(m.Val("hangMuc"))
				if t == "" {
					t = "CHƯA PHÂN NHÓM"
				}
				g := ctGrp(m.Val("loai"), t)
				v.ctByGrp[g] = append(v.ctByGrp[g], m)
			}
			for _, g := range v.ctByGrp { // ctSortThuTu_: cùng loại theo thuTu, bằng nhau giữ thứ tự máy chủ
				sort.SliceStable(g, func(i, j int) bool { return qscore.N(g[i].Val("thuTu")) < qscore.N(g[j].Val("thuTu")) })
			}
		}
	}
	return nil
}

// catTrunc: danh mục sản phẩm (GetProductsCached) có thể bị cắt ở giới hạn đọc qscore.LIM - phần của công ty hoặc phần kho chung
// (spChung) đủ LIM dòng (như catTrunc của takeoff). Người có luật coi như thiếu bộ đọc (đóng).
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

// ctTen: tên công tác / dòng để so (dòng đầu, như ctTen của takeoff - dòng thêm từ công tác chỉ lấy dòng đầu của tên).
func ctTen(v any) string { return chuNorm(strings.SplitN(jsval.S(v), "\n", 2)[0]) }

// ctGrp: khoá nhóm loại báo giá + hạng mục (của công tác hoặc hạng mục bảng Phần thô).
func ctGrp(loai, t any) string {
	l := jsval.S(loai)
	if l == "" {
		l = "kt_chitiet"
	}
	return l + "\x00" + chuNorm(t)
}

// owners: người tạo (username, khác rỗng, không lặp) của các công tác (thư viện công tác không có nhà cung cấp).
func owners(list []*omap.Map) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range list {
		if o := jsval.S(m.Val("nguoiTao")); o != "" && !seen[strings.ToLower(o)] {
			seen[strings.ToLower(o)] = true
			out = append(out, o)
		}
	}
	return out
}

// prodKey: khoá chủ của sản phẩm m (dạng danh mục) truyền cho OwnerRules: người tạo + thương hiệu của chính sản phẩm đó (mức theo
// thương hiệu); không bao giờ rỗng - sản phẩm không rõ người tạo vẫn chịu mức theo thương hiệu.
func prodKey(m *omap.Map) string {
	return contracts.OwnerKey(jsval.S(m.Val("nguoiTao")), jsval.S(m.Val("thuongHieu")))
}

// prodOwners: khoá chủ (prodKey) không lặp (so cả khoá, chữ thường: cùng người tạo khác thương hiệu là hai chủ) của first (khoá
// đã tính, "" = bỏ) và các sản phẩm list.
func prodOwners(first string, list []*omap.Map) []string {
	var out []string
	seen := map[string]bool{}
	add := func(k string) {
		if k != "" && !seen[strings.ToLower(k)] {
			seen[strings.ToLower(k)] = true
			out = append(out, k)
		}
	}
	add(first)
	for _, m := range list {
		add(prodKey(m))
	}
	return out
}

// lineOwners: khoá chủ (prodKey) của sản phẩm nguồn của dòng p: recordId / extra.spId trỏ một sản phẩm còn tồn tại -> chủ sản phẩm đó (sản phẩm
// khác mã của dòng -> hợp thêm mọi chủ của mã, như creators của takeoff); không có thì mọi chủ của mã (cùng mã nhiều chủ -> hợp,
// đóng: không chọn biến thể theo tên / thông số vì người xem thêm / sửa được danh mục để làm dòng hết ẩn). found = thấy sản phẩm
// nguồn (theo id hoặc mã).
func (v *chuView) lineOwners(p *omap.Map) (os []string, found bool) {
	if p == nil {
		return nil, false
	}
	id := jsval.S(p.Val("recordId"))
	if id == "" {
		id = jsval.S(jsval.AsMap(p.Val("extra")).Val("spId"))
	}
	code := chuNorm(jsval.Or(p.Val("maSP"), p.Val("ma")))
	cands := v.byCode[code]
	if who, ok := v.byID[id]; ok && id != "" {
		if v.idCode[id] == code {
			return []string{who}, true
		}
		return prodOwners(who, cands), true
	}
	return prodOwners("", cands), len(cands) > 0
}

// ctLost: id công tác nguồn id (khác rỗng) không còn trong thư viện (đã nạp đủ) - chủ không rõ (mơ hồ) -> người có luật bị ẩn cả
// nhóm giá công tác (đóng; luật theo chủ không liệt kê được chủ nên không biết người xem có bị bỏ ptDgnt / ptDg với chủ cũ không).
func (v *chuView) ctLost(id string) bool {
	if v.r == nil || v.nccOnly || id == "" || v.noWorks {
		return false
	}
	_, ok := v.ctByID[id]
	return !ok
}

// spLost: recordId / extra.spId của dòng p khác rỗng mà không còn trong danh mục (đã nạp đủ): sản phẩm nguồn đã xoá (hoặc bản kho
// chung đã bị bản riêng đè) - chủ không rõ (mơ hồ) -> người có luật bị ẩn cả nhóm giá, như ctLost / spLost của takeoff.
func (v *chuView) spLost(p *omap.Map) bool {
	if v.r == nil || v.noProds {
		return false
	}
	id := jsval.S(p.Val("recordId"))
	if id == "" {
		id = jsval.S(jsval.AsMap(p.Val("extra")).Val("spId"))
	}
	if id == "" {
		return false
	}
	_, ok := v.byID[id]
	return !ok
}

// giaAn: giá sản phẩm của một trong các chủ (khoá prodKey) bị ẩn với người xem.
func (v *chuView) giaAn(os []string) bool {
	if v.r == nil {
		return false
	}
	for _, o := range os {
		h, ok := v.giaMemo[o]
		if !ok {
			if v.r.Has(o) {
				for _, it := range chuGiaItems {
					if v.r.Denied(chuTab, o, it, "view") {
						h = true
						break
					}
				}
			}
			v.giaMemo[o] = h
		}
		if h {
			return true
		}
	}
	return false
}

// lineHid: giá dòng bóc tách / bản chụp l bị ẩn theo chủ (như hideOf của takeoff, nhưng ẩn cả nhóm giá): công tác nguồn
// extra.ctId / ctId -> chủ công tác (bỏ xem ptDgnt / ptDg); sản phẩm nguồn (recordId / extra.spId / mã trong danh mục) -> chủ sản
// phẩm; có cả hai -> hợp. Không thấy sản phẩm: có mã -> công tác cùng mã, không mã -> công tác cùng tên (dòng đầu) + đơn vị.
// Thiếu bộ đọc cần dùng mà có luật -> đóng. Cần nạp cả danh mục lẫn thư viện công tác (load(..., true, true)).
func (v *chuView) lineHid(l *omap.Map) bool {
	if v.r == nil || l == nil {
		return false
	}
	ex := jsval.AsMap(l.Val("extra"))
	ctFound := false
	if id := jsval.S(jsval.Or(ex.Val("ctId"), l.Val("ctId"))); id != "" {
		if v.noWorks && !v.nccOnly {
			return true
		}
		if ct := v.ctByID[id]; ct != nil {
			if nt, dg := v.ownHid([]*omap.Map{ct}); nt || dg {
				return true
			}
			ctFound = true
		} else if v.ctLost(id) {
			return true
		}
	}
	code := chuNorm(jsval.Or(l.Val("maSP"), l.Val("ma")))
	if code != "" || jsval.S(l.Val("recordId")) != "" || jsval.S(ex.Val("spId")) != "" {
		if v.noProds || v.spLost(l) {
			return true
		}
		if os, found := v.lineOwners(l); found {
			return v.giaAn(os)
		}
	}
	if ctFound {
		return false
	}
	var cands []*omap.Map
	if code != "" {
		cands = v.ctByMa[code]
	} else {
		cands = v.ctByDong[ctTen(l.Val("ten"))+"\x00"+chuNorm(l.Val("dvt"))]
	}
	nt, dg := v.ownHid(cands)
	return nt || dg
}

// snapLines: dòng bản chụp đã cắt theo chủ (bản sao; dòng không bị ẩn giữ nguyên). Không phải mảng -> chính x.
func (v *chuView) snapLines(x any) any {
	arr, ok := x.([]any)
	if !ok {
		return x
	}
	out := make([]any, len(arr))
	for i, y := range arr {
		out[i] = y
		if m, ok := y.(*omap.Map); ok && m != nil && v.lineHid(m) {
			m = m.Clone()
			zero(m, chuLineKeys...)
			if ex := jsval.AsMap(m.Val("extra")); ex.Has("dxGiam") {
				ex = ex.Clone()
				ex.Delete("dxGiam")
				m.Set("extra", ex)
			}
			out[i] = m
		}
	}
	return out
}

// ptCands: công tác nguồn của dòng Phần thô it: theo id công tác (ctId, chính xác), không có thì maSP, rồi tên + đơn vị.
func (v *chuView) ptCands(it *omap.Map) []*omap.Map {
	if id := jsval.S(it.Val("ctId")); id != "" {
		if c, ok := v.ctByID[id]; ok {
			return []*omap.Map{c}
		}
	}
	if ma := chuNorm(it.Val("maSP")); ma != "" {
		if c := v.ctByMa[ma]; len(c) > 0 {
			return c
		}
	}
	return v.ctByTen[chuNorm(it.Val("n"))+"\x00"+chuNorm(it.Val("dvt"))]
}

// ptHid: nhóm giá nhà thầu (nt) / đơn giá (dg) của dòng Phần thô bị ẩn theo chủ công tác nguồn (mơ hồ: hợp của mọi chủ);
// withAn: cộng thêm "_an" dòng mang theo (client gửi lại bản đã cắt).
func (v *chuView) ptHid(it *omap.Map, withAn bool) (nt, dg bool) {
	if v.ctLost(jsval.S(it.Val("ctId"))) {
		return true, true
	}
	nt, dg = v.ownHid(v.ptCands(it))
	if withAn {
		for _, k := range jsval.AsArray(it.Val("_an")) {
			switch k {
			case "dgnt", "giaNCC", "ckNT":
				nt = true
			case "dg", "ckKH":
				dg = true
			}
		}
	}
	return nt, dg
}

// ownHid: nhóm giá nhà thầu / đơn giá của các công tác list bị ẩn theo chủ (hợp của mọi chủ); thiếu bộ đọc thư viện mà có luật
// -> cả hai (đóng).
func (v *chuView) ownHid(list []*omap.Map) (nt, dg bool) {
	if v.r == nil || v.nccOnly {
		return false, false
	}
	if v.noWorks {
		return true, true
	}
	for _, o := range owners(list) {
		h, ok := v.ptMemo[o]
		if !ok {
			if v.r.Has(o) {
				h = [2]bool{v.r.Denied(chuTab, o, "ptDgnt", "view"), v.r.Denied(chuTab, o, "ptDg", "view")}
			}
			v.ptMemo[o] = h
		}
		nt, dg = nt || h[0], dg || h[1]
	}
	return nt, dg
}

// areaSec: hạng mục kiểu diện tích (đơn giá chung up).
func areaSec(sec *omap.Map) bool {
	m := jsval.S(sec.Val("mode"))
	return m == "area" || m == "area0"
}

// secCands: công tác nguồn của up của hạng mục sec: sec.ctId (giao diện ghi công tác nguồn của up) có trong thư viện -> đúng công
// tác đó; không thì nhóm thư viện cùng loại + hạng mục (ctSyncTemplate_ lấy up = dg đầu tiên khác 0 của nhóm) và nguồn của từng
// dòng trong hạng mục.
func (v *chuView) secCands(sec *omap.Map) []*omap.Map {
	if id := jsval.S(sec.Val("ctId")); id != "" {
		if c, ok := v.ctByID[id]; ok {
			return []*omap.Map{c}
		}
	}
	out := append([]*omap.Map(nil), v.ctByGrp[ctGrp(sec.Val("loai"), sec.Val("t"))]...)
	for _, y := range jsval.AsArray(sec.Val("items")) {
		if it := jsval.AsMap(y); it != nil {
			out = append(out, v.ptCands(it)...)
		}
	}
	return out
}

// secHid: up của hạng mục diện tích sec bị ẩn (bỏ xem ptDg của chủ công tác nguồn); withAn: cộng "_an" hạng mục mang theo.
func (v *chuView) secHid(sec *omap.Map, withAn bool) bool {
	if !areaSec(sec) {
		return false
	}
	if _, dg := v.ownHid(v.secCands(sec)); dg || v.ctLost(jsval.S(sec.Val("ctId"))) {
		return true
	}
	for _, y := range jsval.AsArray(sec.Val("items")) { // nguồn dòng (secCands) có công tác đã xoá: mơ hồ -> đóng
		if v.ctLost(jsval.S(jsval.AsMap(y).Val("ctId"))) {
			return true
		}
	}
	return withAn && claimedGroup(sec.Val("_an"), "up")
}

// secSource: đơn giá nguồn của up (hạng mục mới): dg khác 0 đầu tiên của nhóm, không có thì của nguồn dòng. Không có -> false.
func (v *chuView) secSource(sec *omap.Map) (float64, bool) {
	for _, c := range v.secCands(sec) {
		if d := qscore.N(c.Val("dg")); d != 0 {
			return d, true
		}
	}
	return 0, false
}

// ptKeys: khoá của các nhóm bị ẩn (không lặp, theo thứ tự chuPtNT rồi chuPtDG).
func ptKeys(nt, dg bool) []string {
	var out []string
	if nt {
		out = append(out, chuPtNT...)
	}
	if dg {
		for _, k := range chuPtDG {
			if !nt || (k != "mkPct" && k != "lnPct") {
				out = append(out, k)
			}
		}
	}
	return out
}

// pt: bảng Phần thô (mảng hạng mục) đã cắt theo chủ: số của nhóm bị ẩn = 0 (_ttCost bỏ như stripPT), "_an" ở cuối dòng;
// hạng mục diện tích bị ẩn up: up = 0, "_an" = ["up"] ở cuối hạng mục.
func (v *chuView) pt(x any) any {
	return mapEach(x, func(sec *omap.Map) {
		upHid := v.secHid(sec, false)
		defer func() {
			if upHid {
				zero(sec, "up")
				sec.Delete("_an")
				sec.Set("_an", []any{"up"})
			}
		}()
		if !sec.Has("items") {
			return
		}
		sec.Set("items", mapEach(sec.Val("items"), func(it *omap.Map) {
			nt, dg := v.ptHid(it, false)
			if !nt && !dg {
				return
			}
			for _, k := range ptKeys(nt, dg) {
				if k == "_ttCost" {
					it.Delete(k)
				} else {
					zero(it, k)
				}
			}
			an := []any{}
			for _, k := range chuPtAn {
				if (nt && contains(chuPtNT, k)) || (dg && contains(chuPtDG, k)) {
					an = append(an, k)
				}
			}
			it.Delete("_an")
			it.Set("_an", an)
		}))
	})
}

func contains(list []string, k string) bool {
	for _, x := range list {
		if x == k {
			return true
		}
	}
	return false
}

// hist: lịch sử báo giá đã cắt theo chủ: snap.lines, snap.cover (mục lá trừ phần bị ẩn), snap.pt và key dựng lại. Phiên bản có
// dòng bản chụp / Phần thô bị ẩn (theo snap, hoặc theo key khi snap đã bỏ): tong, sub (tính trên đủ dữ liệu) = 0, khoá cuối "_an".
func (v *chuView) hist(x any) any {
	return mapEach(x, func(e *omap.Map) {
		an := false
		if sn := jsval.AsMap(e.Val("snap")); sn != nil {
			sn = sn.Clone()
			if ls, ok := sn.Get("lines"); ok {
				an = an || v.linesHid(ls)
				cut := v.snapLines(ls)
				sn.Set("lines", cut)
				if cv, ok := sn.Get("cover"); ok {
					sn.Set("cover", coverShift(cv, jsval.AsArray(ls), jsval.AsArray(cut)))
				}
			}
			if p, ok := sn.Get("pt"); ok {
				cut := v.pt(p)
				an = an || ptCutHid(cut)
				sn.Set("pt", cut)
				if cv, ok := sn.Get("cover"); ok {
					sn.Set("cover", ptCoverShift(cv, p, cut))
				}
			}
			e.Set("snap", sn)
		}
		if k, ok := e.Get("key"); ok {
			ks := jsval.AsString(k)
			an = an || v.keyHid(ks)
			e.Set("key", v.key(ks))
		}
		if an {
			var keys []any
			for _, k := range histTongKeys {
				if x, ok := e.Get(k); ok && !jsval.IsNullish(x) {
					e.Set(k, 0.0)
					keys = append(keys, k)
				}
			}
			if len(keys) > 0 {
				e.Delete(anKey)
				e.Set(anKey, keys)
			}
		}
	})
}

// histTongKeys: số tổng của phiên bản (bgChot_: tong = q.total, sub = q.sub), tính trên đủ dữ liệu lúc chụp.
var histTongKeys = []string{"tong", "sub"}

// linesHid: có dòng bản chụp bị ẩn giá theo chủ.
func (v *chuView) linesHid(x any) bool {
	for _, y := range jsval.AsArray(x) {
		if m := jsval.AsMap(y); m != nil && v.lineHid(m) {
			return true
		}
	}
	return false
}

// ptCutHid: bảng Phần thô đã cắt (v.pt) có ô đơn giá bị ẩn (dòng "_an" có dg, hạng mục "_an" có up) - phần cộng vào tổng bán.
func ptCutHid(x any) bool {
	for _, s := range jsval.AsArray(x) {
		sec := jsval.AsMap(s)
		if sec == nil {
			continue
		}
		if claimedGroup(sec.Val(anKey), "up") {
			return true
		}
		for _, y := range jsval.AsArray(sec.Val("items")) {
			if claimedGroup(jsval.Get(y, anKey), "dg") {
				return true
			}
		}
	}
	return false
}

// keyHid: khoá bản chụp (xem stripKey) có dòng / Phần thô bị ẩn theo chủ. Đọc không ra -> false.
func (v *chuView) keyHid(key string) bool {
	val, err := omap.DecodeString(key)
	arr, ok := val.([]any)
	if err != nil || !ok || len(arr) < 6 {
		return false
	}
	return v.linesHid(arr[0]) || ptCutHid(v.pt(arr[5]))
}

// key: khoá bản chụp (xem stripKey) đã cắt theo chủ; Phần thô xếp lại khoá (bgXep_) vì "_an" thêm ở cuối. Đọc không ra -> "".
func (v *chuView) key(key string) string {
	val, err := omap.DecodeString(key)
	arr, ok := val.([]any)
	if err != nil || !ok || len(arr) < 6 {
		return ""
	}
	out := append([]any(nil), arr...)
	out[0] = v.snapLines(arr[0])
	out[1] = coverShift(arr[1], jsval.AsArray(arr[0]), jsval.AsArray(out[0]))
	pt := v.pt(arr[5])
	out[1] = ptCoverShift(out[1], arr[5], pt)
	out[5] = sorted(pt)
	k, err := omap.MarshalString(out)
	if err != nil {
		return ""
	}
	return k
}

// ───────────── ghi ─────────────

// fillSnap: dòng bản chụp mới l có giá bị ẩn theo chủ (theo dòng đang lưu src hoặc chính l; client khai chuAnG mà dòng gửi giá 0)
// lấy lại khoá giá + dxGiam theo src (src nil = dòng đã mất, giữ như gửi lên). src bị ẩn: định danh nguồn (maSP, recordId,
// extra.spId / ctId) cũng theo src - client đổi nguồn không mở được giá thật; sau đó l vẫn không bị ẩn (đổi tên, thông số để
// khớp nguồn khác) -> nhóm giá = 0.
func (v *chuView) fillSnap(l, src *omap.Map) {
	if src == nil {
		return
	}
	srcHid := v.lineHid(src)
	if !srcHid && !v.lineHid(l) && !(v.claim && qscore.N(l.Val("donGiaVon")) == 0 && qscore.N(l.Val("donGiaBan")) == 0) {
		return
	}
	for _, k := range chuSnapKeys {
		if x := src.Val(k); !jsval.IsNullish(x) && x != "" {
			l.Set(k, x)
		}
	}
	if dx, ok := jsval.AsMap(src.Val("extra")).Get("dxGiam"); ok {
		l.Set("extra", jsval.AsMap(l.Val("extra")).Clone().Set("dxGiam", dx))
	}
	if !srcHid {
		return
	}
	idOf := func(dst, from *omap.Map, keys ...string) {
		for _, k := range keys {
			if x := from.Val(k); !jsval.IsNullish(x) && x != "" {
				dst.Set(k, x)
			} else {
				dst.Delete(k)
			}
		}
	}
	idOf(l, src, "maSP", "recordId")
	ex := jsval.AsMap(l.Val("extra")).Clone()
	idOf(ex, jsval.AsMap(src.Val("extra")), "spId", "ctId")
	if ex.Len() > 0 || l.Has("extra") {
		l.Set("extra", ex)
	}
	if !v.lineHid(l) {
		zero(l, chuLineKeys...)
		ex.Delete("dxGiam")
	}
}

// ptMerge: bảng Phần thô gửi lên (in, không bị sửa) với ô bị ẩn theo chủ lấy theo bản đang lưu (cur), ghép dòng như mergePT;
// dòng mới: ô giá bị ẩn gửi trống / 0 điền theo công tác nguồn. up của hạng mục diện tích bị ẩn: hạng mục đã có (cùng tên + loại)
// theo bản đang lưu, hạng mục mới theo công tác nguồn. Mọi dòng, hạng mục bỏ "_an". Trả kèm các dòng đã đụng tới.
// Số lấy theo bản đang lưu bị ẩn mà bản gửi lên đổi nguồn sang nguồn không bị ẩn: xem ptKeep / secKeep.
func (v *chuView) ptMerge(cur, in []any) (any, []*ptRow) {
	curSec := map[string]*omap.Map{}
	for _, x := range cur {
		if m := jsval.AsMap(x); m != nil {
			if k := ptSecKey(m); curSec[k] == nil {
				curSec[k] = m
			}
		}
	}
	type secPair struct{ sec, o *omap.Map }
	var kept []secPair // hạng mục lấy up theo hạng mục đang lưu bị ẩn: kiểm lại sau khi ghép dòng (secKeep)
	res := mapEach(in, func(sec *omap.Map) {
		o := curSec[ptSecKey(sec)]
		hid := areaSec(sec) && (v.secHid(sec, true) || (o != nil && v.secHid(o, false)))
		sec.Delete("_an")
		if hid && o != nil {
			if x, ok := o.Get("up"); ok {
				sec.Set("up", x)
			} else {
				sec.Delete("up")
			}
			if v.secHid(o, false) {
				kept = append(kept, secPair{sec, o})
			}
		} else if hid {
			if d, ok := v.secSource(sec); ok {
				sec.Set("up", d)
			}
		}
		if sec.Has("items") {
			sec.Set("items", mapEach(sec.Val("items"), func(*omap.Map) {}))
		}
	})
	old, rows := ptRows(cur), ptRows(res.([]any))
	src := matchPT(old, rows, true)
	var touched []*ptRow
	for i, r := range rows {
		nt, dg := v.ptHid(r.it, true)
		if src[i] != nil {
			a, b := v.ptHid(src[i].it, false)
			nt, dg = nt || a, dg || b
		}
		r.it.Delete("_an")
		if !nt && !dg {
			continue
		}
		touched = append(touched, r)
		if src[i] == nil {
			v.ptFill(r, nt, dg)
			continue
		}
		o := src[i].it
		for _, k := range ptKeys(nt, dg) {
			if x, ok := o.Get(k); ok {
				r.it.Set(k, x)
			} else {
				r.it.Delete(k)
			}
		}
		if nt != dg {
			// giá còn thấy được đã đổi: % LN mục tiêu / % lợi nhuận tính lại từ giá thật (như mergePT)
			d, n := qscore.N(r.it.Val("dg")), qscore.N(r.it.Val("dgnt"))
			if (nt && d != qscore.N(o.Val("dg"))) || (dg && n != qscore.N(o.Val("dgnt"))) {
				if n != 0 && r.it.Has("mkPct") {
					r.it.Set("mkPct", jsval.Round((d-n)/n*100*100)/100)
				}
				if r.it.Has("lnPct") {
					p := 0.0
					if d != 0 {
						p = jsval.Round((d-n)/d*100*100) / 100
					}
					r.it.Set("lnPct", p)
				}
			}
		}
		v.ptKeep(r.it, o)
	}
	for _, p := range kept {
		v.secKeep(p.sec, p.o)
	}
	return res, touched
}

// ptKeep: dòng it vừa lấy số theo dòng đang lưu o: nhóm bị ẩn của o mà it không còn bị ẩn (client đổi ctId / maSP / tên) -> lấy
// lại định danh nguồn (ctId, maSP) theo o; vẫn không bị ẩn -> số của nhóm đó = 0 (khoá còn bị ẩn theo nhóm khác giữ nguyên).
func (v *chuView) ptKeep(it, o *omap.Map) {
	ont, odg := v.ptHid(o, false)
	weak := func() (bool, bool) {
		nt, dg := v.ptHid(it, false)
		return ont && !nt, odg && !dg
	}
	if a, b := weak(); !a && !b {
		return
	}
	for _, k := range []string{"ctId", "maSP"} {
		if x, ok := o.Get(k); ok {
			it.Set(k, x)
		} else {
			it.Delete(k)
		}
	}
	a, b := weak()
	if !a && !b {
		return
	}
	still := map[string]bool{}
	for _, k := range ptKeys(ont && !a, odg && !b) {
		still[k] = true
	}
	for _, k := range ptKeys(a, b) {
		if still[k] {
			continue
		}
		if strings.HasPrefix(k, "_") {
			it.Delete(k)
		} else {
			zero(it, k)
		}
	}
}

// secKeep: hạng mục diện tích sec vừa lấy up theo hạng mục đang lưu o (bị ẩn up) mà sec không còn bị ẩn (client đổi sec.ctId /
// dòng) -> lấy lại sec.ctId theo o; vẫn không bị ẩn -> up = 0.
func (v *chuView) secKeep(sec, o *omap.Map) {
	if v.secHid(sec, false) {
		return
	}
	if x, ok := o.Get("ctId"); ok {
		sec.Set("ctId", x)
	} else {
		sec.Delete("ctId")
	}
	if !v.secHid(sec, false) {
		zero(sec, "up")
	}
}

// ───────────── kế hoạch thanh toán (mhPay = {nhà cung cấp: [{pct, tien, ngay, gc, tay?}]}) ─────────────

// mhHidden: nhà cung cấp bị ẩn kế hoạch thanh toán theo chủ (tổng tiền theo nhà cung cấp suy ra giá dòng). Dự án ma có bất kỳ
// dòng bóc tách bị ẩn giá, hoặc thiếu bộ đọc dòng mà có luật -> all = mọi nhà cung cấp (đóng: người xem tự đổi ncc / tên của
// dòng được, nên không dựa vào ncc hiện tại của dòng). Cần load(..., true, true).
func (v *chuView) mhHidden(ctx context.Context, s *Service, ma any) (hid map[string]bool, all bool, err error) {
	if v.r == nil {
		return nil, false, nil
	}
	if s.lines == nil {
		return nil, true, nil
	}
	ls, err := s.lines.GetLines(ctx, ma)
	if err != nil {
		return nil, false, err
	}
	all = len(ls) >= qscore.LIM // chạm giới hạn đọc: dòng bị ẩn có thể rơi khỏi danh sách -> như thiếu bộ đọc (đóng)
	for _, x := range ls {
		if l := jsval.AsMap(x); l != nil && v.lineHid(l) {
			all = true
			break
		}
	}
	if !all {
		return nil, false, nil
	}
	hid = map[string]bool{} // mọi nhà cung cấp đang có trên dòng (mhNcc_ của giao diện): mhPayCut khoá cả nhà cung cấp chưa lưu kế hoạch
	for _, x := range ls {
		if l := jsval.AsMap(x); l != nil {
			hid[mhNcc(l)] = true
		}
	}
	return hid, true, nil
}

// mhNcc: khoá nhà cung cấp của dòng bóc tách như mhNcc_ của giao diện (ncc, không có thì thương hiệu, không có thì "Khác").
func mhNcc(l *omap.Map) string {
	k := jsval.Trim(jsval.S(jsval.Or(l.Val("ncc"), l.Val("thuongHieu"), "Khác")))
	if k == "" {
		return "Khác"
	}
	return k
}

// mhCopyAn: người sao chép a có luật theo người tạo và dự án nguồn ma có dòng bóc tách bị ẩn giá (mhHidden: mơ hồ / thiếu bộ đọc
// -> đóng), hoặc dòng / hạng mục Phần thô (ds = dữ liệu rời của nguồn) bị ẩn nhóm giá nào -> không chép mhPay: bản sao không mang
// (hoặc đổi được) dòng đó nên lúc đọc không còn bị ẩn, mà tien = pct x tổng đơn của nhà cung cấp gồm cả dòng bị ẩn. Không có
// luật: false, không đọc thêm. DeleteProjectFor dùng cùng phép kiểm (dự án có dữ liệu bị ẩn với người xoá).
func (s *Service) mhCopyAn(ctx context.Context, a *actor.Actor, ma any, ds []*omap.Map) (bool, error) {
	v, err := s.chuOf(ctx, a, nil)
	if err != nil || v == nil {
		return false, err
	}
	if err := v.load(ctx, s, true, true); err != nil {
		return false, err
	}
	if _, all, err := v.mhHidden(ctx, s, ma); err != nil || all {
		return all, err
	}
	for _, r := range ds {
		if !jsval.StrictEquals(r.Val("khoa"), "phanTho") {
			continue
		}
		for _, x := range jsval.AsArray(r.Val("gia_tri")) {
			sec := jsval.AsMap(x)
			if sec == nil {
				continue
			}
			if v.secHid(sec, true) {
				return true, nil
			}
			for _, y := range jsval.AsArray(sec.Val("items")) {
				if it := jsval.AsMap(y); it != nil {
					if nt, dg := v.ptHid(it, true); nt || dg {
						return true, nil
					}
				}
			}
		}
	}
	return false, nil
}

// mhPayCut: mhPay đã cắt: nhà cung cấp bị ẩn có pct / tien của mọi đợt = 0, khoá cuối "_an" = các nhà cung cấp đó, kể cả nhà cung
// cấp trong hid chưa lưu kế hoạch (mhPay nil / rỗng / không có khoá đó: giao diện khoá được kế hoạch và nút gửi thanh toán). Không
// có gì bị ẩn -> chính x; x không phải map và có nhà cung cấp bị ẩn -> map chỉ có "_an".
func mhPayCut(x any, hid map[string]bool, all bool) any {
	m := jsval.AsMap(x)
	if m == nil {
		m = omap.New()
	}
	out := omap.NewSized(m.Len() + 1)
	var an []any
	var them []string
	for k, on := range hid {
		if on && k != "_an" && !m.Has(k) {
			them = append(them, k)
		}
	}
	sort.Strings(them)
	m.Each(func(k string, d any) {
		if k == "_an" {
			return
		}
		if all || hid[k] {
			an = append(an, k)
			if _, ok := d.([]any); ok {
				d = mapEach(d, func(p *omap.Map) { zero(p, "pct", "tien") })
			} else {
				d = []any{}
			}
		}
		out.Set(k, d)
	})
	for _, k := range them {
		an = append(an, k)
	}
	if len(an) == 0 {
		return x
	}
	return out.Set("_an", an)
}

// mhPayMerge: mhPay gửi lên (in, không bị sửa) với nhà cung cấp bị ẩn (bây giờ, hoặc client khai trong "_an") lấy theo bản đang lưu
// cur, kể cả khi client bỏ; nhà cung cấp bị ẩn chưa lưu giữ như gửi lên. Không lưu "_an". in không phải map mà bản đang lưu có nhà
// cung cấp bị ẩn -> từ chối.
func mhPayMerge(cur, in any, hid map[string]bool, all bool) (any, error) {
	cm, im := jsval.AsMap(cur), jsval.AsMap(in)
	if im == nil {
		bad := false
		cm.Each(func(k string, _ any) { bad = bad || all || hid[k] })
		if bad {
			return nil, apperr.Forbidden(msgBlob)
		}
		return in, nil
	}
	claim := map[string]bool{}
	for _, k := range jsval.AsArray(im.Val("_an")) {
		claim[jsval.S(k)] = true
	}
	an := func(k string) bool { return all || hid[k] || claim[k] }
	out := omap.NewSized(im.Len())
	im.Each(func(k string, d any) {
		if k == "_an" {
			return
		}
		if an(k) && cm.Has(k) {
			d = cm.Val(k)
		}
		out.Set(k, d)
	})
	cm.Each(func(k string, d any) {
		if !out.Has(k) && an(k) {
			out.Set(k, d)
		}
	})
	return out, nil
}

// ptFill: dòng Phần thô mới có nhóm giá bị ẩn: bỏ số tự tính của nhóm (giao diện tính lại), dòng item điền ô giá trống / 0 theo
// công tác nguồn (như ptMakeItem_: dg, dgnt luôn có; giaNCC, ckNT, mkPct, ckKH khi công tác có lưu).
func (v *chuView) ptFill(r *ptRow, nt, dg bool) {
	keys := ptKeys(nt, dg)
	for _, k := range keys {
		if strings.HasPrefix(k, "_") || k == "lnPct" {
			r.it.Delete(k)
		}
	}
	if r.mode != "item" {
		return
	}
	c := v.ptSource(r.it)
	if c == nil {
		return
	}
	for _, k := range keys {
		if strings.HasPrefix(k, "_") || k == "lnPct" {
			continue
		}
		if x := r.it.Val(k); !jsval.IsNullish(x) && x != "" && qscore.N(x) != 0 {
			continue
		}
		if x, ok := c.Get(k); ok && !jsval.IsNullish(x) && x != "" {
			r.it.Set(k, qscore.N(x))
		}
	}
}

// ptSource: công tác nguồn để điền giá: ưu tiên cùng tên; không có -> nil.
func (v *chuView) ptSource(it *omap.Map) *omap.Map {
	cands := v.ptCands(it)
	if len(cands) == 0 {
		return nil
	}
	n := chuNorm(it.Val("n"))
	for _, c := range cands {
		if chuNorm(c.Val("ten")) == n {
			return c
		}
	}
	return cands[0]
}

// ptSecKey: khoá hạng mục của bảng Phần thô (tên + loại, như ptRows).
func ptSecKey(sec *omap.Map) string {
	return jsval.S(sec.Val("t")) + "\x00" + jsval.S(jsval.Or(sec.Val("loai"), "kt_chitiet"))
}

// ptGrand = ptComputeAll(phanTho).grand (frontend lib/phantho.js, ptSecTotals): tổng thành tiền bảng Phần thô.
func ptGrand(v any) float64 {
	g := 0.0
	for _, x := range jsval.AsArray(v) {
		sec := jsval.AsMap(x)
		if sec == nil {
			continue
		}
		mode := jsval.S(sec.Val("mode"))
		sum, tt := 0.0, 0.0
		for _, y := range jsval.AsArray(sec.Val("items")) {
			it := jsval.AsMap(y)
			if it == nil {
				continue
			}
			var kl float64
			if mode == "area" || mode == "area0" || ptAutoKL(it) {
				kl = ptKlTu(it)
			} else {
				kl = qscore.N(it.Val("kl"))
			}
			sum += kl
			if mode == "item" {
				ck := jsval.Round(qscore.N(it.Val("dg")) * (1 - qscore.N(it.Val("ckKH"))/100))
				tt += jsval.Round(kl * ck)
			}
		}
		switch mode {
		case "area":
			tt = jsval.Round(sum * qscore.N(sec.Val("up")))
		case "area0", "none":
			tt = 0
		}
		g += tt
	}
	return g
}

// ptDims = ptDims_: kích thước dài / rộng / cao lớn hơn 0.
func ptDims(it *omap.Map) []float64 {
	var out []float64
	for _, f := range []string{"cd", "cr", "cc"} {
		if n := qscore.N(it.Val(f)); n > 0 {
			out = append(out, n)
		}
	}
	return out
}

// ptAutoKL = ptAutoKL_.
func ptAutoKL(it *omap.Map) bool { return len(ptDims(it)) > 0 || qscore.N(it.Val("dt")) > 0 }

// ptKlTu = ptKlTu_: khối lượng tự tính = (L x B x H hoặc diện tích) x hệ số (trống = 1).
func ptKlTu(it *omap.Map) float64 {
	base := qscore.N(it.Val("dt"))
	if d := ptDims(it); len(d) > 0 {
		base = 1
		for _, x := range d {
			base *= x
		}
	}
	hs := 1.0
	if h := it.Val("hs"); !jsval.IsNullish(h) && h != "" {
		hs = qscore.N(h)
	}
	return jsval.RoundTo(base*hs, 2)
}

// ptCoverShift: bản sao tờ bìa cv với mục LÁ 3.1 / 3 (coverAutoOf_ cộng tổng Phần thô vào hai mục này) cộng phần chênh tổng Phần thô
// ptGrand(to) - ptGrand(from), không âm. Kể cả mục bật sửa tay opt.tay, như ptCoverCost của quotations: đọc trừ phần bị ẩn (số sửa
// tay có thể gồm phần đó); ghi cộng lại đúng phần đó (giao diện chụp số sửa tay đã trừ từ tờ bìa của quotations, coverLeafVal_), bản
// lưu giữ số thật. Không đổi / không phải mảng -> chính cv.
func ptCoverShift(cv, from, to any) any {
	arr, ok := cv.([]any)
	d := ptGrand(to) - ptGrand(from)
	if !ok || d == 0 {
		return cv
	}
	out := make([]any, len(arr))
	copy(out, arr)
	for i, x := range out {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			continue
		}
		st := jsval.AsString(m.Val("stt"))
		if st != "3.1" && st != "3" {
			continue
		}
		leaf := true
		for _, y := range out {
			if s := jsval.S(jsval.Get(y, "stt")); s != st && strings.HasPrefix(s, st+".") {
				leaf = false
				break
			}
		}
		if leaf {
			out[i] = m.Clone().Set("chiPhi", jsval.Round(math.Max(0, qscore.N(m.Val("chiPhi"))+d)))
		}
	}
	return out
}

// ptTotals = ptSecTotals của dòng item trong bản chụp (_kl đã chụp): tính lại số tự tính từ giá thật.
func ptTotals(it *omap.Map) {
	kl := qscore.N(it.Val("_kl"))
	ck := qscore.Round0(qscore.N(it.Val("dg")) * (1 - qscore.N(it.Val("ckKH"))/100))
	it.Set("_dgCK", ck).Set("_tt", qscore.Round0(kl*ck)).Set("_ttnt", qscore.Round0(kl*qscore.N(it.Val("dgnt"))))
	if c := qscore.N(it.Val("giaNCC")); c != 0 {
		it.Set("_ttCost", qscore.Round0(kl*c))
	} else {
		it.Delete("_ttCost")
	}
}
