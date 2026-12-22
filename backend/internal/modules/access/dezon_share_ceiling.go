package access

import "qspro-backend/internal/shared/contracts"

// capShare: cấu hình hiệu lực = cấu hình riêng c của công ty, cắt bởi trần t (chia sẻ mặc định của loại công ty).
// Từng công ty chỉ hẹp hơn trần: dự án giao, phần / nơi / hiện ở Bảng điều khiển AND, mức thương hiệu lấy thấp hơn. Mức theo nơi (brandNoi): khi t hoặc c có,
// mỗi nơi lấy thấp hơn giữa mức hiệu lực của hai bên ở nơi đó (nơi chưa đặt = mức chung của bên đó), kết quả đặt đủ mọi nơi.
// Không sửa t, c.
func capShare(t, c shareCfg) shareCfg {
	out := shareCfg{
		parts:  andFlags(t.parts, c.parts),
		brands: capBrands(t.brands, c.brands),
		noi:    andFlags(t.noi, c.noi),
		dash:   t.dash && c.dash,
	}
	if len(t.byNoi) > 0 || len(c.byNoi) > 0 {
		out.byNoi = make(map[string]brandRow, len(contracts.DezonPlaces))
		for _, p := range contracts.DezonPlaces {
			out.byNoi[p] = capBrands(t.placeRow(p), c.placeRow(p))
		}
	}
	out.mode, out.codes = capProjects(t, c)
	return out
}

func capProjects(t, c shareCfg) (string, []string) {
	switch {
	case t.mode == "none" || c.mode == "none":
		return "none", []string{}
	case t.mode == "all":
		return c.mode, append([]string{}, c.codes...)
	case c.mode == "all":
		return "selected", append([]string{}, t.codes...)
	}
	in := make(map[string]bool, len(t.codes))
	for _, x := range t.codes {
		in[x] = true
	}
	codes := []string{}
	for _, x := range c.codes {
		if in[x] {
			codes = append(codes, x)
		}
	}
	return "selected", codes
}

// andFlags: từng khoá có ở một trong hai bên; khoá thiếu tính là false.
func andFlags(t, c map[string]bool) map[string]bool {
	out := make(map[string]bool, len(c))
	for k, v := range c {
		out[k] = v && t[k]
	}
	for k := range t {
		if _, ok := c[k]; !ok {
			out[k] = false
		}
	}
	return out
}

func minLevel(a, b level) level {
	if a < b {
		return a
	}
	return b
}

// capBrands: def thấp hơn; tên có mức riêng ở t hoặc c (so bằng nccNorm, giữ cách viết của c trước) lấy mức thấp hơn của hai bên.
func capBrands(t, c brandRow) brandRow {
	seen := map[string]bool{}
	var entries []brandEntry
	for _, list := range [][]brandEntry{c.list, t.list} {
		for _, e := range list {
			k := nccNorm(e.name)
			if seen[k] {
				continue
			}
			seen[k] = true
			entries = append(entries, brandEntry{e.name, minLevel(t.of(e.name), c.of(e.name))})
		}
	}
	out := newBrandRow(minLevel(t.def, c.def), entries)
	out.has = t.has || c.has
	return out
}
