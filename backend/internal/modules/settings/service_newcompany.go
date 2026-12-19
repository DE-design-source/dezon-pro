package settings

import (
	"context"
	"math"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var _ contracts.NewCompanyDefaulter = (*Service)(nil)

// NewCompanyPkg: gói công ty mới cho hạng mục loai, đọc từ mục newCompany
// {tinhNang, gioiHanUser, dungSpDezon?, chiaSe?, theoLoai: {<loai>: {tinhNang, gioiHanUser, quyen?, dungSpDezon?, chiaSe?}}}.
// dungSpDezon (boolean) / chiaSe (dạng thân PUT dezon-share): từng khoá, theoLoai[loai] có thì lấy, không thì gốc, không có = nil.
// theoLoai[loai] có tinhNang hoặc gioiHanUser thì lấy hai khoá đó từ đó, không thì từ gốc; trần quyền: chỉ theoLoai[loai].quyen
// (không có = không đặt trần, quyền theo gói tính năng; khoá quyen ở gốc - trần quyền chung đã bỏ - không còn tác dụng). Chưa có bảng / chưa đặt -> gói rỗng, nil. Bảng system_settings không theo công ty.
func (s *Service) NewCompanyPkg(ctx context.Context, loai string) (contracts.NewCompanyPkg, error) {
	rows, err := s.repo.ListSettings(ctx)
	if err != nil {
		if thieuBang(err) {
			return contracts.NewCompanyPkg{}, nil
		}
		return contracts.NewCompanyPkg{}, err
	}
	var goc *omap.Map
	for _, r := range rows {
		if jsval.S(r.Val("khoa")) == secNewCompany {
			goc = jsval.AsMap(r.Val("gia_tri"))
			break
		}
	}
	if goc == nil {
		return contracts.NewCompanyPkg{}, nil
	}
	nguon := goc
	var theoLoai *omap.Map
	if m := jsval.AsMap(goc.Val("theoLoai")); m != nil && loai != "" {
		theoLoai = jsval.AsMap(m.Val(loai))
	}
	// chỉ có quyen (trần quyền riêng) thì chưa phải gói riêng: tính năng / giới hạn lấy gói chung (khớp platformUtil.isPkg)
	if theoLoai != nil && (!jsval.IsNullish(theoLoai.Val("tinhNang")) || !jsval.IsNullish(theoLoai.Val("gioiHanUser"))) {
		nguon = theoLoai
	}
	pkg := contracts.NewCompanyPkg{
		TinhNang:    tinhNangList(nguon.Val("tinhNang")),
		GioiHanUser: gioiHan(nguon.Val("gioiHanUser")),
	}
	if theoLoai != nil && jsval.IsObject(theoLoai.Val("quyen")) {
		pkg.Quyen = theoLoai.Val("quyen")
	}
	// kho SP Dezon / chia sẻ dữ liệu Dezon: từng khoá riêng, theoLoai[loai] trước rồi gốc; sai kiểu = chưa đặt
	for _, m := range []*omap.Map{theoLoai, goc} {
		if m == nil {
			continue
		}
		if b, ok := m.Val("dungSpDezon").(bool); ok && pkg.DungSpDezon == nil {
			pkg.DungSpDezon = &b
		}
		if cs, ok := m.Val("chiaSe").(*omap.Map); ok && pkg.ChiaSe == nil {
			pkg.ChiaSe = cs
		}
	}
	return pkg, nil
}

// GetDefaultsFor: GetDefaults cho người gọi a. Không phải super thì bỏ khoá chiaSe (gốc và từng theoLoai[loai]) của newCompany:
// trong đó có mã dự án và tên thương hiệu của công ty chính, GET mở cho mọi tài khoản đã đăng nhập; chỉ super cần (Quản trị Dezon Pro, tạo công ty).
func (s *Service) GetDefaultsFor(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	out, err := s.GetDefaults(ctx)
	if err != nil || out == nil || a.IsSuper() {
		return out, err
	}
	if nc := jsval.AsMap(out.Val(secNewCompany)); nc != nil {
		v := withoutKey(nc, "chiaSe")
		if tl := jsval.AsMap(v.Val("theoLoai")); tl != nil {
			t2 := omap.New()
			for _, loai := range tl.Keys() {
				if m := jsval.AsMap(tl.Val(loai)); m != nil {
					t2.Set(loai, withoutKey(m, "chiaSe"))
				} else {
					t2.Set(loai, tl.Val(loai))
				}
			}
			v.Set("theoLoai", t2)
		}
		out.Set(secNewCompany, v)
	}
	return out, nil
}

// withoutKey: bản sao nông của m bỏ khoá k (không sửa m).
func withoutKey(m *omap.Map, k string) *omap.Map {
	v := m.Clone()
	v.Delete(k)
	return v
}

// checkNewCompany: kiểm khoá dungSpDezon (boolean) và chiaSe (cùng luật PUT dezon-share, qua access) ở gốc và từng theoLoai[loai].
// null / thiếu = chưa đặt. Khoá khác giữ như cũ (đọc thì bỏ qua giá trị sai kiểu).
func (s *Service) checkNewCompany(v *omap.Map) error {
	if err := s.checkNewCompanyPart(v, ""); err != nil {
		return err
	}
	theoLoai := jsval.AsMap(v.Val("theoLoai"))
	if theoLoai == nil {
		return nil
	}
	for _, loai := range theoLoai.Keys() {
		if m := jsval.AsMap(theoLoai.Val(loai)); m != nil {
			if err := s.checkNewCompanyPart(m, loai); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) checkNewCompanyPart(m *omap.Map, loai string) error {
	noi := ""
	if loai != "" {
		noi = " của hạng mục " + loai
	}
	if x := m.Val("dungSpDezon"); !jsval.IsNullish(x) {
		if _, ok := x.(bool); !ok {
			return apperr.BadRequest("Dùng kho SP Dezon" + noi + " phải là true hoặc false")
		}
	}
	x := m.Val("chiaSe")
	if jsval.IsNullish(x) {
		return nil
	}
	if _, ok := x.(*omap.Map); !ok {
		return apperr.BadRequest("Chia sẻ Dezon" + noi + " phải là object")
	}
	if s.shareCheck != nil {
		if err := s.shareCheck.CheckDezonShare(x); err != nil {
			return apperr.BadRequest("Chia sẻ Dezon" + noi + ": " + apperr.Message(err))
		}
	}
	return nil
}

// tinhNangList: chỉ giữ phần tử chuỗi khác rỗng.
func tinhNangList(v any) []string {
	var out []string
	for _, x := range jsval.AsArray(v) {
		if sv, ok := x.(string); ok && jsval.Trim(sv) != "" {
			out = append(out, sv)
		}
	}
	return out
}

// gioiHan: làm tròn; không phải số hoặc <= 0 -> 0.
func gioiHan(v any) int {
	if jsval.IsNullish(v) {
		return 0
	}
	n := jsval.Round(jsval.ToNumber(v))
	if math.IsNaN(n) || n <= 0 {
		return 0
	}
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int(n)
}
