package materials

import (
	"context"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Mức thương hiệu của kho chung Dezon theo công ty nhận (contracts.DezonShare, access: bảng dezon_shares): chỉ áp cho dòng kho
// chung (spChung), sản phẩm của chính công ty không bị ảnh hưởng. hidden = bỏ dòng; view = ẩn mọi giá như mức "Thấy, không giá"
// theo tài khoản (catSP: số -> 0, chuỗi -> "", khoá cuối "_an" liệt kê khoá đã ẩn); price = giữ nguyên. Áp SAU bản nhớ danh
// mục: s.cache luôn giữ bản đủ giá, bản đã ẩn giá nhớ riêng ở s.shareVis theo công ty. Hai bản nhớ dùng chung cho mọi tài khoản của
// công ty nên KHÔNG được chứa kết quả đã lọc: phần theo tài khoản (OwnNcc) tính lại ở mỗi lượt gọi.
// Nơi hiện sản phẩm kho chung (SpNoi, migration 0098): tắt cả hai nơi (SpOff) = mọi dòng kho chung coi như hidden ở mọi đường đọc;
// tắt một nơi = máy chủ vẫn gửi, giao diện lọc ở nơi đó (GET /api/v1/dezon-share/mine). Mức theo nơi (BrandNoi, migration 0099):
// máy chủ áp mức cao nhất của các nơi, kể cả tab Nhà cung cấp khi đặt riêng (ProductLevelOf), giao diện cắt tiếp theo mức của từng nơi.
// Sản phẩm ghi nhà cung cấp được chỉ định cho tài khoản đang gọi (OwnNcc, migration 0104) luôn ở mức price, kể cả khi thương hiệu Ẩn
// hoặc tắt cả hai nơi.

// giaChiaSe: mục giá bị ẩn ở mức view (như brandGia của access).
var giaChiaSe = map[string]bool{"gia_ban_le": true, "ck_dai_ly_pct": true, "giaDaiLy": true, "gia_ban_bo_nguon": true}

// shareOf: cấu hình chia sẻ Dezon của công ty và người trong ctx (gọi TRƯỚC mọi việc khác của hàm đọc); nil = không giới hạn.
func (s *Service) shareOf(ctx context.Context) (*contracts.DezonShare, error) {
	if s.share == nil {
		return nil, nil
	}
	return s.share.ShareOf(ctx)
}

// coGioiHanTH: có thương hiệu nào dưới mức price không (kể cả tắt sản phẩm Dezon ở mọi nơi, mức theo nơi sanpham / boc).
func coGioiHanTH(sh *contracts.DezonShare) bool {
	if sh == nil {
		return false
	}
	if sh.SpOff() {
		return true
	}
	if sh.BrandDefault != "" && sh.BrandDefault != "price" {
		return true
	}
	for _, lv := range sh.BrandLevels {
		if lv != "price" {
			return true
		}
	}
	for _, noi := range []string{"sanpham", "boc"} {
		pl, ok := sh.BrandNoi[noi]
		if !ok {
			continue
		}
		if pl.Default != "" && pl.Default != "price" {
			return true
		}
		for _, lv := range pl.Levels {
			if lv != "price" {
				return true
			}
		}
	}
	return false
}

// capChiaSe: danh mục đã áp mức thương hiệu cho dòng kho chung. Không đổi gì -> trả CHÍNH list; có -> slice mới, dòng mức view
// là bản sao đã ẩn giá (list và phần tử của list không bị sửa).
func (s *Service) capChiaSe(ctx context.Context, sh *contracts.DezonShare, list []any) []any {
	if !coGioiHanTH(sh) {
		return list
	}
	k := ckey(ctx)
	s.mu.Lock()
	nho := s.shareVis[k]
	s.mu.Unlock()
	var out []any
	var moi map[*omap.Map]*omap.Map
	doi := false
	for i, p := range list {
		m := jsval.AsMap(p)
		lv := "price"
		if m != nil && m.Val("spChung") == true {
			lv = sh.ProductLevelOf(jsval.S(m.Val("thuongHieu")), jsval.S(m.Val("ncc")))
		}
		if lv == "price" {
			if doi {
				out = append(out, p)
			}
			continue
		}
		if !doi {
			out, doi = append(make([]any, 0, len(list)), list[:i]...), true
		}
		if lv == "hidden" {
			continue
		}
		c := nho[m]
		if c == nil {
			c = catSP(m, giaChiaSe)
			if moi == nil {
				moi = map[*omap.Map]*omap.Map{}
			}
			moi[m] = c
		}
		out = append(out, c)
	}
	if moi != nil { // map đã đưa vào s.shareVis chỉ đọc: chép rồi thay
		m := make(map[*omap.Map]*omap.Map, len(nho)+len(moi))
		for a, b := range nho {
			m[a] = b
		}
		for a, b := range moi {
			m[a] = b
		}
		s.mu.Lock()
		if s.shareVis == nil {
			s.shareVis = map[string]map[*omap.Map]*omap.Map{}
		}
		s.shareVis[k] = m
		s.mu.Unlock()
	}
	if !doi {
		return list
	}
	return out
}

// dongChung: dòng thô db_san_pham r không thuộc công ty trong ctx (kho chung Dezon sau locKhoThay).
func dongChung(ctx context.Context, r *omap.Map) bool {
	t := tenant.TenantID(ctx)
	return jsval.Truthy(t) && jsval.ToString(r.Val("cong_ty_id")) != jsval.ToString(t)
}

// mucDongChung: mức của dòng thô r với công ty nhận (theo thương hiệu và nhà cung cấp); dòng của chính công ty -> price.
func mucDongChung(ctx context.Context, sh *contracts.DezonShare, r *omap.Map) string {
	if sh == nil || !dongChung(ctx, r) {
		return "price"
	}
	return sh.ProductLevelOf(jsval.S(r.Val("thuong_hieu")), jsval.S(r.Val("nha_cung_cap")))
}
