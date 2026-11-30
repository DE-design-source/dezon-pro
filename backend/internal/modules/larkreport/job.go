package larkreport

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/platform/logger"
)

const jobLogTag = "kênh Lark"

// RunDueLarkChannels (contracts.LarkScheduler, job mỗi phút): với mỗi kênh đang bật, buổi gần nhất tới hạn mà chưa gửi
// thì giành buổi đó bằng ClaimSlot (chống gửi trùng giữa các lượt / tiến trình) rồi mới gửi. Lỗi của 1 kênh không chặn
// kênh khác; trả về gộp các lỗi (nil = không lỗi). Log không bao giờ in Webhook URL.
func (s *Service) RunDueLarkChannels(ctx context.Context, now time.Time) error {
	chs, err := s.repo.ListActiveChannels(ctx)
	if err != nil {
		return fmt.Errorf("đọc danh sách kênh Lark: %w", err)
	}
	var errs []error
	for _, ch := range chs {
		if ch == nil || !ch.Active {
			continue
		}
		if err := s.runChannel(ctx, ch, now); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Service) runChannel(ctx context.Context, ch *Channel, now time.Time) (err error) {
	key, _, ok := dueSlot(ch.Schedule, now, ch.LastSlot, ch.CreatedAt)
	if !ok {
		return nil
	}
	who := "kênh " + strconv.FormatInt(ch.ID, 10) + " (" + ch.Name + ", công ty " + ch.CompanyID + ")"
	claimed, err := s.repo.ClaimSlot(ctx, ch.ID, key)
	if err != nil {
		msg := jobErrText(ch, err)
		logger.Error(jobLogTag, who, "không giành được buổi", key+":", msg)
		return errors.New(who + ": " + msg)
	}
	if !claimed {
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			msg := jobErrText(ch, fmt.Errorf("%v", r))
			logger.Error(jobLogTag, who, "lỗi khi gửi buổi", key+":", msg)
			err = errors.New(who + ": " + msg)
		}
	}()
	if err := s.sendChannel(ctx, ch); err != nil {
		msg := jobErrText(ch, err)
		logger.Error(jobLogTag, who, "gửi buổi", key, "thất bại:", msg)
		return errors.New(who + ": " + msg)
	}
	logger.Info(jobLogTag, who, "đã gửi buổi", key)
	return nil
}

// jobErrText: chuỗi lỗi an toàn để log - bỏ lớp *url.Error (có in URL) và che Webhook URL nếu vẫn còn trong chuỗi.
func jobErrText(ch *Channel, err error) string {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		err = ue.Err
	}
	msg := err.Error()
	if ch.WebhookURL != "" {
		msg = strings.ReplaceAll(msg, ch.WebhookURL, "***")
	}
	return msg
}
