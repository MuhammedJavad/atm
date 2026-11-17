package delete

import (
	"context"
	"log/slog"

	"github.com/MuhammedJavad/atm/internal/domain/goal"

	"go.uber.org/fx"
)

type Params struct {
	fx.In
	Goals  goal.Repository
	Logger *slog.Logger
}
type useCase struct {
	Goals  goal.Repository
	Logger *slog.Logger
}

func NewUseCase(p Params) *useCase {
	return &useCase{Goals: p.Goals, Logger: p.Logger}
}

func (s *useCase) handle(ctx context.Context, r input) (err error) {
	logger := s.Logger.With("handler", "goal.delete", "user_id", r.UserID)

	g, e := s.Goals.Get(ctx, r.UserID, r.ID)
	if e != nil {
		logger.Error("Failed to load data", "error", e)
		return e
	}

	if e := g.Delete(r.UserID); e != nil {
		logger.Error("Failed to delete goal", "error", e)
		return e
	}

	err = s.Goals.Delete(ctx, &g)
	if err != nil {
		logger.Error("Failed to delete goal", "error", err)
		return err
	}

	return nil
}
