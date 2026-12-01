package list

import (
	"context"
	"log/slog"

	"github.com/MuhammedJavad/atm/internal/domain/task"
)

type Params struct {
	Logger *slog.Logger
	Tasks  task.Repository
}
type useCase struct{ Params }

func (s *useCase) handle(ctx context.Context, r input) ([]output, error) {
	logger := s.Logger.With("handler", "task.list", "user_id", r.UserID)
	values, err := s.Tasks.List(ctx, r.UserID, r.Filter)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load data", "error", err)
		return nil, err
	}
	result := make([]output, 0, len(values))
	for _, value := range values {
		result = append(result, viewTask(value))
	}
	return result, nil
}
