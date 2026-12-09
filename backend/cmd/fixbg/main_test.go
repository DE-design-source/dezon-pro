package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"testing"
)

func enc(t *testing.T, img image.Image) []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func at(t *testing.T, raw []byte, x, y int) (r, g, b uint32) {
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ = img.At(x, y).RGBA()
	return r >> 8, g >> 8, b >> 8
}

func TestFixNenDen(t *testing.T) {
	// ảnh tách nền bị đen: nền đen, sản phẩm đỏ ở giữa, có một chi tiết đen nằm trong sản phẩm (không chạm nền)
	im := image.NewRGBA(image.Rect(0, 0, 80, 60))
	draw.Draw(im, im.Rect, image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(20, 15, 60, 45), image.NewUniform(color.RGBA{200, 30, 30, 255}), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(36, 26, 44, 34), image.NewUniform(color.Black), image.Point{}, draw.Src)
	out, ok, err := fix(enc(t, im))
	if err != nil || !ok {
		t.Fatalf("phải đổi nền: ok=%v err=%v", ok, err)
	}
	if r, g, b := at(t, out, 2, 2); r < 245 || g < 245 || b < 245 {
		t.Errorf("góc phải trắng, được %d,%d,%d", r, g, b)
	}
	if r, g, _ := at(t, out, 30, 20); r < 170 || g > 70 {
		t.Errorf("sản phẩm phải giữ màu đỏ, được r=%d g=%d", r, g)
	}
	if r, g, b := at(t, out, 40, 30); r > 60 || g > 60 || b > 60 {
		t.Errorf("chi tiết đen bên trong sản phẩm phải giữ đen, được %d,%d,%d", r, g, b)
	}
	if _, again, _ := fix(out); again {
		t.Error("chạy lần hai không được đổi nữa")
	}
}

func TestFixBoQuaAnhThuong(t *testing.T) {
	// ảnh chụp thường: nền sáng, có mảng tối ở góc -> không đụng
	im := image.NewRGBA(image.Rect(0, 0, 80, 60))
	draw.Draw(im, im.Rect, image.NewUniform(color.RGBA{230, 225, 220, 255}), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(0, 0, 20, 20), image.NewUniform(color.Black), image.Point{}, draw.Src)
	if _, ok, err := fix(enc(t, im)); ok || err != nil {
		t.Errorf("ảnh thường không được đổi: ok=%v err=%v", ok, err)
	}
}
