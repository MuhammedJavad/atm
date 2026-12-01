package list

import (
	"context"
	"log/slog"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
)

type Params struct {
	Logger *slog.Logger
	Goals  goal.Repository
}

type useCase struct{ Params }

func (s *useCase) handle(ctx context.Context, r input) ([]output, error) {
	logger := s.Logger.With("handler", "goal.list", "user_id", r.UserID)
	values, err := s.Goals.List(ctx, r.UserID, r.Filter)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load data", "error", err)
		return nil, err
	}
	result := make([]output, 0, len(values))
	for _, value := range values {
		result = append(result, viewGoal(value))
	}
	return result, nil
}
