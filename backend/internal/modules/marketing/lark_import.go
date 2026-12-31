package marketing

// Nhập một lần việc cũ từ Lark (frontend/src/pages/Marketing/data/mktRealData.js), chạy bằng cmd/marketing-import. Cách quy đổi giữ đúng như
// bản demo (mktEngine.js applyReal, fixStaff, workSes) để số của tab Hiệu suất khớp bảng đối chiếu.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	larkPrefix = "lark:"
	larkName   = "Nhập từ Lark" // người tạo, người đánh dấu đăng
	larkActor  = "Hệ thống"
	larkShoot  = "shoot"
	larkDone   = "done"
	// Đại nghỉ từ 12/2026: việc có hạn từ ngày này tính cho Vũ.
	daiLeft = "2026-12-01"
)

// larkPeople: khoá người trong file -> các tên chấp nhận được ở Nhân sự & thiết lập (tên ngắn trong demo, họ tên đầy đủ).
var larkPeople = map[string][]string{
	"hang":   {"Minh Hằng", "Nguyễn Thị Minh Hằng"},
	"thai":   {"Thái", "Nguyễn Quang Thái"},
	"vu":     {"Vũ", "Phạm Hoài Vũ"},
	"phuong": {"Phượng", "Nguyễn Thị Thu Phượng"},
	"minh":   {"Hồng Minh", "Nguyễn Thị Hồng Minh"},
	"quynh":  {"Quỳnh", "Hồ Trúc Quỳnh"},
	"dai":    {"Đại"},
	"thao":   {"Thảo", "Trịnh Hồ Nguyên Thảo"},
	"my":     {"My", "Hà My"},
	"hoang":  {"Hoàng"},
}

var larkWriter = map[string]string{"BRANDS": "phuong", "THAU": "thao"}

type larkTask struct {
	ID    string   `json:"id"`
	Kind  string   `json:"k"`
	Day   string   `json:"d"`
	Who   []string `json:"who"`
	Type  string   `json:"type"`
	Page  string   `json:"page"`
	Title string   `json:"title"`
	Pub   string   `json:"pub"`
}

type larkData struct {
	Tasks []larkTask           `json:"tasks"`
	Times map[string][2]string `json:"times"` // giờ bắt đầu, kết thúc trên Lark
}

// parseLark: phần JSON sau "export const REAL =".
func parseLark(file []byte) (*larkData, error) {
	_, rest, ok := bytes.Cut(file, []byte("export const REAL ="))
	if !ok {
		return nil, fmt.Errorf("không thấy \"export const REAL =\" trong file")
	}
	d := &larkData{}
	if err := json.NewDecoder(bytes.NewReader(rest)).Decode(d); err != nil {
		return nil, fmt.Errorf("đọc dữ liệu Lark: %w", err)
	}
	return d, nil
}

// larkSession: 1 lượt làm của 1 người.
type larkSession struct {
	who        string
	start, end time.Time
}

// workSessions: chia khoảng [from, to] thành ca 8-12, 13-18:30, bỏ chủ nhật trừ khi là ngày đầu hoặc cuối.
func workSessions(from, to time.Time, who []string) []larkSession {
	out := []larkSession{}
	if !to.After(from) {
		return out
	}
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, vn) }
	for d := day(from); !d.After(to); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Sunday && !d.Equal(day(from)) && !d.Equal(day(to)) {
			continue
		}
		for _, w := range [][2]time.Duration{{8 * time.Hour, 12 * time.Hour}, {13 * time.Hour, 18*time.Hour + 30*time.Minute}} {
			a, b := d.Add(w[0]), d.Add(w[1])
			if from.After(a) {
				a = from
			}
			if to.Before(b) {
				b = to
			}
			if b.After(a) {
				for _, x := range who {
					out = append(out, larkSession{x, a, b})
				}
			}
		}
	}
	return out
}

// larkRow: 1 việc đã quy đổi, người còn là khoá trong file.
type larkRow struct {
	ref, title, page, typ, status, deadline, publish string
	doers                                            []string
	content                                          string
	created, completed, posted                       time.Time // completed, posted rỗng = chưa
	sessions                                         []larkSession
}

// larkRows: bỏ buổi quay; team = team của page trong công ty.
func larkRows(d *larkData, team func(page string) string) ([]larkRow, error) {
	out := []larkRow{}
	for _, t := range d.Tasks {
		if t.Kind == larkShoot {
			continue
		}
		day, err := time.ParseInLocation(dayFmt, t.Day, vn)
		if err != nil || !validDay(t.Pub) {
			return nil, fmt.Errorf("việc %s: ngày không hợp lệ", t.ID)
		}
		r := larkRow{ref: larkPrefix + t.ID, title: jsval.Trim(t.Title), page: t.Page, typ: t.Type, status: "doing", deadline: t.Day,
			publish: t.Pub, doers: slices.Clone(t.Who), content: larkWriter[team(t.Page)], created: day.Add(-39 * time.Hour)}
		if t.Kind == larkDone {
			r.status, r.completed = "posted", day.Add(17*time.Hour)
			if tm, ok := d.Times[t.ID]; ok {
				from, err1 := time.ParseInLocation("2006-01-02T15:04", tm[0], vn)
				to, err2 := time.ParseInLocation("2006-01-02T15:04", tm[1], vn)
				if err1 != nil || err2 != nil {
					return nil, fmt.Errorf("việc %s: giờ làm không hợp lệ", t.ID)
				}
				r.deadline, r.sessions = tm[1][:10], workSessions(from, to, t.Who)
			}
			pub, err := time.ParseInLocation(dayFmt, max(t.Pub, t.Day), vn)
			if err != nil {
				return nil, err
			}
			r.posted = pub.Add(19 * time.Hour)
		}
		if r.deadline >= daiLeft && slices.Contains(r.doers, "dai") {
			swap := func(k string) string {
				if k == "dai" {
					return "vu"
				}
				return k
			}
			var doers []string
			for _, w := range r.doers {
				if w = swap(w); !slices.Contains(doers, w) {
					doers = append(doers, w)
				}
			}
			r.doers = doers
			for i := range r.sessions {
				r.sessions[i].who = swap(r.sessions[i].who)
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// larkPerson: 1 người trong công ty, uid rỗng = không có tài khoản, staff = mã dòng nhân sự.
type larkPerson struct {
	uid, username, name string
	staff               any
}

// matchPeople: khoá trong file -> người trong công ty. mapping = chỉ định tay {khoá: tên đăng nhập}. Thiếu, trùng tên, hoặc hai khoá trỏ
// cùng một người -> lỗi kể hết.
func matchPeople(keys []string, people []larkPerson, mapping map[string]string) (map[string]larkPerson, error) {
	out, bad := map[string]larkPerson{}, []string{}
	taken := map[string]string{} // người đã khớp -> khoá trong file
	for _, key := range keys {
		names, known := larkPeople[key]
		if !known {
			bad = append(bad, key+": khoá lạ trong file")
			continue
		}
		var found []larkPerson
		for _, p := range people {
			if login := mapping[key]; login != "" {
				if p.uid != "" && strings.EqualFold(p.username, login) {
					found = append(found, p)
				}
			} else if slices.ContainsFunc(names, func(n string) bool { return foldSrc(n) == foldSrc(p.name) }) {
				found = append(found, p)
			}
		}
		want := strings.Join(names, " / ")
		if login := mapping[key]; login != "" {
			want = "tài khoản " + login
		}
		switch len(found) {
		case 1:
			p := found[0]
			id := p.uid
			if id == "" {
				id = "n" + foldSrc(p.name)
			}
			if other := taken[id]; other != "" {
				bad = append(bad, fmt.Sprintf("%s và %s cùng trỏ tới %s", other, key, p.name))
			}
			taken[id], out[key] = key, p
		case 0:
			bad = append(bad, fmt.Sprintf("%s: không thấy %s", key, want))
		default:
			bad = append(bad, fmt.Sprintf("%s: %d người cùng khớp %s", key, len(found), want))
		}
	}
	if len(bad) > 0 {
		return nil, fmt.Errorf("chưa khớp được người, không ghi gì (thêm ở Nhân sự & thiết lập hoặc chỉ định --map=khoá:tên đăng nhập):\n  %s",
			strings.Join(bad, "\n  "))
	}
	return out, nil
}

// LarkReport: kết quả của một lượt nhập (hoặc thử).
type LarkReport struct {
	Total, Skipped, Posted, Doing, Shoots int
	People                                map[string]string // khoá trong file -> tên trong công ty, chỉ của việc mới
	PerPerson                             map[string]int    // tên -> số việc mới có người này
	Written                               bool
}

// New: số việc chưa có trong database.
func (r *LarkReport) New() int { return r.Posted + r.Doing }

// ImportLark: nhập việc trong file vào công ty đang làm việc (ctx). write = false thì chỉ kiểm và đếm. Việc đã nhập (kể cả đã sửa, đã xoá)
// thì bỏ qua. Thiếu page hoặc người thì không ghi gì. Không gửi thông báo.
func (s *Service) ImportLark(ctx context.Context, file []byte, mapping map[string]string, write bool) (*LarkReport, error) {
	if !scoped(ctx) {
		return nil, fmt.Errorf("thiếu công ty")
	}
	for key := range mapping {
		if larkPeople[key] == nil {
			return nil, fmt.Errorf("--map: không có khoá người %q", key)
		}
	}
	data, err := parseLark(file)
	if err != nil {
		return nil, err
	}
	var report *LarkReport
	err = s.tx(ctx, func(ctx context.Context) error {
		report = &LarkReport{People: map[string]string{}, PerPerson: map[string]int{}}
		l, err := s.lists(ctx)
		if err != nil {
			return err
		}
		rows, err := larkRows(data, func(page string) string { return teamOf(l, page) })
		if err != nil {
			return err
		}
		report.Total, report.Shoots = len(rows), len(data.Tasks)-len(rows)
		have, err := s.repo.SourceRefs(ctx)
		if err != nil {
			return err
		}
		done := map[string]bool{}
		for _, x := range have {
			done[jsval.Str(x.Val("ma_nguon"))] = true
		}
		fresh := slices.DeleteFunc(rows, func(r larkRow) bool { return done[r.ref] })
		report.Skipped = report.Total - len(fresh)

		missing, keys := map[string]bool{}, map[string]bool{}
		for _, r := range fresh {
			if find(l.pages, r.page) == nil {
				missing[r.page] = true
			}
			if find(l.types, r.typ) == nil {
				return fmt.Errorf("việc %s: loại %q không có", r.ref, r.typ)
			}
			for _, k := range append(slices.Clone(r.doers), r.content) {
				if k != "" {
					keys[k] = true
				}
			}
			for _, x := range r.sessions {
				keys[x.who] = true
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("công ty chưa có page: %s", strings.Join(slices.Sorted(maps.Keys(missing)), ", "))
		}
		people, err := s.larkCandidates(ctx)
		if err != nil {
			return err
		}
		who, err := matchPeople(slices.Sorted(maps.Keys(keys)), people, mapping)
		if err != nil {
			return err
		}
		for k, p := range who {
			report.People[k] = p.name
		}
		for _, r := range fresh {
			if r.status == "posted" {
				report.Posted++
			} else {
				report.Doing++
			}
			seen := map[string]bool{}
			for _, k := range append(slices.Clone(r.doers), r.content) {
				if p, ok := who[k]; ok && !seen[p.name] {
					seen[p.name] = true
					report.PerPerson[p.name]++
				}
			}
			if write {
				if err := s.insertLark(ctx, r, who); err != nil {
					return fmt.Errorf("việc %s: %w", r.ref, err)
				}
			}
		}
		report.Written = write
		return nil
	})
	if err != nil {
		return nil, err
	}
	return report, nil
}

// larkCandidates: người giao được và người thêm tay ở Nhân sự & thiết lập.
func (s *Service) larkCandidates(ctx context.Context) ([]larkPerson, error) {
	us, err := s.staffUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := []larkPerson{}
	for _, u := range us {
		out = append(out, larkPerson{uid: strings.ToLower(jsval.Str(u.Val("id"))), username: jsval.Str(u.Val("username")), name: displayName(u)})
	}
	staff, err := s.repo.Staff(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range staff {
		if jsval.Str(r.Val("tai_khoan_id")) == "" {
			out = append(out, larkPerson{name: jsval.Str(r.Val("ten")), staff: r.Val("id")})
		}
	}
	return out, nil
}

func (s *Service) insertLark(ctx context.Context, r larkRow, who map[string]larkPerson) error {
	iso := func(t time.Time) any {
		if t.IsZero() {
			return nil
		}
		return jsval.ToISOString(t)
	}
	row := omap.Of("tieu_de", r.title, "trang", r.page, "loai", r.typ, "trang_thai", r.status, "han", r.deadline, "ngay_dang", r.publish,
		"gio_dang", "", "mo_ta", "", "nguoi_tao", nil, "ten_nguoi_tao", larkName, "ngay_tao", iso(r.created), "cap_nhat", s.nowISO(),
		"hoan_thanh_luc", iso(r.completed), "ma_nguon", r.ref)
	if r.status == "posted" {
		row.Set("ten_nguoi_dang", larkName).Set("dang_luc", iso(r.posted))
	}
	saved, err := s.repo.InsertTask(ctx, row)
	if err != nil {
		return err
	}
	id := saved.Val("id")
	uid := func(p larkPerson) any {
		if p.uid == "" {
			return nil
		}
		return p.uid
	}
	people := []*omap.Map{}
	add := func(key, role string) {
		p := who[key]
		people = append(people, omap.Of("cong_viec_id", id, "tai_khoan_id", uid(p), "nhan_su_id", p.staff, "ten", p.name, "vai_tro", role))
	}
	for _, k := range r.doers {
		add(k, roleDoer)
	}
	if r.content != "" {
		add(r.content, roleContent)
	}
	if err := s.repo.InsertPeople(ctx, people); err != nil {
		return err
	}
	for _, x := range r.sessions {
		p := who[x.who]
		if err := s.repo.InsertSession(ctx, omap.Of("cong_viec_id", id, "tai_khoan_id", uid(p), "ten", p.name,
			"bat_dau", iso(x.start), "ket_thuc", iso(x.end))); err != nil {
			return err
		}
	}
	return s.repo.InsertEvents(ctx, []*omap.Map{omap.Of("cong_viec_id", id, "nguoi", nil, "ten_nguoi", larkActor,
		"noi_dung", "nhập từ Lark", "ngay", s.nowISO())})
}
