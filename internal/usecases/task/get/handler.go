package get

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

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	logger := s.Logger.With("handler", "task.get", "user_id", r.UserID)
	value, err := s.Tasks.Get(ctx, r.UserID, r.ID)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load data", "error", err)
		return output{}, err
	}
	return viewTask(value), nil
}
