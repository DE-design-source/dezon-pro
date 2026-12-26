package marketing

import (
	"testing"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func leadPages() []*omap.Map {
	var out []*omap.Map
	for _, p := range [][3]string{{"decox", "Decox", "BRANDS"}, {"hmc", "HMcons", "THAU"}, {"vt", "Vua Thầu", "THAU"}, {"zz", "ZZ Trang", "BRANDS"}} {
		out = append(out, omap.Of("khoa", p[0], "ten", p[1], "nhom", p[2]))
	}
	return out
}

func TestXepNguonLead(t *testing.T) {
	m := newSourceMap(leadPages(), []contracts.LeadChannel{
		{Name: "Facebook HM Cons"},
		{Name: "Fanpage Decox mới", Old: []string{"Facebook Decox"}},
		{Name: "TikTok", Old: []string{"Tiktok cũ"}},
		{Name: "Zalo OA", Old: []string{"Zalo"}},
	})
	for source, want := range map[string]string{
		"HM Cons": "HMcons", "  facebook   hm cons ": "HMcons", "HMCONS": "HMcons",
		"Fanpage Decox mới": "Decox", "Facebook Decox": "Decox",
		"Facebook Vua Thầu": "Vua Thầu", "Facebook ZZ Trang": "ZZ Trang",
		"TikTok": "TikTok", "tiktok cũ": "TikTok",
		"Zalo Decox": "Zalo OA", "Zalo": "Zalo OA", "Hotline": "Hotline", "hotline HMC": "Hotline",
		"Ads Google Website": adsSite, "Anh Hưng CEO": otherName, "": otherName, "Zalopay": otherName,
		norm.NFD.String("Facebook Vua Thầu"): "Vua Thầu", // chữ tổ hợp (dán từ macOS)
	} {
		if got := m.row(source).name; got != want {
			t.Errorf("%q -> %q, muốn %q", source, got, want)
		}
	}
}

func TestLeadTheoTuan(t *testing.T) {
	// 2026-12-02 là thứ 4, kỳ 8 tuần
	p, err := parsePeriod("2026-12-02", "2027-01-19")
	if err != nil {
		t.Fatal(err)
	}
	r := leadsOut(leadPages(), &contracts.LeadSources{Leads: []contracts.Lead{
		{Source: "HM Cons", Day: "2026-12-02"}, {Source: "HM Cons", Day: "2026-12-07", Closed: true},
		{Source: "Decox", Day: "2027-01-19"}, {Source: "Decox", Day: "2026-12-06"},
		{Source: "Hotline", Day: "2026-12-08"}, {Source: "Hotline", Day: "2026-12-09"}, {Source: "Hotline", Day: "2026-12-10"},
		{Source: "Anh Hưng CEO", Day: "2026-12-10"},
	}}, p)
	weeks := r.Val("weeks").([]any)
	if len(weeks) != 8 || weeks[0] != "2026-11-30" || weeks[7] != "2027-01-18" {
		t.Fatalf("tuần: %v", weeks)
	}
	rows := jsval.AsArray(r.Val("rows"))
	var names []string
	for _, x := range rows {
		names = append(names, jsval.Str(jsval.AsMap(x).Val("name")))
	}
	if len(names) != 4 || names[0] != "Hotline" || names[1] != "Decox" || names[2] != "HMcons" || names[3] != otherName {
		t.Fatalf("thứ tự: %v", names)
	}
	want(t, "HMcons", jsval.AsMap(rows[2]), "total", 2.0, "won", 1.0, "team", "THAU")
	if w := jsval.AsMap(rows[2]).Val("weeks").([]any); w[0] != 1.0 || w[1] != 1.0 {
		t.Errorf("HMcons theo tuần: %v", w)
	}
	want(t, "tổng", r, "total", 8.0, "fromPages", 4.0)
	// bằng số: page đứng trước trong danh sách; Hotline nhiều hơn nhưng không phải page
	want(t, "page đầu", jsval.AsMap(r.Val("top")), "name", "Decox", "total", 2.0)

	empty := leadsOut(leadPages(), &contracts.LeadSources{}, p)
	if empty.Val("top") != nil || len(jsval.AsArray(empty.Val("rows"))) != 0 {
		t.Errorf("không lead: %v", empty)
	}
}
