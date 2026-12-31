package assistant

// Khung ĐỀ XUẤT ghi của Dezbot: model KHÔNG BAO GIỜ tự ghi. Công cụ propose* (toolSpec.Act != "") chỉ kiểm quyền + kiểm đầu vào +
// đọc giá trị hiện tại rồi dựng 1 thẻ đề xuất (newProposal ... t.offer(p)). Thẻ trả về giao diện trong khoá "proposals" của
// /assistant/qs/chat; chỉ khi người dùng bấm Xác nhận, giao diện mới ghi qua ĐÚNG hàm ghi QS đang dùng (bocActions / qsGuard /
// qsApi: quyền máy chủ, kiểm phiên bản 409, lịch sử hoàn tác, audit giữ nguyên). Model chỉ nhận bản tóm tắt đã che (offerView).
// Số bị ẩn theo quyền (von / giaNCC / pt, mục nhỏ ItemDenied, dòng "_an"): KHÔNG đặt vào truoc / sau / thucThi; trường bị khoá
// sửa thì công cụ trả errRes, không đề xuất (fieldLocked).
// Nhiều đối tượng: mỗi đối tượng có id ("t1", "t2"...) + chiTiet (thuộc tính phân biệt); dòng thayDoi và mọi phần tử của các mảng
// trong thucThi mang "tid" = id đối tượng để giao diện xác nhận / ghi riêng từng đối tượng (lọc thucThi theo tid).

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	maxPropRows    = 20  // đối tượng (dòng / sản phẩm / đơn...) tối đa mỗi đề xuất
	maxBatchRows   = 50  // dòng tối đa cho đề xuất thêm lô bóc tách (boc.themLo)
	maxProps       = 5   // đề xuất tối đa mỗi câu hỏi
	maxPropStr     = 500 // ký tự mỗi giá trị chữ trên thẻ
	propTTLms      = 10 * 60 * 1000
	batchPropTTLms = 60 * 60 * 1000
)

// propNhom: nhóm dữ liệu -> tên hiện; propOps: thao tác hợp lệ.
var (
	propNhom = map[string]string{"boc": "Bóc tách", "sp": "Sản phẩm", "da": "Dự án", "mh": "Mua hàng"}
	propOps  = map[string]bool{"sua": true, "them": true, "themLo": true, "thayThe": true, "xoa": true, "duyet": true, "doiTrangThai": true}
)

func maxRowsOf(op string) int {
	if op == "themLo" {
		return maxBatchRows
	}
	return maxPropRows
}

func propTTLOf(p *proposal) int64 {
	if p != nil && p.thaoTac == "themLo" {
		return batchPropTTLms
	}
	return propTTLms
}

// actVN: thao tác quyền -> chữ hiện trong câu báo.
var actVN = map[string]string{"view": "Xem", "create": "Thêm", "edit": "Sửa", "delete": "Xoá", "approve": "Duyệt", "export": "Xuất"}

// proposal: 1 thẻ đề xuất (dựng bằng newProposal, gửi bằng t.offer).
type proposal struct {
	nhom, thaoTac, tieuDe string
	doiTuong              []*omap.Map
	thayDoi               []*omap.Map
	nguyHiem              bool
	soDong                int // 0 = len(doiTuong)
	canhBao               []string
	thucThi               *omap.Map
	attrs                 [][]string // cặp nhãn, giá trị phân biệt của từng đối tượng (song song doiTuong)
}

// newProposal: nhom = boc | sp | da | mh; thaoTac = sua | them | xoa | duyet | doiTrangThai; tieuDe = 1 câu tiếng Việt
// ("Sửa số lượng 2 dòng"). Xoá tự đặt nguyHiem.
func newProposal(nhom, thaoTac, tieuDe string) *proposal {
	return &proposal{nhom: nhom, thaoTac: thaoTac, tieuDe: tieuDe, nguyHiem: thaoTac == "xoa"}
}

// target: thêm 1 đối tượng bị tác động (ten = tên hiện, ma = mã / id hiện cho người dùng); id "t1", "t2"... cấp theo thứ tự
// (lastID: gắn "tid" vào phần tử thucThi của đối tượng). attrs = cặp nhãn, giá trị để phân biệt các đối tượng (chiTiet chỉ giữ
// thuộc tính có giá trị khác nhau); KHÔNG truyền trường bị ẩn theo quyền / người tạo.
func (p *proposal) target(ten, ma string, attrs ...string) *proposal {
	id := "t" + jsval.ToString(float64(len(p.doiTuong)+1))
	p.doiTuong = append(p.doiTuong, omap.Of("ten", clip(ten, maxStr), "ma", clip(ma, maxStr), "id", id, "chiTiet", ""))
	p.attrs = append(p.attrs, attrs)
	return p
}

// lastID: id của đối tượng vừa thêm ("" khi chưa có).
func (p *proposal) lastID() string {
	if len(p.doiTuong) == 0 {
		return ""
	}
	return jsval.S(p.doiTuong[len(p.doiTuong)-1].Val("id"))
}

// change: 1 thay đổi trước -> sau của đối tượng ma (ma "" = áp cho mọi đối tượng, tid rỗng). Thay đổi riêng phải gọi SAU target
// của đối tượng đó (tid = lastID). truoc / sau: chuỗi, số (float64), bool hoặc nil; KHÔNG truyền số bị ẩn theo quyền.
func (p *proposal) change(ma, truong, nhan string, truoc, sau any) *proposal {
	o := omap.Of("truong", truong, "nhan", nhan, "truoc", propVal(truoc), "sau", propVal(sau))
	tid := ""
	if ma != "" {
		o.Set("ma", clip(ma, maxStr))
		tid = p.lastID()
	}
	o.Set("tid", tid)
	p.thayDoi = append(p.thayDoi, o)
	return p
}

// item: phần tử thucThi của đối tượng vừa thêm (gắn "tid" = lastID, khoá cuối).
func (p *proposal) item(o *omap.Map) *omap.Map { return o.Set("tid", p.lastID()) }

// maxAttr: ký tự tối đa mỗi giá trị trong chiTiet.
const maxAttr = 60

// detail: chiTiet từng đối tượng khi thẻ có từ 2 đối tượng: mã (khi khác tên) + "nhãn: giá trị" của thuộc tính có giá trị khác
// nhau giữa các đối tượng, nối " · ". 1 đối tượng: rỗng (tên + mã đã đủ).
func (p *proposal) detail() {
	if len(p.doiTuong) < 2 {
		return
	}
	vals := map[string][]string{}
	var order []string
	for i, a := range p.attrs {
		for j := 0; j+1 < len(a); j += 2 {
			k := a[j]
			if _, ok := vals[k]; !ok {
				vals[k] = make([]string, len(p.doiTuong))
				order = append(order, k)
			}
			vals[k][i] = clip(strings.Join(strings.Fields(a[j+1]), " "), maxAttr)
		}
	}
	diff := map[string]bool{}
	for k, vs := range vals {
		for _, v := range vs[1:] {
			if v != vs[0] {
				diff[k] = true
				break
			}
		}
	}
	for i, o := range p.doiTuong {
		var parts []string
		if ma, ten := jsval.S(o.Val("ma")), jsval.S(o.Val("ten")); ma != "" && ma != ten {
			parts = append(parts, ma)
		}
		for _, k := range order {
			if v := vals[k][i]; diff[k] && v != "" {
				parts = append(parts, k+": "+v)
			}
		}
		o.Set("chiTiet", clip(strings.Join(parts, " · "), maxPropStr))
	}
}

// tidsOK: mọi phần tử (object) của các mảng trong thucThi mang tid của 1 đối tượng trên thẻ (giao diện lọc theo tid khi xác
// nhận từng đối tượng: thiếu / sai tid thì ghi nhầm).
func (p *proposal) tidsOK() bool {
	ids := make(map[string]bool, len(p.doiTuong))
	for _, o := range p.doiTuong {
		ids[jsval.S(o.Val("id"))] = true
	}
	ok := true
	p.thucThi.Each(func(_ string, v any) {
		arr, isArr := v.([]any)
		if !isArr {
			return
		}
		for _, x := range arr {
			if m, isMap := x.(*omap.Map); isMap && !ids[jsval.S(m.Val("tid"))] {
				ok = false
			}
		}
	})
	return ok
}

// warn: thêm 1 câu cảnh báo hiện trên thẻ (vd "Dòng 3 bị ẩn giá nên bỏ qua").
func (p *proposal) warn(msg string) *proposal {
	p.canhBao = append(p.canhBao, clip(msg, maxStr))
	return p
}

// danger: đánh dấu nguy hiểm (nút đỏ + hỏi lại), dùng cho thao tác khó hoàn tác ngoài xoá.
func (p *proposal) danger() *proposal { p.nguyHiem = true; return p }

// rows: số đối tượng bị tác động khi khác len(doiTuong).
func (p *proposal) rows(n int) *proposal { p.soDong = n; return p }

// exec: dữ liệu giao diện cần để ghi (khoá camelCase; nên có "maDA" khi theo dự án và giá trị "truoc" để kiểm dữ liệu đã đổi).
func (p *proposal) exec(o *omap.Map) *proposal { p.thucThi = o; return p }

// propVal: giá trị thẻ: chữ cắt maxPropStr ký tự; int -> float64; kiểu khác -> chuỗi rỗng.
func propVal(v any) any {
	switch x := v.(type) {
	case nil, bool, float64:
		return x
	case string:
		return clip(x, maxPropStr)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	}
	return jsval.ToString(v)
}

// offer: kiểm thẻ rồi giữ lại cho reply ("proposals"); trả bản tóm tắt cho model. Lỗi kiểm -> errRes cho model.
func (t *turn) offer(p *proposal) (any, error) {
	if p == nil || propNhom[p.nhom] == "" || !propOps[p.thaoTac] || p.tieuDe == "" || p.thucThi == nil {
		return errRes("Đề xuất không hợp lệ"), nil
	}
	n := p.soDong
	if n == 0 {
		n = len(p.doiTuong)
	}
	if n < 1 {
		return errRes("Không có dòng nào để đề xuất"), nil
	}
	lim := maxRowsOf(p.thaoTac)
	if n > lim || len(p.doiTuong) > lim {
		return errRes("Mỗi đề xuất tối đa " + jsval.ToString(float64(lim)) + " dòng: hãy chia nhỏ hoặc lọc hẹp hơn"), nil
	}
	if !p.tidsOK() {
		return errRes("Đề xuất không hợp lệ"), nil
	}
	if len(t.props) >= maxProps {
		return errRes("Đã có 5 đề xuất trong câu trả lời này: chờ người dùng xác nhận rồi đề xuất tiếp"), nil
	}
	p.soDong = n
	p.detail()
	t.props = append(t.props, p)
	return t.offerView(p, newPropID()), nil
}

// offerView: gán id rồi trả bản cho model (chữ đã che liên hệ, không có thucThi).
func (t *turn) offerView(p *proposal, id string) *omap.Map {
	t.propIDs = append(t.propIDs, id)
	if p.thaoTac == "themLo" {
		hmSet := map[string]bool{}
		for _, x := range jsval.AsArray(p.thucThi.Val("items")) {
			if m := jsval.AsMap(x); m != nil {
				if nh := strings.TrimSpace(jsval.S(m.Val("nhom"))); nh != "" {
					hmSet[nh] = true
				}
			}
		}
		o := omap.Of("deXuat", id, "trangThai", "Đã hiện thẻ đề xuất cho người dùng, CHƯA ghi gì. Chỉ ghi khi người dùng bấm Xác nhận trên thẻ.",
			"tieuDe", redactFree(clean(p.tieuDe, maxStr)), "soDong", float64(p.soDong), "soHangMuc", float64(len(hmSet)))
		if len(p.canhBao) > 0 {
			cb := make([]any, len(p.canhBao))
			for i, s := range p.canhBao {
				cb[i] = redactFree(clean(s, maxStr))
			}
			o.Set("canhBao", cb)
		}
		return o
	}
	ch := make([]any, 0, len(p.thayDoi))
	for _, c := range p.thayDoi {
		o := omap.New()
		c.Each(func(k string, v any) {
			if s, ok := v.(string); ok {
				v = redactFree(clean(s, maxStr))
			}
			o.Set(k, v)
		})
		ch = append(ch, o)
	}
	dt := make([]any, 0, len(p.doiTuong))
	for _, x := range p.doiTuong {
		dt = append(dt, omap.Of("id", x.Val("id"), "ten", redactFree(clean(jsval.S(x.Val("ten")), maxStr)),
			"chiTiet", redactFree(clean(jsval.S(x.Val("chiTiet")), maxPropStr))))
	}
	o := omap.Of("deXuat", id, "trangThai", "Đã hiện thẻ đề xuất cho người dùng, CHƯA ghi gì. Chỉ ghi khi người dùng bấm Xác nhận trên thẻ.",
		"tieuDe", redactFree(clean(p.tieuDe, maxStr)), "soDong", float64(p.soDong), "doiTuong", dt, "thayDoi", ch)
	if len(p.canhBao) > 0 {
		cb := make([]any, len(p.canhBao))
		for i, s := range p.canhBao {
			cb[i] = redactFree(clean(s, maxStr))
		}
		o.Set("canhBao", cb)
	}
	return o
}

// propCards: thẻ đề xuất của lượt gửi giao diện (khoá "proposals"); luôn là mảng.
func (t *turn) propCards() []any {
	out := make([]any, len(t.props))
	nowMs := t.s.now().UnixMilli()
	for i, p := range t.props {
		hetHan := float64(nowMs + propTTLOf(p))
		dt := make([]any, len(p.doiTuong))
		for j, x := range p.doiTuong {
			dt[j] = x
		}
		td := make([]any, len(p.thayDoi))
		for j, x := range p.thayDoi {
			td[j] = x
		}
		cb := make([]any, len(p.canhBao))
		for j, x := range p.canhBao {
			cb[j] = x
		}
		out[i] = omap.Of("id", t.propIDs[i], "nhom", p.nhom, "thaoTac", p.thaoTac, "tieuDe", clip(p.tieuDe, maxStr), "doiTuong", dt,
			"thayDoi", td, "nguyHiem", p.nguyHiem, "soDong", float64(p.soDong), "canhBao", cb, "hetHan", hetHan, "thucThi", p.thucThi)
	}
	return out
}

func newPropID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "dx_" + hex.EncodeToString(b)
}

// ───────────── quyền ghi ─────────────

// canAct: người hỏi được làm action (create | edit | delete | approve) ở tab QS không - như accGate của module chủ: Can theo tab,
// hoặc tài khoản chưa phân quyền N21 (LegacyAny) mà xem được tab. action "view" = canTab. Đọc 1 lần mỗi câu hỏi; lỗi đọc quyền
// -> trả lỗi (request lỗi), không coi là được.
func canAct(ctx context.Context, t *turn, tab, action string) (bool, error) {
	if action == "view" || action == "" {
		return canTab(ctx, t, tab)
	}
	k := tab + "|" + action
	if v, ok := t.can[k]; ok {
		return v, nil
	}
	ok, err := canActRaw(ctx, t, tab, action)
	if err != nil {
		return false, err
	}
	t.can[k] = ok
	return ok, nil
}

func canActRaw(ctx context.Context, t *turn, tab, action string) (bool, error) {
	acc := t.s.access
	if acc == nil || t.a == nil || tab == "congty" {
		return false, nil
	}
	ok, err := acc.Can(ctx, t.a, "qs", tab, action)
	if err != nil || ok {
		return ok, err
	}
	if ok, err = acc.LegacyAny(ctx, t.a, "qs"); err != nil || !ok {
		return false, err
	}
	return canTab(ctx, t, tab)
}

// lineActs: thao tác trên dòng bóc tách mỗi tab có bảng dòng hỗ trợ (catalog.json, như LINE_TABS + support của qsAccess.js).
var lineActs = map[string]map[string]bool{
	"boc":     {"create": true, "edit": true, "delete": true},
	"chiphi":  {"edit": true, "delete": true},
	"export":  {"create": true, "edit": true, "delete": true},
	"muahang": {"create": true, "edit": true, "delete": true},
	"duan":    {"create": true, "edit": true, "delete": true},
}

// lineTab: tab tính quyền thao tác action trên dòng bóc tách - như lineTab của pages/QS/state/qsAccess.js: tab đang mở khi tab
// đó có bảng dòng và hỗ trợ action, ngược lại Bóc tách. Giao diện ghi qua qsGuard cũng tính đúng tab này.
func lineTab(t *turn, action string) string {
	tab := t.tab
	if al := tabAlias[tab]; al == "duan" {
		tab = al
	}
	if lineActs[tab][action] {
		return tab
	}
	return "boc"
}

// needAct: "" = người hỏi được action ở ít nhất 1 tab trong tabs; ngược lại câu báo cho model ("Bạn không có quyền Sửa ở
// QS > Bóc tách", theo tab đầu).
func needAct(ctx context.Context, t *turn, action string, tabs ...string) (string, error) {
	for _, tab := range tabs {
		ok, err := canAct(ctx, t, tab, action)
		if err != nil || ok {
			return "", err
		}
	}
	if len(tabs) == 0 {
		return "Bạn không có quyền " + actVN[action], nil
	}
	return "Bạn không có quyền " + actVN[action] + " ở QS > " + tabLabels[tabs[0]], nil
}

// fieldLocked: trường không được đề xuất sửa: mục nhỏ item của tab bị bỏ xem hoặc bỏ sửa (item "" = không kiểm), hoặc thuộc
// nhóm số nhạy cảm secure ("von" | "giaNCC" | "pt", "" = không thuộc nhóm nào) đang bị ẩn với người hỏi.
func fieldLocked(ctx context.Context, t *turn, tab, item, secure string) bool {
	switch secure {
	case "von":
		if t.hid.von {
			return true
		}
	case "giaNCC":
		if t.hid.gia {
			return true
		}
	case "pt":
		if t.hid.pt {
			return true
		}
	}
	if item == "" {
		return false
	}
	if itemOff(ctx, t, tab, item) {
		return true
	}
	k := "itemEdit|" + tab + "/" + item
	if v, ok := t.memo[k]; ok {
		return v.(bool)
	}
	d := contracts.ItemDenied(t.s.access, ctx, t.a, "qs", tab, item, "edit")
	t.memo[k] = d
	return d
}
