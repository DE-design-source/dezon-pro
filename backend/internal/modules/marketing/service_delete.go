package marketing

import (
	"context"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// undoWindow: thời gian máy chủ còn nhận hoàn tác (nút ở giao diện hiện 10 giây, phần dư bù mạng chậm).
const undoWindow = 30 * time.Second

// DeleteTask: Head xoá việc ở mọi trạng thái, mọi đồng hồ của việc dừng. updatedAt = của bản đang thấy; việc đã đổi sau đó -> 409, không xoá.
// Xoá mềm: người, bản nộp, trao đổi, lịch sử còn nguyên để hoàn tác. -> {id}.
func (s *Service) DeleteTask(ctx context.Context, a *actor.Actor, rawID, updatedAt string) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được xoá việc"); err != nil {
		return nil, err
	}
	id, err := taskID(ctx, rawID)
	if err != nil {
		return nil, err
	}
	if updatedAt == "" {
		return nil, apperr.BadRequest(msgNoSeen)
	}
	err = s.tx(ctx, func(ctx context.Context) error {
		task, err := s.repo.GetTask(ctx, id, true)
		if err != nil {
			return err
		}
		if task == nil {
			return errNoTask
		}
		if jsval.Str(task.Val("cap_nhat")) != updatedAt {
			return errStale
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if err := s.repo.LockRunningIn(ctx, id); err != nil {
			return err
		}
		at := s.nowISO()
		if err := s.repo.EndRunningIn(ctx, id, "", at); err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("xoa_luc", at, "nguoi_xoa", actorID(a), "cap_nhat", at)); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "xoá việc")
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("id", id), nil
}

// RestoreTask: Head hoàn tác việc vừa xoá, quá undoWindow -> 409. Đồng hồ đã dừng thì không chạy lại; việc chưa bị xoá thì không đổi gì.
// -> chi tiết việc.
func (s *Service) RestoreTask(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được hoàn tác xoá việc"); err != nil {
		return nil, err
	}
	id, err := taskID(ctx, rawID)
	if err != nil {
		return nil, err
	}
	err = s.tx(ctx, func(ctx context.Context) error {
		task, err := s.repo.DeletedTask(ctx, id)
		if err != nil || task == nil {
			return err // chưa bị xoá hoặc không có: đọc chi tiết bên dưới trả việc hoặc 404
		}
		gone, err := time.Parse(time.RFC3339Nano, jsval.Str(task.Val("xoa_luc")))
		if err != nil {
			return err
		}
		if s.now().Sub(gone) > undoWindow {
			return apperr.E(409, "Đã quá thời gian hoàn tác")
		}
		name, err := s.myName(ctx, a)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateTask(ctx, id, omap.Of("xoa_luc", nil, "nguoi_xoa", nil, "cap_nhat", s.nowISO())); err != nil {
			return err
		}
		return s.record(ctx, a, name, task.Val("id"), "hoàn tác xoá")
	})
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, a, id)
}
