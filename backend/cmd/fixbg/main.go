// Lệnh fixbg: đổi nền đen của ảnh sản phẩm đã tách nền sang trắng.
//
// Ảnh PNG trong suốt tải lên trước bản sửa nén ảnh (imgUpload.js / editModel.js) bị nén sang JPEG nên nền thành đen.
// Lệnh đọc từng file .jpg / .jpeg trong --dir, chỉ xử lý ảnh mà viền ngoài phần lớn là đen (ảnh chụp thường bỏ qua),
// loang từ viền vào các điểm gần đen liền nhau rồi tô trắng, làm sáng 2 điểm ảnh ngay sát vùng nền (viền tối do trộn với đen),
// ghi đè đúng tên file cũ (đường dẫn trong database giữ nguyên). Không đụng database.
//
// Chạy (từ backend/):
//
//	go run ./cmd/fixbg --dir ./uploads/sp                                  # chạy thử: chỉ liệt kê, không ghi
//	go run ./cmd/fixbg --dir ./uploads/sp --apply --backup ../fixbg-goc    # sao lưu ảnh gốc vào --backup rồi ghi đè
//
// Quay lui: chép các file trong --backup về lại --dir.
// Giới hạn: sản phẩm màu đen chạm mép ảnh có thể bị tô trắng một phần; xem danh sách chạy thử trước khi --apply.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	darkMax     = 10  // điểm "gần đen": kênh màu lớn nhất <= 10 (nền trong suốt bị đen là 0, JPEG nén lệch vài đơn vị; sản phẩm đen thật thường >= 15)
	borderRatio = 0.6 // ít nhất 60% điểm trên viền ảnh là gần đen mới coi là ảnh tách nền bị đen
	minBgRatio  = 0.05
	ringWidth   = 2 // số điểm ảnh sát vùng nền được làm sáng
)

func main() {
	dir := flag.String("dir", "./uploads/sp", "thư mục ảnh sản phẩm")
	apply := flag.Bool("apply", false, "ghi đè ảnh (mặc định chỉ chạy thử)")
	backup := flag.String("backup", "", "thư mục sao lưu ảnh gốc, bắt buộc khi --apply")
	flag.Parse()
	if *apply && *backup == "" {
		fmt.Fprintln(os.Stderr, "Thiếu --backup: phải sao lưu ảnh gốc trước khi ghi đè")
		os.Exit(2)
	}
	var seen, changed, failed int
	err := filepath.WalkDir(*dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := strings.ToLower(filepath.Ext(p))
		if d.IsDir() || (ext != ".jpg" && ext != ".jpeg") {
			return nil
		}
		seen++
		raw, err := os.ReadFile(p)
		if err != nil {
			failed++
			fmt.Printf("LỖI  %s: %v\n", p, err)
			return nil
		}
		out, ok, err := fix(raw)
		if err != nil {
			failed++
			fmt.Printf("LỖI  %s: %v\n", p, err)
			return nil
		}
		if !ok {
			return nil
		}
		changed++
		fmt.Printf("ĐỔI  %s\n", p)
		if !*apply {
			return nil
		}
		rel, _ := filepath.Rel(*dir, p)
		bk := filepath.Join(*backup, rel)
		if err := os.MkdirAll(filepath.Dir(bk), 0o755); err != nil {
			return err
		}
		if _, err := os.Stat(bk); err == nil {
			return fmt.Errorf("đã có bản sao lưu %s, không ghi đè (dùng thư mục --backup khác)", bk)
		}
		if err := os.WriteFile(bk, raw, 0o644); err != nil {
			return err
		}
		tmp := p + ".fixbg-tmp"
		if err := os.WriteFile(tmp, out, 0o644); err != nil {
			return err
		}
		return os.Rename(tmp, p)
	})
	mode := "chạy thử, chưa ghi"
	if *apply {
		mode = "đã ghi, ảnh gốc ở " + *backup
	}
	fmt.Printf("\nĐã xem %d ảnh JPEG: đổi nền %d, lỗi %d (%s)\n", seen, changed, failed, mode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Dừng:", err)
		os.Exit(1)
	}
}

// fix: ảnh JPEG -> (ảnh mới, true) nếu là ảnh tách nền bị đen; (nil, false) nếu không cần đổi.
func fix(raw []byte) ([]byte, bool, error) {
	src, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, false, err
	}
	b := src.Bounds()
	img := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(img, img.Bounds(), src, b.Min, draw.Src)
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w < 3 || h < 3 {
		return nil, false, nil
	}
	maxc := func(x, y int) uint8 {
		i := img.PixOffset(x, y)
		return max(img.Pix[i], img.Pix[i+1], img.Pix[i+2])
	}

	// viền ngoài phần lớn đen?
	var border []int
	dark := 0
	add := func(x, y int) {
		border = append(border, y*w+x)
		if maxc(x, y) <= darkMax {
			dark++
		}
	}
	for x := 0; x < w; x++ {
		add(x, 0)
		add(x, h-1)
	}
	for y := 1; y < h-1; y++ {
		add(0, y)
		add(w-1, y)
	}
	if float64(dark) < borderRatio*float64(len(border)) {
		return nil, false, nil
	}

	// loang từ viền qua các điểm gần đen liền nhau (4 hướng)
	bg := make([]bool, w*h)
	queue := make([]int, 0, len(border))
	for _, k := range border {
		if !bg[k] && maxc(k%w, k/w) <= darkMax {
			bg[k] = true
			queue = append(queue, k)
		}
	}
	for len(queue) > 0 {
		k := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		x, y := k%w, k/w
		for _, n := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
			if n[0] < 0 || n[1] < 0 || n[0] >= w || n[1] >= h {
				continue
			}
			j := n[1]*w + n[0]
			if !bg[j] && maxc(n[0], n[1]) <= darkMax {
				bg[j] = true
				queue = append(queue, j)
			}
		}
	}
	// chấm nhỏ còn sót trong nền (nhiễu nén JPEG sáng hơn darkMax): mảng không phải nền nhỏ hơn speck điểm thì gộp vào nền
	speck := max(24, w*h/20000)
	seen := make([]bool, w*h)
	for k := range bg {
		if bg[k] || seen[k] {
			continue
		}
		comp := []int{k}
		seen[k] = true
		for i := 0; i < len(comp); i++ {
			x, y := comp[i]%w, comp[i]/w
			for _, n := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				if n[0] < 0 || n[1] < 0 || n[0] >= w || n[1] >= h {
					continue
				}
				if j := n[1]*w + n[0]; !bg[j] && !seen[j] {
					seen[j] = true
					comp = append(comp, j)
				}
			}
		}
		if len(comp) <= speck {
			for _, j := range comp {
				bg[j] = true
			}
		}
	}
	nbg := 0
	for _, v := range bg {
		if v {
			nbg++
		}
	}
	if float64(nbg) < minBgRatio*float64(w*h) {
		return nil, false, nil
	}

	// vòng sát nền: điểm mép sản phẩm đã trộn với đen (p = a * màu sản phẩm). Ước lượng a = độ sáng điểm / độ sáng lớn nhất của
	// sản phẩm trong ô 5x5 quanh nó, rồi trộn lại với trắng: p + (1 - a) * 255 (như PNG đặt trên nền trắng).
	// ponytail: màu sản phẩm lấy theo điểm sáng nhất gần đó, chỗ sản phẩm sáng giáp sản phẩm tối ngay mép nền có thể sáng hơn thật một chút
	orig := append([]uint8(nil), img.Pix...)
	om := func(x, y int) float64 {
		i := img.PixOffset(x, y)
		return float64(max(orig[i], orig[i+1], orig[i+2]))
	}
	near := bg
	for r := 0; r < ringWidth; r++ {
		next := append([]bool(nil), near...)
		for k, v := range near {
			if !v {
				continue
			}
			x, y := k%w, k/w
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h || next[ny*w+nx] {
						continue
					}
					next[ny*w+nx] = true
					ref := 0.0
					for qy := max(ny-2, 0); qy <= min(ny+2, h-1); qy++ {
						for qx := max(nx-2, 0); qx <= min(nx+2, w-1); qx++ {
							if !bg[qy*w+qx] {
								ref = max(ref, om(qx, qy))
							}
						}
					}
					if ref <= 0 {
						continue
					}
					a := min(om(nx, ny)/ref, 1)
					i := img.PixOffset(nx, ny)
					for c := 0; c < 3; c++ {
						img.Pix[i+c] = uint8(min(float64(orig[i+c])+(1-a)*255, 255))
					}
				}
			}
		}
		near = next
	}
	white := color.RGBA{255, 255, 255, 255}
	for k, v := range bg {
		if v {
			img.SetRGBA(k%w, k/w, white)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}
