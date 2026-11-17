package delete

import (
	"context"
	"log/slog"

	"github.com/MuhammedJavad/atm/internal/domain/task"

	"go.uber.org/fx"
)

type Params struct {
	fx.In
	Tasks  task.Repository
	Logger *slog.Logger
}
type useCase struct {
	Tasks  task.Repository
	Logger *slog.Logger
}

func NewUseCase(p Params) *useCase {
	return &useCase{Tasks: p.Tasks, Logger: p.Logger}
}

func (s *useCase) handle(ctx context.Context, r input) (err error) {
	logger := s.Logger.With("handler", "task.delete", "user_id", r.UserID)

	t, e := s.Tasks.Get(ctx, r.UserID, r.ID)
	if e != nil {
		logger.Error("Failed to load data", "error", e)
		return e
	}

	err = s.Tasks.Delete(ctx, &t)
	if err != nil {
		logger.Error("Failed to delete task", "error", err)
		return err
	}
	logger.Info("Handler completed")
	return nil
}
