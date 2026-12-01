package jwt

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Signatory interface {
	Subject(raw string) (string, error)
	Issue(_ context.Context, id string) (string, error)
}

type impl struct {
	key      []byte
	method   jwt.SigningMethod
	lifetime time.Duration
}

// New accepts only the configured algorithm, never one selected by an untrusted token.
func New(key, algorithm string, lifetime time.Duration) (*impl, error) {
	if len(key) < 32 || algorithm != jwt.SigningMethodHS256.Alg() {
		return nil, errors.New("JWT requires HS256 and a signing key of at least 32 bytes")
	}
	return &impl{key: []byte(key), method: jwt.SigningMethodHS256, lifetime: lifetime}, nil
}

func validSubject(subject string) bool {
	id, err := uuid.Parse(subject)
	return err == nil && id != uuid.Nil && subject == id.String()
}

func (i *impl) Issue(_ context.Context, id string) (string, error) {
	if !validSubject(id) {
		return "", ErrInvalid
	}
	issued := time.Now().UTC().Truncate(time.Second)
	claims := jwt.RegisteredClaims{
		Subject:   id,
		IssuedAt:  jwt.NewNumericDate(issued),
		ExpiresAt: jwt.NewNumericDate(issued.Add(i.lifetime)),
	}
	return jwt.NewWithClaims(i.method, claims).SignedString(i.key)
}

func (t *impl) Subject(raw string) (string, error) {
	if len(raw) == 0 || len(raw) > 4096 {
		return "", ErrInvalid
	}
	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != t.method {
			return nil, ErrInvalid
		}
		return t.key, nil
	}, jwt.WithValidMethods([]string{t.method.Alg()}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithTimeFunc(time.Now))
	if err != nil || !token.Valid || !validSubject(claims.Subject) || claims.IssuedAt == nil ||
		claims.ExpiresAt == nil {
		return "", ErrInvalid
	}
	if !claims.ExpiresAt.Equal(claims.IssuedAt.Add(t.lifetime)) {
		return "", ErrInvalid
	}
	return claims.Subject, nil
}
