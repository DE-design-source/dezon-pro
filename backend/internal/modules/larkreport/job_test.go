package larkreport

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// schedRepo: kho kênh giả cho job (chỉ cài các hàm job / sendChannel dùng; hàm khác gọi tới sẽ panic).
type schedRepo struct {
	Repository
	mu       sync.Mutex
	chs      []*Channel
	listErr  error
	claimErr map[int64]error
	last     map[int64]string // last_slot trong "database"
	claims   []string         // "id=key" mỗi lần giành được
	results  map[int64][]bool // kết quả gửi đã ghi
}

func (r *schedRepo) ListActiveChannels(context.Context) ([]*Channel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]*Channel, 0, len(r.chs))
	for _, ch := range r.chs {
		if !ch.Active {
			continue
		}
		c := *ch
		c.LastSlot = r.last[ch.ID]
		out = append(out, &c)
	}
	return out, nil
}

func (r *schedRepo) ClaimSlot(_ context.Context, id int64, key string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.claimErr[id]; err != nil {
		return false, err
	}
	if r.last[id] == key {
		return false, nil
	}
	r.last[id] = key
	r.claims = append(r.claims, strconv.FormatInt(id, 10)+"="+key)
	return true, nil
}

func (r *schedRepo) SaveSendResult(_ context.Context, id int64, ok bool, _ time.Time, _ string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.results[id] = append(r.results[id], ok)
	return nil
}

func (r *schedRepo) CompanyName(_ context.Context, companyID string) (string, error) {
	return "Công ty " + companyID, nil
}

// schedContent: dữ liệu giả, mỗi mục 1 dòng.
type schedContent struct{}

func schedItems(title string) ([]Item, int, error) {
	return []Item{{Title: title, Sub: "test", At: time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)}}, 1, nil
}

func (schedContent) NewProjects(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("Dự án A")
}
func (schedContent) UpdatedProjects(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("Dự án B")
}
func (schedContent) NewProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("Sản phẩm A")
}
func (schedContent) UpdatedProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("Sản phẩm B")
}
func (schedContent) NewSuppliers(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("NCC A")
}
func (schedContent) WeekQuotations(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("Báo giá A")
}
func (schedContent) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return schedItems("Sản phẩm C")
}

// schedHook: webhook Lark giả; đường dẫn /fail trả 500, còn lại {"code":0}.
type schedHook struct {
	mu   sync.Mutex
	hits map[string]int
	srv  *httptest.Server
}

func newSchedHook(t *testing.T) *schedHook {
	h := &schedHook{hits: map[string]int{}}
	h.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		// 1 lần gửi báo cáo có thể là 2 thẻ (> 5 bảng: Report.Cards); thẻ "(2/2)" không tính thêm lần gửi
		if !strings.Contains(string(body), "(2/2)") {
			h.mu.Lock()
			h.hits[r.URL.Path]++
			h.mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(r.URL.Path, "/fail") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":9499,"msg":"lỗi giả"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"success","StatusCode":0,"StatusMessage":"success"}`))
	}))
	t.Cleanup(h.srv.Close)
	return h
}

func (h *schedHook) count(path string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.hits[path]
}

func schedService(repo *schedRepo, h *schedHook, now time.Time) *Service {
	return &Service{
		repo:        repo,
		content:     schedContent{},
		client:      h.srv.Client(),
		validateURL: func(string) error { return nil },
		now:         func() time.Time { return now },
	}
}

func schedChannel(id int64, path string, sched []Slot, created time.Time) *Channel {
	return &Channel{ID: id, CompanyID: "ct" + strconv.FormatInt(id, 10), Name: "Kênh " + strconv.FormatInt(id, 10), WebhookURL: path,
		Contents: append([]string(nil), ContentKeys...), Schedule: sched, Active: true, CreatedAt: created, UpdatedAt: created}
}

func TestRunDueLarkChannels(t *testing.T) {
	h := newSchedHook(t)
	created := time.Date(2026, 11, 1, 0, 0, 0, 0, vnZone)
	mon8 := []Slot{{1, "08:00"}}
	repo := &schedRepo{last: map[int64]string{}, results: map[int64][]bool{}, claimErr: map[int64]error{}}
	repo.chs = []*Channel{
		schedChannel(1, h.srv.URL+"/ok1", mon8, created),
		schedChannel(2, h.srv.URL+"/fail2", mon8, created),                                    // gửi lỗi -> không chặn kênh khác
		schedChannel(3, h.srv.URL+"/ok3", []Slot{{1, "17:00"}}, created),                      // chưa tới giờ
		schedChannel(4, h.srv.URL+"/ok4", mon8, created),                                      // ClaimSlot lỗi
		schedChannel(5, h.srv.URL+"/ok5", mon8, created),                                      // đang tắt
		schedChannel(6, h.srv.URL+"/ok6", mon8, time.Date(2026, 11, 30, 8, 30, 0, 0, vnZone)), // tạo sau giờ buổi
		schedChannel(7, h.srv.URL+"/ok7", nil, created),                                       // không có buổi nào
	}
	repo.chs[4].Active = false
	repo.claimErr[4] = errors.New("database bận")

	now := time.Date(2026, 11, 30, 8, 1, 0, 0, vnZone)
	s := schedService(repo, h, now)
	err := s.RunDueLarkChannels(context.Background(), now)
	if err == nil {
		t.Fatal("kênh 2 gửi lỗi, kênh 4 giành buổi lỗi: phải trả lỗi gộp")
	}
	if msg := err.Error(); !strings.Contains(msg, "kênh 2") || !strings.Contains(msg, "kênh 4") || strings.Contains(msg, h.srv.URL) {
		t.Errorf("lỗi gộp: %q (cần nhắc kênh 2, 4 và không lộ Webhook URL)", msg)
	}
	sort.Strings(repo.claims)
	if got := strings.Join(repo.claims, "|"); got != "1=2026-11-30 08:00|2=2026-11-30 08:00" {
		t.Errorf("buổi đã giành: %s", got)
	}
	for path, want := range map[string]int{"/ok1": 1, "/fail2": 1, "/ok3": 0, "/ok4": 0, "/ok5": 0, "/ok6": 0, "/ok7": 0} {
		if got := h.count(path); got != want {
			t.Errorf("%s nhận %d lần, cần %d", path, got, want)
		}
	}
	if r := repo.results[1]; len(r) != 1 || !r[0] {
		t.Errorf("kết quả kênh 1: %v (cần 1 lần ok)", r)
	}
	if r := repo.results[2]; len(r) != 1 || r[0] {
		t.Errorf("kết quả kênh 2: %v (cần 1 lần lỗi)", r)
	}

	// phút sau: buổi đã giành -> không gửi lại, kể cả kênh 2 vừa lỗi; kênh 4 hết lỗi thì gửi bù
	delete(repo.claimErr, 4)
	now = now.Add(time.Minute)
	s.now = func() time.Time { return now }
	if err := s.RunDueLarkChannels(context.Background(), now); err != nil {
		t.Errorf("lượt 2: %v", err)
	}
	for path, want := range map[string]int{"/ok1": 1, "/fail2": 1, "/ok4": 1} {
		if got := h.count(path); got != want {
			t.Errorf("lượt 2: %s nhận %d lần, cần %d", path, got, want)
		}
	}

	// hai tiến trình cùng chạy 1 phút: ClaimSlot chỉ cho 1 bên gửi
	repo.chs = []*Channel{schedChannel(8, h.srv.URL+"/ok8", []Slot{{1, "17:00"}}, created)}
	now = time.Date(2026, 11, 30, 17, 0, 5, 0, vnZone)
	s.now = func() time.Time { return now }
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.RunDueLarkChannels(context.Background(), now)
		}()
	}
	wg.Wait()
	if got := h.count("/ok8"); got != 1 {
		t.Errorf("chạy song song: gửi %d lần, cần 1", got)
	}

	// đọc danh sách lỗi -> trả lỗi, không gửi gì
	repo.listErr = errors.New("mất kết nối")
	if err := s.RunDueLarkChannels(context.Background(), now); err == nil || !strings.Contains(err.Error(), "mất kết nối") {
		t.Errorf("lỗi đọc danh sách: %v", err)
	}
}

func TestJobErrText(t *testing.T) {
	ch := &Channel{WebhookURL: "https://open.larksuite.com/open-apis/bot/v2/hook/bi-mat"}
	_, err := http.Get(ch.WebhookURL + "\x7f") // URL sai -> *url.Error có in URL
	if err == nil {
		t.Fatal("cần lỗi")
	}
	if msg := jobErrText(ch, err); strings.Contains(msg, "bi-mat") {
		t.Errorf("lộ URL: %q", msg)
	}
	if msg := jobErrText(ch, errors.New("gửi "+ch.WebhookURL+" lỗi")); msg != "gửi *** lỗi" {
		t.Errorf("che URL: %q", msg)
	}
}
