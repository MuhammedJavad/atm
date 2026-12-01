package get

import (
	"context"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

func (s *UseCase) Execute(ctx context.Context, r Input) (Output, error) {
	logger := s.Logger.With("handler", "user.get")
	u, err := s.Users.Get(ctx, user.GetInput{ID: r.UserID})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load user", "error", err)
		return Output{}, err
	}
	return Output{ID: u.ID, Email: u.Email}, nil
}
