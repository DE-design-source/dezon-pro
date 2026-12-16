package projects

// Danh sách dự án cho tài khoản nhà cung cấp (phiếu IT #118, migration 0093):
//   - mặc định chỉ dự án của nhà cung cấp (duAnThay: tự tạo, có dòng bóc tách của NCC đã mở, hoặc NCC đã mở gắn với dự án trên dezon.vn);
//   - GET /api/v1/project-suggestions: các dự án khác (không chờ duyệt) dạng tóm tắt chỉ đọc, không dòng / giá, để nhà cung cấp tìm thêm;
//   - dự án do tài khoản nhà cung cấp tạo (hoặc sao chép) mang cho_duyet = true: chỉ người tạo (trong các tài khoản nhà cung cấp) và
//     nhân sự công ty thấy, tới khi người duyệt (admin / super / quyền da_duyet, không phải tài khoản nhà cung cấp) bấm Duyệt
//     (POST /api/v1/projects/:id/approve). Tài khoản khác: hành vi không đổi, dự án chờ duyệt có thêm khoá choDuyet: true.

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	msgDuyetDAKhongQuyen = "Chỉ nhân sự Dezon (admin / người có quyền duyệt dự án) mới duyệt được dự án nhà cung cấp tạo"
	msgDuyetDAKhongCo    = "Không tìm thấy dự án"
)

// laTaiKhoanNcc: a là tài khoản nhà cung cấp (cờ tai_khoan_ncc, migration 0084).
func (s *Service) laTaiKhoanNcc(ctx context.Context, a *actor.Actor) (bool, error) {
	if s.access == nil || a == nil || a.IsAdmin() {
		return false, nil
	}
	r, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil || r == nil {
		return false, err
	}
	x, ok := r.(supplierAccounter)
	return ok && x.SupplierAccount(), nil
}

// choDuyetKhiTao: dự án tạo bởi người trong ctx phải chờ duyệt (tài khoản nhà cung cấp).
func (s *Service) choDuyetKhiTao(ctx context.Context) (bool, error) {
	return s.laTaiKhoanNcc(ctx, actor.From(ctx))
}

// moTheoDezon: thêm vào mo dự án có nhà cung cấp / thương hiệu (nccDezon[].ten, spDezon[].thuongHieu) thuộc NCC người xem đã mở.
// Chưa có bảng dữ liệu rời: bỏ qua như GetProjData.
func (s *Service) moTheoDezon(ctx context.Context, h rowHider, mo map[string]bool) error {
	rows, err := s.repo.ListAllProjData(ctx, []string{"nccDezon", "spDezon"})
	if err != nil {
		if daDataThieuBang(err) || daDataCamQuyen(err) {
			return nil
		}
		return err
	}
	for _, r := range rows {
		ma := jsval.S(r.Val("ma_da"))
		if mo[ma] {
			continue
		}
		key := "ten"
		if jsval.S(r.Val("khoa")) == "spDezon" {
			key = "thuongHieu"
		}
		for _, x := range jsval.AsArray(r.Val("gia_tri")) {
			if ten := jsval.Trim(jsval.S(jsval.Get(x, key))); ten != "" && !h.HidesRow(contracts.OwnerKey("", ten)) {
				mo[ma] = true
				break
			}
		}
	}
	return nil
}

// baoDuAnChoDuyet: báo người duyệt có dự án nhà cung cấp vừa tạo đang chờ duyệt.
func (s *Service) baoDuAnChoDuyet(ctx context.Context, row *omap.Map) {
	a := actor.From(ctx)
	if a == nil {
		return
	}
	ten := jsval.S(row.Val("ten_du_an"))
	s.notifyNguoiDuyet(ctx, a, "project_pending", "Dự án nhà cung cấp chờ duyệt", a.U+" (nhà cung cấp) tạo dự án "+ten+" - chờ duyệt", row.Val("ma_da"))
}

// ApproveSupplierProject: POST /projects/:id/approve - người duyệt (không phải tài khoản nhà cung cấp) duyệt dự án chờ duyệt -> dự án
// (projToObj). Dự án đã duyệt / không chờ duyệt: trả nguyên.
func (s *Service) ApproveSupplierProject(ctx context.Context, a *actor.Actor, maDA string) (*omap.Map, error) {
	ok, err := s.CanApproveEdit(ctx, a)
	if err != nil {
		return nil, err
	}
	if ok {
		if ncc, err := s.laTaiKhoanNcc(ctx, a); err != nil {
			return nil, err
		} else if ncc {
			ok = false
		}
	}
	if !ok {
		return nil, apperr.Forbidden(msgDuyetDAKhongQuyen)
	}
	rows, err := s.repo.FindProject(ctx, maDA)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || rows[0] == nil {
		return nil, apperr.NotFound(msgDuyetDAKhongCo)
	}
	if rows[0].Val("cho_duyet") != true {
		return projToObj(rows[0]), nil
	}
	up, err := s.repo.UpdateProject(ctx, maDA, omap.Of("cho_duyet", false, "nguoi_duyet", strings.TrimSpace(a.U), "ngay_duyet", s.now()))
	if err != nil {
		return nil, apperr.ColErr(err)
	}
	if len(up) == 0 || up[0] == nil {
		return nil, apperr.NotFound(msgDuyetDAKhongCo)
	}
	logger.Info("dự án", "duyệt dự án nhà cung cấp tạo:", maDA, "bởi", a.U)
	return projToObj(up[0]), nil
}

// khuVuc: đoạn cuối của địa chỉ (như kv_ của Danh sách dự án) - gợi ý không lộ địa chỉ đầy đủ của khách.
func khuVuc(diaChi string) string {
	parts := strings.Split(diaChi, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		if t := strings.TrimSpace(parts[i]); t != "" {
			return t
		}
	}
	return ""
}

// SuggestedProjects: GET /project-suggestions -> {supplierAccount, projects: [{maDA, ten, trangThai, loaiHinh, nenTang, phanKhuc,
// khuVuc, quyMo, tongDT, kienTrucSu, studio, namHoanThien, linkDezon, ngayTao, anh}]}: dự án công ty KHÔNG thuộc danh sách của tài
// khoản nhà cung cấp, không chờ duyệt. Không có dòng bóc tách, giá hay nhà cung cấp khác. Tài khoản khác: supplierAccount = false, [].
func (s *Service) SuggestedProjects(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	ncc, err := s.laTaiKhoanNcc(ctx, a)
	if err != nil {
		return nil, err
	}
	if !ncc {
		return omap.Of("supplierAccount", false, "projects", []any{}), nil
	}
	rows, err := s.repo.ListProjects(ctx)
	if err != nil {
		return nil, err
	}
	mo, limited, err := s.duAnThayTu(ctx, a, func(context.Context) ([]*omap.Map, error) { return rows, nil })
	if err != nil {
		return nil, err
	}
	if !limited {
		return omap.Of("supplierAccount", true, "projects", []any{}), nil
	}
	anh := map[string]string{}
	if ds, err := s.repo.ListAllProjData(ctx, []string{"anhDuAn"}); err == nil {
		for _, r := range ds {
			p := omap.New()
			statBrief(p, omap.Of("anhDuAn", r.Val("gia_tri")))
			if u := jsval.S(p.Val("anh")); u != "" {
				anh[jsval.S(r.Val("ma_da"))] = u
			}
		}
	} else if !daDataThieuBang(err) && !daDataCamQuyen(err) {
		return nil, err
	}
	out := []any{}
	for _, r := range rows {
		ma := jsval.S(r.Val("ma_da"))
		if ma == "" || mo[ma] || r.Val("cho_duyet") == true {
			continue
		}
		out = append(out, omap.Of("maDA", ma, "ten", jsval.S(r.Val("ten_du_an")), "trangThai", jsval.S(r.Val("trang_thai")),
			"loaiHinh", jsval.S(r.Val("loai_hinh")), "nenTang", jsval.S(r.Val("nen_tang")), "phanKhuc", jsval.S(r.Val("phan_khuc")),
			"khuVuc", khuVuc(jsval.S(r.Val("dia_chi"))), "quyMo", jsval.S(r.Val("quy_mo")), "tongDT", jsval.S(r.Val("tong_dt")),
			"kienTrucSu", jsval.S(r.Val("kien_truc_su")), "studio", jsval.S(r.Val("studio")), "namHoanThien", jsval.S(r.Val("nam_hoan_thien")),
			"linkDezon", jsval.S(r.Val("link_dezon")), "ngayTao", jsval.S(r.Val("ngay_tao")), "anh", anh[ma]))
	}
	return omap.Of("supplierAccount", true, "projects", out), nil
}
