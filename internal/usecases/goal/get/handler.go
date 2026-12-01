package get

import (
	"context"
	"log/slog"
	"time"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
)

type Params struct {
	Logger *slog.Logger
	Goals  goal.Repository
}
type useCase struct{ Params }

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	logger := s.Logger.With("handler", "goal.get", "user_id", r.UserID)
	value, err := s.Goals.Get(ctx, r.UserID, r.ID)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load data", "error", err)
		return output{}, err
	}

	o := output{
		Description: value.Description,
		ID:          value.ID(),
		Title:       value.Title,
		Type:        value.Type,
		In:          value.In.Format(time.DateOnly),
		ParentID:    value.ParentID,
		CreatedAt:   value.CreatedAt,
		UpdatedAt:   value.UpdatedAt,
	}
	return o, nil
}
