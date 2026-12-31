package requests

import (
	"context"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func policyOut(row *omap.Map, typ string) (*omap.Map, error) {
	steps, err := policyStepsFromRow(row)
	if err != nil {
		return nil, err
	}
	enabled := false
	version := int64(0)
	var updated any
	if row != nil {
		enabled = jsval.Truthy(row.Val("bat"))
		version = intVal(row.Val("phien_ban"))
		if v := row.Val("cap_nhat"); v != nil {
			updated = formatTSFromRow(v)
		}
	}
	return omap.Of(
		"type", typ,
		"label", typeLabel(typ),
		"enabled", enabled,
		"steps", policyStepsToJSON(steps),
		"version", version,
		"updatedAt", updated,
	), nil
}

func (s *Service) Catalog(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	canCreate, err := s.can(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	items := make([]any, 0, len(typeOrder))
	for _, def := range typeOrder {
		row, err := s.repo.GetPolicy(ctx, def.Key, false)
		if err != nil {
			return nil, s.fail(err)
		}
		configured, validForActor := false, false
		if row != nil {
			steps, e := policyStepsFromRow(row)
			if e == nil && jsval.Truthy(row.Val("bat")) && len(steps) > 0 {
				configured = true
				rp, e := s.resolvePolicyForActor(ctx, row, sc.user)
				if e != nil {
					return nil, s.fail(e)
				}
				validForActor = rp != nil && len(rp.Steps) > 0
			}
		}
		canSubmit := configured && validForActor && canCreate
		var reason any
		if !canSubmit {
			if !configured || !validForActor {
				reason = "POLICY_NOT_CONFIGURED"
			} else {
				reason = "FORBIDDEN"
			}
		}
		items = append(items, omap.Of(
			"type", def.Key,
			"label", def.Label,
			"description", def.Description,
			"configured", configured,
			"canSubmit", canSubmit,
			"reasonCode", reason,
		))
	}
	return omap.Of("types", items), nil
}

func (s *Service) ListPolicies(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if _, err := s.guard(ctx, a, ""); err != nil {
		return nil, err
	}
	if err := s.requireAdmin(a); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListPolicies(ctx)
	if err != nil {
		return nil, s.fail(err)
	}
	byType := make(map[string]*omap.Map, len(rows))
	for _, row := range rows {
		byType[jsval.Str(row.Val("loai"))] = row
	}
	typesOut := make([]any, 0, len(typeOrder))
	for _, def := range typeOrder {
		out, err := policyOut(byType[def.Key], def.Key)
		if err != nil {
			return nil, s.fail(err)
		}
		typesOut = append(typesOut, out)
	}
	accounts, err := s.repo.ListActiveAccounts(ctx, 2000)
	if err != nil {
		return nil, s.fail(err)
	}
	accOut := make([]any, 0, len(accounts))
	for _, u := range accounts {
		ok, e := s.approverAllowed(ctx, u)
		if e != nil {
			return nil, s.fail(e)
		}
		if !ok {
			continue
		}
		accOut = append(accOut, accountOut(u))
	}
	return omap.Of("types", typesOut, "accounts", accOut), nil
}

func (s *Service) UpdatePolicy(ctx context.Context, a *actor.Actor, typ string, body *omap.Map) (*omap.Map, error) {
	if _, err := s.guard(ctx, a, "edit"); err != nil {
		return nil, err
	}
	if err := s.requireAdmin(a); err != nil {
		return nil, err
	}
	if _, ok := typeByKey[typ]; !ok {
		return nil, badInput("Loại đơn không hợp lệ")
	}
	in, err := parsePolicyBody(body)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	seen := map[string]bool{}
	for _, st := range in.Steps {
		for _, id := range st.ApproverIDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) > 0 {
		rows, err := s.repo.ActiveUsersByIDs(ctx, ids)
		if err != nil {
			return nil, s.fail(err)
		}
		if len(rows) != len(ids) {
			return nil, badInput("Người duyệt không hợp lệ, không hoạt động hoặc khác công ty")
		}
		if err := s.requireApproversAllowed(ctx, rows); err != nil {
			return nil, err
		}
	}
	now := s.nowTS()
	stepsJSON := policyStepsToJSON(in.Steps)
	var out *omap.Map
	err = s.repo.Tx(ctx, func(ctx context.Context) error {
		existing, err := s.repo.GetPolicy(ctx, typ, true)
		if err != nil {
			return err
		}
		if existing != nil {
			cur := intVal(existing.Val("phien_ban"))
			if cur != in.Version {
				return policyVersionConflict()
			}
			patch := omap.Of(
				"bat", in.Enabled, "cac_buoc", stepsJSON, "phien_ban", cur+1,
				"nguoi_cap_nhat", a.UID, "cap_nhat", now,
			)
			updated, err := s.repo.UpdatePolicy(ctx, jsval.Str(existing.Val("id")), cur, patch)
			if err != nil {
				return err
			}
			if updated == nil {
				return policyVersionConflict()
			}
			out = updated
			return nil
		}
		if in.Version != 0 {
			return policyVersionConflict()
		}
		row := omap.Of(
			"loai", typ, "bat", in.Enabled, "cac_buoc", stepsJSON, "phien_ban", 1,
			"nguoi_cap_nhat", a.UID, "ngay_tao", now, "cap_nhat", now,
		)
		inserted, err := s.repo.InsertPolicy(ctx, row)
		if err != nil {
			if database.CodeOf(err) == "23505" {
				return policyVersionConflict()
			}
			return err
		}
		if inserted == nil {
			return policyVersionConflict()
		}
		out = inserted
		return nil
	})
	if err != nil {
		return nil, s.fail(err)
	}
	dto, err := policyOut(out, typ)
	if err != nil {
		return nil, s.fail(err)
	}
	s.audit(ctx, a, "request_policy_update", "Cập nhật quy trình "+typ+" v"+jsval.Str(dto.Val("version")))
	return dto, nil
}
