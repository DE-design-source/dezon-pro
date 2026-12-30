package projects

import (
	"context"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Logo / hồ sơ nhà cung cấp của công ty chính (Dezon) cho công ty dùng kho sản phẩm chung (cong_ty.dung_sp_dezon, không phải
// công ty chính - như spChungID của materials): getProjData('__cty') ghép nccLogo / nccInfo của công ty chính vào bản của công ty.
// Mục của chính công ty thắng (so tên thương hiệu không phân biệt hoa thường / khoảng trắng); thương hiệu mức "hidden" ở nơi "ncc"
// theo cấu hình chia sẻ (contracts.DezonShare.LevelAt, thiếu nơi = mức chung) bị bỏ, kể cả thẻ tạo tay (taoTay), trừ
// thương hiệu / nhà cung cấp của phần được chỉ định cho tài khoản đang gọi (DezonShare.OwnBrand). Chỉ đọc: SetProjData vẫn ghi vào công ty của phiên.

// dzNccKeys: khoá cài đặt công ty được ghép từ công ty chính.
var dzNccKeys = []string{"nccLogo", "nccInfo"}

// ntkChung: khoá CHỈ ĐỌC thêm vào getProjData('__cty') -> trường lấy từ ntkInfo của công ty chính (ảnh đại diện KTS / logo studio,
// khu vực hoạt động), dạng {studio: {tên: giá trị}, kts: {...}}. Không gửi trường nào khác của hồ sơ (liên hệ, ghi chú...).
var ntkChung = [][2]string{{"ntkAnh", "anh"}, {"ntkKhuVuc", "khuVuc"}}

// ntkTruongOf: gom trường f theo loại + tên từ mảng hồ sơ ntkInfo; không hồ sơ nào có -> nil.
func ntkTruongOf(info any, f string) *omap.Map {
	var out *omap.Map
	for _, x := range jsval.AsArray(info) {
		h := jsval.AsMap(x)
		if h == nil {
			continue
		}
		loai, ten, v := jsval.S(h.Val("loai")), jsval.Trim(jsval.S(h.Val("ten"))), jsval.Trim(jsval.S(h.Val(f)))
		if (loai != "studio" && loai != "kts") || ten == "" || v == "" {
			continue
		}
		if out == nil {
			out = omap.Of("studio", omap.New(), "kts", omap.New())
		}
		jsval.AsMap(out.Val(loai)).Set(ten, v)
	}
	return out
}

// dzNccRepo: đọc thêm cho phần ghép (cài trên pgRepo; kho giả trong test cài khi cần).
type dzNccRepo interface {
	// CompanyDungSpDezon: cờ dung_sp_dezon của công ty id.
	CompanyDungSpDezon(ctx context.Context, id any) (bool, error)
	// MainCompanyNccSettings: các khoá keys trong cai_dat_cong_ty của công ty chính mainID.
	MainCompanyNccSettings(ctx context.Context, mainID any, keys []string) ([]*omap.Map, error)
}

func (r *pgRepo) CompanyDungSpDezon(ctx context.Context, id any) (bool, error) {
	// NoScope: bảng công ty không lọc theo công ty; điều kiện id tường minh
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,dung_sp_dezon", Filter: database.Eq("id", id), Limit: 1, NoScope: true})
	if err != nil || len(rows) == 0 {
		return false, err
	}
	return rows[0].Val("dung_sp_dezon") == true, nil
}

func (r *pgRepo) MainCompanyNccSettings(ctx context.Context, mainID any, keys []string) ([]*omap.Map, error) {
	// NoScope: đọc cài đặt của công ty chính (khác công ty đang đăng nhập) cho kho chung; lọc tường minh theo cong_ty_id
	loc := database.Eq("cong_ty_id", mainID) + "&khoa=in.(" + strings.Join(keys, ",") + ")"
	return r.db.Select(ctx, "cai_dat_cong_ty", database.SelectOpt{Select: "khoa,gia_tri", Filter: loc, Limit: len(keys), NoScope: true})
}

// nccTen: tên thương hiệu đã chuẩn hoá để so (NFC, gộp khoảng trắng, chữ thường).
func nccTen(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

// ghepNccDezon: ghép nccLogo / nccInfo của công ty chính vào out (kết quả getProjData('__cty')). Không có công ty chính, công ty
// của phiên là công ty chính, chưa chọn công ty, hoặc công ty không dùng kho chung -> không đổi gì.
func (s *Service) ghepNccDezon(ctx context.Context, out *omap.Map) error {
	if s.share == nil {
		return nil
	}
	sh, err := s.share.ShareOf(ctx) // công ty hiện hành, trước mọi việc khác
	if err != nil || sh == nil || !jsval.Truthy(sh.MainID) {
		return err
	}
	repo, ok := s.repo.(dzNccRepo)
	t := tenant.TenantID(ctx)
	if !ok || !jsval.Truthy(t) || jsval.ToString(t) == jsval.ToString(sh.MainID) {
		return nil
	}
	dung, err := repo.CompanyDungSpDezon(ctx, t)
	if err != nil || !dung {
		return err
	}
	rows, err := repo.MainCompanyNccSettings(ctx, sh.MainID, append([]string{"ntkInfo"}, dzNccKeys...))
	if err != nil {
		return err
	}
	for _, k := range dzNccKeys {
		var dz *omap.Map
		for _, r := range rows {
			if jsval.S(r.Val("khoa")) == k {
				dz = jsval.AsMap(r.Val("gia_tri"))
			}
		}
		if dz == nil || dz.Len() == 0 {
			continue
		}
		cu, _ := out.Get(k)
		own := jsval.AsMap(cu)
		if !jsval.IsNullish(cu) && own == nil { // giá trị lạ của công ty: giữ nguyên, không ghép
			continue
		}
		co := map[string]bool{}
		if own != nil {
			for _, b := range own.Keys() {
				co[nccTen(b)] = true
			}
		}
		var moi *omap.Map
		for _, b := range dz.Keys() {
			n := nccTen(b)
			if n == "" || co[n] || (sh.LevelAt("ncc", b) == "hidden" && !sh.OwnBrand(b)) {
				continue
			}
			if moi == nil {
				if own != nil {
					moi = own.Clone()
				} else {
					moi = omap.New()
				}
			}
			moi.Set(b, dz.Val(b))
			co[n] = true
		}
		if moi != nil {
			out.Set(k, moi)
		}
	}
	for _, r := range rows {
		if jsval.S(r.Val("khoa")) == "ntkInfo" {
			for _, k := range ntkChung {
				if v := ntkTruongOf(r.Val("gia_tri"), k[1]); v != nil {
					out.Set(k[0], v)
				}
			}
		}
	}
	return nil
}

// boNccDezon: giá trị nccLogo / nccInfo công ty sắp lưu (SetProjDataFor, '__cty') bỏ các mục chép nguyên từ công ty chính - giao
// diện đọc bản đã ghép (ghepNccDezon) rồi lưu cả object. Mục bị bỏ: thương hiệu công ty chưa có trong bản đang lưu và giá trị giống
// hệt mục của công ty chính (mục đã sửa thì thành của công ty). Không bỏ thì đổi mức thương hiệu về "hidden" sau đó vẫn còn thấy.
func (s *Service) boNccDezon(ctx context.Context, k string, giaTri any) (any, error) {
	v := jsval.AsMap(giaTri)
	if s.share == nil || v == nil || v.Len() == 0 {
		return giaTri, nil
	}
	sh, err := s.share.ShareOf(ctx)
	if err != nil || sh == nil || !jsval.Truthy(sh.MainID) {
		return giaTri, err
	}
	repo, ok := s.repo.(dzNccRepo)
	t := tenant.TenantID(ctx)
	if !ok || !jsval.Truthy(t) || jsval.ToString(t) == jsval.ToString(sh.MainID) {
		return giaTri, nil
	}
	if dung, err := repo.CompanyDungSpDezon(ctx, t); err != nil || !dung {
		return giaTri, err
	}
	rows, err := repo.MainCompanyNccSettings(ctx, sh.MainID, []string{k})
	if err != nil {
		return nil, err
	}
	dz := map[string]string{} // tên chuẩn -> JSON mục của công ty chính
	for _, r := range rows {
		if jsval.S(r.Val("khoa")) != k {
			continue
		}
		if m := jsval.AsMap(r.Val("gia_tri")); m != nil {
			for _, b := range m.Keys() {
				if js, err := omap.Marshal(m.Val(b)); err == nil {
					dz[nccTen(b)] = string(js)
				}
			}
		}
	}
	if len(dz) == 0 {
		return giaTri, nil
	}
	cur, err := s.repo.ListCompanySettingKeys(ctx, []string{k}, false) // t có thật: tầng dữ liệu lọc theo công ty
	if err != nil {
		return nil, err
	}
	co := map[string]bool{}
	for _, r := range cur {
		if m := jsval.AsMap(r.Val("gia_tri")); m != nil && jsval.S(r.Val("khoa")) == k {
			for _, b := range m.Keys() {
				co[nccTen(b)] = true
			}
		}
	}
	var out *omap.Map
	for _, b := range v.Keys() {
		n := nccTen(b)
		js, err := omap.Marshal(v.Val(b))
		if co[n] || err != nil || dz[n] == "" || dz[n] != string(js) {
			continue
		}
		if out == nil {
			out = v.Clone()
		}
		out.Delete(b)
	}
	if out == nil {
		return giaTri, nil
	}
	return out, nil
}
