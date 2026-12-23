package projects

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhà cung cấp của dự án cho phiếu thêm nhà cung cấp (N68): takeoff đọc tên đang có khi nhận phiếu và thêm tên khi Super / Dev duyệt.
// ctx là ngữ cảnh công ty sở hữu dự án (takeoff dựng), nên đọc / ghi thẳng kho dữ liệu rời, không qua kiểm chia sẻ của người xem.

var _ contracts.ProjectSupplierWriter = (*Service)(nil)

const nccThemKey = "nccThem"

// nccKhoa: khoá so trùng tên nhà cung cấp: viết thường, gọn khoảng trắng.
func nccKhoa(ten string) string { return strings.ToLower(strings.Join(strings.Fields(ten), " ")) }

// projectLocker: kho khoá được dòng du_an tới hết transaction (pgRepo); kho giả không cài thì đọc thường.
type projectLocker interface {
	LockProject(ctx context.Context, ma string) (*omap.Map, error)
}

// nccOf: mảng của khoá k trong các dòng {khoa, gia_tri} của dự án.
func nccOf(rows []*omap.Map, k string) []any {
	for _, r := range rows {
		if jsval.S(r.Val("khoa")) == k {
			return jsval.AsArray(r.Val("gia_tri"))
		}
	}
	return nil
}

// ProjectSupplierNames: tên ở nccThem rồi nccDezon của dự án maDA (bỏ rỗng, không lặp hoa thường).
func (s *Service) ProjectSupplierNames(ctx context.Context, maDA any) ([]string, error) {
	ma := jsval.Trim(jsval.S(maDA))
	out := []string{}
	if ma == "" {
		return out, nil
	}
	rows, err := s.repo.ListProjDataKV(ctx, ma)
	if err != nil {
		if daDataThieuBang(err) || daDataCamQuyen(err) {
			return out, nil
		}
		return nil, err
	}
	seen := map[string]bool{}
	for _, k := range []string{nccThemKey, "nccDezon"} {
		for _, x := range nccOf(rows, k) {
			ten := strings.TrimSpace(jsval.S(jsval.Get(x, "ten")))
			if ten == "" || seen[nccKhoa(ten)] {
				continue
			}
			seen[nccKhoa(ten)] = true
			out = append(out, ten)
		}
	}
	return out, nil
}

// AddProjectSupplier: thêm {ten, at} vào cuối nccThem của dự án maDA; tên đã có trong nccThem hoặc nccDezon thì thôi.
func (s *Service) AddProjectSupplier(ctx context.Context, maDA any, ten string) error {
	ma, ten := jsval.Trim(jsval.S(maDA)), strings.TrimSpace(ten)
	if ma == "" || ma == "__cty" {
		return apperr.NotFound(apperr.DAMat)
	}
	if ten == "" {
		return apperr.BadRequest("Nhập tên nhà cung cấp")
	}
	err := s.tx(ctx, func(ctx context.Context) error {
		// khoá dòng dự án: hai lần duyệt cùng lúc không ghi đè nhau, không chen với xoá dự án
		var p *omap.Map
		if lk, ok := s.repo.(projectLocker); ok {
			r, err := lk.LockProject(ctx, ma)
			if err != nil {
				return err
			}
			p = r
		} else {
			rows, err := s.repo.FindProject(ctx, ma)
			if err != nil {
				return err
			}
			if len(rows) > 0 {
				p = rows[0]
			}
		}
		if p == nil {
			return apperr.NotFound(apperr.DAMat)
		}
		rows, err := s.repo.ListProjDataKV(ctx, ma)
		if err != nil {
			return err
		}
		for _, x := range nccOf(rows, "nccDezon") {
			if nccKhoa(jsval.S(jsval.Get(x, "ten"))) == nccKhoa(ten) {
				return nil
			}
		}
		cu := nccOf(rows, nccThemKey)
		list := make([]any, 0, len(cu)+1)
		for _, x := range cu {
			if nccKhoa(jsval.S(jsval.Get(x, "ten"))) == nccKhoa(ten) {
				return nil
			}
			list = append(list, omap.DeepClone(x))
		}
		list = append(list, omap.Of("ten", ten, "at", s.now()))
		row := omap.Of("ma_da", ma, "khoa", nccThemKey, "gia_tri", list, "cap_nhat", s.now(), "nguoi_sua", actorUser(ctx),
			"cong_ty_id", ctyID(ctx))
		return s.upsertProjData(ctx, ma, nccThemKey, row)
	})
	if err != nil {
		if apperr.KhongCoCha(err) {
			return apperr.NotFound(apperr.DAMat)
		}
		if daDataThieuBang(err) {
			return apperr.New("Chưa có bảng du_an_data. " + apperr.HDMig)
		}
		if daDataCamQuyen(err) {
			return apperr.New(daDataHD)
		}
		return err
	}
	return nil
}
