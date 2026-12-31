package marketing

import (
	"slices"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Lead theo nguồn: xếp ô "Nguồn khách hàng" (gõ tự do) vào page hoặc dòng nguồn riêng rồi đếm theo tuần. Không trả chữ gốc của ô này.

// pageAlias: cách ghi khác của page có sẵn, ngoài tên page và "Facebook <tên page>".
var pageAlias = map[string][]string{
	"design": {"facebook design"},
	"kp":     {"kiến phong", "facebook kiến phong"},
	"smt":    {"smart cons", "facebook smart cons"},
	"hmc":    {"hm cons", "facebook hm cons"},
}

const (
	otherName = "Nguồn khác"
	adsSite   = "Ads Google Website"
)

// foldSrc: không phân biệt hoa thường, khoảng trắng thừa, chữ tổ hợp hay dựng sẵn (như srcFold của trang Kinh doanh).
func foldSrc(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

type leadRow struct {
	id, name, team string
	rank           int // thứ tự khi bằng số: page, kênh, nguồn khác
	weeks          []float64
	total, won     float64
}

type sourceMap struct {
	pages    map[string]*leadRow // chữ đã chuẩn hoá -> dòng page
	channels map[string]string   // tên hiện tại hoặc tên cũ -> tên kênh
	aliases  map[string][]string // tên kênh -> tên cũ
}

func newSourceMap(pages []*omap.Map, channels []contracts.LeadChannel) *sourceMap {
	m := &sourceMap{pages: map[string]*leadRow{}, channels: map[string]string{}, aliases: map[string][]string{}}
	for i, p := range pages {
		key, name := jsval.Str(p.Val("khoa")), jsval.Str(p.Val("ten"))
		row := &leadRow{id: key, name: name, team: jsval.Str(p.Val("nhom")), rank: i}
		for _, a := range append([]string{foldSrc(name), "facebook " + foldSrc(name)}, pageAlias[key]...) {
			if m.pages[a] == nil {
				m.pages[a] = row
			}
		}
	}
	// tên hiện tại của mọi kênh trước, rồi mới tới tên cũ (kênh mới trùng tên cũ của kênh khác nhận lead của mình)
	for _, c := range channels {
		m.channels[foldSrc(c.Name)] = c.Name
		m.aliases[c.Name] = c.Old
	}
	for _, c := range channels {
		for _, old := range c.Old {
			if k := foldSrc(old); m.channels[k] == "" {
				m.channels[k] = c.Name
			}
		}
	}
	return m
}

func (m *sourceMap) channel(name string) *leadRow {
	for _, n := range append([]string{name}, m.aliases[name]...) {
		if p := m.pages[foldSrc(n)]; p != nil {
			return p
		}
	}
	return &leadRow{id: "ch:" + name, name: name, rank: 1000}
}

// row: dòng nhận 1 lead có nguồn source.
func (m *sourceMap) row(source string) *leadRow {
	s := foldSrc(source)
	if name := m.channels[s]; name != "" {
		return m.channel(name)
	}
	if p := m.pages[s]; p != nil {
		return p
	}
	if s == foldSrc(adsSite) {
		return &leadRow{id: "ch:" + adsSite, name: adsSite, rank: 1000}
	}
	// "Zalo <trang>", "Hotline <trang>"
	for _, r := range []string{"Zalo", "Hotline"} {
		if x := foldSrc(r); s == x || strings.HasPrefix(s, x+" ") {
			if name := m.channels[x]; name != "" {
				return m.channel(name)
			}
			return &leadRow{id: "ch:" + r, name: r, rank: 1000}
		}
	}
	return &leadRow{id: "other", name: otherName, rank: 2000}
}

// weekOf: thứ 2 của tuần chứa ngày d.
func weekOf(d time.Time) string { return d.AddDate(0, 0, -(int(d.Weekday())+6)%7).Format(dayFmt) }

// leadsOut: {weeks, rows: [{id, name, team, weeks, total, won}], total, fromPages, top}. weeks = thứ 2 của mọi tuần trong kỳ; rows nhiều
// lead đứng trên; top = page nhiều lead nhất (bằng nhau: page đứng trước), không page nào có lead -> null.
func leadsOut(pages []*omap.Map, src *contracts.LeadSources, p period) *omap.Map {
	weeks, at := []any{}, map[string]int{}
	for d := p.from; !d.After(p.to); d = d.AddDate(0, 0, 1) {
		if w := weekOf(d); len(weeks) == 0 || weeks[len(weeks)-1] != w {
			at[w] = len(weeks)
			weeks = append(weeks, w)
		}
	}
	m := newSourceMap(pages, src.Channels)
	rows := map[string]*leadRow{}
	var total, fromPages float64
	for _, l := range src.Leads {
		day, err := time.ParseInLocation(dayFmt, l.Day, vn)
		if err != nil {
			continue
		}
		i, ok := at[weekOf(day)]
		if !ok {
			continue
		}
		x := m.row(l.Source)
		r := rows[x.id]
		if r == nil {
			r = x
			r.weeks = make([]float64, len(weeks))
			rows[x.id] = r
		}
		r.weeks[i]++
		r.total++
		total++
		if r.rank < 1000 {
			fromPages++
		}
		if l.Closed {
			r.won++
		}
	}
	list := make([]*leadRow, 0, len(rows))
	for _, r := range rows {
		list = append(list, r)
	}
	slices.SortFunc(list, func(a, b *leadRow) int {
		switch {
		case a.total != b.total:
			return int(b.total - a.total)
		case a.rank != b.rank:
			return a.rank - b.rank
		}
		return strings.Compare(a.name, b.name)
	})
	out, top := make([]any, len(list)), any(nil)
	for i, r := range list {
		n := make([]any, len(r.weeks))
		for j, v := range r.weeks {
			n[j] = v
		}
		out[i] = omap.Of("id", r.id, "name", r.name, "team", r.team, "weeks", n, "total", r.total, "won", r.won)
		if top == nil && r.rank < 1000 {
			top = omap.Of("id", r.id, "name", r.name, "total", r.total)
		}
	}
	return omap.Of("weeks", weeks, "rows", out, "total", total, "fromPages", fromPages, "top", top)
}
