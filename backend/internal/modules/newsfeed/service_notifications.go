package newsfeed

import (
	"context"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var _ contracts.NotificationGate = (*Service)(nil)

func postRef(id float64) string { return "p:" + strconv.FormatInt(int64(id), 10) }
func commentRef(postID, commentID float64) string {
	return postRef(postID) + ":c:" + strconv.FormatInt(int64(commentID), 10)
}
func groupRef(id float64) string { return "g:" + strconv.FormatInt(int64(id), 10) }

// enqueueNotificationTx: ghi event thông báo vào outbox CÙNG transaction nghiệp vụ; payload chỉ có loại + tham chiếu
// opaque + thông tin tối thiểu, không chứa nội dung/tên nhóm/danh tính. dedupeKey chống trùng khi retry.
func (s *Service) enqueueNotificationTx(ctx context.Context, dedupeKey, recipientID, kind, title, body, refID, now string) error {
	if recipientID == "" || s.notifier == nil {
		return nil
	}
	payload := omap.Of("userId", recipientID, "kind", kind, "title", title, "body", body, "refId", refID, "dedupeKey", dedupeKey)
	return s.repo.InsertOutbox(ctx, omap.Of(
		"loai_su_kien", "notification.create",
		"khoa_chong_trung", dedupeKey,
		"du_lieu", payload,
		"trang_thai", "pending",
		"so_lan", float64(0),
		"chay_luc", now,
		"ngay_tao", now,
	))
}

func (s *Service) afterMutationNotify(ctx context.Context) {
	if s.notifier == nil {
		return
	}
	if _, err := s.ProcessOutbox(ctx, false); err != nil {
		logger.Error("newsfeed", "xử lý outbox thông báo lỗi:", err.Error())
	}
}

// ProcessOutbox: giao các event outbox đang chờ tới notifications.CreateOnce (idempotent theo dedupe key).
// Lỗi insert thật được giữ lại trong outbox (retry sau, tối đa 5 lần rồi failed), không rollback nghiệp vụ.
func (s *Service) ProcessOutbox(ctx context.Context, allTenants bool) (int, error) {
	if s.notifier == nil {
		return 0, nil
	}
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	now := s.nowISO()
	rows, err := s.repo.PendingOutbox(ctx, 100, now, allTenants)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, row := range rows {
		payload := jsval.AsMap(row.Val("du_lieu"))
		id := jsval.ToNumber(row.Val("id"))
		attempts := int(jsval.ToNumber(row.Val("so_lan"))) + 1
		if payload == nil {
			_ = s.repo.UpdateOutbox(ctx, id, omap.Of("trang_thai", "failed", "so_lan", float64(attempts),
				"loi_cuoi", "payload không hợp lệ"), allTenants)
			continue
		}
		companyID := jsval.Str(row.Val("cong_ty_id"))
		ctxTenant := tenant.With(context.WithoutCancel(ctx), tenant.Ctx{CongTyID: companyID, Role: "system"})
		notifRow := omap.Of(
			"user_id", jsval.Str(payload.Val("userId")),
			"kind", jsval.Str(payload.Val("kind")),
			"title", jsval.Str(payload.Val("title")),
			"body", jsval.Str(payload.Val("body")),
			"ref_id", jsval.Str(payload.Val("refId")),
			"is_read", false,
			"khoa_chong_trung", jsval.Str(payload.Val("dedupeKey")),
		)
		if err := s.notifier.CreateOnce(ctxTenant, notifRow); err != nil {
			status := "pending"
			if attempts >= 5 {
				status = "failed"
			}
			msg := err.Error()
			if len(msg) > 500 {
				msg = msg[:500]
			}
			_ = s.repo.UpdateOutbox(ctx, id, omap.Of(
				"trang_thai", status, "so_lan", float64(attempts), "loi_cuoi", msg,
				"chay_luc", jsval.ToISOString(s.now().Add(time.Duration(attempts)*30*time.Second)),
			), allTenants)
			continue
		}
		_ = s.repo.UpdateOutbox(ctx, id, omap.Of(
			"trang_thai", "done", "so_lan", float64(attempts), "xu_ly_luc", s.nowISO(), "loi_cuoi", "",
		), allTenants)
		processed++
	}
	return processed, nil
}

// StartOutboxWorker: worker nền retry outbox mọi công ty; dừng khi ctx huỷ (cmd/api gọi khi chạy server thật).
func (s *Service) StartOutboxWorker(ctx context.Context, interval time.Duration) {
	if s.notifier == nil {
		return
	}
	if interval <= 0 {
		interval = 15 * time.Second
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if _, err := s.ProcessOutbox(context.Background(), true); err != nil {
					logger.Error("newsfeed", "worker outbox thông báo lỗi:", err.Error())
				}
			}
		}
	}()
}

// NotificationVisible: bộ lọc ACL/tenant cho chuông thông báo (notifications.NotifList/NotifCount).
// Thông báo module khác (không phải nf_*) giữ nguyên; thông báo Newsfeed phải đúng công ty hiện tại và tài nguyên còn xem được.
func (s *Service) NotificationVisible(ctx context.Context, a *actor.Actor, n *omap.Map) (bool, error) {
	kind := jsval.Str(n.Val("kind"))
	if !strings.HasPrefix(kind, "nf_") {
		return true, nil
	}
	tenantID := jsval.Str(tenant.TenantID(ctx))
	if tenantID == "" || tenantID != jsval.Str(n.Val("cong_ty_id")) {
		return false, nil
	}
	if _, _, err := s.allow(ctx, a, "view"); err != nil {
		if st, _ := apperr.Status(err); st == 401 || st == 403 {
			return false, nil
		}
		return false, err
	}
	uid := jsval.Str(a.UID)
	ref := jsval.Str(n.Val("ref_id"))
	switch {
	case strings.HasPrefix(ref, "p:"):
		parts := strings.Split(ref, ":")
		postID, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || postID <= 0 {
			return false, nil
		}
		row, err := s.repo.GetPost(ctx, float64(postID), false)
		if err != nil {
			return false, err
		}
		ok, err := s.visiblePost(ctx, row, uid)
		if err != nil {
			return false, err
		}
		return ok, nil
	case strings.HasPrefix(ref, "g:"):
		parts := strings.Split(ref, ":")
		groupID, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || groupID <= 0 {
			return false, nil
		}
		group, err := s.repo.GetGroup(ctx, float64(groupID), false)
		if err != nil {
			return false, err
		}
		if !groupActive(group) {
			return false, nil
		}
		if kind == "nf_group_request_rejected" {
			// Chỉ đúng người đã gửi yêu cầu bị từ chối (kể cả khi sau đó đã rời/không còn là member).
			return s.repo.HasRejectedJoinRequest(ctx, float64(groupID), uid)
		}
		m, err := s.repo.GetMembership(ctx, float64(groupID), uid, false)
		if err != nil {
			return false, err
		}
		if m == nil || jsval.Str(m.Val("trang_thai")) != "active" {
			return false, nil
		}
		if kind == "nf_group_join_request" {
			role := jsval.Str(m.Val("vai_tro"))
			return role == "owner" || role == "admin", nil
		}
		return true, nil
	default:
		return false, nil
	}
}
