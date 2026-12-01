package estimates

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// Mục nhỏ của phân quyền (cấp 4, chỉ bản Go): tài khoản bị ẩn nhóm "pt" (giá nhà thầu Phần thô, contracts.SecureHidden) thì
// máy chủ không gửi dgnt (trả 0, giữ khoá) và bỏ dòng lịch sử đơn giá nhà thầu; lệnh ghi bỏ qua dgnt để giá đang lưu không bị
// đè; mục ptDgnt / ptDg của tab Danh sách sản phẩm chỉ bị bỏ quyền sửa mà đổi giá trị -> 403. Chưa nối Access / không bị bỏ
// gì = không chép, không đọc thêm database. Hàm lõi giữ nguyên.

// ptItems: khoá công tác -> mục của tab sanpham, nhãn, mục xem tương ứng ở tab import ("" = không có).
var ptItems = []struct{ key, item, nhan, nhap string }{
	{"dgnt", "ptDgnt", "Đơn giá (nhà thầu)", "ptGia"},
	{"dg", "ptDg", "Đơn giá", ""},
}

func (s *Service) itemDenied(ctx context.Context, a *actor.Actor, tab, item, action string) bool {
	return item != "" && contracts.ItemDenied(s.access, ctx, a, "qs", tab, item, action)
}

// anPT: giá nhà thầu bị ẩn với a. Lỗi đọc quyền trả ra cho nơi gọi báo lỗi, không coi là bị ẩn: gửi dgnt = 0 (đọc) hay bỏ dgnt
// (ghi) lúc đó làm tài khoản không bị ẩn gì mất giá.
func (s *Service) anPT(ctx context.Context, a *actor.Actor) (bool, error) {
	if s.access == nil || a == nil {
		return false, nil
	}
	return contracts.SecureHiddenErr(s.access, ctx, a, "qs", "pt")
}

// boDgnt: bỏ giá nhà thầu trong các object ctToObj vừa dựng (không dùng chung với ai nên sửa tại chỗ).
func boDgnt(rows []any) {
	for _, r := range rows {
		if m := jsval.AsMap(r); m.Has("dgnt") {
			m.Set("dgnt", 0.0)
		}
	}
}

// CtListFor: CtList theo quyền mục nhỏ của a.
func (s *Service) CtListFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	r, err := s.CtList(ctx)
	if err != nil {
		return nil, err
	}
	an, err := s.anPT(ctx, a)
	if err != nil {
		return nil, err
	}
	if an {
		boDgnt(r)
	}
	return r, nil
}

// CtGetHistoryFor: lịch sử không còn dòng đơn giá nhà thầu khi bị ẩn.
func (s *Service) CtGetHistoryFor(ctx context.Context, a *actor.Actor, id any) ([]any, error) {
	r, err := s.CtGetHistory(ctx, id)
	if err != nil {
		return nil, err
	}
	an, err := s.anPT(ctx, a)
	if err != nil {
		return nil, err
	}
	if !an {
		return r, nil
	}
	out := []any{}
	for _, h := range r {
		if f := jsval.AsMap(h).Val("field"); f != ctFieldLbl["don_gia_nha_thau"] && f != "don_gia_nha_thau" {
			out = append(out, h)
		}
	}
	return out, nil
}

func khongDuocSua(nhan string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền sửa " + nhan + " ở QS")
}

// suaPatch: lọc bản vá của CtUpdateGated (an = anPT của a). Giá bị ẩn -> bỏ khoá (giữ giá đang lưu); chỉ bị bỏ quyền sửa: đổi giá -> 403, gửi lại
// giá cũ (form gửi đủ ô) -> bỏ khoá.
func (s *Service) suaPatch(ctx context.Context, a *actor.Actor, id, patch any, an bool) (any, error) {
	pm := jsval.AsMap(patch)
	if s.access == nil || a == nil || pm == nil {
		return patch, nil
	}
	out := pm
	bo := func(k string) {
		if out == pm {
			out = pm.Clone()
		}
		out.Delete(k)
	}
	var cur *omap.Map
	for _, x := range ptItems {
		if !pm.Has(x.key) {
			continue
		}
		if x.key == "dgnt" && an || s.itemDenied(ctx, a, "sanpham", x.item, "view") {
			bo(x.key)
			continue
		}
		if !s.itemDenied(ctx, a, "sanpham", x.item, "edit") {
			continue
		}
		if cur == nil {
			var err error
			if cur, err = s.repo.GetCongTac(ctx, id); err != nil {
				return nil, err
			}
			if cur == nil { // không có công tác: để hàm lõi báo lỗi
				break
			}
		}
		col := "don_gia"
		if x.key == "dgnt" {
			col = "don_gia_nha_thau"
		}
		if qscore.N(pm.Val(x.key)) != qscore.N(cur.Val(col)) {
			return nil, khongDuocSua(x.nhan)
		}
		bo(x.key)
	}
	if out == pm {
		return patch, nil
	}
	return out, nil
}

// luuData: lọc dữ liệu thêm công tác của CtSaveGated (1 object hoặc mảng; mat = anPT của a). dgnt bị ẩn ở mọi tab mà tài khoản thêm được -> bỏ;
// chỉ bị bỏ quyền sửa ở Danh sách sản phẩm (và không có ô ở Nhập dữ liệu) mà gửi giá khác 0 -> 403. dg theo quyền thêm của tab.
func (s *Service) luuData(ctx context.Context, a *actor.Actor, data any, mat bool) (any, error) {
	if s.access == nil || a == nil {
		return data, nil
	}
	x := ptItems[0]
	spXem, spSua := s.itemDenied(ctx, a, "sanpham", x.item, "view"), s.itemDenied(ctx, a, "sanpham", x.item, "edit")
	nhXem := s.itemDenied(ctx, a, "import", x.nhap, "view")
	if !mat && !spXem && !spSua && !nhXem {
		return data, nil
	}
	sp, err := s.access.Can(ctx, a, "qs", "sanpham", "create")
	if err != nil {
		return nil, err
	}
	nhap, err := s.access.Can(ctx, a, "qs", "import", "create")
	if err != nil {
		return nil, err
	}
	biAn := mat || (sp || nhap) && (!sp || spXem) && (!nhap || nhXem)
	cam := !biAn && sp && spSua && !(nhap && !nhXem)
	if !biAn && !cam {
		return data, nil
	}
	loc := func(d any) (any, error) {
		m := jsval.AsMap(d)
		if !m.Has(x.key) {
			return d, nil
		}
		if cam {
			if qscore.N(m.Val(x.key)) != 0 {
				return nil, khongDuocSua(x.nhan)
			}
			return d, nil
		}
		m = m.Clone()
		m.Delete(x.key)
		return m, nil
	}
	arr, ok := data.([]any)
	if !ok {
		return loc(data)
	}
	out := make([]any, len(arr))
	for i, d := range arr {
		if out[i], err = loc(d); err != nil {
			return nil, err
		}
	}
	return out, nil
}
