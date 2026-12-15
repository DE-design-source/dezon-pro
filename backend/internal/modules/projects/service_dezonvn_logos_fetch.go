package projects

// Lấy ảnh đại diện từ dezon.vn / shop.dezon.vn (service_dezonvn_logos.go): đọc danh sách REST của WordPress, ghép tên,
// tải ảnh về kho file (dezonvn/logos/<16 hex theo ảnh gốc>...): NCC / thương hiệu -> <hex>-f3.png đã chuẩn hoá vừa khung thẻ (dzLogoFit);
// KTS / studio -> <hex>-g.<png|jpg|webp|gif> giữ nguyên file gốc, chỉ ảnh quá lớn mới thu về JPEG.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"image"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/specs"
)

const (
	dzShopBase       = "https://shop.dezon.vn"
	dzLogoTimeout    = 3 * time.Minute
	dzLogoWorkers    = 4
	dzLogoErrMax     = 30
	dzLogoMaxPages   = 50
	dzLogoDir        = dzDir + "/logos"
	dzLogoSupDefault = "20251218-162228-1024x538-1.png" // ảnh mặc định của NCC chưa có logo trên shop.dezon.vn
	dzLogoNtkDefault = "20260507-161217-scaled.jpg"     // ảnh mặc định của KTS / studio chưa có ảnh trên dezon.vn
)

// dzLogoRes: kết quả 1 lượt.
type dzLogoRes struct {
	mu                                     sync.Mutex
	target                                 string
	total, matched, saved, skipped, failed int
	errs                                   []any
}

func (r *dzLogoRes) addErr(name, msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.errs) < dzLogoErrMax {
		r.errs = append(r.errs, omap.Of("name", name, "message", msg))
	}
}

func (r *dzLogoRes) out() *omap.Map {
	errs := r.errs
	if errs == nil {
		errs = []any{}
	}
	return omap.Of("target", r.target, "total", r.total, "matched", r.matched, "saved", r.saved, "skipped", r.skipped,
		"failed", r.failed, "errors", errs)
}

// dzLogoHostOK: host tải ảnh đại diện - dezon.vn, www.dezon.vn và shop.dezon.vn.
func dzLogoHostOK(host string) bool {
	return dzHostOK(host) || strings.ToLower(strings.TrimSuffix(host, ".")) == "shop.dezon.vn"
}

// dzLogoSrc: 1 mục trên website (NCC, thương hiệu, studio, KTS) có ảnh.
type dzLogoSrc struct {
	kind  string // supplier | brand | partner | architect | creator
	name  string
	slug  string
	link  string
	img   string
	cands []string // URL thử tải theo thứ tự
}

// dzLogoList: 1 nguồn danh sách REST (url chưa có &page=).
type dzLogoList struct {
	kind  string
	label string
	url   string
	parse func(b []byte) ([]dzLogoSrc, error)
}

func dzWPList(base, typ, kind, label, fields, def string) dzLogoList {
	return dzLogoList{kind: kind, label: label,
		url:   base + "/wp-json/wp/v2/" + typ + "?per_page=" + strconv.Itoa(dzPerPage) + "&orderby=id&order=asc&_fields=" + fields,
		parse: func(b []byte) ([]dzLogoSrc, error) { return parseDzWPLogos(b, kind, def) }}
}

var (
	dzListSuppliers = dzWPList(dzShopBase, "supplier", "supplier", "nhà cung cấp shop.dezon.vn", "id,title,slug,yoast_head_json", dzLogoSupDefault)
	dzListBrands    = dzLogoList{kind: "brand", label: "thương hiệu shop.dezon.vn",
		url: dzShopBase + "/wp-json/wc/store/v1/products/brands?per_page=" + strconv.Itoa(dzPerPage), parse: parseDzBrandLogos}
	dzListPartners   = dzWPList(dzBase, "partner", "partner", "studio dezon.vn", "id,title,slug,link,yoast_head_json,featured_media", dzLogoNtkDefault)
	dzListArchitects = dzWPList(dzBase, "architect", "architect", "kiến trúc sư dezon.vn", "id,title,slug,link,yoast_head_json,featured_media", dzLogoNtkDefault)
	dzListCreators   = dzWPList(dzBase, "creator", "creator", "nhà sáng tạo dezon.vn", "id,title,slug,link,yoast_head_json,featured_media", dzLogoNtkDefault)
)

// parseDzWPLogos: bài WordPress -> mục có ảnh og_image (bỏ ảnh mặc định def). yoast_head_json hỏng / không phải object -> không ảnh.
func parseDzWPLogos(b []byte, kind, def string) ([]dzLogoSrc, error) {
	var rows []struct {
		Title struct {
			Rendered string `json:"rendered"`
		} `json:"title"`
		Slug  string          `json:"slug"`
		Link  string          `json:"link"`
		Yoast json.RawMessage `json:"yoast_head_json"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	out := make([]dzLogoSrc, 0, len(rows))
	for _, r := range rows {
		var y struct {
			OgImage []struct {
				URL string `json:"url"`
			} `json:"og_image"`
		}
		_ = json.Unmarshal(r.Yoast, &y)
		img := ""
		for _, o := range y.OgImage {
			if u := strings.TrimSpace(o.URL); u != "" && !strings.Contains(u, def) {
				img = u
				break
			}
		}
		out = append(out, dzLogoSrc{kind: kind, name: dzPlain(r.Title.Rendered), slug: r.Slug, link: strings.TrimSpace(r.Link), img: img})
	}
	return out, nil
}

// parseDzBrandLogos: thương hiệu WooCommerce -> image.src (ảnh gốc), không có thì image.thumbnail.
func parseDzBrandLogos(b []byte) ([]dzLogoSrc, error) {
	var rows []struct {
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		Permalink string `json:"permalink"`
		Image     *struct {
			Src       string `json:"src"`
			Thumbnail string `json:"thumbnail"`
		} `json:"image"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	out := make([]dzLogoSrc, 0, len(rows))
	for _, r := range rows {
		it := dzLogoSrc{kind: "brand", name: dzPlain(r.Name), slug: r.Slug, link: strings.TrimSpace(r.Permalink)}
		if r.Image != nil {
			for _, u := range []string{r.Image.Src, r.Image.Thumbnail} {
				if u = strings.TrimSpace(u); u != "" {
					if it.img == "" {
						it.img = u
					}
					it.cands = append(it.cands, u)
				}
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// dzPlain: tiêu đề "rendered" của WordPress -> chữ thường (bỏ thẻ, giải mã &amp; ...).
func dzPlain(s string) string {
	return strings.TrimSpace(html.UnescapeString(reDzTag.ReplaceAllString(s, "")))
}

var reDzNamePrefix = regexp.MustCompile(`^(kts|ks|kien truc su|architect)\.?\s+`)

// dzNameKey: khoá ghép tên - bỏ dấu, chữ thường, chỉ giữ chữ và số ("Spraying-Systems" = "spraying systems").
func dzNameKey(s string) string {
	var b strings.Builder
	for _, r := range specs.BoDau(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// dzNameKeys: khoá của 1 tên trong QS - nguyên tên, rồi bỏ tiền tố "KTS" / "Ks." / "Kiến trúc sư".
func dzNameKeys(s string) []string {
	k := dzNameKey(s)
	out := []string{}
	if k != "" {
		out = append(out, k)
	}
	if t := reDzNamePrefix.ReplaceAllString(specs.BoDau(s), ""); t != specs.BoDau(s) {
		if k2 := dzNameKey(t); k2 != "" && k2 != k {
			out = append(out, k2)
		}
	}
	return out
}

// dzLogoIndex: khoá tên / slug -> mục có ảnh (mục đầu tiên thắng).
type dzLogoIndex map[string]*dzLogoSrc

func newDzLogoIndex(items []dzLogoSrc) dzLogoIndex {
	idx := dzLogoIndex{}
	for i := range items {
		it := &items[i]
		if it.img == "" {
			continue
		}
		for _, k := range []string{dzNameKey(it.name), dzNameKey(it.slug)} {
			if _, ok := idx[k]; k != "" && !ok {
				idx[k] = it
			}
		}
	}
	return idx
}

// dzLookup: mục khớp tên ten trong các chỉ mục theo thứ tự ưu tiên; không khớp -> nil.
func dzLookup(ten string, idxs ...dzLogoIndex) *dzLogoSrc {
	keys := dzNameKeys(ten)
	for _, idx := range idxs {
		for _, k := range keys {
			if it := idx[k]; it != nil {
				return it
			}
		}
	}
	return nil
}

// fetchLogoList: mọi trang của 1 nguồn (trang 1 cho biết số trang qua X-WP-TotalPages, các trang sau tải song song).
// Trang lỗi: bỏ qua, báo qua onErr; trang 1 lỗi -> lỗi.
func (d *dezonImporter) fetchLogoList(ctx context.Context, l dzLogoList, onErr func(page int, err error)) ([]dzLogoSrc, error) {
	page := func(p int) ([]dzLogoSrc, http.Header, error) {
		b, h, err := dzGetSafe(func() ([]byte, http.Header, error) {
			return d.get(ctx, l.url+"&page="+strconv.Itoa(p), dzListTimeout, dzListMax)
		})
		if err != nil {
			return nil, nil, err
		}
		items, err := l.parse(b)
		return items, h, err
	}
	first, h, err := page(1)
	if err != nil {
		return nil, err
	}
	pages, _ := strconv.Atoi(strings.TrimSpace(h.Get("X-WP-TotalPages")))
	pages = min(max(pages, 1), dzLogoMaxPages)
	all := make([][]dzLogoSrc, pages)
	all[0] = first
	ch := make(chan int)
	var wg sync.WaitGroup
	for range dzLogoWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range ch {
				items, _, err := page(p)
				if err != nil {
					onErr(p, err)
					continue
				}
				all[p-1] = items
			}
		}()
	}
	for p := 2; p <= pages; p++ {
		ch <- p
	}
	close(ch)
	wg.Wait()
	var out []dzLogoSrc
	for _, items := range all {
		out = append(out, items...)
	}
	return out, nil
}

// saveLogos: tải các ảnh (khoá = it.img, mỗi ảnh 1 lần), tối đa dzLogoWorkers ảnh cùng lúc -> URL trong kho / lỗi.
func (d *dezonImporter) saveLogos(ctx context.Context, items []*dzLogoSrc) (map[string]string, map[string]error) {
	ok, bad := map[string]string{}, map[string]error{}
	var mu sync.Mutex
	ch := make(chan *dzLogoSrc)
	var wg sync.WaitGroup
	for range dzLogoWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range ch {
				u, err := d.logoImage(ctx, it)
				mu.Lock()
				if err != nil {
					bad[it.img] = err
				} else {
					ok[it.img] = u
				}
				mu.Unlock()
			}
		}()
	}
	seen := map[string]bool{}
	for _, it := range items {
		if !seen[it.img] {
			seen[it.img] = true
			ch <- it
		}
	}
	close(ch)
	wg.Wait()
	return ok, bad
}

// logoImage: 1 ảnh đại diện vào kho (dezonvn/logos/<dzFileName>). Đã có file của đúng ảnh này -> dùng luôn, không tải lại.
func (d *dezonImporter) logoImage(ctx context.Context, it *dzLogoSrc) (u string, err error) {
	defer func() {
		if p := recover(); p != nil {
			u, err = "", errors.New("lỗi máy chủ khi xử lý ảnh")
		}
	}()
	if d.files == nil {
		return "", errors.New("máy chủ chưa có kho file")
	}
	base := dzLogoDir + "/" + strings.TrimSuffix(dzFileName(it.img), ".jpg")
	fit := it.kind == "supplier" || it.kind == "brand" // logo NCC: chuẩn hoá vừa khung thẻ (dzLogoFit), lưu <16 hex>-f3.png
	exts := dzLogoExts
	if fit {
		base, exts = base+"-f3", []string{".png"}
	} else {
		base += "-g"
	}
	for _, ext := range exts {
		if f, st, err := d.files.Open(base + ext); err == nil {
			f.Close()
			if st.Size() > 0 {
				return d.files.PublicURL(base + ext), nil
			}
		}
	}
	cands := it.cands
	if len(cands) == 0 {
		cands = dzCandidates(it.img)
	}
	var lastErr error
	for _, c := range cands {
		buf, _, err := d.get(ctx, c, dzImgTimeout, dzImgMax)
		if err != nil {
			lastErr = err
			continue
		}
		var data []byte
		ext, ctype := ".png", "image/png"
		if fit {
			data, err = dzLogoFit(buf)
		} else {
			data, ext, ctype, err = dzLogoBytes(buf)
		}
		if err != nil {
			lastErr = err
			continue
		}
		return d.files.Upload(ctx, data, base+ext, ctype)
	}
	return "", lastErr
}

// dzLogoExts: đuôi file logo đã lưu (theo định dạng gốc).
var dzLogoExts = []string{".png", ".jpg", ".webp", ".gif"}

const (
	dzLogoKeepEdge  = 2400    // cạnh dài tối đa giữ nguyên file gốc
	dzLogoKeepBytes = 3 << 20 // dung lượng tối đa giữ nguyên file gốc
)

// dzLogoBytes: logo giữ nguyên file gốc (không nén lại: chữ / nét mảnh không bị nhoè, PNG giữ nền trong suốt);
// ảnh quá lớn mới thu về JPEG qua dzShrinkJPEG.
func dzLogoBytes(buf []byte) (data []byte, ext, ctype string, err error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(buf))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, "", "", errDzImage
	}
	exts := map[string]string{"png": ".png", "jpeg": ".jpg", "webp": ".webp", "gif": ".gif"}
	if e, ok := exts[format]; ok && len(buf) <= dzLogoKeepBytes && max(cfg.Width, cfg.Height) <= dzLogoKeepEdge {
		return buf, e, "image/" + format, nil
	}
	jpg, err := dzShrinkJPEG(buf)
	if err != nil {
		return nil, "", "", err
	}
	return jpg, ".jpg", "image/jpeg", nil
}

// dzLogoOld: logo do bản trước của tính năng này lưu (dezonvn/logos/<16 hex>.jpg, đã nén JPEG nên mờ):
// coi như chưa có để lần lấy sau thay bằng file gốc. Logo người dùng tự tải lên không thuộc thư mục này nên không bị đụng.
func dzLogoOld(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	s = strings.TrimSpace(s)
	i := strings.LastIndex(s, "/"+dzLogoDir+"/")
	return i >= 0 && reDzFile.MatchString(s[i+len(dzLogoDir)+2:])
}
