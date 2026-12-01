package user

import (
	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
}

func New(email, password string) (u User, e error) {
	if e = u.setEmail(email); e != nil {
		return u, e
	}
	if e = u.setPassword(password); e != nil {
		return u, e
	}
	u.ID = uuid.NewString()
	return u, nil
}

func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func (u *User) setEmail(email string) error {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	u.Email = normalized
	return nil
}

func (u *User) setPassword(password string) error {
	if len(password) < 12 || len(password) > 72 {
		return ErrInvalidPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u User) Verify(password string) bool {
	return len(password) <= 72 &&
		bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

func (u User) Delete(password string) error {
	if !u.Verify(password) {
		return apperr.Unauthorized()
	}
	return nil
}
