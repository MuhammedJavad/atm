package get

import (
	"context"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	a, err := s.Users.Get(ctx, r.UserID)
	if err != nil {
		return output{}, err
	}
	return output{ID: a.ID, Email: a.Email}, nil
}
