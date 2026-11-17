package add

import (
	"context"
	"log/slog"

	"github.com/MuhammedJavad/atm/internal/domain/goal"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/internal/domain/task"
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
	logger := s.Logger.With("handler", "task.add", "user_id", r.UserID)

	if r.GoalID != nil {
		if _, e := s.Goals.Get(ctx, r.UserID, *r.GoalID); e != nil {
			logger.Error("Failed to load data", "error", e)
			return response, e
		}
	}

	t, e := task.New(r.UserID, r.Title, r.Notes, r.GoalID, r.WeekStart, r.On, r.Start, r.End)
	if e != nil {
		logger.Warn("Invalid domain input", "error", e)
		return response, e
	}

	if e = s.Tasks.Create(ctx, &t); e != nil {
		logger.Error("Failed to persist changes", "error", e)
		return response, e
	}

	response = output{EntityID: t.ID(), Message: "Task added."}

	return response, nil
}
