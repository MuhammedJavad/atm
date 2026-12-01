package register

import (
	"context"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	logger := s.Logger.With("handler", "user.register")
	u, err := user.New(r.Email, r.Password)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create user", "error", err)
		return output{}, err
	}
	if err := s.Users.Create(ctx, &u); err != nil {
		logger.ErrorContext(ctx, "Failed to create user", "error", err)
		return output{}, err
	}
	return output{ID: u.ID, Email: u.Email}, nil
}
