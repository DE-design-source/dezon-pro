package delivery

import (
	"context"
	"sort"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// PurchaseItems: công việc có đơn mua hàng của mọi dự án 1 trang, đọc gộp thay cho gọi GetProject từng dự án. Quyền và danh sách dự án
// như ListProjects; thứ tự: dự án, giai đoạn, công việc như GetProject.
func (s *Service) PurchaseItems(ctx context.Context, a *actor.Actor, kind any) (any, error) {
	k := jsval.Str(kind)
	if err := s.allow(ctx, a, k, "view"); err != nil {
		return nil, err
	}
	projects, err := s.repo.ListProjects(ctx, k)
	if err != nil {
		return nil, err
	}
	out := []any{}
	if len(projects) == 0 {
		return omap.Of("projects", 0, "tasks", out), nil
	}
	ids, projectAt := make([]any, len(projects)), make(map[float64]int, len(projects))
	for i, p := range projects {
		ids[i] = p.Val("id")
		projectAt[jsval.ToNumber(p.Val("id"))] = i
	}
	tasks, err := s.repo.PurchaseTasks(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(tasks) > 0 {
		phases, err := s.repo.PhaseOrders(ctx, ids)
		if err != nil {
			return nil, err
		}
		phaseOrder := make(map[float64]float64, len(phases))
		for _, p := range phases {
			phaseOrder[jsval.ToNumber(p.Val("id"))] = jsval.ToNumber(p.Val("thu_tu"))
		}
		sortKey := func(t *omap.Map) [5]float64 {
			ph := jsval.ToNumber(t.Val("giai_doan_id"))
			return [5]float64{float64(projectAt[jsval.ToNumber(t.Val("du_an_id"))]), phaseOrder[ph], ph,
				jsval.ToNumber(t.Val("thu_tu")), jsval.ToNumber(t.Val("id"))}
		}
		sort.SliceStable(tasks, func(i, j int) bool {
			x, y := sortKey(tasks[i]), sortKey(tasks[j])
			for n := range x {
				if x[n] != y[n] {
					return x[n] < y[n]
				}
			}
			return false
		})
	}
	for _, t := range tasks {
		p := projects[projectAt[jsval.ToNumber(t.Val("du_an_id"))]]
		out = append(out, omap.Of("projectId", p.Val("id"), "project", p.Val("ten"), "taskId", t.Val("id"), "task", t.Val("ten"),
			"purchaseFlow", t.Val("quy_trinh_mua"), "purchaseItems", orArr(t.Val("don_mua"))))
	}
	return omap.Of("projects", len(projects), "tasks", out), nil
}
