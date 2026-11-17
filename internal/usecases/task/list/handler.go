package list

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
func (s *useCase) handle(ctx context.Context, r input) ([]output, error) {
	values, err := s.Tasks.List(ctx, r.UserID, r.Filter)
	if err != nil {
		return nil, err
	}
	result := make([]output, 0, len(values))
	for _, value := range values {
		result = append(result, viewTask(value))
	}
	return result, nil
}
