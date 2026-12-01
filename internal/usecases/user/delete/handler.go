package remove

import (
	"context"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	logger := s.Logger.With("handler", "user.delete")
	u, err := s.Users.Get(ctx, user.GetInput{ID: r.UserID})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load user", "error", err)
		return output{}, err
	}
	if err := u.Delete(r.Password); err != nil {
		logger.WarnContext(ctx, "User deletion denied")
		return output{}, err
	}
	if err := s.Users.Delete(ctx, r.UserID); err != nil {
		logger.ErrorContext(ctx, "Failed to delete user", "error", err)
		return output{}, err
	}
	return output{ID: u.ID, Email: u.Email}, nil
}
