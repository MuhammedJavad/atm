package user

import (
	"errors"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

var (
	ErrInvalidEmail    = apperr.DomainError(errors.New("enter a valid email address"))
	ErrInvalidPassword = apperr.DomainError(errors.New("password must contain 12 to 72 bytes"))
)
