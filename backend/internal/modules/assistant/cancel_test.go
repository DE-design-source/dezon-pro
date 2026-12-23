package assistant

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/actor"
)

// waitAI: báo đã được gọi rồi chờ tới khi ctx bị huỷ, như Gemini đang trả lời lâu.
type waitAI struct {
	fakeAI
	started chan struct{}
}

func (w *waitAI) Chat(ctx context.Context, _, _ string, _ []gemini.Message, _ []gemini.Tool, _ gemini.ChatOptions) (*gemini.Reply, error) {
	w.started <- struct{}{}
	<-ctx.Done()
	return nil, ctx.Err()
}

// Bấm Dừng (client ngắt kết nối) phải huỷ câu đang chạy và nhả khoá, để hỏi câu mới được ngay.
func TestDisconnectReleasesSlot(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	fw, _ := mw.CreateFormFile("file", "sp.csv")
	_, _ = fw.Write([]byte("cot la 1,cot la 2\nBồn cầu X,abc\nLavabo Y,def\n"))
	_ = mw.Close()

	for _, x := range []struct{ path, ct, body string }{
		{"chat", "application/json", `{"messages":[{"role":"user","text":"xin chào"}]}`},
		{"spellcheck", mw.FormDataContentType(), form.String()},
		{"product-import", mw.FormDataContentType(), form.String()},
	} {
		t.Run(x.path, func(t *testing.T) {
			ai := &waitAI{started: make(chan struct{}, 1)}
			s := New(Deps{Access: &fakeAccess{}, Projects: newData(), ProjectList: newData(),
				Products: &spellSpData{fakeData: newData(), canEdit: true}, AI: ai, Now: (&clock{t: time.Now()}).now})
			e := gin.New()
			e.Use(middleware.JSONBody(middleware.JSONBodyLimit), func(c *gin.Context) {
				actor.Set(c, staff)
				c.Request = c.Request.WithContext(middleware.RequestContext(c.Request, staff))
			})
			s.RegisterRoutes(e.Group("/api/v1"))
			srv := httptest.NewServer(e)
			defer srv.Close()

			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			req, _ := http.NewRequestWithContext(ctx, "POST", srv.URL+"/api/v1/assistant/qs/"+x.path, strings.NewReader(x.body))
			req.Header.Set("Content-Type", x.ct)
			done := make(chan struct{})
			go func() {
				defer close(done)
				if res, err := http.DefaultClient.Do(req); err == nil {
					t.Errorf("không tới được Gemini: HTTP %d", res.StatusCode)
					_ = res.Body.Close()
				}
			}()
			select {
			case <-ai.started:
			case <-done:
				t.FailNow()
			}
			stop()
			<-done
			for end := time.Now().Add(3 * time.Second); ; time.Sleep(5 * time.Millisecond) {
				s.lim.mu.Lock()
				busy := s.lim.slots[limitKey(staff)].busy
				s.lim.mu.Unlock()
				if !busy {
					return
				}
				if time.Now().After(end) {
					t.Fatal("client đã ngắt mà câu cũ vẫn giữ khoá")
				}
			}
		})
	}
}
