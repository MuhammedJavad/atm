package login

import (
	"context"
	"errors"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	email, err := user.NormalizeEmail(r.Email)
	if err != nil {
		return output{}, user.Unauthorized
	}
	a, err := s.Users.GetByEmail(ctx, email)
	if errors.Is(err, user.Unauthorized) {
		a.PasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	}
	if err == nil || errors.Is(err, user.Unauthorized) {
		if !a.Verify(r.Password) || err != nil {
			return output{}, user.Unauthorized
		}
	}
	if err != nil {
		return output{}, err
	}
	return output{ID: a.ID, Email: a.Email}, nil
}
