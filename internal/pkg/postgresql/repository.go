package postgresql

import (
	"context"

	"gorm.io/gorm"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/pkg/ddd"
)

// Repository shares CRUD persistence while adapters own their models and filters.
type Repository[T ddd.Aggregate, M any] struct {
	DB      *gorm.DB
	Entity  string
	From    func(T) M
	To      func(M) T
	Key     func(T) (uint64, string)
	Changes func(T) map[string]any
}

func (r *Repository[T, M]) Create(ctx context.Context, v *T) error {
	m := r.From(*v)
	if err := DB(ctx, r.DB).Create(&m).Error; err != nil {
		return RepositoryError(err, r.Entity)
	}
	*v = r.To(m)
	return nil
}
func (r *Repository[T, M]) Get(ctx context.Context, user string, id uint64) (T, error) {
	var m M
	err := DB(ctx, r.DB).Where("user_id = ? AND id = ?", user, id).First(&m).Error
	if err != nil {
		var zero T
		return zero, RepositoryError(err, r.Entity)
	}
	return r.To(m), nil
}
func (r *Repository[T, M]) Update(ctx context.Context, v T) error {
	id, user := r.Key(v)
	var m M
	result := DB(
		ctx,
		r.DB,
	).Model(&m).
		Where("user_id = ? AND id = ?", user, id).
		Updates(r.Changes(v))
	return RepositoryError(result.Error, r.Entity)
}
func (r *Repository[T, M]) Delete(ctx context.Context, v *T) error {
	var m M
	result := DB(ctx, r.DB).Where("id = ? AND user_id = ?", (*v).ID(), (*v).User()).Delete(&m)
	if result.Error != nil {
		return RepositoryError(result.Error, r.Entity)
	}
	if result.RowsAffected == 0 {
		return apperr.NotFound(r.Entity)
	}
	return nil
}
