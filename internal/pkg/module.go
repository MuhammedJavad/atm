package pkg

import (
	"log/slog"
	"os"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/internal/pkg/postgresql"
	outboxpostgresql "github.com/MuhammedJavad/atm/internal/pkg/postgresql/outbox"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

var Module = fx.Module("infrastructure", fx.Provide(postgresql.New, metrics.New, func() *slog.Logger { return slog.New(slog.NewJSONHandler(os.Stderr, nil)) }, postgresql.NewUnitOfWork, outboxpostgresql.NewOutbox))
