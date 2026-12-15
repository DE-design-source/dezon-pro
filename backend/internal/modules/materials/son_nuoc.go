package materials

import (
	"context"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Sơn nước chỉ còn một bộ thông số, ngành son2 (migration 0089 đã bỏ ngành son khỏi products). Ngành son chỉ còn ở giao diện
// cũ, file đã tải và ở hàm đoán NganhCua; đổi sang son2 ngay tại cửa vào (route REST, nơi module khác gọi lưu sản phẩm) để không
// sinh lại sản phẩm ngành cũ. Hàm lõi và cổng cũ /api/:fn (giao diện không dùng) giữ như bản Node (testdata/unit.json).
const (
	nganhSonCu  = "son"
	nganhSonMoi = "son2"
)

// sonNuocSP: thân lưu sản phẩm mới (nhãn -> giá trị); ngành trống thì xét theo hạng mục.
func sonNuocSP(data any) any {
	if m := jsval.AsMap(data); m != nil && categories.NganhCua(m.Val(nhanNganh), m.Val(nhanHangMuc)) == nganhSonCu {
		m.Set(nhanNganh, nganhSonMoi)
	}
	return data
}

// sonNuocSua: thân sửa sản phẩm; chỉ đổi khi có gửi ngành.
func sonNuocSua(data any) any {
	if m := jsval.AsMap(data); m != nil && trimS(m.Val(nhanNganh)) == nganhSonCu {
		m.Set(nhanNganh, nganhSonMoi)
	}
	return data
}

// sonNuocNhap: các dòng nhập hàng loạt ({ten, hangMuc, _nganh, _raw: nhãn -> giá trị}).
// Chọn ngành như ImportCommit: _nganh không có bộ thông số (trống, "den", lạ) thì bỏ qua, xét ngành và hạng mục trong file.
func sonNuocNhap(products any) any {
	for _, v := range jsval.AsArray(products) {
		p := jsval.AsMap(v)
		if p == nil {
			continue
		}
		ng, hm := p.Val("_nganh"), p.Val("hangMuc")
		boQua := categories.SpecNganh(trimS(ng)) == nil
		if boQua {
			ng = nil
		}
		if raw := jsval.AsMap(p.Val("_raw")); raw != nil {
			if boQua {
				ng = raw.Val(nhanNganh)
			}
			if trimS(raw.Val(nhanHangMuc)) != "" {
				hm = raw.Val(nhanHangMuc)
			}
		}
		if categories.NganhCua(ng, hm) == nganhSonCu {
			p.Set("_nganh", nganhSonMoi)
		}
	}
	return products
}

// luuSonNuoc: Service cho module khác lưu sản phẩm, đã qua sonNuocSP.
type luuSonNuoc struct{ *Service }

// Saver: ProductSaver nối cho module khác (MODULE WIRING).
func (s *Service) Saver() contracts.ProductSaver { return luuSonNuoc{s} }

func (l luuSonNuoc) SaveDbProduct(ctx context.Context, a *actor.Actor, data *omap.Map, opts *omap.Map) (*omap.Map, error) {
	sonNuocSP(data)
	return l.Service.SaveDbProduct(ctx, a, data, opts)
}
