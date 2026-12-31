package requests

import (
	"context"
	"errors"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func (s *Service) replayCreate(ctx context.Context, a *actor.Actor, sc scope, idem *omap.Map, fingerprint string) (*omap.Map, error) {
	if jsval.Str(idem.Val("dau_van_tay")) != fingerprint {
		return nil, idempotencyConflict()
	}
	id := jsval.Str(idem.Val("don_id"))
	if id == "" {
		return nil, idempotencyConflict()
	}
	sub, err := s.repo.FindSubmission(ctx, id, false)
	if err != nil {
		return nil, s.fail(err)
	}
	if sub == nil || jsval.Str(sub.Val("nguoi_gui")) != sc.user {
		return nil, idempotencyConflict()
	}
	view, err := s.buildView(ctx, a, sub)
	if err != nil {
		return nil, s.fail(err)
	}
	return view, nil
}

func (s *Service) Create(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	in, err := parseSubmitBody(body)
	if err != nil {
		return nil, err
	}
	if in.HasSteps {
		for _, st := range in.Steps {
			for _, id := range st.ApproverIDs {
				if id == sc.user {
					return nil, badInput("Không thể chọn chính mình làm người duyệt")
				}
			}
		}
	}
	existing, err := s.repo.FindIdempotency(ctx, sc.user, in.IdempotencyKey)
	if err != nil {
		return nil, s.fail(err)
	}
	if existing != nil {
		return s.replayCreate(ctx, a, sc, existing, in.Fingerprint)
	}
	if in.Type == TypeReimbursement {
		if ref, ok := in.Fields.Val("advanceRefId").(string); ok && ref != "" {
			row, err := s.repo.FindAdvanceForRequester(ctx, sc.user, ref)
			if err != nil {
				return nil, s.fail(err)
			}
			if row == nil {
				return nil, badInput("Phiếu tạm ứng tham chiếu không hợp lệ")
			}
		}
	}
	policyRow, err := s.repo.GetPolicy(ctx, in.Type, false)
	if err != nil {
		return nil, s.fail(err)
	}
	if policyRow == nil || !jsval.Truthy(policyRow.Val("bat")) {
		return nil, policyNotConfigured()
	}
	rp, err := s.resolvePolicyForActor(ctx, policyRow, sc.user)
	if err != nil {
		return nil, s.fail(err)
	}
	if rp == nil || len(rp.Steps) == 0 {
		return nil, policyNotConfigured()
	}
	steps := rp.Steps
	if in.HasSteps {
		steps, err = s.resolveCustomSteps(ctx, in.Steps, sc.user)
		if err != nil {
			return nil, s.fail(err)
		}
	}
	requesterName, err := s.actorName(ctx, a)
	if err != nil {
		return nil, s.fail(err)
	}
	now := s.nowTS()
	var created *omap.Map
	var createdID string
	err = s.repo.Tx(ctx, func(txCtx context.Context) error {
		subRow := omap.Of(
			"loai", in.Type,
			"nguoi_gui", sc.user,
			"ten_nguoi_gui", requesterName,
			"tieu_de", in.Title,
			"ly_do", in.Reason,
			"trang_thai", "pending",
			"phien_ban", 1,
			"phien_ban_chinh_sach", rp.Version,
			"ngay_tao", now,
			"cap_nhat", now,
			"xu_ly_luc", nil,
		)
		sub, err := s.repo.InsertSubmission(txCtx, subRow)
		if err != nil {
			return err
		}
		if sub == nil || jsval.Str(sub.Val("id")) == "" {
			return errors.New("requests: insert submission không trả id")
		}
		created = sub
		createdID = jsval.Str(sub.Val("id"))
		detail, err := detailRowFor(in.Type, in.Fields)
		if err != nil {
			return err
		}
		detail.Set("don_id", createdID)
		if err := s.repo.InsertDetail(txCtx, in.Type, detail); err != nil {
			return err
		}
		stepRows := make([]*omap.Map, len(steps))
		for i, st := range steps {
			state := "waiting"
			if i == 0 {
				state = "active"
			}
			approvers := make([]any, len(st.Approvers))
			for j, ap := range st.Approvers {
				approvers[j] = omap.Of("id", ap.ID, "name", ap.Name)
			}
			stepRows[i] = omap.Of(
				"don_id", createdID,
				"buoc_so", i+1,
				"nhan", st.Label,
				"trang_thai", state,
				"nguoi_duyet", approvers,
				"nguoi_gui", sc.user,
				"ngay_tao_don", now,
			)
		}
		if err := s.repo.InsertSteps(txCtx, stepRows); err != nil {
			return err
		}
		eventRow := omap.Of(
			"don_id", createdID,
			"su_kien", "created",
			"buoc_so", nil,
			"nguoi_thuc_hien", sc.user,
			"ten_nguoi_thuc_hien", requesterName,
			"ghi_chu", nil,
			"thoi_diem", now,
		)
		if err := s.repo.InsertEvent(txCtx, eventRow); err != nil {
			return err
		}
		idemRow := omap.Of(
			"nguoi_gui", sc.user,
			"khoa", in.IdempotencyKey,
			"dau_van_tay", in.Fingerprint,
			"don_id", createdID,
			"ngay_tao", now,
		)
		if err := s.repo.InsertIdempotency(txCtx, idemRow); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if database.CodeOf(err) == "23505" {
			existing, e2 := s.repo.FindIdempotency(ctx, sc.user, in.IdempotencyKey)
			if e2 == nil && existing != nil {
				return s.replayCreate(ctx, a, sc, existing, in.Fingerprint)
			}
		}
		return nil, s.fail(err)
	}
	view, err := s.buildView(ctx, a, created)
	if err != nil {
		return nil, s.fail(err)
	}
	s.audit(ctx, a, "request_create", "Tạo phiếu "+in.Type+" #"+createdID)
	return view, nil
}
