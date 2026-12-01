package cmd

import (
	"context"
	"errors"
	"fmt"
	"github.com/MuhammedJavad/atm/internal/delivery/http/session"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MuhammedJavad/atm/config"
	delivery "github.com/MuhammedJavad/atm/internal/delivery/http"

	"github.com/MuhammedJavad/atm/internal/pkg/postgresql"
	"github.com/MuhammedJavad/atm/internal/repository"
	"github.com/MuhammedJavad/atm/internal/usecases"
	"github.com/MuhammedJavad/atm/pkg/ddd"
	"github.com/MuhammedJavad/atm/pkg/metrics"
	"github.com/MuhammedJavad/atm/pkg/outbox"
	"gorm.io/gorm"
)

// Run handles process signals and starts the application.
func Run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return run(ctx, args)
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println("Usage: atm [serve] (configured through environment variables)")
		return nil
	}
	if len(args) > 1 || (len(args) == 1 && args[0] != "serve") {
		return fmt.Errorf("usage: atm [serve]")
	}
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return err
	}
	return serve(ctx, cfg)
}

// serve owns resource lifetimes: open PostgreSQL, start HTTP, drain HTTP, close PostgreSQL.
func serve(ctx context.Context, cfg *config.Config) (err error) {
	startCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	dependencies, err := createDependencies(startCtx, cfg)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, postgresql.Close(dependencies.db)) }()

	server, err := delivery.Start(startCtx, delivery.Params{
		Config:   cfg,
		DB:       dependencies.db,
		Handlers: dependencies.handlers,
		Metrics:  dependencies.metrics,
		Logger:   dependencies.logger,
		Sessions: dependencies.sessions,
	})
	if err != nil {
		return err
	}
	cancel()

	select {
	case <-ctx.Done():
	case err = <-server.Errors():
	}
	// Keep request contexts alive while HTTP drains after a shutdown signal.
	stopCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer stop()
	return errors.Join(err, server.Shutdown(stopCtx))
}

type deps struct {
	sessions *session.Manager
	db       *gorm.DB
	metrics  *metrics.Metrics
	logger   *slog.Logger
	uow      ddd.UnitOfWork
	outbox   outbox.Outbox
	deps     *deps
	handlers usecases.Handlers
}

// createDependencies constructs infrastructure, repositories, and operation handlers.
func createDependencies(ctx context.Context, cfg *config.Config) (deps, error) {
	var d deps
	var err error

	d.db, err = postgresql.New(ctx, cfg)
	if err != nil {
		return d, err
	}

	d.metrics = metrics.New()
	d.logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))
	d.uow = postgresql.NewUnitOfWork(d.db)
	d.outbox = postgresql.NewOutbox(d.db)

	d.sessions = session.New(d.db, cfg.JWTSecret)
	d.handlers = usecases.Module(repository.Module(d.db, d.metrics), d.logger, d.sessions.Issue)
	return d, nil
}
