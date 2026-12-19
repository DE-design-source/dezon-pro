package projects

// Phạm vi khách hàng Kinh doanh trong cài đặt công ty kdOptions (roadmap N25). kdOptions là 1 tài liệu chung cả công ty, trong
// đó nhiều khoá lưu theo id khách ({mã khách: giá trị}). Tài khoản bị giới hạn phạm vi khách (sales, contracts.LeadScoper):
//   - đọc: chỉ thấy mục của khách trong phạm vi (GetProjDataFor);
//   - ghi: mục của khách ngoài phạm vi giữ nguyên bản đang lưu, mục gửi lên cho các khách đó bị bỏ qua (SetProjData).
// Không giới hạn (admin / super / chưa đặt phạm vi) hoặc chưa nối LeadScope: giữ nguyên hành vi cũ, không đọc thêm gì.

import (
	"context"
	"strconv"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const kdOptKey = "kdOptions"

// kdLeadMaps: khoá của kdOptions lưu theo id khách (giao diện pages/KinhDoanh: useKdMap / saveKdOptions); careOrder có thể là
// mảng id. Khoá khác (source, manager, srcKenh, ownerFree, tinhKhac...) là danh sách chung công ty, không lọc.
var kdLeadMaps = []string{"geo", "projName", "investor", "cdtContact", "attach", "timeline", "land", "rating", "appt",
	"careOrder", "verified", "moiThau"}

// SetLeadScoper: nối phạm vi khách hàng (sales dựng sau projects trong routes.go).
func (s *Service) SetLeadScoper(l contracts.LeadScoper) { s.leads = l }

// GetProjDataFor: GetProjData cho người xem a; số nhạy cảm a không thấy bị bỏ, nhóm bị bỏ ghi ở khoá "_an" (item_scope.go); a bị
// giới hạn phạm vi khách -> kdOptions chỉ còn mục của khách a thấy.
// maDA là dự án Dezon được chia sẻ: cài đặt công ty của phiên + khoá của dự án theo phần chia sẻ (shared_project.go).
func (s *Service) GetProjDataFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	ctx2, sh, shared, err := s.SharedProject(ctx, a, maDA)
	if err != nil {
		return nil, err
	}
	out, err := s.GetProjData(ctx, maDA)
	if err != nil {
		return out, err
	}
	if shared {
		raw, err := s.sharedRaw(ctx2, sh, jsval.Trim(jsval.S(maDA)))
		if err != nil {
			return nil, err
		}
		raw.Each(func(k string, v any) { out.Set(k, v) })
	}
	if err := s.hideBlobs(ctx, a, maDA, out); err != nil {
		return nil, err
	}
	if shared {
		addGroups(out, shareGroups(sh))
	}
	if s.leads == nil {
		return out, nil
	}
	v, ok := out.Get(kdOptKey)
	if !ok {
		return out, nil
	}
	vis, err := s.leads.VisibleLeads(ctx, a)
	if err != nil {
		return nil, err
	}
	if vis != nil {
		out.Set(kdOptKey, kdFilter(v, vis))
	}
	return out, nil
}

// kdScopeWrite: giá trị kdOptions sẽ lưu khi a ghi. a không bị giới hạn -> giaTri nguyên vẹn (không đọc database).
// a bị giới hạn -> gộp với bản đang lưu ở cùng chỗ (cài đặt công ty hoặc dữ liệu dự án ma) theo kdMerge.
func (s *Service) kdScopeWrite(ctx context.Context, a *actor.Actor, ma string, giaTri any) (any, error) {
	if s.leads == nil {
		return giaTri, nil
	}
	vis, err := s.leads.VisibleLeads(ctx, a)
	if err != nil || vis == nil {
		return giaTri, err
	}
	cur, err := s.storedVal(ctx, ma, kdOptKey)
	if err != nil {
		return nil, err
	}
	return kdMerge(cur, giaTri, vis), nil
}

// kdFilter: bản sao kdOptions bỏ mục của khách ngoài vis (map: bỏ khoá; mảng id: bỏ phần tử). Không sửa v.
func kdFilter(v any, vis map[int64]bool) any {
	m, ok := v.(*omap.Map)
	if !ok {
		return v
	}
	out := m.Clone()
	for _, k := range kdLeadMaps {
		switch x := out.Val(k).(type) {
		case *omap.Map:
			out.Set(k, pickLeadMap(x, vis, true))
		case []any:
			out.Set(k, pickLeadArr(x, vis, true))
		}
	}
	return out
}

// kdMerge: kdOptions gửi lên (in) gộp với bản đang lưu (cur) cho người bị giới hạn: khoá chung công ty lấy theo in như cũ;
// khoá theo id khách = mục của khách ngoài vis lấy từ cur + mục của khách trong vis lấy từ in. Mảng id (careOrder): id ngoài
// vis giữ đúng vị trí trong cur, các chỗ của id thấy được lần lượt nhận id của in, id còn thừa nối cuối.
// Kiểu của bản đang lưu (map / mảng) thắng: phần gửi lên khác kiểu bị bỏ qua để không mất mục của khách khác.
func kdMerge(cur, in any, vis map[int64]bool) any {
	cm, _ := cur.(*omap.Map)
	out, ok := in.(*omap.Map)
	if ok {
		out = out.Clone()
	} else {
		out = omap.New()
	}
	for _, k := range kdLeadMaps {
		inV, hasIn := out.Get(k)
		curV := cm.Val(k)
		var v any
		switch c := curV.(type) {
		case *omap.Map:
			im, _ := inV.(*omap.Map)
			v = mergeLeadMap(c, im, vis)
		case []any:
			ia, _ := inV.([]any)
			v = mergeLeadArr(c, ia, vis)
		default:
			switch x := inV.(type) {
			case *omap.Map:
				v = pickLeadMap(x, vis, true)
			case []any:
				v = pickLeadArr(x, vis, true)
			default:
				continue // không có / không phải dữ liệu theo khách: giữ như gửi lên
			}
		}
		if !hasIn && kdEmpty(v) {
			continue
		}
		out.Set(k, v)
	}
	return out
}

func kdEmpty(v any) bool {
	switch x := v.(type) {
	case *omap.Map:
		return x.Len() == 0
	case []any:
		return len(x) == 0
	}
	return false
}

// mergeLeadMap: mục ngoài vis của cur + mục trong vis của in (in nil = không có mục nào).
func mergeLeadMap(cur, in *omap.Map, vis map[int64]bool) *omap.Map {
	out := pickLeadMap(cur, vis, false)
	in.Each(func(k string, v any) {
		if id, ok := leadIDOf(k); ok && vis[id] {
			out.Set(k, v)
		}
	})
	return out
}

// mergeLeadArr: id ngoài vis giữ vị trí trong cur; chỗ của id thấy được nhận lần lượt id thấy được của in; thừa nối cuối.
func mergeLeadArr(cur, in []any, vis map[int64]bool) []any {
	next := pickLeadArr(in, vis, true)
	out := make([]any, 0, len(cur)+len(next))
	j := 0
	for _, x := range cur {
		if !leadSeen(x, vis) {
			out = append(out, x)
		} else if j < len(next) {
			out = append(out, next[j])
			j++
		}
	}
	return append(out, next[j:]...)
}

// pickLeadMap: bản sao chỉ gồm mục có khoá thấy được == seen.
func pickLeadMap(m *omap.Map, vis map[int64]bool, seen bool) *omap.Map {
	out := omap.New()
	m.Each(func(k string, v any) {
		id, ok := leadIDOf(k)
		if (ok && vis[id]) == seen {
			out.Set(k, v)
		}
	})
	return out
}

// pickLeadArr: bản sao chỉ gồm phần tử thấy được == seen.
func pickLeadArr(a []any, vis map[int64]bool, seen bool) []any {
	out := make([]any, 0, len(a))
	for _, x := range a {
		if leadSeen(x, vis) == seen {
			out = append(out, x)
		}
	}
	return out
}

func leadSeen(x any, vis map[int64]bool) bool {
	id, ok := leadIDOf(x)
	return ok && vis[id]
}

// leadIDOf: id khách từ khoá / phần tử (số nguyên dương, hoặc chuỗi số viết chuẩn như String(id) của giao diện).
func leadIDOf(v any) (int64, bool) {
	switch x := v.(type) {
	case float64:
		if x >= 1 && x <= 1<<53 && x == float64(int64(x)) {
			return int64(x), true
		}
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		if err == nil && n >= 1 && strconv.FormatInt(n, 10) == x {
			return n, true
		}
	}
	return 0, false
}
