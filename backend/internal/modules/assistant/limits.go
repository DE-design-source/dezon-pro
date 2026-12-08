package assistant

import (
	"sync"
	"time"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
)

const (
	defaultDailyLimit = 200
	minGap            = 2 * time.Second
	maxKeys           = 1000
)

// vn: giờ Việt Nam, để "một ngày" của giới hạn câu hỏi tính theo ngày ở VN.
var vn = time.FixedZone("ICT", 7*3600)

// limiter: giới hạn câu hỏi theo tài khoản, giữ trong RAM (khởi động lại server thì đếm lại từ đầu).
//   - mỗi tài khoản chỉ 1 câu đang chạy;
//   - 2 lần gửi cách nhau ít nhất 2 giây;
//   - tối đa max câu mỗi ngày (giờ VN). Câu lỗi sau khi đã nhận vẫn tính lượt.
type limiter struct {
	mu    sync.Mutex
	max   int
	day   string
	slots map[string]*slot
}

type slot struct {
	busy bool
	last time.Time
	n    int
}

func newLimiter(max int) *limiter {
	if max <= 0 {
		max = defaultDailyLimit
	}
	return &limiter{max: max, slots: map[string]*slot{}}
}

func dayOf(t time.Time) string { return t.In(vn).Format("2006-01-02") }

// roll: sang ngày mới thì bỏ số đếm cũ (giữ câu đang chạy); quá maxKeys khoá thì bỏ khoá không chạy và đã gửi quá 2 giây.
// Gọi khi đang giữ mu.
func (l *limiter) roll(now time.Time) {
	if d := dayOf(now); d != l.day {
		l.day = d
		for k, s := range l.slots {
			if s.busy {
				s.n = 0
			} else {
				delete(l.slots, k)
			}
		}
	}
	if len(l.slots) > maxKeys {
		for k, s := range l.slots {
			if !s.busy && now.Sub(s.last) >= minGap {
				delete(l.slots, k)
			}
		}
	}
}

// remaining: số câu còn hỏi được hôm nay của key.
func (l *limiter) remaining(key string, now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll(now)
	if s := l.slots[key]; s != nil {
		return max(l.max-s.n, 0)
	}
	return l.max
}

// acquire: nhận 1 câu của key; trả hàm nhả (gọi khi câu xong) và số lượt còn lại sau câu này.
func (l *limiter) acquire(key string, now time.Time) (func(), int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll(now)
	s := l.slots[key]
	if s == nil {
		s = &slot{}
		l.slots[key] = s
	}
	if s.busy {
		return nil, 0, apperr.E(429, "Đang trả lời câu trước, đợi một chút")
	}
	if !s.last.IsZero() && now.Sub(s.last) < minGap {
		return nil, 0, apperr.E(429, "Gửi quá nhanh, đợi một chút")
	}
	if s.n >= l.max {
		return nil, 0, apperr.E(429, "Đã hết lượt hỏi trợ lý hôm nay (tối đa "+jsval.NumberToString(float64(l.max))+" câu), thử lại vào ngày mai")
	}
	s.busy, s.last = true, now
	s.n++
	left := l.max - s.n
	return func() {
		l.mu.Lock()
		s.busy = false
		l.mu.Unlock()
	}, left, nil
}
