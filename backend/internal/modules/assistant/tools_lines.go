package assistant

// Công cụ lineSummary: tóm tắt bóc tách 1 dự án (luật chung ở đầu tools.go).

import (
	"context"
	"sort"
	"strings"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// ───────────── lineSummary ─────────────

// coverName: mã cây hạng mục -> tên (tờ bìa).
var coverName = func() map[string]string {
	m := make(map[string]string, len(qscore.CoverTemplate))
	for _, r := range qscore.CoverTemplate {
		m[r[0]] = r[1]
	}
	return m
}()

// groupOf: hạng mục dài nhất của tờ bìa chứa mã nhom; không có thì chính nhom.
func groupOf(nhom string) (string, string) {
	for c := nhom; c != ""; {
		if n, ok := coverName[c]; ok {
			return c, n
		}
		i := strings.LastIndex(c, ".")
		if i < 0 {
			break
		}
		c = c[:i]
	}
	return nhom, ""
}

type agg struct {
	key, name string
	n         int
	ban       float64
}

func sortAgg(m map[string]*agg, byBan bool) []*agg {
	out := make([]*agg, 0, len(m))
	for _, a := range m {
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if byBan && out[i].ban != out[j].ban {
			return out[i].ban > out[j].ban
		}
		if out[i].n != out[j].n {
			return out[i].n > out[j].n
		}
		return out[i].key < out[j].key
	})
	return out
}

// anLineKeys: giá bán của dòng bị ẩn theo người tạo.
var anLineKeys = []string{"donGia", "donGiaBan", "thanhTienBan", "lnPct"}

// ptLineKeys: nhóm giá vốn của dòng thêm từ công tác (donGiaVon = giá nhà thầu), bỏ khi người hỏi bị ẩn nhóm "pt".
var ptLineKeys = []string{"donGiaVon", "chietKhau", "lnPct", "thanhTienVon"}

// fromCt: dòng có nguồn công tác (extra.ctId).
func fromCt(l *omap.Map) bool {
	return jsval.S(jsval.AsMap(l.Val("extra")).Val("ctId")) != ""
}

func (s *Service) toolLineSummary(ctx context.Context, t *turn, args map[string]any) (any, error) {
	tab := ""
	if contains(bocTabs, t.tab) {
		if ok, err := canTab(ctx, t, t.tab); err != nil {
			return nil, err
		} else if ok {
			tab = t.tab
		}
	}
	if tab == "" {
		for _, cand := range bocTabs {
			if ok, err := canTab(ctx, t, cand); err != nil {
				return nil, err
			} else if ok {
				tab = cand
				break
			}
		}
	}
	if tab == "" || s.lines == nil {
		return errRes("Bạn không có quyền xem tab Bóc tách"), nil
	}
	code := argStr(args, "projectCode")
	if code == "" {
		return errRes("Thiếu mã dự án"), nil
	}
	if s.projects != nil {
		p, err := s.projects.GetProjectFor(ctx, t.a, code)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return errRes("Không tìm thấy dự án " + code), nil
		}
	}
	rows, err := s.lines.GetLinesFor(ctx, t.a, code)
	if err != nil {
		return nil, err
	}
	// quyền theo hạng mục của tab đang xem (chỉ boc / chiphi / export có CatRules)
	cr, err := costCat(ctx, t)
	if err != nil {
		return nil, err
	}
	h := t.hid
	show := struct{ donGia, tien, giaVon, ln, ck, ckKhach, ttVon, tongVon bool }{
		donGia:  !s.denied(ctx, t, tab, "donGia"),
		tien:    !s.denied(ctx, t, tab, "thanhTien"),
		giaVon:  !h.gia && !s.denied(ctx, t, tab, "giaNCC"),
		ln:      !h.gia && !s.denied(ctx, t, tab, "lnPct"),
		ck:      !h.von && !h.gia && !s.denied(ctx, t, tab, "chietKhau"), // % CK + thành tiền vốn suy ra giá NCC
		ckKhach: !s.denied(ctx, t, tab, "ckKhach"),
		ttVon:   !h.von && !s.denied(ctx, t, tab, "giaDaiLy"),
	}
	show.tongVon = !h.von && !s.denied(ctx, t, tab, "kpiLoiNhuan")

	nhom, ncc, ws := argStr(args, "nhom"), qscore.Normalize(argStr(args, "ncc")), words(argStr(args, "q"))
	limit := argInt(args, "limit", 15, 0, 30)
	var (
		soDong, anGia  int
		sumBan, sumVon float64
		byHM           = map[string]*agg{}
		byNcc          = map[string]*agg{}
		dong           = []any{}
	)
	for _, r := range rows {
		l := jsval.AsMap(r)
		if l == nil {
			continue
		}
		ln := jsval.S(l.Val("nhom"))
		if nhom != "" && !qscore.InCode(ln, nhom) {
			continue
		}
		if cr != nil && bocCatTabs[tab] && cr.Hidden(tab, ln) {
			continue
		}
		if ncc != "" && !strings.Contains(qscore.Normalize(l.Val("ncc")), ncc) {
			continue
		}
		if !matchAll(ws, hayOf(l, "ten", "maSP", "thuongHieu", "khuVuc", "ncc", "ghiChu")) {
			continue
		}
		soDong++
		an := anSet(l)
		hidLine := an != nil
		ptLine := h.pt && fromCt(l)
		ban, banOK := num(l.Val("thanhTienBan"))
		von, vonOK := num(l.Val("thanhTienVon"))
		counted := !hidLine && !ptLine && (!show.tien || banOK) && (!show.tongVon || vonOK)
		if counted {
			if show.tien {
				sumBan += ban
			}
			if show.tongVon {
				sumVon += von
			}
		} else {
			anGia++
		}
		gk, gn := groupOf(ln)
		g := byHM[gk]
		if g == nil {
			g = &agg{key: gk, name: gn}
			byHM[gk] = g
		}
		nk := strings.TrimSpace(jsval.S(l.Val("ncc")))
		nc := byNcc[nk]
		if nc == nil {
			nc = &agg{key: nk}
			byNcc[nk] = nc
		}
		g.n++
		nc.n++
		if counted && show.tien {
			g.ban += ban
			nc.ban += ban
		}
		if len(dong) >= limit {
			continue
		}
		o := omap.New()
		copyStr(o, l, "lineId")
		putNum(o, "stt", l.Val("stt"))
		copyStr(o, l, "nhom", "tang", "khuVuc", "maSP", "ten", "thuongHieu", "ncc", "dvt")
		putNum(o, "soLuong", l.Val("soLuong"))
		put := func(on bool, k string) {
			v, ok := l.Get(k)
			if !ok {
				return
			}
			if !on || an[k] || (hidLine && contains(anLineKeys, k)) || (ptLine && contains(ptLineKeys, k)) || v == "" {
				o.Set(k, hidden()) // bị ẩn theo nhóm / mục / người tạo / hạng mục: không gửi số
				return
			}
			putNum(o, k, v)
		}
		put(show.donGia, "donGiaBan")
		put(show.ckKhach, "ckKhach")
		put(show.donGia, "donGia")
		put(show.giaVon, "donGiaVon")
		put(show.ck, "chietKhau")
		put(show.ln, "lnPct")
		put(show.tien, "thanhTienBan")
		put(show.ttVon, "thanhTienVon")
		copyStr(o, l, "trangThai", "ghiChu")
		dong = append(dong, o)
	}

	out := omap.Of("maDA", code, "soDong", float64(soDong))
	if nhom != "" || ncc != "" || len(ws) > 0 {
		out.Set("boLoc", omap.Of("nhom", nhom, "ncc", argStr(args, "ncc"), "q", argStr(args, "q")))
	}
	if show.tien {
		out.Set("tongTienBan", jsval.Round(sumBan))
	} else {
		out.Set("tongTienBan", hidden())
	}
	if show.tongVon {
		out.Set("tongVon", jsval.Round(sumVon))
	} else {
		out.Set("tongVon", hidden())
	}
	if show.tongVon && show.tien {
		out.Set("loiNhuan", jsval.Round(sumBan-sumVon))
	} else {
		out.Set("loiNhuan", hidden()) // thiếu vốn hoặc giá bán: không gửi lãi (bán + lãi suy ra vốn)
	}
	hm := []any{}
	for _, g := range sortAgg(byHM, show.tien) {
		o := omap.Of("nhom", g.key, "hangMuc", g.name, "soDong", float64(g.n))
		if show.tien {
			o.Set("tienBan", jsval.Round(g.ban))
		}
		hm = append(hm, o)
	}
	nl := []any{}
	for _, g := range sortAgg(byNcc, show.tien) {
		if len(nl) >= topNcc {
			break
		}
		o := omap.Of("ncc", clean(g.key, maxStr), "soDong", float64(g.n))
		if show.tien {
			o.Set("tienBan", jsval.Round(g.ban))
		}
		nl = append(nl, o)
	}
	anq := []any{}
	if h.von {
		anq = append(anq, "von")
	}
	if h.gia {
		anq = append(anq, "giaNCC")
	}
	if h.pt {
		anq = append(anq, "pt")
	}
	out.Set("theoHangMuc", hm)
	out.Set("theoNcc", nl)
	out.Set("dong", dong)
	out.Set("dongAnGia", float64(anGia))
	out.Set("anTheoQuyen", anq)
	out.Set("truncated", soDong > len(dong) && limit > 0)
	return fit(out, "dong", "theoNcc", "theoHangMuc"), nil
}

func contains(xs []string, k string) bool {
	for _, x := range xs {
		if x == k {
			return true
		}
	}
	return false
}
