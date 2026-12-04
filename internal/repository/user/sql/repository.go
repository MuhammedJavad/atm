package sql

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	"github.com/MuhammedJavad/atm/internal/pkg/database"
	errors "github.com/MuhammedJavad/atm/internal/pkg/err"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) user.Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, u *user.User) error {
	model := fromDomain(*u)
	result := database.DB(ctx, r.db).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).
		Create(&model)
	if result.Error == nil && result.RowsAffected == 0 {
		return errors.Conflict("Email already registered")
	}
	return database.RepositoryError(result.Error, "user")
}

func (r *Repository) Get(ctx context.Context, in user.GetInput) (user.User, error) {
	query := database.DB(ctx, r.db)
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

	return model.toDomain(), database.RepositoryError(result.Error, "user")
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return database.RepositoryError(
		database.DB(ctx, r.db).Where("id = ?", id).Delete(&userModel{}).Error,
		"user",
	)
}
