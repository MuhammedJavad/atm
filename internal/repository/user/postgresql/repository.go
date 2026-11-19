package postgresql

import (
	"context"

	dbctx "github.com/MuhammedJavad/atm/internal/pkg/postgresql"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Create(ctx context.Context, a *user.Account) error {
	result := dbctx.DB(ctx, r.db).
		Exec("INSERT INTO users(id,email,password_hash) VALUES (?,?,?) ON CONFLICT (email) DO NOTHING", a.ID, a.Email, a.PasswordHash)
	if result.Error == nil && result.RowsAffected == 0 {
		return apperr.Conflict("Email already registered")
	}
	return dbctx.RepositoryError(result.Error, "user")
}
func (r *Repository) GetByEmail(ctx context.Context, email string) (user.Account, error) {
	return lookup(
		dbctx.DB(ctx, r.db).
			Raw("SELECT id,email,password_hash FROM users WHERE email = ?", email),
	)
}
func lookup(query *gorm.DB) (user.Account, error) {
	var a user.Account
	result := query.Scan(&a)
	if result.Error == nil && result.RowsAffected == 0 {
		return a, user.Unauthorized
	}
	return a, dbctx.RepositoryError(result.Error, "user")
}
func (r *Repository) Delete(ctx context.Context, id string) error {
	return dbctx.RepositoryError(
		dbctx.DB(ctx, r.db).Exec("DELETE FROM users WHERE id=?", id).Error,
		"user",
	)
}
func (r *Repository) Get(ctx context.Context, id string) (user.Account, error) {
	return lookup(
		dbctx.DB(ctx, r.db).
			Raw("SELECT id,email,password_hash FROM users WHERE id=? AND email IS NOT NULL", id),
	)
}
