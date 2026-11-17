package pkg

import (
	"context"
	"log/slog"
	"os"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/config"
	"github.com/MuhammedJavad/atm/internal/pkg/postgresql"
	outboxpostgresql "github.com/MuhammedJavad/atm/internal/pkg/postgresql/outbox"
	"github.com/MuhammedJavad/atm/pkg/ddd"
	"github.com/MuhammedJavad/atm/pkg/metrics"
	"github.com/MuhammedJavad/atm/pkg/outbox"
)

type Dependencies struct {
	DB         *gorm.DB
	Metrics    *metrics.Metrics
	Logger     *slog.Logger
	UnitOfWork ddd.UnitOfWork
	Outbox     outbox.Outbox
}

// Module opens the database and builds infrastructure shared by the application.
func Module(ctx context.Context, cfg *config.Config) (*Dependencies, error) {
	db, err := postgresql.New(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Dependencies{
		DB:         db,
		Metrics:    metrics.New(),
		Logger:     slog.New(slog.NewJSONHandler(os.Stderr, nil)),
		UnitOfWork: postgresql.NewUnitOfWork(db),
		Outbox:     outboxpostgresql.NewOutbox(db),
	}, nil
}

// Close releases the database after the HTTP server has drained its requests.
func (d *Dependencies) Close() error {
	pool, err := d.DB.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}
