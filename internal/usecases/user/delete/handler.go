package remove

import (
	"context"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	a, err := s.Users.Get(ctx, r.UserID)
	if err == nil {
		if !a.Verify(r.Password) {
			return output{}, user.Unauthorized
		}
		err = s.Users.Delete(ctx, r.UserID)
	}
	if err != nil {
		return output{}, err
	}
	return output{ID: a.ID, Email: a.Email}, nil
}
