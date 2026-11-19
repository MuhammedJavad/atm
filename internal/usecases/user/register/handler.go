package register

import (
	"context"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	a, err := user.New(r.Email, r.Password)
	if err == nil {
		err = s.Users.Create(ctx, &a)
	}
	if err != nil {
		return output{}, err
	}
	return output{ID: a.ID, Email: a.Email}, nil
}
