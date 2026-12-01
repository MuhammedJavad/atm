package subject

import (
	"context"
	"errors"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/pkg/jwt"
)

func (s *useCase) handle(ctx context.Context, r input) (string, error) {
	logger := s.Logger.With("handler", "user.subject")

	id, err := s.Signatory.Subject(r.Token)
	if errors.Is(err, jwt.ErrInvalid) {
		logger.WarnContext(ctx, "Invalid credentials or session")
		return "", apperr.Unauthorized()
	}
	if err != nil {
		logger.ErrorContext(ctx, "Failed to resolve token subject", "error", err)
		return "", err
	}
	if _, err := s.Users.Get(ctx, user.GetInput{ID: id}); err != nil {
		logger.ErrorContext(ctx, "Failed to load user", "user_id", id, "error", err)
		return "", err
	}
	return id, nil
}
