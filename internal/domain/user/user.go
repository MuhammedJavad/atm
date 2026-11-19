package user

import (
	"errors"

	"github.com/google/uuid"

	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

type Account struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

var Unauthorized = &apperr.Error{Status: 401, Message: "Invalid credentials or session"}

func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return "", apperr.DomainError(errors.New("enter a valid email address"))
	}
	return email, nil
}
func hashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 72 {
		return "", apperr.DomainError(errors.New("password must contain 12 to 72 bytes"))
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}
func (a Account) Verify(password string) bool {
	return len(password) <= 72 &&
		bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(password)) == nil
}

func New(email, password string) (Account, error) {
	email, err := NormalizeEmail(email)
	if err != nil {
		return Account{}, err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return Account{}, err
	}
	return Account{ID: uuid.NewString(), Email: email, PasswordHash: hash}, nil
}
