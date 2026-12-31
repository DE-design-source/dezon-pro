package requests

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho dữ liệu trung tâm yêu cầu. Mọi bảng tenant tự lọc theo công ty của ctx;
// các bảng con lọc qua request_submissions theo db-map tenant.
type Repository interface {
	Tx(ctx context.Context, fn func(context.Context) error) error

	GetPolicy(ctx context.Context, requestType string, lock bool) (*omap.Map, error)
	ListPolicies(ctx context.Context) ([]*omap.Map, error)
	InsertPolicy(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdatePolicy(ctx context.Context, id string, version int64, patch *omap.Map) (*omap.Map, error)

	ListActiveAccounts(ctx context.Context, limit int) ([]*omap.Map, error)
	ActiveUsersByIDs(ctx context.Context, ids []string) ([]*omap.Map, error)
	UserInTenant(ctx context.Context, id string) (*omap.Map, error)
	UserByIDForActor(ctx context.Context, id string) (*omap.Map, error)

	FindIdempotency(ctx context.Context, actorID, key string) (*omap.Map, error)
	InsertIdempotency(ctx context.Context, row *omap.Map) error

	InsertSubmission(ctx context.Context, row *omap.Map) (*omap.Map, error)
	FindSubmission(ctx context.Context, id string, lock bool) (*omap.Map, error)
	FindAdvanceForRequester(ctx context.Context, requesterID, advanceID string) (*omap.Map, error)
	ListMine(ctx context.Context, company, user, status string, limit int, after *requestCursorPos) ([]*omap.Map, error)
	UpdateSubmission(ctx context.Context, id string, version int64, patch *omap.Map) (*omap.Map, error)

	InsertDetail(ctx context.Context, requestType string, row *omap.Map) error
	FindDetail(ctx context.Context, requestType, requestID string) (*omap.Map, error)

	InsertSteps(ctx context.Context, rows []*omap.Map) error
	ListSteps(ctx context.Context, requestID string) ([]*omap.Map, error)
	UpdateStep(ctx context.Context, id string, patch *omap.Map) error
	FindInboxSteps(ctx context.Context, actorID string, limit int, after *requestCursorPos) ([]*omap.Map, error)
	FindSubmissionsByIDs(ctx context.Context, ids []string) ([]*omap.Map, error)

	InsertEvent(ctx context.Context, row *omap.Map) error
	ListEvents(ctx context.Context, requestID string) ([]*omap.Map, error)
}
