package quotations

// Quyền theo người tạo trên Phần thô (chỉ bản Go). Bảng Phần thô nằm ở dữ liệu rời của dự án (module projects): dòng có công tác
// nguồn bị ẩn giá đã bị đặt 0 và mang "_an" (khoá bị ẩn), hạng mục diện tích bị ẩn đơn giá chung mang "_an":["up"].
//   - sheet "3.1 Phần thô": ô giá bị ẩn để trống (như bảng trong ứng dụng), không in 0;
//   - tờ bìa: mục LÁ 3.1 / 3 (giao diện cộng tổng Phần thô vào hai mục này) lấy tổng Phần thô thấy được hiện tại (bảng đã cắt);
//     mục sửa tay mà Phần thô có phần bị ẩn về 0 kèm "_an" (ownerCoverRows, cover_scope.go).
//     Không đọc được dữ liệu rời theo người xem (thiếu bộ đọc): đóng, hai mục này về 0.

import (
	"context"
	"math"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// projDataReader (projects, phần tuỳ chọn của contracts.ProjectReader): dữ liệu rời của dự án, bản đủ và bản cắt theo người xem.
type projDataReader interface {
	GetProjData(ctx context.Context, maDA any) (*omap.Map, error)
	GetProjDataFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error)
}

// ptAnCot: cột số của sheet 3.1 -> khoá "_an" làm ô trống (PT_AN_COT của giao diện; đơn giá in là đơn giá sau CK khách).
var ptAnCot = map[string][]string{"dgnt": {"dgnt"}, "ttnt": {"dgnt"}, "dg": {"dg", "ckKH"}, "tt": {"dg", "ckKH"}}

// ptAnCo: "_an" của x có khoá k.
func ptAnCo(x any, k string) bool {
	for _, v := range jsval.AsArray(prop(x, "_an")) {
		if jsval.S(v) == k {
			return true
		}
	}
	return false
}

// ptItAn: ô cột k của dòng Phần thô it bị ẩn theo người tạo.
func ptItAn(it any, k string) bool {
	for _, f := range ptAnCot[k] {
		if ptAnCo(it, f) {
			return true
		}
	}
	return false
}

// ownerCov: dữ liệu rời của dự án cho tờ bìa của người có luật theo người tạo (ownerCoverRows).
type ownerCov struct {
	tay           func(stt string) bool // mục sửa tay (bgCfg.tay của giao diện)
	ptFull, ptVis float64               // tổng Phần thô bản đủ / bản đã cắt theo người xem; khác nhau = có phần bị ẩn
}

// ownerCovOf: mục sửa tay + tổng Phần thô (pt = false: tờ bìa dựng từ mẫu, không gồm Phần thô). Thiếu bộ đọc dữ liệu rời: đóng,
// mọi mục coi như sửa tay và Phần thô coi như bị ẩn.
func (s *Service) ownerCovOf(ctx context.Context, a *actor.Actor, maDA any, pt bool) (ownerCov, error) {
	pr, ok := s.projects.(projDataReader)
	if !ok {
		oc := ownerCov{tay: func(string) bool { return true }}
		if pt {
			oc.ptFull = math.Inf(1)
		}
		return oc, nil
	}
	full, err := pr.GetProjData(ctx, maDA)
	if err != nil {
		return ownerCov{}, err
	}
	tay := jsval.GetPath(full, "bgCfg", "tay")
	oc := ownerCov{tay: func(st string) bool { return jsval.Truthy(jsval.Get(tay, st)) }}
	if !pt {
		return oc, nil
	}
	if oc.ptFull = ptTong(jsval.Get(full, "phanTho")); oc.ptFull == 0 {
		return oc, nil
	}
	cut, err := pr.GetProjDataFor(ctx, a, maDA)
	if err != nil {
		return ownerCov{}, err
	}
	oc.ptVis = ptTong(jsval.Get(cut, "phanTho"))
	return oc, nil
}

// ptCoverLeaf: mục stt là 3.1 / 3, là mục lá và không bị ẩn theo hạng mục (mục nhận tổng Phần thô).
func ptCoverLeaf(rows []any, stt string, catHid func(string) bool) bool {
	return (stt == "3.1" || stt == "3") && !catHid(stt) && coverLeaf(rows, stt)
}

// ptTong = ptGrand của projects (ptComputeAll(phanTho).grand của giao diện): tổng thành tiền bảng Phần thô.
func ptTong(v any) float64 {
	g := 0.0
	for _, x := range jsval.AsArray(v) {
		sec := jsval.AsMap(x)
		if sec == nil {
			continue
		}
		mode := jsval.S(sec.Val("mode"))
		sum, tt := 0.0, 0.0
		for _, y := range jsval.AsArray(sec.Val("items")) {
			it := jsval.AsMap(y)
			if it == nil {
				continue
			}
			var kl float64
			if mode == "area" || mode == "area0" || len(ptDims(it)) > 0 || qscore.N(it.Val("dt")) > 0 {
				kl = ptKlTu(it)
			} else {
				kl = qscore.N(it.Val("kl"))
			}
			sum += kl
			if mode == "item" {
				ck := jsval.Round(qscore.N(it.Val("dg")) * (1 - qscore.N(it.Val("ckKH"))/100))
				tt += jsval.Round(kl * ck)
			}
		}
		switch mode {
		case "area":
			tt = jsval.Round(sum * qscore.N(sec.Val("up")))
		case "area0", "none":
			tt = 0
		}
		g += tt
	}
	return g
}

// ptDims = ptDims_: kích thước dài / rộng / cao lớn hơn 0.
func ptDims(it *omap.Map) []float64 {
	var out []float64
	for _, f := range []string{"cd", "cr", "cc"} {
		if n := qscore.N(it.Val(f)); n > 0 {
			out = append(out, n)
		}
	}
	return out
}

// ptKlTu = ptKlTu_: khối lượng tự tính = (L x B x H hoặc diện tích) x hệ số (trống = 1).
func ptKlTu(it *omap.Map) float64 {
	base := qscore.N(it.Val("dt"))
	if d := ptDims(it); len(d) > 0 {
		base = 1
		for _, x := range d {
			base *= x
		}
	}
	hs := 1.0
	if h := it.Val("hs"); !jsval.IsNullish(h) && h != "" {
		hs = qscore.N(h)
	}
	return jsval.RoundTo(base*hs, 2)
}
