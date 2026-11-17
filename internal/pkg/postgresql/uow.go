package postgresql

import (
	"context"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/pkg/ddd"
)

type unitOfWork struct{ db *gorm.DB }

func NewUnitOfWork(db *gorm.DB) ddd.UnitOfWork { return &unitOfWork{db: db} }

type transactionKey struct{}

// DB selects the transaction from ctx, falling back to the repository database.
// All participating repositories must use DB for their queries.
func DB(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(transactionKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}

// Within commits on success and rolls back on errors or panics. Nested calls
// use savepoints. Pass the supplied context to repositories; do not retain it
// after the callback returns. A unit of work is scoped to a single database.
func (u *unitOfWork) Within(ctx context.Context, fn func(context.Context) error) error {
	if u == nil || u.db == nil {
		return RepositoryError(gorm.ErrInvalidDB, "transaction")
	}
	var callbackError error
	err := DB(ctx, u.db).Transaction(func(tx *gorm.DB) error {
		callbackError = fn(context.WithValue(ctx, transactionKey{}, tx))
		return callbackError
	})
	if callbackError != nil {
		return callbackError
	}
	return RepositoryError(err, "transaction")
}
