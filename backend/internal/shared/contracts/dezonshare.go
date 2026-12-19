package contracts

import (
	"context"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// DezonShare: cấu hình chia sẻ dữ liệu của công ty chính (Dezon) cho công ty đang đăng nhập. Chỉ xem.
type DezonShare struct {
	MainID       any               // id công ty chính
	Projects     string            // "none" | "all" | "selected"
	ProjectCodes []string          // khi Projects = "selected"
	Parts        map[string]bool   // gia, von, khach, boc, anh, taiLieu
	BrandDefault string            // "hidden" | "view" | "price"
	BrandLevels  map[string]string // thương hiệu -> mức
	SpNoi        map[string]bool   // nơi hiện sản phẩm kho chung Dezon: "sanpham" (Danh sách sản phẩm), "boc" (danh mục Bóc tách)
	// BrandNoi: mức thương hiệu riêng theo nơi (migration 0099): "ncc" (tab Nhà cung cấp), "sanpham", "boc". Thiếu nơi = theo
	// BrandDefault / BrandLevels chung.
	BrandNoi map[string]PlaceLevels
}

// Nơi xem thương hiệu Dezon.
var DezonPlaces = []string{"ncc", "sanpham", "boc"}

// PlaceLevels: mức thương hiệu của 1 nơi: Default cho thương hiệu không đặt riêng, Levels theo tên (so khớp như BrandLevel).
type PlaceLevels struct {
	Default string
	Levels  map[string]string
}

var lvRank = map[string]int{"hidden": 0, "view": 1, "price": 2}

func maxLevel(a, b string) string {
	if lvRank[b] > lvRank[a] {
		return b
	}
	return a
}

// LevelAt: mức của thương hiệu brand ở nơi place: nơi có cấu hình riêng thì theo nó, không thì BrandLevel; nơi "sanpham" / "boc"
// bị tắt (SpAt false) -> "hidden". nil -> "price".
func (s *DezonShare) LevelAt(place, brand string) string {
	if s == nil {
		return "price"
	}
	if (place == "sanpham" || place == "boc") && !s.SpAt(place) {
		return "hidden"
	}
	pl, ok := s.BrandNoi[place]
	if !ok {
		return s.BrandLevel(brand)
	}
	k := brandKey(brand)
	for name, lv := range pl.Levels {
		if brandKey(name) == k {
			return lv
		}
	}
	if pl.Default == "" {
		return "price"
	}
	return pl.Default
}

// ProductLevel: mức máy chủ áp cho dòng kho chung của thương hiệu brand (GET /products dùng chung cho Danh sách sản phẩm và
// Bóc tách) = mức cao hơn giữa hai nơi; giao diện tự cắt tiếp theo từng nơi.
func (s *DezonShare) ProductLevel(brand string) string {
	if s == nil {
		return "price"
	}
	return maxLevel(s.LevelAt("sanpham", brand), s.LevelAt("boc", brand))
}

// SpAt: sản phẩm kho chung Dezon có hiện ở nơi place ("sanpham" | "boc") không; nil hoặc thiếu khoá -> true (như trước 0098).
func (s *DezonShare) SpAt(place string) bool {
	if s == nil {
		return true
	}
	v, ok := s.SpNoi[place]
	return !ok || v
}

// SpOff: tắt sản phẩm kho chung Dezon ở cả hai nơi: máy chủ coi mọi dòng kho chung như mức "hidden".
func (s *DezonShare) SpOff() bool {
	return !s.SpAt("sanpham") && !s.SpAt("boc")
}

// ProjectShared: dự án code của công ty chính có được chia sẻ không.
func (s *DezonShare) ProjectShared(code string) bool {
	if s == nil {
		return false
	}
	switch s.Projects {
	case "all":
		return true
	case "selected":
		code = strings.TrimSpace(code)
		if code == "" {
			return false
		}
		for _, c := range s.ProjectCodes {
			if c == code {
				return true
			}
		}
	}
	return false
}

// Part: phần p có được xem không (nil-safe false).
func (s *DezonShare) Part(p string) bool {
	if s == nil {
		return false
	}
	return s.Parts[p]
}

// BrandLevel: mức của thương hiệu (so khớp không phân biệt hoa thường, cắt khoảng trắng); nil -> "price".
// Tên so khớp như access (nccNorm): NFC, gộp khoảng trắng, chữ thường; "" = sản phẩm chưa ghi thương hiệu.
func (s *DezonShare) BrandLevel(brand string) string {
	if s == nil {
		return "price"
	}
	k := brandKey(brand)
	for name, lv := range s.BrandLevels {
		if brandKey(name) == k {
			return lv
		}
	}
	if s.BrandDefault == "" {
		return "price"
	}
	return s.BrandDefault
}

func brandKey(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

// DezonShareReader: đọc cấu hình cho công ty của phiên (tenant.TenantID(ctx)). nil, nil = không có công ty chính, công ty của phiên
// là công ty chính, hoặc không có công ty (super chưa chọn). Gọi TRƯỚC khi đổi công ty trong ctx (đọc công ty hiện hành).
type DezonShareReader interface {
	ShareOf(ctx context.Context) (*DezonShare, error)
}
