package list

import (
	"context"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
)

type Params struct {
	fx.In
	Goals goal.Repository
}

type useCase struct{ Goals goal.Repository }

func NewUseCase(p Params) *useCase { return &useCase{Goals: p.Goals} }

func (s *useCase) handle(ctx context.Context, r input) ([]output, error) {
	values, err := s.Goals.List(ctx, r.UserID, r.Filter)
	if err != nil {
		return nil, err
	}
	result := make([]output, 0, len(values))
	for _, value := range values {
		result = append(result, viewGoal(value))
	}
	return result, nil
}
