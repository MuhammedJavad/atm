package login

import (
	"context"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	errors "github.com/MuhammedJavad/atm/internal/pkg/err"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	logger := s.Logger.With("handler", "user.login")

	u, err := s.Users.Get(ctx, user.GetInput{Email: r.Email})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load user", "error", err)
		return output{}, errors.AccessDenied()
	}
	if !u.Verify(r.Password) {
		logger.WarnContext(ctx, "Login denied")
		return output{}, errors.AccessDenied()
	}
	return output{ID: u.ID, Email: u.Email}, nil
}
