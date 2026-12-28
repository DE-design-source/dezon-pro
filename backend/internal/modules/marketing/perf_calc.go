package marketing

import (
	"math"
	"strings"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Cách tính hiệu suất: hàm thuần trên dữ liệu đã đọc của 1 công ty. Việc hoàn thành = Đã duyệt / Đã đăng / Đã quay xong, tính vào ngày hoàn thành
// (hoan_thanh_luc).

var vn = time.FixedZone("ICT", 7*3600)

// basePoints: điểm quy đổi mặc định của bốn loại có sẵn; loại công ty tự thêm có điểm riêng ở mk_loai_viec.
var basePoints = map[string]float64{"post": 1, "video": 2, "long": 16, typeShoot: 3}

// pointTypes: bốn loại có điểm lưu theo tháng, đúng thứ tự trả về client.
var pointTypes = [4]string{"post", "video", "long", typeShoot}

// kpiTypes: các loại có KPI theo page. pageKPI: KPI tháng mặc định {post, video, long}; page không có ở đây thì không có KPI.
var kpiTypes = [3]string{"post", "video", "long"}

var pageKPI = map[string][3]float64{
	"decox": {15, 6, 0}, "design": {15, 6, 0}, "dezon": {8, 23, 3}, "indust": {11, 0, 0}, "mas": {11, 0, 0},
	"dc": {26, 15, 0}, "kp": {26, 15, 0}, "smt": {26, 15, 0}, "hmc": {26, 15, 0}, "hmp": {26, 15, 0}, "tn": {26, 15, 0}, "vt": {26, 15, 0},
}

// shootKPI: KPI buổi quay mặc định mỗi tháng theo team.
var shootKPI = []struct {
	team string
	kpi  float64
}{{"BRANDS", 4}, {"THAU", 4}}

// period: kỳ xem, ngày theo giờ VN, tính cả hai đầu.
type period struct{ from, to time.Time }

func (p period) first() string { return p.from.Format(dayFmt) }
func (p period) last() string  { return p.to.Format(dayFmt) }

// span: [đầu ngày from, đầu ngày sau to) dạng ISO UTC.
func (p period) span() (string, string) {
	return jsval.ToISOString(p.from), jsval.ToISOString(p.to.AddDate(0, 0, 1))
}

// workdays: số ngày thứ 2 đến thứ 7.
func (p period) workdays() float64 {
	n := 0.0
	for d := p.from; !d.After(p.to); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Sunday {
			n++
		}
	}
	return n
}

// share: phần của tháng month (YYYY-MM) nằm trong kỳ, 1 = trọn tháng.
type share struct {
	month string
	part  float64
}

// shares: kỳ gồm những tháng nào, mỗi ngày tính 1 / số ngày của tháng đó.
func (p period) shares() []share {
	out := []share{}
	for m := time.Date(p.from.Year(), p.from.Month(), 1, 0, 0, 0, 0, vn); !m.After(p.to); m = m.AddDate(0, 1, 0) {
		end := m.AddDate(0, 1, -1)
		a, b := m, end
		if p.from.After(a) {
			a = p.from
		}
		if p.to.Before(b) {
			b = p.to
		}
		out = append(out, share{m.Format("2006-01"), float64(b.YearDay()-a.YearDay()+1) / float64(end.Day())})
	}
	return out
}

// months: kỳ bằng bao nhiêu tháng.
func (p period) months() float64 {
	sum := 0.0
	for _, x := range p.shares() {
		sum += x.part
	}
	return sum
}

// sameValue: giá trị của ô c trong kỳ, các tháng khác nhau -> null.
func (t targets) sameValue(c cell, in []share) any {
	v := t.at(c, in[0].month)
	for _, x := range in[1:] {
		if t.at(c, x.month) != v {
			return nil
		}
	}
	return v
}

// target: KPI của kỳ = tổng phần của từng tháng theo KPI tháng đó, làm tròn, tối thiểu 1; mọi tháng đều 0 = không KPI (0).
func (t targets) target(c cell, in []share) float64 {
	sum := 0.0
	for _, x := range in {
		sum += t.at(c, x.month) * x.part
	}
	if sum <= 0 {
		return 0
	}
	return math.Max(1, math.Round(math.Round(sum*1e9)/1e9))
}

func parseAt(v any) (time.Time, error) { return time.Parse(time.RFC3339Nano, jsval.Str(v)) }

// ratio: a / b, mẫu số 0 -> null.
func ratio(a, b float64) any {
	if b == 0 {
		return nil
	}
	return a / b
}

// perfData: dữ liệu đã đọc trong kỳ (xem Repository).
type perfData struct {
	done, posted, overdue, waiting, people, subs, sessions []*omap.Map
	shoots                                                 []*omap.Map // buổi quay có Ngày quay trong kỳ, mọi trạng thái
	staff, users                                           []*omap.Map
	lists                                                  *lists
	targets                                                targets
	named                                                  map[string]string // xem nameKeys
}

// job: 1 việc hoàn thành, đã tính sẵn phần dùng chung cho cả phòng và từng người.
type job struct {
	page, kind string
	month      string          // tháng hoàn thành YYYY-MM
	doers      map[string]bool // khoá người làm, không gồm người viết content
	points     float64
	onTime     bool // ngày hoàn thành không sau deadline
	clean      bool // không có bản nộp nào bị trả lại
	stars      float64
	people     map[string]string // khoá người (personKey) -> tên đã lưu
}

// keyOf: khoá của dòng người hoặc lượt giờ: tài khoản, mã nhân sự của người không có tài khoản, còn lại (việc cũ, giờ làm chỉ lưu tên) thì
// theo tên, trỏ về người thêm tay cùng tên nếu có.
func (d *perfData) keyOf(x *omap.Map) string {
	if ref := guestRef(x); ref != "" {
		return ref
	}
	k := personKey(x.Val("tai_khoan_id"), x.Val("ten"))
	if g := d.named[k]; g != "" {
		return g
	}
	return k
}

// nameKeys: tên -> người thêm tay mang tên đó; trùng tên thì người đứng trước còn có dòng trong bảng ở kỳ p.
func (d *perfData) nameKeys(p period) {
	d.named = map[string]string{}
	has := map[string]bool{}
	for _, r := range d.staff {
		if jsval.Str(r.Val("tai_khoan_id")) != "" {
			continue
		}
		k, shown := personKey(nil, r.Val("ten")), inRoster(r, p)
		if d.named[k] == "" || (shown && !has[k]) {
			d.named[k] = guestID(r.Val("id"))
		}
		has[k] = has[k] || shown
	}
}

// inRoster: nhóm của vị trí có trong bảng Theo nhân sự và chưa nghỉ từ đầu kỳ p.
func inRoster(r *omap.Map, p period) bool {
	_, role := roleOf(jsval.Str(r.Val("vi_tri")))
	if role != "" && role != "content" && role != "prod" {
		return false
	}
	return jsval.Str(r.Val("trang_thai")) != stLeft || jsval.Str(r.Val("ngay_nghi")) > p.first()
}

// personKey: tài khoản theo mã, người không có tài khoản theo tên.
func personKey(id, name any) string {
	if uid := strings.ToLower(jsval.Str(id)); uid != "" {
		return "u" + uid
	}
	return "n" + strings.ToLower(jsval.Trim(jsval.Str(name)))
}

// pointsOf: điểm của loại kind ở tháng month (YYYY-MM).
func (d *perfData) pointsOf(kind, month string) float64 {
	if _, ok := basePoints[kind]; ok {
		return d.targets.at(cell{kindPoints, "", kind}, month)
	}
	if t := find(d.lists.types, kind); t != nil {
		return jsval.ToNumber(t.Val("diem"))
	}
	return 0
}

func (d *perfData) jobs() ([]*job, error) {
	out := make([]*job, len(d.done))
	of := map[string]*job{}
	for i, t := range d.done {
		at, err := parseAt(t.Val("hoan_thanh_luc"))
		if err != nil {
			return nil, err
		}
		j := &job{page: jsval.Str(t.Val("trang")), kind: jsval.Str(t.Val("loai")), clean: true, people: map[string]string{}, doers: map[string]bool{}, month: monthOf(at),
			onTime: at.In(vn).Format(dayFmt) <= jsval.Str(t.Val("han"))}
		j.points = d.pointsOf(j.kind, j.month)
		out[i], of[jsval.Str(t.Val("id"))] = j, j
	}
	for _, p := range d.people {
		if j := of[jsval.Str(p.Val("cong_viec_id"))]; j != nil {
			k := d.keyOf(p)
			j.people[k] = jsval.Str(p.Val("ten"))
			if jsval.Str(p.Val("vai_tro")) == roleDoer {
				j.doers[k] = true
			}
		}
	}
	for _, x := range d.subs { // v1 trước: sao còn lại là của bản mới nhất
		j := of[jsval.Str(x.Val("cong_viec_id"))]
		if j == nil {
			continue
		}
		if jsval.Str(x.Val("ket_qua")) == "returned" {
			j.clean = false
		}
		j.stars = 0
		if s, ok := x.Val("sao").(float64); ok {
			j.stars = s
		}
	}
	return out, nil
}

// tally: cộng dồn của 1 người hoặc cả phòng.
type tally struct {
	n, points, onTime, clean, starSum, starred, hours float64
	kinds                                             map[string]float64
}

func newTally() *tally { return &tally{kinds: map[string]float64{}} }

func (t *tally) add(j *job) {
	t.n++
	t.points += j.points
	t.kinds[j.kind]++
	if j.onTime {
		t.onTime++
	}
	if j.clean {
		t.clean++
	}
	if j.stars > 0 {
		t.starSum += j.stars
		t.starred++
	}
}

// perPerson: số của từng người theo personKey, kèm tên đã lưu.
func (d *perfData) perPerson(jobs []*job) (map[string]*tally, map[string]string, error) {
	sums, names := map[string]*tally{}, map[string]string{}
	of := func(key, name string) *tally {
		if sums[key] == nil {
			sums[key], names[key] = newTally(), name
		}
		return sums[key]
	}
	for _, j := range jobs {
		for k, name := range j.people {
			of(k, name).add(j)
		}
	}
	for _, x := range d.sessions {
		from, err := parseAt(x.Val("bat_dau"))
		if err != nil {
			return nil, nil, err
		}
		to, err := parseAt(x.Val("ket_thuc"))
		if err != nil {
			return nil, nil, err
		}
		of(d.keyOf(x), jsval.Str(x.Val("ten"))).hours += math.Max(0, to.Sub(from).Hours())
	}
	return sums, names, nil
}

// person: 1 dòng của bảng Theo nhân sự.
type person struct {
	key, uid, username, name, position, status string
}

// roleOf: nhóm của vị trí; chưa xếp -> "".
func roleOf(pos string) (name, role string) {
	for _, p := range positions {
		if p[0] == pos {
			return p[1], p[2]
		}
	}
	return "", ""
}

// roster: ai có dòng trong bảng ở kỳ p - nhóm Content, Media và tài khoản phòng Marketing chưa xếp vị trí, trừ người đã nghỉ từ ngày đầu kỳ
// trở về trước; cộng người có việc hoặc giờ làm trong kỳ (extra) mà tài khoản đã khoá, chuyển phòng hoặc không còn.
func (d *perfData) roster(p period, extra map[string]string) []person {
	users, saved := map[string]*omap.Map{}, map[string]*omap.Map{} // theo personKey
	for _, u := range d.users {
		users[personKey(u.Val("id"), nil)] = u
	}
	for _, r := range d.staff {
		if jsval.Str(r.Val("tai_khoan_id")) != "" {
			saved[personKey(r.Val("tai_khoan_id"), nil)] = r
		}
	}
	out, seen := []person{}, map[string]bool{}
	add := func(key, name string, r *omap.Map) {
		seen[key] = true
		x := person{key: key, name: name, status: stWork}
		if u := users[key]; u != nil {
			x.uid, x.username, x.name = jsval.Str(u.Val("id")), jsval.Str(u.Val("username")), displayName(u)
		}
		if r != nil {
			if !inRoster(r, p) {
				return
			}
			x.position, _ = roleOf(jsval.Str(r.Val("vi_tri")))
			x.status = jsval.Str(r.Val("trang_thai"))
		}
		out = append(out, x)
	}
	for _, u := range d.users {
		if k := personKey(u.Val("id"), nil); u.Val("active") == true && assignable(u) {
			add(k, "", saved[k])
		}
	}
	for _, r := range d.staff {
		if jsval.Str(r.Val("tai_khoan_id")) == "" {
			add(guestID(r.Val("id")), jsval.Str(r.Val("ten")), r)
		}
	}
	for _, k := range sortedKeys(extra) {
		if !seen[k] {
			add(k, extra[k], saved[k])
		}
	}
	return out
}

func (x person) out(t *tally, workdays float64) *omap.Map {
	if t == nil {
		t = newTally()
	}
	var uid any
	if x.uid != "" {
		uid = x.uid
	}
	return omap.Of("userId", uid, "username", x.username, "name", x.name, "position", x.position, "status", x.status,
		"post", t.kinds["post"], "video", t.kinds["video"], "long", t.kinds["long"], "points", t.points,
		"pointsPerDay", ratio(t.points, workdays), "hours", t.hours, "hoursPerPoint", ratio(t.hours, t.points),
		"onTime", ratio(t.onTime, t.n), "firstPass", ratio(t.clean, t.n), "stars", ratio(t.starSum, t.starred), "shoot", t.kinds[typeShoot])
}

// overview: các ô tổng quan của cả phòng.
func (d *perfData) overview(jobs []*job, workdays float64) (*omap.Map, error) {
	all := newTally()
	for _, j := range jobs {
		all.add(j)
	}
	posted := map[string]float64{}
	var planned, onDay, waiting float64
	for _, t := range d.posted {
		posted[jsval.Str(t.Val("loai"))]++
		plan := jsval.Str(t.Val("ngay_dang"))
		if plan == "" {
			continue
		}
		at, err := parseAt(t.Val("dang_luc"))
		if err != nil {
			return nil, err
		}
		planned++
		if at.In(vn).Format(dayFmt) <= plan {
			onDay++
		}
	}
	for _, t := range d.waiting {
		if jsval.Str(t.Val("loai")) == "post" {
			waiting++
		}
	}
	shoots := map[string]float64{}
	for _, t := range d.shoots {
		shoots[jsval.Str(t.Val("trang_thai"))]++
	}
	return omap.Of("posts", posted["post"], "postsWaiting", waiting, "videos", posted["video"], "longs", posted["long"],
		"onSchedule", ratio(onDay, planned), "overdue", float64(len(d.overdue)), "done", all.n,
		"firstPass", ratio(all.clean, all.n), "points", all.points, "pointsPerDay", ratio(all.points, workdays),
		"shoots", shoots["approved"], "shootsCancelled", shoots[statusCancel]), nil
}

// pageRows: số việc hoàn thành và KPI của kỳ theo page, theo thứ tự page của công ty.
func (d *perfData) pageRows(jobs []*job, in []share) []any {
	n := map[string]float64{}
	for _, j := range jobs {
		n[j.page+"\n"+j.kind]++
	}
	out := make([]any, len(d.lists.pages))
	for i, p := range d.lists.pages {
		key := jsval.Str(p.Val("khoa"))
		row := omap.Of("id", key, "name", jsval.Str(p.Val("ten")), "team", jsval.Str(p.Val("nhom")))
		for _, kind := range kpiTypes {
			c := cell{kindPage, key, kind}
			row.Set(kind, omap.Of("done", n[key+"\n"+kind], "kpi", d.targets.sameValue(c, in), "target", d.targets.target(c, in)))
		}
		out[i] = row
	}
	return out
}

// shootRows: KPI buổi quay theo team; done = buổi Đã quay xong trong kỳ của page thuộc team (page không còn trong danh sách thì không vào team nào).
func (d *perfData) shootRows(jobs []*job, in []share) []any {
	team := map[string]string{}
	for _, p := range d.lists.pages {
		team[jsval.Str(p.Val("khoa"))] = jsval.Str(p.Val("nhom"))
	}
	done := map[string]float64{}
	for _, j := range jobs {
		if j.kind == typeShoot {
			done[team[j.page]]++
		}
	}
	out := make([]any, len(shootKPI))
	for i, x := range shootKPI {
		c := cell{kindShoot, x.team, ""}
		out[i] = omap.Of("team", x.team, "kpi", d.targets.sameValue(c, in), "target", d.targets.target(c, in), "done", done[x.team])
	}
	return out
}

// pointsOut: điểm của bốn loại có sẵn trong kỳ, đổi giữa kỳ -> null.
func (d *perfData) pointsOut(in []share) *omap.Map {
	out := omap.New()
	for _, k := range pointTypes {
		out.Set(k, d.targets.sameValue(cell{kindPoints, "", k}, in))
	}
	return out
}
