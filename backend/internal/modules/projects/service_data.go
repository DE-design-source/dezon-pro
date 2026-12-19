package projects

import (
	"context"
	"slices"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// daDataThieuBang = daDataThieuBang_ (S:1089-1092): chưa có bảng du_an_data.
func daDataThieuBang(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	return reDaData.MatchString(m) && reThieuBang.MatchString(m)
}

// daDataCamQuyen = daDataCamQuyen_ (S:1094-1097): bảng có nhưng chưa được cấp quyền.
func daDataCamQuyen(err error) bool {
	return err != nil && reDaDataQuyen.MatchString(err.Error())
}

// ctyKey = ctyKey_ (S:1101): "__cty:<công ty hoặc 0>".
func ctyKey(ctx context.Context) string {
	return "__cty:" + jsval.ToString(jsval.Or(tenant.TenantID(ctx), "0"))
}

// ctyID = ctyId_ (S:1102): công ty đang xem hoặc nil.
func ctyID(ctx context.Context) any { return jsval.Or(tenant.TenantID(ctx), nil) }

// GetProjData (S:1106-1120): cài đặt dùng chung công ty, rồi dữ liệu riêng của dự án đè lên.
func (s *Service) GetProjData(ctx context.Context, maDA any) (*omap.Map, error) {
	ma := jsval.Trim(jsval.S(maDA))
	out := omap.New()
	if ma == "" {
		return out, nil
	}
	cty, err := s.repo.ListCompanySettings(ctx, !jsval.Truthy(ctyID(ctx)))
	if err != nil {
		return nil, err
	}
	for _, r := range cty {
		out.Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	rows, err := s.repo.ListProjDataKV(ctx, ma)
	if err != nil {
		// chưa cài xong bảng -> coi như chưa có dữ liệu, app vẫn chạy
		if !daDataThieuBang(err) && !daDataCamQuyen(err) {
			return nil, err
		}
		rows = nil
	}
	for _, r := range rows {
		out.Set(jsval.S(r.Val("khoa")), r.Val("gia_tri"))
	}
	if ma == "__cty" { // logo / hồ sơ nhà cung cấp của công ty chính cho công ty dùng kho chung (dezon_ncc.go)
		if err := s.ghepNccDezon(ctx, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SetProjData (S:1122-1153): ghi 1 khoá dữ liệu của dự án, hoặc cài đặt dùng chung công ty khi maDA là "__cty".
// an (chỉ bản Go, tuỳ chọn): nhóm số bị ẩn lúc client đọc dữ liệu (khoá "_an" của GetProjDataFor).
func (s *Service) SetProjData(ctx context.Context, a *actor.Actor, maDA, khoa, giaTri any, an ...any) (*omap.Map, error) {
	ma, k := jsval.Trim(jsval.S(maDA)), jsval.Trim(jsval.S(khoa))
	if ma == "__cty" {
		ma = ctyKey(ctx) // dùng chung trong công ty -> tách theo công ty
	}
	if ma == "" || k == "" {
		return nil, apperr.New("Thiếu mã dự án hoặc khoá dữ liệu")
	}
	if !slices.Contains(projDataKeys, k) {
		return nil, apperr.New("Khoá dữ liệu không hợp lệ: " + k)
	}
	if jsval.IsUndefined(giaTri) {
		giaTri = nil
	}
	if k == kdOptKey { // N25: người bị giới hạn phạm vi khách không đọc / ghi đè được mục của khách khác (kdoptions_scope.go)
		v, err := s.kdScopeWrite(ctx, a, ma, giaTri)
		if err != nil {
			return nil, err
		}
		giaTri = v
	}
	// phân quyền mục nhỏ: số người ghi không thấy giữ theo bản đang lưu (item_scope.go)
	var claimed any
	if len(an) > 0 {
		claimed = an[0]
	}
	giaTri, skip, err := s.scopeBlob(ctx, a, ma, k, giaTri, claimed)
	if err != nil {
		return nil, err
	}
	if skip {
		return omap.Of("ok", true), nil
	}
	nguoiSua := ""
	if a != nil {
		nguoiSua = a.U
	}
	if ma == ctyKey(ctx) {
		cr := omap.Of("khoa", k, "gia_tri", giaTri, "cap_nhat", s.now(), "nguoi_sua", nguoiSua)
		// có công ty: tầng dữ liệu tự lọc / tự gắn công ty. Không có công ty: ghi dòng cong_ty_id NULL.
		kc := !jsval.Truthy(ctyID(ctx))
		loc := database.Eq("khoa", k)
		if kc {
			loc += "&cong_ty_id=is.null"
		}
		ghi := func(ctx context.Context) error {
			co, err := s.repo.FindCompanySetting(ctx, loc, kc)
			if err != nil {
				return err
			}
			if len(co) > 0 {
				return s.repo.UpdateCompanySetting(ctx, loc, cr, kc)
			}
			return s.repo.InsertCompanySetting(ctx, cr, kc)
		}
		// nccInfo / nccLogo của công ty con: thẻ tạo tay mới / đổi nội dung -> chờ Dezon Pro duyệt (supplier_reviews.go)
		hook, err := s.nccReviewHook(ctx, a, k)
		if err != nil {
			return nil, err
		}
		if hook == nil {
			err = ghi(ctx)
		} else {
			err = s.tx(ctx, func(ctx context.Context) error { return hook.run(ctx, giaTri, ghi) })
		}
		if err != nil {
			return nil, err
		}
		if hook != nil {
			hook.notify(ctx)
		}
		return omap.Of("ok", true), nil
	}
	row := omap.Of("ma_da", ma, "khoa", k, "gia_tri", giaTri, "cap_nhat", s.now(), "nguoi_sua", nguoiSua,
		"cong_ty_id", ctyID(ctx))
	if err := s.upsertProjData(ctx, ma, k, row); err != nil {
		if apperr.KhongCoCha(err) {
			// bản nháp đã bị xoá / không thuộc công ty đang xem: bỏ qua, không tạo dòng mồ côi
			return omap.Of("ok", true), nil
		}
		if daDataThieuBang(err) {
			return nil, apperr.New("Chưa có bảng du_an_data. " + apperr.HDMig)
		}
		if daDataCamQuyen(err) {
			return nil, apperr.New(daDataHD)
		}
		return nil, err
	}
	return omap.Of("ok", true), nil
}

// upsertProjData: đọc trước rồi sửa hoặc thêm (S:1143-1145), không nguyên tử như bên Node.
func (s *Service) upsertProjData(ctx context.Context, ma, k string, row *omap.Map) error {
	cu, err := s.repo.FindProjData(ctx, ma, k)
	if err != nil {
		return err
	}
	if len(cu) > 0 {
		return s.repo.UpdateProjData(ctx, ma, k, row)
	}
	return s.repo.InsertProjData(ctx, row)
}
