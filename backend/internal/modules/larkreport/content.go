package larkreport

import (
	"context"
	"slices"
	"time"
)

// contentWeek: mục "Báo giá khởi tạo trong tuần" luôn lấy 7 ngày kết thúc ở to, không theo lần gửi trước.
const contentWeek = 7 * 24 * time.Hour

// contentFetch: khoá nội dung -> hàm đọc của ContentRepo.
func contentFetch(c ContentRepo, key string) func(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	switch key {
	case KeyDuAnMoi:
		return c.NewProjects
	case KeyDuAnCapNhat:
		return c.UpdatedProjects
	case KeySpMoi:
		return c.NewProducts
	case KeySpCapNhat:
		return c.UpdatedProducts
	case KeyNccMoi:
		return c.NewSuppliers
	case KeyBaoGiaTuan:
		return c.WeekQuotations
	}
	return nil
}

// buildReport: gom nội dung 1 lần gửi của kênh trong [from, to). Chỉ các mục kênh đã chọn, theo thứ tự ContentKeys.
func (s *Service) buildReport(ctx context.Context, ch *Channel, from, to time.Time) (*Report, error) {
	name, err := s.repo.CompanyName(ctx, ch.CompanyID)
	if err != nil {
		return nil, err
	}
	rep := &Report{CompanyName: name, ChannelName: ch.Name, From: from, To: to, Sections: []Section{}}
	for _, key := range ContentKeys {
		if !slices.Contains(ch.Contents, key) {
			continue
		}
		fetch := contentFetch(s.content, key)
		f := from
		if key == KeyBaoGiaTuan {
			f = to.Add(-contentWeek)
		}
		items, n, err := fetch(ctx, ch.CompanyID, f, to)
		if err != nil {
			return nil, err
		}
		if len(items) > maxItemsSection {
			items = items[:maxItemsSection]
		}
		if n < len(items) {
			n = len(items)
		}
		if items == nil {
			items = []Item{}
		}
		rep.Sections = append(rep.Sections, Section{Key: key, Label: ContentLabel[key], Count: n, Items: items})
	}
	return rep, nil
}
