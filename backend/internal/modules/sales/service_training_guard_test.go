package sales

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Trần lượt: 40 / người, 300 / công ty trong 24 giờ trượt; lượt lỗi không tính; bấm song song không vượt trần.
func TestTrainingTran(t *testing.T) {
	s, _, ai, ctx, a, id := trainFixture(t)
	base := s.now()
	now := base
	s.now = func() time.Time { return now }
	open := func(ctx context.Context, a *actor.Actor) error {
		now = now.Add(trainCooldown)
		_, err := s.TrainingSession(ctx, a, id, omap.New())
		return err
	}
	for i := range trainUserDay {
		if err := open(ctx, a); err != nil {
			t.Fatalf("lượt %d: %v", i, err)
		}
		ai.terr = errors.New("x")
		if err := open(ctx, a); i < trainUserDay-1 && status(err) != 502 {
			t.Fatalf("lượt lỗi %d: %v", i, err)
		}
		ai.terr = nil
	}
	n := ai.calls
	if err := open(ctx, a); status(err) != 429 || !strings.Contains(err.Error(), "40 lượt") || ai.calls != n {
		t.Errorf("quá trần người: %v", err)
	}
	user := func(i int) *actor.Actor {
		b := *a
		b.U = fmt.Sprintf("u%d", i)
		return &b
	}
	for i := range trainCompanyDay - trainUserDay {
		if err := open(ctx, user(i/30)); err != nil {
			t.Fatalf("công ty, lượt %d: %v", i, err)
		}
	}
	if err := open(ctx, user(99)); status(err) != 429 || !strings.Contains(err.Error(), "300 lượt") {
		t.Errorf("quá trần công ty: %v", err)
	}
	octx, oa := ctxAs("admin", "ct-2")
	oa.U = "khac"
	if err := open(octx, oa); err != nil {
		t.Errorf("công ty khác không bị ảnh hưởng: %v", err)
	}
	now = now.Add(trainWindow)
	if err := open(ctx, a); err != nil || len(s.trainUse) != 2 {
		t.Errorf("qua 24 giờ phải dùng lại được và dọn map: %v %d", err, len(s.trainUse))
	}
	// song song: cùng 1 lúc chỉ 1 lượt giữ được chỗ của 1 người; nhiều người không vượt trần công ty
	s.trainUse = nil
	var wg sync.WaitGroup
	var same, many atomic.Int32
	for i := range 400 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := s.trainReserve(octx, oa); err == nil {
				same.Add(1)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := s.trainReserve(ctx, user(i)); err == nil {
				many.Add(1)
			}
		}()
	}
	wg.Wait()
	if same.Load() != 1 || many.Load() != trainCompanyDay {
		t.Errorf("song song: %d %d", same.Load(), many.Load())
	}
}

func TestTrainPublic(t *testing.T) {
	nfd := norm.NFD.String("Ghi chú Nội Bộ:")
	for in, want := range map[string]string{
		"Đã gửi mẫu\nNỘI BỘ: ép cọc\nkhách dễ chốt\n- giảm 5%": "Đã gửi mẫu",
		"a\r\n" + nfd + " x\r\ny\r\n \r\nHẹn thứ 7":            "a|Hẹn thứ 7",
		strings.Repeat("dài ", 300) + "nội  bộ\nẩn":            "",
		"nội thất bộ bàn":                                      "nội thất bộ bàn",
	} {
		if got := strings.Join(trainPublic(in), "|"); got != want {
			t.Errorf("%q -> %q", in, got)
		}
	}
	in := &insightIn{acts: []*omap.Map{omap.Of("loai", "call", "ngay", "2026-10-01", "tieu_de", "Họp nội bộ", "noi_dung", "bí mật")}}
	if got := trainHistory(in); !strings.HasSuffix(got, "- 2026-10-01 Gọi điện\n") {
		t.Errorf("lần trao đổi toàn nội bộ: %q", got)
	}
}

func TestTrainSystemLimit(t *testing.T) {
	today := time.Date(2026, 12, 1, 0, 0, 0, 0, vn)
	for _, sc := range trainScenarios {
		sys := trainSystem(strings.Repeat("ă", 50000), "Khách", "nu", sc, today)
		if utf8.RuneCountInString(sys) != trainSysMax || !strings.Contains(sys, dataClose+"\nBắt đầu:") {
			t.Errorf("%s: dài %d", sc.id, utf8.RuneCountInString(sys))
		}
	}
	for _, x := range [][3]string{{"Anh Ninh", "nam", "anh"}, {"Anh Thư", "nu", "mình"}, {"Nguyễn Thị Lan", "nu", "chị"}, {"Trần Văn Nam", "nam", "anh"},
		{"Bác Tư", "nu", "bác"}, {"Bà Năm", "nu", "tôi"}, {"Công ty ABC", "nam", "mình"}, {"Văn", "nam", "mình"}, {"", "nu", "mình"}} {
		if got := trainSelf(x[0], x[1]); !strings.HasPrefix(got, `xưng "`+x[2]+`"`) {
			t.Errorf("%v: %s", x, got)
		}
	}
	for in, want := range map[string]string{"gọi 0901.234.567 nhé": "gọi (số điện thoại) nhé", "+84 901 234 567": "(số điện thoại)", "84901234567": "(số điện thoại)",
		"giá 1.050.000.000 đ": "giá 1.050.000.000 đ", "ngân sách 84.000.000.000": "ngân sách 84.000.000.000", "a.b@c.com.vn": "(email)", "200m2": "200m2",
		"CCCD 079090001234": "CCCD (số giấy tờ)", "079090001234": "(số giấy tờ)", "079 090 001 234": "(số giấy tờ)", "CMND: 212345678": "CMND: (số giấy tờ)",
		norm.NFD.String("căn cước số 079090001234"): "căn cước số (số giấy tờ)",
		"0901234567-0912345678":                     "(số điện thoại)-(số điện thoại)", "0901234567,0912345678": "(số điện thoại),(số điện thoại)",
		"0901234567.0912345678": "(số điện thoại).(số điện thoại)", "0901 234 567-0912 345 678": "(số điện thoại)-(số điện thoại)",
		"0901234567, 0912345678/0933333333": "(số điện thoại), (số điện thoại)/(số điện thoại)",
		"Anh Nam-0901234567":                "Anh Nam-(số điện thoại)", "gọi (028) 38221234 nhé": "gọi (số điện thoại) nhé", "(+84) 901234567": "(số điện thoại)",
		"0084901234567": "(số điện thoại)", "+84 (0) 901 234 567": "(số điện thoại)", "sđt.0901234567": "sđt.(số điện thoại)",
		"3,100,000,000": "3,100,000,000", "3.100.000.000": "3.100.000.000", "từ 2.000.000.000-3.050.000.000 đ": "từ 2.000.000.000-3.050.000.000 đ",
		"1,050,000,000 và 900.000.000": "1,050,000,000 và 900.000.000", "ngày 2026-08-12 2026-08-13": "ngày 2026-08-12 2026-08-13", "3500000000": "3500000000"} {
		if got := trainClean(in, 100); got != want {
			t.Errorf("%q -> %q", in, got)
		}
	}
}
