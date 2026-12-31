package workbench

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho việc cá nhân, mọi truy vấn đều lọc theo cả công ty và chủ sở hữu.
type Repository interface {
	Tx(ctx context.Context, fn func(context.Context) error) error
	ListTodos(ctx context.Context, companyID, userID any, status string, limit int, after *cursorPos) ([]*omap.Map, error)
	FindTodo(ctx context.Context, companyID, userID any, id string, lock bool) (*omap.Map, error)
	InsertTodo(ctx context.Context, companyID, userID any, row *omap.Map) (*omap.Map, error)
	UpdateTodo(ctx context.Context, companyID, userID any, id string, version int64, patch *omap.Map) (*omap.Map, error)
	DeleteTodo(ctx context.Context, companyID, userID any, id string, version int64) (bool, error)
}
