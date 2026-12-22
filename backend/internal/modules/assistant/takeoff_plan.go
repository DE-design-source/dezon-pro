package assistant

// Lập bản nháp bóc tách theo ngân sách (cô lập trong module assistant, KHÔNG sửa module lõi QS Pro):
//   - simulateTakeoff: tính thử phương án từ danh mục SP đã duyệt (spLinePrice port giaDongTuSP_, lọc DezonShare LevelAt("boc"),
//     tính tổng bằng costTong + costCtxOf, cân bằng ngân sách rebalanceBudget tối đa 5 vòng, tách dự trù ngoài kho Phần thô 3.1),
//     lưu vào draftStore RAM (TTL 60 phút, cô lập uid|ct|maDA|draftId).
//   - proposeAddProductsBatch: tạo thẻ đề xuất thêm lô (boc.themLo, tối đa 50 dòng, TTL 60 phút). thucThi / ungVien TUYỆT ĐỐI
//     không chứa trường giá nào; giá và tổng sẽ được trình duyệt tính lại từ S.products / S.lines bằng giaDongTuSP_ + cpTong_.
// Lưu ý: draftStore lưu trên RAM — mất khi restart và không dùng chung giữa nhiều instance.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

const (
	draftTTL        = 60 * time.Minute
	draftMaxPerUser = 5
	draftMaxTotal   = 500
	maxRebalance    = 5
	maxCandidates   = 5
	rebalanceTolPct = 0.05
)

// ───────────── DezonShare (fail-closed với spChung) ─────────────

// shareOf: cấu hình chia sẻ kho chung Dezon của công ty phiên (đọc 1 lần mỗi lượt trong memo).
// Trả (nil, nil) nếu chưa nối Share hoặc công ty hiện tại là công ty chính.
func shareOf(ctx context.Context, t *turn) (*contracts.DezonShare, error) {
	if t.s.share == nil {
		return nil, nil
	}
	return memo(t, "dezonShare", func() (*contracts.DezonShare, error) {
		return t.s.share.ShareOf(ctx)
	})
}

// dezonBocLevel: mức quyền của SP ở nơi "boc" (Bóc tách).
// SP riêng của công ty (spChung != true) luôn trả "price" (KHÔNG bị lọc theo thương hiệu Dezon).
// Khi Deps.Share == nil (quên nối) → SP spChung trả "hidden" (fail-closed).
// Khi Deps.Share != nil và ShareOf(ctx) trả (nil, nil) (công ty chính) → "price".
func dezonBocLevel(ctx context.Context, t *turn, p *omap.Map) (string, error) {
	if p == nil || p.Val("spChung") != true {
		return "price", nil
	}
	if t.s.share == nil {
		return "hidden", nil
	}
	sh, err := shareOf(ctx, t)
	if err != nil {
		return "hidden", err
	}
	if sh == nil {
		return "price", nil
	}
	return sh.LevelAt("boc", jsval.S(p.Val("thuongHieu"))), nil
}

// ───────────── spLinePrice (port nguyên văn giaDongTuSP_) ─────────────

type linePrice struct {
	donGiaVon float64 // giá niêm yết trong takeoff
	chietKhau float64 // % CK đại lý
	donGiaBan float64 // mặc định = giá niêm yết (LN 0%)
}

// spLinePrice: port nguyên văn giaDongTuSP_ (frontend/src/pages/QS/lib/calc.js:13).
// Fail-closed khi t.hid.gia, mục gia_ban_le bị bỏ xem, _an của giá, hoặc SP spChung có LevelAt("boc") != "price".
func spLinePrice(ctx context.Context, t *turn, p *omap.Map, rows []any) (linePrice, bool) {
	if p == nil {
		return linePrice{}, false
	}
	if t.hid.gia || itemOff(ctx, t, "sanpham", "gia_ban_le") {
		return linePrice{}, false
	}
	if lv, err := dezonBocLevel(ctx, t, p); err != nil || lv != "price" {
		return linePrice{}, false
	}
	q := p
	le, _ := num(p.Val("giaBanLe"))
	if !(le > 0) && jsval.Truthy(p.Val("recordId")) {
		rid := jsval.ToString(p.Val("recordId"))
		for _, r := range rows {
			x := jsval.AsMap(r)
			if x != nil && jsval.ToString(x.Val("recordId")) == rid {
				q = x
				break
			}
		}
	}
	anQ := anSet(q)
	if anQ["giaBanLe"] {
		return linePrice{}, false
	}
	if le, ok := num(q.Val("giaBanLe")); ok && le > 0 {
		ck := 0.0
		if !t.hid.von && !anQ["ckDaiLy"] {
			if c, okC := num(q.Val("ckDaiLy")); okC && c > 0 {
				ck = c
			}
		}
		return linePrice{donGiaVon: le, chietKhau: ck, donGiaBan: le}, true
	}
	anP := anSet(p)
	if anP["donGiaVon"] || anP["donGiaBan"] {
		return linePrice{}, false
	}
	v, _ := num(p.Val("donGiaVon"))
	b, _ := num(p.Val("donGiaBan"))
	if b <= 0 {
		b = v
	}
	if b <= 0 {
		return linePrice{}, false
	}
	return linePrice{donGiaVon: v, chietKhau: 0, donGiaBan: b}, true
}

// ───────────── Chuẩn hoá SL theo ĐVT ─────────────

var (
	discreteDvts = map[string]bool{
		"CAI": true, "BO": true, "CHIEC": true, "CAY": true, "BINH": true,
		"THUNG": true, "LON": true, "HOP": true, "CUON": true, "TAM": true,
		"THANH": true, "DIEM": true, "VI TRI": true, "PHONG": true,
	}
	continuousDvts = map[string]bool{
		"M2": true, "M": true, "MD": true, "M3": true, "KG": true, "LIT": true, "L": true,
	}
)

func normQtyByDvt(sl float64, dvt string) float64 {
	if math.IsNaN(sl) || math.IsInf(sl, 0) {
		return 1
	}
	nd := strings.ReplaceAll(strings.ReplaceAll(qscore.Normalize(dvt), "²", "2"), "³", "3")
	nd = strings.TrimSpace(nd)
	if discreteDvts[nd] {
		r := math.Round(sl)
		if r < 1 {
			return 1
		}
		return r
	}
	if continuousDvts[nd] {
		r := math.Round(sl*100) / 100
		if r < 0.01 {
			return 0.01
		}
		return r
	}
	r := math.Round(sl*100) / 100
	if r < 1 {
		return 1
	}
	return r
}

// ───────────── Cấu trúc bản nháp & draftStore (RAM) ─────────────

type planCand struct {
	recordId   string
	ma         string
	ten        string
	thuongHieu string
	dvt        string
	nhom       string
	price      linePrice
	flags      []string
	score      int
}

type planLine struct {
	tid        string
	nhom       string
	tang       string
	dvt        string
	q          string
	thuongHieu string
	nganh      string
	soLuong    float64
	riskLevel  string // "low" | "medium" | "high"
	chosen     planCand
	cands      []planCand // danh sách ứng viên đã lọc (bao gồm chosen)
	viewOnly   []string   // tên SP spChung chỉ có quyền "view" (không giá, không vào Solver)
}

type externalBudgetItem struct {
	nhom   string
	ten    string
	soTien float64
	ghiChu string
}

type takeoffDraft struct {
	id         string
	userKey    string
	fullKey    string
	maDA       string
	nganSach   float64
	baoGomVAT  bool
	phanKhuc   string
	giaDinh    []string
	ngoaiKho   []externalBudgetItem
	lines      []planLine
	canhBao    []string
	infeasible bool
	updatedAt  time.Time
}

// draftStore: kho bản nháp bóc tách trên RAM.
// LƯU Ý: dữ liệu mất khi restart tiến trình và KHÔNG dùng chung giữa nhiều instance.
type draftStore struct {
	mu    sync.Mutex
	items map[string]*takeoffDraft
}

func newDraftStore() *draftStore {
	return &draftStore{items: map[string]*takeoffDraft{}}
}

func draftUserKey(ctx context.Context, a *actorKey) string {
	return a.uid + "|" + jsval.ToString(tenant.TenantID(ctx)) + "|" + a.maDA
}

type actorKey struct{ uid, maDA string }

func newDraftID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "dr_" + hex.EncodeToString(b)
}

func (ds *draftStore) cleanupLocked(now time.Time) {
	for k, d := range ds.items {
		if now.Sub(d.updatedAt) > draftTTL {
			delete(ds.items, k)
		}
	}
}

func (ds *draftStore) save(now time.Time, d *takeoffDraft) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.cleanupLocked(now)
	if d.id == "" {
		d.id = newDraftID()
	}
	d.updatedAt = now
	d.fullKey = d.userKey + "|" + d.id
	ds.items[d.fullKey] = d

	// Trần 5 bản/người (theo uid|ct|maDA)
	var userKeys []string
	for k, v := range ds.items {
		if v.userKey == d.userKey {
			userKeys = append(userKeys, k)
		}
	}
	if len(userKeys) > draftMaxPerUser {
		sort.Slice(userKeys, func(i, j int) bool {
			return ds.items[userKeys[i]].updatedAt.Before(ds.items[userKeys[j]].updatedAt)
		})
		for len(userKeys) > draftMaxPerUser {
			delete(ds.items, userKeys[0])
			userKeys = userKeys[1:]
		}
	}

	// Trần 500 bản toàn tiến trình
	if len(ds.items) > draftMaxTotal {
		all := make([]string, 0, len(ds.items))
		for k := range ds.items {
			all = append(all, k)
		}
		sort.Slice(all, func(i, j int) bool {
			return ds.items[all[i]].updatedAt.Before(ds.items[all[j]].updatedAt)
		})
		for len(all) > draftMaxTotal {
			delete(ds.items, all[0])
			all = all[1:]
		}
	}
}

func (ds *draftStore) get(now time.Time, userKey, draftID string) *takeoffDraft {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.cleanupLocked(now)
	k := userKey + "|" + strings.TrimSpace(draftID)
	d := ds.items[k]
	if d == nil {
		return nil
	}
	// trả bản sao nông để caller chỉnh không đua dữ liệu
	cp := *d
	cp.giaDinh = append([]string(nil), d.giaDinh...)
	cp.ngoaiKho = append([]externalBudgetItem(nil), d.ngoaiKho...)
	cp.canhBao = append([]string(nil), d.canhBao...)
	cp.lines = make([]planLine, len(d.lines))
	for i, ln := range d.lines {
		ln.cands = append([]planCand(nil), ln.cands...)
		ln.viewOnly = append([]string(nil), ln.viewOnly...)
		cp.lines[i] = ln
	}
	return &cp
}

func (s *Service) draftStore() *draftStore {
	if s.drafts == nil {
		s.drafts = newDraftStore()
	}
	return s.drafts
}

// ───────────── Bộ lọc & xếp hạng ứng viên ─────────────

func productFlags(p *omap.Map) []string {
	var flags []string
	if cn, ok := num(p.Val("comboN")); ok && cn > 0 {
		flags = append(flags, "combo")
	}
	if strings.TrimSpace(jsval.S(p.Val("lapNguonRoi"))) != "" {
		flags = append(flags, "lapNguonRoi")
	}
	if strings.ToLower(strings.TrimSpace(jsval.S(p.Val("nganh")))) == "son2" {
		flags = append(flags, "son2")
	}
	return flags
}

type planItemReq struct {
	nhom       string
	nganh      string
	q          string
	thuongHieu string
	soLuong    float64
	dvt        string
	tang       string
}

func pickPlanCandidates(ctx context.Context, t *turn, rows []any, dn spDeny, cr contracts.CatRules, tab string, req planItemReq, phanKhuc string) (cands []planCand, viewOnly []string, risk string, err error) {
	reqNode := ""
	if req.nhom != "" {
		if code, _ := treeCode(req.nhom); code != "" {
			reqNode = code
		} else if c := costHmCode(req.nhom); c != "" {
			reqNode = c
		}
	}
	reqNganh := strings.ToLower(strings.TrimSpace(req.nganh))
	if reqNganh == "son" {
		reqNganh = "son2"
	}
	reqTH := qscore.Normalize(req.thuongHieu)
	ws := words(req.q)

	var strict, loose []planCand
	viewSeen := map[string]bool{}

	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		// Chỉ SP đã duyệt theo đúng bản ghi (recordId)
		if p.Val("daDuyet") != true {
			continue
		}
		// Phân quyền DezonShare tại nơi "boc" (chỉ áp cho spChung == true; nil Share -> hidden)
		lv, err := dezonBocLevel(ctx, t, p)
		if err != nil {
			return nil, nil, "", err
		}
		if lv == "hidden" {
			continue
		}
		// Xác định mã đề mục
		node := reqNode
		if pNode := nodeOfMuc(jsval.S(p.Val("muc"))); pNode != "" {
			node = pNode
		}
		if cr != nil && bocCatTabs[tab] && node != "" && cr.Hidden(tab, node) {
			continue
		}
		// Kiểm khớp node / nganh
		nodeOk := reqNode == "" || inNode(nodeOfMuc(jsval.S(p.Val("muc"))), reqNode)
		pNganh := strings.ToLower(strings.TrimSpace(jsval.S(p.Val("nganh"))))
		if pNganh == "son" {
			pNganh = "son2"
		}
		nganhOk := reqNganh == "" || pNganh == reqNganh
		if !nodeOk && !nganhOk {
			continue
		}
		if reqNode != "" && !nodeOk {
			continue
		}
		if reqNganh != "" && !nganhOk {
			continue
		}

		an := anSet(p)
		// Kiểm thương hiệu (tôn trọng quyền ẩn)
		thMatch := reqTH == ""
		if reqTH != "" && !dn["thuongHieu"] && !an["thuongHieu"] {
			pth := qscore.Normalize(jsval.S(p.Val("thuongHieu")))
			thMatch = pth == reqTH || strings.Contains(pth, reqTH)
		}
		if reqTH != "" && !thMatch {
			continue
		}

		// Kiểm từ khoá (tôn trọng quyền ẩn)
		hay, _ := partsOf(p, an, dn, "ma", "ten", "hangMuc", "nhom", "thuongHieu", "moTa")
		hitWords := 0
		for _, w := range ws {
			if strings.Contains(hay, w) {
				hitWords++
			}
		}
		kwAll := len(ws) == 0 || hitWords == len(ws)

		// SP spChung chỉ quyền "view": không vào Solver, chỉ ghi tên gợi ý
		if lv == "view" {
			if thMatch && kwAll && len(viewOnly) < 3 {
				ten := jsval.S(p.Val("ten"))
				if ten != "" && !viewSeen[ten] {
					viewSeen[ten] = true
					viewOnly = append(viewOnly, ten)
				}
			}
			continue
		}

		lp, ok := spLinePrice(ctx, t, p, rows)
		if !ok {
			continue
		}

		score := hitWords * 10
		if thMatch && reqTH != "" {
			score += 20
		}
		if nodeOk && reqNode != "" {
			score += 5
		}
		cand := planCand{
			recordId:   jsval.ToString(p.Val("recordId")),
			ma:         jsval.S(p.Val("ma")),
			ten:        jsval.S(p.Val("ten")),
			thuongHieu: jsval.S(p.Val("thuongHieu")),
			dvt:        jsval.S(p.Val("dvt")),
			nhom:       node,
			price:      lp,
			flags:      productFlags(p),
			score:      score,
		}
		if cand.dvt == "" {
			cand.dvt = "Cái"
		}
		if thMatch && kwAll {
			strict = append(strict, cand)
		} else if len(ws) > 0 && hitWords > 0 || (thMatch && reqTH != "") || (reqNode != "" && nodeOk) {
			loose = append(loose, cand)
		}
	}

	pool := strict
	risk = "low"
	if len(pool) == 0 {
		pool = loose
		risk = "high"
	}
	if len(pool) == 0 {
		return nil, viewOnly, "high", nil
	}

	// Xếp hạng: ưu tiên score giảm dần, sau đó theo giá bán tăng dần (ổn định theo recordId)
	sort.SliceStable(pool, func(i, j int) bool {
		if pool[i].score != pool[j].score {
			return pool[i].score > pool[j].score
		}
		if pool[i].price.donGiaBan != pool[j].price.donGiaBan {
			return pool[i].price.donGiaBan < pool[j].price.donGiaBan
		}
		return pool[i].recordId < pool[j].recordId
	})

	// Lấy tối đa maxCandidates ứng viên đại diện theo dải giá (rẻ / trung vị / cao) để đổi nhanh trong Modal
	cands = diversifyByPrice(pool, maxCandidates)
	// Chọn ứng viên mặc định theo phân khúc
	if len(cands) > 1 {
		chosenIdx := pickBySegment(cands, phanKhuc)
		if chosenIdx > 0 {
			ch := cands[chosenIdx]
			rest := append([]planCand{ch}, cands[:chosenIdx]...)
			rest = append(rest, cands[chosenIdx+1:]...)
			cands = rest
		}
	}
	// Gắn rủi ro trung bình nếu có cờ combo / lắp nguồn rời / sơn 2 thành phần
	if risk == "low" && len(cands[0].flags) > 0 {
		risk = "medium"
	}
	return cands, viewOnly, risk, nil
}

func diversifyByPrice(sortedByScore []planCand, limit int) []planCand {
	if len(sortedByScore) <= limit {
		return sortedByScore
	}
	// Giữ các phần tử top score trước (lên tới limit*3) rồi sắp theo giá để chọn đều rẻ / giữa / cao
	capPool := limit * 3
	if capPool > len(sortedByScore) {
		capPool = len(sortedByScore)
	}
	sub := append([]planCand(nil), sortedByScore[:capPool]...)
	sort.SliceStable(sub, func(i, j int) bool {
		if sub[i].price.donGiaBan != sub[j].price.donGiaBan {
			return sub[i].price.donGiaBan < sub[j].price.donGiaBan
		}
		return sub[i].recordId < sub[j].recordId
	})
	picked := make([]planCand, 0, limit)
	used := map[string]bool{}
	for i := 0; i < limit; i++ {
		idx := i * (len(sub) - 1) / (limit - 1)
		c := sub[idx]
		if used[c.recordId] {
			continue
		}
		used[c.recordId] = true
		picked = append(picked, c)
	}
	for _, c := range sortedByScore {
		if len(picked) >= limit {
			break
		}
		if !used[c.recordId] {
			used[c.recordId] = true
			picked = append(picked, c)
		}
	}
	return picked
}

func pickBySegment(cands []planCand, phanKhuc string) int {
	if len(cands) <= 1 {
		return 0
	}
	// Tìm min / mid / max index theo giá
	order := make([]int, len(cands))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return cands[order[i]].price.donGiaBan < cands[order[j]].price.donGiaBan
	})
	pk := qscore.Normalize(phanKhuc)
	switch {
	case strings.Contains(pk, "TIET KIEM") || strings.Contains(pk, "RE") || strings.Contains(pk, "THAP"):
		return order[0]
	case strings.Contains(pk, "CAO CAP") || strings.Contains(pk, "LUXURY") || strings.Contains(pk, "CAO"):
		return order[len(order)-1]
	default:
		return order[len(order)/2]
	}
}

// ───────────── Solver & rebalanceBudget ─────────────

func draftToTakeoffLines(lines []planLine) []*omap.Map {
	out := make([]*omap.Map, 0, len(lines))
	for _, ln := range lines {
		sl := ln.soLuong
		gdl := jsval.Round(ln.chosen.price.donGiaVon * (1 - ln.chosen.price.chietKhau/100))
		out = append(out, omap.Of(
			"nhom", ln.nhom,
			"tang", ln.tang,
			"maSP", ln.chosen.ma,
			"ten", ln.chosen.ten,
			"soLuong", sl,
			"donGiaVon", ln.chosen.price.donGiaVon,
			"chietKhau", ln.chosen.price.chietKhau,
			"donGiaBan", ln.chosen.price.donGiaBan,
			"ckKhach", 0.0,
			"thanhTienVon", jsval.Round(sl*gdl),
		))
	}
	return out
}

func externalTotal(items []externalBudgetItem) float64 {
	sum := 0.0
	for _, it := range items {
		sum += it.soTien
	}
	return jsval.Round(sum)
}

func evalDraftCost(t *turn, existing []*omap.Map, draftLines []planLine, ngoaiKho []externalBudgetItem, cc costCtx, baoGomVAT bool) (tot costTot, draftOnly costTot, extSum, metric float64) {
	syn := draftToTakeoffLines(draftLines)
	all := make([]*omap.Map, 0, len(existing)+len(syn))
	all = append(all, existing...)
	all = append(all, syn...)
	tot = costTong(t, all, "", cc)
	draftOnly = costTong(t, syn, "", costCtx{vat: cc.vat})
	extSum = externalTotal(ngoaiKho)
	if baoGomVAT {
		metric = tot.total + extSum
	} else {
		metric = tot.net + extSum
	}
	return
}

// rebalanceBudget: tối đa 5 vòng, 0 token Gemini. Đổi ứng viên cùng hạng mục / ĐVT để tiến gần mục tiêu ngân sách.
func rebalanceBudget(t *turn, existing []*omap.Map, d *takeoffDraft, cc costCtx) (rounds int, infeasible bool) {
	if d.nganSach <= 0 {
		return 0, false
	}
	tot, _, _, metric := evalDraftCost(t, existing, d.lines, d.ngoaiKho, cc, d.baoGomVAT)
	if tot.anN > 0 {
		return 0, true
	}
	lo := d.nganSach * (1 - rebalanceTolPct)
	hi := d.nganSach * (1 + rebalanceTolPct)
	if metric >= lo && metric <= hi {
		return 0, false
	}

	for r := 1; r <= maxRebalance; r++ {
		needDown := metric > hi
		bestLine := -1
		bestCand := -1
		bestDist := math.Abs(metric - d.nganSach)
		bestMetric := metric

		for i := range d.lines {
			ln := d.lines[i]
			curPrice := ln.chosen.price.donGiaBan
			for j, c := range ln.cands {
				if c.recordId == ln.chosen.recordId {
					continue
				}
				if needDown && c.price.donGiaBan >= curPrice {
					continue
				}
				if !needDown && c.price.donGiaBan <= curPrice {
					continue
				}
				// Chỉ đổi ứng viên cùng ĐVT (bỏ qua nếu rỗng)
				if ln.chosen.dvt != "" && c.dvt != "" && qscore.Normalize(ln.chosen.dvt) != qscore.Normalize(c.dvt) {
					continue
				}
				old := d.lines[i].chosen
				d.lines[i].chosen = c
				_, _, _, nm := evalDraftCost(t, existing, d.lines, d.ngoaiKho, cc, d.baoGomVAT)
				d.lines[i].chosen = old
				dist := math.Abs(nm - d.nganSach)
				if dist < bestDist {
					bestDist = dist
					bestMetric = nm
					bestLine = i
					bestCand = j
				}
			}
		}
		if bestLine < 0 {
			return r - 1, true
		}
		d.lines[bestLine].chosen = d.lines[bestLine].cands[bestCand]
		metric = bestMetric
		rounds = r
		if metric >= lo && metric <= hi {
			return rounds, false
		}
	}
	return rounds, metric < lo || metric > hi
}

// ───────────── Đăng ký công cụ ─────────────

func init() {
	register(toolSpec{
		Name: "simulateTakeoff",
		Tabs: bocTabs,
		Desc: "Tính thử phương án bóc tách theo ngân sách từ danh mục sản phẩm ĐÃ DUYỆT (chưa ghi dữ liệu, trả về draftId để tinh chỉnh tiếp hoặc đưa sang proposeAddProductsBatch). " +
			"Truyền items[] (10-25 mục gọn, hỗ trợ tangList[] để nhân theo tầng) HOẶC draftId kèm tham số tinh chỉnh (dieuChinhSLPct, doiHang, doiTang, nganSach). " +
			"Phần thô 3.1 / hạng mục ngoài kho đặt vào duTruNgoaiKho[]. Mặc định ngân sách là TỔNG SAU VAT trừ khi baoGomVAT=false.",
		Params: obj(nil, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"draftId":     str("Mã bản nháp cần tinh chỉnh tiếp (bỏ trống khi lập phương án mới)"),
			"nganSach":    {Type: gemini.TypeNumber, Description: "Ngân sách mục tiêu (VND)"},
			"baoGomVAT":   {Type: gemini.TypeBoolean, Description: "true = mục tiêu sau VAT (mặc định), false = trước VAT"},
			"phanKhuc":    str("Phân khúc mặc định: tiet_kiem | trung_cap | cao_cap"),
			"giaDinh":     &gemini.Schema{Type: gemini.TypeArray, Items: str("Giả định"), Description: "Danh sách giả định (số tầng, diện tích, phong cách...)"},
			"items": &gemini.Schema{
				Type:        gemini.TypeArray,
				Description: "Danh sách mục bóc tách cần tính thử (10-25 mục gọn; tổng sau khi mở rộng theo tầng tối đa 50 dòng)",
				Items: obj([]string{"nhom"}, map[string]*gemini.Schema{
					"nhom":       str("Mã cây hạng mục (vd 3.2.6.1 Thiết bị đèn, 3.2.5 Thiết bị vệ sinh)"),
					"nganh":      str("Ngành: vs | son2 | den | ct | cb | dl | gach | cua"),
					"q":          str("Từ khoá mô tả sản phẩm (vd đèn âm trần, bồn cầu 1 khối)"),
					"thuongHieu": str("Thương hiệu ưu tiên"),
					"soLuong":    {Type: gemini.TypeNumber, Description: "Số lượng mỗi tầng (mặc định 1)"},
					"dvt":        str("Đơn vị tính kỳ vọng (Cái, Bộ, m2...)"),
					"tang":       str("Tầng áp dụng (vd Tầng 1)"),
					"tangList":   &gemini.Schema{Type: gemini.TypeArray, Items: str("Tên tầng"), Description: "Mở rộng mục này ra nhiều tầng (vd [\"Tầng 1\", \"Tầng 2\"])"},
				}),
			},
			"duTruNgoaiKho": &gemini.Schema{
				Type:        gemini.TypeArray,
				Description: "Dự trù ngoài kho SP (vd Phần thô 3.1, nhân công đặc thù, nội thất may đo)",
				Items: obj([]string{"ten", "soTien"}, map[string]*gemini.Schema{
					"nhom":   str("Mã hạng mục (vd 3.1)"),
					"ten":    str("Tên khoản dự trù"),
					"soTien": {Type: gemini.TypeNumber, Description: "Số tiền dự trù (VND)"},
					"ghiChu": str("Ghi chú ngắn"),
				}),
			},
			"dieuChinhSLPct": {Type: gemini.TypeNumber, Description: "Khi tinh chỉnh draftId: tăng/giảm % số lượng (vd -10 = giảm 10%)"},
			"locNhom":        str("Khi tinh chỉnh draftId: chỉ áp đổi SL / đổi hãng cho mã hạng mục này"),
			"locTang":        str("Khi tinh chỉnh draftId: chỉ áp đổi SL / đổi tầng cho tầng này"),
			"doiHang": obj(nil, map[string]*gemini.Schema{
				"nhom":       str("Mã hạng mục cần đổi hãng"),
				"q":          str("Từ khoá lọc dòng cần đổi hãng"),
				"thuongHieu": str("Thương hiệu mới"),
			}),
			"doiTang": str("Khi tinh chỉnh draftId: tên tầng mới"),
		}),
		Run: simulateTakeoffRun,
	})

	register(toolSpec{
		Name:       "proposeAddProductsBatch",
		Tabs:       bocTabs,
		Act:        "create",
		ActTabs:    []string{"boc", "export", "muahang", "duan"},
		LineTabAct: true,
		Desc: "ĐỀ XUẤT (chưa ghi) thêm một lô tối đa 50 sản phẩm đã duyệt vào bóc tách của dự án đang mở (hiển thị thẻ tóm tắt và mở bảng duyệt rộng). " +
			"Truyền draftId từ simulateTakeoff HOẶC items[] HOẶC maSP[]. Chỉ dùng khi người dùng yêu cầu lập / thêm bóc tách rõ ràng; người dùng phải mở bảng duyệt và bấm Áp dụng mới ghi.",
		Params: obj(nil, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = dự án đang mở"),
			"draftId":     str("Mã bản nháp từ simulateTakeoff"),
			"maSP": &gemini.Schema{
				Type:        gemini.TypeArray,
				Items:       str("Khoá sp:... hoặc mã sản phẩm"),
				Description: "Danh sách mã / khoá sản phẩm (mỗi mã SL=1, tối đa 50)",
			},
			"items": &gemini.Schema{
				Type:        gemini.TypeArray,
				Description: "Danh sách dòng sản phẩm muốn thêm (tối đa 50 dòng)",
				Items: obj([]string{"ma"}, map[string]*gemini.Schema{
					"ma":      str("Khoá sp:... (ưu tiên), mã SP hoặc tên đầy đủ"),
					"soLuong": {Type: gemini.TypeNumber, Description: "Số lượng dương (mặc định 1)"},
					"tang":    str("Tầng áp dụng"),
					"nhom":    str("Mã hạng mục đặt dòng; trống = theo ngành SP"),
				}),
			},
			"tieuDe": str("Tiêu đề ngắn cho thẻ đề xuất (tuỳ chọn)"),
		}),
		Run: proposeAddProductsBatchRun,
	})
}

func asAnyMap(v any) map[string]any {
	switch x := v.(type) {
	case *omap.Map:
		if x == nil {
			return nil
		}
		out := make(map[string]any, x.Len())
		x.Each(func(k string, val any) { out[k] = val })
		return out
	case map[string]any:
		return x
	}
	return nil
}

func simulateTakeoffRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code := projectArg(t, args)
	// Bắt buộc kiểm projectOf trước khi đọc linesOf / projDataOf (TestPrivacyUnknownProjectNoChildRead).
	p, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	if t.hid.gia || itemOff(ctx, t, "sanpham", "gia_ban_le") {
		return errRes("Bạn không có quyền xem giá bán lẻ nên chưa chạy tính thử ngân sách được"), nil
	}
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	tab := lineTab(t, "create")
	cr, err := bocCats(ctx, t, tab)
	if err != nil {
		return nil, err
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	dn := t.s.spDenied(ctx, t)

	exLinesRaw, err := linesOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	pd, err := projDataOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	var exLines []*omap.Map
	for _, l := range costLines(exLinesRaw) {
		if cr == nil || !cr.Hidden(tab, jsval.S(l.Val("nhom"))) {
			exLines = append(exLines, l)
		}
	}
	cc := costCtxOf(ctx, t, p, pd)

	uk := draftUserKey(ctx, &actorKey{uid: jsval.ToString(t.a.UID), maDA: code})
	draftID := argStr(args, "draftId")
	var d *takeoffDraft

	if draftID != "" {
		d = t.s.draftStore().get(t.s.now(), uk, draftID)
		if d == nil {
			return errRes("Không tìm thấy bản nháp " + clean(draftID, 40) + " (có thể đã hết hạn 60 phút hoặc thuộc người / dự án khác)"), nil
		}
		if v, ok := num(args["nganSach"]); ok && v > 0 {
			d.nganSach = v
		}
		if bv, ok := args["baoGomVAT"].(bool); ok {
			d.baoGomVAT = bv
		}
		locNhom := argStr(args, "locNhom")
		locTang := normTang(argStr(args, "locTang"))
		if pct, ok := num(args["dieuChinhSLPct"]); ok && pct != 0 {
			mul := 1 + pct/100
			if mul < 0.01 {
				mul = 0.01
			}
			for i := range d.lines {
				if locNhom != "" && !qscore.InCode(d.lines[i].nhom, locNhom) {
					continue
				}
				if locTang != "" && qscore.Normalize(d.lines[i].tang) != qscore.Normalize(locTang) {
					continue
				}
				d.lines[i].soLuong = normQtyByDvt(d.lines[i].soLuong*mul, d.lines[i].chosen.dvt)
			}
		}
		if doiTangRaw, exists := args["doiTang"]; exists && doiTangRaw != nil {
			newTang := normTang(jsval.ToString(doiTangRaw))
			for i := range d.lines {
				if locNhom != "" && !qscore.InCode(d.lines[i].nhom, locNhom) {
					continue
				}
				if locTang != "" && qscore.Normalize(d.lines[i].tang) != qscore.Normalize(locTang) {
					continue
				}
				d.lines[i].tang = newTang
			}
		}
		if dhm := asAnyMap(args["doiHang"]); dhm != nil {
			newTH := argStr(dhm, "thuongHieu")
			dhNhom := argStr(dhm, "nhom")
			dhQ := argStr(dhm, "q")
			dhWs := words(dhQ)
			if newTH != "" {
				for i := range d.lines {
					if dhNhom != "" && !qscore.InCode(d.lines[i].nhom, dhNhom) {
						continue
					}
					if locNhom != "" && !qscore.InCode(d.lines[i].nhom, locNhom) {
						continue
					}
					if len(dhWs) > 0 && !matchAll(dhWs, qscore.Normalize(d.lines[i].chosen.ten+" "+d.lines[i].q)) {
						continue
					}
					req := planItemReq{
						nhom:       d.lines[i].nhom,
						nganh:      d.lines[i].nganh,
						q:          d.lines[i].q,
						thuongHieu: newTH,
						soLuong:    d.lines[i].soLuong,
						dvt:        d.lines[i].dvt,
						tang:       d.lines[i].tang,
					}
					cands, viewOnly, risk, err := pickPlanCandidates(ctx, t, rows, dn, cr, tab, req, d.phanKhuc)
					if err != nil {
						return nil, err
					}
					if len(cands) > 0 {
						d.lines[i].thuongHieu = newTH
						d.lines[i].cands = cands
						d.lines[i].chosen = cands[0]
						d.lines[i].viewOnly = viewOnly
						d.lines[i].riskLevel = risk
					} else {
						d.canhBao = append(d.canhBao, "Không tìm thấy SP đã duyệt hãng "+newTH+" cho hạng mục "+d.lines[i].nhom+", giữ nguyên SP cũ")
					}
				}
			}
		}
		d.canhBao = dedupStrings(d.canhBao)
	} else {
		rawItems := jsval.AsArray(args["items"])
		if len(rawItems) == 0 {
			return errRes("Thiếu items[] để lập phương án mới hoặc draftId để tinh chỉnh"), nil
		}
		baoGomVAT := true
		if bv, ok := args["baoGomVAT"].(bool); ok {
			baoGomVAT = bv
		}
		nganSach, _ := num(args["nganSach"])
		if nganSach < 0 {
			nganSach = 0
		}
		d = &takeoffDraft{
			userKey:   uk,
			maDA:      code,
			nganSach:  nganSach,
			baoGomVAT: baoGomVAT,
			phanKhuc:  argStr(args, "phanKhuc"),
		}
		for _, g := range jsval.AsArray(args["giaDinh"]) {
			if s := clean(jsval.S(g), maxStr); s != "" {
				d.giaDinh = append(d.giaDinh, s)
			}
		}
		for _, x := range jsval.AsArray(args["duTruNgoaiKho"]) {
			m := asAnyMap(x)
			if m == nil {
				continue
			}
			amt, ok := num(m["soTien"])
			if !ok || amt <= 0 {
				continue
			}
			d.ngoaiKho = append(d.ngoaiKho, externalBudgetItem{
				nhom:   clean(jsval.S(m["nhom"]), 32),
				ten:    clean(jsval.S(m["ten"]), 120),
				soTien: jsval.Round(amt),
				ghiChu: clean(jsval.S(m["ghiChu"]), 200),
			})
		}

		// Mở rộng items theo tangList (trần 50 dòng)
		var expanded []planItemReq
		for _, x := range rawItems {
			am := asAnyMap(x)
			if am == nil {
				continue
			}
			nhom := argStr(am, "nhom")
			if nhom == "" {
				continue
			}
			if c, _ := treeCode(nhom); c != "" {
				nhom = c
			} else if c := costHmCode(nhom); c != "" {
				nhom = c
			}
			sl, ok := num(am["soLuong"])
			if !ok || sl <= 0 {
				sl = 1
			}
			tangList := jsval.AsArray(am["tangList"])
			if len(tangList) == 0 {
				expanded = append(expanded, planItemReq{
					nhom: nhom, nganh: argStr(am, "nganh"), q: argStr(am, "q"),
					thuongHieu: argStr(am, "thuongHieu"), soLuong: sl, dvt: argStr(am, "dvt"),
					tang: normTang(argStr(am, "tang")),
				})
				continue
			}
			for _, tf := range tangList {
				expanded = append(expanded, planItemReq{
					nhom: nhom, nganh: argStr(am, "nganh"), q: argStr(am, "q"),
					thuongHieu: argStr(am, "thuongHieu"), soLuong: sl, dvt: argStr(am, "dvt"),
					tang: normTang(jsval.S(tf)),
				})
			}
		}
		if len(expanded) == 0 {
			return errRes("Không có mục hợp lệ nào trong items[]"), nil
		}
		if len(expanded) > maxBatchRows {
			return errRes("Mỗi bản nháp tối đa 50 dòng sau khi mở rộng theo tầng: hãy giảm số mục hoặc số tầng"), nil
		}

		skippedNoMatch := 0
		viewSuggested := map[string]bool{}
		for _, req := range expanded {
			if req.nhom == "3.1" || strings.HasPrefix(req.nhom, "3.1.") {
				d.canhBao = append(d.canhBao, "Hạng mục 3.1 Phần thô không nằm trong kho sản phẩm: hãy đưa vào duTruNgoaiKho[]")
				continue
			}
			cands, viewOnly, risk, err := pickPlanCandidates(ctx, t, rows, dn, cr, tab, req, d.phanKhuc)
			if err != nil {
				return nil, err
			}
			for _, vn := range viewOnly {
				viewSuggested[vn] = true
			}
			if len(cands) == 0 {
				skippedNoMatch++
				d.canhBao = append(d.canhBao, "Không tìm thấy SP đã duyệt có giá cho "+req.nhom+pickSuffix(req.q, req.thuongHieu))
				continue
			}
			chosen := cands[0]
			sl := normQtyByDvt(req.soLuong, chosen.dvt)
			d.lines = append(d.lines, planLine{
				tid:        "t" + jsval.ToString(float64(len(d.lines)+1)),
				nhom:       chosen.nhom,
				tang:       req.tang,
				dvt:        chosen.dvt,
				q:          req.q,
				thuongHieu: req.thuongHieu,
				nganh:      req.nganh,
				soLuong:    sl,
				riskLevel:  risk,
				chosen:     chosen,
				cands:      cands,
				viewOnly:   viewOnly,
			})
		}
		if len(viewSuggested) > 0 {
			names := make([]string, 0, len(viewSuggested))
			for k := range viewSuggested {
				names = append(names, k)
			}
			sort.Strings(names)
			if len(names) > 5 {
				names = names[:5]
			}
			d.canhBao = append(d.canhBao, "Một số SP kho chung Dezon chỉ được xem tên (chưa được xem giá) nên không đưa vào tính ngân sách: "+strings.Join(names, ", "))
		}
		if len(d.lines) == 0 {
			if skippedNoMatch > 0 {
				return errRes("Không tìm thấy sản phẩm đã duyệt có giá khớp các hạng mục yêu cầu"), nil
			}
			return errRes("Không có dòng sản phẩm nào để lập phương án"), nil
		}
		d.canhBao = dedupStrings(d.canhBao)
	}

	rounds, infeasible := rebalanceBudget(t, exLines, d, cc)
	d.infeasible = infeasible
	tot, draftOnly, extSum, metric := evalDraftCost(t, exLines, d.lines, d.ngoaiKho, cc, d.baoGomVAT)
	if tot.anN > 0 {
		d.canhBao = append(d.canhBao, "Dự án đang có "+jsval.ToString(float64(tot.anN))+" dòng bị ẩn giá nên chưa tính chính xác tổng so với mục tiêu")
		d.canhBao = dedupStrings(d.canhBao)
	}
	if infeasible && d.nganSach > 0 && tot.anN == 0 {
		d.canhBao = append(d.canhBao, "Chưa đưa được về đúng biên ±5% mục tiêu bằng các sản phẩm đang có trong kho; kỹ sư QS có thể điều chỉnh SL hoặc đổi hãng")
		d.canhBao = dedupStrings(d.canhBao)
	}
	t.s.draftStore().save(t.s.now(), d)

	// Gom tổng bán theo hạng mục (chỉ trường bán, KHÔNG lộ vốn / lãi / biên)
	byHm := map[string]*agg{}
	highRisk := 0
	for _, ln := range d.lines {
		if ln.riskLevel == "high" {
			highRisk++
		}
		k := ln.nhom
		if k == "" {
			k = "khac"
		}
		a := byHm[k]
		if a == nil {
			a = &agg{key: k, name: costNodeName(k)}
			byHm[k] = a
		}
		a.n++
		a.ban += jsval.Round(ln.soLuong * ln.chosen.price.donGiaBan)
	}
	hmOut := make([]any, 0, len(byHm))
	for _, g := range sortAgg(byHm, true) {
		hmOut = append(hmOut, omap.Of("nhom", g.key, "ten", g.name, "soDong", float64(g.n), "tienBan", jsval.Round(g.ban)))
	}
	extOut := make([]any, 0, len(d.ngoaiKho))
	for _, ex := range d.ngoaiKho {
		extOut = append(extOut, omap.Of("nhom", ex.nhom, "ten", ex.ten, "soTien", ex.soTien, "ghiChu", ex.ghiChu))
	}
	gdOut := make([]any, 0, len(d.giaDinh))
	for _, g := range d.giaDinh {
		gdOut = append(gdOut, g)
	}
	cbOut := make([]any, 0, len(d.canhBao))
	for _, c := range d.canhBao {
		cbOut = append(cbOut, c)
	}
	// Không trả dữ liệu giá vốn / lợi nhuận / biên để an toàn tuyệt đối với nhóm quyền von / pt
	res := omap.Of(
		"draftId", d.id,
		"maDA", code,
		"soDong", float64(len(d.lines)),
		"soDongRuiRoCao", float64(highRisk),
		"baoGomVAT", d.baoGomVAT,
		"vatPct", cc.vat,
		"tongBanLoNhap", jsval.Round(draftOnly.net),
		"tongTruocVAT", jsval.Round(tot.net),
		"vat", jsval.Round(tot.vat),
		"tongSauVAT", jsval.Round(tot.total),
		"tongNgoaiKho", jsval.Round(extSum),
		"tongDuKien", jsval.Round(metric),
		"vongCanBang", float64(rounds),
		"infeasible", d.infeasible,
		"theoHangMuc", hmOut,
		"duTruNgoaiKho", extOut,
		"giaDinh", gdOut,
		"canhBao", cbOut,
	)
	if d.nganSach > 0 {
		res.Set("nganSach", jsval.Round(d.nganSach))
		res.Set("chenhLech", jsval.Round(metric-d.nganSach))
	}
	if tot.anN > 0 {
		res.Set("dongCuAnGia", float64(tot.anN))
	}
	return res, nil
}

func proposeAddProductsBatchRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code, msg, err := bocOpen(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	tab := lineTab(t, "create")
	if msg, err := needAct(ctx, t, "create", tab); err != nil || msg != "" {
		return errRes(msg), err
	}
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	dn := t.s.spDenied(ctx, t)
	cr, err := bocCats(ctx, t, tab)
	if err != nil {
		return nil, err
	}

	type batchIn struct {
		recordId  string
		ma        string
		ten       string
		soLuong   float64
		tang      string
		nhom      string
		riskLevel string
		flags     []string
		ungVien   []planCand
	}
	var inputs []batchIn
	var warns []string
	var draftMeta *takeoffDraft

	draftID := argStr(args, "draftId")
	if draftID != "" {
		uk := draftUserKey(ctx, &actorKey{uid: jsval.ToString(t.a.UID), maDA: code})
		if d := t.s.draftStore().get(t.s.now(), uk, draftID); d != nil {
			draftMeta = d
			warns = append(warns, d.canhBao...)
			for _, ln := range d.lines {
				inputs = append(inputs, batchIn{
					recordId:  ln.chosen.recordId,
					ma:        ln.chosen.ma,
					ten:       ln.chosen.ten,
					soLuong:   ln.soLuong,
					tang:      ln.tang,
					nhom:      ln.nhom,
					riskLevel: ln.riskLevel,
					flags:     ln.chosen.flags,
					ungVien:   ln.cands,
				})
			}
		}
	}
	if len(inputs) == 0 {
		if rawItems := jsval.AsArray(args["items"]); len(rawItems) > 0 {
			if len(rawItems) > maxBatchRows {
				return errRes("Mỗi đề xuất tối đa 50 dòng: hãy chia nhỏ hoặc lọc hẹp hơn"), nil
			}
			for _, x := range rawItems {
				am := asAnyMap(x)
				if am == nil {
					continue
				}
				q := argStr(am, "ma")
				if q == "" {
					continue
				}
				sl := 1.0
				if v, ok := num(am["soLuong"]); ok && v > 0 {
					sl = math.Round(v*10000) / 10000
				}
				inputs = append(inputs, batchIn{
					ma:      q,
					soLuong: sl,
					tang:    normTang(argStr(am, "tang")),
					nhom:    argStr(am, "nhom"),
				})
			}
		}
	}
	if len(inputs) == 0 {
		if rawMa := jsval.AsArray(args["maSP"]); len(rawMa) > 0 {
			if len(rawMa) > maxBatchRows {
				return errRes("Mỗi đề xuất tối đa 50 dòng: hãy chia nhỏ hoặc lọc hẹp hơn"), nil
			}
			for _, x := range rawMa {
				q := clean(jsval.S(x), maxStr)
				if q == "" {
					continue
				}
				inputs = append(inputs, batchIn{ma: q, soLuong: 1})
			}
		}
	}
	if len(inputs) == 0 {
		if draftID != "" {
			return errRes("Không tìm thấy bản nháp " + clean(draftID, 40) + " (có thể đã hết hạn 60 phút hoặc thuộc người / dự án khác)"), nil
		}
		return errRes("Thiếu draftId, items[] hoặc maSP[] để đề xuất thêm lô"), nil
	}

	if len(inputs) == 0 {
		return errRes("Không có dòng sản phẩm nào để đề xuất"), nil
	}
	if len(inputs) > maxBatchRows {
		return errRes("Mỗi đề xuất tối đa 50 dòng: hãy chia nhỏ hoặc lọc hẹp hơn"), nil
	}

	// Tra nhanh theo recordId để xác minh lại daDuyet + spChung mỗi lần tạo thẻ
	byID := map[string]*omap.Map{}
	for _, r := range rows {
		if sp := jsval.AsMap(r); sp != nil && jsval.Truthy(sp.Val("recordId")) {
			byID[jsval.ToString(sp.Val("recordId"))] = sp
		}
	}

	tieuDe := argStr(args, "tieuDe")
	p := newProposal("boc", "themLo", "")
	execItems := make([]any, 0, len(inputs))

	for _, in := range inputs {
		var sp *omap.Map
		if in.recordId != "" {
			sp = byID[in.recordId]
		}
		if sp == nil {
			q := in.ma
			if q == "" {
				q = in.ten
			}
			found := pdFind(rows, q, dn)
			switch {
			case len(found) == 0:
				warns = append(warns, "Bỏ qua \""+clean(q, 60)+"\": không tìm thấy sản phẩm")
				continue
			case len(found) > 1:
				warns = append(warns, "Bỏ qua \""+clean(q, 60)+"\": khớp "+jsval.ToString(float64(len(found)))+" biến thể, hãy chọn đúng khoá sp:...")
				continue
			}
			sp = found[0]
		}
		if sp.Val("daDuyet") != true {
			warns = append(warns, "Bỏ qua \""+clean(jsval.S(sp.Val("ten")), 60)+"\": sản phẩm chưa được duyệt")
			continue
		}
		lv, err := dezonBocLevel(ctx, t, sp)
		if err != nil {
			return nil, err
		}
		if lv == "hidden" {
			warns = append(warns, "Bỏ qua \""+clean(jsval.S(sp.Val("ten")), 60)+"\": không có quyền dùng sản phẩm kho chung này")
			continue
		}
		node := in.nhom
		if node != "" && treeName(node) == "" {
			warns = append(warns, "Hạng mục \""+clean(node, 32)+"\" không hợp lệ, chuyển về hạng mục theo ngành SP")
			node = ""
		}
		if node == "" {
			node = nodeOfMuc(jsval.S(sp.Val("muc")))
		}
		if node != "" && cr != nil && cr.Hidden(tab, node) {
			warns = append(warns, "Bỏ qua \""+clean(jsval.S(sp.Val("ten")), 60)+"\": không có quyền ở hạng mục "+treeName(node))
			continue
		}
		an := anSet(sp)
		maSP := jsval.S(sp.Val("ma"))
		hienMa := maSP
		if dn["ma"] || an["ma"] {
			hienMa = ""
		}
		ten := jsval.S(sp.Val("ten"))
		rid := jsval.ToString(sp.Val("recordId"))
		sl := normQtyByDvt(in.soLuong, jsval.S(sp.Val("dvt")))
		risk := in.riskLevel
		if risk == "" {
			risk = "low"
		}
		flags := in.flags
		if len(flags) == 0 {
			flags = productFlags(sp)
		}
		// Chỉ chứa định danh phi-nhạy-cảm trong ungVien (TUYỆT ĐỐI không có giá)
		uvOut := make([]any, 0, len(in.ungVien))
		for _, c := range in.ungVien {
			uvOut = append(uvOut, omap.Of("recordId", c.recordId, "ma", c.ma, "ten", c.ten))
		}
		if len(uvOut) == 0 {
			uvOut = append(uvOut, omap.Of("recordId", rid, "ma", maSP, "ten", ten))
		}
		flOut := make([]any, 0, len(flags))
		for _, f := range flags {
			flOut = append(flOut, f)
		}
		p.target(ten, hienMa)
		execItems = append(execItems, p.item(omap.Of(
			"recordId", rid,
			"ma", maSP,
			"ten", ten,
			"soLuong", sl,
			"tang", in.tang,
			"nhom", node,
			"riskLevel", risk,
			"flags", flOut,
			"ungVien", uvOut,
		)))
	}

	for _, w := range dedupStrings(warns) {
		p.warn(w)
	}
	if len(execItems) == 0 {
		return errRes("Không có dòng sản phẩm hợp lệ nào để đề xuất" + bocWhy(p)), nil
	}
	if tieuDe == "" {
		tieuDe = "Thêm lô " + jsval.ToString(float64(len(execItems))) + " dòng bóc tách vào " + code
	}
	p.tieuDe = clip(tieuDe, 120)

	ex := omap.Of("maDA", code, "items", execItems)
	if draftMeta != nil {
		meta := omap.Of("draftId", draftMeta.id, "baoGomVAT", draftMeta.baoGomVAT)
		if draftMeta.nganSach > 0 {
			meta.Set("nganSach", jsval.Round(draftMeta.nganSach))
		}
		if len(draftMeta.giaDinh) > 0 {
			gd := make([]any, len(draftMeta.giaDinh))
			for i, g := range draftMeta.giaDinh {
				gd[i] = g
			}
			meta.Set("giaDinh", gd)
		}
		if len(draftMeta.ngoaiKho) > 0 {
			nk := make([]any, len(draftMeta.ngoaiKho))
			for i, it := range draftMeta.ngoaiKho {
				nk[i] = omap.Of("nhom", it.nhom, "ten", it.ten, "soTien", it.soTien, "ghiChu", it.ghiChu)
			}
			meta.Set("duTruNgoaiKho", nk)
		}
		ex.Set("meta", meta)
	}
	return t.offer(p.exec(ex))
}

func pickSuffix(q, th string) string {
	parts := []string{}
	if q != "" {
		parts = append(parts, q)
	}
	if th != "" {
		parts = append(parts, "hãng "+th)
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func dedupStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
