package edit

import (
	"context"
	"log/slog"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
	"github.com/MuhammedJavad/atm/internal/domain/task"

	"go.uber.org/fx"
)

type Params struct {
	fx.In
	Goals  goal.Repository
	Tasks  task.Repository
	Logger *slog.Logger
}
type useCase struct {
	Goals  goal.Repository
	Tasks  task.Repository
	Logger *slog.Logger
}

func NewUseCase(p Params) *useCase {
	return &useCase{Goals: p.Goals, Tasks: p.Tasks, Logger: p.Logger}
}

func (s *useCase) handle(ctx context.Context, r input) (response output, err error) {
	logger := s.Logger.With("handler", "task.edit", "user_id", r.UserID)

	t, e := s.Tasks.Get(ctx, r.UserID, r.ID)
	if e != nil {
		logger.Error("Failed to load data", "error", e)
		return response, e
	}

	if e = t.Edit(r.Title, r.Notes, r.GoalID, r.WeekStart, r.On, r.Start, r.End); e != nil {
		logger.Warn("Invalid domain input", "error", e)
		return response, e
	}

	if t.GoalID != nil {
		if _, e = s.Goals.Get(ctx, t.User(), *t.GoalID); e != nil {
			logger.Error("Failed to load data", "error", e)
			return response, e
		}
	}

	t.Completed = r.Completed

	err = s.Tasks.Update(ctx, t)
	if err != nil {
		logger.Error("Failed to persist changes", "error", err)
		return response, err
	}

	response = output{EntityID: t.ID(), Message: "Task updated."}

	logger.Info("Handler completed")
	return response, nil
}
