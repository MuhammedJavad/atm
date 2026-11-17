package task

import (
	"errors"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

var (
	ErrUserIDRequired      = apperr.DomainError(errors.New("user id is required"))
	ErrInvalidTitle        = apperr.DomainError(errors.New("title must contain 1 to 300 characters"))
	ErrInvalidNotes        = apperr.DomainError(errors.New("notes must not exceed 1000 characters"))
	ErrInvalidGoalID       = apperr.DomainError(errors.New("invalid goal id"))
	ErrOnRequired          = apperr.DomainError(errors.New("on is required"))
	ErrInvalidWeekStart    = apperr.DomainError(errors.New("weekStart must be the Monday of on"))
	ErrIncompleteTimeRange = apperr.DomainError(errors.New("start and end must be provided together"))
	ErrInvalidTimeRange    = apperr.DomainError(errors.New("end must be after start"))
	ErrInvalidTime         = apperr.DomainError(errors.New("time must be HH:mm or HH:mm:ss"))
)
