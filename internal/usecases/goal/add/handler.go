package add

import (
	"context"
	"log/slog"

	"go.uber.org/fx"

	domainGoal "github.com/MuhammedJavad/atm/internal/domain/goal"
)

type Params struct {
	fx.In
	Goals  domainGoal.Repository
	Logger *slog.Logger
}
type useCase struct {
	Goals  domainGoal.Repository
	Logger *slog.Logger
}

func NewUseCase(p Params) *useCase {
	return &useCase{Goals: p.Goals, Logger: p.Logger}
}

func (s *useCase) handle(ctx context.Context, r input) (response output, err error) {
	logger := s.Logger.With("handler", "goal.add", "user_id", r.UserID)

	var parent *domainGoal.Goal
	if r.ParentID != nil {
		value, e := s.Goals.Get(ctx, r.UserID, *r.ParentID)
		if e != nil {
			logger.Error("Failed to load parent goal", "error", e)
			return response, e
		}
		parent = &value
	}

	g, e := domainGoal.New(r.UserID, r.Title, r.Type, parent, r.In)
	if e != nil {
		logger.Warn("Invalid domain input", "error", e)
		return response, e
	}

	err = s.Goals.Create(ctx, &g)
	if err != nil {
		logger.Error("Failed to persist changes", "error", err)
		return response, err
	}

	response = output{EntityID: g.ID(), Message: "Goal added."}

	return response, nil
}
