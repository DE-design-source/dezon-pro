package assistant

// Tìm sản phẩm theo danh mục: máy chủ gửi danh sách danh mục thật (đề mục trên cây + hạng mục) trong chỉ dẫn, model chọn danh mục
// (tham số danhMuc của searchProducts), máy chủ chấm điểm từ khoá trong các danh mục đó, model chọn sản phẩm được hiện bằng dòng
// [[CHON: sp:..., sp:...]] ở cuối câu trả lời (takePicks). Mọi thứ lập từ spRows nên đã cắt theo quyền của người hỏi.

import (
	"bytes"
	"context"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const (
	maxCatLines = 150 // dòng danh mục gửi model; dài hơn thì chỉ gửi mức đề mục
	maxSpCands  = 30
	maxCandDesc = 120 // ký tự mô tả mỗi ứng viên
	pickedReply = "Đây là các sản phẩm phù hợp."
)

// ───────────── danh sách danh mục ─────────────

// catList: danh sách danh mục cho model, mỗi dòng "3.2.6.1 Thiết bị đèn (12)" hoặc "3.2.6.1 | Đèn âm trần (5)".
func catList(rows []any, dn spDeny) string {
	type hm struct {
		ten string
		n   int
	}
	tong := map[string]int{}
	con := map[string]map[string]*hm{}
	chuan := map[string]string{} // chữ gốc -> chữ chuẩn hoá: ít giá trị khác nhau, không chuẩn hoá lại từng sản phẩm
	lines := 0
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		c := nodeOfMuc(jsval.S(p.Val("muc")))
		if c == "" {
			continue
		}
		if tong[c]++; tong[c] == 1 {
			lines++
		}
		raw := jsval.S(p.Val("hangMuc"))
		if dn["hangMuc"] || strings.TrimSpace(raw) == "" || anSet(p)["hangMuc"] {
			continue
		}
		k, ok := chuan[raw]
		if !ok {
			k = strings.TrimSpace(qscore.Normalize(raw))
			chuan[raw] = k
		}
		if con[c] == nil {
			con[c] = map[string]*hm{}
		}
		if con[c][k] == nil {
			con[c][k] = &hm{ten: strings.Join(strings.Fields(clean(raw, 60)), " ")}
			lines++
		}
		con[c][k].n++
	}
	var b strings.Builder
	for _, t := range spTree {
		c := t[0]
		if tong[c] == 0 {
			continue
		}
		b.WriteString(c + " " + t[1] + " (" + strconv.Itoa(tong[c]) + ")\n")
		if lines > maxCatLines {
			continue
		}
		hs := make([]*hm, 0, len(con[c]))
		for _, h := range con[c] {
			hs = append(hs, h)
		}
		sort.Slice(hs, func(i, j int) bool {
			if hs[i].n != hs[j].n {
				return hs[i].n > hs[j].n
			}
			return hs[i].ten < hs[j].ten
		})
		for _, h := range hs {
			b.WriteString(c + " | " + h.ten + " (" + strconv.Itoa(h.n) + ")\n")
		}
	}
	return strings.TrimSpace(b.String())
}

// catPrompt: khối danh mục nối vào chỉ dẫn; "" khi không có sản phẩm hoặc không đọc được (công cụ sẽ tự báo lỗi khi gọi).
func (s *Service) catPrompt(ctx context.Context, t *turn) string {
	if s.products == nil {
		return ""
	}
	rows, err := s.spRows(ctx, t)
	if err != nil {
		return ""
	}
	var tim []any // tab Bóc tách: số trong ngoặc chỉ đếm sản phẩm tìm được
	for _, r := range rows {
		if p := jsval.AsMap(r); p != nil && t.timDuoc(p) {
			tim = append(tim, r)
		}
	}
	l := catList(tim, s.spDenied(ctx, t))
	if l == "" {
		return ""
	}
	return "\n\nDanh mục sản phẩm hiện có (số trong ngoặc là số sản phẩm), dùng cho tham số danhMuc của searchProducts:\n<<<\n" + l + "\n>>>"
}

type catPick struct{ node, hm string }

var catCount = regexp.MustCompile(`\s*\(\d+\)\s*$`)

// readCats: tham số danhMuc -> các danh mục đã chọn; msg khác "" là lỗi cho model chọn lại.
func readCats(v any, rows []any, dn spDeny) (out []catPick, msg string) {
	arr := jsval.AsArray(v)
	if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
		arr = []any{s}
	}
	for _, x := range arr {
		s := catCount.ReplaceAllString(clean(jsval.S(x), maxStr), "")
		if s == "" {
			continue
		}
		de, hm, _ := strings.Cut(s, "|")
		c, _ := treeCode(de)
		if c == "" {
			return nil, "Không có danh mục \"" + s + "\": chọn lại đúng dòng trong danh sách danh mục sản phẩm"
		}
		k := catPick{node: c, hm: strings.TrimSpace(qscore.Normalize(hm))}
		if k.hm != "" {
			if dn["hangMuc"] {
				return nil, "Bạn không có quyền xem cột Hạng mục của sản phẩm: chọn danh mục theo đề mục"
			}
			co := false
			for _, r := range rows {
				if p := jsval.AsMap(r); p != nil && k.has(p) {
					co = true
					break
				}
			}
			if !co {
				return nil, "Không có danh mục \"" + s + "\": chọn lại đúng dòng trong danh sách danh mục sản phẩm"
			}
		}
		out = append(out, k)
	}
	return out, ""
}

func (k catPick) has(p *omap.Map) bool {
	if !inNode(nodeOfMuc(jsval.S(p.Val("muc"))), k.node) {
		return false
	}
	return k.hm == "" || !anSet(p)["hangMuc"] && strings.TrimSpace(qscore.Normalize(jsval.S(p.Val("hangMuc")))) == k.hm
}

func inCats(cs []catPick, p *omap.Map) bool {
	for _, k := range cs {
		if k.has(p) {
			return true
		}
	}
	return len(cs) == 0
}

// ───────────── chấm điểm từ khoá ─────────────

// dauCu, dauMoi: "hoà" và "hòa" là một chữ; từ hỏi được so theo cả hai cách đặt dấu.
var dauCu = []string{"oà", "oá", "oả", "oã", "oạ", "oè", "oé", "oẻ", "oẽ", "oẹ", "uỳ", "uý", "uỷ", "uỹ", "uỵ"}
var dauMoi = []string{"òa", "óa", "ỏa", "õa", "ọa", "òe", "óe", "ỏe", "õe", "ọe", "ùy", "úy", "ủy", "ũy", "ụy"}

func doiDau(w string) string {
	for i := range dauCu {
		if strings.Contains(w, dauCu[i]) {
			return strings.Replace(w, dauCu[i], dauMoi[i], 1)
		}
		if strings.Contains(w, dauMoi[i]) {
			return strings.Replace(w, dauMoi[i], dauCu[i], 1)
		}
	}
	return w
}

func lowerVN(s string) string {
	return strings.ReplaceAll(strings.ToLower(norm.NFC.String(s)), "×", "x")
}

// foldVN: chữ thường bỏ dấu.
func foldVN(s string) string { return strings.ToLower(qscore.Normalize(s)) }

func hasDigit(s string) bool { return strings.IndexFunc(s, unicode.IsDigit) >= 0 }

// Bảng đổi ký tự dựng sẵn (Latin + tiếng Việt), vì mỗi lần tìm đọc chữ của cả danh mục.
const maxRune = 0x1F00

var runeLower, runeFold [maxRune]rune
var runeWord [maxRune]bool

func init() {
	for i := range runeLower {
		r := rune(i)
		runeWord[i] = unicode.IsLetter(r) || unicode.IsDigit(r)
		runeLower[i] = unicode.ToLower(r)
		runeFold[i] = runeLower[i]
		if f := []rune(foldVN(string(r))); len(f) == 1 && runeWord[i] {
			runeFold[i] = f[0]
		}
	}
}

// appendWords: các từ chữ thường của s cách nhau 1 dấu cách, có dấu cách hai đầu (để tìm trọn từ); fold = bỏ dấu.
func appendWords(b []byte, s string, fold bool) []byte {
	dau := len(b)
	b = append(b, ' ')
	for _, r := range s {
		if r >= 0x300 && r <= 0x36F { // dấu viết rời: gộp lại rồi đọc từ đầu
			if c := norm.NFC.String(s); c != s {
				return appendWords(b[:dau], c, fold)
			}
		}
		ok := false
		if r < maxRune {
			if ok = runeWord[r]; ok && fold {
				r = runeFold[r]
			} else if ok {
				r = runeLower[r]
			}
		} else {
			ok = unicode.IsLetter(r) || unicode.IsDigit(r)
		}
		if ok {
			b = utf8.AppendRune(b, r)
		} else if b[len(b)-1] != ' ' {
			b = append(b, ' ')
		}
	}
	if b[len(b)-1] != ' ' {
		b = append(b, ' ')
	}
	return b
}

type spWord struct {
	s, alt, fold string // chữ thường; cách đặt dấu khác; bỏ dấu
	so           bool   // có chữ số: thông số / mã
	co           bool   // đã gặp sản phẩm khớp nguyên chữ (rank bỏ các dòng chỉ khớp khi bỏ dấu)
}

type spQuery struct {
	raw      string // cả câu đã chuẩn hoá, so với mã
	ws       []spWord
	khongDau bool   // cả câu gõ không dấu: so bỏ dấu
	chu, bo  []byte // bộ đệm của score
}

var soDonVi = regexp.MustCompile(`(\d)\s+(w|kw|k|mm|cm|m|m2|l|lít|hp|btu|a|v)(\s|$)`)
var soNhan = regexp.MustCompile(`(\d)\s*[x*]\s*(\d)`)

func parseSpQuery(q string) spQuery {
	lo := soDonVi.ReplaceAllString(soNhan.ReplaceAllString(lowerVN(q), "${1}x$2"), "$1$2$3")
	out := spQuery{raw: strings.TrimSpace(qscore.Normalize(q)), khongDau: foldVN(lo) == lo}
	seen := map[string]bool{}
	add := func(w string, so bool) {
		if w != "" && !seen[w] {
			seen[w] = true
			out.ws = append(out.ws, spWord{s: " " + w + " ", alt: " " + doiDau(w) + " ", fold: " " + foldVN(w) + " ", so: so})
		}
	}
	for _, f := range strings.Fields(lo) {
		if hasDigit(f) {
			add(strings.Trim(f, ",;.:()\"'"), true)
			continue
		}
		for _, w := range strings.Fields(string(appendWords(nil, f, false))) {
			add(w, false)
		}
	}
	return out
}

// coSo: thông số w có trong s (đã bỏ khoảng trắng) và không dính số khác: 7w không khớp 17w.
func coSo(s, w string) bool {
	laSo := func(c byte) bool { return c >= '0' && c <= '9' }
	for at := 0; ; {
		i := strings.Index(s[at:], w)
		if i < 0 {
			return false
		}
		i += at
		e := i + len(w)
		if !(i > 0 && laSo(w[0]) && (laSo(s[i-1]) || (s[i-1] == '.' || s[i-1] == ',') && i > 1 && laSo(s[i-2]))) &&
			!(e < len(s) && laSo(w[len(w)-1]) && laSo(s[e])) {
			return true
		}
		at = i + 1
	}
}

// truongTim: trường được tìm và trọng số; ts = thuộc mục thongSo.
var truongTim = []struct {
	k  string
	he float64
	ts bool
}{{"ten", 3, false}, {"mauSac", 3, true}, {"ma", 2, false}, {"nhom", 2, false}, {"hangMuc", 2, false}, {"thuongHieu", 2, false},
	{"kichThuoc", 2, false}, {"kichThuocVS", 2, true}, {"size", 2, true}, {"congSuat", 2, true}, {"nhietDo", 2, true},
	{"ncc", 1, false}, {"moTa", 1, false}}

// score: h.diem = điểm từng từ của câu hỏi (nil = không khớp), chỉ xét trường người hỏi xem được; h.ma = trùng đúng mã.
func (q *spQuery) score(h *spHit, dn spDeny, tsOff bool) bool {
	an := anSet(h.p)
	for _, f := range truongTim {
		if dn[f.k] || an[f.k] || f.ts && tsOff {
			continue
		}
		raw := jsval.S(h.p.Val(f.k))
		if raw == "" {
			continue
		}
		if f.k == "ma" && strings.TrimSpace(qscore.Normalize(raw)) == q.raw {
			h.ma = true
		}
		lien := ""
		q.chu, q.bo = q.chu[:0], q.bo[:0]
		for i := range q.ws {
			w := &q.ws[i]
			d, boDau := 0.0, false
			if w.so {
				if lien == "" {
					if !hasDigit(raw) {
						continue
					}
					lien = strings.ReplaceAll(strings.Join(strings.Fields(strings.ToLower(raw)), ""), "×", "x")
				}
				if x := strings.TrimSpace(w.s); coSo(lien, x) {
					d = 3
				} else if f.k == "ma" && strings.Contains(lien, x) {
					d = 1
				}
			} else {
				if len(q.chu) == 0 {
					q.chu = appendWords(q.chu, raw, false)
				}
				switch {
				case bytes.Contains(q.chu, []byte(w.s)) || w.alt != w.s && bytes.Contains(q.chu, []byte(w.alt)):
					d, w.co = 3, true
				case w.fold != w.s && bytes.Contains(q.chu, []byte(w.fold)): // dữ liệu nhập không dấu
					d = 2
				case q.khongDau:
					if len(q.bo) == 0 {
						q.bo = appendWords(q.bo, raw, true)
					}
					if bytes.Contains(q.bo, []byte(w.fold)) {
						d, boDau = 2, true
					}
				}
				if d == 0 && f.k == "ma" && bytes.Contains(q.chu, []byte(strings.TrimSpace(w.s))) {
					d = 1
				}
			}
			if d *= f.he; d > 0 {
				if h.diem == nil {
					h.diem, h.boDau = make([]float64, len(q.ws)), make([]bool, len(q.ws))
				}
				if h.diem[i] == 0 {
					h.boDau[i] = boDau
				}
				h.boDau[i] = h.boDau[i] && boDau
				h.diem[i] = math.Max(h.diem[i], d)
			}
		}
	}
	return h.diem != nil || h.ma
}

type spHit struct {
	p     *omap.Map
	diem  []float64
	boDau []bool // từ chỉ khớp khi bỏ dấu ("cam" với "cắm")
	ma    bool
	tong  float64
}

// rank: khớp nhiều từ hơn, từ hiếm hơn trong n sản phẩm đã xét thì xếp trước; bằng điểm giữ thứ tự danh mục (theo tên).
// Từ đã có sản phẩm khớp nguyên chữ thì không tính các dòng chỉ khớp khi bỏ dấu.
func (q *spQuery) rank(hits []*spHit, n int) []*spHit {
	df := make([]int, len(q.ws))
	out := hits[:0]
	for _, h := range hits {
		giu := h.ma || h.diem == nil
		for i, d := range h.diem {
			if h.boDau[i] && q.ws[i].co {
				h.diem[i] = 0
			} else if d > 0 {
				df[i]++
				giu = true
			}
		}
		if giu {
			out = append(out, h)
		}
	}
	for _, h := range out {
		for i, d := range h.diem {
			if d > 0 {
				h.tong += d * math.Log(1+float64(n)/float64(df[i]))
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ma != out[j].ma {
			return out[i].ma
		}
		return out[i].tong > out[j].tong
	})
	return out
}

// ───────────── sản phẩm model chọn ─────────────

var pickRe = regexp.MustCompile(`(?i)[ \t]*\[\[\s*CHON\b([^\]]*)(\]\]?|$)`)

// addCand: giữ thẻ ứng viên của searchProducts, chỉ hiện khi model chọn (takePicks).
func (t *turn) addCand(ref string, c *omap.Map) {
	if ref == "" || c == nil {
		return
	}
	if t.cands == nil {
		t.cands = map[string]*omap.Map{}
	}
	t.cands[ref] = c
}

// takePicks: tách dòng [[CHON: ...]] khỏi câu trả lời, ghi thẻ đã chọn theo thứ tự; khoá không phải ứng viên của câu hỏi thì bỏ.
func (t *turn) takePicks(text string) string {
	for _, m := range pickRe.FindAllStringSubmatch(text, -1) {
		for _, k := range strings.FieldsFunc(strings.TrimLeft(m[1], ": "), func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
			k = strings.TrimSpace(k)
			if len(k) >= len(spRefPre) && strings.EqualFold(k[:len(spRefPre)], spRefPre) {
				k = strings.TrimSpace(k[len(spRefPre):])
			}
			t.picked = appendUniqueCard(t.picked, t.cands[spRefPre+k])
		}
	}
	text = strings.TrimSpace(pickRe.ReplaceAllString(text, ""))
	if text == "" && len(t.picked) > 0 {
		return pickedReply
	}
	return text
}
