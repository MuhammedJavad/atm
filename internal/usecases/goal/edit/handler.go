package edit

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

func (s *useCase) handle(ctx context.Context, r input) (output, error) {
	logger := s.Logger.With("handler", "goal.edit", "user_id", r.UserID)
	var out output

	g, e := s.Goals.Get(ctx, r.UserID, r.ID)
	if e != nil {
		logger.Error("Failed to load data", "error", e)
		return out, e
	}

	var parent *domainGoal.Goal
	if r.ParentID != nil {
		value, e := s.Goals.Get(ctx, r.UserID, *r.ParentID)
		if e != nil {
			logger.Error("Failed to load parent goal", "error", e)
			return out, e
		}
		parent = &value
	}

	if e := g.Edit(r.Title, r.Type, parent, r.In); e != nil {
		logger.Warn("Invalid domain input", "error", e)
		return out, e
	}

	if e := s.Goals.Update(ctx, g); e != nil {
		logger.Error("Failed to persist changes", "error", e)
		return out, e
	}

	out = output{EntityID: g.ID(), Message: "Goal updated."}
	return out, nil
}
