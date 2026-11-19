package postgresql

import (
	"context"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Create(ctx context.Context, a *user.Account) error {
	result := r.db.WithContext(ctx).
		Exec("INSERT INTO users(id,email,password_hash) VALUES (?,?,?) ON CONFLICT (email) DO NOTHING", a.ID, a.Email, a.PasswordHash)
	if result.Error == nil && result.RowsAffected == 0 {
		return apperr.Conflict("Email already registered")
	}
	return result.Error
}
func (r *Repository) ByEmail(ctx context.Context, email string) (user.Account, error) {
	return lookup(
		r.db.WithContext(ctx).
			Raw("SELECT id,email,password_hash FROM users WHERE email = ?", email),
	)
}
func lookup(query *gorm.DB) (user.Account, error) {
	var a user.Account
	result := query.Scan(&a)
	if result.Error == nil && result.RowsAffected == 0 {
		return a, user.Unauthorized
	}
	return a, result.Error
}
func (r *Repository) StartSession(ctx context.Context, id string, hash []byte) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(
			"DELETE FROM user_sessions WHERE user_id = ? AND expires_at <= NOW()",
			id,
		).Error; err != nil {
			return err
		}
		result := tx.Exec(
			"INSERT INTO user_sessions(user_id,token_hash,expires_at) SELECT id,?,NOW()+INTERVAL '24 hours' FROM users WHERE id = ?",
			hash,
			id,
		)
		if result.Error == nil && result.RowsAffected == 0 {
			return user.Unauthorized
		}
		return result.Error
	})
}
func (r *Repository) Resolve(ctx context.Context, hash []byte) (user.Account, error) {
	return lookup(
		r.db.WithContext(ctx).
			Raw(`SELECT u.id,u.email FROM user_sessions s JOIN users u ON u.id=s.user_id
 WHERE s.token_hash=? AND s.expires_at>NOW()`, hash),
	)
}
func (r *Repository) EndSession(ctx context.Context, hash []byte) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM user_sessions WHERE token_hash=?", hash).Error
}
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM users WHERE id=?", id).Error
}
