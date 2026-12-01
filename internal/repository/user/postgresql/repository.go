package postgresql

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	errors "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/internal/pkg/postgresql"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) user.Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, u *user.User) error {
	model := fromDomain(*u)
	result := postgresql.DB(ctx, r.db).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).
		Create(&model)
	if result.Error == nil && result.RowsAffected == 0 {
		return errors.Conflict("Email already registered")
	}
	return postgresql.RepositoryError(result.Error, "user")
}

func (r *Repository) Get(ctx context.Context, in user.GetInput) (user.User, error) {
	query := postgresql.DB(ctx, r.db)
	if in.ID != "" {
		query = query.Where("id = ?", in.ID)
	} else {
		e, err := user.NormalizeEmail(in.Email)
		if err != nil {
			return user.User{}, errors.Invalid("invalid email address")
		}
		query = query.Where("email = ?", e)
	}

	var model userModel
	result := query.Take(&model)

	return model.toDomain(), postgresql.RepositoryError(result.Error, "user")
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return postgresql.RepositoryError(
		postgresql.DB(ctx, r.db).Where("id = ?", id).Delete(&userModel{}).Error,
		"user",
	)
}
