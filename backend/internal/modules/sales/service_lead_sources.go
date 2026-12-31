package sales

import (
	"context"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Số lead theo nguồn cho tab Hiệu suất của Marketing (contracts.LeadCounter). Chỉ đọc.

var _ contracts.LeadCounter = (*Service)(nil)

// closedStages: "chốt" theo báo cáo Hiệu quả kênh, có bao-gia-thi-cong (khác wonStages).
var closedStages = set("chot-hd", "bao-gia-thi-cong", "thiet-ke", "thi-cong")

func (s *Service) LeadSources(ctx context.Context, from, to string) (*contracts.LeadSources, error) {
	rows, err := s.repo.LeadsCreated(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out := &contracts.LeadSources{Leads: make([]contracts.Lead, 0, len(rows))}
	for _, r := range rows {
		day, _ := ngayVN(r.Val("ngay_tao")).(string)
		out.Leads = append(out.Leads, contracts.Lead{Source: jsval.Str(r.Val("nguon")), Day: day,
			Closed: closedStages[jsval.Str(r.Val("giai_doan"))]})
	}
	row, err := s.repo.GetSetting(ctx, "mkAds")
	if err != nil || row == nil {
		return out, err
	}
	doc, _ := row.Val("gia_tri").(*omap.Map)
	old, _ := doc.Val("biDanh").(*omap.Map)
	names, _ := doc.Val("kenh").([]any)
	days, _ := doc.Val("ngay").([]any)
	for i, v := range names {
		c := contracts.LeadChannel{Name: jsval.Trim(jsval.Str(v))}
		if c.Name == "" {
			continue
		}
		was, _ := old.Val(c.Name).([]any)
		for _, w := range was {
			c.Old = append(c.Old, jsval.Str(w))
		}
		c.Spend = map[string]float64{}
		for _, x := range days {
			d, _ := x.(*omap.Map)
			if vals, _ := d.Val("v").([]any); i < len(vals) {
				if n, ok := vals[i].(float64); ok {
					c.Spend[jsval.Str(d.Val("d"))] += n
				}
			}
		}
		out.Channels = append(out.Channels, c)
	}
	return out, nil
}
