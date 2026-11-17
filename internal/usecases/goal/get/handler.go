package get

import (
	"context"
	"time"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
)

type Params struct {
	fx.In
	Goals goal.Repository
}
type useCase struct{ Goals goal.Repository }

func NewUseCase(p Params) *useCase { return &useCase{Goals: p.Goals} }

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	value, err := s.Goals.Get(ctx, r.UserID, r.ID)
	if err != nil {
		return output{}, err
	}

	o := output{
		ID:        value.ID(),
		Title:     value.Title,
		Type:      value.Type,
		In:        value.In.Format(time.DateOnly),
		ParentID:  value.ParentID,
		CreatedAt: value.CreatedAt,
		UpdatedAt: value.UpdatedAt,
	}
	return o, nil
}
