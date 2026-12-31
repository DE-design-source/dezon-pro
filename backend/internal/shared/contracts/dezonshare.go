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
	Unset        bool              // công ty chưa ai cấu hình chia sẻ và loại công ty không có trần: "none" chỉ là mặc định, không phải bị tắt
	ProjectCodes []string          // khi Projects = "selected"
	Parts        map[string]bool   // gia, von, khach, boc, anh, taiLieu
	BrandDefault string            // "hidden" | "view" | "price"
	BrandLevels  map[string]string // thương hiệu -> mức
	SpNoi        map[string]bool   // nơi hiện sản phẩm kho chung Dezon: "sanpham" (Danh sách sản phẩm), "boc" (danh mục Bóc tách)
	// BrandNoi: mức thương hiệu riêng theo nơi (migration 0099): "ncc" (tab Nhà cung cấp), "sanpham", "boc". Thiếu nơi = theo
	// BrandDefault / BrandLevels chung.
	BrandNoi map[string]PlaceLevels
	// ProjectDash: dự án Dezon hiện cả ở Bảng điều khiển (migration 0101); false = chỉ ở Danh sách dự án.
	ProjectDash bool
	// OwnNcc: tên nhà cung cấp ghi trên sản phẩm kho công ty chính được CHỈ ĐỊNH cho TÀI KHOẢN đang gọi (bảng user_dezon_suppliers,
	// migration 0104, N62); super đang xem như công ty, Mod, ctx không có người (job): hợp mọi tài khoản của công ty. Kết quả đã áp
	// OwnNcc không được nhớ theo công ty. Sản phẩm của các tên này luôn ở mức "price" tại mọi nơi, không theo trần / mức thương hiệu /
	// nơi tắt. Rỗng = không chỉ định.
	OwnNcc []string
	// OwnNccBrands: thương hiệu được chỉ định của từng nhà cung cấp trong OwnNcc (N65, cột user_dezon_suppliers.supplier_brands): khoá =
	// tên nhà cung cấp, so như OwnNcc; nhà cung cấp không có khoá hoặc danh sách rỗng = mọi thương hiệu của nhà cung cấp đó. Sản phẩm
	// không ghi thương hiệu của nhà cung cấp có giới hạn thì không thuộc phần được chỉ định.
	OwnNccBrands map[string][]string
	// OwnBrands: thương hiệu có trên các sản phẩm đó; chỉ để hiện tên, logo, hồ sơ, bảng màu. KHÔNG dùng để lọc sản phẩm: cùng
	// thương hiệu có thể còn hàng của nhà cung cấp khác.
	OwnBrands []string
	// Ncc: công ty là loại nhà cung cấp (chỉ định theo từng tài khoản): tài khoản chưa được chỉ định cũng phải chịu mức Ẩn ở những nơi
	// công ty loại khác được miễn (bảng màu sơn), không thì đồng nghiệp thấy nhiều hơn người được chỉ định.
	Ncc bool
	// Peer: DỰ ÁN CHUNG (N63, projects/shared_peer.go): dự án của công ty KHÁC (không phải công ty chính) đã được Dezon Pro duyệt lên
	// Danh sách dự án; MainID là công ty sở hữu. Chỉ tên, ảnh, khu vực, sản phẩm, nhà cung cấp: nơi đọc phải bỏ thêm giá, ghi chú, dữ
	// liệu tự do mà Parts không nói tới. Chỉ có ở cấu hình SharedProject trả về, ShareOf không bao giờ đặt.
	Peer bool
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

// ProductLevel: mức máy chủ áp cho dòng kho chung của thương hiệu brand (GET /products dùng chung cho Danh sách sản phẩm,
// Bóc tách và tab Nhà cung cấp) = mức cao nhất của các nơi; giao diện tự cắt tiếp theo từng nơi. Nơi "ncc" chỉ tính khi có cấu hình
// riêng (BrandNoi): chưa đặt thì như trước, tắt cả hai nơi kia là không gửi dòng nào.
func (s *DezonShare) ProductLevel(brand string) string {
	if s == nil {
		return "price"
	}
	lv := maxLevel(s.LevelAt("sanpham", brand), s.LevelAt("boc", brand))
	if _, ok := s.BrandNoi["ncc"]; ok {
		lv = maxLevel(lv, s.LevelAt("ncc", brand))
	}
	return lv
}

// OwnProduct: nhà cung cấp ncc có trong phần được chỉ định cho người gọi không (mọi thương hiệu hoặc chỉ một số, so tên như
// BrandLevel). Quyết định cho MỘT sản phẩm phải dùng OwnProductOf.
func (s *DezonShare) OwnProduct(ncc string) bool {
	return s != nil && hasKey(s.OwnNcc, ncc)
}

// OwnProductOf: sản phẩm kho chung (thương hiệu brand, nhà cung cấp ncc) thuộc phần được chỉ định cho người gọi: ncc có trong OwnNcc
// và nhà cung cấp đó không giới hạn thương hiệu (OwnNccBrands) hoặc brand nằm trong danh sách.
func (s *DezonShare) OwnProductOf(brand, ncc string) bool {
	if !s.OwnProduct(ncc) {
		return false
	}
	k := brandKey(ncc)
	for name, list := range s.OwnNccBrands {
		if brandKey(name) == k && len(list) > 0 {
			return hasKey(list, brand)
		}
	}
	return true
}

// OwnBrand: brand là thương hiệu của phần được chỉ định: được hiện tên, logo, hồ sơ, bảng màu. Có trong OwnBrands, hoặc trùng tên
// một nhà cung cấp trong OwnNcc mà nhà cung cấp đó không giới hạn thương hiệu hoặc giới hạn có brand (= OwnProductOf(brand, brand)):
// nhà cung cấp "Lyk" chỉ được giới hạn ["Laman"] thì thương hiệu "Lyk" không thuộc phần chỉ định.
func (s *DezonShare) OwnBrand(brand string) bool {
	return s != nil && (hasKey(s.OwnBrands, brand) || s.OwnProductOf(brand, brand))
}

// LevelAtOf: mức của MỘT SẢN PHẨM kho chung (thương hiệu brand, nhà cung cấp ncc) ở nơi place: phần được chỉ định -> "price",
// còn lại như LevelAt.
func (s *DezonShare) LevelAtOf(place, brand, ncc string) string {
	if s.OwnProductOf(brand, ncc) {
		return "price"
	}
	return s.LevelAt(place, brand)
}

// ProductLevelOf: như ProductLevel nhưng cho một sản phẩm cụ thể (tính cả phần được chỉ định). Lọc sản phẩm phải dùng hàm này.
func (s *DezonShare) ProductLevelOf(brand, ncc string) string {
	if s.OwnProductOf(brand, ncc) {
		return "price"
	}
	return s.ProductLevel(brand)
}

func hasKey(list []string, name string) bool {
	k := brandKey(name)
	if k == "" {
		return false
	}
	for _, n := range list {
		if brandKey(n) == k {
			return true
		}
	}
	return false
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

// DezonShareReader: đọc cấu hình cho công ty của phiên (tenant.TenantID(ctx)), riêng OwnNcc / OwnBrands theo người trong ctx. nil, nil = không có công ty chính, công ty của phiên
// là công ty chính, hoặc không có công ty (super chưa chọn). Gọi TRƯỚC khi đổi công ty trong ctx (đọc công ty hiện hành).
type DezonShareReader interface {
	ShareOf(ctx context.Context) (*DezonShare, error)
}
