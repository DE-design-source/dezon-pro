package larkreport

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

const (
	coreCo    = "11111111-2222-3333-4444-555555555555"
	coreOther = "99999999-2222-3333-4444-555555555555"
)

// coreFakeRepo: Repository trong bộ nhớ.
type coreFakeRepo struct {
	mu      sync.Mutex
	next    int64
	rows    map[int64]*Channel
	patches []string
	results []string
}

func newCoreRepo() *coreFakeRepo { return &coreFakeRepo{next: 1, rows: map[int64]*Channel{}} }

func coreCopy(ch *Channel) *Channel {
	c := *ch
	c.Contents = append([]string(nil), ch.Contents...)
	c.Schedule = append([]Slot(nil), ch.Schedule...)
	return &c
}

func (r *coreFakeRepo) ListChannels(_ context.Context, companyID string) ([]*Channel, error) {
	out := []*Channel{}
	for id := int64(1); id < r.next; id++ {
		if ch := r.rows[id]; ch != nil && ch.CompanyID == companyID {
			out = append(out, coreCopy(ch))
		}
	}
	return out, nil
}

func (r *coreFakeRepo) GetChannel(_ context.Context, id int64) (*Channel, error) {
	if ch := r.rows[id]; ch != nil {
		return coreCopy(ch), nil
	}
	return nil, nil
}

var coreCreated = time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)

func (r *coreFakeRepo) InsertChannel(_ context.Context, ch *Channel) (*Channel, error) {
	c := coreCopy(ch)
	c.ID = r.next
	r.next++
	c.CreatedAt, c.UpdatedAt = coreCreated, coreCreated
	r.rows[c.ID] = c
	return coreCopy(c), nil
}

func (r *coreFakeRepo) UpdateChannel(_ context.Context, id int64, patch *omap.Map) (*Channel, error) {
	ch := r.rows[id]
	if ch == nil {
		return nil, nil
	}
	js, _ := omap.MarshalString(patch)
	r.patches = append(r.patches, js)
	patch.Each(func(k string, v any) {
		switch k {
		case "ten":
			ch.Name = v.(string)
		case "webhook_url":
			ch.WebhookURL = v.(string)
		case "noi_dung":
			ch.Contents = nil
			for _, x := range v.([]any) {
				ch.Contents = append(ch.Contents, x.(string))
			}
		case "lich":
			ch.Schedule, _ = parseSchedule(v)
		case "active":
			ch.Active = v.(bool)
		case "cap_nhat":
			ch.UpdatedAt, _ = time.Parse(time.RFC3339Nano, v.(string))
		}
	})
	return coreCopy(ch), nil
}

func (r *coreFakeRepo) DeleteChannel(_ context.Context, id int64) error {
	delete(r.rows, id)
	return nil
}

func (r *coreFakeRepo) ListActiveChannels(context.Context) ([]*Channel, error) { return nil, nil }

func (r *coreFakeRepo) ClaimSlot(context.Context, int64, string) (bool, error) { return false, nil }

func (r *coreFakeRepo) SaveSendResult(_ context.Context, id int64, ok bool, at time.Time, errMsg string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.results = append(r.results, omap.ISOTime(at)+" "+map[bool]string{true: "ok", false: "error"}[ok]+" "+errMsg)
	if ch := r.rows[id]; ch != nil {
		if ok {
			ch.LastSentAt, ch.LastStatus, ch.LastError = &at, "ok", ""
		} else {
			ch.LastStatus, ch.LastError = "error", errMsg
		}
	}
	return nil
}

func (r *coreFakeRepo) CompanyName(_ context.Context, companyID string) (string, error) {
	if companyID == coreCo {
		return "Cty A", nil
	}
	return "", nil
}

// coreFakeContent: ContentRepo ghi lại khoảng thời gian được hỏi; mỗi mục có 2 dòng.
type coreFakeContent struct {
	mu    sync.Mutex
	calls []string
}

func (c *coreFakeContent) items(name, companyID string, from, to time.Time) ([]Item, int, error) {
	c.mu.Lock()
	c.calls = append(c.calls, name+" "+companyID+" "+omap.ISOTime(from)+" "+omap.ISOTime(to))
	c.mu.Unlock()
	return []Item{{Title: name + " 1"}, {Title: name + " 2"}}, 2, nil
}

func (c *coreFakeContent) NewProjects(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("NewProjects", co, f, t)
}
func (c *coreFakeContent) UpdatedProjects(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("UpdatedProjects", co, f, t)
}
func (c *coreFakeContent) NewProducts(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("NewProducts", co, f, t)
}
func (c *coreFakeContent) UpdatedProducts(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("UpdatedProducts", co, f, t)
}
func (c *coreFakeContent) NewSuppliers(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("NewSuppliers", co, f, t)
}
func (c *coreFakeContent) WeekQuotations(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("WeekQuotations", co, f, t)
}
func (c *coreFakeContent) ProjectProducts(_ context.Context, co string, f, t time.Time) ([]Item, int, error) {
	return c.items("ProjectProducts", co, f, t)
}

// Thứ 7 28/11/2026 10:00 giờ VN.
var coreNow = time.Date(2026, 11, 28, 3, 0, 0, 0, time.UTC)

func newCoreService() (*Service, *coreFakeRepo, *coreFakeContent) {
	repo, content := newCoreRepo(), &coreFakeContent{}
	s := New(Deps{Repo: repo, Content: content})
	s.now = func() time.Time { return coreNow }
	return s, repo, content
}

var coreSuper = &actor.Actor{U: "root", R: "super"}

func coreBody(t *testing.T, js string) *omap.Map {
	t.Helper()
	v, err := omap.DecodeString(js)
	if err != nil {
		t.Fatal(err)
	}
	return v.(*omap.Map)
}

func coreJS(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func coreWantErr(t *testing.T, what string, err error, status int, msg string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: cần lỗi %q", what, msg)
		return
	}
	st, _ := apperr.Status(err)
	if st != status || err.Error() != msg {
		t.Errorf("%s: lỗi %d %q, cần %d %q", what, st, err.Error(), status, msg)
	}
}

const coreValid = `{"companyId":"` + coreCo + `","name":"  Nhóm QS  ","webhookUrl":"` + coreHook + `",` +
	`"contents":["sp_moi","du_an_moi","sp_moi"],"schedule":[{"dow":1,"time":"09:00"},{"dow":5,"time":"16:30"}]}`

func TestCoreCreate(t *testing.T) {
	s, repo, _ := newCoreService()
	r, err := s.Create(context.Background(), coreSuper, coreBody(t, coreValid))
	if err != nil {
		t.Fatal(err)
	}
	// Thứ 7 10:00 VN -> buổi tới là Thứ 2 30/11 09:00 VN = 02:00 UTC
	want := `{"id":1,"companyId":"` + coreCo + `","name":"Nhóm QS","webhookMasked":"https://open.larksuite.com/…/hook/****abcd",` +
		`"contents":["du_an_moi","sp_moi"],"schedule":[{"dow":1,"time":"09:00"},{"dow":5,"time":"16:30"}],"active":true,` +
		`"lastSentAt":null,"lastStatus":"","lastError":"","nextRunAt":"2026-11-30T02:00:00.000Z",` +
		`"createdAt":"2026-11-01T02:00:00.000Z","updatedAt":"2026-11-01T02:00:00.000Z"}`
	if got := coreJS(t, r); got != want {
		t.Errorf("kênh\n có:  %s\n cần: %s", got, want)
	}
	ch := repo.rows[1]
	if ch.WebhookURL != coreHook || ch.CreatedBy != "root" || !ch.Active {
		t.Errorf("dòng lưu: %+v", ch)
	}

	r, err = s.Create(context.Background(), coreSuper, coreBody(t, strings.Replace(coreValid, `"schedule"`, `"active":false,"schedule"`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("active") != false || r.Val("nextRunAt") != nil {
		t.Errorf("kênh tắt: active %v, nextRunAt %v", r.Val("active"), r.Val("nextRunAt"))
	}
}

func TestCoreCreateValidation(t *testing.T) {
	s, repo, _ := newCoreService()
	set := func(k, v string) string {
		b := coreBody(t, coreValid)
		if v == "" {
			b.Delete(k)
		} else {
			nv, err := omap.DecodeString(v)
			if err != nil {
				t.Fatal(err)
			}
			b.Set(k, nv)
		}
		return coreJS(t, b)
	}
	cases := []struct {
		name, body string
		status     int
		msg        string
	}{
		{"thiếu công ty", set("companyId", ""), 400, msgBadCompany},
		{"công ty sai", set("companyId", `"abc"`), 400, msgBadCompany},
		{"công ty không có", set("companyId", `"`+coreOther+`"`), 404, msgNoCompany},
		{"thiếu tên", set("name", `"   "`), 400, msgNoName},
		{"tên không phải chuỗi", set("name", `12`), 400, msgNoName},
		{"tên dài", set("name", `"`+strings.Repeat("ắ", 81)+`"`), 400, msgLongName},
		{"thiếu webhook", set("webhookUrl", ""), 400, msgNoHook},
		{"webhook rỗng", set("webhookUrl", `"  "`), 400, msgNoHook},
		{"webhook lạ", set("webhookUrl", `"https://evil.com/open-apis/bot/v2/hook/abcdefgh1234"`), 400, msgBadWebhook},
		{"thiếu nội dung", set("contents", ""), 400, msgNoContents},
		{"nội dung rỗng", set("contents", `[]`), 400, msgNoContents},
		{"nội dung lạ", set("contents", `["sp_moi","abc"]`), 400, msgBadContents + ": abc"},
		{"thiếu lịch", set("schedule", ""), 400, msgNoSlots},
		{"lịch rỗng", set("schedule", `[]`), 400, msgNoSlots},
		{"active sai kiểu", set("active", `"yes"`), 400, msgBadActive},
	}
	for _, c := range cases {
		_, err := s.Create(context.Background(), coreSuper, coreBody(t, c.body))
		coreWantErr(t, c.name, err, c.status, c.msg)
	}
	// lịch sai: lỗi của parseSchedule (400)
	_, err := s.Create(context.Background(), coreSuper, coreBody(t, set("schedule", `[{"dow":9,"time":"09:00"}]`)))
	if st, _ := apperr.Status(err); err == nil || st != 400 {
		t.Errorf("lịch sai: %v", err)
	}
	if len(repo.rows) != 0 {
		t.Errorf("không được lưu khi lỗi: %d dòng", len(repo.rows))
	}
}

func TestCoreListUpdateDelete(t *testing.T) {
	s, repo, _ := newCoreService()
	ctx := context.Background()
	if _, err := s.Create(ctx, coreSuper, coreBody(t, coreValid)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(ctx, "nope"); err == nil {
		t.Error("List: công ty sai phải lỗi")
	}
	l, err := s.List(ctx, coreCo)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(l.Val("channels").([]any)); n != 1 {
		t.Fatalf("List: %d kênh", n)
	}
	if js := coreJS(t, l); strings.Contains(js, "0a1b2c3d") {
		t.Errorf("List lộ webhook: %s", js)
	}
	if l, _ := s.List(ctx, coreOther); len(l.Val("channels").([]any)) != 0 {
		t.Error("List: công ty khác không được thấy kênh")
	}

	// webhookUrl "" = giữ nguyên; chỉ khoá gửi lên được sửa
	r, err := s.Update(ctx, 1, coreBody(t, `{"name":"Nhóm mới","webhookUrl":"","active":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("name") != "Nhóm mới" || r.Val("active") != false || r.Val("nextRunAt") != nil {
		t.Errorf("Update: %s", coreJS(t, r))
	}
	if repo.rows[1].WebhookURL != coreHook || len(repo.rows[1].Contents) != 2 {
		t.Errorf("Update đổi khoá không gửi: %+v", repo.rows[1])
	}
	if want := `{"ten":"Nhóm mới","active":false,"cap_nhat":"2026-11-28T03:00:00.000Z"}`; repo.patches[0] != want {
		t.Errorf("patch %s, cần %s", repo.patches[0], want)
	}
	hook2 := "https://open.feishu.cn/open-apis/bot/v2/hook/zzzzzzzz9876"
	r, err = s.Update(ctx, 1, coreBody(t, `{"webhookUrl":"`+hook2+`","contents":["ncc_moi"],"schedule":[{"dow":7,"time":"8:5"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if repo.rows[1].WebhookURL != hook2 || r.Val("webhookMasked") != "https://open.feishu.cn/…/hook/****9876" ||
		coreJS(t, r.Val("schedule")) != `[{"dow":7,"time":"08:05"}]` || coreJS(t, r.Val("contents")) != `["ncc_moi"]` {
		t.Errorf("Update 2: %s", coreJS(t, r))
	}
	// thân rỗng: không ghi, trả kênh hiện tại
	n := len(repo.patches)
	if _, err := s.Update(ctx, 1, omap.New()); err != nil || len(repo.patches) != n {
		t.Errorf("Update rỗng: err %v, %d lần ghi", err, len(repo.patches)-n)
	}
	errCases := []struct {
		name string
		id   int64
		body string
		st   int
		msg  string
	}{
		{"id sai", 0, `{}`, 400, msgBadID},
		{"không có", 42, `{}`, 404, msgNotFound},
		{"tên rỗng", 1, `{"name":""}`, 400, msgNoName},
		{"webhook lạ", 1, `{"webhookUrl":"http://open.larksuite.com/open-apis/bot/v2/hook/abcdefgh1234"}`, 400, msgBadWebhook},
		{"nội dung rỗng", 1, `{"contents":[]}`, 400, msgNoContents},
		{"lịch rỗng", 1, `{"schedule":[]}`, 400, msgNoSlots},
		{"active null", 1, `{"active":null}`, 400, msgBadActive},
	}
	for _, c := range errCases {
		_, err := s.Update(ctx, c.id, coreBody(t, c.body))
		coreWantErr(t, "Update "+c.name, err, c.st, c.msg)
	}

	_, err = s.Delete(ctx, 42)
	coreWantErr(t, "Delete không có", err, 404, msgNotFound)
	d, err := s.Delete(ctx, 1)
	if err != nil || coreJS(t, d) != `{"ok":true}` || repo.rows[1] != nil {
		t.Errorf("Delete: %v %v", d, err)
	}
}

func TestCorePreview(t *testing.T) {
	s, repo, content := newCoreService()
	ctx := context.Background()
	if _, err := s.Create(ctx, coreSuper, coreBody(t, coreValid)); err != nil {
		t.Fatal(err)
	}
	// tạo 27 ngày trước, chưa gửi -> khoảng bị giới hạn 7 ngày
	r, err := s.Preview(ctx, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("from") != "2026-11-21T03:00:00.000Z" || r.Val("to") != "2026-11-28T03:00:00.000Z" {
		t.Errorf("khoảng %v - %v", r.Val("from"), r.Val("to"))
	}
	if got := coreJS(t, r.Val("counts")); got != `{"du_an_moi":2,"sp_moi":2}` {
		t.Errorf("counts %s", got)
	}
	if _, ok := r.Val("card").(*omap.Map); !ok || r.Val("text") == "" {
		t.Errorf("thiếu card / text: %s", coreJS(t, r))
	}
	if strings.Join(r.Keys(), ",") != "from,to,counts,text,card" {
		t.Errorf("khoá %v", r.Keys())
	}
	if len(repo.results) != 0 {
		t.Error("Preview không được ghi kết quả gửi")
	}
	for _, c := range content.calls {
		if !strings.Contains(c, coreCo+" 2026-11-21T03:00:00.000Z 2026-11-28T03:00:00.000Z") {
			t.Errorf("hỏi dữ liệu sai: %s", c)
		}
	}
	// đã gửi 2 ngày trước -> từ lần gửi đó
	sent := coreNow.Add(-48 * time.Hour)
	repo.rows[1].LastSentAt = &sent
	r, _ = s.Preview(ctx, 1, nil)
	if r.Val("from") != "2026-11-26T03:00:00.000Z" {
		t.Errorf("from sau lần gửi: %v", r.Val("from"))
	}
	_, err = s.Preview(ctx, 7, nil)
	coreWantErr(t, "Preview không có", err, 404, msgNotFound)
}

func TestCoreSendNow(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	reply := `{"code":0,"msg":"success"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, r.URL.Path+" "+string(b))
		rep := reply
		mu.Unlock()
		_, _ = io.WriteString(w, rep)
	}))
	defer srv.Close()

	s, repo, _ := newCoreService()
	ctx := context.Background()
	if _, err := s.Create(ctx, coreSuper, coreBody(t, coreValid)); err != nil {
		t.Fatal(err)
	}
	repo.rows[1].WebhookURL = srv.URL + "/open-apis/bot/v2/hook/tok12345"

	// URL httptest không qua validateWebhook: không gửi, ghi lỗi
	r, err := s.SendNow(ctx, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("ok") != false || r.Val("error") != msgBadWebhook || len(bodies) != 0 {
		t.Errorf("URL lạ: %s, %d lần gửi", coreJS(t, r), len(bodies))
	}

	s.validateURL = func(string) error { return nil }
	r, err = s.SendNow(ctx, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := coreJS(t, r); got != `{"ok":true,"sentAt":"2026-11-28T03:00:00.000Z","error":""}` {
		t.Errorf("gửi ok: %s", got)
	}
	if len(bodies) != 1 || !strings.HasPrefix(bodies[0], `/open-apis/bot/v2/hook/tok12345 {"msg_type":"interactive","card":{`) {
		t.Errorf("thân gửi: %v", bodies)
	}
	if ch := repo.rows[1]; ch.LastSentAt == nil || !ch.LastSentAt.Equal(coreNow) || ch.LastStatus != "ok" {
		t.Errorf("kết quả lưu: %+v", ch)
	}

	reply = `{"code":19021,"msg":"sign match fail"}`
	s.now = func() time.Time { return coreNow.Add(time.Hour) }
	r, _ = s.SendNow(ctx, 1, nil)
	if r.Val("ok") != false || r.Val("sentAt") != nil || r.Val("error") != "Lark từ chối (mã 19021): sign match fail" {
		t.Errorf("Lark từ chối: %s", coreJS(t, r))
	}
	ch := repo.rows[1]
	if !ch.LastSentAt.Equal(coreNow) || ch.LastStatus != "error" || ch.LastError != "Lark từ chối (mã 19021): sign match fail" {
		t.Errorf("lỗi không được đổi lastSentAt: %+v", ch)
	}
	want := []string{
		"2026-11-28T03:00:00.000Z error " + msgBadWebhook,
		"2026-11-28T03:00:00.000Z ok ",
		"2026-11-28T04:00:00.000Z error Lark từ chối (mã 19021): sign match fail",
	}
	if strings.Join(repo.results, "|") != strings.Join(want, "|") {
		t.Errorf("SaveSendResult\n có:  %v\n cần: %v", repo.results, want)
	}
	// kênh trả ra không bao giờ có URL thật
	l, _ := s.List(ctx, coreCo)
	if js := coreJS(t, l); strings.Contains(js, srv.URL) || strings.Contains(js, "tok12345") {
		t.Errorf("List lộ webhook: %s", js)
	}
	_, err = s.SendNow(ctx, 0, nil)
	coreWantErr(t, "SendNow id sai", err, 400, msgBadID)
}

func TestCoreSendChannelWindow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":0}`)
	}))
	defer srv.Close()
	s, repo, content := newCoreService()
	s.validateURL = func(string) error { return nil }
	sent := coreNow.Add(-3 * time.Hour)
	ch := &Channel{ID: 5, CompanyID: coreCo, Name: "x", WebhookURL: srv.URL, Contents: []string{KeyNccMoi},
		Schedule: []Slot{{Dow: 6, Time: "10:00"}}, Active: true, LastSentAt: &sent, CreatedAt: coreCreated}
	repo.rows[5] = coreCopy(ch)
	if err := s.sendChannel(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	if len(content.calls) != 1 || content.calls[0] != "NewSuppliers "+coreCo+" 2026-11-28T00:00:00.000Z 2026-11-28T03:00:00.000Z" {
		t.Errorf("hỏi dữ liệu: %v", content.calls)
	}
	if len(repo.results) != 1 || repo.results[0] != "2026-11-28T03:00:00.000Z ok " {
		t.Errorf("kết quả: %v", repo.results)
	}
}

func TestCorePreviewCustomRange(t *testing.T) {
	s, repo, content := newCoreService()
	ctx := context.Background()
	if _, err := s.Create(ctx, coreSuper, coreBody(t, coreValid)); err != nil {
		t.Fatal(err)
	}
	repo.rows[1].Contents = []string{KeyDuAnMoi, KeyBaoGiaTuan}
	r, err := s.Preview(ctx, 1, coreBody(t, `{"from":"2026-11-20T08:00:00+07:00","to":"2026-11-25T10:00:00+07:00"}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("from") != "2026-11-20T01:00:00.000Z" || r.Val("to") != "2026-11-25T03:00:00.000Z" {
		t.Errorf("khoảng tự chọn %v - %v", r.Val("from"), r.Val("to"))
	}
	if strings.Join(r.Keys(), ",") != "from,to,counts,text,card" || coreJS(t, r.Val("counts")) != `{"du_an_moi":2,"bao_gia_tuan":2}` {
		t.Errorf("preview: %s", coreJS(t, r))
	}
	want := []string{
		"NewProjects " + coreCo + " 2026-11-20T01:00:00.000Z 2026-11-25T03:00:00.000Z",
		"WeekQuotations " + coreCo + " 2026-11-20T01:00:00.000Z 2026-11-25T03:00:00.000Z",
	}
	if strings.Join(content.calls, "|") != strings.Join(want, "|") {
		t.Errorf("hỏi dữ liệu\n có:  %v\n cần: %v", content.calls, want)
	}
	// thiếu to -> tới bây giờ
	content.calls = nil
	r, err = s.Preview(ctx, 1, coreBody(t, `{"from":"2026-11-27T00:00:00.000Z"}`))
	if err != nil || r.Val("from") != "2026-11-27T00:00:00.000Z" || r.Val("to") != "2026-11-28T03:00:00.000Z" {
		t.Errorf("thiếu to: %v %v", r, err)
	}
	// from rỗng / không có body -> khoảng cũ (7 ngày, bao_gia_tuan cũng 7 ngày)
	for _, body := range []*omap.Map{nil, omap.New(), coreBody(t, `{"from":null}`)} {
		content.calls = nil
		r, err = s.Preview(ctx, 1, body)
		if err != nil || r.Val("from") != "2026-11-21T03:00:00.000Z" || r.Val("to") != "2026-11-28T03:00:00.000Z" {
			t.Errorf("không chọn khoảng: %v %v", r, err)
		}
		if len(content.calls) != 2 || !strings.HasSuffix(content.calls[1], " 2026-11-21T03:00:00.000Z 2026-11-28T03:00:00.000Z") {
			t.Errorf("không chọn khoảng, hỏi dữ liệu: %v", content.calls)
		}
	}
	if len(repo.results) != 0 {
		t.Error("Preview không được ghi kết quả gửi")
	}
}

func TestCoreCustomRangeValidation(t *testing.T) {
	s, _, _ := newCoreService()
	ctx := context.Background()
	if _, err := s.Create(ctx, coreSuper, coreBody(t, coreValid)); err != nil {
		t.Fatal(err)
	}
	bad := []struct{ body, msg string }{
		{`{"from":"hôm qua"}`, msgBadTime},
		{`{"from":"2026-11-27"}`, msgBadTime},
		{`{"from":12345}`, msgBadTime},
		{`{"from":"2026-11-27T00:00:00Z","to":"x"}`, msgBadTime},
		{`{"to":"2026-11-27T00:00:00Z"}`, msgBadTime}, // có "đến" mà thiếu "từ"
		{`{"from":"","to":"2026-11-27T00:00:00Z"}`, msgBadTime},
		{`{"from":"2026-11-27T00:00:00Z","to":"2026-11-27T07:00:00+07:00"}`, msgTimeOrder},
		{`{"from":"2026-11-27T00:00:00Z","to":"2026-11-26T00:00:00Z"}`, msgTimeOrder},
		{`{"from":"2026-11-27T00:00:00Z","to":"2026-11-28T03:01:01Z"}`, msgTimeFuture},
		{`{"from":"2026-10-28T02:59:59Z"}`, msgTimeSpan},
	}
	for _, c := range bad {
		_, err := s.Preview(ctx, 1, coreBody(t, c.body))
		coreWantErr(t, "Preview "+c.body, err, 400, c.msg)
		_, err = s.SendNow(ctx, 1, coreBody(t, c.body))
		coreWantErr(t, "SendNow "+c.body, err, 400, c.msg)
	}
	// biên hợp lệ: đúng 31 ngày; to sau bây giờ dưới 1 phút
	for _, body := range []string{`{"from":"2026-10-28T03:00:00Z"}`, `{"from":"2026-11-27T00:00:00Z","to":"2026-11-28T03:00:59Z"}`} {
		if _, err := s.Preview(ctx, 1, coreBody(t, body)); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
}

func TestCoreSendNowCustomRange(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	reply := `{"code":0,"msg":"success"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		rep := reply
		mu.Unlock()
		_, _ = io.WriteString(w, rep)
	}))
	defer srv.Close()

	s, repo, content := newCoreService()
	s.validateURL = func(string) error { return nil }
	ctx := context.Background()
	if _, err := s.Create(ctx, coreSuper, coreBody(t, coreValid)); err != nil {
		t.Fatal(err)
	}
	repo.rows[1].WebhookURL = srv.URL + "/open-apis/bot/v2/hook/tok12345"
	body := `{"from":"2026-11-20T08:00:00+07:00","to":"2026-11-25T10:00:00+07:00"}`
	r, err := s.SendNow(ctx, 1, coreBody(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if got := coreJS(t, r); got != `{"ok":true,"sentAt":"2026-11-25T03:00:00.000Z","error":""}` {
		t.Errorf("gửi khoảng tự chọn: %s", got)
	}
	if len(bodies) != 1 || !strings.HasPrefix(bodies[0], `{"msg_type":"interactive","card":{`) {
		t.Errorf("thân gửi: %v", bodies)
	}
	for _, c := range content.calls {
		if !strings.HasSuffix(c, " 2026-11-20T01:00:00.000Z 2026-11-25T03:00:00.000Z") {
			t.Errorf("hỏi dữ liệu sai: %s", c)
		}
	}
	reply = `{"code":19021,"msg":"sign match fail"}`
	r, _ = s.SendNow(ctx, 1, coreBody(t, body))
	if r.Val("ok") != false || r.Val("sentAt") != nil || r.Val("error") != "Lark từ chối (mã 19021): sign match fail" {
		t.Errorf("Lark từ chối: %s", coreJS(t, r))
	}
	if ch := repo.rows[1]; len(repo.results) != 0 || ch.LastSentAt != nil || ch.LastStatus != "" || ch.LastError != "" {
		t.Errorf("gửi khoảng tự chọn không được ghi vào kênh: %v %+v", repo.results, ch)
	}
	// không có khoảng -> như cũ, có ghi kết quả
	reply = `{"code":0}`
	if r, _ = s.SendNow(ctx, 1, omap.New()); r.Val("ok") != true || len(repo.results) != 1 || repo.rows[1].LastSentAt == nil {
		t.Errorf("gửi theo khoảng cũ: %s %v", coreJS(t, r), repo.results)
	}
}

func TestBuildReportSectionRange(t *testing.T) {
	s, _, _ := newCoreService()
	ch := &Channel{CompanyID: coreCo, Contents: []string{KeySpMoi, KeyBaoGiaTuan}}
	from, to := coreNow.Add(-24*time.Hour), coreNow
	for _, custom := range []bool{false, true} {
		rep, err := s.buildReport(context.Background(), ch, from, to, custom)
		if err != nil {
			t.Fatal(err)
		}
		weekFrom := to.Add(-contentWeek)
		if custom {
			weekFrom = from
		}
		if sec := rep.Sections[0]; sec.Key != KeySpMoi || !sec.From.Equal(from) || !sec.To.Equal(to) {
			t.Errorf("custom=%v sp_moi: %v - %v", custom, sec.From, sec.To)
		}
		if sec := rep.Sections[1]; sec.Key != KeyBaoGiaTuan || !sec.From.Equal(weekFrom) || !sec.To.Equal(to) {
			t.Errorf("custom=%v bao_gia_tuan: %v - %v", custom, sec.From, sec.To)
		}
	}
}
