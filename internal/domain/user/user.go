package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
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

type Repository interface {
	Create(context.Context, *Account) error
	ByEmail(context.Context, string) (Account, error)
	StartSession(context.Context, string, []byte) error
	Resolve(context.Context, []byte) (Account, error)
	EndSession(context.Context, []byte) error
	Delete(context.Context, string) error
}

var Unauthorized = &apperr.Error{Status: 401, Message: "Invalid credentials or session"}

func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return "", apperr.Invalid("Enter a valid email address")
	}
	return email, nil
}
func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 72 {
		return "", apperr.Invalid("Password must contain 12 to 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}
func (a Account) Verify(password string) bool {
	return len(password) <= 72 &&
		bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(password)) == nil
}

func NewToken() (string, []byte) {
	var raw [32]byte
	rand.Read(raw[:])
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	return token, TokenHash(token)
}
func TokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
