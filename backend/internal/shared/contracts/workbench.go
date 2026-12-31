package contracts

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// WorkbenchQuery comes from the authenticated Workbench request. Dates are business dates.
// Only the paginated personal HR list uses the optional keyset position and Status filter.
type WorkbenchQuery struct {
	From, To, Today         string
	Limit                   int
	AfterCreatedAt, AfterID string
	Status                  string
}

// WorkbenchReadResult carries only the fields that this actor may see.
// Coverage is complete, truncated or unknown. Destination is an optional page link.
type WorkbenchReadResult struct {
	Rows        []*omap.Map
	Coverage    string
	Destination *omap.Map
}

type WorkbenchReadFunc func(context.Context, *actor.Actor, WorkbenchQuery) (WorkbenchReadResult, error)

// WorkbenchHRRequestInput is the normalized HR request payload from the Workbench adapter.
// It excludes empId, title, createdAt, steps and approvers: HR resolves those server-side.
type WorkbenchHRStep struct {
	Label       string   `json:"label"`
	ApproverIDs []string `json:"approverIds"`
}

type WorkbenchHRRequestInput struct {
	Type           string
	From           string
	To             string
	LeaveKind      string
	Days           *float64
	Hours          *float64
	Reason         string
	IdempotencyKey string
	LateKind       string
	Time           string
	Start          string
	End            string
	Project        string
	Steps          []WorkbenchHRStep
}

// WorkbenchHRRequestWriter is implemented by the HR module: it owns permission/scope checks,
// employee resolution and the HR idempotency transaction for Workbench request creation.
type WorkbenchHRRequestWriter interface {
	WorkbenchCanCreateRequest(ctx context.Context, a *actor.Actor) (bool, error)
	WorkbenchCreateRequest(ctx context.Context, a *actor.Actor, in WorkbenchHRRequestInput) (*omap.Map, error)
}

// WorkbenchHRRequestReader is implemented by the HR module for the personal detail route.
// It checks tenant, HR view/profile and ownership before returning a DTO identical to the list item.
type WorkbenchHRRequestReader interface {
	WorkbenchRequestDetail(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error)
}

// WorkbenchDepartment is the minimal department option exposed to Workbench todos.
// ID is the HR org unit ID as a decimal string; Name is its display label only.
type WorkbenchDepartment struct {
	ID   string
	Name string
}

// WorkbenchDepartmentSource is implemented by HR: it checks tenant and HR org/department
// permission/scope before returning selectable departments. It must not return employee data.
type WorkbenchDepartmentSource interface {
	WorkbenchDepartments(ctx context.Context, a *actor.Actor) ([]WorkbenchDepartment, error)
}
