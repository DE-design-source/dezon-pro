package requests

import (
	"context"
	"errors"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type decisionInput struct {
	Version  int64
	Approved bool
	Note     any
}

func parseDecisionBody(body *omap.Map) (*decisionInput, error) {
	if body == nil {
		return nil, badInput("Thân yêu cầu phải là object")
	}
	if err := rejectUnknown(body, "version", "decision", "note"); err != nil {
		return nil, err
	}
	vv, ok := body.Get("version")
	if !ok {
		return nil, badInput("Thiếu version")
	}
	ver, err := parseIntJSON(vv, 1, 2147483647, "version")
	if err != nil {
		return nil, err
	}
	dv, ok := body.Get("decision")
	if !ok {
		return nil, badInput("Thiếu decision")
	}
	decision, ok := dv.(string)
	if !ok || (decision != "approve" && decision != "reject") {
		return nil, badInput("decision phải là approve hoặc reject")
	}
	var note any
	if nv, ok := body.Get("note"); ok {
		n, e := cleanText(nv, "note", false, true, maxReasonRunes)
		if e != nil {
			return nil, e
		}
		note = n
	}
	if decision == "reject" && note == nil {
		return nil, badInput("Vui lòng nhập lý do từ chối")
	}
	if decision == "approve" && note != nil {
		if strings.TrimSpace(note.(string)) == "" {
			note = nil
		}
	}
	return &decisionInput{Version: ver, Approved: decision == "approve", Note: note}, nil
}

func (s *Service) Decide(ctx context.Context, a *actor.Actor, idRaw string, body *omap.Map) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	id, err := parseID(idRaw)
	if err != nil {
		return nil, err
	}
	var in *decisionInput
	var updated *omap.Map
	var stepNo int64
	var eventName string
	err = s.repo.Tx(ctx, func(txCtx context.Context) error {
		sub, err := s.repo.FindSubmission(txCtx, id, true)
		if err != nil {
			return err
		}
		if sub == nil {
			return notFound()
		}
		if jsval.Str(sub.Val("nguoi_gui")) == sc.user {
			return errForbidden("Không thể tự duyệt phiếu của mình")
		}
		steps, err := s.repo.ListSteps(txCtx, id)
		if err != nil {
			return err
		}
		activeIdx := -1
		for i, st := range steps {
			if jsval.Str(st.Val("trang_thai")) == "active" {
				if activeIdx >= 0 {
					return errors.New("requests: nhiều bước active")
				}
				activeIdx = i
			}
		}
		activeAuthorized := activeIdx >= 0 && approverHas(steps[activeIdx].Val("nguoi_duyet"), sc.user)
		anyApprover, pastApprover := false, false
		for i, st := range steps {
			if !approverHas(st.Val("nguoi_duyet"), sc.user) {
				continue
			}
			anyApprover = true
			state := jsval.Str(st.Val("trang_thai"))
			if i != activeIdx && (state == "done" || state == "rejected") {
				pastApprover = true
			}
		}
		// Phân quyền phải xong trước khi so version/trạng thái: người không thuộc bước active
		// (kể cả người duyệt bước sau) nhận 404, không lộ đơn tồn tại qua 409.
		if activeIdx >= 0 {
			if !activeAuthorized && !pastApprover {
				return notFound()
			}
		} else if !anyApprover {
			return notFound()
		}
		userRow, err := s.repo.UserInTenant(txCtx, sc.user)
		if err != nil {
			return err
		}
		if userRow == nil {
			return errForbidden("Tài khoản không còn hoạt động trong công ty hiện hành")
		}
		canApprove, err := s.can(ctx, a, "approve")
		if err != nil {
			return err
		}
		if !canApprove {
			return errForbidden("Tài khoản không có quyền duyệt yêu cầu")
		}
		in, err = parseDecisionBody(body)
		if err != nil {
			return err
		}
		if intVal(sub.Val("phien_ban")) != in.Version {
			return versionConflict()
		}
		if activeIdx >= 0 && !activeAuthorized {
			return notFound() // người duyệt bước cũ gửi đúng version nhưng không còn ở bước active
		}
		if jsval.Str(sub.Val("trang_thai")) != "pending" || activeIdx < 0 {
			return versionConflict()
		}
		active := steps[activeIdx]
		actorName := userDisplayName(userRow, a.U)
		now := s.nowTS()
		stepNo = intVal(active.Val("buoc_so"))
		doneState := "rejected"
		eventName = "rejected"
		if in.Approved {
			doneState, eventName = "done", "approved"
		}
		patch := omap.Of(
			"trang_thai", doneState,
			"nguoi_quyet_dinh", sc.user,
			"ten_nguoi_quyet_dinh", actorName,
			"quyet_dinh_luc", now,
			"ghi_chu", in.Note,
		)
		if err := s.repo.UpdateStep(txCtx, jsval.Str(active.Val("id")), patch); err != nil {
			return err
		}
		nextStatus := "rejected"
		var resolved any = now
		if in.Approved {
			if activeIdx+1 < len(steps) {
				nextStatus = "pending"
				resolved = nil
				if err := s.repo.UpdateStep(txCtx, jsval.Str(steps[activeIdx+1].Val("id")), omap.Of("trang_thai", "active")); err != nil {
					return err
				}
			} else {
				nextStatus = "approved"
			}
		} else {
			for i := activeIdx + 1; i < len(steps); i++ {
				if jsval.Str(steps[i].Val("trang_thai")) == "waiting" {
					if err := s.repo.UpdateStep(txCtx, jsval.Str(steps[i].Val("id")), omap.Of("trang_thai", "skipped")); err != nil {
						return err
					}
				}
			}
		}
		subPatch := omap.Of(
			"trang_thai", nextStatus,
			"phien_ban", in.Version+1,
			"cap_nhat", now,
			"xu_ly_luc", resolved,
		)
		upd, err := s.repo.UpdateSubmission(txCtx, id, in.Version, subPatch)
		if err != nil {
			return err
		}
		if upd == nil {
			return versionConflict()
		}
		eventRow := omap.Of(
			"don_id", id,
			"su_kien", eventName,
			"buoc_so", stepNo,
			"nguoi_thuc_hien", sc.user,
			"ten_nguoi_thuc_hien", actorName,
			"ghi_chu", in.Note,
			"thoi_diem", now,
		)
		if err := s.repo.InsertEvent(txCtx, eventRow); err != nil {
			return err
		}
		updated = upd
		return nil
	})
	if err != nil {
		return nil, s.fail(err)
	}
	view, err := s.buildView(ctx, a, updated)
	if err != nil {
		return nil, s.fail(err)
	}
	resultLabel := "approve"
	if !in.Approved {
		resultLabel = "reject"
	}
	s.audit(ctx, a, "request_decision", "Quyết định "+resultLabel+" phiếu #"+id+" bước "+jsval.NumberToString(float64(stepNo)))
	return view, nil
}
