package projects

// Logo nhà cung cấp lấy từ shop.dezon.vn: chuẩn hoá về khung 16:10 như thẻ trên trang Nhà cung cấp (.qs-sup-m1) -
// cắt lề nền thừa, nền khung cùng màu nền của logo, logo to rõ ở giữa, lưu PNG (không nén mất nét).

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"regexp"
	"sort"
	"strings"

	xdraw "golang.org/x/image/draw"
)

const (
	dzFitW, dzFitH = 1600, 1000 // khung 16:10
	dzFitBoxW      = 0.82       // logo chiếm tối đa 82% rộng
	dzFitBoxH      = 0.72       // và 72% cao của khung
	dzFitMaxUp     = 10.0       // phóng tối đa 10 lần (logo nguồn nhỏ)
	dzFitDiff      = 48         // |dR|+|dG|+|dB| (8 bit) lớn hơn mức này = khác nền
	dzFitAlphaBg   = 128        // điểm viền alpha dưới mức này = trong suốt
	dzFitAlphaInk  = 32         // nền trong suốt: alpha từ mức này = nội dung
)

// dzLogoFit: logo NCC -> PNG 1600x1000, nền = màu nền của logo (viền trong suốt -> trắng), logo đã cắt lề nằm giữa.
func dzLogoFit(buf []byte) ([]byte, error) {
	dzDecodeSem <- struct{}{}
	defer func() { <-dzDecodeSem }()
	cfg, format, err := image.DecodeConfig(bytes.NewReader(buf))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, errDzImage
	}
	if float64(cfg.Width)*float64(cfg.Height) > dzImgMaxPixels {
		return nil, errors.New("ảnh quá lớn")
	}
	src, _, err := image.Decode(bytes.NewReader(buf))
	if err != nil {
		return nil, errDzImage
	}
	b := src.Bounds()
	img, ok := src.(*image.NRGBA)
	if !ok || b.Min != (image.Point{}) {
		img = image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(img, img.Bounds(), src, b.Min, draw.Src)
	}
	if format == "jpeg" {
		if o := exifOrientation(buf); o != 1 {
			rgba := image.NewRGBA(img.Bounds())
			draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)
			r := orientImage(rgba, o)
			img = image.NewNRGBA(image.Rect(0, 0, r.Bounds().Dx(), r.Bounds().Dy()))
			draw.Draw(img, img.Bounds(), r, r.Bounds().Min, draw.Src)
		}
	}
	// Nền trong suốt -> bg trắng; dzFitDraw vẽ chồng (Over) lên khung đã tô bg nên không cần bản sao phủ nền (đỡ RAM ảnh lớn).
	bg, clear := dzFitBg(img)
	box := dzFitBox(img, bg, clear)
	// Logo nằm trên một "tấm" màu khác nền ngoài (vd ảnh nguồn viền đen, giữa là ô xám chứa chữ): lấy màu tấm làm nền
	// rồi cắt tiếp, để khung không còn ô màu lệch nhau. Tối đa vài lớp.
	for i := 0; i < dzFitPeel && box.Dx() > 8 && box.Dy() > 8; i++ {
		// Thu vào vài điểm ảnh: bỏ viền mảnh / khử răng cưa ở mép tấm.
		in := max(2, min(box.Dx(), box.Dy())/60)
		sub := dzFitCrop(img, box.Inset(in))
		if dzFitEdgeOff(sub, bg) < dzFitPanelShare { // mép vùng nội dung phần lớn vẫn là nền: không phải tấm đặc
			break
		}
		pbg, pclear := dzFitBg(sub)
		if pclear {
			break
		}
		inner := dzFitBoxThr(sub, pbg, dzFitPanelThr(sub, pbg))
		if inner.Dx() >= sub.Bounds().Dx()-2 && inner.Dy() >= sub.Bounds().Dy()-2 {
			break
		}
		// Tấm tô chuyển màu: nền khung lấy màu ngay quanh logo (không phải màu mép tấm) để không thành dải lệch màu quanh chữ.
		img, bg, box = sub, dzFitRing(sub, inner, pbg), inner
	}
	return dzFitDraw(img, box, bg)
}

const (
	dzFitPeel       = 3    // số lớp "tấm" màu bóc tối đa
	dzFitPanelShare = 0.85 // tỉ lệ điểm mép vùng nội dung khác nền ngoài để coi là một tấm màu đặc
)

// dzFitCrop: bản sao vùng box (gốc toạ độ 0,0).
func dzFitCrop(img *image.NRGBA, box image.Rectangle) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
	draw.Draw(out, out.Bounds(), img, box.Min, draw.Src)
	return out
}

func dzFitDist(a, b color.NRGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}

// dzFitEdgeOff: tỉ lệ điểm viền ngoài (không trong suốt) khác hẳn màu c (nền ngoài) - gần 1 = mép là một tấm màu khác nền.
func dzFitEdgeOff(img *image.NRGBA, c color.NRGBA) float64 {
	n, off := 0, 0
	dzFitEdge(img, func(p color.NRGBA) {
		n++
		if p.A >= dzFitAlphaBg && dzFitDist(color.NRGBA{p.R, p.G, p.B, 255}, c) > dzFitDiff {
			off++
		}
	})
	if n == 0 {
		return 0
	}
	return float64(off) / float64(n)
}

// dzFitPanelThr: ngưỡng "khác nền" trên tấm: tấm tô chuyển màu thì nới theo độ lệch của mép tấm (bách phân vị 95).
func dzFitPanelThr(img *image.NRGBA, c color.NRGBA) int {
	var d []int
	dzFitEdge(img, func(p color.NRGBA) { d = append(d, dzFitDist(color.NRGBA{p.R, p.G, p.B, 255}, c)) })
	if len(d) == 0 {
		return dzFitDiff
	}
	sort.Ints(d)
	return max(dzFitDiff, d[len(d)*95/100]*3/2+16)
}

// dzFitRing: màu phổ biến nhất của dải bao quanh box (rộng vài điểm ảnh, trong img); không có điểm nào -> def.
func dzFitRing(img *image.NRGBA, box image.Rectangle, def color.NRGBA) color.NRGBA {
	b := img.Bounds()
	pad := max(2, min(box.Dx(), box.Dy())/12)
	outer := box.Inset(-pad).Intersect(b)
	type acc struct{ n, r, g, bl int }
	groups := map[uint16]*acc{}
	for y := outer.Min.Y; y < outer.Max.Y; y++ {
		for x := outer.Min.X; x < outer.Max.X; x++ {
			if (image.Point{x, y}).In(box) {
				continue
			}
			c := img.NRGBAAt(x, y)
			if c.A < dzFitAlphaBg {
				continue
			}
			k := uint16(c.R>>3)<<10 | uint16(c.G>>3)<<5 | uint16(c.B>>3)
			a := groups[k]
			if a == nil {
				a = &acc{}
				groups[k] = a
			}
			a.n++
			a.r += int(c.R)
			a.g += int(c.G)
			a.bl += int(c.B)
		}
	}
	var best *acc
	var bestK uint16
	for k, a := range groups {
		if best == nil || a.n > best.n || (a.n == best.n && k < bestK) {
			best, bestK = a, k
		}
	}
	if best == nil {
		return def
	}
	return color.NRGBA{uint8(best.r / best.n), uint8(best.g / best.n), uint8(best.bl / best.n), 255}
}

// dzFitEdge: gọi f với từng điểm viền ngoài.
func dzFitEdge(img *image.NRGBA, f func(color.NRGBA)) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for x := 0; x < w; x++ {
		f(img.NRGBAAt(x, 0))
		if h > 1 {
			f(img.NRGBAAt(x, h-1))
		}
	}
	for y := 1; y < h-1; y++ {
		f(img.NRGBAAt(0, y))
		if w > 1 {
			f(img.NRGBAAt(w-1, y))
		}
	}
}

// dzFitBg: màu nền của logo theo các điểm viền ngoài. Đa số trong suốt -> trắng (clear = true);
// ngược lại màu phổ biến nhất của viền (lượng tử 5 bit / kênh, lấy trung bình nhóm thắng).
func dzFitBg(img *image.NRGBA) (bg color.NRGBA, clear bool) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	type acc struct{ n, r, g, b int }
	groups := map[uint16]*acc{}
	total, trans := 0, 0
	add := func(x, y int) {
		c := img.NRGBAAt(x, y)
		total++
		if c.A < dzFitAlphaBg {
			trans++
			return
		}
		k := uint16(c.R>>3)<<10 | uint16(c.G>>3)<<5 | uint16(c.B>>3)
		a := groups[k]
		if a == nil {
			a = &acc{}
			groups[k] = a
		}
		a.n++
		a.r += int(c.R)
		a.g += int(c.G)
		a.b += int(c.B)
	}
	for x := 0; x < w; x++ {
		add(x, 0)
		if h > 1 {
			add(x, h-1)
		}
	}
	for y := 1; y < h-1; y++ {
		add(0, y)
		if w > 1 {
			add(w-1, y)
		}
	}
	white := color.NRGBA{255, 255, 255, 255}
	if total == 0 || trans*2 > total {
		return white, true
	}
	var best *acc
	var bestK uint16
	for k, a := range groups {
		if best == nil || a.n > best.n || (a.n == best.n && k < bestK) {
			best, bestK = a, k
		}
	}
	if best == nil {
		return white, true
	}
	return color.NRGBA{uint8(best.r / best.n), uint8(best.g / best.n), uint8(best.b / best.n), 255}, false
}

// dzFitBox: hộp bao các điểm khác nền rõ; không có điểm nào -> cả ảnh.
func dzFitBox(img *image.NRGBA, bg color.NRGBA, clear bool) image.Rectangle {
	if clear {
		return dzFitBoxAlpha(img)
	}
	return dzFitBoxThr(img, bg, dzFitDiff)
}

// dzFitBoxAlpha: nền trong suốt - hộp bao điểm có alpha từ dzFitAlphaInk.
func dzFitBoxAlpha(img *image.NRGBA) image.Rectangle {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	x0, y0, x1, y1 := w, h, -1, -1
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		for x := 0; x < w; x++ {
			if row[x*4+3] >= dzFitAlphaInk {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return image.Rect(0, 0, w, h)
	}
	return image.Rect(x0, y0, x1+1, y1+1)
}

// dzFitBoxThr: hộp bao điểm khác nền bg hơn thr (điểm bán trong suốt so màu đã phủ lên nền).
func dzFitBoxThr(img *image.NRGBA, bg color.NRGBA, thr int) image.Rectangle {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	x0, y0, x1, y1 := w, h, -1, -1
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		for x := 0; x < w; x++ {
			p := row[x*4 : x*4+4]
			a := int(p[3])
			r := (int(p[0])*a + int(bg.R)*(255-a)) / 255
			g := (int(p[1])*a + int(bg.G)*(255-a)) / 255
			bl := (int(p[2])*a + int(bg.B)*(255-a)) / 255
			if abs(r-int(bg.R))+abs(g-int(bg.G))+abs(bl-int(bg.B)) > thr {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return image.Rect(0, 0, w, h)
	}
	return image.Rect(x0, y0, x1+1, y1+1)
}

// dzFitDraw: vẽ phần box của img vào khung dzFitW x dzFitH tô bg, co / phóng vừa vùng 82% x 72%, căn giữa -> PNG.
func dzFitDraw(img *image.NRGBA, box image.Rectangle, bg color.NRGBA) ([]byte, error) {
	dst := image.NewNRGBA(image.Rect(0, 0, dzFitW, dzFitH))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	bw, bh := float64(box.Dx()), float64(box.Dy())
	s := min(dzFitW*dzFitBoxW/bw, dzFitH*dzFitBoxH/bh, dzFitMaxUp)
	w, h := max(int(bw*s+0.5), 1), max(int(bh*s+0.5), 1)
	x, y := (dzFitW-w)/2, (dzFitH-h)/2
	xdraw.CatmullRom.Scale(dst, image.Rect(x, y, x+w, y+h), img, box, xdraw.Over, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// reDzLogoNccOld: logo NCC do các bản trước của tính năng này lưu (<16 hex>.jpg nén mờ, <16 hex>-g.<đuôi> file gốc chưa vừa khung,
// <16 hex>-f.png / -f2.png chưa bóc hết "tấm" màu lệch nền).
var reDzLogoNccOld = regexp.MustCompile(`^[0-9a-f]{16}(\.jpg|-g\.(png|jpg|webp|gif)|-f2?\.png)$`)

// dzLogoOldNcc: như dzLogoOld nhưng cho logo NCC - cả bản <16 hex>-g.<đuôi> cũng coi như chưa có để lần lấy sau thay bằng -f.png.
// Logo người dùng tự tải lên không thuộc thư mục dezonvn/logos nên không bị đụng.
func dzLogoOldNcc(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	s = strings.TrimSpace(s)
	i := strings.LastIndex(s, "/"+dzLogoDir+"/")
	return i >= 0 && reDzLogoNccOld.MatchString(s[i+len(dzLogoDir)+2:])
}
