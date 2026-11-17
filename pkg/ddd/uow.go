package ddd

import "context"

// UnitOfWork scopes database operations to a transaction.
type UnitOfWork interface {
	Within(context.Context, func(context.Context) error) error
}
