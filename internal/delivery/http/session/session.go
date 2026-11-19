package session

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalid = errors.New("invalid credentials or session")

type Manager struct {
	db  *gorm.DB
	key []byte
}

func New(db *gorm.DB, key string) *Manager { return &Manager{db: db, key: []byte(key)} }
func digest(token string) []byte           { h := sha256.Sum256([]byte(token)); return h[:] }
func (m *Manager) Issue(ctx context.Context, id string) (string, error) {
	expires := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	claims := jwt.RegisteredClaims{
		Subject:   id,
		ID:        uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(expires),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.key)
	if err != nil {
		return "", err
	}
	err = m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(
			"DELETE FROM user_sessions WHERE user_id=? AND expires_at<=NOW()",
			id,
		).Error; err != nil {
			return err
		}
		return tx.Exec(
			"INSERT INTO user_sessions(token_hash,user_id,expires_at) VALUES(?,?,?)",
			digest(token),
			id,
			expires,
		).Error
	})
	if err != nil {
		return "", err
	}
	return token, nil
}
func (m *Manager) subject(raw string) (string, error) {
	if len(raw) > 1024 {
		return "", ErrInvalid
	}
	claims := new(jwt.RegisteredClaims)
	_, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(*jwt.Token) (any, error) { return m.key, nil },
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil || claims.ExpiresAt == nil || claims.ID == "" || claims.Subject == "" {
		return "", ErrInvalid
	}
	return claims.Subject, nil
}
func (m *Manager) Authenticate(ctx context.Context, raw string) (string, error) {
	id, err := m.subject(raw)
	if err != nil {
		return "", err
	}
	var active bool
	err = m.db.WithContext(ctx).
		Raw("SELECT EXISTS(SELECT 1 FROM user_sessions WHERE token_hash=? AND user_id=? AND expires_at>NOW())", digest(raw), id).
		Scan(&active).
		Error
	if err != nil {
		return "", err
	}
	if !active {
		return "", ErrInvalid
	}
	return id, nil
}
func (m *Manager) Revoke(ctx context.Context, raw string) error {
	return m.db.WithContext(ctx).
		Exec("DELETE FROM user_sessions WHERE token_hash=?", digest(raw)).
		Error
}
