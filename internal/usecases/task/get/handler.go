package get

import (
	"context"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/internal/domain/task"
)

type Params struct {
	fx.In
	Tasks task.Repository
}
type useCase struct{ Tasks task.Repository }

func NewUseCase(p Params) *useCase { return &useCase{Tasks: p.Tasks} }
func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	value, err := s.Tasks.Get(ctx, r.UserID, r.ID)
	if err != nil {
		return output{}, err
	}
	return viewTask(value), nil
}
