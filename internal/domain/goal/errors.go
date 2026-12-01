package goal

import (
	"errors"

	"github.com/MuhammedJavad/atm/pkg/markdown"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

var (
	ErrInvalidDescription = apperr.DomainError(
		markdown.ErrInvalid,
	)
	ErrInvalidUserID  = apperr.DomainError(errors.New("user does not own this goal"))
	ErrUserIDRequired = apperr.DomainError(errors.New("user id is required"))
	ErrInvalidTitle   = apperr.DomainError(
		errors.New("title must contain 1 to 300 characters"),
	)
	ErrInRequired    = apperr.DomainError(errors.New("in is required"))
	ErrInvalidParent = apperr.DomainError(
		errors.New("a monthly goal must link to a yearly goal in the same planning year"),
	)
	ErrInvalidType          = apperr.DomainError(errors.New("type must be year or month"))
	ErrIncompatibleChildren = apperr.DomainError(
		errors.New("unlink child goals before changing the planning year or type"),
	)
	ErrInvalidPlanningPeriod = apperr.DomainError(errors.New("invalid planning year or month"))
)
